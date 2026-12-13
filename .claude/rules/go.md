---
paths:
  - "**/*.go"
---

# Go Development Instructions

## Scope

- Scope covers implementing, testing, and validating Go source code.
- When adding or changing behavior, add or update `*_test.go` in the same change (MUST).
- Test authoring conventions live in companion Go Test rules (stem `go-test`); the paired test rules apply to `**/*.go`, so pairing applies when editing source files (G-05).
- Handle every returned `error` explicitly; blank-identifier discard needs a justifying comment (ERR-05).
- Wrap errors with `fmt.Errorf("…: %w", err)` to preserve the causal chain.
- Exported functions that perform I/O or may block take `context.Context` as the first parameter.

## Standards

### Naming Conventions

| Component                 | Rule       | Example        |
| ------------------------- | ---------- | -------------- |
| Interface (single-method) | -er suffix | Reader, Closer |
| Interface (multi-method)  | role name  | UserRepository |

### Unexported Helper Placement

| Condition                             | Preferred placement              |
| ------------------------------------- | -------------------------------- |
| Single-struct-specific responsibility | Unexported method on that struct |
| Pure helper shared across types/files | Package-level free function      |

## Guidelines

### Architecture (ARCH)

- ARCH-01 (SHOULD): Keep domain logic separate from infrastructure behind consumer interfaces
- ARCH-02 (SHOULD): Inject deps via constructor interfaces (not package globals)
- ARCH-03 (SHOULD): Avoid circular deps; use standard layout and internal/

### Code Standards (CODE)

- CODE-01 (MUST): Keep consumer-side interfaces focused (typically 1-3 methods)
- CODE-02 (SHOULD): Minimize exported API surface; hide internals with internal/
- CODE-03 (SHOULD): Unexport invariant fields and mutexes; split oversized structs

### Concurrency (CON)

- CON-01 (SHOULD): Ensure goroutines exit (watch context.Done / completion)
- CON-02 (SHOULD): Define lock/completion ownership for shared state

### Context Handling (CTX)

- CTX-01 (SHOULD): Do not store ambiguous request-scoped contexts
- CTX-02 (SHOULD): Pass context into goroutines that do I/O or wait

### Error Handling (ERR)

- ERR-01 (SHOULD): Use distinct sentinel/custom errors per failure mode
- ERR-02 (SHOULD): Panic only for fatal bugs; recover at boundaries
- ERR-03 (SHOULD): Timeouts/retries and classify external errors
- ERR-04 (SHOULD): Do not leak internals in user-facing error messages
- ERR-05 (MUST): Never discard errors with _ unless commented

### Function Design (FUNC)

- FUNC-01 (SHOULD): Split mixed-responsibility or multi-layer functions
- FUNC-02 (SHOULD): Keep generic constraints minimal and locally scoped

### Global / Base (G)

- G-01 (MUST): No secrets or production identifiers in source, logs, or fixtures
- G-02 (SHOULD): Prefer types whose zero value is usable
- G-03 (SHOULD): Copy slices/maps at API boundaries

### Security (SEC)

- SEC-01 (SHOULD): Validate inputs; ban string-concat SQL
- SEC-02 (SHOULD): Escape/sanitize outputs for HTML/JSON/CRLF sinks
- SEC-03 (SHOULD): Authenticate endpoints; verify JWT; enforce RBAC
- SEC-04 (SHOULD): Mask passwords/tokens in logs

### Code Modification Guidelines

- When adding or changing behavior, add or update *_test.go files in the same change; follow companion Go Test rules (stem `go-test`) for test layout.

## Testing and Validation

Operational notes:

- Target at least 80% test coverage when verifying behavior changes.
- Test authoring conventions: companion Go Test rules (stem `go-test`).

On-demand validation: see go-validation skill SKILL.md.
