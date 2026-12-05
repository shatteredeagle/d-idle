# shrinewell (TASK-2028), 2026-12-05

Tags: V = checked by a test run in this card, S = read in a doc, U = unverified live.

- Idea: Kolbot's shriner takes health, mana, refilling and experience shrines and wells by rule while walking (S, deep read section 8). Table and numbers are ours.
- Landed (V, `internal/bot/shrine.go`, `shrinerules.json`, `shrine_test.go`): a data table of kinds and the need that makes each worth taking (life below 80 or 85 percent, mana below 80 or 85 only for a class whose `ManaNeed` is above 0, an experience bonus when none runs or under 30 s is left), never while a boss is near; an unknown kind or class is an error. Tested with Sorceress and Barbarian (mana kinds differ), Paladin and the boss case.
- NOT done (U): AC 1 (count shrines and wells per Act 1 game from lab metrics) needs a live read that this run did not do; the mapping from objects.txt ids to the kind names is unknown, and the walk does not call `ShrineWanted` yet. The decision is ready; the wiring waits for the count and the id map.
