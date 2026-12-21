package report

import (
	"strings"
	"testing"
)

func validReport() Report {
	return Report{
		Date:       "2026-08-07",
		Headline:   "美股收紅",
		OverviewMD: "盤前總覽",
		WatchMD:    "- 今日觀察",
		Calls: Calls{ShortBull: []CallEntry{{
			Symbol: "2330", Name: "台積電", Reason: "一句理由",
		}}},
		Industries: []Industry{{
			Name: "科技",
			Events: []IndustryEvent{
				{Headline: "記憶體漲價改善上游產品組合", SummaryMD: "產業摘要"},
				{Headline: "AI 追單推升封測產能利用率", SummaryMD: "另一則產業摘要"},
			},
			WatchMD: "- 產業觀察",
		}},
		StockNews: []StockNews{{
			Symbol: "2330", Name: "台積電", Call: CallShortBull,
			Headline: "先進製程放量支撐短線動能", SummaryMD: "新聞摘要", WatchMD: "- 個股觀察", Sources: []Source{{Title: "新聞", URL: "https://example.com/news"}},
		}},
		GeneratedAt: "2026-08-07T07:50:00+08:00",
	}
}

func TestReportValidateIndustryEventsAndStockHeadline(t *testing.T) {
	tests := []struct {
		name string
		edit func(*Report)
		want string
	}{
		{name: "valid", edit: func(*Report) {}},
		{name: "empty events", edit: func(r *Report) { r.Industries[0].Events = nil }, want: "industries[0].events"},
		{name: "event headline missing", edit: func(r *Report) { r.Industries[0].Events[1].Headline = " \t\n" }, want: "industries[0].events[1].headline"},
		{name: "event summary missing", edit: func(r *Report) { r.Industries[0].Events[1].SummaryMD = " \r\n" }, want: "industries[0].events[1].summary_md"},
		{name: "generated_at offset without colon", edit: func(r *Report) { r.GeneratedAt = "2026-09-14T07:50:27+0800" }, want: "generated_at"},
		{name: "generated_at empty", edit: func(r *Report) { r.GeneratedAt = "" }, want: "generated_at"},
		{name: "stock headline missing", edit: func(r *Report) { r.StockNews[0].Headline = " " }, want: "stock_news[0].headline"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := validReport()
			tt.edit(&r)
			errs := strings.Join(r.Validate(), "\n")
			if tt.want == "" && errs != "" {
				t.Fatalf("Validate() errors = %q, want none", errs)
			}
			if tt.want != "" && !strings.Contains(errs, tt.want) {
				t.Fatalf("Validate() errors = %q, want substring %q", errs, tt.want)
			}
		})
	}
}

func TestReportValidateEntryWatchMD(t *testing.T) {
	tests := []struct {
		name     string
		industry string
		stock    string
		want     []string
	}{
		{name: "valid", industry: "- 產業觀察", stock: "- 個股觀察"},
		{name: "missing fields", want: []string{"industries[0].watch_md", "stock_news[0].watch_md"}},
		{name: "whitespace fields", industry: " \t\n", stock: " \r\n", want: []string{"industries[0].watch_md", "stock_news[0].watch_md"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := validReport()
			r.Industries[0].WatchMD = tt.industry
			r.StockNews[0].WatchMD = tt.stock
			errs := strings.Join(r.Validate(), "\n")
			if len(tt.want) == 0 && errs != "" {
				t.Fatalf("Validate() errors = %q, want none", errs)
			}
			for _, want := range tt.want {
				if !strings.Contains(errs, want) {
					t.Errorf("Validate() errors = %q, want substring %q", errs, want)
				}
			}
		})
	}
}

func TestReportValidate(t *testing.T) {
	tests := []struct {
		name string
		edit func(*Report)
		want string
	}{
		{name: "valid", edit: func(*Report) {}},
		{name: "malformed date", edit: func(r *Report) { r.Date = "2026/08/07" }, want: "date"},
		{name: "impossible date", edit: func(r *Report) { r.Date = "2026-02-30" }, want: "date"},
		{name: "empty headline", edit: func(r *Report) { r.Headline = " " }, want: "headline"},
		{name: "empty overview", edit: func(r *Report) { r.OverviewMD = "" }, want: "overview_md"},
		{name: "empty watch", edit: func(r *Report) { r.WatchMD = "" }, want: "watch_md"},
		{name: "invalid call", edit: func(r *Report) { r.StockNews[0].Call = "maybe" }, want: "stock_news[0].call"},
		{name: "source URL missing", edit: func(r *Report) { r.StockNews[0].Sources[0].URL = "" }, want: "sources[0].url"},
		{name: "call detail missing", edit: func(r *Report) { r.StockNews = nil }, want: "symbol \"2330\""},
		{name: "neutral news without call membership", edit: func(r *Report) {
			r.Calls = Calls{}
			r.StockNews[0].Call = CallNone
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := validReport()
			tt.edit(&r)
			errs := r.Validate()
			if tt.want == "" && len(errs) != 0 {
				t.Fatalf("Validate() errors = %v, want none", errs)
			}
			if tt.want != "" && !strings.Contains(strings.Join(errs, "\n"), tt.want) {
				t.Fatalf("Validate() errors = %v, want substring %q", errs, tt.want)
			}
		})
	}
}

func TestReportValidateReturnsEveryViolation(t *testing.T) {
	r := validReport()
	r.Date = "bad"
	r.Headline = ""
	r.Industries[0].Events[1].Headline = ""
	r.Industries[0].Events[1].SummaryMD = ""
	r.StockNews[0].Headline = ""
	errs := r.Validate()
	if len(errs) != 5 {
		t.Fatalf("Validate() returned %d errors, want 5: %v", len(errs), errs)
	}
}

func chipsSample() *Chips {
	margin, short := int64(-18270), int64(9056)
	return &Chips{
		Date:       "2026-08-20",
		ForeignNet: 54758664, TrustNet: -15000, DealerNet: 2063215, TotalNet: 56806879,
		MarginChange: &margin, ShortChange: &short,
	}
}

func TestReportValidateChips(t *testing.T) {
	tests := []struct {
		name string
		edit func(*Report)
		want string
	}{
		{name: "chips absent", edit: func(*Report) {}},
		{name: "chips present and valid", edit: func(r *Report) { r.StockNews[0].Chips = chipsSample() }},
		{name: "chips without margin fields", edit: func(r *Report) {
			c := chipsSample()
			c.MarginChange, c.ShortChange = nil, nil
			r.StockNews[0].Chips = c
		}},
		{name: "chips total not recomputed", edit: func(r *Report) {
			c := chipsSample()
			c.TotalNet = 0
			r.StockNews[0].Chips = c
		}},
		{name: "chips date malformed", edit: func(r *Report) {
			c := chipsSample()
			c.Date = "2026-8-20"
			r.StockNews[0].Chips = c
		}, want: "stock_news[0].chips.date"},
		{name: "chips date empty", edit: func(r *Report) {
			c := chipsSample()
			c.Date = ""
			r.StockNews[0].Chips = c
		}, want: "stock_news[0].chips.date"},
		{name: "chips date malformed on third entry", edit: func(r *Report) {
			first := r.StockNews[0]
			r.StockNews = append(r.StockNews, first, first)
			c := chipsSample()
			c.Date = "20260820"
			r.StockNews[2].Chips = c
		}, want: "stock_news[2].chips.date"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := validReport()
			tt.edit(&r)
			errs := strings.Join(r.Validate(), "\n")
			if tt.want == "" && errs != "" {
				t.Fatalf("Validate() errors = %q, want none", errs)
			}
			if tt.want != "" && !strings.Contains(errs, tt.want) {
				t.Fatalf("Validate() errors = %q, want substring %q", errs, tt.want)
			}
		})
	}
}

func TestReportValidateMarketOutlook(t *testing.T) {
	for _, direction := range []string{MarketUp, MarketDown, MarketRange, MarketUncertain} {
		r := validReport()
		r.MarketOutlook = &MarketOutlook{Direction: direction, SummaryMD: "新聞與籌碼綜合判斷"}
		if errs := r.Validate(); len(errs) != 0 {
			t.Fatalf("direction %q: %v", direction, errs)
		}
	}
	r := validReport()
	r.MarketOutlook = &MarketOutlook{Direction: "maybe", SummaryMD: " \t"}
	errs := strings.Join(r.Validate(), "\n")
	for _, want := range []string{"market_outlook.direction", "market_outlook.summary_md"} {
		if !strings.Contains(errs, want) {
			t.Errorf("Validate() errors = %q, missing %q", errs, want)
		}
	}
	legacy := validReport()
	if errs := legacy.Validate(); len(errs) != 0 {
		t.Fatalf("legacy report rejected: %v", errs)
	}
}

func TestReportValidateMarketTrajectory(t *testing.T) {
	path := "開盤偏高，盤中若權值股續強則延續；尾盤看收斂情況。"
	r := validReport()
	r.MarketOutlook = &MarketOutlook{Direction: MarketUp, SummaryMD: "新聞與籌碼偏多", TrajectoryMD: &path}
	if errs := r.Validate(); len(errs) != 0 {
		t.Fatalf("valid trajectory rejected: %v", errs)
	}
	blank := " \t\n"
	r.MarketOutlook.TrajectoryMD = &blank
	if errs := strings.Join(r.Validate(), "\n"); !strings.Contains(errs, "market_outlook.trajectory_md") {
		t.Fatalf("blank trajectory accepted: %q", errs)
	}
	r.MarketOutlook.TrajectoryMD = nil
	if errs := r.Validate(); len(errs) != 0 {
		t.Fatalf("legacy outlook rejected: %v", errs)
	}
}

func TestReportValidateMarketTrajectoryChart(t *testing.T) {
	path := "開盤偏高，盤中可能回到前收附近，尾盤若權值股轉強則收紅。"
	for _, tc := range []struct {
		name      string
		direction string
		chart     MarketTrajectoryChart
		valid     bool
	}{
		{"up", MarketUp, MarketTrajectoryChart{"above", "near", "above"}, true},
		{"down", MarketDown, MarketTrajectoryChart{"near", "below", "below"}, true},
		{"range", MarketRange, MarketTrajectoryChart{"above", "below", "near"}, true},
		{"missing midday", MarketUp, MarketTrajectoryChart{"above", "", "above"}, false},
		{"invalid level", MarketUp, MarketTrajectoryChart{"higher", "near", "above"}, false},
		{"contradictory close", MarketUp, MarketTrajectoryChart{"above", "near", "below"}, false},
		{"uncertain with chart", MarketUncertain, MarketTrajectoryChart{"near", "near", "near"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := validReport()
			r.MarketOutlook = &MarketOutlook{Direction: tc.direction, SummaryMD: "新聞與籌碼綜合判斷", TrajectoryMD: &path, TrajectoryChart: &tc.chart}
			errs := strings.Join(r.Validate(), "\n")
			if tc.valid && errs != "" {
				t.Fatalf("valid chart rejected: %s", errs)
			}
			if !tc.valid && !strings.Contains(errs, "market_outlook.trajectory_chart") {
				t.Fatalf("invalid chart accepted: %s", errs)
			}
		})
	}
	r := validReport()
	r.MarketOutlook = &MarketOutlook{Direction: MarketUp, SummaryMD: "新聞偏多", TrajectoryChart: &MarketTrajectoryChart{Open: "above", Midday: "near", Close: "above"}}
	if errs := strings.Join(r.Validate(), "\n"); !strings.Contains(errs, "market_outlook.trajectory_chart") {
		t.Fatalf("chart without trajectory accepted: %s", errs)
	}
}

func politicalEvent() PoliticalEvent {
	return PoliticalEvent{
		Headline:  "輝達執行長出席參議院聽證，承認晶片可能遭走私",
		SummaryMD: "聽證會上表態，尚未有新的管制行動。",
		ImpactMD:  "- AI 伺服器供應鏈：若美方加嚴出口審查，出貨可能遞延",
		Sources:   []Source{{Title: "聽證會報導", URL: "https://example.com/politics"}},
	}
}

func TestReportValidatePolitics(t *testing.T) {
	tests := []struct {
		name string
		edit func(*Report)
		want []string
	}{
		{name: "legacy report without politics", edit: func(r *Report) { r.Politics = nil }},
		{name: "no material event", edit: func(r *Report) { r.Politics = []PoliticalEvent{} }},
		{name: "valid event", edit: func(r *Report) { r.Politics = []PoliticalEvent{politicalEvent()} }},
		{name: "blank fields", edit: func(r *Report) {
			event := politicalEvent()
			event.Headline, event.SummaryMD, event.ImpactMD = " ", "\n", "\t"
			r.Politics = []PoliticalEvent{politicalEvent(), event}
		}, want: []string{"politics[1].headline", "politics[1].summary_md", "politics[1].impact_md"}},
		{name: "no sources", edit: func(r *Report) {
			event := politicalEvent()
			event.Sources = nil
			r.Politics = []PoliticalEvent{event}
		}, want: []string{"politics[0].sources"}},
		{name: "source without url", edit: func(r *Report) {
			event := politicalEvent()
			event.Sources = []Source{{Title: "無網址"}}
			r.Politics = []PoliticalEvent{event}
		}, want: []string{"politics[0].sources[0].url"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := validReport()
			tt.edit(&r)
			errs := strings.Join(r.Validate(), "\n")
			if len(tt.want) == 0 && errs != "" {
				t.Fatalf("Validate() errors = %q, want none", errs)
			}
			for _, want := range tt.want {
				if !strings.Contains(errs, want) {
					t.Errorf("Validate() errors = %q, want substring %q", errs, want)
				}
			}
		})
	}
}

func TestTrendInsightsValidation(t *testing.T) {
	base := func() Report {
		return Report{Date: "2026-08-07", Headline: "h", OverviewMD: "o", WatchMD: "w", GeneratedAt: "2026-08-07T07:50:00+08:00"}
	}
	good := base()
	good.Trends = &TrendInsights{LookbackFrom: "2026-07-24", LookbackTo: "2026-08-06", ReportCount: 10, Items: []TrendInsight{{Kind: TrendHidden, Title: "t", DetailMD: "d"}}}
	if errs := good.Validate(); len(errs) != 0 {
		t.Fatalf("valid trends rejected: %v", errs)
	}
	cases := map[string]func(*TrendInsights){
		"bad kind":                   func(tr *TrendInsights) { tr.Items[0].Kind = "rumor" },
		"blank title":                func(tr *TrendInsights) { tr.Items[0].Title = " " },
		"blank detail":               func(tr *TrendInsights) { tr.Items[0].DetailMD = "" },
		"no items":                   func(tr *TrendInsights) { tr.Items = nil },
		"zero count":                 func(tr *TrendInsights) { tr.ReportCount = 0 },
		"reversed window":            func(tr *TrendInsights) { tr.LookbackFrom = "2026-08-06"; tr.LookbackTo = "2026-07-24" },
		"window reaches report date": func(tr *TrendInsights) { tr.LookbackTo = "2026-08-07" },
		"bad date":                   func(tr *TrendInsights) { tr.LookbackFrom = "2026-13-01" },
	}
	for name, mutate := range cases {
		value := base()
		value.Trends = &TrendInsights{LookbackFrom: "2026-07-24", LookbackTo: "2026-08-06", ReportCount: 10, Items: []TrendInsight{{Kind: TrendHidden, Title: "t", DetailMD: "d"}}}
		mutate(value.Trends)
		if errs := value.Validate(); len(errs) == 0 {
			t.Errorf("%s: expected a validation error", name)
		}
	}
}
