// imgtool: pure-stdlib image helper for screenshot comparison.
//
//	imgtool resize <in> <out> <divisor>         downscale by integer divisor
//	imgtool up     <in> <out> <factor>          upscale nearest by integer factor
//	imgtool crop   <in> <out> <x> <y> <w> <h>   crop in source pixels
//	imgtool grid   <in> <out> <step> <mult>     overlay a labelled grid every `step` px, `mult` = upscale
//	imgtool side   <out> <in1> <in2>            place two images side by side
//	imgtool diff   <a> <b> <out> <sa> <sb>      scale each by sa/sb, diff them, heatmap + stats
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"sort"
	"strconv"
)

func die(format string, a ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", a...)
	os.Exit(1)
}

func load(path string) image.Image {
	f, err := os.Open(path)
	if err != nil {
		die("open %s: %v", path, err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		die("decode %s: %v", path, err)
	}
	return img
}

func save(path string, img image.Image) {
	f, err := os.Create(path)
	if err != nil {
		die("create %s: %v", path, err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		die("encode %s: %v", path, err)
	}
}

func resize(src image.Image, div int) *image.RGBA {
	if div < 1 {
		div = 1
	}
	b := src.Bounds()
	w, h := b.Dx()/div, b.Dy()/div
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			// box average over the div*div source block
			var r, g, bl, a uint32
			var n uint32
			for sy := 0; sy < div; sy++ {
				for sx := 0; sx < div; sx++ {
					px, py := b.Min.X+x*div+sx, b.Min.Y+y*div+sy
					if px >= b.Max.X || py >= b.Max.Y {
						continue
					}
					cr, cg, cb, ca := src.At(px, py).RGBA()
					r += cr
					g += cg
					bl += cb
					a += ca
					n++
				}
			}
			if n == 0 {
				continue
			}
			dst.Set(x, y, color.RGBA{
				R: uint8(r / n >> 8),
				G: uint8(g / n >> 8),
				B: uint8(bl / n >> 8),
				A: uint8(a / n >> 8),
			})
		}
	}
	return dst
}

func crop(src image.Image, x, y, w, h int) *image.RGBA {
	b := src.Bounds()
	r := image.Rect(x, y, x+w, y+h).Intersect(b)
	if r.Empty() {
		die("crop rect empty: %v intersect %v", image.Rect(x, y, x+w, y+h), b)
	}
	dst := image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	draw.Draw(dst, dst.Bounds(), src, r.Min, draw.Src)
	return dst
}

func side(a, b image.Image) *image.RGBA {
	ab, bb := a.Bounds(), b.Bounds()
	h := ab.Dy()
	if bb.Dy() > h {
		h = bb.Dy()
	}
	w := ab.Dx() + bb.Dx() + 8
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(dst, dst.Bounds(), &image.Uniform{color.RGBA{20, 20, 20, 255}}, image.Point{}, draw.Src)
	draw.Draw(dst, image.Rect(0, 0, ab.Dx(), ab.Dy()), a, ab.Min, draw.Src)
	draw.Draw(dst, image.Rect(ab.Dx()+8, 0, ab.Dx()+8+bb.Dx(), bb.Dy()), b, bb.Min, draw.Src)
	return dst
}

func atoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		die("bad int %q", s)
	}
	return n
}

func upscale(src image.Image, f int) *image.RGBA {
	if f < 1 {
		f = 1
	}
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx()*f, b.Dy()*f))
	for y := 0; y < b.Dy()*f; y++ {
		for x := 0; x < b.Dx()*f; x++ {
			dst.Set(x, y, src.At(b.Min.X+x/f, b.Min.Y+y/f))
		}
	}
	return dst
}

// grid draws a labelled ruler over the image. step and spp are in logical units:
// spp is how many source pixels one logical pixel occupies (e.g. 4.5), so lines
// land on logical multiples of step and labels print the logical coordinate.
func grid(src image.Image, step int, spp float64) *image.RGBA {
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Src)
	line := color.RGBA{0, 255, 255, 255}
	lbl := color.RGBA{255, 0, 128, 255}
	stepPx := float64(step) * spp
	for lx := 0; float64(lx)*spp < float64(b.Dx()); lx += step {
		x := int(float64(lx) * spp)
		for y := 0; y < b.Dy(); y++ {
			dst.Set(x, y, line)
		}
		drawTiny(dst, strconv.Itoa(lx), x+2, 2, lbl)
	}
	for ly := 0; float64(ly)*spp < float64(b.Dy()); ly += step {
		y := int(float64(ly) * spp)
		for x := 0; x < b.Dx(); x++ {
			dst.Set(x, y, line)
		}
		drawTiny(dst, strconv.Itoa(ly), 2, y+2, lbl)
	}
	_ = stepPx
	return dst
}

// drawTiny renders ASCII digits with a 3x5 bitmap font so grid labels stay legible.
var tinyFont = map[rune][5]uint8{
	'0': {7, 5, 5, 5, 7}, '1': {2, 6, 2, 2, 7}, '2': {7, 1, 7, 4, 7},
	'3': {7, 1, 7, 1, 7}, '4': {5, 5, 7, 1, 1}, '5': {7, 4, 7, 1, 7},
	'6': {7, 4, 7, 5, 7}, '7': {7, 1, 1, 1, 1}, '8': {7, 5, 7, 5, 7},
	'9': {7, 5, 7, 1, 7},
}

func drawTiny(dst *image.RGBA, s string, x, y int, c color.RGBA) {
	cx := x
	for _, r := range s {
		glyph, ok := tinyFont[r]
		if !ok {
			if r == ' ' {
				cx += 4
			}
			continue
		}
		for row := 0; row < 5; row++ {
			for col := 0; col < 3; col++ {
				if glyph[row]&(1<<uint(2-col)) != 0 {
					if image.Pt(cx+col, y+row).In(dst.Bounds()) {
						dst.Set(cx+col, y+row, c)
					}
				}
			}
		}
		cx += 4
	}
}

// diffLines compares two images after scaling so both land on the same canvas.
// It returns a heatmap (red = different) plus per-16px-band mismatch percentages.
func diffLines(a, b image.Image, sa, sb int) (*image.RGBA, string) {
	ha := upscale(a, sa)
	hb := upscale(b, sb)
	w := ha.Bounds().Dx()
	h := ha.Bounds().Dy()
	if hb.Bounds().Dx() < w {
		w = hb.Bounds().Dx()
	}
	if hb.Bounds().Dy() < h {
		h = hb.Bounds().Dy()
	}
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	band := 32 * sb
	if band < 1 {
		band = 32
	}
	type stat struct{ diff, total int }
	bands := make([]stat, h/band+1)
	totalDiff := 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r1, g1, b1, _ := ha.At(x, y).RGBA()
			r2, g2, b2, _ := hb.At(x, y).RGBA()
			d := absDiff(r1>>8, r2>>8) + absDiff(g1>>8, g2>>8) + absDiff(b1>>8, b2>>8)
			if d > 60 {
				out.Set(x, y, color.RGBA{255, 0, 0, 255})
				bands[y/band].diff++
				totalDiff++
			} else {
				out.Set(x, y, color.RGBA{uint8(r1 >> 9), uint8(g1 >> 9), uint8(b1 >> 9), 255})
			}
			bands[y/band].total++
		}
	}
	msg := fmt.Sprintf("canvas %dx%d  mismatched %d px (%.2f%%)\n", w, h, totalDiff, 100*float64(totalDiff)/float64(w*h))
	for i, s := range bands {
		if s.total == 0 {
			continue
		}
		pct := 100 * float64(s.diff) / float64(s.total)
		if pct >= 1 {
			msg += fmt.Sprintf("  y %3d-%3d (logical %3d-%3d): %5.1f%%\n",
				i*band/sb, (i+1)*band/sb, i*band/sb, (i+1)*band/sb, pct)
		}
	}
	return out, msg
}

func absDiff(a, b uint32) uint32 {
	if a > b {
		return a - b
	}
	return b - a
}

// probe reports the bounding box (in source pixels) of pixels inside rect whose
// colour is within tol of (r,g,b), plus how many matched.
func probe(src image.Image, x, y, w, h int, r, g, b int, tol int) (image.Rectangle, int) {
	r0 := image.Rect(x, y, x+w, y+h).Intersect(src.Bounds())
	bb := image.Rectangle{}
	n := 0
	for py := r0.Min.Y; py < r0.Max.Y; py++ {
		for px := r0.Min.X; px < r0.Max.X; px++ {
			cr, cg, cb, ca := src.At(px, py).RGBA()
			if ca == 0 {
				continue
			}
			if absInt(int(cr>>8), r) <= tol && absInt(int(cg>>8), g) <= tol && absInt(int(cb>>8), b) <= tol {
				n++
				if bb.Empty() {
					bb = image.Rect(px, py, px+1, py+1)
				} else {
					bb = bb.Union(image.Rect(px, py, px+1, py+1))
				}
			}
		}
	}
	return bb, n
}

func absInt(a, b int) int {
	if a > b {
		return a - b
	}
	return b - a
}

// fitScale resamples src to exactly w x h with bilinear filtering. Used to put
// device screenshots (e.g. 1440x2560) on the same canvas as engine captures
// (640x1136) so they can be diffed pixel by pixel.
func fitScale(src image.Image, w, h int) *image.RGBA {
	b := src.Bounds()
	sw, sh := b.Dx(), b.Dy()
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		fy := (float64(y)+0.5)*float64(sh)/float64(h) - 0.5
		y0 := int(fy)
		if fy < 0 {
			y0 = 0
		}
		y1 := y0 + 1
		if y1 >= sh {
			y1 = sh - 1
		}
		ty := fy - float64(y0)
		if ty < 0 {
			ty = 0
		}
		for x := 0; x < w; x++ {
			fx := (float64(x)+0.5)*float64(sw)/float64(w) - 0.5
			x0 := int(fx)
			if fx < 0 {
				x0 = 0
			}
			x1 := x0 + 1
			if x1 >= sw {
				x1 = sw - 1
			}
			tx := fx - float64(x0)
			if tx < 0 {
				tx = 0
			}
			r00, g00, b00, a00 := src.At(b.Min.X+x0, b.Min.Y+y0).RGBA()
			r10, g10, b10, a10 := src.At(b.Min.X+x1, b.Min.Y+y0).RGBA()
			r01, g01, b01, a01 := src.At(b.Min.X+x0, b.Min.Y+y1).RGBA()
			r11, g11, b11, a11 := src.At(b.Min.X+x1, b.Min.Y+y1).RGBA()
			lerp := func(a, b, c, d uint32) uint8 {
				v0 := float64(a)*(1-tx) + float64(b)*tx
				v1 := float64(c)*(1-tx) + float64(d)*tx
				return uint8((v0*(1-ty) + v1*ty) / 257)
			}
			out.Set(x, y, color.RGBA{
				lerp(r00, r10, r01, r11),
				lerp(g00, g10, g01, g11),
				lerp(b00, b10, b01, b11),
				lerp(a00, a10, a01, a11),
			})
		}
	}
	return out
}

func main() {
	if len(os.Args) < 3 {
		die("usage: imgtool resize|crop|side ...")
	}
	switch os.Args[1] {
	case "fit":
		if len(os.Args) != 6 {
			die("usage: imgtool fit <in> <out> <w> <h>")
		}
		save(os.Args[3], fitScale(load(os.Args[2]), atoi(os.Args[4]), atoi(os.Args[5])))
	case "resize":
		if len(os.Args) != 5 {
			die("usage: imgtool resize <in> <out> <divisor>")
		}
		save(os.Args[3], resize(load(os.Args[2]), atoi(os.Args[4])))
	case "crop":
		if len(os.Args) != 8 {
			die("usage: imgtool crop <in> <out> <x> <y> <w> <h>")
		}
		save(os.Args[3], crop(load(os.Args[2]), atoi(os.Args[4]), atoi(os.Args[5]), atoi(os.Args[6]), atoi(os.Args[7])))
	case "blend":
		if len(os.Args) != 6 {
			die("usage: imgtool blend <a> <b> <out> <alphaOfB>")
		}
		save(os.Args[4], blend(load(os.Args[2]), load(os.Args[3]), atoi(os.Args[5])))
	case "side":
		if len(os.Args) != 5 {
			die("usage: imgtool side <out> <in1> <in2>")
		}
		save(os.Args[2], side(load(os.Args[3]), load(os.Args[4])))
	case "up":
		if len(os.Args) != 5 {
			die("usage: imgtool up <in> <out> <factor>")
		}
		save(os.Args[3], upscale(load(os.Args[2]), atoi(os.Args[4])))
	case "grid":
		if len(os.Args) != 6 {
			die("usage: imgtool grid <in> <out> <stepLogical> <srcPxPerLogical>")
		}
		spp, err := strconv.ParseFloat(os.Args[5], 64)
		if err != nil {
			die("bad float %q", os.Args[5])
		}
		save(os.Args[3], grid(load(os.Args[2]), atoi(os.Args[4]), spp))
	case "diff":
		if len(os.Args) != 7 {
			die("usage: imgtool diff <a> <b> <out> <scaleA> <scaleB>")
		}
		out, msg := diffLines(load(os.Args[2]), load(os.Args[3]), atoi(os.Args[5]), atoi(os.Args[6]))
		save(os.Args[4], out)
		fmt.Print(msg)
	case "probe":
		if len(os.Args) != 12 {
			die("usage: imgtool probe <in> <x> <y> <w> <h> <r> <g> <b> <tol> <spp>")
		}
		box, n := probe(load(os.Args[2]), atoi(os.Args[3]), atoi(os.Args[4]), atoi(os.Args[5]), atoi(os.Args[6]),
			atoi(os.Args[7]), atoi(os.Args[8]), atoi(os.Args[9]), atoi(os.Args[10]))
		spp := 1.0
		if v, err := strconv.ParseFloat(os.Args[11], 64); err == nil && v > 0 {
			spp = v
		}
		if box.Empty() {
			fmt.Println("no pixels matched")
			return
		}
		fmt.Printf("bbox src=(%d,%d)-(%d,%d) logical=(%.1f,%.1f)-(%.1f,%.1f) w=%.1f h=%.1f  matched=%d\n",
			box.Min.X, box.Min.Y, box.Max.X, box.Max.Y,
			float64(box.Min.X)/spp, float64(box.Min.Y)/spp,
			float64(box.Max.X)/spp, float64(box.Max.Y)/spp,
			float64(box.Dx())/spp, float64(box.Dy())/spp, n)
	case "hist":
		if len(os.Args) != 8 {
			die("usage: imgtool hist <in> <lx> <ly> <lw> <lh> <spp>")
		}
		spp, err := strconv.ParseFloat(os.Args[7], 64)
		if err != nil {
			die("bad float %q", os.Args[7])
		}
		histPrint(load(os.Args[2]), atoi(os.Args[3]), atoi(os.Args[4]), atoi(os.Args[5]), atoi(os.Args[6]), spp)
	default:
		die("unknown command %q", os.Args[1])
	}
}

// histPrint prints the most frequent colours inside a logical rect.
func histPrint(src image.Image, lx, ly, lw, lh int, spp float64) {
	x0, y0 := int(float64(lx)*spp), int(float64(ly)*spp)
	x1, y1 := int(float64(lx+lw)*spp), int(float64(ly+lh)*spp)
	type ccount struct {
		r, g, b int
		n       int
	}
	counts := map[int]*ccount{}
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			cr, cg, cb, ca := src.At(x, y).RGBA()
			if ca == 0 {
				continue
			}
			key := int(cr>>11)<<22 | int(cg>>11)<<11 | int(cb>>11)
			c := counts[key]
			if c == nil {
				c = &ccount{int(cr >> 8), int(cg >> 8), int(cb >> 8), 0}
				counts[key] = c
			}
			c.n++
		}
	}
	list := make([]*ccount, 0, len(counts))
	for _, c := range counts {
		list = append(list, c)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].n > list[j].n })
	for i := 0; i < len(list) && i < 12; i++ {
		fmt.Printf("  rgb(%3d,%3d,%3d) x%d\n", list[i].r, list[i].g, list[i].b, list[i].n)
	}
}

// blend mixes b over a at pct/100 opacity, for eyeballing alignment drift.
func blend(a, b image.Image, pct int) *image.RGBA {
	ab := a.Bounds()
	bb := b.Bounds()
	w, h := ab.Dx(), ab.Dy()
	if bb.Dx() < w {
		w = bb.Dx()
	}
	if bb.Dy() < h {
		h = bb.Dy()
	}
	al := float64(pct) / 100
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r1, g1, b1, _ := a.At(ab.Min.X+x, ab.Min.Y+y).RGBA()
			r2, g2, b2, _ := b.At(bb.Min.X+x, bb.Min.Y+y).RGBA()
			mix := func(p, q uint32) uint8 {
				return uint8((float64(p>>8)*(1-al) + float64(q>>8)*al))
			}
			out.Set(x, y, color.RGBA{mix(r1, r2), mix(g1, g2), mix(b1, b2), 255})
		}
	}
	return out
}
