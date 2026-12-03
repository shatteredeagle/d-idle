# Merc rehire actor (dark, card hireactor)

> status: offline code, ships dark. Policy: `merc.ShouldHire` + knob `merc.rehireRatio` (default 0, docs/knobs.md). Research: docs/research/merc-revive-economics-2026-12-02.md.

## What exists
- `internal/d2dmerc/hire.go` `Hirer`: finds the hireling in `npcs`, opens the menu, reads the lines, clicks the line that contains "hire" and not "resurrect" (by text; `town.Hire` clicks a fixed index and can land on Resurrect), reads the window rows through a `Rows` func, and `Hire(row)` re-reads the rows (price changed: refused), checks pack gold, clicks the row and proves the purchase by gold falling and a merc code in `state`.
- `cmd/d2bot/mercwire.go` `rehireStep`, called at the start of `reviveStep`: only when `merc.rehireRatio > 0`, the merc is known dead and bare (`GearBlocksReplace` false), then `ShouldHire` picks the cheapest qualifying row. Any failure falls back to the revive path (window unreadable) or backs off one town visit (hire failed). The Act 2 `hirer` of `HireStep` is a separate field and is never used by the rehire.
- Production state: `Hirer.Rows` is nil (d2d cannot read the window rows, docs/d2d-probes.md section 4), so `Window` returns `ErrNoOffers` before touching the game. The rule cannot act until a row reader is plugged in. That reader (screen read of the 490x350 window or a d2d verb) is NOT part of this card.

## Assumptions, all UNVERIFIED (U) until the live check
1. The hirer menu has a line containing "hire" and, while the merc is dead, a line "Resurrect <name>: <cost>" before it (S/V read upstream, docs/research/hire-window-trace.md Q1.3; never seen on d2d, no merc died there).
2. `d2dctl.HoverClick` on that line opens the hire window (town.Hire needed a hover plus pauses, V live, via the old input path).
3. Row geometry x 400, y 136 + 33 n + 3, 7 visible rows (copied from `town.MercRow*`).
4. Paying a row while a dead merc is owned retires the dead one and the new merc shows in `state merc=` (a non "-" code).
5. `state gold=` is pack gold only, the game may also pay from the stash; the actor refuses when pack gold is below the price and the wiring withdraws from the stash first.

## One live check on a hidden instance (checklist, nothing was run)
Character: throwaway, clvl 8+, a dead bare merc, 1500+ gold carried, standing in the hirer's act town, `merc.rehireRatio` 3, a Rows reader plugged in.
1. Dump `menu` with the dialog open: record the lines in order and their text (assumption 1).
2. The click lands on "hire" (the window opens, no gold taken) and a screenshot shows the rows at the assumed coordinates (2, 3).
3. Click one row: gold falls by that row's price, `state` shows a merc code, the dead merc is gone (4).
4. Repeat with a menu where Resurrect is listed first and confirm the revive gold was not taken.
Log line to keep: `merc: hired class=... price=...`.

Tests: `go test -p 1 ./internal/d2dmerc ./cmd/d2bot` (`TestHire*`, `TestRehire*`; Sorceress and Paladin).
