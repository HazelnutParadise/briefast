package report

import (
	"fmt"
	"strings"
	"time"
)

const (
	CallShortBull = "short_bull"
	CallShortBear = "short_bear"
	CallLongBull  = "long_bull"
	CallLongBear  = "long_bear"
	CallNone      = "none"
)

type Report struct {
	Date          string         `json:"date"`
	Headline      string         `json:"headline"`
	OverviewMD    string         `json:"overview_md"`
	WatchMD       string         `json:"watch_md"`
	Calls         Calls          `json:"calls"`
	Industries    []Industry     `json:"industries"`
	StockNews     []StockNews    `json:"stock_news"`
	GeneratedAt   string         `json:"generated_at"`
	MarketOutlook *MarketOutlook `json:"market_outlook,omitempty"`
	// Politics is nil for reports stored before the section existed; an
	// empty list means the run found no material political or policy event.
	Politics []PoliticalEvent `json:"politics,omitzero"`
	// Trends is nil for reports stored before the section existed, and for
	// runs that found no earlier report to look back on.
	Trends *TrendInsights `json:"trends,omitempty"`
}

// Trend insight kinds, rendered in this order.
const (
	TrendPersistent = "persistent" // 持續趨勢：連續幾天都出現的走向
	TrendHidden     = "hidden"     // 隱含趨勢：單日報告沒寫明、合起來才看得出的走向
	TrendDelayed    = "delayed"    // 延後發酵：過去的事件今天或之後才影響市場
	TrendOutlook    = "outlook"    // 延續或轉折預估
)

// TrendInsights summarises what the run found when it re-read the reports of
// the preceding trading days.
type TrendInsights struct {
	LookbackFrom string         `json:"lookback_from"`
	LookbackTo   string         `json:"lookback_to"`
	ReportCount  int            `json:"report_count"`
	Items        []TrendInsight `json:"items"`
}

type TrendInsight struct {
	Kind     string `json:"kind"`
	Title    string `json:"title"`
	DetailMD string `json:"detail_md"`
}

// PoliticalEvent is an action or statement by a government, politician,
// legislature or regulator that may move Taiwan stocks.
type PoliticalEvent struct {
	Headline  string   `json:"headline"`
	SummaryMD string   `json:"summary_md"`
	ImpactMD  string   `json:"impact_md"`
	Sources   []Source `json:"sources"`
}

const (
	MarketUp        = "up"
	MarketDown      = "down"
	MarketRange     = "range"
	MarketUncertain = "uncertain"
)

type MarketOutlook struct {
	Direction       string                 `json:"direction"`
	SummaryMD       string                 `json:"summary_md"`
	TrajectoryMD    *string                `json:"trajectory_md,omitempty"`
	TrajectoryChart *MarketTrajectoryChart `json:"trajectory_chart,omitempty"`
}

// MarketTrajectoryChart uses only qualitative levels relative to the prior close.
type MarketTrajectoryChart struct {
	Open   string `json:"open"`
	Midday string `json:"midday"`
	Close  string `json:"close"`
}

type Calls struct {
	ShortBull []CallEntry `json:"short_bull"`
	ShortBear []CallEntry `json:"short_bear"`
	LongBull  []CallEntry `json:"long_bull"`
	LongBear  []CallEntry `json:"long_bear"`
}

type CallEntry struct {
	Symbol string `json:"symbol"`
	Name   string `json:"name"`
	Reason string `json:"reason"`
}

type Industry struct {
	Name    string          `json:"name"`
	Events  []IndustryEvent `json:"events"`
	WatchMD string          `json:"watch_md"`
}

type IndustryEvent struct {
	Headline  string `json:"headline"`
	SummaryMD string `json:"summary_md"`
}

type StockNews struct {
	Symbol    string   `json:"symbol"`
	Name      string   `json:"name"`
	Call      string   `json:"call"`
	Headline  string   `json:"headline"`
	SummaryMD string   `json:"summary_md"`
	WatchMD   string   `json:"watch_md"`
	Sources   []Source `json:"sources"`
	Chips     *Chips   `json:"chips,omitempty"`
}

// Chips holds the previous trading day's chip figures for one stock. Net
// values are in shares; margin and short changes are in trading units and use
// pointers so an absent figure stays distinguishable from a genuine zero.
type Chips struct {
	Date         string `json:"date"`
	ForeignNet   int64  `json:"foreign_net"`
	TrustNet     int64  `json:"trust_net"`
	DealerNet    int64  `json:"dealer_net"`
	TotalNet     int64  `json:"total_net"`
	MarginChange *int64 `json:"margin_change,omitempty"`
	ShortChange  *int64 `json:"short_change,omitempty"`
}

type Source struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

func (r Report) Validate() []string {
	errs := make([]string, 0)
	if !validDate(r.Date) {
		errs = append(errs, "date 必須是有效的 YYYY-MM-DD 日期")
	}
	if _, err := time.Parse(time.RFC3339, r.GeneratedAt); err != nil {
		errs = append(errs, "generated_at 必須是含時區的 RFC 3339 時間")
	}
	if strings.TrimSpace(r.Headline) == "" {
		errs = append(errs, "headline 不得為空")
	}
	if strings.TrimSpace(r.OverviewMD) == "" {
		errs = append(errs, "overview_md 不得為空")
	}
	if strings.TrimSpace(r.WatchMD) == "" {
		errs = append(errs, "watch_md 不得為空")
	}
	if outlook := r.MarketOutlook; outlook != nil {
		switch outlook.Direction {
		case MarketUp, MarketDown, MarketRange, MarketUncertain:
		default:
			errs = append(errs, "market_outlook.direction 必須是 up、down、range 或 uncertain")
		}
		if strings.TrimSpace(outlook.SummaryMD) == "" {
			errs = append(errs, "market_outlook.summary_md 不得為空")
		}
		if outlook.TrajectoryMD != nil && strings.TrimSpace(*outlook.TrajectoryMD) == "" {
			errs = append(errs, "market_outlook.trajectory_md 不得為空")
		}
		if chart := outlook.TrajectoryChart; chart != nil {
			if outlook.TrajectoryMD == nil || strings.TrimSpace(*outlook.TrajectoryMD) == "" {
				errs = append(errs, "market_outlook.trajectory_chart 需要非空白 trajectory_md")
			}
			for _, phase := range []struct{ name, level string }{
				{"open", chart.Open}, {"midday", chart.Midday}, {"close", chart.Close},
			} {
				if !validMarketLevel(phase.level) {
					errs = append(errs, "market_outlook.trajectory_chart."+phase.name+" 必須是 above、near 或 below")
				}
			}
			if validMarketLevel(chart.Close) {
				wrongClose := outlook.Direction == MarketUncertain ||
					(outlook.Direction == MarketUp && chart.Close != "above") ||
					(outlook.Direction == MarketDown && chart.Close != "below") ||
					(outlook.Direction == MarketRange && chart.Close != "near")
				if wrongClose {
					errs = append(errs, "market_outlook.trajectory_chart.close 與 direction 不符")
				}
			}
		}
	}
	for i, event := range r.Politics {
		if strings.TrimSpace(event.Headline) == "" {
			errs = append(errs, fmt.Sprintf("politics[%d].headline 不得為空", i))
		}
		if strings.TrimSpace(event.SummaryMD) == "" {
			errs = append(errs, fmt.Sprintf("politics[%d].summary_md 不得為空", i))
		}
		if strings.TrimSpace(event.ImpactMD) == "" {
			errs = append(errs, fmt.Sprintf("politics[%d].impact_md 不得為空", i))
		}
		if len(event.Sources) == 0 {
			errs = append(errs, fmt.Sprintf("politics[%d].sources 至少要有一個來源", i))
		}
		for j, source := range event.Sources {
			if strings.TrimSpace(source.URL) == "" {
				errs = append(errs, fmt.Sprintf("politics[%d].sources[%d].url 不得為空", i, j))
			}
		}
	}
	if trends := r.Trends; trends != nil {
		errs = append(errs, trends.validate(r.Date)...)
	}
	for i, industry := range r.Industries {
		if len(industry.Events) == 0 {
			errs = append(errs, fmt.Sprintf("industries[%d].events 不得為空", i))
		}
		for j, event := range industry.Events {
			if strings.TrimSpace(event.Headline) == "" {
				errs = append(errs, fmt.Sprintf("industries[%d].events[%d].headline 不得為空", i, j))
			}
			if strings.TrimSpace(event.SummaryMD) == "" {
				errs = append(errs, fmt.Sprintf("industries[%d].events[%d].summary_md 不得為空", i, j))
			}
		}
		if strings.TrimSpace(industry.WatchMD) == "" {
			errs = append(errs, fmt.Sprintf("industries[%d].watch_md 不得為空", i))
		}
	}

	newsSymbols := make(map[string]struct{}, len(r.StockNews))
	for i, item := range r.StockNews {
		newsSymbols[item.Symbol] = struct{}{}
		if strings.TrimSpace(item.Headline) == "" {
			errs = append(errs, fmt.Sprintf("stock_news[%d].headline 不得為空", i))
		}
		if strings.TrimSpace(item.WatchMD) == "" {
			errs = append(errs, fmt.Sprintf("stock_news[%d].watch_md 不得為空", i))
		}
		if item.Chips != nil && !validDate(item.Chips.Date) {
			errs = append(errs, fmt.Sprintf("stock_news[%d].chips.date 必須是有效的 YYYY-MM-DD 日期", i))
		}
		if !validCall(item.Call) {
			errs = append(errs, fmt.Sprintf("stock_news[%d].call 必須是 short_bull、short_bear、long_bull、long_bear 或 none", i))
		}
		for j, source := range item.Sources {
			if strings.TrimSpace(source.URL) == "" {
				errs = append(errs, fmt.Sprintf("stock_news[%d].sources[%d].url 不得為空", i, j))
			}
		}
	}

	for _, group := range []struct {
		name    string
		entries []CallEntry
	}{
		{CallShortBull, r.Calls.ShortBull},
		{CallShortBear, r.Calls.ShortBear},
		{CallLongBull, r.Calls.LongBull},
		{CallLongBear, r.Calls.LongBear},
	} {
		for _, entry := range group.entries {
			if _, ok := newsSymbols[entry.Symbol]; !ok {
				errs = append(errs, fmt.Sprintf("calls.%s 的 symbol %q 在 stock_news 中沒有對應條目", group.name, entry.Symbol))
			}
		}
	}
	return errs
}

func (t TrendInsights) validate(reportDate string) []string {
	errs := make([]string, 0)
	if !validDate(t.LookbackFrom) || !validDate(t.LookbackTo) {
		errs = append(errs, "trends.lookback_from 與 trends.lookback_to 必須是有效的 YYYY-MM-DD 日期")
	} else {
		if t.LookbackFrom > t.LookbackTo {
			errs = append(errs, "trends.lookback_from 不得晚於 trends.lookback_to")
		}
		if validDate(reportDate) && t.LookbackTo >= reportDate {
			errs = append(errs, "trends.lookback_to 必須早於報告日期")
		}
	}
	if t.ReportCount < 1 {
		errs = append(errs, "trends.report_count 至少為 1")
	}
	if len(t.Items) == 0 {
		errs = append(errs, "trends.items 至少要有一條洞察")
	}
	for i, item := range t.Items {
		if !ValidTrendKind(item.Kind) {
			errs = append(errs, fmt.Sprintf("trends.items[%d].kind 必須是 persistent、hidden、delayed 或 outlook", i))
		}
		if strings.TrimSpace(item.Title) == "" {
			errs = append(errs, fmt.Sprintf("trends.items[%d].title 不得為空", i))
		}
		if strings.TrimSpace(item.DetailMD) == "" {
			errs = append(errs, fmt.Sprintf("trends.items[%d].detail_md 不得為空", i))
		}
	}
	return errs
}

// ValidTrendKind reports whether kind is one of the four trend insight kinds.
func ValidTrendKind(kind string) bool {
	switch kind {
	case TrendPersistent, TrendHidden, TrendDelayed, TrendOutlook:
		return true
	default:
		return false
	}
}

func validCall(call string) bool {
	switch call {
	case CallShortBull, CallShortBear, CallLongBull, CallLongBear, CallNone:
		return true
	default:
		return false
	}
}

func validMarketLevel(level string) bool {
	switch level {
	case "above", "near", "below":
		return true
	default:
		return false
	}
}

func validDate(value string) bool {
	if len(value) != len("2006-01-02") {
		return false
	}
	parsed, err := time.Parse("2006-01-02", value)
	return err == nil && parsed.Format("2006-01-02") == value
}
