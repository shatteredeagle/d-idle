// SPDX-License-Identifier: GPL-3.0-or-later
// test-links: game
// decomp53 (d2lod-bot): d2d's monster path on a REAL level grid, for fixed start / target pairs, as the oracle's input and d2d's answer.
//   test_dp53_path SEEDS PAIRS OUTFILE [LEVELS...]     (default levels 2 = Blood Moor, 9 = Cave Level 1)
// Lines (the data loader logs on stdout, so a dump goes to its own file):
//   G seed level shape w h HEX     blocked bits of every subtile for that unit shape (row per y, 4 per hex digit), as Level::unit_blocked asks
//   D seed level shape pid sx sy tx ty to_unit steps vel n x,y ... F frames
//        rules::monster_path (what ai.cpp typed_path calls for a monster's walk, type 0xd then 0xf) and the frames rules::walk_frame
//        (FUN_00650840) walks it at path velocity `vel` (+0x7c); frames = frames that went on before the walk ended, 600 = cap.
// Shapes: 0 plus 0x3c01 (a Fallen), 1 the 3x3 box 0x3c01 (SizeX 3), 2 the plus 0x1804 (a flyer).
// Needs the 1.14d data (D2_MPQ_DIR, D2_PATCH_INSTALLER).
#include <gamedata.hpp>
#include <gamedata_load.hpp>
#include <level.hpp>
#include <level_ids.hpp>
#include <missiles.hpp>
#include <monsters.hpp>
#include <rules.hpp>

#include <algorithm>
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
    if (argc < 4) { std::fprintf(stderr, "usage: SEEDS PAIRS OUTFILE [LEVEL...]\n"); return 1; }
    const int seeds = std::atoi(argv[1]), pairs = std::atoi(argv[2]);
    std::FILE* out = std::fopen(argv[3], "w");
    if (!out) return 1;
    std::vector<int> levels;
    for (int i = 4; i < argc; ++i) levels.push_back(std::atoi(argv[i]));
    if (levels.empty()) levels = { d2d::rules::level_ids::kBloodMoor, d2d::rules::level_ids::kCaveLevel1 };
    const UnitShape shapes[3] = { { 1, 1, 0x3c01 }, { 2, 3, 0x3c01 }, { 1, 1, 0x1804 } };
    const int kClass[] = { 6, 12, 25, 40, 60, 90, 120 };
    for (int seed = 1; seed <= seeds; ++seed) {
        auto data = load_game_data(mpq_dir, patch ? fs::path(patch) : fs::path{}, seed);
        if (!data || !data->patched) { std::fprintf(out, "SKIP: needs the 1.14d data (D2_PATCH_INSTALLER)\n"); return D2D_TEST_SKIPPED; }
        for (int id = 1; id <= 20; ++id) (void)data->level(id);   // build and link the neighbours before any answer (map edges)
        for (int id : levels) {
            const Level* level = data->level(id);
            if (!level || level->ds1.width() <= 0) continue;
            const int width = level->ds1.width() * 5, height = level->ds1.height() * 5;
            auto centre = [](int sub) { return (float(sub) + 0.5f) / 5; };
            for (int shape_id = 0; shape_id < 3; ++shape_id) {
                const auto& shape = shapes[shape_id];
                auto blocked = [&](int x, int y) { return level->unit_blocked(centre(x), centre(y), shape); };
                std::fprintf(out, "G %d %d %d %d %d ", seed, id, shape_id, width, height);
                int nibble = 0, count = 0;
                for (int y = 0; y < height; ++y)
                    for (int x = 0; x < width; ++x) {
                        nibble = nibble * 2 + (blocked(x, y) ? 1 : 0);
                        if (++count % 4 == 0) { std::fputc("0123456789abcdef"[nibble], out); nibble = 0; }
                    }
                if (count % 4) std::fputc("0123456789abcdef"[nibble << (4 - count % 4)], out);
                std::fputc('\n', out);
                std::mt19937 rng(unsigned(seed * 1000 + id * 10 + shape_id));
                auto pick = [&](int lo, int hi) { return int(rng() % unsigned(hi - lo + 1)) + lo; };
                for (int pid = 0; pid < pairs; ++pid) {
                    int sx = 0, sy = 0, tx = 0, ty = 0;
                    for (int tries = 0; tries < 10000; ++tries) { sx = pick(8, width - 9); sy = pick(8, height - 9); if (!blocked(sx, sy)) break; }
                    const int reach = kClass[pid % 7];
                    for (int tries = 0; tries < 10000; ++tries) {
                        tx = sx + pick(-reach, reach); ty = sy + pick(-reach, reach);
                        if (tx >= 0 && ty >= 0 && tx < width && ty < height && !blocked(tx, ty) && (tx != sx || ty != sy)) break;
                    }
                    static const int kSteps[] = { 5, 5, 14, 40 };
                    static const int kVel[] = { 0x600, 0x900, 0x400 };
                    const bool to_unit = pid % 3 == 1;
                    const int steps = kSteps[pid % 4], vel = kVel[pid % 3];
                    const auto points = d2d::rules::monster_path(sx, sy, tx, ty, to_unit, blocked, steps);
                    std::uint32_t px = (std::uint32_t(sx) << 16) + 0x8000, py = (std::uint32_t(sy) << 16) + 0x8000;
                    std::size_t point = 0;
                    int frames = 0;
                    if (!points.empty())
                        for (; frames < 600; ++frames)
                            if (!d2d::rules::walk_frame(px, py, points, point, vel, blocked)) break;
                    auto dump = [&](const char* tag, const std::vector<std::pair<int, int>>& route, int walked) {
                        std::fprintf(out, "%s %d %d %d %d %d %d %d %d %d %d %d %zu", tag, seed, id, shape_id, pid, sx, sy, tx, ty, int(to_unit), steps, vel, route.size());
                        for (const auto& p : route) std::fprintf(out, " %d,%d", p.first, p.second);
                        std::fprintf(out, " F %d\n", walked);
                    };
                    dump("D", points, frames);
                    // The candidate: rules::monster_path with the toward pather's `near` always 1 (FUN_006498a0 returns 1 for a spot and for a unit target,
                    // collision.md; monster_path passes 0 for a spot). Same body as monsters.hpp:811..819, one argument changed.
                    {
                        std::vector<std::pair<int, int>> fixed;
                        if (!((tx == sx && ty == sy) || std::abs(tx - sx) > 100 || std::abs(ty - sy) > 100)) {
                            auto off_own = [&](std::vector<std::pair<int, int>> route) {
                                route.erase(route.begin(), std::ranges::find_if(route, [&](const std::pair<int, int>& point) { return point != std::pair(sx, sy); }));
                                return route;
                            };
                            fixed = off_own(d2d::rules::toward_path(sx, sy, tx, ty, steps, 1, blocked));
                            if (fixed.empty()) fixed = off_own(d2d::rules::wall_path(sx, sy, tx, ty, steps, to_unit, blocked));
                        }
                        std::uint32_t qx = (std::uint32_t(sx) << 16) + 0x8000, qy = (std::uint32_t(sy) << 16) + 0x8000;
                        std::size_t at = 0;
                        int walked = 0;
                        if (!fixed.empty())
                            for (; walked < 600; ++walked)
                                if (!d2d::rules::walk_frame(qx, qy, fixed, at, vel, blocked)) break;
                        dump("A", fixed, walked);
                    }
                }
            }
        }
    }
    std::fclose(out);
    std::printf("ok\n");
    return 0;
} catch (const std::exception& error) { std::fprintf(stderr, "test_dp53_path: %s\n", error.what()); return 1; }
