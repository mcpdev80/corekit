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
