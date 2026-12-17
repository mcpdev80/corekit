// SPDX-License-Identifier: Apache-2.0

package consumer_test

import (
	"errors"
	"testing"

	"github.com/mcpdev80/corekit/oidc"
	"github.com/mcpdev80/corekit/schema"
)

func TestExternalConfigurationConsumer(t *testing.T) {
	id := "https://schemas.example/config"
	registry, err := schema.New(map[string][]byte{id: []byte(`{"$schema":"https://json-schema.org/draft/2020-12/schema","$id":"https://schemas.example/config","type":"object","required":["issuer"]}`)})
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.Validate(id, map[string]any{"issuer": "https://identity.example"}); err != nil {
		t.Fatal(err)
	}
	if err := (oidc.Config{Issuer: "https://identity.example", ClientIDs: []string{"app"}}).Validate(); err != nil {
		t.Fatal(err)
	}
	if err := (oidc.Config{Issuer: "http://identity.example", ClientIDs: []string{"app"}}).Validate(); !errors.Is(err, oidc.ErrInvalidIssuer) {
		t.Fatal("insecure OIDC configuration accepted")
	}
}
