package resource

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
)

// Card dtlog-trip: the `town trip` line carries the inputs of the trip verdict as one `input` attribute, so a verdict can be
// replayed from the log. Logging only: nothing here is read by a decision.

// TripRecord is what the trip seam read: the resource input TownTripTrigger saw, its verdict, the kit read, the gold
// bases and the latch states. Fields that were not read for this trip (no tripVerdict ran, no kit read) stay zero and
// drop out of the encoding.
type TripRecord struct {
	In      Input     `json:"in"`
	Verdict TripVerd  `json:"verdict"`
	Kit     TripKit   `json:"kit"`
	Basis   TripBasis `json:"basis"`
	Latch   TripLatch `json:"latch"`
}

// TripVerd is the Trip result as logged (Method by name, so the log does not depend on the enum order).
type TripVerd struct {
	Go     bool   `json:"go,omitempty"`
	Futile bool   `json:"futile,omitempty"`
	Method string `json:"method,omitempty"`
	Reason string `json:"reason,omitempty"`
}

// VerdictOf is the log form of a Trip.
func VerdictOf(t Trip) TripVerd {
	v := TripVerd{Go: t.Go, Futile: t.Futile, Reason: t.Reason}
	if t.Method != NoTrip {
		v.Method = t.Method.String()
	}
	return v
}

// TripKit is the minimum-kit read of the kit gate (KITGATELEVEL), with its minimums.
type TripKit struct {
	TP       bool `json:"tp,omitempty"`
	HP       int  `json:"hp,omitempty"`
	MP       int  `json:"mp,omitempty"`
	MinHP    int  `json:"minHP,omitempty"`
	MinMP    int  `json:"minMP,omitempty"`
	Ammo     bool `json:"ammo,omitempty"`
	AmmoGold int  `json:"ammoGold,omitempty"`
	NoHP     bool `json:"noHP,omitempty"`
}

// TripBasis are the gold bases of one moment: the pack purse, the stash, the purse the policy sees (pack plus stash while no
// healing potion is carried), and the gold the last trip ended with.
type TripBasis struct {
	Pack     int `json:"pack,omitempty"`
	Stash    int `json:"stash,omitempty"`
	Policy   int `json:"policy,omitempty"`
	LastTrip int `json:"lastTrip"` // -1 = none yet, so not omitted
}

// TripLatch are the latch and back-off states the trip reasons read.
type TripLatch struct {
	Town        bool `json:"town,omitempty"` // the in-town/field hold after a futile visit
	TownGold    int  `json:"townGold,omitempty"`
	Recovering  bool `json:"recovering,omitempty"`
	Poor        bool `json:"poor,omitempty"`
	IdleTrips   int  `json:"idle,omitempty"`
	TripsRecent int  `json:"recent,omitempty"`
	RecKitTrips int  `json:"recKit,omitempty"`
	KitTrips    int  `json:"kit,omitempty"`
	BeltTrigger bool `json:"beltTrigger,omitempty"`
}

// EncodeTripRecord is the `input` attribute: compact JSON without zero values.
func EncodeTripRecord(r TripRecord) string {
	b, err := json.Marshal(r)
	if err != nil {
		return "!" + err.Error()
	}
	var v any
	if json.Unmarshal(b, &v) != nil {
		return string(b)
	}
	b, _ = json.Marshal(stripZero(v))
	return string(b)
}

// DecodeTripRecord parses an `input` attribute back.
func DecodeTripRecord(s string) (TripRecord, error) {
	var r TripRecord
	err := json.Unmarshal([]byte(s), &r)
	return r, err
}

// TuningHash is a short stable hash of the tuning, to tell which knob set a trip line was made under.
func TuningHash(t Tuning) string {
	b, _ := json.Marshal(t)
	h := fnv.New64a()
	h.Write(b)
	return fmt.Sprintf("%012x", h.Sum64()&0xffffffffffff)
}

// stripZero drops zero values from decoded JSON (a missing key decodes back to zero). Array slots stay, emptied to {}.
func stripZero(v any) any {
	switch x := v.(type) {
	case map[string]any:
		for k, e := range x {
			e = stripZero(e)
			if isZeroJSON(e) {
				delete(x, k)
			} else {
				x[k] = e
			}
		}
		return x
	case []any:
		for i := range x {
			x[i] = stripZero(x[i])
		}
	}
	return v
}

func isZeroJSON(v any) bool {
	switch x := v.(type) {
	case bool:
		return !x
	case float64:
		return x == 0
	case string:
		return x == ""
	case map[string]any:
		return len(x) == 0
	}
	return false
}
