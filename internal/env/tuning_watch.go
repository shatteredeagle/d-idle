package env

import "os"

// PaletteFeedOn says whether a host offers the lossless tile-delta picture feed (docs/video-feed.md): on by default
// (the knob watch.paletteFeed was graduated 2026-11-28, card ledexec), the environment switch D2_PALETTE_FEED=0 turns it
// off (d2dview has no tuning file). Without a d2d frame ring the feed stays off by itself and the page keeps MJPEG.
func PaletteFeedOn() bool { return os.Getenv("D2_PALETTE_FEED") != "0" }
