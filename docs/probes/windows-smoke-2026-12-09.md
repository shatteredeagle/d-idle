# Windows smoke 2026-12-09 (card winsmoke): not run, the PC was unreachable

> status: current. Tags: V seen, S from code, U not run.

- V: `ssh` to the test PC timed out from 13:2x EST on (first call, then repeated at 13:3x and 13:4x). After a wake-on-LAN packet (the documented broadcast in the ops docs) the PC answers ping (about 23 ms, 0% loss) but TCP port 22 does not answer (connect hangs): it is awake and its ssh server is not reachable (stopped, a different OS or a firewall profile; not investigated: no scanning, no remote repair).
- Consequence: the 30-minute smoke of the draft `didle-v0.1.6` Windows zip was NOT run. Everything about Windows behaviour (SmartScreen or antivirus prompts, spaces in paths, firewall prompt, DLLs, console window behaviour) is U for 0.1.6; the 0.1.4 results in `bundle-windows-soak-0.1.4-2026-12-03.md` still stand for those topics.
- V offline: `tools/winsoak_test.sh` passes (fake ssh, scp, gh). The release assets exist (`didle-0.1.6-windows-x86_64.zip`, `SHA256SUMS`, V `gh release view`); the download was not done.
- To run it: when `ssh` to the PC answers, `tools/agentrun.sh winsmoke --ttl 5400 -- tools/winsoak.sh smoke`.
