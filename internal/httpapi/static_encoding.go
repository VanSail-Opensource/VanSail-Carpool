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
		for _, candidate := range preferredEncodings(r.Header.Values("Accept-Encoding")) {
			if info, err := fs.Stat(content, name+candidate.suffix); err == nil && info.Mode().IsRegular() {
				request := r.Clone(r.Context())
				request.URL.Path += candidate.suffix
				w.Header().Set("Content-Type", mime.TypeByExtension(extension))
				w.Header().Set("Content-Encoding", candidate.encoding)
				files.ServeHTTP(writer, request)
				return
			}
		}
	}
	files.ServeHTTP(writer, r)
}

type staticEncodingCandidate struct {
	encoding string
	suffix   string
}

func preferredEncodings(headers []string) []staticEncodingCandidate {
	brQ, hasBr := -1.0, false
	gzipQ, hasGzip := -1.0, false
	wildQ, hasWild := -1.0, false
	for _, header := range headers {
		for token := range strings.SplitSeq(header, ",") {
			coding, params, _ := strings.Cut(token, ";")
			name := strings.ToLower(strings.TrimSpace(coding))
			if name != "br" && name != "gzip" && name != "*" {
				continue
			}
			quality := 1.0
			if params != "" {
				key, value, ok := strings.Cut(params, "=")
				parsed, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
				if !ok || !strings.EqualFold(strings.TrimSpace(key), "q") || err != nil || parsed < 0 || parsed > 1 {
					quality = 0
				} else {
					quality = parsed
				}
			}
			switch name {
			case "br":
				brQ, hasBr = quality, true
			case "gzip":
				gzipQ, hasGzip = quality, true
			case "*":
				wildQ, hasWild = quality, true
			}
		}
	}
	effective := func(q float64, explicit bool) float64 {
		if explicit {
			return q
		}
		if hasWild {
			return wildQ
		}
		return 0
	}
	brEff := effective(brQ, hasBr)
	gzipEff := effective(gzipQ, hasGzip)
	candidates := make([]staticEncodingCandidate, 0, 2)
	switch {
	case brEff > 0 && gzipEff > 0:
		if gzipEff > brEff {
			candidates = append(candidates,
				staticEncodingCandidate{encoding: "gzip", suffix: ".gz"},
				staticEncodingCandidate{encoding: "br", suffix: ".br"},
			)
		} else {
			candidates = append(candidates,
				staticEncodingCandidate{encoding: "br", suffix: ".br"},
				staticEncodingCandidate{encoding: "gzip", suffix: ".gz"},
			)
		}
	case brEff > 0:
		candidates = append(candidates, staticEncodingCandidate{encoding: "br", suffix: ".br"})
	case gzipEff > 0:
		candidates = append(candidates, staticEncodingCandidate{encoding: "gzip", suffix: ".gz"})
	}
	return candidates
}
