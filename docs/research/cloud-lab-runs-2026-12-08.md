# Cloud VMs for the Proving Ground earned-run queue: cheapest rates (2026-12-08, round 2)

> status: research, nothing purchased, no account created. Round 1 (merged, one aggregator price per vendor) is replaced by this page. Consumer: the user's decision on renting compute for the phase-2 queue. Tags: V = vendor page, public vendor API or vendor data file fetched 2026-12-08 (URL given); S = aggregator or search snippet; U = unverified or from memory. Target classic 1.14d, our private x86_64 Linux engine build; no D2R facts. ARM (Graviton, Ampere, Azure Cobalt/`p` sizes) is excluded: it needs an ARM build of the engine.

## 1. Workload and sizing

| Fact | Value | Tag |
|---|---|---|
| Queue | about 76 earned runs (36 queued plus about 40 more) | brief |
| Cost of one run | 1.2 cores (bot 1.0 plus d2bot 0.2) | V, `docs/process/worker-capacity.md` cost table (the table itself is U) |
| RAM per run | runner refuses under 2500 MB available per run (`PG_MIN_MB`), so 3 GB per run is the planning number | V, `tools/provingground/run.sh` (round 1) |
| Disk | game data 1.4 GB, plus Go toolchain and binaries; 30 GB is plenty (round 1 said 10 GB for data, which is too much) | V (round 1) |
| Wall time per run | 25 to 40 min on the fast Mac, 2 h and more on a loaded worker; on a cloud vCPU 1 to 2 h | U, NOT measured on cloud: plan one calibration seed |
| Density | the lockstep speed factor falls off a cliff above load1 of about 1.1 per core; knee K=8 on the worker host's 16 cores, so 0.5 run per core-thread at most. Plan 0.4 run per vCPU (12 runs on 32 vCPU) | V, `docs/process/worker-compute.md` "Scaling" table (measured on the worker host, noisy) |

Normalisation used below. One run occupies 1 / 0.4 = 2.5 vCPU while it runs, so at 1.5 h per run it costs 3.75 vCPU-hours; 76 runs are 285 vCPU-hours of fully packed capacity. With wave tails a real batch is about 310 to 340 billed vCPU-hours whatever the time target is (a bigger box finishes sooner, a smaller one stays up longer). So total = billed vCPU-hours x $/vCPU-hour, and the choice of instance size mostly sets the finish time, not the bill. Wall time per run (U, plus or minus 2x) moves every total below by the same factor and matters more than any price gap between the cheap options.

| Target | Shape that fits | Concurrent runs | Waves x 1.5 h | Billed vCPU-h |
|---|---|---|---|---|
| 12 h | 32 vCPU (or 48) | 12 (18) | 7 x 1.5 = 10.5 h (5 waves, 7.5 h) | 336 (360) |
| 24 h | 16 vCPU | 6 | 13 x 1.5 = 19.5 h | 312 |
| 48 h | 8 vCPU | 3 | 26 x 1.5 = 39 h | 312 |

## 2. Prices, every option per vCPU-hour (vCPU = one hardware thread unless noted)

Cheapest x86 first. "Derived" = on-demand price from the vendor price feed times (1 - spot-advisor savings), which is a 30-day average, not a live quote. AWS spot is a live auction: AWS publishes spot history only to account holders (EC2 console or `describe-spot-price-history`, not read), so I cannot cite a live spot quote.

| Rank | Option (region) | $/h | $/vCPU-h | Tag | Source (read 2026-12-08) |
|---|---|---|---|---|---|
| 1 | Azure Spot `Standard_D32as_v5` (32 vCPU, 128 GB, AMD EPYC 7763 U), eastus2 | 0.2547 | 0.0080 | V | Azure Retail Prices API, effective 2026-09-01: `https://prices.azure.com/api/retail/prices?$filter=armRegionName eq 'eastus2' and armSkuName eq 'Standard_D32as_v5' and priceType eq 'Consumption'`. Same SKU Spot `D32as_v6` 0.2685 (0.0084), `F32s_v2` (Intel, 16 cores, older) 0.436 in eastus2 and 0.303 in eastus |
| 2 | GCP Spot `c3d-highcpu-60` (60 vCPU, AMD Genoa), us-central1 / us-east1 | 0.5379 | 0.0090 | S | https://gcloud-compute.com/c3d-highcpu-60.html (updated 2026-12-06; same region in us-east4 was 1.0544, so check the region). Second source https://cloud.cloudquell.com/gcp/spot/ (2026-11-30): c3d-highcpu-4 spot 0.0360 (0.0090). Google's own price pages were too big or empty for the fetch tool |
| 3 | AWS Spot `c6a.12xlarge` (48 vCPU, 96 GB, EPYC 7R13 U), us-east-2 | about 0.55 | about 0.0115 | derived V | on-demand 1.836 from the AWS price feed `https://b0.p.awsstatic.com/pricing/2.0/meteredUnitMaps/ec2/USD/current/ec2-ondemand-without-sec-sel/US%20East%20(Ohio)/Linux/index.json`; savings 70 percent, interruption band 5-10 percent per month from the Spot Advisor data `https://spot-bid-advisor.s3.amazonaws.com/spot-advisor-data.json` |
| 4 | AWS Spot `c5a.8xlarge` (32 vCPU), us-east-2 | about 0.39 | about 0.0123 | derived V | same feeds: on-demand 1.232, savings 68 percent, band 5-10 percent. Old Zen2: slower per thread |
| 5 | AWS Spot `c7i.8xlarge` (32 vCPU, Intel), us-east-2 | about 0.40 | about 0.0125 | derived V (S live: 0.378 doit.com, 0.652 vantage) | on-demand 1.428, savings 72 percent, band over 20 percent per month |
| 6 | AWS Spot `c6a.8xlarge` (32 vCPU), us-east-2 | about 0.43 | about 0.0134 | derived V | on-demand 1.224, savings 65 percent, band 5-10 percent |
| 7 | AWS Spot `c7a.8xlarge` (32 vCPU, EPYC 9R14 Genoa), us-east-2 | about 0.575 (live S: 0.53 to 0.5502 in us-east-2, 0.615 in us-east-1 per vantage) | about 0.0180 | derived V / S | on-demand 1.642 (V feed); savings 65 percent, band 10-15 percent. The round-1 figure was this row |
| 8 | Oracle OCI Preemptible `VM.Standard.E5.Flex` (EPYC Genoa), list 0.039318 per OCPU-h plus 0.0026212 per GB-h, preemptible 50 percent | about 0.0197 per OCPU + memory | about 0.010 to 0.012 per thread | S (search snippet of https://www.oracle.com/cloud/compute/virtual-machines/pricing and https://www.economize.cloud/resources/oci/pricing/compute/Standard_E5/: 1 OCPU 8 GB 0.046 on-demand, 0.023 preemptible) | one OCPU is 2 threads (U); preemptible instances are not in the free tier; I did not confirm availability or limits |
| 9 | Hetzner Cloud CCX53 (32 dedicated vCPU, 128 GB, 600 GB NVMe), HEL1 / EU | EUR 0.7267 | EUR 0.0227 | V | https://www.hetzner.com/cloud/general-purpose/ : hourly EUR 0.7267, monthly cap EUR 453.49 (HEL1), EUR 533.99 NBG, EUR 538.99 US Ashburn; 50 TB included EU, 6 TB US; "currently unavailable" on every CCX button. CCX43 (16 vCPU) EUR 0.3766/h, CCX33 (8 vCPU) EUR 0.1891/h, same state. No VAT included |
| 10 | Hetzner dedicated Server Auction (old Ryzen/Xeon, e.g. i5/Ryzen boxes) | EUR 39 to 90 per MONTH, no hourly rental | n/a | S | https://ployz.dev/blog/hetzner-server-auction (cheapest EUR 57, median EUR 86 of 170 listings); https://docs.hetzner.com/robot/general/server-auction-faqs (V: no setup fee, cancellation "usually immediately", deploy "usually within 1 business day", new customers are reviewed first). Minimum commitment and the billing unit are not stated there (U: assume at least one month or a prorated month; read the order page). Not a night rental, and a month at EUR 60 buys 8 to 12 threads, more than the whole queue costs elsewhere |
| 11 | Vultr bare metal, EPYC 7443P 24c/48t, 256 GB | 1.079 (= 725 per month / 672 h) | 0.0225 | S | https://www.whtop.com/plans/vultr.com/137668 ; a 48-thread EPYC 9254 box at about 1.13/h (https://sparecores.com/server/vultr/vbm-24c-384gb-amd, dated). vultr.com bare-metal page returned no CPU-only hourly price in search and 403 to the fetcher in round 1 |
| 12 | OVHcloud Metal instance (Small / Medium / Large) | 0.545 / 0.927 / 1.58 | n/a, specs not shown | V price, no specs | https://www.ovhcloud.com/en/public-cloud/metal-instances/ : starting prices only, hourly or monthly, no minimum stated; Small is said to be 4 vCores 32 GB (S, price list snippet), so about 0.136 per vCore, far above the rest |
| 13 | Scaleway Elastic Metal | EUR 0.15 to 0.41 per hour | n/a | S | https://www.scaleway.com/en/pricing/elastic-metal/ returned 403; hourly range from a search snippet. Old Xeon in round 1; rejected |
| 14 | Modal (serverless CPU) | per physical core 0.0000131 per second (0.047 per core-h) plus memory 0.00000222 per GiB-s | about 0.024 per vCPU-h (a "core" is 2 vCPU) | S | https://modal.com/pricing via Beam and Budgetforge guides. One run at 1.2 cores, 3 GB, 1.5 h is about 0.085 + 0.036 = 0.12, so 76 runs are about 9 dollars. Needs the engine and 1.4 GB data in a container image on a third party: rejected (see section 6) |
| 15 | GitHub Actions larger runners | per minute rates vary by page (S) | n/a | S | https://docs.github.com/en/billing/reference/actions-runner-pricing . Standard runners are free for public repos, larger runners are always billed and need a payment method. NOT allowed anyway: see section 6 |

Not priced: Fly.io (S: fixed sizes only, $6.69 per month for a shared 1 vCPU), RunPod and Vast.ai (no CPU-only marketplace price found; U), DigitalOcean and Linode CPU-optimized (not fetched; both list on-demand only, U, no spot, so above AWS spot), Azure `D32pls_v6` / Ampere A1 / Graviton (ARM, excluded, would be the cheapest at 0.0057 per vCPU-h, V from the same Azure API).

Two caveats on speed. (1) AWS `c7a` has SMT off, so one vCPU is a full Genoa core (U, from memory of the AWS docs); every other row is a hardware thread, so `c7a` is probably 1.3 to 1.6x faster per vCPU than the c6a/c5a/Azure D32as rows and the cost per FINISHED RUN gap is narrower than the $/vCPU-h table shows. (2) None of this is measured; the calibration seed in section 7 decides.

## 3. Totals for the whole queue (spot unless noted, one VM)

Formula: billed vCPU-hours (section 1) x $/vCPU-h. Disk: 30 GB gp3 / pd-balanced / managed disk for a day is about $0.10 to $0.30 (U, public rate cards, not fetched); a public IPv4 about $0.005 per hour on AWS (U); inbound traffic is free and we send back only result JSON.

| Option | 12 h target (336 vCPU-h) | 24 h (312) | 48 h (312) | $ per run (76 runs, 24 h) |
|---|---|---|---|---|
| Azure Spot D32as_v5 eastus2 | $2.7 | $2.5 | $2.5 | $0.033 |
| GCP Spot c3d-highcpu | $3.0 | $2.8 | $2.8 | $0.037 |
| AWS Spot c6a.12xlarge us-east-2 | $3.9 (48 vCPU x 7.5 h) | $3.6 | $3.6 | $0.047 |
| AWS Spot c7a.8xlarge us-east-2 (round 1 pick) | $6.0 | $5.6 | $5.6 | $0.074 |
| Hetzner CCX53 HEL1 (no spot), if capacity returns | EUR 7.6 | EUR 7.1 (CCX43: EUR 7.3) | EUR 7.1 | EUR 0.094 |
| AWS on-demand c7a.8xlarge (fallback) | $17.2 | $16 | $16 | $0.21 |
| Vultr bare metal EPYC 7443P (48 threads, 18 runs at once) | $8 (about 7 h) | n/a | n/a | $0.11 |
| Modal | about $9 | | | about $0.12 |

Every cheap row is between $2.5 and $6 for the whole queue. A 2x slower run than assumed doubles all of them; a run that does not finish and is retried adds its elapsed time.

## 4. The four cheapest viable options in detail

### 4.1 Azure Spot D32as_v5, eastus2 (cheapest verified price, about $2.7)

- Instance and price: `Standard_D32as_v5`, 32 vCPU / 128 GB, $0.2547 per hour (V API above), per-second billing (U), no minimum period (U). Spot eviction when capacity or price rule fires; set the eviction policy to Delete and max price to -1 (pay up to on-demand), 30 second notice (U).
- Hurdles: new subscription, payment method, a Spot vCPU quota. New subscriptions start with small regional quotas, and Spot has its own "Total Regional Spot vCPUs" quota (U, from memory; I did not find or read the default). Quota increases through the portal, usually minutes to a day for 32 to 64 vCPUs (U). Free-trial subscriptions are limited and may not allow Spot (U): needs a pay-as-you-go account.
- Disk and egress: a 64 GB Premium SSD is about $0.2 per day, outbound traffic only for results, first 100 GB per month free (U).
- Interruption: Azure publishes eviction rate bands per size and region only inside the portal (not read). Handled by the existing retry-without-`results.json` rule (V, `phase2.sh`).
- One-time setup: account plus quota 30 to 60 min of the user, then about 1 h of agent work (image, apt, rsync, calibration seed).

### 4.2 GCP Spot c3d-highcpu (about $3, S price)

- `c3d-highcpu-30` (30 vCPU) or `c3d-highcpu-60` (60 vCPU), $0.0090 per vCPU-h (S). 30 second notice (S, cloudquell page). A single spot VM runs at most 24 h only on older preemptible; Spot VMs have no 24 h limit (U).
- Hurdles: new accounts and trials get low regional CPU quotas; Spot VMs use the normal CPUS quota until a preemptible quota is granted (S, third-party guide; official https://docs.cloud.google.com/compute/docs/resource-quotas says only "CPU quota is the total virtual CPUs across all instances in a region" and that quota increase requests go through the console). Typical review 24 to 48 h (S). Trial accounts sometimes cannot raise quotas (S, forum). Ask for 64 vCPUs in `us-central1`.
- Price check needed in the console: the aggregator showed `us-east4` at double `us-central1`.

### 4.3 AWS Spot, us-east-2: c6a.12xlarge or c6a.8xlarge (about $3.9 / $4.5; the c7a pick of round 1 is about $6)

- Why change round 1: us-east-2 has the lowest spot savings in all three regions I compared (Spot Advisor, V: c7a.8xlarge 65 percent in us-east-2, 62 percent us-west-2, 56 percent us-east-1), and older generations are 25 to 40 percent cheaper per vCPU-hour at the same 5-10 percent interruption band. Run the calibration seed on both a `c7a` and a `c6a` and keep the one with the lower price per finished run.
- Hurdle: new accounts have a small default for "All Standard (A, C, D, H, I, M, R, T, Z) Spot Instance Requests" (quota code L-34B43A08, S). Defaults reported as 5 vCPUs, sometimes 1 (S, https://spotexec.com/docs/spot-quotas). Request 64 vCPUs in the Service Quotas console for us-east-2; approval takes minutes to several business days, no published number (S). Do it one day ahead. An existing aged account may already have a larger quota (U; the user may have one).
- Interruption: Spot Advisor band for the type, V: c6a.8xlarge / c6a.12xlarge / c5a.8xlarge 5-10 percent per month, c7a.8xlarge 10-15, c7i.8xlarge over 20. Two minute notice (U). Over a 10 h night a 10 percent per month rate is about 1.4 percent per instance (U arithmetic).
- Extras: EBS gp3 30 GB, IPv4 $0.005 per hour (U), per-second billing with 60 s minimum (U). Fall back to on-demand (about $0.0383 per vCPU-h on c7a, $1.64 per hour per 32) if spot is gone.
- Setup 1 to 2 h agent work plus the user's quota step.

### 4.4 Hetzner Cloud CCX53 / CCX43 (about EUR 7.6, lowest risk, but out of stock)

- Dedicated vCPU, hourly billing, monthly cap, no spot, no interruption, 50 TB traffic included in EU, delete-when-done billing (V, page above). All CCX plans showed "currently unavailable" on 2026-12-08, same as round 1. Prices went up 2026-06-15 (S, https://trackvps.com/hetzner-price-increase).
- Hurdles: new accounts get low server and vCPU limits and an ID check or manual review (U; the FAQ above says new dedicated customers are reviewed first, V). Latency to a US home line is irrelevant.
- Fallback when out of stock: the AX line is monthly (https://www.hetzner.com/dedicated-rootserver/matrix-ax/ S: AX102 about EUR 259 per month plus EUR 129 setup), so no.

## 5. Free capacity the user already owns

State read 2026-12-08 from `labrun hosts` (V) and `docs/process/worker-compute.md` (V). Run counts use the per-run wall times from the repo (25 to 40 min on the fast Mac, 2 h on a loaded the worker host) and are estimates (U).

| Host | State | Slots | Runs per hour | What it takes |
|---|---|---|---|---|
| the worker host (16 cores, 62 GB) | up, load 44 (busy, others' runs) | knee K=8, default pool 7; heavy lab runs only 23:00 to 07:00 EST (private rules) | about 3 to 4 at 2 h per run on a shared box, more when idle | nothing new: the earned-run driver already uses it; 8 h night gives about 25 to 30 runs |
| fast Mac mini (10 cores, 24 GB) | up, load 6.8, 9 GB free | slot cap 4 (brief) | about 4 / 0.5 h = about 7 | nothing new if the phase-2 Mac branch is the one that produced the 25 to 40 min figure (V, round 1); 76 runs alone is about 11 h |
| NAS builder container | up, capped 6 CPU / 8 GB, "low priority", one job at a time, 7 GB free | 2 (RAM 8 GB / 3 GB) | about 1 | no engine yet: install the engine, 1.4 GB data and libs in the container; competes with builds and the cgroup limit has hung the NAS once (V, `worker-capacity.md` "Builder memory rules"); not recommended |
| old Mac mini (8 cores, 2 GB free, Wi-Fi) | up, spare, "never auto-routed" | 0 to 1 | under 1 | 2 GB free is below the 2500 MB per-run refusal (V): no |
| Spare VM host | DOWN, ssh "No route to host" on 2026-12-08 | n/a | 0 | needs power or network |
| the laptop | not probed; the engine is Linux x86_64 and the Mac branch is only known for the fast Mac (U) | ? | ? | skip |
| head box | 3 cores, 4 GB, load 0.5 | 0 | 0 | head box, light work only |

the worker host at night plus the fast Mac gives about 10 runs per hour at best, so the 76-run queue finishes in about 10 to 14 h with no rental, if the worker host's other agents leave room. Cost: electricity only.

## 6. Why some options are out

- GitHub Actions: public-repo standard runners are free but small (and not a place for the engine); larger runners are always billed (S). Even self-hosted runners on a public repo run on logs and artifacts that are public, and the private x86_64 engine binary and the user's game data would have to be written into the workflow or its secrets. The engine and the data must never leave the private path (AGENTS.md "The private d2d fork", GPL, `docs/decisions.md`): NOT allowed.
- Modal, Fly, Lambda-style serverless: a run (1 to 2 h, 3 GB, 1.4 GB data) fits a job, but the engine and data would be baked into a vendor-held container image or volume: rejected on the same rule, and priced above spot VMs (about $9).
- Any VM image or snapshot that holds the engine or data: never; use the local NVMe or an encrypted volume, delete everything at the end. AWS, GCP and Azure encrypt disks by default (U).
- ARM (Graviton, Ampere A1 Always Free, Azure `p` sizes): need an ARM build of the engine. Oracle's Always Free A1 allowance was not confirmed in my results, and it would be ARM anyway. The x86 free tier on Oracle is a 1/8 OCPU micro: useless.

## 7. Recommendation

Cheapest total: Azure Spot `D32as_v5` in eastus2, about $2.7 for the queue at a 12 h target (V price). Next: GCP c3d spot at about $3 (S) and AWS Spot c6a.12xlarge in us-east-2 at about $3.9 (derived V). The three are within $1.5 of each other; choose by whichever account already exists and has a quota. A fresh account on any of them costs 30 to 60 min of the user plus a quota wait (AWS: hours to days).

Cheapest with low risk: stay with the round 1 plan and an AWS account the user already has: `c7a.8xlarge` or `c6a.12xlarge` spot in us-east-2 with on-demand fallback, about $4 to $6; Hetzner CCX53 at about EUR 7.6 is the no-interruption option but is out of stock.

Break-even: the cheapest option saves about $3 against the $6 baseline. One hour of agent work and 30 to 60 min of the user's account setup is not worth $3, so do not open a new cloud account to chase the cheapest rate: use the account or quota that already exists. The real costs are wall time per run (U, a 2x error equals the whole price difference) and the user's setup time.

Does a free option beat it? On cost, yes: the worker host at night plus the fast Mac (about 10 runs per hour combined) finish the queue for electricity only, in about 10 to 14 h, and the NAS builder, the old Mac, the spare VM host and the laptop are not worth wiring. Cloud only buys speed and keeps the desktop free. If the user wants it done in one night without touching the worker host, rent AWS spot (or Azure if the subscription exists) and keep the spend under $10.

Next step if the user says go: ONE calibration seed on the chosen VM (or an hour of the fast Mac cap raised from 4 to 5 if the 4-slot figure was conservative) and compare `results.json` against the same seed on the worker host before the batch; steps 1 to 7 of round 1 (kept below) stay valid.

## 8. Step list after the user approves (unchanged from round 1, shortened)

1. User: create the account, add payment, request the spot quota (64 vCPU), launch Ubuntu 26.04 with the lab SSH key only, spot, delete-by tag. The agent never creates accounts or handles payment.
2. Agent: `apt install libsdl3-0 libopenal1 libstorm9 zlib1g libbz2-1.0 rsync git`, Go toolchain at the `go.mod` version.
3. Agent: `rsync` the data (1.4 GB), the fork binary named in the earned-run row, the hero corpus, the bot worktree at the queue's tip.
4. Agent: a copy of `run_one.sh` and `phase2.sh` outside the repo (no Mac slot, concurrency 0.4 per vCPU, load limit 1.1 per core), one calibration seed, compare.
5. Agent: driver under a TTL, `rsync` results back every 10 min.
6. Agent at the end: pull results, record `host` and VM class in the run record, delete data and binary, reap.
7. User: terminate, delete volumes and snapshots, check the invoice.

## 9. What I could not verify

- Live AWS spot quotes (price history needs an account): the AWS rows are on-demand (V) times 30-day savings (V), not live prices; live aggregator quotes disagree by up to 2x for c7i.8xlarge (0.378 doit.com vs 0.652 vantage).
- Google's own Spot price page (too large for the fetch tool): GCP rows are S.
- Vultr, Scaleway, OVH, Oracle, Modal, GitHub: vendor pages blocked (403) or too thin; S only.
- Azure Spot quota defaults, AWS/Azure interruption behaviour on the day, per-second billing minimums, and every wall-time per run on cloud: U.
- Hetzner auction minimum term and billing unit.
