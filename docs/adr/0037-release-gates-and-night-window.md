---
status: accepted
date: 2026-12-10
decision-makers: user
---
# 0037: Release gates for the soaks and the night window

> Item 3 (night window) is superseded 2027-01-01 by the owner (docs/decisions.md section 2027-01-01, question 2): open all day, hidden nice 19, stop only for a game or the owner at the desktop. Items 1, 2, 4 and 5 stand (item 2, the Andariel table, is refined by the 2026-12-14 G1 line, batch item (a) and the 2027-01-01 question 8: G1, 5 of 10 for 0.1.9 (waived 0.1.9 and 0.1.10), 8 of 10 after, states MET, STALE, MISSING, Earned only; item 5 executed). The Consequences sentence on the new window is historical. The capacity rules proper live in the private ops repo (worker-capacity.md here is a stub). Read item 5 and item 2 with the 2027-01-02 rcdrop line of docs/decisions.md (a STALE or MISSING gate blocks the release; G6 and G8 are never waivable; waivers so far: 0.1.7, 0.1.8, 0.1.9 and 0.1.10).

Source: owner decisions of 2026-12-10 (D). Item 4 is a coordinator choice, not an owner decision (C). Amends [ADR 0027](0027-proving-ground-gate-and-night-window.md) (night window and run cap for heavy lab runs). Builds on [ADR 0036](0036-idle-vs-play-balance.md) item 7 (lab runs use a player stand-in).

## Context

ADR 0036 made the hero wait for the player at the first player-owned wall, so a shipped-config soak no longer measures progression. The release gates and the lab window needed to match.

## Decision Outcome

1. **Shipped-config 8 h soak (D).** It passes when the hero parks cleanly at the first player-owned wall with no crash, memory, disk or death problems. Progression is judged only on the stand-in soak (`DIDLE_DEV` with scripted taps).
2. **Hard gates for the stable release (D).** The Windows 8 h soak is not a hard gate; a Windows smoke is enough. The Linux and macOS 8 h soaks and the Andariel table (8 of 10 per class on the shipped engine) stay hard gates.
3. **Night window (D).** the worker host allows unlimited concurrent heavy lab runs from 00:00 to 08:30 EST. This replaces 23:00 to 07:00 and the 3-run cap of ADR 0027 for heavy lab runs. Per-package nice 19 work stays allowed at any hour.
4. **Stand-in h4 floor (C).** The stand-in h4 floor is record-only: it is written to the run record and gates nothing. A coordinator choice; the owner may overrule it.
5. **Stable plan (D).** Stable 0.1.7 is the 0.1.6 rc contents with only version, seq 8, channel stable and notes changed, so evidence bound to commit 1767faa24 and config hash bfaf8094fdc6 carries over. Config-hash-changing branches (opener1 Sorceress default build, andyarms dark Andariel knobs) are held until after the cut and ship in 0.1.8.

## Consequences

Release checklists and the capacity doc must use the new window and gate list; the Windows soak lines become "smoke". Docs that still say 23:00 to 07:00 are stale where they speak of heavy lab runs.
