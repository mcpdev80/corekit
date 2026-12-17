// SPDX-License-Identifier: Apache-2.0

package identity_test

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/mcpdev80/corekit/identity"
)

func TestClaimSetsPreserveCaseAndNamespaces(t *testing.T) {
	p := &identity.Principal{Groups: []string{"Ops", "ops", "Ops"}, AppRoles: []string{"Ops"}}
	want := []string{"app-role:Ops", "group:Ops", "group:ops"}
	if got := p.ClaimSets(); !reflect.DeepEqual(got, want) {
		t.Fatalf("claim identity was changed: %v", got)
	}
}

func TestContextSnapshotCannotBeMutated(t *testing.T) {
	exp := time.Now().Add(time.Hour)
	p := &identity.Principal{Issuer: "https://issuer.example", Subject: "subject", Groups: []string{"viewer"}, ExpiresAt: &exp}
	ctx := identity.WithPrincipal(context.Background(), p)
	p.Groups[0] = "changed"
	p.Subject = "changed"
	exp = time.Time{}
	got, ok := identity.FromContext(ctx)
	if !ok || got.Subject != "subject" || got.Groups[0] != "viewer" || got.ExpiresAt.IsZero() {
		t.Fatal("snapshot changed")
	}
	got.Groups[0] = "changed again"
	again, ok := identity.FromContext(ctx)
	if !ok || again.Groups[0] != "viewer" {
		t.Fatal("retrieved principal changed stored state")
	}
}
