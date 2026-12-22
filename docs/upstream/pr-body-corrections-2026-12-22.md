# Corrected bodies for two merged upstream PRs (DRAFT, not posted)

> status: DRAFT, nothing posted. Owner 2026-12-22 allowed correcting the two public PR bodies (rows SR-2 and SR-5 of [docs/probes/fable-gaps-2026-12-22.md](../probes/fable-gaps-2026-12-22.md), finding F4 of [docs/probes/sr-fable-review-2026-12-20.md](../probes/sr-fable-review-2026-12-20.md)). The coordinator posts. The ScenarioRunner issue stays a draft (owner: hold).

Tags: V = read in the named file this run, U = unverified.

## What is wrong (V, F4)
Both bodies say "Nothing else moved" was checked with the scenario runner. The monster-block body adds "per-section state hashes of the whole game". The hash does not cover the whole game (F3: it covers a listed set of sections and fields; known members are not covered), so "identical" means identical on the hashed sections only.

## PR 1: monster block (the block claim, merged 2026-12-18)
PR number: U (not recorded in this repo; the coordinator reads it from the upstream PR list). Source body: `docs/upstream/bodies/monster-block-body.md` line 44.

Replace the sentence that starts `"Nothing else moved" was checked with the scenario runner (world tier, per-section state hashes of the whole game after every checkpoint;` with:

> "Nothing else moved" was checked with the scenario runner (world tier, state hashes of a listed set of sections after every checkpoint; three builds of one base: the base, the base plus these commits, the base plus an unrelated change). "Identical" below means identical on those hashed sections. The hash does not cover the whole game: some state is not in it, and the list of what is not covered is available on request.

Keep the rest of the paragraph (21 same-binary pairs, controls, the bow run, the Fire Bolt run, and the "Not covered" list) unchanged.

## PR 2: death penalty corpse experience (merged 2026-12-18)
PR number: #1143 (V, `docs/research/pr-pvp-death-penalty-evidence-pack.md` lines 42, 71, 103; U whether the merged body is that one). Source body: `docs/upstream/bodies/death-corpse-exp-body.md` line 43.

Replace `(world tier, per-section state hashes after every checkpoint)` with `(world tier, state hashes of a listed set of sections after every checkpoint)`, and add at the end of the sentence that starts `It does not cover:`:

> , and any state outside the hashed sections (the hash does not cover the whole game; the list is available on request).

## Row SR-5 (cheap step)
Rerun P1a on today's upstream main and paste the not-covered list into the issue draft, not into these PR bodies. Not done here (needs the fork and the runner; U).
