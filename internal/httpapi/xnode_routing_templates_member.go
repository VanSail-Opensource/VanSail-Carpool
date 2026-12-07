package httpapi

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/routingmatch"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/xnode"
)

func (s *Server) xnodeMemberRoutingTemplates(w http.ResponseWriter, r *http.Request) {
	value, err := s.deps.XNode.OwnedRoutingTemplates(r.Context(), currentUser(r).ID)
	if err != nil {
		s.xnodeRoutingError(w, r, err)
		return
	}
	privateSubscriptionHeaders(w)
	writeJSON(w, http.StatusOK, value)
}

func (s *Server) xnodeCreateMemberRoutingTemplate(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Revision int64              `json:"revision"`
		ID       string             `json:"id,omitempty"`
		Name     string             `json:"name"`
		Match    routingmatch.Match `json:"match"`
	}
	if decodeJSON(w, r, &input) != nil {
		s.xnodeError(w, r, xnode.ErrInvalid)
		return
	}
	result, err := s.deps.XNode.CreateOwnedRoutingTemplate(r.Context(), currentUser(r).ID, xnode.MemberRoutingTemplateInput{
		Revision: input.Revision,
		ID:       input.ID,
		Name:     input.Name,
		Match:    input.Match,
	})
	if err != nil {
		s.xnodeRoutingError(w, r, err)
		return
	}
	privateSubscriptionHeaders(w)
	writeJSON(w, http.StatusCreated, result)
}

func (s *Server) xnodeUpdateMemberRoutingTemplate(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Revision int64              `json:"revision"`
		Name     string             `json:"name"`
		Match    routingmatch.Match `json:"match"`
	}
	if decodeJSON(w, r, &input) != nil {
		s.xnodeError(w, r, xnode.ErrInvalid)
		return
	}
	id := strings.TrimSpace(chiURLParam(r, "id"))
	result, err := s.deps.XNode.UpdateOwnedRoutingTemplate(r.Context(), currentUser(r).ID, id, xnode.MemberRoutingTemplateInput{
		Revision: input.Revision,
		Name:     input.Name,
		Match:    input.Match,
	})
	if err != nil {
		s.xnodeRoutingError(w, r, err)
		return
	}
	privateSubscriptionHeaders(w)
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) xnodeDeleteMemberRoutingTemplate(w http.ResponseWriter, r *http.Request) {
	revText := strings.TrimSpace(r.URL.Query().Get("revision"))
	revision, err := strconv.ParseInt(revText, 10, 64)
	if revText == "" || err != nil || revision < 0 {
		s.xnodeError(w, r, xnode.ErrInvalid)
		return
	}
	id := strings.TrimSpace(chiURLParam(r, "id"))
	result, err := s.deps.XNode.DeleteOwnedRoutingTemplate(r.Context(), currentUser(r).ID, id, revision)
	if err != nil {
		s.xnodeRoutingError(w, r, err)
		return
	}
	privateSubscriptionHeaders(w)
	writeJSON(w, http.StatusOK, result)
}
