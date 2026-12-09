// SPDX-License-Identifier: GPL-3.0-or-later
// decomp45: the d2d side of tools/emu/sv45_el.py. Calls d2d's own rules::monster_stats on the real loaded tables for each
// SkeletonMage / Vampire row x difficulty x level 1..last MonLvl row and prints its three El slots.
//   sv45_el_d2d   ->   diff id level k type pct min max dur mode   (k = slot 0..2; type -1 none)
// Built by hand against a scratch upstream build (sv45_build.sh), never part of upstream.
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
    auto& monsters = data->monsters;
    namespace R = d2d::rules;
    for (std::size_t row = 0; row < monsters.types.size(); ++row) {
        auto& type = const_cast<R::MonType&>(monsters.types[row]);
        if (type.ai_name != "SkeletonMage" && type.ai_name != "Vampire") continue;
        for (int diff = 0; diff < 3; ++diff) {
            const int own = type.level[std::size_t(diff)];
            for (std::size_t level = 1; level < monsters.lvl.size(); ++level) {   // every level, as ms_d2d_test: the game's NM / Hell level is the area's
                type.level[std::size_t(diff)] = int(level);
                R::Rng seed(1);
                const auto st = R::monster_stats(monsters, int(row), diff, seed);
                for (int k = 0; k < 3; ++k) {
                    const auto& el = st.elements[std::size_t(k)];
                    std::printf("%d %s %zu %d %d %d %d %d %d %s\n", diff, type.id.c_str(), level, k, el.type, el.pct, el.min, el.max, el.dur,
                                std::string(el.mode).empty() ? "-" : std::string(el.mode).c_str());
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
