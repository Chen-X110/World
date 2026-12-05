package client

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

func TestProgressionViewActions(t *testing.T) {
	out := os.Getenv("WORLDOL_CAPTURE_PROGRESSION")
	if out == "" {
		t.Skip("set WORLDOL_CAPTURE_PROGRESSION to run the GPU interaction and capture test")
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		t.Fatal(err)
	}
	app := NewAppWithSaveDir(filepath.Join("..", "..", "assets_pack"), filepath.Join("..", "..", "mods"), t.TempDir())
	ch, err := app.srv.CreateCharacter("养成验证", "东方", "侠客", 0, 14)
	if err != nil {
		t.Fatal(err)
	}
	app.enterWorldWithChar(ch.ID)
	if app.screen != screenWorld {
		t.Fatal("failed to open the world after character selection")
	}
	ebiten.SetWindowSize(LogicalWidth*2, LogicalHeight*2)
	ebiten.SetWindowTitle("Progression interaction and visual check")
	capture := &progressionCapture{app: app, out: out}
	if err := ebiten.RunGame(capture); err != nil {
		t.Fatal(err)
	}
}

type progressionCapture struct {
	app  *App
	out  string
	step int
	err  error
}

func (g *progressionCapture) Layout(_, _ int) (int, int) {
	return LogicalWidth * 2, LogicalHeight * 2
}

func (g *progressionCapture) Update() error {
	if g.err != nil {
		return g.err
	}
	if g.step == 8 {
		return ebiten.Termination
	}
	return nil
}

func (g *progressionCapture) Draw(screen *ebiten.Image) {
	if g.err != nil || g.step >= 8 {
		return
	}
	w := g.app.world
	before := w.srv.ActiveCharacter()
	names := [8]string{"character-overview", "character-attributes", "character-skills", "character-social", "pet-companions", "pet-attributes", "pet-equipment", "pet-skills"}
	switch g.step {
	case 0:
		w.openOverlay(overlayChar)
	case 1:
		w.handleOverlayTap(123, 90)
		w.handleOverlayTap(256, 167)
		if got := w.srv.ActiveCharacter(); got.Str != before.Str+1 || got.AttrPts != before.AttrPts-1 {
			g.err = fmt.Errorf("attribute button did not spend a point")
		}
	case 2:
		w.handleOverlayTap(190, 90)
		w.handleOverlayTap(263, 167)
		if got := w.srv.ActiveCharacter(); got.SkillRanks["steady-breath"] != 1 || got.SkillPts != before.SkillPts-2 {
			g.err = fmt.Errorf("skill button did not learn the selected skill")
		}
	case 3:
		w.handleOverlayTap(264, 90)
	case 4:
		w.handleOverlayTap(264, 36)
		w.openOverlay(overlayPet)
		w.handleOverlayTap(72, 336)
		if w.srv.ActiveCharacter().PetActive == before.PetActive {
			g.err = fmt.Errorf("pet deployment button did not change the deployment state")
		}
	case 5:
		w.handleOverlayTap(123, 90)
	case 6:
		w.handleOverlayTap(190, 90)
		w.handleOverlayTap(260, 220)
		if w.srv.ActiveCharacter().CurrentPetProgress().Accessory.ID == 0 {
			g.err = fmt.Errorf("pet equipment button did not transfer gear")
		}
	case 7:
		w.handleOverlayTap(264, 90)
		w.handleOverlayTap(263, 167)
		if w.srv.ActiveCharacter().CurrentPetProgress().SkillRanks["steady-breath"] != 1 {
			g.err = fmt.Errorf("pet skill button did not train the selected skill")
		}
	}
	name := filepath.Join(g.out, names[g.step]+".png")
	g.app.Draw(screen)
	saveEbitenPNG(screen, name)
	if _, err := os.Stat(name); err != nil && g.err == nil {
		g.err = err
	}
	g.step++
}
