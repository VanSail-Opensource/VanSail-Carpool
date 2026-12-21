package httpapi

import (
	"net/http"
	"strconv"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/xnode"
	"github.com/go-chi/chi/v5"
)

func (s *Server) mountXNodeMembers(router chi.Router) {
	if s.deps.XNode == nil {
		return
	}
	router.Get("/api/v1/payg", s.ownedPAYG)
	router.Get("/api/v1/payg/history", s.ownedPAYGHistory)
	router.Get("/api/v1/usage/breakdown", s.ownedUsageBreakdown)
	router.Get("/api/v1/me/abuse-logs", s.memberAbuseLogs)
	router.Put("/api/v1/subscription/hosts/{id}/name", s.saveOwnedHostName)
	router.Route("/api/v1/advanced", func(router chi.Router) {
		router.Get("/status", s.advancedStatus)
		router.Post("/warning-session", s.advancedWarningSession)
		router.Post("/enable", s.advancedEnable)
		router.Post("/disable", s.advancedDisable)
		router.Put("/network", s.advancedUpdateNetwork)
		router.Get("/abuse-score/breakdown", s.advancedAbuseBreakdown)
	})
	router.Route("/api/v1/xnode", func(router chi.Router) {
		router.Get("/diy", s.xnodeDIY)
		router.Post("/diy/preview", s.xnodePreviewDIY)
		router.Put("/diy", s.xnodeSaveDIY)
		router.Get("/metrics", s.xnodeMemberMetrics)
		router.Get("/metrics/stream", s.xnodeMemberMetricsStream)
		router.Get("/subscription", s.xnodeOwnedSubscription)
		router.Get("/routing", s.xnodeRoutingPlan)
		router.Put("/routing", s.xnodeSaveRoutingPlan)
		router.Post("/routing/preview", s.xnodePreviewRoutingPlan)
		router.Get("/routing/templates", s.xnodeMemberRoutingTemplates)
		router.Post("/routing/templates", s.xnodeCreateMemberRoutingTemplate)
		router.Put("/routing/templates/{id}", s.xnodeUpdateMemberRoutingTemplate)
		router.Delete("/routing/templates/{id}", s.xnodeDeleteMemberRoutingTemplate)
	})
}
func (s *Server) xnodeMemberMetrics(w http.ResponseWriter, r *http.Request) {
	value, err := s.deps.XNodeMaster.UserMetrics(r.Context(), currentUser(r).ID)
	if err != nil {
		s.xnodeError(w, r, err)
		return
	}
	privateSubscriptionHeaders(w)
	writeJSON(w, http.StatusOK, value)
}
func (s *Server) xnodeOwnedSubscription(w http.ResponseWriter, r *http.Request) {
	privateSubscriptionHeaders(w)
	user := currentUser(r)
	value, err := s.readAuthenticatedNativeSubscription(r.Context(), user, func() (xnode.SubscriptionMetadata, error) {
		return s.deps.XNode.OwnedSubscription(r.Context(), user.ID)
	})
	if err != nil {
		s.xnodeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, value)
}
func privateSubscriptionHeaders(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
}
func (s *Server) xnodeBearerMetadata(w http.ResponseWriter, r *http.Request) {
	privateSubscriptionHeaders(w)
	value, err := s.deps.XNode.BearerMetadata(r.Context(), chiURLParam(r, "token"))
	if err != nil {
		s.xnodeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, value)
}
func (s *Server) xnodeBearerSubscription(w http.ResponseWriter, r *http.Request) {
	privateSubscriptionHeaders(w)
	query := r.URL.Query()
	raw, metadata, err := s.deps.XNode.BearerSubscriptionForClient(r.Context(), chiURLParam(r, "token"), query.Get("format"), r.UserAgent(), query.Get("template"))
	if err != nil {
		s.xnodeError(w, r, err)
		return
	}
	w.Header().Set("X-Subscription-Format", metadata.SelectedFormat)
	w.Header().Add("Vary", "User-Agent")
	if s.subscriptionSpecialResponse(w, r, metadata) {
		return
	}
	w.Header().Set("Content-Type", map[string]string{"base64": "text/plain; charset=utf-8", "stash": "text/yaml; charset=utf-8", "native": "text/plain; charset=utf-8", "xray": "application/json", "sing-box": "application/json", "clash": "text/yaml; charset=utf-8"}[metadata.SelectedFormat])
	expire := int64(0)
	if metadata.ExpiresAt != nil {
		expire = metadata.ExpiresAt.Unix()
	}
	w.Header().Set("Subscription-Userinfo", "upload=0; download="+metadata.UsedBytes+"; total="+metadata.LimitBytes+"; expire="+strconv.FormatInt(expire, 10))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(raw)
}
