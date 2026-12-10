// SPDX-License-Identifier: GPL-3.0-or-later
// decomp61: the d2d side of tools/emu/d61_ar_game.py: the attack rating of a Fire Hit / Jab swing as d2d feeds it to its to-hit roll.
// d2d (ai.cpp ~3190 on upstream main): stats = monster.swing_stats(); s1_strike(stats, skills, skill, skill_level):
//     a1_min/max = s1_min/max; to_hit = to_hit_s1 + skill_tohit(skill, level); monster_blow(.., stats, ..) rolls with stats.to_hit.
// Per MonStats row whose Skill1 is Fire Hit or Jab, per difficulty, per level 1..last MonLvl row, prints
//   diff id level to_hit(A1) to_hit2 to_hit_s1 skill_level skill_tohit to_hit_after_s1_strike a1_min a1_max s1_min s1_max after_a1_min after_a1_max
// Built by hand against a scratch upstream build (d56_build.sh style).
#include <gamedata.hpp>
#include <gamedata_load.hpp>
#include <monsters.hpp>
#include <ai.hpp>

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
    auto& monsters = data->monsters;
    for (std::size_t row = 0; row < monsters.types.size(); ++row) {
        auto& type = const_cast<R::MonType&>(monsters.types[row]);
        const std::string sk = type.skill[0];
        if (sk != "Fire Hit" && sk != "Jab") continue;
        const R::Skill* skill = nullptr;
        for (int id = 0; id < 400 && !skill; ++id) if (const auto* s = data->skills.get(id); s && s->name == sk) skill = s;
        if (!skill) continue;
        for (int diff = 0; diff < 3; ++diff) {
            const int own = type.level[std::size_t(diff)];
            for (std::size_t level = 1; level < monsters.lvl.size(); ++level) {
                type.level[std::size_t(diff)] = int(level);
                R::Rng seed(1);
                auto st = R::monster_stats(monsters, int(row), diff, seed);
                const int slvl = R::monster_skill_level(type.sk_lvl[0], diff);
                const int bonus = R::skill_tohit(data->skills, *skill, {}, slvl);
                auto after = st;
                s1_strike(after, data->skills, *skill, slvl);
                std::printf("%d %s %zu %d %d %d %d %d %d %d %d %d %d %d\n", diff, type.id.c_str(), level, st.to_hit, st.to_hit2, st.to_hit_s1, slvl, bonus, after.to_hit,
                            st.a1_min, st.a1_max, st.s1_min, st.s1_max, after.a1_min);
            }
            type.level[std::size_t(diff)] = own;
        }
    }
    return 0;
} catch (const std::exception& error) {
    std::printf("FAIL: %s\n", error.what());
    return 1;
}
