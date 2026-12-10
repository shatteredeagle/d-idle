package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/ether"
	"d2lod-bot/internal/merc"
	"d2lod-bot/internal/scenario"
	"d2lod-bot/internal/vault"
)

// seedOut is what the seeding leaves for the run: the ids of the seeded records in seed order (the {{vault.N.id}} of
// trigger.api) and the highest sequence number of the vault log the seeding wrote (the journal starts after it).
type seedOut struct {
	VaultIDs []string
	Seq      int64
	// Worn is the worn set read back after the seeding of a gear-tier run (nil: no tier).
	Worn []scenario.WornRead
	// Entry is the entry state of an official gear-tier run (nil otherwise): the level, purse before and after the write.
	Entry *scenario.EntryRecord
}

// seedGame is the part of the d2d control client the seeding uses (a test double stands in for it).
type seedGame interface {
	Do(ctx context.Context, line string) (*d2dctl.Reply, error)
	Step(ctx context.Context, n int) (d2dctl.ClockInfo, error)
	Items(ctx context.Context) ([]d2dctl.Item, *d2dctl.Reply, error)
	ItemFull(ctx context.Context, id int) ([]d2dctl.VaultRecord, error)
	BaseAttrs(ctx context.Context) ([4]int, bool, error)
}

// chainFunc gives the item type chain and display name of a base code (the vault record fields the bot's recorder fills).
type chainFunc func(code string) (chain []string, name string)

// gameChain opens the item tables of the game install, cached under the bot's data dir like the bot does.
func gameChain(dataDir, gameData string) func() (chainFunc, error) {
	return func() (chainFunc, error) {
		db, err := data.Open(gameData, filepath.Join(dataDir, "cache", "tables"))
		if err != nil {
			return nil, fmt.Errorf("item tables for the type chain: %w", err)
		}
		return func(code string) ([]string, string) {
			if b := db.ItemByCode(code); b != nil {
				return merc.TypeChain(db, b.Type), b.Display
			}
			return nil, ""
		}, nil
	}
}

// carriedIDs lists the unit ids of the carried items (`item full`, vault verbs on).
func carriedIDs(ctx context.Context, c seedGame) (map[int]bool, []d2dctl.VaultRecord, error) {
	recs, err := c.ItemFull(ctx, -1)
	if err != nil {
		return nil, nil, err
	}
	m := map[int]bool{}
	for _, r := range recs {
		m[r.UnitID] = true
	}
	return m, recs, nil
}

// packIDs lists the unit ids `items` reports (works without the vault verbs).
func packIDs(ctx context.Context, c seedGame) (map[int]d2dctl.Item, error) {
	items, _, err := c.Items(ctx)
	if err != nil {
		return nil, err
	}
	m := map[int]d2dctl.Item{}
	for _, it := range items {
		if id, err := strconv.Atoi(it.Attrs["id"]); err == nil {
			m[id] = it
		}
	}
	return m, nil
}

// applySeeds does the ordered seeding of su.Seeds on the prep d2d: every give and equip is a ledgered SETUP verb; a vault
// record is read with `item full`, taken off the hero with `item vault` and added to the hero's vault store under
// data/vaults, exactly as the bot's own recorder does. It returns the record ids in seed order.
func applySeeds(ctx context.Context, c seedGame, su scenario.Setup, ledger, dataDir string, chainOf func() (chainFunc, error), hero string) (seedOut, error) {
	var out seedOut
	if len(su.Seeds) == 0 {
		return out, nil
	}
	lf, err := os.OpenFile(ledger, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return out, err
	}
	defer lf.Close()
	enc := json.NewEncoder(lf)
	do := func(line, reason string) error {
		l := ledgerLine{Time: time.Now().Format(time.RFC3339), Verb: line, Reason: reason}
		rep, err := c.Do(ctx, line)
		if rep != nil {
			l.Reply = strings.Join(append([]string{rep.Rest}, rep.Lines...), " | ")
		}
		_ = enc.Encode(l)
		if err != nil {
			return fmt.Errorf("%s: %w", line, err)
		}
		_, err = c.Step(ctx, 2) // the game applies a verb on its next tick
		return err
	}
	var st *vault.Store
	var chain chainFunc
	for _, sd := range su.Seeds {
		switch sd.Kind {
		case scenario.SeedWorn:
			before, err := packIDs(ctx, c)
			if err != nil {
				return out, err
			}
			if err := do(sd.Give, sd.Reason); err != nil {
				return out, err
			}
			after, err := packIDs(ctx, c)
			if err != nil {
				return out, err
			}
			id, ok := newOf(before, after, sd.Code)
			if !ok {
				return out, fmt.Errorf("worn %s: the give left no new %s in the pack", sd.Code, sd.Code)
			}
			if err := do(fmt.Sprintf("item equip %d %d", id, sd.Slot), sd.Reason+" (equip)"); err != nil {
				// A two-hander (a bow) is refused while both hands hold an item (V arena smoke, card amazonfull: the start
				// Javelin and Buckler). Take the other hand's item off into the emptied pack and wear it again; the
				// start item stays in the pack, ledgered as a setup verb like every other seeding write.
				if !strings.Contains(err.Error(), "twohand") || (sd.Slot != 4 && sd.Slot != 5) {
					return out, err
				}
				cur, perr := packIDs(ctx, c)
				if perr != nil {
					return out, perr
				}
				for oid, it := range cur {
					if s, _ := strconv.Atoi(it.Attrs["slot"]); it.Loc() == 1 && s == 9-sd.Slot {
						if uerr := do(fmt.Sprintf("item unequip %d", oid), sd.Reason+" (the other hand comes off for a two-hander)"); uerr != nil {
							return out, uerr
						}
					}
				}
				if err := do(fmt.Sprintf("item equip %d %d", id, sd.Slot), sd.Reason+" (equip, second try)"); err != nil {
					return out, err
				}
			}
			worn, err := packIDs(ctx, c)
			if err != nil {
				return out, err
			}
			if it, ok := worn[id]; !ok || it.Loc() != 1 {
				return out, fmt.Errorf("worn %s in %s: the item is not worn after the equip verb", sd.Code, sd.SlotName)
			}
		case scenario.SeedKit:
			before, err := packIDs(ctx, c)
			if err != nil {
				return out, err
			}
			if err := do(sd.Give, sd.Reason); err != nil {
				return out, err
			}
			after, err := packIDs(ctx, c)
			if err != nil {
				return out, err
			}
			if _, ok := newOf(before, after, sd.Code); !ok {
				return out, fmt.Errorf("kit %s: the give left no new %s in the pack", sd.Code, sd.Code)
			}
		case scenario.SeedStat:
			if err := moveStat(ctx, c, do, sd); err != nil {
				return out, err
			}
		case scenario.SeedClear:
			if err := do(sd.Give, sd.Reason); err != nil {
				return out, err
			}
		case scenario.SeedVault:
			if st == nil {
				if st, err = vault.OpenHero(filepath.Join(dataDir, "vaults"), hero, vault.Options{Tabs: func() bool { return tabFill(su.Seeds) }}); err != nil {
					return out, err
				}
				defer st.Close() // a second Close after the explicit one is harmless
				if chain, err = chainOf(); err != nil {
					return out, err
				}
			}
			id, err := seedRecord(ctx, c, st, do, sd, chain)
			if err != nil {
				return out, err
			}
			out.VaultIDs = append(out.VaultIDs, id)
			if sd.TabCopies > 0 {
				if err := fillTabs(st, id, sd.TabCopies); err != nil {
					return out, fmt.Errorf("vault tab fill %s: %w", sd.Code, err)
				}
			}
		default:
			return out, fmt.Errorf("seed kind %q", sd.Kind)
		}
	}
	if st != nil {
		for i, sd := range su.Seeds {
			if sd.Kind == scenario.SeedVault && sd.Pin {
				if err := st.Pin(out.VaultIDs[vaultIndex(su.Seeds, i)]); err != nil {
					return out, fmt.Errorf("pin: %w", err)
				}
			}
		}
		if err := st.Close(); err != nil {
			return out, err
		}
		out.Seq = lastSeq(filepath.Join(vault.HeroDir(filepath.Join(dataDir, "vaults"), hero), vault.LogFile))
	}
	return out, nil
}

// tabFill reports whether a seed asks for the tab model (pre.vault_records.tab_fill): the store is then opened with tabs on, as
// the bot's own page does under loot.vaultTabs, and the seeded copies are unit records with positions.
func tabFill(seeds []scenario.Seed) bool {
	for _, sd := range seeds {
		if sd.TabCopies > 0 {
			return true
		}
	}
	return false
}

// fillTabs places the record id (already added, on the shelf) in the first cell of the first tab and adds n-1 copies of its
// item (unit records), each 1 by 1, into the following cells: tab order, then row by row.
func fillTabs(st *vault.Store, id string, n int) error {
	rec, ok := st.Get(id)
	if !ok {
		return fmt.Errorf("record %s is gone", id)
	}
	var cells []vault.At
	for _, t := range st.Tabs() {
		if !t.Grid() {
			continue
		}
		cols, rows := max(t.Cols, vault.DefaultCols), max(t.Rows, vault.DefaultRows)
		for y := 0; y < rows; y++ {
			for x := 0; x < cols; x++ {
				cells = append(cells, vault.At{Tab: t.ID, X: x, Y: y, W: 1, H: 1})
			}
		}
	}
	if n > len(cells) {
		return fmt.Errorf("%d copies, the tabs have %d cells", n, len(cells))
	}
	if err := st.Place(id, cells[0], 0); err != nil {
		return err
	}
	for i := 1; i < n; i++ {
		at := cells[i]
		if _, err := st.AddAt(rec.Item, &at, 0); err != nil {
			return fmt.Errorf("copy %d at %s: %w", i, at, err)
		}
	}
	return nil
}

// vaultIndex is the position of seed i among the vault seeds.
func vaultIndex(seeds []scenario.Seed, i int) int {
	n := 0
	for _, s := range seeds[:i] {
		if s.Kind == scenario.SeedVault {
			n++
		}
	}
	return n
}

// newOf finds the unit that appeared between two listings, preferring the code asked for.
func newOf(before, after map[int]d2dctl.Item, code string) (int, bool) {
	best, found := 0, false
	for id, it := range after {
		if _, had := before[id]; had {
			continue
		}
		if it.Code == code && (!found || id > best) {
			best, found = id, true
		}
	}
	return best, found
}

// fillerRetries is how often a filler that duplicates a record is replaced by another magic item.
const fillerRetries = 4

// seedRecord gives one item, reads it, takes it off the hero and adds it to the vault. A filler that duplicates a record
// already there is replaced (a magic item rolls other affixes); a named record never is: that is an error.
func seedRecord(ctx context.Context, c seedGame, st *vault.Store, do func(line, reason string) error, sd scenario.Seed, chain chainFunc) (string, error) {
	give := sd.Give
	for try := 0; ; try++ {
		before, _, err := carriedIDs(ctx, c)
		if err != nil {
			return "", fmt.Errorf("vault seed %s: item full: %w", sd.Code, err)
		}
		if err := do(give, sd.Reason); err != nil {
			return "", err
		}
		_, recs, err := carriedIDs(ctx, c)
		if err != nil {
			return "", err
		}
		var rec *d2dctl.VaultRecord
		for i := range recs {
			if !before[recs[i].UnitID] && recs[i].Code == sd.Code {
				rec = &recs[i]
			}
		}
		if rec == nil {
			return "", fmt.Errorf("vault seed %s: the give left no new %s in the hero", sd.Code, sd.Code)
		}
		if err := do(fmt.Sprintf("item vault %d", rec.UnitID), sd.Reason+" (take off the hero)"); err != nil {
			return "", err
		}
		ch, name := chain(sd.Code)
		it := vault.Item{Raw: rec.Norm, Code: rec.Code, Name: name, Quality: rec.Quality, Ilvl: rec.ILvl, Identified: rec.Identified,
			Chain: ch, Sockets: rec.Sockets, Eth: rec.Ethereal, Found: vault.Found{Time: time.Now().UTC(), Zone: "scenario seed"}}
		if rec.Identified {
			it.Props = rec.Props
		} else if it.Sealed = rec.Props; it.Sealed == "" {
			it.Sealed = sd.Sealed // the fork sent no affixes for the unidentified item: the scenario holds its own
		}
		if sd.Bare {
			it.Sealed = "" // the legacy shape: nothing held, the bytes still carry the affixes (the gold reveal decodes them)
		}
		it.Pic, it.Tint, it.FileIndex = rec.Pic, rec.Tint, rec.FileIndex()
		r, err := st.Add(it)
		switch {
		case err == nil:
			return r.ID, nil
		case errors.Is(err, vault.ErrDuplicate) && sd.Filler && try < fillerRetries:
			give = scenario.GiveLine(sd.Code, 4, false)
		default:
			return "", fmt.Errorf("vault seed %s: %w", sd.Code, err)
		}
	}
}

// seedEther credits the account wallet with n Ether before the start: one ledger line in <state>/currency/ether.jsonl
// (S: currencyDirFor(stateDir) is that directory for the bot's state dir). The wallet replays it like any credit.
func seedEther(state string, n int) error {
	if n <= 0 {
		return nil
	}
	dir := filepath.Join(state, "currency")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	b, _ := json.Marshal(ether.Entry{Seq: 1, TS: time.Now().Format(time.RFC3339), Kind: ether.Credit, Amount: n, Source: "scenario", Key: "scenario-seed", Note: "SETUP: pre.ether"})
	return os.WriteFile(filepath.Join(dir, ether.FileName), append(b, '\n'), 0o644)
}

// lastSeq is the highest "seq" of a vault log (0 when there is none).
func lastSeq(path string) int64 {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	var n int64
	for _, l := range strings.Split(string(b), "\n") {
		var e struct {
			Seq int64 `json:"seq"`
		}
		if json.Unmarshal([]byte(l), &e) == nil && e.Seq > n {
			n = e.Seq
		}
	}
	return n
}

// wornRead is the body set of an `items` read: every item at loc=1 with its slot, code and quality (`slot=` and `q=` of the
// item line; V the shape in internal/d2dctl/fake, U on the live fork).
func wornRead(items []d2dctl.Item) []scenario.WornRead {
	var out []scenario.WornRead
	for _, it := range items {
		if it.Loc() != 1 {
			continue
		}
		slot, _ := strconv.Atoi(it.Attrs["slot"])
		q, _ := strconv.Atoi(it.Attrs["q"])
		out = append(out, scenario.WornRead{Slot: slot, Code: it.Code, Quality: q})
	}
	return out
}

// moveStat raises the base attribute sd.StatTo to at least sd.Points (the tier's Min) by moving the shortfall from sd.StatFrom,
// with two ledgered `debug stat` writes (none when the hero already has it), reading the base attributes (`dump stats`)
// before and after: the pair keeps the stat total, so it stays inside the per-level budget (5 points per level). The values
// are as the game stores them (V gate probe 2026-12-03: `debug stat 0 14` made the base strength read 14); the check below
// fails the seeding when a verb did not give the expected base attribute.
func moveStat(ctx context.Context, c seedGame, do func(line, reason string) error, sd scenario.Seed) error {
	// BaseAttrs order is str, dex, vit, ene; the stat ids are str 0, ene 1, dex 2, vit 3.
	idx := map[int]int{0: 0, 2: 1, 3: 2, 1: 3}
	a, ok, err := c.BaseAttrs(ctx)
	if err != nil || !ok {
		return fmt.Errorf("stat move: no base attributes read (%v, fork dump verb %v)", err, ok)
	}
	from, to := a[idx[sd.StatFrom]], a[idx[sd.StatTo]]
	short := sd.Points - to
	if short <= 0 {
		return nil // the hero has it already: no write
	}
	if from-short < 1 {
		return fmt.Errorf("stat move: stat %d is %d, cannot give %d points", sd.StatFrom, from, short)
	}
	if err := do(fmt.Sprintf("debug stat %d %d", sd.StatTo, sd.Points), sd.Reason+" (to)"); err != nil {
		return err
	}
	if err := do(fmt.Sprintf("debug stat %d %d", sd.StatFrom, from-short), sd.Reason+" (from)"); err != nil {
		return err
	}
	b, ok, err := c.BaseAttrs(ctx)
	if err != nil || !ok {
		return fmt.Errorf("stat move: no base attributes read after (%v)", err)
	}
	if b[idx[sd.StatTo]] != sd.Points || b[idx[sd.StatFrom]] != from-short {
		return fmt.Errorf("stat move: base attributes %v after, wanted stat %d %d and stat %d %d (before %v)", b, sd.StatTo, sd.Points, sd.StatFrom, from-short, a)
	}
	return nil
}
