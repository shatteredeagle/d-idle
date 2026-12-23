package main

import (
	"sync"

	"d2lod-bot/internal/watch"
)

// memNotifyDesk is the in-memory notify desk: the stored values are empty, so every event reads as ON (the default,
// card notifyapi). The persisting desk is card notifyship; until it lands a caller may set ladder.notify to this one
// so the routes answer.
type memNotifyDesk struct {
	mu sync.Mutex
	m  map[string]bool
}

func newMemNotifyDesk() *memNotifyDesk { return &memNotifyDesk{m: map[string]bool{}} }

func (d *memNotifyDesk) Events() map[string]bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := make(map[string]bool, len(d.m))
	for k, v := range d.m {
		out[k] = v
	}
	return out
}

func (d *memNotifyDesk) SetEvent(kind string, on bool) error {
	d.mu.Lock()
	d.m[kind] = on
	d.mu.Unlock()
	return nil
}

// notifyAPI binds the desk to a NotifyAPI; a nil desk gives nil, so the routes are absent (as for the other desks).
func notifyAPI(d watch.NotifyDesk) *watch.NotifyAPI {
	if d == nil {
		return nil
	}
	a := watch.NewNotifyAPI()
	a.Bind(d)
	return a
}
