package watch

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	questboarddata "d2lod-bot/data/questboard"
	"d2lod-bot/internal/questboard"
)

// Headless tests of the item choice routes (card choiceboard): choose, choose/cancel, choose/skip against a real desk on a
// board whose Tools of the Trade chunk carries the `choice` flag, with a scripted ChoiceSource.

type choiceSrc struct {
	mu      sync.Mutex
	items   []questboard.Candidate
	pending bool
	spendEr error
	calls   []string
	hold    chan struct{}
}

func (s *choiceSrc) Candidates(string) (questboard.CandidateList, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return questboard.CandidateList{Items: append([]questboard.Candidate(nil), s.items...)}, nil
}

func (s *choiceSrc) Spend(ctx context.Context, service string, item uint32) error {
	s.mu.Lock()
	s.calls = append(s.calls, service)
	err, hold := s.spendEr, s.hold
	s.mu.Unlock()
	if hold != nil {
		select {
		case <-hold:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.pending = false
	s.mu.Unlock()
	return nil
}

func (s *choiceSrc) Reward(string) (questboard.RewardState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return questboard.RewardState{Pending: s.pending, Granted: !s.pending}, nil
}

func (s *choiceSrc) nCalls() int { s.mu.Lock(); defer s.mu.Unlock(); return len(s.calls) }

type choiceRig struct {
	*questRig
	src  *choiceSrc
	feed *[]string
	mu   *sync.Mutex
}

func newChoiceRig(t *testing.T, class string) *choiceRig {
	t.Helper()
	act1 := bytes.Replace(questboarddata.Act1, []byte(`"id": "malus",`), []byte(`"id": "malus", "choice": "imbue",`), 1)
	if bytes.Equal(act1, questboarddata.Act1) {
		t.Fatal("the malus chunk was not found in the act 1 data")
	}
	b, err := questboard.Parse(questboarddata.Families, act1, questboarddata.Act2, questboarddata.Act3, questboarddata.Act4, questboarddata.Act5)
	if err != nil {
		t.Fatal(err)
	}
	st, err := questboard.Open(b, t.TempDir(), "Testy")
	if err != nil {
		t.Fatal(err)
	}
	f := questboard.NewFake(b, class, 30)
	f.PendingBit = true
	x := questboard.NewExec(b, st, f, f, questboard.Options{Enabled: true, SM: true})
	r := &questRig{t: t, f: f, x: x, api: NewQuestsAPI(), now: time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)}
	src := &choiceSrc{pending: true, items: []questboard.Candidate{
		{Item: 7, Name: "Quilted Armor", Where: "pack", Adds: questboard.Adds{Text: "becomes rare"}},
		{Item: 8, Name: "Short Sword", Where: "worn", Adds: questboard.Adds{Text: "becomes rare"}},
	}}
	cr := &choiceRig{questRig: r, src: src, feed: new([]string), mu: new(sync.Mutex)}
	r.desk = questboard.NewDesk(b, questboard.DeskConfig{
		Exec:   func() (*questboard.Exec, *questboard.Store) { return x, st },
		Class:  func() string { return class },
		Now:    func() time.Time { r.mu.Lock(); defer r.mu.Unlock(); return r.now },
		Choice: func() questboard.ChoiceSource { return src },
		Feed: func(l string) {
			cr.mu.Lock()
			*cr.feed = append(*cr.feed, l)
			cr.mu.Unlock()
		},
		SpendRetry: time.Hour, VerifyWait: time.Millisecond,
	})
	r.api.Bind(r.desk)
	o := AnswerOptions{Token: "tok", Origins: []string{"http://ok.test"}}
	r.post, r.view = r.api.PostHandler(o), r.api.Handler()
	if w := r.do("/api/quests/tools_of_the_trade/start", `{}`); w.Code != 200 {
		t.Fatalf("start: %d %s", w.Code, w.Body)
	}
	r.tick(8)
	return cr
}

type choiceReply struct {
	OK      bool   `json:"ok"`
	Code    string `json:"code"`
	Already bool   `json:"already"`
	Pending bool   `json:"pending"`
}

func (cr *choiceRig) reply(path, body string, want int) choiceReply {
	cr.t.Helper()
	w := cr.do(path, body)
	var rep choiceReply
	if err := json.Unmarshal(w.Body.Bytes(), &rep); err != nil {
		cr.t.Fatalf("%s: %v: %s", path, err, w.Body)
	}
	if w.Code != want {
		cr.t.Fatalf("%s %s: %d (%s), want %d", path, body, w.Code, w.Body, want)
	}
	return rep
}

func (cr *choiceRig) card() (nonce string, deferred bool, body string) {
	cr.t.Helper()
	body = cr.get()
	var v struct {
		Choice *struct {
			Nonce      string `json:"nonce"`
			Deferred   bool   `json:"deferred"`
			Candidates []struct {
				Item uint32 `json:"item"`
			} `json:"candidates"`
		} `json:"choice"`
		HandIn *struct {
			State string `json:"state"`
		} `json:"handIn"`
	}
	if err := json.Unmarshal([]byte(body), &v); err != nil {
		cr.t.Fatal(err)
	}
	if v.Choice == nil {
		return "", false, body
	}
	if len(v.Choice.Candidates) != 2 {
		cr.t.Fatalf("candidates: %s", body)
	}
	return v.Choice.Nonce, v.Choice.Deferred, body
}

func (cr *choiceRig) waitDone() {
	cr.t.Helper()
	for i := 0; i < 400; i++ {
		var v struct {
			HandIn *struct{ State string } `json:"handIn"`
		}
		_ = json.Unmarshal([]byte(cr.get()), &v)
		if v.HandIn != nil && v.HandIn.State != "running" {
			if v.HandIn.State != "done" {
				cr.t.Fatalf("hand-in %s", v.HandIn.State)
			}
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	cr.t.Fatal("the spend never finished")
}

func TestQuestsChoiceRoutes(t *testing.T) {
	for _, class := range []string{"Sorceress", "Paladin"} {
		t.Run(class, func(t *testing.T) {
			cr := newChoiceRig(t, class)
			nonce, _, body := cr.card()
			if nonce == "" || !strings.Contains(body, `"awaiting_choice"`) || !strings.Contains(body, "Nothing is picked for you") {
				t.Fatalf("GET: %s", body)
			}
			const p = "/api/quests/tools_of_the_trade/"
			// the plain hand-in, and a choose without the second tap or the nonce
			if rep := cr.reply(p+"handin", `{}`, 409); rep.Code != "choice_needed" {
				t.Fatalf("handin: %+v", rep)
			}
			if rep := cr.reply(p+"choose", `{"chunk":"malus","item":7,"nonce":"`+nonce+`"}`, 400); rep.Code != "confirm_needed" {
				t.Fatalf("no confirm: %+v", rep)
			}
			if rep := cr.reply(p+"choose", `{"chunk":"malus","confirm":true}`, 400); rep.Code != "body" {
				t.Fatalf("no item: %+v", rep)
			}
			// stale nonce, unknown item
			if rep := cr.reply(p+"choose", `{"chunk":"malus","item":7,"nonce":"stale","confirm":true}`, 409); rep.Code != "list_changed" {
				t.Fatalf("stale: %+v", rep)
			}
			if rep := cr.reply(p+"choose", `{"chunk":"malus","item":99,"nonce":"`+nonce+`","confirm":true}`, 409); rep.Code != "not_a_candidate" {
				t.Fatalf("stranger: %+v", rep)
			}
			// the item moved or was sold since the page loaded
			cr.src.mu.Lock()
			cr.src.items = cr.src.items[:1]
			cr.src.mu.Unlock()
			if rep := cr.reply(p+"choose", `{"chunk":"malus","item":8,"nonce":"`+nonce+`","confirm":true}`, 409); rep.Code != "list_changed" {
				t.Fatalf("moved: %+v", rep)
			}
			cr.src.mu.Lock()
			cr.src.items = append(cr.src.items, questboard.Candidate{Item: 8, Name: "Short Sword", Where: "worn", Adds: questboard.Adds{Text: "becomes rare"}})
			cr.src.mu.Unlock()
			nonce, _, _ = cr.card()
			if cr.src.nCalls() != 0 {
				t.Fatal("a refused request spent the reward")
			}
			// the bound choice: held so the double click lands while it is in flight
			cr.src.hold = make(chan struct{})
			ch := `{"chunk":"malus","item":7,"nonce":"` + nonce + `","confirm":true}`
			if rep := cr.reply(p+"choose", ch, 202); !rep.OK || !rep.Pending {
				t.Fatalf("choose: %+v", rep)
			}
			if rep := cr.reply(p+"choose", ch, 202); !rep.Already {
				t.Fatalf("double click: %+v", rep)
			}
			if rep := cr.reply(p+"choose", `{"chunk":"malus","item":8,"nonce":"`+nonce+`","confirm":true}`, 409); rep.Code != "choice_taken" {
				t.Fatalf("second tab: %+v", rep)
			}
			for i := 0; i < 400 && cr.src.nCalls() == 0; i++ {
				time.Sleep(5 * time.Millisecond)
			}
			if rep := cr.reply(p+"choose/cancel", `{"chunk":"malus"}`, 409); rep.Code != "already_applied" {
				t.Fatalf("cancel after send: %+v", rep)
			}
			if rep := cr.reply(p+"choose/skip", `{"chunk":"malus"}`, 409); rep.Code != "already_applied" {
				t.Fatalf("skip in flight: %+v", rep)
			}
			close(cr.src.hold)
			cr.waitDone()
			if cr.src.nCalls() != 1 {
				t.Fatalf("spent %d times", cr.src.nCalls())
			}
			cr.mu.Lock()
			defer cr.mu.Unlock()
			if len(*cr.feed) != 1 || !strings.Contains((*cr.feed)[0], "Quilted Armor") {
				t.Fatalf("feed: %v", *cr.feed)
			}
		})
	}
}

func TestQuestsChoiceSkipAndCancel(t *testing.T) {
	cr := newChoiceRig(t, "Sorceress")
	const p = "/api/quests/tools_of_the_trade/"
	nonce, _, _ := cr.card()
	// nothing recorded: cancel is a no-op
	if rep := cr.reply(p+"choose/cancel", `{"chunk":"malus"}`, 200); !rep.OK || !rep.Already {
		t.Fatalf("cancel idle: %+v", rep)
	}
	// Skip defers and never touches the reward
	if rep := cr.reply(p+"choose/skip", `{"chunk":"malus"}`, 200); !rep.OK || rep.Already {
		t.Fatalf("skip: %+v", rep)
	}
	if rep := cr.reply(p+"choose/skip", `{}`, 200); !rep.OK || !rep.Already {
		t.Fatalf("skip twice (no chunk named): %+v", rep)
	}
	if cr.src.nCalls() != 0 {
		t.Fatal("skip spent the reward")
	}
	if _, deferred, body := cr.card(); !deferred || strings.Contains(body, `"quest_choice"`) {
		t.Fatalf("after skip: deferred=%v %s", deferred, body)
	}
	// choosing later works with the normal checks
	if rep := cr.reply(p+"choose", `{"chunk":"malus","item":8,"nonce":"`+nonce+`","confirm":true}`, 202); !rep.OK {
		t.Fatalf("choose after skip: %+v", rep)
	}
	cr.waitDone()
	// a spent reward: skip and choose are refused, the card is gone
	if rep := cr.reply(p+"choose/skip", `{"chunk":"malus"}`, 409); rep.Code != "not_choosing" && rep.Code != "reward_spent" {
		t.Fatalf("skip after spend: %+v", rep)
	}
}

func TestQuestsChoiceItemGoneAndGate(t *testing.T) {
	cr := newChoiceRig(t, "Paladin")
	const p = "/api/quests/tools_of_the_trade/"
	nonce, _, _ := cr.card()
	cr.src.mu.Lock()
	cr.src.spendEr = questboard.SpendError{Code: "no_such_item"}
	cr.src.mu.Unlock()
	cr.reply(p+"choose", `{"chunk":"malus","item":7,"nonce":"`+nonce+`","confirm":true}`, 202)
	for i := 0; i < 400; i++ {
		cr.mu.Lock()
		n := len(*cr.feed)
		cr.mu.Unlock()
		if n > 0 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	cr.mu.Lock()
	if len(*cr.feed) != 1 || !strings.Contains((*cr.feed)[0], "no longer in your pack") {
		t.Fatalf("feed: %v", *cr.feed)
	}
	cr.mu.Unlock()
	if n, _, _ := cr.card(); n == "" {
		t.Fatal("the card must be back after the item vanished")
	}
	// the gate: no token, wrong method, unknown sub-route; nothing reached the desk
	before := cr.src.nCalls()
	if w := invPost(cr.post, p+"choose", `{"chunk":"malus","item":7,"nonce":"x","confirm":true}`, nil); w.Code != http.StatusUnauthorized {
		t.Errorf("no token: %d", w.Code)
	}
	if w := cr.do(p+"choose/erase", `{}`); w.Code != http.StatusNotFound {
		t.Errorf("unknown route: %d", w.Code)
	}
	if w := cr.do(p+"choose/skip/x", `{}`); w.Code != http.StatusNotFound {
		t.Errorf("long route: %d", w.Code)
	}
	if cr.src.nCalls() != before {
		t.Error("a gated request reached the source")
	}
}

func TestQuestsChoiceStaysOffTheStrip(t *testing.T) {
	cr := newChoiceRig(t, "Sorceress")
	body := cr.get()
	var v map[string]json.RawMessage
	if err := json.Unmarshal([]byte(body), &v); err != nil {
		t.Fatal(err)
	}
	// a choosing chunk is no running or awaiting strip: the glance quest strip (video card) cannot carry the item list
	for _, k := range []string{"strip", "running", "awaiting"} {
		if _, ok := v[k]; ok {
			t.Errorf("%s present while choosing", k)
		}
	}
	if b, _ := json.Marshal(GlanceQuest{}); strings.Contains(string(b), "candidates") {
		t.Error("the glance strip carries candidates")
	}
}
