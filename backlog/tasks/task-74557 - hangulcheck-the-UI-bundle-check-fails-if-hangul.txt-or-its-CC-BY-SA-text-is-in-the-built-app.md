---
id: TASK-74557
title: >-
  hangulcheck: the UI bundle check fails if hangul.txt or its CC BY-SA text is
  in the built app
status: Done
assignee:
  - credit-runner
created_date: '2026-12-15T14:54:00Z'
updated_date: '2026-12-15T22:41:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: low
ordinal: 68828000
card: "hangulcheck"
no_milestone: "licence follow-up, owner 2026-12-14"
branch: agent/hangulcheck
lane: next
verified: offline
evidence: "tools/ui-ci-check_test.sh; didle-release dry run 12, GitHub run 49707544490 (success: ui-linux, ui-mac, ffmpeg-mac, mac, build; docs/releases/0.1.10.md) ; earlier: tools/ui-ci-check_test.sh; didle-release dry run 12, GitHub run 49707544490 (success: ui-linux, ui-mac, ffmpeg-mac, mac, build; docs/releases/0.1.10.md) ; earlier: merged via queue #3336 (commit 241093a, 2026-12-15); not verified live"
owns:
  - "tools/ui-ci-check.sh"
  - "tools/ui-ci-check_test.sh"
exclusive: []
contracts: []
result: "merged, not verified on a real build (fake bundle dirs only) | Cleanup 2026-12-20 (bclean-verify7): bundle check refuses hangul.txt/CC BY-SA text; tested with fake bundle dirs; the real bundles of dry run 12 passed the ui bundle check | Cleanup 2026-12-20 (bclean-verify7): bundle check refuses hangul.txt/CC BY-SA text; tested with fake bundle dirs; the real bundles of dry run 12 passed the ui bundle check"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner decision 2026-12-14 (delegated): characters' third_party/Wikipedia/hangul.txt (CC BY-SA 3.0) is NON-SHIPPED test data. ui/DEPENDENCIES.md records one manual find on a Mac build; this makes it a check. Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/ui-ci-check.sh (given a built app or bundle dir) fails when a file named *hangul* or a CC BY-SA text is present in flutter_assets, and passes on a bundle without them; covered by tools/ui-ci-check_test.sh with a fake bundle dir
- [x] #2 bash tools/ui-ci-check_test.sh passes; nothing that is not offline is run
<!-- AC:END -->
