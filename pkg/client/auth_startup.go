package client

import (
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

func (a *App) loadStartupImages() {
	load := func(path string) *ebiten.Image {
		img, err := a.loader.LoadPNG(path)
		if err != nil {
			return nil
		}
		return ebiten.NewImageFromImage(img)
	}
	a.startupLogo = load("logo/0.png")
	a.startupBg = load("common/ti_tip.png")
	a.startupTip = load("common/3000.png")
	a.loginBg = load("common/ti.png")
}

func (a *App) updateStartup(advance bool) {
	// GameCanvas.doGameLogo shows each available studio card for two seconds.
	if a.startupLogo != nil {
		if a.startupUntil.IsZero() {
			a.startupUntil = time.Now().Add(2 * time.Second)
		}
		if advance || !time.Now().Before(a.startupUntil) {
			a.startupLogo = nil
		}
		return
	}
	// GameCanvas.doTitleMovie advances on input anywhere on the notice screen.
	if advance || a.startupTip == nil {
		a.enterLogin()
		a.startupBg, a.startupTip = nil, nil
	}
}

func (a *App) drawStartup(screen *ebiten.Image) {
	if a.startupLogo != nil {
		drawCenteredAccountImage(screen, a.startupLogo)
		return
	}
	drawCenteredAccountImage(screen, a.startupBg)
	drawCenteredAccountImage(screen, a.startupTip)
}

// Android Graphics.drawImage with HCENTER|VCENTER preserves native asset dimensions.
func drawCenteredAccountImage(screen, img *ebiten.Image) {
	if img == nil {
		return
	}
	bounds := img.Bounds()
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(LogicalWidth/2-bounds.Dx()/2), float64(LogicalHeight/2-bounds.Dy()/2))
	screen.DrawImage(img, op)
}
