// SPDX-License-Identifier: GPL-3.0-or-later
// test-links: game
// dp55 (decomp55): d2d's Resurrect do on a Fallen corpse that carries a pending rally command (ai_command 1): what the raised Fallen has after the do,
// frame by frame (mode, ai_command, ai_state, think). Scene of dp51: shaman, its own minion's corpse at dx subtiles, a living foe 25 subtiles off.
// stdout: `R raise_frame mode_after command_after ai_state_after` then `T frame mode command thought_ms next_act` for 60 frames after the raise.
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

int main(int argc, char** argv) try {
    const char* mpq_dir = std::getenv("D2_MPQ_DIR");
    const char* patch = std::getenv("D2_PATCH_INSTALLER");
    const fs::path data_dir = mpq_dir ? fs::path(mpq_dir) : fs::path{};
    if (!fs::exists(data_dir / "d2data.mpq")) { std::printf("SKIP: no d2data.mpq\n"); return D2D_TEST_SKIPPED; }
    auto loaded = load_game_data(data_dir, patch ? fs::path(patch) : fs::path{}, 0x1234);
    assert(loaded && loaded->patched);
    GameData& data = *loaded;
    const int dx = argc > 1 ? std::atoi(argv[1]) : 8;
    const int command = argc > 2 ? std::atoi(argv[2]) : 1;
    const auto shaman_it = data.monsters.by_id.find("fallenshaman1");
    const auto fallen_it = data.monsters.by_id.find("fallen1");
    Level floor;
    floor.ds1 = d2d::ds1::Map(140, 140, 1, 1);
    floor.walk.assign(700 * 700, 0);
    const auto place = [](int subtile) { return (float(subtile) + 0.5f) / 5.f; };
    constexpr int sx = 100, sy = 300;
    d2d::rules::Rng rng{ 3 };
    std::vector<Monster> pack;
    pack.push_back(make_monster(data, shaman_it->second, place(sx), place(sy), rng, 0, true));
    pack.push_back(make_monster(data, fallen_it->second, place(sx + dx), place(sy), rng, 0, true));
    pack[1].leader = 0;
    pack[1].hit_points = 0;
    set_mode(data, pack[1], "DD", 0);
    pack[1].ai_command = command;
    pack[0].aware = true;
    std::vector<Foe> foes(1);
    foes[0].x = place(sx); foes[0].y = place(sy - 25); foes[0].alive = true;
    std::vector<Missile> missiles;
    d2d::rules::Rng step_rng{ 5 };
    int raised_at = -1;
    for (int frame = 1; frame <= 400 && (raised_at < 0 || frame <= raised_at + 60); ++frame) {
        monster_update(data, floor, pack[0], foes, step_rng, std::uint32_t(frame) * 40, 0.04f, Crowd{}, missiles, std::span<Monster>(pack));
        if (pack[1].mode != "DD") {
            // the raised one is updated too, like the fight loop does for a living monster
            monster_update(data, floor, pack[1], foes, step_rng, std::uint32_t(frame) * 40, 0.04f, Crowd{}, missiles, std::span<Monster>(pack));
        }
        if (raised_at < 0 && pack[1].hit_points > 0) {
            raised_at = frame;
            std::printf("R %d %s %d %d\n", frame, std::string(pack[1].mode).c_str(), pack[1].ai_command, pack[1].ai_state);
        } else if (raised_at >= 0) {
            std::printf("T %d %s %d %u %u\n", frame - raised_at, std::string(pack[1].mode).c_str(), pack[1].ai_command, pack[1].thought_ms, pack[1].next_act);
        }
    }
    if (raised_at < 0) std::printf("R none\n");
    return 0;
} catch (const std::exception& error) {
    std::fprintf(stderr, "test_dp55_raise_state: %s\n", error.what());
    return 1;
}
