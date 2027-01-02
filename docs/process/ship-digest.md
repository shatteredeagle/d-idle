# Shipped-closure digest (report-only)

> status: current (card shipdigest, TASK-32632). Companion of `docs/process/effective-config.md`; background `docs/research/config-scope-2026-12-10.md` (branch agent/cfgscope). Tags: V = run this session.

The config hash (`go run ./cmd/effcfg --app`) identifies the knobs and the plan tables. It does not cover shipped Go code or most embedded data, so two commits can ship different behaviour with an equal hash. The ship digest is a second, separate identity; it is not a field of `Config` and `config_hash` in `release/gates.json` is unchanged.

## What it covers

- Non-test `.go` files of every module package in `go list -deps` of `cmd/d2bot`, `cmd/didlebundle`, `cmd/d2dview` (package set = union over linux, windows, darwin; every non-test file of the directory, whatever its build tags), plus `go.mod` and `go.sum`: kind `code`.
- Every `go:embed` file of those packages, `data/overlay/didle-v1`, `release/features.json`, `release/fork-pins.json`: kind `data`.
- Not covered: tests, docs, backlog, `tools/`, the workflow, the d2d fork binary (pinned by `release/fork-pins.json`).

## Commands

```
go run ./cmd/effcfg --digest                 JSON: ship, code, data, per-package digests, per-file sha256 manifest
go run ./cmd/effcfg --digest --short         the combined 12-hex value (what gates.json records)
go run ./cmd/effcfg --digest-diff A B        shipped paths that differ between two commits (added, removed, changed)
```

Deterministic: sorted repo-relative paths and content hashes, no environment, timestamps or host paths. It needs the go tool.

## Gate check (report-only)

`tools/didle-gate-check.sh` prints a `ship digest:` line. If `release/gates.json` has `ship_digest` and it differs, the line is `WARN ship digest ...` and the exit code is unchanged. As of 2027-01-01 the flag is still false; the flip to `true` is due before the first stable tag, 0.1.12 (owner 2027-01-02); the 2026-12-10 "0.1.9" was for a stable that never shipped (OPEN: the owner may postpone it). `ship_digest_blocking` is `false` (owner decision 2026-12-10: report-only in 0.1.8; flip to `true` for 0.1.9, after which a mismatch blocks a stable tag). `ship_digest` is optional and not set yet: record it next to the evidence of the soaked commit.

## Measured values (V, `--digest` run on exported trees, measured 2026-12-10; re-run `effcfg --digest --short` before quoting)

| commit | ship | code | data |
|---|---|---|---|
| `didle-v0.1.6` = `1767faa24` | `96788aa88162` | `0ecc33f373d9` | `2a45f3372a7f` |
| origin/main `6a3001545` | `534d601f4d0d` | `017784facb93` | `d3ecee9405f0` |

The config hash is `bfaf8094fdc6` at both. Shipped paths that differ (`--digest-diff 1767faa24 6a3001545`, 21 files):

```
changed  cmd/d2bot/adapters.go
changed  cmd/d2bot/boss.go
changed  cmd/d2bot/bossstage.go
changed  cmd/d2bot/glancewire_reset.go
changed  cmd/d2bot/playcapwire.go
changed  cmd/d2bot/vaulttidy.go
changed  data/questboard/readiness.json
changed  internal/boss/act1.go
changed  internal/boss/encounter.go
changed  internal/boss/encounters.json
changed  internal/boss/types.go
changed  internal/bot/actgate.go
changed  internal/bot/death.go
changed  internal/bot/loop.go
changed  internal/bot/mode.go
changed  internal/combat/fighter.go
changed  internal/data/statdesc.go
added    internal/questboard/parkhint.go
changed  internal/questboard/readiness.go
changed  internal/scenario/pgpage.go
changed  internal/vaultkeep/keep.go
```

The 7 files of `docs/process/didle-cut-0.1.7-from-rc.md` section 3 (taken at an earlier main) are all in this list; main has moved since, so it holds 14 more (boss, act gates, combat, playcap). The rc and main are different shipped code with the same config hash.
