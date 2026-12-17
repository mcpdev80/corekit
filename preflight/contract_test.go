// SPDX-License-Identifier: Apache-2.0

package preflight_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/mcpdev80/corekit/preflight"
)

func TestRequiredOptionalAndSafeDiagnostics(t *testing.T) {
	cause := errors.New("private upstream diagnostic")
	checks := []preflight.Check{
		{Name: "required", Run: func(context.Context) error { return nil }},
		{Name: "optional", Optional: true, Run: func(context.Context) error { return cause }},
	}
	results, passed := preflight.Run(context.Background(), checks)
	if !passed || len(results) != 2 || !results[0].OK || results[1].OK ||
		!results[1].Optional || results[1].Detail != "check failed" ||
		!errors.Is(results[1].Err, cause) {
		t.Fatal("optional check contract failed")
	}

	var out bytes.Buffer
	if err := preflight.Format(&out, results); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(results)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "private") || strings.Contains(out.String(), "private") ||
		out.String() != "[OK] required\n[WARN] optional: check failed\n" {
		t.Fatal("diagnostics are incorrect or exposed internal information")
	}

	checks[1].Optional = false
	checks[1].FailureDetail = "service unavailable"
	results, passed = preflight.Run(context.Background(), checks)
	if passed || results[1].Detail != "service unavailable" {
		t.Fatal("required failure or explicitly safe detail lost")
	}
}

func TestCancellationStopsRemainingCallbacks(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	results, passed := preflight.Run(ctx, []preflight.Check{
		{Name: "cancel", Optional: true, Run: func(context.Context) error {
			cancel()
			return nil
		}},
		{Name: "later", Run: func(context.Context) error {
			calls++
			return nil
		}},
	})
	if passed || calls != 0 || len(results) != 2 ||
		!errors.Is(results[0].Err, context.Canceled) ||
		!errors.Is(results[1].Err, context.Canceled) {
		t.Fatal("cancellation did not fail closed")
	}
	_, passed = preflight.Run(ctx, nil)
	if passed {
		t.Fatal("canceled parent cannot report success even with no checks")
	}
}

func TestCooperativeDeadlineAndFreshBudget(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cause := errors.New("upstream diagnostic")
		results, passed := preflight.RunWithTimeout(context.Background(), []preflight.Check{
			{Name: "timeout", Run: func(ctx context.Context) error {
				<-ctx.Done()
				return cause
			}},
			{Name: "next", Run: func(ctx context.Context) error {
				time.Sleep(time.Second)
				return ctx.Err()
			}},
		}, 2*time.Second)
		if passed || results[0].OK || !results[1].OK ||
			!errors.Is(results[0].Err, context.DeadlineExceeded) ||
			!errors.Is(results[0].Err, cause) ||
			results[0].Detail != "check deadline exceeded" {
			t.Fatal("deadline or next-check budget not preserved")
		}
	})
}

func TestParentDeadlineAndMissingCallback(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		results, passed := preflight.RunWithTimeout(ctx, []preflight.Check{
			{Name: "deadline", Run: func(ctx context.Context) error {
				<-ctx.Done()
				return nil
			}},
			{Name: "not invoked", Run: func(context.Context) error {
				t.Fatal("callback invoked after deadline")
				return nil
			}},
		}, time.Hour)
		if passed || !errors.Is(results[0].Err, context.DeadlineExceeded) ||
			!errors.Is(results[1].Err, context.DeadlineExceeded) {
			t.Fatal("parent deadline was bypassed")
		}
	})
	results, passed := preflight.Run(context.Background(), []preflight.Check{{Name: "missing"}})
	if passed || !errors.Is(results[0].Err, preflight.ErrMissingRun) ||
		results[0].Detail != "check not configured" {
		t.Fatal("missing callback did not fail safely")
	}
}

type failingWriter struct{ err error }

func (w failingWriter) Write([]byte) (int, error) { return 0, w.err }

func TestFormatReturnsWriteError(t *testing.T) {
	cause := errors.New("writer failure")
	err := preflight.Format(failingWriter{err: cause}, []preflight.Result{{Name: "check", OK: true}})
	if !errors.Is(err, cause) {
		t.Fatal("format error was lost")
	}
}
