package main

import (
	"net/http"
	"net/url"

	"d2lod-bot/internal/gamecheck"
	"d2lod-bot/internal/watch"
)

// registerSetupFixtures serves the two replies the Setup page reads and the fixture viewer used to lack (404): /api/plans
// is the real handler over the real catalogue, so every class (Sorceress and Paladin among them) lists its plans with
// their facts; /api/setup/gamecheck answers a ready 1.14d install, or the variant named by the page's query
// setupcheck=nofolder|wrongversion|missing (read from the Referer).
func registerSetupFixtures(m *http.ServeMux) {
	m.Handle(watch.PlansRoute, watch.NewSetupAPI().PlansHandler())
	m.HandleFunc(watch.SetupGameCheckRoute, func(w http.ResponseWriter, r *http.Request) {
		variant := ""
		if ref, err := url.Parse(r.Referer()); err == nil {
			variant = ref.Query().Get("setupcheck")
		}
		js(w, gameCheckFixture(variant))
	})
}

func gameCheckFixture(variant string) watch.GameCheckView {
	rep := gamecheck.Report{Found: true, Version: "1.14d", Verdict: gamecheck.VerdictOK, Problems: []gamecheck.Problem{},
		Summary: "Classic Diablo II Lord of Destruction 1.14d, all files present."}
	switch variant {
	case "nofolder":
		rep = gamecheck.Report{Version: "unverified", Verdict: gamecheck.VerdictNoFolder, Problems: []gamecheck.Problem{},
			Summary: "No Diablo II folder is set up yet.",
			Fix:     "Set the folder of your classic Diablo II 1.14d install (the one with the .mpq files)."}
	case "wrongversion":
		rep = gamecheck.Report{Found: true, Version: "mismatch", Verdict: gamecheck.VerdictWrongVersion, Problems: []gamecheck.Problem{},
			Summary: "The game files are not version 1.14d. Patch your game to 1.14d and set the folder again.",
			Fix:     "Install the 1.14d patch in your own game."}
	case "missing":
		rep = gamecheck.Report{Found: true, Version: "unverified", Verdict: gamecheck.VerdictMissing,
			Problems: []gamecheck.Problem{{Name: "d2data.mpq", State: "missing", Why: "the main game data"}},
			Summary:  "Some game files are missing.", Fix: "Copy the missing files from your classic Diablo II folder next to the others."}
	}
	return watch.GameCheckView{Schema: watch.GameCheckSchema, Installed: rep.Found, Ready: rep.Ready(), Report: rep}
}
