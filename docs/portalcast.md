# Portal cast guard: is there a cast term in the exposure? (card portalcast)

> status: research note, hero lane, 2026-12-31. Tags: V = read from code or a doc in this tree, S = secondary (a doc's claim), U = not verified. Offline only; no log was read.

## Question
Fabletrack gate 3 wants fewer than 2 portal cast refusals per virtual hour; arms showed 8.5 to 18.5. The click path has no cast (S, `git show 11bc21171e:docs/research/portal-op-animation-trace.md`, branch agent/opanim: pack click, no busy time, no OP vulnerability). Should the cast term of `ExposureSec` be 0?

## Which mode ships, which exposure each path gets (V, code read)
- `bot.castGuardMode` ships 0 (`internal/env/tuning_bot.go`, `[dark-launch]`, Default 0). Mode 3 (guardone, the measured 3.5 s) is dark.
- Mode 0 (`castGuard`, `internal/combat/castguard.go:70`): `ExposureSec = (bot.portalCastMs + bot.portalWalkMs) / 1000`. Since card portalms the defaults are 2000 + 2000, so **4.0 s** (the 6.0 s in the threatobs refuselog lines predates portalms). The refuselog arm data (exposureSec 6) therefore does not describe main today.
- Mode 3 (`castGuardOne`): the constant `guardOneExposureSec` 3.5 s. Mode 1 and 2 have no exposure term.
- `Blocked` multiplies `min(static, obsDps)` by that exposure and refuses at `LifeFrac` (0.5) of current life (`internal/resource/castguard.go`).

## The 2000 ms "cast" is already walk plus load (V code, S measure)
The knob is documented as cast time, but its 2000 default came from the lab read "cast-to-town median about 2 s" (card portalms), and the 3.5 s mode-3 figure is the p75 of the measured decision-to-zone time of 716 trips (median 2.60 s). Both measure click, walk into the portal and area load, which is the whole exposure. With a cast of 0 the true click has nothing to add, so 2000 (cast) + 2000 (walk) counts the same seconds twice, but the sum, 4.0 s, sits only 0.5 s above the measured p75 3.5 s and 1.4 s above the median.

## Verdict: not confirmed
Setting the cast term to 0 would give 2.0 s, which is below the measured median of the whole trip (2.0 to 2.6 s) and well under p75 (3.5 s). That weakens a safety guard for a hero that dies, on the strength of a label, not a measurement. Refusals scale with the exposure linearly, so 4.0 to 2.0 would halve them at best; the gate needs 8.5 to 18.5 down to under 2 (4x to 9x), which this cannot deliver alone, and the data behind it is the 6 s era. No code is changed. Also `bot.portalCastMs` has Min 500, so 0 is not reachable by the knob; and `internal/env/tuning_bot.go` is bot lane.

## Proposal (owner / bot lane, not applied)
1. First read the real number: lab card portalmsproof (TASK-75804) measures refusals per vh at 4 s against the 6 s arms. Do nothing before that read.
2. If the owner wants the exposure to be the measured trip and not a sum of two guesses, the honest form is one knob `bot.portalTripMs` (default 3500, the p75) used by mode 0 as well, with `portalCastMs` retired; that is a bot-lane knob change plus a config-hash move. Alternatively promote mode 3, which already uses 3.5 s and a waiver at the chicken line.
3. The observed-damage cap and `portalLifePct` are the other levers (threatobs doc, options 2 and 3); owner call.

## Lab read that closes the card (not done)
Refusals per virtual hour on a `level.fresh-andariel-sorc-b` group (earned run, `writes after start: 0`) against gate 3 (under 2), at 4 s exposure, and at 3.5 s with mode 3 as the pair.
