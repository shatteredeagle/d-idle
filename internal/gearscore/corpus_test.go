package gearscore

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"
)

// The fixed item-pair corpus (testdata/corpus.json, card gscorpus) and the agreement report. The label of a pair is the
// piece SoloLeveling's tierscore() prefers, hand-computed from DynamicTiers.js (the lines are in each pair's note);
// the file says how. The report scores every pair with any scorer and prints, per shipped sololeveling_* build, how
// often it picks the same piece. The agreement threshold is reported, not enforced (owner target about 90 percent,
// decision 2026-12-23); only a malformed corpus fails a test.

const (
	// Equip margin of internal/leveler/score.go (marginFactor, marginFlat): a pair is decisive when the reference
	// winner beats the loser by this factor plus this flat amount.
	margin     = 1.10
	marginFlat = 1.0
)

type kindSpec struct {
	Caster        bool     `json:"caster"`
	Classes       []string `json:"classes"`
	ExceptClasses []string `json:"exceptClasses"`
}

// Pair is one corpus row. Hero.Class and Hero.Build are filled per build when the corpus is expanded.
type Pair struct {
	ID       string   `json:"id"`
	Kind     string   `json:"kind"`
	Slot     string   `json:"slot"`
	Hero     Hero     `json:"hero"`
	Replaced *Item    `json:"replaced"`
	A, B     Item     `json:"-"`
	RawA     Item     `json:"a"`
	RawB     Item     `json:"b"`
	RefA     *float64 `json:"refA"`
	RefB     *float64 `json:"refB"`
	Tag      string   `json:"tag"` // "V" hand-computed, "U" depends on an unmapped term
	Unmapped string   `json:"unmapped"`
	Note     string   `json:"note"`
}

type Corpus struct {
	Kinds map[string]kindSpec `json:"kinds"`
	Pairs []Pair              `json:"pairs"`
}

// PairScorer returns the scores of both pieces of a pair for the pair's hero.
type PairScorer func(p Pair) (a, b float64, err error)

// ItemScorer lifts a per-item scorer (the signature of Weights.Score without the result struct) to a PairScorer.
func ItemScorer(f func(it Item, h Hero, replaced *Item) (float64, error)) PairScorer {
	return func(p Pair) (float64, float64, error) {
		a, err := f(p.RawA, p.Hero, p.Replaced)
		if err != nil {
			return 0, 0, err
		}
		b, err := f(p.RawB, p.Hero, p.Replaced)
		return a, b, err
	}
}

// RefScorer is the reference itself: the hand-computed SoloLeveling values of the corpus.
func RefScorer(p Pair) (float64, float64, error) {
	if p.RefA == nil || p.RefB == nil {
		return 0, 0, fmt.Errorf("pair %s has no reference values", p.ID)
	}
	return *p.RefA, *p.RefB, nil
}

func loadCorpus(path string) (*Corpus, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var c Corpus
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for i := range c.Pairs {
		p := &c.Pairs[i]
		bad := func(f string, a ...any) error { return fmt.Errorf("corpus pair %q: %s", p.ID, fmt.Sprintf(f, a...)) }
		if p.ID == "" || seen[p.ID] {
			return nil, bad("empty or duplicate id")
		}
		seen[p.ID] = true
		if _, ok := c.Kinds[p.Kind]; !ok {
			return nil, bad("unknown kind %q", p.Kind)
		}
		if !slots[p.Slot] || p.RawA.Slot != p.Slot || p.RawB.Slot != p.Slot || (p.Replaced != nil && p.Replaced.Slot != p.Slot) {
			return nil, bad("slot %q must be a scored slot and match both pieces and the replaced one", p.Slot)
		}
		switch p.Tag {
		case "V":
			if p.RefA == nil || p.RefB == nil || !strings.Contains(p.Note, "DT:") {
				return nil, bad("tag V needs refA, refB and a note citing DT:<line>")
			}
		case "U":
			if p.Unmapped == "" || p.RefA != nil || p.RefB != nil {
				return nil, bad("tag U needs an unmapped reason and no reference values")
			}
		default:
			return nil, bad("tag %q is neither V nor U", p.Tag)
		}
	}
	return &c, nil
}

// kindOf is the one corpus kind that applies to a build; zero or several is a corpus error naming the build.
func (c *Corpus) kindOf(id string, bl buildRow) (string, error) {
	var hit []string
	for k, s := range c.Kinds {
		if s.Caster != bl.Caster {
			continue
		}
		if len(s.Classes) > 0 && !contains(s.Classes, bl.Class) || contains(s.ExceptClasses, bl.Class) {
			continue
		}
		hit = append(hit, k)
	}
	if len(hit) != 1 {
		return "", fmt.Errorf("corpus: build %q (class %s caster %v) matches kinds %v, want exactly one", id, bl.Class, bl.Caster, hit)
	}
	return hit[0], nil
}

func contains(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

// BuildReport is the agreement of one scorer on one build.
type BuildReport struct {
	Build         string
	Pairs         int // pairs of the build's kind
	Excluded      int // tag U (unmapped terms)
	Indecisive    int // reference margin not above the equip margin
	Decisive      int
	Agree         int
	Disagreements []string
}

func (r BuildReport) Percent() float64 {
	if r.Decisive == 0 {
		return 0
	}
	return 100 * float64(r.Agree) / float64(r.Decisive)
}

// Agreement scores every pair of every shipped build with sc. Unknown build or scorer error is returned.
func (c *Corpus) Agreement(w *Weights, sc PairScorer) ([]BuildReport, error) {
	ids := make([]string, 0, len(w.Builds))
	for id := range w.Builds {
		// our own tables carry explicit weights rows mapped to the class kind (card gssrcfixbot): not SoloLeveling builds,
		// so they are not part of the agreement with SoloLeveling.
		if strings.HasPrefix(id, "sololeveling_") {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	var out []BuildReport
	for _, id := range ids {
		bl := w.Builds[id]
		kind, err := c.kindOf(id, bl)
		if err != nil {
			return nil, err
		}
		rep := BuildReport{Build: id}
		for _, p := range c.Pairs {
			if p.Kind != kind {
				continue
			}
			rep.Pairs++
			if p.Tag == "U" {
				rep.Excluded++
				continue
			}
			p.Hero.Class, p.Hero.Build = bl.Class, id
			ra, rb := *p.RefA, *p.RefB
			hi, lo := max(ra, rb), min(ra, rb)
			if hi <= lo*margin+marginFlat {
				rep.Indecisive++
				continue
			}
			rep.Decisive++
			a, b, err := sc(p)
			if err != nil {
				return nil, fmt.Errorf("build %s pair %s: %w", id, p.ID, err)
			}
			want := "a"
			if rb > ra {
				want = "b"
			}
			got := "tie"
			if a > b {
				got = "a"
			} else if b > a {
				got = "b"
			}
			if got == want {
				rep.Agree++
			} else {
				rep.Disagreements = append(rep.Disagreements, fmt.Sprintf("%s: reference %.2f vs %.2f picks %s, scorer %.2f vs %.2f picks %s", p.ID, ra, rb, want, a, b, got))
			}
		}
		out = append(out, rep)
	}
	return out, nil
}

func formatReport(rs []BuildReport) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "%-38s %5s %8s %10s %9s %6s %7s\n", "build", "pairs", "excluded", "indecisive", "decisive", "agree", "percent")
	var tot BuildReport
	for _, r := range rs {
		fmt.Fprintf(&sb, "%-38s %5d %8d %10d %9d %6d %6.1f%%\n", r.Build, r.Pairs, r.Excluded, r.Indecisive, r.Decisive, r.Agree, r.Percent())
		tot.Pairs, tot.Excluded, tot.Indecisive, tot.Decisive, tot.Agree = tot.Pairs+r.Pairs, tot.Excluded+r.Excluded, tot.Indecisive+r.Indecisive, tot.Decisive+r.Decisive, tot.Agree+r.Agree
	}
	fmt.Fprintf(&sb, "%-38s %5d %8d %10d %9d %6d %6.1f%%\n", "all builds", tot.Pairs, tot.Excluded, tot.Indecisive, tot.Decisive, tot.Agree, tot.Percent())
	return sb.String()
}

func corpus(t *testing.T) *Corpus {
	t.Helper()
	c, err := loadCorpus("testdata/corpus.json")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestCorpusWellFormed(t *testing.T) {
	c := corpus(t)
	w := load(t)
	// every shipped build resolves to exactly one kind, and each kind covers every slot the weights score
	byKind := map[string]map[string]bool{}
	for _, p := range c.Pairs {
		if p.Tag == "V" {
			if byKind[p.Kind] == nil {
				byKind[p.Kind] = map[string]bool{}
			}
			byKind[p.Kind][p.Slot] = true
		}
	}
	for id, bl := range w.Builds {
		k, err := c.kindOf(id, bl)
		if err != nil {
			t.Fatal(err)
		}
		for s := range slots {
			if !byKind[k][s] {
				t.Errorf("build %s (kind %s) has no hand-computed pair for slot %s", id, k, s)
			}
		}
	}
}

func TestCorpusReferenceAgreesWithItself(t *testing.T) {
	c := corpus(t)
	rs, err := c.Agreement(load(t), RefScorer)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rs {
		if r.Decisive == 0 || r.Percent() != 100 {
			t.Errorf("%s: reference against itself %v of %v", r.Build, r.Agree, r.Decisive)
		}
	}
}

func TestCorpusUncoveredBuildErrors(t *testing.T) {
	c := corpus(t)
	w := load(t)
	// a corpus without the melee kind cannot cover the melee builds: the error names the build
	noMelee := &Corpus{Kinds: map[string]kindSpec{"caster": c.Kinds["caster"], "assassin_caster": c.Kinds["assassin_caster"]}, Pairs: c.Pairs}
	if _, err := noMelee.Agreement(w, RefScorer); err == nil || !strings.Contains(err.Error(), "sololeveling_") {
		t.Fatalf("an uncovered build must error naming it, got %v", err)
	}
	// a scorer error (unknown class) is returned with the build and pair
	gnome := &Weights{Classes: w.Classes, Roles: w.Roles, Builds: map[string]buildRow{"sololeveling_gnome_start": {Class: "gno", Caster: true}}}
	sc := ItemScorer(func(it Item, h Hero, rep *Item) (float64, error) {
		r, err := w.Score(it, h, rep)
		return r.Score, err
	})
	if _, err := c.Agreement(gnome, sc); err == nil || !strings.Contains(err.Error(), "sololeveling_gnome_start") {
		t.Fatalf("unknown class must error naming the build, got %v", err)
	}
}

// TestCorpusAgreementReport scores the corpus with the current SoloLeveling arm and prints the table and every
// disagreement (go test -v). It does not enforce a threshold.
func TestCorpusAgreementReport(t *testing.T) {
	c := corpus(t)
	w := load(t)
	rs, err := c.Agreement(w, ItemScorer(func(it Item, h Hero, rep *Item) (float64, error) {
		r, err := w.Score(it, h, rep)
		return r.Score, err
	}))
	if err != nil {
		t.Fatal(err)
	}
	t.Log("\n" + formatReport(rs))
	seen := map[string]bool{}
	for _, r := range rs {
		for _, d := range r.Disagreements {
			// the same pair repeats for every build of a kind: list it once per class and kind
			key := d
			if !seen[key] {
				seen[key] = true
				t.Logf("disagree [%s ...] %s", r.Build, d)
			}
		}
	}
}
