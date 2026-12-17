// SPDX-License-Identifier: Apache-2.0
// Adapted and modified for CoreKit from BaseHarbor (Apache-2.0).
// See docs/reuse.md for source attribution and changes.

// Package identity represents authenticated principals without implementing authentication.
package identity

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"time"
)

type contextKey string

const principalContextKey contextKey = "corekit:identity:principal"

// Principal is the provider-neutral authenticated identity used by a consumer.
// Issuer + Subject form the stable external identity key.
//
// Groups and AppRoles are provider-neutral claim sets extracted from a verified
// OIDC/JWT id token. They feed the bounded claim/policy chain that maps an
// authenticated identity onto tenant/resource/operation permissions;
// they never grant a right on their own and are only meaningful when the
// token that produced them verified against its issuer.
type Principal struct {
	Issuer         string     `json:"issuer"`
	Subject        string     `json:"subject"`
	Audience       []string   `json:"audience,omitempty"`
	Assurance      string     `json:"assurance,omitempty"`
	Methods        []string   `json:"authentication_methods,omitempty"`
	ExpiresAt      *time.Time `json:"expires_at,omitempty"`
	Groups         []string   `json:"groups,omitempty"`
	AppRoles       []string   `json:"app_roles,omitempty"`
	IssuerVerified bool       `json:"issuer_verified"`
}

// ClaimSets returns the claim-derived role input as a single sorted,
// de-duplicated slice. Groups and AppRoles are namespaced so a group named the
// same as an app-role cannot be confused, and an empty principal yields no
// roles. This is the bounded view the policy chain consumes. Claim names are preserved exactly, including case.
func (p *Principal) ClaimSets() []string {
	if p == nil {
		return nil
	}
	set := make(map[string]struct{})
	for _, g := range p.Groups {
		if g != "" {
			set["group:"+g] = struct{}{}
		}
	}
	for _, r := range p.AppRoles {
		if r != "" {
			set["app-role:"+r] = struct{}{}
		}
	}
	if len(set) == 0 {
		return nil
	}
	roles := make([]string, 0, len(set))
	for role := range set {
		roles = append(roles, role)
	}
	sort.Strings(roles)
	return roles
}

// WithPrincipal stores a snapshot from a trusted authentication boundary.
// It does not validate tokens, and must never be called with untrusted input.
func WithPrincipal(ctx context.Context, principal *Principal) context.Context {
	return context.WithValue(ctx, principalContextKey, clone(principal))
}

// FromContext returns the authenticated principal when one is present.
func FromContext(ctx context.Context) (*Principal, bool) {
	value := ctx.Value(principalContextKey)
	principal, ok := value.(*Principal)
	return clone(principal), ok && principal != nil
}

// String returns a logging-safe representation and never includes token material.
func (p *Principal) String() string {
	if p == nil {
		return "<nil>"
	}
	return fmt.Sprintf("Principal{verified:%t}", p.IssuerVerified)
}

// JSON returns identity metadata for authorized internal consumers only.
// This includes personal information and roles; do not log or publish it by default.
func JSON(principal *Principal) string {
	if principal == nil {
		return "{}"
	}
	data, err := json.Marshal(principal)
	if err != nil {
		return "{}"
	}
	return string(data)
}

func clone(p *Principal) *Principal {
	if p == nil {
		return nil
	}
	out := *p
	out.Audience = append([]string(nil), p.Audience...)
	out.Methods = append([]string(nil), p.Methods...)
	out.Groups = append([]string(nil), p.Groups...)
	out.AppRoles = append([]string(nil), p.AppRoles...)
	if p.ExpiresAt != nil {
		expires := *p.ExpiresAt
		out.ExpiresAt = &expires
	}
	return &out
}
