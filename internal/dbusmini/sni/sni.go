// Package sni is a StatusNotifierItem (the Linux desktop's tray icon protocol) with its com.canonical.dbusmenu menu,
// on top of dbusmini. The icon is drawn in code; the host (KDE, or GNOME with the AppIndicator extension) draws the
// menu from the layout this package answers.
package sni

import (
	"context"
	"fmt"
	"os"
	"sync"
	"time"

	"d2lod-bot/internal/dbusmini"
)

const (
	watcherName  = "org.kde.StatusNotifierWatcher"
	watcherPath  = "/StatusNotifierWatcher"
	itemPath     = "/StatusNotifierItem"
	menuPath     = "/MenuBar"
	itemIface    = "org.kde.StatusNotifierItem"
	retryEvery   = 5 * time.Second
	missingAfter = 5 * time.Second
)

// Status values of a StatusNotifierItem.
const (
	StatusActive    = "Active"
	StatusPassive   = "Passive"
	StatusAttention = "NeedsAttention"
)

// Config says who the item is and what its clicks do. Callbacks run in their own goroutines.
type Config struct {
	ID       string // a stable id of the application
	Title    string
	Mono     bool
	Activate func()               // left click
	Click    func(key string)     // a menu row
	Show     func()               // the menu is about to open: refresh the state
	Log      func(string, ...any) // nil: silent
	Retry    time.Duration        // 0: retryEvery
}

// State is what the icon shows.
type State struct {
	Status string
	Icon   string // a Kind constant
	Tip    string
	Menu   []MenuItem
}

type Item struct {
	c    *dbusmini.Conn
	cfg  Config
	menu *menu

	mu     sync.Mutex
	st     State
	pix    []Pixmap
	name   string
	regd   bool
	kick   chan struct{}
	logged bool
}

func New(c *dbusmini.Conn, cfg Config) *Item {
	it := &Item{c: c, cfg: cfg, kick: make(chan struct{}, 1), st: State{Status: StatusPassive, Icon: KindIdle}}
	it.menu = &menu{click: cfg.Click, show: cfg.Show}
	return it
}

func (it *Item) logf(f string, a ...any) {
	if it.cfg.Log != nil {
		it.cfg.Log(f, a...)
	}
}

// Registered reports whether a watcher has accepted the item.
func (it *Item) Registered() bool {
	it.mu.Lock()
	defer it.mu.Unlock()
	return it.regd
}

// ServiceName is the well-known name of the item.
func (it *Item) ServiceName() string { return it.name }

// Start exports the objects, takes the item's bus name and runs the registration loop until ctx ends.
func (it *Item) Start(ctx context.Context) error {
	pix, err := Pixmaps(it.st.Icon, it.cfg.Mono)
	if err != nil {
		return err
	}
	it.pix = pix
	pidName := fmt.Sprintf("org.kde.StatusNotifierItem-%d-1", os.Getpid())
	it.c.Export(itemPath, it.itemIface())
	it.c.Export(menuPath, it.menu.iface())
	if err := it.c.RequestName(pidName); err != nil {
		return err
	}
	it.name = pidName
	it.c.OnSignal(func(m *dbusmini.Message) {
		switch {
		case m.Member == "NameOwnerChanged" && len(m.Body) == 3 && m.Body[0] == watcherName:
			if n, _ := m.Body[2].(string); n != "" {
				it.setReg(false)
				it.wake()
			}
		case m.Member == "StatusNotifierHostRegistered":
			it.wake()
		}
	})
	_ = it.c.AddMatch("type='signal',sender='org.freedesktop.DBus',interface='org.freedesktop.DBus',member='NameOwnerChanged',arg0='" + watcherName + "'")
	_ = it.c.AddMatch("type='signal',interface='" + watcherName + "',member='StatusNotifierHostRegistered'")
	go it.registerLoop(ctx)
	return nil
}

func (it *Item) wake() {
	select {
	case it.kick <- struct{}{}:
	default:
	}
}

func (it *Item) setReg(v bool) {
	it.mu.Lock()
	it.regd = v
	it.mu.Unlock()
}

func (it *Item) registerLoop(ctx context.Context) {
	every := it.cfg.Retry
	if every == 0 {
		every = retryEvery
	}
	tk := time.NewTicker(every)
	defer tk.Stop()
	began := time.Now()
	for {
		if !it.Registered() || len(it.kick) > 0 {
			it.tryRegister(ctx, began)
		}
		select {
		case <-ctx.Done():
			return
		case <-it.c.Done():
			return
		case <-it.kick:
			it.tryRegister(ctx, began)
		case <-tk.C:
		}
	}
}

func (it *Item) tryRegister(ctx context.Context, began time.Time) {
	cctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	owner, err := it.c.NameOwner(cctx, watcherName)
	if err == nil && owner != "" {
		_, err = it.c.Call(cctx, watcherName, watcherPath, watcherName, "RegisterStatusNotifierItem", "s", it.name)
		if err == nil {
			it.setReg(true)
			it.mu.Lock()
			it.logged = false
			it.mu.Unlock()
			return
		}
	}
	it.mu.Lock()
	log := !it.logged && time.Since(began) >= missingAfter
	if log {
		it.logged = true
	}
	it.mu.Unlock()
	if log {
		it.logf("no StatusNotifierWatcher on the session bus yet (GNOME needs the AppIndicator extension); trying again quietly")
	}
}

// Update shows a new state: it emits only the signals for what changed.
func (it *Item) Update(s State) {
	it.mu.Lock()
	old := it.st
	it.st = s
	iconChanged := s.Icon != old.Icon
	if iconChanged {
		if p, err := Pixmaps(s.Icon, it.cfg.Mono); err == nil {
			it.pix = p
		}
	}
	it.mu.Unlock()
	if s.Status != old.Status {
		_ = it.c.Emit(itemPath, itemIface, "NewStatus", "s", s.Status)
	}
	if iconChanged {
		_ = it.c.Emit(itemPath, itemIface, "NewIcon", "")
	}
	if s.Tip != old.Tip {
		_ = it.c.Emit(itemPath, itemIface, "NewToolTip", "")
	}
	if changed, rev := it.menu.set(s.Menu); changed {
		_ = it.c.Emit(menuPath, menuIface, "LayoutUpdated", "ui", rev, int32(0))
	}
}

func (it *Item) state() State {
	it.mu.Lock()
	defer it.mu.Unlock()
	return it.st
}

func (it *Item) pixmaps() []dbusmini.Struct {
	it.mu.Lock()
	defer it.mu.Unlock()
	out := []dbusmini.Struct{}
	for _, p := range it.pix {
		out = append(out, dbusmini.Struct{p.W, p.H, p.Data})
	}
	return out
}

func (it *Item) itemIface() *dbusmini.Iface {
	click := func(f func()) dbusmini.Method {
		return dbusmini.Method{In: "ii", Fn: func([]any) ([]any, error) {
			if f != nil {
				go f()
			}
			return nil, nil
		}}
	}
	return &dbusmini.Iface{
		Name: itemIface,
		Methods: map[string]dbusmini.Method{
			"Activate":          click(it.cfg.Activate),
			"SecondaryActivate": click(nil),
			"ContextMenu":       click(it.cfg.Show),
			"Scroll":            {In: "is", Fn: func([]any) ([]any, error) { return nil, nil }},
		},
		Props: map[string]dbusmini.Prop{
			"Category":            {Sig: "s", Get: func() any { return "ApplicationStatus" }},
			"Id":                  {Sig: "s", Get: func() any { return it.cfg.ID }},
			"Title":               {Sig: "s", Get: func() any { return it.cfg.Title }},
			"Status":              {Sig: "s", Get: func() any { return it.state().Status }},
			"WindowId":            {Sig: "u", Get: func() any { return uint32(0) }},
			"IconThemePath":       {Sig: "s", Get: func() any { return "" }},
			"IconName":            {Sig: "s", Get: func() any { return "" }},
			"IconPixmap":          {Sig: "a(iiay)", Get: func() any { return it.pixmaps() }},
			"OverlayIconName":     {Sig: "s", Get: func() any { return "" }},
			"OverlayIconPixmap":   {Sig: "a(iiay)", Get: func() any { return []dbusmini.Struct{} }},
			"AttentionIconName":   {Sig: "s", Get: func() any { return "" }},
			"AttentionIconPixmap": {Sig: "a(iiay)", Get: func() any { return it.pixmaps() }},
			"AttentionMovieName":  {Sig: "s", Get: func() any { return "" }},
			"ToolTip": {Sig: "(sa(iiay)ss)", Get: func() any {
				return dbusmini.Struct{"", []dbusmini.Struct{}, it.cfg.Title, it.state().Tip}
			}},
			"ItemIsMenu": {Sig: "b", Get: func() any { return false }},
			"Menu":       {Sig: "o", Get: func() any { return dbusmini.ObjectPath(menuPath) }},
		},
		Signals: map[string]string{"NewTitle": "", "NewIcon": "", "NewAttentionIcon": "", "NewOverlayIcon": "", "NewToolTip": "", "NewStatus": "s"},
	}
}
