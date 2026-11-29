package env

// To retire or graduate a knob, add ONE new file internal/env/retired_<group>_<name>.go containing
//
//	func init() { retire("group.name") }
//
// and do not edit the RetiredKnobs line in tuning.go: every branch that touched that line conflicted with every
// other. The file name is unique per knob, so two branches never touch the same path.
func retire(key string) { RetiredKnobs[key] = true }
