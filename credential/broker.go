// SPDX-License-Identifier: Apache-2.0
// Adapted and modified for CoreKit from BaseHarbor (Apache-2.0).
// See docs/reuse.md for source attribution and changes.

// Package credential supplies opaque scoped secret references and resolver contracts.
package credential

import (
	"context"
	"errors"
	"strings"
	"time"
)

var (
	ErrBrokerNotConfigured = errors.New("credential broker not configured")
	ErrEmptyRef            = errors.New("credential ref is empty")
	ErrEmptyScope          = errors.New("credential scope is empty")
	ErrResolutionFailed    = errors.New("credential resolution failed")
)

// Data contains resolved secret material for a single operation.
// Payload and expiry metadata are deliberately excluded from JSON output.
type Data struct {
	Payload map[string][]byte `json:"-"`
	Expires *time.Time        `json:"-"`
}

// Broker resolves opaque credential references into usable secret material.
// Implementations must check the authorized scope and never expose secret values
// in returned errors. Consumer authorization must precede every resolution.
type Broker interface {
	Resolve(ctx context.Context, ref string, scope string) (Data, error)
}

// NoopBroker is the safe default when no secret backend is configured.
type NoopBroker struct{}

func (NoopBroker) Resolve(ctx context.Context, ref string, scope string) (Data, error) {
	if err := ctx.Err(); err != nil {
		return Data{}, err
	}
	if strings.TrimSpace(ref) == "" {
		return Data{}, ErrEmptyRef
	}
	if strings.TrimSpace(scope) == "" {
		return Data{}, ErrEmptyScope
	}
	return Data{}, ErrBrokerNotConfigured
}

// String and GoString redact the credential payload for ordinary formatting.
// This is not a guarantee against reflection, memory dumps or unsafe logging.
func (Data) String() string   { return "credential.Data{redacted}" }
func (Data) GoString() string { return "credential.Data{redacted}" }

type resolutionError struct{ cause error }

func (e *resolutionError) Error() string        { return ErrResolutionFailed.Error() }
func (e *resolutionError) GoString() string     { return e.Error() }
func (e *resolutionError) Unwrap() error        { return e.cause }
func (e *resolutionError) Is(target error) bool { return target == ErrResolutionFailed }

// Resolve rejects incomplete requests and safely wraps backend failures.
// It does not authorize requests: call only after the consumer's policy check.
// A successful backend must enforce the supplied opaque reference and scope.
func Resolve(ctx context.Context, broker Broker, ref, scope string) (Data, error) {
	if err := ctx.Err(); err != nil {
		return Data{}, err
	}
	if strings.TrimSpace(ref) == "" {
		return Data{}, ErrEmptyRef
	}
	if strings.TrimSpace(scope) == "" {
		return Data{}, ErrEmptyScope
	}
	if broker == nil {
		return Data{}, ErrBrokerNotConfigured
	}
	data, err := broker.Resolve(ctx, ref, scope)
	if err != nil {
		return Data{}, &resolutionError{cause: err}
	}
	if err := ctx.Err(); err != nil {
		return Data{}, err
	}
	if data.Expires != nil && !time.Now().Before(*data.Expires) {
		return Data{}, ErrResolutionFailed
	}
	return data, nil
}
