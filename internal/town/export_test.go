package town

import "d2lod-bot/internal/d2"

// ExcursionForTest is the supply profile the stage 4 pickup reads ("" before any visit or for the field profile).
func (t *Town) ExcursionForTest() string {
	if p := t.excursion.Load(); p != nil {
		return *p
	}
	return ""
}

// RepairHoldForTest is the gold the shop leaves for a due repair.
func (t *Town) RepairHoldForTest(s *d2.Snapshot) int { return t.repairHold(s) }

// UnrepairableForTest counts the worn items the smith is believed to refuse.
func (t *Town) UnrepairableForTest() int { return len(t.unrepairable) }

// SetRepairPaidForTest sets what the last confirmed Repair All took (the sim's smith is free).
func (t *Town) SetRepairPaidForTest(n int) { t.repairFail.paid = n }
