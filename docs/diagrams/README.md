# Architecture diagrams

> status: current (card ghpage, 2026-12-02). Twelve diagrams. Provenance below; tags: V = checked (how is said), U = unverified.

Interactive diagrams of d.idle, rendered by [Archify](https://github.com/tt-a1i/archify). Each diagram is one self-contained HTML page (no network needed to view it) rendered from the JSON spec next to this file.

| Diagram | What it shows | Rendered page | Spec in this repo |
|---|---|---|---|
| Architecture | The layers (watch UI, runner, behaviours, environment, d2d backend) and what talks to what. | [view (after hosting)](https://shatteredeagle.github.io/d-idle/diagrams/didle-architecture.html) | [json](didle-architecture.json) |
| Runner step loop | The run goroutine against the guard step loop: how one decision step is taken. | [view (after hosting)](https://shatteredeagle.github.io/d-idle/diagrams/didle-runner-loop.html) | [json](didle-runner-loop.json) |
| Goal manager and behaviours | How the goal manager picks goals and hands work to behaviours (combat, town, loot). | [view (after hosting)](https://shatteredeagle.github.io/d-idle/diagrams/didle-goals-behaviours.html) | [json](didle-goals-behaviours.json) |
| Combat pipeline | From a skill choice to a cast on d2d: profile, capability table and the combat loop. | [view (after hosting)](https://shatteredeagle.github.io/d-idle/diagrams/didle-combat-pipeline.html) | [json](didle-combat-pipeline.json) |
| Town, economy and merc flow | What the hero does in town: supply need, shopping, repair, stash, mercenary revive. | [view (after hosting)](https://shatteredeagle.github.io/d-idle/diagrams/didle-town-merc-flow.html) | [json](didle-town-merc-flow.json) |
| Plan data into decisions | How builds, class tables and plan data feed the bot, so a build is data and not code. | [view (after hosting)](https://shatteredeagle.github.io/d-idle/diagrams/didle-plandata-flow.html) | [json](didle-plandata-flow.json) |
| The d2d backend link | How the bot talks to the d2d engine: control socket, view tap and the lab-only verbs. | [view (after hosting)](https://shatteredeagle.github.io/d-idle/diagrams/didle-d2d-link.html) | [json](didle-d2d-link.json) |
| Memory access and cheat ledger | Reads are always allowed; the few permitted write purposes go through a ledger; measured runs allow none. | [view (after hosting)](https://shatteredeagle.github.io/d-idle/diagrams/didle-memory-cheat-ledger.html) | [json](didle-memory-cheat-ledger.json) |
| Scenario and Proving Ground pipeline | Scripted lockstep scenarios as a merge gate: tiers, verdict and assertions. | [view (after hosting)](https://shatteredeagle.github.io/d-idle/diagrams/didle-proving-ground.html) | [json](didle-proving-ground.json) |
| Merge queue and release pipeline | How a branch passes the gates and merges, and how a release is built, signed and drafted. | [view (after hosting)](https://shatteredeagle.github.io/d-idle/diagrams/didle-merge-release.html) | [json](didle-merge-release.json) |
| Stand-alone bundle | The folder the user unpacks: launcher, bot, viewer, d2d engine, licences, data. Drawn from the slice 1 doc (Linux). | [view (after hosting)](https://shatteredeagle.github.io/d-idle/diagrams/didle-standalone-bundle.html) | [json](didle-standalone-bundle.json) |
| Self-update flow | The opt-in update sequence: check, download, verify, stage, swap, roll back. | [view (after hosting)](https://shatteredeagle.github.io/d-idle/diagrams/didle-selfupdate-flow.html) | [json](didle-selfupdate-flow.json) |

## Why the pages are not in this repository

Each rendered page is about 0.9 MB (Archify embeds its runtime; about 11 MB for twelve). `tools/ci/check.sh` refuses them: the game-code guard allows 256 KB per file outside its allow-list ([docs/process/gamecode-guard.md](../process/gamecode-guard.md)), and the repository's own limit is 1 MB per file. We did not add them to the allow-list. So this repository holds the JSON specs (small, reviewable), and the rendered pages are meant to be hosted on the project's GitHub Pages site (a `gh-pages` branch already serves `https://shatteredeagle.github.io/d-idle/`). Until a maintainer copies the pages there, the "rendered page" links above do not resolve (U: not checked after hosting).

To render a page yourself: install [Archify](https://github.com/tt-a1i/archify) 3.3.4 and run `node bin/archify.mjs finalize <type> <spec.json> <out.html> --quality showcase --json` on a spec (the `diagram_type` field of the spec says which type). The pages written for the first run are kept in the maintainer's notes, not here.

## Provenance

All twelve: hand-authored spec (not extracted from code), Archify 3.3.4 (tag v3.3.4, commit 0bca221, Apache-2.0), rendered 2026-12-02.

- The specs were written by hand from the docs named in each diagram's subtitle ([docs/START-HERE.md](../START-HERE.md), the digests under [docs/digest/](../digest/), ADRs) and the package imports (`go list`) of this repo. They are views a person chose to draw, so they can drift from the code; when they disagree with the code, the code is right.
- Rendered with `node bin/archify.mjs finalize <type> <spec.json> <out.html> --quality showcase --json`; the tool's four gates (validate, deliver, check, browser-check) passed (S: reported by the run, not repeated here).
- No diagram here comes from Archify's code-analysis mode (real import graph). The extractor timed out on a loaded host; none has been made yet.
- Known gaps:
  - Stand-alone bundle: Drawn from the slice 1 doc; later slices (Windows, updater) are not in it.
  - Self-update flow: Drawn from the design doc and labelled "design only, nothing built yet" in the diagram; that label is out of date, the updater ships in 0.1.3 (see docs/standalone-update.md).
