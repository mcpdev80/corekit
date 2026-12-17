// SPDX-License-Identifier: Apache-2.0
// Adapted and modified for CoreKit from BaseHarbor (Apache-2.0).
// See docs/reuse.md for source attribution and changes.

package schema_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/mcpdev80/corekit/schema"
)

const (
	baseID = "https://schemas.example/config.json"
	defID  = "https://schemas.example/value.json"
)

func documents() map[string][]byte {
	return map[string][]byte{
		baseID: []byte(`{"$schema":"https://json-schema.org/draft/2020-12/schema","$id":"https://schemas.example/config.json","type":"object","properties":{"name":{"$ref":"value.json"}},"required":["name"],"additionalProperties":false}`),
		defID:  []byte(`{"$schema":"https://json-schema.org/draft/2020-12/schema","$id":"https://schemas.example/value.json","type":"string","minLength":1}`),
	}
}

func TestOfflineRegistryAndValidation(t *testing.T) {
	docs := documents()
	r, err := schema.New(docs)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(r.IDs(), []string{baseID, defID}) {
		t.Fatal("registry IDs incorrect")
	}
	docs[defID][0] = '!'
	read, err := r.Read(defID)
	if err != nil || read[0] != '{' {
		t.Fatal("input mutation affected registry")
	}
	read[0] = '!'
	if err := r.Validate(baseID, map[string]any{"name": "valid"}); err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []any{map[string]any{}, map[string]any{"name": 1}, map[string]any{"name": ""}, map[string]any{"name": "valid", "extra": true}} {
		if err := r.Validate(baseID, invalid); !errors.Is(err, schema.ErrInvalidInstance) {
			t.Fatal("invalid instance accepted")
		}
	}
	if _, err := r.Read("https://foreign.example/schema"); !errors.Is(err, schema.ErrUnknownSchema) {
		t.Fatal("unregistered ID accepted")
	}
}

func TestMissingForeignAndLocalReferences(t *testing.T) {
	for _, ref := range []string{"missing.json", "https://foreign.example/schema", "#/$defs/missing"} {
		docs := map[string][]byte{baseID: []byte(`{"$schema":"https://json-schema.org/draft/2020-12/schema","$id":"https://schemas.example/config.json","$ref":"` + ref + `"}`)}
		if _, err := schema.New(docs); !errors.Is(err, schema.ErrInvalidSchema) {
			t.Fatalf("unresolved reference accepted: %s", ref)
		}
	}
	local := map[string][]byte{baseID: []byte(`{"$schema":"https://json-schema.org/draft/2020-12/schema","$id":"https://schemas.example/config.json","$defs":{"a/b":{"type":"boolean"}},"$ref":"#/$defs/a~1b"}`)}
	r, err := schema.New(local)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Validate(baseID, true); err != nil {
		t.Fatal(err)
	}
	if err := r.Validate(baseID, "not a boolean"); !errors.Is(err, schema.ErrInvalidInstance) {
		t.Fatal("local reference was not validated")
	}
}

func TestNoncanonicalOrWrongDialectRejected(t *testing.T) {
	docs := documents()
	docs["https://schemas.example/alias.json"] = docs[baseID]
	if _, err := schema.New(docs); !errors.Is(err, schema.ErrInvalidSchema) {
		t.Fatal("alias ID accepted")
	}
	docs = documents()
	docs[baseID] = []byte(`{"$schema":"http://json-schema.org/draft-07/schema#","$id":"https://schemas.example/config.json"}`)
	if _, err := schema.New(docs); !errors.Is(err, schema.ErrInvalidSchema) {
		t.Fatal("unexpected dialect accepted")
	}
}
