# Architecture review 2026-12-20: index

> status: R3 is the final design; R2 is partly withdrawn by C2 and R3; the owner decisions of 2026-12-20 are in docs/decisions.md. These files are the review record, copied unchanged except for leakcheck generalisation (host, path and name wording; numbers and findings untouched).

## Reading order
1. R3-final.md, section 0 first: final design and plan (round 3 of 3).
2. R2-design.md: design and staged migration plan (round 2); partly withdrawn, read it together with C2 and R3.
3. C2-challenge.md: independent adversarial challenge of R2.
4. R1-honest-state.md: honest state of the Go codebase and hypothesis verdicts (round 1, not a design).
5. MANDATE.md: the owner's request and scope.
6. Evidence, read on demand:
   - E1-structure.md: structure and churn of the repo.
   - E2-decision-layers.md: map of the bot's decision layers.
   - E3-levers.md: census of levers (knobs and rules).
   - E4-failures.md: bot failures caused by our own rules or structure.
   - E5-performance.md: performance measurements.
   - E6-safety-net.md: what could prove a refactor changed no behaviour.
   - E7-mechanism-panel.md: mechanism panel over saved earned-arm logs (its helper scripts are not in this folder).
   - E8-trips-scrolls.md: anatomy of town trips and where portal scrolls go.
   - E9-emitters-arbiter.md: safety verdicts by emitter, arbiter shadow agreement.
   - E10-supply-sheet.md: supply sheet for Sorceress and Paladin.
   - E11-knob-growth-d2d-sample.md: knob growth from git, one d2d process sample.
   - E12-round3-probes.md: round 3 probes P3 to P7.

## Tag legend
- V: verified, the author ran or read the named file, command or record in that round.
- S: seen in an evidence file or doc, not re-checked.
- U: unverified, not checked, or the author's judgment.

Scratch scripts and raw row files named in the texts lived in the reviewers' scratch space and are not part of this record.
