// SPDX-License-Identifier: Apache-2.0

// Package models adapts the documented OpenAI-compatible models listing API.
// It never guesses model capabilities, context windows, or access permissions.
package models

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
)

var (
	ErrInvalidConfig = errors.New("invalid model catalog configuration")
	ErrInvalidList   = errors.New("invalid or oversized model catalog")
	ErrListFailed    = errors.New("model catalog request failed")
)

type Model struct {
	ID           string `json:"id"`
	Object       string `json:"object,omitempty"`
	Created      *int64 `json:"created,omitempty"`
	OwnedBy      string `json:"owned_by,omitempty"`
	ShutdownDate string `json:"shutdown_date,omitempty"`
}

const maxDocumentBytes int64 = 16 << 20

// Parse reads one bounded models list response. Compatibility providers may
// omit optional metadata. Unknown extensions are not interpreted as features.
func Parse(reader io.Reader, limit int64) ([]Model, error) {
	if reader == nil || limit <= 0 || limit > maxDocumentBytes {
		return nil, ErrInvalidList
	}
	data, err := io.ReadAll(io.LimitReader(reader, limit+1))
	if err != nil || int64(len(data)) > limit {
		return nil, ErrInvalidList
	}
	var body struct {
		Object string  `json:"object"`
		Data   []Model `json:"data"`
	}
	if json.Unmarshal(data, &body) != nil || body.Object != "list" || body.Data == nil {
		return nil, ErrInvalidList
	}
	seen := make(map[string]bool, len(body.Data))
	for _, model := range body.Data {
		if model.ID == "" || strings.TrimSpace(model.ID) != model.ID || seen[model.ID] ||
			(model.Object != "" && model.Object != "model") {
			return nil, ErrInvalidList
		}
		seen[model.ID] = true
	}
	sort.Slice(body.Data, func(i, j int) bool { return body.Data[i].ID < body.Data[j].ID })
	return body.Data, nil
}

// List requests one exact administrator-configured HTTPS models endpoint.
// The injected client owns credentials, trust, and egress policy; no credential
// lookup, redirect, endpoint enumeration, or default provider is supplied.
// Use Parse directly when an existing provider SDK owns transport.
func List(ctx context.Context, client *http.Client, endpoint string, limit int64) ([]Model, error) {
	if ctx == nil || client == nil || limit <= 0 || limit > maxDocumentBytes {
		return nil, ErrInvalidConfig
	}
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Fragment != "" ||
		u.RawQuery != "" || u.ForceQuery || u.Opaque != "" || u.Path == "" || strings.TrimSpace(endpoint) != endpoint {
		return nil, ErrInvalidConfig
	}
	if _, ok := ctx.Deadline(); !ok && client.Timeout <= 0 {
		return nil, ErrInvalidConfig
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, ErrInvalidConfig
	}
	req.Header.Set("Accept", "application/json")
	configured := *client
	configured.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := configured.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, ErrListFailed
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, ErrListFailed
	}
	result, err := Parse(resp.Body, limit)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return result, err
}
