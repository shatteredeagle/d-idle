package points

// Store is the desk's own settings store; the respec town chore shares it so two Store values never race on one file.
func (d *Desk) Store() *Store { return d.store }
