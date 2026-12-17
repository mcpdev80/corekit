// SPDX-License-Identifier: Apache-2.0

package audit

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

type sinkFunc func(context.Context, Record) error

func (f sinkFunc) Append(ctx context.Context, r Record) error { return f(ctx, r) }

func TestEventIdentityAndStandardEnvelope(t *testing.T) {
	input := Record{Actor: "user:example", Tenant: "organization", Resource: "dashboard", Action: "edit", Outcome: Denied, CorrelationID: "request-1"}
	first, err := New(input)
	if err != nil {
		t.Fatal(err)
	}
	second, err := New(input)
	if err != nil || first.ID == second.ID || first.CorrelationID != second.CorrelationID {
		t.Fatal("event identity or correlation failed")
	}
	e, err := CloudEvent(first, "urn:example:workspace", "example.audit")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(e)
	if err != nil || !strings.Contains(string(raw), `"specversion":"1.0"`) || !strings.Contains(string(raw), `"outcome":"denied"`) {
		t.Fatal("CloudEvents projection failed")
	}
	if _, err := New(Record{Tenant: "organization"}); !errors.Is(err, ErrInvalidRecord) {
		t.Fatal("implicit actor accepted")
	}
}

func TestSinkRejectsMissingAndRedactsFailures(t *testing.T) {
	r, err := New(Record{Actor: "service", Tenant: "tenant", Resource: "item", Action: "read", Outcome: Succeeded, CorrelationID: "operation"})
	if err != nil {
		t.Fatal(err)
	}
	if err := Append(context.Background(), nil, r); !errors.Is(err, ErrInvalidRecord) {
		t.Fatal("missing sink accepted")
	}
	if err := Append(context.Background(), sinkFunc(func(context.Context, Record) error {
		return errors.New("private upstream error")
	}), r); !errors.Is(err, ErrAppendFailed) || strings.Contains(err.Error(), "private") {
		t.Fatal("raw storage diagnostic leaked")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := Append(ctx, sinkFunc(func(context.Context, Record) error {
		t.Error("canceled append attempted")
		return nil
	}), r); !errors.Is(err, context.Canceled) {
		t.Fatal("cancellation lost")
	}
}
