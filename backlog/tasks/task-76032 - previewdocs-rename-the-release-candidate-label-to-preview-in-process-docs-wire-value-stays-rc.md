---
id: TASK-76032
title: 'previewdocs: rename the ''release candidate'' label to ''preview'' in process docs (wire value stays rc)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T23:49:00Z'
labels:
  - docs
  - chore
  - lane-ship
dependencies: []
priority: low
ordinal: 69459000
card: "previewdocs"
serves: "infra"
no_milestone: "option B approved by the owner 2026-12-27 (docs/process/channel-simplification-2026-12-27.md, sections 3-4)"
branch: agent/previewdocs
lane: next
verified: U
result: "Docs only: prose label for rc builds now says preview in the two process docs; wire value rc kept; one line added. Nothing verified live."
evidence: "git diff of docs/self-update-didle.md and docs/process/didle-promote-rc-to-stable.md"
owns:
  - "docs/process/didle-promote-rc-to-stable.md"
  - "docs/self-update-didle.md"
exclusive: []
contracts: []
updated_date: '2026-12-27 23:57'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Docs only, not on the tag path. Re-filed from chancards (TASK-75991) on its own branch. The cut-checklist publish-check step and the 0.1.11 notes were done by card pub0111 (TASK-76030); do not edit those files.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Label text 'release candidate' becomes 'preview' in these docs (rc stays where it is the wire value or a tag suffix; one line in docs/self-update-didle.md says so); historical notes of earlier releases are NOT edited; docs only, preflight clean
<!-- AC:END -->
