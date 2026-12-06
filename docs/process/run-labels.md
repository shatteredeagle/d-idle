# Run labels: Unverified, Verified, Earned

> status: current (owner decision 2026-12-06, card runlabels). Code: `internal/scenario/runlabel.go`. The internal enums (EARNED, SETUP-EQUIPPED, CHEATED, IMPOSSIBLE, the OFFICIAL/DRYRUN/EXPLORATORY label) are unchanged; the labels below are the DISPLAY words derived from them. Wording rules of a claim: [labels-and-claims.md](labels-and-claims.md).

## 1. The three labels
Every run result and report prints exactly one.

| label | when | used for |
|---|---|---|
| **Unverified** | Any run that lacks a runner judgment or has any write after the start. Also any CHEATED or IMPOSSIBLE run, a run on an unregistered seed, a dirty tree, a commit not on origin/main, or a result that predates the labels. | Nothing: the claim is the reporter's word and carries no weight. |
| **Verified** (kit) | Clean (below), declared item set: a fixed gear tier (`pre.gear_tier`, `data/gearTiers/<class>.json`) with the worn set confirmed at the run start. Removes drop randomness. | Proving bot behaviour (skill use, pathfinding, "can the bot make it from the start of an act to the finish") and THE comparison when tuning bot behaviour. Maps roughly to the old SETUP-EQUIPPED. |
| **Earned** (play) | Clean (below), a fresh hero or an EARNED-chain save, no premade item set, items only from play, and the bot equips the best drops by a scored comparison: `resource.gearDecisions` 1 and `leveler.gearScore` 1 (internal/gearscore; any scored comparison on the run's own items qualifies). | Overall balance, human-like timings, meta. Maps to the old EARNED, now with the equip requirement. |

Clean means all of: a runner judgment (GREEN or RED; for an official row the record's own verdict; BLOCKED, VOID and PENDING are not judged), zero writes after the start (`writes after start: 0`, observed; unknown is not zero), a registered seed (listed under a `seeds` key, at any depth, in `data/seeds/heldout.json` or `data/seeds/heldout.d/*.json`; the numeric held-out range (1000 and up) does NOT register a seed for the label, an unlisted four-digit seed is Unverified with the reason `seed not registered`; the OFFICIAL axis keeps its own range rule), a clean tree (runner git status and a clean bot binary) and a commit on origin/main.

An EARNED hero without the scored-equip policy, or an EARNED hero that went through a gear verb, is Unverified (it is neither a declared kit nor an earned equip run). The reason is printed.

## 2. The separate axis
OFFICIAL, DRYRUN and EXPLORATORY (official rows: registered seed, clean commit on main, real engine commit and data version, `official.go`) stay a separate axis printed after the label: "Verified, OFFICIAL". It never changes the label. A release claim is e.g. "Verified, OFFICIAL"; a non-official row prints the label alone.

## 3. Mapping from the old words
| internal (unchanged, still parsed) | display |
|---|---|
| CHEATED, IMPOSSIBLE, SETUP, UNBUILT tag | Unverified |
| SETUP-EQUIPPED tag, `gear_tier=`, clean | Verified |
| EARNED tag, clean, `gearDecisions` and `gearScore` on | Earned |
| EARNED tag, clean, no scored-equip policy | Unverified (reason printed) |
| any tag, writes after start above 0 or unknown | Unverified |
| status BLOCKED, VOID, PENDING | Unverified |

Where it shows: `d2scenario report` (LABEL column), the ledger line (`run_label`, derived, optional on old lines), `Result.Basis` (`label_basis`: equip policy, seed registered, tree clean, on main) in the result JSON. Results without `label_basis` are Unverified by rule. The runner reads the register from the git root of the checkout it runs in (`exec-one` runs `runBasis` there, on the lab host too), so a lab host needs a real checkout of the commit, not a bare rsync mirror: without a git root there are no register bytes, the tree is not clean and the run is Unverified.

## 4. Rules
- A label is computed by the runner from the result, never typed by an author. The ledger's `setup` tag stays the internal truth.
- Release mapping: "solid against d2d" rests on Verified results; the standalone-app claim also needs Earned.
- Earned results are reported with confidence intervals (drop randomness widens them). The 8-of-10 pass rule stays on Verified until Earned has enough data.
- Quote an old word (EARNED, SETUP-EQUIPPED) only as the internal tag; say Verified or Earned in a claim.
