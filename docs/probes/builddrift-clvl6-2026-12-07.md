# build-drift at clvl 6, seed 2711 (2026-12-07)

> status: finding, fixed by card builddrift2 (internal/leveler/drift.go).

Run: earned Sorceress, table sorceress_normal30_atk. Line: WARN invariant build-drift 15:16:01, fired once, never again.

What happened (VERIFIED from the bot log):
- clvl 2 to 5: Fire Bolt +1 each level (4 hard points; Fire Bolt 1 is the free start skill, not counted).
- 15:15:37 clvl 6: the plan spent `+1 Static Field` (the clvl 6 row). The Den of Evil point was not held yet.
- 15:16:01: the Den reward arrived; the check saw FB 4 + SF 1 spent with 1 quest point held. Drift walked the table with that quest point counted, and the table puts the Den point (clvl 5 row, quest-tagged) before the clvl 6 Static Field, so it wanted Fire Bolt 5, Static Field 0. The planner then spent the Den point on Fire Bolt (log line right after), giving Fire Bolt 5 + Static Field 1, the table's first 6 points. Later levels followed the table.

Verdict: false positive. A point the hero does not hold cannot be spent, so the table's order cannot hold when a quest is done after the next row's level. The planner was right (the point was not held back wrongly; the next row was buyable); the invariant was order-sensitive to the quest arrival time. Fix: skillDrift accepts any walk of the table with 0 to QuestPts quest points counted; real drift (a later row's skill) fits none and still fires.
