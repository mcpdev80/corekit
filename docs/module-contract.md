# Package acceptance and releases

A new reusable package requires a real standalone or cross-product use case and a short decision documenting why an existing standard/library alone is insufficient.

## Acceptance checklist

1. **Evidence:** identify actual consumers, compatible source/license evidence, existing alternatives and impact on the existing implementation.
2. **Contract:** purpose, exported API, configuration and capability boundaries, supported protocol versions (where applicable), inputs/outputs, error and cancellation semantics, concurrency, compatibility and ownership. If wire/config schemas are needed, use an established specification, not a new schema format.
3. **Security:** default-deny for security decisions, explicit authorization ownership, safe error details and secret handling, no provider-specific credentials or mandatory model. Test negative paths, isolation and failure behavior where applicable.
4. **Verification:** deterministic unit/contract tests, preserve original regression tests for extracted code, demonstrate a consumer integration in an isolated test, document non-tested external dependencies. Real provider tests are separate from synthetic fixtures.
5. **Maintenance:** minimal dependency set, license/attribution, meaningful documentation and examples, change notes and compatibility/migration guidance. Services, if ever separately extracted, additionally need health, readiness, lifecycle, reproducible OCI artifacts and applicable SBOMs.

## Release policy

- Initially one root Go module and one SemVer tag stream. Start with v0.1.0 only after at least one usable package passes acceptance.
- v0.x is explicitly pre-stable; document breaking changes and upgrade paths. At v1.0.0, compatible changes follow Semantic Versioning. Follow Go semantic import versioning for v2+; introduce a new major path rather than silently breaking an established API.
- Pin explicit released versions in consumers' go.mod files. No mutable branch dependencies, consumer-local replace directives, or unreviewed forks. Avoid forcing application upgrades solely on the basis of latest version; qualify relevant updates.
- Every release must identify its reviewed commit, passed CI, changes, dependencies and applicable licenses. Never move a published tag.
- After merging a reviewed release candidate, a maintainer runs the existing **CI** workflow on `main` with the exact `release_tag` input. A dispatch without a version only runs verification. The existing Go checks gate publication. The workflow records a module CycloneDX SBOM, source commit, tree, workflow run and evidence checksums before creating the tag and release. It then verifies the module version, source commit and Go checksums through the public module proxy and checksum database.
- Version 0 releases and SemVer pre-releases are labeled as GitHub pre-releases. If verification fails after the tag was created, investigate and rerun the same workflow at the same commit where appropriate. A published version is immutable. A corrected source revision requires a new version.
- One required, minimal CI workflow for PRs; add stronger checks only as real packages justify them. Do not publish a release or claim functional verification for a bootstrap with no functional code.
- Toolchain changes require compatibility review for consumers. CI uses a pinned, security-maintained Go patch; the go directive defines the minimum language/module version. Build and runtime security patching remain the consumer's responsibility.

References: [Go modules](https://go.dev/ref/mod), [Go release policy](https://go.dev/doc/devel/release), [Semantic Versioning 2.0.0](https://semver.org/).
