// SPDX-License-Identifier: Apache-2.0
// Adapted and modified for CoreKit from BaseHarbor (Apache-2.0).
// See docs/reuse.md for source attribution and changes.

// Package oidc verifies ID tokens with the standard go-oidc SDK.
// It is not an OAuth login flow, token issuer, or access-token verifier.
package oidc

import (
	"errors"
	"net/url"
	"strings"
	"time"
)

var (
	ErrInvalidIssuer   = errors.New("invalid OIDC issuer")
	ErrMissingAudience = errors.New("missing OIDC audience")
	ErrInvalidConfig   = errors.New("invalid OIDC configuration")
	ErrDiscoveryFailed = errors.New("OIDC discovery failed")
	ErrInvalidToken    = errors.New("invalid ID token")
)

// Config belongs to a trusted administrator. Endpoints must not be arbitrary
// user input. Consumers own egress policy and the browser authorization flow.
type Config struct {
	Issuer            string
	ClientIDs         []string
	GroupClaims       []string
	RoleClaims        []string
	SigningAlgorithms []string
	TrustPEM          []byte
	HTTPTimeout       time.Duration
}

// Expectation binds verification to the client and nonce of one login attempt.
// The consumer generates, securely binds and consumes the nonce and separately
// verifies OAuth state, PKCE, token exchange and any requested max_age.
type Expectation struct {
	ClientID string
	Nonce    string
}

func httpsURL(raw string) (*url.URL, bool) {
	u, err := url.Parse(raw)
	return u, err == nil && u.Scheme == "https" && u.Hostname() != "" &&
		u.User == nil && u.Fragment == "" && u.Opaque == "" && strings.TrimSpace(raw) == raw
}

// Validate rejects incomplete or insecure configuration.
func (c Config) Validate() error {
	u, ok := httpsURL(c.Issuer)
	if !ok || u.RawQuery != "" || u.ForceQuery {
		return ErrInvalidIssuer
	}
	if len(c.ClientIDs) == 0 {
		return ErrMissingAudience
	}
	for _, client := range c.ClientIDs {
		if client == "" || strings.TrimSpace(client) != client {
			return ErrMissingAudience
		}
	}
	for _, names := range [][]string{c.GroupClaims, c.RoleClaims} {
		for _, name := range names {
			if name == "" || strings.TrimSpace(name) != name {
				return ErrInvalidConfig
			}
		}
	}
	for _, alg := range c.SigningAlgorithms {
		switch alg {
		case "RS256", "RS384", "RS512", "PS256", "PS384", "PS512", "ES256", "ES384", "ES512", "EdDSA":
		default:
			return ErrInvalidConfig
		}
	}
	if c.HTTPTimeout < 0 {
		return ErrInvalidConfig
	}
	return nil
}
