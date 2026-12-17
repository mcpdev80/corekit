// SPDX-License-Identifier: Apache-2.0

package consumer_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/mcpdev80/corekit/config"
	"github.com/mcpdev80/corekit/schema"
)

func TestExternalScopedConfigAndMigration(t *testing.T) {
	v1 := "https://schemas.example/config/v1"
	v2 := "https://schemas.example/config/v2"
	registry, err := schema.New(map[string][]byte{
		v1: []byte(`{"$schema":"https://json-schema.org/draft/2020-12/schema","$id":"https://schemas.example/config/v1","type":"object","properties":{"provider":{"type":"string"},"theme":{"enum":["light","dark"]}},"required":["provider","theme"],"additionalProperties":false}`),
		v2: []byte(`{"$schema":"https://json-schema.org/draft/2020-12/schema","$id":"https://schemas.example/config/v2","type":"object","properties":{"provider":{"type":"string"},"appearance":{"enum":["light","dark"]}},"required":["provider","appearance"],"additionalProperties":false}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	validate := func(id string) config.Validator {
		return func(d config.Document) error {
			raw, err := json.Marshal(d)
			if err != nil {
				return err
			}
			var value map[string]any
			if err := json.Unmarshal(raw, &value); err != nil {
				return err
			}
			return registry.Validate(id, value)
		}
	}
	managed := []config.Layer{{Scope: config.ScopeOrganization, Identity: "org", Values: config.Document{
		"provider": json.RawMessage(`"managed-provider"`),
		"theme":    json.RawMessage(`"light"`),
	}}}
	personal := []config.Layer{{Scope: config.ScopeUser, Identity: "user", Values: config.Document{
		"theme": json.RawMessage(`"dark"`),
	}}}
	result, err := config.Resolve(managed, personal, []string{"theme"}, validate(v1))
	if err != nil {
		t.Fatal(err)
	}
	migrated, err := config.Migrate(context.Background(), v1, v2, result.Values,
		map[string]config.Validator{v1: validate(v1), v2: validate(v2)}, []config.Migration{
			{From: v1, To: v2, Transform: func(_ context.Context, d config.Document) (config.Document, error) {
				d["appearance"] = d["theme"]
				delete(d, "theme")
				return d, nil
			}},
		})
	if err != nil || string(migrated["appearance"]) != `"dark"` || string(migrated["provider"]) != `"managed-provider"` {
		t.Fatalf("configuration migration failed: %v", err)
	}
	personal[0].Values["provider"] = json.RawMessage(`"other"`)
	if _, err := config.Resolve(managed, personal, []string{"theme"}, validate(v1)); err == nil {
		t.Fatal("personal preference changed managed provider")
	}
}
