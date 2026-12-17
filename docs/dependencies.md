# Dependency inventory

CoreKit uses the Go standard library for all core contracts. The standards adapters have four direct dependencies. BaseHarbor already uses the OIDC, JSON Schema and MCP SDKs; CoreKit uses the official CloudEvents SDK for event envelopes. Versions are pinned in go.mod and checksums in go.sum; no vendored upstream source or mandatory service is introduced.

| Module | Version | Purpose | License |
| --- | --- | --- | --- |
| github.com/cloudevents/sdk-go/v2 | v2.16.2 | CloudEvents 1.0 event envelope | Apache-2.0 |
| github.com/modelcontextprotocol/go-sdk | v1.9.1 | MCP protocol metadata, current patch | MIT / Apache-2.0 (upstream licensing transition) |
| github.com/coreos/go-oidc/v3 | v3.21.0 | OIDC discovery and JWT signature/issuer/audience/expiry validation | Apache-2.0 |
| github.com/google/jsonschema-go | v0.4.3 | JSON Schema reference resolution and instance validation | MIT |
| github.com/go-jose/go-jose/v4 | v4.1.9 | Transitive JOSE implementation (same pinned patch as BaseHarbor) | Apache-2.0 |
| golang.org/x/oauth2 | v0.36.0 | Transitive OAuth2 SDK | BSD-3-Clause |
| github.com/google/go-cmp | v0.7.0 | Upstream SDK test dependency | BSD-3-Clause |

Other transitive and test dependency versions are recorded in go.mod/go.sum; all additions are upstream modules rather than vendored code. Deployment consumers must review a complete dependency/license inventory, including SDK transitive dependencies.

Official references: [MCP SDK releases and license](https://github.com/modelcontextprotocol/go-sdk/releases), [MCP SDK licensing](https://github.com/modelcontextprotocol/go-sdk/blob/v1.9.1/LICENSE), [CloudEvents SDK releases](https://github.com/cloudevents/sdk-go/releases), [go-oidc releases](https://github.com/coreos/go-oidc/releases), [jsonschema-go releases](https://github.com/google/jsonschema-go/releases), [JOSE releases](https://github.com/go-jose/go-jose/releases), [OAuth2 Go module](https://github.com/golang/oauth2), [go-cmp](https://github.com/google/go-cmp).

Consumer builds must retain Go dependency integrity and comply with the upstream licenses. For a distributed application, the consumer owns the SBOM and applicable third-party notices. Do not fork crypto, authentication or schema-validation standards.
