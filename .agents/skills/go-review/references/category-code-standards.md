# Code Standards (CODE)

**CODE-01 (MUST): Keep consumer-side interfaces focused (typically 1-3 methods)**

Check: Are interfaces defined on the consumer side, and does each one declare only methods its consumers call? Do not flag an interface for its method count alone when its consumers call every method, or when it is an exported contract with several implementations, or when its consumers are outside the reviewed code (an interface whose callers you cannot see is not evidence of an unused method)
Why: Methods a consumer never calls make mocking difficult, increase test burden, and couple the consumer to a provider's full surface
Fix: Split an interface into focused roles when consumers call only a subset of its methods; define interfaces where they are consumed

**CODE-02 (SHOULD): Minimize exported API surface; hide internals with internal/**

Check: Are there no excessive exports, unclear package name responsibilities, or unused internal/?
Why: Excessive exports increase API surface area, make maintenance difficult, increase breaking change risk
Fix: Minimize public APIs, express responsibility in package names, hide internal implementation with internal/

**CODE-03 (SHOULD): Unexport invariant fields and mutexes; split oversized structs**

Check: Are fields with invariants unexported and protected by methods? Are mutexes unexported? Are structs with 20+ fields split?
Why: Exposing fields that maintain invariants breaks encapsulation and causes race conditions; exported mutexes leak synchronization details
Fix: Unexport fields that enforce invariants and provide accessor methods. Keep exported fields for DTOs, config structs, and serialization targets. Split large structs by responsibility
