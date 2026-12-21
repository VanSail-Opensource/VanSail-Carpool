package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/xnode"
	"github.com/go-chi/chi/v5/middleware"
)

func (s *Server) advancedError(w http.ResponseWriter, r *http.Request, err error) {
	var tooNew *xnode.AdvancedAccountTooNewError
	var cooldown *xnode.AdvancedCooldownError
	switch {
	case errors.Is(err, xnode.ErrAIAssistedForbidden):
		s.writeError(w, r, http.StatusForbidden, "AI_ASSISTED_FORBIDDEN", "This action requires your signed member session and cannot be performed by an AI agent.")
	case errors.As(err, &tooNew):
		writeJSON(w, http.StatusForbidden, apiError{
			Code:      "ADVANCED_ACCOUNT_TOO_NEW",
			Message:   "Your account has not met the minimum age requirement for Advanced Features.",
			Details:   map[string]string{"eligibleAt": tooNew.EligibleAt.UTC().Format(time.RFC3339)},
			RequestID: middleware.GetReqID(r.Context()),
		})
	case errors.As(err, &cooldown):
		writeJSON(w, http.StatusTooManyRequests, apiError{
			Code:      "ADVANCED_COOLDOWN_ACTIVE",
			Message:   "Advanced Features are in a 24-hour cooldown window.",
			Details:   map[string]string{"cooldownUntil": cooldown.Until.UTC().Format(time.RFC3339)},
			RequestID: middleware.GetReqID(r.Context()),
		})
	case errors.Is(err, xnode.ErrWarningTooFast):
		s.writeError(w, r, http.StatusForbidden, "ADVANCED_WARNING_TOO_FAST", "Please read the safety notice for at least 5 seconds before confirming.")
	case errors.Is(err, xnode.ErrWarningTokenInvalid):
		s.writeError(w, r, http.StatusUnprocessableEntity, "ADVANCED_WARNING_TOKEN_INVALID", "The confirmation token is invalid, expired, or already used. Please restart.")
	case errors.Is(err, xnode.ErrAdvancedRequired):
		s.writeError(w, r, http.StatusForbidden, "ADVANCED_FEATURE_REQUIRED", "Enable Advanced Features before using this setting.")
	default:
		s.xnodeError(w, r, err)
	}
}

func (s *Server) memberAbuseLogs(w http.ResponseWriter, r *http.Request) {
	view, err := s.deps.XNode.MemberAbuseLogs(r.Context(), currentUser(r).ID)
	if err != nil {
		s.advancedError(w, r, err)
		return
	}
	privateSubscriptionHeaders(w)
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) advancedStatus(w http.ResponseWriter, r *http.Request) {
	st, err := s.deps.XNode.AdvancedStatus(r.Context(), currentUser(r).ID)
	if err != nil {
		s.advancedError(w, r, err)
		return
	}
	privateSubscriptionHeaders(w)
	writeJSON(w, http.StatusOK, st)
}

func (s *Server) advancedWarningSession(w http.ResponseWriter, r *http.Request) {
	token, expiresAt, err := s.deps.XNode.IssueAdvancedWarningSession(r.Context(), currentUser(r).ID)
	if err != nil {
		s.advancedError(w, r, err)
		return
	}
	privateSubscriptionHeaders(w)
	writeJSON(w, http.StatusOK, map[string]any{
		"warningToken":      token,
		"minReadSeconds":    5,
		"expiresAt":         expiresAt.UTC(),
		"warningAckVersion": xnode.WarningAckVersion,
	})
}

func (s *Server) advancedEnable(w http.ResponseWriter, r *http.Request) {
	var input struct {
		WarningToken string `json:"warningToken"`
	}
	if decodeJSON(w, r, &input) != nil || input.WarningToken == "" {
		s.xnodeError(w, r, xnode.ErrInvalid)
		return
	}
	st, err := s.deps.XNode.EnableAdvanced(r.Context(), currentUser(r).ID, input.WarningToken)
	if err != nil {
		s.advancedError(w, r, err)
		return
	}
	privateSubscriptionHeaders(w)
	writeJSON(w, http.StatusOK, st)
}

func (s *Server) advancedDisable(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireIdempotencyKey(w, r); !ok {
		return
	}
	st, err := s.deps.XNode.DisableAdvanced(r.Context(), currentUser(r).ID, true)
	if err != nil {
		s.advancedError(w, r, err)
		return
	}
	privateSubscriptionHeaders(w)
	writeJSON(w, http.StatusOK, st)
}

func (s *Server) advancedUpdateNetwork(w http.ResponseWriter, r *http.Request) {
	var input struct {
		FingerprintProfile string `json:"fingerprintProfile"`
		EIMNATEnabled      bool   `json:"eimNatEnabled"`
	}
	if decodeJSON(w, r, &input) != nil {
		s.xnodeError(w, r, xnode.ErrInvalid)
		return
	}
	st, err := s.deps.XNode.UpdateAdvancedNetwork(r.Context(), currentUser(r).ID, input.FingerprintProfile, input.EIMNATEnabled)
	if err != nil {
		s.advancedError(w, r, err)
		return
	}
	privateSubscriptionHeaders(w)
	writeJSON(w, http.StatusOK, st)
}

func (s *Server) advancedAbuseBreakdown(w http.ResponseWriter, r *http.Request) {
	view, err := s.deps.XNodeMaster.InspectUserAbuseBreakdown(r.Context(), currentUser(r).ID)
	if err != nil {
		s.advancedError(w, r, err)
		return
	}
	privateSubscriptionHeaders(w)
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) xnodeMemberMetricsStream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		s.xnodeMemberMetrics(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	userID := currentUser(r).ID
	send := func() bool {
		value, err := s.deps.XNodeMaster.UserMetrics(r.Context(), userID)
		if err != nil {
			return false
		}
		raw, err := json.Marshal(value)
		if err != nil {
			return false
		}
		if _, err := fmt.Fprintf(w, "event: metrics\ndata: %s\n\n", raw); err != nil {
			return false
		}
		flusher.Flush()
		return true
	}
	if !send() {
		return
	}
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			if !send() {
				return
			}
		}
	}
}
