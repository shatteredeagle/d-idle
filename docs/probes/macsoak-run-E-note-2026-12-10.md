# Mac stand-in soak run-E (0.1.6 rc), replaces run-D

> status: current note for gate G3 evidence. Not the G3 evidence file (that is `docs/probes/mac-soak-0.1.6-*.md`, written from the evidence script).

Run-D was aborted by the old hard h4 tripwire ('h4: clvl 9 < 10') at 13:03 EST after 24 of 48 samples, other criteria PASS incl. 9-config, because the M4's copy of `tools/macsoak.sh` predated the h4 record-only change. Replaced by run-E from 13:10 EST.

- Same bundle (sha256 9860ced38cffd8a9781777bede1fcdaad470b29ae0765015be9a67ffaa5b89fc, bot 1767faa24, cfg bfaf8094fdc6), hero Macsoake (Sorceress), DIDLE_DEV=1 SOAK_TAP_S=1200, TRIP_SHIPPED=0, 8 h, 48 samples. Planned end 21:10 EST.
- Script: the current `tools/macsoak.sh` of origin/main (6fb9d04fe) copied to `~/macsoak-0.1.6/tools-E/` on the M4 (the C soak still reads `tools/macsoak.sh`, untouched). Launcher `~/macsoak-0.1.6/run-E.sh`, game copy `~/Games/Diablo II soak-E` (MPQs only), agent `macsoak016e`.
- The act2m4 launcher keys on run-C and run-D 'stop exit' only (run-D has one), so run-E does not delay the earned Act 2 runs.

Evidence after run-E stops (any letter works for the stand-in dir; `STANDIN_RUN` only changes what `--fetch` copies, default D):

    MAC_LABRUN_HOST=<labrun name of the Mac worker> STANDIN_RUN=E tools/macsoak-gate-evidence.sh --fetch
    tools/macsoak-gate-evidence.sh ~/.cache/g3prep/final/run-C ~/.cache/g3prep/final/run-E

Run-D's out/ stays on the M4 as the record of the aborted run; it is not used for G3.
