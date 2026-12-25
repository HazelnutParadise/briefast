package site

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/HazelnutParadise/briefast/internal/report"
	"github.com/HazelnutParadise/briefast/internal/store"
	sy "github.com/HazelnutParadise/syralit"
)

func setupSite(t *testing.T) (*store.Store, *Site) {
	t.Helper()
	s, err := store.Open(filepath.Join(t.TempDir(), "briefast.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s, New(s)
}

func fullReport(date string) report.Report {
	return report.Report{
		Date: date, Headline: "盤前頭條", OverviewMD: "總覽內容", WatchMD: "- 觀察一\n- 觀察二",
		Calls: report.Calls{
			ShortBull: []report.CallEntry{{Symbol: "1001", Name: "短多股", Reason: "短多理由"}},
			ShortBear: []report.CallEntry{{Symbol: "1002", Name: "短空股", Reason: "短空理由"}},
			LongBull:  []report.CallEntry{{Symbol: "1003", Name: "長多股", Reason: "長多理由"}},
			LongBear:  []report.CallEntry{{Symbol: "1004", Name: "長空股", Reason: "長空理由"}},
		},
		Industries: []report.Industry{{
			Name: "科技",
			Events: []report.IndustryEvent{
				{Headline: "記憶體漲價改善上游產品組合", SummaryMD: "記憶體產業內容"},
				{Headline: "AI 追單推升封測產能利用率", SummaryMD: "封測產業內容"},
			},
			WatchMD: "- 產業觀察內容",
		}},
		StockNews: []report.StockNews{
			{Symbol: "1001", Name: "短多股", Call: report.CallShortBull, Headline: "擴產提前支撐短線交付", SummaryMD: "短多摘要", WatchMD: "- 短多觀察內容", Sources: []report.Source{{Title: "短多來源", URL: "https://example.com/1"}}},
			{Symbol: "1002", Name: "短空股", Call: report.CallShortBear, Headline: "成本上升壓縮本季毛利", SummaryMD: "短空摘要", WatchMD: "- 短空觀察內容", Sources: []report.Source{{Title: "短空來源", URL: "https://example.com/2"}}},
			{Symbol: "1003", Name: "長多股", Call: report.CallLongBull, Headline: "新訂單擴大長期成長能見度", SummaryMD: "長多摘要", WatchMD: "- 長多觀察內容", Sources: []report.Source{{Title: "長多來源", URL: "https://example.com/3"}}},
			{Symbol: "1004", Name: "長空股", Call: report.CallLongBear, Headline: "需求轉弱拖累長期利用率", SummaryMD: "長空摘要", WatchMD: "- 長空觀察內容", Sources: []report.Source{{Title: "長空來源", URL: "https://example.com/4"}}},
			{Symbol: "1005", Name: "中性股", Call: report.CallNone, Headline: "合作備忘錄尚待正式訂單確認", SummaryMD: "方向不明摘要", WatchMD: "- 中性觀察內容", Sources: []report.Source{{Title: "中性來源", URL: "https://example.com/5"}}},
		},
		GeneratedAt: date + "T07:50:00+08:00",
	}
}

func TestStockHeadlineRendersOnlyInIdentificationArea(t *testing.T) {
	_, app := setupSite(t)
	value := fullReport("2026-08-07")
	entry := newsEntry(app.renderStockNews(value.StockNews), "n-1001")
	bodyAt := strings.Index(entry, `<div class="news-body md">`)
	if bodyAt < 0 {
		t.Fatalf("news body missing: %s", entry)
	}
	identity, body := entry[:bodyAt], entry[bodyAt:]
	for _, want := range []string{"短多股", "1001", "擴產提前支撐短線交付", "短期看漲"} {
		if !strings.Contains(identity, want) {
			t.Errorf("identification area missing %q: %s", want, identity)
		}
	}
	if strings.Contains(body, "擴產提前支撐短線交付") {
		t.Errorf("stock headline leaked into body: %s", body)
	}
	// The stock and its tag share one row; the headline takes its own
	// full-width row beneath them, above the body.
	if stock, tag, headline := strings.Index(identity, "短多股"), strings.Index(identity, "短期看漲"), strings.Index(identity, "擴產提前支撐短線交付"); stock < 0 || tag <= stock || headline <= tag {
		t.Errorf("stock name, tag, and headline are out of order: %s", identity)
	}
	meta := identity[:strings.Index(identity, "</div><h3")]
	if strings.Contains(meta, "擴產提前支撐短線交付") {
		t.Errorf("headline must sit outside the stock row: %s", identity)
	}
}

func TestHeadlineStylesCreateHierarchyWithoutDecorativeBoxes(t *testing.T) {
	for _, want := range []string{
		`.event-headline{font-family:var(--serif);font-size:17px;font-weight:700`,
		`.news-headline{font-family:var(--serif);font-size:20px;font-weight:700`,
		`.industry-event{margin:0 0 22px}`,
	} {
		if !strings.Contains(styles, want) {
			t.Errorf("headline hierarchy style missing %q", want)
		}
	}
	for _, forbidden := range []string{".industry-event{border:", ".industry-event{box-shadow:", ".stock-headline{border:", ".stock-headline{box-shadow:"} {
		if strings.Contains(styles, forbidden) {
			t.Errorf("headline style adds forbidden decoration %q", forbidden)
		}
	}
}

func saveReport(t *testing.T, s *store.Store, value report.Report) {
	t.Helper()
	payload, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.UpsertReport(context.Background(), value, payload); err != nil {
		t.Fatal(err)
	}
}

func renderedHTML(t *testing.T, at *sy.AppTest) string {
	t.Helper()
	nodes := at.FindAll("html")
	if len(nodes) == 0 {
		t.Fatal("page rendered no html node")
	}
	var b strings.Builder
	for _, node := range nodes {
		value, _ := node.Props["html"].(string)
		b.WriteString(value)
	}
	return b.String()
}

func TestHomeMastheadAcceptsOffsetWithoutColon(t *testing.T) {
	s, app := setupSite(t)
	value := fullReport("2026-08-07")
	value.GeneratedAt = "2026-08-07T07:50:27+0800"
	saveReport(t, s, value)
	at := sy.NewAppTest(app.Home)
	at.Run()
	got := renderedHTML(t, at)
	if !strings.Contains(got, "07:50 更新") || strings.Contains(got, "+0800") {
		t.Fatalf("masthead generated_at not formatted: %s", got)
	}
}

func TestHomeEmptyAndLatestReportFixedSectionOrder(t *testing.T) {
	s, app := setupSite(t)
	at := sy.NewAppTest(app.Home)
	at.Run()
	if got := renderedHTML(t, at); !strings.Contains(got, "尚無報告") || !strings.Contains(got, Disclaimer) {
		t.Fatalf("empty page missing state or disclaimer")
	}

	saveReport(t, s, fullReport("2026-08-06"))
	latest := fullReport("2026-08-07")
	latest.Headline = "最新頭條"
	saveReport(t, s, latest)
	at.Run()
	got := renderedHTML(t, at)
	if !strings.Contains(got, "最新頭條") || !strings.Contains(got, "2026 年 8 月 7 日") || !strings.Contains(got, "07:50 更新") || strings.Contains(got, "開盤前 07:50 更新") {
		t.Fatalf("latest report masthead missing: %s", got)
	}
	sections := []string{`data-section="overview"`, `data-section="watch"`, `data-section="calls"`, `data-section="industries"`, `data-section="stock-news"`}
	last := -1
	for _, section := range sections {
		index := strings.Index(got, section)
		if index <= last {
			t.Fatalf("section %s index = %d after %d", section, index, last)
		}
		last = index
	}
}

func TestSharedVersionRefreshesOpenHome(t *testing.T) {
	s, app := setupSite(t)
	at := sy.NewAppTest(app.Home)
	at.Run()
	if !strings.Contains(renderedHTML(t, at), "尚無報告") {
		t.Fatal("initial empty state missing")
	}
	saveReport(t, s, fullReport("2026-08-07"))
	app.Notify()
	at.Run()
	if !strings.Contains(renderedHTML(t, at), "盤前頭條") {
		t.Fatal("report did not refresh after shared version notification")
	}
}

func TestCallsColorsContentAndNeutralNewsWithoutTag(t *testing.T) {
	s, app := setupSite(t)
	saveReport(t, s, fullReport("2026-08-07"))
	at := sy.NewAppTest(app.Home)
	at.Run()
	got := renderedHTML(t, at)
	for _, want := range []string{"短期看漲", "短期看跌", "長期看好・可留意", "長期看壞・不建議", "短多股", "1001", "短多理由", "科技", "記憶體產業內容", "封測產業內容", "短多來源"} {
		if !strings.Contains(got, want) {
			t.Errorf("rendered report missing %q", want)
		}
	}
	if !strings.Contains(got, `.call-col.up .stock{color:var(--up)}`) || !strings.Contains(got, `.call-col.down .stock{color:var(--down)}`) {
		t.Error("red-up/green-down styles missing")
	}
	assertBullishIsRedAndBearishIsGreen(t, got)
	assertCallsLandInMatchingColumns(t, got)
	assertStockNewsTags(t, got)
	neutralStart := strings.Index(got, `id="n-1005"`)
	neutralEnd := strings.Index(got[neutralStart:], `</article>`)
	neutral := got[neutralStart : neutralStart+neutralEnd]
	if strings.Contains(neutral, `class="tag`) || !strings.Contains(neutral, "方向不明摘要") {
		t.Fatalf("neutral entry has a tag or lacks summary: %s", neutral)
	}
}

func TestIndustryEventsRenderAsSeparateUnits(t *testing.T) {
	_, app := setupSite(t)
	value := fullReport("2026-08-07")
	got := app.renderIndustries(value.Industries)
	if count := strings.Count(got, `class="industry-event"`); count != 2 {
		t.Fatalf("industry event units = %d, want 2: %s", count, got)
	}

	for _, want := range []struct {
		headline string
		body     string
	}{
		{headline: "記憶體漲價改善上游產品組合", body: "記憶體產業內容"},
		{headline: "AI 追單推升封測產能利用率", body: "封測產業內容"},
	} {
		unit := industryEvent(got, want.headline)
		if unit == "" || !strings.Contains(unit, want.body) || strings.Index(unit, want.headline) > strings.Index(unit, want.body) {
			t.Errorf("event %q does not render above its own body %q: %s", want.headline, want.body, unit)
		}
	}
}

func industryEvent(got, headline string) string {
	headlineAt := strings.Index(got, headline)
	if headlineAt < 0 {
		return ""
	}
	start := strings.LastIndex(got[:headlineAt], `<div class="industry-event">`)
	if start < 0 {
		return ""
	}
	end := strings.Index(got[headlineAt:], `</details></div>`)
	if end < 0 {
		return ""
	}
	return got[start : headlineAt+end+len(`</details></div>`)]
}

func TestEntryWatchBlocksRenderAndLegacyReportsOmitThem(t *testing.T) {
	_, app := setupSite(t)
	current := fullReport("2026-08-07")
	got := app.renderReport(&current, navToHistory, "", "")
	if count := strings.Count(got, `class="entry-watch"`); count != 6 {
		t.Fatalf("entry watch blocks = %d, want 6", count)
	}
	industryStart := strings.Index(got, `<article class="ind-col" id="industry-0">`)
	if industryStart < 0 {
		t.Fatal("industry entry missing")
	}
	industryEnd := strings.Index(got[industryStart:], `</article>`)
	if industryEnd < 0 {
		t.Fatal("industry entry closing tag missing")
	}
	industry := got[industryStart : industryStart+industryEnd]
	if summary, label, watch := strings.Index(industry, "產業內容"), strings.Index(industry, "觀察重點"), strings.Index(industry, "產業觀察內容"); summary < 0 || label <= summary || watch <= label {
		t.Fatalf("industry watch is missing or out of order: %s", industry)
	}
	stock := newsEntry(got, "n-1001")
	if summary, label, watch := strings.Index(stock, "短多摘要"), strings.Index(stock, "觀察重點"), strings.Index(stock, "短多觀察內容"); summary < 0 || label <= summary || watch <= label {
		t.Fatalf("stock watch is missing or out of order: %s", stock)
	}

	legacy := fullReport("2026-08-06")
	legacy.Industries[0].WatchMD = " \t\n"
	for i := range legacy.StockNews {
		legacy.StockNews[i].WatchMD = ""
	}
	legacyHTML := app.renderReport(&legacy, navToHistory, "", "")
	if strings.Contains(legacyHTML, `class="entry-watch"`) || strings.Contains(legacyHTML, "觀察重點") {
		t.Fatalf("legacy report rendered an entry watch placeholder: %s", legacyHTML)
	}
}

func TestHistoryPagingOrderingAndHistoricalReport(t *testing.T) {
	s, app := setupSite(t)
	for day := 1; day <= 25; day++ {
		date := fmt.Sprintf("2026-07-%02d", day)
		r := fullReport(date)
		r.Headline = "頭條 " + date
		saveReport(t, s, r)
	}
	at := sy.NewAppTest(func() { app.HistoryPage(1, "") })
	at.Run()
	got := renderedHTML(t, at)
	if strings.Count(got, `class="hist-item"`) != 10 || strings.Index(got, "2026-07-25") > strings.Index(got, "2026-07-24") || !strings.Contains(got, `?page=3`) {
		t.Fatalf("history page 1 ordering or pagination incorrect")
	}

	page3 := sy.NewAppTest(func() { app.HistoryPage(3, "") })
	page3.Run()
	if got := renderedHTML(t, page3); strings.Count(got, `class="hist-item"`) != 5 || !strings.Contains(got, "2026-07-05") || !strings.Contains(got, "2026-07-01") {
		t.Fatalf("history page 3 incorrect")
	}

	historical := sy.NewAppTest(func() { app.HistoryPage(1, "2026-07-05") })
	historical.Run()
	got = renderedHTML(t, historical)
	if !strings.Contains(got, "頭條 2026-07-05") || !strings.Contains(got, `data-section="stock-news"`) || !strings.Contains(got, Disclaimer) {
		t.Fatalf("historical report did not use shared report layout")
	}
}

// A dated view older than the newest report must be visibly marked as
// historical and offer the way back home; the newest date must not be
// mislabeled as historical.
func TestHistoricalReportNoticeAndNavigation(t *testing.T) {
	s, app := setupSite(t)
	saveReport(t, s, fullReport("2026-07-05"))
	saveReport(t, s, fullReport("2026-07-25"))

	old := sy.NewAppTest(func() { app.HistoryPage(1, "2026-07-05") })
	old.Run()
	got := renderedHTML(t, old)
	noticeAt := strings.Index(got, `class="briefast archive-note"`)
	if noticeAt < 0 {
		t.Fatalf("historical report missing archive notice: %s", got)
	}
	notice := got[noticeAt:]
	if end := strings.Index(notice, `</div></div>`); end > 0 {
		notice = notice[:end]
	}
	for _, want := range []string{"歷史報告", "2026 年 7 月 5 日", "並非最新內容", `<a href="/">看最新報告`, `<a href="/history/">返回歷史列表`} {
		if !strings.Contains(notice, want) {
			t.Errorf("archive notice missing %q: %s", want, notice)
		}
	}
	if mainAt := strings.Index(got, `<main `); mainAt < 0 || noticeAt > mainAt {
		t.Errorf("archive notice must render above the report body")
	}
	if !strings.Contains(styles, `.archive-note{background:var(--band)}`) {
		t.Errorf("archive notice must use the dark band treatment for prominence")
	}
	if !strings.Contains(got, `class="nav-links"`) || !strings.Contains(got, `<a href="/">回首頁</a>`) || !strings.Contains(got, `<a href="/history/">歷史報告</a>`) {
		t.Errorf("historical view masthead lacks home and history navigation: %s", got)
	}
	if !strings.Contains(got, archiveStyles) || !strings.Contains(got, `--paper:#E4E0D9`) || !strings.Contains(got, `--paper:#282623`) {
		t.Errorf("historical view missing archive paper override for both themes")
	}

	newest := sy.NewAppTest(func() { app.HistoryPage(1, "2026-07-25") })
	newest.Run()
	if got := renderedHTML(t, newest); strings.Contains(got, `class="briefast archive-note"`) || strings.Contains(got, "並非最新內容") {
		t.Fatalf("newest report opened from history must not carry the historical notice")
	} else if !strings.Contains(got, archiveStyles) {
		t.Fatalf("newest report opened from history must still use the history-section archive background")
	}

	missing := sy.NewAppTest(func() { app.HistoryPage(1, "2026-07-06") })
	missing.Run()
	got = renderedHTML(t, missing)
	if !strings.Contains(got, "找不到這份報告") || !strings.Contains(got, `<a href="/">回首頁</a>`) || !strings.Contains(got, `href="/history/"`) {
		t.Fatalf("not-found state lacks home and history links: %s", got)
	}
	if !strings.Contains(got, archiveStyles) {
		t.Fatalf("not-found state must use the history-section archive background")
	}

	list := sy.NewAppTest(func() { app.HistoryPage(1, "") })
	list.Run()
	if !strings.Contains(renderedHTML(t, list), archiveStyles) {
		t.Fatalf("history list must use the history-section archive background")
	}

	home := sy.NewAppTest(app.Home)
	home.Run()
	if strings.Contains(renderedHTML(t, home), archiveStyles) {
		t.Fatalf("homepage must not use the archive background")
	}
}

// Taiwan market convention: bullish is red, bearish is green, in both themes.
// Asserting on the hue keeps a token swap from silently inverting the meaning.
func assertBullishIsRedAndBearishIsGreen(t *testing.T, got string) {
	t.Helper()
	for _, token := range []struct {
		name    string
		wantHue string
	}{{"--up", "red"}, {"--down", "green"}} {
		for _, value := range cssTokenValues(got, token.name) {
			if hue := dominantHue(value); hue != token.wantHue {
				t.Errorf("%s = %s reads as %s, want %s", token.name, value, hue, token.wantHue)
			}
		}
	}
}

// cssTokenValues collects every declared value of a custom property, so both the
// light and the dark theme block are checked.
func cssTokenValues(css, name string) []string {
	var values []string
	for _, chunk := range strings.Split(css, name+":")[1:] {
		end := strings.IndexAny(chunk, ";}")
		if end > 0 {
			values = append(values, strings.TrimSpace(chunk[:end]))
		}
	}
	return values
}

func dominantHue(hex string) string {
	if len(hex) != 7 || hex[0] != '#' {
		return "unparsed:" + hex
	}
	var rgb [3]int64
	for i := range rgb {
		v, err := strconv.ParseInt(hex[1+i*2:3+i*2], 16, 32)
		if err != nil {
			return "unparsed:" + hex
		}
		rgb[i] = v
	}
	switch {
	case rgb[0] > rgb[1]:
		return "red"
	case rgb[1] > rgb[0]:
		return "green"
	default:
		return "neutral"
	}
}

// Every call must render inside the column matching its direction, so swapping
// two lists cannot pass unnoticed.
func assertCallsLandInMatchingColumns(t *testing.T, got string) {
	t.Helper()
	columns := map[string]string{}
	for _, chunk := range strings.Split(got, `<div class="call-col `)[1:] {
		class, rest, ok := strings.Cut(chunk, `"`)
		if !ok {
			continue
		}
		title, _, _ := strings.Cut(rest[strings.Index(rest, "</span>")+len("</span>"):], "<span")
		columns[title] = class + "|" + rest
	}
	for _, want := range []struct{ title, class, stock string }{
		{"短期看漲", "up", "短多股"},
		{"短期看跌", "down", "短空股"},
		{"長期看好・可留意", "up", "長多股"},
		{"長期看壞・不建議", "down", "長空股"},
	} {
		column, ok := columns[want.title]
		if !ok {
			t.Errorf("column %q missing", want.title)
			continue
		}
		class, body, _ := strings.Cut(column, "|")
		if class != want.class {
			t.Errorf("column %q has class %q, want %q", want.title, class, want.class)
		}
		if !strings.Contains(body, want.stock) {
			t.Errorf("column %q does not contain %q", want.title, want.stock)
		}
	}
}

// Each detail entry carries the tag for its own call, with the colour class that
// matches the direction.
func assertStockNewsTags(t *testing.T, got string) {
	t.Helper()
	for _, want := range []struct{ id, class, label string }{
		{"n-1001", "up", "短期看漲"},
		{"n-1002", "down", "短期看跌"},
		{"n-1003", "up", "長期看好"},
		{"n-1004", "down", "長期看壞"},
	} {
		entry := newsEntry(got, want.id)
		if entry == "" {
			t.Errorf("news entry %s missing", want.id)
			continue
		}
		wantTag := `<span class="tag ` + want.class + `">`
		if !strings.Contains(entry, wantTag) {
			t.Errorf("news entry %s missing tag %s", want.id, wantTag)
		}
		if !strings.Contains(entry, want.label) {
			t.Errorf("news entry %s missing label %q", want.id, want.label)
		}
	}
}

func newsEntry(got, id string) string {
	start := strings.Index(got, `id="`+id+`"`)
	if start < 0 {
		return ""
	}
	end := strings.Index(got[start:], `</article>`)
	if end < 0 {
		return ""
	}
	return got[start : start+end]
}

func chipsFixture() *report.Chips {
	margin, short := int64(-18270), int64(9056)
	return &report.Chips{
		Date:       "2026-08-06",
		ForeignNet: 54758664, TrustNet: -15000, DealerNet: 2063215, TotalNet: 56806879,
		MarginChange: &margin, ShortChange: &short,
	}
}

func TestChipBlockRendersScaledBarsAndSummary(t *testing.T) {
	_, app := setupSite(t)
	value := fullReport("2026-08-07")
	value.StockNews[0].Chips = chipsFixture()
	entry := newsEntry(app.renderStockNews(value.StockNews), "n-1001")

	if !strings.Contains(entry, "前一交易日籌碼") {
		t.Fatalf("chip block missing: %s", entry)
	}
	for _, want := range []string{
		`<span class="chip-name">外資</span>`,
		`<span class="chip-bar up" style="width:100.00%"></span>`,
		`<span class="chip-name">投信</span>`,
		`<span class="chip-bar down" style="width:0.03%"></span>`,
		`<span class="chip-name">自營商</span>`,
		`<span class="chip-bar up" style="width:3.77%"></span>`,
		"+54,759 張", "-15 張", "+2,063 張",
		`<span class="chips-item">三大法人 +56,807 張</span>`,
		`<span class="chips-item">融資 -18,270 張</span>`,
		`<span class="chips-item">融券 +9,056 張</span>`,
		`<span class="chips-label">前一交易日籌碼<span class="chips-date">台股 2026/8/6（四）</span></span>`,
	} {
		if !strings.Contains(entry, want) {
			t.Errorf("chip block missing %q: %s", want, entry)
		}
	}
	if watch, chips, srcs := strings.Index(entry, "短多觀察內容"), strings.Index(entry, "前一交易日籌碼"), strings.Index(entry, `class="srcs"`); watch < 0 || chips <= watch || srcs <= chips {
		t.Errorf("chip block is out of order (watch=%d chips=%d srcs=%d): %s", watch, chips, srcs, entry)
	}
}

func TestChipBarsUseBullishRedAndBearishGreen(t *testing.T) {
	if !strings.Contains(styles, `.chip-bar.up{background:var(--up)}`) || !strings.Contains(styles, `.chip-bar.down{background:var(--down)}`) {
		t.Fatalf("chip bars do not bind to the direction tokens")
	}
	if !strings.Contains(styles, `.chip-val.up{color:var(--up)}`) || !strings.Contains(styles, `.chip-val.down{color:var(--down)}`) {
		t.Fatalf("chip values do not bind to the direction tokens")
	}
	if !strings.Contains(styles, `.chip-val.flat{color:var(--ink-soft)}`) {
		t.Fatalf("a flat day is coloured as a direction")
	}
	assertBullishIsRedAndBearishIsGreen(t, styles)
	assertBullishIsRedAndBearishIsGreen(t, styles+archiveStyles)
}

func TestChipBlockOmitsMissingMarginAndZeroNetRows(t *testing.T) {
	_, app := setupSite(t)
	value := fullReport("2026-08-07")
	chips := chipsFixture()
	chips.MarginChange, chips.ShortChange = nil, nil
	chips.TrustNet = 0
	value.StockNews[0].Chips = chips
	entry := newsEntry(app.renderStockNews(value.StockNews), "n-1001")

	if strings.Contains(entry, "融資") || strings.Contains(entry, "融券") {
		t.Errorf("absent margin fields rendered a placeholder: %s", entry)
	}
	if !strings.Contains(entry, `<span class="chip-bar flat" style="width:0.00%"></span>`) || !strings.Contains(entry, `<span class="chip-val flat">+0 張</span>`) {
		t.Errorf("zero net row is not rendered as a neutral zero-width bar: %s", entry)
	}
	if !strings.Contains(entry, "三大法人 +56,807 張") || !strings.Contains(entry, "台股 2026/8/6（四）") {
		t.Errorf("summary line lost the total or the data date: %s", entry)
	}
}

// 2026-12-25 台股休市，12/28（一）的晨報用的是 12/24（四）的籌碼。日期要帶星期，
// 讀者才看得出這是休市前最後一個交易日，不是漏抓或過期的資料。
func TestChipBlockAfterHolidayNamesTheLastTradingDay(t *testing.T) {
	_, app := setupSite(t)
	value := fullReport("2026-12-28")
	value.StockNews[0].Chips = chipsFixture()
	value.StockNews[0].Chips.Date = "2026-12-24"
	entry := newsEntry(app.renderStockNews(value.StockNews), "n-1001")

	if !strings.Contains(entry, `前一交易日籌碼<span class="chips-date">台股 2026/12/24（四）</span>`) {
		t.Errorf("chip block does not name the last trading day: %s", entry)
	}
}

func TestLegacyEntriesRenderNoChipBlock(t *testing.T) {
	_, app := setupSite(t)
	legacy := fullReport("2026-08-07")
	got := app.renderReport(&legacy, navToHistory, "", "")
	if strings.Contains(got, "籌碼") || strings.Contains(got, `class="chips"`) {
		t.Fatalf("report without chips rendered a chip block: %s", got)
	}
}

// 廣告版位位於個股多空判斷與產業新聞摘要之間——全頁唯一的閱讀斷點。
func TestReportPageCarriesAdSlotBetweenCallsAndIndustries(t *testing.T) {
	s, app := setupSite(t)
	saveReport(t, s, fullReport("2026-08-07"))
	at := sy.NewAppTest(app.Home)
	at.Run()
	got := renderedHTML(t, at)

	for _, want := range []string{adMountID, `data-section="ad"`, "廣告"} {
		if !strings.Contains(got, want) {
			t.Errorf("report page missing %q", want)
		}
	}

	calls := strings.Index(got, `data-section="calls"`)
	slot := strings.Index(got, `data-section="ad"`)
	industries := strings.Index(got, `data-section="industries"`)
	if !(calls < slot && slot < industries) {
		t.Errorf("ad slot misplaced: calls=%d slot=%d industries=%d", calls, slot, industries)
	}
}

func TestPagesWithoutAReportCarryNoAdSlot(t *testing.T) {
	s, app := setupSite(t)

	waiting := sy.NewAppTest(app.Home)
	waiting.Run()
	if strings.Contains(renderedHTML(t, waiting), adMountID) {
		t.Error("waiting-for-report home page must not carry the ad slot")
	}

	saveReport(t, s, fullReport("2026-08-07"))

	listing := sy.NewAppTest(func() { app.HistoryPage(1, "") })
	listing.Run()
	if strings.Contains(renderedHTML(t, listing), adMountID) {
		t.Error("history listing must not carry the ad slot")
	}

	missing := sy.NewAppTest(func() { app.HistoryPage(1, "1999-01-01") })
	missing.Run()
	if strings.Contains(renderedHTML(t, missing), adMountID) {
		t.Error("missing-report page must not carry the ad slot")
	}
}

func TestMarketOutlookRendersOnHomeAndHistory(t *testing.T) {
	s, app := setupSite(t)
	value := fullReport("2026-08-07")
	trajectory := "開盤可能偏高，盤中若權值股續強則延續；若轉弱則回吐，尾盤觀察是否守穩。"
	value.MarketOutlook = &report.MarketOutlook{Direction: report.MarketUp, SummaryMD: "**新聞**與前一交易日籌碼偏多，仍須留意法說。", TrajectoryMD: &trajectory,
		TrajectoryChart: &report.MarketTrajectoryChart{Open: "above", Midday: "near", Close: "above"}}
	saveReport(t, s, value)
	for name, page := range map[string]func(){
		"home":    app.Home,
		"history": func() { app.HistoryPage(1, value.Date) },
	} {
		t.Run(name, func(t *testing.T) {
			at := sy.NewAppTest(page)
			at.Run()
			got := renderedHTML(t, at)
			for _, want := range []string{"今日大盤走勢預測", `class="market-direction up">偏多`, "預期走勢示意", `points="50,12 150,40 250,12"`, "開盤預期在前收上方", "盤中預期在前收附近", "尾盤預期在前收上方", "情境示意・相對前收，非點位或漲跌幅", "預期走法", "開盤可能偏高", "盤中若權值股續強", "尾盤觀察", "判斷依據", `<strong>新聞</strong>`, "前一交易日籌碼偏多"} {
				if !strings.Contains(got, want) {
					t.Errorf("missing %q", want)
				}
			}
			if !(strings.Index(got, "總覽內容") < strings.Index(got, "今日大盤走勢預測") && strings.Index(got, "今日大盤走勢預測") < strings.Index(got, "預期走勢示意") && strings.Index(got, "預期走勢示意") < strings.Index(got, "預期走法") && strings.Index(got, "預期走法") < strings.Index(got, "判斷依據")) {
				t.Error("overview, outlook, chart, trajectory, and explanation are out of order")
			}
		})
	}
}

func TestMarketOutlookDirectionStylesAndLegacyOmission(t *testing.T) {
	_, app := setupSite(t)
	value := fullReport("2026-08-07")
	for _, test := range []struct{ direction, label, tone string }{
		{report.MarketDown, "偏空", "down"},
		{report.MarketRange, "震盪", "neutral"},
		{report.MarketUncertain, "無法判斷", "neutral"},
	} {
		value.MarketOutlook = &report.MarketOutlook{Direction: test.direction, SummaryMD: "理由"}
		got := app.renderReport(&value, navToHistory, "", "")
		want := `class="market-direction ` + test.tone + `">` + test.label
		if !strings.Contains(got, want) {
			t.Errorf("direction %s: missing %q", test.direction, want)
		}
		if strings.Contains(got, "預期走法") || strings.Contains(got, "預期走勢示意") || strings.Contains(got, "market-chart") {
			t.Errorf("legacy outlook rendered trajectory or chart for %s", test.direction)
		}
	}
	path := "開盤偏低，盤中偏低，尾盤收在前收下方。"
	value.MarketOutlook = &report.MarketOutlook{Direction: report.MarketDown, SummaryMD: "理由", TrajectoryMD: &path,
		TrajectoryChart: &report.MarketTrajectoryChart{Open: "below", Midday: "below", Close: "below"}}
	if got := app.renderReport(&value, navToHistory, "", ""); !strings.Contains(got, `class="market-chart-dot market-chart-end down"`) || !strings.Contains(got, `points="50,68 150,68 250,68"`) {
		t.Error("bearish chart must end green and below the prior close")
	}
	value.MarketOutlook.TrajectoryChart = nil
	if got := app.renderReport(&value, navToHistory, "", ""); !strings.Contains(got, "預期走法") || strings.Contains(got, "預期走勢示意") {
		t.Error("legacy trajectory text must render without an empty chart")
	}
	value.MarketOutlook = nil
	if got := app.renderReport(&value, navToHistory, "", ""); strings.Contains(got, "market-outlook") || strings.Contains(got, "今日大盤走勢預測") {
		t.Errorf("legacy report rendered outlook block")
	}
	if !strings.Contains(styles, ".market-direction.up{color:var(--up)}") || !strings.Contains(styles, ".market-direction.down{color:var(--down)}") {
		t.Error("outlook direction colors must follow Taiwan market convention")
	}
}

func TestMarketOutlookOpeningAndClosingWithoutIntradayPath(t *testing.T) {
	for _, test := range []struct{ name, direction, label, summary string }{
		{"both", report.MarketUp, "偏多", "開盤可能高於前收，依據為夜盤與美股同向。收盤偏多，依據為權值股消息及前一交易日籌碼，需留意權值股是否轉弱。"},
		{"opening-only", report.MarketUncertain, "無法判斷", "夜盤支持開盤可能低於前收。收盤訊號相互抵消，尚無可靠方向，觀察權值股表現。"},
		{"closing-only", report.MarketDown, "偏空", "開盤傾向尚不明朗。收盤偏空，依據為權值股負面消息，觀察後續澄清。"},
		{"neither", report.MarketUncertain, "無法判斷", "開盤與收盤皆因訊號分歧而無法可靠判斷，觀察權值股表現。"},
	} {
		t.Run(test.name, func(t *testing.T) {
			s, app := setupSite(t)
			value := fullReport("2026-08-07")
			value.MarketOutlook = &report.MarketOutlook{Direction: test.direction, SummaryMD: test.summary}
			saveReport(t, s, value)
			for name, page := range map[string]func(){"home": app.Home, "history": func() { app.HistoryPage(1, value.Date) }} {
				t.Run(name, func(t *testing.T) {
					at := sy.NewAppTest(page)
					at.Run()
					got := renderedHTML(t, at)
					for _, want := range []string{"今日大盤走勢預測", test.label, "判斷依據", test.summary} {
						if !strings.Contains(got, want) {
							t.Errorf("missing %q", want)
						}
					}
					for _, unwanted := range []string{"預期走法", "預期走勢示意", `class="market-chart"`, "盤中路徑"} {
						if strings.Contains(got, unwanted) {
							t.Errorf("unexpected intraday path: %q", unwanted)
						}
					}
				})
			}
		})
	}
}

func TestPoliticsSectionPlacementContentAndLegacyOmission(t *testing.T) {
	s, app := setupSite(t)
	value := fullReport("2026-08-07")
	value.Politics = []report.PoliticalEvent{{
		Headline:  "參議院聽證點名晶片走私",
		SummaryMD: "執行長在聽證會表態，尚未有新管制。",
		ImpactMD:  "- AI 伺服器供應鏈可能面臨更嚴的出貨審查",
		Sources:   []report.Source{{Title: "聽證會報導", URL: "https://example.com/hearing"}},
	}}
	saveReport(t, s, value)
	for name, page := range map[string]func(){"home": app.Home, "history": func() { app.HistoryPage(1, value.Date) }} {
		t.Run(name, func(t *testing.T) {
			at := sy.NewAppTest(page)
			at.Run()
			got := renderedHTML(t, at)
			for _, want := range []string{"政治與政策", "參議院聽證點名晶片走私", "執行長在聽證會表態", "可能影響", "AI 伺服器供應鏈可能面臨更嚴的出貨審查", `href="https://example.com/hearing"`} {
				if !strings.Contains(got, want) {
					t.Errorf("missing %q", want)
				}
			}
			watch, politics, calls := strings.Index(got, `data-section="watch"`), strings.Index(got, `data-section="politics"`), strings.Index(got, `data-section="calls"`)
			if !(watch < politics && politics < calls) {
				t.Errorf("politics section at %d, want between watch %d and calls %d", politics, watch, calls)
			}
		})
	}

	value.Politics = []report.PoliticalEvent{}
	if got := app.renderReport(&value, navToHistory, "", ""); !strings.Contains(got, `data-section="politics"`) || !strings.Contains(got, `<p class="no-call">今日無重大政治與政策事件。</p>`) {
		t.Error("empty politics list must render the section with its empty-state line")
	}
	value.Politics = nil
	if got := app.renderReport(&value, navToHistory, "", ""); strings.Contains(got, `data-section="politics"`) || strings.Contains(got, "政治與政策") {
		t.Error("legacy report without politics must not render the section")
	}
}

// News entries stack the title row above the body instead of splitting them
// into two columns, at every width.
func TestNewsEntriesStackTitleAboveBody(t *testing.T) {
	if !strings.Contains(styles, `.news-entry{padding:24px 0;border-bottom:1px solid var(--rule)}`) {
		t.Error("news entry must be a single stacked block")
	}
	if strings.Contains(styles, `.news-entry{display:grid`) || strings.Contains(styles, `.news-entry{grid-template-columns`) {
		t.Error("news entry must not split title and body into columns")
	}
}

func TestMarketOutlookSitsInSideColumnAboveWatch(t *testing.T) {
	_, app := setupSite(t)
	value := fullReport("2026-08-07")
	value.MarketOutlook = &report.MarketOutlook{Direction: report.MarketUp, SummaryMD: "- 開盤可能偏高"}
	got := app.renderReport(&value, navToHistory, "", "")
	mainEnd := strings.Index(got, `</article><aside class="lead-side">`)
	outlook := strings.Index(got, `data-section="outlook"`)
	watch := strings.Index(got, `data-section="watch"`)
	if mainEnd < 0 || !(mainEnd < outlook && outlook < watch) {
		t.Errorf("outlook must open the side column above today's watch: main end %d, outlook %d, watch %d", mainEnd, outlook, watch)
	}
	if !strings.Contains(got, `<h2>今日大盤走勢預測</h2>`) || !strings.Contains(styles, `.market-outlook h2,.watch h2{`) {
		t.Error("outlook heading must use the same heading style as today's watch")
	}
}

func TestTrendInsightsSection(t *testing.T) {
	s, app := setupSite(t)
	value := fullReport("2026-08-07")
	value.Trends = &report.TrendInsights{LookbackFrom: "2026-07-24", LookbackTo: "2026-08-06", ReportCount: 10, Items: []report.TrendInsight{
		{Kind: report.TrendOutlook, Title: "記憶體漲價可能延續到下季", DetailMD: "若下次合約價仍漲則延續"},
		{Kind: report.TrendPersistent, Title: "外資連續賣超權值股", DetailMD: "最近 10 個交易日有 7 天提到"},
		{Kind: report.TrendDelayed, Title: "關稅新制下週生效", DetailMD: "7/30 公布，8/11 生效"},
	}}
	saveReport(t, s, value)
	for name, page := range map[string]func(){"home": app.Home, "history": func() { app.HistoryPage(1, value.Date) }} {
		t.Run(name, func(t *testing.T) {
			at := sy.NewAppTest(page)
			at.Run()
			got := renderedHTML(t, at)
			for _, want := range []string{"近期趨勢洞察", "整理最近 10 個交易日（7/24 到 8/6）", "持續趨勢", "延後發酵", "延續或轉折預估", "外資連續賣超權值股", "最近 10 個交易日有 7 天提到"} {
				if !strings.Contains(got, want) {
					t.Errorf("missing %q", want)
				}
			}
			if strings.Contains(got, "隱含趨勢") {
				t.Error("a kind without items must not render its heading")
			}
			persistent, delayed, outlook := strings.Index(got, "持續趨勢"), strings.Index(got, "延後發酵"), strings.Index(got, "延續或轉折預估")
			if !(persistent < delayed && delayed < outlook) {
				t.Error("trend groups must follow the fixed kind order")
			}
			watch, trends, calls := strings.Index(got, `data-section="watch"`), strings.Index(got, `data-section="trends"`), strings.Index(got, `data-section="calls"`)
			if !(watch < trends && trends < calls) {
				t.Errorf("trends section at %d, want between watch %d and calls %d", trends, watch, calls)
			}
		})
	}
	value.Trends = nil
	if got := app.renderReport(&value, navToHistory, "", ""); strings.Contains(got, `data-section="trends"`) || strings.Contains(got, "近期趨勢洞察") {
		t.Error("report without trends must not render the section")
	}
}

// Fixed outlook headings render on their own line with the text beneath.
func TestMarketOutlookLabelsBecomeHeadings(t *testing.T) {
	_, app := setupSite(t)
	value := fullReport("2026-08-07")
	value.MarketOutlook = &report.MarketOutlook{Direction: report.MarketUp, SummaryMD: "- 開盤：可能開高。\n- 收盤：偏多，外資買超。\n- 近期趨勢：推升，題材連兩週發酵。\n- 看法可能改變：大型股走弱就沒有明顯方向。"}
	got := app.renderReport(&value, navToHistory, "", "")
	for _, want := range []string{
		`<h3 class="outlook-point-label">開盤</h3><div class="md"><p>可能開高。</p>`,
		`<h3 class="outlook-point-label">收盤</h3>`,
		`<h3 class="outlook-point-label">近期趨勢</h3><div class="md"><p>推升，題材連兩週發酵。</p>`,
		`<h3 class="outlook-point-label">看法可能改變</h3><div class="md"><p>大型股走弱就沒有明顯方向。</p>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(got, "開盤：") || strings.Contains(got, "<li>") && strings.Contains(got, "可能開高") && strings.Contains(got, "<li>可能開高") {
		t.Error("label must not stay inline with a colon")
	}

	value.MarketOutlook.SummaryMD = "開盤可能偏高，收盤偏多。"
	if got := app.renderReport(&value, navToHistory, "", ""); !strings.Contains(got, "判斷依據") || strings.Contains(got, "outlook-point") {
		t.Error("free-form summaries keep the single explanation block")
	}
}
