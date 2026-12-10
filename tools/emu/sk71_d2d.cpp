// SPDX-License-Identifier: GPL-3.0-or-later
// decomp71: the d2d side of tools/emu/sk71_cap.py: d2d's own rules::can_learn on the real loaded tables (load_game_data, Skills.txt of the patched MPQs),
// for the cases of `sk71_cap.py cases`. Line format of the game side: `skill L n prereq ret pts_after skill_after` (ret 0 accepted, 3 refused).
//   sk71_d2d CASES > d2d.txt
#include <gamedata.hpp>
#include <gamedata_load.hpp>
#include <points.hpp>

#include <array>
#include <cstdio>
#include <cstdlib>
#include <filesystem>
#include <fstream>
#include <sstream>
#include <string>

using namespace d2d::game;

int main(int argc, char** argv) try {
    const char* mpq_dir = std::getenv("D2_MPQ_DIR");
    const char* patch = std::getenv("D2_PATCH_INSTALLER");
    auto data = load_game_data(fs::path(mpq_dir), patch ? fs::path(patch) : fs::path{}, 0x1234);
    if (!data || !data->patched) { std::printf("FAIL: no patched data\n"); return 1; }
    std::ifstream in(argv[1]);
    std::string line;
    while (std::getline(in, line)) {
        std::istringstream is(line);
        std::string name; int cls, idx, level, n, pre, r[3];
        is >> name >> cls >> idx >> level >> n >> pre >> r[0] >> r[1] >> r[2];
        std::array<std::uint8_t, 30> levels{};
        levels[std::size_t(idx)] = std::uint8_t(n);
        for (int k : r) if (k >= 0) levels[std::size_t(k)] = std::uint8_t(pre ? 1 : 0);
        const bool ok = d2d::rules::can_learn(data->rules, cls, idx, levels, level);
        std::printf("%s %d %d %d %d %d %d\n", name.c_str(), level, n, pre, ok ? 0 : 3, ok ? 4 : 5, ok ? n + 1 : n);
    }
    return 0;
} catch (const std::exception& ex) { std::printf("FAIL: %s\n", ex.what()); return 1; }
