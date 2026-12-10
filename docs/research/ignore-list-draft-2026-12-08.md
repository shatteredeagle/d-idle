# Ignore-list draft for d2decomped: the CRT and runtime code in game.exe 1.14d

> status: LOCAL DRAFT (card ignorelist, 2026-12-08). Nothing is posted, pushed or opened upstream. The user decides. Read from upstream main `bf2909aad` (fetched 2026-12-08 into the private fork checkout; files read with `git show upstream/main:<path>`, no checkout changed). Tags: V run = a script was run and its output compared with a before run; D = derived from upstream's committed TSVs; S = shown by an upstream doc; I = inferred; U = unverified. No game.exe disassembly was opened for this card: every per-function claim rests on upstream's own Ghidra exports and on `crt.md`, so none is V read.

Why: the maintainer said (Discord, 2026-12-08) that someone could mark the std library, Windows and MSVC parts of game.exe as ignored. This page finds how the project ignores code today, lists what is left of that kind, and gives the list in the project's own format.

## 1. How ignoring works today (V read, upstream `tools/gaps.py`)

`tools/gaps.py` builds the gap map. A function leaves the totals ("Not counted") in three ways, all in `build()`:

| Mechanism | Rule | File | Count on `bf2909aad` (V run) |
|---|---|---|---|
| library | Ghidra gave the function a name that does not start with `FUN_`, `thunk_FUN_` or `d2d_` (a signature match: the CRT, import thunks, SEH funclets) | none: decided by the name in `game-functions.tsv` | 748 |
| dead | a row of `docs/research/re/stubs.md` (kinds stub, dead, orphan, unreachable) names the function in its **Address** cell | `stubs.md` | 604 |
| platform | the function is a row of `docs/research/re/win32.tsv` (`address size apis`, written by `tools/ghidra/win32.py`: a Win32 call and nothing below but library code) | `win32.tsv` | 121 |

The three are summed into "Not counted"; `done` needs every counted function ported or verified, so an unignored CRT function that is only "cited" keeps the map from ever reaching DONE. There is no skip list for functions Ghidra left as `FUN_`. `docs/research/re/crt.md` already documents the unnamed CRT routines ("d2d ... ports none of it"), but they still count as cited. That is the gap this draft closes. (I: the maintainer did not name a mechanism; this is the one the repo has.)

## 2. What is runtime code in game.exe (D, from `game-functions.tsv`, 13,048 functions, 2,600,618 bytes)

| Region | Contents | Evidence | State |
|---|---|---|---|
| `0x00681a48` to `0x006b00b3` (791 functions, 138,206 bytes) | the statically linked VS2005 CRT: from `__security_check_cookie` (`0x681a48`, a Ghidra signature name, V read in `game-functions.tsv`) to `__mbschr` (`0x6b00a0`, 19 bytes, signature name). `crt.md` says the same range (S) | `crt.md` table rows, each tied to a CRT routine by caller, callee and Win32 call (I: names are readings) | 570 library-named (96,744 bytes) already ignored, 8 in `win32.tsv`, **206 `FUN_` rows in `crt.md` (39,638 bytes) still counted: the draft**, 7 held back (section 4) |
| `0x006b00b4` to `0x006b01a4` | import thunks (`ImmGetContext`, `WinVerifyTrust`, ordinals) | named by Ghidra from the import table (`game-imports.tsv`) | library-named, already ignored |
| `0x006b01b0` to `0x006b1300` | Storm explode and file code after the thunks (31 functions, 4,487 bytes; `storm-file.md`) | doc rows only | NOT proposed (Blizzard middleware, section 5) |
| SEH funclets (`Unwind@`, `Catch_All@`) | compiler-generated unwind code, 87 functions, 876 bytes, from `0x6b4c42` and `0x6c9bf0` | Ghidra names | library-named, already ignored |
| `0x006c9b6a` onward | DirectDraw and Imm ordinals | import thunks | library-named |

The C++ standard library is not in game.exe in a form to list: VS2005-era Blizzard code uses its own templates (`TSList`, in the Storm and Game.cpp orphans of `stubs.md`), and the MSVC `exception` and `bad_exception` classes are the only std types, already inside the CRT range (`crt.md` lines near 294 to 300).

Evidence that the 206 are CRT and not game logic (D): no `game-srcfiles.tsv` row (the source file an assert names) lies between `0x67eed0` (`DRLG/OutJung.cpp`) and `0x6b59a0` (`Src/d3dCore.cpp`), so no game source file is placed inside the span; the game's DRLG code ends with `FUN_006817d0` (625 bytes, ending at `0x681a41`, named neighbours `outdoor_*` in names.tsv) and the first CRT symbol follows at `0x681a48`. Of the 206 rows, 194 have no caller outside the CRT span (only other CRT code reaches them).

## 3. The draft file

Proposed new file `docs/research/re/library.tsv`, same shape as `win32.tsv` (`address size ...`), plus the three-line change to `tools/gaps.py` that reads it. Full content: 206 rows, 39,638 bytes, in the sibling file `ignore-list-draft-2026-12-08.library.tsv` and below.

`tools/gaps.py` change (V run: applied to a scratch copy of upstream main, `tools/gaps.py` run before and after):

```diff
@@ -356,12 +356,13 @@ def build(with_issues):
     dead = {h for g in gaps if g["kind"] == "stub"
             for h in map(funcs.holding, addresses(g["row"].get("Address", ""))) if h}
     platform = {int(a, 16) for a, *_ in read_tsv("win32.tsv", optional=True)}
+    crt = {int(a, 16) for a, *_ in read_tsv("library.tsv", optional=True)}
 
     # Per function.
     records = []
     for a, entry in info.items():
         name = entry["name"]
-        library = not name.startswith(("FUN_", "thunk_FUN_", "d2d_"))  # d2d_: tools/ghidra/ApplySymbols ran
+        library = a in crt or not name.startswith(("FUN_", "thunk_FUN_", "d2d_"))  # d2d_: tools/ghidra/ApplySymbols ran
         status = status_of(entry["kinds"])
         path = files.get(a) or inferred.get(a, "")
         ported_callers = sum(1 for c in callers[a] if info[c]["kinds"] & {2, 3})
```

Result of the run (V run, `python3 tools/gaps.py` on `bf2909aad`, before / after):

| | before | after |
|---|---|---|
| library (not counted) | 748 | 954 |
| cited | 4,153 functions, 773,350 bytes | 3,948 functions, 733,725 bytes |
| untouched | 614 functions, 79,312 bytes | 613 functions, 79,299 bytes |
| oracle, ported, verified | 2,457 / 1,674 / 2,678 | unchanged |

So 206 functions and 39,638 bytes leave the totals: 205 cited and 1 untouched (`FUN_006987ee`, the x87 exit). Nothing ported, verified or oracle-checked leaves, by construction (section 4).

Format of each row: `address<TAB>size<TAB>name<TAB>evidence`. The name column is `crt.md`'s reading (I) or a name from `names.tsv`; evidence `crt.md` means the function is a row of that table (S).

```
address	size	name	evidence
00681ab6	9	`_lockexit`	crt.md
00681abf	9	`_unlockexit`	crt.md
00681ac8	24	`_initterm`	crt.md
00681d27	211	crt_exit	crt.md
00681df4	15	`doexit`'s `__finally`	crt.md
00681f6a	114	`_fclose_nolock`	crt.md
00682050	8	`_fclose`'s `__finally`	crt.md
00682058	308	`fputc`	crt.md
0068218f	8	`FUN_00682058`'s `__finally`	crt.md
00682390	10	`__fsopen`'s `__finally`	crt.md
00682526	29	`_snprintf_c_l` (4 fixed arguments)	crt.md
00682f3d	1	the thread FP hook	crt.md
00683080	289	`floor`	crt.md
00683700	185	`__onexit_nolock`	crt.md
0068381e	6	`__onexit`'s `__finally`	crt.md
00683ce9	9	`_realloc`'s `__finally`	crt.md
00683dc0	121	`_recalloc`	crt.md
00683e7f	9	`_V6_HeapAlloc`'s `__finally`	crt.md
00684016	9	`_free`'s `__finally`	crt.md
006842ea	351	`_fwrite_nolock`	crt.md
006844c1	10	`_fwrite`'s `__finally`	crt.md
006844cb	518	`_fread_nolock_s`	crt.md
00684778	10	`_fread_s`'s `__finally`	crt.md
0068479d	408	`_ftell_nolock`	crt.md
00684999	10	`_ftell`'s `__finally`	crt.md
00684aa5	10	`_fseek`'s `__finally`	crt.md
00684bf4	33	a `scanf`-family entry	crt.md
00684c94	325	`fprintf`	crt.md
00684dd9	10	`FUN_00684c94`'s `__finally`	crt.md
0068548f	324	`_vfprintf_helper`	crt.md
006855d3	10	`FUN_0068548f`'s `__finally`	crt.md
00685637	28	`vfprintf`	crt.md
006856e9	700	`_localtime64_s`	crt.md
00685ee3	10	`__wfsopen`'s `__finally`	crt.md
00686a49	24	`` `eh vector constructor iterator' ``'s `__finally`	crt.md
00686b1c	24	`` `eh vector destructor iterator' ``'s `__finally`	crt.md
00687454	13	`srand`	crt.md
0068799e	27	`_unwind_handler`	crt.md
006879dd	157	`sqrt`'s x87 body	crt.md
00687ac0	79	crt_log	crt.md
00687b18	184	`log`'s x87 body	crt.md
00687c10	84	crt_pow	crt.md
00687c6d	453	`pow`'s x87 body	crt.md
00687e32	40	`pow`'s integer test	crt.md
00687ea0	79	crt_log10	crt.md
00687ef8	184	`log10`'s x87 body	crt.md
00688271	380		crt.md
006883f0	8	`FUN_00688271`'s `__finally`	crt.md
00688494	19	`printf`'s `__finally` (Ghidra: `FID_conflict:_wprintf`)	crt.md
00688536	22	`_get_printf_count_output`	crt.md
00688590	79	crt_sin	crt.md
006885df	9	`sin`'s x87 entry from the SSE2 body	crt.md
006885e8	145	`sin`'s x87 body	crt.md
006886c0	79	crt_cos	crt.md
0068870f	9	`cos`'s x87 entry from the SSE2 body	crt.md
00688718	145		crt.md
006888ef	17	`flsall`'s inner `__finally`	crt.md
0068891e	9	`flsall`'s `__finally`	crt.md
00688970	10	`_fflush`'s `__finally`	crt.md
00688c49	6	the TLS index	crt.md
00688c81	25	the FLS setter call	crt.md
00688cd7	182		crt.md
00688d8d	9	`FUN_00688cd7`'s `__finally`	crt.md
00688d96	119	`_getptd_noexit`	crt.md
00688f31	9	`__freefls@4`'s first `__finally`	crt.md
00688f3d	9	`__freefls@4`'s second `__finally`	crt.md
006893d6	21	`_unlock`	crt.md
006894bd	9	`__mtinitlocknum`'s `__finally`	crt.md
006894f7	10	`__initp_misc_invarg`	crt.md
0068962c	9	a forwarder	crt.md
00689635	36	`_invalid_parameter`	crt.md
00689669	9	a forwarder	crt.md
00689672	59	`_get_errno_from_oserr`	crt.md
006896ad	19	`_errno`	crt.md
006896c0	19	`__doserrno`	crt.md
006896d3	30	`_dosmaperr`	crt.md
006899bf	1	an empty start-up hook	crt.md
006899f2	350	`_XcptFilter`	crt.md
0068a023	15	`raise`'s `__finally`	crt.md
0068a05f	10	a start-up pointer setter	crt.md
0068a2c7	10	the same	crt.md
0068a2d1	10	the same	crt.md
0068a3b0	10	the same	crt.md
0068a84e	151	`_close_nolock`	crt.md
0068a8e5	195	`_close`	crt.md
0068a9a8	10	`FUN_0068a8e5`'s `__finally`	crt.md
0068aa0b	6	`__iob_func`	crt.md
0068aae2	60	`_lock_file`	crt.md
0068ab1e	46	`_lock_file2`	crt.md
0068ab4c	54	`_unlock_file`	crt.md
0068ab82	42	`_unlock_file2`	crt.md
0068abac	352	crt_fputc	crt.md
0068afac	672	`_openfile`	crt.md
0068b24c	298	`_getstream`	crt.md
0068b379	9	`FUN_0068b24c`'s `__finally`	crt.md
0068b45a	28	`_unwind_handler4`	crt.md
0068b5a3	2420	crt_output	crt.md
0068c263	61	the C++ unhandled-exception filter	crt.md
0068c939	129	`__VEC_memcpy`'s loop	crt.md
0068eb66	34	`bad_exception`'s deleting destructor	crt.md
0068ecee	27	`___FrameUnwindToState`'s `__finally`	crt.md
0068f382	118	`CallCatchBlock`'s `__finally`	crt.md
0068fd4c	33	the allocators' retry wait	crt.md
0068ff56	9	`__msize`'s `__finally`	crt.md
0069004a	18	`__sbh_find_block`	crt.md
0069006e	25	`__sbh_find_block`'s loop tail	crt.md
00690f58	47	`CPtoLCID`	crt.md
00691201	9	`___updatetmbcinfo`'s `__finally`	crt.md
00691284	473	`_setmbcp_nolock`	crt.md
006915fa	9	`__setmbcp`'s `__finally`	crt.md
0069197b	12	`___updatetlocinfo`'s `__finally`	crt.md
006927ae	1570	`_write_nolock`	crt.md
00692dd0	210	`_write`	crt.md
00692ea2	10	`FUN_00692dd0`'s `__finally`	crt.md
00692eac	288	`_filbuf`	crt.md
00692fcc	1473	`_read_nolock`	crt.md
0069358d	243	`_read`	crt.md
00693680	10	`FUN_0069358d`'s `__finally`	crt.md
00693705	114	`_lseek_nolock`	crt.md
00693777	210	`_lseek`	crt.md
00693849	10	`FUN_00693777`'s `__finally`	crt.md
00695504	9	`_Type_info_dtor`'s `__finally`	crt.md
00696a38	802	`_tzset_nolock`	crt.md
00696ce7	9	`FUN_00696a38`'s `__finally`	crt.md
00696f76	467	`_isindst_nolock`	crt.md
00697192	9	`___tzset`'s `__finally`	crt.md
0069720b	9	`__isindst`'s `__finally`	crt.md
00697474	52	`_get_daylight`	crt.md
006974dc	52	`_get_timezone`	crt.md
006975b2	6	`__daylight`	crt.md
006975b8	6	`__dstbias`	crt.md
006975be	6	`__timezone`	crt.md
006975c4	6	`__tzname`	crt.md
00697c7c	9	`__getcwd`'s `__finally`	crt.md
00697dcb	9	`__calloc_impl`'s `__finally`	crt.md
006980a8	3	`_NLG_Call`	crt.md
006986f0	23	the two-argument error start	crt.md
00698750	21	2^x	crt.md
00698765	23	the control-word load	crt.md
0069877c	25	the NaN case	crt.md
006987d8	22	the exponent test	crt.md
006987ee	13	the x87 exit	crt.md
00698839	163	`pow`'s range check	crt.md
006988e0	24	`log`'s SSE2 bridge	crt.md
006988fe	590	`log`'s SSE2 body	crt.md
00698d60	25	`pow`'s SSE2 bridge	crt.md
00698d79	2872	`pow`'s SSE2 body	crt.md
00699924	318	`pow`'s infinite cases	crt.md
00699a70	24	`log10`'s SSE2 bridge	crt.md
00699a8e	614	`log10`'s SSE2 body	crt.md
00699e30	24	`sin`'s SSE2 bridge	crt.md
00699e4e	425	`sin`'s SSE2 body	crt.md
0069a000	24	`cos`'s SSE2 bridge	crt.md
0069a01e	395	`cos`'s SSE2 body	crt.md
0069a1ac	215	`_commit`	crt.md
0069a283	10	`FUN_0069a1ac`'s `__finally`	crt.md
0069a28d	8	`_crt_debugger_hook`	crt.md
0069a810	45	the SSE2 probe	crt.md
0069a8cd	125	`_set_osfhnd`	crt.md
0069a94a	129	`_free_osfhnd`	crt.md
0069a9cb	113	`_get_osfhandle`	crt.md
0069aad3	9	`___lock_fhandle`'s `__finally`	crt.md
0069aadc	34	`_unlock_fhandle`	crt.md
0069abd1	9	`__alloc_osfhnd`'s first `__finally`	crt.md
0069ac8f	9	`__alloc_osfhnd`'s second `__finally`	crt.md
0069ae4c	131	`_lseeki64_nolock`	crt.md
0069aecf	271	`_lseeki64`	crt.md
0069afde	10	`FUN_0069aecf`'s `__finally`	crt.md
0069b02c	94	`_isatty`	crt.md
0069b08a	1875	`_sopen_nolock`	crt.md
0069b937	46	the open helper's `__finally`	crt.md
0069c68c	3	the default `_matherr`	crt.md
0069cfd1	175	`_decomp`	crt.md
0069d0be	86	the exception raiser	crt.md
0069d36a	13	`exception::what`	crt.md
0069d42a	28	`exception`'s deleting destructor	crt.md
0069d446	34	`bad_cast`'s deleting destructor	crt.md
0069d468	34	`bad_typeid`'s deleting destructor	crt.md
0069d48a	34	`__non_rtti_object`'s deleting destructor	crt.md
0069edda	32	`_store_str`	crt.md
0069eea9	998	`_expandtime`	crt.md
0069f28f	1117	`_store_winword`	crt.md
006a2f76	286	`_ungetc_nolock`	crt.md
006a39c3	4	`charNode::length`	crt.md
006a39c7	4	`charNode::getLastChar`	crt.md
006a39cb	27	`charNode::getString`	crt.md
006a39e6	4	`pcharNode::length`	crt.md
006a3a3e	4	`DNameStatusNode::length`	crt.md
006a3a42	13	`DNameStatusNode::getLastChar`	crt.md
006a3eea	18	`pcharNode::getLastChar`	crt.md
006a4363	150	`DName::DName(__int64)`	crt.md
006a4489	139	`DName::operator+=(DName *)`	crt.md
006a4688	46	`DName::operator+(DName *) const`	crt.md
006a7e26	9	`___unDName`'s `__finally`	crt.md
006a7ed2	866	an `UnDecorator` type step	crt.md
006a8b91	1876	`_wsopen_nolock`	crt.md
006a943f	46	the wide open helper's `__finally`	crt.md
006aa6f2	227	`_logb`	crt.md
006aa7d5	661	`_nextafter`	crt.md
006aadfa	188	`_setmode_nolock`	crt.md
006aaefc	52	`_get_fmode`	crt.md
006ac5fb	777	`__multtenpow12`	crt.md
006ac904	1680	`__strgtold12_l`	crt.md
006acfc4	89	a text-to-long-double entry	crt.md
006ad08a	2240	`$I10_OUTPUT`	crt.md
006afa8d	585	`__crtsetenv`	crt.md
```

## 4. Held back, and the risk of wrongly ignoring game logic

Held back (in the CRT span, not in `crt.md`, so no doc ties them to a CRT routine). Each stays counted until the maintainer's reading says otherwise:

| Address | Size | Why held | Tag |
|---|---|---|---|
| `FUN_00682fd0` | 28 | `_ftol` (CVTTSD2SI truncate); status verified, and d2d code cites it (`components/rules/world/click_spot.cpp`, `components/rules/ui/hud_glide.cpp`): the truncation is a rule d2d reproduces | S |
| `FUN_00683006` | 117 | `crt_ftol` in names.tsv, status oracle (a differential runs it) | S |
| `FUN_00681e09` | 17 | fatal exit `exit(-1)` of the game's error paths, 1,952 callers, status oracle | S |
| `FUN_00684782` | 27 | `crt_fread` per names.tsv, not in `crt.md` | I |
| `FUN_00684af3` | 31 | one caller (`FUN_0040d5b0`), no reading | U |
| `FUN_00686900` | 139 | reached through the SEVT trampolines (`tools/emu/sevt_trampolines.py`), six callers in Storm and tables code | U |
| `FUN_00687740` | 190 | the "character search" of `stubs.md`; eight callers including game code `0x654410`, `0x657010` | U |

Entries in the draft that sit nearest game code or are used by it (all kept in the list, each flagged):

| Entry | Why it is near game code | Risk |
|---|---|---|
| `FUN_00687c10` crt_pow, `FUN_00687ac0` crt_log, `FUN_00687ea0` crt_log10, `FUN_00688590` crt_sin, `FUN_006886c0` crt_cos | called from ported d2d code (2, 1, 1, 1, 1 ported callers, D from `functions.tsv`). Ignoring them says "the CRT math is not ours to port"; d2d uses the host libm. If a last-bit difference of an x87 `pow` or `log` ever mattered to a game rule, these would be where it shows | medium for a fidelity claim, none for the gap map; keep, but a reviewer may prefer to leave these five counted |
| `FUN_00682058` fputc | one game-side caller (not read) | low |
| `FUN_00681ab6`, `FUN_00681abf`, `FUN_00681ac8`, `FUN_00681d27` and the other first rows from `0x681ab6` | lowest addresses; the last DRLG function `FUN_006817d0` ends at `0x681a41`, seven bytes before `__security_check_cookie`; the border is `__security_check_cookie` (`0x681a48`, V read) | low: the neighbours up to `0x681a7b` are library-named or in `win32.tsv` |
| `FUN_0068eb66`, `FUN_0069d42a`, `FUN_0069d446`, `FUN_0069d468`, `FUN_0069d48a` | exception deleting destructors; each calls `FUN_004053f0`, the game's `operator delete` (`if (p) SMemFree(p, "delete", -1, 0)`, S: `chat-ignorelist.md` line 241), which is game-side and not in the draft | low; `FUN_004053f0` (27 bytes, 22 callers) is a candidate for the same list, not included (S for its body, U for whether the maintainer wants a wrapper listed) |
| `FUN_006987ee` | the only `untouched` entry | none |

Not one entry of the draft has a `game-srcfiles.tsv` assert, a `names.tsv` game name or a status above cited (D, checked by the run in section 3: oracle, ported and verified counts did not move). The residual risk is that a `crt.md` name is a reading (I) and one function is game code that merely sits among the CRT: the link order makes that unlikely (the linker keeps the CRT contiguous, as the gap map already assumes in `inferred`), but it is not proven for each row. Low.

Thin wrappers of the CRT elsewhere (not in the draft; I): `FUN_0041c0d0` storm_strpbrk, `FUN_0041d2a0` storm_mem_copy, `FUN_0041d2e0` storm_mem_move, `FUN_0042e5b0` sevt_jmp_686900, `FUN_006c9a38` str_len, `FUN_004141e0` str_upper and `FUN_004e4130` sqrt_float. Each only forwards to a CRT routine, but they sit in Storm, Fog or game code; leaving them counted costs nothing.

## 5. Not proposed, and an over-exclusion in the existing rule

- Blizzard middleware that d2d replaces with StormLib, SDL3 or Sentry: Fog (`0x408000` to `0x40ef00`, 129 functions, 26,853 bytes), Storm (`0x415240` to `0x426500`, 461 functions, 60,798 bytes; `0x6b01b0` to `0x6b1a10`, 31 functions, 4,487 bytes; SCMD and SBMP `0x6c3da0` to `0x6c7000`, 57 functions, 11,835 bytes). Ranges are address spans (D), they include a few game functions between Storm files, and the maintainer asked for std library, Windows and MSVC, not Blizzard code. Say so to him as a possible second list, do not fold it in.
- Over-exclusion in the present library rule (V run: the 748 includes them): 12 `caseD_*` switch-case labels at `0x4bd730` to `0x4bde40` (1,479 bytes, between `UNIT/Object.cpp` and `UI/UseItem.cpp` in `game-srcfiles.tsv`) and 20 Battle.net gateway reader functions named by their own symbols at `0x517e40` to `0x518850` (3,105 bytes: `Load`, `Name`, `FindSection`, `UpdateGatewaysFromIni`, ...) are treated as library only because their names do not start with `FUN_`. They are game code. A fix is to keep the name test but exclude these two ranges; U whether the maintainer wants that, and it would move them from "not counted" into the counted totals.

## 6. What sending this upstream takes (the user decides)

1. The user's go. Nothing here is public.
2. A branch on a current upstream main with: `docs/research/re/library.tsv` (the 206 rows), the three-line `tools/gaps.py` change, a line for `tools/ghidra/README.md` (next to the `win32.tsv` line), and a gap-map regeneration so the badge and `gaps.md` show the new totals. Run `tools/gaps.py` and the repo's `tools/test_*.py` there; the numbers above are from a scratch copy, not the PR branch.
3. Community-contributor rules (AGENTS.md): commits under the user's own identity, trailer `Agent: Claude Code`, an `Author: <handle>` line in the header of any research doc; no Claude identity in upstream-bound text. This internal page keeps the normal trailer and must not be copied upstream as is.
4. Offer the maintainer the choice (his repo, his rule): the 7 held-back functions, the five math entries, the Storm/Fog list, and whether `caseD_*` and the gateway functions should leave the "library" count.
5. The PR touches `tools/gaps.py`, so the maintainer's gap-map CI and the Pages build see it; one topic per PR.

## 7. Dead ends and unverified

- No game.exe or Ghidra project was opened: nothing here is V read of the disassembly. Opening the 7 held-back functions and the five math functions in Ghidra settles the two open questions; recipe: `tools/ghidra/fn.py <addr>` after `tools/ghidra/decompile.sh` (U).
- The tier of thin wrappers (section 4) was found with a call-graph filter (size up to 48 bytes, every callee in the CRT) that returned 35 hits; most were game helpers (`missile_class_name`, `split_number`, `gfxhash_clear`) that merely call a CRT routine, so the filter was dropped as a list source.
- `tools/emu/ign_build.py` regenerates the list from the TSVs: `python3 tools/emu/ign_build.py <upstream docs/research/re> --emit-tsv OUT`.

## Glossary term missing (for the report)

"ignored" / "Not counted" (library, dead, platform) is not in GLOSSARY.md; proposed one line: "Not counted: a game.exe function `tools/gaps.py` leaves out of the gap totals because it is library code, a stub or orphan, or a Win32 wrapper."
