package questboard

import "fmt"

// releaseInText is the offer's sentence for a parked head the board lets go of (release.go).
func releaseInText(n int) string {
	if n <= 0 {
		return "The board releases it now and moves on to the next ready quest."
	}
	return fmt.Sprintf("The board releases it in %d min and moves on to the next ready quest.", n)
}

// releaseLine is the "while you were away" line of a release: "Parked X (why). Moved on to Y." Y is the next chunk the
// board started by itself after it; without one the line says the board moved on.
func releaseLine(d *Desk, ev AutoEvent, later []AutoEvent) string {
	s := "Parked " + d.title(ev.Quest)
	if ev.Note != "" {
		s += " (" + ev.Note + ")"
	}
	for _, n := range later {
		if (n.Kind == EvAutoStart || n.Kind == EvReleaseRetry) && (n.Quest != ev.Quest || n.Chunk != ev.Chunk) {
			return s + ". Moved on to " + d.title(n.Quest) + "."
		}
	}
	return s + ". Moved on to the next ready quest."
}
