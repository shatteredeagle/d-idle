---
id: TASK-654
title: 'bulkid: bulk identify, Cain trip planner, mass reveal'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-18T21:49:00Z'
updated_date: '2026-11-27T02:02:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-20
dependencies: []
priority: medium
ordinal: 325000
card: "bulkid"
verified: offline
result: "merged, not verified live: offline: bulk identify planner and Cain trip are tested on fakes and not wired to the town click path. Earlier result: B1-B5 built offline: identify.* knobs and filter table, planner, chunked stash-pack moves with journal, Cain trip orchestrator on fakes, mass reveal preview and Cain-not-rescued note in the vault view and page. NOT wired to the town click path and NOT run live (design section 9 drill). closecards3 Remaining (live): #5 need the live game, a browser or a worker-host run; not verified here. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: Town adapters for Mover, Lister and CainTalk wired into the town visit (live-dependent, left for the drill). Backlog cleanup 2026-12-20 (bclean-verify1): stays Verify, the only open item is the live check named in live_check. Box 5 (town adapters wired) is met by TASK-658, which built the adapters."
evidence: "merged on origin/main; offline tests named in the result; no live run (board-drift-1229c)"
owns:
  - "internal/bulkid"
  - "data/bulkid"
  - "internal/env/tuning_identify.go"
  - "internal/watch/vaultmass_test.go"
  - "internal/env/tuning.go"
  - "docs/knobs.md"
  - "internal/vaultkeep/reveal.go"
  - "internal/vaultkeep/keep.go"
  - "internal/vaultkeep/note_test.go"
  - "internal/watch/vaultapi.go"
  - "internal/watch/web/vault.js"
  - "internal/watch/web/vault.json"
  - "cmd/d2bot/vaultkeep.go"
  - "cmd/d2bot/vaultpage.go"
exclusive: []
contracts: []
lane: "later"
live_check: "same Cain drill as TASK-658 (design sections 9 and 11): success = bulk identify Cain trip runs, journal written, Cain-not-rescued note shown"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Slices of docs/design/bulk-identify-2026-11-18.md. Offline only; the live Cain drill is section 9 of the design.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 identify.* knobs, filter table and pure planner (B1)
- [x] #2 chunked stash-pack moves with journal and read-back (B2)
- [x] #3 Cain trip orchestrator with fakes (B3)
- [x] #4 mass reveal preview, Cain-not-rescued note, vault page button (B4, B5)
- [x] #5 Town adapters for Mover, Lister and CainTalk wired into the town visit (live-dependent, left for the drill)
<!-- AC:END -->
