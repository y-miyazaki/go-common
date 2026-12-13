# Global / Base (G)

**G-01 (MUST): No secrets or production identifiers in source, logs, or fixtures**

Check: Are API keys, passwords, tokens, and production identifiers absent from source, logs, and test fixtures or table rows?
Why: Embedded secrets cause security breaches, credential leakage, audit violations
Fix: Remove the values; use obvious placeholders in examples and fixtures, and load real secrets from the environment or a secret manager (in tests, only in gated integration tests)

**G-02 (SHOULD): Prefer types whose zero value is usable**

Check: Are types designed so their zero value is a valid and useful state where possible? (Types requiring mandatory initialization such as DB clients or config structs are exempt when documented.)
Why: Types with unusable zero values require mandatory initialization guards and cause subtle nil-dereference bugs when forgotten
Fix: Design structs so the zero value represents a valid empty state (e.g., sync.Mutex zero value is an unlocked mutex); document when zero value is not valid

**G-03 (SHOULD): Copy slices/maps at API boundaries**

Check: Are slices and maps copied when accepting from or returning to external callers?
Why: Shared references to slices/maps allow external callers to mutate internal state, violating encapsulation and causing hard-to-reproduce data corruption
Fix: Copy incoming slices/maps before storing in structs; return copies rather than direct internal references to callers
