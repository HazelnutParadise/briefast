package site

import (
	"bytes"
	"context"
	"fmt"
	"html"
	"math"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/HazelnutParadise/briefast/internal/report"
	"github.com/HazelnutParadise/briefast/internal/store"
	sy "github.com/HazelnutParadise/syralit"
	"github.com/yuin/goldmark"
)

// 廣告版位。掛載點寫在版面標記裡，loader script 另由 sy.Embed 承載——sy.HTML
// 以 innerHTML 插入內容，其中的 script 依規範不會執行。版位夾在當日結論與佐證
// 細節之間，是全頁唯一的閱讀斷點。第三方渲染的內容外觀不受本專案控制，因此以
// 規線與標示界定邊界，不讓它混進內文。
const adMountID = "div-onead-draft"

const adSlot = `<section class="section ad" data-section="ad">` +
	`<div class="ad-label">廣告</div>` +
	`<div class="ad-mount" id="` + adMountID + `"></div>` +
	`</section>`

// adScript 是廣告服務的 loader，交給 sy.Embed 在主文件執行。
const adScript = `<script type="text/javascript">
  var custom_call = function (params) {
      if (params.hasAd) {
        console.log('TD has AD')
      } else {
        console.log('TD AD Empty')
      }
    }
  ONEAD_TEXT = {};
  ONEAD_TEXT.pub = {};
  ONEAD_TEXT.pub.uid = "2000662";
  ONEAD_TEXT.pub.slotobj = document.getElementById("` + adMountID + `");
  ONEAD_TEXT.pub.player_mode = "text-drive";
  ONEAD_TEXT.pub.queryAdCallback = custom_call;
  window.ONEAD_text_pubs = window.ONEAD_text_pubs || [];
  ONEAD_text_pubs.push(ONEAD_TEXT);
</script>
<script src="https://ad-specs.guoshipartners.com/static/js/ad-serv.min.js"></script>`

const Disclaimer = "本報告由 AI 自動彙整公開新聞產生，多空判斷為模型觀點，僅供參考，不構成任何投資建議。投資人應自行判斷並承擔風險。"

type Site struct {
	store   *store.Store
	version *sy.SharedVar[int]
	md      goldmark.Markdown
	// now decides "today" for the upcoming-conferences cut-off; tests pin it.
	now func() time.Time
}

func New(s *store.Store) *Site {
	return &Site{
		store:   s,
		version: sy.Shared("briefast-report-version", 0),
		md:      goldmark.New(),
		now:     time.Now,
	}
}

func (s *Site) Notify() {
	s.version.Update(func(value int) int { return value + 1 })
}

func (s *Site) Home() {
	s.pageConfig()
	_ = s.version.Get()
	r, err := s.store.LatestReport(context.Background())
	if err == store.ErrNotFound {
		sy.HTML(styles + masthead(dateLineWaiting, navToHistory) + `<main class="briefast shell empty"><h2>尚無報告</h2><p>每日報告發布後會顯示於此。</p></main>` + footer())
		return
	}
	if err != nil {
		sy.Error("無法載入報告")
		return
	}
	// 影片要能撐過報告更新，必須是獨立節點，所以首頁的報告在它前後各放一段。
	sy.HTML(styles + masthead(reportDateLine(r), navToHistory) + `<main class="briefast shell">` + s.renderFront(r) + `</main>`)
	s.embedChannelVideo()
	sy.HTML(`<div class="briefast shell">` + s.renderBody(r, s.renderConferences()) + `</div>` + footer())
	s.embedAd()
}

// embedAd 以固定 key 掛載 loader：日期切換是整頁導航，會自然重新初始化；而背景
// 推送新報告觸發的重新渲染會重用節點、不重跑 script，不虛增曝光。
func (s *Site) embedAd() {
	sy.Embed(adScript, sy.Key("article-ad"))
}

func (s *Site) History() {
	page, _ := strconv.Atoi(sy.QueryParam("page"))
	if page < 1 {
		page = 1
	}
	s.HistoryPage(page, sy.QueryParam("date"))
}

func (s *Site) HistoryPage(page int, date string) {
	s.pageConfig()
	_ = s.version.Get()
	if date != "" {
		r, err := s.store.ReportByDate(context.Background(), date)
		if err == store.ErrNotFound {
			sy.HTML(styles + archiveStyles + masthead(dateLineArchive, navArchiveView) + `<main class="briefast shell empty"><h2>找不到這份報告</h2><p><a href="/">回首頁</a><a class="gap" href="/history/">返回歷史報告</a></p></main>` + footer())
			return
		}
		if err != nil {
			sy.Error("無法載入歷史報告")
			return
		}
		notice := ""
		if latestDate, lerr := s.store.LatestReportDate(context.Background()); lerr == nil && r.Date < latestDate {
			notice = archiveNotice(r.Date)
		}
		sy.HTML(styles + archiveStyles + s.renderReport(r, navArchiveView, notice, "") + footer())
		s.embedAd()
		return
	}

	rows, err := s.store.ListReports(context.Background(), page, 10)
	if err != nil {
		sy.Error("無法載入歷史報告")
		return
	}
	count, err := s.store.CountReports(context.Background())
	if err != nil {
		sy.Error("無法載入歷史報告")
		return
	}
	sy.HTML(styles + archiveStyles + masthead(dateLineArchive, navToHome) + renderHistory(rows, page, count) + footer())
}

func (s *Site) pageConfig() {
	// 標題由 internal/seo 的 DocumentFunc 在第一個回應就寫好，這裡不再設定，
	// 否則連線後會被固定站名覆蓋掉。
	sy.SetPageConfig(
		sy.PageLayout("wide"),
		sy.InitialSidebarState("collapsed"),
	)
}

// renderReport lays out the five fixed sections; conferences, when non-empty,
// slots in after the calls and before the advertisement on the homepage only.
func (s *Site) renderReport(r *report.Report, nav, notice, conferences string) string {
	var b strings.Builder
	b.WriteString(masthead(reportDateLine(r), nav))
	b.WriteString(notice)
	b.WriteString(`<main class="briefast shell">`)
	b.WriteString(s.renderFront(r))
	b.WriteString(s.renderBody(r, conferences))
	b.WriteString(`</main>`)
	return b.String()
}

// renderFront is the day's conclusion: the lead and the recent trends.
func (s *Site) renderFront(r *report.Report) string {
	var b strings.Builder
	b.WriteString(`<section class="lead">`)
	b.WriteString(`<article class="lead-main" data-section="overview"><p class="kicker">盤前總覽</p><h2 class="headline">`)
	b.WriteString(html.EscapeString(r.Headline))
	b.WriteString(`</h2>`)
	b.WriteString(renderEditionGuide(r.Industries))
	b.WriteString(s.renderOverview(r.OverviewMD))
	b.WriteString(`</article>`)
	b.WriteString(`<aside class="lead-side">`)
	b.WriteString(s.renderMarketOutlook(r.MarketOutlook))
	b.WriteString(`<div class="watch side-block" data-section="watch"><h2>今日觀察</h2><div class="md">`)
	b.WriteString(s.markdown(r.WatchMD))
	b.WriteString(`</div></div></aside></section>`)
	b.WriteString(s.renderTrends(r.Trends))
	return b.String()
}

// renderBody is everything after the front, from politics to stock news.
func (s *Site) renderBody(r *report.Report, conferences string) string {
	var b strings.Builder
	b.WriteString(s.renderPolitics(r.Politics))
	b.WriteString(renderCalls(r.Calls))
	b.WriteString(conferences)
	b.WriteString(adSlot)
	b.WriteString(s.renderIndustries(r.Industries))
	b.WriteString(s.renderStockNews(r.StockNews))
	return b.String()
}

// renderOverview emits the overview disclosure twice, open for landscape
// screens and collapsed for portrait ones; CSS shows the one that fits. The
// server cannot see the orientation, and a script setting `open` would be
// undone whenever a live update replaces this markup.
func (s *Site) renderOverview(overview string) string {
	body := `<summary>閱讀盤前總覽</summary><div class="standfirst md">` + s.markdown(overview) + `</div></details>`
	return `<details class="overview-details overview-landscape" open>` + body +
		`<details class="overview-details overview-portrait">` + body
}

func (s *Site) renderMarketOutlook(outlook *report.MarketOutlook) string {
	if outlook == nil {
		return ""
	}
	label, tone := "無法判斷", "neutral"
	switch outlook.Direction {
	case report.MarketUp:
		label, tone = "偏多", "up"
	case report.MarketDown:
		label, tone = "偏空", "down"
	case report.MarketRange:
		label = "震盪"
	}
	var b strings.Builder
	b.WriteString(`<div class="market-outlook side-block" data-section="outlook"><h2>今日大盤走勢預測</h2><strong class="market-direction ` + tone + `">` + label + `</strong>`)
	if outlook.TrajectoryChart != nil {
		b.WriteString(renderMarketTrajectoryChart(outlook.TrajectoryChart, tone))
	}
	if outlook.TrajectoryMD != nil && strings.TrimSpace(*outlook.TrajectoryMD) != "" {
		b.WriteString(`<div class="market-outlook-path"><span class="market-outlook-label">預期走法</span><div class="market-outlook-path-body md">`)
		b.WriteString(s.markdown(*outlook.TrajectoryMD))
		b.WriteString(`</div></div>`)
	}
	if points, ok := outlookPoints(outlook.SummaryMD); ok {
		b.WriteString(`<div class="market-outlook-reason outlook-points">`)
		for _, point := range points {
			b.WriteString(`<div class="outlook-point"><h3 class="outlook-point-label">` + html.EscapeString(point.label) + `</h3><div class="md">` + s.markdown(point.body) + `</div></div>`)
		}
		b.WriteString(`</div></div>`)
		return b.String()
	}
	b.WriteString(`<div class="market-outlook-reason"><span class="market-outlook-label">判斷依據</span><div class="md">`)
	b.WriteString(s.markdown(outlook.SummaryMD))
	b.WriteString(`</div></div></div>`)
	return b.String()
}

// outlookLabels are the fixed headings the guide asks the market outlook to
// use. When every line of the summary opens with one of them, the page shows
// each heading on its own line with its text beneath, instead of a list of
// "heading：text" items.
var outlookLabels = []string{"開盤", "收盤", "近期趨勢", "政治面", "要小心", "看法可能改變"}

type outlookPoint struct{ label, body string }

func outlookPoints(summary string) ([]outlookPoint, bool) {
	var points []outlookPoint
	for _, line := range strings.Split(strings.TrimSpace(summary), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		line = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(line, "- "), "* "))
		matched := false
		for _, label := range outlookLabels {
			if rest, ok := strings.CutPrefix(line, label+"："); ok && strings.TrimSpace(rest) != "" {
				points = append(points, outlookPoint{label, strings.TrimSpace(rest)})
				matched = true
				break
			}
		}
		if !matched {
			return nil, false
		}
	}
	return points, len(points) > 0
}

func renderMarketTrajectoryChart(chart *report.MarketTrajectoryChart, tone string) string {
	phases := []struct {
		name  string
		level string
		x     int
	}{
		{"開盤", chart.Open, 50},
		{"盤中", chart.Midday, 150},
		{"尾盤", chart.Close, 250},
	}
	var b strings.Builder
	b.WriteString(`<figure class="market-chart"><figcaption class="market-outlook-label">預期走勢示意</figcaption>`)
	b.WriteString(`<div class="market-chart-stages">`)
	for _, phase := range phases {
		b.WriteString(`<div><strong>` + phase.name + `</strong><span>` + marketLevelLabel(phase.level) + `</span></div>`)
	}
	b.WriteString(`</div><svg viewBox="0 0 300 80" role="img" aria-label="`)
	for i, phase := range phases {
		if i > 0 {
			b.WriteString("，")
		}
		b.WriteString(phase.name + "預期在" + marketLevelLabel(phase.level))
	}
	b.WriteString(`。情境示意，不代表指數點位或漲跌幅。"><line class="market-chart-baseline" x1="0" y1="40" x2="300" y2="40"/>`)
	fmt.Fprintf(&b, `<polyline class="market-chart-line" points="50,%d 150,%d 250,%d"/>`,
		marketLevelY(chart.Open), marketLevelY(chart.Midday), marketLevelY(chart.Close))
	for i, phase := range phases {
		class := "market-chart-dot"
		if i == len(phases)-1 {
			class += " market-chart-end " + tone
		}
		fmt.Fprintf(&b, `<circle class="%s" cx="%d" cy="%d" r="4"/>`, class, phase.x, marketLevelY(phase.level))
	}
	b.WriteString(`</svg><p class="market-chart-note">情境示意・相對前收，非點位或漲跌幅</p></figure>`)
	return b.String()
}

func marketLevelY(level string) int {
	switch level {
	case "above":
		return 12
	case "below":
		return 68
	default:
		return 40
	}
}

func marketLevelLabel(level string) string {
	switch level {
	case "above":
		return "前收上方"
	case "below":
		return "前收下方"
	default:
		return "前收附近"
	}
}

func renderCalls(calls report.Calls) string {
	groups := []struct {
		class   string
		title   string
		horizon string
		items   []report.CallEntry
	}{
		{"up", "短期看漲", "短期", calls.ShortBull},
		{"down", "短期看跌", "短期", calls.ShortBear},
		{"up", "長期看好・可留意", "長期", calls.LongBull},
		{"down", "長期看壞・不建議", "長期", calls.LongBear},
	}
	var b strings.Builder
	b.WriteString(`<section class="section" data-section="calls"><div class="section-head"><h2>個股多空判斷</h2><span class="note">AI 從新聞判讀，每檔附一句理由與新聞來源</span></div><div class="calls">`)
	for _, group := range groups {
		triangle := "u"
		if group.class == "down" {
			triangle = "d"
		}
		fmt.Fprintf(&b, `<div class="call-col %s"><h3><span class="tri %s"></span>%s<span class="horizon">%s</span></h3>`, group.class, triangle, html.EscapeString(group.title), group.horizon)
		if len(group.items) == 0 {
			b.WriteString(`<p class="no-call">今日無明確判斷</p>`)
		}
		for _, item := range group.items {
			fmt.Fprintf(&b, `<article class="call-item"><div class="stock">%s<span class="code">%s</span></div><p class="why">%s</p><a class="more" href="#n-%s">新聞詳情 ↓</a></article>`,
				html.EscapeString(item.Name), html.EscapeString(item.Symbol), html.EscapeString(item.Reason), url.PathEscape(item.Symbol))
		}
		b.WriteString(`</div>`)
	}
	b.WriteString(`</div></section>`)
	return b.String()
}

func (s *Site) renderIndustries(industries []report.Industry) string {
	var b strings.Builder
	b.WriteString(`<section class="section" data-section="industries"><div class="section-head"><h2>產業新聞摘要</h2></div><div class="industries">`)
	if len(industries) == 0 {
		b.WriteString(`<p>今日無產業摘要。</p>`)
	}
	for i, industry := range industries {
		fmt.Fprintf(&b, `<article class="ind-col" id="industry-%d"><div class="industry-heading">%s<h3>%s</h3></div>`, i, renderIndustryIllustration(industry.Name), html.EscapeString(industry.Name))
		for _, event := range industry.Events {
			fmt.Fprintf(&b, `<div class="industry-event"><details class="event-details"><summary><h4 class="event-headline">%s</h4></summary><div class="md event-body">%s</div></details></div>`, html.EscapeString(event.Headline), s.markdown(event.SummaryMD))
		}
		b.WriteString(s.renderEntryWatch(industry.WatchMD))
		b.WriteString(`</article>`)
	}
	b.WriteString(`</div></section>`)
	return b.String()
}

var trendKinds = []struct{ kind, label string }{
	{report.TrendPersistent, "持續趨勢"},
	{report.TrendHidden, "隱含趨勢"},
	{report.TrendDelayed, "延後發酵"},
	{report.TrendOutlook, "延續或轉折預估"},
}

// renderTrends groups the look-back insights by kind in a fixed order. Reports
// without the field render nothing, so older reports keep their layout.
func (s *Site) renderTrends(trends *report.TrendInsights) string {
	if trends == nil || len(trends.Items) == 0 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<section class="section" data-section="trends"><div class="section-head"><h2>近期趨勢洞察</h2><span class="note">整理最近 %d 個交易日（%s 到 %s）一再出現的走向，以及接下來可能怎麼變</span></div><div class="trends">`,
		trends.ReportCount, html.EscapeString(shortDate(trends.LookbackFrom)), html.EscapeString(shortDate(trends.LookbackTo)))
	for _, group := range trendKinds {
		var items []report.TrendInsight
		for _, item := range trends.Items {
			if item.Kind == group.kind {
				items = append(items, item)
			}
		}
		if len(items) == 0 {
			continue
		}
		fmt.Fprintf(&b, `<div class="trend-group trend-%s"><h3>%s</h3><ul>`, group.kind, group.label)
		for _, item := range items {
			fmt.Fprintf(&b, `<li><strong class="trend-title">%s</strong><div class="md trend-detail">%s</div></li>`, html.EscapeString(item.Title), s.markdown(item.DetailMD))
		}
		b.WriteString(`</ul></div>`)
	}
	b.WriteString(`</div></section>`)
	return b.String()
}

// renderPolitics omits the section for reports stored before it existed (nil)
// and shows an empty-state line when the run found no material event.
func (s *Site) renderPolitics(events []report.PoliticalEvent) string {
	if events == nil {
		return ""
	}
	var b strings.Builder
	b.WriteString(`<section class="section" data-section="politics"><div class="section-head"><h2>政治與政策</h2><span class="note">政府、政治人物與監管機關的動向，以及可能受影響的台股</span></div><div class="news-list">`)
	if len(events) == 0 {
		b.WriteString(`<p class="no-call">今日無重大政治與政策事件。</p>`)
	}
	for _, event := range events {
		fmt.Fprintf(&b, `<article class="news-entry politics-event"><div class="news-id"><h3 class="news-headline">%s</h3></div><div class="news-body md">`, html.EscapeString(event.Headline))
		b.WriteString(s.markdown(event.SummaryMD))
		b.WriteString(`<div class="entry-watch"><span class="entry-watch-label">可能影響</span><div class="md">` + s.markdown(event.ImpactMD) + `</div></div>`)
		b.WriteString(renderSources(event.Sources))
		b.WriteString(`</div></article>`)
	}
	b.WriteString(`</div></section>`)
	return b.String()
}

func renderSources(sources []report.Source) string {
	if len(sources) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(`<div class="srcs"><span class="lbl">來源</span>`)
	for _, source := range sources {
		if href, ok := safeHTTPURL(source.URL); ok {
			fmt.Fprintf(&b, `<a href="%s" rel="noopener noreferrer" target="_blank">%s</a>`, html.EscapeString(href), html.EscapeString(source.Title))
		} else {
			fmt.Fprintf(&b, `<span>%s</span>`, html.EscapeString(source.Title))
		}
	}
	b.WriteString(`</div>`)
	return b.String()
}

func (s *Site) renderStockNews(news []report.StockNews) string {
	var b strings.Builder
	b.WriteString(`<section class="section" data-section="stock-news"><div class="section-head"><h2>個股新聞詳情</h2></div><div class="news-list">`)
	if len(news) == 0 {
		b.WriteString(`<p>今日無個股新聞詳情。</p>`)
	}
	for _, item := range news {
		fmt.Fprintf(&b, `<article class="news-entry" id="n-%s"><div class="news-id"><div class="news-meta"><div class="stock">%s<span class="code">%s</span></div>`, url.PathEscape(item.Symbol), html.EscapeString(item.Name), html.EscapeString(item.Symbol))
		if label, class, triangle := callPresentation(item.Call); label != "" {
			fmt.Fprintf(&b, `<span class="tag %s"><span class="tri %s"></span>%s</span>`, class, triangle, label)
		}
		fmt.Fprintf(&b, `</div><h3 class="news-headline stock-headline">%s</h3>`, html.EscapeString(item.Headline))
		b.WriteString(`</div><div class="news-body md">`)
		b.WriteString(s.markdown(item.SummaryMD))
		b.WriteString(s.renderEntryWatch(item.WatchMD))
		b.WriteString(renderChips("前一交易日籌碼", item.Chips))
		b.WriteString(renderSources(item.Sources))
		b.WriteString(`</div></article>`)
	}
	b.WriteString(`</div></section>`)
	return b.String()
}

func (s *Site) renderEntryWatch(value string) string {
	if strings.TrimSpace(value) == "" {
		return ""
	}
	return `<div class="entry-watch"><span class="entry-watch-label">觀察重點</span><div class="md">` + s.markdown(value) + `</div></div>`
}

// renderChips draws the previous trading day's institutional flows as three
// bars sized on the server. Widths are relative to the largest absolute value
// within the entry, so a bar reads as weight against this stock's own biggest
// mover rather than against the whole market. The label is the caller's: a daily
// report shows the trading day before it, while a conference brief is read days
// after it was written, so only the date next to the label is safe there.
func renderChips(label string, chips *report.Chips) string {
	if chips == nil {
		return ""
	}
	rows := []struct {
		name string
		net  int64
	}{{"外資", chips.ForeignNet}, {"投信", chips.TrustNet}, {"自營商", chips.DealerNet}}
	peak := int64(0)
	for _, row := range rows {
		if value := absInt64(row.net); value > peak {
			peak = value
		}
	}

	var b strings.Builder
	b.WriteString(`<div class="chips"><span class="chips-label">` + label + `<span class="chips-date">台股 ` + html.EscapeString(dataDate(chips.Date)) + `</span></span>`)
	for _, row := range rows {
		width := 0.0
		if peak > 0 {
			width = float64(absInt64(row.net)) / float64(peak) * 100
		}
		fmt.Fprintf(&b, `<div class="chip-row"><span class="chip-name">%s</span><span class="chip-track"><span class="chip-bar %s" style="width:%.2f%%"></span></span><span class="chip-val %s">%s</span></div>`,
			html.EscapeString(row.name), netClass(row.net), width, netClass(row.net), sharesInLots(row.net))
	}
	b.WriteString(`<p class="chips-sum">` + chipsFragment(`三大法人 `+sharesInLots(chips.TotalNet)))
	if chips.MarginChange != nil {
		b.WriteString(chipsSeparator + chipsFragment(`融資 `+signedLots(*chips.MarginChange)))
	}
	if chips.ShortChange != nil {
		b.WriteString(chipsSeparator + chipsFragment(`融券 `+signedLots(*chips.ShortChange)))
	}
	b.WriteString(`</p></div>`)
	return b.String()
}

const chipsSeparator = `<span class="chips-sep">・</span>`

// chipsFragment keeps a figure and its label on one line, so a narrow column
// never splits a lot count across two rows.
func chipsFragment(text string) string {
	return `<span class="chips-item">` + text + `</span>`
}

// netClass reads a flat day as neither side: colouring a zero red would claim
// net buying that did not happen.
func netClass(net int64) string {
	switch {
	case net > 0:
		return "up"
	case net < 0:
		return "down"
	default:
		return "flat"
	}
}

// sharesInLots converts a share count to the lots readers are used to seeing.
func sharesInLots(shares int64) string {
	return signedLots(int64(math.Round(float64(shares) / 1000)))
}

func signedLots(lots int64) string {
	sign := "+"
	if lots < 0 {
		sign = ""
	}
	return sign + groupThousands(lots) + " 張"
}

func groupThousands(value int64) string {
	digits := strconv.FormatInt(value, 10)
	sign := ""
	if strings.HasPrefix(digits, "-") {
		sign, digits = "-", digits[1:]
	}
	for i := len(digits) - 3; i > 0; i -= 3 {
		digits = digits[:i] + "," + digits[i:]
	}
	return sign + digits
}

func absInt64(value int64) int64 {
	if value < 0 {
		return -value
	}
	return value
}

func callPresentation(call string) (label, class, triangle string) {
	switch call {
	case report.CallShortBull:
		return "短期看漲", "up", "u"
	case report.CallShortBear:
		return "短期看跌", "down", "d"
	case report.CallLongBull:
		return "長期看好", "up", "u"
	case report.CallLongBear:
		return "長期看壞", "down", "d"
	default:
		return "", "", ""
	}
}

func (s *Site) markdown(value string) string {
	var b bytes.Buffer
	if err := s.md.Convert([]byte(value), &b); err != nil {
		return `<p>` + html.EscapeString(value) + `</p>`
	}
	return b.String()
}

func safeHTTPURL(value string) (string, bool) {
	u, err := url.Parse(value)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", false
	}
	return u.String(), true
}

const (
	navToHistory   = `<a href="/history/">歷史報告 →</a>`
	navToHome      = `<a href="/">回首頁 →</a>`
	navArchiveView = `<span class="nav-links"><a href="/">回首頁</a><a href="/history/">歷史報告</a></span>`

	dateLineWaiting = `<b>等待今日晨報</b><span class="sep">｜</span><span>本報告由 AI 彙整公開新聞產生</span>`
	dateLineArchive = `<b>歷史報告</b><span class="sep">｜</span><span>本報告由 AI 彙整公開新聞產生</span>`
)

func archiveNotice(date string) string {
	return `<div class="briefast archive-note"><div class="shell archive-note-in"><span class="archive-flag">歷史報告</span><span class="archive-text">這是 ` + html.EscapeString(displayDate(date)) + ` 的報告，並非最新內容</span><span class="archive-links"><a href="/">看最新報告 →</a><a href="/history/">返回歷史列表</a></span></div></div>`
}

func reportDateLine(r *report.Report) string {
	return `<b>` + html.EscapeString(displayDate(r.Date)) + `</b><span class="sep">｜</span><span>` + html.EscapeString(displayGeneratedAt(r.GeneratedAt)) + ` 更新</span><span class="sep">｜</span><span>本報告由 AI 彙整公開新聞產生</span>`
}

func masthead(dateLine, nav string) string {
	return `<div class="briefast"><header><div class="topbar"><div class="shell topbar-in"><div class="edition"><span>台北・開盤前晨報</span><span>每個交易日開盤前出刊</span></div>` + nav + `</div></div><div class="shell masthead"><h1>Briefast</h1><div class="tagline">每日產業與股市報告</div></div><div class="masthead-rule"></div><div class="shell dateline">` + dateLine + `</div></header></div>`
}

func renderHistory(rows []store.ReportSummary, page, count int) string {
	if page < 1 {
		page = 1
	}
	pages := int(math.Ceil(float64(count) / 10))
	var b strings.Builder
	b.WriteString(`<main class="briefast shell"><section class="section history"><div class="section-head"><h2>歷史報告</h2><span class="note">點日期進入該日完整報告</span></div><div class="hist-list">`)
	if len(rows) == 0 {
		b.WriteString(`<p>尚無歷史報告。</p>`)
	}
	for _, row := range rows {
		fmt.Fprintf(&b, `<div class="hist-item"><a class="d" href="/history/?date=%s">%s</a><span class="t">%s</span></div>`, url.QueryEscape(row.Date), html.EscapeString(row.Date), html.EscapeString(row.Headline))
	}
	b.WriteString(`</div>`)
	if pages > 1 {
		b.WriteString(`<nav class="pager" aria-label="歷史報告分頁">`)
		for p := 1; p <= pages; p++ {
			if p == page {
				fmt.Fprintf(&b, `<span class="cur" aria-current="page">%d</span>`, p)
			} else {
				fmt.Fprintf(&b, `<a href="/history/?page=%d">%d</a>`, p, p)
			}
		}
		b.WriteString(`</nav>`)
	}
	b.WriteString(`</section></main>`)
	return b.String()
}

func footer() string {
	return `<footer class="briefast site-foot"><div class="shell"><p class="foot-brand">Briefast</p><p>` + html.EscapeString(Disclaimer) + `</p></div></footer>`
}

func displayDate(value string) string {
	t, err := time.Parse("2006-01-02", value)
	if err != nil {
		return value
	}
	return fmt.Sprintf("%d 年 %d 月 %d 日（%s）", t.Year(), t.Month(), t.Day(), weekdays[t.Weekday()])
}

var weekdays = [...]string{"日", "一", "二", "三", "四", "五", "六"}

// dataDate is the compact date beside market figures. The weekday lets a reader
// see at a glance that a gap over a weekend or holiday is not stale data.
func dataDate(value string) string {
	t, err := time.Parse("2006-01-02", value)
	if err != nil {
		return value
	}
	return fmt.Sprintf("%d/%d/%d（%s）", t.Year(), t.Month(), t.Day(), weekdays[t.Weekday()])
}

func displayGeneratedAt(value string) string {
	t, ok := parseGeneratedAt(value)
	if !ok {
		return value
	}
	return t.Format("15:04")
}

// parseGeneratedAt also accepts offsets without a colon (+0800) so reports
// stored before generated_at was validated still display correctly.
func parseGeneratedAt(value string) (time.Time, bool) {
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05-0700"} {
		if t, err := time.Parse(layout, value); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}
