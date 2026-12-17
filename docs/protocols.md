# Protocol boundary adapters

## MCP metadata

Use the official MCP Go SDK v1.9.1 to establish an authenticated and authorized session on an administrator-chosen server before calling `mcpmeta.List`. The catalog calls only tools/list and uses the SDK's negotiated protocol. Current specification: [2026-07-28](https://modelcontextprotocol.io/specification/2026-07-28/server/tools). Set context deadline, page/item budgets and SDK transport/message size limits. Use `Visible` with the server- and actor-specific allowlist for UI projection; empty means none. Never treat server-supplied descriptions, titles, schemas or annotations as trusted instructions/grants. Validate and authorize any tool execution separately against the chosen server, resource, action and tenant; this library performs no execution or autonomous endpoint discovery. Administrative preview likewise requires the caller's authorization.

## Model listing

`models.List` supports the documented [OpenAI-compatible models listing](https://developers.openai.com/api/reference/resources/models/methods/list) at a complete trusted HTTPS endpoint. It only lists models. An injected HTTP client must be configured by the application with appropriate scoped credentials, TLS roots (see trust), timeouts and egress policy; it must not attach credentials to arbitrary endpoints. No redirects, plaintext authentication, or implicit default base URL. A local-provider SDK with its own transport may instead use `Parse` on a successful bounded response. Model IDs and owning organizations are untrusted display metadata. No assumed context window, modalities, tool calls, quota or capability metadata; add provider-specific contract adapters only when documented and tested. Filter by user rights before presenting or using models.

## Audit

`audit.New` needs explicit, trusted actor, tenant, resource, action, outcome and correlation identifiers. Use opaque non-secret identifiers; do not make raw prompts, credentials or sensitive business fields into audit fields. `CloudEvent` implements the [CloudEvents 1.0.2 specification](https://github.com/cloudevents/spec/blob/v1.0.2/cloudevents/spec.md) using the official SDK; wire specversion is 1.0. `Append` requires a consumer-owned sink. No local or remote store is bundled. Ensure transactional outbox/atomic append where applicable, durable access controls, retention and privacy policy, reliable delivery, timestamp trust, and application policy for audit failures. Validate records before storage; a valid record is not proof of authenticity, completeness, or compliance.

No live customer, homelab, provider, or other application has been integrated by these fixtures.
