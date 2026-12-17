// SPDX-License-Identifier: Apache-2.0

package authorization_test

import (
	"testing"

	"github.com/mcpdev80/corekit/authorization"
)

func TestExplicitDenyAndImmutablePolicy(t *testing.T) {
	const read authorization.Permission = "document:read"
	rules := map[string]authorization.Rule{
		"staff":      {Allow: []authorization.Permission{read}},
		"restricted": {Deny: []authorization.Permission{read}},
	}
	policy, err := authorization.NewService(rules)
	if err != nil {
		t.Fatal(err)
	}
	rules["staff"].Allow[0] = "document:write"
	if !policy.Allowed([]string{"staff"}, read) || policy.Allowed([]string{"staff"}, "document:write") {
		t.Fatal("policy configuration not snapshotted")
	}
	for _, roles := range [][]string{{"staff", "restricted"}, {"restricted", "staff"}, {"Staff"}, nil} {
		if policy.Authorize(roles, read) == nil {
			t.Fatal("missing grant or explicit deny accepted")
		}
	}
	var unconfigured *authorization.Service
	if unconfigured.Allowed([]string{"staff"}, read) {
		t.Fatal("nil policy granted access")
	}
}

func TestInvalidPolicyRejected(t *testing.T) {
	if _, err := authorization.NewService(map[string]authorization.Rule{"role": {Allow: []authorization.Permission{""}}}); err == nil {
		t.Fatal("invalid permission accepted")
	}
	if _, err := authorization.NewService(map[string]authorization.Rule{"": {}}); err == nil {
		t.Fatal("invalid role accepted")
	}
}
