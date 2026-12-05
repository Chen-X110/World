package renderer

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"

	"worldol-native/pkg/assets"
)

type loadedFrag struct {
	localID int8
	bucket  int // orig FileNameID / 1000 (6 = clothes/torso anchor for cloakSprite!)
	img     *ebiten.Image
	frames  []assets.FrameRect
	byID    map[int8]int
}

// SpritePlayer animates a parsed assets.SpriteDef (client ani/ OR 10520 server sprite)
// or draws a whole-image SimplePNG NPC sprite at 60 FPS.
type SpritePlayer struct {
	ID         int
	Def        *assets.SpriteDef
	SimpleImg  *ebiten.Image
	Cloak      *SpritePlayer
	frags      map[int8]*loadedFrag
	animIdx    int
	stepIdx    int
	durCounter int
	subTick    int
}

func NewSpritePlayer(res *assets.Resolver, sprID int) (*SpritePlayer, error) {
	bundle, err := res.LoadServerSprite(sprID)
	if err != nil {
		return nil, err
	}
	if bundle.SimplePNG != nil {
		return &SpritePlayer{
			ID:        sprID,
			SimpleImg: ebiten.NewImageFromImage(bundle.SimplePNG),
		}, nil
	}
	def := bundle.Spr
	frags := make(map[int8]*loadedFrag, len(def.Fragments))
	for _, ref := range def.Fragments {
		var goImg image.Image
		var frs []assets.FrameRect
		if sf, ok := bundle.Frags[ref.FileNameID]; ok && sf.Img != nil {
			goImg = sf.Img
			frs = sf.Frames
		} else if img, f, err := res.LoadAniFragment(ref.FileNameID); err == nil && img != nil {
			goImg = img
			frs = f
		}
		if goImg == nil {
			continue
		}
		byID := make(map[int8]int, len(frs))
		for idx, fr := range frs {
			byID[int8(fr.Index)] = idx
		}
		frags[ref.LocalID] = &loadedFrag{
			localID: ref.LocalID,
			img:     ebiten.NewImageFromImage(goImg),
			frames:  frs,
			byID:    byID,
		}
	}
	return &SpritePlayer{
		ID:    sprID,
		Def:   def,
		frags: frags,
	}, nil
}

// NewSimpleImageSprite wraps a standalone PNG (e.g. /common/300.png empty character silhouette)
// as a SpritePlayer (1:1 with GameSprite.createSimplePngSprite).
func NewSimpleImageSprite(img *ebiten.Image) *SpritePlayer {
	if img == nil {
		return nil
	}
	return &SpritePlayer{SimpleImg: img}
}

func (sp *SpritePlayer) AnimCount() int {
	if sp == nil || sp.Def == nil {
		return 0
	}
	return len(sp.Def.Animations)
}

// TopHeight returns the approximate visual height in pixels above the feet anchor (for NPC names & quest signs).
func (sp *SpritePlayer) TopHeight() float64 {
	if sp == nil {
		return 44
	}
	if sp.SimpleImg != nil {
		h := float64(sp.SimpleImg.Bounds().Dy())
		if h > 16 {
			return h
		}
		return 44
	}
	if sp.Def == nil || len(sp.Def.Frames) == 0 {
		return 44
	}
	minY := 0.0
	for _, part := range sp.Def.Frames[0].Parts {
		lf := sp.frags[part.FrLocalID]
		if lf == nil {
			continue
		}
		fIdx, ok := lf.byID[part.PieceID]
		if !ok {
			if len(lf.frames) == 1 {
				fIdx = 0
			} else {
				continue
			}
		}
		fr := lf.frames[fIdx]
		top := float64(part.CenterY) - float64(fr.H)/2
		if top < minY {
			minY = top
		}
	}
	h := -minY
	if h < 34 {
		h = 38
	}
	if h > 96 {
		h = 96
	}
	return h
}

func (sp *SpritePlayer) SetAnimIndex(idx int) {
	if sp == nil || sp.Def == nil || len(sp.Def.Animations) == 0 {
		return
	}
	idx = idx % len(sp.Def.Animations)
	if idx < 0 {
		idx += len(sp.Def.Animations)
	}
	if sp.Cloak != nil && sp.Cloak.AnimCount() > 0 {
		sp.Cloak.SetAnimIndex(idx % sp.Cloak.AnimCount())
	}
	if sp.animIdx == idx {
		return
	}
	sp.animIdx = idx
	sp.stepIdx = 0
	sp.durCounter = 0
}

func (sp *SpritePlayer) Update() {
	if sp == nil {
		return
	}
	if sp.Cloak != nil {
		sp.Cloak.Update()
	}
	if sp.Def == nil || len(sp.Def.Animations) == 0 {
		return
	}
	// Classic WorldOL animation ticks at ~12-15 Hz (every 4 frames at 60 FPS)
	sp.subTick++
	if sp.subTick < 4 {
		return
	}
	sp.subTick = 0

	anim := sp.Def.Animations[sp.animIdx]
	if len(anim.Steps) == 0 {
		return
	}
	if sp.stepIdx >= len(anim.Steps) {
		sp.stepIdx = 0
	}
	dur := int(anim.Steps[sp.stepIdx].Duration)
	if dur <= 0 {
		dur = 1
	}
	sp.durCounter++
	if sp.durCounter >= dur {
		sp.durCounter = 0
		sp.stepIdx = (sp.stepIdx + 1) % len(anim.Steps)
	}
}

func (sp *SpritePlayer) Draw(screen *ebiten.Image, x, y float64, mirror bool) {
	if sp == nil {
		return
	}
	if sp.SimpleImg != nil {
		b := sp.SimpleImg.Bounds()
		tr := uint8(assets.TransNone)
		if mirror {
			tr = assets.TransMirror
		}
		DrawTransformedRegion(screen, sp.SimpleImg, 0, 0, b.Dx(), b.Dy(), tr, x, y, 33)
		return
	}
	if sp.Def == nil || len(sp.Def.Frames) == 0 {
		return
	}
	frameID := 0
	if len(sp.Def.Animations) > 0 {
		anim := sp.Def.Animations[sp.animIdx]
		if len(anim.Steps) > 0 {
			frameID = int(anim.Steps[sp.stepIdx%len(anim.Steps)].FrameID)
		}
	}
	if frameID < 0 || frameID >= len(sp.Def.Frames) {
		return
	}
	frame := sp.Def.Frames[frameID]
	// 1:1 with Frame.updateCloakCoord (Frame.java:119-156):
	// Cloak anchors to the current frame's bucket==6 (torso/clothes) center coordinate!
	if sp.Cloak != nil {
		cx, cy := x, y-22
		for _, part := range frame.Parts {
			if lf := sp.frags[part.FrLocalID]; lf != nil && lf.bucket == 6 {
				if mirror {
					cx = x - float64(part.CenterX)
				} else {
					cx = x + float64(part.CenterX)
				}
				cy = y + float64(part.CenterY)
				break
			}
		}
		sp.Cloak.Draw(screen, cx, cy, mirror)
	}
	for _, part := range frame.Parts {
		lf := sp.frags[part.FrLocalID]
		if lf == nil || lf.img == nil {
			continue
		}
		fIdx, ok := lf.byID[part.PieceID]
		if !ok {
			if len(lf.frames) == 1 {
				fIdx = 0
			} else {
				continue
			}
		}
		fr := lf.frames[fIdx]
		px := x + float64(part.CenterX)
		tr := part.Transform
		if mirror {
			px = x - float64(part.CenterX) - float64(fr.W&1)
			tr = assets.MirrorTransform(tr)
		}
		py := y + float64(part.CenterY)
		DrawTransformedRegion(screen, lf.img, int(fr.X), int(fr.Y), int(fr.W), int(fr.H), tr, px, py, 3)
	}
}
