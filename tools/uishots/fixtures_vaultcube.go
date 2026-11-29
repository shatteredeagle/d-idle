package main

import (
	"log"
	"net/http"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/vault"
	"d2lod-bot/internal/vaultcube"
	"d2lod-bot/internal/watch"
)

// The Horadric Cube beside the vault grid (card vaultcubedrawer): the real vaultcube.Desk over the tab fixture's store, the cube
// owned. States (the vault= of the page; ?cube=1 opens the cube on load):
//
//	tabs-cube       the cube owned and empty (cube 1): the Cube button in the top bar, the cube closed
//	tabs-cube-open  three records of Main in the cube (cube 4: owned plus three; their Main cells are free, card vaultglue; vault.html?vault=tabs-cube-open&cube=1 shows it open)
//
// The cube verb is d2dctl's fake (nothing is pressed in a picture); every other state answers the way a bot without a cube does.
var vaultCubes = map[string]*watch.VaultCubeAPI{}

func init() {
	vaultModes["tabs-cube"] = vaultSet{n: 40, capacity: 400, on: true, tabs: true, placed: 32, cube: 1}
	vaultModes["tabs-cube-open"] = vaultSet{n: 40, capacity: 400, on: true, tabs: true, placed: 32, cube: 4}
}

// newCubeFor binds the cube of a cube state: owned, and the first n records of Main that are not pinned put in.
func newCubeFor(mode string, s *vault.Store, n int) {
	d := &vaultcube.Desk{Store: func() *vault.Store { return s }, Maker: d2dctl.NewVaultFake("sorceress"), Size: tabFootprint}
	d.Observe(true)
	var puts []vaultcube.Put
	for _, r := range s.Dump() {
		if len(puts) >= n-1 || r.At == nil || r.At.Tab != vault.MainTab || r.Pin || !r.State.Live() {
			continue
		}
		if w, h, ok := tabFootprint(r.Code); ok && w*h <= 2 {
			puts = append(puts, vaultcube.Put{ID: r.ID})
		}
	}
	if len(puts) > 0 {
		if _, err := d.Slots(vaultcube.Request{Op: vaultcube.OpPut, Put: puts}); err != nil {
			log.Fatalf("uishots: cube %s: %v", mode, err)
		}
	}
	api := watch.NewVaultCubeAPI()
	api.Bind(d)
	vaultCubes[mode] = api
}

// mountVaultCube serves the cube module and GET/POST /api/vault/cube by the page's state; a state without a cube answers like
// an unbound API (the page then shows no cube).
func mountVaultCube(m *http.ServeMux) {
	vaultFixture() // builds the states
	none := watch.NewVaultCubeAPI()
	m.Handle(watch.VaultCubeScript, watch.VaultCubeAsset())
	m.HandleFunc(watch.VaultCubeRoute, func(w http.ResponseWriter, r *http.Request) {
		api := vaultCubes[vaultModeOf(r)]
		if api == nil {
			api = none
		}
		if r.Method == http.MethodPost {
			api.PostHandler(watch.AnswerOptions{Origins: []string{"http://" + r.Host}}).ServeHTTP(w, r)
			return
		}
		api.Handler().ServeHTTP(w, r)
	})
}
