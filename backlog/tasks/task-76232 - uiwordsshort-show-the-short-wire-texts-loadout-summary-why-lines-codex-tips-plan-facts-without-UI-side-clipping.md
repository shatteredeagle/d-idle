---
id: TASK-76232
title: 'uiwordsshort: show the short wire texts (loadout summary, why lines, codex tips, plan facts) without UI-side clipping'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-31T16:23:00Z'
labels:
  - watch
  - feature
  - lane-ui
dependencies:
  - TASK-74640
priority: low
ordinal: 69548000
card: "uiwordsshort"
serves: "player:readable-hero"
no_milestone: "consumer of TASK-74640/74647 short wire words, asked by coordinator 2026-12-31"
branch: agent/uiwordsshort
lane: next
verified: U
owns:
  - "ui/lib/panels/hero_section.dart"
  - "ui/lib/panels/whyline.dart"
  - "ui/test/"
exclusive: []
contracts: []
partial: true
partial_reason: "fixtures not re-recorded (no new recorded bot reply; recorded loadout_real keeps the old wording), Mac goldens pending"
result: 'merged-not-verified-live: Hero shows up to 4 loadout.summary lines in full (More only above 4); why lines, codex tips and plan facts already render unclipped (Line wraps). New test ui/test/uiwordsshort_test.dart; hero/loadout/panels tests and the Linux hero golden pass. Fixtures not refreshed, Mac goldens pending.'
evidence: "flutter test test/uiwordsshort_test.dart test/loadout_edit_test.dart test/hero_panel_golden_test.dart test/hero_lines_test.dart test/hero_data_test.dart test/panels_test.dart"
updated_date: '2026-12-31 18:23'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TASK-74640 AC2 names the UI consumer. The api and bot lanes shortened loadout.summary, hero.why.*, youWillSee, codex tips, problem and ceiling (docs/probes/api-words-short-2026-12-16.md). The UI still clips summary to 2 lines + More (hero_section.dart ~705). Done when the Hero shows the short forms in full where they now fit. Hot file hero_section.dart is not on the hot list; app.dart not touched. Mac goldens need the lab Mac.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Hero How-the-hero-fights card shows every loadout.summary[] line (now one short sentence each) without the first-two-plus-More split when the total is 4 lines or fewer; why/now/change/next and codex tips render the new short text unclipped; recorded real-bot fixtures refreshed from the api card's goldens; tests and Linux goldens updated; wirecheck green
<!-- AC:END -->
