// SPDX-License-Identifier: Apache-2.0

package trust

import (
	"crypto/tls"
	"encoding/pem"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestExplicitTrustAndHostnameVerification(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "ok")
	}))
	defer server.Close()
	cert := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})
	cfg, err := ClientConfig(Options{PEM: cert, PrivateOnly: true})
	if err != nil || cfg.InsecureSkipVerify || cfg.MinVersion != tls.VersionTLS12 || cfg.RootCAs == nil {
		t.Fatalf("invalid TLS config: %v", err)
	}
	transport := &http.Transport{TLSClientConfig: cfg}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport}
	resp, err := client.Get(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	other := cfg.Clone()
	other.ServerName = "wrong.example"
	transport2 := &http.Transport{TLSClientConfig: other}
	defer transport2.CloseIdleConnections()
	if resp, err := (&http.Client{Transport: transport2}).Get(server.URL); err == nil {
		_ = resp.Body.Close()
		t.Fatal("hostname verification bypassed")
	}
	for _, data := range [][]byte{nil, []byte("bad"), append(append([]byte(nil), cert...), []byte("junk")...)} {
		if _, err := ClientConfig(Options{PEM: data, PrivateOnly: true}); !errors.Is(err, ErrInvalidTrust) {
			t.Fatal("invalid trust accepted")
		}
	}
	additive, err := ClientConfig(Options{PEM: cert})
	if err != nil || additive.RootCAs == nil {
		t.Fatalf("additive trust failed: %v", err)
	}
}

func TestDefaultTrust(t *testing.T) {
	cfg, err := ClientConfig(Options{})
	if err != nil || cfg.RootCAs != nil || cfg.InsecureSkipVerify {
		t.Fatal("platform defaults changed")
	}
}
