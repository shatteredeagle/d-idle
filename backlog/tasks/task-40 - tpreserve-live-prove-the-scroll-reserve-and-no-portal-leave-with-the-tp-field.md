---
id: TASK-40
title: 'tpreserve-live: prove the scroll reserve and no-portal leave with the tp field'
status: Done
assignee:
  - live-agent
created_date: '2026-11-06T16:02:00Z'
labels:
  - bot
  - drill
  - gate
  - lane-lab
milestone: m-0
dependencies: []
priority: medium
ordinal: 40000
card: "tpreserve-live"
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "docs/probes/tpreserve.md"
exclusive: []
contracts: []
lane: next
result: "obsolete: the F2b hypothesis (no portal scroll at low clvl) was fixed and drilled by g2gfixscroll TASK-68 (live drill E1.tp-first-a/b PASS, writes after start 0) and the reserve is knob town.tpReserve (default 2, docs/knobs.md); the G2 soak this card waited for is a retired gate name (ADR 0013). No run by this card."
evidence: "TASK-68 result line; docs/knobs.md row town.tpReserve; docs/research/g2e-diagnosis.md"
verified: U
updated_date: '2026-12-20 23:50'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

g2efix F2b (scroll reserve town.tpReserve, minute-line field tp) was a hypothesis: docs/research/g2e-diagnosis.md says the cause was U because the log had no scroll count. The tp field is on main (agent tpfield).

Done when: Read the tp field in the next gate or soak minute lines; table of tp over time and the trips triggered by...; Verdict: the no-portal at low clvl does or does not recur; F2b confirmed or refuted with the log lines;... (acceptance criteria below).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Read the tp field in the next gate or soak minute lines; table of tp over time and the trips triggered by the reserve (tsc) (obsolete: the F2b hypothesis (no portal scroll at low clvl) was fixed and drilled by g2gfixscroll TASK-68 (live drill E1.tp-first-a/b PASS, writes after start 0) and the reserve is knob town.tpReserve (default 2, docs/knobs.md); the G2 ...)
- [x] #2 Verdict: the no-portal at low clvl does or does not recur; F2b confirmed or refuted with the log lines; tagged V or U (obsolete: the F2b hypothesis (no portal scroll at low clvl) was fixed and drilled by g2gfixscroll TASK-68 (live drill E1.tp-first-a/b PASS, writes after start 0) and the reserve is knob town.tpReserve (default 2, docs/knobs.md); the G2 ...)
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
bclean-proposed1 2026-12-20: closed: obsolete: the F2b hypothesis (no portal scroll at low clvl) was fixed and drilled by g2gfixscroll TASK-68 (live drill E1.tp-first-a/b PASS, writes after start 0) and the reserve is knob town.tpReserve (default 2, docs/knobs.md); the G2 soak this card waited for is a retired gate name (ADR 0013). No run by this card.
<!-- SECTION:NOTES:END -->
