# Reuse evidence and attribution

## apierror

Source: [BaseHarbor internal/apierror/error.go](https://github.com/mcpdev80/baseharbor/blob/122186edd0d36ca7057b2e0aa729912ef5f0b9e6/internal/apierror/error.go) and [original tests](https://github.com/mcpdev80/baseharbor/blob/122186edd0d36ca7057b2e0aa729912ef5f0b9e6/internal/apierror/error_test.go), commit `122186edd0d36ca7057b2e0aa729912ef5f0b9e6`, under [Apache-2.0](https://github.com/mcpdev80/baseharbor/blob/122186edd0d36ca7057b2e0aa729912ef5f0b9e6/LICENSE). No root NOTICE file was present at that snapshot. CoreKit preserves the license and original regression tests; adapted files carry change notices.

Existing uses include BaseHarbor's [HTTP security middleware](https://github.com/mcpdev80/baseharbor/blob/122186edd0d36ca7057b2e0aa729912ef5f0b9e6/internal/httpsecurity/middleware.go) and [runtime-resource API](https://github.com/mcpdev80/baseharbor/blob/122186edd0d36ca7057b2e0aa729912ef5f0b9e6/internal/runtimeresourceapi/handler.go).

- Retained: typed stable error codes, HTTP status defaults, explicit safe messages, error-chain identity, JSON omission of cause and status in the legacy envelope.
- Excluded: BaseHarbor's config-file error sentinels, handlers, product policy.
- Changed: unknown codes and invalid or wrong-class HTTP overrides fall back to generic internal error; add a separate RFC 9457 response projection. Existing valid default mappings and valid explicit same-class statuses remain supported.
- Alternatives: use Go's errors/net/http directly; they already supply wrapping and status primitives but not the existing shared typed classification and safe public projection. Reusing the small established contract avoids a new dependency or a second framework. For the HTTP boundary use [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457.html), not an invented problem format.
- Verification: preserved source regression tests, added table/negative tests and an isolated external Go-module HTTP consumer test. The external fixture validates public imports and runtime behavior; it is not a real BaseHarbor or AI Workspace integration. Actual product migrations require dedicated review.

Do not insert upstream diagnostics, tokens, private URLs or secret values into public messages, and do not log full error structures or error chains without a separately applied logging policy. Applications own authentication, resource-level authorization, response status and safe message selection.

## preflight

Source: [BaseHarbor internal/preflight/preflight.go](https://github.com/mcpdev80/baseharbor/blob/122186edd0d36ca7057b2e0aa729912ef5f0b9e6/internal/preflight/preflight.go) and [original tests](https://github.com/mcpdev80/baseharbor/blob/122186edd0d36ca7057b2e0aa729912ef5f0b9e6/internal/preflight/preflight_test.go), same Apache-2.0 snapshot. Observed consumers: [app lifecycle](https://github.com/mcpdev80/baseharbor/blob/122186edd0d36ca7057b2e0aa729912ef5f0b9e6/cmd/baha/app_lifecycle.go) and [app preflight](https://github.com/mcpdev80/baseharbor/blob/122186edd0d36ca7057b2e0aa729912ef5f0b9e6/cmd/baha/app_commands.go).

- Retained: ordered synchronous checks, separate timeout budgets bounded by the parent context, all-required-pass aggregate, internal typed error identity, OK/FAIL text for required checks.
- Modified: raw cause text is no longer copied into public details. Authors can provide a reviewed public FailureDetail. Optional checks must be explicitly marked; they remain visible and do not by themselves fail the aggregate. Cancellation fails the aggregate, and later callbacks are skipped. Missing callbacks fail safely. Format returns writer errors; WARN is only for failed optional checks. Context deadlines are cooperative, not hard interruption. The original deadline test uses Go's standard fake-clock synctest to avoid timing flakes.
- Excluded: all actual network/provisioning checks, product-specific capability policy, and runtime dependencies. The Go standard library's context/errors/io primitives suffice; no workflow engine is warranted. Callers own the timeout policy, selected endpoints and provider SDKs.
- Verification: preserved the original two behavioral regressions, added cancellation, safe serialization, optional and required checks, independent and parent deadline, missing callback and writer-error tests. The external fixture models an onboarding consumer using both packages. No product integration or real provider connection is claimed.

The public check name and optional safe detail must not contain secrets or raw diagnostics. A preflight pass is only evidence that the explicitly configured callbacks passed; it is not an authorization decision or a guarantee of application health.

## Identity, tenancy, authorization and credentials

Source files and tests from the same public Apache-2.0 BaseHarbor snapshot 122186edd0d36ca7057b2e0aa729912ef5f0b9e6: [principal](https://github.com/mcpdev80/baseharbor/tree/122186edd0d36ca7057b2e0aa729912ef5f0b9e6/internal/identity), [tenancy](https://github.com/mcpdev80/baseharbor/tree/122186edd0d36ca7057b2e0aa729912ef5f0b9e6/internal/tenancy), [RBAC](https://github.com/mcpdev80/baseharbor/tree/122186edd0d36ca7057b2e0aa729912ef5f0b9e6/internal/authorization), and [credential broker](https://github.com/mcpdev80/baseharbor/tree/122186edd0d36ca7057b2e0aa729912ef5f0b9e6/internal/credential). Adapted files preserve license and have change notices.

- identity: retained principal claims, context and metadata serialization; changed context keys, snapshot mutable fields and preserve exact case-sensitive claim identity rather than lowercasing. Claims and the descriptive IssuerVerified flag never constitute authentication or a grant; only trusted authentication code may populate a principal. String output omits personal claim details, while JSON is for authorized internal use.
- tenancy: preserved single-tenant ambiguity checks and role deduplication; added explicit selection against trusted membership records, with no cross-tenant role aggregation and immutable context snapshots.
- authorization: preserved default-deny and union of known roles, moved fixed editor/viewer CRUD into test fixtures; consumers define exact permissions and roles. Explicit denials override grants. The service is immutable and only evaluates already-resolved trusted roles; consumers own resource-level ACLs and tenant selection.
- credential: preserved opaque scoped resolver, no-op failure and JSON omission of payload; added safe wrapping, scope-required checks, expiry rejection, context handling and redacted formatting. A real backend still must enforce scope; this package stores no secrets and does not provide authorization or a vault.

These contracts are reused on proven boundaries without an IAM, policy, or secret-server dependency. The existing regressions plus new scope/deny/case/mutation/secret-output tests and an isolated external consumer fixture verify the library in isolation. No actual product integration, OIDC login flow, secret provider, or live backend has been verified here.
