# Prebrief for grill 0006: idle versus play balance (how much is automatic, how much is the player's)

status: ready (not yet grilled). Written 2026-12-09 for the interviewee (the user) and the grilling model; the user chose the topic on 2026-12-09. How the session runs: [../../process/grill-workflow.md](../../process/grill-workflow.md), mechanism [../../process/grill-agent.md](../../process/grill-agent.md). Start with `tools/grill.sh 0006 idle-vs-play-balance`. Tags: V = read in a repo file or doc (path given), S = secondary (a run record, a veteran or outside claim), U = unverified, judgement or from memory, D = a decision of the user (source and date given; the user's private notes are named `memory:<file>` and are not in the repo). Classic 1.14d; no D2R facts used.

## 1. The decision in one sentence

How much of d.idle plays itself and how much is the player's call: where the hero acts alone, where it stops and asks (the Needs-you flow), what is an order or tap versus a default, and what the 1.0 promise about player agency is.

This is ONE decision (the agency contract of the product). Hardcore, Windows, cloud and the questions system found on the way go under "Parked" (section 10).

## 2. Sources to read first

- [docs/decisions.md](../../decisions.md) block "Current truth" (wins over older text) and its 2026-12-08 lines (the app ships with engine flags on, the d.idle mode default, the class default plan).
- [ADR 0016](../../adr/0016-automation-ladder.md) (the automation ladder, accepted 2026-11-05), [ADR 0017](../../adr/0017-direction-fun-first-2026-11-07.md) (fun first, idle game), [ADR 0018](../../adr/0018-fun-loop-expedition-ledger-2026-11-07.md) (the loop, policy sheet, return screen), [ADR 0019](../../adr/0019-pacts-and-unlocks-2026-11-07.md) (pacts, unlocks), [ADR 0034](../../adr/0034-no-live-questions.md) (no live questions; the closest thing to an agency contract today), [ADR 0030](../../adr/0030-operator-quest-control.md) (quest verbs, try-anyway).
- [docs/releases/0.1.6.md](../../releases/0.1.6.md) (the draft notes of what the app does by itself) and `release/features.json` (V, on main: the list of default-on features).
- `internal/apppreset/apppreset.go` (`DIdleTuning`, the knobs the packaged app turns on) and `cmd/d2bot/ladder.go` lines 631 to 665 (how it is laid under the player preset).
- [docs/gear-policy.md](../../gear-policy.md), [docs/policy-sheet.md](../../policy-sheet.md), [docs/questboard.md](../../questboard.md) (Modes, Auto-start and away), [docs/return-screen.md](../../return-screen.md), [docs/unlock-ladder.md](../../unlock-ladder.md), [docs/standalone-quickstart.md](../../standalone-quickstart.md) (the player guide; partly stale, see 5).
- Evidence: [linux-soak-0.1.6-2026-12-09](../../probes/linux-soak-0.1.6-2026-12-09.md), [mac-soak-0.1.5-final-2026-12-08](../../probes/mac-soak-0.1.5-final-2026-12-08.md), [sorc-earned-2026-12-07](../../probes/sorc-earned-2026-12-07.md), [fresh-start-pace](../../fresh-start-pace.md).
- User notes (not in the repo, `~/.claude/memory/`): `friction-free-is-earned`, `d2-endgame-twist-reveals`, `d2-questions-system-parked`, `d2-default-to-game-behaviour`, `d2-standalone-priority`, `d2-solid-build-definition` (the last holds the 2026-12-02 to 2026-12-05 owner calls cited below).

## 3. What is automatic today and what still needs the player

### 3.1 Automatic in the packaged app (0.1.6 draft, V unless marked)

The app lays `DIdleTuning` under the player preset (V `internal/apppreset/apppreset.go:30-62`, `cmd/d2bot/ladder.go:638-665`); the same list is `release/features.json` (V). Measured, gate and lab runs keep the code defaults (V ladder.go comment).

| class of work | automatic now | knob (value) | where it is stated |
|---|---|---|---|
| Gear | equip, swap, buy, fill empty slots, rated by the resist-capped score | `resource.gearDecisions` (1), `leveler.gearScore` (1) | V apppreset.go (comment: "the bot decides gear"); features.json `gear-decisions` |
| Points | stat and skill points from the plan table; a hero with no plan gets the class default plan | `resource.pointsDecisions` (1) | V apppreset.go; docs/autoalloc.md; D 2026-12-08 (decisions.md line 198) |
| Quests | the safe Act 1 quests start by themselves: Den of Evil, Blood Raven (brings the free Rogue), Cain, Countess, Andariel when the board reads safe; gap 10 min, cap 24 starts per day | `quests.board` (1), `quests.autoAll` (1), `quests.autoGapMin` (10), `quests.autoDayCap` (24) | V apppreset.go; docs/knobs.md line 611; release notes "Unattended progress" |
| Merc | the free Act 1 Rogue comes with the Blood Raven quest (no separate hire step) | via `quests.autoAll` | V release notes |
| Respec | the Plan page's plan switch spends the free Akara respec token (on a player tap); the paid gold half stays closed | `respec.planSwitch` (1) | V apppreset.go; decisions.md line 192 |
| Vault gold | Reveal, Identify all, shop, instant Sell and Sell all exist, but gold is spent only on the player's order (nothing is bought behind the player's back) | `loot.vaultRevealGold` (1), `loot.vaultEquip` (1), `loot.vaultSellPrompt` (1) | V release notes "Gold features"; ADR 0029 |
| Advice | Return screen advice lines (lines only, never moves an item) | `items.advisor` (1) | V apppreset.go |
| Mode | d.idle mode: Marks bank, ladder runewords | `items.ladderRunewords` (1) | V ADR 0024; D 2026-12-08 |
| Always automatic (not new) | fights, potions, town chores (repair, restock, sell junk, identify per the policy sheet), retreat, chicken, town portal, death handling, corpse run | policy sheet and combat defaults | V docs/policy-sheet.md, ADR 0034 item 2 |

The notes list what is left OFF on purpose: boss retreat lever, every route, combat and gate knob, anything that writes game memory (V release notes). `update_check` is off by default (a privacy choice, not an agency one).

### 3.2 What still needs the player (V)

- **Needs-you rows.** Only two decision points still make a Needs-you row: `t1.quest.imbue` and `t1.quest.cain` (the quest choices the owner keeps as player taps; V `internal/watch/glance_questions.go:14-19`). Everything else (repair, restock, retreat, potions, town trips, gambling, identify, every learn-a-rule confirm) is answered by the policy row or the call site's default (V same file; ADR 0034 items 1 to 2).
- **Return screen.** At the end of an objective (an act done, a difficulty hop, a retire) the hero farms safely and asks on the return screen with a default that applies meanwhile (V ADR 0034 item 2). Zone proposals (the hero proposes the next zone and waits) still exist and are "the next thing to align" (V ADR 0034 Consequences; ADR 0018 item 3).
- **Orders, taps, switches the player owns** (V `internal/watch/web/nav.json`, docs): quest board Start, Stop, Hand in, Try anyway (owner override, one chunk, ADR 0030), the three modes Train, Idle and Farm (Idle parks the hero in town: V docs/questboard.md Modes); Pause and Cancel; the Plan page (pick a plan, Auto-spend on or paused, respec); the Gear page and the Vault (equip orders, sell, pins, reveal and identify paid in gold, Ether); the six-row policy sheet (V ADR 0034 item 5, docs/policy-sheet.md); Settings (update check, setup wizard); Characters (new hero, class); Hall of Fame; the Return screen.
- **Soft rules** the hero obeys: it never equips an item the player equipped (V docs/standalone-quickstart.md line 15: "the bot leaves gear you equipped alone"; U that 0.1.6 code still honours that once `gearDecisions` is 1, to be checked in the grill by a subagent), and irreversible choices default to doing nothing (V ADR 0016 item 11).

### 3.3 The dashboard pages and what each lets the player do (V `internal/watch/web/nav.json`)

| page | what the player does there |
|---|---|
| Live (`/watch`) | watch; the quest strip tile (Start, Stop, Hand in, mode Train/Idle/Farm); the next-unlock chip; Needs-you rows; Pause |
| Gear (`/watch/inventory`) | equip, swap, sell, discard; sets; merc gear (equip orders by the player) |
| Skills: Plan (`/watch/points`), Tree, Fighting (`/watch/loadout`) | pick a vetted plan, Auto-spend switch, respec, loadout words; the Fighting page is the combat profile |
| Vault (`/watch/vault`) | keep, equip, sell, Reveal, Identify (gold paid, on order), pins |
| More: Characters, Return, Hall, Policy, Settings, Help | new hero (class), what happened while away, the chores policy sheet, update switch, onboarding |

## 4. Evidence that the defaults matter

All numbers recomputed from the run's own files by the record's author (V in each record); none is a Verified (measured, uncheated) gate number.

| run | defaults | result | source |
|---|---|---|---|
| Mac soak, signed 0.1.5, 8 h real time, 1x | no plan chosen, points not spent, gear and quests left to the player | plumbing PASS (no crash, bounded memory, one death); progression NOT shown: clvl 10 at 6 h 23 min, no further level in the last 119 min; about 352 kills per hour; hero stayed at 49 life in level 1 to 4 fields | V mac-soak-0.1.5-final (criteria 2, "Things to know") |
| Linux soak, bundle 0.1.6-soak, 8 h 04 min real time, default plan | points spent from the plan (70 auto-alloc lines), gear and quests NOT automatic (player-gated), no merc | clvl 13 at 414 min and no 14 in the last 69 min plus; 4,039 kills, 0 deaths, 111 d2d relaunches (61 chickens); defence 6, one worn item, no merc, about 27 gold | V linux-soak-0.1.6-2026-12-09 (sections 1 to 3); release notes "Unattended progress" |
| Same run, pace by level | | clvl 5 at 46 min, 8 at 153 min (2 h 33 min), 10 at 235 min, 12 at 323 min, 13 at 414 min | V same record, level-up table |
| Today's soak (the user's "clvl 8 at 3 h, slow") | | I found no record newer than the Linux table; the nearest figure is clvl 8 at 153 min above. If a newer run exists, the grill should ask for its path. | U |
| Earned Sorceress to Andariel, 4 seeds, board taps scripted, `gearDecisions` and `pointsDecisions` on, setup writes none | the lab "earned" arm | clvl 13 to 16 after 340 to 780 game minutes, 0 of 4 Andariel kills; blockers were nav and kit bugs, not agency | V sorc-earned-2026-12-07 |
| Stated in the player guide | n/a | "a hero that plays 60 minutes from scratch is around clvl 7" (marked UNVERIFIED there); the soak says clvl 5 at 46 min, about 6 at 77 min | S docs/standalone-quickstart.md line 23 versus the soak table |
| First-hour tester run (2026-11-07) | recovery loop, no unlocks | clvl 3 after the first real-time hour until the pace fix | V docs/fresh-start-pace.md |

Reading (judgement, U): with the player gates closed the hero plateaus, because nobody taps; with gear, points and quests automatic the lab rows reach clvl 13 to 16 but the product has no played 8 h run of the new defaults yet ("Check to run before the cut: Linux 8 hour soak with this bundle", V release notes). The question for the grill is therefore not "does automation raise pace" (it does) but "who is allowed to be the one who is not paying attention, and what does that cost them".

## 5. The standing principles (what the user and the ADRs already said)

| date | source | what it says | tag |
|---|---|---|---|
| 2026-11-05 | ADR 0016 | automation is the progression: T0 to T5, unlocked by learning from the player's answers and by sacrifice; the player never controls the hero directly (no click-to-move, no casting), only orders and answers; irreversible choices default to doing nothing | D, V |
| 2026-11-07 | ADR 0017 | d.idle is an idle game: questions queue for the player's return with sensible defaults; find the fun first | D, V |
| 2026-11-07 | ADR 0018 | the loop is the Expedition Ledger; session shape "away for hours, then a 5 to 20 minute return"; one policy sheet, suboptimal choices allowed; the hero proposes the next zone and waits, no auto-advance | D, V |
| 2026-11-10 | docs/gear-policy.md | "Fully player-only": the bot never makes equipment decisions; Gear Sets may come later as an unlockable feature | D, V |
| 2026-11-29 | memory:friction-free-is-earned | "we shouldnt be striving to make their life friction free. Friction free is earned." A stall at a player choice is acceptable; automation (auto-advance, cube recipes, finer filters) is earned by meta unlocks; default new conveniences OFF and offer them as unlocks | D |
| 2026-11-28 | memory:d2-endgame-twist-reveals | vanilla is the baseline; the endgame is progression beyond vanilla via unlocks and twist reveals | D |
| 2026-11-29 | memory:d2-default-to-game-behaviour | when unclear, do what the original game does | D |
| 2026-11-30 | memory:d2-questions-system-parked | the questions system (TASK-19, 108, 115, late answers, onboarding animation) is parked; never pull, rank or wireframe it | D |
| 2026-12-02 | memory:d2-solid-build-definition | act bosses follow the quest toggle: the bot does NOT ask and there is no separate boss unlock; readiness comes from build data | D |
| 2026-12-03 | same | the bot may equip gear only once an automation UNLOCK allows it, "a much later unlock"; until then it never equips or manages gear on its own, the earned-run torso-gate stall is "by design for a real player"; do not build an equip step unprompted | D |
| 2026-12-03 | same (UX answers) | one-line pitch plus a next-unlock chip (Q2); notifications and tray default ON | D |
| 2026-12-05 | ADR 0034 | the hero asks nothing while it plays and never waits on a tactical or chore decision; "automation is still the progression: it is earned through unlocks, not taught through answers"; picking a vetted plan turns Auto-spend on; the policy sheet is six rows of at most three options plus one risk dial; fights and chores never wait, objective ends ask on the return screen; this "overrides the 2026-11-29 rule that a stall at a player choice is fine, for objective ends only" | D, V |
| 2026-12-08 | decisions.md lines 198 to 199; code comment in ladder.go | no plan chosen means the class default plan; the packaged app ships engine flags on; "no advertised feature ships off in the app" (user rule 2026-12-08, V `cmd/d2bot/ladder.go:644`) | D, V |
| 2026-12-08 | apppreset.go comment, card appprog | an unattended hero progresses "like the earned rows": the bot decides gear, spends points, the quest board starts quests itself | D, V |
| 2026-12-09 | the user, reported in this brief; no ADR or decisions.md line found on main | "every default ON in the packaged app" (so the app hero buys gear, hires the merc and runs quests by itself) | D (from the brief), U in repo |

## 6. THE TENSION, stated plainly

Two rulings stand next to each other and cannot both be the whole truth.

- **Earned (2026-11-29 to 2026-12-03, still the written ADR 0034 item 1 and 3 text):** convenience and automation are earned through unlocks; "a stall at a player choice is acceptable"; the bot equips gear only after a much later automation unlock; the default is manual.
- **On by default (2026-12-08 and 2026-12-09):** every default ON in the packaged app, no advertised feature ships off, the app hero equips, buys, hires and quests by itself from minute one (V apppreset.go; features.json; release notes).

Where they CONFLICT (V):
1. Gear. 2026-12-03 says no equipping until an unlock; the 0.1.6 preset sets `resource.gearDecisions` 1 and `leveler.gearScore` 1 from the first minute. docs/gear-policy.md still says "Fully player-only" and `docs/standalone-quickstart.md` still tells the player "you make the choices: what to wear". Docs and code disagree today.
2. Quests. ADR 0034 and 0018 keep objective ends (an act done, a difficulty hop) as asks; the preset auto-starts the Act 1 chain including the Andariel boss quest when "the board reads safe". That agrees with the 2026-12-02 call (bosses follow the quest toggle, no ask) but not with "a stall at a player choice is fine".
3. The ladder itself. ADR 0016's tiers are unlocks (T0 to T5). If every automation is on in minute one, the ladder has no steps to climb in the early game; what is left to earn is later (twist reveals, late unlocks).

Where they DO NOT conflict (V or reasoned):
- Paid or irreversible actions still wait for the player: the Vault gold actions run only on an explicit order (ADR 0029), irreversible choices default to doing nothing (ADR 0016 item 11), the plan switch spends the respec only on a tap.
- ADR 0034 item 4 already moved the hook from "taught through answers" to "earned through unlocks"; the on-by-default preset is not forbidden by item 1 if the unlocks it describes are the LATER ones (twist reveals, extra recipes, finer loot words, Hall, pacts), not the basics of a first hour.
- A per-feature switch in Settings plus the Idle mode and Cancel are controls, not questions: they cost no stall.
- The 2026-12-03 gear rule is about a hero that wears "literal starting gear" until unlocked; a middle path (the app equips only at the first town visit of an act or when a slot is empty) is not ruled on.

Possible readings (the grill picks, section 7 Q4):
- R1: defaults on for the first hour, automation levels earned later (a "starter assist" that fades or is replaced by earned finer control).
- R2: everything on forever; the earned layer is power and twists, never convenience.
- R3: everything on, but each automation is a visible, one-tap switch the player can turn off (control surface instead of unlocks).
- R4: back to earned: the app defaults to the safe subset and unlocks the rest by playtime.

## 7. The key questions the grill must settle (each with options)

Recommended answers are withheld (section 13).

1. **The contract sentence.** Which sentence is the 1.0 promise? Options: (a) "d.idle plays itself; you steer"; (b) "d.idle plays itself only after you earn each automation"; (c) "you play, the hero helps"; (d) "the hero plays itself and tells you afterwards". Probe: which of the 2026-11-29 and 2026-12-09 rulings do you keep as the headline, and which becomes the exception?
2. **Where the hero never waits, and where it may.** List the cases: fights, chores, gear, points, quests, act bosses, difficulty hop, next zone, retire, a new act. Options per case: never waits (default and go), waits with a default that applies meanwhile (ADR 0034 item 2), waits for a player tap (true stall). Probe: is the act-end ask on the return screen the only stall allowed? Is "the hero stops at the Nightmare door" still true?
3. **What counts as a tap or an order versus a default.** Is gear (equip, buy) a default or an order? Gold-spending actions (Reveal, Identify, Sell all) stay orders by ADR 0029; do shop purchases (potions, gear) become defaults paid from the hero's own purse? Options: gold and Marks spending always an order; gold spending a default up to a budget set in Settings; spending a default but with an undo window.
4. **Defaults on, earned later, or switches.** Options R1 to R4 of section 6, per feature class. Probe: which unlock does the next-unlock chip show on day one if everything basic is on? What is the first thing a player earns?
5. **What the player can break or choose.** Builds and plans (vetted lists only, ADR 0034 item 1), respec (free token only), hardcore (off in the setup page), pacts, suboptimal policy choices allowed (ADR 0018 item 4). Options: only vetted choices; vetted plus a risk dial; free choice with a "your call" flag. Probe: can the player make the hero die on purpose, and is that fun or a support burden?
6. **Session shape.** Away for hours then a 5 to 20 minute return (ADR 0018 item 5): does the 1.0 promise name a session length and an offline-progress rule (the hero plays while the PC is on; there is no catch-up while it is off)? Options: no pacing promise; a target (for example clvl N after 8 h unattended); a pacing floor and ceiling. Probe: the Linux soak did 13 levels in 8 h on the old defaults; is that the right order of magnitude?
7. **Notification cadence.** When does the hero tap you on the shoulder (tray, browser alert, Needs-you count)? Options: death, act end and stuck only; plus level-ups and uniques; a quiet default with a digest on return. Probe: ADR 0034 says the first ten minutes carry no cards; what is the only thing that may interrupt them?
8. **Who wins in docs.** The 2026-12-09 ruling is not yet in decisions.md or an ADR. Do you want a new ADR that amends ADR 0034 item 1 and replaces gear-policy.md, or only a decisions.md line and a quickstart edit? (The grill writes the ADR draft only; you flip it to accepted.)

## 8. Candidate design axes (table)

A. Automation level per feature class. Values: Off (player does it), Order (a tap starts it), Default+Switch (on, one switch to stop it), Earned (on after an unlock), Auto (always on, no switch).

| feature class | today (0.1.6 draft, V) | ADR text | user's rulings | open |
|---|---|---|---|---|
| Grinding (fights, areas, relaunch) | Auto | Auto | n/a | none |
| Gear (equip, swap, buy) | Default (preset), no per-feature switch in Settings (U) | gear-policy: Off; 0034 item 6: no better-or-worse line | 2026-12-03 Earned; 2026-12-09 on | Q4 |
| Points and respec | Default+Switch (Auto-spend per hero); respec on a tap | 0034 item 3 | 2026-12-08 default plan | low |
| Quests | Default (autoAll), Cancel and Idle stop it | 0030, 0018 item 3 | 2026-12-02 no ask for bosses | Q2 |
| Town chores | Auto with six policy rows | 0018 item 4, 0034 item 5 | n/a | rows' options |
| Vault gold spending | Order | ADR 0029 | n/a | Q3 |
| Boss fights | Default (quest board "safe" gate) | n/a | 2026-12-02: no ask, staging is data | Q2 |
| Death handling | Auto (corpse run, chicken); softcore only | ADR 0035 | n/a | hardcore parked |

B. Control surface. Where the player says "not this": Needs-you row (a question that waits), Settings (switch per feature), Policy sheet (six rows), unlocks (earned), the Idle mode and Cancel (stop, no question). Today: two Needs-you points, one policy sheet, Idle and Cancel, no per-automation Settings page (U: grep found none).

C. Session shape. Away time, return screen, notification cadence, offline progress (none while the PC is off, U), pace target (open), "watch the hero live" as a second shape (ADR 0016 rank 2).

D. What the player can break or choose. Class and plan (vetted), respec (token), policy sheet suboptimal values allowed, hardcore (off), pacts (opt-in challenge rules, ADR 0019), Try anyway (owner or sandbox).

## 9. Comparable products and prior art (a few lines)

- Bots: Kolbot, SoloPlay and SoloLeveling (public Diablo II botting frameworks) are prior art for progression and gates; the user's 2026-12-08 rule is "follow proven prior art until a measured failure in our own lab proves a gate wrong; Kolbot-family code is GPL-3, ideas only, no code" (D, V decisions.md line 195). They automate everything (the player is the operator); they have no "earned" layer. U for specifics here: not re-read in this brief.
- Idle and incremental games (U, from general knowledge, not fetched): automation is typically the reward (Cookie Clicker's cursors and auto-clickers, Progress Quest's pure watching, Melvor's offline progress and unlocks), so "automation earned by progression" is the genre's grain; "all on at minute one" is closer to Progress Quest, which is intentionally a no-agency toy. Exact claims for the grill to check if they matter.
- Diablo II itself (S, veteran estimate, U): a human in the first hour plays all of the chores by hand (clvl about 12 to 20 with a rush or a good route; the player guide says "about 7 for the bot", U). The d2lod bot does the chores; the question is which of a human's decisions you want to keep as the game.
- Vanilla default rule: "when unclear, do what the original game does" (D, memory:d2-default-to-game-behaviour): in the original, nothing equips or buys for you.

## 10. Parked (found on the way, NOT decided here)

- Hardcore mode variables (mode-keyed data rows allowed by ADR 0035; the setup page has it off; revisit only with a row where the old rules die, V decisions.md line 197).
- Windows (unsigned through 0.x, decide at the first non-rc release; V memory:d2-solid-build-definition) and the Windows tray and autostart checks.
- Cloud (a hosted or phone-only play mode; not in scope of 1.0).
- The questions system: TASK-19, 108, 115, qlate, onboarding animation (user 2026-11-30: parked; do not wireframe or pull; V memory:d2-questions-system-parked; ADR 0034 item 4 withdrew it as the product hook). The grill must not reopen it; if the contract needs "ask the player", use Needs-you rows and the return screen only.
- The metacurrency Marks sink and the altar object (ADR 0018 items 7, 8: parked).
- Which class is next (Barbarian after Necromancer) and the Andariel gate numbers.

## 11. Risks (read before you start)

- The 2026-12-09 "every default ON" ruling is not in a repo decision yet (U): do not cite it as an ADR; ask the user whether it is a standing rule or specific to 0.1.6.
- The soak evidence is thin for the new defaults: no played 8 h run of gear, points and quests all on (V release notes list it as a check before the cut). Do not use pace numbers as a promise.
- docs/gear-policy.md, docs/standalone-quickstart.md and ADR 0034 item 1 still read against the code; whatever the grill decides needs a docs follow-up card, not edits by the grill.
- Scope creep: the questions system and hardcore pull the grill sideways (section 10).

## 12. What the grill must PRODUCE

1. An ADR draft `docs/adr/NNNN-idle-vs-play-balance.md`, status `proposed`, MADR format (Context, Considered Options, Decision Outcome, Consequences, Sources) with gates, triggers and a Parked list; it states which of ADR 0016, 0018 and 0034 items it amends and replaces gear-policy.md where it conflicts.
2. One `docs/decisions.md` line in the existing style.
3. `outcome.md` with proposed glossary terms (for example Needs-you row, Default, Order, Starter assist if chosen, Return screen ask) and at most 3 cards (for example the Settings switch page, the docs fix, the notification cadence), each mapped to the owner's goal.
4. The user flips the ADR to accepted; the grill never does.

## 13. Recommendation of the prebrief author (READ ONLY AFTER THE USER HAS ANSWERED Q1 TO Q5)

Withheld from the grilling model until Q1 to Q5 of section 7 are answered; the grill agent must not open or quote this section earlier. Judgement (U), for after the answers:

- Keep the 2026-12-09 ruling as the app default and keep the earned layer for POWER and TWISTS, not for basic chores (R2 with R3 switches): the soak shows that a hero that waits for taps plateaus, and the product is an idle game. Give each default a visible, one-tap off switch in Settings (control surface, not a question), so "friction free is earned" survives as "control is free, power is earned".
- Keep stalls only where an action is irreversible or paid: gold orders, act-end asks on the return screen, hardcore.
- Write one ADR that amends ADR 0034 item 1 and supersedes docs/gear-policy.md, and fix the quickstart.
- Run one 8 h soak of the final defaults before writing a pace promise.
