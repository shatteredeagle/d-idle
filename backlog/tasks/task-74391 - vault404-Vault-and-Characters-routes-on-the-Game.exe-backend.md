---
id: TASK-74391
title: 'vault404: Vault and Characters routes on the Game.exe backend'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-13T19:46:00Z'
updated_date: '2026-12-15T21:25:00Z'
labels:
  - bot
  - bug
  - lane-bot
milestone: m-19
dependencies: []
priority: medium
ordinal: 68742000
card: "vault404"
branch: agent/vault404
lane: parked
verified: offline
evidence: "merged via queue #3193 (commit 9efff45, 2026-12-13); not verified live"
live_check: "labrun a build of d2bot from main, start the Game.exe-backend line with --attach --ladder --watch on a hidden instance, then curl GET /api/vault and GET /api/characters with the viewer cookie; success: HTTP 200 with a JSON body, not 404 (docs/probes/attach-404-2026-12-16.md)"
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; platform: reopen when the packaged-app and UI release checklist (docs/live-checks.md) schedules the live run on the lab Mac or Windows PC"
owns:
  - "cmd/d2bot/charwire.go"
  - "cmd/d2bot/live.go"
  - "cmd/d2bot/charwire_gameexe_test.go"
exclusive: []
contracts: []
result: "Game.exe backend (live.go) never set ladderOptions.vaultRoot or .characters, so Fun.Vault and Fun.Characters stayed nil and the routes were never mounted (404); the d2d backend set both. Now wireGameExeDesks sets them; additive, no contract change. Offline tests only, not verified live. | Cleanup 2026-12-20 (bclean-verify7): kept in Verify, live check still wanted: game.exe is the oracle backend, d2d the product: low value, no earned run covers --attach | Cleanup 2026-12-20 (bclean-verify7): kept in Verify, live check still wanted: game.exe is the oracle backend, d2d the product: low value, no earned run covers --attach"
board_note: "agent/vault404 card merged to origin/main (9efff459b7, files in owns changed) despite status Deferred; closed by board-drift 2026-12-29 from git, not a live check"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 wireGameExeDesks sets vaultRoot and a Characters desk on the Game.exe backend (--attach, --managed)
- [x] #2 go test -p 1 ./cmd/d2bot ./internal/watch passes
<!-- AC:END -->
