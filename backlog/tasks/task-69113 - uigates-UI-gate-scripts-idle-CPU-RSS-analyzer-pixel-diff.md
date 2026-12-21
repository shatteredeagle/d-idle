---
id: TASK-69113
title: 'uigates: UI gate scripts (idle CPU, RSS, analyzer, pixel diff)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-12T00:21:00Z'
labels:
  - ops
  - feature
  - lane-ui
dependencies:
  - TASK-69108
priority: medium
ordinal: 68708000
card: "uigates"
no_milestone: "owner decided Flutter 2026-12-10; native app UI week one, parallel to release work"
branch: agent/uigates
lane: next
verified: offline
result: "Gate scripts (ui/tools/gates.sh, gates_lib.py, gates_cli.py, gates.conf, test_gates.py, tools/ci/ui-gates.sh) committed after re-queue; python unit tests pass offline; Mac measurement not repeated by the recovery run, so not verified live. Tolerance left unset (owner decision pending). Closed Done 2026-12-20 (verify6): verified offline; Mac numbers on the lab Mac with fake data from TASK-71914 and TASK-71918 (gates.sh PASS: CPU 0.2-0.3 pct, RSS 142.9 MB against gates 10 pct and 250 MB), needs no further live check."
evidence: "2026-12-16 audit: python3 -I ui/tools/test_gates.py ran 17 tests, 16 pass: thresholds 10 pct CPU and 250 MB RSS (Measure), pixel diff with unset tolerance as INFO (Pixel), tools/ci/ui-gates.sh exits 1 on a seeded failure of each of four steps (UiGatesScript). The one failure is test_sections_match_the_app (g.SECTIONS lacks 'builds'), needs a fix in ui/tools/gates_lib.py. Implementation is measure.py (60 s settle, 30 s window), not measure.sh. AC4 open: no Mac run recorded, tolerance unset.. Closed 2026-12-20 (backlog cleanup verify6): UI gate scripts: python3 -I ui/tools/test_gates.py now passes 17 of 17 on main (the earlier SECTIONS failure is fixed); the lab Mac numbers (CPU 0.2-0.3 pct, RSS 142.9 MB, gates 10 pct and 250 MB) are in the result of TASK-71914 and TASK-71918 (gates.sh PASS)"
owns:
  - "ui/tools/"
  - "tools/ci/ui-gates.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Week-one card 6 of 10. Mac work only through tools/labmac.sh on the lab Mac mini (load about 1.0 on 2026-12-11); GUI isolation: never on the owner's desktop, the worker host or the owner's Neo; capture only your own window. Plan: docs/research/flutter-app-week-one-plan-2026-12-11.md. Do not set the tolerance number yourself (owner decision pending).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ui/tools/measure.sh APP prints idle (focused), unfocused and active-use CPU and RSS as one JSON line, ps based, 60 s settle then 30 s sample; exits 1 when idle or unfocused CPU is above 10 percent or RSS above 250 MB; active use never fails
- [x] #2 tools/ci/ui-gates.sh runs pub get --enforce-lockfile, dart format --set-exit-if-changed, flutter analyze, flutter test; exit codes tested with a seeded failure
- [x] #3 pixel diff script compares a real-window capture (RepaintBoundary.toImage) to docs/research/data/bake-flutter/*.png and prints percent of pixels differing at all, over 2 levels and over 10; the tolerance value is read from one config line and is unset until the owner sets it
- [x] #4 documented in docs/ui-build.md; ran once on the lab Mac and the numbers are in the result
<!-- AC:END -->
