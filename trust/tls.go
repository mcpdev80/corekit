// SPDX-License-Identifier: Apache-2.0
// Adapted and modified for CoreKit from BaseHarbor (Apache-2.0).
// See docs/reuse.md.

// Package trust prepares client TLS settings with explicitly supplied public
// certificates. It never searches for keys, retrieves certificates, or
// disables certificate/hostname verification.
package trust

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
)

var ErrInvalidTrust = errors.New("invalid or unavailable TLS trust material")

// Options selects platform trust plus optional explicit PEM anchors by
// default. PrivateOnly isolates trust to the supplied anchors.
type Options struct {
	PEM         []byte
	PrivateOnly bool
}

// ClientConfig returns a new config supporting TLS 1.2 and 1.3 for existing
// HTTPS/OIDC deployments. Set MinVersion to TLS 1.3 for new protocols.
// No network or file discovery is performed. The operating system's trust
// pool is used when requested. Consumers own hostname and endpoint selection,
// certificate lifecycle, and transport authorization.
func ClientConfig(opts Options) (*tls.Config, error) {
	out := &tls.Config{MinVersion: tls.VersionTLS12}
	if len(opts.PEM) == 0 {
		if opts.PrivateOnly {
			return nil, ErrInvalidTrust
		}
		return out, nil
	}
	var roots *x509.CertPool
	if opts.PrivateOnly {
		roots = x509.NewCertPool()
	} else {
		var err error
		roots, err = x509.SystemCertPool()
		if err != nil || roots == nil {
			return nil, ErrInvalidTrust
		}
	}
	remaining := bytes.TrimSpace(opts.PEM)
	if len(remaining) == 0 {
		return nil, ErrInvalidTrust
	}
	for len(remaining) != 0 {
		if !bytes.HasPrefix(remaining, []byte("-----BEGIN CERTIFICATE-----")) {
			return nil, ErrInvalidTrust
		}
		block, rest := pem.Decode(remaining)
		if block == nil || block.Type != "CERTIFICATE" || len(block.Headers) != 0 {
			return nil, ErrInvalidTrust
		}
		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return nil, ErrInvalidTrust
		}
		roots.AddCert(cert)
		remaining = bytes.TrimSpace(rest)
	}
	out.RootCAs = roots
	return out, nil
}
