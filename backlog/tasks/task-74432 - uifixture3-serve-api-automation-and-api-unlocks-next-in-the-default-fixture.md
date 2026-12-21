---
id: TASK-74432
title: 'uifixture3: serve /api/automation and /api/unlocks/next in the default fixture'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-14T01:43:00Z'
updated_date: '2026-12-15T22:32:00Z'
labels:
  - watch
  - chore
  - lane-ui
milestone: m-19
dependencies: []
priority: medium
ordinal: 68754000
card: "uifixture3"
branch: agent/uifixture3
lane: next
verified: offline
evidence: "go test -p 1 ./tools/uishots and ui/tools/test_replay.py (default fixture routes) ; earlier: go test -p 1 ./tools/uishots and ui/tools/test_replay.py (default fixture routes) ; earlier: merged via queue #3237 (commit 6a247b8, 2026-12-14); not verified live"
owns:
  - "tools/uishots/fixtures_actions.go"
  - "tools/uishots/fixtures_actions_test.go"
  - "ui/tools/replay.py"
  - "ui/tools/test_replay.py"
  - "docs/ui-test-howto.md"
exclusive: []
contracts: []
result: "Default fixtures (Go and replay.py) serve GET /api/automation and /api/unlocks/next; Go fixture shows 1 locked row (shipped catalog has one), replay 2. Not verified live. | Cleanup 2026-12-20 (bclean-verify7): offline fixture or contract test is the deliverable (no game involved): go test -p 1 ./tools/uishots and ui/tools/test_replay.py (default fixture routes) | Cleanup 2026-12-20 (bclean-verify7): offline fixture or contract test is the deliverable (no game involved): go test -p 1 ./tools/uishots and ui/tools/test_replay.py (default fixture routes)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Both fixture servers answer GET /api/automation and /api/unlocks/next with no scenario
- [x] #2 Referer requests unchanged; scenario ok switch flips the GET
- [x] #3 Go and python tests pass
<!-- AC:END -->
