---
id: TASK-75982
title: >-
  onepkg: scope shipping the app as one package (bot+service+UI window): runner
  build, version stamp, Windows window, one installed app, UI build cache (doc
  only)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T18:37:00Z'
updated_date: '2026-12-27T19:17:00Z'
labels:
  - ops
  - research
  - lane-ops
dependencies: []
priority: medium
ordinal: 69442000
card: "onepkg"
no_milestone: "ops design doc, after 0.1.11"
branch: agent/onepkg
lane: next
verified: U
result: "scoping doc docs/process/one-package-scope-2026-12-27.md written; doc only, nothing applied, not verified live"
evidence: "offline reading of the workflows, ui/ and cmd/; tools/preflight-local.sh"
owns:
  - "docs/process/one-package-scope-2026-12-27.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner GO 2026-12-27 via coordinator: ship one complete package. 0.1.11 rc is NOT held. Doc only; scoping first.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Doc scopes items 1 (Mac window on a GitHub macos runner), 3 (version stamp fix, Linux and Mac), 4 (does a Flutter Windows build exist in didle-release.yml or ui/), 5 (launcher + window as one installed app: dmg, Linux/Windows layout, signing and updater impact) and the owner's cache rule (rebuild the UI only when its inputs change, keyed on a hash of ui-lane paths in tools/lanes/lanes.tsv plus build inputs; version stamped at package time or read from the launcher at runtime), V/U tagged
- [x] #2 Doc proposes the follow-up cards one per lane (ops workflows, ui Flutter/Windows/stamp) with owns, dependencies, size and order, and says which touch the 0.1.11 tag build path (none may be applied before the coordinator agrees)
- [x] #3 No workflow, code or manifest change; tools/preflight-local.sh clean
<!-- AC:END -->
