---
id: TASK-19200
title: 'fightdesk: the real desk fills the Fighting merc and gear lines'
status: Done
assignee:
  - live-agent
created_date: '2026-12-08T12:00:00Z'
updated_date: '2026-12-08T14:10:00Z'
labels:
  - watch
  - feature
  - unverified-live
  - lane-bot
dependencies: []
priority: medium
ordinal: 15002200
card: "fightdesk"
no_milestone: "follows fightmerc (TASK-18300)"
branch: agent/fightdesk
lane: parked
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; platform: reopen when the packaged-app and UI release checklist (docs/live-checks.md) schedules the live run on the lab Mac or Windows PC"
live_check: "A running hero (Earned Paladin run or the packaged app): GET /api/loadout summary lines Mercenary and Gear show the hired merc type/level/alive and worn weapon, armor and lowest base tier; success: values match the in-game merc sheet and equipment, an unread part says 'not read yet'. Fixture tests only so far."
wireframe: n/a
verified: offline
result: "merged, not verified live: UI: the desk merc and gear lines are covered by offline tests, the live check sits in docs/live-checks.md. Earlier result: The real desk now fills LoadoutView.Merc and .Gear from the snapshot the bot already holds: merc type (hireling table), level and alive from the d2d MercSheet (name and a merc in view from the unit list), worn weapon and armor by base name, and the lowest base tier (normal, exceptional, elite). No new memory reads. Not read: merc name on the memory backend, the scenario gear_tier (a setup tag, never read from the game), a merc out of view. Offline only, not verified live."
evidence: "go test ./cmd/d2bot (TestLoadoutMercAndGear, TestLoadoutViewCarriesMercAndGear), tools/uishots/pagechecks.sh"
partial: true
partial_reason: "closed as merged, not verified live (board-drift-1229c): the unticked box needs a live or earned run, tracked in docs/live-checks.md"
owns:
  - "cmd/d2bot/loadoutgear.go"
  - "cmd/d2bot/loadoutgear_test.go"
  - "cmd/d2bot/loadoutwire.go"
  - "cmd/d2bot/loadoutwire_test.go"
  - "cmd/d2bot/live.go"
  - "cmd/d2bot/d2dbackend.go"
  - "tools/uishots/fightcheck.py"
  - "internal/watch/loadoutapi.go"
  - "internal/watch/loadoutsummary.go"
  - "internal/watch/loadoutsummary_test.go"
  - "tools/uishots/fixtures_loadout.go"
  - "backlog/tasks/task-18300 - fightmerc-the-Fighting-summary-shows-the-hired-mercenary-and-the-gear-line.md"
  - "backlog/tasks/task-19200 - fightdesk-wire-the-real-desk-to-the-Fighting-merc-and-gear-lines.md"
exclusive: []
contracts: []
board_note: "agent/fightdesk card merged to origin/main (e2048c88be, files in owns changed) despite status Deferred; closed by board-drift 2026-12-29 from git, not a live check"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: on a real desk the Fighting page said not read yet for merc and gear. Done when: cmd/d2bot fills both from existing snapshot data, tests cover it, gates pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Real desk fills merc and gear from the snapshot, no new reads
- [x] #2 Unit tests and fightcheck accept the real values
- [ ] #3 live check: a real hero shows its merc and worn gear
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
