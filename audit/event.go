// SPDX-License-Identifier: Apache-2.0
// Adapted and modified for CoreKit from BaseHarbor (Apache-2.0).
// See docs/reuse.md.

// Package audit prepares validated minimal audit records and interoperable
// CloudEvents. Storage and trustworthy actor/outcome selection are owned by
// the application.
package audit

import (
	"context"
	"crypto/rand"
	"errors"
	"strings"
	"time"

	"github.com/cloudevents/sdk-go/v2/event"
)

var (
	ErrInvalidRecord = errors.New("invalid audit record")
	ErrAppendFailed  = errors.New("audit record append failed")
)

type Outcome string

const (
	Succeeded Outcome = "succeeded"
	Failed    Outcome = "failed"
	Denied    Outcome = "denied"
)

type Record struct {
	ID            string    `json:"id"`
	Timestamp     time.Time `json:"timestamp"`
	Actor         string    `json:"actor"`
	Tenant        string    `json:"tenant"`
	Resource      string    `json:"resource"`
	Action        string    `json:"action"`
	Outcome       Outcome   `json:"outcome"`
	CorrelationID string    `json:"correlation_id"`
}

func name(s string) bool { return s != "" && strings.TrimSpace(s) == s }

// New fills missing event identity and time. Actor and tenant must be set
// explicitly by trusted application code, including for services or guests.
// Correlation identifies the operation, not a credential.
func New(record Record) (Record, error) {
	if record.ID == "" {
		record.ID = rand.Text()
	}
	if record.Timestamp.IsZero() {
		record.Timestamp = time.Now().UTC()
	} else {
		record.Timestamp = record.Timestamp.UTC()
	}
	if err := record.Validate(); err != nil {
		return Record{}, err
	}
	return record, nil
}

func (r Record) Validate() error {
	if !name(r.ID) || r.Timestamp.IsZero() || !name(r.Actor) || !name(r.Tenant) ||
		!name(r.Resource) || !name(r.Action) || !name(r.CorrelationID) ||
		(r.Outcome != Succeeded && r.Outcome != Failed && r.Outcome != Denied) {
		return ErrInvalidRecord
	}
	return nil
}

// CloudEvent builds the standard 1.0 envelope using the official SDK.
// Source and event type are caller-owned stable non-secret identifiers.
// No arbitrary payload, credentials, or raw upstream errors are included.
func CloudEvent(r Record, source, eventType string) (event.Event, error) {
	if r.Validate() != nil || !name(source) || !name(eventType) {
		return event.Event{}, ErrInvalidRecord
	}
	out := event.New(event.CloudEventsVersionV1)
	out.SetID(r.ID)
	out.SetSource(source)
	out.SetType(eventType)
	out.SetTime(r.Timestamp.UTC())
	out.SetSubject(r.Resource)
	if err := out.SetData("application/json", r); err != nil || out.Validate() != nil {
		return event.Event{}, ErrInvalidRecord
	}
	return out, nil
}

// Sink appends records to consumer-owned durable storage. Implementations
// own integrity, access restrictions, retention and transactional guarantees.
type Sink interface {
	Append(context.Context, Record) error
}

// Append refuses missing sinks and incomplete records, and redacts sink
// diagnostics. Consumers decide how audit success is coupled to mutations.
func Append(ctx context.Context, sink Sink, r Record) error {
	if ctx == nil || sink == nil || r.Validate() != nil {
		return ErrInvalidRecord
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := sink.Append(ctx, r); err != nil {
		return ErrAppendFailed
	}
	return nil
}
