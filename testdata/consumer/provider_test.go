// SPDX-License-Identifier: Apache-2.0

package consumer_test

import (
	"context"
	"testing"

	"github.com/mcpdev80/corekit/discovery"
	"github.com/mcpdev80/corekit/trust"
)

func TestExternalProviderConsumer(t *testing.T) {
	if _, err := trust.ClientConfig(trust.Options{}); err != nil {
		t.Fatal(err)
	}
	provider := discovery.Provider{ID: "configured", Kind: "example", Capabilities: []string{"models"}}
	result, err := discovery.Inspect(context.Background(), provider, func(_ context.Context, p discovery.Provider) (discovery.Observation, error) {
		return discovery.Observation{Health: discovery.HealthAvailable, Capabilities: p.Capabilities}, nil
	})
	if err != nil || result.Observation.Health != discovery.HealthAvailable || !provider.Supports("models") {
		t.Fatal("provider metadata not resolved")
	}
}
