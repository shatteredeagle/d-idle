# What the d.idle fork could offer upstream: one index for the maintainer

> status: current (card upstreamindex, TASK-1243, 2026-11-29). Nothing here has been posted, pushed to the GitHub fork or commented upstream. Read-only on the fork: `git fetch` of the private remote and `git log` / `git diff` of `didle/integrate-20261129` (tip `1475e4828`, V `git rev-parse` after the fetch) against upstream main `10cc53438` (V, fetched the same day by card upstreamsync2). All commit hashes below are ancestors of that pushed tip (V `git log upstream/main..<private remote>/didle/integrate-20261129`). Tags: V verified (how said), S secondary (a doc or log), U unverified. Not verified live (no game instance used).

> Prepared 2026-11-29 (card upstreamprs, TASK-1316, user go of 2026-11-29): I1..I5, F14 and F1 have branches `prep/<id>` on upstream main `3fb9ed7c0` in the private fork (pushed to the private remote only), PR texts in [prs/](prs/), coverage verdicts (step 0) in [prs/COVERAGE.md](prs/COVERAGE.md); I1..I5 go best as ONE batch PR ([prs/BUNDLE-itemgen.md](prs/BUNDLE-itemgen.md)); I6 dropped. Nothing opened or posted.

User policy (2026-11-29): pull requests are opened ONLY for changes that make d2d 1:1 with game.exe (Part 1), each with the proof the project's [PR standard](../process/upstream-pr-standard.md) asks for and the user's go. Everything the fork adds beyond game.exe (Part 2) is NOT opened as a PR: each has a draft so the maintainer can say which, if any, he wants.

## How to present this to the maintainer

Suggested wording, neutral: "We keep a fork of d2d for an idle-play bot. Part 1 lists fidelity fixes we would send as normal PRs, one at a time, each with its emulator differential, when you are ready for them. Part 2 lists what our fork adds for the bot that is not in the original game. We do not expect any of it upstream and are happy to keep carrying it; if any item would be useful to you, say which and we will prepare it in your style and on your current main. Nothing in our bot depends on your answer." Share only the summary table and the two part tables; the drafts are there if he asks for detail. Do not send links to the private remote (he cannot open it); a PR would come from the public GitHub fork after the user's go.

## Summary (one page)

| # | Item | Kind | Size (U) | State | Our recommendation |
|---|---|---|---|---|---|
| I1 | cube passes creation flags | fidelity | S | PREPARED `prep/I1` on upstream `3fb9ed7c0` (private remote), before / after counted ([prs/I1.md](prs/I1.md)); verifier owed | PR 1 when the user says go |
| I2 | cube output mods land on the item | fidelity | S | PREPARED `prep/I2`, 0 / 55,000 -> 55,000 / 55,000 ([prs/I2.md](prs/I2.md)) | PR 2 |
| I3 | cube base upgrade remakes the base | fidelity | S to M | PREPARED `prep/I3`, 0 / 1,400 -> 1,400 / 1,400 ([prs/I3.md](prs/I3.md)) | PR 3 (on I2) |
| I4 | crafted roll is game.exe's | fidelity | M | PREPARED `prep/I4`, 5,472 / 91,200 -> 91,200 / 91,200 ([prs/I4.md](prs/I4.md)) | PR 4 |
| I5 | forced `pre=` / `suf=` rows | fidelity | S to M | PREPARED `prep/I5` (series tip), 0 / 16,000 -> 16,000 / 16,000 ([prs/I5.md](prs/I5.md)) | PR 5 (after I4) |
| I6 | class affix filter | fidelity | S | DROPPED: before-count 0 on 170,000, and 1.14d's tables make the filters no-ops ([prs/I6.md](prs/I6.md)) | drop |
| W1 | a warp click compares whole pixels | fidelity | S | fork patch only; no differential | build the proof first |
| F1 | lockstep clock, time scale | tooling | M | PREPARED `prep/F1` on upstream main, unit test added ([prs/F1.md](prs/F1.md)) | offer |
| F2 | `dump` JSON verbs | tooling | M | built, used | offer |
| F3 | read-only debug reads | tooling | M | built, used | offer |
| F4 | combat journal | instrumentation | M | built, used | offer (fight call sites) |
| F5 | `--lab-verbs` setup verbs | test cheats | M | built, used | offer, likely declined |
| F6 | `--overlay-dir` | mod hook | S to M | built | offer |
| F7 | `framefeed`, `cursor` | view tap | S | built, used | offer |
| F8 | item verbs and `caps` | input | M to L | built, differential 0 | offer |
| F9 | input verbs, `skillhold` | input | M to L | built, mostly differential 0 | offer |
| F10 | vault verbs | d.idle only | M | built, on sandboxes | keep fork-only |
| F11 | vault gold pay / credit, price | d.idle only | S to M | built, one flaky test | keep fork-only |
| F12 | direct equip verbs | d.idle only | S to M | built | keep fork-only |
| F13 | `--ladder-runewords` (old single row) | SUPERSEDED 2026-11-29 by L1 and L2 below | S | see L1, L2 | superseded |
| L1 | ladder cube recipes and ladder uniques taken by default (no flag) | fidelity (single player takes them) | S | PREPARED `prep/L1` on upstream `52b4e211d`, tip `733ac11f8` (private remote), oracle 19,962 -> 19,988 / 19,990 at game type 3 ([prs/L1.md](prs/L1.md)); Cube half verified live in the real game 2026-11-29 (3 Dol + Chipped Emerald -> Hel Rune), unique half not tested live | PR, fidelity text, when the user says go |
| L2 | `--ladder-runewords` | feature beyond game.exe, off by default | S | PREPARED `prep/L2` on upstream `52b4e211d`, tip `658179da7`, independent of L1 ([prs/L2.md](prs/L2.md)); premise seen live: the real game does not make Spirit in single player (2026-11-29) | offer, expect decline |
| F14 | atomic save | data-loss fix | M | PREPARED `prep/F14-fix` (`5a66df37f`): test fails on upstream main, passes with it; presubmit --quick 0 FAIL; full presubmit pending ([prs/F14.md](prs/F14.md)) | offer first of Part 2 |
| F15 | `cube make` dry transmute | tooling | S to M | built, not rolled out | offer after I1..I6 |
| M1 | modding API issue: draft, not posted ([drafts/issue-modding-api.md](drafts/issue-modding-api.md)) | issue | - | draft 2026-11-29 (card modapiissue): options A-F, staged plan built on devctl | post only on the user's go; frames F1..F9 as one direction question |

Sizes: S under about 100 changed lines of code, M a few hundred, L more (from the fork's diffstat, tests excluded, U as an estimate of an upstream PR).

## Send order and open PRs

- Open upstream now (V, 2026-11-29): F14 (atomic save) is PR #854 and F1 (lockstep clock) is PR #855, both OPEN: https://github.com/psi29a/d2decomped/pull/854 and https://github.com/psi29a/d2decomped/pull/855.
> update 2026-12-27: PR #855 (lockstep clock) was closed by the owner on 2026-12-27 (V, gh read); it no longer counts toward the cap of 5 open PRs.
- Send order for the rest (upstream rule: one open PR per file): 1. the item generator bundle ([prs/BUNDLE-itemgen.md](prs/BUNDLE-itemgen.md), fidelity) first. 2. L1 only after it merges (both change `rules.cpp`). 3. L2 after F1 merges (both change `apps/d2d/main.cpp`) and after L1 (both change `rules.cpp`).
- Live evidence for L1 and L2: the real game.exe 1.14d in single player took a ladder Cube row (3 Dol + Chipped Emerald -> Hel Rune) and refused the ladder runeword Spirit (record `docs/probes/ladder-live-2026-11-29.md`); the ladder unique half is not tested live.
- Labels (owner go 2026-12-27): our open and new PRs carry the maintainer's labels `trace`, `oracle`, `port`, `test` as they fit (`docs/contracts/upstream-pr.md`); never `security-reviewed`; merged PRs and issues are not backlabelled.

## Part 1: fidelity PR candidates (open only on the user's go)

Shared prerequisites for I1..I6 (S: [../probes/upstream-sync-2026-11-29.md](../probes/upstream-sync-2026-11-29.md) section 2.3): the fork rebased onto upstream main first (same doc, 1.5; the item generator conflict resolved by keeping upstream's `record_flags` int and adding bit 0x10); a branch `fid/itemgen-<topic>-r1` cut from upstream main with the oracle commit first and the claim second; the BEFORE count on upstream main for each cell (none measured yet, U); presubmit `--quick`, `pr_guard`, clang-tidy; an independent verifier pass; the user's go. One open PR at a time for this family (it stacks); our open PRs upstream today: #835 and #837 (V `gh pr list --author`, read-only).

| # | One line | Draft | Fork commits (pushed) | Size (U) | Risk | Evidence now | Owed | Order / depends |
|---|---|---|---|---|---|---|---|---|
| I1 | A new cube item gets the creation flags the transmute passes: never ethereal unless `eth`, no drop sockets unless `sock` with no count (then sockets for sure) | [drafts/itemgen-cube-flags.md](drafts/itemgen-cube-flags.md) | `4cf9f11b8`, `bf7f64c4f`, oracle `drops.py cube` / `drop-dump cube` (in `4cf9f11b8`, `1475e4828`) | S code + the oracle commit (about 270 lines) | low: one draw fewer per cube weapon or armor | after side 55,000 + 16,000 + 43,200 cube lines equal game.exe in the emulator (V run on the integration binary) | before-count, branch on upstream base, verifier | 1st; carries the oracle |
| I2 | Cube output mods are applied to the item (the socket recipes give sockets), chance on the unit seed, values on the own seed, ethereal x1.5 per mod | [drafts/itemgen-cube-mods.md](drafts/itemgen-cube-mods.md) | `03f0839c4`, `66e35dbea` (seed split), `bf7f64c4f` | S | low to medium: moves seed draws of every chanced mod | socket rows 55,000 / 55,000 (V run) | as I1; say the ethereal weapon-damage limit | 2nd; needs I1's oracle |
| I3 | A cube base upgrade takes the tier's base and redraws defence and durability on a copy with the game's seeds | [drafts/itemgen-base-upgrade.md](drafts/itemgen-base-upgrade.md) | `66e35dbea`, `583ce9909` (doc), `1475e4828` (oracle `IN>TIER`) | S to M | medium: upgrade outputs change entirely (today they return the input) | 1,400 / 1,400 (V run) | as I1 | 3rd; stacks on I2 |
| I4 | A crafted item is made by game.exe's crafted routine, not a relabelled rare (1..4 affixes by item level instead of 3..6) | [drafts/itemgen-crafted.md](drafts/itemgen-crafted.md) | `4cf9f11b8`, `8bfcc9e7d` (tests), `c48896bd2` (doc) | M (about 110 lines in `roll_item`) | medium: a distribution players notice | 48,000 + 43,200 equal (V run); regression cells equal | as I1; the "pick finds no row" case is U | 4th |
| I5 | The cube's `pre=` / `suf=` rows are the maker's preferred affixes (taken past the level window when the other filters pass) | [drafts/itemgen-forced-affix.md](drafts/itemgen-forced-affix.md) | `4cf9f11b8` | S to M | medium: a new parameter on `roll_item`; ask struct vs parameter | 16,000 / 16,000 (V run) | as I1; the API question to the maintainer | 5th; after I4 |
| I6 | An item's class affix skips the spawnable test and filters by class and groups, as game.exe's | [drafts/itemgen-class-affix.md](drafts/itemgen-class-affix.md) | `a3cdd908f` (which G1 commit holds it, U), ported in `411e9c9c5` (merge) | S (about 20 lines) | low | 80,000 + 60,000 + 30,000 equal (V run) | before-count may be 0 on those cells: then find a base where it differs, or drop | 6th; independent |
| W1 | A click takes a warp only when its pixel, rounded to a whole pixel, is inside the Select box (game.exe compares integers); today d2d compares floats, so the seven LvlWarp rows with a 0 x 0 box (19, 50, 60, 61, 64, 79, 80; Kurast Bazaar to the Ruined Temple among them) can hardly be clicked | none yet | `6e1556ee2` (mixed with lab reads; would be split) | S (5 lines) | low | S: the fork comment cites FUN_00463ee0's signed compares; the bot's quest drill saw the 0 x 0 box block a click (S, docs/probes/quest-drill-matrix-2026-11-23.md note 51) | an emulator differential of FUN_00463ee0 against `warp_clicked` over click points; whether a player's click can land is U | any time; independent |

Fork commits that are fidelity work but not a candidate: `06d932afd` (the rare roll, FUN_005c1bf0) is superseded by upstream's own port (#730, not ours; S sync doc); `e574f1b1a` (a failed unique or set multiplies durability only where FUN_00629930 says the item has some) was not found in the integration diff, so it is either in upstream's port or was dropped in the hand merge (U; check before any rare-roll follow-up).

Fidelity leads with no fork commit yet (not candidates until built and proven): Tyrael's door at Duriel's death (fork-requests 2026-11-28, C1); a raised monster's resurrect mode, the hire list made once per NPC, Pierce rows on the last-unit rule ([pr-queue.md](pr-queue.md) rows 4 to 6).

## Part 2: features beyond game.exe (for the maintainer to choose; no PR without his word and the user's go)

Each draft has the same sections: what and why, interface, tests, files touched, commits, risk and maintenance, completeness, "offer, not request". The fork's own `docs/control_channel.md` marks F10 to F12 "never upstream without the owner's go"; they are listed so the picture is complete.

| # | Pitch (what, why d.idle needs it, who else could use it) | Default | Draft | Commits (pushed) | Completeness |
|---|---|---|---|---|---|
| F1 | A virtual clock: `--lockstep` (time moves only by `step <n>`) and `--time-scale`; repeatable, faster-than-real runs for the bot's scenarios; any scenario test author | off | [fork-lockstep-clock.md](drafts/fork-lockstep-clock.md) | `e0f3401b1`, `384c0ffd9` | built; used by every lab run and gate (S); no unit test of its own (U) |
| F2 | `dump <section>`: read-only JSON of player, stats (derived by the game's own setup), skills, items, quests, UI, merc, time; the bot reads the game only through it; test authors, AI-play | no flag (read) | [fork-dump-verbs.md](drafts/fork-dump-verbs.md) | `e0f3401b1`, `5f3e1186c`, `b9ffbc257`, `c6307d981`, `a192628e6`, `2654822f2`, `7d652743e`, `41e8a9eae`, `7b74faacc`, `89ea1d19d` | built, tested, used (S) |
| F3 | More read-only `debug` reads (missiles, levelmap, monsters and objects, warp triggers, pads, position, raw grid); navigation from state; map and nav tests | no flag (read) | [fork-debug-reads.md](drafts/fork-debug-reads.md) | 20 commits from `2e7468bd4` to `bc15462c9` (listed in the draft) | built, verb-tested, used (S) |
| F4 | A combat event ring (`--read-combat`) and `debug combatlog / minions / skillstate`; fight measurement without screen reading; balance and regression tests | off | [fork-combat-journal.md](drafts/fork-combat-journal.md) | `1976967d3` .. `81b191a94` (9) | built, tested (S); only feature with call sites in the fight |
| F5 | Test setup verbs behind `--lab-verbs` (spawn, give, merc, quest, mana, states, cast, hit, objects, rooms up); scenario setup before a measured start | off | [fork-lab-verbs.md](drafts/fork-lab-verbs.md) | `b1d664a79` .. `45130b953` (11) | built, tested (V `lab_verbs_d2d` on the integration binary), used |
| F6 | `--overlay-dir`: append table rows from a folder, tagged in the log; d.idle-mode content on the vanilla binary; small mods | off | [fork-overlay-dir.md](drafts/fork-overlay-dir.md) | `e38df9960`, `97a60c732`, `1363c35ae` | built, tested (V `overlay_d2d`); use today U |
| F7 | `framefeed` (two-slot shared frame file with a lease) and `cursor on|off`; watching and streaming a headless game | off | [fork-framefeed.md](drafts/fork-framefeed.md) | `22b1d743e`, `2ee12be6d` | built, tested (V `cursor_verb_d2d`), used (S); Windows U |
| F8 | Item verbs and `caps`: the client's own item messages as verbs, refusals named; differential 0 differences, so the core ones need no flag | core no flag; merc and labels `--item-verbs` | [fork-item-verbs.md](drafts/fork-item-verbs.md) | 16 commits from `c27524b02` (listed) | built, tested (V `item_verbs_d2d`, `merc_verbs_d2d`, `labels_d2d`), on sandboxes (S) |
| F9 | Input verbs (select with the skill bar fix, repair, menu choose, buy, sell, waypoint, portal, pickup, skillhold), one client message each | no flag | [fork-input-verbs.md](drafts/fork-input-verbs.md) | 19 commits from `cef4abfd3` to `df517276a` (listed) | built; differentials 0 for most (S); repair and menu choose not yet run at a vendor (U) |
| F10 | Vault verbs: whole item records out of and into the game (list, take, vault, create with a key, decode, ledger) plus the item id counter fix | off (`--vault-verbs`) | [fork-vault-verbs.md](drafts/fork-vault-verbs.md) | 16 commits (listed) | built, tested (V `vault_verbs_d2d`), on sandboxes (S) |
| F11 | Vault gold: `debug paygold` / `creditgold` (stash gold, once per order id), `item price` | off (`--vault-pay`) | [fork-vault-gold.md](drafts/fork-vault-gold.md) | `ee5d28811`, `384c0ffd9`, `de0aef2b5`, `63b1cecde` | built; `paygold_d2d` fail, pass, pass (flake U); on sandboxes (S) |
| F12 | Direct equip: wear a record on a body slot, answer the displaced one | off (item / lab / vault flags) | [fork-direct-equip.md](drafts/fork-direct-equip.md) | `b057d7dd8`, `99504e0b5`, `13564adf6`, `4c5d1ae03` | built, tested (S); order-id safety not built |
| F13 | SUPERSEDED by L2 (runewords) and L1 (cube, uniques): see the two rows under Part 1 | off | [fork-ladder-runewords.md](drafts/fork-ladder-runewords.md) (old draft) | `eecc5c666` | see L1, L2 |
| F14 | Atomic save: temp file, checked writes, fsync, rename, `.bak` only of a whole save; fixes a 0-byte hero on a full disk for every player | always (bug fix) | [fork-atomic-save.md](drafts/fork-atomic-save.md) | `f93afaed4` | built, tested (V `test_save_file`, `save_atomic_d2d`), on sandboxes since 2026-11-28 (S); Windows U |
| F15 | `cube make`: a dry transmute answering recipe, consumed inputs and outputs, `det=0|1`; cube planning; recipe browsers and tests | no flag (read) | [fork-cube-make.md](drafts/fork-cube-make.md) | `ac945d804`, `4bf2537eb`, `5619dac3b`, `1475e4828` | built, tested (V `test_cube_make`, `cubemake_d2d`); in no running binary (integration not rolled out) |

Not offered (fork identity or upkeep, no draft): the d.idle window icon and Steam art replacements (`790e550b5`, `8f09ae702`, `768de7755`, `92a573ce9`), `README-DIDLE.md` (`cdd523aac`, `4b1f0fc77`, `7bf4ad3a5`), the SPDX wording pass (`6c50da1b5`), and the rebase upkeep commits (`554cff0ee`, `b0b6d2c21`, `21f1dbaaf`, `d686b90f8`, `418eb9319`).

## Fork defect found while indexing (not a PR; for the fork owner)

`554cff0ee` (2026-11-22, the fork's mirror of upstream's Town to ClientSession rename) also replaced text inside string literals: the level-type names `"1 Town"` .. `"5 Town"` in `apps/d2d/load.cpp` (matched against AutoMap.txt's LevelName) became `"1 ClientSession"` .., and `skillpad::portal_name` in `apps/d2d/skills/pad.hpp` compares a skill name with `"ClientSession Portal"` instead of `"Town Portal"` (V: `git diff upstream/main...` and `git grep` on both refs). Upstream has the original strings. The commit is an ancestor of the sandbox build's base `418eb9319` (V `merge-base --is-ancestor`), so every running fork binary carries it. Effect U: the town automap rows likely lose their level type, and the Town Portal skill on the skill pad and touch paths likely stops routing through the tome; the bot's own portal verb (F9) does not use this path (U). Fix: restore the two literals (and the comments) on the next fork branch; a one-line regression test per literal.

## Is `--ladder-runewords` fully built, and is it on anywhere?

> status: partly superseded 2026-11-29: the cube recipes and uniques are the fidelity PR L1 (default on, no flag), the runewords the feature PR L2 ([prs/L1.md](prs/L1.md), [prs/L2.md](prs/L2.md)).

- Fork side: built and unit-tested (`eecc5c666`, carried into `item_gen.hpp` / `rules.cpp` on the integration branch, V source read). It covers runewords only: ladder-flagged cube recipes stay refused with the switch on (V `cube.cpp`), there is no `caps` name for it, and a runeword kept across a load with the switch off was not checked (U).
- Bot side: built. Knob `items.ladderRunewords` (default 0, ledger row "by design"), the managed d2d start adds `--ladder-runewords` when the knob is 1 (V `cmd/d2bot/d2dbackend.go`), the data layer, planner table (Paladin, Sorceress: Spirit, Insight) and advisor honour it, the Return screen shows the rule. Gap: the advisor also counts ladder-flagged rune upgrades under the knob, which the fork switch does not unlock.
- Enabled anywhere today: no (V: knob default 0, no override in the bot or ops repos, sandbox d2d arguments are `--item-verbs --vault-verbs --vault-pay`). Never run live (U).

## Reproduce (read only, in the private fork checkout)

```
git fetch <private remote>
git log --no-merges --reverse --format='%h %s' upstream/main..<private remote>/didle/integrate-20261129
git diff --stat upstream/main...<private remote>/didle/integrate-20261129
git grep -n 'ladder_runewords\|ladder-runewords' <private remote>/didle/integrate-20261129
gh pr list -R <upstream repo> --author <our account> --state all
```
