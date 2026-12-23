package resource

import (
	"testing"

	"d2lod-bot/internal/env"
)

// The futile-trip gold step is held once, as town.futileGoldStep (card census3h): the trip trigger reads the town value.
// Two settings stand for two builds (the default and a poor-build override); neither may leave a second copy behind.
func TestFutileStepSingleSource(t *testing.T) {
	for _, step := range []int{100, 250} {
		e := env.DefaultTuning()
		e.Town.FutileGoldStep = step
		if got := FromEnv(e).FutileStep; got != step {
			t.Errorf("FutileStep = %d, want the town value %d", got, step)
		}
	}
	for _, k := range Knobs() {
		if k.Key == "resource.futileStep" {
			t.Error("resource.futileStep is registered again")
		}
	}
}

// The out-of-mana wait is held once, as resource.lowManaWaitMs; the fight loop reads the same value.
func TestLowManaWaitSingleSource(t *testing.T) {
	for _, ms := range []int{700, 1200} {
		e := env.DefaultTuning()
		e.Resource.LowManaWaitMs = ms
		if got := FromEnv(e).LowManaWaitMs; got != ms {
			t.Errorf("LowManaWaitMs = %d, want %d", got, ms)
		}
	}
	for _, k := range env.Knobs() {
		if k.Key == "combat.lowManaWaitMs" {
			t.Error("combat.lowManaWaitMs is registered again")
		}
	}
}

// The potion price gate is held once, as resource.kitPotionGold (card census3b): the bot's potion-trip and buy gates read it too.
func TestPotionGoldSingleSource(t *testing.T) {
	for _, g := range []int{30, 45} {
		e := env.DefaultTuning()
		e.Resource.KitPotionGold = g
		if got := FromEnv(e).KitPotionGold; got != g {
			t.Errorf("KitPotionGold = %d, want %d", got, g)
		}
	}
	for _, k := range env.Knobs() {
		if k.Key == "resource.potionTripMinGold" {
			t.Error("resource.potionTripMinGold is registered again")
		}
	}
}
