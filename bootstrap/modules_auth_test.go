package bootstrap

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/artpar/apigate/adapters/auth"
	_ "github.com/mattn/go-sqlite3"
	"github.com/rs/zerolog"
)

// TestModuleRuntime_ModuleAPIRequiresAdmin verifies that the /mod module API
// enforces the auth declared by the core modules: the setup user is an admin,
// registered users and anonymous requests cannot manage users or settings.
func TestModuleRuntime_ModuleAPIRequiresAdmin(t *testing.T) {
	db, err := sql.Open("sqlite3", filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer db.Close()

	mr, err := NewModuleRuntime(db, nil, zerolog.Nop(), ModuleConfig{})
	if err != nil {
		t.Fatalf("NewModuleRuntime: %v", err)
	}
	defer mr.Stop(context.Background())
	if err := mr.LoadModules(context.Background(), ModuleConfig{EmbeddedModules: CoreModules()}); err != nil {
		t.Fatalf("LoadModules: %v", err)
	}
	mr.HTTP.SetTokenService(auth.NewTokenService("test-secret", time.Hour))
	h := mr.Handler()

	do := func(method, path, token string, body any) *httptest.ResponseRecorder {
		var buf bytes.Buffer
		if body != nil {
			json.NewEncoder(&buf).Encode(body)
		}
		req := httptest.NewRequest(method, path, &buf)
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	login := func(path string, body map[string]string) (token, id string) {
		rec := do("POST", path, "", body)
		var resp struct {
			Token string `json:"token"`
			User  struct {
				ID string `json:"id"`
			} `json:"user"`
		}
		json.NewDecoder(rec.Body).Decode(&resp)
		if resp.Token == "" {
			t.Fatalf("%s: no token (status %d)", path, rec.Code)
		}
		return resp.Token, resp.User.ID
	}

	adminToken, adminID := login("/auth/setup", map[string]string{"email": "owner@example.com", "password": "owner-pass-12345", "name": "Owner"})
	userToken, userID := login("/auth/register", map[string]string{"email": "cust@example.com", "password": "cust-pass-123456", "name": "Cust"})
	newAdmin := map[string]string{"email": "intruder@example.com", "role": "admin"}

	tests := []struct {
		name   string
		method string
		path   string
		token  string
		body   any
		want   int
	}{
		{"anonymous list users", "GET", "/users", "", nil, http.StatusUnauthorized},
		{"anonymous create admin", "POST", "/users", "", newAdmin, http.StatusUnauthorized},
		{"anonymous set password", "POST", "/users/" + adminID + "/set_password", "", map[string]string{"password": "hijack-pass-1234"}, http.StatusUnauthorized},
		{"anonymous list settings", "GET", "/settings", "", nil, http.StatusUnauthorized},
		{"user list users", "GET", "/users", userToken, nil, http.StatusForbidden},
		{"user create admin", "POST", "/users", userToken, newAdmin, http.StatusForbidden},
		{"user promote self", "PUT", "/users/" + userID, userToken, map[string]string{"role": "admin"}, http.StatusForbidden},
		{"user set own password", "POST", "/users/" + userID + "/set_password", userToken, map[string]string{"password": "cust-pass-456789"}, http.StatusForbidden},
		{"user set admin password", "POST", "/users/" + adminID + "/set_password", userToken, map[string]string{"password": "hijack-pass-2345"}, http.StatusForbidden},
		{"user delete owner", "DELETE", "/users/" + adminID, userToken, nil, http.StatusForbidden},
		{"user list settings", "GET", "/settings", userToken, nil, http.StatusForbidden},
		{"admin list users", "GET", "/users", adminToken, nil, http.StatusOK},
		{"admin create plan", "POST", "/plans", adminToken, map[string]string{"name": "pro"}, http.StatusCreated},
		{"admin list settings", "GET", "/settings", adminToken, nil, http.StatusOK},
		{"admin set user password", "POST", "/users/" + userID + "/set_password", adminToken, map[string]string{"password": "cust-pass-789012"}, http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if rec := do(tt.method, tt.path, tt.token, tt.body); rec.Code != tt.want {
				t.Errorf("%s %s: status = %d, want %d", tt.method, tt.path, rec.Code, tt.want)
			}
		})
	}

	// The one-time raw API key must be returned once and never cached.
	rec := do("POST", "/api_keys", adminToken, map[string]string{"user_id": userID, "name": "k1"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /api_keys: status = %d", rec.Code)
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte(`"raw_key"`)) {
		t.Error("POST /api_keys: raw_key missing in response meta")
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("POST /api_keys: Cache-Control = %q, want no-store", got)
	}

	// Secret settings must never be part of a response, not even for admins.
	if rec := do("POST", "/settings", adminToken, map[string]string{"key": "auth.jwt_secret", "value": "top-secret-value"}); rec.Code != http.StatusCreated {
		t.Fatalf("POST /settings: status = %d", rec.Code)
	}
	if rec := do("GET", "/settings", adminToken, nil); rec.Code != http.StatusOK || !bytes.Contains(rec.Body.Bytes(), []byte("auth.jwt_secret")) {
		t.Errorf("GET /settings: status = %d, setting not listed", rec.Code)
	} else if bytes.Contains(rec.Body.Bytes(), []byte("top-secret-value")) {
		t.Error("GET /settings: response contains the JWT secret")
	}
	if rec := do("GET", "/settings/auth.jwt_secret", adminToken, nil); bytes.Contains(rec.Body.Bytes(), []byte("top-secret-value")) {
		t.Error("GET /settings/auth.jwt_secret: response contains the JWT secret")
	}

	// Internal fields (password_hash, stripe_id) must never be part of a response.
	for _, path := range []string{"/users", "/users/" + userID} {
		rec := do("GET", path, adminToken, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s: status = %d", path, rec.Code)
		}
		for _, field := range []string{"password_hash", "stripe_id"} {
			if bytes.Contains(rec.Body.Bytes(), []byte(`"`+field+`"`)) {
				t.Errorf("GET %s: response contains internal field %q", path, field)
			}
		}
	}
}
