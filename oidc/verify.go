// SPDX-License-Identifier: Apache-2.0
// Adapted and modified for CoreKit from BaseHarbor (Apache-2.0).
// See docs/reuse.md for source attribution and changes.

package oidc

import (
	"context"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"net/http"
	"sort"
	"time"

	sdk "github.com/coreos/go-oidc/v3/oidc"
	"github.com/mcpdev80/corekit/identity"
)

// Verifier uses upstream discovery, JWKS and signature verification with
// explicitly configured clients. It has no insecure verification mode.
type Verifier struct {
	issuer  string
	clients map[string]*sdk.IDTokenVerifier
	groups  []string
	roles   []string
}

// New discovers the configured HTTPS issuer. TrustPEM, if supplied, is additive
// to the platform trust pool. The HTTP client bounds discovery and JWKS requests.
func New(ctx context.Context, cfg Config) (*Verifier, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	transport := &http.Transport{
		Proxy:             http.ProxyFromEnvironment,
		ForceAttemptHTTP2: true,
		TLSClientConfig:   &tls.Config{MinVersion: tls.VersionTLS12},
	}
	if len(cfg.TrustPEM) != 0 {
		pool, err := x509.SystemCertPool()
		if err != nil || pool == nil || !pool.AppendCertsFromPEM(cfg.TrustPEM) {
			return nil, ErrInvalidConfig
		}
		transport.TLSClientConfig.RootCAs = pool
	}
	timeout := cfg.HTTPTimeout
	if timeout == 0 {
		timeout = 10 * time.Second
	}
	client := &http.Client{
		Transport: transport,
		Timeout:   timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if _, ok := httpsURL(req.URL.String()); !ok || len(via) >= 10 {
				return ErrDiscoveryFailed
			}
			return nil
		},
	}
	providerCtx := sdk.ClientContext(ctx, client)
	provider, err := sdk.NewProvider(providerCtx, cfg.Issuer)
	if err != nil {
		transport.CloseIdleConnections()
		return nil, ErrDiscoveryFailed
	}
	var metadata struct {
		JWKS string `json:"jwks_uri"`
	}
	if err := provider.Claims(&metadata); err != nil {
		transport.CloseIdleConnections()
		return nil, ErrDiscoveryFailed
	}
	if _, ok := httpsURL(metadata.JWKS); !ok {
		transport.CloseIdleConnections()
		return nil, ErrDiscoveryFailed
	}
	return newVerifier(cfg, func(clientID string, algorithms []string) *sdk.IDTokenVerifier {
		return provider.VerifierContext(providerCtx, &sdk.Config{ClientID: clientID, SupportedSigningAlgs: algorithms})
	})
}

func newVerifier(cfg Config, makeVerifier func(string, []string) *sdk.IDTokenVerifier) (*Verifier, error) {
	if err := cfg.Validate(); err != nil || makeVerifier == nil {
		return nil, ErrInvalidConfig
	}
	algorithms := append([]string(nil), cfg.SigningAlgorithms...)
	if len(algorithms) == 0 {
		algorithms = []string{"RS256"}
	}
	out := &Verifier{
		issuer:  cfg.Issuer,
		clients: make(map[string]*sdk.IDTokenVerifier),
		groups:  append([]string(nil), cfg.GroupClaims...),
		roles:   append([]string(nil), cfg.RoleClaims...),
	}
	for _, clientID := range cfg.ClientIDs {
		if _, ok := out.clients[clientID]; !ok {
			out.clients[clientID] = makeVerifier(clientID, algorithms)
			if out.clients[clientID] == nil {
				return nil, ErrInvalidConfig
			}
		}
	}
	return out, nil
}

// Verify validates one ID token against an expected client and nonce. It
// returns only verified identity metadata and never grants application rights.
func (v *Verifier) Verify(ctx context.Context, rawToken string, expected Expectation) (*identity.Principal, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if v == nil || rawToken == "" || expected.ClientID == "" || expected.Nonce == "" {
		return nil, ErrInvalidToken
	}
	verifier := v.clients[expected.ClientID]
	if verifier == nil {
		return nil, ErrInvalidToken
	}
	token, err := verifier.Verify(ctx, rawToken)
	if err != nil || token == nil || token.Issuer != v.issuer || token.Subject == "" ||
		token.IssuedAt.IsZero() || token.IssuedAt.After(time.Now().Add(time.Minute)) ||
		subtle.ConstantTimeCompare([]byte(token.Nonce), []byte(expected.Nonce)) != 1 {
		return nil, ErrInvalidToken
	}
	for _, audience := range token.Audience {
		if v.clients[audience] == nil {
			return nil, ErrInvalidToken
		}
	}
	var claims map[string]json.RawMessage
	if err := token.Claims(&claims); err != nil {
		return nil, ErrInvalidToken
	}
	azp, present := claims["azp"]
	if present || len(token.Audience) > 1 {
		var party string
		if !present || json.Unmarshal(azp, &party) != nil || party != expected.ClientID {
			return nil, ErrInvalidToken
		}
	}
	groups, err := stringClaims(claims, v.groups)
	if err != nil {
		return nil, ErrInvalidToken
	}
	roles, err := stringClaims(claims, v.roles)
	if err != nil {
		return nil, ErrInvalidToken
	}
	var metadata struct {
		ACR string   `json:"acr"`
		AMR []string `json:"amr"`
	}
	if err := token.Claims(&metadata); err != nil {
		return nil, ErrInvalidToken
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	expiry := token.Expiry
	return &identity.Principal{
		Issuer:         token.Issuer,
		Subject:        token.Subject,
		Audience:       append([]string(nil), token.Audience...),
		Assurance:      metadata.ACR,
		Methods:        append([]string(nil), metadata.AMR...),
		ExpiresAt:      &expiry,
		Groups:         groups,
		AppRoles:       roles,
		IssuerVerified: true,
	}, nil
}

// stringClaims accepts only explicitly selected claim names and string values.
func stringClaims(claims map[string]json.RawMessage, names []string) ([]string, error) {
	seen := make(map[string]struct{})
	for _, name := range names {
		raw, ok := claims[name]
		if !ok {
			continue
		}
		var single string
		if err := json.Unmarshal(raw, &single); err == nil {
			if single != "" {
				seen[single] = struct{}{}
			}
			continue
		}
		var values []string
		if err := json.Unmarshal(raw, &values); err != nil {
			return nil, ErrInvalidToken
		}
		for _, value := range values {
			if value != "" {
				seen[value] = struct{}{}
			}
		}
	}
	if len(seen) == 0 {
		return nil, nil
	}
	out := make([]string, 0, len(seen))
	for value := range seen {
		out = append(out, value)
	}
	sort.Strings(out)
	return out, nil
}
