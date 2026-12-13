# Go Review Checklist

## Architecture (ARCH)

- ARCH-01 (SHOULD): Keep domain logic separate from infrastructure behind consumer interfaces
- ARCH-02 (SHOULD): Inject deps via constructor interfaces (not package globals)
- ARCH-03 (SHOULD): Avoid circular deps; use standard layout and internal/

## Code Standards (CODE)

- CODE-01 (MUST): Keep consumer-side interfaces focused (typically 1-3 methods)
- CODE-02 (SHOULD): Minimize exported API surface; hide internals with internal/
- CODE-03 (SHOULD): Unexport invariant fields and mutexes; split oversized structs

## Concurrency (CON)

- CON-01 (SHOULD): Ensure goroutines exit (watch context.Done / completion)
- CON-02 (SHOULD): Define lock/completion ownership for shared state

## Context Handling (CTX)

- CTX-01 (SHOULD): Do not store ambiguous request-scoped contexts
- CTX-02 (SHOULD): Pass context into goroutines that do I/O or wait

## Error Handling (ERR)

- ERR-01 (SHOULD): Use distinct sentinel/custom errors per failure mode
- ERR-02 (SHOULD): Panic only for fatal bugs; recover at boundaries
- ERR-03 (SHOULD): Timeouts/retries and classify external errors
- ERR-04 (SHOULD): Do not leak internals in user-facing error messages
- ERR-05 (MUST): Never discard errors with _ unless commented

## Function Design (FUNC)

- FUNC-01 (SHOULD): Split mixed-responsibility or multi-layer functions
- FUNC-02 (SHOULD): Keep generic constraints minimal and locally scoped

## Global / Base (G)

- G-01 (MUST): No secrets or production identifiers in source, logs, or fixtures
- G-02 (SHOULD): Prefer types whose zero value is usable
- G-03 (SHOULD): Copy slices/maps at API boundaries

## Security (SEC)

- SEC-01 (SHOULD): Validate inputs; ban string-concat SQL
- SEC-02 (SHOULD): Escape/sanitize outputs for HTML/JSON/CRLF sinks
- SEC-03 (SHOULD): Authenticate endpoints; verify JWT; enforce RBAC
- SEC-04 (SHOULD): Mask passwords/tokens in logs

## Testing (TEST)

- TEST-00 (MUST): Add or update \*_test.go in the same change as behavior
- TEST-01 (SHOULD): Prefer table-driven tests with subtests and edges
- TEST-02 (SHOULD): Design testable APIs; inject time and rand
- TEST-03 (SHOULD): Stub external deps through consumer interfaces
- TEST-04 (SHOULD): Share helpers/fixtures outside production packages
- TEST-05 (SHOULD): Isolate integration tests with build tags
- TEST-06 (SHOULD): Keep one assertion stack per package; match sibling tests
- TEST-07 (MUST): Prefix every \*_test.go filename with the source stem under test

## Test Anti-Patterns (TAP)

- TAP-01 (SHOULD): Using `testify/assert` (non-fatal) in table-driven subtests
- TAP-02 (SHOULD): Disabling revive or golangci as a whole on `*_test.go`
- TAP-03 (SHOULD): Refactoring production code solely to inject mocks unless a test already justifies the seam
