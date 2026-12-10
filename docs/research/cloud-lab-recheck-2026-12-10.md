# Cloud versus the worker host for the Andariel recert and the Windows/macOS soaks (recheck, 2026-12-10)

> status: research, nothing purchased, no account created. Replaces the sizing of `docs/research/cloud-lab-runs-2026-12-08.md` (its price tables stay valid; its 1.5 h per run is wrong by 3 to 6x for the recert). Tags: V = fetched today from a vendor price API or page (URL given) or read from a repo doc, S = snippet or secondary, U = unverified or my arithmetic. Classic 1.14d, D2R not involved.

## 1. Measured run times replace the 1.5 h guess

| Fact | Value | Tag |
|---|---|---|
| Paladin earned run | 64-96 wall min | S (`docs/probes/andyrecert-runbook.md` quotes the phase 2 doc; the phase 2 results doc itself gives only virtual minutes, median 404-456, and not wall time) |
| Sorceress earned run | 318-490 wall min | S, same |
| Recert queue | 10 per class (seeds 6100-6119), spares 6120-6123 Paladin, 6130-6133 Sorceress | V runbook, branch `agent/andyrecert` |
| Cost of one run | 1.2 cores; knee K=8 on 16 cores (speed 79 percent of baseline), default pool 7; K=10-12 collapse to 19-40 percent | V `d2lod-ops/docs/process/worker-compute.md` "Scaling" (one noisy measurement, no clean K=6) |
| Soaks | real time, `lockstep:false`, 8 h each, one game plus bot | V `docs/probes/linux-soak-0.1.6-2026-12-09.md`, `mac-soak-0.1.5-final-2026-12-08.md` |

Recert work: mean case 10x400 + 10x80 = 4800 slot-min = 80 slot-h; worst case 10x490 + 10x96 = 5860 = 98 slot-h; add one or two VOID spares (a Sorceress spare is another 7 to 8 h) so plan 95 to 110 slot-h (U arithmetic). The earlier doc's 76 runs x 1.5 h = 114 slot-h looked similar but hid that a Sorceress run is the whole night.

## 2. Prices fetched today (2026-12-10)

| Item | $/h | Tag | Source |
|---|---|---|---|
| Azure Spot Linux `D32as_v5` eastus2 (32 vCPU) | 0.2547 | V | `https://prices.azure.com/api/retail/prices?$filter=armRegionName eq 'eastus2' and armSkuName eq 'Standard_D32as_v5' and priceType eq 'Consumption'` (effective 2026-09-01) |
| same, on-demand Linux | 1.376 | V | same API |
| Azure Windows `D4as_v5` (4 vCPU, 16 GB, licence included) on-demand / spot | 0.356 / 0.0659 | V | same API, productName "Dasv5 Series Windows" |
| Azure Windows `D8as_v5` (8 vCPU) on-demand / spot | 0.712 / 0.1318 | V | same API |
| AWS Windows `c6a.xlarge` (4 vCPU) on-demand, us-east-2 | 0.337 | V | `https://b0.p.awsstatic.com/pricing/2.0/meteredUnitMaps/ec2/USD/current/ec2-ondemand-without-sec-sel/US%20East%20(Ohio)/Windows/index.json` (Linux same type 0.153) |
| AWS Windows `c6a.2xlarge` on-demand | 0.674 | V | same feed |
| AWS EC2 Mac dedicated host: `mac2` (M1) 0.65, `mac-m4` 1.23, `mac-m4pro` 1.97, per host-hour, us-east-1 and us-east-2 | see section 4 | V | `https://b0.p.awsstatic.com/pricing/2.0/meteredUnitMaps/ec2/USD/current/dedicatedhost-ondemand.json` |
| EC2 Mac minimum | 24 h allocation and billing, per second after | V | `https://aws.amazon.com/ec2/dedicated-hosts/pricing/` and `https://aws.amazon.com/ec2/instance-types/mac/` ("24-hour minimum allocation period to comply with the Apple macOS Software License Agreement") |

AWS Windows spot was not priced (spot history needs an account, U). Spot is risky for an 8 h soak anyway (section 5).

## 3. (a) Andariel recert: nights to finish

Owner decision (coordinator message 2026-12-10, U for the exact wording): the worker host allows unlimited runs 00:00-08:30 EST, so the window is 510 min. That fits a 490 min Sorceress (the runbook's `drain` start rule, whose 23:00-07:00 window of 480 min never started one) with 20 min to spare, but a slowed run (K=8 gives 79 percent speed, so 400 min becomes about 506) sits at the edge. `drain` and its window constants must be updated to 00:00-08:30 (not changed here). Rows below are the baseline; cloud is the comparison.

| Option | Concurrent | Wall to finish | Nights | Dollars | Owner setup | Main risks |
|---|---|---|---|---|---|---|
| Worker host, 3 concurrent (old runbook plan) | 3 | 80-98 slot-h / 3 = 27-33 h, in 8.5 h windows | 4 (5 with a VOID spare) | 0 (electricity) | 0; one launch line per night | other agents' load (load1 44 seen on 2026-12-08, V old doc); a Sorceress at the 480 min edge goes VOID if the window cuts it |
| BASELINE: worker host, 6 concurrent | 6 | about 14-16 h | 2 nights (6 Sorceress, then 4 Sorceress plus 10 Paladin); 3 if a 20 percent slowdown pushes 400-490 min to 500-610 min, past the 510 min window | 0 | 0, plus one night with a K=6 speed reading (no clean K=6 exists) | speed cliff nearby; also kills other agents' headroom; any speed change is a confound for deaths (phase 2 already saw host load confounded with deaths) |
| Worker host at the knee | 8 | about 10-12 h | 2 (tight: 79 percent speed puts a 400 min Sorceress at about 506 min, inside 510 only barely) | 0 | 0 | K=8 is the measured edge; the default pool is 7 |
| Azure Spot `D32as_v5`, 12 slots (0.4 run per vCPU) | 12 | wave 1: 12 Sorceress (10 plus 2 spares) about 8.2 h; wave 2: 10 Paladin about 1.6 h; total about 10 h | 1 | spot about $2.6 (0.2547 x 10 h); on-demand about $13.8 (1.376 x 10 h); a 1.5x slower core: about $3.8 / $20.6 | 30-60 min (account, payment, 32-vCPU spot quota) plus 1-2 h agent work (image, libs, rsync 1.4 GB data, binary, calibration seed) | eviction kills an 8 h run with no checkpoint; speed per cloud vCPU unmeasured; game data and the private engine binary on a vendor disk |

Cloud arithmetic: 100 slot-h x 2.5 vCPU = 250 vCPU-h, so the spot bill is about $2 plus tails regardless of size (U); the on-demand fallback is 5.4x that. AWS `c6a.12xlarge` spot is the old doc's number (about $3.9 for 76 short runs, V derived), so at 250 vCPU-h expect about $3 to $4.

## 4. (b) Windows 8 h soak and (c) macOS 8 h soak

| Option | Hours billed | Dollars | Owner setup | Risks |
|---|---|---|---|---|
| (b) Azure Windows `D4as_v5` on-demand | 8 soak + 1.5 setup = 9.5 | about $3.4 (0.356 x 9.5) plus a 128 GB disk under $1 (U) | 1-2 h: account, RDP, copy bundle and game files (1.4 GB), install | see below |
| (b) Azure Windows `D4as_v5` spot | 9.5 | about $0.6 | same | eviction ends the soak; a soak is judged on an uninterrupted 8 h, so not worth it |
| (b) AWS `c6a.xlarge` Windows on-demand | 9.5 | about $3.2 (0.337 x 9.5) | same, plus an on-demand vCPU quota (default for new accounts is small, S, U) | same |
| (b) `D8as_v5` / `c6a.2xlarge` | 9.5 | about $6.8 / $6.4 | same | only if 4 vCPU shows load (bundle soak is one game plus bot, about 1.2 cores, U) |
| (c) AWS `mac2` (M1, Apple silicon) | 24 min (minimum) | 0.65 x 24 = $15.60 | 30-60 min plus a Mac dedicated-host quota (U) and a GUI session (VNC) | 24 h minimum is paid for an 8 h soak; M1 not the M4 the user tested |
| (c) AWS `mac-m4` | 24 min | 1.23 x 24 = $29.52 | same | closest to the owned M4; $30 for one soak |
| (c) `mac-m4pro` | 24 min | 1.97 x 24 = $47.28 | same | no reason to pay for it |

Windows risks (all U unless noted): a classic game window needs a real interactive desktop session; an RDP disconnect locks or detaches the session and the soak can stall, so use auto-logon plus a persistent console or `tscon`, and decide how the bundle is started; headless Windows Server has no GPU, DirectDraw or the software path may differ from the user's PC (this makes it an extra data point, not a copy of the real-hardware soak); native Windows is Wine-free, so it is the first real check of the Windows installer path the user cares about (that is its value). Game files and the 1.4 GB MPQ set must be copied up: see section 6.

macOS: the user owns an M4 that already ran the 0.1.5 8 h soak (V, probe doc). A cloud Mac buys only a second machine or a clean-room install, at $15.60 (M1) to $29.52 (M4) for 24 h.

## 5. Eviction, calibration, labelling

- Eviction: spot is fine for the recert (a lost run is retried by the existing rule: no `results.json`, rerun, V runbook) but costs an 8 h run each time. Do not use spot for the Windows or Mac soak. Azure publishes spot eviction bands only in the portal (not read); AWS spot advisor bands for similar sizes are 5-10 percent per month, about 1.4 percent for a 10 h job (U arithmetic, from the old doc).
- Speed calibration: nothing measured on a cloud vCPU. Run ONE Sorceress seed on the VM first (about 8 h, about $2 spot) before the batch, or run the batch and accept the risk. the worker host's cores are probably faster per thread than a 2.45 GHz EPYC 7763 thread (U).
- Earned label: `andyrecert.sh` refuses any engine not named `-e882f88b-` and records the engine in `RUN.txt` (V runbook); an Earned label also needs a clean main tree, a registered seed and no writes after start (V AGENTS.private.md and `docs/process/run-labels.md` as quoted there). Nothing in these texts says the host must be the worker host. Whether `host` is gated on is U: check `tools/provingground/andyrecert.py` before spending (not read here). Three hosts in one G1 table (M4 for the old rows, the worker host, cloud) widen the host confound the phase 2 doc already flags.

## 6. Licensing and data (decision for the user)

- The game data (Diablo II 1.14d MPQs and, for Windows or Mac, the original binaries) would be copied to a vendor VM. Whether the Blizzard EULA allows a copy on a rented machine is U (I did not fetch it); owners normally keep a private cloud copy only for use they would otherwise do at home, but it is the user's call.
- The private d2d engine binary may sit on a VM's local encrypted disk and be deleted after, per the old doc's rule: never in a vendor image or snapshot, never in a CI runner (old doc section 6, V repo rule).
- Mac: the 24 h minimum exists for the Apple licence (V), nothing else for us to check.

## 7. Recommendation

1. (a) Baseline: the worker host at 6 concurrent in the 00:00-08:30 window, 2 to 3 nights, no cost, no setup. Take a speed reading on night 1 (no clean K=6 exists); if Sorceress runs finish under about 450 min, try 7. Do not plan on K=8, the cliff edge.
2. Cloud is the comparison only: Azure Spot `D32as_v5`, 12 slots, about $3 and one night, but 1 to 2 h of owner and agent setup, unmeasured speed and the licence question. It saves one to two nights; the dollars are trivial. Use it only if an Azure or AWS account with quota already exists and the G1 gate is blocking a release.
3. (b) Windows 8 h soak: dropped. Owner decision: smoke is enough, not a hard gate, so no rented VM (it would have been about $3.4, section 4, kept for reference).
4. (c) macOS: skip the cloud ($15.60 to $29.52 for 24 h to repeat what the owned M4 already does).

Open: update the `drain` window to 00:00-08:30; confirm whether the label depends on host; confirm the EULA position; confirm Sorceress wall times from the ledger (only the runbook's figures, S, were used).
