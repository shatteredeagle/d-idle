# Does the decision-point store (TASK-19) need to be un-parked? (2026-11-30)

Author: Claude (agent dpneed). Docs-only research; no code run, no game. Tags: V = read in this tree at origin/main (file and line named), U = unverified or my inference. Everything here is offline reading; nothing was run live.

## Short answer

The store is already built, wired and in use. TASK-19 is "parked" only as a card: its status is Deferred, its code is in `internal/decide` (about 7200 lines, V `wc -l`) and half of the product is built on top of it (return screen, policy sheet, proposals, Codex firsts). TASK-108 (qdensity) and TASK-115 (qqueue) need almost nothing from it that is missing. Recommendation: **keep TASK-19 parked, detach the two queue cards from it, and either drop TASK-108 and re-scope TASK-115 into one small store-side slice** (section 4). Do not un-park the whole card: its open boxes are a doc and a gate tick, not capability.

## 1. What TASK-108 and TASK-115 need, and what exists

Both cards list `dependencies: TASK-19` (V, their frontmatter), both are Proposed on the `next` lane, and both bodies say "Deferred 2026-11-07 (ADR 0018) ... reopen only if ..." (V). ADR 0018 consequences: both are folded into codexfirsts (TASK-130), returnscreen (TASK-127) and proposezone (TASK-131) (V `docs/adr/0018-fun-loop-expedition-ledger-2026-11-07.md`, Consequences). Those three are Done (V, card status).

| Need | TASK-108 qdensity | TASK-115 qqueue | Exists today? |
|---|---|---|---|
| Catalogue as data (points, answers, bands, defaults) | yes | yes | YES: `internal/decide/catalogue.json`, 26 points, version 4, 162 contexts for the largest numeric point (V `docs/research/decision-point-store-notes.md`) |
| Ask / answer / confirm / fade API | yes | yes | YES: `Store.Ask`, `AskWithDefault`, `Answer`, `Confirm`, `Tick`, `OpenThoughts`, `Thought` (V `internal/decide/store.go`) |
| Answer log, streak, rule engine, revoke, persistence | not needed | not needed | YES and tested (V notes: streaks, fade, confirm, revoke, replay, two builds). Neither card reads the rule engine |
| Variants as data (thresholds, "first time I meet X", fade 45 to 90 s) | the whole card | no | NO: no `variants.go` (V `ls internal/decide`). Fade is one catalogue number, `config.fadeSec` 45 (V `catalogue.json:24`), read in `store.go:449,598` |
| Gate `t0.area.toohard` to within two areas of the Forgotten Tower | yes (AC 2) | no | NO. The point is wired at `bot.(*Runner).towerWhy` and already only while the tower guard is on (V `docs/t0-slice.md`); an "within two areas" gate is not written (U: not found by grep) |
| Unanswered question does not fade for the player; queues grouped by kind for the return | no | the whole card | PARTLY: the return screen groups the questions that faded ("Questions I missed", `internal/watch/returnscreen.go:463-499`), but the store still fades at 45 s and a faded question cannot be answered later: "the store refuses it, `ErrThoughtFaded`" (V `docs/return-screen.md` line 40). "Answer once for all" works only on thoughts still open (`Hub.AnswerKind`, `returnscreen.go:835`). Proposals already never fade (V `docs/proposezone.md` line 18) |
| `internal/decide/queue.go`, `docs/contracts/decision-queue.md` | no | owns list | NO such files (V). AC 3 of TASK-115 already says the contract is optional |

So "catalogue only?" is the honest answer for TASK-108 (it needs the catalogue plus a loader for variants, and a gate it never wrote); for TASK-115 it needs one store behaviour that does not exist: a question that stays answerable after the hero has acted on its default. It needs neither the streak engine changes nor the rule file.

## 2. Is the store itself usable today? What is wired

- Wired points (V `docs/t0-slice.md`): `t1.repair`, `t1.tp.lost`, `t1.return`, `t1.town.trigger`, `t1.restock`, `t0.retreat.drink`, `t0.unique.fight`, `t0.area.toohard`, `t2.mercenary`. All use `AskWithDefault`, so the legacy code's answer is the untrained default (parity grids, thousands of states each, V).
- Default parity: 0 splits, ADR 0016 gate "a rule file can express today's defaults" CLOSABLE (V notes, catalogue v4). TASK-19 AC 4 is therefore built but unticked (the card text still says "gate stays open"; the card is stale, U).
- `ladder.enabled` ships 0: "Default off until the live drill passes" (V `docs/knobs.md:506`). The live drill (`docs/probes/t0drill.md`) says "Not run" (V line 62). That, not the store, is what keeps the learn-by-doing loop dark. Two sub-features are on a different path: repeat suppression (`ladder.repeatCooldownMin`, `ladder.quietAfter`, TASK-137 Done) and the away window (`ladder.awayMin`, TASK-131 Done).
- Consumers in tree (V grep, 30+ files import `internal/decide`): `internal/bot` (runner, `thoughts.go`), `internal/combat`, `internal/watch` (return screen, proposals, policy sheet and preview, unlock risk, Codex, views), `internal/drill`, `internal/pact`.
- Open boxes of TASK-19: AC 4 (rule-file test, built; the box and the gate tick are missing) and AC 5 (`docs/decision-points.md` does not exist, V `ls`: ugrep reports no such file). Neither needs new capability.

## 3. How much do the survival dial and the loadout editor cover?

The goal "learn how the player wants the hero to play" has two mechanisms in the tree: the store asks and generalises (implicit, learned), the policy sheet, loadout and survival dial state it up front (explicit, set once).

Loadout, survival dial (V `docs/loadout.md`, "Editor v2 panels"): the dial Cautious, Balanced, Aggressive is the policy sheet's stance row; three sliders with five word stops move `combat.drinkLifePct`, `combat.chickenPct` and `combat.crowdAbandonN`; the skill bar sets rotation order, lanes and word conditions; `loadout_apply` (advisor Apply) and `loadout_amounts` are earned unlock rows. All offline, nothing live (U for play, doc says so).

Catalogue points against what explicit surfaces set (V `internal/decide/policy_chores.json` rows scanned by script; knob names from the same file and `data/loadout/survival.json`):

| Catalogue point | Policy sheet row (rule-backed) | Survival dial / loadout | Store-only? |
|---|---|---|---|
| `t0.retreat.drink` | `retreat` | dial moves `drinkLifePct`, `chickenPct` (the knobs under the legacy path) | no, covered twice |
| `t0.retreat.repeat`, `t0.leave.safe`, `t0.retreat.lethal` | none | `crowdAbandonN` only partly (an abandon-when-surrounded count, not these asks; U) | yes |
| `t0.unique.fight` (fight or avoid an elite) | none | none (the preview shows the rotation, not the engage choice) | yes |
| `t0.area.toohard` | none (proposezone decides zones, TASK-131) | none | yes, but zone advance is now the hero's proposal |
| `t0.shrine` | none | none | yes |
| `t1.repair`, `t1.restock`, `t1.town.trigger`, `t1.return`, `t1.tp.lost`, `t1.identify`, `t1.potions.buy`, `t1.stash.full` | `repair`, `restock`, `town`, `return`, `tp`, `identify`, `potiontier`, `stash` | none | no, chores are set on the sheet (ADR 0018 item 4: "Chores are not questions") |
| `t1.keep.kind`, `t1.quest.imbue`, `t1.quest.cain`, `t1.gamble`, `t1.journey.floor` | none (`whites`, `sell`, `questhints` rows act on knobs, not on these points) | none | yes |
| `t2.repeat`, `t2.failstreak`, `t2.slowrun`, `t2.bossunsafe`, `t2.reset.game`, `t2.mercenary` | none | none | yes |

Counts (V by the script): 9 of 26 points have a policy-sheet row that writes decide rules; 17 do not. Of the 17, only the drink and retreat family has a second explicit surface (the dial). Fight-time engage choices (`t0.unique.fight`, `t0.shrine`), run-shape choices (`t2.*`), and the loot-keeping and quest choices are asked nowhere else (V: no sheet row, no slider).

Reading (U): the sheet plus dial cover the high-frequency safety and town chores. They do not cover the 17 points, but ADR 0018 deliberately moved the play from "ask during play, learn after N answers" to "set a stance once, answer a few discovery questions on return", and the T0 to T2 points have never been shown to a player because `ladder.enabled` is 0. There is no evidence in the tree that anyone wants those 17 learned.

## 4. Minimal slice, and what stays parked

What unblocks the queue cards, in order of size:

1. **Detach, no code (zero risk).** Remove `dependencies: TASK-19` from TASK-108 and TASK-115. The store is built; the dependency only blocks them in the lane view. Tick TASK-19 AC 4 (the rule-file test exists, V notes) with a note, and change its title or result so the board stops reading "parked" for a shipped package. Card edits only.
2. **TASK-115 slice "answerable after fade" (small, store-side, name: `qlate`).** Instead of `queue.go` plus a contract: make a thought that has faded (the hero already acted on the default, T0 legacy parity untouched) stay answerable once as a late answer that counts (or does not, owner's call), grouped by point. The pieces already exist: `EvLateAnswer` (V notes), the return screen groups `missed` journal lines, `AnswerKind` loops open thoughts. The delta is a retained "faded, still answerable" set with an expiry far above 45 s (for example until the next return visit), a fade that no longer ends the question for the player, and `config.fadeSec` becoming an internal "hero stops waiting" time. About 100 to 200 lines in `internal/decide` plus a return-screen change that is outside `owns` of both cards (U; size from the existing `Thought`/`fade` code at `store.go:455-470,623-632`). This is the direct reading of ADR 0017 D2.
3. **TASK-108 qdensity: drop, not slice.** Its own reopen condition ("only if playsession2 shows a density problem") has not been met: `playsession2` (TASK-134) is not recorded as done in what I read (U, not checked). Its three parts are: fade seconds per variant (becomes moot once qlate lands), variants as data (a design lever for an experiment nobody has scheduled), toohard gating near the Forgotten Tower (a call-site gate; `proposezone` already owns "where next").

Parked and staying parked (needs the live drill and the user):
- Turning `ladder.enabled` on (live drill, `docs/probes/t0drill.md` "Not run"; a hidden-instance live agent, nightly window).
- Stage-2 urgency (data only), TASK-37 and TASK-38 (T1 tidy, T2 runner points, Deferred), TASK-21 live proof.
- `docs/decision-points.md` (AC 5): a doc card for whoever next touches the catalogue; not blocking.
- The 17 points without a sheet row: never wired to a call site.

## 5. Recommendation

**Keep TASK-19 parked, detach the queue cards, and do one small slice (`qlate`) instead of un-parking.** Reasons, all V unless marked:
- The store exists and passes its own gates; un-parking would put an already built card back on a board lane to tick two boxes.
- The only store gap the queue cards expose is "a faded question is dead" (`ErrThoughtFaded`), and that is a store-side change of about one day (U), not the card's learn-by-doing scope.
- The survival dial and policy sheet already carry the "how should my hero behave" job for the highest-frequency choices (9 of 26 points plus the dial knobs), so a larger learn-by-doing push has no demand shown (U).
- The real unlock for the learned loop is the live drill under `ladder.enabled`, which is outside every card above.

Work each option means:
- Un-park all: finish AC 4 and AC 5 (an hour of card and doc work), then the live drill, then the T1 and T2 tidy cards; weeks, and the benefit is hidden behind `ladder.enabled` 0.
- Un-park a slice (`qlate`): the recommended minimum above; re-scope TASK-115 title to "questions stay answerable after the hero acted", owns `internal/decide/store.go` additions plus a test; drop `docs/contracts/decision-queue.md`.
- Keep parked, detach only: edits to two cards; leaves the 45 s fade as the shipped behaviour and ADR 0017 D2 undone on the player-facing side.

Questions for the user: (1) accept `qlate` (a late answer after fade counts) or only a read-only "what I did" digest? (2) Drop TASK-108 for good or hold until the first player session? (3) Is turning on `ladder.enabled` for the live drill wanted soon, since it gates all of this?

## Sources read (V)
`backlog/tasks/task-19`, `task-108`, `task-115`, `task-127`, `task-128`, `task-130`, `task-131`, `task-137`, `task-21`, `task-37`, `task-38` (frontmatter); `docs/adr/0017`, `0018`; `docs/research/decision-point-store-notes.md`; `docs/t0-slice.md`; `docs/return-screen.md`; `docs/proposezone.md`; `docs/loadout.md`; `docs/knobs.md` (ladder.*); `docs/unlock-orderqueue.md` (a different queue: orders, not questions; it does not touch the decide store); `docs/probes/t0drill.md`; `internal/decide/{catalogue.json,policy_chores.json,store.go,doc.go}`; `internal/watch/returnscreen.go`; `data/loadout/survival.json`. Not read in full: `docs/research/decision-point-store-spec.md` (305 lines; I used the notes that implement it), `docs/design/combat-loadout-2026-11-28.md`.
