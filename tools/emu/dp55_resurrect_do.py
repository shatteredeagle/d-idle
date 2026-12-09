"""decomp55 E2: the DO of Resurrect (srvdofunc 97, FUN_005ccb10) of game.exe at every distance a real level offers.
    tools/emu/run-on-worker.sh --ttl 900 dp55_resurrect_do.py [difficulty] [levelid]
Scene (as dp49_raise.py / dp51_game_oracle.py): a Fallen Shaman S (leader) and its Fallen minion F in a booted game; S in room 0 of the
level, F in room k, so the shaman-to-corpse distance (FUN_005dc380) is whatever the level's rooms give. F is made a corpse (mode 12,
corpse bit, life 0) by hand; S's path gets the corpse as its target unit (FUN_00648b90; FUN_00553540 reads it back through FUN_00648bf0) and the real do
FUN_005ccb10(ecx game, edx S; stack skill 181, level 1) runs. Output `R room_k dist raised mode life flags` (dist = FUN_005dc380(S, F)).
Never runs a game; reads and writes only the emulator's memory."""
import os
import sys

import mm_launch
import subprocess

here = os.path.dirname(os.path.abspath(__file__))


def table(name):
    out = subprocess.run(['bash', os.path.join(here, 'mpq-table.sh'), name], capture_output=True, text=True).stdout
    L = [x for x in out.split('\n') if x.strip()]
    i = 0
    while L[i].split('\t')[0] not in ('Id', 'skill'):
        i += 1
    h = L[i].split('\t')
    return [dict(zip(h, l.split('\t'))) for l in L[i + 1:]]


def main():
    diff = int(sys.argv[1]) if len(sys.argv) > 1 else 0
    lid = int(sys.argv[2]) if len(sys.argv) > 2 else 2
    mons = {m['Id']: m for m in table('monstats')}
    sham_hc = int(mons['fallenshaman1']['hcIdx'])
    fall_hc = int(mons['fallen1']['hcIdx'])
    rooms = mm_launch.G(diff, lid=lid).rooms
    print('# level %d difficulty %d rooms %d' % (lid, diff, len(rooms)))
    for k in range(len(rooms)):
        g = mm_launch.G(diff, lid=lid)
        e = g.e

        def ctrl(u):
            p = e.r32(u + 0x14)
            return e.r32(p + 0x28) if p else 0

        def link(member, leader):
            c = ctrl(member)
            e.w32(c + 0x28, g.g)
            e.w32(c + 0x2c, e.r32(leader + 0xc))
            e.w32(c + 0x30, 1)
        S, _, _ = g.unit(sham_hc, 0)
        link(S, S)
        e.call(0x58f100, S, ecx=g.g, edx=S)
        F, _, _ = g.unit(fall_hc, k)
        link(F, S)
        e.call(0x58f100, F, ecx=g.g, edx=S)
        F1, _, _ = g.unit(fall_hc, 0)
        link(F1, S)
        e.call(0x58f100, F1, ecx=g.g, edx=S)
        e.w32(F + 0x10, 12)
        e.w32(F + 0xc4, e.r32(F + 0xc4) | 2)
        e.call(0x627260, F, 6, 0, 0)
        e.call(0x648b90, e.r32(S + 0x2c), F)         # the path's target unit (FUN_00553540 reads it back through FUN_00648bf0)
        if not S or not F:
            print('R %d unit not made S %#x F %#x' % (k, S, F))
            continue
        dist = e.call(0x5dc380, ecx=S, edx=F)
        # the harness room's collision words are 0x0001 (not built) with F's own plus footprint (0x1101 / 0x0101): the corpse's
        # spot is set free by hand, as a corpse leaves no footprint on open ground (the claim is the do's own test, not the grid)
        room1 = e.call(0x620bb0, F)
        c = e.r32(room1 + 0x20)
        x0, y0, w, h = (e.s32(c + 4 * i) for i in range(4))
        path = e.r32(F + 0x2c)
        fx, fy = e.call(0x6488c0, path), e.call(0x648900, path)
        for yy in range(fy - 3, fy + 4):
            for xx in range(fx - 3, fx + 4):
                if 0 <= xx - x0 < w and 0 <= yy - y0 < h:
                    e.mu.mem_write(c + 0x24 + 2 * ((yy - y0) * w + (xx - x0)), b'\x00\x00')
        buf = e.alloc(0x40)
        e.w32(buf + 8, 1)
        e.call(0x58f730, buf, ecx=g.g, edx=F1)       # the rally of a pack member (kind 1): every id of the leader's group gets a command, F (dead) too
        node = e.r32(ctrl(F) + 0x20)
        kind_before = e.r32(node + 8) if node else None
        before = e.r32(F + 0x10)
        if os.environ.get('DP55_GRID') and k == 1:
            path = e.r32(F + 0x2c)
            fx, fy = e.call(0x6488c0, path), e.call(0x648900, path)
            room1 = e.r32(F + 0x2c) and e.call(0x620bb0, F)
            c = e.r32(room1 + 0x20)
            x0, y0, w, h = (e.s32(c + 4 * i) for i in range(4))
            print('G F at', fx, fy, 'room', x0, y0, w, h)
            for yy in range(fy - 2, fy + 3):
                print('G', yy, ' '.join('%04x' % e.r16(c + 0x24 + 2 * ((yy - y0) * w + (xx - x0))) for xx in range(fx - 3, fx + 4)))
        if os.environ.get('DP55_PROBE'):
            print('P FUN_00553540(game,S)=%#x F=%#x FUN_0063ea40(F)=%d FUN_0063a320(F)=%d' % (e.call(0x553540, g.g, S), F, e.call(0x63ea40, F), e.call(0x63a320, F)))
        e.call(0x5ccb10, 181, 1, ecx=g.g, edx=S)
        ev = [e.call(0x5415a0, t, ecx=g.g, edx=F) for t in range(8)]
        cmdnode = e.r32(ctrl(F) + 0x20)
        print('R %d %d raised=%d mode %d->%d life %d flags %#x events(frame-%d) %s command_kind %s->%s' % (k, dist, int(e.r32(F + 0x10) != before), before, e.r32(F + 0x10), g.stat(F, 6), e.r32(F + 0xc4), e.r32(g.g + 0xa8), ','.join(str(x) for x in ev), kind_before, e.r32(cmdnode + 8) if cmdnode else None))


if __name__ == '__main__':
    main()
