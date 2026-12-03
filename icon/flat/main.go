// Command flat draws the app's flat black-and-white icons: the 1024px
// application icons Windows shows, the development build's inverted one,
// and the tray artwork. It is pure black and white, and runs on any
// platform, unlike ./icon, which needs a Mac for the Liquid Glass layers.
//
// Run it from the repository root:
//
//	go run ./icon/flat
package main

import (
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"
)

type rgba struct{ r, g, b, a float64 }

var (
	black = rgba{0, 0, 0, 1}
	white = rgba{1, 1, 1, 1}
	clear = rgba{}
)

const (
	tileRadius   = 0.225
	recordRadius = 0.385
	holeRadius   = 0.072
	grooveRadius = 0.300
	grooveWidth  = 0.011
)

// mainIcon is candidate 1: a white record on a black rounded tile.
func mainIcon(x, y float64) rgba {
	c := clear
	if roundedTile(x, y) {
		c = black
	}
	d := math.Hypot(x-0.5, y-0.5)
	if d <= recordRadius {
		c = white
	}
	if d <= holeRadius {
		c = black
	}
	if groove(x, y, d, grooveRadius, grooveWidth) {
		c = black
	}
	return c
}

// devIcon inverts the tile, so a development build is apart at a glance.
func devIcon(x, y float64) rgba {
	c := clear
	if roundedTile(x, y) {
		c = white
	}
	d := math.Hypot(x-0.5, y-0.5)
	if d <= recordRadius {
		c = black
	}
	if d <= holeRadius {
		c = white
	}
	if groove(x, y, d, grooveRadius, grooveWidth) {
		c = white
	}
	return c
}

// trayIcon keeps a white record inside a black rim: it reads on both a
// light and a dark notification area, where a solid black tile does not.
func trayIcon(x, y float64) rgba {
	c := clear
	d := math.Hypot(x-0.5, y-0.5)
	if d <= 0.440 {
		c = black
	}
	if d <= 0.375 {
		c = white
	}
	if d <= 0.105 {
		c = black
	}
	if groove(x, y, d, 0.270, 0.045) {
		c = black
	}
	return c
}

// trayTemplate is macOS's monochrome template: the system tints its alpha.
func trayTemplate(x, y float64) rgba {
	c := clear
	d := math.Hypot(x-0.5, y-0.5)
	if d <= 0.440 {
		c = black
	}
	if d <= 0.105 {
		c = clear
	}
	return c
}

func roundedTile(x, y float64) bool {
	half := 0.5
	qx := math.Abs(x-0.5) - half + tileRadius
	qy := math.Abs(y-0.5) - half + tileRadius
	dist := math.Hypot(math.Max(qx, 0), math.Max(qy, 0)) + math.Min(math.Max(qx, qy), 0) - tileRadius
	return dist <= 0
}

// groove reports whether p is on the record's lower-right groove arc.
func groove(x, y, d, radius, width float64) bool {
	if math.Abs(d-radius) > width/2 {
		return false
	}
	deg := math.Atan2(y-0.5, x-0.5) * 180 / math.Pi
	return deg >= 12 && deg <= 104
}

// render samples each pixel 4×4, writing the averaged coverage.
func render(size int, paint func(x, y float64) rgba) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	const n = 4
	for py := 0; py < size; py++ {
		for px := 0; px < size; px++ {
			var r, g, b, a float64
			for j := 0; j < n; j++ {
				for i := 0; i < n; i++ {
					x := (float64(px) + (float64(i)+0.5)/n) / float64(size)
					y := (float64(py) + (float64(j)+0.5)/n) / float64(size)
					s := paint(x, y)
					r += s.r * s.a
					g += s.g * s.a
					b += s.b * s.a
					a += s.a
				}
			}
			if a == 0 {
				img.SetNRGBA(px, py, color.NRGBA{})
				continue
			}
			// r, g and b are premultiplied by alpha; divide by the alpha
			// sum for the straight color, and by the samples for alpha.
			img.SetNRGBA(px, py, color.NRGBA{
				R: uint8(math.Round(r / a * 255)),
				G: uint8(math.Round(g / a * 255)),
				B: uint8(math.Round(b / a * 255)),
				A: uint8(math.Round(a / (n * n) * 255)),
			})
		}
	}
	return img
}

func save(path string, img image.Image) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		log.Fatal(err)
	}
	f, err := os.Create(path)
	if err != nil {
		log.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
	if err := f.Close(); err != nil {
		log.Fatal(err)
	}
}

// preview shows the icons over light and dark grounds, the tray close up.
func preview() *image.NRGBA {
	const cell, pad = 320, 40
	out := image.NewNRGBA(image.Rect(0, 0, cell*2+pad*3, 300+pad*2))
	grounds := []color.NRGBA{{240, 240, 242, 255}, {26, 26, 30, 255}}
	main := render(192, mainIcon)
	for g, ground := range grounds {
		x0 := pad + g*(cell+pad)
		for y := 0; y < out.Bounds().Dy(); y++ {
			for x := x0; x < x0+cell; x++ {
				out.SetNRGBA(x, y, ground)
			}
		}
		blit(out, main, x0+16, pad+16, 1)
		blit(out, render(64, trayIcon), x0+216, pad+24, 1)
		blit(out, render(32, trayIcon), x0+240, pad+112, 1)
		blit(out, render(64, trayIcon), x0+16, pad+224, 1)
		blit(out, render(32, trayIcon), x0+96, pad+240, 1)
		blit(out, render(16, trayIcon), x0+144, pad+248, 1)
	}
	return out
}

func blit(dst *image.NRGBA, src image.Image, x0, y0, scale int) {
	if scale <= 0 {
		scale = 1
	}
	b := src.Bounds()
	for y := 0; y < b.Dy()*scale; y++ {
		for x := 0; x < b.Dx()*scale; x++ {
			c := color.NRGBAModel.Convert(src.At(b.Min.X+x/scale, b.Min.Y+y/scale)).(color.NRGBA)
			if c.A == 0 {
				continue
			}
			dst.SetNRGBA(x0+x, y0+y, c)
		}
	}
}

func main() {
	save("resources/icon.png", render(1024, mainIcon))
	save("resources/icon-dev.png", render(1024, devIcon))
	save("website/public/icon.png", render(1024, mainIcon))
	save("internal/app/tray/tray.png", render(64, trayIcon))
	save("internal/app/tray/tray-template.png", render(36, trayTemplate))
	save("icon/preview.png", preview())
}
