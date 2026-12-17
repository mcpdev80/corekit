// SPDX-License-Identifier: Apache-2.0
// Adapted and modified for CoreKit from BaseHarbor (Apache-2.0).
// See docs/reuse.md for source attribution and changes.

package oidc

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	sdk "github.com/coreos/go-oidc/v3/oidc"
)

func TestVerifierBindsTokenToClientAndNonce(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	const issuer = "https://issuer.example"
	cfg := Config{Issuer: issuer, ClientIDs: []string{"client-a", "client-b"}, GroupClaims: []string{"groups"}, RoleClaims: []string{"custom_roles"}}
	keySet := &sdk.StaticKeySet{PublicKeys: []crypto.PublicKey{&key.PublicKey}}
	v, err := newVerifier(cfg, func(client string, algorithms []string) *sdk.IDTokenVerifier {
		return sdk.NewVerifier(issuer, keySet, &sdk.Config{ClientID: client, SupportedSigningAlgs: algorithms})
	})
	if err != nil {
		t.Fatal(err)
	}
	expected := Expectation{ClientID: "client-a", Nonce: "test-nonce"}
	now := time.Now()
	claims := func() map[string]any {
		return map[string]any{
			"iss": issuer, "sub": "subject-1", "aud": "client-a",
			"exp": now.Add(time.Hour).Unix(), "iat": now.Add(-time.Minute).Unix(),
			"nonce": "test-nonce", "groups": []string{"Ops", "ops"}, "custom_roles": "employee",
			"roles": []string{"ignored"},
		}
	}
	good := signTestIDToken(t, key, claims())
	principal, err := v.Verify(context.Background(), good, expected)
	if err != nil || principal.Issuer != issuer || principal.Subject != "subject-1" ||
		!principal.IssuerVerified || !reflect.DeepEqual(principal.Groups, []string{"Ops", "ops"}) ||
		!reflect.DeepEqual(principal.AppRoles, []string{"employee"}) {
		t.Fatal("verified claims not returned")
	}
	cases := []struct {
		name  string
		alter func(map[string]any)
	}{
		{"wrong audience", func(c map[string]any) { c["aud"] = "other" }},
		{"wrong issuer", func(c map[string]any) { c["iss"] = "https://other.example" }},
		{"expired", func(c map[string]any) { c["exp"] = now.Add(-time.Hour).Unix() }},
		{"missing issue time", func(c map[string]any) { delete(c, "iat") }},
		{"wrong nonce", func(c map[string]any) { c["nonce"] = "other-nonce" }},
		{"missing nonce", func(c map[string]any) { delete(c, "nonce") }},
		{"untrusted audience", func(c map[string]any) {
			c["aud"] = []string{"client-a", "untrusted"}
			c["azp"] = "client-a"
		}},
		{"missing azp", func(c map[string]any) { c["aud"] = []string{"client-a", "client-b"} }},
		{"wrong azp", func(c map[string]any) {
			c["aud"] = []string{"client-a", "client-b"}
			c["azp"] = "client-b"
		}},
		{"invalid group shape", func(c map[string]any) { c["groups"] = map[string]any{"unexpected": true} }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := claims()
			tc.alter(c)
			if _, err := v.Verify(context.Background(), signTestIDToken(t, key, c), expected); !errors.Is(err, ErrInvalidToken) {
				t.Fatal("invalid token accepted")
			}
		})
	}
	c := claims()
	c["aud"] = []string{"client-a", "client-b"}
	c["azp"] = "client-a"
	if _, err := v.Verify(context.Background(), signTestIDToken(t, key, c), expected); err != nil {
		t.Fatal("valid authorized party rejected")
	}
	if _, err := v.Verify(context.Background(), good, Expectation{ClientID: "client-b", Nonce: expected.Nonce}); !errors.Is(err, ErrInvalidToken) {
		t.Fatal("client mismatch accepted")
	}
	otherKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := v.Verify(context.Background(), signTestIDToken(t, otherKey, claims()), expected); !errors.Is(err, ErrInvalidToken) {
		t.Fatal("invalid signature accepted")
	}
	if _, err := v.Verify(context.Background(), "", expected); !errors.Is(err, ErrInvalidToken) {
		t.Fatal("empty token accepted")
	}
}

func TestTLSDiscoveryAndRealJWKSVerification(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/.well-known/openid-configuration" {
			issuer := "https://" + r.Host
			_ = json.NewEncoder(w).Encode(map[string]any{
				"issuer": issuer, "jwks_uri": issuer + "/keys",
				"id_token_signing_alg_values_supported": []string{"RS256"},
			})
			return
		}
		if r.URL.Path == "/keys" {
			_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{{
				"kty": "RSA", "alg": "RS256", "use": "sig",
				"n": base64.RawURLEncoding.EncodeToString(key.N.Bytes()),
				"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes()),
			}}})
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()
	cfg := Config{Issuer: server.URL, ClientIDs: []string{"client"}}
	if _, err := New(context.Background(), cfg); !errors.Is(err, ErrDiscoveryFailed) {
		t.Fatal("untrusted TLS was accepted")
	}
	cfg.TrustPEM = pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})
	v, err := New(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	claims := map[string]any{"iss": server.URL, "sub": "subject", "aud": "client",
		"iat": time.Now().Unix(), "exp": time.Now().Add(time.Hour).Unix(), "nonce": "nonce"}
	if _, err := v.Verify(context.Background(), signTestIDToken(t, key, claims), Expectation{ClientID: "client", Nonce: "nonce"}); err != nil {
		t.Fatal(err)
	}
}

func TestInsecureConfigRejected(t *testing.T) {
	for _, issuer := range []string{"http://issuer.example", "https://user@issuer.example", "https://issuer.example#fragment"} {
		if err := (Config{Issuer: issuer, ClientIDs: []string{"client"}}).Validate(); !errors.Is(err, ErrInvalidIssuer) {
			t.Fatal("insecure issuer accepted")
		}
	}
	if err := (Config{Issuer: "https://issuer.example", ClientIDs: []string{"client"}, SigningAlgorithms: []string{"none"}}).Validate(); err == nil {
		t.Fatal("insecure signing algorithm accepted")
	}
}

func signTestIDToken(t *testing.T, key *rsa.PrivateKey, claims map[string]any) string {
	t.Helper()
	header, err := json.Marshal(map[string]any{"alg": "RS256", "typ": "JWT"})
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(claims)
	if err != nil {
		t.Fatal(err)
	}
	encode := base64.RawURLEncoding.EncodeToString
	signingInput := encode(header) + "." + encode(payload)
	digest := sha256.Sum256([]byte(signingInput))
	signature, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	return signingInput + "." + encode(signature)
}
