package provider

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	tokenExchangePath        = "/v3beta1/auth/token"
	grantTypeTokenExchange   = "urn:ietf:params:oauth:grant-type:token-exchange"
	subjectTokenTypeJWT      = "urn:ietf:params:oauth:token-type:jwt"
	tokenTypeAccessToken     = "urn:ietf:params:oauth:token-type:access_token"
	tokenRefreshBeforeExpiry = time.Minute
)

// oidcTokenSource exchanges a workload identity JWT for a short-lived service
// user token (RFC 8693) and exchanges again shortly before that token expires.
type oidcTokenSource struct {
	BaseURL       string
	ServiceUserID string
	UserAgent     string
	HTTPClient    *http.Client
	// SubjectToken is the workload JWT.
	SubjectToken string
	Now          func() time.Time

	mu        sync.Mutex
	token     string
	expiresAt time.Time
}

func (s *oidcTokenSource) Token(ctx context.Context) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.token != "" && s.Now().Before(s.expiresAt.Add(-tokenRefreshBeforeExpiry)) {
		return s.token, nil
	}

	form := url.Values{
		"grant_type":           {grantTypeTokenExchange},
		"subject_token":        {s.SubjectToken},
		"subject_token_type":   {subjectTokenTypeJWT},
		"requested_token_type": {tokenTypeAccessToken},
		"service_user_id":      {s.ServiceUserID},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		strings.TrimRight(s.BaseURL, "/")+tokenExchangePath, strings.NewReader(form.Encode()))
	if err != nil {
		return "", fmt.Errorf("creating token exchange request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if s.UserAgent != "" {
		req.Header.Set("User-Agent", s.UserAgent)
	}

	resp, err := s.HTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("executing token exchange request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("reading token exchange response: %w", err)
	}

	if resp.StatusCode >= 400 {
		var oauthErr struct {
			Error            string `json:"error"`
			ErrorDescription string `json:"error_description"`
		}
		detail := string(body)
		if json.Unmarshal(body, &oauthErr) == nil && oauthErr.Error != "" {
			detail = oauthErr.Error
			if oauthErr.ErrorDescription != "" {
				detail += ": " + oauthErr.ErrorDescription
			}
		}
		return "", &APIError{StatusCode: resp.StatusCode, Detail: detail}
	}

	var exchanged struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int64  `json:"expires_in"`
	}
	if err := json.Unmarshal(body, &exchanged); err != nil {
		return "", fmt.Errorf("parsing token exchange response: %w", err)
	}
	if exchanged.AccessToken == "" {
		return "", fmt.Errorf("token exchange response has no access_token")
	}

	s.token = exchanged.AccessToken
	s.expiresAt = s.Now().Add(time.Duration(exchanged.ExpiresIn) * time.Second)
	return s.token, nil
}

// isPlanPhaseToken reports whether the terraform_run_phase claim of an HCP
// Terraform or Terraform Enterprise workload identity token is plan. The
// token is not verified here.
func isPlanPhaseToken(subjectToken string) bool {
	parts := strings.Split(subjectToken, ".")
	if len(parts) != 3 {
		return false
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return false
	}
	var claims struct {
		RunPhase string `json:"terraform_run_phase"`
	}
	return json.Unmarshal(payload, &claims) == nil && claims.RunPhase == "plan"
}
