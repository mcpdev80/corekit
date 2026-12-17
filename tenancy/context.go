// SPDX-License-Identifier: Apache-2.0
// Adapted and modified for CoreKit from BaseHarbor (Apache-2.0).
// See docs/reuse.md for source attribution and changes.

// Package tenancy resolves a request against authoritative, caller-supplied memberships.
package tenancy

import (
	"context"
	"errors"
	"sort"
)

type contextKey string

const tenantContextKey contextKey = "corekit:tenancy:context"

var (
	ErrNoMembership      = errors.New("no tenant membership")
	ErrAmbiguousTenant   = errors.New("ambiguous tenant membership")
	ErrInvalidMembership = errors.New("invalid tenant membership")
)

// Context is the resolved tenant scope for one authenticated request.
type Context struct {
	TenantID           string
	ExternalIdentityID string
	Roles              []string
}

// Membership is the provider-neutral membership input used during resolution.
type Membership struct {
	TenantID string
	Role     string
}

// WithContext stores a resolved tenant context in a context.Context.
func WithContext(ctx context.Context, tenant *Context) context.Context {
	return context.WithValue(ctx, tenantContextKey, clone(tenant))
}

// FromContext returns the resolved tenant scope when present.
func FromContext(ctx context.Context) (*Context, bool) {
	value := ctx.Value(tenantContextKey)
	tenant, ok := value.(*Context)
	return clone(tenant), ok && tenant != nil
}

// Resolve converts memberships for one external identity into a single tenant scope.
// Multiple memberships are allowed only when they all belong to the same tenant.
// Roles are deduplicated and sorted. Any ambiguity fails closed.
func Resolve(externalIdentityID string, memberships []Membership) (*Context, error) {
	if externalIdentityID == "" {
		return nil, ErrInvalidMembership
	}
	if len(memberships) == 0 {
		return nil, ErrNoMembership
	}

	var tenantID string
	roleSet := make(map[string]struct{}, len(memberships))

	for _, membership := range memberships {
		if membership.TenantID == "" || membership.Role == "" {
			return nil, ErrInvalidMembership
		}
		if tenantID == "" {
			tenantID = membership.TenantID
		} else if membership.TenantID != tenantID {
			return nil, ErrAmbiguousTenant
		}
		roleSet[membership.Role] = struct{}{}
	}

	roles := make([]string, 0, len(roleSet))
	for role := range roleSet {
		roles = append(roles, role)
	}
	sort.Strings(roles)

	return &Context{
		TenantID:           tenantID,
		ExternalIdentityID: externalIdentityID,
		Roles:              roles,
	}, nil
}

// ResolveForTenant aggregates roles only for the explicitly selected tenant.
// The caller must supply memberships obtained for the already authenticated
// external identity from a trusted store. A requested ID is not a grant.
func ResolveForTenant(externalIdentityID, requestedTenant string, memberships []Membership) (*Context, error) {
	if externalIdentityID == "" || requestedTenant == "" {
		return nil, ErrInvalidMembership
	}
	selected := make([]Membership, 0)
	for _, m := range memberships {
		if m.TenantID == "" || m.Role == "" {
			return nil, ErrInvalidMembership
		}
		if m.TenantID == requestedTenant {
			selected = append(selected, m)
		}
	}
	return Resolve(externalIdentityID, selected)
}

func clone(tenant *Context) *Context {
	if tenant == nil {
		return nil
	}
	out := *tenant
	out.Roles = append([]string(nil), tenant.Roles...)
	return &out
}
