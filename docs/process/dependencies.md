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
| golang.org/x/tools (cmd/deadcode) | v0.54.0 | BSD-3-Clause | Report of unreachable functions (`tools/ci/deadcode.sh`, advisory) | dev-only tool, run as pinned `go run`, not in go.mod | 2027-01-05 | lane-ops |
| honnef.co/go/tools (cmd/staticcheck) | v0.8.2 | MIT | SA checks plus U1000 unused code (`tools/ci/staticcheck.sh`, advisory) | dev-only tool, run as pinned `go run`, not in go.mod | 2027-01-05 | lane-ops |

### Notes on the two dev-only rows (vetting 2027-01-01, card deadcodeexp, docs/probes/dt-deadcode-experiment.md; V = read from the module cache or sum.golang.org)
- golang.org/x/tools v0.54.0: h1:tT+OZzQ57B3lzu8qJEP7Wuw9EENlPGHJp/r5wQk2JYY= (tag 2026-12-09), maintainer the Go team. Linked in: x/mod v0.44.0, x/sync v0.25.0, x/telemetry v20261209 (BSD-3-Clause each). x/telemetry only writes local counters unless switched on (S); the script sets `GOTELEMETRY=off`.
- honnef.co/go/tools v0.8.2: h1:+jPbCzuYxYrcoOvCecYUFDj+XJQRmzIhJmlbpps21Zk= (tag 2026-10-12), single long-running maintainer (S). Linked in: x/tools v0.51.0, x/exp/typeparams (BSD-3-Clause), BurntSushi/toml (MIT).
- Guardrails: a, b (permissive licences), d (pinned `go run`, product go.mod and go.sum untouched, checked by `git diff` on both), f (no runtime or build phone-home beyond the Go proxy and sum.golang.org). e: `go mod tidy` and govulncheck not needed, the product module did not change. h: a CI runner needs the Go proxy for these two reports; offline, they print "tool failed" and exit 0.
