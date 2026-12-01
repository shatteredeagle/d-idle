package combat

import "d2lod-bot/internal/d2"

// MinionRow is one summon as the engine read reports it (fork `debug minions`; the d2dctl row, reduced to what the census
// needs). Skill is the Skills.txt id that made it.
type MinionRow struct {
	Skill int
	Name  string
}

// census is the minion count the Necromancer rules use. With a reader wired it comes from
// the engine read, mapped to kinds by the profile's own summon and golem names (data, no skill literal); a failed read, an
// unknown skill falls back to the snapshot census.
func (f *Fighter) census(snap *d2.Snapshot) Minions {
	fallback := CountMinions(snap, f.cat)
	if f.MinionRead == nil || snap == nil || snap.Player == nil {
		return fallback
	}
	nd := f.profileFor(snap.Player).Necro
	if nd == nil {
		return fallback
	}
	rows, err := f.MinionRead()
	if err != nil {
		f.noteReadFail(err)
		return fallback
	}
	kind := map[int]string{}
	for _, g := range nd.Golems {
		if s := f.cat.SkillByName(g); s != nil {
			kind[s.ID] = "golem"
		}
	}
	for _, r := range nd.Summons {
		if s := f.cat.SkillByName(r.Name); s != nil {
			kind[s.ID] = r.Kind
		}
	}
	var m Minions
	for _, r := range rows {
		switch kind[r.Skill] {
		case "golem":
			m.Golems++
		case "skeleton":
			m.Skeletons++
		case "mage":
			m.Mages++
		default:
			m.Other++
		}
	}
	f.noteCensusDiff(m, fallback)
	return m
}

// noteReadFail logs the first failure of the engine read (and each new message), so a census that silently falls back
// to the snapshot is visible in the log.
func (f *Fighter) noteReadFail(err error) {
	if err.Error() == f.readFail {
		return
	}
	f.readFail = err.Error()
	f.log().Warn("combat minion read failed, snapshot census used", "err", err)
}
