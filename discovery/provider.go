// SPDX-License-Identifier: Apache-2.0
// Adapted and modified for CoreKit from BaseHarbor (Apache-2.0).
// See docs/reuse.md.

// Package discovery describes and checks explicitly configured providers.
// It neither searches networks nor grants permissions to use a provider.
package discovery

import (
	"context"
	"errors"
	"slices"
	"strings"
)

var (
	ErrInvalidProvider = errors.New("invalid provider metadata")
	ErrProbeFailed     = errors.New("provider metadata check failed")
)

// Provider describes an operator-configured provider. Kind and capability
// names are chosen by the consumer or external standard, not a fixed vendor set.
// Declared capabilities are configuration, not verified support or grants.
type Provider struct {
	ID           string   `json:"id"`
	Kind         string   `json:"kind"`
	Capabilities []string `json:"capabilities,omitempty"`
}

func validName(s string) bool { return s != "" && strings.TrimSpace(s) == s }

func validCapabilities(names []string) bool {
	seen := make(map[string]bool, len(names))
	for _, name := range names {
		if !validName(name) || seen[name] {
			return false
		}
		seen[name] = true
	}
	return true
}

func (p Provider) Validate() error {
	if !validName(p.ID) || !validName(p.Kind) || !validCapabilities(p.Capabilities) {
		return ErrInvalidProvider
	}
	return nil
}

// Supports reports a declared capability, with exact identifier matching.
func (p Provider) Supports(capability string) bool {
	return p.Validate() == nil && validName(capability) && slices.Contains(p.Capabilities, capability)
}

type Health string

const (
	HealthUnknown     Health = "unknown"
	HealthAvailable   Health = "available"
	HealthUnavailable Health = "unavailable"
)

// Observation contains only metadata reported by an explicitly chosen adapter.
// Empty Version or Capabilities means not reported, never an inferred feature.
type Observation struct {
	Health       Health   `json:"health"`
	Version      string   `json:"version,omitempty"`
	Capabilities []string `json:"capabilities,omitempty"`
}

type Result struct {
	Provider    Provider    `json:"provider"`
	Observation Observation `json:"observation"`
}

// Probe is a product-supplied metadata operation for the already-authorized
// provider. The caller configures authentication, transport, limits and egress.
type Probe func(context.Context, Provider) (Observation, error)

// Inspect runs exactly one explicitly selected probe, with the caller's
// deadline and cancellation. It does not retry, enumerate endpoints or infer
// features. Probe errors are redacted; failure is not proof of unavailability.
func Inspect(ctx context.Context, provider Provider, probe Probe) (Result, error) {
	if ctx == nil || provider.Validate() != nil || probe == nil {
		return Result{}, ErrInvalidProvider
	}
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	provider.Capabilities = slices.Clone(provider.Capabilities)
	out := Result{Provider: provider, Observation: Observation{Health: HealthUnknown}}
	arg := provider
	arg.Capabilities = slices.Clone(provider.Capabilities)
	observed, err := probe(ctx, arg)
	if ctx.Err() != nil {
		return out, ctx.Err()
	}
	if err != nil {
		return out, ErrProbeFailed
	}
	if (observed.Health != HealthUnknown && observed.Health != HealthAvailable && observed.Health != HealthUnavailable) ||
		!validCapabilities(observed.Capabilities) || strings.TrimSpace(observed.Version) != observed.Version {
		return out, ErrInvalidProvider
	}
	observed.Capabilities = slices.Clone(observed.Capabilities)
	out.Observation = observed
	return out, nil
}
