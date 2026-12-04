package client

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"runtime"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"worldol-native/pkg/assets"
	"worldol-native/pkg/server/mods"
)

const (
	LogicalWidth  = 320
	LogicalHeight = 568
)

type ripple struct {
	x, y float32
	age  float32
}

// App is the Phase 0 native Ebitengine shell verifying 60fps Metal/DirectX rendering,
// official v37.1 asset loading (.png + .fr atlas slicing), touch input, and RAM budget.
type App struct {
	loader    *assets.Loader
	rules     mods.Rules
	manifest  *assets.Manifest
	loginBg   *ebiten.Image
	hudAtlas  *ebiten.Image
	hudFrames []assets.FrameRect
	loadErr   string

	tick     uint64
	bootedAt time.Time
	ripples  []ripple
	taps     int
	memMB    float64
	lastMem  time.Time
}

func NewApp(assetsDir, modsDir string) *App {
	a := &App{
		loader:   assets.NewLoader(assetsDir),
		rules:    mods.LoadRules(modsDir),
		bootedAt: time.Now(),
	}
	a.loadBootAssets()
	return a
}

func (a *App) loadBootAssets() {
	if m, err := a.loader.LoadManifest(); err == nil {
		a.manifest = m
	}
	if img, err := a.loader.LoadPNG("common/ti.png"); err == nil {
		a.loginBg = ebiten.NewImageFromImage(img)
	} else {
		a.loadErr = fmt.Sprintf("ti.png: %v", err)
	}
	if img, err := a.loader.LoadPNG("common/508.png"); err == nil {
		a.hudAtlas = ebiten.NewImageFromImage(img)
		if frames, err := a.loader.LoadFR("common/508.fr"); err == nil {
			a.hudFrames = frames
		}
	}
}

func (a *App) addRipple(x, y int) {
	a.taps++
	a.ripples = append(a.ripples, ripple{x: float32(x), y: float32(y), age: 0})
	if len(a.ripples) > 12 {
		a.ripples = a.ripples[len(a.ripples)-12:]
	}
}

func (a *App) Update() error {
	a.tick++

	// Handle desktop mouse clicks and iOS multi-touch taps uniformly
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		x, y := ebiten.CursorPosition()
		a.addRipple(x, y)
	}
	touchIDs := inpututil.AppendJustPressedTouchIDs(nil)
	for _, id := range touchIDs {
		x, y := ebiten.TouchPosition(id)
		a.addRipple(x, y)
	}

	// Advance tap ripples
	next := a.ripples[:0]
	for _, r := range a.ripples {
		r.age += 1.0 / 60.0
		if r.age < 0.55 {
			next = append(next, r)
		}
	}
	a.ripples = next

	if time.Since(a.lastMem) >= time.Second {
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		a.memMB = float64(ms.Alloc) / (1024 * 1024)
		a.lastMem = time.Now()
	}
	return nil
}

func (a *App) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{8, 14, 28, 255})

	// 1. Draw official v37.1 starry login background scaled cleanly to logical 320x568
	if a.loginBg != nil {
		b := a.loginBg.Bounds()
		op := &ebiten.DrawImageOptions{}
		sx := float64(LogicalWidth) / float64(b.Dx())
		sy := float64(LogicalHeight) / float64(b.Dy())
		scale := math.Max(sx, sy)
		op.GeoM.Scale(scale, scale)
		dx := (float64(LogicalWidth) - float64(b.Dx())*scale) / 2
		dy := (float64(LogicalHeight) - float64(b.Dy())*scale) / 2
		op.GeoM.Translate(dx, dy)
		op.Filter = ebiten.FilterLinear
		screen.DrawImage(a.loginBg, op)
	}

	// 2. Demo live official .fr atlas slicing (draw 6 iconic buttons from 508.png + 508.fr)
	if a.hudAtlas != nil && len(a.hudFrames) >= 6 {
		barY := float64(LogicalHeight - 64)
		vector.DrawFilledRect(screen, 8, float32(barY-6), float32(LogicalWidth-16), 60, color.RGBA{8, 12, 24, 170}, false)
		for i := 0; i < 6; i++ {
			fr := a.hudFrames[i]
			sub := a.hudAtlas.SubImage(image.Rect(int(fr.X), int(fr.Y), int(fr.X+fr.W), int(fr.Y+fr.H))).(*ebiten.Image)
			op := &ebiten.DrawImageOptions{}
			bob := math.Sin(float64(a.tick)*0.07+float64(i)*0.7) * 2.0
			op.GeoM.Translate(float64(14+i*49), barY+bob)
			screen.DrawImage(sub, op)
		}
	}

	// 3. Touch / click ripples
	for _, r := range a.ripples {
		t := r.age / 0.55
		radius := 6 + t*34
		alpha := uint8((1 - t) * 220)
		vector.StrokeCircle(screen, r.x, r.y, radius, 2, color.RGBA{247, 214, 116, alpha}, true)
	}

	// 4. Compact Phase 0 native perf telemetry badge
	if a.rules.ShowPerfOverlay {
		vector.DrawFilledRect(screen, 6, 6, 308, 66, color.RGBA{0, 0, 0, 165}, false)
		assetInfo := "assets: embedded/local"
		if a.manifest != nil {
			assetInfo = fmt.Sprintf("v37.1:%d + bundle:%d (%.1fMB)", a.manifest.OfficialFiles, a.manifest.BaseBundleFiles, a.manifest.TotalSizeMB)
		} else if a.loadErr != "" {
			assetInfo = "ERR: " + a.loadErr
		}
		hud := fmt.Sprintf(
			"WorldOL Native (Phase 0) | Go %s\nFPS: %.1f  TPS: %.1f  RAM: %.1f MB  Taps: %d\n%s\nMods: Cap=%d Exp=%.1fx Gold=%d",
			runtime.Version(), ebiten.ActualFPS(), ebiten.ActualTPS(), a.memMB, a.taps,
			assetInfo, a.rules.LevelCap, a.rules.ExpMultiplier, a.rules.StarterWallet.Gold,
		)
		ebitenutil.DebugPrintAt(screen, hud, 12, 10)
	}
}

func (a *App) Layout(outsideWidth, outsideHeight int) (int, int) {
	return LogicalWidth, LogicalHeight
}
