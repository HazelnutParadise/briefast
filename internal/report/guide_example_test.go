package report

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/HazelnutParadise/briefast/internal/guide"
)

// The guide's brief example is what the agent copies; it must pass the same
// validation the API applies, or the first real POST fails on a typo here.
func TestGuideConferenceExampleValidates(t *testing.T) {
	section := guide.DailyBrief
	start := strings.Index(section, "### 組會前報告並 POST")
	if start < 0 {
		t.Fatal("brief section heading missing from the guide")
	}
	section = section[start:]
	open := strings.Index(section, "```json\n")
	if open < 0 {
		t.Fatal("brief JSON example missing from the guide")
	}
	section = section[open+len("```json\n"):]
	example := section[:strings.Index(section, "```")]

	var c Conference
	decoder := json.NewDecoder(strings.NewReader(example))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&c); err != nil {
		t.Fatalf("decode example: %v", err)
	}
	if errs := c.Validate(); len(errs) != 0 {
		t.Fatalf("example fails validation: %v", errs)
	}
}

func TestGuideDailyReportExampleValidatesMarketOutlook(t *testing.T) {
	section := guide.DailyBrief
	start := strings.Index(section, "## 4. 組成並驗證報告 JSON")
	if start < 0 {
		t.Fatal("daily report section missing from the guide")
	}
	section = section[start:]
	open := strings.Index(section, "```json\n")
	if open < 0 {
		t.Fatal("daily report JSON example missing from the guide")
	}
	section = section[open+len("```json\n"):]
	close := strings.Index(section, "```")
	if close < 0 {
		t.Fatal("daily report JSON fence is not closed")
	}
	var r Report
	decoder := json.NewDecoder(strings.NewReader(section[:close]))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&r); err != nil {
		t.Fatalf("decode example: %v", err)
	}
	if r.MarketOutlook == nil || strings.TrimSpace(r.MarketOutlook.SummaryMD) == "" {
		t.Fatal("daily report example has no market outlook explanation")
	}
	if len(r.Politics) == 0 {
		t.Fatal("daily report example must show a politics event")
	}
	if r.Trends == nil || len(r.Trends.Items) == 0 {
		t.Fatal("daily report example must show trend insights")
	}
	if !strings.Contains(r.MarketOutlook.SummaryMD, "- 近期趨勢：") {
		t.Error("daily report example must weigh the trends in the market outlook")
	}
	if r.MarketOutlook.TrajectoryMD != nil || r.MarketOutlook.TrajectoryChart != nil {
		t.Fatal("daily report example must omit intraday trajectory fields")
	}
	for _, phase := range []string{"開盤", "收盤"} {
		if !strings.Contains(r.MarketOutlook.SummaryMD, phase) {
			t.Errorf("daily report example missing %s judgment", phase)
		}
	}
	if errs := r.Validate(); len(errs) != 0 {
		t.Fatalf("example fails validation: %v", errs)
	}
}

func TestReadmeReportExampleValidates(t *testing.T) {
	raw, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Skip("README not available:", err)
	}
	section := string(raw)
	start := strings.Index(section, "## 報告 JSON")
	if start < 0 {
		t.Fatal("report section missing from README")
	}
	section = section[start:]
	open := strings.Index(section, "```json\n")
	if open < 0 {
		t.Fatal("report JSON example missing from README")
	}
	section = section[open+len("```json\n"):]
	close := strings.Index(section, "```")
	if close < 0 {
		t.Fatal("report JSON fence is not closed")
	}
	var r Report
	decoder := json.NewDecoder(strings.NewReader(section[:close]))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&r); err != nil {
		t.Fatalf("decode example: %v", err)
	}
	if r.MarketOutlook == nil || strings.TrimSpace(r.MarketOutlook.SummaryMD) == "" {
		t.Fatal("README example has no market outlook explanation")
	}
	if len(r.Politics) == 0 {
		t.Fatal("README example must show a politics event")
	}
	if r.Trends == nil || len(r.Trends.Items) == 0 {
		t.Fatal("README example must show trend insights")
	}
	if !strings.Contains(r.MarketOutlook.SummaryMD, "- 近期趨勢：") {
		t.Error("README example must weigh the trends in the market outlook")
	}
	if r.MarketOutlook.TrajectoryMD != nil || r.MarketOutlook.TrajectoryChart != nil {
		t.Fatal("README example must omit intraday trajectory fields")
	}
	for _, phase := range []string{"開盤", "收盤"} {
		if !strings.Contains(r.MarketOutlook.SummaryMD, phase) {
			t.Errorf("README example missing %s judgment", phase)
		}
	}
	if errs := r.Validate(); len(errs) != 0 {
		t.Fatalf("example fails validation: %v", errs)
	}
}

// Each block draws on the ones before it, so the guide must present them in
// that order: a look-back read after the outlook could not inform it.
func TestGuideOrdersBlocksSoLaterOnesUseEarlierOnes(t *testing.T) {
	previous := -1
	for _, heading := range []string{
		"### 回看近期晨報", "## 2. 判讀產業與個股", "#### 各區塊要互相參考", "### 第一輪：產業", "### 第二輪：個股",
		"### 第三輪：政治與政策", "### 三輪判讀後的回頭對照", "## 3. 法說會排程與會前報告", "### 寫趨勢洞察",
		"### 當日大盤走勢預測", "### 寫今日觀察、總覽與標題", "### 全篇對照", "### 報告 JSON 格式", "## 5. POST 到網站 API",
	} {
		at := strings.Index(guide.DailyBrief, "\n"+heading+"\n")
		if at <= previous {
			t.Errorf("heading %q at %d, want after %d", heading, at, previous)
		}
		previous = at
	}
}
