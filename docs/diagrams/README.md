# Architecture diagrams

> status: current (card ghpage, 2026-12-02). Fourteen diagrams. Provenance below; tags: V = checked (how is said), U = unverified.

Interactive diagrams of d.idle, rendered by [Archify](https://github.com/tt-a1i/archify). Each diagram is one self-contained HTML page (no network needed to view it) rendered from the JSON spec next to this file.

| Diagram | What it shows | Rendered page | Spec in this repo |
|---|---|---|---|
| Architecture | The layers (watch UI, runner, behaviours, environment, d2d backend) and what talks to what. | [view](https://shatteredeagle.github.io/d-idle/diagrams/didle-architecture.html) | [json](didle-architecture.json) |
| Runner step loop | The run goroutine against the guard step loop: how one decision step is taken. | [view](https://shatteredeagle.github.io/d-idle/diagrams/didle-runner-loop.html) | [json](didle-runner-loop.json) |
| Goal manager and behaviours | How the goal manager picks goals and hands work to behaviours (combat, town, loot). | [view](https://shatteredeagle.github.io/d-idle/diagrams/didle-goals-behaviours.html) | [json](didle-goals-behaviours.json) |
| Combat pipeline | From a skill choice to a cast on d2d: profile, capability table and the combat loop. | [view](https://shatteredeagle.github.io/d-idle/diagrams/didle-combat-pipeline.html) | [json](didle-combat-pipeline.json) |
| Town, economy and merc flow | What the hero does in town: supply need, shopping, repair, stash, mercenary revive. | [view](https://shatteredeagle.github.io/d-idle/diagrams/didle-town-merc-flow.html) | [json](didle-town-merc-flow.json) |
| Plan data into decisions | How builds, class tables and plan data feed the bot, so a build is data and not code. | [view](https://shatteredeagle.github.io/d-idle/diagrams/didle-plandata-flow.html) | [json](didle-plandata-flow.json) |
| The d2d backend link | How the bot talks to the d2d engine: control socket, view tap and the lab-only verbs. | [view](https://shatteredeagle.github.io/d-idle/diagrams/didle-d2d-link.html) | [json](didle-d2d-link.json) |
| Memory access and cheat ledger | Reads are always allowed; the few permitted write purposes go through a ledger; measured runs allow none. | [view](https://shatteredeagle.github.io/d-idle/diagrams/didle-memory-cheat-ledger.html) | [json](didle-memory-cheat-ledger.json) |
| Scenario and Proving Ground pipeline | Scripted lockstep scenarios as a merge gate: tiers, verdict and assertions. | [view](https://shatteredeagle.github.io/d-idle/diagrams/didle-proving-ground.html) | [json](didle-proving-ground.json) |
| Merge queue and release pipeline | How a branch passes the gates and merges, and how a release is built, signed and drafted. | [view](https://shatteredeagle.github.io/d-idle/diagrams/didle-merge-release.html) | [json](didle-merge-release.json) |
| Stand-alone bundle | The folder the user unpacks: launcher, bot, viewer, d2d engine, licences, data. Drawn from the slice 1 doc (Linux). | [view](https://shatteredeagle.github.io/d-idle/diagrams/didle-standalone-bundle.html) | [json](didle-standalone-bundle.json) |
| Self-update flow | The opt-in, user-clicked update sequence with a signed manifest: check, download, verify, stage, swap, roll back. | [view](https://shatteredeagle.github.io/d-idle/diagrams/didle-selfupdate-flow.html) | [json](didle-selfupdate-flow.json) |
| Package dependency graph (code analysis) | Generated from the Go import graph (3,317 files, 241 modules); reduced view: top 15 modules, 34 strongest edges. | [view](https://shatteredeagle.github.io/d-idle/diagrams/didle-code-deps.html) | [json](didle-code-deps.json) |
| Coupling hotspots (code analysis) | Top five reading-order hotspots (lines times log fan-in) and the imports between them; not defect severity. | [view](https://shatteredeagle.github.io/d-idle/diagrams/didle-code-hotspots.html) | [json](didle-code-hotspots.json) |

## Where the pages are

All pages: [https://shatteredeagle.github.io/d-idle/diagrams/index.html](https://shatteredeagle.github.io/d-idle/diagrams/index.html). Each is about 0.9 MB (Archify embeds its runtime), which `tools/ci/check.sh` refuses in the repository (the game-code guard allows 256 KB per file, [docs/process/gamecode-guard.md](../process/gamecode-guard.md)), so only the small JSON specs are committed here and the pages are served from the `gh-pages` branch. The index page is the one place to find every diagram.

To render a page yourself: install [Archify](https://github.com/tt-a1i/archify) 3.3.4 and run `node bin/archify.mjs finalize <type> <spec.json> <out.html> --quality showcase --json` on a spec (the `diagram_type` field of the spec says which type). The pages written for the first run are kept in the maintainer's notes, not here.

## Provenance

Twelve are hand-authored specs (not extracted from code); `didle-code-deps` and `didle-code-hotspots` are code analysis (generated from the Go import graph, reduced views). All: Archify 3.3.4 (tag v3.3.4, commit 0bca221, Apache-2.0), 2026-12-02.

- The twelve hand-authored specs were written by hand from the docs named in each diagram's subtitle ([docs/START-HERE.md](../START-HERE.md), the digests under [docs/digest/](../digest/), ADRs) and the package imports (`go list`) of this repo. They are views a person chose to draw, so they can drift from the code; when they disagree with the code, the code is right.
- Rendered with `node bin/archify.mjs finalize <type> <spec.json> <out.html> --quality showcase --json`; the tool's four gates (validate, deliver, check, browser-check) passed (S: reported by the run, not repeated here).
- Known gaps:
  - Stand-alone bundle: Drawn from the slice 1 doc; later slices (Windows, updater) are not in it.
