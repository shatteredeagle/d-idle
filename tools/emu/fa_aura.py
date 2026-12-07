"""fetishaura (worker host): what game.exe's FetishAura (skill 177, srvdofunc 111 = FUN_005ce670) does, run natively.
    tools/emu/run-on-worker.sh --ttl 1500 fa_aura.py [diff]
A booted game (mm_launch.G, Blood Moor, difficulty diff), a Fetish Shaman of rank 2..4 (hcIdx 279..281, FetishAura level = rank, monstats Sk2lvl),
then every monster class at several offsets from the caster; for each the stat 68 (attackrate), state 0x19 (fetishaura) and 'state flag' are read
back (FUN_00625480, FUN_00639df0) before and after FUN_005ce670(game, shaman; skill 177, level L). Prints  U class name dx dy before -> after.
Also prints the skill row bytes the applier reads (+0x148 / +0x14c / +0x150). Hooked: nothing but the emulator's stubs. Never runs a game."""
import sys
import mm_launch

AURA, STAT, STATE = 177, 68, 0x19


TOT = [0, 0, {}]


def main():
    diff = int(sys.argv[1]) if len(sys.argv) > 1 else 0
    mode = sys.argv[2] if len(sys.argv) > 2 else 'nat'     # nat: game.exe as is; host: FUN_00650d70 (the ally test) says hostile; patch: host and the skip at 0x5ce716 nopped
    g = mm_launch.G(diff)
    e = g.e
    rows = mm_launch.rows
    import os, subprocess
    here = os.path.dirname(os.path.abspath(__file__))
    mons = {}
    out = subprocess.run(['bash', os.path.join(here, 'am_env.sh'), 'table', 'monstats'], capture_output=True, text=True).stdout.split('\n')
    h = out[0].split('\t')
    for l in out[1:]:
        f = l.split('\t')
        if len(f) > 5 and f[0]: mons[f[0]] = dict(zip(h, f))
    if mode in ('host', 'patch'):
        e.hook(0x650d70, lambda e: 0, 2)
    if mode == 'patch':
        e.mu.mem_write(0x5ce716, b'\x90\x90')
    print('M mode', mode)
    # skill row words the applier reads
    srow = e.r32(0x744304)
    base = e.r32(srow + 0xb98) + AURA * 0x23c
    print('S skill row +0x148 %d +0x14c %d +0x150 %d (Param1 / Param2 / Param3 as read by FUN_0056ebe0)' % (e.s32(base + 0x148), e.s32(base + 0x14c), e.s32(base + 0x150)))
    for rank in (2, 3, 4):
        lvl = rank
        cls = int(mons['fetishshaman%d' % rank]['hcIdx'])
        room, x, y = g.spot(7)
        rm = [r for r in g.rooms if r[0] == room][0]
        print('R room', rm[1:5], 'spot', x, y, flush=True)
        sh = e.call(0x555230, x, y, g.g, room, 1, 1, 0, ecx=1, edx=cls)
        cases = []
        names = ['fetish1', 'fetish2', 'fetish3', 'fetish4', 'fetish5', 'fetish6', 'fetish7', 'fetish8', 'bonefetish2', 'bonefetish4', 'fetishblow2', 'fetishshaman3', 'zombie1', 'skeleton1']
        for i, n in enumerate(names):
            if n not in mons: continue
            for dx in (-3, 2, 6, 9):
                u = e.call(0x555230, x + dx, y + (i % 3), g.g, room, 1, 1, 0, ecx=1, edx=int(mons[n]['hcIdx']))
                print('P', n, dx, i % 3, hex(u), flush=True)
                if u: cases.append((n, dx, u))
        before = {u: (g.stat(u, STAT), e.call(0x639df0, u, STATE)) for _, _, u in cases}
        sb = (g.stat(sh, STAT), e.call(0x639df0, sh, STATE), e.r32(sh + 0xc4))
        try:
            e.call(0x5ce670, AURA, lvl, ecx=g.g, edx=sh)
        except Exception as ex:
            print('R rank %d FUN_005ce670 failed: %s' % (rank, type(ex).__name__ + str(ex)[:160])); continue
        sa = (g.stat(sh, STAT), e.call(0x639df0, sh, STATE), e.r32(sh + 0xc4))
        print('C rank %d level %d shaman stat68/state/flags before %s after %s' % (rank, lvl, sb, sa))
        for n, dx, u in cases:
            print('F', n, dx, 'class', e.r32(u + 4), 'flags %#x' % e.r32(u + 0xc4), 'mode', e.r32(u + 0x10), 'FUN_00554200(shaman,u)=%d' % e.call(0x554200, u, ecx=g.g, edx=sh), 'FUN_005c3420=%d' % e.call(0x5c3420, u, ecx=g.g, edx=sh), flush=True)
            a = (g.stat(u, STAT), e.call(0x639df0, u, STATE))
            TOT[0] += 1
            if a[1]:
                TOT[1] += 1
                TOT[2][n] = a[0]
            print('U', mode, 'rank %d %s dx %d  stat68/state before %s -> after %s' % (rank, n, dx, before[u], a))

    print('T mode %s diff %d pairs %d state-applied %d classes %s' % (mode, diff, TOT[0], TOT[1], sorted(TOT[2].items())))


main()
