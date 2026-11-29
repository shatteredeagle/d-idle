---
id: TASK-1163
title: >-
  herorebuild: herokit.py rebuild prints the ordered rebuild steps and checks
  every input of a hero spec
status: Done
assignee:
  - credit-runner
created_date: '2026-11-28T21:09:00Z'
updated_date: '2026-11-28T21:29:00Z'
labels:
  - ops
  - chore
milestone: m-11
dependencies: []
priority: medium
ordinal: 549000
card: "herorebuild"
lane: now
ship: on
evidence: "tooling only: python3 -I -m unittest discover -s tools/hero-kit"
owns:
  - "tools/hero-kit/"
  - "docs/process/test-heroes.md"
exclusive: []
contracts: []
result: "herokit.py rebuild KIT: read-only dry run that checks every spec input (plan table, registry, provenance log, ops new.sh, scenario, recipe) and prints the ordered steps with the legit audit and provenance row; verified offline by 4 new unit tests on Paladin (k1) and Sorceress (k2) kits, not live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Make a test hero reproducible from its data/heroes spec. Done when rebuild <hero> prints the ordered dry-run steps and names any missing input.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 herokit.py rebuild <hero> prints the ordered steps (new.sh seed, provenance row, legit check) in dry-run by default
- [x] #2 every input named by the spec is checked; a missing one is named and the exit code is 1
- [x] #3 unit tests on two heroes of different classes, python tests, backlog and contracts checks, leakcheck pass
<!-- AC:END -->
