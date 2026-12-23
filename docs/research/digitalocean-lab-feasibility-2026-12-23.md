# Should lab work run on DigitalOcean droplets? (2026-12-23)

> status: research, card `dolab`. Docs only; nothing was provisioned, signed up for or spent. Tags: V = read from the repo or a public page I fetched (URL and date given), S = derived from a V number, U = unverified or from memory. Target: classic 1.14d. Not legal advice.

## 0. Verdict

**NO, not now.** The fixed local cost of the worker host is already paid, the arms run on it at night with the owner's "full use" budget, and a cloud copy would cost about 20 to 28 person-hours of setup plus about 180 to 360 USD a month to add throughput that the plan target (16 to 20 earned Act 2 runs per 24 h) does not yet demand. The one real pain point, disk at 94 percent, is cheaper to fix locally. Section 5 lists the conditions that flip this to YES and a small capped pilot to run if one of them fires.

Correction to the brief: the earned arms (`tools/provingground/andyrecert.sh`) run the native lab `d2d` binary (the fork, `PG_D2D_BIN`, pinned by `release/fork-pins.json`), not Wine (V: andyrecert.sh lines 21, 50, 131; `docs/process/second-worker.md` section 1 says "Xvfb, Wine: not used: the lab d2d is a headless native binary"). Wine plus a private Xvfb is the older `game.exe` oracle path (`docs/multi.md`, 2.3 GB per instance dir, V `du` today). Only the oracle and parity lanes need Wine. This removes the Wine-on-a-droplet risk from the main workload.

## 1. Workload sizing and cost

Local facts (V unless marked): worker host 16 cores, root disk 1.8 TB, 1.6 TB used, 114 GB free, 94 percent (`df`, today). Arm wall time 12,401 to 19,982 s (3.4 to 5.6 h) for Sorceress earned runs (`docs/process/lab-driver.md` section 3, from results.json of 12-08/12-09). Brief: 8 to 9 concurrent at load 25 to 30, journals 0.5 to 1.4 GB per arm, about 7 GB per 12 min write (U, from the brief, not re-measured). Game data 1.4 GB, 9 MPQs (V `du ~/d2d-lab/data`). Kept night results: one night dir 115 MB, the whole andyrecert cache 92 GB (V `du`); `~/d2d-lab/hero-corpus` is 520 KB (V), so saves and corpus transfer is negligible. Merge queue: 163 items in 24 h, preflight median 123 s (docs) and 143 s (code), whole-repo go test median 271 s (V, `docs/research/merge-queue-profile-2026-12-20.md`).

Per concurrent arm (S): load 25 to 30 for 8 to 9 arms means about 3 load per arm (the arm plus d2d, bot, journal writer), so plan 2 dedicated vCPU and 2 GB RAM per arm (RAM is U: not measured), 10 GB local disk per arm for slot plus journals, then pruned.

Public prices, fetched 2026-12-23 from https://www.digitalocean.com/pricing/droplets (V):

| plan | vCPU | RAM | disk | per hour | per month | fit |
|---|---|---|---|---|---|---|
| CPU-Optimized | 8 | 16 GiB | 100 GiB | 0.25 | 168 | 4 arms |
| CPU-Optimized | 16 | 32 GiB | 200 GiB | 0.50 | 336 | 8 arms (best fit) |
| CPU-Optimized | 32 | 64 GiB | 400 GiB | 1.00 | 672 | 16 arms |
| General Purpose | 16 | 64 GiB | 200 GiB | 0.75 | 504 | more RAM than needed |
| Basic (shared) | 8 | 16 GiB | 320 GiB | 0.143 | 96 | shared CPU, see risks |

Billing (V, same page, which says per-second billing is effective 2026-01-01): minimum charge 60 s or 0.01 USD; snapshots 0.06 USD per GB-month; included transfer 5,000 to 9,000 GiB per plan, inbound free; CPU-Optimized has dedicated vCPUs. Not on the page I fetched (U, from memory): powered-off droplets still bill, so only destroy stops billing; block volumes about 0.10 USD per GB-month; overage egress about 0.01 USD per GiB. Premium CPU variants (NVMe, faster network) had no separate prices in the page text (U).

Monthly budget, one 16 vCPU CPU-Optimized droplet at 8 concurrent arms (S, 0.50 USD per hour):

| mode | hours/month | compute | extras | total |
|---|---|---|---|---|
| 12 h a night, destroyed each morning | 360 | 180 | snapshot of a 30 GB prepared image about 2 (V rate); disk is the droplet's own | about 182 |
| 24/7 | 720 | 336 to 360 (U whether the monthly cap applies to v5) | none | about 340 to 360 |
| burst: only nights with a queue, say 10 nights of 10 h | 100 | 50 | about 2 | about 52 |

Cost per earned arm-hour (S): 0.50 / 8 = 0.0625 USD with all eight slots busy, 0.125 at four busy. At about 4 h per run, one run costs about 0.25 to 0.50 USD of compute; 24 runs a night is about 6 USD. The local fixed cost is power for a box that is on anyway; electricity share is U (a 16-core desktop at load is plausibly 150 to 250 W, so 12 h a night costs roughly 0.5 to 1 USD at typical rates, U). So compute per arm-hour is cheap on both sides; the cloud's cost is not compute, it is setup and operations.

Merge-queue preflights and Go builds do not belong in the cloud: the queue needs a repo mirror, the gate host is already a remote worker, items take 2 to 9 minutes, and a rented 8 vCPU box at 168 USD a month 24/7 (V price) would gain at most seconds per item (S). Verdict for that workload: do not move it.

## 2. Feasibility and licensing

| question | finding |
|---|---|
| Headless render | The lab d2d is headless native, no display (V, second-worker.md). The Wine oracle already runs on private Xvfb at 800x600 in software on the local box (V, `docs/multi.md`); a droplet has no GPU, but our local path does not use one either (U: software rendering speed on a droplet not measured). |
| ptrace / memory read | Oracle runs need ptrace of Wine processes. The local box grants it with a setcap on the helper (V, AGENTS.private.md wording: a break-glass sudo allowed only for that setcap). On a droplet you are root, so setcap or `kernel.yama.ptrace_scope=0` is a provisioning line (U: DO stock images ship Yama default 1 on Ubuntu, U). The native d2d lane does not need it. |
| Network | No inbound needed; outbound ssh or rsync only. Public IPv4 on a droplet is exposed by default: use a cloud firewall allowing only ssh from the owner's address (U). AGENTS.md says nothing may talk to Battle.net; nothing here does. |
| Data transfer | Game data 1.4 GB once (V). Corpus 520 KB (V). Results about 115 MB per night after pruning, journals 0.5 to 1.4 GB per arm if pulled whole (U): at 24 arms that is 12 to 34 GB a night, far below the included 5,000 GiB (V). Pull summaries, leave journals on the droplet and destroy. |
| Licence | The 9 MPQs are the owner's own 1.14d install (AGENTS.md). Copying them to a rented VM is a copy of proprietary game files to third-party infrastructure. Whether Blizzard's EULA allows it is U and is the owner's call; I did not read it for this card and do not conclude. Mitigations that cost nothing: private disk only, destroy after the run, never in a snapshot that is shared or public, no image published. The fork binary and lab patches are private and GPL-sensitive (AGENTS.md); same rule: private only, destroy after. Risk rated medium for the owner to accept or refuse. |
| Secrets | Droplet API token and an ssh key are new secrets; keep them in the owner's secret store, never in the repo (leakcheck would catch hosts and homes). |

## 3. Effort: work list to make a droplet a lab worker

Person-hours are for one worker session (U, estimates, no pilot has run).

| item | hours |
|---|---|
| Image: Go 1.27.3, labrun/ops scripts, Xvfb, d2d binary pinned by `fork-pins.json`, game data, andyrecert/pg scripts; snapshot it | 6 to 8 |
| Provision script (`doctl` or API: create from snapshot, wait for ssh, register as a host in `tools/labdriver/hosts.py` and `labrun`), including the host-capacity and orphan hooks | 5 to 7 |
| Secrets and firewall (token, ssh key, firewall rule), documented without values | 2 |
| Result return: rsync summaries, bind records, ledger ingest (`PG_LEDGER_CMD`), journal pruning | 3 to 4 |
| Teardown and idle-bill guard: destroy on queue empty, hard TTL, a daily "no droplets exist" check, spend alert in the DO console | 3 to 4 |
| Observability: reuse driver.log and `labdriver status`; add a cost line per run | 2 |
| Pilot run, fixes, doc | 3 to 4 |
| Total | about 24 to 31 |

Plugging in: `tools/labdriver` already has host classes with slots and `capacity()` (V, lab-driver.md section 2: Worker 4 slots, M4 1), so a droplet is a third host class, not a redesign. The merge queue is not touched.

Risks specific to cloud (U unless marked):
- Determinism: our runs are seed-reproducible on the same engine (brief; the pin check refuses a different build, V andyrecert.sh line 131). Lockstep d2d is not wall-clock driven (V, labels in the lab-driver doc speak of virtual minutes), so shared-vCPU noise should change speed, not results; but different CPU models (AMD vs Intel, instruction-set choices of the build) could change float results. Needs a one-seed cross-host A/B before any droplet result is counted. Until then a droplet run is Unverified under `docs/process/run-labels.md`.
- Noisy neighbours: shared (Basic) droplets can stall arms and trip the 45 minute STALL watchdog (V, lab-driver.md section 3). Use dedicated CPU-Optimized only.
- Idle billing: a forgotten droplet costs 0.50 USD per hour, 12 USD a day, about 360 a month. The guard in section 3 is mandatory.

## 4. Alternatives

| option | cost | effort | note |
|---|---|---|---|
| Do nothing | 0 extra | 0 | Plan target met by night runs (U: not re-measured this card); disk is the only pain |
| Free disk locally (prune the 92 GB andyrecert cache, slotclean exists, V andyrecert.sh line 41) | 0 | 1 to 2 h | Fixes the 94 percent problem directly |
| Second local box or bigger disk | one-off hardware, price U | 8 to 12 h (second-worker.md exists, V) | No licence question, no idle bill |
| Existing lab machines (Mac mini M4 slot, V lab-driver.md) | 0 | 0 | M4 already a 1-slot host class |
| Hetzner dedicated vCPU, fetched 2026-12-23 from https://www.hetzner.com/cloud/general-purpose (V) | CCX43 16 vCPU 64 GB 0.3766 EUR per hour, from 234.99 EUR per month (HEL1, excl. VAT); CCX33 8 vCPU 0.1891 EUR per hour | same as DO | About 25 percent cheaper than DO CPU-Optimized per vCPU; EU region, ordering buttons showed "currently unavailable" on the page (V) |
| Other clouds (AWS, GCP spot) | U, not fetched | same plus bills complexity | Not recommended: egress and idle-bill surface |

## 5. Pilot plan and flip conditions

Flip to YES if any of these holds (all measurable, none true today to my knowledge):
1. The local worker is unavailable to the lab more than about 3 nights in 7 (owner gaming, desktop use) and the earned-run queue backs up more than two nights.
2. The owner raises the target above what 8 to 9 slots deliver in the window (more than about 25 earned runs per 24 h), or wants Act 3 to 5 sweeps (frozen today, V AGENTS.md freeze).
3. Disk cannot be freed and the owner will not buy storage (the 94 percent case).
4. The owner has read the Blizzard EULA and accepts putting the game data on a private rented VM.

Minimal pilot if one fires (cap 25 USD, about 8 h of work for the first slice):
- One 8 vCPU CPU-Optimized droplet (0.25 USD per hour, V), snapshot-built image, one arm then a 4-arm parity set, dedicated CPU only.
- Measure: wall time per run vs local; same seed on droplet and local: identical results.json (determinism A/B, the gating test); journal write rate and disk use; CPU per arm; egress; time from create to first minute-line.
- Cost cap: 25 USD total (100 droplet hours); stop at 20 USD. Kill switch: `doctl` destroy by tag, a TTL job that destroys any droplet older than 6 h, and a DO spend alert at 20 USD.
- Result counts as Verified only if the cross-host seed A/B matches; otherwise the cloud stays mechanics-only.

## 6. Not done and open questions

- Not fetched: DO bandwidth and volume pages (fetch of the docs billing page returned nothing on them), so those rates are U.
- Not measured: RAM per arm, software-render speed on a droplet, determinism across CPU models.
- Electricity cost of the local box is U.
- The EULA was not read; legal stance is the owner's.
