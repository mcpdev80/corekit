// SPDX-License-Identifier: Apache-2.0

package consumer_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/mcpdev80/corekit/apierror"
	"github.com/mcpdev80/corekit/preflight"
)

// Simulate an onboarding consumer that uses the shared preflight and API error
// contracts independently of any specific product or provider.
func TestExternalOnboardingConsumer(t *testing.T) {
	cause := errors.New("private credential diagnostic")
	results, passed := preflight.Run(context.Background(), []preflight.Check{
		{Name: "configured provider", Run: func(context.Context) error { return cause }},
	})
	if passed || !errors.Is(results[0].Err, cause) {
		t.Fatal("required provider check did not fail")
	}
	problem := apierror.ToProblem(apierror.Wrap(apierror.CodeInternal, results[0].Err))
	payload, err := json.Marshal(struct {
		Checks  []preflight.Result      `json:"checks"`
		Problem apierror.ProblemDetails `json:"problem"`
	}{results, problem})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(payload), "private") || problem.Status != 500 {
		t.Fatal("unsafe or incorrect response")
	}
}
