# Context Handling (CTX)

**CTX-01 (SHOULD): Do not store ambiguous request-scoped contexts**

Check: Is context origin and propagation path explicit across layer boundaries, with no request-scoped `context.Context` stored on a struct?
Why: Ambiguous context ownership causes cancellation gaps, timeout inconsistencies, and difficult incident analysis
Fix: Define context ownership per layer, propagate caller context, and document intentional boundary resets

**CTX-02 (SHOULD): Pass context into goroutines that do I/O or wait**

Check: Is context passed when launching goroutines?
Why: Missing context causes goroutine leaks, no cancellation propagation, resource exhaustion
Fix: Always pass context when launching goroutines, monitor context.Done()
