// SPDX-License-Identifier: Apache-2.0

package config

import (
	"context"
	"strings"
)

// Migration is an explicit version transition. Transform must only prepare
// data in memory: it must not write files, alter a DB or contact providers.
type Migration struct {
	From      string
	To        string
	Transform func(context.Context, Document) (Document, error)
}

// Migrate prepares a new independent document along the unique explicit path.
// Only caller-registered version IDs and validators are supported. Every
// intermediate document is validated. Existing documents are never changed.
// No persistence, implicit downgrade, rollback or transaction is performed.
// The caller must commit the result atomically using its own storage mechanism.
// Cancellation is cooperative; no further callbacks run after cancellation.
func Migrate(ctx context.Context, from, to string, input Document, validators map[string]Validator, migrations []Migration) (Document, error) {
	if ctx == nil || strings.TrimSpace(from) == "" || strings.TrimSpace(to) == "" ||
		validators[from] == nil || validators[to] == nil {
		return nil, ErrMigrationPath
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	bySource := make(map[string]Migration, len(migrations))
	for _, step := range migrations {
		if strings.TrimSpace(step.From) == "" || strings.TrimSpace(step.To) == "" ||
			step.From == step.To || step.Transform == nil || validators[step.From] == nil ||
			validators[step.To] == nil {
			return nil, ErrMigrationPath
		}
		if _, exists := bySource[step.From]; exists {
			return nil, ErrMigrationPath
		}
		bySource[step.From] = step
	}
	// Qualify the entire requested path before invoking application code.
	var path []Migration
	seen := make(map[string]bool)
	for version := from; version != to; {
		step, ok := bySource[version]
		if !ok || seen[version] {
			return nil, ErrMigrationPath
		}
		seen[version] = true
		path = append(path, step)
		version = step.To
	}
	doc, err := snapshot(input)
	if err != nil {
		return nil, err
	}
	if err := validate(doc, validators[from]); err != nil {
		return nil, err
	}
	for _, step := range path {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		next, err := step.Transform(ctx, doc)
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if err != nil {
			return nil, ErrMigration
		}
		doc, err = snapshot(next)
		if err != nil {
			return nil, err
		}
		if err := validate(doc, validators[step.To]); err != nil {
			return nil, err
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return doc, nil
}
