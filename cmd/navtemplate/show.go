package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

// showCmd prints one template's walk grid as ASCII to the terminal (for looking at a failure; never committed):
// '.' open, '#' blocked on the worst variant, 'd' door tile, 'w' warp tile, '+' open only on the best variant.
func showCmd(args []string) error {
	fs := flag.NewFlagSet("show", flag.ExitOnError)
	mpqDir := fs.String("mpq", defaultMPQ(), "folder with the game's MPQs ($D2_MPQ_DIR)")
	def := fs.Int("def", 0, "LvlPrest def")
	file := fs.Int("file", 0, "file slot")
	levelType := fs.Int("type", 0, "level type when the def has no LevelId (0: best fit)")
	fs.Parse(args)
	g, err := openGame(*mpqDir)
	if err != nil {
		return err
	}
	tb, err := loadTables(g)
	if err != nil {
		return err
	}
	l := newLib(g, tb)
	if *levelType > 0 {
		l.defType[*def], l.typeHow[*def] = *levelType, "flag"
	}
	c, _, err := l.template(*def, *file)
	if err != nil {
		return err
	}
	mark := map[int]byte{}
	for _, d := range c.Doors {
		mark[d.Y*1000+d.X] = 'd'
	}
	for _, w := range c.Warps {
		mark[w.Y*1000+w.X] = 'w'
	}
	fmt.Fprintf(os.Stdout, "def %d %q file %d: %dx%d subtiles, type %d (%s)\n", *def, tb.prestDef[*def].Name, *file, c.W, c.H, l.typeOf(*def), l.typeHow[*def])
	for y := 0; y < c.H; y++ {
		var b strings.Builder
		for x := 0; x < c.W; x++ {
			ch := byte('.')
			switch {
			case mark[(y/5)*1000+x/5] != 0 && !c.Worst[y*c.W+x]:
				ch = mark[(y/5)*1000+x/5]
			case c.Worst[y*c.W+x] && !c.Best[y*c.W+x]:
				ch = '+'
			case c.Worst[y*c.W+x]:
				ch = '#'
			}
			b.WriteByte(ch)
		}
		fmt.Println(b.String())
	}
	return nil
}
