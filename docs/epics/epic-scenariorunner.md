# Epic: headless scenario runner in our d2d fork

> status: current, 2026-12-17. Owner order: build it, all five asks, prove identical hashes. Plan: [../research/scenario-runner-build-plan.md](../research/scenario-runner-build-plan.md). Fork code is not in this repo.

The five asks: Driver interface (socket only in a fork adapter), tick stepping with no wall clock, JSON scenario file, setup operations sealed at tick 0, event log and state hash at fixed ticks.

Success test: two runs of one scenario give the same event log and state hash at fixed ticks; N=5 parallel runs identical.

Phases (one card each, chained): P1a `srp1a` (done, GO), `sr-p0-merge`, `sr-p1b-clock`, `sr-p2-loader`, `sr-p3-hash`, `sr-p4-driver`, `sr-p5-proof`, `sr-p6-split`. Kill criteria K1 to K5: plan section 6. Nothing is posted to GitHub or the maintainer without the owner's go.
