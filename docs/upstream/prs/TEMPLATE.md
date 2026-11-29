# PR text template for our upstream PRs (user direction 2026-11-29)

> status: current (card upstreamprs). Every PR text in this folder starts with the top section below, then keeps its evidence sections. One PR per new feature (F14, F1, the ladder-content flag); the fidelity fixes of one subsystem go as one batch PR (I1..I5: [BUNDLE-itemgen.md](BUNDLE-itemgen.md)). Nothing is posted without the user's go.

```markdown
## What this adds

<2 to 4 plain sentences a maintainer reads in 20 seconds: what d2d does after this PR that it did not before.>
<Fidelity PRs only, one line:> **Fidelity:** this makes d2d match game.exe; differential: <before> -> <after> equal (link or section below).

## Why it was built / the need it solves

<The problem a player or developer hits, and why we needed it (one short paragraph).>

## Other pertinent info

- **Size:** <commits, lines of code / tests>
- **How to review:** <which file first; one claim per commit if a batch>
- **Risk:** <what can change for players; what does not>
- **Turning it off:** <flag / default off / "a bug fix, nothing to turn off">
- **Not included:** <what is deliberately left out>
- **Verified:** <tests, differential, pr_guard>. **Not run:** <what was not, honestly>
```

Then the evidence sections: `What changes`, `Evidence from game.exe 1.14d` (fidelity only), `Claims` (a batch), `How it was checked` / `How to re-check` with commands, `Risk`, `Limits`, the checklist, and `Agent: Claude Code` at the end. Examples: [F14.md](F14.md), [F1.md](F1.md), [BUNDLE-itemgen.md](BUNDLE-itemgen.md).
