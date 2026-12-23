package site

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"fmt"
	"net/http"
	"time"
)

//go:embed assets/editorial-sectors-v1.webp
var editorialIllustrations []byte

//go:embed assets/favicon.ico
var favicon []byte

//go:embed assets/apple-touch-icon.png
var appleTouchIcon []byte

// EditorialIllustrationHandler serves the newspaper artwork bundled into the binary.
func EditorialIllustrationHandler() http.Handler {
	return assetHandler("image/webp", editorialIllustrations)
}

// FaviconHandler serves the browser tab icon. The ICO holds one drawing per size,
// each aligned to its own pixel grid, so browsers never have to scale the thin rules.
func FaviconHandler() http.Handler {
	return assetHandler("image/x-icon", favicon)
}

// AppleTouchIconHandler serves the icon iOS uses when the site is added to the home screen.
func AppleTouchIconHandler() http.Handler {
	return assetHandler("image/png", appleTouchIcon)
}

func assetHandler(contentType string, content []byte) http.Handler {
	etag := fmt.Sprintf(`"%x"`, sha256.Sum256(content))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		w.Header().Set("ETag", etag)
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(content))
	})
}
