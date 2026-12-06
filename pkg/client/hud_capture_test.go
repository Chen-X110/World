package client

// hud_capture_test.go renders the *live* in-game HUD (world scene + 211.ui docks)
// to a pixel-exact 640x1136 PNG so it can be diffed 1:1 against base.apk.1.1.
//
//	WORLDOL_HUD_CAPTURE=dist/hudout WORLDOL_HUD_FRAMES=45 go test ./pkg/client -run TestCaptureHUD
//
// The capture starts the embedded WorldServer, quick-starts the saved character,
// advances N ticks (so camera/sprites settle) and blits one finished frame.

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"worldol-native/pkg/client/renderer"

	"github.com/hajimehoshi/ebiten/v2"
)

type hudCaptureGame struct {
	app    *App
	frames int
	wait   int
	out    string
	done   bool
}

func (g *hudCaptureGame) Update() error {
	if g.done {
		return ebiten.Termination
	}
	if g.wait > 0 {
		g.wait--
		return nil
	}
	if g.frames > 0 {
		g.frames--
		_ = g.app.Update()
		return nil
	}
	return nil
}

func (g *hudCaptureGame) Layout(w, h int) (int, int) {
	return LogicalWidth * HiDPIScale, LogicalHeight * HiDPIScale
}

func (g *hudCaptureGame) Draw(screen *ebiten.Image) {
	if g.done {
		return
	}
	if g.wait > 0 || g.frames > 0 {
		return
	}
	g.app.Draw(screen)
	saveEbitenPNG(screen, g.out)
	fmt.Println("hud capture written:", g.out, "font:", renderer.GetFontBook().Path())
	g.done = true
}

func TestCaptureHUD(t *testing.T) {
	out := os.Getenv("WORLDOL_HUD_CAPTURE")
	if out == "" {
		t.Skip("set WORLDOL_HUD_CAPTURE=<file.png> to render the live HUD")
	}
	if filepath.Ext(out) == "" {
		out = filepath.Join(out, "hud.png")
	}
	frames := 45
	if s := os.Getenv("WORLDOL_HUD_FRAMES"); s != "" {
		if n, err := strconv.Atoi(s); err == nil {
			frames = n
		}
	}
	assetsDir := os.Getenv("WORLDOL_ASSETS")
	if assetsDir == "" {
		assetsDir = "assets_pack"
	}
	modsDir := os.Getenv("WORLDOL_MODS")
	if modsDir == "" {
		modsDir = "mods"
	}
	saveDir := os.Getenv("WORLDOL_SAVES")
	if saveDir == "" {
		saveDir = "saves"
	}

	app := NewAppWithSaveDir(assetsDir, modsDir, saveDir)
	if scr := os.Getenv("WORLDOL_HUD_SCREEN"); scr != "" {
		switch scr {
		case "login":
			app.enterLogin()
		case "charselect":
			app.QuickStart()
			app.enterCharSelect()
		case "charcreate":
			app.QuickStart()
			app.enterCharCreate()
		default:
			t.Fatalf("unknown WORLDOL_HUD_SCREEN=%q", scr)
		}
	} else {
		app.QuickStart()
		if app.screen != screenWorld {
			t.Fatalf("quickstart did not reach world (screen=%d)", app.screen)
		}
		if ov := os.Getenv("WORLDOL_HUD_OVERLAY"); ov != "" {
			if app.world == nil {
				t.Fatalf("no world scene for overlay %q", ov)
			}
			switch ov {
			case "shop":
				app.world.activeShopID = 4
				app.world.openOverlayTab(overlayShop, 0)
			case "bag":
				app.world.openOverlayTab(overlayBag, 0)
			case "char":
				app.world.openOverlayTab(overlayChar, 0)
			case "mail":
				app.world.openOverlay(overlayMail)
			case "quest":
				app.world.openOverlayTab(overlayQuest, 0)
			case "social":
				app.world.openOverlayTab(overlaySocial, 0)
			case "map":
				app.world.openOverlayTab(overlayMap, 0)
			case "chat":
				app.world.openOverlayTab(overlayChat, 0)
			case "system":
				app.world.openOverlay(overlaySystem)
			case "pet":
				app.world.openOverlay(overlayPet)
			case "achieve":
				app.world.openOverlay(overlayAchieve)
			case "activity":
				app.world.openOverlayTab(overlayActivity, 0)
			case "country":
				app.world.openOverlay(overlayCountry)
			case "around":
				app.world.openOverlayTab(overlayAround, 0)
			case "docked":
				// keep the default collapsed dock
			default:
				t.Fatalf("unknown WORLDOL_HUD_OVERLAY=%q", ov)
			}
		}
	}

	ebiten.SetWindowSize(LogicalWidth*HiDPIScale, LogicalHeight*HiDPIScale)
	ebiten.SetWindowTitle("WorldOL HUD capture")
	g := &hudCaptureGame{app: app, frames: frames, wait: 5, out: out}
	if err := ebiten.RunGame(g); err != nil {
		t.Fatalf("hud capture err: %v", err)
	}
	if _, err := os.Stat(out); err != nil {
		t.Fatalf("no capture produced: %v", err)
	}
}
