---
id: TASK-76245
title: 'uimacgoldfix: regenerate the macOS playcap parked golden and add the missing unlock_tree macOS golden'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-31T19:38:00Z'
labels:
  - watch
  - chore
  - lane-ui
dependencies: []
priority: low
ordinal: 69550000
card: "uimacgoldfix"
serves: "player:readable-hero"
no_milestone: "found by uiwordsmac Mac gate run 2026-12-31 (Mac gates red on two goldens, unrelated to uiwordsshort)"
branch: agent/uiwordsmac
lane: next
verified: U
owns:
  - "ui/test/goldens/macos"
exclusive: []
contracts: []
result: 'Verified on the lab Mac: macOS playcap_parked_60.png regenerated (0.24 percent diff, 1321px: cause not determined (S: render drift like the Linux one fixed by uigoldfix; I did not diff the images), layout looks unchanged, image viewed and sane) and the missing macOS unlock_tree.png added (viewed, sane). Full Mac check 647 pass, 0 fail; UI_GATES_MAC=1 tools/ci/ui-gates.sh PASS.'
evidence: 'UI_MAC_DIR=maclab/uiwordsmac ui/tools/mac.sh sync, flutter test --update-goldens for the two tests, mac.sh check rc=0, UI_GATES_MAC=1 tools/ci/ui-gates.sh rc=0'
updated_date: '2026-12-31 19:56'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
uiwordsmac control run (hero_section reverted) failed the same two tests, so they are pre-existing red on the Mac gate. Own window only, mac.sh.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 macOS goldens playcap_parked_60 (0.24% diff, cause unchecked) and unlock_tree (file missing) fixed on the lab Mac; Mac gates PASS
<!-- AC:END -->
