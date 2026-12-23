package main

import (
	"bytes"
	"context"
	"encoding/json"
	"image/png"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	briefapi "github.com/HazelnutParadise/briefast/internal/api"
	"github.com/HazelnutParadise/briefast/internal/report"
	"github.com/HazelnutParadise/briefast/internal/site"
	"github.com/HazelnutParadise/briefast/internal/store"
	sy "github.com/HazelnutParadise/syralit"
)

func TestCustomMuxMountsSyralitPagesAndReportAPI(t *testing.T) {
	s, err := store.Open(filepath.Join(t.TempDir(), "briefast.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	handler := newHandler(s)

	for _, path := range []string{"/", "/history/", "/admin/", "/conference/", "/conference/?symbol=2330&date=2026-10-16"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Errorf("GET %s status = %d", path, w.Code)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/history", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	if w.Code != http.StatusTemporaryRedirect || w.Header().Get("Location") != "/history/" {
		t.Fatalf("GET /history status = %d, location = %q", w.Code, w.Header().Get("Location"))
	}
	req = httptest.NewRequest(http.MethodGet, "/conference", nil)
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	if w.Code != http.StatusTemporaryRedirect || w.Header().Get("Location") != "/conference/" {
		t.Fatalf("GET /conference status = %d, location = %q", w.Code, w.Header().Get("Location"))
	}

	req = httptest.NewRequest(http.MethodGet, "/api/report", nil)
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET /api/report status = %d", w.Code)
	}

	// 唯讀端點需 Bearer key，未帶 key 應為 401 而非落到首頁或 404。
	req = httptest.NewRequest(http.MethodGet, "/api/report/2026-08-07", nil)
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("GET /api/report/{date} status = %d", w.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/report/2026-08-07", nil)
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /api/report/{date} status = %d", w.Code)
	}

	// 法說會三個端點都掛在 API 層：錯誤方法回 405、缺 key 回 401，不落到首頁 HTML。
	for _, tc := range []struct {
		method, path string
		want         int
	}{
		{http.MethodGet, "/api/conference", http.StatusMethodNotAllowed},
		{http.MethodPost, "/api/conference", http.StatusUnauthorized},
		{http.MethodPost, "/api/conference/settle", http.StatusUnauthorized},
		{http.MethodGet, "/api/conferences", http.StatusUnauthorized},
		{http.MethodPost, "/api/conferences", http.StatusMethodNotAllowed},
	} {
		req = httptest.NewRequest(tc.method, tc.path, nil)
		w = httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != tc.want || !strings.Contains(w.Header().Get("Content-Type"), "application/json") {
			t.Fatalf("%s %s status = %d, content type = %q, want %d", tc.method, tc.path, w.Code, w.Header().Get("Content-Type"), tc.want)
		}
	}
}

func TestNewsHeadlinesReportEndToEnd(t *testing.T) {
	s, err := store.Open(filepath.Join(t.TempDir(), "briefast.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	key, err := s.CreateAPIKey(context.Background(), "integration", "news-headlines-token")
	if err != nil {
		t.Fatal(err)
	}
	handler := newHandler(s)
	value := report.Report{
		Date:       "2026-08-09",
		Headline:   "標題結構整合驗收",
		OverviewMD: "盤前總覽內容",
		WatchMD:    "- 今日觀察",
		Calls:      report.Calls{},
		Industries: []report.Industry{{
			Name: "科技",
			Events: []report.IndustryEvent{
				{Headline: "記憶體合約價續漲，上游產品組合改善", SummaryMD: "記憶體事件內文"},
				{Headline: "AI 追單推升封測利用率，營收動能轉強", SummaryMD: "封測事件內文"},
			},
			WatchMD: "- 追蹤下一次合約價公告",
		}},
		StockNews: []report.StockNews{{
			Symbol: "2330", Name: "台積電", Call: report.CallNone,
			Headline: "先進製程時程提前，訂單能見度升高", SummaryMD: "個股事件內文", WatchMD: "- 追蹤量產時程",
			Sources: []report.Source{{Title: "測試來源", URL: "https://example.com/news"}},
		}},
		GeneratedAt: "2026-08-09T07:50:00+08:00",
	}

	postReport := func(payload report.Report) *httptest.ResponseRecorder {
		t.Helper()
		body, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, "/api/report", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+key.Token)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		return w
	}

	if w := postReport(value); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"ok":true`) {
		t.Fatalf("valid POST status = %d, body = %s", w.Code, w.Body.String())
	}
	app := site.New(s)
	at := sy.NewAppTest(app.Home)
	at.Run()
	nodes := at.FindAll("html")
	if len(nodes) != 1 {
		t.Fatalf("html nodes = %d, want 1", len(nodes))
	}
	rendered, _ := nodes[0].Props["html"].(string)
	for _, want := range []string{
		"記憶體合約價續漲，上游產品組合改善", "記憶體事件內文",
		"AI 追單推升封測利用率，營收動能轉強", "封測事件內文",
		"先進製程時程提前，訂單能見度升高", "個股事件內文",
	} {
		if !strings.Contains(rendered, want) {
			t.Errorf("rendered report missing %q", want)
		}
	}

	invalid := value
	invalid.Industries = append([]report.Industry(nil), value.Industries...)
	invalid.Industries[0].Events = append([]report.IndustryEvent(nil), value.Industries[0].Events...)
	invalid.Industries[0].Events[1].Headline = " "
	w := postReport(invalid)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "industries[0].events[1].headline") {
		t.Fatalf("invalid POST status = %d, body = %s", w.Code, w.Body.String())
	}
	count, err := s.CountReports(context.Background())
	if err != nil || count != 1 {
		t.Fatalf("report count after rejected POST = %d, err = %v, want 1", count, err)
	}
	stored, err := s.ReportByDate(context.Background(), value.Date)
	if err != nil || stored.Industries[0].Events[1].Headline != value.Industries[0].Events[1].Headline {
		t.Fatalf("rejected POST changed stored report: stored=%+v, err=%v", stored, err)
	}
	logs, err := s.ListUpdateLogs(context.Background(), 10)
	if err != nil || len(logs) != 2 || logs[0].Action != "ingest_rejected_schema" {
		t.Fatalf("update logs = %+v, err = %v", logs, err)
	}
}

func TestCustomMuxServesCrawlerMetadata(t *testing.T) {
	s, err := store.Open(filepath.Join(t.TempDir(), "briefast.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	handler := newHandler(s)

	get := func(target string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, target, nil)
		req.Host = "briefast.example"
		req.Header.Set("X-Forwarded-Proto", "https")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		return w
	}

	robots := get("/robots.txt")
	if robots.Code != http.StatusOK {
		t.Fatalf("GET /robots.txt status = %d", robots.Code)
	}
	if !strings.Contains(robots.Body.String(), "Sitemap: https://briefast.example/sitemap.xml") {
		t.Errorf("robots.txt sitemap line missing: %s", robots.Body.String())
	}

	sitemap := get("/sitemap.xml")
	if sitemap.Code != http.StatusOK {
		t.Fatalf("GET /sitemap.xml status = %d", sitemap.Code)
	}
	if !strings.Contains(sitemap.Body.String(), "<loc>https://briefast.example/</loc>") {
		t.Errorf("sitemap home entry missing: %s", sitemap.Body.String())
	}

	// 公開頁的 head 要被改寫，後台不受影響。
	home := get("/").Body.String()
	for _, want := range []string{`lang="zh-Hant-TW"`, `rel="canonical"`, `property="og:title"`} {
		if !strings.Contains(home, want) {
			t.Errorf("home page missing %s", want)
		}
	}
	// 後台不經 SEO 中介軟體，語言標示由 syralit.toml 的 lang 提供，所以兩件事要
	// 同時成立：沒有中繼資料標籤，但仍有正確的語言標示。
	adminPage := get("/admin/").Body.String()
	if strings.Contains(adminPage, `rel="canonical"`) {
		t.Error("admin page was rewritten by the SEO middleware")
	}
	if !strings.Contains(adminPage, `lang="zh-Hant-TW"`) {
		t.Errorf("admin page missing the shell language attribute: %.200s", adminPage)
	}
}

// 位址計算過去完全沒被測試覆蓋——所有測試都以 httptest 直接呼叫 newHandler，
// 從不經過 ListenAndServe，所以綁定位址退化成 ":0" 時沒有任何測試失敗。
func TestListenAddressComesFromResolvedConfig(t *testing.T) {
	got := listenAddr(appConfig())

	if want := "0.0.0.0:8600"; got != want {
		t.Fatalf("listenAddr() = %q, want %q", got, want)
	}
}

func TestEditorialIllustrationEndpoint(t *testing.T) {
	s, err := store.Open(filepath.Join(t.TempDir(), "briefast.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	handler := newHandler(s)
	const path = "/assets/editorial-sectors-v1.webp"
	get := httptest.NewRecorder()
	handler.ServeHTTP(get, httptest.NewRequest(http.MethodGet, path, nil))
	if get.Code != http.StatusOK || get.Header().Get("Content-Type") != "image/webp" {
		t.Fatalf("image response %d %q", get.Code, get.Header().Get("Content-Type"))
	}
	body := get.Body.Bytes()
	if len(body) < 12 || string(body[:4]) != "RIFF" || string(body[8:12]) != "WEBP" {
		t.Fatal("invalid embedded WebP")
	}
	if get.Header().Get("ETag") == "" || get.Header().Get("Cache-Control") == "" || get.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("missing cache or image safety headers")
	}
	head := httptest.NewRecorder()
	handler.ServeHTTP(head, httptest.NewRequest(http.MethodHead, path, nil))
	if head.Code != http.StatusOK || head.Body.Len() != 0 || head.Header().Get("Content-Length") != get.Header().Get("Content-Length") {
		t.Fatal("HEAD must match GET headers without body")
	}
	conditional := httptest.NewRequest(http.MethodGet, path, nil)
	conditional.Header.Set("If-None-Match", get.Header().Get("ETag"))
	cached := httptest.NewRecorder()
	handler.ServeHTTP(cached, conditional)
	if cached.Code != http.StatusNotModified || cached.Body.Len() != 0 {
		t.Fatalf("conditional GET = %d", cached.Code)
	}
	post := httptest.NewRecorder()
	handler.ServeHTTP(post, httptest.NewRequest(http.MethodPost, path, nil))
	if post.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST image = %d", post.Code)
	}
}

func TestAPIRoutesMatchOverviewAndOpenAPI(t *testing.T) {
	s, err := store.Open(filepath.Join(t.TempDir(), "briefast.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	handler := newHandler(s)
	get := func(path string) map[string]any {
		t.Helper()
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusOK || w.Header().Get("Link") != briefapi.GuideLink {
			t.Fatalf("GET %s status = %d, Link = %q", path, w.Code, w.Header().Get("Link"))
		}
		var body map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		return body
	}

	served := map[string]bool{}
	for _, route := range briefapi.Routes(s, nil) {
		served[route.Method+" "+route.Path] = true
		path := strings.ReplaceAll(route.Path, "{date}", "2026-08-07")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodPatch, path, nil))
		if w.Code != http.StatusMethodNotAllowed {
			t.Errorf("PATCH %s status = %d, want 405 from the mounted handler", path, w.Code)
		}
	}

	overview := get("/api")
	if overview["guide"] != briefapi.GuidePointer || overview["openapi"] != "/api/openapi.json" {
		t.Fatalf("overview = %v", overview)
	}
	listed := map[string]bool{}
	for _, entry := range overview["endpoints"].([]any) {
		e := entry.(map[string]any)
		listed[e["method"].(string)+" "+e["path"].(string)] = true
	}

	document := get("/api/openapi.json")
	documented := map[string]bool{}
	for path, item := range document["paths"].(map[string]any) {
		for method := range item.(map[string]any) {
			documented[strings.ToUpper(method)+" "+path] = true
		}
	}
	for name, set := range map[string]map[string]bool{"overview": listed, "openapi": documented} {
		if len(set) != len(served) {
			t.Errorf("%s 有 %d 個端點，路由表有 %d 個", name, len(set), len(served))
		}
		for key := range served {
			if !set[key] {
				t.Errorf("%s 缺少 %s", name, key)
			}
		}
	}

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/reports", nil))
	if w.Code != http.StatusNotFound || !strings.Contains(w.Header().Get("Content-Type"), "application/json") || !strings.Contains(w.Body.String(), briefapi.GuidePointer) {
		t.Fatalf("unknown API path = %d %q %s", w.Code, w.Header().Get("Content-Type"), w.Body.String())
	}
}

// TestSiteIconsAreLinkedAndServed 從頁面 head 取出圖示網址再實際請求，確保標籤與
// 路由不會各自改名。三種公開頁走 DocumentFunc，後台走 syralit.toml，兩條路都要有。
func TestSiteIconsAreLinkedAndServed(t *testing.T) {
	s, err := store.Open(filepath.Join(t.TempDir(), "briefast.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	handler := newHandler(s)
	request := func(method, target string) *httptest.ResponseRecorder {
		t.Helper()
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(method, target, nil))
		return w
	}

	iconLink := regexp.MustCompile(`<link rel="(icon|apple-touch-icon)"[^>]* href="([^"]+)"`)
	for _, page := range []string{"/", "/history/", "/history/?date=2026-01-01", "/conference/", "/admin/"} {
		links := map[string]string{}
		matches := iconLink.FindAllStringSubmatch(request(http.MethodGet, page).Body.String(), -1)
		for _, m := range matches {
			links[m[1]] = m[2]
		}
		if len(matches) != 2 || len(links) != 2 {
			t.Errorf("GET %s icon links = %v, want one icon and one apple-touch-icon", page, matches)
		}
		for rel, contentType := range map[string]string{"icon": "image/x-icon", "apple-touch-icon": "image/png"} {
			if links[rel] == "" {
				continue
			}
			got := request(http.MethodGet, links[rel])
			if got.Code != http.StatusOK || got.Header().Get("Content-Type") != contentType || got.Body.Len() == 0 {
				t.Errorf("%s from %s: GET %q = %d %q", rel, page, links[rel], got.Code, got.Header().Get("Content-Type"))
			}
			conditional := httptest.NewRequest(http.MethodGet, links[rel], nil)
			conditional.Header.Set("If-None-Match", got.Header().Get("ETag"))
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, conditional)
			if w.Code != http.StatusNotModified {
				t.Errorf("conditional GET %s = %d, want 304", links[rel], w.Code)
			}
		}
	}

	ico := request(http.MethodGet, "/favicon.ico").Body.Bytes()
	if len(ico) < 6 || !bytes.Equal(ico[:4], []byte{0, 0, 1, 0}) {
		t.Fatal("favicon.ico is not an ICO file")
	}
	var sizes []int
	for i := 0; i < int(ico[4]); i++ {
		sizes = append(sizes, int(ico[6+16*i]))
	}
	if want := []int{16, 24, 32, 48}; !slices.Equal(sizes, want) {
		t.Errorf("favicon.ico sizes = %v, want %v", sizes, want)
	}
	touch, err := png.DecodeConfig(request(http.MethodGet, "/apple-touch-icon.png").Body)
	if err != nil || touch.Width != 180 || touch.Height != 180 {
		t.Errorf("apple-touch-icon.png = %dx%d, %v", touch.Width, touch.Height, err)
	}
}
