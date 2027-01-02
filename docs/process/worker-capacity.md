# Worker capacity

> status: the capacity rules proper moved to the private ops repo (d2lod-ops, `docs/process/worker-capacity.md`, not part of the public tree); the builder hang notes and memory rules below (2026-11-21) stay here as the public record. Capacity numbers below are machine guards, not a load policy (owner Q16, 2027-01-01).

Update 2026-11-01 (tuning card): the capacity check now has a bounded form (about 7 s, one verdict line OK / BUSY (cpu) / BUSY (io) / NO) in the private ops tools.
Sustained I/O wait (>= 40 percent over two samples) counts only when a local disk is really busy; wait from tasks stuck on network mounts is reported as phantom and ignored.
Builds should run through the nice and CPU-quota wrapper and the compiler cache described in the private ops tuning doc.

## Builder memory rules

Source: the builder hang of 2026-11-21 (about 45 minutes): the build container (8 GiB memory cap, 6 CPU) hit its limit, the kernel killed 15 of 16 headless Chromium processes while many `cc1plus` compiles ran beside them, the cgroup thrashed (load about 234) and ssh, the NAS API and the forge stopped answering until a reboot.
- Build parallelism is capped at 4: every job under the lane wrapper gets `CMAKE_BUILD_PARALLEL_LEVEL=4`, `MAKEFLAGS=-j4` and a `ninja` shim at the head of PATH that adds `-j 4` unless the caller passed its own `-j` (override: `BLDR_JOBS`). `go test -p` and `GOMAXPROCS` are unchanged.
- Headless Chromium never runs beside a parallel build. `tools/lib/heavy-guard.sh` (`heavy_guard NAME`, exit 3 with a message) refuses to start unless, on the builder, the job runs in the `long` lane, `free -m` shows at least 3000 MB available, and no `cc1plus`, `ninja` or `ctest` process runs. `tools/uishots.sh` uses it; every new browser harness must source it first. Offline test: `sh tools/lib/heavy-guard-test.sh`.
- The `long` lane already pauses its job below 700 MB available and starts only at 2500 MB or more. The `main` lane (merge gates, 45 minutes) has NO memory guard, only the load guard for merges; it is protected by the cap above and by the browser rule (browser harnesses refuse in `main`).
- The container memory limit is to be raised to about 12 GiB: pending with the owner (the NAS container template), not done by agents. (Note 2027-01-01: the owner's memory notes say 12 GiB has applied since 2026-11-21; the live limit is UNVERIFIED here, check it before relying on either number.)

## d2dslot load refusal (2027-01-02)
`tools/d2dslot.sh` refuses a slot >= 4 on load only above `D2D_LOAD_PER_CORE_MAX` load1 per core, default 2.8 (about load1 45 on 16 cores; was a fixed 2.0). This is a tool environment variable, not a bot knob. It is a machine guard against queue collapse, not a load policy: lab work runs at nice 19 through any load and stops only for a Steam game or the owner on the desktop, and the coordinator manages load through the gate slot. The memory, iowait, PSI and idle+nice checks are unchanged. Tested by `bash tools/d2dslot-test.sh load` (V, shell test, not live).
