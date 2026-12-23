package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"d2lod-bot/internal/didleupdate"
)

// The launcher's dashboard probe: while it runs it reads the dashboard's own read-only API (GET /api/glance, the
// cockpit band: V internal/watch/glance.go) on the address it started, with the access token from data/watch.token,
// and turns what it sees into state.json fields (hero, attention, update) and notifications. It never blocks the
// supervisor (own goroutine, 5 s request timeout) and a dashboard that does not answer yet is not an error.
//
// What the API gives, V by reading internal/watch/glance.go: sentence.word ("Dead", "Recovering", ...) and needs[]
// (id, kind, text: the questions and tasks waiting for the player). What it also gives is vaultFull (a level, so the probe
// fires on its false-to-true edge). It does not give a death count (so a second death while still dead is not seen; the next one after a revival is).

const probeEvery = 15 * time.Second

type glanceDoc struct {
	Sentence struct {
		Word  string `json:"word"`
		Place string `json:"place"`
	} `json:"sentence"`
	Needs []struct {
		ID   string `json:"id"`
		Kind string `json:"kind"`
		Text string `json:"text"`
		Sev  string `json:"sev"`
		Sub  string `json:"sub"`
	} `json:"needs"`
	VaultFull bool `json:"vaultFull"` // additive field of card notifyapi; absent on an older bot reads false
}

type probe struct {
	Dash, TokenFile, Root string
	Get                   func(ctx context.Context, url, token string) ([]byte, error)
	Keeper                *stateKeeper
	N                     *Notifier
	Ready                 func(root string) (version string, ok bool)
	Tick                  func() <-chan time.Time

	dead      bool
	needs     map[string]bool
	vaultFull bool // last seen value, for the false-to-true edge
	vaultN    int  // edges so far: part of the notice key, so a second fill is not cut off by the 6 h dedupe
}

func httpGet(ctx context.Context, url, token string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 1<<20))
}

// dashboardUp is the real probe: any HTTP answer from the dashboard address counts (a 401 or a redirect also
// proves the server listens). No token is sent.
func dashboardUp(ctx context.Context, url string) bool {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false
	}
	c := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := c.Do(req)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return true
}

func readyUpdate(root string) (string, bool) {
	r, err := didleupdate.ReadReady(root)
	return r.Version, err == nil
}

func (p *probe) loop(ctx context.Context) {
	for {
		p.once(ctx)
		select {
		case <-ctx.Done():
			return
		case <-p.Tick():
		}
	}
}

func (p *probe) once(ctx context.Context) {
	update := ""
	if v, ok := p.Ready(p.Root); ok {
		update = "ready"
		p.N.Notify("update-ready", v, "d.idle: update ready", "Version "+v+" is downloaded. It is installed the next time you start d.idle.")
	}
	hero, items := p.glance(ctx)
	p.Keeper.setProbe(hero, items, update)
}

// glance reads the dashboard once; on any failure it reports nothing new and keeps the earlier edge state.
func (p *probe) glance(ctx context.Context) (hero string, items []AttentionItem) {
	tokb, _ := os.ReadFile(p.TokenFile)
	tok := strings.TrimSpace(string(tokb))
	if tok == "" {
		return "", nil // d2bot has not made the token: the dashboard is not up
	}
	b, err := p.Get(ctx, p.Dash+"/api/glance", tok)
	if err != nil {
		return "", nil
	}
	var g glanceDoc
	if json.Unmarshal(b, &g) != nil {
		return "", nil
	}
	switch g.Sentence.Word {
	case "Dead":
		hero = "death"
		if !p.dead {
			p.N.Notify("hero-died", "death", "d.idle: your hero died", "The hero is dead"+where(g.Sentence.Place)+". The bot is recovering it.")
		}
	case "Recovering":
		hero = "recovery"
	}
	p.dead = hero == "death"
	if g.VaultFull && !p.vaultFull {
		p.vaultN++
		p.N.Notify("vault-full", fmt.Sprintf("vault-full-%d", p.vaultN), "d.idle: the vault is full", "The vault has no room left. Make space or the hero cannot keep more items.")
	}
	p.vaultFull = g.VaultFull
	// A need that went away and comes back (a broken weapon again) is news again, so the memory is the current list.
	now := map[string]bool{}
	var fresh []string
	for _, n := range g.Needs {
		if n.Sev == "info" || n.Sev == "" {
			continue // a note on the dashboard (points to spend, a farm option), not something the player must act on
		}
		items = append(items, AttentionItem{ID: n.ID, Text: n.Text, Hint: n.Sub})
		now[n.ID] = true
		if !p.needs[n.ID] {
			fresh = append(fresh, n.Text)
		}
	}
	p.needs = now
	if len(fresh) > 0 {
		body := fresh[0]
		if len(fresh) > 1 {
			body += fmt.Sprintf(" (and %d more)", len(fresh)-1)
		}
		p.N.Notify("needs-attention", strings.Join(fresh, "|"), "d.idle needs you", body)
	}
	return hero, items
}

func where(place string) string {
	if place == "" {
		return ""
	}
	return " in " + place
}
