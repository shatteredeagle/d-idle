# UI language audit (humanizer pass), 2026-12-04

> status: read-only audit (card langaudit). No source, doc or string was edited. Edits below are proposals for the owner's go. Tags: V = counted with a command in this run, S = read by eye in the text, U = not checked.

Request: a pass over d.idle's player-facing language with the humanizer pattern list (section numbers below are the skill's). Part A is the language inside the UI. Part B is the public documentation. Skipped on purpose: code comments, internal agent and process docs, ADRs, generated files, quoted game text, licences.

## Summary

- The UI text is already plain. Of about 1,900 candidate strings (V: extracted from internal/watch, internal/watch/web, web, cmd/didlebundle, cmd/didleapp, internal/didleupdate) the strong tells are rare: no em or en dashes, no "not just X but Y", no chatbot residue, no sales words. The player-visible problems are leaked internals, a few stock phrases and one repeated closer.
- The docs have more tells, concentrated in the README (bold-led bullets, "not X, Y" contrasts, a staged opener) and in the release notes (internal card names, a "read this first" run-up).
- Several docs also disagree with each other on facts (Windows status). That is not a humanizer pattern but it is the most misleading language found; see B6.

### Top 5 patterns across the project

1. Wrong reader / document about itself (§25, §26): internal terms in player text ("the answer route", knob names such as `loot.vault`, flags such as `--vault-verbs`, card names in release notes, "one page; not a second index"). V: "answer route" occurs 21 times in web files and 50 times in Go strings; `loot.vault` or `--vault-` 5 times in vault.json.
2. Not X, Y contrasts (§1): README 4 (lines on fidelity, container, Game.exe, contributors), release notes 1, quickstart 2, UI about 5 ("Advice, not a guard", "nothing is spent behind your back", "Background push is not built").
3. Bold labels and run-ups (§19, §4): README 21 bold spans, five bullets that open with a bold label; "Status: beta, read this first"; release notes "Read this first"; agent-work.md 19 bold spans.
4. Repeated closers (§2): "Nothing was changed." ends 9 messages in characters.json; "UNVERIFIED until the drill: ..." closes 5 sections of the player guide.
5. Stock phrases and mild inflation (§3, §13, §12): "The next chapter of the journey is ready at its floor." (cardtext.go), "Your hero starts out needing you. The more you teach it, the more it does alone." (player guide opener, also the welcome card), "worthwhile" x4, "Honest current state".

Triads (§6) are mostly real lists of three (equip, sell, identify), so they are left alone. Passive and "is not built yet" phrasing (§11, 11 hits) is minor.

### Ten highest-value edits (rank across both parts)

| # | Where | Edit | Risk |
|---|---|---|---|
| 1 | B: release notes didle-v0.1.4 and the template that makes them | Drop internal card names in parentheses ("card didlestatus, didlebg; S") and the "Read this first" run-up; keep the V/S/U tags | SAFE (GitHub text, no tests) |
| 2 | B: README status block | Remove the five bold labels and "read this first"; state the status in plain bullets | SAFE |
| 3 | A: "the answer route is not reachable" (and "refused it", "said HTTP") | Say what the player sees: "d.idle did not answer. Reload the page." | RISKY |
| 4 | B: README not-X-Y lines (fidelity, container, Game.exe, committer name) | Rewrite as direct claims | SAFE |
| 5 | A: leaked knobs and flags in vault.json ("loot.vault is 0", "--vault-verbs", "--vault-pay") | Plain cause ("The vault is switched off in this setup") and the flag only in the log | RISKY (light) |
| 6 | B: player guide, Windows section and the five "UNVERIFIED until the drill" closers | Update to the 0.1.4 facts, drop the closers or move to one status line | SAFE |
| 7 | A: cardtext.go "next chapter of the journey ... at its floor" | "The next part of the quest line is open at its minimum level." | SAFE |
| 8 | A: setup page "Let's get d.idle ready" | "Set up d.idle" | SAFE |
| 9 | B: START-HERE "Honest current state", "One page; not a second index", README "Where things live" | Cut the self-description | SAFE |
| 10 | A: points.js "Nothing is spent behind your back." | "Nothing is spent until you allow it." | SAFE |

Cost: about 14 files for the ten edits (release body, README.md, docs/START-HERE.md, docs/standalone-quickstart.md, docs/standalone-windows.md, internal/watch/cardtext.go, web/setup.js, internal/watch/web/points.js, internal/watch/web/vault.json, the JS and Go files holding "answer route": 70 occurrences in about 20 files, internal/watch/vaultapi*.go). Tests affected: see the risky list; edits 3 and 5 need test and golden updates, the rest do not.

## Part A: language inside the UI

Method (V): `python3` string extractor over the files below (quoted strings of 18 or more characters containing words, plus visible HTML text), read by eye, then regex counts per pattern. Strings whose only reader is a developer or an API client (JSON body errors, "origin not allowed", "send application/json", table validation errors such as "quest hints: quest %q ...") are counted as not player-facing and were not rated.

| Screen or source | Path | Strings | Tells (strongest first) |
|---|---|---|---|
| First-run setup page | web/setup.html, web/setup.js | about 116 | 1 staged opener (§4: "Let's get d.idle ready"); otherwise plain. Best text in the project. |
| Goals dashboard | web/index.html, web/app.js, web/panels.js | about 90 | none above weak. "Nothing, the bot is not running." is fine. |
| Watch screen shell, settings, layout, notices | internal/watch/web/shell.js, settings.js, layoutedit.js, nav.js, notify-tab.js, update.js | about 110 | wrong reader (§26): "the answer route is not reachable" x7 here; "Background push is not built"; "Kept on this device. They apply while this tab is open." fine |
| Question cards and orders | internal/watch/cardtext.go, views.go, hub.go, proposals.go, commands.go | about 120 | 1 inflated (§13: "next chapter of the journey"); first person voice ("I will now always ...") is deliberate and consistent |
| Characters page | internal/watch/web/characters.json, characters.js | 43 | repeated closer (§2): "Nothing was changed." x9 |
| Vault pages | internal/watch/web/vault.json, vault*.js, vaultapi*.go | about 250 | leaked knob and flag names (§25-style, wrong reader), "worthwhile" x4 (§12) |
| Inventory, loadout, points, skills, loot rules | internal/watch/web/inventory*.js, loadout*.js, points.js, skills.js, lootrulesui.js, buildcards.js | about 300 | "not supported yet" x36, "not built" x11 (§11); one "behind your back" (§1); hyphen used as a dash in " - not supported yet" x3 |
| Why lines, hall, onboarding, support | internal/watch/whyline.json, whychange.json, hall.go, hall_titles.json, onboarding.json, supportui.js | about 90 | none. The "Hall" titles are flavour text and stay. |
| Launcher messages | cmd/didlebundle/*.go, cmd/didleapp, internal/didleupdate | about 130 | no humanizer tells; messages are blunt and fix-oriented ("unpack the whole folder again"). Some carry developer vocabulary ("the floor must not silently become zero", "pubkeys: %d key files") that never reaches the UI; V: not rated. |
| Stream overlay text | web/live/ (D2 Bot live) | about 8 | none; "collecting data..." is fine |

### A: before and after (no dashes in rewrites)

1. Staged candor (§4), web/setup.js line 302.
   Before: `Let's get d.idle ready`
   After: `Set up d.idle`
2. Inflated phrase (§3, §13), internal/watch/cardtext.go line 120.
   Before: `The next chapter of the journey is ready at its floor.`
   After: `The next part of the quest line is open at its minimum level.`
3. Contrast that argues with no one (§1), internal/watch/web/points.js line 69.
   Before: `Off: new points are banked and you are asked. Nothing is spent behind your back.`
   After: `Off: new points are banked and the hero asks you first. Nothing is spent without your answer.`
4. Internal term shown to the player (§25 and §26), internal/watch/web/shell.js and 20 more places.
   Before: `the answer route is not reachable`
   After: `d.idle did not answer. Reload the page and try again.`
5. Knob name in a tooltip (leaked internals), internal/watch/web/vault.json.
   Before: `The Vault keeps a record of every worthwhile drop so nothing is lost when the pack is full. It is switched off here (the loot.vault knob is 0), so nothing new is recorded. Anything recorded earlier stays readable and nothing is deleted.`
   After: `The Vault records every drop worth keeping, so nothing is lost when the pack is full. It is switched off in this setup, so nothing new is recorded. Earlier records stay readable and nothing is deleted.`
6. Repeated closer (§2), internal/watch/web/characters.json.
   Before: `The request was not understood. Nothing was changed.` (x4 in different keys)
   After: keep "Nothing was changed." only where a change was attempted (delete, restore, switch); drop it where the request never ran ("The request was not understood.").
7. Dash as hyphen (§8), internal/watch/web/loadout.js lines 185, 174 in loadoutlanes.js.
   Before: `Name - not supported yet`
   After: `Name: not supported yet`

### A: SAFE vs RISKY

SAFE (prose only, V: no exact match in any `_test.go`, golden or testdata file by `grep -rF`):
- "Let's get d.idle ready" (setup.js)
- "The next chapter of the journey is ready at its floor." (cardtext.go)
- "Nothing is spent behind your back." (points.js)
- "Everything looks good." (setup.js)
- the knob wording in vault.json ("the loot.vault knob is 0", "loot.vault is 0": no test matches the full phrases; 5 hits in vault.json, 3 in vaultapi*.go error texts)

RISKY (an exact or partial string is matched by a test or golden, V by grep):
- "answer route" family (70 occurrences in source). Test files that mention it: internal/watch/gearjs_test.go (matches "the answer route said HTTP"), onboarding_test.go, layout_test.go, policypreview_test.go, glance_questions_test.go and others.
- "not supported yet" (36 source hits): loadoutlanesjs_test.go, loadoutapi_test.go, internal/points/autoalloc_test.go and others.
- "Nothing was changed." / "Nothing deleted": internal/watch/lootrulesui_test.go, internal/watch/charactersui_test.go.
- "Advice, not a guard": internal/watch/ordersmap_test.go and 4 testdata goldens (ordersmap-b.json, ordersmap-c.json, two zonemap fixtures). Not proposed for change.
- "Background push is not built": internal/watch/testdata/alerts-paladin.json and alerts-sorceress.json.
- "Your hero starts out needing you": internal/watch/testdata/onboarding_dom.txt.
- "Reset bot" and "Resetting...": internal/watch/resetui_test.go (also internal/env/retired_test.go for "Reset bot").
- "worthwhile drop": internal/vault/full_test.go and internal/env/tuning_loot.go (knob description).

Count of risky strings among the proposed edits: 8 string families (answer route, not supported yet, Nothing was changed, Advice not a guard, Background push, Your hero starts out needing you, worthwhile drop, Reset bot / Resetting). Of those, only the first three are in the ten ranked edits (3 and the partial in 6).

## Part B: public documentation

Sources read in full (V): README.md (166 lines), docs/START-HERE.md (52), docs/standalone-quickstart.md (107), docs/standalone-windows.md (114, skimmed for patterns), docs/contributing/agent-work.md (80, first 40 lines read), the body of GitHub release didle-v0.1.4 (46 lines), the macOS dmg README text written by tools/macapp.sh, the head of docs/INDEX.md, the head of CHANGELOG.md. Not found in the repo (V): a public site source (the diagrams live on GitHub Pages, only their JSON specs are in docs/diagrams), a CONTRIBUTING.md (the README has a Contributing section). SOURCE.txt: the default text sits in tools/release/app-assets.sh; its wording was not rated (U).

| Source | Words | Tells (strongest first) |
|---|---|---|
| README.md | about 1,930 | not-X-Y x4 plus 3 weaker; 21 bold spans, 5 bold-led bullets (§19); staged heading "Status: beta, read this first" (§4); a 14-item diagram list that restates each diagram's title (§25 and §16: "Interactive diagrams ... made with Archify 3.3.4"); "Where things live" table repeats the INDEX (§25) |
| docs/START-HERE.md | about 610 | "Honest current state" (§3), "One page; not a second index" and "The six most-read docs" (§25); otherwise plain |
| docs/INDEX.md intro | 2 paragraphs | "Counts that change are never copied here: see `git log`" (§25 document about itself); the rest is generated |
| docs/standalone-quickstart.md | about 2,050 | aphorism opener (§3); five "UNVERIFIED until the drill:" closers (§2, §9); stale facts (B6) |
| docs/standalone-windows.md | about 2,700 | stacked qualifiers (§9): "untested" or "unverified" x3, "real" x8 in prose about test runs; mostly honest evidence, long |
| docs/contributing/agent-work.md | about 1,840 | bold labels (§19, 19 spans), "(the most valuable job)" (§16 mild), "NOT open to outside agents" in caps (§2 mild) |
| GitHub release didle-v0.1.4 body | about 930 | "Read this first" run-up (§4); internal card names in 9 parentheses (§25); one "ceiling, not the floor" contrast (§1); long single-paragraph bullets |
| dmg README (tools/macapp.sh) | about 100 | none. Short, numbered, plain. |
| CHANGELOG.md header | 1 paragraph | document about itself (§25): "This file was written from merge subjects and docs/INDEX.md; it does not claim more than they do." and "Every release needs notes here." The body is generated merge subjects ("Merge remote-tracking branch 'origin/main' into agent/navbot") and is out of scope. Card titles flow into it: the sampled titles are plain. |

### B: before and after (no dashes)

1. README, bold-led bullets and staged heading (§19, §4).
   Before: `## Status: beta, read this first` then `- **Pre-release.** The first stand-alone bundles are published as a pre-release, ...` and `- **What has been checked.** ...`
   After: `## Status` then `- Pre-release. The first stand-alone bundles are published for Linux and Windows. Expect rough edges.` and `- Checked so far: the 0.1.3 bundle drill ...` (same facts, no bold labels, no run-up)
2. README, not-X-Y (§1).
   Before: `d2d is not the original game. The gap is measured, not claimed closed.`
   After: `d2d differs from the original game. We measure the gap and have not closed it.`
   Before: `it is a second packaging, not the main route any more`
   After: `it is a second way to package d.idle and is no longer the main route`
   Before: `Community contributors commit under their own name and email, not as Claude`
   After: `Community contributors commit under their own name and email.` (the rule that bans the Claude identity stays in AGENTS.md)
3. Player guide opener (§3).
   Before: `Your hero starts out needing you. The more you teach it, the more it does alone.`
   After: `At first the hero asks you to decide most things. Each unlock hands one more decision to the bot.`
4. Release notes, card names (§25) and run-up (§4).
   Before: `Commands (card didlestatus, didlebg; S):` and `## Read this first`
   After: `Commands (S):` and `## Before you install` (the card names stay in the repo; the player does not need them)
5. START-HERE (§3, §25).
   Before: `- Honest current state: [plan/STATUS.md](...)` and `One page; not a second index.`
   After: `- Current state: [plan/STATUS.md](...)` and `One page. The full map is INDEX.md.`

### B: SAFE vs RISKY

Docs are prose, so all are SAFE for tests with these checks (V by grep): no link anchor or script depends on "status-beta", "read-this-first" or the quickstart opener heading; `python3 tools/ci/doclinks.py` checks relative links only, so keep file names and heading anchors of linked sections. The one coupled string is the quickstart opener, which also appears in the welcome card and in internal/watch/testdata/onboarding_dom.txt; change both together (listed under Part A risky). The release body is GitHub text, not in the repo.

### B6: facts that disagree (not humanizer patterns, worth a fix with the same pass)

- README links the 0.1.3 release and says "Linux and Windows"; the 0.1.4 release body says Windows was soaked for 5.3 hours (V in the release body). The player guide ends with "A Windows zip is planned and builds in tests, but it has never run on Windows" under "Windows (not verified yet)". These three cannot all be current (S).
- README says "Acts 2 to 5 ... are not proven play"; the 0.1.4 notes list Act 2 slices and the act-boss quest start as shipped (S: both can be true, but the wording should match).

## What to do next

1. Owner picks which ranked edits to apply; edits 1, 2, 4, 6, 7, 8, 9, 10 are prose only and need no test change.
2. Edits 3 and 5 are one task: replace the player wording and update the tests and goldens listed under RISKY in the same branch (run `go test ./internal/watch/...` per package).
3. Not audited, available on request: SOURCE.txt body, docs/standalone-windows.md past the first read, licence intro, internal/didleupdate refusal text as shown in the UI (U: the update panel text in update.js was read and is plain).
