package main

import (
	"encoding/json"
	"io"
)

// planJSON is the machine-readable form of the plan printed by --dry-run --json (docs/standalone-container.md). It
// carries what Masked prints, nothing more: tokens are masked and inherited variables are left out. Both children
// get the same environment, so it is listed once.
type planJSON struct {
	Version   string            `json:"version"`
	Tap       cmdJSON           `json:"tap"`
	Bot       cmdJSON           `json:"bot"`
	Env       map[string]string `json:"env"`
	Sock      string            `json:"sock"`
	Ctl       string            `json:"ctl"`
	Dashboard string            `json:"dashboard"`
	TokenFile string            `json:"token_file"`
}

type cmdJSON struct {
	Name string   `json:"name"`
	Path string   `json:"path"`
	Args []string `json:"args"`
}

func (p Plan) toJSON() planJSON {
	env := map[string]string{}
	for _, kv := range p.addedEnv() {
		env[kv[0]] = kv[1]
	}
	c := func(c Cmd) cmdJSON { return cmdJSON{c.Name, c.Path, c.Args} }
	return planJSON{Version: VersionLine(), Tap: c(p.Tap), Bot: c(p.Bot), Env: env, Sock: p.Sock, Ctl: p.Ctl, Dashboard: p.Dashboard, TokenFile: p.TokenFile}
}

// WriteJSON writes the masked plan as indented JSON.
func (p Plan) WriteJSON(w io.Writer) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(p.toJSON())
}
