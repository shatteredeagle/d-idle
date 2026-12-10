# d.idle 0.1.8 candidate board (2026-12-10)

> status: current, docs only (card board018). One ordered board of everything found since the 0.1.6 rc (1767faa24), read on `origin/main` 27e9d9cca plus the held branch tips. Nothing was run, built or merged; every cost is my estimate (U). Stable 0.1.7 = the rc contents (ADR 0037 item 5, docs/process/didle-cut-0.1.7-from-rc.md), so every row below lands after the cut. Classic 1.14d only.

Tags. Evidence: **V run** (game.exe or the bot run, by the cited doc), **V read** (code or disassembly read by the cited doc, or by me on this tree today), **S** (card, plan or secondary doc), **U** (not checked / my estimate). Class: **Go** = bot-only Go, **data+hash** = plan or config data the effective-config hash covers, **lint** = lint or test only, **docs**. Effort is agent-hours (U). Short source names:

- PLAN `docs/process/didle-0.1.8-plan.md`, DRAFT `docs/releases/0.1.8-draft.md`, HELD `docs/process/prep-0.1.8-held-branches.md` (only on branch agent/prep018, not merged)
- RISK `docs/research/earned-run-risk-register-2026-12-10.md` (rows A1-1 ...), A4P `docs/research/act4-fix-plan-2026-12-10.md`, G1R `docs/probes/andariel-gate-readiness-2026-12-10.md`
- D66 .. D72 `docs/research/decompNN-*-2026-12-10.md`; D73 `docs/research/decomp73-act4-verify-2026-12-10.md` (branch agent/decomp73, tip 609842deb, not merged: read with `git show`); CA-x `docs/research/class-audit-<class>-2026-12-10.md`; GLOSS `docs/research/glossary-proposals-2026-12-10.md`

## 0. State at the time of writing (S, from `git log 1767faa24..origin/main` and branch tips)

Merged since the rc, so NOT candidates any more (each has its own card):
- **padfix** (b59eaf4e0, `internal/nav/pads.go`): the Arcane Sanctuary pad hop handles all four pad classes, twin by class and room, jump measured from the pad. This is RISK A2-1, A2-2, A2-3 / D66 B1 to B3. Not proven on a real seed (RISK: "1 night to prove").
- **hopwords** (comments and docs for the Go East gate, D67 B1/B3/B4), **act3town / act3portal / act34auto** (PLAN section 1), **buildlint** and **buildlint8** (build lint with B8 per-skill cap, B9/B10 hotkey rules, B5 Lam Esen credited by level; 411 lines of allowlist hide today's findings, `internal/buildlint/allowlist.json`), **andypoison / bossnotes57** (boss comments), **riskreg**, **act4plan**, **g1ready**, class audits (Amazon, Assassin, Barbarian, Druid, Necromancer), decomp66 to decomp72 research docs.
- Hash today: `bfaf8094fdc6` (PLAN section 2, V per HELD). Go-only changes do not move it (cfgscope: the hash covers 96 of 247 embedded data files and no Go, PLAN section 2); they move the report-only ship digest (`effcfg --digest`, docs/process/ship-digest.md).

Held / open branches (tips from `git branch -a`, merge check by `git merge-tree` against origin/main today, V read):

| Branch | Tip | What | Merges with main? |
|---|---|---|---|
| agent/hoprowfix | 84df55bd3 | no travel click when quest bit 0 is missing; Warriv row condition names quest 6 bit 0 | CONFLICT in `internal/quest/dialog.go` (the two Warriv/Meshif row lines: hopwords changed the comments on the same lines). Text conflict only (V read of the diff): keep hoprowfix's `Cond`, keep hopwords' comment. |
| agent/opener1 | 76d1cad8a | Sorceress default plan to the Fire Bolt table; no merc gold farm without a hire reader | CONFLICT in `release/gates.json` (the `config_hash` line, S) |
| agent/andyarms | f04ebcf17 | three dark Andariel knobs, five paired arm rows | CONFLICT in `tools/provingground/golden/setup-banked.tsv` (golden file: regenerate) |
| agent/durielrow | 3448d9966 | Duriel rows from decomp58c/59, still `enabled:false` | merges clean |
| agent/decomp73 | 609842deb | Act 4 verify (docs, `tools/emu`) | not tested; docs only |
| agent/prep018 | scratch | hash arithmetic for the held branches | never queued |

## 1. The board (one row per candidate)

Columns: **Id** | what (source) | class | hash? | protects | evidence | risk if shipped untested | effort | depends on / conflicts. "Hash?" = moves the effcfg `--app` hash. "Digest" = only the ship digest moves.

### 1a. Act 1 to 3 (Andariel, Mephisto path)

| Id | What (source) | Class | Hash? | Protects | Evid. | Risk if shipped untested | Effort | Depends / conflicts |
|---|---|---|---|---|---|---|---|---|
| C01 | **hoprowfix**: never click "line 2 of 3" when quest 6 bit 0 is missing; Warriv `Go East` row waits for quest 6 bit 0 (RISK A1-1, D67 B2/B6, branch 84df55bd3) | Go | no (digest) | Andariel to Act 2 hop, both classes, edge case: hero in town when Andariel dies | V run (bit 0 rule, D67 Q1/Q3), V read (bot) | low: the edge only; a wrong row condition would block every hop, so the Warriv drill must run | 0.5 (resolve the dialog.go text conflict, rerun `internal/quest`, `internal/talk` tests) | conflicts with hopwords' comments in `dialog.go` (see section 0); add the "quest 6 word" log line (D67 B6) in the same card |
| C02 | **kill-to-sail drill x3, both classes** (RISK A1-2: `drill.act1.kill-to-sail` exists, never run) | lint (drill row) | no | the hop from a real Andariel kill | S | the hop is proven only from a written word | 0.5 night | needs C01 on main first |
| C03 | **drill.act2.sail row** (RISK A2-6: boat and Act 2 to 3 hops have no drill) | lint (data row) + run | no | Act 2 to Act 3 hop | S | unproven step | 0.5 night | none |
| C04 | **padfix live proof**: one real Summoner seed where the Summoner is not on foot (5 of 40 seeds, D66) | run only | no | Summoner reach, both classes | V run (map data), U (play) | merged and unproven in play | 1 night | padfix merged |
| C05 | **Summoner gate arm** (RISK A2-4: gate "clvl 28 without Teleport", 35 of 40 seeds are a 520 to 690 step walk; D66 B4 leaves 28 unchanged) | data+hash if a knob, else a measured arm row | yes if it adds a knob (U) | Summoner, Sorceress mostly | V run (reach), I (cost) | changes a level gate with no measurement | 1 night + 1 | none; do not change 28 before the arm row reads |
| C06 | **A3-1 drop ClassCouncil3** (class 347 never present in Travincal, 3 min timeout wasted per run; D68 B1, `internal/boss/act3.go:25 :42 :85`) | Go | no (digest) | Mephisto path time | V run (classes) | low: a script that never matches is removed | 0.5 | none |
| C07 | **A3-3 orb: two clicks, then wait for object 386** (RISK A3-3, D68 B5/Q7). The bot loop `SmashOrb` / `StepTravelA2` (`internal/bot/task.go:1013..1025`) was NOT read by D68: first a read-only trace, then fix if wrong | Go | no (digest) | Travincal to Durance, both classes, would BLOCK | V read (game rule), U (bot loop) | if the loop is wrong the Act 3 run stops at the stairs | 0.5 read + 1.5 fix + 0.5 night drill | none; read first |
| C08 | **A3-2 leave after the first Council death** (flail drops from the first death only; D68 B2/Q6) | Go | no (digest) | Mephisto, risk and time | V read (drop), I (benefit) | changes XP and the Cube/second-death drop: the Cube drops from the second death, so check the quest chain still gets it (U) | 1.5 + 1 night | owner question 6 (section 5) |
| C09 | **A3-4 Act 3 hazards**: Hydra source is the Council members, not Mephisto; `SidestepOnMode(6)` fires on Block not on attack 2 (D68 B3, B4, B8) | Go (boss script data) | no (digest) | Mephisto fight | V run (population), D (modes) | fight behaviour changes with no measurement | 2 + 1 night | none |

### 1b. Act 4 (Diablo) and the hop to Act 5

| Id | What (source) | Class | Hash? | Protects | Evid. | Risk if shipped untested | Effort | Depends / conflicts |
|---|---|---|---|---|---|---|---|---|
| C10 | **a4words: swap quest words 26 and 27** in `internal/saves/progress.go:68-69`. D73 settles it: word 26 = Terror's End (Diablo), 27 = Hellforge (V run of game.exe's own record builders and tab functions). The A4P live-check card is no longer a gate (D73 section 0 item 1) | Go (table) | no (A4P S; verify `env -u D2BOT_RUN go run ./cmd/effcfg --app --check`) | Diablo to Act 5 hop, both classes: the hop and the Tyrael row read `terrors_end` Done | V run (D73), V read (tree) | wrong word = the hop waits for a Hellforge the bot cannot finish (RISK A4-2) | 1 (table, tests that read both words, four doc lines and one comment per D73 section 7; `docs/saves.md:32-33` is the doc owner's file) | none; C10 before C11 so the hop reads the right word |
| C11 | **a4portal: click object 566 after Tyrael's talk** (A4P section 2, D73 Q7 to Q10): node `StepInteract(...)`, `objSpecs` row `Harrogath portal` (`objLeave`), `quest.Hops` row. D73: a click is enough, no walk-in fallback needed in the first card | Go | no (digest) | Diablo to Baal: the ONLY way into Act 5 | V run (D73, D72 B1 480 cases), V read (grep: no code clicks 566) | certain stop at Act 4 end if absent | 2 (M card) + 0.5 night live | independent of C10 in code, both before any Act 5 live run |
| C12 | **a4seals: a seal boss is mandatory** (`ErrSealBossAlive`, bounded rounds, clear around before a retry, no last-node fallback; A4P section 3.2, RISK A4-3/A4-5). D73 Q14 to Q18 now PROVE the rule: the three counted kills are exactly Vizier, De Seis, Infector; pack kills do not count | Go | no (digest) | Diablo, both classes | V run (D73 scenarios A to D), V read | certain stop at Diablo if a seal boss survives | 3 (M card) + 1 night | none; A4P card text should drop the "I" hedge on "mandatory boss" (D73 section 0 item 5) |
| C13 | **a4cain: Cain Soulstone and reward lines** (RISK A4-4, A4P card 7) | Go | no (digest) | Hellforge word only; WASTES once C10 lands (hop then reads Diablo's word) | V read (rules), I | none on the Act 5 path | 3 | needs drill U7 (A4P E6, E14); after C10 to C12 |
| C14 | **a4firewall: feed `FireWall` danger to the boss adapter** (RISK A4-6) | Go | no (digest) | Diablo fight | S (Diablo think differs from game.exe in 72 of 3,000) | wastes only | 2 + 1 night | A4P E7, E8 |
| C15 | **Act 4 earned run** (A4P card 9, "run 3"): no Act 4 earned snapshot exists (A4P section 4, grep negative) | run | no | the only run that can read Earned for Diablo | U | none | 1 long night | C10, C11, C12 on main |

### 1c. Act 5 (Baal)

| Id | What (source) | Class | Hash? | Protects | Evid. | Risk if shipped untested | Effort | Depends / conflicts |
|---|---|---|---|---|---|---|---|---|
| C16 | **Summit stairs are object 547** (two clicks, wait ~2 s, credit-gated: Ancients credit, clvl >= (difficulty+1) x 20; D72 B2 CONFIRMED, V run 144 cases). `internal/nav/transitions/act5.json` row 120 to 128 is a plain tile; `quest.ObjToWSK1` has no user | Go (+ nav table) | no by the cfgscope statement; **U** whether `transitions/*.json` is among the 96 hashed files: run `effcfg --app --check` | Baal's whole leg | V run, V read | stairs never open: BLOCKS Baal | 3 + 1 night | needs C11 for a live run |
| C17 | **Baal becomes class 559 and walks to portal 563**; the loop must keep waiting on 559 (D72 B3 CONFIRMED: V run for the think, V read for the walk) | Go | no (digest) | Baal | V run / V read | early portal click ends in `ErrLeftArena` (I: depends on `Hostiles()` filter) | 1.5 | none |
| C18 | **Wave stall rule**: a wave waits while any other living alignment-0 monster is within octagonal distance 63 of Baal, no timeout in the think (D72 B4 CONFIRMED with the exact rule); add a per-wave timeout and sweep; Decrepify handling (D70 B7) | Go | no (digest) | Baal, both classes | V run (rule), S (effect of Decrepify) | stall until the 30 min total | 3 + 1 night | none |
| C19 | **Ancients retry in place and a presence check at kills** (RISK A5-5, D70 B6/B10): the Rite resets in place; credit needs the hero in the room | Go | no (digest) | Baal gate (credit) | S (d2d), U on game.exe for B6; D72 Q6 V run for credit | costly restart model kept; missing credit if the hero is out of the room | 3 + 1 night | C16 |
| C20 | **D70 differentials D1 to D4 under the emulator** (RISK A5-7: nothing in D70 was V run; D72 has since verified B1 to B4 only) | docs / tools/emu | no | remaining Act 5 rows | S | n/a | 2 (offline) | none |

### 1d. Cross-cutting: skill cap, opener, Andariel arms

| Id | What (source) | Class | Hash? | Protects | Evid. | Risk if shipped untested | Effort | Depends / conflicts |
|---|---|---|---|---|---|---|---|---|
| C21 | **Enforce the per-skill cap** (game.exe: `clvl >= reqlevel + points held`, 2,169 cases, d2d agrees, 0 mismatches; our bot says "no cap": 378 differ; D71 section 0, 4). Code in `skilltree.go:165`, `legal.go:117`, `agency/validate.go:56`, `points_test.go:150`, `docs/points.md:34`, `legit/budget.go:101` (D71 B1 to B7) | Go | no (digest) | every class's early levelling; Andariel both classes | V run (rule and counts), U (effect on a play-through) | with the rule enforced the leveler may sit on refused points; today a refused point stalls silently (D71 B7) | 3 | C22 must go in the same release (otherwise 12 tables spend illegal rows) |
| C22 | **Reorder the 12 of 71 plan tables that break the cap** (D71 section 6): amazon_javelin_normal30, amazon_multishot_endgame90, assassin_fireblast_normal30, assassin_sentry_endgame90, barbarian_frenzy_guide, druid_fire_guide, druid_tornado_endgame90, necromancer_poison_nova_sme, paladin_hammerdin_endgame90, paladin_hammerdin_guide, paladin_hammerdin_zeal_endgame90, **sorceress_normal30_atk** (Fire Ball 10 vs 9 at clvl 20); remove their lines from `internal/buildlint/allowlist.json`. RISK X1: which tables are the shipped defaults for Paladin/Sorceress is U; G1R section 8: the G1 Sorceress row uses `sololeveling_sorceress_leveling`, not `sorceress_normal30_atk` | data+hash | **yes** (plandata tables hash, PLAN section 2); new value not predicted, recompute U | Andariel Paladin and Sorceress (if on the default path), all classes | V run (rule), U (default path, spend-later effect) | changes the points order of shipped builds, so any hash-bound evidence goes stale | 3 (tool-assisted, per D71 `tools/emu/sk71_tables.py`) + G1 rerun | C21; the lint B8 already merged, so the allowlist shrink is the proof (lint-only check) |
| C23 | **opener1**: Sorceress classDefault to Fire Bolt table; no merc gold farm without a hire reader (RISK X3; PLAN sections 1, 2; branch 76d1cad8a) | data+hash + Go | **yes**, `4a71d1a0e2b3` alone (S, card TASK-27532, HELD V per effcfg on prep018) | first hour of every new Sorceress; G1 Sorceress rows only if the default path is used (G1R section 8: row uses `-b`, not the default) | S (card), U (not re-run) | cold table for a new Sorceress; 43 min of useless farming (V soak 2026-12-09, PLAN) | 1 (rebase, resolve gates.json hash line) | conflict `release/gates.json`; hash stacks with C22 (recompute) |
| C24 | **andyarms**: dark knobs `boss.minionless`, `boss.thinkKite`, `boss.poisonDerive` (default 0), five paired arm rows (PLAN section 1) | data+hash (knob list) | **yes**, `31f25e7f3dc8` alone (S, HELD); both opener1+andyarms `daf961fc6551` (stale: recompute) | Andariel per class, only IF a night reads an arm better; dark = no player change | S | none while dark | 1 (regenerate `setup-banked.tsv`) + a night to read arms | hold until G1 reads (G1R section 7: a miss is where the arms matter); conflict golden file |
| C25 | **durielrow**: Duriel rows from decomp58c (Holy Freeze 42/42/44 slow) and decomp59 (Smite stun 45/60/80 frames), `enabled:false` (3448d9966) | data (internal/boss/encounters.json) | U (card says data text; whether `encounters.json` is hashed was not checked) | Duriel, not in the shipped set | V run (decomp58c/59) | none: disabled | 0 | merges clean; script has no stun handling yet |
| C26 | **Boss and bot findings from decomp60 to 64** (PLAN section 4): Radament level floors below his spawn level 19/52/86 and a wrong comment (D63 B1/B3); Duriel no resists, ColdAura radius, Tyrael in the lair (D64 B1 to B6); Summoner B2/B3 now covered by padfix | Go + data | U | Radament, Duriel (Duriel not in the shipped set) | V run (stats equal d2d 66 of 66 for Duriel) | low | 3 for Radament, Duriel deferred | owner question 7 |

### 1e. Other classes (outside the Paladin and Sorceress gates)

None has an earned run (CA-x). Each is one card per class when the owner scopes it.

| Id | What (source) | Class | Hash? | Protects | Evid. | Effort | Depends |
|---|---|---|---|---|---|---|---|
| C27 | **Amazon**: ammo supply line (quiver lost in 6 of 24 runs, never re-bought, `internal/supply/priority.go:14`), skill cap tables (C22), immunity workaround table, three default-build places not tied (CA-amazon summary 1 to 4) | Go + data+hash | yes (tables) | Andariel Amazon (2 of 8 at clvl 18, 3 of 8 at clvl 22, CHEATED setup, S) | V (audit), S (probes) | 6 | C22 |
| C28 | **Assassin**: `Fire Blast` / `Dragon Flight` name bug disables the fire-immune workaround; both default tables break the cap; trap planner only ever run on a CHEATED hero (CA-assassin section 0) | Go + data+hash | yes | Assassin Andariel | V | 5 | C22 |
| C29 | **Barbarian**: Frenzy needs a melee off-hand weapon and the kit has a shield; `main_attack` applies only to the Amazon (`gearcheck.go:95`); Berserk listed under Fire; no row in `actgates.json` (CA-barbarian summary 1 to 4) | Go + data+hash | yes | Barbarian Andariel (2 of 8, 1 of 7, S) | V | 6 | C22 |
| C30 | **Druid**: default is pure fire with no Energy/defence/summon; `proven.json` has no Druid row though a skill proof cast Firestorm 1117 times (CHEATED); generic caster gate clvl 18 UNSURE (CA-druid summary 2 to 5) | data+hash | yes | Druid | V | 4 | C22 |
| C31 | **Necromancer**: default table obeys the cap; `necromancer_poison_nova_sme` breaks it (in C22); data name drift (`Skeleton`/`Golem`, `FireGolem`/`Fire Golem`, `BloodGolem`); summon caps U (CA-necromancer summary 2 to 6) | data+hash | yes | Necromancer | V | 3 | C22 |
| C32 | **Lint residue** (RISK X2): B5/B8/B9/B10 are merged; still open: catalogue default vs Go maps (`gear.DefaultBuild`, `endgameBuild`) parity rule | lint | no | all classes | V (mutation tests in four audits) | 1 | none |

### 1f. Docs, drills and release hygiene

| Id | What (source) | Class | Hash? | Effort | Notes |
|---|---|---|---|---|---|
| C33 | Doc and comment sweep: Go East row word (done by hopwords), `docs/saves.md:32-33` word names, D73 consumer list, `docs/act5.md` stale banner row (D72/D70 B11), Act 3 boss notes naming Mephisto for hydras (D68 B3) | docs | no | 1 | after C10 |
| C34 | Live re-evidence list for merged but unwatched items: act34auto, act3town, act3portal, parked hint, stat35, placerwire, dashboard-beats-automation (PLAN section 4) | run | no | 1 night | part of every release night |
| C35 | Release plumbing: version, `release/release.json`, `config_hash` bump in the commit that changes the config (release/gates.json), draft to `0.1.8.md`, G5 update drill (never run between two published releases) | docs/release | n/a | 2 | PLAN section 5 |
| C36 | GLOSS: roughly 20 term proposals; the owner or a grill session applies them (AGENTS.md) | docs | no | owner | decision 8 |

## 2. Recommended order (3 tiers)

**Tier A: unblocks an earned run for Paladin and Sorceress, in play order (all V run or V read of game.exe, all offline-codable).** Order by where the earned run first stops.

1. **C21 + C22 skill cap (X1)**: earliest bite (clvl 15 to 20, Act 1 to 2). The rule is V run; the Paladin hammerdin/zeal tables and `sorceress_normal30_atk` break it. Cost: it moves the hash, so do it before G1 reruns and bundle it with the other hash-moving rows (group 2).
2. **C01 hoprowfix** (hard stop for the town-at-kill edge; fix built, held), then **C02/C03 drills**.
3. **C07 orb read first**, then fix (may BLOCK Travincal; unconfirmed, a read-only trace settles it before any run).
4. **C10 a4words, C11 a4portal, C12 a4seals** (certain stops for the Act 4 end, Diablo and Act 5 entry; D73 closed the open questions: no live check gate, click is enough, rule exact).
5. **C16 Summit stairs, C17 Baal 559, C18 wave stall** (Baal's leg; D72 CONFIRMED each).
6. C04 padfix live proof, C06 Council3 removal.

**Tier B: fidelity and strength (waste time or risk, no certain stop).** C23 opener1, C24 andyarms (only if G1 misses), C08/C09 Council and Act 3 hazards, C05 Summoner gate arm, C13 Cain, C14 fire-wall feed, C19 Ancients presence, C20 D70 differentials, C26 Radament, C32 lint residue, C34 live re-evidence.

**Tier C: other classes and parked data.** C27 to C31 (one class per card, each behind C22), C25 durielrow (disabled data), C36 glossary.

## 3. Proposed batching: at most four release-sized groups

Every group moves the shipped-closure digest (any Go or shipped-data change does, PLAN section 2); only groups 2 to 4 can move the config hash. "Evidence set" = the gate runs that cover the group in one go.

| Group | Contents | Config hash | Digest | One evidence set |
|---|---|---|---|---|
| **G-1 hop and boss path, Go only** | C01, C06, C07 (+ its fix), C10, C11, C12, C16, C17, C18, C33 | **unchanged `bfaf8094fdc6`** if `env -u D2BOT_RUN go run ./cmd/effcfg --app --check` still prints it (S per A4P section 1; U for `nav/transitions/act5.json` and questboard files, check on the branch) | changes (Go files) | PLAN option 1: bind by diff to 1767faa24, G5 update drill 0.1.7 to 0.1.8, G6, G8; plus the night drills C02, C03, C04 and the live rows `act4.hop`, `act5.stairs`, Act 4 mechanics runs 1 and 2 (A4P section 4). G1 evidence stays bound to the hash but the Andariel hop code changed (C01), so say so in the bind note |
| **G-2 hash-moving data** | C21, C22, C23 (opener1), C32 | **changes**: opener1 alone `4a71d1a0e2b3` (S); the cap tables change the tables hash too; the stacked value must be recomputed on the branch (U: HELD's `daf961fc6551` assumed andyarms and no cap fix) | changes | PLAN section 3 in full: G1 both classes (10 seeds each, 8 of 10, shipping engine), G2 Linux 8 h soak, G3 Mac 8 h soak, G4 Windows 30 min, G5 update drill, `config_hash` bump in the same commit |
| **G-3 boss fidelity** | C08, C09, C05, C13, C14, C19, C20, C26 (+ C24 andyarms only if G1 missed) | changes only if a card adds a knob or touches plandata (andyarms: `31f25e7f3dc8` alone) | changes | Andariel rows rerun if C24 ships (control and arm on the same seeds, PLAN section 3); Act 3/4 boss changes need their own measured nights (RISK cost column, U) |
| **G-4 other classes** | C27 to C31 and C25 | changes (tables) | changes | per class: its Andariel row on fresh seeds, never CHEATED; `actgates.json` rows for Amazon and Barbarian first (CA-amazon, CA-barbarian: none exist) |

Why this split: G-1 is the only group that can ship without re-running G1 to G4 (hash unchanged, PLAN option 1) and it holds the certain stops. G-2 is held together because every row in it invalidates hash-bound evidence, so the G1 to G5 set is paid once. G-3 and G-4 are optional and per-night measurable. If the owner wants one release only, G-1 plus G-2 is "0.1.8" and G-3/G-4 follow as 0.1.9 (decision 2).

Conflicts to resolve in order (V read, `git merge-tree` today): hoprowfix with hopwords in `dialog.go` (text only), opener1 with main in `release/gates.json` (`config_hash`: take the recomputed value last, after every other hash-moving row), andyarms golden `setup-banked.tsv` (regenerate, do not hand-merge).

## 4. What is NOT on the board (and why)

- Sand Raider Fire Hit (decomp61, 61b to 61d): upstream draft only; nothing is posted without the owner (AGENTS.md).
- Holy Freeze PR candidate: refuted, owner decision 2026-12-10 (PLAN section 4).
- Cosmetic rows with no fix needed: RISK A2-5, A2-7, A4-8, A5-6, A4-7 (U until a run shows it), decomp72 B9, B11.
- decomp74: branch exists with no content at the time of reading.

## 5. Decisions the owner must make (question for each)

1. **Skill cap rollout (C21 + C22)**: enforce the rule exactly as game.exe does and reorder the 12 tables (changes every affected build's point order and the hash), or only lint-gate them? And which table is each class's shipped default (RISK X1, U)?
2. **One release or two**: is 0.1.8 = G-1 only (hash unchanged, cheap evidence), with G-2 to G-4 as 0.1.9, or G-1 + G-2 together (G1 to G5 rerun on a new hash)?
3. **opener1 (C23)**: ship with G-2 (PLAN recommendation, "my read", not a decision)? And accept the G1 Sorceress row `level.fresh-andariel-sorc-b` using `-b` (sololeveling table) as "the shipped config" (G1R section 8, U)?
4. **andyarms (C24) and durielrow (C25)**: keep on hold until a night reads the arms (PLAN recommendation), or release dark now?
5. **Label the 8-of-10 rule counts** (G1R section 2: Earned versus strict Verified; the judge counts Earned) and the fallback if a class reads 7 of 10 (G1R section 7: no recorded fallback). This governs whether any G-1 evidence is enough for a stable.
6. **Council (C08)**: leave after the first death (flail only; less risk, less XP and a different Cube timing) or keep killing all three?
7. **Scope of the boss-fidelity group**: Radament and Duriel items (C26) are outside the shipped feature set ("Duriel is not in the shipped set", PLAN section 4); fund them in 0.1.8 or park?
8. **Glossary proposals (C36, GLOSS)**: accept, edit or reject; agents may not edit `GLOSSARY.md`.
9. **Other classes (C27 to C31)**: which class is next, and is an Amazon/Barbarian `actgates.json` row an owner decision (CA-amazon, CA-barbarian)?
10. **Act 4 live proof**: the mechanics runs 1 and 2 use CHEATED throwaway heroes (A4P section 4); accept them as mechanics-only proof, with the earned Act 4 run (C15) as the only gate-grade run?

## 6. What I could not confirm (U)

- Every effort number and night count: my estimates, the sources give none (RISK says the same of its costs).
- Whether `internal/nav/transitions/*.json`, `data/questboard/*.json` and `internal/boss/encounters.json` are among the 96 hashed files: not run (no Go toolchain run, docs only). Rows C11, C16, C25 carry the check.
- The stacked hash of C21 + C22 + C23: HELD's `daf961fc6551` is the opener1+andyarms value and predates the cap rows.
- Whether any of C01, C10 to C12 are already in a branch not listed here: I read branch tips for opener1, andyarms, durielrow, hoprowfix, decomp73 and decomp74 only.
- decomp73 is read from its branch, not main: its `merged` status was not checked.
