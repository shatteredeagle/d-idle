Raw "items" replies (payload lines, then the status line "ok") from a headless d2d, one fresh hero each.
Produced 2026-12-22 by a python socket client (card dxlabcut4): start the engine with
  d2d --headless --devctl <sock> --no-video --no-save --seed 1 --start-screen ingame --start-class N --start-name Wirechk \
      --lab-verbs --read-combat --item-verbs --vault-verbs --data <lab data dir>     (private HOME, nice 19)
wait for "state" to say screen=ingame, send "items", save the reply, stop the engine. No other verb was sent before it.
Engine class index N (d2d order): sorc=4, pal=2, necro=1 (the file-recorded header "Sorceress" is class 4).
shipped-*   : lab default binary d2d.line20261209-e882f88b-linuxbuild (sha256 a176430d25274ac4c25e217487b42dc084632654c10d268bfd80c5e6947d294a)
candidate-* : runner line tip build build-line-20261219/apps/d2d/d2d (hash 16d447f33)
Only difference found: sorc and necro candidate replies carry one more tooltip line "  +50% Damage to Undead" on the weapon (upstream 571b627a2).
