---
id: TASK-120
title: 'ghcrpublish: publish the tester image to ghcr.io from the public bot repo'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-07T23:28:00Z'
updated_date: '2026-11-10T16:54:00Z'
labels:
  - container
  - feature
  - tester
  - lane-ship
milestone: m-1
dependencies: []
priority: low
ordinal: 113000
card: "ghcrpublish"
evidence: "commit fba0c7646d on origin/main records the decision; closed by board-drift-1229d"
verified: offline
partial: true
partial_reason: "closed as obsolete: open boxes will not be built"
board_note: "closed obsolete/superseded by board-drift-1229d (verified against git)"
owns:
  - ".github/workflows/tester-image.yml"
  - "docs/registry-publish.md"
  - "deploy/d2d-container/compose.friends.yml"
  - "docs/tester-registry.md"
  - "deploy/d2d-container/compose.tester.yml"
  - "deploy/d2d-container/context.sh"
  - "deploy/d2d-container/tester_image_test.go"
exclusive: []
contracts: []
result: "closed obsolete, not verified live: obsolete: DROPPED by the owner 2026-12-16 (no registry publish wanted); nothing to publish"
lane: parked
lane_note: "backlog cleanup 2026-12-20: kept Deferred: DROPPED by the owner 2026-12-16 (docs/decisions.md 2026-12-17 line: no registry publish wanted, parked, not pulled); dependencies TASK-25 and TASK-31 are Done and removed. Unfreeze: only an owner go for a registry publish."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Tier 1 of docs/research/self-update-design.md (user decision 2026-11-07). Friends update with docker compose pull and up -d. Publishing needs the user's go (first outside copy, package visibility).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 workflow file written (tag tester-v*, workflow_dispatch dry run, amd64 only, tags X.Y.Z latest d2d-<sha> sha-<sha>, labels incl. source and fork commit, no-Blizzard-data scan of the built image, GITHUB_TOKEN only); NOTHING pushed or run
- [ ] #2 compose.friends.yml with image tag variable, explicit pull_policy, optional Watchtower label documented with its risks; docs/registry-publish.md holds the publishing plan, the one-time package-public step and the release body template with the GPL source offer
- [ ] #3 dry run on the worker host proves the public-source build (fork tag checkout) gives a working image (TASK-25 smoke); result says verified live or not
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Closed in the 2026-11-10 true-up (docs/research/project-review-2026-11-10.md section 3.1): merged, offline acceptance proven; open live checks moved to docs/live-checks.md (TASK-253).
<!-- SECTION:NOTES:END -->

remaining: workflow file written (tag tester-v*, workflow_dispatch dry run, amd64 only, tags X.Y.Z latest d2d-<; compose.friends.yml with image tag variable, explicit pull_policy, optional Watchtower label documen; dry run on the worker host proves the public-source build (fork tag checkout) gives a working image . (To Do 2026-11-29 by tools/backlog/reap_stale.py: partially merged, no unmerged branch commit for 21 days (limit 3), not in the merge queue; set In Progress when work restarts.)
