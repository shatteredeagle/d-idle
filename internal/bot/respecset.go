package bot

// SetRespec installs the free-respec town chore wiring after New (the points desk exists only after the runner). Call it
// before the runner starts; nil keeps the chore inert.
func (r *Runner) SetRespec(d *RespecDeps) { r.d.Respec = d }
