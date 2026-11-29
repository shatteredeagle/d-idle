# PR text template for our upstream PRs (user direction 2026-11-29)

> status: current (card upstreamprs). FEATURE PRs only (F14, F1, the ladder-content flag; one PR each) start with the top section below, then keep their evidence sections. Fidelity PRs (the I1..I5 batch, [BUNDLE-itemgen.md](BUNDLE-itemgen.md)) keep the standard fidelity text (what / evidence / claims / re-check), with no top section (user correction 2026-11-29). Nothing is posted without the user's go.

```markdown
## What this adds

<2 to 4 plain sentences a maintainer reads in 20 seconds: what d2d does after this PR that it did not before.>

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

Then the evidence sections: `What changes`, `How it was checked` with commands, `Risk`, `Limits`, the checklist, and `Agent: Claude Code` at the end. Examples: [F14.md](F14.md), [F1.md](F1.md).
