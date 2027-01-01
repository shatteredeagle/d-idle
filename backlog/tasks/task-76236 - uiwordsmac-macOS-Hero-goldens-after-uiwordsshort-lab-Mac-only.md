---
id: TASK-76236
title: 'uiwordsmac: macOS Hero goldens after uiwordsshort, lab Mac only'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-31T16:52:00Z'
labels:
  - watch
  - chore
  - lane-ui
dependencies: []
priority: low
ordinal: 69549000
card: "uiwordsmac"
serves: "player:readable-hero"
no_milestone: "follow-up of TASK-76232 uiwordsshort (agent/uiwordsshort b6ec39ef21), asked by coordinator 2026-12-31"
branch: agent/uiwordsmac
lane: next
verified: U
owns:
  - "ui/test/goldens/macos"
exclusive: []
contracts: []
partial: true
partial_reason: "Hero goldens verified unchanged; Mac gates FAIL on two unrelated pre-existing goldens (playcap parked, unlock_tree missing macos png)"
result: 'Verified on the lab Mac (private dir, own window not needed: widget tests only): the Hero goldens (hero_panel.png, loadout_edit.png) and hero_lines, hero_panel_golden and panels tests PASS unchanged after uiwordsshort, so no macOS golden is regenerated. Mac full test run and UI_GATES_MAC=1 gates FAIL, not because of this change: playcap_golden_test parked (0.24 percent pixel diff) and unlock_tree_golden_test (no goldens/macos/unlock_tree.png) fail identically with hero_section.dart reverted to before b6ec39ef21. Follow-up: separate card for those two goldens.'
evidence: 'UI_MAC_DIR=maclab/uiwordsmac ui/tools/mac.sh sync then check (645 pass, 2 fail), same two fail with hero_section.dart at b6ec39ef21^; UI_GATES_MAC=1 tools/ci/ui-gates.sh rc=1, same two failures'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Follow-up of TASK-76232 (merge it first). Needs a live bot from lane-lab (re-record) or the lab Mac (goldens).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 macOS Hero goldens checked and regenerated on the lab Mac through ui/tools/mac.sh, own window only; Mac gates PASS
<!-- AC:END -->
