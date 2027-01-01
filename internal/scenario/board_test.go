package scenario

import "testing"

func boardState(samples ...BoardSample) State {
	return State{Has: []string{"board"}, Board: samples}
}

func ch(q, c, s, r string) BoardChunk { return BoardChunk{Quest: q, Chunk: c, State: s, Reason: r} }

func TestBoardAssertWhen(t *testing.T) {
	st := boardState(
		BoardSample{T: 1, Chunks: []BoardChunk{ch("q", "a", "accepted", "waits_for")}},
		BoardSample{T: 2, Chunks: []BoardChunk{ch("q", "a", "in_progress", "")}},
	)
	run := func(a Assert) AssertResult { a.Kind, a.Quest, a.Chunk = ABoard, "q", "a"; return evalOne(a, st) }
	if r := run(Assert{State: "in_progress"}); !r.OK {
		t.Fatalf("end: %+v", r)
	}
	if r := run(Assert{State: "accepted", Or: []string{"in_progress"}, When: BoardAlways}); !r.OK {
		t.Fatalf("always with or: %+v", r)
	}
	if r := run(Assert{State: "blocked", When: BoardNever}); !r.OK {
		t.Fatalf("never: %+v", r)
	}
	if r := run(Assert{State: "accepted", When: BoardNever}); r.OK {
		t.Fatalf("never must fail when a sample matches: %+v", r)
	}
	if r := run(Assert{State: "accepted", Reason: "waits_for", When: BoardNever}); r.OK {
		t.Fatalf("reason match: %+v", r)
	}
	// a chunk that is not in the sample reads as the empty state
	if r := evalOne(Assert{Kind: ABoard, Quest: "q", Chunk: "zz", State: "in_progress"}, st); r.OK {
		t.Fatalf("absent chunk matched: %+v", r)
	}
	if r := evalOne(Assert{Kind: ABoard, Quest: "q", Chunk: "a", State: "done"}, State{}); !r.Unobserved {
		t.Fatalf("no board must be unobserved: %+v", r)
	}
}

func TestBoardHeadsLE(t *testing.T) {
	two := boardState(BoardSample{Chunks: []BoardChunk{ch("q", "a", "in_progress", ""), ch("q", "b", "awaiting_handin", "")}})
	one := 1
	if r := evalOne(Assert{Kind: ABoardHeadsLE, Max: &one}, two); r.OK {
		t.Fatalf("two heads passed: %+v", r)
	}
	two.Board[0].Chunks[1].State = "accepted"
	if r := evalOne(Assert{Kind: ABoardHeadsLE, Max: &one}, two); !r.OK {
		t.Fatalf("one head failed: %+v", r)
	}
}

func TestAPIReply(t *testing.T) {
	yes, no := true, false
	zero, one := 0, 1
	st := State{APIReplies: []APIReply{{Index: 0, Status: 200, OK: true, Code: "", Changed: []string{"q/a", "q/b"}}, {Index: 1, Status: 409, Code: "busy"}}}
	cases := []struct {
		a  Assert
		ok bool
	}{
		{Assert{Index: &zero, Status: 200, OKIs: &yes, AlreadyIs: &no, ChangedHas: []string{"q/b"}}, true},
		{Assert{Index: &zero, ChangedHas: []string{"q/c"}}, false},
		{Assert{Index: &one, OKIs: &no, Code: "busy"}, true},
		{Assert{Index: &one, Code: "done"}, false},
	}
	for i, c := range cases {
		c.a.Kind = AAPIReply
		if r := evalOne(c.a, st); r.OK != c.ok {
			t.Fatalf("case %d: %+v", i, r)
		}
	}
	two := 2
	if r := evalOne(Assert{Kind: AAPIReply, Index: &two}, st); !r.Unobserved {
		t.Fatalf("missing reply: %+v", r)
	}
}

func TestBoardAssertValidate(t *testing.T) {
	bad := []Assert{{Kind: ABoard, Quest: "q", Chunk: "a"}, {Kind: ABoard, Quest: "q", Chunk: "a", State: "x", When: "sometimes"}, {Kind: ABoardHeadsLE}, {Kind: AAPIReply}}
	for i, a := range bad {
		if a.Validate() == nil {
			t.Fatalf("case %d validated", i)
		}
	}
}

func TestNeedsBoardSamples(t *testing.T) {
	s := Scenario{Assert: []Assert{{Kind: ALogLine}}}
	if NeedsBoardSamples(s) {
		t.Fatal("a log_line scenario needs no board samples")
	}
	s.Assert = append(s.Assert, Assert{Kind: ABoardHeadsLE})
	if !NeedsBoardSamples(s) {
		t.Fatal("board_heads_le needs the samples")
	}
}

func TestBoardReasons(t *testing.T) {
	st := boardState(BoardSample{Chunks: []BoardChunk{ch("q", "a", "in_progress", ""), ch("q", "b", "accepted", "waits_for"), ch("q", "c", "ready", "")}})
	if r := evalOne(Assert{Kind: ABoardReasons}, st); !r.OK {
		t.Fatalf("reasons present: %+v", r)
	}
	st.Board[0].Chunks[1].Reason = ""
	if r := evalOne(Assert{Kind: ABoardReasons}, st); r.OK {
		t.Fatalf("a queued chunk without reason passed: %+v", r)
	}
	if r := evalOne(Assert{Kind: ABoardReasons}, State{}); !r.Unobserved {
		t.Fatalf("no board must be unobserved: %+v", r)
	}
}

func TestAPIAny(t *testing.T) {
	body := func(s string) []byte { return []byte(s) }
	st := State{APIReplies: []APIReply{
		{Index: 0, Body: body(`{"units":[{"target":false,"lifePct":100}]}`)},
		{Index: 1, Body: body(`{"units":[{"target":true,"lifePct":80}]}`)},
		{Index: 2, Body: body(`{"units":[]}`)},
		{Index: 3, Body: body(`{"units":[{"target":true,"lifePct":40}]}`)},
	}}
	zero, three, two, five := 0, 3, 2, 5
	mx := 50
	path := "units[target=true].lifePct"
	cases := []struct {
		name string
		a    Assert
		ok   bool
		unob bool
	}{
		{"hit in a later reply (max)", Assert{Index: &zero, ToIndex: &three, Path: path, Max: &mx}, true, false},
		{"hit by equals", Assert{Index: &zero, ToIndex: &three, Path: path, Equals: 80.0}, true, false},
		{"no hit", Assert{Index: &zero, ToIndex: &two, Path: path, Max: &mx}, false, false},
		{"hit by min", Assert{Index: &zero, ToIndex: &two, Path: path, Min: 70}, true, false},
		{"path never resolves", Assert{Index: &zero, ToIndex: &three, Path: "units[target=true].nope", Min: 1}, false, true},
		{"no replies in range", Assert{Index: &five, ToIndex: &five, Path: path, Min: 1}, false, true},
	}
	for _, c := range cases {
		c.a.Kind = AAPIAny
		if c.name == "no replies in range" {
			six := 6
			c.a.ToIndex = &six
		}
		if err := c.a.Validate(); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		r := evalOne(c.a, st)
		if r.OK != c.ok || r.Unobserved != c.unob {
			t.Fatalf("%s: %+v", c.name, r)
		}
	}
	bad := []Assert{
		{Kind: AAPIAny, ToIndex: &three, Path: path, Min: 1},
		{Kind: AAPIAny, Index: &three, ToIndex: &three, Path: path, Min: 1},
		{Kind: AAPIAny, Index: &zero, ToIndex: &three, Min: 1},
		{Kind: AAPIAny, Index: &zero, ToIndex: &three, Path: path},
	}
	for i, a := range bad {
		if a.Validate() == nil {
			t.Fatalf("bad %d validated", i)
		}
	}
}
