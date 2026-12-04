package client

import (
	"github.com/hajimehoshi/ebiten/v2"

	"worldol-native/pkg/assets"
	"worldol-native/pkg/client/renderer"
)

type uiRectBtn struct {
	x, y, w, h int
	label      string
	style      int // 0=official blue(701[56]), 1=gold(701[47]), 2=slate(701[31]), 3=amber(701[30]), 4=crimson(701[55])
	// Optional sprite-icon mode (for official 508/510/701 icons)
	iconSet   int
	iconFrame int
	onTap     func()
}

func (b uiRectBtn) hit(px, py int) bool {
	return px >= b.x && px < b.x+b.w && py >= b.y && py < b.y+b.h
}

func drawGoldPanel(screen *ebiten.Image, atlas *renderer.UIAtlas, x, y, w, h int, title string) {
	atlas.DrawOfficialWindow(screen, x, y, w, h, title)
}

func drawGameButton(screen *ebiten.Image, atlas *renderer.UIAtlas, b uiRectBtn) {
	if b.iconSet > 0 {
		atlas.DrawFrame(screen, b.iconSet, b.iconFrame, float64(b.x), float64(b.y), assets.TransNone, 20)
		return
	}
	atlas.DrawOfficialButton(screen, b.x, b.y, b.w, b.h, b.label, b.style)
}
