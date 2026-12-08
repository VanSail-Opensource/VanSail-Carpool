package httpapi

import (
	"net/http"
	"strings"
)

// Apply positive TTLs after FileServer resolves conditional and range requests.
// A stale asset name or an invalid range must not poison a shared cache.
type staticCacheWriter struct {
	http.ResponseWriter
	path string
}

func (w staticCacheWriter) WriteHeader(status int) {
	switch status {
	case http.StatusOK, http.StatusPartialContent, http.StatusNotModified:
		setStaticCacheHeaders(w.ResponseWriter, w.path)
	default:
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Cloudflare-CDN-Cache-Control", "no-store")
	}
	w.ResponseWriter.WriteHeader(status)
}

func staticResourcePath(path string) bool {
	return strings.HasPrefix(path, "assets/") || strings.HasPrefix(path, "fonts/") || strings.HasPrefix(path, "landing/")
}

func setStaticCacheHeaders(w http.ResponseWriter, path string) {
	browser, edge := "no-store", "no-store"
	switch {
	case path == "index.html" || path == "admin.html" || path == "subscription.html":
		browser = "no-cache, must-revalidate"
	case strings.HasPrefix(path, "assets/") && !strings.Contains(strings.TrimPrefix(path, "assets/"), "/"):
		// Vite emits content-addressed files directly into assets/. Public
		// payment icons live in a nested directory and use stable filenames.
		browser = "public, max-age=31536000, immutable"
		edge = browser
	case staticResourcePath(path):
		browser = "public, max-age=3600"
		edge = "public, max-age=86400"
	}
	w.Header().Set("Cache-Control", browser)
	w.Header().Set("Cloudflare-CDN-Cache-Control", edge)
}
