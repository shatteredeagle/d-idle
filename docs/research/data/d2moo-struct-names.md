# D2MOO struct names and offsets: MonStats, Skills, Missiles, DifficultyLevels

> status: card structnames (TASK-2088), docs only. Field names are D2MOO's; offsets are for the 1.10f-era record layout and are **UNVERIFIED for 1.14d** except where a row says otherwise.

Tags: **V** read in the local clone (file:line given), **S** shown by a second source I read, **UNVERIFIED** no check against game.exe 1.14d, **J** judgement.

## Method and files read

- D2MOO clone (read-only, MIT): `source/D2Common/include/DataTbls/MonsterTbls.h`, `.../SkillsTbls.h`, `.../MissilesTbls.h`, `source/D2Common/include/D2DataTbls.h`. Offsets are the `//0x..` comments in each struct; line numbers below are those of the field.
- Redivivus clone (1.14d byte matching rebuild, MIT): `Source/D2Common/D2MonStatsTxt.h`, `D2SkillsTxt.h`, `D2MissilesTxt.h` and `DataTbls/DataTbls.h` (difficulty). Used only for the cross-check column.
- `docs/d2-1.14d-memory.md`: holds no offset for any of these four records (it covers unit structs and the game's data pointers, not txt record layouts). So nothing there confirms or contradicts the table (V, grep for the four names).
- `docs/research/priorart/engine-knowledge-2026-12-05.md`: source of the two reference rows used in the check.
- No game.exe bytes were read. D2MOO bodies come from 1.10f (engine-knowledge section 1), so every offset is **UNVERIFIED** against 1.14d as a D2MOO claim; Redivivus agreement raises it (see check).

## Check against reference rows

The task asked for two d2-recon rows. There is no d2-recon clone on this box, so I checked the two rows that engine-knowledge quotes from d2-recon text (S, second hand) and then the whole tables against Redivivus (V, my own comparison script, offsets compared per struct):

1. DifficultyLevels HireableBossDmgPercent at 0x38: D2MOO `D2DataTbls.h:93` (this table), Redivivus `DataTbls.h:50`, d2-recon `combat/reductions.md:111-149` as cited in engine-knowledge line 121 (the logged 50, 35, 25 percent values for the merc against Andariel use it). Agree (S for d2-recon).
2. MonStats DamageRegen at 0x1A0: D2MOO `MonsterTbls.h:430` (here), Redivivus `D2MonStatsTxt.h:165`, d2-recon `monsters/stats.md:245` as cited in engine-knowledge line 129. Agree (S for d2-recon).
3. Whole-table agreement with Redivivus by offset: MonStats 83 of 84 named D2MOO offsets are present in Redivivus (the missing one is 0xC, which Redivivus splits into bitfields); Skills 117 of 124 (the misses are the flags word 0x4, and the srvmissile and cltmissile letter fields that Redivivus declares as arrays, 0x48-0x4C and 0xEA-0xEE); Missiles 87 of 88 (flags word 0x4, a bitfield union in Redivivus); DifficultyLevels all 22. Names differ in style only. No offset disagrees (V, script run in this session; the script is not kept in the repo).
4. Dead end: I could not read the d2-recon pages themselves, so the two rows above rest on the engine-knowledge quotation. Reading `re/symbols.csv` style pages needs the clone first (J, next step if wanted).

## Record sizes (J)

Derived from the last field of each table: MonStats 0x1A8, Skills 0x23C, Missiles 0x1A4, DifficultyLevels 0x58. UNVERIFIED for 1.14d; a record stride check needs the loaded table pointer and count in game.exe (open question for the lab lane: read two consecutive rows and compare the stride).

## Notes that matter for consumers

- Per-difficulty arrays are `[3]` (Normal, Nightmare, Hell), values 16 bit (`nMinHP[3]`, `nLevel[3]`, ...): index by difficulty (V, source lines in the tables).
- `nResistances[6][3]` is six resist kinds by three difficulties (V line 422; the resist order is not given by the struct, J).
- `wMonStatsEx` (0x18) links to monstats2, not a field of this record.
- Skills damage columns are calc expressions stored as offsets (`dwCalc`, `dwPrgCalc`, `dwCltCalc`), not numbers: they index the skills calc buffer (J, not read here).
- D2MOO field names carry type prefixes (`w` word, `dw` dword, `n` number); Redivivus names follow the txt column headers.
- Unknown and pad rows are listed so offsets can be seen; D2MOO names them `unk0x..` and `pad0x..`.

## D2MonStatsTxt (MonStats)

Source: `source/D2Common/include/DataTbls/MonsterTbls.h` from line 339. "RV" is the same offset present in the Redivivus header `Source/D2Common/D2MonStatsTxt.h` (1.14d matching rebuild).

| field | offset | type | source line | RV |
|---|---|---|---|---|
| `nId` | 0x0 | `int16_t` | 341 | `Id` |
| `nBaseId` | 0x2 | `int16_t` | 342 | `BaseId` |
| `nNextInClass` | 0x4 | `int16_t` | 343 | `NextInClass` |
| `wNameStr` | 0x6 | `uint16_t` | 344 | `NameStr` |
| `wDescStr` | 0x8 | `uint16_t` | 345 | `DescStr` |
| `unk0x0A` | 0xA | `uint16_t` | 346 | `field_0xa` |
| `dwMonStatsFlags` | 0xC | `uint32_t` | 349 | - |
| `nMonStatsFlags[4]` | 0xC | `uint8_t` | 350 | - |
| `dwCode` | 0x10 | `uint32_t` | 352 | `Code` |
| `wMonSound` | 0x14 | `uint16_t` | 353 | `MonSound` |
| `wUMonSound` | 0x16 | `uint16_t` | 354 | `UMonSound` |
| `wMonStatsEx` | 0x18 | `uint16_t` | 355 | `MonStatsEx` |
| `wMonProp` | 0x1A | `uint16_t` | 356 | `MonProp` |
| `wMonType` | 0x1C | `int16_t` | 357 | `MonType` |
| `wAI` | 0x1E | `uint16_t` | 358 | `AI` |
| `wSpawn` | 0x20 | `int16_t` | 359 | `spawn` |
| `nSpawnX` | 0x22 | `int8_t` | 360 | `spawnx` |
| `nSpawnY` | 0x23 | `int8_t` | 361 | `spawny` |
| `nSpawnMode` | 0x24 | `uint8_t` | 362 | `spawnmode` |
| `unk0x25` | 0x25 | `uint8_t` | 363 | `field_0x25` |
| `wMinion[2]` | 0x26 | `int16_t` | 364 | `minion1` |
| `nMonEquipTxtRecordId` | 0x2A | `int16_t` | 365 | `nMonEquipId` |
| `nPartyMin` | 0x2C | `uint8_t` | 366 | `PartyMin` |
| `nPartyMax` | 0x2D | `uint8_t` | 367 | `PartyMax` |
| `nRarity` | 0x2E | `uint8_t` | 368 | `Rarity` |
| `nMinGrp` | 0x2F | `uint8_t` | 369 | `MinGrp` |
| `nMaxGrp` | 0x30 | `uint8_t` | 370 | `MaxGrp` |
| `nSparsePopulate` | 0x31 | `uint8_t` | 371 | `sparsePopulate` |
| `nVelocity` | 0x32 | `int16_t` | 372 | `Velocity` |
| `nRun` | 0x34 | `int16_t` | 373 | `Run` |
| `nWalkAnimSpeed` | 0x36 | `int16_t` | 374 | `wWalkAnimSpeed` |
| `nRunAnimSpeed` | 0x38 | `int16_t` | 375 | `wRunAnimSpeed` |
| `wMissA1` | 0x3A | `int16_t` | 376 | `MissA1` |
| `wMissA2` | 0x3C | `int16_t` | 377 | `MissA2` |
| `wMissS1` | 0x3E | `int16_t` | 378 | `MissS1` |
| `wMissS2` | 0x40 | `int16_t` | 379 | `MissS2` |
| `wMissS3` | 0x42 | `int16_t` | 380 | `MissS3` |
| `wMissS4` | 0x44 | `int16_t` | 381 | `MissS4` |
| `wMissC` | 0x46 | `int16_t` | 382 | `MissC` |
| `wMissSQ` | 0x48 | `int16_t` | 383 | `MissSQ` |
| `nMaxChainId` | 0x4A | `uint8_t` | 384 | `nMaxChainId` |
| `nChainId` | 0x4B | `uint8_t` | 385 | `nChainId` |
| `nAlign` | 0x4C | `uint8_t` | 386 | `Align` |
| `nTransLvl` | 0x4D | `uint8_t` | 387 | `TransLvl` |
| `nThreat` | 0x4E | `uint8_t` | 388 | `threat` |
| `nAIdel[3]` | 0x4F | `uint8_t` | 389 | `aidel` |
| `nAiDist[3]` | 0x52 | `uint8_t` | 390 | `aidist` |
| `unk0x55` | 0x55 | `uint8_t` | 391 | `field_0x55` |
| `wAiParam[8][3]` | 0x56 | `int16_t` | 392 | `aip` |
| `wTreasureClass[3][4]` | 0x86 | `uint16_t` | 393 | `TreasureClass` |
| `nTCQuestId` | 0x9E | `uint8_t` | 394 | `TCQuestId` |
| `nTCQuestCP` | 0x9F | `uint8_t` | 395 | `TCQuestCP` |
| `nDrain[3]` | 0xA0 | `uint8_t` | 396 | `aDrain` |
| `nToBlock[3]` | 0xA3 | `uint8_t` | 397 | `aToBlock` |
| `nCrit` | 0xA6 | `uint8_t` | 398 | `Crit` |
| `unk0xA7` | 0xA7 | `uint8_t` | 399 | `field_0xa7` |
| `wSkillDamage` | 0xA8 | `int16_t` | 400 | `SkillDamage` |
| `nLevel[3]` | 0xAA | `uint16_t` | 401 | `aLevel` |
| `nMinHP[3]` | 0xB0 | `uint16_t` | 402 | `aMinHP` |
| `nMaxHP[3]` | 0xB6 | `uint16_t` | 403 | `aMaxHP` |
| `nAC[3]` | 0xBC | `uint16_t` | 404 | `aAC` |
| `nA1TH[3]` | 0xC2 | `uint16_t` | 405 | `aA1TH` |
| `nA2TH[3]` | 0xC8 | `uint16_t` | 406 | `aA2TH` |
| `nS1TH[3]` | 0xCE | `uint16_t` | 407 | `aS1TH` |
| `nExp[3]` | 0xD4 | `uint16_t` | 408 | `aExp` |
| `nA1MinD[3]` | 0xDA | `uint16_t` | 409 | `aA1MinD` |
| `nA1MaxD[3]` | 0xE0 | `uint16_t` | 410 | `aA1MaxD` |
| `nA2MinD[3]` | 0xE6 | `uint16_t` | 411 | `aA2MinD` |
| `nA2MaxD[3]` | 0xEC | `uint16_t` | 412 | `aA2MaxD` |
| `nS1MinD[3]` | 0xF2 | `uint16_t` | 413 | `aS1MinD` |
| `nS1MaxD[3]` | 0xF8 | `uint16_t` | 414 | `aS1MaxD` |
| `nElMode[3]` | 0xFE | `uint8_t` | 415 | `aElMode` |
| `nElType[3]` | 0x101 | `uint8_t` | 416 | `aElType` |
| `nElPct[3][3]` | 0x104 | `uint8_t` | 417 | `aElPct` |
| `unk0x10D` | 0x10D | `uint8_t` | 418 | `field_0x10d` |
| `nElMinD[3][3]` | 0x10E | `uint16_t` | 419 | `aEl1MinD` |
| `nElMaxD[3][3]` | 0x120 | `uint16_t` | 420 | `aEl1MaxD` |
| `nElDur[3][3]` | 0x132 | `uint16_t` | 421 | `aEl1Dur` |
| `nResistances[6][3]` | 0x144 | `int16_t` | 422 | `aResDm` |
| `nColdEffect[3]` | 0x168 | `int8_t` | 423 | `aColdEffect` |
| `unk0x16B` | 0x16B | `uint8_t` | 424 | `field_0x16b` |
| `nSendSkills[4]` | 0x16C | `uint8_t` | 425 | `SendSkills` |
| `nSkill[8]` | 0x170 | `int16_t` | 426 | `aSkill` |
| `nSkillMode[8]` | 0x180 | `uint8_t` | 427 | `aSkMode` |
| `nSequence[8]` | 0x188 | `int16_t` | 428 | `aSkSeq` |
| `nSkLvl[8]` | 0x198 | `uint8_t` | 429 | `aSkLvl` |
| `dwDamageRegen` | 0x1A0 | `uint32_t` | 430 | `DamageRegen` |
| `nSplEndDeath` | 0x1A4 | `uint8_t` | 431 | `SplEndDeath` |
| `nSplGetModeChart` | 0x1A5 | `uint8_t` | 432 | `SplGetModeChart` |
| `nSplEndGeneric` | 0x1A6 | `uint8_t` | 433 | `SplEndGeneric` |
| `nSplClientEnd` | 0x1A7 | `uint8_t` | 434 | `SplClientEnd` |

## D2SkillsTxt (Skills)

Source: `source/D2Common/include/DataTbls/SkillsTbls.h` from line 152. "RV" is the same offset present in the Redivivus header `Source/D2Common/D2SkillsTxt.h` (1.14d matching rebuild).

| field | offset | type | source line | RV |
|---|---|---|---|---|
| `nSkillId` | 0x0 | `int16_t` | 154 | `skill` |
| `unk0x02` | 0x2 | `uint16_t` | 155 | `field_0x2` |
| `dwFlags[2]` | 0x4 | `uint32_t` | 156 | - |
| `nCharClass` | 0xC | `int8_t` | 157 | `charclass` |
| `unk0x0D[3]` | 0xD | `uint8_t` | 158 | `field_0xd` |
| `nAnim` | 0x10 | `int8_t` | 159 | `anim` |
| `nMonAnim` | 0x11 | `int8_t` | 160 | `monanim` |
| `nSeqTrans` | 0x12 | `uint8_t` | 161 | `seqtrans` |
| `nSeqNum` | 0x13 | `uint8_t` | 162 | `seqnum` |
| `nRange` | 0x14 | `int8_t` | 163 | `range` |
| `nSelectProc` | 0x15 | `uint8_t` | 164 | `SelectProc` |
| `nSeqInput` | 0x16 | `uint8_t` | 165 | `seqinput` |
| `pad0x17` | 0x17 | `uint8_t` | 166 | `field_0x17` |
| `nITypeA[3]` | 0x18 | `int16_t` | 167 | `itypea1` |
| `nITypeB[3]` | 0x1E | `int16_t` | 168 | `itypeb1` |
| `nETypeA[2]` | 0x24 | `int16_t` | 169 | `etypea1` |
| `nETypeB[2]` | 0x28 | `int16_t` | 170 | `etypeb1` |
| `wSrvStartFunc` | 0x2C | `int16_t` | 171 | `srvstfunc` |
| `wSrvDoFunc` | 0x2E | `uint16_t` | 172 | `srvdofunc` |
| `wSrvPrgFunc[3]` | 0x30 | `uint16_t` | 173 | `srvprgfunc` |
| `pad0x36` | 0x36 | `uint16_t` | 174 | `field_0x36` |
| `dwPrgCalc[3]` | 0x38 | `uint32_t` | 175 | `prgcalc` |
| `nPrgDamage` | 0x44 | `uint8_t` | 176 | `prgdam` |
| `pad0x45` | 0x45 | `uint8_t` | 177 | `field_0x45` |
| `wSrvMissile` | 0x46 | `int16_t` | 178 | `srvmissile` |
| `wSrvMissileA` | 0x48 | `int16_t` | 179 | - |
| `wSrvMissileB` | 0x4A | `int16_t` | 180 | - |
| `wSrvMissileC` | 0x4C | `int16_t` | 181 | - |
| `wSrvOverlay` | 0x4E | `int16_t` | 182 | `srvoverlay` |
| `dwAuraFilter` | 0x50 | `uint32_t` | 183 | `aurafilter` |
| `wAuraStat[6]` | 0x54 | `int16_t` | 184 | `aurastat` |
| `dwAuraLenCalc` | 0x60 | `uint32_t` | 185 | `auralencalc` |
| `dwAuraRangeCalc` | 0x64 | `uint32_t` | 186 | `aurarangecalc` |
| `dwAuraStatCalc[6]` | 0x68 | `int32_t` | 187 | `aurastatcalc` |
| `nAuraState` | 0x80 | `int16_t` | 188 | `aurastate` |
| `wAuraTargetState` | 0x82 | `int16_t` | 189 | `auratargetstate` |
| `wAuraEvent[3]` | 0x84 | `int16_t` | 190 | `auraevent` |
| `wAuraEventFunc[3]` | 0x8A | `int16_t` | 191 | `auraeventfunc` |
| `wAuraTgtEvent` | 0x90 | `uint16_t` | 192 | `auratgtevent` |
| `wAuraTgtEventFunc` | 0x92 | `uint16_t` | 193 | `auratgteventfunc` |
| `nPassiveState` | 0x94 | `int16_t` | 194 | `passivestate` |
| `nPassiveIType` | 0x96 | `int16_t` | 195 | `passiveitype` |
| `nPassiveStat[5]` | 0x98 | `int16_t` | 196 | `passivestat` |
| `pad0xA2` | 0xA2 | `uint16_t` | 197 | `field_0xa2` |
| `dwPassiveCalc[5]` | 0xA4 | `uint32_t` | 198 | `passivecalc` |
| `wPassiveEvent` | 0xB8 | `uint16_t` | 199 | `passiveevent` |
| `wPassiveEventFunc` | 0xBA | `uint16_t` | 200 | `passiveeventfunc` |
| `wSummon` | 0xBC | `int16_t` | 201 | `summon` |
| `nPetType` | 0xBE | `int8_t` | 202 | `pettype` |
| `nSumMode` | 0xBF | `int8_t` | 203 | `summode` |
| `dwPetMax` | 0xC0 | `uint32_t` | 204 | `petmax` |
| `wSumSkill[5]` | 0xC4 | `uint16_t` | 205 | `sumskill` |
| `pad0xCE` | 0xCE | `uint16_t` | 206 | `field_0xce` |
| `dwSumSkCalc[5]` | 0xD0 | `uint32_t` | 207 | `sumskcalc` |
| `wSumUMod` | 0xE4 | `int16_t` | 208 | `sumumod` |
| `wSumOverlay` | 0xE6 | `int16_t` | 209 | `sumoverlay` |
| `wCltMissile` | 0xE8 | `uint16_t` | 210 | `cltmissile` |
| `wCltMissileA` | 0xEA | `uint16_t` | 211 | - |
| `wCltMissileB` | 0xEC | `uint16_t` | 212 | - |
| `wCltMissileC` | 0xEE | `uint16_t` | 213 | - |
| `wCltMissileD` | 0xF0 | `uint16_t` | 214 | `cltmissiled` |
| `wCltStFunc` | 0xF2 | `uint16_t` | 215 | `cltstfunc` |
| `wCltDoFunc` | 0xF4 | `uint16_t` | 216 | `cltdofunc` |
| `wCltPrgFunc[3]` | 0xF6 | `uint16_t` | 217 | `cltprgfunc` |
| `wStSound` | 0xFC | `uint16_t` | 218 | `stsound` |
| `nStSoundClass` | 0xFE | `uint16_t` | 219 | `stsoundclass` |
| `wDoSound` | 0x100 | `uint16_t` | 220 | `dosound` |
| `wDoSoundA` | 0x102 | `uint16_t` | 221 | `dosounda` |
| `wDoSoundB` | 0x104 | `uint16_t` | 222 | `dosoundb` |
| `wCastOverlay` | 0x106 | `uint16_t` | 223 | `castoverlay` |
| `wTgtOverlay` | 0x108 | `uint16_t` | 224 | `tgtoverlay` |
| `wTgtSound` | 0x10A | `uint16_t` | 225 | `tgtsound` |
| `wPrgOverlay` | 0x10C | `uint16_t` | 226 | `prgoverlay` |
| `wPrgSound` | 0x10E | `uint16_t` | 227 | `prgsound` |
| `wCltOverlayA` | 0x110 | `uint16_t` | 228 | `cltoverlaya` |
| `wCltOverlayB` | 0x112 | `uint16_t` | 229 | `cltoverlayb` |
| `dwCltCalc[3]` | 0x114 | `int32_t` | 230 | `cltcalc` |
| `nItemTarget` | 0x120 | `uint8_t` | 231 | `ItemTarget` |
| `pad0x121` | 0x121 | `uint8_t` | 232 | `field_0x121` |
| `wItemCastSound` | 0x122 | `uint16_t` | 233 | `ItemCastSound` |
| `wItemCastOverlay` | 0x124 | `uint16_t` | 234 | `ItemCastOverlay` |
| `pad0x126` | 0x126 | `uint16_t` | 235 | `field_0x126` |
| `dwPerDelay` | 0x128 | `uint32_t` | 236 | `perdelay` |
| `wMaxLvl` | 0x12C | `int16_t` | 237 | `maxlvl` |
| `wResultFlags` | 0x12E | `uint16_t` | 238 | `ResultFlags` |
| `dwHitFlags` | 0x130 | `uint32_t` | 239 | `HitFlags` |
| `dwHitClass` | 0x134 | `uint32_t` | 240 | `HitClass` |
| `dwCalc[4]` | 0x138 | `uint32_t` | 241 | `calc` |
| `dwParam[8]` | 0x148 | `int32_t` | 242 | `Param` |
| `nWeapSel` | 0x168 | `uint8_t` | 243 | `weapsel` |
| `pad0x169` | 0x169 | `uint8_t` | 244 | `field_0x169` |
| `wItemEffect` | 0x16A | `uint16_t` | 245 | `ItemEffect` |
| `wItemCltEffect` | 0x16C | `uint16_t` | 246 | `ItemCltEffect` |
| `pad0x16E` | 0x16E | `uint16_t` | 247 | `field_0x16e` |
| `dwSkPoints` | 0x170 | `uint32_t` | 248 | `skpoints` |
| `wReqLevel` | 0x174 | `int16_t` | 249 | `reqlevel` |
| `wReqStr` | 0x176 | `int16_t` | 250 | `reqstr` |
| `wReqDex` | 0x178 | `int16_t` | 251 | `reqdex` |
| `wReqInt` | 0x17A | `int16_t` | 252 | `reqint` |
| `wReqVit` | 0x17C | `int16_t` | 253 | `reqvit` |
| `nReqSkill[3]` | 0x17E | `int16_t` | 254 | `reqskill` |
| `wStartMana` | 0x184 | `int16_t` | 255 | `startmana` |
| `wMinMana` | 0x186 | `uint16_t` | 256 | `minmana` |
| `nManaShift` | 0x188 | `uint8_t` | 257 | `manashift` |
| `pad0x189` | 0x189 | `uint8_t` | 258 | - |
| `wMana` | 0x18A | `int16_t` | 259 | `mana` |
| `wLevelMana` | 0x18C | `int16_t` | 260 | `lvlmana` |
| `nAttackRank` | 0x18E | `uint8_t` | 261 | `attackrank` |
| `nLineOfSight` | 0x18F | `uint8_t` | 262 | `lineofsight` |
| `dwDelay` | 0x190 | `uint32_t` | 263 | `delay` |
| `wSkillDesc` | 0x194 | `uint16_t` | 264 | `skilldesc` |
| `pad0x196` | 0x196 | `uint16_t` | 265 | `field_0x196` |
| `dwToHit` | 0x198 | `uint32_t` | 266 | `ToHit` |
| `dwLevToHit` | 0x19C | `uint32_t` | 267 | `LevToHit` |
| `dwToHitCalc` | 0x1A0 | `uint32_t` | 268 | `ToHitCalc` |
| `nToHitShift` | 0x1A4 | `uint8_t` | 269 | `HitShift` |
| `nSrcDam` | 0x1A5 | `uint8_t` | 270 | `SrcDam` |
| `pad0x1A6` | 0x1A6 | `uint16_t` | 271 | `field_0x1a6` |
| `dwMinDam` | 0x1A8 | `uint32_t` | 272 | `MinDam` |
| `dwMaxDam` | 0x1AC | `uint32_t` | 273 | `MaxDam` |
| `dwMinLvlDam[5]` | 0x1B0 | `uint32_t` | 274 | `MinLevDam` |
| `dwMaxLvlDam[5]` | 0x1C4 | `uint32_t` | 275 | `MaxLevDam` |
| `dwDmgSymPerCalc` | 0x1D8 | `uint32_t` | 276 | `DmgSymPerCalc` |
| `nEType` | 0x1DC | `uint8_t` | 277 | `EType` |
| `pad0x1DD[3]` | 0x1DD | `uint8_t` | 278 | `field_0x1dd` |
| `dwEMin` | 0x1E0 | `uint32_t` | 279 | `EMin` |
| `dwEMax` | 0x1E4 | `uint32_t` | 280 | `EMax` |
| `dwEMinLev[5]` | 0x1E8 | `uint32_t` | 281 | `EMinLev` |
| `dwEMaxLev[5]` | 0x1FC | `uint32_t` | 282 | `EMaxLev` |
| `dwEDmgSymPerCalc` | 0x210 | `uint32_t` | 283 | `EDmgSymPerCalc` |
| `dwELen` | 0x214 | `uint32_t` | 284 | `ELen` |
| `dwELevLen[3]` | 0x218 | `uint32_t` | 285 | `ELevLen` |
| `dwELenSymPerCalc` | 0x224 | `uint32_t` | 286 | `ELenSymPerCalc` |
| `nRestrict` | 0x228 | `uint8_t` | 287 | `restrict` |
| `pad0x229` | 0x229 | `uint8_t` | 288 | `field_0x229` |
| `nState[3]` | 0x22A | `int16_t` | 289 | `state` |
| `nAiType` | 0x230 | `uint8_t` | 290 | `aitype` |
| `pad0x231` | 0x231 | `uint8_t` | 291 | `field_0x231` |
| `wAiBonus` | 0x232 | `int16_t` | 292 | `aibonus` |
| `nCostMult` | 0x234 | `int32_t` | 293 | `costmult` |
| `nCostAdd` | 0x238 | `int32_t` | 294 | `costadd` |

## D2MissilesTxt (Missiles)

Source: `source/D2Common/include/DataTbls/MissilesTbls.h` from line 61. "RV" is the same offset present in the Redivivus header `Source/D2Common/D2MissilesTxt.h` (1.14d matching rebuild).

| field | offset | type | source line | RV |
|---|---|---|---|---|
| `wId` | 0x0 | `uint16_t` | 63 | `Missile` |
| `pad0x02` | 0x2 | `uint16_t` | 64 | `field_0x2` |
| `dwMissileFlags` | 0x4 | `uint32_t` | 65 | - |
| `wCltDoFunc` | 0x8 | `uint16_t` | 66 | `nCltDoFunc` |
| `wCltHitFunc` | 0xA | `uint16_t` | 67 | `nCltHitFunc` |
| `wSrvDoFunc` | 0xC | `uint16_t` | 68 | `nSrvDoFunc` |
| `wSrvHitFunc` | 0xE | `uint16_t` | 69 | `nSrvHitFunc` |
| `wSrvDmgFunc` | 0x10 | `uint16_t` | 70 | `nSrvDmgFunc` |
| `wTravelSound` | 0x12 | `uint16_t` | 71 | `TravelSound` |
| `wHitSound` | 0x14 | `uint16_t` | 72 | `HitSound` |
| `wExplosionMissile` | 0x16 | `uint16_t` | 73 | `ExplosionMissile` |
| `wSubMissile[3]` | 0x18 | `uint16_t` | 74 | `SubMissile1` |
| `wCltSubMissile[3]` | 0x1E | `uint16_t` | 75 | `CltSubMissile1` |
| `wHitSubMissile[4]` | 0x24 | `int16_t` | 76 | `HitSubMissile1` |
| `wCltHitSubMissile[4]` | 0x2C | `uint16_t` | 77 | `CltHitSubMissile1` |
| `wProgSound` | 0x34 | `uint16_t` | 78 | `ProgSound` |
| `wProgOverlay` | 0x36 | `uint16_t` | 79 | `ProgOverlay` |
| `dwParam[5]` | 0x38 | `int32_t` | 80 | `Param1` |
| `dwHitPar[3]` | 0x4C | `int32_t` | 81 | `sHitPar1` |
| `dwCltParam[5]` | 0x58 | `uint32_t` | 82 | `CltParam1` |
| `dwCltHitPar[3]` | 0x6C | `uint32_t` | 83 | `cHitPar1` |
| `dwDmgParam[2]` | 0x78 | `int32_t` | 84 | `dParam1` |
| `dwSrvCalc` | 0x80 | `uint32_t` | 85 | `SrvCalc1` |
| `dwCltCalc` | 0x84 | `uint32_t` | 86 | `CltCalc1` |
| `dwHitCalc` | 0x88 | `uint32_t` | 87 | `SHitCalc1` |
| `dwCltHitCalc` | 0x8C | `uint32_t` | 88 | `CHitCalc1` |
| `dwDmgCalc` | 0x90 | `uint32_t` | 89 | `DmgCalc1` |
| `nHitClass` | 0x94 | `uint8_t` | 90 | `HitClass` |
| `pad0x95` | 0x95 | `uint8_t` | 91 | `field_0x95` |
| `wRange` | 0x96 | `uint16_t` | 92 | `Range` |
| `wLevRange` | 0x98 | `uint16_t` | 93 | `LevRange` |
| `nVel` | 0x9A | `uint8_t` | 94 | `Vel` |
| `nVelLev` | 0x9B | `uint8_t` | 95 | `VelLev` |
| `nMaxVel` | 0x9C | `uint8_t` | 96 | `MaxVel` |
| `pad0x9D` | 0x9D | `uint8_t` | 97 | `field_0x9d` |
| `wAccel` | 0x9E | `int16_t` | 98 | `Accel` |
| `wAnimRate` | 0xA0 | `uint16_t` | 99 | `animrate` |
| `wXoffset` | 0xA2 | `uint16_t` | 100 | `xoffset` |
| `wYoffset` | 0xA4 | `uint16_t` | 101 | `yoffset` |
| `wZoffset` | 0xA6 | `uint16_t` | 102 | `zoffset` |
| `dwHitFlags` | 0xA8 | `uint32_t` | 103 | `HitFlags` |
| `wResultFlags` | 0xAC | `uint16_t` | 104 | `ResultFlags` |
| `nKnockBack` | 0xAE | `uint8_t` | 105 | `KnockBack` |
| `pad0xAF` | 0xAF | `uint8_t` | 106 | `field_0xaf` |
| `dwMinDamage` | 0xB0 | `uint32_t` | 107 | `MinDamage` |
| `dwMaxDamage` | 0xB4 | `uint32_t` | 108 | `MaxDamage` |
| `dwMinLevDam[5]` | 0xB8 | `uint32_t` | 109 | `MinLevDam1` |
| `dwMaxLevDam[5]` | 0xCC | `uint32_t` | 110 | `MaxLevDam1` |
| `dwDmgSymPerCalc` | 0xE0 | `uint32_t` | 111 | `DmgSymPerCalc` |
| `nElemType` | 0xE4 | `uint8_t` | 112 | `EType` |
| `pad0xE5[3]` | 0xE5 | `uint8_t` | 113 | `field_0xe5` |
| `dwElemMin` | 0xE8 | `uint32_t` | 114 | `EMin` |
| `dwElemMax` | 0xEC | `uint32_t` | 115 | `EMax` |
| `dwMinElemLev[5]` | 0xF0 | `uint32_t` | 116 | `MinELev1` |
| `dwMaxElemLev[5]` | 0x104 | `uint32_t` | 117 | `MaxELev1` |
| `dwElemDmgSymPerCalc` | 0x118 | `uint32_t` | 118 | `EDmgSymPerCalc` |
| `dwElemLen` | 0x11C | `uint32_t` | 119 | `ELen` |
| `dwElemLevLen[3]` | 0x120 | `uint32_t` | 120 | `ELevLen1` |
| `nCltSrcTown` | 0x12C | `uint8_t` | 121 | `CltSrcTown` |
| `nSrcDamage` | 0x12D | `uint8_t` | 122 | `SrcDamage` |
| `nSrcMissDmg` | 0x12E | `uint8_t` | 123 | `SrcMissDmg` |
| `nHoly` | 0x12F | `uint8_t` | 124 | `Holy` |
| `nLight` | 0x130 | `uint8_t` | 125 | `Light` |
| `nFlicker` | 0x131 | `uint8_t` | 126 | `Flicker` |
| `nRGB[3]` | 0x132 | `uint8_t` | 127 | `Red` |
| `nInitSteps` | 0x135 | `uint8_t` | 128 | `InitSteps` |
| `nActivate` | 0x136 | `uint8_t` | 129 | `Activate` |
| `nLoopAnim` | 0x137 | `uint8_t` | 130 | `LoopAnim` |
| `szCelFile[64]` | 0x138 | `char` | 131 | `CelFile` |
| `nAnimLen` | 0x178 | `uint8_t` | 132 | `AnimLen` |
| `pad0x179[3]` | 0x179 | `uint8_t` | 133 | `field_0x179` |
| `dwRandStart` | 0x17C | `uint32_t` | 134 | `RandStart` |
| `nSubLoop` | 0x180 | `uint8_t` | 135 | `SubLoop` |
| `nSubStart` | 0x181 | `uint8_t` | 136 | `SubStart` |
| `nSubStop` | 0x182 | `uint8_t` | 137 | `SubStop` |
| `nCollideType` | 0x183 | `uint8_t` | 138 | `CollideType` |
| `nCollision` | 0x184 | `uint8_t` | 139 | `Collision` |
| `nClientCol` | 0x185 | `uint8_t` | 140 | `ClientCol` |
| `nCollideKill` | 0x186 | `uint8_t` | 141 | `CollideKill` |
| `nCollideFriend` | 0x187 | `uint8_t` | 142 | `CollideFriend` |
| `nNextHit` | 0x188 | `uint8_t` | 143 | `NextHit` |
| `nNextDelay` | 0x189 | `uint8_t` | 144 | `NextDelay` |
| `nSize` | 0x18A | `uint8_t` | 145 | `Size` |
| `nToHit` | 0x18B | `uint8_t` | 146 | `ToHit` |
| `nAlwaysExplode` | 0x18C | `uint8_t` | 147 | `AlwaysExplode` |
| `nTrans` | 0x18D | `uint8_t` | 148 | `Trans` |
| `nQty` | 0x18E | `uint8_t` | 149 | `Qty` |
| `pad0x18F` | 0x18F | `uint8_t` | 150 | `field_0x18f` |
| `dwSpecialSetup` | 0x190 | `uint32_t` | 151 | `SpecialSetup` |
| `nSkill` | 0x194 | `int16_t` | 152 | `Skill` |
| `nHitShift` | 0x196 | `uint8_t` | 153 | `HitShift` |
| `unk0x197[5]` | 0x197 | `uint8_t` | 154 | `field_0x197` |
| `dwDamageRate` | 0x19C | `uint32_t` | 155 | `DamageRate` |
| `nNumDirections` | 0x1A0 | `uint8_t` | 156 | `NumDirections` |
| `nAnimSpeed` | 0x1A1 | `uint8_t` | 157 | `AnimSpeed` |
| `nLocalBlood` | 0x1A2 | `uint8_t` | 158 | `LocalBlood` |
| `pad0x1A3` | 0x1A3 | `uint8_t` | 159 | `field_0x1a3` |

## D2DifficultyLevelsTxt (DifficultyLevels)

Source: `source/D2Common/include/D2DataTbls.h` from line 77. "RV" is the same offset present in the Redivivus header `Source/D2Common/DataTbls/DataTbls.h` (1.14d matching rebuild).

| field | offset | type | source line | RV |
|---|---|---|---|---|
| `dwResistPenalty` | 0x0 | `uint32_t` | 79 | `ResistPenalty` |
| `dwDeathExpPenalty` | 0x4 | `uint32_t` | 80 | `DeathExpPenalty` |
| `dwUberCodeOddsNorm` | 0x8 | `uint32_t` | 81 | `UberCodeOddsNormal` |
| `dwUberCodeOddsGood` | 0xC | `uint32_t` | 82 | `UberCodeOddsGood` |
| `dwMonsterSkillBonus` | 0x10 | `uint32_t` | 83 | `MonsterSkillBonus` |
| `dwMonsterFreezeDiv` | 0x14 | `uint32_t` | 84 | `MonsterFreezeDivisor` |
| `dwMonsterColdDiv` | 0x18 | `uint32_t` | 85 | `MonsterColdDivisor` |
| `dwAiCurseDiv` | 0x1C | `uint32_t` | 86 | `AiCurseDivisor` |
| `dwUltraCodeOddsNorm` | 0x20 | `uint32_t` | 87 | `UltraCodeOddsNormal` |
| `dwUltraCodeOddsGood` | 0x24 | `uint32_t` | 88 | `UltraCodeOddsGood` |
| `dwLifeStealDiv` | 0x28 | `uint32_t` | 89 | `LifeStealDivisor` |
| `dwManaStealDiv` | 0x2C | `uint32_t` | 90 | `ManaStealDivisor` |
| `dwUniqueDmgBonus` | 0x30 | `uint32_t` | 91 | `UniqueDamageBonus` |
| `dwChampionDmgBonus` | 0x34 | `uint32_t` | 92 | `ChampionDamageBonus` |
| `dwHireableBossDmgPercent` | 0x38 | `uint32_t` | 93 | `HireableBossDamagePercent` |
| `dwMonsterCEDmgPercent` | 0x3C | `uint32_t` | 94 | `MonsterCEDamagePercent` |
| `dwStaticFieldMin` | 0x40 | `uint32_t` | 95 | `StaticFieldMin` |
| `dwGambleRare` | 0x44 | `uint32_t` | 96 | `GambleRare` |
| `dwGambleSet` | 0x48 | `uint32_t` | 97 | `GambleSet` |
| `dwGambleUniq` | 0x4C | `uint32_t` | 98 | `GambleUnique` |
| `dwGambleUber` | 0x50 | `uint32_t` | 99 | `GambleUber` |
| `dwGambleUltra` | 0x54 | `uint32_t` | 100 | `GambleUltra` |
