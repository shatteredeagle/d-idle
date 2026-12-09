// SPDX-License-Identifier: GPL-3.0-or-later
// test-links: game
// decomp55 (d2lod-bot): which monster spots game.exe runs (their room is in the hero's room's near list, FUN_0066c370: d2d's near_rooms,
// proven against game.exe by the fork's tools/emu near_rooms.py) against d2d's Fight::near_players (a 30 tile box about the hero).
//   test_dp55_active_rooms SEEDS SAMPLES OUTFILE [LEVEL...]
// Line per level and seed:  L seed level rooms walkable_spots heroes | both game_only d2d_only neither | min_dist_game_only max_dist_game_only
//   (tiles; the box is |dx| < 30 and |dy| < 30). Hero positions and monster spots are random walkable tiles (Level::unit_blocked, plus 0x0c09).
// Also `W` lines: among the game_only spots, the fraction within 7 tiles (35 subtiles, the wake radius) of the hero: 0 expected.
#include <gamedata.hpp>
#include <gamedata_load.hpp>
#include <level.hpp>
#include <level_ids.hpp>

#include <algorithm>
#include <cmath>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <exception>
#include <filesystem>
#include <random>
#include <vector>

using namespace d2d::game;
namespace fs = std::filesystem;

int main(int argc, char** argv) try {
    const char* mpq_dir = std::getenv("D2_MPQ_DIR");
    if (!mpq_dir || !fs::exists(fs::path(mpq_dir) / "d2data.mpq")) { std::printf("SKIP: no d2data.mpq (D2_MPQ_DIR)\n"); return D2D_TEST_SKIPPED; }
    const char* patch = std::getenv("D2_PATCH_INSTALLER");
    if (argc < 4) { std::fprintf(stderr, "usage: SEEDS SAMPLES OUTFILE [LEVEL...]\n"); return 1; }
    const int seeds = std::atoi(argv[1]), samples = std::atoi(argv[2]);
    std::FILE* out = std::fopen(argv[3], "w");
    if (!out) return 1;
    std::vector<int> levels;
    for (int i = 4; i < argc; ++i) levels.push_back(std::atoi(argv[i]));
    if (levels.empty()) levels = { 2, 3, 4, 8, 9 };
    for (int seed = 1; seed <= seeds; ++seed) {
        auto data = load_game_data(mpq_dir, patch ? fs::path(patch) : fs::path{}, seed);
        if (!data || !data->patched) { std::fprintf(out, "SKIP: needs the 1.14d data\n"); return D2D_TEST_SKIPPED; }
        for (int id = 1; id <= 20; ++id) (void)data->level(id);
        for (int id : levels) {
            const Level* level = data->level(id);
            if (!level || level->ds1.width() <= 0) continue;
            std::mt19937 rng(unsigned(seed * 1000 + id));
            const int width = level->ds1.width(), height = level->ds1.height();
            std::vector<std::pair<float, float>> free_tiles;
            for (int y = 2; y < height - 2; ++y)
                for (int x = 2; x < width - 2; ++x)
                    if (room_of(*level, float(x) + .5f, float(y) + .5f) >= 0 && !level->unit_blocked(float(x) + .5f, float(y) + .5f)) free_tiles.push_back({ float(x) + .5f, float(y) + .5f });
            if (free_tiles.size() < 10) continue;
            long both = 0, game_only = 0, d2d_only = 0, neither = 0, near_wake = 0, d2d_only_band[3] = { 0, 0, 0 };
            float min_go = 1e9f, max_go = 0;
            for (int h = 0; h < samples; ++h) {
                const auto hero = free_tiles[rng() % free_tiles.size()];
                const auto list = near_rooms(*data, *level, hero.first, hero.second);
                std::vector<int> live;
                for (const auto& [room_level, room] : list)
                    if (room_level == level) live.push_back(room);
                for (int m = 0; m < 40; ++m) {
                    const auto spot = free_tiles[rng() % free_tiles.size()];
                    const bool game = std::ranges::contains(live, room_of(*level, spot.first, spot.second));
                    const float dx = std::abs(spot.first - hero.first), dy = std::abs(spot.second - hero.second);
                    const bool d2d = dx < 30 && dy < 30;
                    if (game && d2d) ++both;
                    else if (game) {
                        ++game_only;
                        const float d = std::max(dx, dy);
                        min_go = std::min(min_go, d); max_go = std::max(max_go, d);
                        if (d < 7) ++near_wake;
                    } else if (d2d) { ++d2d_only; ++d2d_only_band[std::max(dx, dy) < 7 ? 0 : std::max(dx, dy) < 15 ? 1 : 2]; }
                    else ++neither;
                }
            }
            std::fprintf(out, "L %d %d rooms %zu spots %zu heroes %d | both %ld game_only %ld d2d_only %ld neither %ld | min_dist_game_only %.1f max %.1f | game_only_within_7 %ld | d2d_only_by_dist <7 %ld 7..15 %ld 15..30 %ld\n",
                         seed, id, level->rooms.size(), free_tiles.size(), samples, both, game_only, d2d_only, neither, min_go, max_go, near_wake, d2d_only_band[0], d2d_only_band[1], d2d_only_band[2]);
        }
    }
    std::fclose(out);
    return 0;
} catch (const std::exception& error) {
    std::fprintf(stderr, "test_dp55_active_rooms: %s\n", error.what());
    return 1;
}
