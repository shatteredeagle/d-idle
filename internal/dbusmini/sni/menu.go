package sni

import (
	"reflect"
	"sync"

	"d2lod-bot/internal/dbusmini"
)

// MenuItem is one row of the menu (com.canonical.dbusmenu). Key names it for the click callback.
type MenuItem struct {
	Key       string
	Label     string
	Enabled   bool
	Separator bool
	Toggle    bool // a check mark row
	Checked   bool
}

const menuIface = "com.canonical.dbusmenu"

type menu struct {
	mu    sync.Mutex
	items []MenuItem
	rev   uint32
	click func(key string)
	show  func()
}

// set replaces the rows and reports whether the layout changed (the revision then moves on).
func (m *menu) set(items []MenuItem) (changed bool, rev uint32) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if reflect.DeepEqual(m.items, items) {
		return false, m.rev
	}
	m.items = append([]MenuItem(nil), items...)
	m.rev++
	return true, m.rev
}

func itemProps(it MenuItem, want map[string]bool) map[string]dbusmini.Variant {
	all := map[string]dbusmini.Variant{}
	if it.Separator {
		all["type"] = dbusmini.Variant{Sig: "s", Val: "separator"}
	} else {
		all["label"] = dbusmini.Variant{Sig: "s", Val: it.Label}
		all["enabled"] = dbusmini.Variant{Sig: "b", Val: it.Enabled}
	}
	all["visible"] = dbusmini.Variant{Sig: "b", Val: true}
	if it.Toggle {
		all["toggle-type"] = dbusmini.Variant{Sig: "s", Val: "checkmark"}
		state := int32(0)
		if it.Checked {
			state = 1
		}
		all["toggle-state"] = dbusmini.Variant{Sig: "i", Val: state}
	}
	if len(want) == 0 {
		return all
	}
	out := map[string]dbusmini.Variant{}
	for k, v := range all {
		if want[k] {
			out[k] = v
		}
	}
	return out
}

func nameSet(v any) map[string]bool {
	out := map[string]bool{}
	if ss, ok := v.([]string); ok {
		for _, s := range ss {
			out[s] = true
		}
	}
	return out
}

func (m *menu) iface() *dbusmini.Iface {
	return &dbusmini.Iface{
		Name: menuIface,
		Methods: map[string]dbusmini.Method{
			"GetLayout": {In: "iias", Out: "u(ia{sv}av)", Fn: func(a []any) ([]any, error) {
				m.mu.Lock()
				defer m.mu.Unlock()
				parent, depth := a[0].(int32), a[1].(int32)
				want := nameSet(a[2])
				root := dbusmini.Struct{int32(0), map[string]dbusmini.Variant{"children-display": {Sig: "s", Val: "submenu"}}, []dbusmini.Variant{}}
				if parent != 0 {
					if parent < 1 || int(parent) > len(m.items) {
						return nil, &dbusmini.Error{Name: dbusmini.ErrInvalidArgs, Msg: "no such menu item"}
					}
					it := m.items[parent-1]
					return []any{m.rev, dbusmini.Struct{parent, itemProps(it, want), []dbusmini.Variant{}}}, nil
				}
				kids := []dbusmini.Variant{}
				if depth != 0 {
					for i, it := range m.items {
						kids = append(kids, dbusmini.Variant{Sig: "(ia{sv}av)", Val: dbusmini.Struct{int32(i + 1), itemProps(it, want), []dbusmini.Variant{}}})
					}
				}
				root[2] = kids
				return []any{m.rev, root}, nil
			}},
			"GetGroupProperties": {In: "aias", Out: "a(ia{sv})", Fn: func(a []any) ([]any, error) {
				m.mu.Lock()
				defer m.mu.Unlock()
				want := nameSet(a[1])
				out := []dbusmini.Struct{}
				ids, _ := a[0].([]any)
				if len(ids) == 0 {
					for i := range m.items {
						ids = append(ids, int32(i+1))
					}
				}
				for _, v := range ids {
					id := v.(int32)
					if id == 0 {
						out = append(out, dbusmini.Struct{int32(0), map[string]dbusmini.Variant{}})
					} else if id >= 1 && int(id) <= len(m.items) {
						out = append(out, dbusmini.Struct{id, itemProps(m.items[id-1], want)})
					}
				}
				return []any{out}, nil
			}},
			"GetProperty": {In: "is", Out: "v", Fn: func(a []any) ([]any, error) {
				m.mu.Lock()
				defer m.mu.Unlock()
				id, name := a[0].(int32), a[1].(string)
				if id < 1 || int(id) > len(m.items) {
					return nil, &dbusmini.Error{Name: dbusmini.ErrInvalidArgs, Msg: "no such menu item"}
				}
				v, ok := itemProps(m.items[id-1], nil)[name]
				if !ok {
					return nil, &dbusmini.Error{Name: dbusmini.ErrUnknownProperty, Msg: name}
				}
				return []any{v}, nil
			}},
			"Event": {In: "isvu", Fn: func(a []any) ([]any, error) {
				return nil, m.event(a[0].(int32), a[1].(string))
			}},
			"EventGroup": {In: "a(isvu)", Out: "ai", Fn: func(a []any) ([]any, error) {
				bad := []int32{}
				evs, _ := a[0].([]any)
				for _, e := range evs {
					st := e.(dbusmini.Struct)
					if err := m.event(st[0].(int32), st[1].(string)); err != nil {
						bad = append(bad, st[0].(int32))
					}
				}
				return []any{bad}, nil
			}},
			"AboutToShow": {In: "i", Out: "b", Fn: func(a []any) ([]any, error) {
				if m.show != nil {
					m.show()
				}
				return []any{false}, nil
			}},
			"AboutToShowGroup": {In: "ai", Out: "aiai", Fn: func(a []any) ([]any, error) {
				if m.show != nil {
					m.show()
				}
				return []any{[]int32{}, []int32{}}, nil
			}},
		},
		Props: map[string]dbusmini.Prop{
			"Version":       {Sig: "u", Get: func() any { return uint32(3) }},
			"TextDirection": {Sig: "s", Get: func() any { return "ltr" }},
			"Status":        {Sig: "s", Get: func() any { return "normal" }},
			"IconThemePath": {Sig: "as", Get: func() any { return []string{} }},
		},
		Signals: map[string]string{"ItemsPropertiesUpdated": "a(ia{sv})a(ias)", "LayoutUpdated": "ui", "ItemActivationRequested": "iu"},
	}
}

// event handles a "clicked" on a row. Other events (opened, closed, hovered) need nothing.
func (m *menu) event(id int32, kind string) error {
	m.mu.Lock()
	if id < 1 || int(id) > len(m.items) {
		m.mu.Unlock()
		return &dbusmini.Error{Name: dbusmini.ErrInvalidArgs, Msg: "no such menu item"}
	}
	it := m.items[id-1]
	click := m.click
	m.mu.Unlock()
	if kind == "clicked" && it.Enabled && !it.Separator && click != nil {
		go click(it.Key)
	}
	return nil
}
