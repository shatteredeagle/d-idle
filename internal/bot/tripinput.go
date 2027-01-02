package bot

import (
	"sync"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/resource"
)

// Card dtlog-trip: the inputs of the trip verdict ride on the existing `town trip` line as `input=<json>` and `tune=<hash>`
// (resource.TripRecord). The verdict and the kit read are remembered where they are made and written when the trip starts,
// so no decision is asked twice for the log. Logging only: nothing here is read by a decision.

// tripSeamFresh is how old a remembered verdict or kit read may be and still belong to the trip that starts now (the chore
// check runs the verdict in the same tick as the trip start).
const tripSeamFresh = 5 * time.Second

type tripRecorder struct {
	mu      sync.Mutex
	in      resource.Input
	verdict resource.TripVerd
	inAt    time.Time
	kit     resource.TripKit
	kitAt   time.Time
}

func (r *Runner) noteTripVerdict(in resource.Input, t resource.Trip) {
	now := r.e.Clock.Now()
	r.tripRec.mu.Lock()
	r.tripRec.in, r.tripRec.verdict, r.tripRec.inAt = in, resource.VerdictOf(t), now
	r.tripRec.mu.Unlock()
}

func (r *Runner) noteTripKit(k kit) {
	now := r.e.Clock.Now()
	r.tripRec.mu.Lock()
	r.tripRec.kit = resource.TripKit{TP: k.TP, HP: k.HP, MP: k.MP, MinHP: k.minHP, MinMP: k.minMP, Ammo: k.Ammo, AmmoGold: k.AmmoGold, NoHP: k.noHP}
	r.tripRec.kitAt = now
	r.tripRec.mu.Unlock()
}

// tripRecord is the record of a starting trip: the remembered verdict input and kit read when fresh, the gold bases and the
// latch states read now.
func (r *Runner) tripRecord(s *d2.Snapshot) resource.TripRecord {
	now := r.e.Clock.Now()
	var rec resource.TripRecord
	r.tripRec.mu.Lock()
	if now.Sub(r.tripRec.inAt) <= tripSeamFresh && !r.tripRec.inAt.IsZero() {
		rec.In, rec.Verdict = r.tripRec.in, r.tripRec.verdict
	}
	if now.Sub(r.tripRec.kitAt) <= tripSeamFresh && !r.tripRec.kitAt.IsZero() {
		rec.Kit = r.tripRec.kit
	}
	r.tripRec.mu.Unlock()
	p := s.Player
	rec.Basis = resource.TripBasis{Pack: p.Gold, Stash: p.StashGold, Policy: rec.In.Gold, LastTrip: rec.In.LastTripGold}
	r.obMu.Lock()
	rec.Latch = resource.TripLatch{Town: r.ob.townLatch, TownGold: r.ob.townLatchGold, Poor: r.ob.poor, IdleTrips: r.ob.idleTrips,
		TripsRecent: len(r.ob.tripTimes), RecKitTrips: r.ob.recKitTrips, KitTrips: r.ob.kitTrips}
	r.obMu.Unlock()
	rec.Latch.Recovering = r.recoveryActive()
	rec.Latch.BeltTrigger = r.beltTrigger(s)
	return rec
}

// tripInputKV is the `input` and `tune` attributes of the `town trip` line.
func (r *Runner) tripInputKV(s *d2.Snapshot) []any {
	return []any{"input", resource.EncodeTripRecord(r.tripRecord(s)), "tune", resource.TuningHash(r.snapTuning(s))}
}

// tripHealKV is the whole attribute list of the in-town `town trip` line (reason "heal below the resume line", goal.go
// choresStep): its old attributes plus input and tune. Fields the verdict path does not read in town stay zero-stripped.
func (r *Runner) tripHealKV(s *d2.Snapshot, reason string) []any {
	return append([]any{"reason", reason, "life", s.Player.LifePct(), "resumeLine", r.resumeLifePct(), "emergency", false, "inTown", true}, r.tripInputKV(s)...)
}
