package plandata

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Imbue slot weights per class (card imbueslot): PickImbue multiplies the gain of an imbued rare over the worn item by the
// weight of the slot, because the leveler scores a rare the same in every slot and the weakest worn slot (Chain Boots)
// would otherwise win. U: the weights are a judgement (a player imbues the weapon or the body armor), not measured.

// SlotNames are the slot keys of a weight row.
var SlotNames = []string{"weapon", "torso", "head", "shield", "gloves", "boots", "belt", "ring", "amulet"}

// ImbueSlotTable is the file imbue-slots.json.
type ImbueSlotTable struct {
	Version int                           `json:"version"`
	Source  string                        `json:"source"`
	Classes map[string]map[string]float64 `json:"classes"`
}

// ParseImbueSlots decodes and checks a table; an unknown field, slot or a weight <= 0 is an error naming it.
func ParseImbueSlots(data []byte) (*ImbueSlotTable, error) {
	var t ImbueSlotTable
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&t); err != nil {
		return nil, fmt.Errorf("plandata: imbue slots: %w", err)
	}
	if t.Version != 1 || len(t.Classes) == 0 {
		return nil, fmt.Errorf("plandata: imbue slots: version %d with %d classes", t.Version, len(t.Classes))
	}
	known := map[string]bool{}
	for _, s := range SlotNames {
		known[s] = true
	}
	for class, row := range t.Classes {
		for slot, w := range row {
			if !known[slot] || w <= 0 {
				return nil, fmt.Errorf("plandata: imbue slots: class %q: bad slot %q weight %v", class, slot, w)
			}
		}
	}
	return &t, nil
}

// ImbueSlotWeights returns the slot weights of a class. A class (or slot) without a row has no entry: the caller
// weighs it 1, today's behaviour. The returned map is nil only on a broken embedded table, which is an error.
func ImbueSlotWeights(class string) (map[string]float64, error) {
	data, err := FS.ReadFile("imbue-slots.json")
	if err != nil {
		return nil, err
	}
	t, err := ParseImbueSlots(data)
	if err != nil {
		return nil, err
	}
	return t.Classes[class], nil
}
