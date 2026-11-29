package main

import (
	"log/slog"
	"path/filepath"
	"sync/atomic"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/loot"
	"d2lod-bot/internal/merc"
	"d2lod-bot/internal/vault"
	"d2lod-bot/internal/vaultcube"
	"d2lod-bot/internal/vaultplace"
	"d2lod-bot/internal/vaulttabs"
	"d2lod-bot/internal/watch"
)

// The vault cube in the bot (card cubewire; the desk is card cubeback, internal/vaultcube). The hero's Desk is built
// next to the Keep queue over the same vault and the fork client (its read-only `cube make`), the snapshots feed its
// sticky cube-owned flag, its open order is finished at the bot's vault step, and GET/POST /api/vault/cube reach it
// through vaultCubeAPI. Gated inside the desk: loot.vaultTabs, the flag, never in a measured run.

// vaultCubeAPI is the process's cube route; until wireVaultKeep binds the hero's desk it answers "not available".
var vaultCubeAPI = watch.NewVaultCubeAPI()

// activeCube is the hero's desk (one hero per process); nil before wireVaultKeep.
var activeCube atomic.Pointer[vaultcube.Desk]

// cubeOwnedSeen short-cuts the snapshot hook once the flag is set (the desk's flag is sticky).
var cubeOwnedSeen atomic.Bool

// newVaultCube builds the hero's desk. The placer is data/vault/tabs.json's (no table: outputs go to the shelf), the
// footprint and the type chain are the game tables' (no tables: the shelf, no chain).
func newVaultCube(home *vaultHome, maker d2dctl.CubeMaker, db *data.DB, hero func() string, log *slog.Logger) *vaultcube.Desk {
	d := &vaultcube.Desk{
		Store:    func() *vault.Store { return home.Existing(hero()) },
		Maker:    maker,
		Measured: measuredRun,
		Journal: func() string {
			h := hero()
			if h == "" || vault.ValidHero(h) != nil {
				return ""
			}
			return filepath.Join(vault.HeroDir(home.root, h), "cube.json")
		},
	}
	if c, err := loot.VaultTabsConfig(); err == nil {
		d.Placer = vaultplace.New(c)
	} else if log != nil {
		log.Warn("vault cube: no tab table, outputs go to the shelf", "err", err)
	}
	if db != nil {
		d.Size = cubeSizer(db)
		d.Chain = func(code string) []string {
			if b := db.ItemByCode(code); b != nil {
				return merc.TypeChain(db, b.Type)
			}
			return nil
		}
		// A deterministic row makes a base item (gem, rune, potion): its display name is the base's.
		d.Namer = func(r d2dctl.VaultRecord) string {
			if b := db.ItemByCode(r.Code); b != nil {
				return b.Display
			}
			return ""
		}
	}
	if log != nil {
		d.Log = func(line string) { log.Info(line) }
	}
	wireRecipes(d, home, db, hero, log) // the recipe book files what a finished Combine worked out (card vaultrecipes)
	return d
}

func cubeSizer(db *data.DB) vaulttabs.Sizer {
	return func(code string) (int, int, bool) {
		b := db.ItemByCode(code)
		if b == nil || b.Width <= 0 || b.Height <= 0 {
			return 0, 0, false
		}
		return b.Width, b.Height, true
	}
}

// SeenCubeOwned is the ladder's seen event of the cube-owned flag: it opens the row uicube (data/unlocks/ladder.json,
// card cubeui) and with it the cube panel's reveal card.
const SeenCubeOwned = "cube_owned"

// cubeChecked: the first snapshot also reads the flag from the journal, so a hero that earned the cube before a restart
// sends the seen event again (the ladder ignores a repeat) even when the cube is not in this snapshot.
var cubeChecked atomic.Bool

// cubeSnap is a Deps.OnSnapshot hook: it feeds the desk's flag from loot.HasCube and sends SeenCubeOwned once the flag
// is set. Quick: once the flag is set it does nothing, and before that the desk never holds its lock for long (Combine
// and Resume need the flag).
func cubeSnap(db *data.DB, desk func() *vaultcube.Desk) func(*d2.Snapshot) {
	return func(s *d2.Snapshot) {
		if cubeOwnedSeen.Load() || s == nil {
			return
		}
		d := desk()
		if d == nil {
			return
		}
		owned := !cubeChecked.Swap(true) && d.CubeOwned()
		if !owned && loot.HasCube(db, s.Inventory) {
			owned = d.Observe(true)
		}
		if owned {
			cubeOwnedSeen.Store(true)
			vaultSeen(SeenCubeOwned)
		}
	}
}
