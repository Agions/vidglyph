package media

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

var allowedExtensions = map[string]bool{
	".mp4":  true,
	".mkv":  true,
	".avi":  true,
	".mov":  true,
	".webm": true,
	".flv":  true,
	".m4v":  true,
	".wmv":  true,
	".3gp":  true,
	".ts":   true,
	".mp3":  true,
	".wav":  true,
	".m4a":  true,
	".png":  true,
	".jpg":  true,
	".jpeg": true,
	".webp": true,
}

// LocalMediaMiddleware intercepts /local-media?path=<absPath> requests and streams
// local media files with native HTTP Range (206 Partial Content) support for WKWebView/WebView2.
func LocalMediaMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/local-media" {
			next.ServeHTTP(w, r)
			return
		}

		rawPath := r.URL.Query().Get("path")
		if rawPath == "" {
			http.Error(w, "missing path query parameter", http.StatusBadRequest)
			return
		}

		cleaned := filepath.Clean(rawPath)
		if !filepath.IsAbs(cleaned) {
			http.Error(w, "path must be absolute", http.StatusForbidden)
			return
		}

		resolved, err := filepath.EvalSymlinks(cleaned)
		if err != nil {
			http.Error(w, "media file not found", http.StatusNotFound)
			return
		}

		ext := strings.ToLower(filepath.Ext(resolved))
		if !allowedExtensions[ext] {
			http.Error(w, "unsupported media extension", http.StatusForbidden)
			return
		}

		info, err := os.Stat(resolved)
		if err != nil || info.IsDir() {
			http.Error(w, "media file not found", http.StatusNotFound)
			return
		}

		w.Header().Set("Cache-Control", "no-store")
		http.ServeFile(w, r, resolved)
	})
}
