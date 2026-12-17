// SPDX-License-Identifier: Apache-2.0

package discovery

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestDeclaredAndObservedCapabilitiesRemainSeparate(t *testing.T) {
	p := Provider{ID: "configured", Kind: "example", Capabilities: []string{"chat"}}
	if !p.Supports("chat") || p.Supports("Chat") || p.Supports("tools") {
		t.Fatal("incorrect capability negotiation")
	}
	caps := []string{"models"}
	result, err := Inspect(context.Background(), p, func(_ context.Context, input Provider) (Observation, error) {
		input.Capabilities[0] = "changed"
		return Observation{Health: HealthAvailable, Version: "1.2.3", Capabilities: caps}, nil
	})
	if err != nil || result.Provider.Capabilities[0] != "chat" || result.Observation.Capabilities[0] != "models" {
		t.Fatal("declared and observed metadata mixed")
	}
	caps[0] = "changed"
	p.Capabilities[0] = "changed"
	if result.Observation.Capabilities[0] != "models" || result.Provider.Capabilities[0] != "chat" {
		t.Fatal("result aliases caller metadata")
	}
}

func TestFailureAndCancellation(t *testing.T) {
	p := Provider{ID: "configured", Kind: "example"}
	result, err := Inspect(context.Background(), p, func(context.Context, Provider) (Observation, error) {
		return Observation{}, errors.New("private upstream error")
	})
	if !errors.Is(err, ErrProbeFailed) || strings.Contains(err.Error(), "private") || result.Observation.Health != HealthUnknown {
		t.Fatal("failed probe not safely represented")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Inspect(ctx, p, func(context.Context, Provider) (Observation, error) {
		t.Fatal("probe called after cancellation")
		return Observation{}, nil
	}); !errors.Is(err, context.Canceled) {
		t.Fatal("cancellation lost")
	}
	p.Capabilities = []string{"x", "x"}
	if p.Validate() == nil {
		t.Fatal("duplicate capability accepted")
	}
}
