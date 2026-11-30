#!/usr/bin/env python3
"""Validate docs/research/build-catalog/*.json (schema: SCHEMA.md); --index writes INDEX.md, --check-index verifies it."""
import json
import re
import sys
from collections import Counter
from datetime import date
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
CATALOG = ROOT / "docs/research/build-catalog"

CLASSES = ["amazon", "assassin", "barbarian", "druid", "necromancer", "paladin", "sorceress"]
ROLES = {"leveling", "farm", "boss", "mf", "clear", "pvp", "hardcore", "uber"}
VERSIONS = {"classic_1_14d", "d2r", "both_same"}
DIFFS = {"normal", "nightmare", "hell"}
TAGS = set("""melee ranged caster summoner trap aura curse shapeshift throwing spear bow javelin
martial-arts two-hand dual-wield shield fire cold lightning poison magic physical bone teleport
kiting tanky glass-cannon no-respec budget early-online late-online mana-hungry ammo-needed""".split())
GEAR = {"low", "medium", "high"}
RESPEC = {"none", "one", "multiple"}
SRC_TYPES = {"official", "fullguide", "wiki"}
SRC_VERS = {"classic", "d2r", "both"}
CONF = {"SRC", "CONSENSUS", "DISAGREE", "UNVERIFIED"}
KEYS = {"id", "class", "name", "aliases", "summary", "roles", "versions", "difficulty_focus", "tags",
        "leveling_viability", "bot_suitability", "gear_dependence", "respec", "online_clvl",
        "leveling_path", "endgame_allocation", "stats", "key_gear", "runewords", "mercenary",
        "strengths", "weaknesses", "blocked_skills_needed", "sources", "confidence", "notes"}
OPTIONAL = {"endgame_allocation", "notes"}
SLUG = re.compile(r"^[a-z0-9]+(-[a-z0-9]+)*$")
URL = re.compile(r"^https?://[^\s/]+\S*$")
BLOCKED = re.compile(r"^[A-Za-z][A-Za-z' ]*: (blocked|no driver|prerequisite [A-Za-z][A-Za-z' ]*)$")
PRIVATE = re.compile(r"\.lan\b|/home/\w+", re.I)


def isint(v):
    return isinstance(v, int) and not isinstance(v, bool)


def strlist(v):
    return isinstance(v, list) and all(isinstance(x, str) and x for x in v)


def enumlist(e, key, allowed, errs):
    v = e.get(key)
    if not strlist(v) or not v:
        errs.append(f"{key}: must be a non-empty list of strings")
        return
    bad = sorted(set(v) - allowed)
    if bad:
        errs.append(f"{key}: not allowed: {', '.join(bad)}")


def validate_entry(e, cls=None):
    """Return a list of error strings for one entry."""
    errs = []
    if not isinstance(e, dict):
        return ["entry is not an object"]
    for k in sorted(KEYS - OPTIONAL - set(e)):
        errs.append(f"missing key: {k}")
    for k in sorted(set(e) - KEYS):
        errs.append(f"unknown key: {k}")
    i, c = e.get("id"), e.get("class")
    if "id" in e:
        if not isinstance(i, str) or not SLUG.match(i):
            errs.append("id: must be a kebab slug")
        elif c in CLASSES and not i.startswith(c + "-"):
            errs.append(f"id: must start with '{c}-'")
    if "class" in e:
        if c not in CLASSES:
            errs.append(f"class: must be one of {', '.join(CLASSES)}")
        elif cls and c != cls:
            errs.append(f"class: '{c}' does not match file class '{cls}'")
    if "name" in e and not (isinstance(e["name"], str) and e["name"].strip()):
        errs.append("name: must be a non-empty string")
    if "aliases" in e and not strlist(e["aliases"]):
        errs.append("aliases: must be a list of strings")
    s = e.get("summary")
    if "summary" in e and not (isinstance(s, str) and s.strip() and len(s) <= 300):
        errs.append("summary: non-empty string of at most 300 chars")
    for key, allowed in (("roles", ROLES), ("versions", VERSIONS), ("difficulty_focus", DIFFS), ("tags", TAGS)):
        if key in e:
            enumlist(e, key, allowed, errs)
    if "leveling_viability" in e and not (isint(e["leveling_viability"]) and 1 <= e["leveling_viability"] <= 5):
        errs.append("leveling_viability: integer 1-5")
    b = e.get("bot_suitability")
    if "bot_suitability" in e:
        if not (isinstance(b, dict) and set(b) == {"score", "notes"}
                and isint(b["score"]) and 1 <= b["score"] <= 5 and isinstance(b["notes"], str)):
            errs.append("bot_suitability: {score: 1-5, notes: string}")
    if "gear_dependence" in e and e["gear_dependence"] not in GEAR:
        errs.append("gear_dependence: low|medium|high")
    if "respec" in e and e["respec"] not in RESPEC:
        errs.append("respec: none|one|multiple")
    if "online_clvl" in e and not (isint(e["online_clvl"]) and e["online_clvl"] > 0):
        errs.append("online_clvl: positive integer")
    lp = e.get("leveling_path")
    if "leveling_path" in e:
        if not isinstance(lp, list):
            errs.append("leveling_path: must be a list")
        else:
            for n, st in enumerate(lp):
                ok = (isinstance(st, dict) and set(st) == {"clvl_from", "clvl_to", "skills", "note"}
                      and isint(st["clvl_from"]) and isint(st["clvl_to"]) and st["clvl_from"] <= st["clvl_to"]
                      and strlist(st["skills"]) and isinstance(st["note"], str))
                if not ok:
                    errs.append(f"leveling_path[{n}]: {{clvl_from<=clvl_to ints, skills: [str], note: str}}")
            starts = [st["clvl_from"] for st in lp if isinstance(st, dict) and isint(st.get("clvl_from"))]
            if starts != sorted(starts):
                errs.append("leveling_path: steps must be ordered by clvl_from")
    ea = e.get("endgame_allocation")
    if "endgame_allocation" in e and not (isinstance(ea, dict) and all(isint(v) and v >= 0 for v in ea.values())):
        errs.append("endgame_allocation: object skill -> non-negative integer")
    st = e.get("stats")
    if "stats" in e and not (isinstance(st, dict) and set(st) == {"strength", "dexterity", "vitality", "energy"}
                             and all(isinstance(v, str) for v in st.values())):
        errs.append("stats: object with exactly strength, dexterity, vitality, energy strings")
    for key in ("key_gear", "strengths", "weaknesses", "blocked_skills_needed"):
        if key in e and not strlist(e[key]):
            errs.append(f"{key}: must be a list of strings")
    for n, b in enumerate(e.get("blocked_skills_needed") or []):
        if isinstance(b, str) and not BLOCKED.match(b):
            errs.append(f"blocked_skills_needed[{n}]: '<Skill>: blocked|no driver|prerequisite <Skill>'")
    if "mercenary" in e and not isinstance(e["mercenary"], str):
        errs.append("mercenary: must be a string")
    rw = e.get("runewords")
    if "runewords" in e:
        if not isinstance(rw, list):
            errs.append("runewords: must be a list")
        else:
            for n, r in enumerate(rw):
                if not (isinstance(r, dict) and isinstance(r.get("name"), str) and r["name"]
                        and "ladder_only" in r and (r["ladder_only"] is None or isinstance(r["ladder_only"], bool))):
                    errs.append(f"runewords[{n}]: needs name and ladder_only (true|false|null)")
    srcs = e.get("sources")
    if "sources" in e:
        if not (isinstance(srcs, list) and srcs):
            errs.append("sources: non-empty list")
        else:
            for n, s in enumerate(srcs):
                if not (isinstance(s, dict) and set(s) == {"name", "url", "type", "accessed", "version"}):
                    errs.append(f"sources[{n}]: keys name,url,type,accessed,version")
                    continue
                if not (isinstance(s["name"], str) and s["name"]):
                    errs.append(f"sources[{n}].name: non-empty string")
                if not (isinstance(s["url"], str) and URL.match(s["url"])):
                    errs.append(f"sources[{n}].url: http(s) url")
                if s["type"] not in SRC_TYPES:
                    errs.append(f"sources[{n}].type: official|fullguide|wiki")
                if s["version"] not in SRC_VERS:
                    errs.append(f"sources[{n}].version: classic|d2r|both")
                try:
                    if not (isinstance(s["accessed"], str) and re.fullmatch(r"\d{4}-\d\d-\d\d", s["accessed"])):
                        raise ValueError
                    date.fromisoformat(s["accessed"])
                except ValueError:
                    errs.append(f"sources[{n}].accessed: YYYY-MM-DD")
    if "confidence" in e and e["confidence"] not in CONF:
        errs.append("confidence: SRC|CONSENSUS|DISAGREE|UNVERIFIED")
    if "notes" in e and not isinstance(e["notes"], str):
        errs.append("notes: must be a string")
    if PRIVATE.search(json.dumps(e)):
        errs.append("contains a private host name or home path")
    return errs


def load(catalog=CATALOG):
    """Return (builds, errors); builds are (class, entry) pairs from files that parsed."""
    builds, errors, seen = [], [], {}
    for p in sorted(catalog.glob("*.json")):
        cls = p.stem
        if cls not in CLASSES:
            errors.append(f"{p.name}: file name is not one of the classes")
            continue
        try:
            data = json.loads(p.read_text())
        except (OSError, ValueError) as ex:
            errors.append(f"{p.name}: unreadable JSON: {ex}")
            continue
        if not isinstance(data, list):
            errors.append(f"{p.name}: top level must be an array")
            continue
        for n, e in enumerate(data):
            eid = e.get("id", f"#{n}") if isinstance(e, dict) else f"#{n}"
            bad = validate_entry(e, cls)
            for m in bad:
                errors.append(f"{p.name}: {eid}: {m}")
            if isinstance(e, dict) and isinstance(e.get("id"), str):
                if e["id"] in seen:
                    errors.append(f"{p.name}: {eid}: duplicate id (also in {seen[e['id']]})")
                seen[e["id"]] = p.name
                if not bad:
                    builds.append((cls, e))
    return builds, errors


def cell(s):
    return str(s).replace("|", "/")


def render_index(builds):
    out = ["# Build catalog index", "",
           "> status: generated by `python3 -I tools/buildcatalog/check.py --index`; do not edit by hand. Schema: SCHEMA.md.",
           "", f"Builds: {len(builds)}", ""]
    out += ["## Per class", "", "| class | builds |", "|---|---|"]
    cc = Counter(c for c, _ in builds)
    out += [f"| {c} | {cc.get(c, 0)} |" for c in CLASSES]
    out += ["", "## Per tag", "", "| tag | builds |", "|---|---|"]
    tc = Counter(t for _, e in builds for t in e["tags"])
    out += [f"| {t} | {tc.get(t, 0)} |" for t in sorted(TAGS)]
    out += ["", "## Builds", "",
            "| class | id | name | roles | tags | version | leveling | bot | sources |",
            "|---|---|---|---|---|---|---|---|---|"]
    for c, e in sorted(builds, key=lambda x: (CLASSES.index(x[0]), x[1]["id"])):
        out.append("| " + " | ".join([c, e["id"], cell(e["name"]), ", ".join(e["roles"]), ", ".join(e["tags"]),
                                      ", ".join(e["versions"]), str(e["leveling_viability"]),
                                      str(e["bot_suitability"]["score"]), str(len(e["sources"]))]) + " |")
    return "\n".join(out) + "\n"


def main(argv, catalog=CATALOG):
    builds, errors = load(catalog)
    for m in errors:
        print(f"buildcatalog: {m}", file=sys.stderr)
    if errors:
        return 1
    idx = catalog / "INDEX.md"
    text = render_index(builds)
    if "--index" in argv:
        idx.write_text(text)
    if "--check-index" in argv:
        if not idx.exists() or idx.read_text() != text:
            print("buildcatalog: INDEX.md is stale; run python3 -I tools/buildcatalog/check.py --index", file=sys.stderr)
            return 1
    print(f"buildcatalog: {len(builds)} build(s) ok")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
