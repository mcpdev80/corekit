// SPDX-License-Identifier: Apache-2.0
// Adapted and modified for CoreKit from BaseHarbor (Apache-2.0).
// Source attribution and changes are documented in docs/reuse.md.

// Package apierror provides typed, client-safe API errors without product dependencies.
package apierror

import "net/http"

// Code is a stable machine-readable API error code.
type Code string

const (
	CodeBadRequest          Code = "bad_request"
	CodeUnauthorized        Code = "unauthorized"
	CodeForbidden           Code = "forbidden"
	CodeNotFound            Code = "not_found"
	CodeConflict            Code = "conflict"
	CodeUnprocessableEntity Code = "unprocessable"
	CodeInternal            Code = "internal_error"
)

// Error preserves the compact code/message response used by existing consumers.
// Construct errors with New or Wrap. Message must be reviewed public text, never
// a raw upstream error. Cause is retained for internal handling, not serialization.
type Error struct {
	Code    Code   `json:"code"`
	Message string `json:"message"`
	Status  int    `json:"-"`
	Cause   error  `json:"-"`
}

func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

// New creates an error from a known code and explicitly public text. Zero status
// selects the canonical status. A recognized 4xx/5xx override must be in the
// same status class. Unknown codes or invalid overrides fail to generic 500.
func New(code Code, message string, status int) *Error {
	canonical := defaultStatus(code)
	if !known(code) || (status != 0 && (http.StatusText(status) == "" || status/100 != canonical/100)) {
		return &Error{Code: CodeInternal, Message: defaultMessage(CodeInternal), Status: http.StatusInternalServerError}
	}
	if message == "" {
		message = defaultMessage(code)
	}
	if status == 0 {
		status = defaultStatus(code)
	}
	return &Error{Code: code, Message: message, Status: status}
}

// Wrap preserves cause identity for errors.Is and errors.As without exposing cause text.
func Wrap(code Code, cause error) *Error {
	err := New(code, "", 0)
	err.Cause = cause
	return err
}

func known(code Code) bool {
	switch code {
	case CodeBadRequest, CodeUnauthorized, CodeForbidden, CodeNotFound, CodeConflict, CodeUnprocessableEntity, CodeInternal:
		return true
	default:
		return false
	}
}

func defaultStatus(code Code) int {
	switch code {
	case CodeBadRequest:
		return http.StatusBadRequest
	case CodeUnauthorized:
		return http.StatusUnauthorized
	case CodeForbidden:
		return http.StatusForbidden
	case CodeNotFound:
		return http.StatusNotFound
	case CodeConflict:
		return http.StatusConflict
	case CodeUnprocessableEntity:
		return http.StatusUnprocessableEntity
	default:
		return http.StatusInternalServerError
	}
}

func defaultMessage(code Code) string {
	switch code {
	case CodeBadRequest:
		return "invalid request"
	case CodeUnauthorized:
		return "authentication required"
	case CodeForbidden:
		return "forbidden"
	case CodeNotFound:
		return "resource not found"
	case CodeConflict:
		return "resource conflict"
	case CodeUnprocessableEntity:
		return "unprocessable request"
	default:
		return "internal error"
	}
}
