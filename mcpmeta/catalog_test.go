// SPDX-License-Identifier: Apache-2.0

package mcpmeta

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type fakeList func(context.Context, *mcp.ListToolsParams) (*mcp.ListToolsResult, error)

func (f fakeList) ListTools(ctx context.Context, p *mcp.ListToolsParams) (*mcp.ListToolsResult, error) {
	return f(ctx, p)
}

func TestPaginatedCatalogAndExplicitVisibility(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	f := fakeList(func(_ context.Context, p *mcp.ListToolsParams) (*mcp.ListToolsResult, error) {
		if p.Cursor == "" {
			return &mcp.ListToolsResult{Tools: []*mcp.Tool{{Name: "read", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}}}, NextCursor: "two"}, nil
		}
		return &mcp.ListToolsResult{Tools: []*mcp.Tool{{Name: "write"}}}, nil
	})
	tools, err := List(ctx, f, 2, 2)
	if err != nil || len(tools) != 2 || !tools[0].ReadOnlyHint || len(Visible(tools, nil)) != 0 {
		t.Fatal("invalid catalog or implicit grant")
	}
	visible := Visible(tools, []string{"write"})
	if len(visible) != 1 || visible[0].Name != "write" {
		t.Fatal("annotation incorrectly determines visibility")
	}
	if _, err := List(ctx, f, 1, 2); !errors.Is(err, ErrInvalidCatalog) {
		t.Fatal("unbounded pages")
	}
}

func TestMCPInMemoryDiscoveryDoesNotCallTools(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	ct, st := mcp.NewInMemoryTransports()
	server := mcp.NewServer(&mcp.Implementation{Name: "fixture", Version: "1"}, nil)
	mcp.AddTool(server, &mcp.Tool{Name: "example"}, func(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, struct{}, error) {
		t.Error("catalog invoked a tool")
		return nil, struct{}{}, errors.New("unexpected call")
	})
	ss, err := server.Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ss.Close()
	client := mcp.NewClient(&mcp.Implementation{Name: "fixture-client", Version: "1"}, nil)
	cs, err := client.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	tools, err := List(ctx, cs, 3, 10)
	if err != nil || len(tools) != 1 || tools[0].Name != "example" {
		t.Fatalf("SDK catalog: %v", err)
	}
}
