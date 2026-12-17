// SPDX-License-Identifier: Apache-2.0

package apierror_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/mcpdev80/corekit/apierror"
)

func TestAllKnownCodes(t *testing.T) {
	cases := []struct {
		code   apierror.Code
		status int
	}{
		{apierror.CodeBadRequest, http.StatusBadRequest},
		{apierror.CodeUnauthorized, http.StatusUnauthorized},
		{apierror.CodeForbidden, http.StatusForbidden},
		{apierror.CodeNotFound, http.StatusNotFound},
		{apierror.CodeConflict, http.StatusConflict},
		{apierror.CodeUnprocessableEntity, http.StatusUnprocessableEntity},
		{apierror.CodeInternal, http.StatusInternalServerError},
	}
	for _, tc := range cases {
		t.Run(string(tc.code), func(t *testing.T) {
			e := apierror.New(tc.code, "", 0)
			p := apierror.ToProblem(e)
			if e.Code != tc.code || e.Status != tc.status || e.Message == "" ||
				p.Code != tc.code || p.Status != tc.status || p.Type != "about:blank" ||
				p.Title != http.StatusText(tc.status) || p.Detail != e.Message {
				t.Fatalf("unexpected error/problem: %v / %+v", e, p)
			}
		})
	}
}

func TestUnsafeOrInvalidInputsFallBack(t *testing.T) {
	var nilTyped *apierror.Error
	cases := []error{
		nil,
		nilTyped,
		errors.New("private upstream diagnostic"),
		apierror.New(apierror.Code("private diagnostic"), "private detail", 400),
		apierror.New(apierror.CodeBadRequest, "private detail", 200),
		apierror.New(apierror.CodeInternal, "private detail", 499),
		&apierror.Error{Code: "private diagnostic", Message: "private detail", Status: 201},
	}
	for _, err := range cases {
		got := apierror.ToProblem(err)
		if got.Code != apierror.CodeInternal || got.Status != 500 || got.Detail != "internal error" {
			t.Fatalf("invalid input did not fail safely: %+v", got)
		}
	}
}

func TestProjectionPreservesExplicitPublicMessageAndCauseIdentity(t *testing.T) {
	cause := errors.New("private upstream diagnostic")
	e := apierror.Wrap(apierror.CodeInternal, cause)
	wrapped := fmt.Errorf("outer private context: %w", e)
	if !errors.Is(wrapped, cause) {
		t.Fatal("cause identity lost")
	}
	for _, value := range []any{e, apierror.ToProblem(wrapped)} {
		buf, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(buf), "private") {
			t.Fatalf("internal context leaked: %s", buf)
		}
	}
	got := apierror.ToProblem(apierror.New(apierror.CodeInternal, "temporarily unavailable", http.StatusServiceUnavailable))
	if got.Status != 503 || got.Detail != "temporarily unavailable" {
		t.Fatalf("valid override lost: %+v", got)
	}
}
