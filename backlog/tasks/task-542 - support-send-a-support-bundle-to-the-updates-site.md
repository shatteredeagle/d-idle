---
id: TASK-542
title: 'support: send a support bundle to the updates site'
status: Verify
assignee:
  - credit-runner
created_date: '2026-11-16T04:02:00Z'
updated_date: '2026-11-16T14:26:00Z'
labels:
  - watch
  - feature
  - lane-ship
milestone: m-19
dependencies: []
priority: medium
ordinal: 286000
card: "support"
branch: agent/board-1220n
wireframe: n/a
evidence: "merge 4d49fe8714 on origin/main changed files under the card owns (git diff --name-only 4d49fe8714^1 4d49fe8714); drift.py code D before; board-drift-1229d"
verified: offline
board_note: "merged despite Deferred; status corrected by board-drift-1229d (git check of the merge)"
owns:
  - "internal/support"
  - "internal/watch/supportapi.go"
  - "internal/watch/supportapi_test.go"
  - "internal/watch/web/supportui.js"
  - "internal/watch/web/shell.css"
  - "internal/watch/web/shell.js"
  - "internal/watch/funwire.go"
  - "internal/watch/http_view.go"
  - "internal/watch/supportui_test.go"
  - "cmd/d2bot/supportwire_test.go"
  - "cmd/d2bot/ladder.go"
  - "cmd/d2bot/live.go"
  - "cmd/d2bot/d2dbackend.go"
  - "tools/uishots"
  - "tools/uishots.sh"
  - "tools/friendpack/compose.yml"
  - "tools/friendpack/install.sh"
  - "docs/friend-guide.md"
  - "docs/process/leakcheck-allow.txt"
  - "cmd/d2supportrecv"
  - "cmd/d2bot/supportwire.go"
  - "docs/support-bundle.md"
exclusive: []
contracts: []
result: "merged, not verified live: open box needs a live or lab run (Live check: real upload on the updates site (owner, after deploy)); closed by board-drift-1229d after a git check of the merge. Earlier result: DEPLOYED on the file server 2026-12-20 (container didle-support-recv, nginx routes, in-network upload verified); public path NOT live by owner decision (update server not needed now): reopen to start didle-updates-cloudflared and add the Cloudflare Transform Rule, then run the live checklist in docs/support-bundle.md."
lane: parked
lane_note: "owner 2026-12-20: update server not needed now; receiver deployed on the file server and tested in-network; public path (cloudflared + Transform Rule) off until the update server is wanted. Parked 2026-12-24 by owner."
live_check: "after the owner deploys cmd/d2supportrecv on the updates site: send one support bundle from a sandbox hero, success = bundle stored with redaction applied and the quota counter incremented"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

Why: friends cannot easily send the owner a clean log; a button builds a redacted, scanned, previewed bundle and uploads it to the updates site (receiver on the file server) or saves it. Done when: the code, tests and docs are merged; the server deploy and the live checklist in docs/support-bundle.md are the owner's.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Bundle builder, redaction, fail-closed scan, tests
- [x] #2 Receiver (cmd/d2supportrecv) with auth, quota, purge, traversal tests; README, nginx snippet, deploy steps
- [x] #3 Watch API + UI sheet + node tests + fit fixtures
- [x] #4 Docs: support-bundle.md, friend guide section, knobs
- [ ] #5 Live check: real upload on the updates site (owner, after deploy)
<!-- AC:END -->
