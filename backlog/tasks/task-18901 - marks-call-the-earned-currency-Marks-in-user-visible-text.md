---
id: TASK-18901
title: 'marks: call the earned currency Marks in user-visible text'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-08T13:05:00Z'
updated_date: '2026-12-10T13:36:00Z'
labels:
  - watch
  - chore
dependencies: []
priority: medium
ordinal: 15004100
card: "marks"
no_milestone: "user decision 2026-12-08, follows uipolicyplan"
branch: agent/marks
wireframe: "n/a"
lane: next
verified: U
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "docs/tally-strip.md"
  - "internal/currency/registry.json"
  - "internal/watch/currency.go"
  - "internal/watch/currency_test.go"
  - "internal/watch/funwire.go"
  - "internal/watch/funwire_test.go"
  - "internal/watch/policyplancard_test.go"
  - "internal/watch/policysheet.go"
  - "internal/watch/returnscreen.go"
  - "internal/watch/returnscreen_test.go"
  - "internal/watch/tallystrip.go"
  - "internal/watch/tallystrip_test.go"
  - "internal/watch/testdata/compat/panels-v1/tally.json"
  - "internal/watch/testdata/currency-paladin.json"
  - "internal/watch/testdata/currency-sorceress.json"
  - "internal/watch/testdata/returnscreen/paladin.json"
  - "internal/watch/testdata/returnscreen/sorceress.json"
  - "internal/watch/testdata/tally-paladin.json"
  - "internal/watch/testdata/tally-sorceress.json"
  - "internal/watch/testdata/zonemap/zonemap_dom.js"
  - "internal/watch/testdata/zonemap/zonemap_dom.txt"
  - "internal/watch/web/panels/tally/panel.js"
  - "internal/watch/web/panels/tally/panel.json"
  - "internal/watch/web/panels/zone-map/panel.js"
  - "tools/uishots/serve.go"
  - "docs/tally-strip.md"
result: "Marks replaces tally/points for the earned currency in the strip, Policy page, panel and return titles, charter price, currency text, golden fixtures and docs; keys and identifiers kept. Tests green offline; not verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 earned-currency labels, tooltips and docs say Marks; keys and identifiers unchanged
- [x] #2 go test internal/watch, internal/currency, tools/uishots pass
<!-- AC:END -->
