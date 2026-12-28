package quest

import "testing"

// Card killwords (ADR 0046 item 4): Duriel, Mephisto and Diablo have kill words like Andariel's. U: none was read against a
// character that killed the boss; the test pins the quest ids and the Done-or-pending rule on synthetic words.
func TestBossKillWordsOfTheOtherActBosses(t *testing.T) {
	for boss, id := range map[string]string{"duriel": "seven_tombs", "mephisto": "guardian", "diablo": "terrors_end"} {
		if BossQuest(boss) != id {
			t.Errorf("BossQuest(%s) = %q, want %q", boss, BossQuest(boss), id)
		}
		for diff := 0; diff <= 2; diff++ {
			ms := &MapSource{Ev: EvSave}
			r := NewReader(ms)
			if st, err := BossDead(r, boss, diff); err != nil || st.Dead {
				t.Errorf("%s diff %d no word: %+v %v", boss, diff, st, err)
			}
			ms.Set(diff, id, 0x0001) // Done
			if st, err := BossDead(NewReader(ms), boss, diff); err != nil || !st.Dead || st.Evidence != EvSave {
				t.Errorf("%s diff %d done: %+v %v", boss, diff, st, err)
			}
			other := (diff + 1) % 3
			if st, _ := BossDead(NewReader(ms), boss, other); st.Dead {
				t.Errorf("%s: difficulty %d leaked into %d", boss, diff, other)
			}
		}
		if _, err := BossDead(NewReader(&MapSource{}), boss, 3); err == nil {
			t.Errorf("%s: difficulty 3 accepted", boss)
		}
	}
	if BossQuest("izual") != "" {
		t.Error("izual has no kill word")
	}
}
