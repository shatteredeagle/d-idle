package scenario

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"d2lod-bot/internal/cheat/d2s"
)

// fakeSave is a hand-written v96 save (no game, no real save): header, stat block, skills, item section stub. Offsets are
// the d2s package's: class 0x28, level 0x2B, difficulty bytes 0xa8, quest block "Woo!" at 0x14f, "WS" 0x279, "w4" 0x2ca.
func fakeSave(class byte, name string) []byte {
	h := make([]byte, 0x2FD)
	copy(h, []byte{0x55, 0xAA, 0x55, 0xAA})
	binary.LittleEndian.PutUint32(h[4:], 96)
	copy(h[0x14:], name)
	h[0x24] = 0x20
	h[0x28] = class
	h[0x2B] = 60
	h[0xA8] = 0x80 // Normal active, Act I
	copy(h[0x14F:], "Woo!")
	copy(h[0x279:], "WS")
	copy(h[0x2CA:], "w4")
	b := append(h, 'g', 'f', 0xFF, 0x01)
	b = append(b, 'i', 'f')
	b = append(b, make([]byte, 30)...)
	b = append(b, 'J', 'M', 0, 0)
	binary.LittleEndian.PutUint32(b[8:], uint32(len(b)))
	binary.LittleEndian.PutUint32(b[0xC:], d2s.Checksum(b))
	return b
}

func word(b []byte, d, rec int) uint16 { return binary.LittleEndian.Uint16(b[0x14F+10+d*96+rec*2:]) }

func ptr(n int) *int { return &n }

// The Baal restart state, per difficulty and class, read back with raw offsets (not the d2s accessors that wrote it):
// progression 0x25 = 5 x (d+1), difficulty byte 0xa8+d = 0x80|act, Eve word (record 40) = 0x2001 as game.exe writes it.
func TestSaveEditBaalState(t *testing.T) {
	for _, class := range []byte{1, 3} { // Sorceress, Paladin
		for d, name := range []string{"normal", "nightmare", "hell"} {
			in := fakeSave(class, "Faith")
			orig := slices.Clone(in)
			out, err := ApplySaveEdit(in, SaveEdit{Progression: ptr(5 * (d + 1)), Difficulty: name, Act: 4,
				Quests: []SaveQuest{{Difficulty: name, Record: 40, Word: 0x2001}}})
			if err != nil {
				t.Fatalf("class %d %s: %v", class, name, err)
			}
			if !bytes.Equal(in, orig) {
				t.Errorf("class %d %s: the input slice was modified", class, name)
			}
			if out[0x25] != byte(5*(d+1)) {
				t.Errorf("class %d %s: progression %d", class, name, out[0x25])
			}
			for i := 0; i < 3; i++ {
				want := byte(0)
				if i == d {
					want = 0x84
				}
				if out[0xA8+i] != want {
					t.Errorf("class %d %s: difficulty byte %d = %#x, want %#x", class, name, i, out[0xA8+i], want)
				}
			}
			if w := word(out, d, 40); w != 0x2001 {
				t.Errorf("class %d %s: word 40 = %#x", class, name, w)
			}
			if out[0x28] != class || out[0x2B] != 60 {
				t.Errorf("class %d %s: class or level changed", class, name)
			}
			if _, err := d2s.Parse(out); err != nil { // size and checksum recomputed
				t.Errorf("class %d %s: edited save does not parse: %v", class, name, err)
			}
			// nothing else moved: only 0x25, 0xa8.., one word and the checksum differ
			var diff []int
			for i := range out {
				if i >= 0xC && i < 0x10 {
					continue
				}
				if out[i] != orig[i] {
					diff = append(diff, i)
				}
			}
			for _, i := range diff {
				ok := i == 0x25 || (i >= 0xA8 && i < 0xAB) || (i >= 0x14F+10+d*96+80 && i < 0x14F+10+d*96+82)
				if !ok {
					t.Errorf("class %d %s: unexpected byte %#x changed", class, name, i)
				}
			}
		}
	}
}

func TestSaveEditRefusals(t *testing.T) {
	bad := map[string]SaveEdit{
		"empty":            {},
		"progression":      {Progression: ptr(300)},
		"act no diff":      {Act: 2},
		"unknown diff":     {Difficulty: "inferno"},
		"act range":        {Difficulty: "hell", Act: 5},
		"record range":     {Quests: []SaveQuest{{Difficulty: "normal", Record: 48}}},
		"quest diff":       {Quests: []SaveQuest{{Difficulty: "", Record: 1}}},
		"duplicate record": {Quests: []SaveQuest{{Difficulty: "hell", Record: 3, Word: 1}, {Difficulty: "hell", Record: 3, Word: 2}}},
	}
	for name, e := range bad {
		if _, err := ApplySaveEdit(fakeSave(1, "Faith"), e); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
	if _, err := ApplySaveEdit([]byte("not a save"), SaveEdit{Progression: ptr(5)}); err == nil {
		t.Error("garbage input: want an error")
	}
}

// pre.save_edit is a SETUP write: the setup carries it with a reason, tags the run CHEATED and save-edit, and writes no memory verb.
func TestSaveEditSetupIsCheated(t *testing.T) {
	for _, class := range []string{"Paladin", "Sorceress"} {
		s := Scenario{ID: "x.baal-restart", Kind: KindBehaviour, Pre: Pre{HeroProfile: HeroBanked,
			SaveEdit: &SaveEdit{Progression: ptr(5), Quests: []SaveQuest{{Difficulty: "normal", Record: 40, Word: 0x2001}}}}}
		su, err := BuildSetup(s, class, 7)
		if err != nil {
			t.Fatal(err)
		}
		if su.SaveEdit == nil || !strings.Contains(su.SaveEditReason, "SETUP") || !strings.Contains(su.SaveEditReason, "x.baal-restart") {
			t.Errorf("%s: edit %v reason %q", class, su.SaveEdit, su.SaveEditReason)
		}
		if len(su.Verbs) != 0 {
			t.Errorf("%s: the save edit must not become a game verb: %v", class, su.Verbs)
		}
		if !slices.Contains(su.Tags, "CHEATED") {
			t.Errorf("%s: tags %v lack CHEATED", class, su.Tags)
		}
	}
}

func TestSaveEditValidateRules(t *testing.T) {
	base := func() Scenario {
		return Scenario{ID: "x.se", Kind: KindBehaviour, Pre: Pre{HeroProfile: HeroBanked, SaveEdit: &SaveEdit{Progression: ptr(5)}}}
	}
	s := base()
	if err := s.validateSaveEdit(); err != nil {
		t.Errorf("a plain edit must pass the save_edit rules: %v", err)
	}
	s = base()
	s.Pre.Start, s.Pre.Area = StartField, 2
	if err := s.validateSaveEdit(); err == nil || !strings.Contains(err.Error(), "save_edit") {
		t.Errorf("field start: %v", err)
	}
	s = base()
	s.Pre.SaveEdit = &SaveEdit{}
	if err := s.validateSaveEdit(); err == nil || !strings.Contains(err.Error(), "save_edit") {
		t.Errorf("empty edit: %v", err)
	}
	s = base()
	s.Pre.FromSave = "sorc-earned-before-andariel-2730"
	if err := s.validateFromSave(); err == nil || !strings.Contains(err.Error(), "save_edit") {
		t.Errorf("from_save with a save edit: %v", err)
	}
}

// The exact snippet the drill row uses must decode under the loader's strict mode.
func TestSaveEditRowSnippet(t *testing.T) {
	const snippet = `{"hero_profile":"banked","start":"town","level":60,"gold":20000,
	 "save_edit":{"progression":5,"difficulty":"normal","act":4,"quests":[{"difficulty":"normal","record":40,"word":8193}]}}`
	var p Pre
	dec := json.NewDecoder(strings.NewReader(snippet))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		t.Fatal(err)
	}
	if p.SaveEdit == nil || *p.SaveEdit.Progression != 5 || p.SaveEdit.Quests[0].Word != 0x2001 || p.SaveEdit.Act != 4 {
		t.Fatalf("decoded %+v", p.SaveEdit)
	}
	if err := p.SaveEdit.Validate(); err != nil {
		t.Fatal(err)
	}
}
