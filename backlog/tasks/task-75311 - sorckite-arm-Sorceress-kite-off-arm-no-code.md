---
id: TASK-75311
title: 'sorckite-arm: Sorceress kite-off arm (no code)'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-21T18:11:00Z'
labels:
  - ops
  - probe
  - lane-lab
dependencies:
  - TASK-75310
priority: low
ordinal: 69183000
card: "sorckite-arm"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/board-1221i
lane: waiting-owner
verified: U
result: "not started: card only"
partial: true
partial_reason: 'card filed, work not started'
live_check: "lane-lab: one arm, kite off vs control."
lane_note: "QUESTION for the owner: Which Sorceress reference build is the target, Arm D (Fire Ball, shipped) or Arm N (Nova, SoloLeveling)? The owner's A6 question (decision 2026-12-21 sxdec) was deferred until the J arms read; this arm only means something against the chosen reference."
controls: TODO
owns:
  - "tools/provingground/scenarios/slsorckite.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/sololeveling-synthesis-2026-12-21.md rank 17; row ids below are from the seven audit docs `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md`. Tags: V read in the audit, S secondary, U unverified; nothing here ran.

SoloLeveling vs ours: SoloLeveling Sorceress and Druid do not kite; ours kites (SORC 6, DRU 3; Amazon is the reverse, AMA 4). The Static opener and kite arms spend mana the Sorceress is short of (SORC 3 note, B13). The scenario row makes `combat.kiteEnabled` 0 for one arm; no code. A later Static-opener change (hero, `staticboss.json`) is a follow-up card after this reads; not filed now.

Metric: casts per fight, deaths per hour, game minutes to clvl 16, same pin and seeds.

Lever freeze (R3 5.5, owner 2026-12-20): no new knob; data rows and code changes only; one behaviour change per arm group; no default flip without a reading on the new panel.

Review line: 2027-01-04 (14 days after filing): read the metric; if it did not move, revert the row or fold it into a constant.

Waiting on the A6 reference-build decision (synthesis section 3, deferred list); do not start before the owner answers.

Done when: the change merged with its test, metric read on the next arm group; the card is filed only, work not started.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The change is made as described in the description (data row or code, no new knob) and its test passes
- [ ] #2 Live check (lane-lab): one arm, kite off vs control.
<!-- AC:END -->
