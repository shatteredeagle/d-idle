// SPDX-License-Identifier: GPL-3.0-or-later
// decomp61d: a world tick of real Sand Raiders (real tables, the real think dispatcher, monster_update) against foes,
// built against an instrumented copy of the fork branch (ai.cpp prints each Fire Hit strike's flag and rating, and each cast).
//   d61d_world ROW_ID DIFF FRAMES DEFENSE BLOCK [N_RAIDERS]
#include <ai.hpp>
#include <ai/units.hpp>
#include <gamedata.hpp>
#include <gamedata/gamedata_load.hpp>
#include <level.hpp>
#include <rules.hpp>

#include <array>
#include <cstdio>
#include <cstdlib>
#include <exception>
#include <filesystem>
#include <string>
#include <vector>

using namespace d2d::game;

int main(int argc, char** argv) try {
    if (argc < 6) return 2;
    const std::string id = argv[1];
    const int diff = std::atoi(argv[2]), frames = std::atoi(argv[3]), defense = std::atoi(argv[4]), block = std::atoi(argv[5]);
    const int n = argc > 6 ? std::atoi(argv[6]) : 1;
    auto data = load_game_data(std::filesystem::path(std::getenv("D2_MPQ_DIR")), std::filesystem::path(std::getenv("D2_PATCH_INSTALLER")), 0x1234);
    if (!data || !data->patched) { std::printf("FAIL: no patched data\n"); return 1; }
    int row = -1;
    for (std::size_t r = 0; r < data->monsters.types.size(); ++r) if (data->monsters.types[r].id == id) row = int(r);
    if (row < 0) { std::printf("FAIL: no row %s\n", id.c_str()); return 1; }
    Level arena;
    arena.id = 2;
    arena.ds1 = d2d::ds1::Map(16, 16, 1, 1);
    arena.walk.assign(80 * 80, 0);
    d2d::rules::Rng spawn{ 7 };
    std::vector<Monster> pack;
    std::vector<Foe> foes; foes.resize(std::size_t(n));
    for (int k = 0; k < n; ++k) {
        const float y = 10.1f + 4.0f * float(k);
        pack.push_back(make_monster(*data, row, 10.1f, y, spawn, diff, true, 1, 2));
        pack.back().aware = true; pack.back().id = k + 1;
        foes[std::size_t(k)].x = 10.7f; foes[std::size_t(k)].y = y; foes[std::size_t(k)].alive = true; foes[std::size_t(k)].level = 30;
        foes[std::size_t(k)].fighter.defense = defense; foes[std::size_t(k)].fighter.block = block;
    }
    std::printf("row %s diff %d level %d a1 %d s1 %d\n", id.c_str(), diff, pack[0].stats.level, pack[0].stats.to_hit, pack[0].stats.to_hit_s1);
    const Crowd crowd;
    std::vector<Missile> missiles;
    d2d::rules::Rng rng{ 3 };
    std::uint32_t now = 40'000;
    for (auto& m : pack) { m.thought_ms = now - 40; m.next_act = now; }
    for (int f = 0; f < frames; ++f, now += 40) {
        for (auto& foe : foes) { foe.hits = 0; foe.damage = 0; foe.alive = true; }
        for (std::size_t k = 0; k < pack.size(); ++k)
            monster_update(*data, arena, pack[k], std::span<Foe>(&foes[k], 1), rng, now, 0.04f, crowd, missiles, pack);
        missiles.clear();
    }
    return 0;
} catch (const std::exception& error) {
    std::printf("FAIL: %s\n", error.what());
    return 1;
}
