// SPDX-License-Identifier: Apache-2.0
// Uses the official MCP Go SDK, as used by BaseHarbor.

// Package mcpmeta lists metadata from an already-authorized MCP session.
// It does not open sessions, run tools, or interpret annotations as permissions.
package mcpmeta

import (
	"context"
	"errors"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var (
	ErrInvalidCatalog = errors.New("invalid or oversized MCP tool catalog")
	ErrListFailed     = errors.New("MCP tool metadata request failed")
)

// Lister is the narrow official SDK ClientSession.ListTools interface.
type Lister interface {
	ListTools(context.Context, *mcp.ListToolsParams) (*mcp.ListToolsResult, error)
}

// Tool is display metadata. ReadOnlyHint is an untrusted annotation, never
// an authorization decision. Description/title content is also untrusted.
type Tool struct {
	Name         string `json:"name"`
	Title        string `json:"title,omitempty"`
	Description  string `json:"description,omitempty"`
	ReadOnlyHint bool   `json:"read_only_hint"`
}

// List reads the tool catalog for one explicitly selected, authorized session.
// The caller owns transport/authentication, tenant isolation and a per-request
// deadline. Bounds prevent unbounded pagination; no tools are invoked.
func List(ctx context.Context, session Lister, maxPages, maxTools int) ([]Tool, error) {
	if ctx == nil || session == nil || maxPages <= 0 || maxTools <= 0 {
		return nil, ErrInvalidCatalog
	}
	if _, ok := ctx.Deadline(); !ok {
		return nil, ErrInvalidCatalog
	}
	result := make([]Tool, 0)
	cursor := ""
	seenCursors := make(map[string]bool)
	seenTools := make(map[string]bool)
	for page := 0; page < maxPages; page++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		resp, err := session.ListTools(ctx, &mcp.ListToolsParams{Cursor: cursor})
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if err != nil {
			return nil, ErrListFailed
		}
		if resp == nil || len(resp.Tools) > maxTools-len(result) {
			return nil, ErrInvalidCatalog
		}
		for _, t := range resp.Tools {
			if t == nil || t.Name == "" || strings.TrimSpace(t.Name) != t.Name || seenTools[t.Name] {
				return nil, ErrInvalidCatalog
			}
			seenTools[t.Name] = true
			entry := Tool{Name: t.Name, Title: t.Title, Description: t.Description}
			if t.Annotations != nil {
				entry.ReadOnlyHint = t.Annotations.ReadOnlyHint
				if entry.Title == "" {
					entry.Title = t.Annotations.Title
				}
			}
			result = append(result, entry)
		}
		cursor = resp.NextCursor
		if cursor == "" {
			return result, nil
		}
		if seenCursors[cursor] {
			return nil, ErrInvalidCatalog
		}
		seenCursors[cursor] = true
	}
	return nil, ErrInvalidCatalog
}

// Visible applies an exact name allowlist supplied by trusted application
// policy; empty means none. Keep allowlists scoped to the specific server and
// actor. Hints do not bypass the allowlist. Execution authorization is separate.
func Visible(tools []Tool, allowed []string) []Tool {
	permit := make(map[string]bool, len(allowed))
	for _, name := range allowed {
		permit[name] = true
	}
	out := make([]Tool, 0)
	for _, tool := range tools {
		if tool.Name != "" && permit[tool.Name] {
			out = append(out, tool)
		}
	}
	return out
}
