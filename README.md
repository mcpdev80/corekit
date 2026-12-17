# CoreKit

Reusable, provider-neutral foundation packages for Go applications.

CoreKit is an Apache-2.0 licensed Go library, not an application platform, agent framework, deployment tool or collection of mandatory services. Applications own their domain logic and deployment choices.

## Status

Implemented packages (not released):

- [`apierror`](apierror/) — typed API errors and RFC 9457 problem details.
- [`preflight`](preflight/) — ordered, context-aware checks with safe public results.
- [`identity`](identity/) — trusted principal metadata and context snapshots.
- [`tenancy`](tenancy/) — explicit tenant selection against authoritative memberships.
- [`authorization`](authorization/) — immutable, configurable role grants and explicit denials.
- [`credential`](credential/) — scoped opaque secret resolver contract.
- [`oidc`](oidc/) — ID-token verification with standard OIDC discovery and explicit client/nonce binding.
- [`schema`](schema/) — offline JSON Schema 2020-12 registry and instance validation.
- [`config`](config/) — scoped preference resolution and validated, in-memory configuration migrations.
- [`trust`](trust/) — explicit public CA trust configuration for TLS clients.
- [`discovery`](discovery/) — configured provider metadata and observed capabilities.
- [`mcpmeta`](mcpmeta/) — bounded MCP tool catalog and explicit visibility filter.
- [`models`](models/) — configured OpenAI-compatible model listing adapter.
- [`audit`](audit/) — minimal correlated audit records and standard CloudEvents projection.

See [reuse evidence and attribution](docs/reuse.md). Other candidates are documented in [Architecture](docs/architecture.md).

## Integration

After the first reviewed release, consumers will use standard Go modules and pin an explicit version:

```sh
go get github.com/mcpdev80/corekit@v0.1.0
```

This is an illustrative future version, not an available release. Import only the packages needed. No private credentials, product checkout, Go workspace or local replace directive should be required to consume a published version.

## Development

- Go API minimum: 1.26.0. Use a currently supported and patched toolchain; CI starts with Go 1.26.12.
- Standards-backed adapters use pinned go-oidc, jsonschema-go, MCP and CloudEvents SDKs; see [dependency inventory](docs/dependencies.md).
- Run `go fmt ./...`, `go vet ./...`, `go build ./...` and `go test -race -count=1 ./...`.

Read [Architecture](docs/architecture.md), [Module acceptance](docs/module-contract.md) and [AGENTS.md](AGENTS.md) before introducing a package.

## License

[Apache License 2.0](LICENSE).
