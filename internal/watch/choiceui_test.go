package watch

import (
	"regexp"
	"strings"
	"testing"
)

// The item choice UI (card choiceui, docs/design/imbue-socket-ui-2026-12-07.md section 4): the Live tile, the Journey entry, the
// sheet, the confirm dialog and Decide later in a stub DOM (testdata/choiceui/choice_ui.mjs). It checks that choose is posted only
// from the confirm dialog, with the nonce and confirm:true, and that every typed refusal has its words.
func TestChoiceUIJS(t *testing.T) {
	runNode(t, "testdata/choiceui/choice_ui.mjs", "web/panels")
}

// choice.js is a module of the quest panels: it keeps the panel rules (no timers, requests or queries of its own, text through
// textContent, no style writes) and the dialog carries its accessible names and roles.
func TestChoiceModuleFollowsTheContract(t *testing.T) {
	b, err := webFS.ReadFile("web/panels/quest-board/choice.js")
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	bad := regexp.MustCompile(`setInterval|setTimeout|fetch\(|EventSource|document\.|innerHTML|\.style\b|window\.`)
	if m := bad.Find(b); m != nil {
		t.Errorf("choice.js: %q breaks the panel contract", m)
	}
	for _, want := range []string{"role', 'radiogroup", "role', 'alertdialog", "aria-modal", "aria-labelledby", "aria-live", "Escape", "Decide later", "confirm: true", "This cannot be undone", "guide only"} {
		if !strings.Contains(src, want) {
			t.Errorf("choice.js lacks %q", want)
		}
	}
	if strings.Count(src, "confirm: true") != 1 {
		t.Error("choose must be posted from exactly one place (the confirm dialog's button)")
	}
	for _, id := range []string{"quest-board", "quest-strip", "quest-list"} {
		css, _ := webFS.ReadFile("web/panels/" + id + "/panel.css")
		if !strings.Contains(string(css), `[data-panel="`+id+`"] .ch-sheet`) {
			t.Errorf("%s/panel.css has no sheet styles", id)
		}
	}
}
