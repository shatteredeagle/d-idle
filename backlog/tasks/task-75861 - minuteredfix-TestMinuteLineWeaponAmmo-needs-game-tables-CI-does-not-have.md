---
id: TASK-75861
title: 'minuteredfix: TestMinuteLineWeaponAmmo needs game tables CI does not have'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-26T01:57:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: high
ordinal: 69397000
card: "minuteredfix"
no_milestone: "main red 8d42b6b46 (CI job test)"
branch: agent/minuteredfix
lane: next
fixes: main-red
verified: U
owns:
  - "internal/bot/minute_signals_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Main red since tslogminute 75814 (#4346): internal/bot TestMinuteLineWeaponAmmo panics 'gear: tables not extracted' (CI has no game tables). Fix: skip via gear.Available() in the two tests that classify real item codes (WeaponAmmo, KeepsSoakKeys), and make the refusals test use an item-data-absent fighter so it still runs in CI. Test file only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The tests of minute_signals_test.go that classify real item codes skip when gear.Available() errs; the refusals test needs no tables
- [ ] #2 CI-equivalent run passes: E=$(mktemp -d); D2_MPQ_DIR=$E D2_TABLES_DIR=$E env -u D2_DATA_DIR go test -short -p 1 -count=1 ./internal/bot
<!-- AC:END -->
