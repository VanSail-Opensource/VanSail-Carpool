package httpapi

import (
	"errors"
	"net/http"
	"time"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/xnode"
)

func (s *Server) xnodeNodeLogs(w http.ResponseWriter, r *http.Request) {
	privateSubscriptionHeaders(w)
	w.Header().Add("Vary", "Accept")
	nodeID := chiURLParam(r, "id")
	if r.Header.Get("Accept") == "application/gzip" {
		stream, err := s.deps.XNodeMaster.LogArchive(r.Context(), nodeID)
		if err != nil {
			s.xnodeError(w, r, err)
			return
		}
		if err := http.NewResponseController(w).SetWriteDeadline(time.Now().Add(5 * time.Minute)); err != nil && !errors.Is(err, http.ErrNotSupported) {
			s.xnodeError(w, r, xnode.ErrUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/gzip")
		w.Header().Set("Content-Disposition", `attachment; filename="xnode-logs.jsonl.gz"`)
		output := &downloadWriter{response: w}
		if err := stream(output); err != nil {
			if !output.started {
				w.Header().Del("Content-Disposition")
				s.xnodeError(w, r, xnode.ErrUnavailable)
				return
			}
			// A truncated multi-member gzip can otherwise look like a successful download.
			s.deps.Logger.Warn("X-Node archive download interrupted", "error_code", "XNODE_LOG_ARCHIVE_READ")
			panic(http.ErrAbortHandler)
		}
		return
	}
	logs, err := s.deps.XNodeMaster.Logs(r.Context(), nodeID)
	if err != nil {
		s.xnodeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, logs)
}
