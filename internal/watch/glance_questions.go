package watch

import (
	"encoding/json"
	"strconv"

	"d2lod-bot/internal/decide"
)

// questionNeeds turns the hero's open questions and confirms into Needs you rows (S7). The old page answered them in its
// Thoughts card, which a cockpit does not have; so a question that waits for the player is a row with its first two choices
// as buttons (the answer routes are the old page's: /api/answer and /api/confirm). Every real choice is a button; "Not sure" is
// what the hero does on its own when the question fades, so it needs no button. Oldest question first: it fades first.
// playerChoicePoints are the only decision points that stay a Needs you row (ADR 0034: fights and chores never wait, the hero
// plays for the player): the quest choices the owner keeps as player taps. Repair, restock, retreat, identify, potions,
// town trips, gambling and every other tactical or chore point, and every learn-a-rule confirm, are not shown as needs;
// the policy row or the call site's default answers them.
var playerChoicePoints = map[string]bool{"t1.quest.imbue": true, "t1.quest.cain": true}

func (h *Hub) questionNeeds() []GlanceNeed {
	return needsOfThoughts(h.Thoughts().Thoughts)
}

// needsOfThoughts is questionNeeds over a list of open thoughts.
func needsOfThoughts(ts []ThoughtItem) []GlanceNeed {
	var out []GlanceNeed
	for _, t := range ts {
		if !playerChoicePoints[t.Point] || t.Kind == "confirm" {
			continue
		}
		out = append(out, confirmNeedFor(t))
	}
	return out
}

// confirmNeedFor builds the row of one open thought (a question or a confirm).
func confirmNeedFor(t ThoughtItem) GlanceNeed {
	n := GlanceNeed{ID: "thought:" + strconv.Itoa(t.ID), Kind: "question", Sev: "warn", Actions: []GlanceVerb{}}
	n.Text = t.Headline
	if t.Kind == "confirm" {
		n.Text = t.Learn
	}
	if n.Text == "" {
		n.Text = t.Question
	}
	n.Sub = t.IfNothing
	if n.Sub == "" {
		n.Sub = "It fades in under a minute; then I decide."
	}
	route := "/api/answer"
	if t.Kind == "confirm" {
		route = "/api/confirm"
	}
	for _, c := range t.Choices {
		if c.ID == decide.NotSure {
			continue
		}
		body := map[string]any{"thought": t.ID, "answer": c.ID}
		if t.Kind == "confirm" {
			body = map[string]any{"thought": t.ID, "yes": c.ID == "yes"}
		}
		b, _ := json.Marshal(body)
		n.Actions = append(n.Actions, GlanceVerb{Label: c.Label, Post: route, Body: b})
	}
	return n
}
