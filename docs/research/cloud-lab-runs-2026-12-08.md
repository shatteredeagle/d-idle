# Cloud VMs for one night of parallel Proving Ground earned runs (2026-12-08)

> status: research, no purchase made. Consumer: the user's decision on renting compute for the phase-2 queue. Tags: V = fetched page (URL, 2026-12-08), S = search snippet or third-party aggregator, U = unverified or from memory. Target: classic 1.14d engine (our fork's Linux build); no D2R facts used.

## 1. What has to run

| Fact | Value | Tag |
|---|---|---|
| Work | 36 treatment runs queued (18 Paladin, 18 Sorceress in the phase-2 queue file) plus about 40 later = about 76 runs | V (queue file line count and class counts, read on the lab host) |
| Run shape | one hero, clvl 1 to the Andariel kill, virtual clock; 25 to 40 min on the fast Mac, 2h+ on a loaded the worker host | brief |
| CPU cost | d2d lockstep with a bot 1.0 core, d2bot 0.2: 1.2 cores per run (`docs/process/worker-capacity.md` cost table, itself U) | V (doc read) |
| RAM | the runner refuses to start under 2500 MB available per run (`PG_MIN_MB` in `tools/provingground/run.sh`) | V |
| Display, Wine | none. The engine is a native Linux build, headless with `SDL_VIDEODRIVER=dummy`; no Xvfb, no Wine (`docs/standalone-container.md` line "Display", `docs/probes/run-d2d.sh`) | V |
| Shared libs of the engine | `libSDL3.so.0`, `libopenal`, zlib, bz2, libstdc++; needs glibc 2.38 or newer (symbol scan of the 20 MB binary) | V (ldd and objdump on the lab host) |
| Game data | the user's own MPQ set, 1.4 GB (`du -sh` of the data dir); hero corpus 184 KB | V |
| Driver | `phase2.sh` keeps `the concurrency variable` runs going, retries only runs with no `results.json` (up to 3 tries), and has an Mac branch and `labrun`/`mirrorfacts` calls | V (script read) |
| Bot build | `run.sh` runs `go build` of `d2scenario`, `d2ddet`, `d2bot` per run, so a Go toolchain (public, about 150 MB) must be on the VM, or the three binaries are prebuilt | V (script read) |

Sizing. Per-run wall time on a cloud vCPU is not measured: assume 1.0 to 1.5 h (U; between the fast Mac and a loaded the worker host; an hourly-billed AWS or GCP vCPU is one SMT thread, so a run sharing a core with another is slower). Plan 12 concurrent runs (about 14 cores of load, 30 GB RAM) on a 32 vCPU / 64 GB shape: 76 / 12 = 7 waves of at most 1.5 h, so 9 to 10.5 h. A 48-thread bare-metal box can take about 20 concurrent runs (4 waves, about 5 to 6 h). Budget 10 h for a night and 24 h as the ceiling.

## 2. Options and prices

| Option | Shape | Price | One night (10 h) | 24 h | Notes |
|---|---|---|---|---|---|
| A1. AWS c7a.8xlarge spot | 32 vCPU (AMD EPYC 9R14), 64 GiB | spot $0.615/h, on-demand $1.642/h (us-east-1) | $6.15 spot, $16.42 on-demand | $14.76 / $39.41 | V: https://instances.vantage.sh/aws/ec2/c7a.8xlarge (page dated 2026-12-08, third-party aggregator of AWS prices; AWS own page not fetched). Spot swings; other aggregators showed $0.94 to $1.10 for the 16xlarge (S) |
| A2. Google Cloud c3-highcpu-44 | 44 vCPU (Sapphire Rapids), 88 GB | on-demand $1.8711/h, spot $0.663/h (us-central1) | $18.71 / $6.63 | $44.91 / $15.91 | V: https://gcloud-compute.com/c3-highcpu-44.html (third-party, updated 2026-12-06). Google's own price page returned no numbers to the fetch tool |
| A3. Hetzner Cloud CCX53 | 32 dedicated vCPU (AMD), 128 GB, 600 GB NVMe | EUR 0.7267/h (HEL1), about EUR 0.855/h in NBG per third parties; 50 TB traffic included, IPv4 included, hourly billing, monthly cap, no spot | EUR 7.27 (HEL1) | EUR 17.44 | V: https://www.hetzner.com/cloud/general-purpose/ (all CCX buttons said "currently unavailable" on 2026-12-08; prices rose 2026-06-15 per https://trackvps.com/hetzner-price-increase, S). No interruption risk. New-account server or vCPU limits and ID check: U |
| B. Vultr bare metal, EPYC 7443P | 24 cores / 48 threads, 256 GB | $1.079/h (= $725 per month / 672 h) | $10.79 for 10 h; about $6.5 if the queue ends in 6 h | $25.90 | S only: the product page and Spot Cores snippet via search (https://www.vultr.com/products/bare-metal/ returned 403 to the fetch tool; the snippet was marked years old). Whole machine, no neighbours, no interruption. Deploy time and minimum billing: U |
| B2. Scaleway Elastic Metal | 6 to 12 cores, Xeon E5 (old) | EUR 0.153 to 0.263/h | n/a | n/a | S: https://www.scaleway.com/en/blog/navigating-the-hardware-supercycle-and-impact-on-scaleway-pricing/ . Rejected: DDR3-era CPUs, slower than the fast Mac per run |
| Not priced | DigitalOcean, Linode CPU-optimized, OVH, Hetzner dedicated auction | n/a | n/a | n/a | not fetched; Hetzner dedicated servers bill monthly (U), so no night rental |

Extra costs (AWS/GCP, all U from memory of public rate cards, not fetched): 100 GB gp3 or pd-balanced disk for 10 h is under $0.20; a public IPv4 is about $0.005/h on AWS; inbound traffic is free, outbound about $0.08 to $0.12 per GB and we send back only result JSON (a few MB per run, no snapshots). Billing is per second with a 60 s minimum on AWS and GCP Linux (U), hourly on Hetzner and Vultr bare metal (Hetzner: V, "billed until you delete them"). Hetzner prices are ex VAT.

Transfer. About 1.5 GB total (data 1.4 GB, binary 20 MB, bot source and corpus small). At a 50 Mbit/s home uplink that is under 5 min (U: the user's uplink was not measured). The data is the user's licensed copy, deleted after the night (user OK 2026-12-08, never distributed).

## 3. Risks

- Spot interruption (A1, A2): AWS gives a 2-minute warning, GCP 30 s (U). A killed run has no `results.json` and the driver already requeues it (V, phase2.sh). Lost work is at most the runs in flight, about 12 runs times the elapsed fraction of a 1 to 1.5 h run. Mitigation: set a max spot price at the on-demand price, keep a stopped on-demand fallback plan, put results on the instance disk and `rsync` them back every 10 min.
- No virtual-clock dependency on host speed is assumed: runs are CPU-bound, so a slow SMT sibling lengthens wall time but not game time (U; confirm with the first completed run's `results.json` against an the worker host twin of the same seed before trusting a batch).
- Libraries: Ubuntu 24.04 has no `libsdl3` in apt (U). Our container recipe uses Ubuntu 26.04 and `apt install libsdl3-0 libopenal1 libcurl4t64 libstorm9 zlib1g libbz2-1.0` (`deploy/d2d-container/Dockerfile.d2d`, V), glibc there is newer than 2.38. Pick Ubuntu 26.04 (or Debian 13, U). If the image lacks it, copy `libSDL3.so.0` from the build host next to the binary and set `LD_LIBRARY_PATH` (public library, allowed).
- Data on the VM: private engine binary and game files sit on its disk. Use an encrypted volume (AWS and GCP encrypt by default, U; Hetzner volumes are not encrypted by default, U, so run on the local NVMe and delete), no snapshots or AMI images, destroy the VM and disk when finished, check the console shows no leftover volume or snapshot. The binary must never go into a public image or a repo.
- Vendor limits: new AWS accounts often cap spot vCPUs at a low default (U); a quota raise can take hours to days, so request it before the night. Hetzner CCX was shown unavailable (V). Both are reasons to check the account a day ahead.
- phase2.sh is not portable as is: it calls `labrun`, `mirrorfacts` and the fast Mac path, checks `loadavg` under 14, and hard-codes home paths. A cloud copy should drop the fast Mac branch, set the concurrency to 12 and the load check to the core count, and keep the retry logic. Needs a small card, not part of this research.

## 4. Recommendation

AWS c7a.8xlarge (32 vCPU, 64 GiB) on spot, one VM, 12 concurrent runs, with an on-demand fallback. Expected cost: about $6.2 for a 10 h night, $16.4 if it must run on-demand, about $15 to $40 if left up 24 h. Cheapest dedicated no-interruption alternative: Hetzner CCX53 at about EUR 7.3 (HEL1) if the account has capacity today. Fastest finish: Vultr bare metal (about $11 for 10 h, queue in about 6 h) but its price is only a snippet. The cost spread is tiny against a night of results, so choose on the account the user already has and on spot interruption tolerance. Setup time U: about 1 h of agent work after the VM exists (OS image, apt install, upload, Go toolchain, smoke run of one seed), plus the 36-run queue of 3 to 4 waves.

## 5. Step list for an agent after the user approves

The user creates the cloud account, enters payment details, raises the spot quota if needed, launches the instance (or hands the agent a scoped key), and sends the host name or address by private channel. The agent never creates accounts or handles payment.

1. User: launch Ubuntu 26.04, 32 vCPU, 64 GB RAM, 150 GB encrypted root, SSH key of the lab host only, security group allowing only the user's SSH, spot request with a max price at on-demand. Tag the instance with a delete-by time.
2. Agent: `apt install` `libsdl3-0 libopenal1 libstorm9 zlib1g libbz2-1.0 rsync git` and a Go toolchain (version of `go.mod`).
3. Agent (from the lab host): `rsync` the data dir (1.4 GB), the fork binary (the exact file the earned-run row names), the hero corpus, and `git bundle`/`rsync` of the bot worktree at the queue's tip. No private hostnames in any file written to the repo.
4. Agent: adapt a copy of `run_one.sh` and `phase2.sh` outside the repo (paths, concurrency 12, no Mac slot, load limit 30); run ONE seed as a smoke test and compare its `results.json` against the same seed on the worker host.
5. Agent: start the driver with `nohup` under a TTL of 11 h, rsync `sum/` back every 10 min, watch with the status board.
6. Agent at the end: pull all results, check the ledger rows (fields `host` and the VM class go in the run record), then delete data, binary and corpus (`shred` or just destroy the volume), reap processes.
7. User: terminate the instance, delete volumes and snapshots, confirm in the console that nothing is left billing; check the invoice.
