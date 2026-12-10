// SPDX-License-Identifier: GPL-3.0-or-later
// test-links: game
// test-includes: components/game/fight
// decomp53 (d2lod-bot): d2d's crowd rule (Crowd::at) and grid test (Level::unit_blocked) for a MOVER'S NEXT SUBTILE, on cases written by
// tools/emu/dp53_crowd_oracle.py. Needs no game data. stdin lines (window coordinates, 80 x 80 subtiles):
//   id mp ms mmask ux uy tx ty N (op os ox oy)xN M (wx wy word)xM
// the mover (pattern mp, SizeX ms, mask mmask) stands at (ux, uy) and asks (tx, ty); N other units (pattern op, size os) stand at (ox, oy);
// M grid cells hold `word`. Prints `id blocked`: Level::unit_blocked(shape) or Crowd::at(shape, self), as ai.cpp's monster_walk asks.
#include <ai.hpp>
#include <ai/units.hpp>
#include <ds1.hpp>
#include <gamedata.hpp>
#include <level.hpp>

#include <cstdio>
#include <exception>
#include <memory>
#include <vector>

using namespace d2d::game;

int main() try {
    Level here;
    here.ds1 = d2d::ds1::Map(16, 16, 1, 1);          // 80 x 80 subtiles
    here.walk.assign(80 * 80, 0);
    auto centre = [](int sub) { return (float(sub) + 0.5f) / 5; };
    char line[65536];
    while (std::fgets(line, sizeof line, stdin)) {
        int id, mp, ms, ux, uy, tx, ty, n, used = 0, at = 0;
        unsigned mmask;
        if (std::sscanf(line, "%d %d %d %u %d %d %d %d %d%n", &id, &mp, &ms, &mmask, &ux, &uy, &tx, &ty, &n, &used) != 9) continue;
        at = used;
        std::fill(here.walk.begin(), here.walk.end(), std::uint16_t(0));
        std::vector<std::unique_ptr<UnitState>> others;
        Crowd crowd;
        for (int i = 0; i < n; ++i) {
            int op, os, ox, oy;
            std::sscanf(line + at, "%d %d %d %d%n", &op, &os, &ox, &oy, &used);
            at += used;
            auto other = std::make_unique<UnitState>();
            other->shape = UnitShape{ std::uint8_t(op), std::uint8_t(os), 0x3c01 };
            other->x = centre(ox); other->y = centre(oy);
            crowd.units.push_back(other.get());
            others.push_back(std::move(other));
        }
        int m = 0;
        std::sscanf(line + at, "%d%n", &m, &used);
        at += used;
        for (int i = 0; i < m; ++i) {
            int wx, wy;
            unsigned word;
            std::sscanf(line + at, "%d %d %u%n", &wx, &wy, &word, &used);
            at += used;
            here.walk[std::size_t(wy) * 80 + std::size_t(wx)] = std::uint16_t(word);
        }
        UnitState self;
        self.shape = UnitShape{ std::uint8_t(mp), std::uint8_t(ms), std::uint16_t(mmask) };
        self.x = centre(ux); self.y = centre(uy);
        const bool grid = here.unit_blocked(centre(tx), centre(ty), self.shape);
        const bool units = crowd.at(centre(tx), centre(ty), self.shape, &self);
        std::printf("%d %d %d %d\n", id, int(grid || units), int(grid), int(units));
    }
    return 0;
} catch (const std::exception& error) { std::fprintf(stderr, "test_dp53_crowd: %s\n", error.what()); return 1; }
