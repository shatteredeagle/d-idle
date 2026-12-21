---
id: TASK-69125
title: 'extractmac: APFS name-folding and codesign probe of the update extractor links'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-12T01:10:00Z'
labels:
  - bot
  - probe
  - lane-ship
dependencies: []
priority: medium
ordinal: 68706000
card: "extractmac"
no_milestone: "follow-up probe of uiextract and extractsec"
branch: agent/extractmac
lane: next
verified: live
controls: TODO
result: "Verified on the lab Mac: no APFS NFC/NFD or case case admitted that should be refused; codesign verify passes on an extracted symlinked bundle (AC4 of TASK-69110 met). extractsec adv test rows fail on macOS for test-side reasons, see docs/probes/extract-apfs-codesign-2026-12-11.md. Closed Done 2026-12-20 (verify6): verified live."
evidence: "merge commit 8f4da9db58. Closed 2026-12-20 (backlog cleanup verify6): verified on the lab Mac: no APFS name-folding admission, codesign --strict --deep passes on an extracted symlinked bundle (docs/probes/extract-apfs-codesign-2026-12-11.md)"
owns:
  - "internal/didleupdate/darwin_apfs_links_test.go"
  - "docs/probes/extract-apfs-codesign-2026-12-11.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 APFS NFC/NFD and case cases refused on the lab Mac, none writes through a link
- [x] #2 codesign --verify --deep --strict passes on an extracted Flutter-shaped bundle after the ad-hoc recipe
<!-- AC:END -->
