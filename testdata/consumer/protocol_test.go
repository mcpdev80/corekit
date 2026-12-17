// SPDX-License-Identifier: Apache-2.0

package consumer_test

import (
	"strings"
	"testing"

	"github.com/mcpdev80/corekit/audit"
	"github.com/mcpdev80/corekit/mcpmeta"
	"github.com/mcpdev80/corekit/models"
)

func TestExternalProtocolConsumer(t *testing.T) {
	catalog, err := models.Parse(strings.NewReader(`{"object":"list","data":[{"id":"local"}]}`), 4096)
	if err != nil || len(catalog) != 1 {
		t.Fatal("model catalog invalid")
	}
	tools := mcpmeta.Visible([]mcpmeta.Tool{{Name: "read"}, {Name: "write"}}, []string{"read"})
	if len(tools) != 1 || tools[0].Name != "read" {
		t.Fatal("tool visibility incorrect")
	}
	record, err := audit.New(audit.Record{
		Actor: "user", Tenant: "tenant", Resource: "workspace", Action: "model-selection",
		Outcome: audit.Succeeded, CorrelationID: "operation",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := audit.CloudEvent(record, "urn:fixture:workspace", "fixture.audit"); err != nil {
		t.Fatal(err)
	}
}
