package routinefire

import (
	"fmt"
	"strings"
	"unicode/utf16"

	"github.com/HazelnutParadise/briefast/internal/report"
)

const truncatedNote = "\n\n（以下內容超過長度上限，已截斷）"

// Text renders the report as plain text for the routine: the first line is
// the date and headline, then every section in the order the site shows it.
// Markdown fields are passed through as written. The result is cut to
// MaxTextChars characters, ending with a note when it was cut.
func Text(r report.Report) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s Briefast 晨報：%s\n", r.Date, oneLine(r.Headline))
	fmt.Fprintf(&b, "產生時間：%s\n", r.GeneratedAt)

	if o := r.MarketOutlook; o != nil {
		section(&b, "今日大盤走勢預測："+directionLabel(o.Direction))
		b.WriteString(strings.TrimSpace(o.SummaryMD) + "\n")
		if o.TrajectoryMD != nil && strings.TrimSpace(*o.TrajectoryMD) != "" {
			b.WriteString("預期走法：\n" + strings.TrimSpace(*o.TrajectoryMD) + "\n")
		}
		if c := o.TrajectoryChart; c != nil {
			fmt.Fprintf(&b, "走勢示意（相對前收）：開盤 %s、盤中 %s、尾盤 %s\n", c.Open, c.Midday, c.Close)
		}
	}

	section(&b, "總覽")
	b.WriteString(strings.TrimSpace(r.OverviewMD) + "\n")
	section(&b, "今日觀察")
	b.WriteString(strings.TrimSpace(r.WatchMD) + "\n")

	if r.Politics != nil {
		section(&b, "政治與政策")
		if len(r.Politics) == 0 {
			b.WriteString("今日無重大政治與政策事件。\n")
		}
		for i, e := range r.Politics {
			fmt.Fprintf(&b, "%d. %s\n%s\n可能影響：%s\n", i+1, oneLine(e.Headline), strings.TrimSpace(e.SummaryMD), strings.TrimSpace(e.ImpactMD))
			writeSources(&b, e.Sources)
		}
	}

	section(&b, "個股判斷")
	for _, group := range []struct {
		label   string
		entries []report.CallEntry
	}{
		{"短期看漲", r.Calls.ShortBull}, {"短期看跌", r.Calls.ShortBear},
		{"長期看好", r.Calls.LongBull}, {"長期看壞", r.Calls.LongBear},
	} {
		if len(group.entries) == 0 {
			fmt.Fprintf(&b, "%s：無\n", group.label)
			continue
		}
		fmt.Fprintf(&b, "%s：\n", group.label)
		for _, e := range group.entries {
			fmt.Fprintf(&b, "- %s %s：%s\n", e.Symbol, e.Name, oneLine(e.Reason))
		}
	}

	if len(r.Industries) > 0 {
		section(&b, "產業動態")
		for _, ind := range r.Industries {
			fmt.Fprintf(&b, "【%s】\n", oneLine(ind.Name))
			for _, e := range ind.Events {
				fmt.Fprintf(&b, "- %s：%s\n", oneLine(e.Headline), strings.TrimSpace(e.SummaryMD))
			}
			if strings.TrimSpace(ind.WatchMD) != "" {
				b.WriteString("觀察：\n" + strings.TrimSpace(ind.WatchMD) + "\n")
			}
		}
	}

	if len(r.StockNews) > 0 {
		section(&b, "個股新聞")
		for _, n := range r.StockNews {
			label := callLabel(n.Call)
			if label != "" {
				label = "（" + label + "）"
			}
			fmt.Fprintf(&b, "【%s %s%s】%s\n%s\n", n.Symbol, n.Name, label, oneLine(n.Headline), strings.TrimSpace(n.SummaryMD))
			if strings.TrimSpace(n.WatchMD) != "" {
				b.WriteString("觀察：\n" + strings.TrimSpace(n.WatchMD) + "\n")
			}
			if c := n.Chips; c != nil {
				fmt.Fprintf(&b, "籌碼（%s，股）：外資 %d、投信 %d、自營商 %d、合計 %d", c.Date, c.ForeignNet, c.TrustNet, c.DealerNet, c.TotalNet)
				if c.MarginChange != nil {
					fmt.Fprintf(&b, "、融資增減 %d 張", *c.MarginChange)
				}
				if c.ShortChange != nil {
					fmt.Fprintf(&b, "、融券增減 %d 張", *c.ShortChange)
				}
				b.WriteString("\n")
			}
			writeSources(&b, n.Sources)
		}
	}
	return truncate(b.String())
}

func section(b *strings.Builder, title string) {
	b.WriteString("\n## " + title + "\n")
}

func writeSources(b *strings.Builder, sources []report.Source) {
	for _, s := range sources {
		fmt.Fprintf(b, "來源：%s %s\n", oneLine(s.Title), s.URL)
	}
}

func oneLine(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

func directionLabel(direction string) string {
	switch direction {
	case report.MarketUp:
		return "偏多"
	case report.MarketDown:
		return "偏空"
	case report.MarketRange:
		return "震盪"
	default:
		return "無法判斷"
	}
}

func callLabel(call string) string {
	switch call {
	case report.CallShortBull:
		return "短期看漲"
	case report.CallShortBear:
		return "短期看跌"
	case report.CallLongBull:
		return "長期看好"
	case report.CallLongBear:
		return "長期看壞"
	default:
		return ""
	}
}

func truncate(text string) string {
	if utf16Len(text) <= MaxTextChars {
		return text
	}
	budget := MaxTextChars - utf16Len(truncatedNote)
	used := 0
	for i, r := range text {
		n := utf16.RuneLen(r)
		if n < 0 {
			n = 1
		}
		if used+n > budget {
			return text[:i] + truncatedNote
		}
		used += n
	}
	return text
}

func utf16Len(text string) int {
	n := 0
	for _, r := range text {
		if l := utf16.RuneLen(r); l > 0 {
			n += l
		} else {
			n++
		}
	}
	return n
}
