package site

import (
	"strings"
	"testing"

	"github.com/HazelnutParadise/briefast/internal/report"
	sy "github.com/HazelnutParadise/syralit"
)

func videoNode(at *sy.AppTest) *sy.Node {
	for _, node := range at.FindAll("embed") {
		if value, _ := node.Props["html"].(string); strings.Contains(value, `data-section="video"`) {
			return node
		}
	}
	return nil
}

// The video sits right after the day's conclusion: below the lead and the
// trends, above politics and everything after it.
func TestHomePlacesChannelVideoAfterTrends(t *testing.T) {
	s, app := setupSite(t)
	value := fullReport("2026-08-07")
	value.Trends = &report.TrendInsights{LookbackFrom: "2026-07-24", LookbackTo: "2026-08-06", ReportCount: 10, Items: []report.TrendInsight{
		{Kind: report.TrendPersistent, Title: "趨勢標題", DetailMD: "趨勢內容"},
	}}
	value.Politics = []report.PoliticalEvent{}
	saveReport(t, s, value)
	at := sy.NewAppTest(app.Home)

	var page strings.Builder
	for _, node := range at.Run().Children {
		html, _ := node.Props["html"].(string)
		page.WriteString(html)
	}
	last := -1
	for _, section := range []string{"overview", "watch", "trends", "video", "politics", "calls", "ad", "industries", "stock-news"} {
		index := strings.Index(page.String(), `data-section="`+section+`"`)
		if index <= last {
			t.Fatalf("section %s at %d, want after %d", section, index, last)
		}
		last = index
	}
}

func TestChannelVideoPlaysNewestUploadWithoutAutoplay(t *testing.T) {
	s, app := setupSite(t)
	saveReport(t, s, fullReport("2026-08-07"))
	at := sy.NewAppTest(app.Home)
	at.Run()
	node := videoNode(at)
	if node == nil {
		t.Fatal("home page carries no channel video")
	}
	got := node.Props["html"].(string)
	for _, want := range []string{
		`src="https://www.youtube-nocookie.com/embed/videoseries?list=UUNsXQVT43kJNpxL66OYUxIg&amp;`,
		`loading="lazy"`,
		// Without a referrer YouTube refuses to play (error 153).
		`referrerpolicy="strict-origin-when-cross-origin"`,
		`title="Briefast YouTube 頻道最新影片"`,
		`href="https://www.youtube.com/@briefast"`,
		`<p>掌握產業與股市脈動</p>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("channel video missing %q", want)
		}
	}
	if strings.Contains(got, "autoplay") {
		t.Error("channel video must not autoplay")
	}
}

// The browser keeps an embed's player only while its id and markup stay the
// same, so a published report must change neither.
func TestChannelVideoSurvivesReportUpdate(t *testing.T) {
	s, app := setupSite(t)
	saveReport(t, s, fullReport("2026-08-06"))
	at := sy.NewAppTest(app.Home)
	at.Run()
	before := videoNode(at)

	latest := fullReport("2026-08-07")
	latest.Headline = "最新頭條"
	saveReport(t, s, latest)
	app.Notify()
	at.Run()
	after := videoNode(at)

	if !strings.Contains(renderedHTML(t, at), "最新頭條") {
		t.Fatal("report did not refresh")
	}
	if before == nil || after == nil || before.ID != after.ID || before.Props["html"] != after.Props["html"] {
		t.Errorf("channel video node changed across a report update: before %+v, after %+v", before, after)
	}
}

func TestOnlyAReportHomePageCarriesChannelVideo(t *testing.T) {
	s, app := setupSite(t)
	pages := map[string]func(){
		"waiting home": app.Home,
		"history list": func() { app.HistoryPage(1, "") },
		"dated view":   func() { app.HistoryPage(1, "2026-08-07") },
	}
	check := func(name string) {
		t.Helper()
		at := sy.NewAppTest(pages[name])
		at.Run()
		if videoNode(at) != nil {
			t.Errorf("%s must not carry the channel video", name)
		}
	}
	check("waiting home")
	saveReport(t, s, fullReport("2026-08-07"))
	check("history list")
	check("dated view")
}
