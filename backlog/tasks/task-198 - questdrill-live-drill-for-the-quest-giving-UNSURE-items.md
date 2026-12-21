---
id: TASK-198
title: 'questdrill: live drill for the quest-giving UNSURE items'
status: Verify
assignee:
  - live-agent
created_date: '2026-11-08T17:06:00Z'
labels:
  - bot
  - drill
  - lane-lab
milestone: m-4
dependencies: []
priority: medium
ordinal: 159000
card: "questdrill"
owns:
  - "docs/quest-hints.md"
exclusive: []
contracts: []
lane: "later"
result: "Remaining (live): AC 1 live drill checklist in docs/quest-hints.md. closecards3: status set to Done, merged on main; only the live or lab boxes above remain open (listed in Remaining). Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: Run the checklist in docs/quest-hints.md section Live drill and record each answer. Backlog cleanup 2026-12-20 (bclean-verify1): stays Verify, the only open item is the live check named in live_check."
live_check: "run the checklist in docs/quest-hints.md section Live drill on a lab slot and record each answer in that doc; success = every UNSURE quest-giving row has a recorded answer"
controls: "pending: the ten lines of docs/process/variable-control.md are filled by the lab lead when the run is scheduled (zero-write fresh hero, shipping engine pin, registered seed, night window)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the quest hint table has UNSURE values. Done when: every checklist item has a recorded answer.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Run the checklist in docs/quest-hints.md section Live drill and record each answer
<!-- AC:END -->
