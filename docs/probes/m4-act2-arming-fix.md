# M4 earned Act 2 runs: the play-time cap park and its fix (2026-12-10)

Tags: V = read from code or a run log, U = unverified.

- Problem (V): the scenario runner does not set D2BOT_RUN, so the shipped 60 minute play-time cap (docs/playcap.md, data/playcap/playcap.json) is live in a row. It counts the lockstep clock (about 99x), and only an accepted dashboard POST resets it. The tapper POSTs only when a quest is startable, so a hero with nothing startable (seed 3800, "too_hard") parked in town ("Parked: waiting for you") within minutes.
- Why Act 1 recert rows were fine (V by reading): short runs with a Start tap always due.
- Fix: the tapper stands in for the player and POSTs `/api/playcap/resume` every `D2SCEN_PLAYCAP_RESUME_S` virtual seconds (default 600, 0 = off), the same stand-in as macsoak.sh `SOAK_TAP_S`. A legal player input, no game-state write (CRUTCH RULE). Setting D2BOT_RUN instead is rejected: it also turns off quest givers, the vault and the app gear policy.
- Arming recipe: launch from a build that has this change (a worktree of agent/m4relaunch or main after the merge); check `grep -c "playcap resume" <run>/out/*.taps.log` grows and `Parked: waiting` is absent in the bot log a few minutes in.
