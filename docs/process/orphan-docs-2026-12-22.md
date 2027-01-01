# Orphan docs WARNs, 2026-12-22 (card TASK-75436)

> status: point-in-time (banner added 2027-01-02, dated-name triage): a dated record, not kept up to date; today's rules are in docs/decisions.md; 135 WARNs were counted then.

Question: what are the 135 `WARN orphan` lines of `tools/ci/docs_hygiene.py`, and what fixes them.

## How the check works (V: read `check_orphans`, `tools/ci/docs_hygiene.py` line ~216)
- Candidates: tracked `docs/**/*.md`, not under `docs/archive/`, not `docs/INDEX.md`, not any `README.md`, not touched by git in the last 30 days.
- A candidate is NOT an orphan when another doc (not itself, not INDEX) links it, or when its path or basename occurs more than once in the text of all docs except INDEX and archive.
- `docs/INDEX.md` is excluded on both sides (V: the code). So regenerating INDEX with `tools/cleanup/build_index.py` cannot lower the count. Of the 135 orphans only 1 appears in INDEX at all (V: string search).
- The run prints only the first 10; the count line says 135 (V: run, 0 FAIL). The full list was taken by calling `check_orphans` directly.
- The only allow file, `tools/ci/docs_hygiene_allow.txt`, is read by `load_allow` for dead-link rows (`path | target | reason`) and has no orphan rule (V: code). The card's `tools/backlog/docs_hygiene_allow.txt` does not exist and nothing reads it. So an "allow-list row for an orphan" is not possible today; no row was added.

## Counts by directory (V: function output, sums to 135)
| Group | N | Nature | Decision |
|---|---|---|---|
| `docs/soaks/` | 40 | dated soak/gate records, no hub README | meant unlinked: exclusion by path (needs a code change, see below) |
| `docs/research/` | 21 | per-card research notes; hub `research/README.md` is generated | link comes from the generated README at merge, or exclude; do not hand-edit the README |
| `docs/` top level | 27 | one-card fix/drill notes (fixmouthloop, rtleave, tphoard ...) | candidates for `docs/archive/` stubs (git mv + one-line stub, per doc rules) or a link from a hub; needs a human pick per file |
| `docs/probes/` | 11 | dated probe logs | meant unlinked: exclusion by path |
| `docs/ui/redesign-2026-11-14/briefs/` | 11 | finished agent briefs | meant unlinked, or archive |
| `docs/contracts/proposed/` | 9 | proposed contracts, not yet adopted | link from `docs/contracts/README.md` (owned by a contract task), else exclude |
| `docs/upstream/` | 7 | verifier records, PR drafts and bodies | meant unlinked: exclusion by path |
| `docs/process/` | 6 | live process docs (card-board, coderabbit-prescan, d2dfarm, pg-ops-*) | real orphans: link from `docs/START-HERE.md` or a process hub |
| `docs/agents/`, `docs/plan/`, `docs/reviews/` | 1 each | triage-labels, bot-requirements, support-bundle review | link from the area hub, or archive |

## What fixes what
1. INDEX regeneration: fixes nothing (excluded by the check). Not run; INDEX is a generated shared file.
2. Allow-list rows: the mechanism does not cover orphans. Proposed patch for the ops lane (a card owning `tools/ci/docs_hygiene.py`): add an `orphan-ignore` prefix list (soaks, probes, upstream drafts/bodies/verifier, ui briefs) or read `path-prefix | reason` rows from the allow file. That removes about 99 of 135 (40+11+11+7+21 research, if research is included; 78 without research) without hiding the live process docs. The 6 process docs, 9 proposed contracts, 27 top-level notes and 3 singles (45) stay as real findings to link or archive.
3. Nothing was deleted or moved here.

## Not done / U
- U: whether the generated `docs/research/README.md` already lists the 21 research files (it is regenerated at merge; basename counting in the check may not see its rows).
