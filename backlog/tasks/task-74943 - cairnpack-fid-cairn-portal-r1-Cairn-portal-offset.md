---
id: TASK-74943
title: 'cairnpack: fid/cairn-portal-r1 (Cairn portal offset)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T16:23:00Z'
updated_date: '2026-12-17T17:19:00Z'
labels:
  - d2d
  - upstream-pr
  - lane-decomp
dependencies: []
priority: medium
ordinal: 68967000
card: "cairnpack"
no_milestone: "decomp standing mode, owner decision 2026-12-17"
branch: agent/packcards
lane: next
verified: U
result: "Pack written, PROOF: incomplete and NO-GO: the maintainer already merged the same fix (d8c4c89ad, 2026-11-18, all three lines incl. the Gibbet one); the claim PR is obsolete. Only an optional oracle-only PR remains, needing a rerun on current main; five U links and one new U (Gibbet 6,6) listed with cards. Docs only, nothing run, verified: U."
evidence: "docs/research/pr-cairn-portal-evidence-pack.md; read-only git queries on the fork checkout (V read); numbers copied from cairn-portal-2026-11-18.md (S), none re-run"
owns:
  - "docs/research/pr-cairn-portal-evidence-pack.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: standing mode, take one of the best two packs (docs/upstream/pack-inventory-2026-12-17.md) to 'passes the contract'. Done when: pack on branch; nothing posted.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 evidence pack written per docs/contracts/upstream-pr.md with PROOF: complete or PROOF: incomplete and the named missing proof
- [x] #2 every U link in the chain verified or listed as a narrowed limit; lab differential card drafted if one is needed
<!-- AC:END -->
