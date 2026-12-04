package client

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"worldol-native/pkg/client/renderer"
)

type uiRectBtn struct {
	x, y, w, h int
	label      string
	style      int // 0=blue, 1=gold, 2=dark, 3=green, 4=red
	onTap      func()
}

func (b uiRectBtn) hit(px, py int) bool {
	return px >= b.x && px < b.x+b.w && py >= b.y && py < b.y+b.h
}

func drawGoldPanel(screen *ebiten.Image, x, y, w, h int, title string) {
	// Outer dark shadow + gold border + classic WorldOL deep navy interior
	vector.DrawFilledRect(screen, float32(x-2), float32(y-2), float32(w+4), float32(h+4), color.RGBA{8, 10, 16, 220}, false)
	vector.DrawFilledRect(screen, float32(x), float32(y), float32(w), float32(h), color.RGBA{22, 30, 50, 242}, false)
	vector.StrokeRect(screen, float32(x), float32(y), float32(w), float32(h), 1.5, color.RGBA{214, 174, 88, 255}, false)
	vector.StrokeRect(screen, float32(x+2), float32(y+2), float32(w-4), float32(h-4), 1, color.RGBA{95, 78, 44, 210}, false)

	if title != "" {
		vector.DrawFilledRect(screen, float32(x+3), float32(y+3), float32(w-6), 24, color.RGBA{38, 52, 84, 245}, false)
		vector.DrawFilledRect(screen, float32(x+3), float32(y+27), float32(w-6), 1, color.RGBA{214, 174, 88, 220}, false)
		fb := renderer.GetFontBook()
		fb.DrawCentered(screen, title, float64(x+w/2), float64(y+8), 13, color.RGBA{255, 224, 130, 255}, color.RGBA{12, 10, 6, 240})
	}
}

func drawGameButton(screen *ebiten.Image, b uiRectBtn) {
	var fill, border, textClr color.RGBA
	switch b.style {
	case 1: // gold primary
		fill = color.RGBA{176, 120, 24, 245}
		border = color.RGBA{255, 220, 128, 255}
		textClr = color.RGBA{255, 250, 232, 255}
	case 2: // dark tab
		fill = color.RGBA{26, 34, 54, 235}
		border = color.RGBA{118, 136, 172, 220}
		textClr = color.RGBA{224, 234, 252, 255}
	case 3: // emerald action
		fill = color.RGBA{34, 118, 76, 245}
		border = color.RGBA{120, 236, 172, 255}
		textClr = color.RGBA{240, 255, 246, 255}
	case 4: // crimson close/danger
		fill = color.RGBA{148, 42, 42, 245}
		border = color.RGBA{245, 140, 140, 255}
		textClr = color.RGBA{255, 240, 240, 255}
	default: // classic WorldOL blue button
		fill = color.RGBA{36, 76, 138, 242}
		border = color.RGBA{132, 186, 246, 255}
		textClr = color.RGBA{244, 248, 255, 255}
	}
	vector.DrawFilledRect(screen, float32(b.x), float32(b.y), float32(b.w), float32(b.h), fill, false)
	vector.DrawFilledRect(screen, float32(b.x+1), float32(b.y+1), float32(b.w-2), float32(max(2, b.h/3)), color.RGBA{255, 255, 255, 28}, false)
	vector.StrokeRect(screen, float32(b.x), float32(b.y), float32(b.w), float32(b.h), 1, border, false)

	fb := renderer.GetFontBook()
	fontSize := 12
	if b.h <= 22 {
		fontSize = 11
	}
	fb.DrawCentered(screen, b.label, float64(b.x+b.w/2), float64(b.y+(b.h-fontSize)/2-1), fontSize, textClr, color.RGBA{8, 10, 16, 220})
}

func drawStatBar(screen *ebiten.Image, x, y, w, h int, cur, maxVal int64, fill color.RGBA) {
	vector.DrawFilledRect(screen, float32(x), float32(y), float32(w), float32(h), color.RGBA{16, 20, 30, 230}, false)
	if maxVal > 0 && cur > 0 {
		ratio := float64(cur) / float64(maxVal)
		if ratio > 1 {
			ratio = 1
		}
		fw := int(float64(w-2) * ratio)
		if fw > 0 {
			vector.DrawFilledRect(screen, float32(x+1), float32(y+1), float32(fw), float32(h-2), fill, false)
		}
	}
	vector.StrokeRect(screen, float32(x), float32(y), float32(w), float32(h), 1, color.RGBA{95, 110, 140, 200}, false)
}
