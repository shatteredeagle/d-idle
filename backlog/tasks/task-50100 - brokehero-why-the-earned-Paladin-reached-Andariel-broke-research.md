---
id: TASK-50100
title: 'brokehero: why the earned Paladin reached Andariel broke (research, nothing applied)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T21:00:00Z'
updated_date: '2026-12-10T21:00:00Z'
labels:
  - docs
  - probe
  - lane-bot
milestone: m-24
dependencies: []
priority: high
card: "brokehero"
branch: agent/brokehero
owns:
  - "docs/research/earned-hero-broke-2026-12-10.md"
exclusive: []
contracts: []
result: "Root cause read from the M4 logs of seeds 2800 and 3800: the stand-in kept retrying the optional Smith (51 and 35 attempts, 1 kill each), and kit restocks, portal scrolls and merc revives (19.4k and 12.1k) burned the 23-25k the hero had at clvl 13. After that, sales only matched potion spend. Selling is automatic and the free Rogue was there, so no Sell or Hire tap is missing. Fix ranked first: stand-in quest policy (harness, no hash change). Not live; log read only."
verified: offline
evidence: "merged on origin/main, commit 60745479b (Merge agent/brokehero: Merge branch 'main' into brokehero); closed by the stale-claim sweep, nothing re-run"
controls: "free: read-only audit or log read, no measured run, nothing varied"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Read-only diagnosis of the broke earned hero in the M4 Andariel runs (jobs 20261210-180707-23c3de-6b99fa, 20261210-181655-2c2c2a-031efe).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Economy trace (income, spend by chore, purchases, sells, merc revives) from both logs in the research doc
- [x] #2 needs_gold_farm, merc and stand-in taps explained with code and log references
- [x] #3 Fix options ranked with release group and config hash effect
<!-- AC:END -->
