"""fidstatic: read dwords/bytes of game.exe 1.14d by virtual address (static, no emulation). usage: fids_rd.py EXE d|b|w ADDR COUNT"""
import sys, struct, pefile
exe, kind, addr, n = sys.argv[1], sys.argv[2], int(sys.argv[3], 16), int(sys.argv[4])
pe = pefile.PE(exe, fast_load=True)
base = pe.OPTIONAL_HEADER.ImageBase
img = pe.get_memory_mapped_image()
sz = {"d": 4, "w": 2, "b": 1}[kind]
f = {"d": "<I", "w": "<H", "b": "<B"}[kind]
for i in range(n):
    off = addr - base + i * sz
    v = struct.unpack_from(f, img, off)[0]
    print(f"{addr + i * sz:08x}  {v:#x}  ({v})")
