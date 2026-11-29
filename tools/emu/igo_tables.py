#!/usr/bin/env python3
"""itemoracle-probe (G0a): print the affix table rows behind ids the probe reports (debug aid; prints to the terminal only).

The combined affix index the item stores (data +0x38.. prefixes, +0x3e.. suffixes) maps to MagicSuffix rows first, then
MagicPrefix rows, then the automagic rows (the header of FUN_00633ed0's table; V by name match in the probe run).

    python igo_tables.py ID [ID ...]
"""
import sys

import drops

KEYS = ("Name", "spawnable", "rare", "level", "maxlevel", "levelreq", "classspecific", "class", "frequency", "group",
        "mod1code", "itype1", "itype2", "itype3", "etype1")


def main():
    o = drops.Oracle(items=True)
    e = o.e
    a = e.call(0x633ed0)
    rows = e.r32(a + 4)
    n_suf = (e.r32(a + 12) - rows) // 0x90
    n_pre_end = (e.r32(a + 16) - rows) // 0x90
    suf, pre = drops.txt_rows(e, "MagicSuffix"), drops.txt_rows(e, "MagicPrefix")
    print(f"# table: {e.r32(a)} rows, suffixes 0..{n_suf - 1} ({len(suf)} txt lines), prefixes {n_suf}..{n_pre_end - 1} ({len(pre)} txt lines)")
    for i in map(int, sys.argv[1:]):
        name = e.read(rows + i * 0x90, 32).split(b"\0")[0].decode("latin-1")
        src = suf[i] if i < n_suf and i < len(suf) else pre[i - n_suf] if n_suf <= i < n_pre_end and i - n_suf < len(pre) else {}
        print(i, name, {k: src[k] for k in KEYS if k in src})


if __name__ == "__main__":
    main()
