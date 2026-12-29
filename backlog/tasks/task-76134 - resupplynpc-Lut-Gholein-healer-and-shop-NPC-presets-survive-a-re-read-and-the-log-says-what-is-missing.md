---
id: TASK-76134
title: 'resupplynpc: Lut Gholein healer and shop NPC presets survive a re-read, and the log says what is missing'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-29T05:20:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: medium
ordinal: 69507000
card: "resupplynpc"
serves: "bot-pilot"
no_milestone: "owner decisions 2026-12-28"
branch: agent/resupplynpc
lane: next
verify: live
verified: U
result: "merged, not verified live. Root cause U: the arm logs show one levelmonsters read at arrival, and awaitPreset was not yet in the 2493e3510a pin. Fixed the provable path (a failed or other-level re-read dropped the NPC presets), added a bounded re-read of a town without healer or shop presets and a log line naming the missing classes"
evidence: "go test -count=1 -p 1 ./internal/d2dworld ./internal/town; GOOS=windows go vet ./internal/d2dworld; tools/preflight-local.sh: preflight-local: clean"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "A Proving Ground Act 2 arm that arrives in Lut Gholein at low life walks to Fara or Atma and the heal chore completes, or the log names the missing NPC classes"
started: 2026-12-29
owns:
  - "internal/d2dworld/world.go"
  - "internal/d2dworld/npcpreset_test.go"
exclusive: []
contracts: []
updated_date: '2026-12-29 14:41'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A town level whose levelmonsters re-read fails or names another level keeps the NPC presets of the earlier read (Act 2 and Act 3 tests)
- [x] #2 A town level whose read lacks the healer or shop classes is read again, bounded, and logs the preset count and the missing classes on change
- [ ] #3 Live check: A Proving Ground Act 2 arm that arrives in Lut Gholein at low life walks to Fara or Atma and the heal chore completes, or the log names the missing NPC classes (live check)
<!-- AC:END -->
