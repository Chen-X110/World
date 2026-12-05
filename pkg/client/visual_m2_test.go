package client

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"worldol-native/pkg/assets"
	"worldol-native/pkg/client/renderer"
	"worldol-native/pkg/server"
)

type m2CaptureGame struct {
	app    *App
	outDir string
	step   int
	done   bool
}

func (g *m2CaptureGame) Update() error {
	if g.done {
		return ebiten.Termination
	}
	return nil
}

func (g *m2CaptureGame) Layout(w, h int) (int, int) {
	return LogicalWidth * 2, LogicalHeight * 2
}

func saveEbitenPNG(img *ebiten.Image, path string) {
	b := img.Bounds()
	pix := make([]byte, 4*b.Dx()*b.Dy())
	img.ReadPixels(pix)
	rgba := &image.RGBA{Pix: pix, Stride: 4 * b.Dx(), Rect: image.Rect(0, 0, b.Dx(), b.Dy())}
	f, err := os.Create(path)
	if err != nil {
		return
	}
	defer f.Close()
	_ = png.Encode(f, rgba)
}

func (g *m2CaptureGame) Draw(screen *ebiten.Image) {
	ws := g.app.world
	res := g.app.res
	fb := renderer.GetFontBook()

	switch g.step {
	case 0:
		// 1. Paper-doll 6-character showcase!
		buf := ebiten.NewImage(LogicalWidth, LogicalHeight)
		buf.Fill(color.RGBA{26, 36, 54, 255})
		specs := []struct {
			label string
			spec  renderer.PaperDollSpec
		}{
			{"男·初始", renderer.PaperDollSpec{Sex: 0}},
			{"男·圣诞银龙", renderer.PaperDollSpec{Sex: 0, HelmetIcon: 10077, ClothesIcon: 6137, TrousersIcon: 7089, ShoulderIcon: 4027, BackIcon: 5001, WeaponLeftIcon: 8030, WeaponLeftType: 13}},
			{"男·白狼虎刀", renderer.PaperDollSpec{Sex: 0, ClothesIcon: 6082, TrousersIcon: 7049, WeaponLeftIcon: 8197, WeaponLeftType: 16, MountIcon: 14017}},
			{"女·初始", renderer.PaperDollSpec{Sex: 1}},
			{"女·圣诞法杖", renderer.PaperDollSpec{Sex: 1, HelmetIcon: 10077, ClothesIcon: 6137, TrousersIcon: 7089, WeaponLeftIcon: 8397, WeaponLeftType: 19, MountIcon: 14009}},
			{"女·长弓披风", renderer.PaperDollSpec{Sex: 1, ClothesIcon: 6044, TrousersIcon: 7049, ShoulderIcon: 4027, BackIcon: 5001, WeaponLeftIcon: 8652, WeaponLeftType: 23}},
		}
		for i, sc := range specs {
			col := i % 3
			row := i / 3
			cx := float64(54 + col*106)
			cy := float64(190 + row*220)
			vector.DrawFilledRect(buf, float32(cx-46), float32(cy-120), 92, 160, color.RGBA{40, 56, 82, 255}, false)
			vector.StrokeRect(buf, float32(cx-46), float32(cy-120), 92, 160, 1, color.RGBA{185, 155, 85, 255}, false)
			if sp, err := renderer.NewPaperDollSprite(res, sc.spec); err == nil && sp != nil {
				sp.Draw(buf, cx, cy, false)
			}
			fb.DrawCentered(buf, sc.label, cx, cy+16, 10, color.RGBA{255, 232, 150, 255}, color.RGBA{0, 0, 0, 255})
		}
		fb.DrawCentered(buf, "官方纸娃娃 1:1 换装实测 (GameSprite.java)", LogicalWidth/2, 22, 12, color.RGBA{255, 240, 180, 255}, color.RGBA{0, 0, 0, 255})
		screen.Clear()
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(2, 2)
		op.Filter = ebiten.FilterNearest
		screen.DrawImage(buf, op)
		fb.FlushHiDPI(screen)
		saveEbitenPNG(screen, filepath.Join(g.outDir, "m2_paperdoll.png"))

	case 1:
		// Equip full real gear (圣诞帽/圣诞衣/圣诞裤/萍踪护肩/侠义披风/百炼银龙剑/白狼) -> 2.ui!
		for _, id := range []int{2056, 747, 748, 749, 2017, 13510, 31000, 9002, 9004, 9006, 11648, 14003} {
			ch := g.app.srv.ActiveCharacter()
			for idx, it := range ch.Inventory {
				if it.ID == id {
					g.app.srv.EquipBagItem(idx)
					break
				}
			}
		}
		ws.SyncFromServer()
		ws.bagTopTab = 0
		ws.bagInStorage = false
		ws.bagSelIdx = 0
		ws.openOverlayTab(overlayBag, 0)
		g.app.Draw(screen)
		saveEbitenPNG(screen, filepath.Join(g.outDir, "m2_bag_equip.png"))

	case 2:
		// Open 15.ui rich detail card for equipped 百炼银龙剑 (slot 8)
		ch := g.app.srv.ActiveCharacter()
		if eq, ok := ch.Equipped[8]; ok {
			rich := server.FormatRichItemDesc(eq, g.app.srv.Content().GetItemDef(eq.ID))
			ws.pushDetailWindow("已穿戴装备", rich, []string{"卸下装备", "关闭"}, []func(){nil, nil})
		}
		g.app.Draw(screen)
		saveEbitenPNG(screen, filepath.Join(g.outDir, "m2_item_detail_15.png"))
		ws.popups = nil

	case 3:
		// Switch 2.ui to 分解 tab (official 67.ui embedded!)
		ws.bagTopTab = 2
		ws.rebuildOverlayBtns()
		g.app.Draw(screen)
		saveEbitenPNG(screen, filepath.Join(g.outDir, "m2_bag_decompose_67.png"))

	case 4:
		// Open real 42.ui NPC shop (Shop 202 补给商人)
		ws.bagTopTab = 0
		ws.activeShopID = 202
		ws.shopSubTab = 0
		ws.openOverlayTab(overlayShop, 0)
		g.app.Draw(screen)
		saveEbitenPNG(screen, filepath.Join(g.outDir, "m2_shop_42.png"))

	case 5:
		// Open real 201.ui World Mall (神兵装备)
		ws.shopSubTab = 0
		ws.openOverlayTab(overlayShop, 1)
		g.app.Draw(screen)
		saveEbitenPNG(screen, filepath.Join(g.outDir, "m2_mall_201.png"))
		g.done = true
		return
	}
	g.step++
}

func TestCaptureModule2Visuals(t *testing.T) {
	outDir := os.Getenv("WORLDOL_CAPTURE_M2")
	if outDir == "" {
		t.Skip("set WORLDOL_CAPTURE_M2=<dir> to run GPU visual capture")
	}
	_ = os.MkdirAll(outDir, 0755)
	assetsDir := `E:\Project\World\src\assets_pack`
	res := assets.NewResolver(assets.NewLoader(assetsDir))
	srv := server.NewWorldServer(res, assetsDir, t.TempDir(), t.TempDir())
	ch, err := srv.CreateCharacter("剑心无尘", "东方", "侠客", 0, 14)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = srv.SelectCharacter(ch.ID)

	app := NewApp(assetsDir, t.TempDir())
	app.srv = srv
	app.res = res
	app.world = NewWorldScene(srv, res, app.atlas, "", nil, nil)
	app.world.SyncFromServer()
	app.screen = screenWorld

	ebiten.SetWindowSize(LogicalWidth*2, LogicalHeight*2)
	ebiten.SetWindowTitle("Module 2 Visual Capture")
	if err := ebiten.RunGame(&m2CaptureGame{app: app, outDir: outDir}); err != nil {
		t.Fatalf("capture game err: %v", err)
	}
}
