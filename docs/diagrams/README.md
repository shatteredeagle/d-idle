# Architecture diagrams

> status: current (card ghpage, 2026-12-02). Twelve diagrams. Provenance below; tags: V = checked (how is said), U = unverified.

Interactive diagrams of d.idle, rendered by [Archify](https://github.com/tt-a1i/archify). Each `.html` file is one self-contained page (no network needed to view it); the `.json` next to it is the spec it was rendered from.

| Diagram | What it shows | View | Source | Spec |
|---|---|---|---|---|
| Architecture | The layers (watch UI, runner, behaviours, environment, d2d backend) and what talks to what. | [view](https://htmlpreview.github.io/?https://github.com/shatteredeagle/d-idle/blob/main/docs/diagrams/didle-architecture.html) | [html](didle-architecture.html) | [json](didle-architecture.json) |
| Runner step loop | The run goroutine against the guard step loop: how one decision step is taken. | [view](https://htmlpreview.github.io/?https://github.com/shatteredeagle/d-idle/blob/main/docs/diagrams/didle-runner-loop.html) | [html](didle-runner-loop.html) | [json](didle-runner-loop.json) |
| Goal manager and behaviours | How the goal manager picks goals and hands work to behaviours (combat, town, loot). | [view](https://htmlpreview.github.io/?https://github.com/shatteredeagle/d-idle/blob/main/docs/diagrams/didle-goals-behaviours.html) | [html](didle-goals-behaviours.html) | [json](didle-goals-behaviours.json) |
| Combat pipeline | From a skill choice to a cast on d2d: profile, capability table and the combat loop. | [view](https://htmlpreview.github.io/?https://github.com/shatteredeagle/d-idle/blob/main/docs/diagrams/didle-combat-pipeline.html) | [html](didle-combat-pipeline.html) | [json](didle-combat-pipeline.json) |
| Town, economy and merc flow | What the hero does in town: supply need, shopping, repair, stash, mercenary revive. | [view](https://htmlpreview.github.io/?https://github.com/shatteredeagle/d-idle/blob/main/docs/diagrams/didle-town-merc-flow.html) | [html](didle-town-merc-flow.html) | [json](didle-town-merc-flow.json) |
| Plan data into decisions | How builds, class tables and plan data feed the bot, so a build is data and not code. | [view](https://htmlpreview.github.io/?https://github.com/shatteredeagle/d-idle/blob/main/docs/diagrams/didle-plandata-flow.html) | [html](didle-plandata-flow.html) | [json](didle-plandata-flow.json) |
| The d2d backend link | How the bot talks to the d2d engine: control socket, view tap and the lab-only verbs. | [view](https://htmlpreview.github.io/?https://github.com/shatteredeagle/d-idle/blob/main/docs/diagrams/didle-d2d-link.html) | [html](didle-d2d-link.html) | [json](didle-d2d-link.json) |
| Memory access and cheat ledger | Reads are always allowed; the few permitted write purposes go through a ledger; measured runs allow none. | [view](https://htmlpreview.github.io/?https://github.com/shatteredeagle/d-idle/blob/main/docs/diagrams/didle-memory-cheat-ledger.html) | [html](didle-memory-cheat-ledger.html) | [json](didle-memory-cheat-ledger.json) |
| Scenario and Proving Ground pipeline | Scripted lockstep scenarios as a merge gate: tiers, verdict and assertions. | [view](https://htmlpreview.github.io/?https://github.com/shatteredeagle/d-idle/blob/main/docs/diagrams/didle-proving-ground.html) | [html](didle-proving-ground.html) | [json](didle-proving-ground.json) |
| Merge queue and release pipeline | How a branch passes the gates and merges, and how a release is built, signed and drafted. | [view](https://htmlpreview.github.io/?https://github.com/shatteredeagle/d-idle/blob/main/docs/diagrams/didle-merge-release.html) | [html](didle-merge-release.html) | [json](didle-merge-release.json) |
| Stand-alone bundle | The folder the user unpacks: launcher, bot, viewer, d2d engine, licences, data. Drawn from the slice 1 doc (Linux). | [view](https://htmlpreview.github.io/?https://github.com/shatteredeagle/d-idle/blob/main/docs/diagrams/didle-standalone-bundle.html) | [html](didle-standalone-bundle.html) | [json](didle-standalone-bundle.json) |
| Self-update flow | The opt-in update sequence: check, download, verify, stage, swap, roll back. | [view](https://htmlpreview.github.io/?https://github.com/shatteredeagle/d-idle/blob/main/docs/diagrams/didle-selfupdate-flow.html) | [html](didle-selfupdate-flow.html) | [json](didle-selfupdate-flow.json) |

The same list as a page: [index.html](index.html).

## How to view them

GitHub shows an `.html` file as source, not as a page. Options:

- The "view" links above go through the public htmlpreview.github.io service, which fetches the file from this repository and renders it. They work once the files are on `main`. It is a third-party service; if it is down or you prefer not to use it, use the next option.
- Download the file ("Raw" on the source page, or clone the repo) and open it in a browser from disk.

## Provenance

All twelve: hand-authored spec (not extracted from code), Archify 3.3.4 (tag v3.3.4, commit 0bca221, Apache-2.0), rendered 2026-12-02.

- The specs were written by hand from the docs named in each diagram's subtitle ([docs/START-HERE.md](../START-HERE.md), the digests under [docs/digest/](../digest/), ADRs) and the package imports (`go list`) of this repo. They are views a person chose to draw, so they can drift from the code; when they disagree with the code, the code is right.
- Rendered with `node bin/archify.mjs finalize <type> <spec.json> <out.html> --quality showcase --json`; the tool's four gates (validate, deliver, check, browser-check) passed (S: reported by the run, not repeated here).
- No diagram here comes from Archify's code-analysis mode (real import graph). The extractor timed out on a loaded host; none has been made yet.
- Known gaps:
  - Stand-alone bundle: Drawn from the slice 1 doc; later slices (Windows, updater) are not in it.
  - Self-update flow: Drawn from the design doc and labelled "design only, nothing built yet" in the diagram; that label is out of date, the updater ships in 0.1.3 (see docs/standalone-update.md).
- Size: each page is about 0.9 MB (Archify embeds its runtime), just under the repository's 1 MB per-file limit (`tools/ci/check.sh`); together about 11 MB. A diagram that grows past the limit cannot be committed here and should go to GitHub Pages or a release asset; GitHub Pages is the better home for all of them (see the card result).
