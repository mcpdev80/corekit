# Dependency inventory

CoreKit uses the Go standard library for all core contracts. The standards adapters have two direct dependencies, both already used by the audited BaseHarbor snapshot. Versions are pinned in go.mod and checksums in go.sum; no vendored upstream source or mandatory service is introduced.

| Module | Version | Purpose | License |
| --- | --- | --- | --- |
| github.com/coreos/go-oidc/v3 | v3.21.0 | OIDC discovery and JWT signature/issuer/audience/expiry validation | Apache-2.0 |
| github.com/google/jsonschema-go | v0.4.3 | JSON Schema reference resolution and instance validation | MIT |
| github.com/go-jose/go-jose/v4 | v4.1.9 | Transitive JOSE implementation (same pinned patch as BaseHarbor) | Apache-2.0 |
| golang.org/x/oauth2 | v0.36.0 | Transitive OAuth2 SDK | BSD-3-Clause |
| github.com/google/go-cmp | v0.7.0 | Upstream SDK test dependency | BSD-3-Clause |

Official references: [go-oidc releases](https://github.com/coreos/go-oidc/releases), [jsonschema-go releases](https://github.com/google/jsonschema-go/releases), [JOSE releases](https://github.com/go-jose/go-jose/releases), [OAuth2 Go module](https://github.com/golang/oauth2), [go-cmp](https://github.com/google/go-cmp).

Consumer builds must retain Go dependency integrity and comply with the upstream licenses. For a distributed application, the consumer owns the SBOM and applicable third-party notices. Do not fork crypto, authentication or schema-validation standards.
