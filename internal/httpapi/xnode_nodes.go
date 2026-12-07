package httpapi

import (
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/xnode"
	"net/http"
)

func (s *Server) xnodeNodes(w http.ResponseWriter, r *http.Request) {
	nodes, err := s.deps.XNode.Nodes(r.Context())
	if err != nil {
		s.xnodeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": nodes})
}
func (s *Server) xnodeNode(w http.ResponseWriter, r *http.Request) {
	node, settings, err := s.deps.XNode.Node(r.Context(), chiURLParam(r, "id"))
	if err != nil {
		s.xnodeError(w, r, err)
		return
	}
	privateSubscriptionHeaders(w)
	writeJSON(w, http.StatusOK, map[string]any{"node": node, "settings": settings})
}

// nodeWrite contains only administrator-editable fields. Agent identity,
// revisions and timestamps are server-owned observations, never write inputs.
type nodeWrite struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	CountryCode   string `json:"countryCode"`
	ProviderName  string `json:"providerName"`
	Enabled       bool   `json:"enabled"`
	ConfigID      string `json:"configId"`
	Mode          string `json:"mode"`
	EntryNodeID   string `json:"entryNodeId"`
	DedicatedIPv6 bool   `json:"dedicatedIpv6"`
}

func (input nodeWrite) node() xnode.Node {
	return xnode.Node{ID: input.ID, Name: input.Name, CountryCode: input.CountryCode,
		ProviderName: input.ProviderName, Enabled: input.Enabled, ConfigID: input.ConfigID,
		Mode: input.Mode, EntryNodeID: input.EntryNodeID, DedicatedIPv6: input.DedicatedIPv6}
}

func (s *Server) xnodeSaveNode(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Node     nodeWrite          `json:"node"`
		Settings xnode.NodeSettings `json:"settings"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		s.xnodeError(w, r, xnode.ErrInvalid)
		return
	}
	if id := chiURLParam(r, "id"); id != "" {
		input.Node.ID = id
	}
	node, err := s.deps.XNode.SaveNodeAs(r.Context(), input.Node.node(), input.Settings, currentUser(r).ID)
	if err != nil {
		s.xnodeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, node)
}
func (s *Server) xnodeEnrollment(w http.ResponseWriter, r *http.Request) {
	url, token, err := s.deps.XNode.EnrollmentAs(r.Context(), currentUser(r).ID, chiURLParam(r, "id"))
	if err != nil {
		s.xnodeError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusCreated, map[string]string{"masterUrl": url, "token": token})
}
func (s *Server) xnodeGroups(w http.ResponseWriter, r *http.Request) {
	items, err := s.deps.XNode.AdminGroups(r.Context())
	if err != nil {
		s.xnodeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}
func (s *Server) xnodeSaveGroup(w http.ResponseWriter, r *http.Request) {
	var item xnode.Group
	if err := decodeJSON(w, r, &item); err != nil {
		s.xnodeError(w, r, xnode.ErrInvalid)
		return
	}
	if id := chiURLParam(r, "id"); id != "" {
		item.ID = id
	}
	item, err := s.deps.XNode.SaveGroupAs(r.Context(), currentUser(r).ID, item)
	if err != nil {
		s.xnodeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}
func (s *Server) xnodeEndpoints(w http.ResponseWriter, r *http.Request) {
	items, err := s.deps.XNode.AdminEndpoints(r.Context())
	if err != nil {
		s.xnodeError(w, r, err)
		return
	}
	privateSubscriptionHeaders(w)
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}
func (s *Server) xnodeSaveEndpoint(w http.ResponseWriter, r *http.Request) {
	var item xnode.Endpoint
	if err := decodeJSON(w, r, &item); err != nil {
		s.xnodeError(w, r, xnode.ErrInvalid)
		return
	}
	if id := chiURLParam(r, "id"); id != "" {
		item.ID = id
	}
	item, err := s.deps.XNode.SaveEndpointAs(r.Context(), currentUser(r).ID, item)
	if err != nil {
		s.xnodeError(w, r, err)
		return
	}
	privateSubscriptionHeaders(w)
	writeJSON(w, http.StatusOK, item)
}
