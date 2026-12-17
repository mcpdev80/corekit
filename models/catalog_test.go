// SPDX-License-Identifier: Apache-2.0

package models

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestParseCompatibleList(t *testing.T) {
	list, err := Parse(strings.NewReader(`{"object":"list","data":[{"id":"z","owned_by":"local","tool_calls":true},{"id":"a","created":42}]}`), 4096)
	if err != nil || len(list) != 2 || list[0].ID != "a" || list[1].OwnedBy != "local" {
		t.Fatal("incorrect catalog")
	}
	for _, data := range []string{
		`{"object":"list","data":[{"id":"x"},{"id":"x"}]}`,
		`{"object":"list","data":null}`,
		`{"object":"list","data":[{"id":""}]}`,
		`{"object":"list","data":[]} {}`,
	} {
		if _, err := Parse(strings.NewReader(data), 4096); !errors.Is(err, ErrInvalidList) {
			t.Fatal("invalid model response accepted")
		}
	}
	if _, err := Parse(strings.NewReader(`{"object":"list","data":[]}`), 5); !errors.Is(err, ErrInvalidList) {
		t.Fatal("oversized response accepted")
	}
}

func TestExplicitHTTPSModelList(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/models":
			if r.Method != http.MethodGet {
				t.Error("unexpected method")
			}
			_, _ = io.WriteString(w, `{"object":"list","data":[{"id":"example"}]}`)
		case "/redirect":
			http.Redirect(w, r, "/v1/models", http.StatusFound)
		default:
			t.Error("unexpected path")
		}
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	list, err := List(ctx, server.Client(), server.URL+"/v1/models", 4096)
	if err != nil || len(list) != 1 || list[0].ID != "example" {
		t.Fatalf("model list failed: %v", err)
	}
	if _, err := List(ctx, server.Client(), server.URL+"/redirect", 4096); !errors.Is(err, ErrListFailed) {
		t.Fatal("followed redirect")
	}
	if _, err := List(ctx, server.Client(), "http://example.invalid/v1/models", 4096); !errors.Is(err, ErrInvalidConfig) {
		t.Fatal("plaintext endpoint accepted")
	}
}
