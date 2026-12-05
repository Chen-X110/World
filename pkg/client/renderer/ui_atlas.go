package renderer

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"worldol-native/pkg/assets"
)

// UIAtlas caches official common/*.png + .fr UI spritesheets (508, 510, 701, 707, 216, 237, 238, 2)
// and item grade backIcons (common/ic0.png..ic5.png)
// so every HUD icon, frame, button, HP/MP bar, currency icon, and pixel number uses authentic WorldOL art.
type UIAtlas struct {
	res       *assets.Resolver
	sets      map[int]*cachedImgSet
	backIcons [6]*ebiten.Image
	backReady bool
}

func NewUIAtlas(res *assets.Resolver) *UIAtlas {
	return &UIAtlas{
		res:  res,
		sets: make(map[int]*cachedImgSet, 16),
	}
}

// DrawBackIcon draws official item rarity backdrop common/ic<grade>.png (0..5) centered at (cx, cy),
// matching GameView.getBackIcon + GIcon.paint (GIcon.java:168-174).
func (a *UIAtlas) DrawBackIcon(screen *ebiten.Image, grade int, cx, cy float64) {
	if a == nil || grade < 0 || grade >= len(a.backIcons) {
		return
	}
	if !a.backReady {
		a.backReady = true
		for i := 0; i < len(a.backIcons); i++ {
			if img, err := a.res.Loader().LoadPNG(fmt.Sprintf("common/ic%d.png", i)); err == nil && img != nil {
				a.backIcons[i] = ebiten.NewImageFromImage(img)
			}
		}
	}
	bi := a.backIcons[grade]
	if bi == nil {
		return
	}
	b := bi.Bounds()
	DrawTransformedRegion(screen, bi, 0, 0, b.Dx(), b.Dy(), assets.TransNone, cx, cy, 3)
}

func (a *UIAtlas) get(id int) *cachedImgSet {
	if a == nil || id <= 0 {
		return nil
	}
	if s, ok := a.sets[id]; ok {
		return s
	}
	goImg, frs, err := a.res.LoadCommonImageSet(id)
	if err != nil || goImg == nil {
		a.sets[id] = nil
		return nil
	}
	s := &cachedImgSet{img: ebiten.NewImageFromImage(goImg), frames: frs}
	a.sets[id] = s
	return s
}

func (a *UIAtlas) DrawFrame(screen *ebiten.Image, setID, frameIdx int, x, y float64, trans uint8, anchor int) {
	s := a.get(setID)
	if s == nil || s.img == nil {
		return
	}
	if frameIdx >= 0 && frameIdx < len(s.frames) {
		fr := s.frames[frameIdx]
		DrawTransformedRegion(screen, s.img, int(fr.X), int(fr.Y), int(fr.W), int(fr.H), trans, x, y, anchor)
	} else if len(s.frames) == 0 {
		b := s.img.Bounds()
		DrawTransformedRegion(screen, s.img, 0, 0, b.Dx(), b.Dy(), trans, x, y, anchor)
	}
}

// DrawFrameScaled stretches or scales a frame from setID into exact rectangle (x, y, w, h).
func (a *UIAtlas) DrawFrameScaled(screen *ebiten.Image, setID, frameIdx int, x, y, w, h float64) {
	s := a.get(setID)
	if s == nil || s.img == nil || w <= 0 || h <= 0 {
		return
	}
	var sx, sy, sw, sh int
	if frameIdx >= 0 && frameIdx < len(s.frames) {
		fr := s.frames[frameIdx]
		sx, sy, sw, sh = int(fr.X), int(fr.Y), int(fr.W), int(fr.H)
	} else {
		b := s.img.Bounds()
		sw, sh = b.Dx(), b.Dy()
	}
	if sw <= 0 || sh <= 0 {
		return
	}
	sub := s.img.SubImage(rect(sx, sy, sx+sw, sy+sh)).(*ebiten.Image)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(w/float64(sw), h/float64(sh))
	op.GeoM.Translate(x, y)
	op.Filter = ebiten.FilterNearest
	screen.DrawImage(sub, op)
}

// DrawFrameClippedW draws the leftmost fraction [0..ratio] of a bar frame (for HP/MP/EXP bars).
func (a *UIAtlas) DrawFrameClippedW(screen *ebiten.Image, setID, frameIdx int, x, y, ratio float64) {
	if ratio <= 0 {
		return
	}
	if ratio > 1 {
		ratio = 1
	}
	s := a.get(setID)
	if s == nil || s.img == nil || frameIdx < 0 || frameIdx >= len(s.frames) {
		return
	}
	fr := s.frames[frameIdx]
	dw := int(float64(fr.W) * ratio)
	if dw <= 0 {
		return
	}
	DrawTransformedRegion(screen, s.img, int(fr.X), int(fr.Y), dw, int(fr.H), assets.TransNone, x, y, 20)
}

// DrawPixelDigits draws numeric strings using official common/238.png (gold combat power)
// or common/1002.png (crisp 6x7 white/black pixel digits for level & minimap coords).
func (a *UIAtlas) DrawPixelDigits(screen *ebiten.Image, setID int, numStr string, x, y float64) {
	a.drawPixelDigitsImpl(screen, setID, numStr, x, y, false)
}

func (a *UIAtlas) DrawPixelDigitsCentered(screen *ebiten.Image, setID int, numStr string, cx, y float64) {
	a.drawPixelDigitsImpl(screen, setID, numStr, cx, y, true)
}

func (a *UIAtlas) drawPixelDigitsImpl(screen *ebiten.Image, setID int, numStr string, x, y float64, centered bool) {
	s := a.get(setID)
	if s == nil || s.img == nil {
		return
	}
	measureW := func() float64 {
		tw := 0.0
		for i := 0; i < len(numStr); i++ {
			ch := numStr[i]
			if ch >= '0' && ch <= '9' {
				idx := int(ch - '0')
				if idx < len(s.frames) {
					tw += float64(s.frames[idx].W)
				}
			} else if ch == '/' && len(s.frames) > 10 {
				tw += float64(s.frames[10].W)
			} else if ch == '+' && len(s.frames) > 11 {
				tw += float64(s.frames[11].W)
			} else if ch == '-' && len(s.frames) > 12 {
				tw += float64(s.frames[12].W)
			} else {
				tw += 4
			}
		}
		return tw
	}
	cx := x
	if centered {
		cx = x - measureW()/2
	}
	for i := 0; i < len(numStr); i++ {
		ch := numStr[i]
		idx := -1
		if ch >= '0' && ch <= '9' {
			idx = int(ch - '0')
		} else if ch == '/' && len(s.frames) > 10 {
			idx = 10
		} else if ch == '+' && len(s.frames) > 11 {
			idx = 11
		} else if ch == '-' && len(s.frames) > 12 {
			idx = 12
		}
		if idx >= 0 && idx < len(s.frames) {
			fr := s.frames[idx]
			DrawTransformedRegion(screen, s.img, int(fr.X), int(fr.Y), int(fr.W), int(fr.H), assets.TransNone, cx, y, 20)
			cx += float64(fr.W)
		} else {
			cx += 4
		}
	}
}

// DrawOfficialWindow renders an authentic WorldOL dark-blue floral panel with 701.png
// 9-slice gold borders, translucent filigree corner ornaments, and optional title banner.
func (a *UIAtlas) DrawOfficialWindow(screen *ebiten.Image, x, y, w, h int, title string) {
	// 1. Deep authentic WorldOL slate-navy backdrop (matching 42.ui: 0xFF282E42)
	vector.DrawFilledRect(screen, float32(x+3), float32(y+3), float32(w-6), float32(h-6), color.RGBA{40, 46, 66, 246}, false)

	// 2. Subtle official filigree floral corner ornaments (701 frame 4) in all 4 corners
	s := a.get(701)
	if s != nil && s.img != nil && len(s.frames) > 4 {
		fr := s.frames[4]
		fw, fh := int(fr.W), int(fr.H)
		if fw > w/2 {
			fw = w / 2
		}
		if fh > h/2 {
			fh = h / 2
		}
		if fw > 0 && fh > 0 {
			sub := s.img.SubImage(rect(int(fr.X), int(fr.Y), int(fr.X)+fw, int(fr.Y)+fh)).(*ebiten.Image)
			// Top-left subtle filigree
			op := &ebiten.DrawImageOptions{}
			op.ColorScale.ScaleAlpha(0.14)
			op.GeoM.Translate(float64(x+6), float64(y+6))
			screen.DrawImage(sub, op)
			// Top-right mirrored
			op2 := &ebiten.DrawImageOptions{}
			op2.ColorScale.ScaleAlpha(0.14)
			op2.GeoM.Scale(-1, 1)
			op2.GeoM.Translate(float64(x+w-6), float64(y+6))
			screen.DrawImage(sub, op2)
			// Bottom-left flipped Y
			op3 := &ebiten.DrawImageOptions{}
			op3.ColorScale.ScaleAlpha(0.14)
			op3.GeoM.Scale(1, -1)
			op3.GeoM.Translate(float64(x+6), float64(y+h-6))
			screen.DrawImage(sub, op3)
			// Bottom-right rotated 180
			op4 := &ebiten.DrawImageOptions{}
			op4.ColorScale.ScaleAlpha(0.14)
			op4.GeoM.Scale(-1, -1)
			op4.GeoM.Translate(float64(x+w-6), float64(y+h-6))
			screen.DrawImage(sub, op4)
		}
	}

	// 3. Official 701.png 9-slice gold/bronze border (top/bottom bar=frame 1, left/right side=frame 2, corner=frame 0)
	if s != nil && s.img != nil && len(s.frames) > 2 {
		// Top & bottom bars
		topFr := s.frames[1]
		if topFr.W > 0 {
			for px := x + 10; px < x+w-10; px += int(topFr.W) {
				dw := int(topFr.W)
				if px+dw > x+w-10 {
					dw = x + w - 10 - px
				}
				DrawTransformedRegion(screen, s.img, int(topFr.X), int(topFr.Y), dw, int(topFr.H), assets.TransNone, float64(px), float64(y), 20)
				DrawTransformedRegion(screen, s.img, int(topFr.X), int(topFr.Y), dw, int(topFr.H), assets.TransMirrorRot180, float64(px), float64(y+h-int(topFr.H)), 20)
			}
		}
		// Left & right sides
		sideFr := s.frames[2]
		if sideFr.H > 0 {
			for py := y + 10; py < y+h-10; py += int(sideFr.H) {
				dh := int(sideFr.H)
				if py+dh > y+h-10 {
					dh = y + h - 10 - py
				}
				DrawTransformedRegion(screen, s.img, int(sideFr.X), int(sideFr.Y), int(sideFr.W), dh, assets.TransNone, float64(x), float64(py), 20)
				DrawTransformedRegion(screen, s.img, int(sideFr.X), int(sideFr.Y), int(sideFr.W), dh, assets.TransMirror, float64(x+w-int(sideFr.W)), float64(py), 20)
			}
		}
		// 4 ornate corners (frame 0)
		corFr := s.frames[0]
		cw, ch := int(corFr.W), int(corFr.H)
		DrawTransformedRegion(screen, s.img, int(corFr.X), int(corFr.Y), cw, ch, assets.TransNone, float64(x), float64(y), 20)
		DrawTransformedRegion(screen, s.img, int(corFr.X), int(corFr.Y), cw, ch, assets.TransMirror, float64(x+w-cw), float64(y), 20)
		DrawTransformedRegion(screen, s.img, int(corFr.X), int(corFr.Y), cw, ch, assets.TransMirrorRot180, float64(x), float64(y+h-ch), 20)
		DrawTransformedRegion(screen, s.img, int(corFr.X), int(corFr.Y), cw, ch, assets.TransRot180, float64(x+w-cw), float64(y+h-ch), 20)
	} else {
		vector.StrokeRect(screen, float32(x), float32(y), float32(w), float32(h), 1.5, color.RGBA{214, 174, 88, 255}, false)
	}

	// 4. Title header plaque
	if title != "" {
		a.DrawFrameScaled(screen, 701, 28, float64(x+14), float64(y+8), float64(w-28), 24)
		GetFontBook().DrawCentered(screen, title, float64(x+w/2), float64(y+13), 13, color.RGBA{255, 228, 140, 255}, color.RGBA{12, 10, 6, 240})
	}
}

// DrawOfficialButton draws an authentic sculpted WorldOL button using common/701.png sprites.
// style: 0=blue plaque, 1=gold bar, 2=slate/dark plaque, 3=teal/green bar, 4=crimson plaque
func (a *UIAtlas) DrawOfficialButton(screen *ebiten.Image, x, y, w, h int, label string, style int) {
	switch style {
	case 1: // Gold 3-slice / sculpted bar (frame 47 or 58)
		a.DrawFrameScaled(screen, 701, 47, float64(x), float64(y), float64(w), float64(h))
	case 2: // Slate/dark tab (frame 31)
		a.DrawFrameScaled(screen, 701, 31, float64(x), float64(y), float64(w), float64(h))
	case 3: // Brown/amber warm plaque (frame 30)
		a.DrawFrameScaled(screen, 701, 30, float64(x), float64(y), float64(w), float64(h))
	case 4: // Crimson ornate plaque (frame 55)
		a.DrawFrameScaled(screen, 701, 55, float64(x), float64(y), float64(w), float64(h))
	default: // Classic WorldOL royal blue ornate plaque (frame 56)
		a.DrawFrameScaled(screen, 701, 56, float64(x), float64(y), float64(w), float64(h))
	}
	if label != "" {
		fs := 12
		if h <= 24 {
			fs = 11
		}
		GetFontBook().DrawCentered(screen, label, float64(x+w/2), float64(y+(h-fs)/2-1), fs, color.RGBA{255, 250, 234, 255}, color.RGBA{10, 12, 18, 240})
	}
}
