# Monster record seed step D1 (FUN_0057b7d0 at 0x57bc47) against d2d

> status: DRAFT (card critd1, TASK-76244). Verdict pending.

Question: does d2d take the one rand(1) seed step on the attacker's seed that game.exe takes at 0x57bc47 in every record build? Lead D1 of docs/research/decomp-row27-trace.md.

Plan: (1) full read-only search of d2d upstream main; (2) grep existing docs for runs of FUN_0057b7d0; (3) verdict and oracle plan.
