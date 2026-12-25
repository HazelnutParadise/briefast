---
version: alpha
name: Briefast
description: 台灣 AI 每日股市晨報——FT 系規線報紙版式，暖紙面、襯線大標、紅漲綠跌雙品牌色
colors:
  primary: "#33302E"
  secondary: "#F9F1E7"
  tertiary: "#990F3D"
  neutral: "#66605A"
typography:
  masthead:
    fontFamily: Noto Serif TC
    fontSize: 58px
    fontWeight: 900
    lineHeight: 1.1
    letterSpacing: 0.015em
  h1:
    fontFamily: Noto Serif TC
    fontSize: 33px
    fontWeight: 700
    lineHeight: 1.45
  h2:
    fontFamily: Noto Serif TC
    fontSize: 24px
    fontWeight: 700
    lineHeight: 1.3
  body-serif:
    fontFamily: Noto Serif TC
    fontSize: 15.5px
    fontWeight: 400
    lineHeight: 1.9
  body-md:
    fontFamily: Noto Sans TC
    fontSize: 15px
    fontWeight: 400
    lineHeight: 1.75
  label-caps:
    fontFamily: Noto Sans TC
    fontSize: 12.5px
    fontWeight: 700
    lineHeight: 1
    letterSpacing: 0.14em
rounded:
  none: 0px
spacing:
  xs: 4px
  sm: 8px
  md: 16px
  lg: 32px
  xl: 64px
components:
  section-head:
    borderTop: "3px solid {colors.primary}"
    titleFont: "{typography.h2}"
  tag-bull:
    textColor: "#990F3D"
    backgroundColor: "#F2DCE2"
  tag-bear:
    textColor: "#1E6A45"
    backgroundColor: "#DFEBE0"
  footer-band:
    backgroundColor: "#262A33"
    textColor: "#C9C3BC"
---

## Overview

Briefast 是一份「每個交易日開盤前出刊的 AI 股市晨報」。視覺定位是嚴肅財經刊物頭版，不是券商 App、不是行銷頁。設計語言遷移自 Financial Times 的版式系統（Origami：暖紙面、襯線 display＋無襯線 UI 雙字型制、規線分欄、無卡片無陰影），未使用 FT 商標或其註冊商用色。讀者是台灣散戶與上班族，場景是開盤前三到五分鐘快速掃讀。

## Colors

淺色（預設主題）：

| Token | 值 | 用途 |
|---|---|---|
| paper | `#F9F1E7` | 頁面紙底（暖米色） |
| ink | `#33302E` | 主文字、粗規線 |
| ink-soft | `#66605A` | 次要文字、meta |
| rule | `#E0D8CA` | 髮絲分隔線（僅大區塊層級） |
| rule-heavy | `#33302E` | 3px 粗規線（報頭、章節首） |
| up | `#990F3D` | 看漲紅（酒紅，兼品牌重點色） |
| up-tint | `#F2DCE2` | 看漲標籤底 |
| down | `#1E6A45` | 看跌綠 |
| down-tint | `#DFEBE0` | 看跌標籤底 |
| link | `#0D7680` | 連結青 |
| band / band-ink | `#262A33` / `#C9C3BC` | 頁尾深帶與其文字 |

深色主題：paper `#201D1A`、ink `#EDE6DC`、ink-soft `#A89F94`、rule `#38342D`、rule-heavy `#EDE6DC`、up `#E5697F`、up-tint `#3B252A`、down `#6FBF8F`、down-tint `#22302A`、link `#5FB8C0`、band `#16130F`。

檔案紙色（用於 `/history/` 區全部頁面：歷史列表、任何日期的報告檢視、找不到報告頁，標示「所在區域」而非內容新舊）：暖調淡灰，淺色 paper 改 `#E4E0D9`、link 同步加深為 `#0B6870`（同色相，維持對比 ≥4.5:1）；深色 paper 改 `#282623`（其餘 token 不變）。取 greige 不取純冷灰，避免與暖紙面相衝；仍是中性紙色變化，不是新色相；首頁一律不得套用。「並非最新內容」提示帶另依日期判斷，只出現在早於最新報告的檢視。

規則：

- **台股慣例紅漲綠跌，永不反轉**。看漲／看好一律紅系，看跌／看壞一律綠系；中性條目無色標籤（描邊灰）。
- 方向標籤與行情數字以紅漲綠跌表達多空，連結青只用於連結。報紙插圖另允許低彩度灰藍 `#6F7E86`、赭黃 `#AE956B`、灰褐 `#94877B`，搭配墨線、網點與透明紙面。插圖不得用紅綠裝飾或暗示方向。新聞分布比例條用灰藍，深色改為 `#9BA8AC`，只表示報導則數。
- 所有文字組合對比 ≥4.5:1（實算最低：ink-soft on paper 5.54）。

## Typography

雙字型制：**Noto Serif TC**（報頭 900、頭條與章節標題 700、股名、詳情正文）×**Noto Sans TC**（UI、標籤、理由、列表、頁尾）。數字一律 `font-variant-numeric: tabular-nums`。正文 ≥14px、標籤 ≥12px。中文引號用「」。生產環境自行部署字型（syralit.toml `[[theme.font_faces]]`）或 Google Fonts；fallback 序列 serif：`"Noto Serif TC", "Songti TC", "PMingLiU", serif`，sans：`"Noto Sans TC", "PingFang TC", "Microsoft JhengHei", sans-serif`。

## Layout

報紙規線系統，max-width 1220px 置中。分區只用線不用卡片，但**規線只到大區塊層級**：3px 粗規線開章節、1px 髮絲線分直欄與大型條目（詳情、歷史列）；小條目（觀察列表、多空條目、產業要聞）之間一律用留白分隔，不畫線——線太密會割眼。報頭置中題字＋3px+1px 雙規線＋dateline。頭版為「總覽主欄＋今日觀察右欄」雙欄；多空判斷四直欄（紅綠欄頭底線）；產業四直欄；詳情上下排列（股名標籤一列、標題橫跨整列、內文在下）。斷點：1080px 四欄→兩欄、767px 全單欄。

## Elevation & Depth

全平面。零陰影、零光暈、零漸層。層次全部由字級、字重、規線粗細與紅綠底 tint 承擔。

## Shapes

全站零圓角（`border-radius: 0`），含按鈕、標籤、分頁。銳角是刊物氣質的一部分。

## Components

- **產業圖像導覽（edition-guide）**：頭條後以低彩度蝕刻插圖連結本期有報導的產業，標明新聞則數與占全部產業新聞的比例，不表示產業強弱。圖像由單張透明四格 WebP 共用，四類對應晶片、銀行、工廠港口、建築工地。產業區標題沿用同一圖像作小型識別，未知類別保留名稱與則數而不配錯圖。手機導覽兩欄，不新增卡片或陰影。
- **展開閱讀（overview-details / event-details）**：總覽全文在橫向螢幕（寬大於高，含桌機與橫放的手機、平板）預設展開，直向預設收合。每則產業正文一律預設收合，標題、觀察條件、多空判斷、來源與免責聲明保持可見。原生 summary 支援點選與鍵盤，展開後完整呈現原始 Markdown。列印一律展開內文，深色適配插圖對比。圖片不載入時仍可依名稱與則數閱讀和跳轉。
- **大盤走勢預測（market-outlook）**：位於頭版右欄、今日觀察上方，標題與今日觀察同為 3px 粗規線加 14px 粗體，方向襯線 30px（手機 26px）。判斷依據每行以固定標籤（開盤、收盤、近期趨勢、政治面、要小心、看法可能改變）開頭時，標籤排成獨立一行的 13.5px 粗體小標，內容在下一行襯線 15px。格式不符的舊報告以「判斷依據」一整段顯示。歷史舊報告若帶三階段情境，在方向後顯示定性 SVG 折線與開盤、盤中、尾盤相對前收的位置，標明「情境示意・相對前收，非點位或漲跌幅」，再以襯線 16.5px 的「預期走法」呈現走法及理由。線條用中性文字色，收盤點偏多紅、偏空綠、震盪中性。缺圖或走勢文字時只省略對應部分，缺整個預測時整段省略。
- **近期趨勢洞察（trends）**：頭版雙欄之後、政治與政策之前的章節，兩欄網格，手機單欄。依持續趨勢、隱含趨勢、延後發酵、延續或轉折預估的固定順序分組，組標題 15px 上緣 3px 粗規線，條目標題襯線 16.5px、說明 14.5px 灰字。沒有條目的組與沒有這個欄位的舊報告都不顯示。
- **產業趨勢影片（video）**：只在首頁，近期趨勢洞察之後、政治與政策之前。左邊是 16:9 的 YouTube 播放器（寬度上限 640px，高度至少 200px），右邊是頻道副標「掌握產業與股市脈動」（襯線 15.5px）與頻道連結，手機改成上下排，480px 以下播放器撐滿螢幕寬度，才能同時符合 16:9 與高度下限。區塊文字要適用於每一支影片，不描述單支影片的形式或內容。沿用章節的 3px 粗規線，不加卡片與外框，載入前與載不到時露出 rule 底色。播放器是第三方畫面，內部的圓角與配色不受本文件約束。列印不出現。
- **政治與政策（politics）**：近期趨勢洞察之後、個股多空判斷之前的章節，條目上下排列：事件標題橫跨整列（襯線 20px 粗體），內文、「可能影響」區塊（沿用觀察重點的灰色小標）與來源連結在下，條目之間用髮絲線分隔。當日沒有事件時只顯示一行「今日無重大政治與政策事件。」；舊報告沒有這個欄位時整個章節不出現。
- **網站圖示**：一片躺著的吐司，吐司面印著一頁早報，外形是字母 B。`favicon.ico` 的 16、24、32、48px 各自對齊像素重畫，任何尺寸都要保留灰色內文線，不可為了縮小而省略。不提供 SVG 分頁圖示，瀏覽器會優先選它，縮到 16px 灰線會糊。主畫面圖示 `apple-touch-icon.png` 為 180px 滿版底色，圓角由 iOS 裁切。
- **section-head**：3px 粗規線＋襯線 24px 標題＋可選 13px 灰註。
- **多空欄（call-col）**：欄頭＝三角形符號（CSS border 畫，非 icon 字型非 emoji）＋標題＋3px 紅／綠底線；欄內條目以留白分隔（不畫線），股名襯線 18px 著紅／綠。
- **多空標籤（tag）**：12.5px 粗體＋tint 底色；中性版無底色、1px rule 描邊、灰字。法說會預測沿用同一組：會後看漲紅、會後看跌綠、無法判斷中性；三種標籤固定寬 90px、高 28px，內容置中。
- **法說會卡片（conf-card）**：沿用多空欄的四直欄規線與斷點；欄頭是 3px 粗規線＋日期時間小字，其下股名襯線 18px、預測標籤、一句話標題、「會前報告 →」連結。區塊標題列右側以粗體小字顯示「近 N 場命中 X 場」，卡片下方以留白分隔的列列出最近結算：股名、日期、標籤、漲跌百分比（正紅負綠、持平灰）、命中／落空。
- **結果帶（result-band）**：已結算的會前報告頁在 dateline 下沿用歷史提示帶的深色帶，左側「已結算」標籤，中段會前與會後收盤及日期，右側漲跌百分比與命中／落空；文字一律帶色 `#F2EDE6`。
- **基本面表（fund）**：兩欄數字表，髮絲線分列，右對齊等寬數字，比較列在第三欄放「較上月 +2.70%」這類帶色字；季損益子表以 3px 粗規線開頭。
- **歷史列表**：日期粗體＋headline 灰字，髮絲線分隔；分頁當前頁 ink 底 paper 字。
- **頁尾深帶**：band 底、免責聲明 13.5px，永遠存在。
- **廣告版位（ad）**：報告頁唯一的廣告區塊，夾在個股多空判斷與產業新聞摘要之間——上方是當日結論，下方是佐證細節，是全頁唯一的閱讀斷點。上緣髮絲線＋12.5px 粗體字距 .14em 的「廣告」標示（ink-soft），內容區下緣再一道髮絲線收邊。廣告由第三方渲染，其圓角、陰影與配色不受本文件約束，規線與標示的作用就是把它界定成獨立區塊，不讓它冒充內文。沒有廣告可投放時整個版位收起（`:has(.ad-mount:empty)`），不留一個標著「廣告」的空框。

## Syralit 對映（實作參考）

`syralit.toml [theme]`：`accent = up`、`background_color = paper`、`secondary_background_color = paper`（同紙面，不做卡面色）、`text_color = ink`、`border_color = rule`、`link_color = link`、`radius = "0px"`、`button_radius = "0px"`、`font = sans 序列`、`heading_font = serif 序列`、`red_color = up`、`green_color = down`、mode = "system" 並提供上表深色 token。版面細節（規線、雙欄、欄頭底線）用自訂樣式實作。

## Do's and Don'ts

- ✅ 新增元件時先問「報紙會怎麼排」：用規線與字級，不加卡片與陰影。
- ✅ 資料數字用 tabular-nums；日期是報告身分，永遠顯眼。
- ❌ 不用 emoji 當 icon；方向符號用 CSS 三角形或 ▲▼ 排版字元。
- ❌ 不用圓角、陰影、漸層、紫色系。
- ❌ 不把紅綠用在多空語意以外的裝飾上；不反轉紅漲綠跌。
- ❌ 不加行銷 CTA、註冊引導——這是刊物，不是 landing page。廣告版位不在此列：它是營收來源而非本站的行銷引導，但必須維持被規線框住、標示清楚、且只有一個的狀態，不得散佈到其他區塊或偽裝成內文。
