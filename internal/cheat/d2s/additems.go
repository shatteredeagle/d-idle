package d2s

import (
	"errors"
	"fmt"
)

// SimpleItem is a compact (14 byte) item to add to the pack: a rune, gem, potion, the Horadric Cube. Col and Row
// are the pack cell, Pane the container (1 = inventory, 4 = cube, 5 = stash).
//
// Layout follows the private d2d fork's writer (write_item, simple branch); item codes are plain 8 bit characters
// in a version 0x60 save. Whether the real game loads it is checked live: docs/probes/ladder-live-2026-11-29.md.
type SimpleItem struct {
	Code           string
	Sockets        int // > 0: a normal quality long sword (durability 44) with that many empty sockets instead of a simple item
	Col, Row, Pane int
}

type bitW struct {
	b   []byte
	pos int
}

func (w *bitW) put(v uint32, n int) {
	for i := 0; i < n; i++ {
		if w.pos%8 == 0 {
			w.b = append(w.b, 0)
		}
		if v>>uint(i)&1 != 0 {
			w.b[w.pos/8] |= 1 << uint(w.pos%8)
		}
		w.pos++
	}
}

type bitR struct {
	b   []byte
	pos int
}

func (r *bitR) get(n int) uint32 {
	var v uint32
	for i := 0; i < n; i++ {
		if r.pos/8 < len(r.b) && r.b[r.pos/8]>>uint(r.pos%8)&1 != 0 {
			v |= 1 << uint(i)
		}
		r.pos++
	}
	return v
}

// EncodeSimple builds one simple item with the given item version (the 10 bit field every item of the file carries).
func EncodeSimple(it SimpleItem, version int) ([]byte, error) {
	if len(it.Code) != 3 && len(it.Code) != 4 {
		return nil, fmt.Errorf("d2s: item code %q", it.Code)
	}
	w := &bitW{}
	w.put(0x4d4a, 16) // "JM"
	// flags: identified (4), simple (21), bit 23 set on every item of a real save
	w.put(1<<4|1<<21|1<<23, 32)
	w.put(uint32(version), 10)
	w.put(0, 3) // location: stored
	w.put(0, 4) // equipped slot
	w.put(uint32(it.Col), 4)
	w.put(uint32(it.Row), 4)
	w.put(uint32(it.Pane), 3)
	for i := 0; i < 4; i++ {
		c := byte(' ')
		if i < len(it.Code) {
			c = it.Code[i]
		}
		w.put(uint32(c), 8)
	}
	w.put(0, 1) // no realm data block (version > 86)
	return w.b, nil
}

// AddSimpleItems inserts simple items at the start of the character's item list (the list order does not matter to
// the game) and bumps the count. The item version is copied from the first item already in the list. Game stopped.
func (f *File) AddSimpleItems(items []SimpleItem) error {
	sec := f.ItemSection()
	if len(sec) < 4 || sec[0] != 'J' || sec[1] != 'M' {
		return errors.New("d2s: no item list header")
	}
	count := int(sec[2]) | int(sec[3])<<8
	if count == 0 {
		return errors.New("d2s: empty item list, no item version to copy")
	}
	r := &bitR{b: sec[4:]}
	r.get(16 + 32)
	ver := int(r.get(10))
	var add []byte
	for _, it := range items {
		var b []byte
		var err error
		if it.Sockets > 0 {
			b = EncodeSocketedNormal(it, ver, 10, 44, it.Sockets, 0x4c41444c)
		} else {
			b, err = EncodeSimple(it, ver)
		}
		if err != nil {
			return err
		}
		add = append(add, b...)
	}
	n := count + len(items)
	out := append([]byte{'J', 'M', byte(n), byte(n >> 8)}, add...)
	out = append(out, sec[4:]...)
	f.tail = append(f.tail[:32:32], out...)
	return nil
}

// EncodeSocketedNormal builds a normal quality, non-magical weapon (no defence, no quantity) with the given number of
// empty sockets, the shape the live check needs for a runeword base. Field order follows the fork's writer.
func EncodeSocketedNormal(it SimpleItem, version, ilvl, maxDur, sockets int, uid uint32) []byte {
	w := &bitW{}
	w.put(0x4d4a, 16)
	flags := uint32(1<<4 | 1<<23) // identified; not simple
	if sockets > 0 {
		flags |= 1 << 11
	}
	w.put(flags, 32)
	w.put(uint32(version), 10)
	w.put(0, 3)
	w.put(0, 4)
	w.put(uint32(it.Col), 4)
	w.put(uint32(it.Row), 4)
	w.put(uint32(it.Pane), 3)
	for i := 0; i < 4; i++ {
		c := byte(' ')
		if i < len(it.Code) {
			c = it.Code[i]
		}
		w.put(uint32(c), 8)
	}
	w.put(0, 3) // socketed items
	w.put(uid, 32)
	w.put(uint32(ilvl), 7)
	w.put(2, 4) // normal
	w.put(0, 1) // no picture
	w.put(0, 1) // no class affix
	w.put(0, 1) // the bit after the quality part
	w.put(uint32(maxDur), 8)
	w.put(uint32(maxDur), 8)
	w.put(0, 1)
	if sockets > 0 {
		w.put(uint32(sockets), 4)
	}
	w.put(0x1ff, 9) // end of the property list
	return w.b
}
