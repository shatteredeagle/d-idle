package d2dmerc

import (
	"errors"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/merc"
)

var errNotWired = errors.New("d2dmerc: ParseOffers is not wired")

// ParseOffers is stubbed in the red commit.
func ParseOffers([]d2dctl.MenuLine) ([]merc.HireOffer, error) { return nil, errNotWired }

// Affordable is stubbed in the red commit.
func Affordable([]merc.HireOffer, int) []merc.HireOffer { return nil }
