"""tsd4: print the Skills.txt cells of Taunt and Howl (length columns) from the patched MPQ stack."""
import emu as emu_module
e = emu_module.Emu()
t = e.mpq_file("data\\global\\excel\\Skills.txt").decode("latin-1").splitlines()
h = t[0].split("\t")
for l in t[1:]:
    f = l.split("\t")
    if f[1] in ("137", "130") or f[0] in ("Taunt", "Howl"):
        print({k: v for k, v in zip(h, f) if k in ("skill", "Id", "srvdofunc", "aurastate", "auratargetstate", "auralencalc", "aurarange", "passivestate", "stsuccessonly", "periodic", "perdelay", "summon", "Param1", "Param2", "Param3", "Param4", "Param5", "Param6", "Param7", "Param8", "cltmissile", "srvmissile", "calc1", "calc2", "calc3", "calc4") or "len" in k.lower()})
