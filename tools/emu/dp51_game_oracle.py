"""dp51: the E4 grid of dp49_raise.py with a per-case dump (aip4 dx dy game_found) for the d2d differential, decomp51.
    tools/emu/run-on-worker.sh --ttl 1200 dp51_game_oracle.py 0   (writes $D2_SCRATCH/dp51_oracle_grid.txt)
Original header (dp49_raise.py):
Scene: units spawned by FUN_00555230 in a booted Blood Moor game (mm_launch.G); the group links are written by hand the way the spawner leaves them
(member control +0x28 the game pointer, +0x2c id and +0x30 type of the leader; the leader's group list +0x34 by the real FUN_0058f100).
 E1 the rally FUN_0058f730 from a pack member: which members get a command node (control +0x20), dead ones included?
 E2 the revive step FUN_005cc960 + the mode request: which words of the unit and of its AI control change (command, group links, state)?
 E5 the events the raise leaves pending on the unit (FUN_005415a0: the frame of the earliest of a type), so the length of the raise mode
 E3 the shaman's non-unique corpse search (FUN_005dd0b0 type 9, callback FUN_005dcda0): who is found for a leader shaman, for a shaman that is a minion,
    with the corpse in range and out of range.
Never runs a game; the answers outside the claim are the emulator's."""
import os
import subprocess
import sys

import mm_launch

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
    mons = {m['Id']: m for m in table('monstats')}
    g = mm_launch.G(diff)
    e = g.e
    sham_hc = int(mons['fallenshaman1']['hcIdx'])
    fall_hc = int(mons['fallen1']['hcIdx'])
    aip4 = int(mons['fallenshaman1'].get('aip4', '0') or 0)
    print('aip4 column of fallenshaman1 (Normal):', mons['fallenshaman1'].get('aip4'), 'rawcols', [k for k in mons['fallenshaman1'] if k.startswith('aip') or 'AIP' in k][:6])

    def ctrl(u):
        p = e.r32(u + 0x14)
        return e.r32(p + 0x28) if p else 0

    def uid(u):
        return e.r32(u + 0xc)

    def words(c, n=0x40):
        return [e.r32(c + i) for i in range(0, n, 4)]

    def link(member, leader):
        c = ctrl(member)
        print('  link: control words +0x28/2c/30 before', [hex(e.r32(c + o)) for o in (0x28, 0x2c, 0x30)])
        e.w32(c + 0x28, g.g)
        e.w32(c + 0x2c, uid(leader))
        e.w32(c + 0x30, 1)

    def group_ids(leader):
        out = []
        n = e.r32(ctrl(leader) + 0x34)
        while n:
            out.append(e.r32(n))
            n = e.r32(n + 4)
        return out

    def cmd_kind(u):
        n = e.r32(ctrl(u) + 0x20)
        return e.r32(n + 8) if n else None

    def make(cls, k):
        u, x, y = g.unit(cls, k)
        return u, x, y

    def pack(leader_cls, member_cls_list, k):
        L, lx, ly = make(leader_cls, k)
        link(L, L)
        e.call(0x58f100, L, ecx=g.g, edx=L)
        mem = []
        for cls in member_cls_list:
            u, x, y = make(cls, k)
            link(u, L)
            e.call(0x58f100, u, ecx=g.g, edx=L)
            mem.append(u)
        return L, mem

    # E1 / E2: a shaman-led pack of two Fallen, one of them dead
    S, (F1, F2) = pack(sham_hc, [fall_hc, fall_hc], 3)
    print('control of a spawned unit: S', hex(ctrl(S)), 'F1', hex(ctrl(F1)), 'F2', hex(ctrl(F2)))
    print('E0 leader group list ids (S, F1, F2 = %d %d %d): %s' % (uid(S), uid(F1), uid(F2), group_ids(S)))
    e.w32(F2 + 0x10, 12)
    e.w32(F2 + 0xc4, e.r32(F2 + 0xc4) | 2)
    e.call(0x627260, F2, 6, 0, 0)
    buf = e.alloc(0x40)
    e.w32(buf + 8, 1)
    print('E1 before rally: command word [ctrl+0x20]: S %s F1 %s F2(dead mode %d) %s' % (cmd_kind(S), cmd_kind(F1), e.r32(F2 + 0x10), cmd_kind(F2)))
    e.call(0x58f730, buf, ecx=g.g, edx=F1)
    print('E1 after rally sent by F1 (a minion): command kind: S %s F1 %s F2(dead) %s' % (cmd_kind(S), cmd_kind(F1), cmd_kind(F2)))
    before = words(ctrl(F2))
    ubefore = (e.r32(F2 + 0x10), e.r32(F2 + 0xc4), g.stat(F2, 6))
    e.call(0x5cc960, ecx=g.g, edx=F2)
    mode = e.call(0x5fd7b0, ecx=F2, edx=1)
    req = e.alloc(0x40)
    e.call(0x5a7e60, F2, mode, req)
    e.call(0x5a7c20, g.g, req, 1 if mode != 14 else 0)
    after = words(ctrl(F2))
    print('E2 unit (mode, flags, life) before %s after (%d, %#x, %d)' % (ubefore, e.r32(F2 + 0x10), e.r32(F2 + 0xc4), g.stat(F2, 6)))
    print('E2 AI control words changed by the revive step and the mode request:', [(hex(4 * i), hex(a), hex(b)) for i, (a, b) in enumerate(zip(before, after)) if a != b] or 'none')
    print('E2 command kind after the raise: F2 %s; group list of S still: %s; F2 leader link words %s' % (cmd_kind(F2), group_ids(S), [hex(e.r32(ctrl(F2) + o)) for o in (0x28, 0x2c, 0x30)]))

    frame = e.r32(g.g + 0xa8)
    print('E5 game frame %d; pending events of F2 after the raise (type: frame, FUN_005415a0 earliest, 0 none): %s' % (frame, {t: e.call(0x5415a0, t, ecx=g.g, edx=F2) for t in range(0, 8)}))
    # E3: the type 9 search. limit is aip4 squared in the real think; here a parameter
    def search(searcher, limit):
        ctx = e.alloc(0x40)
        for i in range(0, 0x40, 4):
            e.w32(ctx + i, 0)
        e.w32(ctx + 0xc, limit)
        e.call(0x5dd0b0, ctx, 0, 9, ecx=g.g, edx=searcher)
        return e.r32(ctx), e.r32(ctx + 4)

    def corpse(u):
        e.w32(u + 0x10, 12)
        e.w32(u + 0xc4, e.r32(u + 0xc4) | 2)

    def dist(a, b):
        return e.call(0x5dc380, ecx=a, edx=b)

    S2, (G1, G2) = pack(sham_hc, [fall_hc, fall_hc], 3)
    corpse(G2)
    for lim in (0, 100, 10 ** 6):
        f, n = search(S2, lim)
        print('E3a leader shaman S2 (own group), corpse G2 same spot, dist %d limit %d: found %s (G2 is %s) count %d' % (dist(S2, G2), lim, hex(f), hex(G2), n))
    L, (SM, H1) = pack(fall_hc, [sham_hc, fall_hc], 3)
    corpse(H1)
    f, n = search(SM, 10 ** 6)
    print('E3b shaman SM a minion of Fallen leader L, corpse H1 (its brother) in the leader group, limit 1e6: found %s count %d' % (hex(f), n))
    f, n = search(L, 10 ** 6)
    print('E3c the Fallen leader L searching (not a shaman, only the callback): found %s (H1 %s) count %d' % (hex(f), hex(H1), n))
    S4, (K1,) = pack(sham_hc, [fall_hc], 3)
    K3, _, _ = make(fall_hc, 8)
    link(K3, S4)
    e.call(0x58f100, K3, ecx=g.g, edx=S4)
    corpse(K3)
    for lim in (100, 10 ** 6):
        f, n = search(S4, lim)
        print('E3d corpse K3 of S4 in another room (dist %d), limit %d: found %s (K3 %s)' % (dist(S4, K3), lim, hex(f), hex(K3)))

    # E4: the corpse's offset from the shaman over a grid; the path's coordinate words found by asking FUN_006488c0 / FUN_00648900
    path = e.r32(G2 + 0x2c)
    px, py = e.call(0x6488c0, path), e.call(0x648900, path)
    offx = [o for o in range(0, 0x40, 2) if e.r16(path + o) == px]
    offy = [o for o in range(0, 0x40, 2) if e.r16(path + o) == py]
    print('E4 path x %d y %d; 16 bit words equal x at %s, y at %s' % (px, py, offx, offy))
    import struct
    def w16(a, v): e.mu.mem_write(a, struct.pack('<H', v & 0xffff))
    ox = oy = None
    for o in offx:
        w16(path + o, px + 7)
        if e.call(0x6488c0, path) == px + 7:
            ox = o
        w16(path + o, px)
    for o in offy:
        w16(path + o, py + 7)
        if e.call(0x648900, path) == py + 7:
            oy = o
        w16(path + o, py)
    assert ox is not None and oy is not None, 'coordinate words not found'
    print('E4 FUN_006488c0 / FUN_00648900 read the 16 bit words at path +%#x / +%#x' % (ox, oy))
    sp = e.r32(S2 + 0x2c)
    sx, sy = e.call(0x6488c0, sp), e.call(0x648900, sp)
    size = e.call(0x620510, S2)
    print('E4 shaman at (%d, %d), FUN_00620510 size %d' % (sx, sy, size))
    cases = diff_n = 0
    dump = []
    first_diffs = []
    def nd(dx, dy):
        a, b = max(abs(dx) - size, 0), max(abs(dy) - size, 0)
        return (min(a, b) + 2 * max(a, b)) // 2
    port_diff = 0
    for aip4 in (10, 24, 26, 40):
        limit = aip4 * aip4
        for dx in range(-60, 61, 4):
            for dy in range(-60, 61, 4):
                w16(path + ox, sx + dx)
                w16(path + oy, sy + dy)
                f, n = search(S2, limit)
                game = f == G2
                d2d_rule = dx * dx + dy * dy <= limit
                port_diff += game != (nd(dx, dy) <= limit)
                cases += 1
                dump.append('%d %d %d %d' % (aip4, dx, dy, 1 if game else 0))
                if game != d2d_rule:
                    diff_n += 1
                    if len(first_diffs) < 6:
                        first_diffs.append((aip4, dx, dy, game, d2d_rule, dist(S2, G2)))
    print('E4 corpse of the shaman\'s own minion over an offset grid: %d cases, game found vs d2d rule (dx^2 + dy^2 <= aip4^2) differ in %d' % (cases, diff_n))
    print('E4 game found vs the linear rule near_distance(dx, dy, size) <= aip4^2 (FUN_005dc380 as d2d\'s near_distance): differ in %d of %d' % (port_diff, cases))
    print('E4 first differing (aip4, dx, dy, game found, d2d accepts, FUN_005dc380):', first_diffs)
    w16(path + ox, sx)
    w16(path + oy, sy)
    for dx in (100, 200, 400, 500):
        w16(path + ox, sx + dx)
        dump.append('%d %d %d %d' % (24, dx, 0, 1 if search(S2, 576)[0] == G2 else 0))
        print('E4 far corpse dx %d (aip4 24, limit 576): game found %s, FUN_005dc380 %d' % (dx, search(S2, 576)[0] == G2, dist(S2, G2)))

    open(os.environ.get('D2_SCRATCH', '/tmp') + '/dp51_oracle_grid.txt', 'w').write('\n'.join(dump) + '\n')


main()
