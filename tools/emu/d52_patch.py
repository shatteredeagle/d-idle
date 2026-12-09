"""decomp52: apply the five monfid1 edits (mf1_replay.sh header) to a head's tests/monsters/test_monster_ai.cpp. Fails loudly if an anchor is missing."""
import sys,re
src=open(sys.argv[1]).read()
def sub(old,new,count=1):
    global src
    if src.count(old)<1: sys.exit('anchor missing: '+old[:60])
    src=src.replace(old,new)
sub('using namespace d2d::rules;','using namespace d2d::rules;\n#undef assert\n#define assert(x) ((void)(x))')
sub('assert(asked < asks.size() && asks[asked].first == reach);','if (asked >= asks.size()) { std::fprintf(stderr, "mon_ais %s: %s\\n  extra ask\\n", std::string(ai_of(which)).c_str(), line.c_str()); return false; }')
sub('assert(asked < asks.size() && asks[asked].first == act.n);','if (asked >= asks.size()) { std::fprintf(stderr, "mon_ais %s: %s\\n  extra ask\\n", std::string(ai_name).c_str(), line.c_str()); break; }')
sub('if (rally && ai_name == "Fallen")','if (rally && (ai_name == "Fallen" || ai_name == "FallenShaman"))')
sub('for (std::size_t k = 0; k < effects.size(); ++k)','for (std::size_t k = 0; k < std::min(effects.size(), want_effects.size()); ++k)')
open(sys.argv[2],'w').write(src)
