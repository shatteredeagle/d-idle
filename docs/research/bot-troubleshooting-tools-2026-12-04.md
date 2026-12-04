# Bot troubleshooting tools: review of the "lit-up flowchart" idea (2026-12-04)

> status: review, docs only (card whyreview, TASK-1620). Nothing here is built. Tags: V = read in the named file or log-derived doc in this repo, S = my estimate or judgement from the code, U = not checked. Consumer: the coordinator's follow-up card for the decision journal (section 5), if the owner agrees.

## 0. Verdict

1. Do not build the flowchart. The bot is not one flowchart: it is a goal chain of hooks, a guard goroutine that cancels the running action, the quest board run machine and an arbiter in shadow (V: `docs/digest/bot-loop-goals.md`, `internal/questboard/sm.go`, `internal/bot/explain.go`). A drawn graph of that would be a second model of the code that goes stale, and at one decision per step it is a blur. (S)
2. The coordinator's why panel is the right shape for the screen, but it is the wrong FIRST step, for two reasons the brief did not weigh:
   - About half of it exists already, unlinked: a 200-entry decision ring, standing refusals with need and wake, the arbiter's choice, invariant counters (`GET /api/explain`, `d2bot ops status --why`; V: `internal/bot/explain.go`, `docs/operator.md` "Read the decision ring"), the held one-line reason with a "what would change it" line (V: `internal/watch/whyline.go`, `whyline.json`, `whychange.json`), per-chunk reasons and "Why not?" rows on the quest desk (V: `internal/questboard/desk.go`), a 1 Hz `tick` log line with the arbiter facts (V: `internal/bot/ticklog.go`, `docs/design/ticklog-t4.md`), death autopsies and incident files at deaths and invariant hits (V: `internal/bot/autopsy.go`, `incident.go`).
   - None of this week's 30 defects was found by a person watching (section 1; V: no probe doc of 2026-12-02..04 mentions a live screen). All were found from run results and log greps after the run, and at least six needed a new log line or dump before the cause could be seen. The bottleneck is "the reason was never written down", not "the reason was not on screen".
3. Build in this order: (a) a decision journal (make the ring, the refusals and the board transitions durable log lines), (b) a `why` report and CLI over a recorded run, (c) an absence watchdog, (d) the live panel as the same report fed by a tail. The panel then costs little and works for recorded runs from the first day.

## 1. Incident table (2026-12-02 to 12-04)

Sources: the probe and research docs named per row (all V as "the doc says so"; I did not re-read the lab logs). Class: G = a held-back/why view would show it at a glance; L = log grep or a per-run profile; D = needed a dump, fixture or replay; T = found by a tool, test or smoke run. "+log" = a log line or dump had to be ADDED before the cause was visible. No doc states hours to diagnosis; rounds are fix cards.

| # | Defect | Signal that exposed it | Rounds | Class |
|---|---|---|---|---|
| 1 | Paladin never left Act 1, hoarded gold (`docs/research/paladin-act2-diagnosis-2026-12-02.md`) | code reading plus absence of `gear shop` lines in a 3000-minute log | 1 | L |
| 2 | Andariel attempts cancelled by the safety town portal, 11 of 12 (`docs/probes/paladin-andariel-2026-12-02.md`) | `boss run` lines; "why a boss fight ended" log added after | 1 | G +log |
| 3 | Blood Raven parked at clvl 10 < 11, never retried, so no merc, no Andariel (`andariel-earned-retreat-2026-12-03.md`) | `Still waiting after 60 minutes`; board logged no later reason | 1 | G +log |
| 4 | Act gate `torso` unreachable for an earned Paladin (`earned-paladin-andariel-accel-2026-12-03.md` section 4) | `worn at zone entry` lines plus `actgates.json`; no reason logged for 1000 game minutes; gate change log added (stagefix) | 1 | G +log |
| 5 | Staged gear seeding `no room` (same doc, section 5) | the error line | 1 | T |
| 6 | Board never auto-starts a boss under a `reach:N` goal (`andariel-setup-equipped-2026-12-03.md` 6.1) | absence of `quest auto-start` and `act gate` lines, then code reading | 1 | G (as an absence) |
| 7 | Kit had no antidotes (same doc, 3 and 6) | park line `0 antidotes < 2` | 1 | G |
| 8 | Smith imbue hand-in fails, item stays on the cursor (same doc, run 2) | log error, d2d source | 1 | T |
| 9 | Andariel dead but chunk parked "quest does not read as finished" (same doc, 8 and 9) | memory quest word; first guess wrong | 2 | D |
| 10 | Sorceress held-out 0 of 3: Andariel "already done", the leveler clone had killed her (`andariel-heldout-sorceress-2026-12-03.md` 2) | one `combat kill monster=Andariel` line in an earlier run's log, found after the official run | 1 | G |
| 11 | Sorceress cannot wear the staged torso, gate holds (same doc, 1) | d2d refusal line, then two gate probes | 2 | G |
| 12 | Act gate flapping on `gate_potions` (same doc, 2) | counts of `act gate met/unmet` (127 to 149 each) | 1 | G |
| 13 | `no exit to that level` Outer Cloister to Barracks, seed 103 (`navfix-2026-12-03.md`) | recorded d2d replies, replay fixture; one regression | 2 | D |
| 14 | Wrong door chosen Jail 2 to 3, seed 104 (`nav-sweep-2026-12-03.md` 1, 4) | nav failure-map dump, added for this | 1 | D +log |
| 15 | Linked neighbour larger than assumed, seeds 208/219 (same doc, 2) | sweep logs plus recorded d2d replies | 1 | D |
| 16 | West gap is a closed Door object (`nav-sweep-2-2026-12-04.md`) | raw d2d probe added to the dump; first fix reverted | 2 | D +log |
| 17 | Town thrash, 206 invariant lines per 8 h (`docs/research/town-thrash-analysis-2026-12-03.md`) | counts from 13 lab logs (the soak's own logs were gone) | 1 | L |
| 18 | `field-entry-no-kit` 80 lines: observer artefact (same doc, 2) | one event traced by timestamps | 1 | L |
| 19 | `action failed` streaks (same doc, 3) | histogram by error text; cause U | open | L |
| 20 | Reward hold refused the player's own hand-in tap (`split-restore-2026-12-03.md` 6.1, `cainfix4-2026-12-03.md`) | park line, then code; one hole seen only after a stall "I could not read" | 4 | G |
| 21 | Smith run ended `left the route or arena` (`smithfix-2026-12-03.md`) | `arrival bounce` lines; three diagnosis logs added; root cause U | open | D +log |
| 22 | Target dropped when a monster's unit id equals the hero's (`bossarena-sweep-2026-12-03.md` 2.3) | arena smoke run | 1 | D |
| 23 | Retreat never retreated: tome emptied by staging (same doc, 2.4) | `no portal source` line | 1 | T |
| 24 | Arena row skipped the boss script, hero at 57 of 187 life (same doc, 2.1) | smoke run | 1 | T |
| 25 | A read verb counted as 2 writes after start (`split-restore-2026-12-03.md` 3) | runner count | 1 | L |
| 26 | Leveler chose 28 to 70 XP per minute fields (`docs/research/act1-leveling-curve-2026-12-04.md` 3) | `minute` lines aggregated per area | 1 | L |
| 27 | Leveler kills the act boss as a plain monster (same event as 10) | `combat kill` lines | 1 | L |
| 28 | Checkpoint cast cancelled by its own guard (card ckptfix, TASK-1613 result) | a failing unit test, then a lab A/B | 1 | T |
| 29 | Card parser crash on a folded title (TASK-1583) | the crash | 1 | T |
| 30 | Tokens in logs, 1.8 MB per hour growth (TASK-1568) | reading a soak log | 1 | L |

Counts (S, my classing): G 10, L 8, D 6, T 6. Reading:
- The G rows are all one question: "the boss/quest is not starting or not finishing, why?". In four of them (2, 3, 4, 6) the reason was not logged or not even computed at the time; a panel would have shown an empty chip. Row 6 is an absence: nothing evaluated the gate at all.
- The L rows are economy and profile questions (where did the time, gold and trips go). A panel showing "now" cannot answer them; a per-run profile can.
- The D rows are geometry. No why view helps; what helped was a dump at the failure moment plus a replay fixture, and that exists now (V: nav-sweep docs).
- A live panel alone, as specified by the coordinator, addresses at most 10 of 30, and only because the held-back reasons were logged this week.

## 2. What exists and what is missing

| Need | Exists (V) | Gap |
|---|---|---|
| Current decision and its reason | whyline code and params, ring of 200 with ticks held (`internal/bot/explain.go`) | in memory only: lost at a restart, absent from recorded runs. The log carries only the hook family in the `tick` line, not the code or params (V: `ticklog.go`; `setWhy` logs nothing, `internal/bot/whyline.go`) |
| Standing refusals | `refusals` with need code and wake, 10-minute life | in memory only; U per `docs/operator.md`: filled only from `action failed` and `area gate refused the walk` |
| Board state | run statuses (`sm.go`), chunk reasons and "Why not?" (`desk.go`), `act gate met/unmet` with `short=` (`internal/bot/actgate.go` `logGate`), audit ring | U: whether every run status change and every auto-start hold (`openWhy`, `internal/questboard/auto.go`) is a log line; I found log lines for hand-ins, mode and the act gate only (`grep` of `Log.Info` in `internal/bot/questboard.go`, `actgate.go`) |
| Timeline | `tick` 1 Hz, `minute`, `split`, `zone entry`, `invariant <name>` | no reader that joins them; every analysis this week was a hand-made grep |
| Anomaly capture | incident file at death and invariant hit, autopsy trail, nav failure dump with raw d2d probe | nothing at a park; no decision context in the incident file (U: I read only the header of `incident.go`) |
| Replay | input replay with state hashes (`docs/d2d-replay.md`), arbiter replay over tick lines (`cmd/d2arbiter`) | no stepping UI; not needed for the defects above |
| Screen | whyline card on the player page; `/api/explain` is used only for the onboarding "Now" line (V: `internal/watch/web/onboarding.js`) | no decision timeline or held-back view anywhere |

## 3. Options, ranked by (value when troubleshooting) x (cheapness given what exists)

Costs are agent days (S). Noise = risk of a display nobody can read or a log nobody wants.

| Rank | Option | Cost | Value | Noise | Note |
|---|---|---|---|---|---|
| 1 | Decision journal: a log line when the ring opens an entry, when a standing refusal appears, changes or clears, and when a board run changes status or its auto-start hold changes | 0.5 | prerequisite of everything below; rows 2, 3, 4, 10, 12, 20 | low: these are changes, not ticks; rate limit per key | log only, so neutral in measured runs |
| 2 | `why` report and CLI over a run (`explain`): standing holds with ages, flap counts, "boss not started because", last N decisions before each park, death and invariant; plus the per-run profile (game minutes per area, family and activity, town trips per hour, XP per minute per area) | 2 | rows 1, 3, 4, 6, 10, 12, 17, 26, 27 and every future "why did the run end BLOCKED" | none: read on demand | answers from a log file or from the live `/api/explain` |
| 3 | Absence watchdog: invariant rows of the form "a ready boss chunk and no gate evaluation for N minutes", "act boss killed outside its chunk", "gate toggled more than K times in 10 minutes" | 0.5 | rows 6, 10, 12, 27 found during the run instead of after it | low (the monitor is rate limited per name, V `invariants.go`) | reuses the monitor and its incident file |
| 4 | Anomaly bundle: at a park, hard invariant or death write one directory: incident pre-state, the last 60 s of journal, standing refusals, the nav dump when the park is a nav code | 1 | every G and D row starts from one folder instead of a grep | none | frame clip left out (see below) |
| 5 | Live why panel (section 4) | 1.5 after 1 and 2 | the 10 G rows, live; mostly the "is it stuck or working" glance | medium, controlled by the update rules in section 4 | same renderer as the report |
| 6 | Counterfactual "what the gate needs" | about 0 | already the `short=` reasons, `need` and `wake`; show them as the chip text | none | not a separate panel |
| 7 | Notifications on anomaly | 0.5 | useful when not watching | medium | only as a link to the bundle of rank 4 |
| 8 | Log correlation bot, d2d, board | 0 to 1 | the journal covers the board; the raw d2d probe already rides in the nav dump | low | nothing further now |
| 9 | State-diff view | 1.5 | low: no row above needed it | medium | skip |
| 10 | Frame clip at an anomaly | 2 or more | row 21 perhaps | none | needs the frame ring wired on lab instances (V `docs/video-feed.md`: sandbox prerequisite); later |
| 11 | Replay with breakpoints and step-through | 5 or more | D rows, but dump plus fixture replay already solved 13 to 16 | none | do not build now |
| 12 | Lit-up flowchart | 3 or more, plus upkeep | low | high | do not build |

Where I disagree with the coordinator's view: (a) "prototype offline from recorded bot logs" is not possible today for items 1 to 3 of the panel, because the code, params and refusals are not in the log; the journal must come first. (b) "Freeze on anomaly" should pin a card, not freeze the panel: the events right after a park or death are the ones you want to see. (c) A scrubber is the report with a time cursor; build the report and the scrubber is free. (d) The panel will show coarse reasons: the board path sets one whyline code for all steps (V: one `setWhy` call in `internal/bot/questboard.go` against 17 in `goal.go`), so the "step" cell must come from the board run and step, not from the whyline.

## 4. MVP spec

Scope: ranks 1, 2 and 3, then 5. About 3 days for the first three, 4.5 with the panel, 5.5 with the bundle. (S)

Data.
- Existing lines used as they are: `tick` (area, chain family, facts, `vtMs`), `minute`, `split`, `zone entry`, `invariant <name>`, `act gate met|unmet` with `short=`, `boss run`, the park lines, `quest board: hand-in ...`, `deaths.jsonl`.
- One-line additions, each next to code that already holds the value:
  1. `decision` in `explainTick` where a new ring entry opens: code, params, family, area, ticks the previous one held.
  2. `refusal` in `noteStandingRef` on new or changed, and a `refusal cleared` when it ages out: what, need, code, wake.
  3. `board run` on every run status change: quest, chunk, from, to, reason code.
  4. `board auto` when the auto-start hold text changes (`setWhyLocked`), including "not evaluated".
  5. `boss run ended` reason: check it is complete after commit 73dabd409 (U).
- Every value goes through the existing token redaction (card logfix). All lines carry `vtMs` so lockstep and realtime runs share one time base.

One code path. A reducer package reads journal lines (a file, or a live tail) and keeps a model: now-path, standing holds, timeline lanes, markers. The CLI prints it, the report is the model as JSON in a static page, the live panel is the same page fed by the hub from the same emit calls. The ring in `explain.go` and the log line are written by the same function, so the two cannot drift.

Screen, in words. Three bands, top to bottom.
- Now: four cells, Goal, Board run (quest and chunk with status), Step, Activity with its reason sentence. A cell changes only when its value changes and then holds at least 2 s (the whyline already holds 3 s, V `whyline.go`); a changed cell is tinted for 5 s. No animation per tick.
- Held back: one chip per standing hold (act gate with its unmet items, park code with the resume rule, reward hold, refusal with need and wake, hard invariants). Each chip shows its age and count, and a "flapping" badge when it toggled more than K times in 10 minutes. This band is the answer to "why is the boss not started"; an empty band with a ready boss shows the watchdog's "nobody evaluated this" chip.
- Timeline: lanes over the last 15 minutes of GAME time: area, hook family, town trips, and markers for park, invariant, death, split. This lane view is what replaces the flowchart: it shows the path the logic took, at a speed a person can read. Clicking a point shows the decision, the facts of that tick and the holds standing then.

Update rates. Now: on change, held. Chips: ages at 1 Hz, set changes on event. Timeline: appended at 1 Hz (the tick line). Under lockstep the game runs faster than the wall, so the timeline scrolls in game time and the Now band may be compressed to "N decisions in the last second"; live reading of a fast headless run is not a goal, the report is.

Freeze and scrub. A park, a hard invariant or a death pins a card with the holds and the last 20 decisions at that moment; the live view continues under it. Hover or click on the timeline pauses following until released. The scrubber is the timeline cursor; beyond 15 minutes open the report of the run.

Mounting. A page of the watch server (`internal/watch/web`), read-only GET, operator audience. The brief says off by default; under `docs/process/fast-lane.md` a read-only page would normally ship on, so this is question 2 below.

Risks. A flapping gate floods the journal (rate limit per key and count the suppressed). Coarse reasons give false confidence (show "no reason recorded" plainly, never a guess). The panel invites more log lines for the panel's sake (rule: a line is added only when an incident needed it). Recorded logs get lost (row 17: the soak's logs were gone), so the run directory must keep the journal next to `results.json`.

Not to build: a node graph of the logic; per-tick highlighting; a step-through debugger; frame clips in the MVP; a second store of decisions beside the log; any control (the page is read-only).

## 5. Open questions for the owner

1. What do you watch when you observe: the canary hero in real time on the player page, or lab runs that play faster than real time? The first argues for the panel soon, the second for the report first (my recommendation either way: journal, report, then panel).
2. Is the panel an operator page (token, all detail) or part of the player page? The player page already has the Why card; full detail there may clash with the "friction-free is earned" rule.
3. Should the absence watchdog only show and log, or also notify you (and with what limit per day)?
4. Do you want a frame clip at anomalies later? It needs the frame ring on lab instances and disk on the worker host.
5. Where should a run's journal live and for how long: inside the bot log as now, or a separate file per run that the runner copies beside the results?
