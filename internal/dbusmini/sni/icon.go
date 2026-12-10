package sni

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	"image/png"
	"sync"
)

// iconPNG is the repo's app icon (assets/branding/final/icon-512.png), scaled in code to the sizes a tray wants. The
// copy lives here because go:embed cannot reach outside the package folder.
//
//go:embed icon-512.png
var iconPNG []byte

// Icon kinds, the same words as the tray's (cmd/didlebundle/tray.go).
const (
	KindIdle      = "idle"
	KindBusy      = "busy" // starting or stopping: dimmed like idle, with a small blue-grey dot
	KindOK        = "ok"
	KindAttention = "attention"
	KindError     = "error"
)

// Pixmap is one IconPixmap entry: ARGB32 in network byte order (A, R, G, B per pixel), as the StatusNotifierItem
// specification asks.
type Pixmap struct {
	W, H int32
	Data []byte
}

var (
	baseOnce sync.Once
	base     *image.NRGBA
	baseErr  error
)

func loadBase() (*image.NRGBA, error) {
	baseOnce.Do(func() {
		img, err := png.Decode(bytes.NewReader(iconPNG))
		if err != nil {
			baseErr = err
			return
		}
		b := img.Bounds()
		base = image.NewNRGBA(b)
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				base.Set(x, y, img.At(x, y))
			}
		}
	})
	return base, baseErr
}

// scale shrinks src to n by n with a box filter on premultiplied colour (the standard library has no scaler).
func scale(src *image.NRGBA, n int) *image.NRGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	out := image.NewNRGBA(image.Rect(0, 0, n, n))
	for oy := 0; oy < n; oy++ {
		y0, y1 := oy*h/n, (oy+1)*h/n
		for ox := 0; ox < n; ox++ {
			x0, x1 := ox*w/n, (ox+1)*w/n
			var r, g, bl, a, cnt uint64
			for y := y0; y < y1; y++ {
				for x := x0; x < x1; x++ {
					c := src.NRGBAAt(b.Min.X+x, b.Min.Y+y)
					al := uint64(c.A)
					r += uint64(c.R) * al
					g += uint64(c.G) * al
					bl += uint64(c.B) * al
					a += al
					cnt++
				}
			}
			if a == 0 || cnt == 0 {
				continue
			}
			out.SetNRGBA(ox, oy, color.NRGBA{uint8(r / a), uint8(g / a), uint8(bl / a), uint8(a / cnt)})
		}
	}
	return out
}

// Pixmaps renders the icon for a kind at 22 and 44 pixels. mono gives a single light colour keeping the shape (alpha),
// for panels that recolour symbolic icons.
func Pixmaps(kind string, mono bool) ([]Pixmap, error) {
	src, err := loadBase()
	if err != nil {
		return nil, err
	}
	var out []Pixmap
	for _, n := range []int{22, 44} {
		img := scale(src, n)
		style(img, kind, mono)
		out = append(out, Pixmap{int32(n), int32(n), argb(img)})
	}
	return out, nil
}

// style tints the icon by kind: idle and busy are dimmed and grey, busy, attention and error get a dot in the lower right corner.
func style(img *image.NRGBA, kind string, mono bool) {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.NRGBAAt(x, y)
			if c.A == 0 {
				continue
			}
			if mono {
				c.R, c.G, c.B = 0xe6, 0xe6, 0xe6
			}
			if kind == KindIdle || kind == KindBusy {
				l := uint8((uint32(c.R)*30 + uint32(c.G)*59 + uint32(c.B)*11) / 100)
				c = color.NRGBA{l, l, l, uint8(uint32(c.A) * 6 / 10)}
			}
			img.SetNRGBA(x, y, c)
		}
	}
	var dot color.NRGBA
	switch kind {
	case KindAttention:
		dot = color.NRGBA{0xff, 0x9f, 0x0a, 0xff}
	case KindError:
		dot = color.NRGBA{0xe5, 0x39, 0x35, 0xff}
	case KindBusy:
		dot = color.NRGBA{0x8a, 0xa4, 0xc8, 0xff}
	default:
		return
	}
	n := b.Dx()
	r := n * 3 / 10
	cx, cy := n-r, n-r
	for y := cy - r; y <= cy+r; y++ {
		for x := cx - r; x <= cx+r; x++ {
			if (x-cx)*(x-cx)+(y-cy)*(y-cy) <= r*r && image.Pt(x, y).In(b) {
				img.SetNRGBA(x, y, dot)
			}
		}
	}
}

func argb(img *image.NRGBA) []byte {
	b := img.Bounds()
	out := make([]byte, 0, b.Dx()*b.Dy()*4)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.NRGBAAt(x, y)
			out = append(out, c.A, c.R, c.G, c.B)
		}
	}
	return out
}
