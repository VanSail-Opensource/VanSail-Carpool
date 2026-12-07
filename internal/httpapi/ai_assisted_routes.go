package httpapi

import (
	"context"
	"net/http"
	"strings"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/aiassisted"
	"github.com/go-chi/chi/v5"
)

const aiAssistedBase = "/api/v1/ai-assisted-control"

func (s *Server) mountAIAssistedMembers(router chi.Router) {
	router.Route("/api/v1/me/ai-assisted-control", func(member chi.Router) {
		member.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if len(r.Header.Values("Authorization")) != 0 || browserScopedRequest(r) {
					s.writeError(w, r, http.StatusForbidden, "MEMBER_SESSION_REQUIRED", "Use your signed member session to manage AI assisted control.")
					return
				}
				next.ServeHTTP(w, r)
			})
		})
		member.Post("/otp", s.aiAssistedOTP)
		member.Get("/tokens", s.aiAssistedList)
		member.Delete("/tokens/{id}", s.aiAssistedRevoke)
	})
}

// Mount only reviewed member handlers. Cookies, admin API tokens and general member routes
// are intentionally outside this router. Adding a route to the Mini App does not expose it here.
func (s *Server) mountAIAssisted(router chi.Router) {
	router.Route(aiAssistedBase, func(ai chi.Router) {
		ai.With(s.limitAuthentication).Post("/exchange", s.aiAssistedExchange)
		ai.Group(func(member chi.Router) {
			member.Use(s.requireAIAssistedBearer, s.requireCaptcha, asDelegatedMember)
			member.Post("/renew", s.aiAssistedRenew)
			member.Get("/docs", s.aiAssistedDocs)
			member.Get("/docs/{slug}", s.aiAssistedDoc)
			member.Get("/balance", s.aiAssistedBalance)
			member.Get("/ledger", s.ledger)
			member.Get("/purchases", s.purchases)
			member.Get("/catalog", s.catalog)
			member.Get("/hourly", s.memberHourly)
			member.Post("/hourly/activate", s.memberHourlyActivate)
			member.Post("/hourly/enrollments/{id}/disable", s.memberHourlyDisable)
			member.Get("/purchases/{id}/early-activation", s.memberEarlyActivationQuote)
			member.Get("/purchases/{id}/refund", s.memberRefundQuote)
			member.Get("/preferences", s.userPreferences)
			member.Patch("/preferences", s.updateUserPreferences)
			member.Get("/display-currency", s.displayCurrency)
			member.Put("/display-currency", s.updateDisplayCurrency)
			member.Get("/group-member-tag", s.groupMemberTag)
			member.Put("/group-member-tag", s.updateGroupMemberTag)
			member.Get("/internal-squads", s.memberComboControls)
			member.Put("/internal-squads/{uuid}", s.memberSwitchSquad)
			member.Get("/subscription", s.memberSubscription)
			member.Get("/operations/{id}", s.aiAssistedOperation)
			if s.deps.XNode != nil {
				member.Put("/subscription/hosts/{id}/name", s.saveOwnedHostName)
				member.Get("/payg", s.ownedPAYG)
				member.Get("/usage/breakdown", s.ownedUsageBreakdown)
				member.Get("/diy", s.xnodeDIY)
				member.Post("/diy/preview", s.xnodePreviewDIY)
				member.Put("/diy", s.xnodeSaveDIY)
				member.Get("/routing", s.xnodeRoutingPlan)
				member.Post("/routing/preview", s.xnodePreviewRoutingPlan)
				member.Put("/routing", s.xnodeSaveRoutingPlan)
				member.Get("/routing/templates", s.xnodeMemberRoutingTemplates)
				member.Post("/routing/templates", s.xnodeCreateMemberRoutingTemplate)
				member.Put("/routing/templates/{id}", s.xnodeUpdateMemberRoutingTemplate)
				member.Delete("/routing/templates/{id}", s.xnodeDeleteMemberRoutingTemplate)
			}
		})
	})
}

func aiBearer(r *http.Request) string {
	fields := strings.Fields(r.Header.Get("Authorization"))
	if len(r.Header.Values("Authorization")) != 1 || len(fields) != 2 || !strings.EqualFold(fields[0], "Bearer") {
		return ""
	}
	return fields[1]
}

func (s *Server) requireAIAssistedBearer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw := aiBearer(r)
		if raw == "" {
			s.aiAssistedFailure(w, r, aiassisted.ErrCredential)
			return
		}
		principal, err := s.deps.AIAssisted.Authenticate(r.Context(), raw)
		if err != nil {
			s.aiAssistedFailure(w, r, err)
			return
		}
		if err := s.requests.CheckBearer(r, principal.ID, false); err != nil {
			s.writeRequestAuthError(w, r, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(principal.Bind(r.Context()), userContextKey, principal.User)))
	})
}

// Apply member-only privileges after the owner's normal entry challenge has been checked.
func asDelegatedMember(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := currentUser(r)
		user.Role = "user"
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userContextKey, user)))
	})
}
