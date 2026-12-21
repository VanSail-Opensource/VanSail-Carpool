package httpapi

import (
	"net/http"
	"strconv"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/xnode"
	wire "github.com/VanSail-Opensource/X-Node/pkg/protocol"
)

func (s *Server) adminAbusePolicy(w http.ResponseWriter, r *http.Request) {
	global, err := s.deps.XNode.Global(r.Context())
	if err != nil {
		s.xnodeError(w, r, err)
		return
	}
	policy := wire.DefaultAbusePolicy()
	if global.AbusePolicy != nil {
		policy = *global.AbusePolicy
	}
	writeJSON(w, http.StatusOK, policy)
}

func (s *Server) adminSaveAbusePolicy(w http.ResponseWriter, r *http.Request) {
	var policy wire.AbusePolicy
	if decodeJSON(w, r, &policy) != nil || policy.Validate() != nil {
		s.xnodeError(w, r, xnode.ErrInvalid)
		return
	}
	global, err := s.deps.XNode.Global(r.Context())
	if err != nil {
		s.xnodeError(w, r, err)
		return
	}
	policy.PolicyVersion++
	global.AbusePolicy = &policy
	if err := s.deps.XNode.SaveGlobal(r.Context(), currentUser(r).ID, global); err != nil {
		s.xnodeError(w, r, err)
		return
	}
	if s.deps.XNodeMaster != nil {
		_ = s.deps.XNodeMaster.PushAbusePolicy(policy)
	}
	writeJSON(w, http.StatusOK, policy)
}

func (s *Server) adminAbuseOverride(w http.ResponseWriter, r *http.Request) {
	var input struct {
		UserID          string `json:"userId"`
		Action          string `json:"action"`
		Reason          string `json:"reason"`
		DurationSeconds int    `json:"durationSeconds"`
	}
	if decodeJSON(w, r, &input) != nil || input.UserID == "" || input.Action == "" {
		s.xnodeError(w, r, xnode.ErrInvalid)
		return
	}
	if err := s.deps.XNodeMaster.SendAbuseOverride(r.Context(), input.UserID, input.Action, input.Reason, input.DurationSeconds); err != nil {
		s.xnodeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) adminAbuseEvents(w http.ResponseWriter, r *http.Request) {
	limit := 50
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			limit = parsed
		}
	}
	events, err := s.deps.Store.ListXNodeAbuseEvents(r.Context(), limit)
	if err != nil {
		s.writeError(w, r, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "Could not load abuse events.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"events": events})
}

func (s *Server) adminUserAdvanced(w http.ResponseWriter, r *http.Request) {
	userID := chiURLParam(r, "userId")
	state, err := s.deps.XNode.AdvancedStatus(r.Context(), userID)
	if err != nil {
		s.advancedError(w, r, err)
		return
	}
	logs, err := s.deps.Store.UserAbuseTierLogs(r.Context(), userID)
	if err != nil {
		s.writeError(w, r, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "Could not load abuse tier logs.")
		return
	}
	var maxScore *float64
	var maxTier uint8
	var nodeName string
	if s.deps.XNodeMaster != nil {
		if m, err := s.deps.XNodeMaster.UserMetrics(r.Context(), userID); err == nil {
			maxScore = m.MaxAbuseScore
			maxTier = m.MaxAbuseTier
			nodeName = m.MaxAbuseNodeName
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"state":    state,
		"maxScore": maxScore,
		"maxTier":  maxTier,
		"nodeName": nodeName,
		"logs":     logs,
	})
}

func (s *Server) adminUserAdvancedReset(w http.ResponseWriter, r *http.Request) {
	userID := chiURLParam(r, "userId")
	state, err := s.deps.XNode.DisableAdvanced(r.Context(), userID, true)
	if err != nil {
		s.advancedError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, state)
}

func (s *Server) adminUserAdvancedClearCooldown(w http.ResponseWriter, r *http.Request) {
	userID := chiURLParam(r, "userId")
	state, err := s.deps.XNode.ClearAdvancedCooldown(r.Context(), userID)
	if err != nil {
		s.advancedError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, state)
}

func (s *Server) adminDatabaseStorageHealth(w http.ResponseWriter, r *http.Request) {
	snap, err := s.deps.Store.StorageHealth(r.Context())
	if err != nil {
		s.writeError(w, r, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "Could not load database storage health.")
		return
	}
	writeJSON(w, http.StatusOK, snap)
}
