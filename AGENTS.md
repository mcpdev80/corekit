# CoreKit contributor instructions

- Work in English in the repository. Human-specified, AI-assisted, machine-verified.
- One issue, one focused PR, one required CI workflow. Do not merge before successful CI and documented review.
- Read docs/architecture.md and docs/module-contract.md before coding. Reuse an existing standard, SDK or qualified implementation first. Do not invent a framework or duplicate a working service.
- Start from concrete consumer needs and checked-in evidence. Confirm reuse and source-license compatibility before moving any code. Preserve attribution and regression tests.
- Prefer small Go packages, standard library and narrow contracts; do not make a product or vendor a dependency. No imports from other repositories' internal packages.
- Avoid hard-coded providers, model names, endpoints, credentials, tenancy assumptions, or required deployment platforms. Use explicit injected configuration, context cancellation and typed errors where needed.
- Fail closed at authorization boundaries; do not log secret values or use live private data in tests. Consumer-specific policies stay with the consumer.
- Use established standards where they actually apply. MCP is an optional external integration boundary, not mandatory internal IPC. Do not introduce a service, new module, database or abstraction without evidence.
- Keep go.mod minimal, document new dependencies, preserve public contracts and version deliberately. Do not commit credentials, private URLs, customer data or local replace directives.
- Run formatting, vet, build and relevant unit/contract tests. Report unfinished or unverified work honestly.
- Never change consumer repositories, production services or deploy targets as a side effect of a CoreKit issue.
