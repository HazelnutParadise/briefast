package routinefire

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/HazelnutParadise/briefast/internal/report"
)

const testToken = "test-routine-token"

type logEntry struct{ action, date, detail string }

type recorder struct {
	mu      sync.Mutex
	entries []logEntry
}

func (r *recorder) log(_ context.Context, action, date, detail string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.entries = append(r.entries, logEntry{action, date, detail})
}

func testReport() report.Report {
	return report.Report{
		Date: "2026-12-04", Headline: "台積電法說前夕　外資回補", OverviewMD: "總覽內容", WatchMD: "- 觀察一",
		Calls:       report.Calls{ShortBull: []report.CallEntry{{Symbol: "2330", Name: "台積電", Reason: "外資回補"}}},
		GeneratedAt: "2026-12-04T07:45:00+08:00",
		Politics:    []report.PoliticalEvent{{Headline: "美國聽證會", SummaryMD: "摘要", ImpactMD: "半導體", Sources: []report.Source{{Title: "中央社", URL: "https://www.cna.com.tw/x"}}}},
	}
}

// serve answers each request with the next status in order and records what
// it received.
func serve(t *testing.T, statuses []int, headers []http.Header) (*httptest.Server, *[]*http.Request, *[]string) {
	t.Helper()
	var mu sync.Mutex
	var reqs []*http.Request
	var bodies []string
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		i := len(reqs)
		body, _ := io.ReadAll(r.Body)
		reqs = append(reqs, r.Clone(context.Background()))
		bodies = append(bodies, string(body))
		mu.Unlock()
		if i < len(headers) {
			for k, v := range headers[i] {
				w.Header()[k] = v
			}
		}
		status := http.StatusOK
		if i < len(statuses) {
			status = statuses[i]
		}
		w.WriteHeader(status)
		if status == http.StatusOK {
			_, _ = io.WriteString(w, `{"type":"routine_fire","claude_code_session_id":"session_x","claude_code_session_url":"https://claude.ai/code/session_x"}`)
		} else {
			_, _ = io.WriteString(w, `{"type":"error"}`)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, &reqs, &bodies
}

func newTestClient(url string, rec *recorder, slept *[]time.Duration) *Client {
	c := New(Config{URL: url, Token: testToken}, rec.log)
	// The test servers use a self-signed certificate.
	c.http = &http.Client{Timeout: requestTimeout, Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	c.sleep = func(_ context.Context, d time.Duration) error {
		*slept = append(*slept, d)
		return nil
	}
	return c
}

func TestNewIsDisabledWithoutURLOrToken(t *testing.T) {
	for _, cfg := range []Config{{}, {URL: "https://x"}, {Token: "t"}, {URL: "http://api.example.com/fire", Token: "t"}, {URL: "api.example.com/fire", Token: "t"}} {
		if New(cfg, nil) != nil {
			t.Fatalf("New(%+v) returned a client", cfg)
		}
	}
	var c *Client
	c.Published(testReport()) // a nil client must be a no-op
}

func TestFireSendsHeadersAndText(t *testing.T) {
	srv, reqs, bodies := serve(t, []int{200}, nil)
	rec := &recorder{}
	var slept []time.Duration
	newTestClient(srv.URL, rec, &slept).Fire(context.Background(), testReport())

	if len(*reqs) != 1 {
		t.Fatalf("requests = %d, want 1", len(*reqs))
	}
	r := (*reqs)[0]
	for header, want := range map[string]string{
		"Authorization":     "Bearer " + testToken,
		"Anthropic-Version": anthropicVersion,
		"Anthropic-Beta":    anthropicBeta,
		"Content-Type":      "application/json",
	} {
		if got := r.Header.Get(header); got != want {
			t.Errorf("%s = %q, want %q", header, got, want)
		}
	}
	var body map[string]string
	if err := json.Unmarshal([]byte((*bodies)[0]), &body); err != nil {
		t.Fatal(err)
	}
	if len(body) != 1 || !strings.HasPrefix(body["text"], "2026-12-04 Briefast 晨報：台積電法說前夕 外資回補\n") {
		t.Fatalf("body = %q", (*bodies)[0])
	}
	if len(rec.entries) != 1 || rec.entries[0].action != "routine_fire_ok" || !strings.Contains(rec.entries[0].detail, "https://claude.ai/code/session_x") {
		t.Fatalf("log = %+v", rec.entries)
	}
	assertNoToken(t, rec)
}

func TestFireRetryPolicy(t *testing.T) {
	cases := []struct {
		name       string
		statuses   []int
		headers    []http.Header
		wantCalls  int
		wantAction string
		wantSleeps []time.Duration
	}{
		{"5xx retries once then succeeds", []int{503, 200}, nil, 2, "routine_fire_ok", []time.Duration{retryDelay}},
		{"5xx twice gives up", []int{500, 502}, nil, 2, "routine_fire_failed", []time.Duration{retryDelay}},
		{"4xx is not retried", []int{400}, nil, 1, "routine_fire_failed", nil},
		{"401 is not retried", []int{401}, nil, 1, "routine_fire_failed", nil},
		{"429 waits Retry-After", []int{429, 200}, []http.Header{{"Retry-After": {"120"}}}, 2, "routine_fire_ok", []time.Duration{120 * time.Second}},
		{"429 with Retry-After 0 retries at once", []int{429, 200}, []http.Header{{"Retry-After": {"0"}}}, 2, "routine_fire_ok", []time.Duration{0}},
		{"429 with a huge Retry-After gives up", []int{429}, []http.Header{{"Retry-After": {"10000000000"}}}, 1, "routine_fire_failed", nil},
		{"429 without Retry-After waits the default", []int{429, 200}, nil, 2, "routine_fire_ok", []time.Duration{default429Wait}},
		{"429 beyond the cap gives up", []int{429}, []http.Header{{"Retry-After": {"3600"}}}, 1, "routine_fire_failed", nil},
		{"429 twice gives up", []int{429, 429}, []http.Header{{"Retry-After": {"5"}}, {"Retry-After": {"5"}}}, 2, "routine_fire_failed", []time.Duration{5 * time.Second}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv, reqs, _ := serve(t, tc.statuses, tc.headers)
			rec := &recorder{}
			var slept []time.Duration
			newTestClient(srv.URL, rec, &slept).Fire(context.Background(), testReport())
			if len(*reqs) != tc.wantCalls {
				t.Fatalf("requests = %d, want %d", len(*reqs), tc.wantCalls)
			}
			if len(rec.entries) != 1 || rec.entries[0].action != tc.wantAction {
				t.Fatalf("log = %+v, want one %s", rec.entries, tc.wantAction)
			}
			if len(slept) != len(tc.wantSleeps) {
				t.Fatalf("sleeps = %v, want %v", slept, tc.wantSleeps)
			}
			for i := range slept {
				if slept[i] != tc.wantSleeps[i] {
					t.Fatalf("sleeps = %v, want %v", slept, tc.wantSleeps)
				}
			}
			assertNoToken(t, rec)
		})
	}
}

func TestFireNetworkErrorRetriesOnce(t *testing.T) {
	srv := httptest.NewTLSServer(http.NotFoundHandler())
	url := srv.URL + "/v1/claude_code/routines/trig_secretid/fire"
	srv.Close() // connection refused on every attempt
	rec := &recorder{}
	var slept []time.Duration
	newTestClient(url, rec, &slept).Fire(context.Background(), testReport())
	if len(slept) != 1 || len(rec.entries) != 1 || rec.entries[0].action != "routine_fire_failed" || !strings.Contains(rec.entries[0].detail, "attempt 2") {
		t.Fatalf("sleeps = %v, log = %+v", slept, rec.entries)
	}
	if strings.Contains(rec.entries[0].detail, "trig_secretid") {
		t.Fatalf("log leaks the routine URL: %+v", rec.entries[0])
	}
	assertNoToken(t, rec)
}

func TestParseRetryAfter(t *testing.T) {
	now := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
	cases := []struct {
		value string
		wait  time.Duration
		ok    bool
	}{
		{"", 0, false},
		{"soon", 0, false},
		{"-5", 0, false},
		{"0", 0, true},
		{"120", 120 * time.Second, true},
		{"10000000000", max429Wait + time.Second, true},
		{now.Add(90 * time.Second).Format(http.TimeFormat), 90 * time.Second, true},
		{now.Add(-time.Minute).Format(http.TimeFormat), 0, true},
		{now.Add(48 * time.Hour).Format(http.TimeFormat), max429Wait + time.Second, true},
	}
	for _, tc := range cases {
		wait, ok := parseRetryAfter(tc.value, now)
		if wait != tc.wait || ok != tc.ok {
			t.Errorf("parseRetryAfter(%q) = %s, %v; want %s, %v", tc.value, wait, ok, tc.wait, tc.ok)
		}
	}
}

func TestTextHasEverySection(t *testing.T) {
	text := Text(testReport())
	for _, want := range []string{"## 總覽", "總覽內容", "## 今日觀察", "## 政治與政策", "1. 美國聽證會", "可能影響：半導體", "來源：中央社 https://www.cna.com.tw/x", "短期看漲：\n- 2330 台積電：外資回補", "短期看跌：無"} {
		if !strings.Contains(text, want) {
			t.Errorf("text lacks %q:\n%s", want, text)
		}
	}
	legacy := testReport()
	legacy.Politics = nil
	if strings.Contains(Text(legacy), "政治與政策") {
		t.Error("a report without the politics field must not get the section")
	}
}

func TestTextIsCutToTheLimit(t *testing.T) {
	r := testReport()
	r.OverviewMD = strings.Repeat("字", MaxTextChars) + strings.Repeat("😀", 10)
	text := Text(r)
	if n := len(utf16.Encode([]rune(text))); n > MaxTextChars {
		t.Fatalf("utf16 length = %d, want <= %d", n, MaxTextChars)
	}
	if !strings.HasSuffix(text, truncatedNote) || !strings.HasPrefix(text, "2026-12-04 ") {
		t.Fatal("cut text must keep the first line and end with the note")
	}
	short := testReport()
	if strings.Contains(Text(short), "已截斷") {
		t.Fatal("short text must not be cut")
	}
	// A surrogate pair at the boundary must not push the result over.
	r.OverviewMD = strings.Repeat("😀", MaxTextChars)
	if n := len(utf16.Encode([]rune(Text(r)))); n > MaxTextChars {
		t.Fatalf("utf16 length = %d", n)
	}
}

func assertNoToken(t *testing.T, rec *recorder) {
	t.Helper()
	for _, e := range rec.entries {
		if strings.Contains(e.detail, testToken) {
			t.Fatalf("log leaks the token: %+v", e)
		}
	}
}
