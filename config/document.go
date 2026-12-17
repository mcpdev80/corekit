// SPDX-License-Identifier: Apache-2.0
// Adapted and modified for CoreKit from BaseHarbor (Apache-2.0).
// See docs/reuse.md for source attribution and changes.

// Package config resolves scoped preferences and prepares versioned document
// migrations. It performs no I/O, persistence, authentication or authorization.
package config

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"
)

var (
	ErrInvalidDocument = errors.New("invalid configuration document")
	ErrInvalidLayer    = errors.New("invalid configuration layer")
	ErrOverrideDenied  = errors.New("configuration override not permitted")
	ErrValidation      = errors.New("configuration validation failed")
	ErrMigrationPath   = errors.New("invalid configuration migration path")
	ErrMigration       = errors.New("configuration migration failed")
)

// Document contains top-level JSON properties. Values are whole JSON values,
// not patches. Products own their schemas, input decoding and secret references.
// Do not place secret material in documents or source metadata.
type Document map[string]json.RawMessage

// Validator implements the application's schema and additional invariants.
// It must be side-effect free. Its diagnostics are not exposed by this package.
type Validator func(Document) error

func snapshot(doc Document) (Document, error) {
	if doc == nil {
		return nil, ErrInvalidDocument
	}
	out := make(Document, len(doc))
	for key, value := range doc {
		if strings.TrimSpace(key) == "" || !utf8.ValidString(key) || !utf8.Valid(value) || !json.Valid(value) {
			return nil, ErrInvalidDocument
		}
		out[key] = bytes.Clone(value)
	}
	return out, nil
}

// Digest hashes the Go JSON encoding of the snapshot (sorted object keys).
// This is an input fingerprint, not an RFC 8785 canonicalization, signature or
// evidence of authority. Never fingerprint documents containing secret values.
func Digest(doc Document) (string, error) {
	copy, err := snapshot(doc)
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(copy)
	if err != nil {
		return "", ErrInvalidDocument
	}
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:]), nil
}

func validate(doc Document, validator Validator) error {
	if validator == nil {
		return ErrValidation
	}
	copy, err := snapshot(doc)
	if err != nil {
		return err
	}
	if validator(copy) != nil {
		return ErrValidation
	}
	return nil
}
