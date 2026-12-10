// SPDX-License-Identifier: GPL-3.0-or-later
// decomp61c: the d2d side of tools/emu/d61c_flurry.py: the to-hit rating of every roll of a Sand Raider's Fire Hit swing, per scripted hit pattern.
// Per MonStats row whose Skill1 is Fire Hit, per difficulty, per level 1..last MonLvl row, per pattern 0..7 (bit k = roll k hits) the rating each
// of the first three rolls gets, with the flag kept as ai.cpp keeps it (fire_hit_landed set when a roll hits, cleared at the swing's start):
//   diff id level pattern r0 r1 r2      r_k = s1_strike(...).to_hit   (A1 or S1 rating plus the skill's to-hit)
// Built like d61_ar_d2d.cpp (d61c_build.sh).
#include <ai.hpp>
#include <gamedata.hpp>
#include <gamedata_load.hpp>
#include <monsters.hpp>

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
        if (type.skill[0] != "Fire Hit") continue;
        const R::Skill* skill = nullptr;
        for (int id = 0; id < 400 && !skill; ++id) if (const auto* s = data->skills.get(id); s && s->name == "Fire Hit") skill = s;
        if (!skill) continue;
        for (int diff = 0; diff < 3; ++diff) {
            const int own = type.level[std::size_t(diff)];
            for (std::size_t level = 1; level < monsters.lvl.size(); ++level) {
                type.level[std::size_t(diff)] = int(level);
                R::Rng seed(1);
                const auto st = R::monster_stats(monsters, int(row), diff, seed);
                const int slvl = R::monster_skill_level(type.sk_lvl[0], diff);
                for (unsigned pattern = 0; pattern < 8; ++pattern) {
                    bool landed = false;
                    int rating[3];
                    for (int k = 0; k < 3; ++k) {
                        auto swing = st;
#ifdef D61C_OLD   // the unfixed line: s1_strike has no flag (S1's rating on every roll)
                        s1_strike(swing, data->skills, *skill, slvl);
#else
                        s1_strike(swing, data->skills, *skill, slvl, landed);
#endif
                        rating[k] = swing.to_hit;
                        if ((pattern >> k) & 1) landed = true;
                    }
                    std::printf("%d %s %zu %u %d %d %d\n", diff, type.id.c_str(), level, pattern, rating[0], rating[1], rating[2]);
                }
            }
            type.level[std::size_t(diff)] = own;
        }
    }
    return 0;
} catch (const std::exception& error) {
    std::printf("FAIL: %s\n", error.what());
    return 1;
}
