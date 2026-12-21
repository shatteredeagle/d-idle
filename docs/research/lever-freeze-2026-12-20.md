# Lever freeze (2026-12-20)

> status: current. Source: architecture review R3 section 5.5; owner approved the NOW set and the freeze on 2026-12-20 (card lanedec-freeze). The `docs/decisions.md` line is filed by the coordinator.

Applies to lane-bot, lane-hero and lane-lab from today. Text as approved:

1. No new knob for play behaviour, default on or off, unless the same card deletes one in the same knob file. The count in `docs/knobs.md` may not rise.
2. A fix for a measured failure is exempt from rule 1 for ONE knob, if the card names the failure (arm, log line, count), names the panel metric it should move and the reading before, and carries a removal date at most 14 days out. On that date the knob becomes a constant or the card is reverted. `bot.crowdTripBreakMin` on `crowdtrip` is accepted under this rule; its date is 14 days after merge.
3. A value SoloLeveling also has goes into the class or profile data with their value and file line beside it. It is not a knob.
4. An arm runs the scenario row and nothing else. A treatment knob is one knob, declared in `ARM.txt`, with its control arm on the same pin and seed set. The four baseline knobs (`bot.castGuardMode`, `route.brokeWaiveMin`, `bot.deathPauseResumeMin`, `quests.autoRetryNoCap`) are not carried by new arms (A3 answered 2026-12-20).
5. One behaviour change per arm group. Two fixes that land the same day are read on two consecutive groups, or the reading is recorded as "bundle, not attributed".
6. No default flips without a reading on the new panel. "Merged, not verified live" cards are not counted as fixed in any state summary.
7. Nothing in this freeze blocks a revert.

Owner decisions of the same day: the Sorceress experiment is approved (card sorcexp); the arbiter shadow is retired from the tick (card shadowout, A5); the four arm-baseline knobs are dropped from new arms (cards cfg3way, cfg3waychk, A3).
