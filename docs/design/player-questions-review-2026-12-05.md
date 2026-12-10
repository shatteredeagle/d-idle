# Player questions review, 2026-12-05: should d.idle stop asking?

> status: review for an owner decision (card questionsreview, TASK-2340). Read-only: no code, no decision data and no contract changed. Tree: `09c1ff589` (origin/main at the read). Tags: **V** read in this tree or run here (file given), **S** reasoned from what was read, **I** inferred from a log or a number, **U** unproven. Web sources are listed in section 9 and tagged W where used.
>
> status: owner decisions on the wireframe questions (2026-12-06) are in [ui-inspiration-decisions-2026-12-06](ui-inspiration-decisions-2026-12-06.md).

## 0. Summary in ten lines

1. Bucket 1, fight questions (tier 0): **drop**. A fight is decided in seconds and the card fades after 45; the answer can only become a threshold rule, and the risk dial already is that rule.
2. Bucket 2, chore questions (tier 1): **transform**, and the decision already exists (policy sheet, 2026-11-07). Finish it, then shrink it: the sheet has 16 rows and about 99 million visible combinations.
3. Bucket 3, run questions (tier 2): **drop as questions**. The hero decides and writes the reason in the log. No run decision may end in "stopped, waiting".
4. Bucket 4, real preferences: **keep**, as orders and picks from vetted lists (plan, objective, risk dial, gear), at setup or on the return screen, never as a timed card.
5. Overall: a mostly passive idle ARPG can hold strangers if the return visit pays out (loot to open, points to place, an objective to pick). The return screen is the game; the live video is the trailer.
6. Biggest risk 1: the product statement in force says the hero is "learned from answers" (ADR 0016). Dropping questions removes that mechanism, and nothing replaces "teaching" unless one is named.
7. Biggest risk 2: variability does not fall by itself. Learned rules can sit on 9,270 context cells today and the sheet multiplies further; without a cap and a proof row per option the same problem returns under a new name.
8. Biggest risk 3: silent bad calls. With no question the player was never asked, so every death or sold item is the game's fault. The decision log has to carry that weight.
9. First three actions: (a) make softcore and hardcore decide the same in the decision data (TASK-2341, no product decision needed); (b) read the answer rates out of the session records that exist (TASK-2342); (c) one switch that stops cards from opening while policies and defaults keep answering (TASK-2344, after the owner's yes).
10. The strongest reason to keep something: a question in context is the only settings screen a stranger will ever read. Keep that idea as a one-time, non-blocking prompt for the few vetted choices.

## 1. What exists (read, not assumed)

| Fact | Tag |
|---|---|
| The catalogue is version 4 with 26 points (the brief says 25): 7 at tier 0, 12 at tier 1, 7 at tier 2. `t1.gamble` carries tier 2 despite its id. Recount: `python3 -c "import json;print(len(json.load(open('internal/decide/catalogue.json'))['points']))"` | V |
| Only 9 points have a call site in the bot: `t1.repair`, `t1.tp.lost`, `t1.return`, `t1.town.trigger`, `t1.restock`, `t0.retreat.drink`, `t0.area.toohard`, `t0.unique.fight`, `t2.mercenary` (`internal/ladder/points.go`). The other 17 exist as catalogue rows and card text (`internal/watch/cardtext.go`) | V |
| At a wired point the untrained answer is the legacy code's answer. Behaviour changes only when a policy option or a learned rule covers the context (`internal/ladder/points.go`, `internal/decide/policy.go` header) | V |
| The hero never waits for an answer: the default is taken at once and the card fades after 45 s (`config.fadeSec`), learning needs 2, 3 or 5 equal answers by risk class (`config.nByRisk`) | V |
| A faded question cannot be answered later (`ErrThoughtFaded`). The return screen's "answer once for all" acts only on cards still open (`docs/return-screen.md`, "Questions: what the buttons really do") | V |
| The stand-alone bundle and the container both switch the ladder on (`cmd/didlebundle/plan.go` line 174, `deploy/d2d-container/entrypoint.sh` line 64). Strangers see the cards today | V |
| After three unanswered fades on one key the hero stops asking about it (`ladder.quietAfter` (3), `docs/knobs.md`). A stranger who ignores the cards already drifts to a silent game, one key at a time | V |
| The policy sheet has 16 rows and 53 visible options; 9 rows carry store rules over 9 points, the rest set knobs. Product of visible options per row: 99,202,320; without the unlock-gated options 19,840,464 (counted from `internal/decide/policy_chores.json`) | V count, S that all combine |
| A learned rule can sit on any context cell of a wired point. Cells per point (act x difficulty x hc x the point's keys): drink 3,240, too hard 2,430, unique 1,620, mercenary 540, repair 360, portal 360, restock 270, return 270, town 180. Total 9,270 | V count from the catalogue fields |
| Rules are a pure function of an append-only log (`internal/decide/doc.go`, Replay). Forgetting learned rules is a replay filter and loses nothing | V |
| The store feeds the decision dataset: every Ask is observed (`SetAskObserver`, `docs/session-record.md`). In the Paladin smoke run fire and outcome lines were about 98 percent of the file; answers were a rounding error | V doc |
| The hypothesis that questions feel good (H1, `docs/research/direction-review.md` line 62) was never tested with a person: the play session card is still open in `docs/live-checks.md` (TASK-134) | V |
| Four clean 10 minute drills: no fight question opened, `t0.area.toohard` opened 6 to 14 times per run, and "no answer changed behaviour" (`docs/probes/t0drill.md`, verdict paragraph) | V doc |
| One container hour with a person: 33 questions, 27 answered, the same card reopening about every minute (`docs/first-session.md`, table C) | V doc |
| Decisions in force that this proposal touches: ADR 0016 (answers teach the hero, first bullet of Current truth), D2 of 2026-11-07 (questions queue for the return, the fade goes), F3 (the hero proposes the next zone and waits), F4 (policy sheet), ADR 0020 (the player spends every point) (`docs/decisions.md`) | V |

Reading of these facts (S): the questions system that the owner wants to drop is, in the shipped game, nine thresholds with a card on top. The card adds a 45 second window in which a tap can start a streak toward a rule. Everything else in the catalogue is text for a preview. The cost of dropping it is small in behaviour and larger in the product statement.

## 2. Step 1: the case for keeping questions

I argue this side first and as hard as the evidence allows.

**K1. The product statement is built on it.** ADR 0016 says automation is the progression and that it is learned from answers. Without answers the tiers Order-taker to Farmer have no learning step, and d.idle is "a bot with a dashboard" unless something else carries the feeling of raising a hero. This is the argument with the most weight. It does not say questions are good; it says a hole opens.

**K2. Friction is the thing being sold.** The owner's own principle is that convenience is earned. A question is friction in its purest form: the hero cannot do this well until you taught it or paid for it. If the hero decides everything well from minute one, the chore axis has nothing left to earn. (The repair row already shows the other way to do this: manual first, automatic modes on the unlock ladder.)

**K3. Being asked changes who is to blame.** A hero that sells a charm, skips a boss or dies without ever asking leaves the player with no part in it. A faded card still says "you were asked". This matters most for calls that cannot be undone: `t1.keep.kind` (sell), `t1.gamble`, `t1.quest.imbue`.

**K4. A card in context is the best settings screen.** A stranger does not open a sheet with 16 rows. A card that appears the first time the stash is full, with two buttons, gets read. Progressive disclosure through questions is a real onboarding tool, and the review of Final Fantasy XII's rule editor shows what happens when the same power sits in a menu: praised for depth, "too complicated and difficult to adjust to" for newcomers (W4).

**K5. A reason to come back.** "Three questions waiting" is a pull. Idle games live on the return visit (W2, W6).

**K6. Labels for a learned brain.** Human answers are training labels for the learnedbrain card (TASK-126).

**K7. Teaching the game.** Cards show a newcomer what the hero worries about: potions, portals, repairs.

How each holds up (S unless tagged):

- K1 holds. It is a hole to fill, and section 4 proposes what fills it.
- K2 holds for chores, and the sheet with unlock-gated options serves it better than timed cards do. It fails for fights: nobody earns the right to stop answering a potion card they could never answer in time.
- K3 holds for the three irreversible points. It is weak elsewhere, because a default taken while the player was away is still a silent call. The log has to do this work in every design.
- K4 holds and is the strongest practical point. It argues for a one-time prompt per vetted choice, shown when the choice first matters, with the default already acting. It does not argue for streaks, fades or free-form rules.
- K5 fails as built: a faded card cannot be answered on return (V), so the pull leads to a list of things that are over.
- K6 fails on volume: answers are noise next to the hero's own outcomes in the dataset (V doc). Outcomes are the labels.
- K7 collides with owner rule 5 (no spoon-feeding) as much as it helps, and the log teaches the same thing after the fact.

**Evidence that would make keeping live questions worth it.** All of it is measurable with what exists:

1. The H1 session (TASK-134) run with a stranger: at least 3 in-context cards per 10 minutes, at least 1 rule learned that changes what the hero does, and the player's own sentence says it felt like teaching. Today the measured number of answers that changed behaviour is zero (V doc, t0drill).
2. Answer rate over time from session records: above half of opened cards answered in session one and still above a fifth in session three. A collapse after session one means the cards are a tutorial at best.
3. A regret signal: return-screen "I would have done otherwise" taps (section 4) clustering on one decision. A cluster earns that decision a dial; no cluster means nobody wanted the question.
4. Watching alone (H4) losing clearly to watching with cards on time in tab.

If the owner does not want to spend a session on this, the default reading of the evidence at hand is: the cards have not shown a benefit, and the proposal stands.

## 3. Step 2: game design verdict

### 3.1 Per bucket

**Bucket 1, fight (tier 0): drop.**
- Time scale. In the incident of 2026-12-05 the whole event took 15 seconds and the bot's own safety action was the thing that failed (`docs/probes/neo-incident-2026-12-05.md`, V doc). The scripted players in the drills answered after a median of 32 s (V doc). A person on a phone is slower. The card can never affect the fight it is about.
- What an answer can become is a rule such as "drink earlier". That is a threshold, and the survival dial and two sheet rows (`retreat`, `stance`) already set thresholds. A fourth path to the same number is noise.
- Safety. A learned "keep fighting" at low life is a way for a player to build a death machine by tapping twice, and each such rule would need its own proof (section 5).
- `t0.area.toohard` is route planning, not a fight. It moves to bucket 3: readiness decides, and the owner's try-anyway order already exists (ADR 0030).
- `t0.shrine` is a small preference with a default of "avoid". The owner's tiebreaker is to do what a player of the original game does, and players take shrines. Whether the hero should take safe ones by default is a question for the game expert (U); it is a default, not a question.

**Bucket 2, chores (tier 1): transform, then shrink.**
- The transformation is decided (F4) and mostly built: a policy answers before a learned rule and before any card (V). What is left is that a row on its default option still lets the card open.
- The sheet is too wide for "a few dials". Sort the rows into four kinds:
  - Rows with one sensible answer in the original game (buy a lost portal scroll, top up the belt, go back to the field, which potion tier). The hero decides; the row leaves the visible sheet.
  - Rows that are earned automation (repair: manual, then the bought modes). Keep; this is the owner's principle working.
  - Rows that are gear or loot taste (white items, selling junk, a full stash, identify). These belong to the player's gear role; keep them few and move them next to the Vault.
  - Pact options (hidden today). Keep as challenge rules with a lower proof bar: must not stall or crash, may die.
- `t1.quest.imbue` is a real gear decision that cannot be undone. Bucket 4: the reward waits unused, as it can in the original game, until the player orders "imbue this item" from the Vault. Nothing blocks.
- `t1.quest.cain` and `t1.journey.floor` are campaign and readiness calls: the hero decides and reports.
- `t1.keep.kind` is loot rules and pins, which exist. No question.

**Bucket 3, run level (tier 2): the hero decides and reports.**
- `t2.repeat`, `t2.slowrun`, `t2.reset.game`, `t2.mercenary`, `t2.bossunsafe`: decide, write one log line with the reason.
- `t2.failstreak` has "stop" as an answer and as its hardcore default (V). A stop with nobody watching is a stall. Replace it by the step-down that the survival controller already performs: a safer zone, and a line on the return screen.
- `t1.gamble` (tier 2): gambling as a sink was dropped on 2026-11-07 (F8). If it returns it is a player order in the Vault shop, never a card.

**Bucket 4, real preferences: keep, as picks and orders.**
- Class and plan from a vetted list. Objective from a vetted list. One risk dial. Gear by hand with no advice. The imbue order. Retire and difficulty hops.
- Shown at setup, on the return screen, or once in context the first time the choice matters (K4), with the default already acting.

Verdict on the owner's sorting: it is right. Two corrections: three points sit in the wrong bucket (`t0.area.toohard`, `t1.quest.imbue`, `t1.gamble`), and bucket 2 needs a size limit, or the sheet becomes the new noise.

### 3.2 Is this a product for strangers?

Yes, with one condition: the return visit must hand the player something to do that only they can do. What the reference games show:

| Game | What the player never does | Why they come back | Lesson for d.idle |
|---|---|---|---|
| Progress Quest (W3) | anything after setup | attachment to the character, a public ranking | A name, a class and a log are enough to care. Zero interaction is the floor, and it already works |
| Incremental games (W2, W6) | the earning | "allocate accumulated currency" on return; prestige resets as ladder climbing; no failure state | The return must pay out and ask for a spend. Rebirth with kept meta is the long hook |
| Majesty (W1) | command a hero | reward flags and buildings; heroes follow class temperaments; cooperation "is not guaranteed" | Objectives as bounties. The hero's temperament is content, so its reasons should be visible |
| Dwarf Fortress (W5) | move a dwarf | designations, and stories that the simulation writes; legends mode | The log is a feature. Near-death and first-find stories are what people retell |
| Final Fantasy XII gambits (W4) | most combat inputs | writing the rules is the play | Powerful and loved by experts, too much for newcomers. Offer vetted rule sets, not an editor |
| Bot watching (kolbot streams and similar) | play | the drop | No page was opened for this row (U). From general knowledge (S): viewers watch for the rare drop and the run counter |

What keeps players when they make no tactical decision (S, from the table):

1. Something piled up to open. In Diablo II this is the unidentified item. Identify as a player action on the return screen is the best idle moment this game owns.
2. Decisions with a long tail: plan, objective, what to wear. They are few, they matter for hours, and the player can be wrong.
3. Visible growth and reveals: the unlock ladder and the senses tiers already do this.
4. A story to read: the decision log and the closest call.
5. A lottery that never ends: rare drops, then the farm for runes.
6. A new start that keeps something: rebirth and the Hall.

d.idle has 1, 3, 4 and 5 built or designed. The weak ones are 2 (plans and objectives are not offered to a stranger as a pick yet) and the size of the return payout.

### 3.3 What replaces teaching the hero

Four things, in order of cost (S):

1. **Dressing the hero.** With no advice (owner rule 5), reading an item is the player's skill. The hero's power is the player's knowledge made visible. This is the replacement that needs no new system.
2. **Earned dials.** A dial is revealed, not given: the risk dial at the first near-death (the `risk` unlock row exists), repair modes by tally. The feeling moves from "I answered" to "I earned the right to tune".
3. **The hero explains itself.** d2why and the return screen say what was decided and why, in the hero's voice. Being asked is replaced by being told.
4. **"I would have done otherwise."** One tap on a log line. It changes nothing in the hero. It counts. A decision that collects taps from many players is the evidence that a dial is wanted, and the only way a new dial should be born (section 5).

### 3.4 Objective hints that give nothing away

Rules (S; the examples are proposals, not text to ship):

1. Say where or that, never what or which. "Something you have not seen yet drops in the Forgotten Tower." Never an item name, never a value.
2. Build the hint from the player's own history. "Runes have fallen for you most often in the Forgotten Tower" is a fact about this save. It teaches nothing the player did not earn.
3. Show gaps, not answers. A Codex page with empty slots per area says there is more to find and where the count is short.
4. Never compare two items and never rank. The hero's own equip choice may use the scorer; the page never prints its verdict.
5. Hints are earned and come in grades: region, then area, then kind of source, bought or unlocked like the senses.
6. Give the hint a voice from the game. Town gossip is how the original game hints.
7. A hint is never false.

Two places in the tree break rule 4 today (V): the equip sheet prints a better or worse line per slot (`internal/watch/web/vault.js` line 1377, `equipUpgradeWord` in `vault-logic.js` line 427), and the return screen has a "Worth making" section from the runeword and cube advisor (`internal/watch/advisorsection.go`). Both are for the owner to rule on (section 8, question 5).

## 4. Step 3: engineering verdict

### 4.1 How many behaviours each choice adds

| Choice class | Today | After the proposal | Tag |
|---|---|---|---|
| Learned rules | any answer on any of 9,270 cells; the number of rule sets has thousands of digits | none | V count |
| Policy sheet | 16 independent rows, 53 options, about 99 million combinations | at most 6 visible rows of at most 3 options: 729 combinations, 12 non-default options | V count, proposal |
| Risk | three overlapping controls: survival dial (cautious, balanced, bold in `internal/survival/params.json`), sheet row `stance` (3), sheet row `retreat` (3): 27 combinations | one dial, 3 positions | V, proposal |
| Plan (class and build) | build tables in `internal/plandata`, picked by flag or wizard | a vetted list; each entry is one behaviour family | V, proposal |
| Objective | quest board runs, orders | a vetted list of campaign chunks and farm targets | S |
| Gear worn by the player | unbounded | unbounded by nature | S |

### 4.2 The cap

A choice is offered to players only if it has a proof row. Four rules (proposal):

1. **Additive, never multiplicative.** Every sheet row acts on exactly one decision site, and no two rows set the same knob or the same decision point. Then options can be proven one at a time against the default and the cost is the sum of options, not the product. A data test can enforce this (TASK-2343); it changes no behaviour.
2. **A budget.** Six visible rows, three options each, one risk dial, at launch. A new row replaces one or comes with tap evidence (3.3 item 4) and its proof. The knob budget check (`tools/ci/knobbudget.py`) is the model.
3. **Shipped means proven.** A plan, a dial position or an option without a current proof row is hidden, the same way an unbuilt hardcore is refused today.
4. **No free-form rules for players.** A rule file stays a lab and Pact tool.

### 4.3 Proof recipe per choice class

| Class | Proof | Cost |
|---|---|---|
| Plan (class and build) | the existing bar: arena kill-rate gates per level band, the held-out seeds 101 to 103 with 2 of 3 to the act boss (`data/seeds/heldout.json`, labels in `docs/process/labels-and-claims.md`), one Proving Ground scenario per campaign chunk, one soak with `writes after start: 0` | high; one per plan; this is the real limit on the list |
| Risk dial | same plan, same seeds, three positions: deaths must not rise from bold to cautious and progress must not rise from cautious to bold. A direction test, cheap, and it catches a dial wired backwards | 3 runs per plan |
| Sheet option | the option alone against the default on two builds: its scenario (the chore happens as the option says) plus a 2 hour virtual soak on the economy gates (`docs/contracts/soak-gates.md`: belt window, poverty). One pair run for rows that share the gold purse | one per option, two builds |
| Objective | the scenario tier already owns campaign chunks. A farm target adds kills per hour and deaths per hour on the held-out seeds | one per target |
| Player gear | cannot be listed. Prove a property instead: for random legal gear sets the hero never stalls and readiness refuses a zone before the hero dies in it (the power against danger model, ADR 0011) | one property test, offline |
| Pact option | no stall, no crash; deaths allowed | one scenario each |

One warning outside this review's scope (S): the loadout condition words (`docs/design/combat-loadout-2026-11-28.md`, the `word.*` unlock rows) are a rule builder for combat. They can multiply behaviours far faster than the questions ever did. The same cap should be put to them before more words ship.

### 4.4 What happens to each part

| Part | Verdict | How |
|---|---|---|
| The 26 catalogue points | keep as data for now | The sheet compiles to rules over points, the parity tests pin every default to the legacy code, and the log uses the point ids. Points that end with no rule and no call site are removed in the last step, with a catalogue migration |
| Thoughts, fade, streaks, confirm, learning | remove, in two steps | First a switch that opens no cards (reversible). Later the code goes, about half of `internal/decide/store.go` (S) |
| Learned rules in existing saves | freeze, map, tell | Replay ignores answer-taught rules. Where a rule equals a sheet option exactly, set that option. One return-screen line says how many habits were retired. The log keeps everything, so this can be undone |
| "Answer once for all", "make this a rule" | remove with the missed-questions section | They act only on open cards today (V) |
| Return-screen question list | replace | "What I decided while you were away": the few notable calls with their reason and the tap from 3.3 |
| The store | keep | It is the policy engine and the feed of the decision dataset |
| d2why, decision log, return screen | keep and promote | They carry the blame argument K3 |
| Catalogue migrations | keep the mechanism, add one | A version 5 that drops `hc` from keys (4.5) uses the existing `drop` operation |
| Tests | parity and policy tests stay; learning tests go with the code | `internal/decide/parity*_test.go`, `internal/ladder/parity*_test.go` stay |
| Docs | banner, then archive with a stub | `docs/t0-slice.md`, the question parts of `docs/first-session.md` and `docs/return-screen.md`, `docs/research/decision-point-store-spec.md`. Never deleted |
| A hidden power-user layer | no | It would keep the unprovable part alive for an audience nobody has measured. The lab keeps rule files |

### 4.5 Hardcore

> status: amended 2026-12-07 by [ADR 0035](../adr/0035-one-system-mode-keyed-variables.md): the decision data stays mode-blind as below, but per-mode values of existing variables (chicken, retreat, potion lines) are allowed as mode-keyed data rows ([design note](mode-keyed-variables-2026-12-07.md)).

Found (V):

1. `hc` is part of every context key (`internal/decide/context.go` line 85). A rule or streak made on a softcore hero does not apply to a hardcore hero. The two modes would behave differently as soon as anything is taught.
2. Four risk tables class a point as risky under hardcore (`t0.retreat.drink`, `t0.retreat.repeat`, `t0.unique.fight`, `t0.leave.safe`): five answers and a confirm to learn instead of three.
3. `t2.failstreak` defaults to "stop" under hardcore. It has no call site yet, and it is the only default that branches.
4. `internal/bot/death.go` (lines 278 to 285, 482) and `internal/bot/goldsweep.go` (line 42) branch on `cfg.Hardcore`: no corpse run, no gold sweep. Both are about what follows a death, which the owner's rule allows.
5. No hardcore hero can exist yet: creation is refused (`internal/charsel/rules.go`, `HardcoreBuilt = false`). Everything above is latent.

What to do (TASK-2341): remove `hc` from the key and the tables, remove the failstreak branch, and add a test that walks the rule-file universe and asserts the same decision for both modes. The two branches in item 4 stay and get a comment that names the rule. It is cheap now and gets harder once a hardcore hero has state.

### 4.6 Risks

| # | Risk | Likelihood | Impact | Answer |
|---|---|---|---|---|
| R1 | The product loses its stated hook and nothing replaces "teaching" | medium | high | Name the replacement in the ADR amendment (3.3); ship the log promotion with the card switch, not after |
| R2 | The sheet and the words grow back into the same variability | high | high | The cap of 4.2 as a check, not as a wish |
| R3 | Silent bad calls make strangers distrust the hero | medium | medium | Return screen "what I decided" plus the tap; irreversible things stay player orders |
| R4 | A stranger's hero never advances: F3 and ADR 0020 both wait for the player, owner rule 7 says nothing may block | high | high | Owner decision, section 8 questions 1 and 2 |
| R5 | Players who taught rules lose them | low (few players, U) | low to medium | Freeze, map, tell; the log makes it reversible |
| R6 | Dropping cards removes the first-session activity and the first ten minutes go quiet | medium | medium | One-time prompts for the vetted choices; the first near-death reveals the risk dial |
| R7 | Removing learning breaks the policy sheet or the dataset by accident, since they share the store | medium | medium | Switch first, delete last; the parity tests stay green at every step |
| R8 | The catalogue default for a point differs from legacy code somewhere unnoticed once the cards stop surfacing it | low | medium | Parity tests exist for the wired nine; keep them |

### 4.7 Migration, cheapest first

Needs no product decision (the owner has already stated the rule, or nothing changes for a player):

1. TASK-2341 hcparity: softcore and hardcore decide the same.
2. TASK-2342 qevidence: answer rates from the session records and feedback bundles at hand. One page; settles evidence item 2 of section 2 without a new session.
3. TASK-2343 sheetisolation: the data test that no two rows share a knob or a point, and a printed combination count.

After the owner's yes to dropping cards:

4. TASK-2344 cardsoff: one knob; no thought opens; policy, then default. Bundle and container ship it on. Rollback is the knob.
5. TASK-2345 returndecisions: the missed-questions section becomes "what I decided", with the tap.
6. TASK-2346 rulesfreeze: learned rules frozen, mapped where exact, one line told.

After the owner's answers in section 8:

7. TASK-2347 sheettrim: the visible sheet cut to the vetted rows; a proof row per option that stays.
8. TASK-2348 onedial: one risk dial in place of three controls.
9. TASK-2349 setuppicks: plan and objective picks from vetted lists; the imbue order.
10. TASK-2351 noadvice: the better or worse line and "Worth making", per question 5.
11. TASK-2350 qretire: delete the learning code, archive the docs, catalogue migration; the coordinator or the owner amends ADR 0016.

Steps 4 to 6 give the owner what was asked for, in three small branches, and none of them is hard to take back.

## 5. Every point, one line

Wired = has a bot call site (V, `internal/ladder/points.go`).

| Point | Wired | Verdict | Goes to |
|---|---|---|---|
| `t0.retreat.drink` | yes | drop | risk dial; reflex lane |
| `t0.retreat.lethal` | no | drop | danger score |
| `t0.area.toohard` | yes | drop | readiness; try-anyway order |
| `t0.retreat.repeat` | no | drop | survival step-down |
| `t0.unique.fight` | yes | drop | risk dial |
| `t0.leave.safe` | no | drop | danger score |
| `t0.shrine` | no | drop | a default (ask the game expert) |
| `t1.restock` | yes | hero decides | leaves the sheet |
| `t1.return` | yes | hero decides | leaves the sheet |
| `t1.town.trigger` | yes | hero decides | at most one sheet row |
| `t1.tp.lost` | yes | hero decides | leaves the sheet |
| `t1.repair` | yes | keep as earned row | sheet with unlocks (built) |
| `t1.potions.buy` | no | hero decides | leaves the sheet |
| `t1.identify` | no | player action | Vault identify (built) |
| `t1.stash.full` | no | preference | sheet row near the Vault |
| `t1.keep.kind` | no | preference | loot rules and pins (built) |
| `t1.quest.imbue` | no | player order | Vault "imbue this" |
| `t1.quest.cain` | no | hero decides | campaign |
| `t1.journey.floor` | no | hero decides | readiness; try-anyway order |
| `t1.gamble` | no | drop | later a Vault shop order, if ever |
| `t2.repeat` | no | hero decides | objective |
| `t2.failstreak` | no | hero decides | step-down, never stop |
| `t2.slowrun` | no | hero decides | survival controller |
| `t2.bossunsafe` | no | hero decides | readiness; try-anyway order |
| `t2.reset.game` | no | hero decides | bot loop |
| `t2.mercenary` | yes | hero decides | merc policy contract |

## 6. Proposed text for the decision record (not written there)

For `docs/decisions.md`, Current truth, replacing the clause "gives orders and answers questions ... learned from answers (fading thoughts, the hero never stops)" if the owner agrees:

> d.idle plays for the player. The player picks a plan and an objective from vetted lists, sets a small number of earned dials, dresses the hero, and reads what the hero decided and why. The hero asks nothing while it plays and never waits on a tactical or chore decision. Automation is still the progression: it is earned through unlocks, not taught through answers. Every choice offered to a player has a proof row. Softcore and hardcore differ only in what follows a death.

For ADR 0016 an amendment header naming this record; D2 of 2026-11-07 (questions queue for the return) is withdrawn by it; F4 (policy sheet) stands with a size limit.

Glossary: "thought", "fade" and "teach" would become historical terms; "dial", "vetted plan" and "proof row" would need entries. Proposed here only.

## 7. What I did not verify

- No game was run and no code was executed apart from two read-only counts over the JSON files (U for anything live).
- How many real saves hold learned rules (U). TASK-2342 answers it for the records at hand.
- Whether every sheet row is truly independent of the others (S: the count assumes it; TASK-2343 checks it).
- Which sheet options are record-only today (the `applies` field marks them; not counted).
- Reddit was not used: the archive search timed out twice on full-text queries, so no thread was read. The bot-watching row rests on general knowledge (U).
- The Melvor Idle page returned 404 and is not cited.

## 8. Questions for the owner

Only product decisions; each has my recommendation.

1. **What may still wait for the player?** Rule 7 today says nothing blocks. The memory rule of 2026-11-29 says a hero stalling at a player choice is fine, and F3 says the hero never advances zones by itself. Recommendation: fights and chores never wait. Inside a chosen objective the hero advances by itself when ready. At the end of an objective (act done, difficulty hop, retire) the hero farms safely and asks on the return screen.
2. **Stat and skill points for a player who never opens the page.** ADR 0020 gives every point to the player. Recommendation: picking a vetted plan turns Auto-spend on for that plan; spending by hand is the opt-in.
3. **Is "learned from answers" withdrawn as the product hook?** If yes, the text of section 6 goes to the record, and the replacements of 3.3 are the hook.
4. **How big may the sheet be at launch?** Recommendation: six visible rows of at most three options and one risk dial; everything else decided by the hero or behind an unlock.
5. **Are the better or worse line on the equip sheet and the "Worth making" advisor spoon-feeding?** By rule 5 as written, yes. Recommendation: remove the better or worse line; keep the advisor only as an earned unlock, or remove it.
6. **One evidence session before deciding, or decide now?** The H1 session was never run. Recommendation: decide now on the evidence of section 1, run TASK-2342 for the record, and keep the card switch reversible.

## 9. Sources opened

- W1: Wikipedia, "Majesty: The Fantasy Kingdom Sim", https://en.wikipedia.org/wiki/Majesty:_The_Fantasy_Kingdom_Sim
- W2: Wikipedia, "Incremental game", https://en.wikipedia.org/wiki/Incremental_game
- W3: Wikipedia, "Progress Quest", https://en.wikipedia.org/wiki/Progress_Quest
- W4: Wikipedia, "Final Fantasy XII" (gambit system and its reception), https://en.wikipedia.org/wiki/Final_Fantasy_XII
- W5: Wikipedia, "Dwarf Fortress", https://en.wikipedia.org/wiki/Dwarf_Fortress
- W6: Anthony Pecorella, "The Math of Idle Games, Part III", https://gamedeveloper.com/design/the-math-of-idle-games-part-iii
- Seen as a search summary only, not opened: Pecorella's GDC 2016 slides "Idle Chatter".
