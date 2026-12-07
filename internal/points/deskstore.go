package points

// Store is the desk's own settings store; the respec town chore shares it so two Store values never race on one file.
func (d *Desk) Store() *Store { return d.store }

// ActiveTable is the plan table the hero follows now ("" until a build is locked): the respec target, else the handoff
// table, else the locked one. The header chip names the catalogue build that owns it.
func (d *Desk) ActiveTable() string {
	s := d.store.Get()
	if !s.Locked {
		return ""
	}
	b, a := tableOf(s)
	if a != "" {
		return a
	}
	if t := followed(s); t != "" {
		return t
	}
	return b
}
