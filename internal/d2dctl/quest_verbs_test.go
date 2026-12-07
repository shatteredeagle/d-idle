package d2dctl

import (
	"context"
	"testing"
)

// The replies follow the fork's quest_verbs.hpp and tests/quest_verbs_d2d.py (shape only: no game text here).
func TestQuestVerbReplies(t *testing.T) {
	ctx := context.Background()
	_, c := startStub(t, map[string]string{
		"quest talk 7":         "{\"verb\":\"quest.talk\",\"npc\":7,\"hc_idx\":148,\"name\":\"Akara\",\"dist\":12.5}\nok\n",
		"quest talk 99":        "err npc no such NPC index on this level\n",
		"quest talk 8":         "err busy a talk with another NPC is open (quest close first)\n",
		"quest status":         "{\"verb\":\"quest.status\",\"talk\":7,\"hc_idx\":148,\"phase\":\"menu\",\"speech\":-1,\"service\":false,\"lines\":[{\"string\":3001,\"greet\":true,\"title\":3002},{\"string\":3010,\"greet\":false,\"title\":3011}]}\nok\n",
		"quest hear 3010":      "{\"verb\":\"quest.hear\",\"npc\":7,\"string\":3010,\"title\":3011}\nok\n",
		"quest hear 3001":      "err greet a greeting is heard as the talk opens\n",
		"quest close":          "{\"verb\":\"quest.close\",\"npc\":7}\nok\n",
		"quest service 5":      "{\"verb\":\"quest.service\",\"npc\":3,\"hc_idx\":154,\"item\":5,\"code\":\"hax\"}\nok\n",
		"quest service 6":      "err refused the service does not take cap\n",
		"quest text 3001 3011": "{\"verb\":\"quest.text\",\"strings\":[{\"id\":3001,\"text\":\"x\\ny\"},{\"id\":3011,\"text\":\"\"}]}\nok\n",
		"quest service 9":      "err joined a joined game: the host's world answers, use the pointer path\n",
	}, nil)
	if r, err := c.QuestTalk(ctx, 7); err != nil || r.NPC != 7 || r.HcIdx != 148 || r.Dist != 12.5 {
		t.Fatalf("talk: %+v %v", r, err)
	}
	if _, err := c.QuestTalk(ctx, 99); !IsQuestRefusal(err, VerbErrNPC) {
		t.Fatalf("npc refusal: %v", err)
	}
	if _, err := c.QuestTalk(ctx, 8); !IsQuestRefusal(err, VerbErrBusy) || IsQuestRefusal(err, VerbErrNPC) {
		t.Fatalf("busy refusal: %v", err)
	}
	st, err := c.QuestStatus(ctx)
	if err != nil || st.Talk != 7 || st.Phase != "menu" || st.Speech != -1 || len(st.Lines) != 2 || !st.Greeted() {
		t.Fatalf("status: %+v %v", st, err)
	}
	if tp := st.Topics(); len(tp) != 1 || tp[0].String != 3010 || tp[0].Title != 3011 {
		t.Fatalf("topics: %+v", tp)
	}
	if r, err := c.QuestHear(ctx, 3010); err != nil || r.String != 3010 || r.NPC != 7 {
		t.Fatalf("hear: %+v %v", r, err)
	}
	if _, err := c.QuestHear(ctx, 3001); !IsQuestRefusal(err, VerbErrGreet) {
		t.Fatalf("greet refusal: %v", err)
	}
	if n, err := c.QuestClose(ctx); err != nil || n != 7 {
		t.Fatalf("close: %d %v", n, err)
	}
	if r, err := c.QuestService(ctx, 5); err != nil || r.Code != "hax" || r.HcIdx != 154 {
		t.Fatalf("service: %+v %v", r, err)
	}
	if _, err := c.QuestService(ctx, 6); !IsQuestRefusal(err, VerbErrRefused) {
		t.Fatalf("refused: %v", err)
	}
	// A joined game is not a rule refusal: the caller falls back to the pointer path.
	if _, err := c.QuestService(ctx, 9); err == nil || IsQuestRefusal(err) {
		t.Fatalf("joined: want a plain error, got %v", err)
	}
	txt, err := c.QuestText(ctx, 3001, 3011)
	if err != nil || txt[3001] != "x\ny" || txt[3011] != "" || len(txt) != 2 {
		t.Fatalf("text: %v %v", txt, err)
	}
}

// An older build answers "unknown verb": a plain error (the caller uses the click path), never a refusal.
func TestQuestVerbUnknownIsNotRefusal(t *testing.T) {
	_, c := startStub(t, map[string]string{"quest status": "err unknown verb quest\n"}, nil)
	if _, err := c.QuestStatus(context.Background()); err == nil || IsQuestRefusal(err) {
		t.Fatalf("want a plain error, got %v", err)
	}
}
