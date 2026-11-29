// Command genassets draws the program icons (a shield with a keyhole) and
// writes them as .ico files:
//
//	internal/assets/icons/*.ico   tray icons in the four status colours
//	winres/app.ico                the icon embedded in PortableVPN.exe
//	extension/icons/*.png         browser extension icons
//
// Run it with: go run ./tools/genassets
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

type rgb struct{ r, g, b float64 }

var (
	indigo = rgb{79, 70, 229}
	gray   = rgb{128, 136, 154}
	amber  = rgb{217, 119, 6}
	green  = rgb{22, 163, 74}
	red    = rgb{220, 38, 38}
)

type point struct{ x, y float64 }

// The shield outline in a 64x64 design grid.
func shieldPolygon() []point {
	var pts []point
	pts = append(pts, point{32, 3}, point{55, 11.5}, point{55, 30})
	pts = append(pts, cubic(point{55, 30}, point{55, 44.5}, point{45, 55}, point{32, 61}, 40)...)
	pts = append(pts, cubic(point{32, 61}, point{19, 55}, point{9, 44.5}, point{9, 30}, 40)...)
	pts = append(pts, point{9, 11.5})
	return pts
}

func cubic(p0, p1, p2, p3 point, n int) []point {
	var out []point
	for i := 1; i <= n; i++ {
		t := float64(i) / float64(n)
		u := 1 - t
		out = append(out, point{
			u*u*u*p0.x + 3*u*u*t*p1.x + 3*u*t*t*p2.x + t*t*t*p3.x,
			u*u*u*p0.y + 3*u*u*t*p1.y + 3*u*t*t*p2.y + t*t*t*p3.y,
		})
	}
	return out
}

func inPolygon(pts []point, x, y float64) bool {
	in := false
	j := len(pts) - 1
	for i := range pts {
		a, b := pts[i], pts[j]
		if (a.y > y) != (b.y > y) && x < (b.x-a.x)*(y-a.y)/(b.y-a.y)+a.x {
			in = !in
		}
		j = i
	}
	return in
}

// inKeyhole tests the keyhole, scaled by k around the shield centre.
func inKeyhole(x, y, k float64) bool {
	cx, cy := 32.0, 30.0
	x = cx + (x-cx)/k
	y = cy + (y-cy)/k
	if math.Hypot(x-32, y-26.5) <= 7.2 {
		return true
	}
	return inPolygon([]point{{28.6, 30}, {35.4, 30}, {37.6, 44.5}, {26.4, 44.5}}, x, y)
}

func render(size int, c rgb) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	shield := shieldPolygon()
	k := 1.0
	if size < 32 {
		k = 1.18 // a bigger keyhole stays visible at 16 px
	}
	const ss = 8
	scale := 64.0 / float64(size)
	for py := 0; py < size; py++ {
		for px := 0; px < size; px++ {
			var cs, ck float64
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					x := (float64(px) + (float64(sx)+0.5)/ss) * scale
					y := (float64(py) + (float64(sy)+0.5)/ss) * scale
					if inPolygon(shield, x, y) {
						cs++
						if inKeyhole(x, y, k) {
							ck++
						}
					}
				}
			}
			cs /= ss * ss
			ck /= ss * ss
			if cs == 0 {
				continue
			}
			// Vertical gradient: lighter at the top.
			t := (float64(py) + 0.5) / float64(size)
			shade := 1.18 - 0.30*t
			sr := math.Min(255, c.r*shade)
			sg := math.Min(255, c.g*shade)
			sb := math.Min(255, c.b*shade)
			// Premultiplied mix of shield colour and white keyhole.
			r := (cs-ck)*sr + ck*255
			g := (cs-ck)*sg + ck*255
			b := (cs-ck)*sb + ck*255
			img.SetNRGBA(px, py, color.NRGBA{
				R: uint8(math.Round(r / cs)),
				G: uint8(math.Round(g / cs)),
				B: uint8(math.Round(b / cs)),
				A: uint8(math.Round(cs * 255)),
			})
		}
	}
	return img
}

// encodeICO writes a Windows icon. Sizes below 256 are stored as 32-bit
// DIBs (understood by every Windows version), 256 as PNG.
func encodeICO(images []*image.NRGBA) []byte {
	var entries, data bytes.Buffer
	offset := 6 + 16*len(images)
	for _, img := range images {
		w := img.Bounds().Dx()
		var blob []byte
		if w >= 256 {
			var b bytes.Buffer
			png.Encode(&b, img)
			blob = b.Bytes()
		} else {
			blob = dib(img)
		}
		dim := byte(w)
		if w >= 256 {
			dim = 0
		}
		entries.Write([]byte{dim, dim, 0, 0})
		binary.Write(&entries, binary.LittleEndian, uint16(1))  // planes
		binary.Write(&entries, binary.LittleEndian, uint16(32)) // bit count
		binary.Write(&entries, binary.LittleEndian, uint32(len(blob)))
		binary.Write(&entries, binary.LittleEndian, uint32(offset))
		offset += len(blob)
		data.Write(blob)
	}
	var out bytes.Buffer
	binary.Write(&out, binary.LittleEndian, []uint16{0, 1, uint16(len(images))})
	out.Write(entries.Bytes())
	out.Write(data.Bytes())
	return out.Bytes()
}

func dib(img *image.NRGBA) []byte {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	maskStride := ((w + 31) / 32) * 4
	var b bytes.Buffer
	binary.Write(&b, binary.LittleEndian, struct {
		Size, Width, Height int32
		Planes, BitCount    uint16
		Compression, Image  uint32
		XPPM, YPPM          int32
		ClrUsed, ClrImp     uint32
	}{40, int32(w), int32(2 * h), 1, 32, 0, uint32(w*h*4 + maskStride*h), 0, 0, 0, 0})
	for y := h - 1; y >= 0; y-- { // bottom-up rows, BGRA
		for x := 0; x < w; x++ {
			c := img.NRGBAAt(x, y)
			b.Write([]byte{c.B, c.G, c.R, c.A})
		}
	}
	mask := make([]byte, maskStride*h) // alpha channel is used; mask all zero
	for y := h - 1; y >= 0; y-- {
		for x := 0; x < w; x++ {
			if img.NRGBAAt(x, y).A == 0 {
				row := h - 1 - y
				mask[row*maskStride+x/8] |= 0x80 >> (x % 8)
			}
		}
	}
	b.Write(mask)
	return b.Bytes()
}

func write(path string, sizes []int, c rgb) {
	var imgs []*image.NRGBA
	for _, s := range sizes {
		imgs = append(imgs, render(s, c))
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		panic(err)
	}
	if err := os.WriteFile(path, encodeICO(imgs), 0o644); err != nil {
		panic(err)
	}
	fmt.Println("wrote", path)
}

func main() {
	tray := []int{16, 20, 24, 32, 40, 48, 64}
	write("internal/assets/icons/tray-off.ico", tray, gray)
	write("internal/assets/icons/tray-busy.ico", tray, amber)
	write("internal/assets/icons/tray-on.ico", tray, green)
	write("internal/assets/icons/tray-warn.ico", tray, red)
	write("winres/app.ico", []int{16, 20, 24, 32, 40, 48, 64, 128, 256}, indigo)

	writePNG("docs/icon.png", 256, indigo)

	// Browser extension icons: the app icon and the toolbar status icons.
	for _, size := range []int{16, 32, 48, 96, 128} {
		writePNG(fmt.Sprintf("extension/icons/icon-%d.png", size), size, indigo)
	}
	for name, c := range map[string]rgb{"off": gray, "busy": amber, "on": green, "warn": red} {
		for _, size := range []int{16, 32} {
			writePNG(fmt.Sprintf("extension/icons/%s-%d.png", name, size), size, c)
		}
	}
}

func writePNG(path string, size int, c rgb) {
	var b bytes.Buffer
	if err := png.Encode(&b, render(size, c)); err != nil {
		panic(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		panic(err)
	}
	if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
		panic(err)
	}
	fmt.Println("wrote", path)
}
