// Command fiddyn is the logger and driver of the dynamic Andariel fidelity experiment (card fiddyn,
// docs/probes/fidelity-dynamic-2026-12-04.md): one 3,000-frame window of the original game.exe (read only, through
// internal/mem) or of d2d (lockstep control socket), written as the same JSONL so tools/fiddyn/analyze.py compares them.
//
//	fiddyn game    [-out F] [-frames N] [-poll D] [-frame-addr HEX] [-act "900:2,1800:1"] [-window ID]   game.exe window (D2BOT_INSTANCE picks the instance)
//	fiddyn findframe [-secs N]                                                                  read only: find the dword that counts game frames
//	fiddyn d2d     [-out F] [-frames N] [-sock PATH | -bin PATH ...] [-act ...] [-window ID]    d2d window
//
// Reading never writes. The only writes of the experiment are SETUP writes made before the run marker through
// internal/cheat (see the probe doc, section "Setup plan"); this tool sends no write and no cheat in game mode, and in
// d2d mode only the ledgered setup verbs listed in d2d.go before the first sampled frame.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"time"
)

// nearRadius is the distance in subtiles inside which another monster makes the window VOID (she has no minions).
const nearRadius = 40

// Monster and missile identities (V ids from internal/boss/act1.go: Andariel monstats id 156).
const andarielClass = 156

// monModes are the monster animation modes by game number (V for the names: Monster modes of monsters.txt order, the
// same two letter codes d2d prints; numbers 0 and 12 are death modes).
var monModes = [...]string{"DT", "NU", "WL", "GH", "A1", "A2", "BL", "SC", "S1", "S2", "S3", "S4", "DD", "KB", "SQ", "RN"}

// ModeName turns a game.exe mode number into the two letter code.
func ModeName(m int) string {
	if m >= 0 && m < len(monModes) {
		return monModes[m]
	}
	return fmt.Sprintf("M%d", m)
}

// Andy is Andariel in one sample.
type Andy struct {
	ID   uint32 `json:"id"`
	Mode string `json:"md"`
	X    int    `json:"x"` // subtiles
	Y    int    `json:"y"`
	Life int    `json:"l"` // whole points
	Max  int    `json:"m"`
}

// Missile is one missile in flight (any owner).
type Missile struct {
	ID    uint32 `json:"id"`
	Class int    `json:"c"` // missiles.txt id
	Owner uint32 `json:"o"`
	OType int    `json:"ot"`
	X     int    `json:"x"`
	Y     int    `json:"y"`
	Name  string `json:"n,omitempty"` // d2d only
}

// Sample is one read. Frame is -1 when the engine has no frame counter we can read.
type Sample struct {
	K     string           `json:"k"` // "s"
	WallM int64            `json:"w"` // wall milliseconds since the window start
	Frame int64            `json:"f"`
	HLife int32            `json:"hl"` // hero life, raw 24.8
	HMax  int32            `json:"hm"`
	HX    int              `json:"hx"`
	HY    int              `json:"hy"`
	HMode int              `json:"hmode"`
	Poi   int              `json:"ps"`           // poison state on the hero: 1/0, -1 unknown
	Stats map[string]int32 `json:"st,omitempty"` // raw values of the stats of interest (game.exe only)
	NB    int              `json:"nb"`           // alive monsters other than her within nearRadius subtiles of the hero
	Andy  *Andy            `json:"a"`
	Miss  []Missile        `json:"ms,omitempty"`
}

// Header opens a window file.
type Header struct {
	K       string `json:"k"`      // "h"
	Engine  string `json:"engine"` // game | d2d
	Window  string `json:"window"`
	Frames  int    `json:"frames"`
	Char    string `json:"char,omitempty"`
	Seed    int64  `json:"seed,omitempty"`
	Started string `json:"started"`
	Binary  string `json:"binary,omitempty"`
	Setup   string `json:"setup,omitempty"` // free text: the declared setup writes, run id, writes after start
	Spot    string `json:"spot,omitempty"`  // hero spot and distance to her spawn
	Frame   string `json:"frame_source"`    // how Frame was read
	Acts    string `json:"acts,omitempty"`
}

// Action is a hero action taken at a frame (a belt key press).
type Action struct {
	K     string `json:"k"` // "a"
	Frame int64  `json:"f"`
	WallM int64  `json:"w"`
	Do    string `json:"do"`
	Err   string `json:"err,omitempty"`
}

// Footer closes a window file.
type Footer struct {
	K          string  `json:"k"`      // "e"
	Frames     int64   `json:"frames"` // last frame minus first frame
	WallS      float64 `json:"wall_s"`
	FPS        float64 `json:"fps"` // frames per wall second (game.exe: the VOID test; d2d lockstep: informational)
	Samples    int     `json:"samples"`
	Missed     int     `json:"missed"`    // frame numbers skipped between consecutive samples
	AndyLost   int     `json:"andy_lost"` // samples where she was not found
	NearMax    int     `json:"near_max"`  // most other monsters near the hero in one sample
	HeroDied   bool    `json:"hero_died"`
	Void       bool    `json:"void"`
	VoidReason string  `json:"void_reason,omitempty"`
}

// Writer writes JSONL lines.
type Writer struct {
	w   *bufio.Writer
	err error
}

func NewWriter(w io.Writer) *Writer { return &Writer{w: bufio.NewWriterSize(w, 1<<16)} }

// Put writes one record.
func (w *Writer) Put(v any) {
	if w.err != nil {
		return
	}
	b, err := json.Marshal(v)
	if err != nil {
		w.err = err
		return
	}
	if _, err = w.w.Write(append(b, '\n')); err != nil {
		w.err = err
	}
}

// Close flushes and returns the first error.
func (w *Writer) Close() error {
	if err := w.w.Flush(); w.err == nil {
		w.err = err
	}
	return w.err
}

func ms(d time.Duration) int64 { return d.Milliseconds() }
