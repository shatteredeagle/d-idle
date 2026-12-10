// SPDX-License-Identifier: GPL-3.0-or-later
// test-links: game
// dp55 (decomp55): d2d's FIRST THINK of a spawned monster, on the REAL monster_update with real MonStats.
// stdin: `class_id foe_dist_subtiles` per line. stdout per line: `class dist first_think_frame first_act_frame next_act_after_make`
// first_think_frame: first 40 ms frame (1-based) on which monster.thought_ms != 0 (the think proper ran); first_act_frame: first frame on
// which the mode left NU or the unit moved (-1: none in 60 frames). The unit is made like the room fill makes it (make_monster, not aware).
#include <ai.hpp>
#include <ai/units.hpp>
#include <ds1.hpp>
#include <fight.hpp>
#include <gamedata.hpp>
#include <gamedata_load.hpp>
#include <level.hpp>
#include <rules.hpp>

#include <cassert>
#include <cstdio>
#include <cstdlib>
#include <exception>
#include <filesystem>
#include <string>
#include <vector>

using namespace d2d::game;

int main() try {
    const char* mpq_dir = std::getenv("D2_MPQ_DIR");
    const char* patch = std::getenv("D2_PATCH_INSTALLER");
    const char* home = std::getenv("HOME");
    const fs::path data_dir = mpq_dir ? fs::path(mpq_dir) : fs::path(home ? home : "") / "Workspace/private/diablo2";
    if (!fs::exists(data_dir / "d2data.mpq")) { std::printf("SKIP: no d2data.mpq\n"); return D2D_TEST_SKIPPED; }
    auto loaded = load_game_data(data_dir, patch ? fs::path(patch) : fs::path{}, 0x1234);
    assert(loaded && loaded->patched);
    GameData& data = *loaded;
    Level floor;
    floor.ds1 = d2d::ds1::Map(140, 140, 1, 1);
    floor.walk.assign(700 * 700, 0);
    const auto place = [](int subtile) { return (float(subtile) + 0.5f) / 5.f; };
    char name[64];
    int dist = 0;
    while (std::scanf("%63s %d", name, &dist) == 2) {
        const auto it = data.monsters.by_id.find(name);
        if (it == data.monsters.by_id.end()) { std::printf("%s %d unknown\n", name, dist); continue; }
        d2d::rules::Rng rng{ 3 };
        std::vector<Monster> pack;
        pack.push_back(make_monster(data, it->second, place(300), place(300), rng, 0, true));
        const std::uint32_t made_next = pack[0].next_act;
        std::vector<Foe> foes(1);
        foes[0].x = place(300); foes[0].y = place(300 - dist); foes[0].alive = true;
        std::vector<Missile> missiles;
        d2d::rules::Rng step_rng{ 5 };
        const auto x0 = pack[0].unit.x.subtile(), y0 = pack[0].unit.y.subtile();
        int think_frame = -1, act_frame = -1;
        for (int frame = 1; frame <= 60; ++frame) {
            monster_update(data, floor, pack[0], foes, step_rng, std::uint32_t(frame) * 40, 0.04f, Crowd{}, missiles, std::span<Monster>(pack));
            if (think_frame < 0 && pack[0].thought_ms != 0) think_frame = frame;
            if (act_frame < 0 && (pack[0].mode != "NU" || pack[0].unit.x.subtile() != x0 || pack[0].unit.y.subtile() != y0)) act_frame = frame;
        }
        std::printf("%s %d %d %d %u\n", name, dist, think_frame, act_frame, made_next);
    }
    return 0;
} catch (const std::exception& error) {
    std::fprintf(stderr, "test_dp55_first_think: %s\n", error.what());
    return 1;
}
