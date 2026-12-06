package client

// ui_capture_test.go renders official .ui screens to PNG so they can be diffed
// against base.apk.1.1 screenshots at the same logical resolution.
//
//	WORLDOL_UI_CAPTURE=<outDir> WORLDOL_UI_IDS=211,2,42 go test ./pkg/client -run TestCaptureUIScreens
//
// Output: <outDir>/ui_<id>.png at LogicalWidth*2 x LogicalHeight*2.
// Full-screen roots (HUD / login / char select / char create) use the whole
// 360x640 canvas; the 320x480 era panels are centered with the official 80px
// letterbox offset, mirroring what base does on a 360x640 surface.

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"worldol-native/pkg/assets"
	"worldol-native/pkg/client/renderer"
)

var fullHeightUIs = map[int]bool{211: true, 212: true, 217: true, 216: true, 300: true, 308: true}

type uiCaptureGame struct {
	app    *App
	ids    []int
	idx    int
	outDir string
}

func (g *uiCaptureGame) Update() error {
	if g.idx >= len(g.ids) {
		return ebiten.Termination
	}
	return nil
}

func (g *uiCaptureGame) Layout(w, h int) (int, int) {
	return LogicalWidth * HiDPIScale, LogicalHeight * HiDPIScale
}

func (g *uiCaptureGame) Draw(screen *ebiten.Image) {
	if g.idx >= len(g.ids) {
		return
	}
	id := g.ids[g.idx]
	fb := renderer.GetFontBook()
	fb.BeginHiDPI(HiDPIScale)

	buf := ebiten.NewImage(LogicalWidth, LogicalHeight)
	buf.Fill(color.RGBA{22, 24, 31, 255})

	h := 480
	offY := (LogicalHeight - 480) / 2
	if fullHeightUIs[id] {
		h = LogicalHeight
		offY = 0
	}
	lu, err := renderer.NewLiveUI(g.app.res, g.app.atlas, id, LogicalWidth, h)
	if err != nil {
		fmt.Printf("ui %d load failed: %v\n", id, err)
		g.idx++
		fb.EndHiDPI()
		return
	}
	lu.OffsetY = offY
	lu.Layout()
	lu.Draw(buf)

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(HiDPIScale, HiDPIScale)
	op.Filter = ebiten.FilterNearest
	screen.DrawImage(buf, op)
	fb.FlushHiDPI(screen)
	fb.EndHiDPI()

	saveEbitenPNG(screen, filepath.Join(g.outDir, fmt.Sprintf("ui_%d.png", id)))
	g.idx++
}

func TestCaptureUIScreens(t *testing.T) {
	outDir := os.Getenv("WORLDOL_UI_CAPTURE")
	if outDir == "" {
		t.Skip("set WORLDOL_UI_CAPTURE=<dir> to render .ui screens")
	}
	spec := os.Getenv("WORLDOL_UI_IDS")
	if spec == "" {
		spec = "211,2,3,42,52,37,60,64,73,79,88,91,44,67,109,110,114,216,217,300"
	}
	var ids []int
	for _, s := range strings.Split(spec, ",") {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		n, err := strconv.Atoi(s)
		if err != nil {
			t.Fatalf("bad ui id %q", s)
		}
		ids = append(ids, n)
	}
	_ = os.MkdirAll(outDir, 0o755)

	assetsDir := os.Getenv("WORLDOL_ASSETS")
	if assetsDir == "" {
		assetsDir = "assets_pack"
	}
	res := assets.NewResolver(assets.NewLoader(assetsDir))
	app := &App{res: res, atlas: renderer.NewUIAtlas(res)}

	ebiten.SetWindowSize(LogicalWidth*HiDPIScale, LogicalHeight*HiDPIScale)
	ebiten.SetWindowTitle("WorldOL .ui capture")
	if err := ebiten.RunGame(&uiCaptureGame{app: app, ids: ids, outDir: outDir}); err != nil {
		t.Fatalf("capture err: %v", err)
	}
	_ = res
}
