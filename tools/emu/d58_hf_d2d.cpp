// SPDX-License-Identifier: GPL-3.0-or-later
// decomp58: the d2d side of tools/emu/d58_hf_game.py: Holy Freeze (skill 114) values from d2d's own rules::eval_calc on the real loaded
// tables for skill levels 0..24, then the level d2d gives Duriel's aura per difficulty (ai.cpp:1740: max(aip1, 1)) next to
// rules::monster_skill_level (the level of every other skill of his). Built by hand against a scratch upstream build (d58_hf_build.sh).
//   d58_hf_d2d  ->  "L lvl range s1 v1 s2 v2 s3 v3" lines and "D diff aip1 aura_lvl_ai_cpp monster_skill_level" lines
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
    const auto* skill = data->skills.get(114);
    if (!skill) { std::printf("FAIL: no skill 114\n"); return 1; }
    const R::CalcEnv env{ [](int) { return 0; }, [](int) { return 0; }, [](int) { return 0; }, 22, nullptr };   // Duriel's level (the aura calcs read none)
    for (int lvl = 0; lvl <= 24; ++lvl) {
        std::printf("L %d %d", lvl, R::eval_calc(data->skills, skill->aurarange, env, skill->id, lvl));
        for (std::size_t i = 0; i < 3; ++i)
            std::printf(" %d %d", skill->aurastat[i], R::eval_calc(data->skills, skill->aura_calc[i], env, skill->id, lvl));
        std::printf("\n");
    }
    for (std::size_t row = 0; row < data->monsters.types.size(); ++row) {
        const auto& type = data->monsters.types[row];
        if (type.id != "duriel") continue;
        for (int diff = 0; diff < 3; ++diff) {
            const int aip1 = type.diff[std::size_t(diff)].aip[0];
            std::printf("D %d %d %d %d\n", diff, aip1, std::max(aip1, 1), R::monster_skill_level(type.sk_lvl[3], diff));
        }
    }
    return 0;
} catch (const std::exception& error) {
    std::printf("FAIL: %s\n", error.what());
    return 1;
}
