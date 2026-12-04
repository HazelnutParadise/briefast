package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/HazelnutParadise/briefast/internal/admin"
	briefapi "github.com/HazelnutParadise/briefast/internal/api"
	"github.com/HazelnutParadise/briefast/internal/routinefire"
	"github.com/HazelnutParadise/briefast/internal/seo"
	"github.com/HazelnutParadise/briefast/internal/site"
	"github.com/HazelnutParadise/briefast/internal/store"
	sy "github.com/HazelnutParadise/syralit"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	databasePath := os.Getenv("BRIEFAST_DB_PATH")
	if databasePath == "" {
		databasePath = "data/briefast.db"
	}
	s, err := store.Open(databasePath)
	if err != nil {
		return err
	}
	defer s.Close()

	handler := newHandler(s)
	addr := listenAddr(appConfig())
	log.Printf("Briefast listening on http://%s", addr)
	return http.ListenAndServe(addr, handler)
}

// appConfig 是全站唯一的設定來源。ResolveConfig 會把 syralit.toml 與內建預設
// 套進來，這是嵌入模式下取得設定的正確途徑——sy.GetOption 只在 page function
// 執行期間反映服務中的設定，在這裡呼叫會拿到未解析的零值。
func appConfig() sy.Config {
	return sy.ResolveConfig(sy.Config{Title: "Briefast"})
}

// listenAddr 抽成獨立函式，讓測試不必啟動伺服器就能驗證綁定位址。
func listenAddr(cfg sy.Config) string {
	return fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
}

func newHandler(s *store.Store) http.Handler {
	cfg := appConfig()
	public := site.New(s)
	adminApp := admin.New(s)

	// 公開頁各自帶自己的 DocumentFunc 產生每頁中繼資料；後台不帶，因此沒有中繼
	// 資料，但仍沿用 syralit.toml 的語言設定。
	crawler := seo.Deps{Reports: s, Config: seo.Config{SiteURL: os.Getenv("BRIEFAST_SITE_URL")}}
	homeCfg, historyCfg, conferenceCfg := cfg, cfg, cfg
	homeCfg.DocumentFunc = crawler.DocumentFunc(seo.PageHome)
	historyCfg.DocumentFunc = crawler.DocumentFunc(seo.PageHistory)
	conferenceCfg.DocumentFunc = crawler.DocumentFunc(seo.PageConference)

	home := sy.Handler(homeCfg, public.Home)
	history := sy.Handler(historyCfg, public.History)
	conference := sy.Handler(conferenceCfg, public.Conference)
	adminHandler := sy.Handler(cfg, adminApp.Page)

	mux := http.NewServeMux()
	mux.Handle("GET /assets/editorial-sectors-v1.webp", site.EditorialIllustrationHandler())
	briefapi.Mount(mux, briefapi.Routes(s, public, routineHook(s)))
	mux.Handle("GET /robots.txt", crawler.RobotsHandler())
	mux.Handle("GET /sitemap.xml", crawler.SitemapHandler())
	mux.Handle("/", home)
	mux.Handle("/history/", http.StripPrefix("/history", history))
	mux.Handle("/conference/", http.StripPrefix("/conference", conference))
	mux.Handle("/admin/", http.StripPrefix("/admin", adminHandler))
	mux.HandleFunc("GET /history", trailingSlash("/history/"))
	mux.HandleFunc("GET /conference", trailingSlash("/conference/"))
	mux.HandleFunc("GET /admin", trailingSlash("/admin/"))
	return mux
}

// routineHook fires the downstream routine after the day's first brief when
// CLAUDE_INVESTMENT_RESEARCH_NEWS_ROUTINE_URL and CLAUDE_INVESTMENT_RESEARCH_NEWS_ROUTINE_TOKEN are both set.
// The outcome goes to update_log, so it shows in /admin/ beside the ingest.
func routineHook(s *store.Store) briefapi.PublishHook {
	client := routinefire.New(routinefire.ConfigFromEnv(), func(ctx context.Context, action, date, detail string) {
		log.Printf("%s %s %s", action, date, detail)
		if err := s.AddUpdateLog(ctx, store.UpdateLog{KeyName: "routine-fire", ReportDate: date, Action: action, Detail: detail}); err != nil {
			log.Printf("routine fire: write update_log: %v", err)
		}
	})
	if client == nil {
		return nil
	}
	return client
}

func trailingSlash(path string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, path, http.StatusTemporaryRedirect)
	}
}
