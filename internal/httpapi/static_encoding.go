package httpapi

import (
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"
)

func serveStaticFile(w http.ResponseWriter, r *http.Request, name string, files http.Handler, content fs.FS) {
	writer := staticCacheWriter{ResponseWriter: w, path: name}
	extension := path.Ext(name)
	if (extension == ".js" || extension == ".css") && strings.HasPrefix(name, "assets/") {
		w.Header().Add("Vary", "Accept-Encoding")
		if acceptsGzip(r.Header.Values("Accept-Encoding")) {
			if info, err := fs.Stat(content, name+".gz"); err == nil && info.Mode().IsRegular() {
				request := r.Clone(r.Context())
				request.URL.Path += ".gz"
				w.Header().Set("Content-Type", mime.TypeByExtension(extension))
				w.Header().Set("Content-Encoding", "gzip")
				files.ServeHTTP(writer, request)
				return
			}
		}
	}
	files.ServeHTTP(writer, r)
}

func acceptsGzip(headers []string) bool {
	wildcard := false
	for _, header := range headers {
		for token := range strings.SplitSeq(header, ",") {
			coding, params, _ := strings.Cut(token, ";")
			name := strings.ToLower(strings.TrimSpace(coding))
			if name != "gzip" && name != "*" {
				continue
			}
			enabled := true
			if params != "" {
				key, value, ok := strings.Cut(params, "=")
				quality, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
				enabled = ok && strings.EqualFold(strings.TrimSpace(key), "q") && err == nil && quality > 0 && quality <= 1
			}
			if name == "gzip" {
				return enabled
			}
			wildcard = enabled
		}
	}
	return wildcard
}
