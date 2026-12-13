# Test Anti-Patterns (TAP)

**TAP-01 (SHOULD): Using `testify/assert` (non-fatal) in table-driven subtests**

Check: Are non-fatal `testify/assert` calls used inside `t.Run` subtests?
Why: Non-fatal assertions allow subtests to continue after failure, producing mixed failure modes
Fix: Use `t.Fatalf` inside `t.Run`, or testify `require` only — not `assert`

**TAP-02 (SHOULD): Disabling revive or golangci as a whole on `*_test.go`**

Check: Are file-wide `//nolint` or linter-disable directives applied to entire `*_test.go` files?
Why: Blanket disables hide real test bugs (unchecked errors, races, secrets in fixtures)
Fix: Target specific linters or rules with a documented reason; keep checks that catch real test bugs

**TAP-03 (SHOULD): Refactoring production code solely to inject mocks unless a test already justifies the seam**

Check: Was production code restructured only to inject mocks when hand-written stubs would suffice?
Why: Unjustified seams widen the API surface and increase maintenance cost
Fix: Prefer consumer-side stubs in the test file; adopt mockery/gomock only when call contract is what the test must prove
