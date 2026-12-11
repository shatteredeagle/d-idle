# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp73 A4-1: the Tyrael portal (object 566), game.exe's own functions run from their real entries.

  FUN_005b4670  the Terror's End record's dialog slot (ECX record, EDX event {+8 Tyrael, +0xc player id, +0x14 speaker class, +0x18 message})
                with message 0x4e20 (the menu row "Travel to Harrogath"); it calls FUN_005b45e0 (the portal creation) itself.
  FUN_005b5840  object 566's InitFn (objects.txt InitFn 78, table 0x731bc0): sets the new object's mode.
  FUN_005b5880  object 566's OperateFn (objects.txt OperateFn 73, table 0x732d18): what entering requires.
  FUN_005b5030  the record's +0xd8 slot (a player (re)joins): clears bit 9 of word 0x1a when the portal was not used.
The quest bit array is the real one (real FUN_0065c310/60/a0 over real FUN_00410b10/30/50 on a byte array); hooked (not the claim):
player data FUN_006221a0, room/level/act getters, free-spot search, unit creation FUN_00555230, the mode setter 0x624690,
the client lookup, packets, the level move FUN_0054b830 (records its arguments).  Prints one line per case.
    python3 d73_portal.py [--exe game.exe]
"""
import argparse, itertools, os, sys
EMU = os.environ.get("D2_UP_EMU", os.path.expanduser("~/d2d-lab/emu/upstream/tools/emu"))
sys.path.insert(0, EMU); os.chdir(EMU)
import emu
from unicorn.x86_const import UC_X86_REG_ECX, UC_X86_REG_EDX

class Rig:
    def __init__(self, exe):
        e = self.e = emu.Emu(exe)
        self.log = []
        self.game = e.alloc(0x200); self.bits = e.alloc(0x100); self.st = e.alloc(0x10); e.w32(self.st, self.bits)
        self.pdata = e.alloc(0x100)
        for d in range(3): e.w32(self.pdata + 0x10 + 4 * d, self.st)      # one bit array for every difficulty (game+0x6d = 0)
        self.player = e.alloc(0x100); self.tyrael = e.alloc(0x100); self.obj = e.alloc(0x100)
        self.act = 3; self.record = e.alloc(0x100); self.sub = e.alloc(0x100); e.w32(self.record + 4, self.game); e.w32(self.record + 0x18, self.sub)
        self.found_record = True
        e.hook(0x6221A0, lambda c: self.pdata, 1)
        e.hook(0x620BB0, lambda c: 0x4000 + c.arg(0), 1)            # room handle of a unit
        e.hook(0x61A1B0, lambda c: 0x5000, 1)                        # level of a room
        e.hook(0x6427F0, lambda c: self.act, 1)                      # act index of a level
        e.hook(0x620870, self.pos, 2)                                # unit position (x, y)
        e.hook(0x545340, lambda c: self.rec("freespot"), 0)           # keeps the room and position (found)
        e.hook(0x555230, self.create, 7)
        e.hook(0x543640, lambda c: self.record if self.found_record else 0, 0)
        e.hook(0x624690, lambda c: self.rec("mode", c.arg(1)), 2)
        e.hook(0x5531C0, lambda c: 0x77, 1)                          # client handle
        e.hook(0x535060, lambda c: 0, 0)
        e.hook(0x554190, lambda c: self.rec("quest-log-resend"), 1)
        e.hook(0x53D710, lambda c: self.rec("send-act-end"), 0)
        e.hook(0x53D940, lambda c: self.rec("send-act", c.mu.reg_read(UC_X86_REG_EDX)), 0)
        e.hook(0x553380, lambda c: self.rec("voice", c.mu.reg_read(UC_X86_REG_EDX)), 1)
        e.hook(0x54B830, lambda c: self.rec("move-to-level", c.arg(0), c.arg(1)), 2)
        e.hook(0x5455B0, lambda c: self.rec("5455b0"), 0)
        e.hook(0x5B4FF0, lambda c: self.rec("5b4ff0"), 2)
        e.hook(0x544350, lambda c: self.rec("set-state", c.mu.reg_read(UC_X86_REG_EDX)), 2)
        e.hook(0x5537D0, lambda c: self.rec("per-player-walk"), 2)
        e.hook(0x545780, lambda c: self.rec("545780"), 1)
        e.mu.mem_write(self.game + 0x6d, b"\x00")

    def rec(self, *a):
        self.log.append(a); return 0
    def pos(self, c):
        self.e.w32(c.arg(1), 1000); self.e.w32(c.arg(1) + 4, 2000); return 0
    def create(self, c):
        self.rec("create-unit", "type", c.mu.reg_read(UC_X86_REG_ECX), "class", c.mu.reg_read(UC_X86_REG_EDX), "x", c.arg(0), "y", c.arg(1)); return self.obj
    def word(self, w, v):
        self.e.mu.mem_write(self.bits + 2 * w, v.to_bytes(2, "little"))
    def getword(self, w):
        return int.from_bytes(self.e.read(self.bits + 2 * w, 2), "little")
    def reset(self, expansion=1, w26=0, w28=0, act=3, built=0):
        self.e.mu.mem_write(self.bits, bytes(0x100)); self.word(26, w26); self.word(28, w28)
        self.e.w32(self.game + 0x70, expansion); self.act = act
        self.e.mu.mem_write(self.sub, bytes(0x100)); self.e.mu.mem_write(self.sub + 0x45, bytes([built]))
        self.e.w32(self.player + 0xc, 0x99)
        self.log.clear()
    def dialog(self, message, cls=0x16F):
        ev = self.e.alloc(0x40)
        self.e.w32(ev + 8, self.tyrael); self.e.w32(ev + 0xc, self.player)
        self.e.mu.mem_write(ev + 0x14, cls.to_bytes(2, "little")); self.e.mu.mem_write(ev + 0x18, message.to_bytes(2, "little"))
        self.e.call(0x5B4670, ecx=self.record, edx=ev)
    def operate(self):
        ctx = self.e.alloc(0x10); self.e.w32(ctx, self.game); self.e.w32(ctx + 4, self.obj); self.e.w32(ctx + 8, self.player)
        return self.e.call(0x5B5880, ecx=ctx) & 0xFFFFFFFF

def main():
    ap = argparse.ArgumentParser(); ap.add_argument("--exe", default=os.environ.get("GAMEEXE")); a = ap.parse_args()
    r = Rig(a.exe)
    print("== Tyrael row (message 0x4e20) FUN_005b4670, speaker class 0x16f")
    for exp, w26, built in itertools.product((0, 1), (0, 1, 1 << 13, 0x2001), (0, 1)):
        r.reset(expansion=exp, w26=w26, built=built); r.dialog(0x4E20)
        print(f"expansion={exp} word26_in={w26:#06x} portal_already_built={built} -> word26_out={r.getword(26):#06x} built_after={r.e.read(r.sub+0x45,1)[0]} calls={r.log}")
    r.reset(expansion=1); r.dialog(0x4E20, cls=0x100)
    print("other speaker class 0x100:", r.getword(26), r.log)
    print("== InitFn FUN_005b5840 (object 566 created): record present / absent, record state byte +0x40")
    for found, st in itertools.product((True, False), (0, 1, 2)):
        r.reset(); r.found_record = found; r.e.mu.mem_write(r.sub + 0x40, bytes([st]))
        ctx = r.e.alloc(0x10); r.e.w32(ctx, r.game); r.e.w32(ctx + 4, r.obj)
        r.e.call(0x5B5840, ecx=ctx)
        print(f"record_found={found} state_in={st} -> state_out={r.e.read(r.sub+0x40,1)[0]} mode_calls={[x for x in r.log if x[0]=='mode']}")
    r.found_record = True
    print("== OperateFn FUN_005b5880 (click or touch reaches it only through the operate dispatch)")
    for exp, w26, w28, act in itertools.product((0, 1), (0, 1, 1 << 13, 2, 0x2001, 0x0200), (0, 1), (2, 3, 4)):
        r.reset(expansion=exp, w26=w26, w28=w28, act=act)
        ret = r.operate()
        moved = [x for x in r.log if x[0] == "move-to-level"]
        print(f"expansion={exp} word26={w26:#06x} word28={w28:#06x} player_act_index={act} -> moved={moved} word28_out={r.getword(28):#06x} ret={ret} calls={[x[0] for x in r.log]}")
    print("== FUN_005b5030 (record +0xd8, a player joins): bit 9 of word 26 set, word 28 bit 0 clear or set")
    for exp, w26, w28 in itertools.product((0, 1), (0x0200, 0x2201, 0x0001), (0, 1)):
        r.reset(expansion=exp, w26=w26, w28=w28)
        ctx = r.e.alloc(0x20); r.e.w32(ctx, r.game); r.e.w32(ctx + 0xc, r.player)
        r.e.call(0x5B5030, edx=ctx)
        print(f"expansion={exp} word26_in={w26:#06x} word28={w28:#06x} -> word26_out={r.getword(26):#06x}")
if __name__ == "__main__":
    main()
