# Architecture (ARCH)

**ARCH-01 (SHOULD): Keep domain logic separate from infrastructure behind consumer interfaces**

Check: Is business logic free of infrastructure concerns (DB, HTTP, external APIs), with infrastructure and external integrations reached through interfaces the consuming layer defines? Follow the layer split the repository already uses (for example handler/usecase/repository)
Why: Business logic mixed with infrastructure or direct external API calls makes testing difficult, causes vendor lock-in, and makes technology changes expensive
Fix: Keep domain logic in pure Go types and functions; wrap infrastructure and external APIs in adapters behind interfaces defined where they are consumed

**ARCH-02 (SHOULD): Inject deps via constructor interfaces (not package globals)**

Check: Are dependencies passed via constructor arguments as interfaces rather than accessed as global variables? (Package-level variables are acceptable in single-binary Lambda/CLI tools when interfaces are defined and tests use save/restore helpers.)
Why: Global variable dependencies and hardcoded dependencies prevent mocking, parallel testing
Fix: Accept dependencies as interface arguments in constructors; use wire/dig only when constructor graphs become complex

**ARCH-03 (SHOULD): Avoid circular deps; use standard layout and internal/**

Check: Are there no circular dependencies, standard layout compliance, and internal/ utilization?
Why: Circular dependencies and package bloat make builds difficult, understanding difficult
Fix: Control dependency direction, comply with standard layout, utilize internal/
