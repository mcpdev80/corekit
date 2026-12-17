// SPDX-License-Identifier: Apache-2.0
// Adapted and modified for CoreKit from BaseHarbor (Apache-2.0).
// See docs/reuse.md for source attribution and changes.

package config

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func doc(key, value string) Document {
	return Document{key: json.RawMessage(value)}
}

func layer(scope Scope, value string) Layer {
	return Layer{Scope: scope, Identity: string(scope), Values: doc("model", value)}
}

func valid(Document) error { return nil }

func TestEveryPreferenceBoundaryAndDeterministicOrder(t *testing.T) {
	scopes := []Scope{ScopeBuiltin, ScopeOrganization, ScopeTeam, ScopeUser, ScopeRepository, ScopeInvocation}
	layers := make([]Layer, len(scopes))
	for i, scope := range scopes {
		layers[i] = layer(scope, `"`+string(scope)+`"`)
	}
	for i, scope := range scopes {
		managed := append([]Layer(nil), layers[:min(i+1, 3)]...)
		var preferences []Layer
		for j := i; j >= 3; j-- {
			preferences = append(preferences, layers[j])
		}
		result, err := Resolve(managed, preferences, []string{"model"}, valid)
		if err != nil {
			t.Fatal(err)
		}
		want := `"` + string(scope) + `"`
		origins := result.Origins["model"]
		if string(result.Values["model"]) != want || len(origins) != i+1 {
			t.Fatalf("wrong winner or history for %s", scope)
		}
		for j, origin := range origins {
			if origin.Scope != scopes[j] || !strings.HasPrefix(origin.Digest, "sha256:") {
				t.Fatal("wrong source precedence or provenance")
			}
		}
	}
}

func TestPreferenceTrustAndProtectedKeys(t *testing.T) {
	base := []Layer{{Scope: ScopeOrganization, Identity: "org", Values: doc("issuer", `"managed"`)}}
	for _, scope := range []Scope{ScopeBuiltin, ScopeOrganization, ScopeTeam, "unknown"} {
		if _, err := Resolve(base, []Layer{layer(scope, `"x"`)}, []string{"model"}, valid); !errors.Is(err, ErrInvalidLayer) {
			t.Fatal("accepted injected managed scope", scope)
		}
	}
	if _, err := Resolve([]Layer{layer(ScopeUser, `"x"`)}, nil, nil, valid); !errors.Is(err, ErrInvalidLayer) {
		t.Fatal("accepted preference as managed source")
	}
	user := Layer{Scope: ScopeUser, Identity: "user", Values: doc("issuer", `null`)}
	for _, writable := range [][]string{nil, {"model"}} {
		result, err := Resolve(base, []Layer{user}, writable, valid)
		if !errors.Is(err, ErrOverrideDenied) || result.Values != nil {
			t.Fatal("protected value overwritten or partial result returned")
		}
	}
	user = layer(ScopeUser, `"chosen"`)
	if _, err := Resolve(base, []Layer{user, user}, []string{"model"}, valid); !errors.Is(err, ErrInvalidLayer) {
		t.Fatal("duplicate scope accepted")
	}
	user.Digest = "sha256:invalid"
	if _, err := Resolve(base, []Layer{user}, []string{"model"}, valid); !errors.Is(err, ErrInvalidLayer) {
		t.Fatal("incorrect source digest accepted")
	}
}

func TestFinalValidationAndSnapshotIsolation(t *testing.T) {
	input := layer(ScopeOrganization, `{"name":"managed","enabled":true}`)
	user := layer(ScopeUser, `{"name":"personal"}`)
	check := func(d Document) error {
		if string(d["model"]) != `{"name":"personal"}` {
			return errors.New("invalid or merged")
		}
		d["model"][0] = '!'
		return nil
	}
	result, err := Resolve([]Layer{input}, []Layer{user}, []string{"model"}, check)
	if err != nil {
		t.Fatal(err)
	}
	if string(result.Values["model"]) != `{"name":"personal"}` {
		t.Fatal("validator changed result")
	}
	user.Values["model"][0] = '!'
	if !json.Valid(result.Values["model"]) {
		t.Fatal("result aliases source")
	}
	result.Values["model"][0] = '!'
	if !json.Valid(input.Values["model"]) {
		t.Fatal("result aliases managed data")
	}
	reject := func(Document) error { return errors.New("private diagnostic") }
	for _, validator := range []Validator{nil, reject} {
		result, err := Resolve([]Layer{input}, nil, nil, validator)
		if !errors.Is(err, ErrValidation) || result.Values != nil || strings.Contains(err.Error(), "private") {
			t.Fatal("validation did not fail safely")
		}
	}
	empty := Layer{Scope: ScopeInvocation, Identity: "empty"}
	result, err = Resolve([]Layer{input}, []Layer{empty}, nil, valid)
	if err != nil || string(result.Values["model"]) != string(input.Values["model"]) {
		t.Fatal("empty preference deleted default")
	}
	input.Values["model"] = json.RawMessage(`{"invalid":`)
	if _, err := Resolve([]Layer{input}, nil, nil, valid); !errors.Is(err, ErrInvalidDocument) {
		t.Fatal("invalid JSON value accepted")
	}
}

func rename(from, to string) func(context.Context, Document) (Document, error) {
	return func(_ context.Context, d Document) (Document, error) {
		d[to] = d[from]
		delete(d, from)
		return d, nil
	}
}

func requires(key string) Validator {
	return func(d Document) error {
		if string(d[key]) != `"alpha"` || len(d) != 1 {
			return errors.New("invalid version data")
		}
		return nil
	}
}

func TestMigrationValidatedStagesAndNoMutation(t *testing.T) {
	input := doc("old", `"alpha"`)
	versions := map[string]Validator{"v1": requires("old"), "v2": requires("middle"), "v3": requires("new")}
	steps := []Migration{
		{From: "v2", To: "v3", Transform: rename("middle", "new")},
		{From: "v1", To: "v2", Transform: rename("old", "middle")},
	}
	result, err := Migrate(context.Background(), "v1", "v3", input, versions, steps)
	if err != nil || requires("new")(result) != nil || requires("old")(input) != nil {
		t.Fatalf("migration failed or changed input: %v", err)
	}
	result["new"][0] = '!'
	if !json.Valid(input["old"]) {
		t.Fatal("migrated value aliases original")
	}
	current, err := Migrate(context.Background(), "v1", "v1", input, versions, nil)
	if err != nil || requires("old")(current) != nil {
		t.Fatal("current version failed")
	}
	current["old"][0] = '!'
	if !json.Valid(input["old"]) {
		t.Fatal("no-op migration aliases original")
	}
}

func TestMigrationInvalidPathAndFailure(t *testing.T) {
	input := doc("old", `"alpha"`)
	calls := 0
	transform := func(_ context.Context, d Document) (Document, error) {
		calls++
		return d, nil
	}
	versions := map[string]Validator{"a": valid, "b": valid, "c": valid}
	ab := Migration{From: "a", To: "b", Transform: transform}
	for _, steps := range [][]Migration{
		{ab},
		{ab, ab},
		{ab, {From: "b", To: "a", Transform: transform}},
		{ab, {From: "b", To: "c"}},
	} {
		result, err := Migrate(context.Background(), "a", "c", input, versions, steps)
		if !errors.Is(err, ErrMigrationPath) || result != nil || calls != 0 {
			t.Fatal("invalid path reached a transform")
		}
	}
	fail := Migration{From: "a", To: "b", Transform: func(_ context.Context, d Document) (Document, error) {
		d["old"][0] = '!'
		return nil, errors.New("private diagnostic")
	}}
	result, err := Migrate(context.Background(), "a", "b", input, versions, []Migration{fail})
	if !errors.Is(err, ErrMigration) || result != nil || strings.Contains(err.Error(), "private") || !json.Valid(input["old"]) {
		t.Fatal("failed migration leaked or mutated input")
	}
	versions["b"] = requires("missing")
	result, err = Migrate(context.Background(), "a", "c", input, versions, []Migration{ab, {From: "b", To: "c", Transform: transform}})
	if !errors.Is(err, ErrValidation) || result != nil || calls != 1 {
		t.Fatal("invalid intermediate document reached next transition")
	}
}

func TestMigrationCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	versions := map[string]Validator{"a": valid, "b": valid, "c": valid}
	steps := []Migration{
		{From: "a", To: "b", Transform: func(_ context.Context, d Document) (Document, error) {
			cancel()
			return d, nil
		}},
		{From: "b", To: "c", Transform: func(_ context.Context, d Document) (Document, error) {
			t.Fatal("executed after cancellation")
			return d, nil
		}},
	}
	if result, err := Migrate(ctx, "a", "c", doc("old", `"alpha"`), versions, steps); !errors.Is(err, context.Canceled) || result != nil {
		t.Fatal("cancellation did not stop migration")
	}
}
