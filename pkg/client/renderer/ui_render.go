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
// using original common/*.png + common/*.fr atlases and resolved bounds.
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

func rgbaFromARGB(v int32, defaultAlpha uint8) color.RGBA {
	a := uint8((uint32(v) >> 24) & 0xFF)
	if a == 0 && (v&0xFFFFFF) != 0 {
		a = defaultAlpha
	}
	return color.RGBA{
		R: uint8((uint32(v) >> 16) & 0xFF),
		G: uint8((uint32(v) >> 8) & 0xFF),
		B: uint8(uint32(v) & 0xFF),
		A: a,
	}
}

func (u *UIPreviewRenderer) Draw(screen *ebiten.Image) {
	if u.curUI == nil || u.curUI.Root == nil {
		return
	}
	u.drawWidget(screen, u.curUI.Root, 0, 0)
}

func (u *UIPreviewRenderer) drawWidget(screen *ebiten.Image, w *assets.UIWidget, parentX, parentY int) {
	if w == nil {
		return
	}
	x, y, ww, hh := int(w.VmData[2]), int(w.VmData[3]), int(w.VmData[4]), int(w.VmData[5])
	var bgColors []int32
	var iconImgID, iconFrame int
	var labelText string
	var barBg, barFg int32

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
			bgColors = op.Ints
		case 15: // GIcon.setIconData(imgSetID, frameIdx, trans, anchor)
			if len(op.Ints) >= 2 {
				iconImgID = int(op.Ints[0])
				iconFrame = int(op.Ints[1])
			}
		case 16: // GLabel.setBackground(imgSetID, frameIdx, ...)
			if len(op.Ints) >= 2 && iconImgID == 0 {
				iconImgID = int(op.Ints[0])
				iconFrame = int(op.Ints[1])
			}
		case 11, 12:
			if op.Str != "" {
				labelText = op.Str
			}
			if len(op.Ints2) >= 2 && iconImgID == 0 {
				iconImgID = int(op.Ints2[0])
				iconFrame = int(op.Ints2[1])
			}
			if len(op.Ints) > 0 && len(bgColors) == 0 {
				bgColors = op.Ints
			}
		case 24:
			if len(op.Ints) > 0 {
				barBg = op.Ints[0]
			}
		case 25:
			if len(op.Ints) > 0 {
				barFg = op.Ints[0]
			}
		}
	}

	absX := parentX + x
	absY := parentY + y

	if len(bgColors) > 0 && ww > 0 && hh > 0 {
		c := rgbaFromARGB(bgColors[0], 220)
		if c.A > 0 {
			vector.DrawFilledRect(screen, float32(absX), float32(absY), float32(ww), float32(hh), c, false)
		}
	}

	if w.Type == assets.WidgetGGameBar && ww > 0 && hh > 0 {
		vector.DrawFilledRect(screen, float32(absX), float32(absY), float32(ww), float32(hh), rgbaFromARGB(barBg, 230), false)
		vector.DrawFilledRect(screen, float32(absX+1), float32(absY+1), float32(max(1, ww*3/4)), float32(max(1, hh-2)), rgbaFromARGB(barFg, 240), false)
	}

	if iconImgID > 0 {
		if set := u.getImageSet(iconImgID); set != nil && set.img != nil {
			if iconFrame >= 0 && iconFrame < len(set.frames) {
				fr := set.frames[iconFrame]
				DrawTransformedRegion(screen, set.img, int(fr.X), int(fr.Y), int(fr.W), int(fr.H), assets.TransNone, float64(absX), float64(absY), 20)
			} else if len(set.frames) == 0 {
				b := set.img.Bounds()
				DrawTransformedRegion(screen, set.img, 0, 0, b.Dx(), b.Dy(), assets.TransNone, float64(absX), float64(absY), 20)
			}
		}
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
