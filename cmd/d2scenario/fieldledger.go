package main

import (
	"bufio"
	"os"
	"strings"
)

// debugWrites are the `debug <sub>` verbs that change the game (V docs/forkcheats.md: act, hit, merc hire|kill|revive|hurt,
// give, durability, belt clear, unequip, spawn, quest set|bit|join, pin). The bot also sends many `debug` reads (players,
// portals, states, missiles, level, objects, presets, blocked, warps, grid, layout: V the journal of a live run), which are
// not writes. U: a new write verb of the fork must be added here.
var debugWrites = map[string]bool{"act": true, "hit": true, "merc": true, "give": true, "durability": true, "belt": true,
	"unequip": true, "spawn": true, "pin": true, "paygold": true}

// itemWrites are the `item <sub>` verbs that write the hero beyond what a player's own action does: a created unit and the
// direct body-slot writes (V internal/d2dctl: item create, equipdirect, unequipdirect; the plain `item equip|unequip|move|drop`
// are the game's own item actions and are not counted). U: a new write verb of the fork must be added here.
var itemWrites = map[string]bool{"create": true, "equipdirect": true, "unequipdirect": true}

func isWriteVerb(w []string) bool {
	if len(w) >= 2 && w[0] == "item" {
		return itemWrites[w[1]]
	}
	if len(w) >= 2 && w[0] == "vault" {
		return w[1] == "creditgold" || w[1] == "paygold" // U: the names of the capabilities; the live verb is `debug paygold`
	}
	if len(w) < 2 || w[0] != "debug" {
		return false
	}
	if w[1] == "quest" {
		// `debug quest list` and `debug quest <q> show` only read (V: the bot's ClaimRogue sends `debug quest 2 show`, journal of
		// the splitrestore run, and it was counted as a write after the start); `debug quest set ...` writes
		return len(w) > 2 && w[2] != "list" && w[len(w)-1] != "show"
	}
	return debugWrites[w[1]]
}

// journalWrites counts the mutating commands the bot sent that the d2d did not refuse, from its d2dctl command journal
// (">\t<tick>\t<command>\t<reply>\t<site>"). A field start has no refused-write counter (the verbs are on), so this is
// its writes-after-start line. ok is false when the journal cannot be read: the assertion stays unobserved.
func journalWrites(path string) (int, bool) {
	v, ok := journalWriteVerbs(path)
	return len(v), ok
}

// refusedReply tells a refusal from an answer (the journal keeps "err:<why>" and the d2d's own "err <code> <why>").
func refusedReply(r string) bool {
	return strings.HasPrefix(r, "err:") || strings.HasPrefix(r, "err ") || strings.HasPrefix(r, "fail:")
}

// journalWriteVerbs lists the accepted mutating commands themselves, in order (journalWrites is its length).
func journalWriteVerbs(path string) ([]string, bool) {
	var out []string
	if v, ok := journalFileWrites(path + ".leg1"); ok { // the first leg of a restart row (d2dctl truncates the journal at start)
		out = v
	}
	v, ok := journalFileWrites(path)
	return append(out, v...), ok
}

func journalFileWrites(path string) ([]string, bool) {
	f, err := os.Open(path)
	if err != nil {
		return nil, false
	}
	defer f.Close()
	var out []string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		p := strings.Split(sc.Text(), "\t")
		if len(p) < 4 || p[0] != ">" {
			continue
		}
		w := strings.Fields(p[2])
		if isWriteVerb(w) && !refusedReply(p[3]) {
			out = append(out, p[2])
		}
	}
	return out, true
}
