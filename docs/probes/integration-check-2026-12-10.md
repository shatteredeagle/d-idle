# Integration check, 2026-12-10

Scratch merge on origin/main (56d5baf74, already holds gateglobs, act2m4, decisions1210b, storagesurvey4) of, in order: notes018, hcwire, decomp60, summfix, act34auto, hopreview, act3town, winfix, towerguard. Held branches skipped.

- Conflicts: none (all merges clean, no manual resolution). V.
- `go run ./cmd/effcfg --app --check`: 12 features and 2 off items hold, config bfaf8094fdc6 = release/gates.json. V.
- go vet of internal/task, questboard, boss, combat, bot, cmd/d2bot: clean. V.
- go test -p 1 -count=1: questboard, boss, combat, bot ok. Two failures:

1. internal/task TestAct3HopKilledButInTown (added by hopreview, pins the old behaviour: killed Mephisto but in town hops nothing). act3town flips that behaviour. Known ordering item. Fix: act3town must update (invert) that test in hop_failure_test.go, or hopreview must drop it; whichever merges second owns the change.
2. cmd/d2bot TestProductionTypesSatisfyTheRunnersOptionalInterfaces: hcwire adds `Fighter.SetHardcore` (internal/combat/fighter.go) and bot/mode.go:128 asserts it, but `fighterAdapter` in cmd/d2bot/adapters.go does not forward it, so the hardcore overlay is silently off in production. Fix in hcwire: add `func (a fighterAdapter) SetHardcore(on bool) { a.f.SetHardcore(on) }`. (hcwire alone also fails this test; not a pair issue.) Not checked whether origin/main plus hcwire alone already fails: the adapter has no SetHardcore on main, so it should.

Not verified live.
