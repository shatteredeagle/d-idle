#!/usr/bin/env python3
"""Keyword map from a card to its milestone (docs/probes/milestone-map-2026-11-29.md explains it).

classify(card_id, title, labels) -> milestone title. The rules run in order and the first hit wins:
  1. INITIATIVES: the current initiatives, matched on the card id (the part of the title before the colon)
  2. AREAS: the older-era areas, matched on the card id or the title text
  3. FALLBACK: by track label, then by component label, so no card is left without a milestone
A card that already carries a milestone keeps it (backfill only fills empty ones).
BRANCH_PREFIX maps an agent/<name> branch to a default milestone for new_task.py.
Standard library only.
"""
import re
from pathlib import Path

# (milestone title, card-id regex). Ordered: the first hit wins.
INITIATIVES = [
    ("Dark ledger", r"dark-[a-z]+\.[A-Za-z0-9]+"),  # mirror cards of the ledger rows (darkcards.py)
    ("Vault tabs", r"tabstore|tabplace|twinsafe|filterscope|appetite|forkcube|tabwire|tabapi|tabui|revealoverlay|tabshop"
                   r"|shopwire|shopui|cubeback|cubewire|cubeui|tabsscen|tabs-docs|tabsdocs|tabs-pg|porter.*|lootspec2?|adr29"),
    ("Combat loadout", r"loadout.*|words.*|demo-.*|p\d+-.*"),
    ("Item generator fidelity", r"itemgen.*|itemoracle.*|upgrade-remake-trace|cubemods"),
    ("Sandboxes and autodeploy", r"imgroll.*|shim.*|bootpid|adfix.*|sandbox.*|autodeploy.*|flipwave.*"),
    ("Fork and upstream sync", r"fork(rebase|integrate|sync|req).*|upstream(sync|index).*|rollout.*|drift.*"),
    ("Dark ledger closeout", r".*grad|.*grad\d*|ledenable.*|ledexec|userlook|watch2h|townplanwaive|zoneretire|cuberetire"
                             r"|plannerclose|admission.*|mgmt.*|inputminion.*|hotkeyfix|retiredfiles|gridfix|navproof"
                             r"|grad\d+|led\d+|darkthrottle|autoflip|flipfix.*|ledgerflips|evid\d+|fastlane|lootstage\d+"),
    ("Backlog and merge tooling", r"cardsync.*|backlogsync|boardfix.*|milestones|mergeq.*|mergefix.*|ops\d+|catchup.*|backlog.*"
                                  r"|openspec.*|cards.*|mglanes|roadfresh"),
    ("Legit hero generator and test heroes", r"legit.*|herokit|herotpl|herorebuild|herogen|hero.*|pal19.*|clone.*|specfix|fromsave|d2tools"),
]

# (milestone title, regex on the card id, regex on the title). Ordered.
AREAS = [
    ("Upstream PRs (decomp)", r"pr[a-z]*\d*|verify.*|p\d+[a-z]*(posted|cr)?|decomp\d+.*|nexthit|gearabsorb.*|.*coderabbit.*",
     r"\bupstream\b|CodeRabbit|\bPR\b"),
    ("Watch screen and UI", r"ui.*|video.*|viewer.*|electron.*|desktop.*|overlay.*|.*fit\d*|minimap.*|art.*|layouteditor|maphistory.*",
     r"\bwatch screen\b|/watch\b|\bwatch page\b"),
    ("Research and reviews", r"fable.*|road\d*|roadmap.*|decisions.*|mine\d*|.*review\d*|grill.*|morning|sweep\d*", r"\breview\b|\bsurvey\b"),
    ("Sandboxes and autodeploy", r"devp\d+.*|deploy.*|autorevert.*|devupdate.*", r"\bsandbox"),
    ("Fidelity gates", r"fid.*|ready.*|oracle.*|emu.*|parity.*|fidelity.*", r"\bgame\.exe\b|\bfidelity\b|\boracle\b"),
    ("Proving Ground and lab", r"pg.*|drill.*|lab.*|soak.*|campaign.*|tapall|stage\d.*|malus.*|night.*|.*night|toolstrade.*|survival.*|longlane",
     r"Proving Ground|\bscenario|\bdrill\b|\bsoak\b|lab night"),
    ("Loot and vault (legacy)", r"vault.*|loot.*|stash.*|equip.*|tidy|bulkid.*|itemverbs.*|labels|idfast|pickup.*|ether.*",
     r"\bvault\b|\bloot\b|\bstash\b|ETHER"),
    ("Town and economy", r"town.*|shop.*|sell.*|gold.*|belt.*|repair.*|merc.*|kit.*|purse.*|identify.*|potion.*|akara.*",
     r"\btown\b|\bshop\b|\bvendor\b|\bgold\b|\bbelt\b|\brepair\b|\bmerc\b"),
    ("Quests and navigation", r"quest.*|cain.*|act\d.*|nav.*|map.*|warp.*|route.*|bsm.*|countess.*|andariel.*|duriel.*|summoner.*"
                              r"|walk.*|exits.*|grid.*|zone.*|door.*|board.*|opsquest.*|k\d+layout|layout.*",
     r"\bquest|\bnav\b|\bpath|\bwarp\b|\bAct [1-5I]|\bCain\b|\bzone\b|\bmap\b"),
    ("Combat (legacy)", r"dlv-.*|combat.*|necro.*|druid.*|cls\d*.*|class.*|aura.*|skill.*|dodge.*|kill.*|amazon.*|missile.*|reflex.*"
                        r"|attack.*|minion.*|tele.*|hotkey.*|fight.*",
     r"\bcombat\b|\bskill|\bNecromancer\b|\bSorceress\b|\bPaladin\b|\bDruid\b|\bBarbarian\b|\bAmazon\b|\bAssassin\b|\bmonster"),
    ("Agency, ladder and epics", r"epic-.*|agency.*|alloc.*|ladder.*|levelsim|plan.*|replan|build.*|dp.*|whynot.*|choose.*",
     r"\bladder\b|\bagency\b|\bplanner\b|\bbuild plan"),
    ("Bot core and arbiter", r"arb.*|arbiter.*|outcome.*|ckpt.*|checkpoint.*|surv.*|recover.*|fix\d*[a-z]?|sec\d*|savesafe|logsink|flake.*",
     r"\barbiter\b|\bcheckpoint\b|\brecovery\b|\bwatchdog\b"),
]

TRACK_FALLBACK = [("metacurrency", "Metacurrency v1"), ("tester", "Friends build"), ("onboarding", "Friends build"),
                  ("fidelity", "Fidelity gates"), ("ladder", "Agency, ladder and epics"), ("gate", "Proving Ground and lab")]
COMPONENT_FALLBACK = {"watch": "Watch screen and UI", "container": "Friends build", "d2d": "Fidelity gates",
                      "ops": "Lab ops and tooling", "docs": "Research and reviews", "bot": "Bot core and arbiter"}
KIND_FALLBACK = {"upstream-pr": "Upstream PRs (decomp)"}
UNASSIGNED = "unassigned"

# agent/<branch> name -> milestone, for new_task.py when --milestone is not given.
BRANCH_PREFIX = [(re.compile(r"^(?:" + rx + r")$"), name) for name, rx in INITIATIVES]


def classify(card_id, title="", labels=()):
    cid = (card_id or "").strip().lower()
    labels = set(labels)
    for name, rx in INITIATIVES:
        if re.fullmatch(rx, cid, re.I):
            return name
    if "upstream-pr" in labels:
        return KIND_FALLBACK["upstream-pr"]
    for name, idrx, titlerx in AREAS:
        if re.fullmatch(idrx, cid, re.I):
            return name
    for name, idrx, titlerx in AREAS:
        if re.search(titlerx, title or "", re.I):
            return name
    for lab, name in TRACK_FALLBACK:
        if lab in labels:
            return name
    for lab, name in COMPONENT_FALLBACK.items():
        if lab in labels:
            return name
    return UNASSIGNED


def for_branch(branch):
    """Default milestone title for an agent/<name> branch, or None when the name is not in the map."""
    m = re.fullmatch(r"agent/(.+)", branch or "")
    if not m:
        return None
    for rx, name in BRANCH_PREFIX:
        if rx.fullmatch(m.group(1).lower()):
            return name
    return None


def load_milestones(ms_dir):
    """{id: title} of the milestone files in backlog/milestones (front matter id and title)."""
    out = {}
    d = Path(ms_dir)
    for f in sorted(d.glob("m-*.md")) if d.is_dir() else []:
        text = f.read_text()
        mid = re.search(r"^id:\s*(\S+)", text, re.M)
        title = re.search(r"^title:\s*(.+)$", text, re.M)
        if mid and title:
            out[mid.group(1).strip("\"'")] = title.group(1).strip().strip("\"'")
    return out


def set_milestone(text, mid):
    """`text` of a card with `milestone: mid` added where the Backlog CLI puts it (before `dependencies:`, else at the
    end of the front matter). A card that already has a milestone key is returned unchanged."""
    m = re.match(r"(---\n)(.*?\n)(---\n)", text, re.S)
    if not m:
        raise ValueError("no frontmatter")
    fm = m.group(2)
    if re.search(r"^milestone:", fm, re.M):
        return text
    line = f"milestone: {mid}\n"
    dm = re.search(r"^dependencies:", fm, re.M)
    fm = fm[:dm.start()] + line + fm[dm.start():] if dm else fm + line
    return m.group(1) + fm + text[m.end(2):]
