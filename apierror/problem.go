// SPDX-License-Identifier: Apache-2.0

package apierror

import (
	"errors"
	"net/http"
)

// ProblemContentType is the RFC 9457 JSON media type.
const ProblemContentType = "application/problem+json"

// ProblemDetails is an RFC 9457 Problem Details response with a code extension.
// It is a response projection, not a serialization of an internal error chain.
type ProblemDetails struct {
	Type   string `json:"type"`
	Title  string `json:"title"`
	Status int    `json:"status"`
	Detail string `json:"detail"`
	Code   Code   `json:"code"`
}

// ToProblem translates an error at the HTTP boundary. Arbitrary errors, nil,
// and invalid error codes produce a generic internal problem. Consumers must
// send the same HTTP status and ProblemContentType, and own authorization and
// selection of safe public messages.
func ToProblem(err error) ProblemDetails {
	var typed *Error
	safe := New(CodeInternal, "", 0)
	if errors.As(err, &typed) && typed != nil {
		safe = New(typed.Code, typed.Message, typed.Status)
	}
	return ProblemDetails{
		Type:   "about:blank",
		Title:  http.StatusText(safe.Status),
		Status: safe.Status,
		Detail: safe.Message,
		Code:   safe.Code,
	}
}
