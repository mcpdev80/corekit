// SPDX-License-Identifier: Apache-2.0

package consumer_test

import (
	"context"
	"errors"
	"testing"

	"github.com/mcpdev80/corekit/authorization"
	"github.com/mcpdev80/corekit/credential"
	"github.com/mcpdev80/corekit/identity"
	"github.com/mcpdev80/corekit/tenancy"
)

func TestExternalScopedConsumer(t *testing.T) {
	// Test-only principal from a simulated trusted authentication boundary.
	ctx := identity.WithPrincipal(context.Background(), &identity.Principal{Issuer: "https://issuer.example", Subject: "user", IssuerVerified: true})
	p, ok := identity.FromContext(ctx)
	if !ok {
		t.Fatal("missing principal")
	}
	scope, err := tenancy.ResolveForTenant(p.Subject, "tenant-a", []tenancy.Membership{
		{TenantID: "tenant-a", Role: "reader"},
		{TenantID: "tenant-b", Role: "writer"},
	})
	if err != nil {
		t.Fatal(err)
	}
	policy, err := authorization.NewService(map[string]authorization.Rule{
		"reader": {Allow: []authorization.Permission{"read"}},
		"writer": {Allow: []authorization.Permission{"write"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !policy.Allowed(scope.Roles, "read") || policy.Allowed(scope.Roles, "write") {
		t.Fatal("scope isolation failed")
	}
	if _, err := credential.Resolve(ctx, credential.NoopBroker{}, "opaque-ref", scope.TenantID); !errors.Is(err, credential.ErrBrokerNotConfigured) {
		t.Fatal("unconfigured credentials must fail closed")
	}
}
