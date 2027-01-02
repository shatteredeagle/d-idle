# Go modules and tools: rule and register

## Authority
Owner decision, 2027-01-05: "I give you full authority to find and use any modules that we need." This lifts the old "standard library ONLY" rule (AGENTS.md). The Flutter toolchain under `ui/` (ADR 0038) is separate and unaffected.

## Guardrails (coordinator-proposed, owner may change)
a. Every module or tool gets one row in the register below: name, exact pinned version (never latest), SPDX licence, purpose, consumer (product module or dev-only tool), date added, who added.
b. The licence must be compatible with the project licence (ADR 0010, same as d2d). No GPL/AGPL copyleft into the product module without an owner word.
c. Prefer the standard library when the equivalent is under about 50 lines.
d. Dev-only tools (staticcheck, deadcode, errcheck, govulncheck) go in a nested module or run as pinned `go run pkg@version`, so the product `go.mod` stays small.
e. In the same change run `go mod tidy`, `go mod verify` and `govulncheck ./...` (or say not run). `go.sum` is committed.
f. No module that fetches or phones home at runtime or build beyond the Go proxy.
g. `go.mod` and `go.sum` are edited through ONE integrator lane at a time (lane-ops), because parallel worktrees collide. Other lanes ask in their report.
h. The offline build must still work from the module cache or vendor directory. No vendoring is set up today; how the offline build is kept working is U until the first dependency lands (the integrator states it then).

## Register

| Name | Version (pinned) | SPDX licence | Purpose | Consumer | Added | By |
|------|------------------|--------------|---------|----------|-------|----|
| (none yet) | | | | | | |
