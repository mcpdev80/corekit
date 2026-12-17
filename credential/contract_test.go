// SPDX-License-Identifier: Apache-2.0

package credential_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/mcpdev80/corekit/credential"
)

type backend func(context.Context, string, string) (credential.Data, error)

func (b backend) Resolve(ctx context.Context, ref, scope string) (credential.Data, error) {
	return b(ctx, ref, scope)
}

func TestScopeAndSafeBackendErrors(t *testing.T) {
	cause := errors.New("private upstream diagnostic")
	calls := 0
	b := backend(func(_ context.Context, ref, scope string) (credential.Data, error) {
		calls++
		if ref != "opaque-ref" || scope != "tenant-a" {
			t.Fatal("unexpected opaque reference or scope")
		}
		return credential.Data{}, cause
	})
	if _, err := credential.Resolve(context.Background(), b, "opaque-ref", ""); !errors.Is(err, credential.ErrEmptyScope) || calls != 0 {
		t.Fatal("missing scope reached backend")
	}
	_, err := credential.Resolve(context.Background(), b, "opaque-ref", "tenant-a")
	if calls != 1 || !errors.Is(err, cause) || !errors.Is(err, credential.ErrResolutionFailed) ||
		strings.Contains(fmt.Sprintf("%v %#v", err, err), "private") {
		t.Fatal("backend diagnostic was exposed or lost")
	}
}

func TestExpiryAndRedactedFormatting(t *testing.T) {
	expired := time.Now().Add(-time.Hour)
	data := credential.Data{Payload: map[string][]byte{"token": []byte("private value")}, Expires: &expired}
	if strings.Contains(fmt.Sprintf("%v %#v", data, data), "private") {
		t.Fatal("credential data was formatted")
	}
	b := backend(func(context.Context, string, string) (credential.Data, error) { return data, nil })
	if _, err := credential.Resolve(context.Background(), b, "ref", "tenant"); !errors.Is(err, credential.ErrResolutionFailed) {
		t.Fatal("expired credentials accepted")
	}
}
