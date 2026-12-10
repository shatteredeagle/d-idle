// SPDX-License-Identifier: GPL-3.0-or-later
// decomp59: the d2d side of tools/emu/d59_smite_game.py. d2d's rule for a monster's Smite stun (ai.cpp ~3234 on upstream main):
//   taken.stun_ticks = El stun of mode A2 (combat.cpp monster_blow, `dur`, only when pct 100 here), then
//   foe.stun_ticks = max(foe.stun_ticks, eval_calc(Smite.calc[1], level)).
// Prints for every MonStats row carrying Smite, per difficulty:
//   U diff id unit_level calc2_at_unit_level el_stun_A2 d2d_stun        (the unit's own level)
//   S diff id level calc2 el_stun_A2 d2d_stun                           (levels 0..24, the sweep)
// Built by hand against a scratch upstream build (d58_hf_build.sh style, source name argument).
#include <gamedata.hpp>
#include <gamedata_load.hpp>
#include <monsters.hpp>

#include <algorithm>
#include <cstdio>
#include <cstdlib>
#include <exception>
#include <filesystem>
#include <string>

using namespace d2d::game;

int main() try {
    const char* mpq_dir = std::getenv("D2_MPQ_DIR");
    const char* patch = std::getenv("D2_PATCH_INSTALLER");
    auto data = load_game_data(fs::path(mpq_dir), patch ? fs::path(patch) : fs::path{}, 0x1234);
    if (!data || !data->patched) { std::printf("FAIL: no patched data\n"); return 1; }
    namespace R = d2d::rules;
    const d2d::rules::Skill* smite = nullptr;
    for (int id = 0; id < 400 && !smite; ++id) if (const auto* s = data->skills.get(id); s && s->name == "Smite") smite = s;
    if (!smite) { std::printf("FAIL: no Smite row\n"); return 1; }
    const R::CalcEnv env{ [](int) { return 0; }, [](int) { return 0; }, [](int) { return 0; }, 1, nullptr };
    auto& monsters = data->monsters;
    for (std::size_t row = 0; row < monsters.types.size(); ++row) {
        auto& type = const_cast<R::MonType&>(monsters.types[row]);
        int slot = -1;
        for (int k = 0; k < 8; ++k) if (type.skill[std::size_t(k)] == "Smite") { slot = k; break; }
        if (slot < 0) continue;
        for (int diff = 0; diff < 3; ++diff) {
            R::Rng seed(1);
            const auto st = R::monster_stats(monsters, int(row), diff, seed);
            int el_stun = 0;
            for (const auto& el : st.elements)
                if (el.type == R::kElStun && el.mode == "A2" && el.pct >= 100) { el_stun = el.dur; break; }
            const int unit_lvl = R::monster_skill_level(type.sk_lvl[std::size_t(slot)], diff);
            for (int lvl = -1; lvl <= 24; ++lvl) {
                const int l = lvl < 0 ? unit_lvl : lvl;
                const int calc2 = R::eval_calc(data->skills, smite->calc[1], env, smite->id, l);
                std::printf("%c %d %s %d %d %d %d\n", lvl < 0 ? 'U' : 'S', diff, type.id.c_str(), l, calc2, el_stun, std::max(el_stun, calc2));
            }
        }
    }
    return 0;
} catch (const std::exception& error) {
    std::printf("FAIL: %s\n", error.what());
    return 1;
}
