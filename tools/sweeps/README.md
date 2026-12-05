# tools/sweeps

Standing route sweeps (card sweepnight). The page is [docs/process/route-sweeps.md](../../docs/process/route-sweeps.md).

- `nightly.sh [sweep run flags]`: builds `d2scenario` and `d2bot`, sets the lab environment like `tools/provingground/run.sh`, runs `d2scenario sweep run` niced to 19, hands alarms to `$SWEEP_ALARM_CMD`.
- `com.didle.sweepnight.plist`: PROPOSAL of a user launchd agent for the Mac mini lab (not installed by the repo; the file says where it goes).
