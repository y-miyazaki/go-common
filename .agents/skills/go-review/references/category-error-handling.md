# Error Handling (ERR)

**ERR-01 (SHOULD): Use distinct sentinel/custom errors per failure mode**

Check: Are sentinel errors defined with distinct semantics, not reused across unrelated failure modes? Are custom errors compatible with errors.Is/As?
Why: Reusing a sentinel error for unrelated conditions (e.g., using ErrNotFound for both "user not found" and "invalid input") defeats programmatic error handling and obscures root cause
Fix: Define distinct sentinel errors per failure category; ensure custom errors implement Unwrap for errors.Is/As compatibility

**ERR-02 (SHOULD): Panic only for fatal bugs; recover at boundaries**

Check: Are panics only for fatal errors and defer+recover implemented?
Why: Panic overuse and missing recover cause sudden application termination, data inconsistency
Fix: Panic only for fatal errors, implement defer+recover, return error for normal errors

**ERR-03 (SHOULD): Timeouts/retries and classify external errors**

Check: Are timeouts set, retries implemented, and errors classified?
Why: Missing timeouts and retries cause infinite waits, failure propagation
Fix: Set context timeout, exponential backoff, classify transient/permanent errors

**ERR-04 (SHOULD): Do not leak internals in user-facing error messages**

Check: Are there no internal implementation exposure, external stack trace disclosure, or SQL statement exposure?
Why: Internal information exposure causes information leakage, provides attack clues, security risks
Fix: Separate user-facing messages and internal logs, don't disclose detailed information

**ERR-05 (MUST): Never discard errors with _ unless commented**

Check: Is every returned `error` handled explicitly — no blank identifier assignment (`_ =` / `_, _ =`) unless a comment on the same line or immediately above justifies the discard?
Why: Silently discarding errors hides failures and makes production incidents hard to diagnose
Fix: Check and wrap errors; when discard is intentional, document why next to the assignment
Exclude: Do not flag a discard whose failure cannot be acted on or cannot occur: writes to `hash.Hash`, `strings.Builder`, or `bytes.Buffer`; `Encode` or `Write` on an `http.ResponseWriter` after the status is sent; best-effort cleanup (`os.Remove` of a temporary file, `Close` on a read-only file, draining a response body with `io.Copy(io.Discard, ...)`). Flag a discard on a path whose failure changes the result the caller reports.
Note: golangci-lint `errcheck` reports unchecked error returns, but by default it ignores `_` assignments and it cannot see whether a comment justifies a discard. When validation output is supplied, take the status of unchecked-call findings from errcheck and cite it; still evaluate `_` discards for a justifying comment.
