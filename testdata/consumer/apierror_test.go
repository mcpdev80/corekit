// SPDX-License-Identifier: Apache-2.0

package consumer_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mcpdev80/corekit/apierror"
)

// Simulate an independent HTTP API consumer, without importing product internals.
func TestExternalHTTPConsumer(t *testing.T) {
	cause := errors.New("private diagnostic")
	err := apierror.Wrap(apierror.CodeInternal, cause)
	problem := apierror.ToProblem(err)
	w := httptest.NewRecorder()
	w.Header().Set("Content-Type", apierror.ProblemContentType)
	w.WriteHeader(problem.Status)
	if encodeErr := json.NewEncoder(w).Encode(problem); encodeErr != nil {
		t.Fatal(encodeErr)
	}
	if w.Code != http.StatusInternalServerError ||
		w.Header().Get("Content-Type") != "application/problem+json" ||
		strings.Contains(w.Body.String(), "private") || !errors.Is(err, cause) {
		t.Fatal("external consumer response contract failed")
	}
}
