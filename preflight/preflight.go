// SPDX-License-Identifier: Apache-2.0
// Adapted and modified for CoreKit from BaseHarbor (Apache-2.0).
// Source attribution and changes are documented in docs/reuse.md.

// Package preflight executes application-provided readiness and validation checks.
// It neither discovers endpoints nor provisions services.
package preflight

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"
)

// Check is a caller-provided validation. Name and FailureDetail are public,
// non-sensitive labels; Run must cooperate with context cancellation.
type Check struct {
	Name          string
	Run           func(context.Context) error
	Optional      bool
	FailureDetail string
}

// Result is an ordered, serializable check outcome. Err is retained for
// internal handling and must not be sent to clients or logged unfiltered.
type Result struct {
	Name     string `json:"name"`
	OK       bool   `json:"ok"`
	Detail   string `json:"detail,omitempty"`
	Optional bool   `json:"optional,omitempty"`
	Err      error  `json:"-"`
}

// ErrMissingRun reports a check without a callback.
var ErrMissingRun = errors.New("preflight check callback is missing")

// Run executes checks sequentially, applying the parent context. It returns
// all results, and true only when required checks pass and the parent context
// remains active. Optional failures are visible but do not by themselves fail
// the aggregate. After parent cancellation, remaining callbacks are not run.
func Run(ctx context.Context, checks []Check) ([]Result, bool) {
	return run(ctx, checks, 0)
}

// RunWithTimeout gives each check a fresh cooperative timeout budget bounded by
// the parent context. A non-positive timeout adds no deadline. Checks must
// honor context cancellation; this function cannot forcibly interrupt them.
func RunWithTimeout(ctx context.Context, checks []Check, timeout time.Duration) ([]Result, bool) {
	return run(ctx, checks, timeout)
}

func run(ctx context.Context, checks []Check, timeout time.Duration) ([]Result, bool) {
	results := make([]Result, 0, len(checks))
	allOK := true
	for _, check := range checks {
		err := runCheck(ctx, check, timeout)
		result := Result{Name: check.Name, OK: err == nil, Optional: check.Optional, Err: err}
		if err != nil {
			result.Detail = publicDetail(check, err)
			if !check.Optional {
				allOK = false
			}
		}
		results = append(results, result)
	}
	return results, allOK && ctx.Err() == nil
}

func runCheck(ctx context.Context, check Check, timeout time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if check.Run == nil {
		return ErrMissingRun
	}
	checkCtx := ctx
	cancel := func() {}
	if timeout > 0 {
		checkCtx, cancel = context.WithTimeout(ctx, timeout)
	}
	defer cancel()

	if err := checkCtx.Err(); err != nil {
		return err
	}
	err := check.Run(checkCtx)
	if ctxErr := checkCtx.Err(); ctxErr != nil {
		if err == nil {
			return ctxErr
		}
		if !errors.Is(err, ctxErr) {
			return errors.Join(err, ctxErr)
		}
	}
	return err
}

func publicDetail(check Check, err error) string {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "check deadline exceeded"
	case errors.Is(err, context.Canceled):
		return "check canceled"
	case errors.Is(err, ErrMissingRun):
		return "check not configured"
	case check.FailureDetail != "":
		return check.FailureDetail
	default:
		return "check failed"
	}
}

// Format writes public results as text (OK, FAIL or WARN) and returns any
// output error. It never formats the internal Err field.
func Format(w io.Writer, results []Result) error {
	for _, result := range results {
		status := "OK"
		if !result.OK {
			status = "FAIL"
			if result.Optional {
				status = "WARN"
			}
		}
		var err error
		if result.Detail == "" {
			_, err = fmt.Fprintf(w, "[%s] %s\n", status, result.Name)
		} else {
			_, err = fmt.Fprintf(w, "[%s] %s: %s\n", status, result.Name, result.Detail)
		}
		if err != nil {
			return err
		}
	}
	return nil
}
