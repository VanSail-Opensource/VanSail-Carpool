package httpapi

import (
	"errors"
	"net/http"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/aiassisted"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/platform/database"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/xnode"
)

func (s *Server) aiAssistedOTP(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	if !s.requireOnboarded(w, r, user) {
		return
	}
	var input struct {
		Name string `json:"name"`
	}
	if r.ContentLength != 0 && decodeJSON(w, r, &input) != nil {
		s.aiAssistedFailure(w, r, aiassisted.ErrName)
		return
	}
	otp, err := s.deps.AIAssisted.IssueOTP(user, input.Name)
	if err != nil {
		s.aiAssistedFailure(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, otp)
}

func (s *Server) aiAssistedList(w http.ResponseWriter, r *http.Request) {
	items, err := s.deps.AIAssisted.List(r.Context(), currentUser(r))
	if err != nil {
		s.aiAssistedFailure(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) aiAssistedRevoke(w http.ResponseWriter, r *http.Request) {
	if err := s.deps.AIAssisted.Revoke(r.Context(), currentUser(r), chiURLParam(r, "id")); err != nil {
		s.aiAssistedFailure(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) aiAssistedExchange(w http.ResponseWriter, r *http.Request) {
	var input struct {
		OTP string `json:"otp"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1024)
	if decodeJSON(w, r, &input) != nil {
		s.aiAssistedFailure(w, r, aiassisted.ErrCredential)
		return
	}
	issued, err := s.deps.AIAssisted.Exchange(r.Context(), input.OTP)
	if err != nil {
		s.aiAssistedFailure(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, issued)
}

func (s *Server) aiAssistedRenew(w http.ResponseWriter, r *http.Request) {
	issued, err := s.deps.AIAssisted.Renew(r.Context(), aiBearer(r))
	if err != nil {
		s.aiAssistedFailure(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, issued)
}

func (s *Server) aiAssistedFailure(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, aiassisted.ErrCredential):
		w.Header().Set("WWW-Authenticate", `Bearer realm="VanSail AI assisted control"`)
		s.writeError(w, r, http.StatusUnauthorized, "AI_CREDENTIAL_INVALID", "The delegated credential is invalid or has expired.")
	case errors.Is(err, aiassisted.ErrName):
		s.writeError(w, r, http.StatusUnprocessableEntity, "AI_NAME_INVALID", "Use an assistant name of up to 80 characters.")
	case errors.Is(err, aiassisted.ErrLimit):
		s.writeError(w, r, http.StatusConflict, "AI_CREDENTIAL_LIMIT", "The delegation limit has been reached.")
	default:
		s.writeError(w, r, http.StatusServiceUnavailable, "AI_CONTROL_UNAVAILABLE", "AI assisted control is temporarily unavailable.")
	}
}

func (s *Server) aiAssistedBalance(w http.ResponseWriter, r *http.Request) {
	balance, err := s.deps.Store.Balance(r.Context(), currentUser(r).ID)
	if err != nil {
		s.writeError(w, r, http.StatusInternalServerError, "BALANCE_UNAVAILABLE", "Balance could not be loaded.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"balance": balance})
}

func (s *Server) aiAssistedOperation(w http.ResponseWriter, r *http.Request) {
	receipt, err := s.deps.Store.ProviderOperationForOwner(r.Context(), chiURLParam(r, "id"), currentUser(r).ID)
	if errors.Is(err, database.ErrNotFound) || (err == nil && receipt.Kind != xnode.RoutingOperationKind) {
		s.writeError(w, r, http.StatusNotFound, "OPERATION_NOT_FOUND", "The routing operation could not be found.")
		return
	}
	if err != nil {
		s.writeError(w, r, http.StatusServiceUnavailable, "OPERATION_UNAVAILABLE", "The routing operation could not be loaded.")
		return
	}
	writeJSON(w, http.StatusOK, receipt)
}
