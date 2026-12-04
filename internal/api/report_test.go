package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/HazelnutParadise/briefast/internal/report"
	"github.com/HazelnutParadise/briefast/internal/store"
)

type countNotifier struct{ count int }

func (n *countNotifier) Notify() { n.count++ }

func setupHandler(t *testing.T) (*store.Store, store.APIKey, *countNotifier, http.Handler) {
	t.Helper()
	s, err := store.Open(filepath.Join(t.TempDir(), "briefast.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	key, err := s.CreateAPIKey(context.Background(), "cowork-daily", "valid-token")
	if err != nil {
		t.Fatal(err)
	}
	n := &countNotifier{}
	return s, key, n, NewReportHandler(s, n, nil)
}

func apiReport() report.Report {
	return report.Report{
		Date: "2026-08-07", Headline: "原始標題", OverviewMD: "總覽", WatchMD: "觀察",
		Calls: report.Calls{ShortBull: []report.CallEntry{{Symbol: "2330", Name: "台積電", Reason: "理由"}}},
		Industries: []report.Industry{{
			Name: "科技",
			Events: []report.IndustryEvent{
				{Headline: "記憶體漲價改善上游產品組合", SummaryMD: "產業摘要"},
				{Headline: "AI 追單推升封測產能利用率", SummaryMD: "另一則產業摘要"},
			},
			WatchMD: "- 產業觀察",
		}},
		StockNews: []report.StockNews{{Symbol: "2330", Name: "台積電", Call: report.CallShortBull,
			Headline: "先進製程放量支撐短線動能", SummaryMD: "摘要", WatchMD: "- 個股觀察", Sources: []report.Source{{Title: "來源", URL: "https://example.com"}}}},
		GeneratedAt: "2026-08-07T07:50:00+08:00",
	}
}

func TestReportHandlerRejectsMissingHeadlinesAtomically(t *testing.T) {
	s, key, notifier, handler := setupHandler(t)
	payload := make(map[string]any)
	encoded, err := json.Marshal(apiReport())
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(encoded, &payload); err != nil {
		t.Fatal(err)
	}
	industries := payload["industries"].([]any)
	events := industries[0].(map[string]any)["events"].([]any)
	delete(events[1].(map[string]any), "headline")
	stockNews := payload["stock_news"].([]any)
	stockNews[0].(map[string]any)["headline"] = " \t\n"

	w := request(t, handler, key.Token, payload)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	var response struct {
		OK     bool     `json:"ok"`
		Errors []string `json:"errors"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v; body = %s", err, w.Body.String())
	}
	joinedErrors := strings.Join(response.Errors, "\n")
	if response.OK || len(response.Errors) != 2 ||
		!strings.Contains(joinedErrors, "industries[0].events[1].headline") ||
		!strings.Contains(joinedErrors, "stock_news[0].headline") {
		t.Fatalf("response = %+v", response)
	}
	count, err := s.CountReports(context.Background())
	if err != nil || count != 0 || notifier.count != 0 {
		t.Fatalf("reports = %d, notifications = %d, err = %v", count, notifier.count, err)
	}
	logs, err := s.ListUpdateLogs(context.Background(), 10)
	if err != nil || len(logs) != 1 || logs[0].Action != "ingest_rejected_schema" ||
		!strings.Contains(logs[0].Detail, "industries[0].events[1].headline") ||
		!strings.Contains(logs[0].Detail, "stock_news[0].headline") {
		t.Fatalf("logs = %+v, err = %v", logs, err)
	}
}

func request(t *testing.T, handler http.Handler, token string, value any) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/report", bytes.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	return w
}

func TestReportHandlerRejectsMissingAndUnknownKeysWithLogs(t *testing.T) {
	for _, token := range []string{"", "unknown-token"} {
		t.Run(token, func(t *testing.T) {
			s, _, notifier, handler := setupHandler(t)
			w := request(t, handler, token, apiReport())
			if w.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
			}
			count, _ := s.CountReports(context.Background())
			if count != 0 || notifier.count != 0 {
				t.Fatalf("reports = %d, notifications = %d", count, notifier.count)
			}
			logs, err := s.ListUpdateLogs(context.Background(), 10)
			if err != nil || len(logs) != 1 || logs[0].Action != "ingest_rejected_auth" {
				t.Fatalf("logs = %+v, err = %v", logs, err)
			}
		})
	}
}

func TestReportHandlerRejectsRevokedKey(t *testing.T) {
	s, key, _, handler := setupHandler(t)
	if err := s.RevokeAPIKey(context.Background(), key.ID); err != nil {
		t.Fatal(err)
	}
	w := request(t, handler, key.Token, apiReport())
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
}

func TestReportHandlerRejectsEverySchemaErrorAtomically(t *testing.T) {
	s, key, _, handler := setupHandler(t)
	value := apiReport()
	value.Date = "bad"
	value.Headline = ""
	w := request(t, handler, key.Token, value)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "date") || !strings.Contains(w.Body.String(), "headline") {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	count, _ := s.CountReports(context.Background())
	if count != 0 {
		t.Fatalf("reports = %d, want 0", count)
	}
	logs, _ := s.ListUpdateLogs(context.Background(), 10)
	if len(logs) != 1 || logs[0].Action != "ingest_rejected_schema" || !strings.Contains(logs[0].Detail, "headline") {
		t.Fatalf("logs = %+v", logs)
	}
}

func TestReportHandlerRejectsMissingEntryWatchMDAtomically(t *testing.T) {
	s, key, notifier, handler := setupHandler(t)
	payload := make(map[string]any)
	encoded, err := json.Marshal(apiReport())
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(encoded, &payload); err != nil {
		t.Fatal(err)
	}
	industries := payload["industries"].([]any)
	industries[0].(map[string]any)["watch_md"] = " \t\n"
	stockNews := payload["stock_news"].([]any)
	delete(stockNews[0].(map[string]any), "watch_md")

	w := request(t, handler, key.Token, payload)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	var response struct {
		OK     bool     `json:"ok"`
		Errors []string `json:"errors"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v; body = %s", err, w.Body.String())
	}
	joinedErrors := strings.Join(response.Errors, "\n")
	if response.OK || len(response.Errors) != 2 || !strings.Contains(joinedErrors, "industries[0].watch_md") || !strings.Contains(joinedErrors, "stock_news[0].watch_md") {
		t.Fatalf("response = %+v", response)
	}
	count, err := s.CountReports(context.Background())
	if err != nil || count != 0 || notifier.count != 0 {
		t.Fatalf("reports = %d, notifications = %d, err = %v", count, notifier.count, err)
	}
	logs, err := s.ListUpdateLogs(context.Background(), 10)
	if err != nil || len(logs) != 1 || logs[0].Action != "ingest_rejected_schema" ||
		!strings.Contains(logs[0].Detail, "industries[0].watch_md") || !strings.Contains(logs[0].Detail, "stock_news[0].watch_md") {
		t.Fatalf("logs = %+v, err = %v", logs, err)
	}
}

func TestReportHandlerAcceptsAndOverwritesSameDate(t *testing.T) {
	s, key, notifier, handler := setupHandler(t)
	first := apiReport()
	w := request(t, handler, key.Token, first)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"ok":true`) {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	second := first
	second.Headline = "覆寫標題"
	w = request(t, handler, key.Token, second)
	if w.Code != http.StatusOK {
		t.Fatalf("second status = %d, body = %s", w.Code, w.Body.String())
	}
	stored, err := s.ReportByDate(context.Background(), first.Date)
	if err != nil || stored.Headline != "覆寫標題" {
		t.Fatalf("stored = %+v, err = %v", stored, err)
	}
	count, _ := s.CountReports(context.Background())
	logs, _ := s.ListUpdateLogs(context.Background(), 10)
	if count != 1 || len(logs) != 2 || notifier.count != 2 || logs[0].KeyName != key.Name {
		t.Fatalf("reports = %d, logs = %+v, notifications = %d", count, logs, notifier.count)
	}
}

func chipsReport() report.Report {
	value := apiReport()
	margin, short := int64(-18270), int64(9056)
	value.StockNews[0].Chips = &report.Chips{
		Date:       "2026-08-06",
		ForeignNet: 54758664, TrustNet: -15000, DealerNet: 2063215, TotalNet: 56806879,
		MarginChange: &margin, ShortChange: &short,
	}
	return value
}

func TestReportHandlerRoundTripsChips(t *testing.T) {
	s, key, _, handler := setupHandler(t)
	value := chipsReport()
	if w := request(t, handler, key.Token, value); w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}

	w := readRequest(t, s, key.Token, value.Date)
	if w.Code != http.StatusOK {
		t.Fatalf("read status = %d, body = %s", w.Code, w.Body.String())
	}
	var got report.Report
	if err := decodeReadReport(w, &got); err != nil {
		t.Fatal(err)
	}
	want := value.StockNews[0].Chips
	chips := got.StockNews[0].Chips
	if chips == nil {
		t.Fatalf("chips missing from read response: %s", w.Body.String())
	}
	if chips.Date != want.Date || chips.ForeignNet != want.ForeignNet || chips.TrustNet != want.TrustNet ||
		chips.DealerNet != want.DealerNet || chips.TotalNet != want.TotalNet ||
		chips.MarginChange == nil || *chips.MarginChange != *want.MarginChange ||
		chips.ShortChange == nil || *chips.ShortChange != *want.ShortChange {
		t.Fatalf("chips = %+v, want %+v", chips, want)
	}
}

func TestReportHandlerRejectsMalformedChipsDate(t *testing.T) {
	s, key, notifier, handler := setupHandler(t)
	value := chipsReport()
	value.StockNews[0].Chips.Date = "20260806"

	w := request(t, handler, key.Token, value)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "stock_news[0].chips.date") {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	count, _ := s.CountReports(context.Background())
	logs, _ := s.ListUpdateLogs(context.Background(), 10)
	if count != 0 || notifier.count != 0 || len(logs) != 1 || logs[0].Action != "ingest_rejected_schema" {
		t.Fatalf("reports = %d, notifications = %d, logs = %+v", count, notifier.count, logs)
	}
}

func TestReportHandlerAcceptsEntriesWithoutChips(t *testing.T) {
	s, key, _, handler := setupHandler(t)
	value := apiReport()
	if w := request(t, handler, key.Token, value); w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	w := readRequest(t, s, key.Token, value.Date)
	if strings.Contains(w.Body.String(), "chips") {
		t.Fatalf("read response carries a chips field for an entry without chips: %s", w.Body.String())
	}
}

func TestReportHandlerMarketOutlookRoundTrip(t *testing.T) {
	s, key, _, handler := setupHandler(t)
	value := apiReport()
	trajectory := "開盤偏高，盤中若台積電轉弱則回吐，尾盤觀察權值股。"
	value.MarketOutlook = &report.MarketOutlook{Direction: report.MarketUp, SummaryMD: "**新聞**與籌碼支持偏多", TrajectoryMD: &trajectory,
		TrajectoryChart: &report.MarketTrajectoryChart{Open: "above", Midday: "near", Close: "above"}}
	if w := request(t, handler, key.Token, value); w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	w := readRequest(t, s, key.Token, value.Date)
	if w.Code != http.StatusOK {
		t.Fatalf("read status = %d, body = %s", w.Code, w.Body.String())
	}
	var got report.Report
	if err := decodeReadReport(w, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.MarketOutlook, value.MarketOutlook) {
		t.Fatalf("outlook = %+v, want %+v", got.MarketOutlook, value.MarketOutlook)
	}
}

func TestReportHandlerRejectsInvalidMarketTrajectoryCharts(t *testing.T) {
	trajectory := "開盤偏高，盤中震盪，尾盤偏紅。"
	for _, tc := range []struct {
		name      string
		direction string
		path      *string
		chart     report.MarketTrajectoryChart
	}{
		{"missing phase", report.MarketUp, &trajectory, report.MarketTrajectoryChart{Open: "above", Close: "above"}},
		{"unsupported level", report.MarketUp, &trajectory, report.MarketTrajectoryChart{Open: "above", Midday: "high", Close: "above"}},
		{"contradictory close", report.MarketUp, &trajectory, report.MarketTrajectoryChart{Open: "above", Midday: "near", Close: "below"}},
		{"without trajectory", report.MarketUp, nil, report.MarketTrajectoryChart{Open: "above", Midday: "near", Close: "above"}},
		{"uncertain with chart", report.MarketUncertain, &trajectory, report.MarketTrajectoryChart{Open: "near", Midday: "near", Close: "near"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, key, notifier, handler := setupHandler(t)
			value := apiReport()
			value.MarketOutlook = &report.MarketOutlook{Direction: tc.direction, SummaryMD: "新聞與籌碼", TrajectoryMD: tc.path, TrajectoryChart: &tc.chart}
			w := request(t, handler, key.Token, value)
			if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "market_outlook.trajectory_chart") {
				t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
			}
			count, err := s.CountReports(context.Background())
			if err != nil || count != 0 || notifier.count != 0 {
				t.Fatalf("reports = %d, notifications = %d, err = %v", count, notifier.count, err)
			}
		})
	}
}

func TestReportHandlerRejectsInvalidMarketOutlook(t *testing.T) {
	s, key, notifier, handler := setupHandler(t)
	value := apiReport()
	value.MarketOutlook = &report.MarketOutlook{Direction: "maybe", SummaryMD: " \t"}
	w := request(t, handler, key.Token, value)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	for _, want := range []string{"market_outlook.direction", "market_outlook.summary_md"} {
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("response missing %q: %s", want, w.Body.String())
		}
	}
	count, err := s.CountReports(context.Background())
	if err != nil || count != 0 || notifier.count != 0 {
		t.Fatalf("reports = %d, notifications = %d, err = %v", count, notifier.count, err)
	}
}

func TestReportHandlerLegacyReportWithoutMarketOutlook(t *testing.T) {
	s, key, _, handler := setupHandler(t)
	if w := request(t, handler, key.Token, apiReport()); w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	w := readRequest(t, s, key.Token, "2026-08-07")
	if w.Code != http.StatusOK || strings.Contains(w.Body.String(), "market_outlook") {
		t.Fatalf("legacy response = %d %s", w.Code, w.Body.String())
	}
}

func TestReportHandlerRejectsBlankMarketTrajectory(t *testing.T) {
	s, key, notifier, handler := setupHandler(t)
	value := apiReport()
	blank := " \t"
	value.MarketOutlook = &report.MarketOutlook{Direction: report.MarketUp, SummaryMD: "新聞偏多", TrajectoryMD: &blank}
	w := request(t, handler, key.Token, value)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "market_outlook.trajectory_md") {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	count, err := s.CountReports(context.Background())
	if err != nil || count != 0 || notifier.count != 0 {
		t.Fatalf("reports = %d, notifications = %d, err = %v", count, notifier.count, err)
	}
}

func TestReportHandlerAcceptsLegacyOutlookWithoutTrajectory(t *testing.T) {
	s, key, _, handler := setupHandler(t)
	value := apiReport()
	value.MarketOutlook = &report.MarketOutlook{Direction: report.MarketUp, SummaryMD: "新聞偏多"}
	if w := request(t, handler, key.Token, value); w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	w := readRequest(t, s, key.Token, value.Date)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "market_outlook") || strings.Contains(w.Body.String(), "trajectory_md") {
		t.Fatalf("legacy outlook response = %d %s", w.Code, w.Body.String())
	}
}

func TestReportHandlerRejectsNonStringMarketTrajectory(t *testing.T) {
	s, key, _, handler := setupHandler(t)
	encoded, err := json.Marshal(apiReport())
	if err != nil {
		t.Fatal(err)
	}
	var payload map[string]any
	if err := json.Unmarshal(encoded, &payload); err != nil {
		t.Fatal(err)
	}
	payload["market_outlook"] = map[string]any{
		"direction": "up", "summary_md": "新聞偏多", "trajectory_md": 42,
	}
	w := request(t, handler, key.Token, payload)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "trajectory_md") {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	count, err := s.CountReports(context.Background())
	if err != nil || count != 0 {
		t.Fatalf("reports = %d, err = %v", count, err)
	}
}

func TestReportHandlerPoliticsRoundTripAndValidation(t *testing.T) {
	s, key, _, handler := setupHandler(t)
	value := apiReport()
	value.Politics = []report.PoliticalEvent{{
		Headline: "參議院聽證點名晶片走私", SummaryMD: "執行長表態，尚無新管制。",
		ImpactMD: "- AI 伺服器供應鏈出貨審查可能加嚴", Sources: []report.Source{{Title: "報導", URL: "https://example.com/p"}},
	}}
	if w := request(t, handler, key.Token, value); w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	w := readRequest(t, s, key.Token, value.Date)
	var got report.Report
	if err := decodeReadReport(w, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Politics, value.Politics) {
		t.Fatalf("politics = %+v, want %+v", got.Politics, value.Politics)
	}

	value.Politics[0].ImpactMD = " "
	value.Politics[0].Sources = nil
	w = request(t, handler, key.Token, value)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
	for _, want := range []string{"politics[0].impact_md", "politics[0].sources"} {
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("errors missing %q: %s", want, w.Body.String())
		}
	}
}

func TestReportHandlerKeepsEmptyPoliticsOnRead(t *testing.T) {
	s, key, _, handler := setupHandler(t)
	raw, err := json.Marshal(apiReport())
	if err != nil {
		t.Fatal(err)
	}
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatal(err)
	}
	payload["politics"] = []any{}
	if w := request(t, handler, key.Token, payload); w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	w := readRequest(t, s, key.Token, "2026-08-07")
	if !strings.Contains(w.Body.String(), `"politics":[]`) {
		t.Fatalf("read body lost the empty politics list: %s", w.Body.String())
	}
}

type recordingHook struct{ dates []string }

func (h *recordingHook) Published(r report.Report) { h.dates = append(h.dates, r.Date) }

func TestReportHandlerCallsPublishHookOnlyOnTodaysFirstPublication(t *testing.T) {
	s, err := store.Open(filepath.Join(t.TempDir(), "briefast.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	key, err := s.CreateAPIKey(context.Background(), "cowork-daily", "valid-token")
	if err != nil {
		t.Fatal(err)
	}
	hook := &recordingHook{}
	handler := NewReportHandler(s, nil, hook).(*ReportHandler)
	// 2026-12-03T23:30Z is 07:30 on 2026-12-04 in Taipei.
	handler.now = func() time.Time { return time.Date(2026, 12, 3, 23, 30, 0, 0, time.UTC) }

	send := func(date, headline string) {
		t.Helper()
		value := apiReport()
		value.Date, value.Headline = date, headline
		if w := request(t, handler, key.Token, value); w.Code != http.StatusOK {
			t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
		}
	}
	send("2026-12-03", "補發昨天")
	send("2026-12-04", "今天第一版")
	send("2026-12-04", "今天覆寫")
	if !reflect.DeepEqual(hook.dates, []string{"2026-12-04"}) {
		t.Fatalf("hook dates = %v, want only today's first publication", hook.dates)
	}

	value := apiReport()
	value.Date, value.Headline = "2026-12-05", ""
	if w := request(t, handler, key.Token, value); w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", w.Code)
	}
	if len(hook.dates) != 1 {
		t.Fatalf("a rejected report reached the hook: %v", hook.dates)
	}
}
