package renderer

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"worldol-native/pkg/assets"
)

type cachedImgSet struct {
	img    *ebiten.Image
	frames []assets.FrameRect
}

// UIPreviewRenderer directly interprets and draws parsed official .ui widget trees
// matching com.hz.main.GameView.drawFrameBox / drawImageBox / drawFragmentBox.
type UIPreviewRenderer struct {
	res      *assets.Resolver
	imgSets  map[int]*cachedImgSet
	curUI    *assets.UIFile
	screenW  int
	screenH  int
	fontH    int
	WireMode bool
}

func NewUIPreviewRenderer(res *assets.Resolver, screenW, screenH int) *UIPreviewRenderer {
	return &UIPreviewRenderer{
		res:     res,
		imgSets: make(map[int]*cachedImgSet, 64),
		screenW: screenW,
		screenH: screenH,
		fontH:   16,
	}
}

func (u *UIPreviewRenderer) UI() *assets.UIFile { return u.curUI }

func (u *UIPreviewRenderer) LoadUI(id int) error {
	f, err := u.res.LoadUI(id)
	if err != nil {
		return err
	}
	u.curUI = f
	return nil
}

func (u *UIPreviewRenderer) getImageSet(id int) *cachedImgSet {
	if id <= 0 {
		return nil
	}
	if c, ok := u.imgSets[id]; ok {
		return c
	}
	goImg, frs, err := u.res.LoadCommonImageSet(id)
	if err != nil || goImg == nil {
		u.imgSets[id] = nil
		return nil
	}
	c := &cachedImgSet{img: ebiten.NewImageFromImage(goImg), frames: frs}
	u.imgSets[id] = c
	return c
}

// javaColorToRGBA converts a WorldOL Java int color:
// -1 (0xFFFFFFFF) means COLOR_NONE (transparent).
// If top alpha byte is 0, GameView treats it as opaque 0xFFRRGGBB; otherwise ARGB.
func javaColorToRGBA(v int32) (color.RGBA, bool) {
	if v == -1 {
		return color.RGBA{}, false
	}
	uv := uint32(v)
	a := uint8((uv >> 24) & 0xFF)
	if a == 0 {
		a = 0xFF
	}
	return color.RGBA{
		R: uint8((uv >> 16) & 0xFF),
		G: uint8((uv >> 8) & 0xFF),
		B: uint8(uv & 0xFF),
		A: a,
	}, true
}

func (u *UIPreviewRenderer) drawSetFrame(screen *ebiten.Image, imgSetID, frameIdx int, x, y float64, trans uint8, anchor int) {
	set := u.getImageSet(imgSetID)
	if set == nil || set.img == nil {
		return
	}
	if frameIdx >= 0 && frameIdx < len(set.frames) {
		fr := set.frames[frameIdx]
		DrawTransformedRegion(screen, set.img, int(fr.X), int(fr.Y), int(fr.W), int(fr.H), trans, x, y, anchor)
	} else if len(set.frames) == 0 {
		b := set.img.Bounds()
		DrawTransformedRegion(screen, set.img, 0, 0, b.Dx(), b.Dy(), trans, x, y, anchor)
	}
}

func (u *UIPreviewRenderer) drawTiledBackground(screen *ebiten.Image, x, y, w, h, imgSetID, frameIdx int) {
	if w <= 0 || h <= 0 {
		return
	}
	set := u.getImageSet(imgSetID)
	if set == nil || set.img == nil || frameIdx < 0 || frameIdx >= len(set.frames) {
		return
	}
	fr := set.frames[frameIdx]
	fw, fh := int(fr.W), int(fr.H)
	if fw <= 0 || fh <= 0 {
		return
	}
	for py := y; py < y+h; py += fh {
		dh := fh
		if py+dh > y+h {
			dh = y + h - py
		}
		for px := x; px < x+w; px += fw {
			dw := fw
			if px+dw > x+w {
				dw = x + w - px
			}
			DrawTransformedRegion(screen, set.img, int(fr.X), int(fr.Y), dw, dh, assets.TransNone, float64(px), float64(py), 20)
		}
	}
}

func (u *UIPreviewRenderer) drawBoxCorner(screen *ebiten.Image, x, y, w, h, imgSetID, topFrame, botFrame int) {
	if imgSetID <= 0 {
		return
	}
	set := u.getImageSet(imgSetID)
	if set == nil || set.img == nil {
		return
	}
	if topFrame >= 0 && topFrame < len(set.frames) {
		fr := set.frames[topFrame]
		DrawTransformedRegion(screen, set.img, int(fr.X), int(fr.Y), int(fr.W), int(fr.H), assets.TransNone, float64(x), float64(y), 20)
		DrawTransformedRegion(screen, set.img, int(fr.X), int(fr.Y), int(fr.W), int(fr.H), assets.TransMirror, float64(x+w-int(fr.W)), float64(y), 20)
	}
	if botFrame >= 0 && botFrame < len(set.frames) {
		fr := set.frames[botFrame]
		DrawTransformedRegion(screen, set.img, int(fr.X), int(fr.Y), int(fr.W), int(fr.H), assets.TransMirrorRot180, float64(x), float64(y+h-int(fr.H)), 20)
		DrawTransformedRegion(screen, set.img, int(fr.X), int(fr.Y), int(fr.W), int(fr.H), assets.TransRot180, float64(x+w-int(fr.W)), float64(y+h-int(fr.H)), 20)
	}
}

// drawImageBox mirrors GameView.drawImageBox (9-slice tiled borders + corners).
func (u *UIPreviewRenderer) drawImageBox(screen *ebiten.Image, x, y, w, h int, imgSetID, topCorner, leftSide, topBar, botCorner, rightSide, botBar int) {
	set := u.getImageSet(imgSetID)
	if set == nil || set.img == nil || w <= 0 || h <= 0 {
		return
	}
	// Top & bottom horizontal bars
	if topBar >= 0 && topBar < len(set.frames) {
		fr := set.frames[topBar]
		fw, fh := int(fr.W), int(fr.H)
		if fw > 0 {
			for px := x; px < x+w; px += fw {
				dw := fw
				if px+dw > x+w {
					dw = x + w - px
				}
				DrawTransformedRegion(screen, set.img, int(fr.X), int(fr.Y), dw, fh, assets.TransNone, float64(px), float64(y), 20)
			}
		}
	}
	if botBar >= 0 && botBar < len(set.frames) {
		fr := set.frames[botBar]
		fw, fh := int(fr.W), int(fr.H)
		if fw > 0 {
			for px := x; px < x+w; px += fw {
				dw := fw
				if px+dw > x+w {
					dw = x + w - px
				}
				DrawTransformedRegion(screen, set.img, int(fr.X), int(fr.Y), dw, fh, assets.TransMirrorRot180, float64(px), float64(y+h-fh), 20)
			}
		}
	}
	// Left & right vertical sides
	if leftSide >= 0 && leftSide < len(set.frames) {
		fr := set.frames[leftSide]
		fw, fh := int(fr.W), int(fr.H)
		if fh > 0 {
			for py := y; py < y+h; py += fh {
				dh := fh
				if py+dh > y+h {
					dh = y + h - py
				}
				DrawTransformedRegion(screen, set.img, int(fr.X), int(fr.Y), fw, dh, assets.TransNone, float64(x), float64(py), 20)
				DrawTransformedRegion(screen, set.img, int(fr.X), int(fr.Y), fw, dh, assets.TransMirror, float64(x+w-fw), float64(py), 20)
			}
		}
	}
	u.drawBoxCorner(screen, x, y, w, h, imgSetID, topCorner, botCorner)
}

// drawFrameBox mirrors GameView.drawFrameBox 1:1.
func (u *UIPreviewRenderer) drawFrameBox(screen *ebiten.Image, x, y, w, h int, colorTable, shadeTable, fragTable []int32, cornerSetID, topFrame, botFrame int) {
	if len(colorTable) == 0 || w <= 0 || h <= 0 {
		return
	}
	ix, iy, iw, ih := x, y, w, h
	hasImgBorder := false
	for i := 1; i < len(colorTable); i++ {
		cv := colorTable[i]
		if cv < 0 {
			ix += 2
			iy += 2
			iw -= 4
			ih -= 4
			hasImgBorder = true
			break
		}
		if c, ok := javaColorToRGBA(cv); ok && iw > 0 && ih > 0 {
			vector.DrawFilledRect(screen, float32(ix), float32(iy), float32(iw), float32(ih), c, false)
		}
		ix++
		iy++
		iw -= 2
		ih -= 2
	}
	// Center fill (colorTable[0] == -1 => transparent!)
	if colorTable[0] != -1 && iw > 0 && ih > 0 {
		if c, ok := javaColorToRGBA(colorTable[0]); ok {
			vector.DrawFilledRect(screen, float32(ix), float32(iy), float32(iw), float32(ih), c, false)
		}
	}
	// Optional shade color highlight (first shade band)
	if len(shadeTable) >= 2 && colorTable[0] != -1 && iw > 0 && ih > 0 {
		if sc, ok := javaColorToRGBA(shadeTable[0]); ok {
			sc.A = 60
			vector.DrawFilledRect(screen, float32(ix), float32(iy), float32(iw), float32(max(1, ih/3)), sc, false)
		}
	}
	// FragmentTable pass 1 (background tiling when anchor < 0)
	nextFrag := 0
	if len(fragTable) >= 6 && fragTable[5] < 0 {
		u.drawTiledBackground(screen, ix, iy, iw, ih, int(fragTable[0]), int(fragTable[1]))
		nextFrag = 6
	}
	// Explicit cornerRes
	if cornerSetID > 0 {
		u.drawBoxCorner(screen, ix, iy, iw, ih, cornerSetID, topFrame, botFrame)
	}
	// 9-slice image border when colorTable[1] < 0
	if hasImgBorder && len(colorTable) >= 5 {
		imgSetID := int(-colorTable[1])
		tc, ls, tb := int(colorTable[2]), int(colorTable[3]), int(colorTable[4])
		bc, rs, bb := tc, ls, tb
		if len(colorTable) >= 8 {
			bc, rs, bb = int(colorTable[5]), int(colorTable[6]), int(colorTable[7])
		}
		u.drawImageBox(screen, x, y, w, h, imgSetID, tc, ls, tb, bc, rs, bb)
	}
	// FragmentTable pass 2 (foreground icons)
	for i := nextFrag; i+5 < len(fragTable); i += 6 {
		imgID := int(fragTable[i])
		frIdx := int(fragTable[i+1])
		ox := int(fragTable[i+2])
		oy := int(fragTable[i+3])
		tr := uint8(fragTable[i+4])
		anc := int(fragTable[i+5])
		if anc < 0 {
			u.drawTiledBackground(screen, ix, iy, iw, ih, imgID, frIdx)
		} else {
			u.drawSetFrame(screen, imgID, frIdx, float64(x+ox), float64(y+oy), tr, anc)
		}
	}
}

func (u *UIPreviewRenderer) Draw(screen *ebiten.Image) {
	if u.curUI == nil || u.curUI.Root == nil {
		return
	}
	u.drawWidget(screen, u.curUI.Root, 0, 0)
}

func isLinePanelWidget(wt assets.WidgetType) bool {
	return wt == assets.WidgetGLinePanel || wt == assets.WidgetGTextArea || wt == assets.WidgetGWindow
}

func isLabelWidget(wt assets.WidgetType) bool {
	return wt == assets.WidgetGLabel || wt == assets.WidgetGPixelLabel || wt == assets.WidgetGIcon
}

func (u *UIPreviewRenderer) drawWidget(screen *ebiten.Image, w *assets.UIWidget, parentX, parentY int) {
	if w == nil {
		return
	}
	x, y, ww, hh := int(w.VmData[2]), int(w.VmData[3]), int(w.VmData[4]), int(w.VmData[5])
	var colorTable []int32
	var shadeTable []int32
	var fragTable []int32
	var cornerSetID, topFrame, botFrame int
	var iconImgID, iconFrame int
	var iconTrans uint8
	var iconAnchor int = 20
	var bgImgID, bgFrame int
	var labelText string
	var barBg, barFg int32 = -1, -1

	for _, op := range w.Ops {
		switch op.Op {
		case 1: // setBounds
			if len(op.Ints) == 4 {
				x = assets.CheckUIExpr(op.Ints[0], u.screenW, u.screenH, u.fontH)
				y = assets.CheckUIExpr(op.Ints[1], u.screenW, u.screenH, u.fontH)
				ww = assets.CheckUIExpr(op.Ints[2], u.screenW, u.screenH, u.fontH)
				hh = assets.CheckUIExpr(op.Ints[3], u.screenW, u.screenH, u.fontH)
			}
		case 5: // setPos
			if len(op.Ints) == 2 {
				x = assets.CheckUIExpr(op.Ints[0], u.screenW, u.screenH, u.fontH)
				y = assets.CheckUIExpr(op.Ints[1], u.screenW, u.screenH, u.fontH)
			}
		case 9: // setSize
			if len(op.Ints) == 2 {
				ww = assets.CheckUIExpr(op.Ints[0], u.screenW, u.screenH, u.fontH)
				hh = assets.CheckUIExpr(op.Ints[1], u.screenW, u.screenH, u.fontH)
			}
		case 42: // setColorTable
			colorTable = op.Ints
		case 36: // setShadeColorTable
			shadeTable = op.Ints
		case 43: // setFragmentTable
			fragTable = op.Ints
		case 11, 12:
			if isLinePanelWidget(w.Type) {
				// GLinePanel.setData(colorTable, cornerRes, frameIndex, bottomFrameIndex)
				colorTable = op.Ints
				if len(op.Ints2) >= 3 {
					cornerSetID = int(op.Ints2[0])
					topFrame = int(op.Ints2[1])
					botFrame = int(op.Ints2[2])
				}
			} else if isLabelWidget(w.Type) {
				// GLabel.setData(text, color, selectColor, anchor) — NOT background color!
				if op.Str != "" {
					labelText = op.Str
				}
			}
		case 13, 14:
			// GLabel/GTextArea.setBack(colorTable, cornerRes, frameIndex, [bottomFrameIndex])
			colorTable = op.Ints
			if len(op.Ints2) >= 2 {
				cornerSetID = int(op.Ints2[0])
				topFrame = int(op.Ints2[1])
				botFrame = topFrame
				if len(op.Ints2) >= 3 {
					botFrame = int(op.Ints2[2])
				}
			}
		case 15: // GIcon.setIconData(imgSetID, frameIdx, trans, anchor)
			if len(op.Ints) >= 4 {
				iconImgID = int(op.Ints[0])
				iconFrame = int(op.Ints[1])
				iconTrans = uint8(op.Ints[2])
				iconAnchor = int(op.Ints[3])
			}
		case 16: // GLabel.setBackground(imgSetID, frameIdx, trans, anchor)
			if len(op.Ints) >= 2 {
				bgImgID = int(op.Ints[0])
				bgFrame = int(op.Ints[1])
			}
		case 21: // GGameIcon.setBackground(imgSetID, frameIdx, anchor)
			if len(op.Ints) >= 2 {
				bgImgID = int(op.Ints[0])
				bgFrame = int(op.Ints[1])
			}
		case 24:
			if len(op.Ints) > 0 {
				barBg = op.Ints[0]
			}
		case 25:
			if len(op.Ints) > 0 {
				barFg = op.Ints[0]
			}
		case 27: // GTextArea.setData(text, ...)
			if op.Str != "" {
				labelText = op.Str
			}
		}
	}

	absX := parentX + x
	absY := parentY + y

	// 1. Draw FrameBox (colorTable / borders / 9-slice image box / shade / fragments / corners)
	if (len(colorTable) > 0 || len(fragTable) > 0 || cornerSetID > 0) && ww > 0 && hh > 0 {
		ct := colorTable
		if len(ct) == 0 {
			ct = []int32{-1}
		}
		u.drawFrameBox(screen, absX, absY, ww, hh, ct, shadeTable, fragTable, cornerSetID, topFrame, botFrame)
	}

	// 2. GGameBar
	if w.Type == assets.WidgetGGameBar && ww > 0 && hh > 0 {
		if c, ok := javaColorToRGBA(barBg); ok {
			vector.DrawFilledRect(screen, float32(absX), float32(absY), float32(ww), float32(hh), c, false)
		}
		if c, ok := javaColorToRGBA(barFg); ok {
			vector.DrawFilledRect(screen, float32(absX+1), float32(absY+1), float32(max(1, ww*3/4)), float32(max(1, hh-2)), c, false)
		}
	}

	// 3. Background image (opcode 16 / 21)
	if bgImgID > 0 {
		u.drawSetFrame(screen, bgImgID, bgFrame, float64(absX), float64(absY), assets.TransNone, 20)
	}

	// 4. Icon image (opcode 15)
	if iconImgID > 0 {
		ix, iy := float64(absX), float64(absY)
		anc := 20
		if iconAnchor == 3 {
			ix += float64(ww) / 2
			iy += float64(hh) / 2
			anc = 3
		}
		u.drawSetFrame(screen, iconImgID, iconFrame, ix, iy, iconTrans, anc)
	}

	if u.WireMode && ww > 0 && hh > 0 {
		vector.StrokeRect(screen, float32(absX), float32(absY), float32(ww), float32(hh), 1, color.RGBA{255, 220, 80, 140}, false)
	}
	if labelText != "" && ww > 0 {
		ebitenutil.DebugPrintAt(screen, labelText, absX+2, absY+2)
	}

	for _, c := range w.Children {
		u.drawWidget(screen, c, absX, absY)
	}
}
