"""decomp45: what game.exe answered in the cases of a replay work dir (run in the dir sv45_run.sh made):
per AI the act kinds, the skill slot of a skill act, and the Vampire's aip5 / state3 classes.
Case line: 'which diff frame ...' before the first bar, the game's answer after the last bar ('act n unit ...')."""
import re, collections
ACTS = ["idle","a1","a2","s2","skill","walk","run","approach","keep","circle","wander","none","die","around","home","point","untraced","s3","s4","seq","fly","gone","s1","sc","mode_at","move_to","spawn","direct"]
names = [m.group(1) for m in (re.match(r'\s*\{\s*"([^"]+)"', l) for l in open('t/mon_ais_names.inc')) if m]
kinds = collections.defaultdict(collections.Counter); slots = collections.defaultdict(collections.Counter)
for l in open('c/act1/mon_ais_act1_cases.inc'):
    m = re.match(r'"(\d+) (.*)",?\s*$', l)
    if not m: continue
    ai = names[int(m.group(1))]; tail = m.group(2).rsplit('|', 1)[1].split()
    act = ACTS[int(tail[0])]; kinds[ai][act] += 1
    if act == 'skill': slots[ai][tail[1]] += 1
for ai in kinds:
    print('acts', ai, dict(sorted(kinds[ai].items())), 'skill slots', dict(sorted(slots[ai].items())))
