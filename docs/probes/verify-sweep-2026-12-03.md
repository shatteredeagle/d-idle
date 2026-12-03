# Verify sweep, 2026-12-03

User decision 2026-12-02: of 265 cards in Verify (merged, never checked live) sweep the riskiest 10, accept the rest as "synthetic proof accepted" under [ADR 0031](../adr/0031-synthetic-proof-over-user-look.md). Card: verifysweep. No live game was used.

## Ranking method
1. All Verify cards were read from `backlog/tasks/*.md` (status Verify: 265, not 263; the count grew by two).
2. Mechanical score = sum of keyword weights over title and `owns:` paths: update/bundle/signing/swap 9, user-data delete or atomic write or migrate 8, death/revive/merc economy 7, control channel 6, lifecycle (shutdown, boot.pid, relaunch) 6, item flows 5, behaviour change/graduation 3, bot code 2, UI 1; research/design docs -3, tooling -1, plan data -1; a card whose `owns:` is all docs -4. The regex over-matches (for example "update" in prose), so it only orders the tail.
3. The top 10 were then picked by hand from the highest-risk classes (U = unverified claim about the ranking itself; the regex score is a heuristic, V for the test runs below).

## Top 10 and proof
All commands run on the worker host at nice 19: `labrun the worker host -- nice -n 19 go test -short -count=1 -p 2 <pkgs>`; all passed (V). Packages run: `./internal/didleupdate/... ./internal/savesafe/... ./internal/vaultkeep/... ./internal/store/... ./internal/merc/... ./cmd/didlebundle/...`, then `-run 'VaultClear|Merc' ./cmd/d2bot/`, then `./cmd/didleboot/... ./internal/questboard/... ./internal/bot/ -run 'Boot|Pid|Death|Revive|Park|Refusal|Recovery'`.

| # | Card | Why risky | Offline proof | Tag |
|---|---|---|---|---|
| 1 | TASK-1466 upd4-swap | replaces the running install, rollback | `go test ./internal/didleupdate -run 'Crash|DiskFull|Permission|Rollback|Corrupt|SelfTest|Clean'` (crash, full disk, permission error and corrupt journal at every step, rollback crash at every step) | V |
| 2 | TASK-1462 upd1-manifest (+1470 key) | signature verify, key rotation | `-run 'Verify|Embedded|Revoked|Admit|Strict'` | V |
| 3 | TASK-1464 upd3-extract | untrusted archives (path escape, links, setuid, bombs, ENOSPC) | `-run Extract` | V |
| 4 | TASK-1463 upd2-fetch | network input, allow-list, ETag, caps | `go test ./internal/didleupdate -run Fetch` | V |
| 5 | TASK-1469 upd5-launcher | start-time apply, rollback flags | `go test ./cmd/didlebundle` | V |
| 6 | TASK-1132 savesafe | rolling backup, repair of the character file, disk guard | `go test ./internal/savesafe` (zero-byte restore, corrupt, no backup, disk low) | V |
| 7 | TASK-1328 vaultclear | deletes the vault | `go test ./cmd/d2bot -run VaultClear` | V |
| 8 | TASK-1077 tuningwrite | atomic tuning.json writes, loud restore | `go test ./internal/store` | V |
| 9 | TASK-1114 fix1b (with 1095, 1113) | moves, sells and equips user items | `go test ./internal/vaultkeep` (flows, held rule, merc journal) | V |
| 10 | TASK-1083 mercgold (+1495) | dead merc, revive cost, trip reason | `go test ./cmd/d2bot -run Merc ./internal/merc` | V |

Also run and green (V): `cmd/didleboot` (boot.pid, 1153/1164) and the bot/questboard death, park and refusal tests (1071, 1080, 1081, 1099). Next in line if more is wanted: 1113, 1049, 1181, 1096, 1283 to 1285, 1436.

What these do not show (U): that a real GitHub release is signed and fetched end to end (the sign job has never run), and Windows behaviour of swap and watchdog (needs the test PC).

## The rest
255 cards go to [verify-accepted-2026-12-03.json](verify-accepted-2026-12-03.json): id, title, `reason_class` (docs-or-research-only 61, design-or-research 70, offline-code-unit-proof 68, tooling-offline 22, graduated-knob-or-behaviour-unit-proof 14, plan-data 12, ui-cosmetic 8). The coordinator closes them; this branch edits no other card.

## Defects and stale text
- No code defect found in the ten sweeps.
- TASK-1470 relkey: its `result:` names `release.pub` (fingerprint f00f1e0dd02f3441) but that file no longer exists; the 2026-12-01 decision reuses the updater key, and the embedded file is `internal/didleupdate/pubkeys/container-current.pub`, pinned byte-equal to `deploy/d2d-container/pubkeys/current.pub` by a test (V). Stale card text; correct it when closing. The release `sign` job still has never run (U): the one thing that can only be proved on the real release path.
- The generic regex ranking is only a heuristic; a few Verify cards of low score may still touch user data. Any card the coordinator doubts can be added to the sweep by id.
