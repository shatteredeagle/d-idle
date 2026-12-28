---
id: TASK-124
title: "updkey: generate the signing key and set up the CI environment, secret and tag protection"
status: Deferred
assignee:
  - user
created_date: '2026-11-07T23:28:00Z'
updated_date: '2026-11-10T16:54:00Z'
labels:
  - ops
  - chore
  - tester
  - lane-ship
milestone: m-1
dependencies: []
priority: high
ordinal: 117000
card: "updkey"
owns:
  - "docs/self-update-keys.md"
exclusive: []
contracts: []
result: "Status sync 2026-11-08 (stays open): AC1 open: user steps (key, GitHub settings) not done; merge was the decision record, not this card. closecards3 Remaining (not live): #1, #2 open, user steps (key, GitHub settings)."
partial: true
partial_reason: "closed Done with acceptance box(es) #1,#2 not ticked; the card's own evidence does not prove them, so they stay open (hygiene1224, 2026-12-24)"
lane: "parked"
lane_note: "defer to 1.0 (owner 2026-12-28, drift triage Q6): the signing key and GitHub environment steps are owner steps before the first public release"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Decided 2026-11-07 (docs/research/self-update-design.md, Decisions): the Ed25519 private key is stored as a CI secret, scoped to a GitHub Actions environment with the user as required reviewer; not kept offline. Blocks updrelease signing and Tier 2. Docs go in docs/self-update-keys.md (rotation needs an image rebuild; revocation by signed REVOKED file and minimum version).

User steps (GitHub settings, repo shatteredeagle/d-idle):
1. Generate the key pair on your own machine with `go run ./cmd/d2sign keygen` (after TASK-121 lands the tool). Keep an encrypted backup copy of the private key; never commit it.
2. Settings > Environments > New environment, name `app-release`. Tick Required reviewers and add yourself. Optionally restrict Deployment branches and tags to the protected release tags.
3. In that environment, Environment secrets > Add secret `D2SIGN_PRIVATE_KEY`, paste the private key. Do NOT add it under repository secrets.
4. Settings > Rules > Rulesets > New tag ruleset: target tags `tester-v*` and `release-*`; enable Restrict creations, Restrict updates, Restrict deletions (bypass list empty or just you).
5. Account Settings > Password and authentication: confirm 2FA is on.
6. Hand the public key to the image build (committed file for the Dockerfile to bake).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 key pair generated offline by cmd/d2sign on the user machine; private key pasted into the `app-release` environment secret (not repo-wide), backup place named, public key handed to the image build (no secret in the repo)
- [ ] #2 GitHub settings done: environment `app-release` with the user as required reviewer, tag ruleset on `tester-v*` and `release-*`, 2FA confirmed; docs/self-update-keys.md states rotation (image rebuild needed) and revocation (signed REVOKED file, minimum version)
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Closed in the 2026-11-10 true-up (docs/research/project-review-2026-11-10.md section 3.1): merged, offline acceptance proven; open live checks moved to docs/live-checks.md (TASK-253).
<!-- SECTION:NOTES:END -->
