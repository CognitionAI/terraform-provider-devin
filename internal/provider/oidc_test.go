package provider

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// The client must sign API requests with the exchanged token, not the workload
// JWT, and exchange again once that token is about to expire.
func TestClient_OIDCExchangesAndRefreshes(t *testing.T) {
	exchanges := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != tokenExchangePath {
			if got, want := r.Header.Get("Authorization"), "Bearer cog_"+string(rune('0'+exchanges)); got != want {
				t.Errorf("expected %q, got %q", want, got)
			}
			_, _ = w.Write([]byte(`{}`))
			return
		}
		exchanges++
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing form: %v", err)
		}
		want := map[string]string{
			"grant_type":         "urn:ietf:params:oauth:grant-type:token-exchange",
			"subject_token":      "workload-jwt",
			"subject_token_type": "urn:ietf:params:oauth:token-type:jwt",
			"service_user_id":    "service-user-1",
		}
		for k, v := range want {
			if r.PostForm.Get(k) != v {
				t.Errorf("form %s: expected %q, got %q", k, v, r.PostForm.Get(k))
			}
		}
		if err := json.NewEncoder(w).Encode(map[string]any{
			"access_token": "cog_" + string(rune('0'+exchanges)),
			"expires_in":   300,
		}); err != nil {
			t.Errorf("encoding response: %v", err)
		}
	}))
	defer server.Close()

	now := time.Unix(1_700_000_000, 0)
	client := &Client{BaseURL: server.URL, HTTPClient: server.Client(), OIDC: &oidcTokenSource{
		BaseURL:       server.URL,
		ServiceUserID: "service-user-1",
		HTTPClient:    server.Client(),
		SubjectToken:  "workload-jwt",
		Now:           func() time.Time { return now },
	}}

	get := func() {
		t.Helper()
		var result map[string]any
		if err := client.Get(context.Background(), "/test", &result); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	}

	get()
	now = now.Add(3 * time.Minute)
	get()
	if exchanges != 1 {
		t.Fatalf("expected the token to be reused while valid, got %d exchanges", exchanges)
	}
	now = now.Add(90 * time.Second)
	get()
	if exchanges != 2 {
		t.Fatalf("expected a new exchange before expiry, got %d exchanges", exchanges)
	}
}

func TestIsPlanPhaseToken(t *testing.T) {
	jwt := func(claims string) string {
		return "e30." + base64.RawURLEncoding.EncodeToString([]byte(claims)) + ".sig"
	}
	for _, tc := range []struct {
		name, token string
		want        bool
	}{
		{"plan", jwt(`{"terraform_run_phase":"plan"}`), true},
		{"apply", jwt(`{"terraform_run_phase":"apply"}`), false},
		{"no phase claim", jwt(`{"sub":"repo:example/repo"}`), false},
		{"not a JWT", "opaque-token", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := isPlanPhaseToken(tc.token); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
