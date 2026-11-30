package watch

import (
	"errors"
	"net/http"

	"d2lod-bot/internal/unlock"
)

// Reveal overlays (card revealoverlay, docs/unlock-reveal.md): the video panel draws an unread overlay over the game
// picture and the [?] control shows the read ones again. Reading or acknowledging one never reaches the bot: there is
// no pause, no order and no game call on this path, so the hero keeps playing while the card waits.

const (
	// RevealsRoute is GET (viewer): {schema, pending[], seen[]}, each an unlock.OverlayView.
	RevealsRoute = "/api/reveals"
	// RevealsAckRoute is POST (answer listener) {id}: the viewer acknowledged that overlay.
	RevealsAckRoute = "/api/reveals/ack"

	revealsSchema = "watch.reveals/1"
)

// RevealsView is the GET body. Pending are unread (draw the card); Seen were acknowledged (the [?] list).
type RevealsView struct {
	Schema  string               `json:"schema"`
	Pending []unlock.OverlayView `json:"pending"`
	Seen    []unlock.OverlayView `json:"seen"`
}

// Reveals splits the engine's overlays into pending and seen.
func (u *Unlocks) Reveals() RevealsView {
	v := RevealsView{Schema: revealsSchema, Pending: []unlock.OverlayView{}, Seen: []unlock.OverlayView{}}
	for _, o := range u.Engine.Overlays() {
		if o.Acked {
			v.Seen = append(v.Seen, o)
		} else {
			v.Pending = append(v.Pending, o)
		}
	}
	return v
}

// RevealsHandler serves GET /api/reveals.
func (u *Unlocks) RevealsHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			writeJSON(w, http.StatusMethodNotAllowed, unlockReply{Code: "method", Error: "GET only"})
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, u.Reveals())
	})
}

// revealAckBody is the POST body: kind "" or "ack" acknowledges, "seen" only records that the intro animation played.
type revealAckBody struct {
	ID   string `json:"id"`
	Kind string `json:"kind,omitempty"`
}

type revealAckReply struct {
	OK     bool   `json:"ok"`
	Kind   string `json:"kind,omitempty"`
	ID     string `json:"id,omitempty"`
	Marked int    `json:"marked"`
	Code   string `json:"code,omitempty"`
	Error  string `json:"error,omitempty"`
}

// RevealsAckHandler serves POST /api/reveals/ack {id, kind?}: kind "seen" only marks the intro played (the card stays
// pending, card revealonce); a bot older than this change would read it as an ack, so the page checks the reply's kind. Same gate as the other answer routes. 200 also for an overlay
// already acknowledged (marked 0); 404 unknown overlay; 409 nothing of it open yet.
func (u *Unlocks) RevealsAckHandler(o AnswerOptions) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !unlockPostGate(o, w, r) {
			return
		}
		fail := func(code int, c, msg string) { writeJSON(w, code, revealAckReply{Code: c, Error: msg}) }
		var b revealAckBody
		if err := decodeSmall(r, &b); err != nil || b.ID == "" {
			fail(http.StatusBadRequest, "body", `body must be {"id": "<overlay>", "kind": "ack"|"seen"}`)
			return
		}
		var n int
		var err error
		switch b.Kind {
		case "", "ack":
			b.Kind = "ack"
			n, err = u.Engine.Ack(b.ID)
		case "seen":
			n, err = u.Engine.MarkIntroSeen(b.ID)
		default:
			fail(http.StatusBadRequest, "kind", `kind must be "ack" or "seen"`)
			return
		}
		switch {
		case err == nil:
			writeJSON(w, http.StatusOK, revealAckReply{OK: true, Kind: b.Kind, ID: b.ID, Marked: n})
		case errors.Is(err, unlock.ErrUnknownOverlay):
			fail(http.StatusNotFound, "not-found", err.Error())
		case errors.Is(err, unlock.ErrNotOpen):
			fail(http.StatusConflict, "not-open", err.Error())
		default:
			u.fail(err)
			fail(http.StatusInternalServerError, "internal", err.Error())
		}
	})
}
