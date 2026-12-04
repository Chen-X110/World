package renderer

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"worldol-native/pkg/assets"
)

func rect(x0, y0, x1, y1 int) image.Rectangle {
	return image.Rect(x0, y0, x1, y1)
}

// DrawTransformedRegion draws src[rx:rx+rw, ry:ry+rh] with MIDP Sprite transform (0..7)
// onto dst using anchor mode:
//   anchorTopLeft (20): (dx, dy) is top-left of transformed region
//   anchorCenter  (3):  (dx, dy) is center of transformed region
//   anchorBottomC (33): (dx, dy) is bottom-center of transformed region
func DrawTransformedRegion(dst, src *ebiten.Image, rx, ry, rw, rh int, trans uint8, dx, dy float64, anchor int) {
	if dst == nil || src == nil || rw <= 0 || rh <= 0 {
		return
	}
	sb := src.Bounds()
	if rx < 0 || ry < 0 || rx+rw > sb.Dx() || ry+rh > sb.Dy() {
		return
	}
	sub := src.SubImage(image.Rect(rx, ry, rx+rw, ry+rh)).(*ebiten.Image)

	w := float64(rw)
	h := float64(rh)
	outW, outH := w, h
	if trans == assets.TransRot90 || trans == assets.TransRot270 || trans == assets.TransMirrorRot90 || trans == assets.TransMirrorRot270 {
		outW, outH = h, w
	}

	op := &ebiten.DrawImageOptions{}
	// Center around origin, apply transform, then shift back to transformed top-left [0..outW, 0..outH]
	op.GeoM.Translate(-w/2, -h/2)
	switch trans {
	case assets.TransNone:
	case assets.TransMirror:
		op.GeoM.Scale(-1, 1)
	case assets.TransMirrorRot180:
		op.GeoM.Scale(1, -1)
	case assets.TransRot180:
		op.GeoM.Rotate(math.Pi)
	case assets.TransRot90:
		op.GeoM.Rotate(math.Pi / 2)
	case assets.TransRot270:
		op.GeoM.Rotate(-math.Pi / 2)
	case assets.TransMirrorRot90:
		op.GeoM.Scale(-1, 1)
		op.GeoM.Rotate(math.Pi / 2)
	case assets.TransMirrorRot270:
		op.GeoM.Scale(-1, 1)
		op.GeoM.Rotate(-math.Pi / 2)
	}
	op.GeoM.Translate(outW/2, outH/2)

	switch anchor {
	case 3: // HCENTER | VCENTER
		op.GeoM.Translate(dx-outW/2, dy-outH/2)
	case 33: // HCENTER | BOTTOM
		op.GeoM.Translate(dx-outW/2, dy-outH)
	default: // 20: TOP | LEFT
		op.GeoM.Translate(dx, dy)
	}
	op.Filter = ebiten.FilterNearest
	dst.DrawImage(sub, op)
}
