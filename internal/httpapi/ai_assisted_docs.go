package httpapi

import (
	"net/http"

	assistdocs "github.com/VanSail-Opensource/VanSail-Carpool/docs/ai-assisted-control"
)

func (s *Server) aiAssistedDocs(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"items": assistdocs.Index()})
}

func (s *Server) aiAssistedDoc(w http.ResponseWriter, r *http.Request) {
	doc, ok := assistdocs.Lookup(chiURLParam(r, "slug"))
	if !ok {
		s.writeError(w, r, http.StatusNotFound, "DOCUMENT_NOT_FOUND", "This guide is unavailable.")
		return
	}
	writeJSON(w, http.StatusOK, doc)
}
