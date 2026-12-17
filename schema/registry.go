// SPDX-License-Identifier: Apache-2.0
// Adapted and modified for CoreKit from BaseHarbor (Apache-2.0).
// See docs/reuse.md for source attribution and changes.

// Package schema resolves and validates caller-owned JSON Schema 2020-12
// documents offline using the jsonschema-go SDK.
package schema

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/url"
	"sort"

	"github.com/google/jsonschema-go/jsonschema"
)

// Dialect is the supported JSON Schema dialect URI.
const Dialect = "https://json-schema.org/draft/2020-12/schema"

var (
	ErrInvalidSchema   = errors.New("invalid or unresolved JSON schema")
	ErrUnknownSchema   = errors.New("unknown JSON schema")
	ErrInvalidInstance = errors.New("JSON schema validation failed")
)

// Registry holds immutable caller-provided schema documents and resolved SDK
// validators. It never fetches a reference from a network or filesystem.
type Registry struct {
	documents map[string][]byte
	resolved  map[string]*jsonschema.Resolved
}

// New requires unique absolute root IDs matching the input map keys and the
// explicit 2020-12 dialect. Referenced schemas must be available in the
// supplied registry or within the schema. The SDK handles schema semantics.
func New(documents map[string][]byte) (*Registry, error) {
	if len(documents) == 0 {
		return nil, ErrInvalidSchema
	}
	r := &Registry{documents: make(map[string][]byte, len(documents)), resolved: make(map[string]*jsonschema.Resolved, len(documents))}
	for id, data := range documents {
		u, err := url.Parse(id)
		if err != nil || !u.IsAbs() || u.Fragment != "" || u.User != nil {
			return nil, ErrInvalidSchema
		}
		var header struct {
			ID      string `json:"$id"`
			Dialect string `json:"$schema"`
		}
		if err := json.Unmarshal(data, &header); err != nil || header.ID != id || header.Dialect != Dialect {
			return nil, ErrInvalidSchema
		}
		r.documents[id] = bytes.Clone(data)
	}
	for _, id := range r.IDs() {
		root, err := r.load(id)
		if err != nil {
			return nil, ErrInvalidSchema
		}
		resolved, err := root.Resolve(&jsonschema.ResolveOptions{
			BaseURI: id,
			Loader: func(uri *url.URL) (*jsonschema.Schema, error) {
				target := *uri
				target.Fragment = ""
				return r.load(target.String())
			},
		})
		if err != nil {
			return nil, ErrInvalidSchema
		}
		r.resolved[id] = resolved
	}
	return r, nil
}

func (r *Registry) load(id string) (*jsonschema.Schema, error) {
	raw, ok := r.documents[id]
	if !ok {
		return nil, ErrUnknownSchema
	}
	var schema jsonschema.Schema
	if err := json.Unmarshal(raw, &schema); err != nil {
		return nil, ErrInvalidSchema
	}
	return &schema, nil
}

// IDs returns a stable sorted list of the registered root IDs.
func (r *Registry) IDs() []string {
	if r == nil {
		return nil
	}
	ids := make([]string, 0, len(r.documents))
	for id := range r.documents {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// Read returns an independent copy of the exact supplied document.
func (r *Registry) Read(id string) ([]byte, error) {
	if r == nil {
		return nil, ErrUnknownSchema
	}
	raw, ok := r.documents[id]
	if !ok {
		return nil, ErrUnknownSchema
	}
	return bytes.Clone(raw), nil
}

// Validate checks an instance using the selected SDK validator. Public error
// text never contains the instance. Consumers must bound untrusted input size.
func (r *Registry) Validate(id string, instance any) error {
	if r == nil || r.resolved[id] == nil {
		return ErrUnknownSchema
	}
	if err := r.resolved[id].Validate(instance); err != nil {
		return ErrInvalidInstance
	}
	return nil
}
