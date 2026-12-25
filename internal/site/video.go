package site

import sy "github.com/HazelnutParadise/syralit"

const (
	channelURL = "https://www.youtube.com/@briefast"
	// uploadsPlaylistID 是頻道 ID（UCNsXQVT43kJNpxL66OYUxIg）把開頭 UC 換成 UU，
	// 也就是 YouTube 替每個頻道自動維護的「上傳的影片」清單，新片排在最前面。
	uploadsPlaylistID = "UUNsXQVT43kJNpxL66OYUxIg"
)

// channelVideo 嵌入頻道的上傳清單，播放器一打開就是最新一支，出新片不用改網站。
// 網站伺服器不向 YouTube 要資料，所以 YouTube 出問題時只有播放器那一格受影響。
//
// 播放器直接放原生的，不用封面圖加自動播放代替：YouTube 只把從播放器自己的
// 播放鍵開始的觀看算進觀看次數。loading="lazy" 讓播放器等讀者捲到附近才載入。
// referrerpolicy 不能拿掉，YouTube 收不到來源網址會拒播（錯誤 153）。
//
// 區塊裡的文字要適用於頻道的每一支影片，所以沿用頻道副標，不描述影片的形式或內容。
const channelVideo = `<div class="briefast shell"><section class="section channel-video" data-section="video">` +
	`<div class="section-head"><h2>產業趨勢影片</h2><span class="note">Briefast YouTube 頻道最新一支</span></div>` +
	`<div class="video"><div class="video-frame"><iframe src="https://www.youtube-nocookie.com/embed/videoseries?list=` + uploadsPlaylistID + `&amp;hl=zh-TW&amp;playsinline=1"` +
	` title="Briefast YouTube 頻道最新影片" loading="lazy" referrerpolicy="strict-origin-when-cross-origin"` +
	` allow="encrypted-media; fullscreen; picture-in-picture; web-share" allowfullscreen></iframe></div>` +
	`<div class="video-text"><p>掌握產業與股市脈動</p>` +
	`<a href="` + channelURL + `" rel="noopener" target="_blank">到 YouTube 頻道看全部影片 →</a></div></div>` +
	`</section></div>`

// embedChannelVideo 用固定 key 的 sy.Embed 掛載，不併進報告的 sy.HTML：晨報或法說會
// 更新、連線中斷重連都會重建 sy.HTML 的內容，併在裡面的播放器會被重新載入，看到
// 一半的影片就斷了。
func (s *Site) embedChannelVideo() {
	sy.Embed(channelVideo, sy.Key("channel-video"))
}
