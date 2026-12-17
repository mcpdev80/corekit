# Architecture decision: one foundation library

Status: accepted for repository bootstrap; individual packages require separate review.

## Scope

CoreKit provides small, reusable technical building blocks. Products retain their own models, database schemas, business rules, UI, permissions and deployment. Existing external services and standard SDKs remain the preferred implementation for identity, model routing, secrets, storage and telemetry. A consumer may use CoreKit without any particular product or infrastructure stack.

Start with one Go module and one release stream. A package is a source-level boundary, not a process, server or independently versioned module. Place public packages at the module root, and hide implementation details in internal packages when warranted. Split a separately versioned Go module only when real consumer needs justify independent compatibility or release cycles. Do not create speculative placeholder packages.

## Package boundaries and candidates

| Candidate | Responsibility | Explicitly out of scope |
| --- | --- | --- |
| apierror (implemented) | Safe typed error classification and RFC 9457 projection | Product-specific errors and authorization policy |
| preflight (implemented) | Ordered, cooperatively cancellable checks and safe typed outcomes | Orchestration, network scanning, provisioning |
| identity / oidc (implemented) | Trusted principal metadata and provider-neutral ID-token verification | IAM server, product roles, browser session ownership |
| tenancy / authorization (implemented contracts) | Explicitly selected tenant scope and configurable exact role grants | Universal application authorization or shared user database |
| credential (implemented contract) | Opaque scoped secret references and resolver interface | A new secret store, logging credential material |
| schema (implemented) | Offline canonical-ID registry and SDK instance validation | Product-owned schemas, custom schema language |
| config (implemented) | Explicit managed/preferences layers, provenance and versioned document transformations | Product schemas, authorization, file/DB migrations, persistence |
| trust (implemented) | Explicit platform/additive or private public CA trust for TLS clients | Certificate issuance, key discovery, insecure modes |
| discovery (implemented) | Configured provider metadata, exact declared capabilities and explicit probe observations | Automatic endpoint scanning, global service registry, authorization |
| mcpmeta (implemented) | Authorized-session MCP tool metadata and visibility projection | Tool execution, sessions, OAuth flow, grants |
| models (implemented) | Explicit OpenAI-compatible model listing | Model inference, provider-specific routing, capability guessing |
| audit (implemented) | Validated correlated records, sink contract and CloudEvents projection | Durable/immutable store, transactional outbox, retention and event broker |
| speech | Provider-neutral STT/TTS contracts on demonstrated reuse | Bundling models or engines, assuming fixed providers |

First extract and qualify one small existing candidate (apierror or preflight). Verify actual source and license, compare existing SDKs, preserve behavior and tests, then demonstrate consumer use without product-internal imports. Start with an isolated consumer test; do not modify an active product release branch.

## Integration standards

Adopt standards at actual boundaries, not as layers on every package:

| Boundary | Standard / approach |
| --- | --- |
| Go library | Go modules, stable exported API, context.Context |
| API contracts | OpenAPI 3.1 or later compatible verified version; JSON Schema 2020-12 |
| HTTP errors | RFC 9457 Problem Details where applicable |
| Identity | OIDC, OAuth 2.0 standards and accepted security best practices |
| Tool integrations | MCP, using a supported version and standard SDK; JSON-RPC where specified |
| Events | CloudEvents where event interoperability is needed |
| Telemetry | OpenTelemetry / OTLP; injectable/no-op instrumentation |
| Service distribution | OCI for standalone deployable services, not Go libraries |
| Supply chain | SPDX or CycloneDX for distributed artifacts when relevant |

Verify current versions and compatibility when implementing each boundary. No proprietary replacement protocol. Do not impose MCP on in-process calls or containers on libraries. Configuration is explicit, schema-validated where useful, and provider-independent; optional capabilities are discoverable rather than fabricated. Consumers decide central versus personal configuration, ACLs and user consent; CoreKit must not bypass these decisions.

## Dependency and compatibility rules

- Dependencies point from the consumer toward CoreKit, never from CoreKit toward a product.
- Prefer the Go standard library, then established compatible SDKs. Justify and review third-party dependencies, licenses and transitive dependencies.
- Define packages before adding adapters. Prefer narrow interfaces at the consumer, unless a common public contract is proven.
- Avoid global mutable state, hidden network calls and implicit credentials. Use explicit dependencies, deadlines and cancellation for I/O.
- Do not expose secrets or untrusted upstream details in logs, serialization or public errors. Authorize at consumer boundaries.
- Keep standard schemas and contracts canonical; generate or validate cross-language bindings rather than forking definitions.
- Preserve the original license and attribution for reused source. Do not import private or incompatible-licensed material.
- Keep a native Go library simple; no required server, registry or runtime services.
