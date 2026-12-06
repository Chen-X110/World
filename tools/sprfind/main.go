// sprfind identifies which official common/<set>.png frame is painted inside a
// rectangle of a screenshot.
//
//	sprfind <shot.png> <scale> <x> <y> <w> <h>
//
// x/y/w/h are logical coordinates, scale is device pixels per logical pixel
// (4.5 for a 1440x2560 base.apk.1.1 shot on a 320x568 canvas). The tool
// downsamples the rect to logical resolution then scans every frame of every
// common set whose size is within ±4px and reports the best SAD matches.
package main

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"worldol-native/pkg/assets"
)

type cand struct {
	set, frame int
	sad        float64
}

func main() {
	if len(os.Args) != 7 {
		fmt.Println("usage: sprfind <shot.png> <scale> <x> <y> <w> <h>")
		os.Exit(1)
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Println("open:", err)
		os.Exit(1)
	}
	shot, err := png.Decode(f)
	f.Close()
	if err != nil {
		fmt.Println("decode:", err)
		os.Exit(1)
	}
	scale, _ := strconv.ParseFloat(os.Args[2], 64)
	x, _ := strconv.Atoi(os.Args[3])
	y, _ := strconv.Atoi(os.Args[4])
	w, _ := strconv.Atoi(os.Args[5])
	h, _ := strconv.Atoi(os.Args[6])

	assetsDir := os.Getenv("WORLDOL_ASSETS")
	if assetsDir == "" {
		assetsDir = "assets_pack"
	}
	res := assets.NewResolver(assets.NewLoader(assetsDir))

	// sample the logical rect with bilinear-ish point sampling inside each cell
	rect := make([][3]float64, w*h)
	for ly := 0; ly < h; ly++ {
		for lx := 0; lx < w; lx++ {
			sx := int(float64(x+lx)*scale + scale/2)
			sy := int(float64(y+ly)*scale + scale/2)
			r, g, b, _ := shot.At(sx, sy).RGBA()
			rect[ly*w+lx] = [3]float64{float64(r >> 8), float64(g >> 8), float64(b >> 8)}
		}
	}

	names, _ := filepath.Glob(filepath.Join(assetsDir, "common", "*.png"))
	var out []cand
	for _, p := range names {
		base := strings.TrimSuffix(filepath.Base(p), ".png")
		setID, err := strconv.Atoi(base)
		if err != nil {
			continue
		}
		img, frs, err := res.LoadCommonImageSet(setID)
		if err != nil || img == nil {
			continue
		}
		for fi, fr := range frs {
			if int(fr.W) > w+6 || int(fr.H) > h+6 || int(fr.W) < w-6 || int(fr.H) < h-6 {
				continue
			}
			var sum float64
			var n float64
			for ty := 0; ty < int(fr.H) && ty < h; ty++ {
				for tx := 0; tx < int(fr.W) && tx < w; tx++ {
					cr, cg, cb, ca := img.At(int(fr.X)+tx, int(fr.Y)+ty).RGBA()
					if ca < 0x8000 {
						continue
					}
					px := rect[ty*w+tx]
					dr := float64(cr>>8) - px[0]
					dg := float64(cg>>8) - px[1]
					db := float64(cb>>8) - px[2]
					sum += absf(dr) + absf(dg) + absf(db)
					n++
				}
			}
			if n < float64(w*h)*0.3 {
				continue
			}
			out = append(out, cand{set: setID, frame: fi, sad: sum / n})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].sad < out[j].sad })
	if len(out) == 0 {
		fmt.Println("no frame matched size window")
		return
	}
	for i := 0; i < len(out) && i < 10; i++ {
		fmt.Printf("  common/%d frame %-3d sad=%6.2f\n", out[i].set, out[i].frame, out[i].sad)
	}
}

func absf(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

var _ = image.Rect
