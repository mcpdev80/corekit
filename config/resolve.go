// SPDX-License-Identifier: Apache-2.0
// Adapted and modified for CoreKit from BaseHarbor (Apache-2.0).
// See docs/reuse.md for source attribution and changes.

package config

import (
	"sort"
	"strings"
)

// Scope values retain the established BaseHarbor preference ordering.
type Scope string

const (
	ScopeBuiltin      Scope = "builtin"
	ScopeOrganization Scope = "organization"
	ScopeTeam         Scope = "team"
	ScopeUser         Scope = "user"
	ScopeRepository   Scope = "repository"
	ScopeInvocation   Scope = "invocation"
)

var scopeOrder = map[Scope]int{
	ScopeBuiltin: 0, ScopeOrganization: 1, ScopeTeam: 2,
	ScopeUser: 3, ScopeRepository: 4, ScopeInvocation: 5,
}

type Layer struct {
	Scope    Scope
	Identity string
	// Optional expected fingerprint of Values; if supplied it must match.
	Digest string
	Values Document
}

// Origin is metadata only; it deliberately omits configuration values.
type Origin struct {
	Scope    Scope  `json:"scope"`
	Identity string `json:"identity"`
	Digest   string `json:"digest"`
}

type Result struct {
	Values Document
	// Origins records oldest to newest; the last entry is the winning source.
	Origins map[string][]Origin
}

// Resolve accepts separately trusted managed layers and lower-trust preferences.
// The caller, not the input documents, selects which source belongs in each
// group and supplies the authorized override keys for this actor and tenant.
// No preference may set any other key. A whole value replaces its predecessor;
// null is a value, not deletion. There is no recursive merge or implicit grant.
// One layer per scope is allowed. The final validator is mandatory and must
// enforce all applicable central constraints. Failure returns no partial result.
func Resolve(managed, preferences []Layer, writable []string, validator Validator) (Result, error) {
	allowed := make(map[string]bool, len(writable))
	for _, key := range writable {
		if strings.TrimSpace(key) == "" {
			return Result{}, ErrInvalidLayer
		}
		allowed[key] = true
	}

	type prepared struct {
		layer  Layer
		origin Origin
		order  int
	}
	layers := make([]prepared, 0, len(managed)+len(preferences))
	seen := make(map[Scope]bool)
	for group, source := range [][]Layer{managed, preferences} {
		for _, layer := range source {
			order, known := scopeOrder[layer.Scope]
			if !known || seen[layer.Scope] || strings.TrimSpace(layer.Identity) == "" ||
				(group == 0 && order > scopeOrder[ScopeTeam]) ||
				(group == 1 && order < scopeOrder[ScopeUser]) {
				return Result{}, ErrInvalidLayer
			}
			doc := layer.Values
			if doc == nil {
				doc = Document{}
			}
			copy, err := snapshot(doc)
			if err != nil {
				return Result{}, err
			}
			if group == 1 {
				for key := range copy {
					if !allowed[key] {
						return Result{}, ErrOverrideDenied
					}
				}
			}
			digest, err := Digest(copy)
			if err != nil || (layer.Digest != "" && layer.Digest != digest) {
				return Result{}, ErrInvalidLayer
			}
			seen[layer.Scope] = true
			layer.Values = copy
			layers = append(layers, prepared{
				layer:  layer,
				origin: Origin{Scope: layer.Scope, Identity: layer.Identity, Digest: digest},
				order:  order,
			})
		}
	}
	sort.Slice(layers, func(i, j int) bool { return layers[i].order < layers[j].order })
	result := Result{Values: make(Document), Origins: make(map[string][]Origin)}
	for _, layer := range layers {
		for key, value := range layer.layer.Values {
			result.Values[key] = value
			result.Origins[key] = append(result.Origins[key], layer.origin)
		}
	}
	if err := validate(result.Values, validator); err != nil {
		return Result{}, err
	}
	return result, nil
}
