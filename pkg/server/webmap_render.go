package server

import (
	"image"
	"image/color"
	"image/draw"
	"math"

	"worldol-native/pkg/assets"
)

// RenderMapPNG renders the current live map's ground + pixel layers into a
// plain Go image.Image using the same resolver-backed sprite data as the native
// client. It intentionally skips Ebitengine so it can serve PNG over HTTP.
func RenderMapPNG(res *assets.Resolver, m *assets.GameMap) *image.RGBA {
	if m == nil {
		return nil
	}
	out := image.NewRGBA(image.Rect(0, 0, m.Width, m.Height))
	// earth background
	draw.Draw(out, out.Bounds(), &image.Uniform{color.RGBA{38, 32, 28, 255}}, image.Point{}, draw.Src)

	imgs := make([]image.Image, len(m.Images))
	for i, ref := range m.Images {
		if g, err := res.LoadMapImage(ref); err == nil {
			imgs[i] = g
		}
	}

	// Tile layers (ground) first, in layer order.
	for li := range m.Layers {
		layer := &m.Layers[li]
		if layer.Kind != assets.LayerTile {
			continue
		}
		for r, row := range layer.Tiles {
			for c, tid16 := range row {
				tid := int(tid16)
				if tid < 0 || tid >= len(m.TileSet) {
					continue
				}
				te := m.TileSet[tid]
				if int(te.MapImgIndex) < 0 || int(te.MapImgIndex) >= len(imgs) || imgs[te.MapImgIndex] == nil {
					continue
				}
				drawTransformed(out, imgs[te.MapImgIndex], int(te.CoordX), int(te.CoordY),
					assets.MapTileSize, assets.MapTileSize, te.Transform, c*assets.MapTileSize, r*assets.MapTileSize, anchorTopLeft)
			}
		}
	}

	// Pixel layers (free-positioned decoration) next.
	for li := range m.Layers {
		layer := &m.Layers[li]
		if layer.Kind != assets.LayerPixel {
			continue
		}
		for _, p := range layer.Pixels {
			if int(p.ImgIndex) < 0 || int(p.ImgIndex) >= len(imgs) || imgs[p.ImgIndex] == nil {
				continue
			}
			drawTransformed(out, imgs[p.ImgIndex], 0, 0, imgs[p.ImgIndex].Bounds().Dx(), imgs[p.ImgIndex].Bounds().Dy(),
				p.Transform, int(p.X), int(p.Y), anchorTopLeft)
		}
	}
	return out
}

const (
	anchorTopLeft = 20
	anchorCenter  = 3
	anchorBottom  = 33
)

func drawTransformed(dst *image.RGBA, src image.Image, rx, ry, rw, rh int, trans uint8, dx, dy, anchor int) {
	if rw <= 0 || rh <= 0 {
		return
	}
	sb := src.Bounds()
	if rx < 0 || ry < 0 || rx+rw > sb.Max.X || ry+rh > sb.Max.Y {
		return
	}
	sub := image.NewRGBA(image.Rect(0, 0, rw, rh))
	draw.Draw(sub, sub.Bounds(), src, image.Point{rx, ry}, draw.Src)

	outW, outH := rw, rh
	rot := trans == assets.TransRot90 || trans == assets.TransRot270 || trans == assets.TransMirrorRot90 || trans == assets.TransMirrorRot270
	if rot {
		outW, outH = rh, rw
	}
	canvas := image.NewRGBA(image.Rect(0, 0, outW, outH))
	// sample with inverse transform (nearest neighbor)
	for oy := 0; oy < outH; oy++ {
		for ox := 0; ox < outW; ox++ {
			sx, sy := inverseSample(ox, oy, rw, rh, trans)
			if sx < 0 || sy < 0 || sx >= rw || sy >= rh {
				continue
			}
			canvas.SetRGBA(ox, oy, sub.RGBAAt(sx, sy))
		}
	}

	px, py := dx, dy
	switch anchor {
	case anchorCenter:
		px, py = dx-outW/2, dy-outH/2
	case anchorBottom:
		px, py = dx-outW/2, dy-outH
	}
	draw.Draw(dst, image.Rect(px, py, px+outW, py+outH), canvas, image.Point{}, draw.Over)
}

func inverseSample(ox, oy, rw, rh int, trans uint8) (int, int) {
	// Work in local coords centered on the tile, apply inverse of the forward
	// transform to find the source pixel. Forward transform matches ebiten GeoM.
	cx, cy := float64(ox)-float64(rw)/2, float64(oy)-float64(rh)/2
	rot := trans == assets.TransRot90 || trans == assets.TransRot270 || trans == assets.TransMirrorRot90 || trans == assets.TransMirrorRot270
	if rot {
		cx, cy = float64(ox)-float64(rh)/2, float64(oy)-float64(rw)/2
	}
	var fx, fy float64
	mirror := trans == assets.TransMirror || trans == assets.TransMirrorRot90 || trans == assets.TransMirrorRot270 || trans == assets.TransMirrorRot180
	switch trans {
	case assets.TransRot90:
		fx, fy = cy, -cx
	case assets.TransRot270:
		fx, fy = -cy, cx
	case assets.TransRot180:
		fx, fy = -cx, -cy
	case assets.TransMirror:
		fx, fy = -cx, cy
	case assets.TransMirrorRot180:
		fx, fy = cx, -cy
	case assets.TransMirrorRot90:
		fx, fy = cy, cx
	case assets.TransMirrorRot270:
		fx, fy = -cy, -cx
	default:
		fx, fy = cx, cy
	}
	_ = mirror
	sx := int(math.Round(fx + float64(rw)/2))
	sy := int(math.Round(fy + float64(rh)/2))
	return sx, sy
}
