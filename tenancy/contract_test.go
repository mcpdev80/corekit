// SPDX-License-Identifier: Apache-2.0

package tenancy_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/mcpdev80/corekit/tenancy"
)

func TestOnlySelectedTenantRolesAreResolved(t *testing.T) {
	memberships := []tenancy.Membership{{TenantID: "a", Role: "reader"}, {TenantID: "b", Role: "writer"}}
	got, err := tenancy.ResolveForTenant("subject", "a", memberships)
	if err != nil || got.TenantID != "a" || !reflect.DeepEqual(got.Roles, []string{"reader"}) {
		t.Fatal("selected membership was not isolated")
	}
	if _, err := tenancy.ResolveForTenant("subject", "unknown", memberships); !errors.Is(err, tenancy.ErrNoMembership) {
		t.Fatal("unknown tenant accepted")
	}
	if _, err := tenancy.ResolveForTenant("subject", "", memberships); !errors.Is(err, tenancy.ErrInvalidMembership) {
		t.Fatal("missing tenant accepted")
	}
	ctx := tenancy.WithContext(context.Background(), got)
	got.Roles[0] = "changed"
	snapshot, ok := tenancy.FromContext(ctx)
	if !ok || snapshot.Roles[0] != "reader" {
		t.Fatal("scope snapshot mutated")
	}
	snapshot.Roles[0] = "changed again"
	snapshot, _ = tenancy.FromContext(ctx)
	if snapshot.Roles[0] != "reader" {
		t.Fatal("scope context exposed mutable state")
	}
}
