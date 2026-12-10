// SPDX-License-Identifier: GPL-3.0-or-later
// decomp60: d2d's side for the Summoner's three carried skills: the REAL loader, the REAL level rule (rules::monster_skill_level on the
// Summoner's own MonStats Sk?lvl) and the REAL andariel_missile (ai.cpp:839, the function Fight's Summoner cast ends in, with `carried` the
// real Skills.txt row). One line per difficulty and skill:  diff skill level missile_row phys_min phys_max | E type min max dur ...
#include <ai.hpp>
#include <ai/units.hpp>
#include <combat.hpp>
#include <gamedata.hpp>
#include <gamedata_load.hpp>
#include <monsters.hpp>
#include <rules.hpp>
#include <skills.hpp>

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
    const auto found = data->monsters.by_id.find("summoner");
    if (found == data->monsters.by_id.end()) { std::printf("no summoner row\n"); return 1; }
    const auto& type_info = data->monsters.types[std::size_t(found->second)];
    const int game_level[3] = { 18, 55, 80 };
    for (int diff = 0; diff < 3; ++diff) {
        for (std::size_t slot = 0; slot < type_info.skill.size(); ++slot) {
            const auto by_name = data->skills.by_name.find(type_info.skill[slot]);
            const auto* cast = by_name == data->skills.by_name.end() ? nullptr : data->skills.get(by_name->second);
            if (!cast || (cast->name != "Glacial Spike" && cast->name != "Frost Nova" && cast->name != "Fire Ball")) continue;
            const int lvl = d2d::rules::monster_skill_level(type_info.sk_lvl[slot], diff);
            Monster monster;
            monster.difficulty = diff;
            monster.stats.level = game_level[diff];
            monster.mode = "SC";
            const std::string row = cast->srvdofunc == d2d::rules::ServerDoFunction::kNova ? cast->srvmissilea : cast->srvmissile;
            std::vector<Missile> missiles;
            andariel_missile(*data, monster, row, 1, 0, 0, missiles, lvl, cast);
            if (missiles.empty()) { std::printf("%d %s no missile\n", diff, cast->name.c_str()); continue; }
            const auto& stats = missiles[0].src;
            std::printf("%d %s %d %s %d %d |", diff, cast->name.c_str(), lvl, row.c_str(), stats.a2_min, stats.a2_max);
            for (const auto& element : stats.elements)
                if (element.type >= 0) std::printf(" E %d %d %d %d", element.type, element.min, element.max, element.dur);
            std::printf("\n");
        }
    }
    return 0;
} catch (const std::exception& error) {
    std::fprintf(stderr, "d60_sum_d2d: %s\n", error.what());
    return 1;
}
