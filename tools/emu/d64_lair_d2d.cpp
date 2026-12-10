// SPDX-License-Identifier: GPL-3.0-or-later
// decomp64: d2d's side of d64_lair_game.py: Duriel made by the REAL spawn_monsters (ai.cpp:305, act-boss branch, FUN_005b1cf0's rules::act_boss)
// on the real loaded tables, level id 73, each difficulty. One line per difficulty (game.exe's format):
//   diff D mods [..] level= hp= def= phys= magic= fire= ltng= cold= pois= tohit= mindmg= maxdmg= exp=
// resists = MonStats Res(Dm,Ma,Fi,Li,Co,Po) of the difficulty + boss_res + gear_res (the unit's resist stats).
// Damage is A1's (mode 4 overlay on game.exe's side is not run in d64_lair_game.py: its mindmg/maxdmg are the unit's own stats 0x15/0x16 = the A1 range).
#include <ai.hpp>
#include <ai/units.hpp>
#include <gamedata.hpp>
#include <gamedata_load.hpp>
#include <monsters.hpp>
#include <rules.hpp>

#include <cstdio>
#include <cstdlib>
#include <exception>
#include <filesystem>
#include <vector>

using namespace d2d::game;

int main() try {
    const char* mpq_dir = std::getenv("D2_MPQ_DIR");
    const char* patch = std::getenv("D2_PATCH_INSTALLER");
    auto data = load_game_data(std::filesystem::path(mpq_dir ? mpq_dir : ""), patch ? std::filesystem::path(patch) : std::filesystem::path{}, 0x1234);
    if (!data || !data->patched) { std::printf("SKIP: no patched data\n"); return 0; }
    const auto found = data->monsters.by_id.find("duriel");
    if (found == data->monsters.by_id.end()) { std::printf("no duriel row\n"); return 1; }
    const int type = int(found->second);
    const auto& info = data->monsters.types[std::size_t(type)];
    d2d::rules::Region region{};
    for (int diff = 0; diff < 3; ++diff) {
        d2d::rules::Rng rng{ 0x1234u + unsigned(diff) };
        d2d::rules::Spawn spawn;
        spawn.type = type; spawn.x = 135; spawn.y = 218; spawn.seed = 777u + unsigned(diff);
        std::vector<d2d::rules::Spawn> spawns{ spawn };
        auto made = spawn_monsters(*data, spawns, region, rng, diff, 1, 73);
        if (made.empty()) { std::printf("no monster\n"); return 1; }
        const auto& m = made[0];
        std::printf("diff %d mods [", diff);
        for (std::size_t i = 0; i < m.mods.size(); ++i) std::printf("%s%d", i ? ", " : "", m.mods[i]);
        std::printf("] level=%d hp=%d def=%d", m.stats.level, m.hit_points, m.stats.armor_class);
        const char* names[6] = { "phys", "magic", "fire", "ltng", "cold", "pois" };
        for (std::size_t i = 0; i < 6; ++i)
            std::printf(" %s=%d", names[i], info.diff[std::size_t(diff)].res[i] + m.boss_res[i] + m.gear_res[i]);
        std::printf(" tohit=%d mindmg=%d maxdmg=%d exp=%d boss=%d\n", m.stats.to_hit, m.stats.a1_min, m.stats.a1_max, m.stats.exp, int(m.boss));
        std::printf("swing %d A1 tohit=%d min=%d max=%d\nswing %d A2 tohit=%d min=%d max=%d el:", diff, m.stats.to_hit, m.stats.a1_min, m.stats.a1_max, diff, m.stats.to_hit2, m.stats.a2_min, m.stats.a2_max);
        for (const auto& el : m.stats.elements) std::printf(" [type %d pct %d min %d max %d dur %d mode %.*s]", el.type, el.pct, el.min, el.max, el.dur, int(el.mode.size()), el.mode.data());
        std::printf("\nswing %d S1 tohit=%d min=%d max=%d\n", diff, m.stats.to_hit_s1, m.stats.s1_min, m.stats.s1_max);
    }
    return 0;
} catch (const std::exception& error) {
    std::fprintf(stderr, "d64_lair_d2d: %s\n", error.what());
    return 1;
}
