package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/aiassisted"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/apitoken"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/model"
	"github.com/go-chi/chi/v5"
)

func TestAIAssistedDelegationHTTP(t *testing.T) {
	f := newMemberHourlyFixture(t)
	server := f.server
	server.deps.AIAssisted = aiassisted.New(server.deps.Store)
	server.deps.APITokens = apitoken.New(server.deps.Store, []int64{f.user.TelegramID})
	if _, err := server.deps.Store.DB().Exec(`UPDATE users SET role='admin' WHERE id=$1`, f.user.ID); err != nil {
		t.Fatal(err)
	}
	router := f.router.(chi.Router)
	router.Group(func(r chi.Router) {
		r.Use(server.requireSignedRequest, server.requireSession, server.requireCaptcha)
		server.mountAIAssistedMembers(r)
	})
	server.mountAIAssisted(router)
	f.router = server.securityHeaders(router)
	api := func(method, path, body, bearer string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		if bearer != "" {
			r.Header.Set("Authorization", "Bearer "+bearer)
		}
		w := httptest.NewRecorder()
		f.router.ServeHTTP(w, r)
		return w
	}
	apiKey := func(method, path, body, bearer, key string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+bearer)
		r.Header.Set("Idempotency-Key", key)
		w := httptest.NewRecorder()
		f.router.ServeHTTP(w, r)
		return w
	}
	const owner = "/api/v1/me/ai-assisted-control"
	w := f.request(t, "POST", owner+"/otp", `{"name":"assistant A"}`, "", true)
	var code aiassisted.OTP
	if w.Code != 201 || w.Header().Get("Cache-Control") != "no-store" || json.Unmarshal(w.Body.Bytes(), &code) != nil || code.Code == "" {
		t.Fatal("signed member could not issue a private code", w.Code)
	}
	exchange := `{"otp":"` + code.Code + `"}`
	w = api("POST", aiAssistedBase+"/exchange", exchange, "")
	var issued aiassisted.Issued
	if w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" || json.Unmarshal(w.Body.Bytes(), &issued) != nil || issued.Token == "" {
		t.Fatal("exchange failed", w.Code)
	}
	if w := api("POST", aiAssistedBase+"/exchange", exchange, ""); w.Code != 401 {
		t.Fatal("OTP replay", w.Code)
	}
	if w := f.request(t, "GET", aiAssistedBase+"/docs", "", "", true); w.Code != 401 {
		t.Fatal("cookie admitted on bearer namespace", w.Code)
	}
	for _, tc := range []struct {
		method, path, body string
		status             int
	}{
		{"GET", aiAssistedBase + "/docs", "", 200},
		{"GET", aiAssistedBase + "/docs/authentication", "", 200},
		{"GET", aiAssistedBase + "/balance", "", 200},
		{"PATCH", aiAssistedBase + "/preferences", `{"includeNodePrices":false}`, 200},
		{"PATCH", aiAssistedBase + "/preferences", `{"userId":"another-owner","includeNodePrices":true}`, 400},
		{"GET", owner + "/tokens", "", 401},
		{"POST", owner + "/otp", "{}", 401},
		{"DELETE", owner + "/tokens/" + issued.Item.ID, "", 401},
		{"POST", "/api/v1/admin-access/links", "{}", 401},
		{"GET", aiAssistedBase + "/admin/users", "", 404},
		{"POST", aiAssistedBase + "/hourly/activate", `{}`, 400},
		{"GET", aiAssistedBase + "/internal-squads", "", 200},
		{"PUT", aiAssistedBase + "/internal-squads/missing", `{}`, 400},
		{"GET", aiAssistedBase + "/group-member-tag", "", 502},
	} {
		if w := api(tc.method, tc.path, tc.body, issued.Token); w.Code != tc.status {
			t.Errorf("%s %s: %d want %d", tc.method, tc.path, w.Code, tc.status)
		}
	}
	if w := api("GET", aiAssistedBase+"/docs", "", issued.Token); !strings.Contains(w.Body.String(), `"slug":"hosts-and-subscription"`) || !strings.Contains(w.Body.String(), `"slug":"diy-center"`) || !strings.Contains(w.Body.String(), `"slug":"new-and-returning-members"`) || !strings.Contains(w.Body.String(), `"slug":"settings"`) {
		t.Fatal("expanded assistant guides are missing from the index", w.Code)
	}
	if w := apiKey("POST", aiAssistedBase+"/hourly/enrollments/missing/disable", `{"policyVersion":"`+strings.Repeat("a", 64)+`"}`, issued.Token, "ai-hourly-disable"); w.Code != 404 {
		t.Fatal("delegated hourly disable escaped owner scope", w.Code, w.Body.String())
	}
	// The latest hourly commerce is delegated with the same owner-scoped
	// revisions, idempotency and receipt the signed Mini App uses.
	activation := `{"groupId":"member-hourly","policyVersion":"` + f.policy.Version + `","offerRevision":"1"}`
	w = apiKey("POST", aiAssistedBase+"/hourly/activate", activation, issued.Token, "ai-hourly-activation")
	var hourlyReceipt model.OperationReceipt
	if w.Code != http.StatusAccepted || json.Unmarshal(w.Body.Bytes(), &hourlyReceipt) != nil || hourlyReceipt.ID == "" {
		t.Fatal("delegated hourly activation was not queued", w.Code, w.Body.String())
	}
	if w := api("GET", aiAssistedBase+"/operations/"+hourlyReceipt.ID, "", issued.Token); w.Code != 200 || !strings.Contains(w.Body.String(), `"xnode_hourly_activate"`) {
		t.Fatal("delegated hourly receipt was not readable", w.Code, w.Body.String())
	}
	if w := api("GET", aiAssistedBase+"/purchases/missing/refund", "", issued.Token); w.Code != 404 || !strings.Contains(w.Body.String(), "PURCHASE_NOT_FOUND") {
		t.Fatal("delegated refund quote escaped owner scope", w.Code, w.Body.String())
	}
	if w := api("GET", aiAssistedBase+"/purchases/missing/early-activation", "", issued.Token); w.Code != 422 || !strings.Contains(w.Body.String(), "PURCHASE_OPERATION_INELIGIBLE") {
		t.Fatal("delegated early-activation quote escaped owner scope", w.Code, w.Body.String())
	}
	prefs, err := server.deps.Store.UserPreferences(context.Background(), f.user.ID)
	if err != nil || prefs.IncludeNodePrices {
		t.Fatal("delegated change did not reach owner", err)
	}
	w = f.request(t, "GET", owner+"/tokens", "", "", true)
	if w.Code != 200 || !strings.Contains(w.Body.String(), issued.Item.ID) || strings.Contains(w.Body.String(), issued.Token) {
		t.Fatal("invalid member metadata response", w.Code)
	}
	w = api("POST", aiAssistedBase+"/renew", "", issued.Token)
	var renewed aiassisted.Issued
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &renewed) != nil || renewed.Token == "" || renewed.Token == issued.Token {
		t.Fatal("renew did not rotate secret", w.Code)
	}
	if w := api("GET", aiAssistedBase+"/docs", "", issued.Token); w.Code != 401 {
		t.Fatal("rotated bearer admitted", w.Code)
	}
	w = f.request(t, "DELETE", owner+"/tokens/"+issued.Item.ID, "", "", true)
	if w.Code != http.StatusNoContent {
		t.Fatal("member revocation failed", w.Code)
	}
	if w := api("GET", aiAssistedBase+"/docs", "", renewed.Token); w.Code != 401 {
		t.Fatal("revoked grant admitted", w.Code)
	}
}
