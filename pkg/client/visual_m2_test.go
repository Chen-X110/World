package client

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"worldol-native/pkg/assets"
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
	srv := g.app.srv

	switch g.step {
	case 0:
		// Equip real gear including 百炼银龙剑 (5★, 3 gems), 圣诞套, 萍踪护肩, 侠义披风, 白狼坐骑
		for _, id := range []int{2056, 747, 748, 749, 2017, 13510, 31000, 9002, 9004, 9006, 11648, 14003} {
			ch := srv.ActiveCharacter()
			for idx, it := range ch.Inventory {
				if it.ID == id {
					srv.EquipBagItem(idx)
					break
				}
			}
		}
		// Enchant one bag weapon (虎啸长刀 20711) so detail view shows real green enchant + red unmet req + equipped comparison!
		ch := srv.ActiveCharacter()
		for idx, it := range ch.Inventory {
			if it.ID == 20711 {
				srv.EnchantBagItems([]int{idx})
				break
			}
		}
		ws.SyncFromServer()
		ws.bagTopTab = 0
		ws.bagInStorage = false
		ws.bagInspect = true // show official star/gem badges (common/28.png)!
		ws.bagSelIdx = 0
		ws.openOverlayTab(overlayBag, 0)
		g.app.Draw(screen)
		saveEbitenPNG(screen, filepath.Join(g.outDir, "m2_v2_bag_equip.png"))

	case 1:
		// 2.ui 移动仓库 1..9 dropdown menu (16.ui)
		ws.bagInspect = false
		ws.rebuildOverlayBtns()
		ch := srv.ActiveCharacter()
		opts := make([]string, 0, 10)
		cbs := make([]func(), 0, 10)
		for p := 1; p <= 9; p++ {
			opts = append(opts, fmt.Sprintf("移动仓库%d (%d)", p, len(ch.StoragePages[p])))
			cbs = append(cbs, nil)
		}
		opts = append(opts, "返回背包")
		cbs = append(cbs, nil)
		ws.pushChoiceMenu(opts, cbs)
		g.app.Draw(screen)
		saveEbitenPNG(screen, filepath.Join(g.outDir, "m2_v2_bag_storage_menu.png"))
		ws.popups = nil

	case 2:
		// 2.ui + 67.ui 分解 tab with 3 real queued items & bag dark masks!
		ws.bagTopTab = 2
		ws.bagDecomposeQueue = nil
		ch := srv.ActiveCharacter()
		for idx, it := range ch.Inventory {
			if server.IsEquippableType(it.Type) && len(ws.bagDecomposeQueue) < 3 {
				ws.bagDecomposeQueue = append(ws.bagDecomposeQueue, idx)
			}
		}
		ws.rebuildOverlayBtns()
		g.app.Draw(screen)
		saveEbitenPNG(screen, filepath.Join(g.outDir, "m2_v2_bag_decompose_queue.png"))

	case 3:
		// 2.ui + 67.ui 摆摊 tab with 普通摆摊 dropdown + 2 listed items
		ws.bagTopTab = 1
		ws.bagStallQueue = []int{0, 1}
		ws.rebuildOverlayBtns()
		g.app.Draw(screen)
		saveEbitenPNG(screen, filepath.Join(g.outDir, "m2_v2_bag_stall.png"))

	case 4:
		// 15.ui rich item detail for enchanted 虎啸长刀 (with red unmet req + green enchant + equipped comparison!)
		ws.bagTopTab = 0
		ws.rebuildOverlayBtns()
		ch := srv.ActiveCharacter()
		for _, it := range ch.Inventory {
			if it.ID == 20711 {
				comp, compDef := ws.equippedCompareForItem(ch, it)
				rich := server.FormatItemDescForChar(it, srv.Content().GetItemDef(it.ID), ch, comp, compDef)
				ws.pushDetailWindow("物品详情", rich, []string{"装备", "关闭"}, []func(){nil, nil})
				break
			}
		}
		g.app.Draw(screen)
		saveEbitenPNG(screen, filepath.Join(g.outDir, "m2_v2_detail_compare_15.png"))
		ws.popups = nil

	case 5:
		// 42.ui World Mall (shopID=4) selecting non-stackable equipment (百炼银龙剑) -> live try-on sprite (4228) + ONLY 购买 button!
		ws.activeShopID = 4
		ws.shopSubTab = 0
		ws.pageIdx = 0
		ws.overlaySel = 0
		ws.openOverlayTab(overlayShop, 0)
		g.app.Draw(screen)
		saveEbitenPNG(screen, filepath.Join(g.outDir, "m2_v2_shop42_equip_tryon.png"))

	case 6:
		// 42.ui World Mall page 2 selecting stackable consumable (活力药草) -> no try-on, shows 买99个/买30个/买1个!
		ws.activeShopID = 4
		ws.shopSubTab = 0
		ws.pageIdx = 1
		ws.overlaySel = 3 // 活力药草 (index 15 = page 1 idx 3)
		ws.rebuildOverlayBtns()
		g.app.Draw(screen)
		saveEbitenPNG(screen, filepath.Join(g.outDir, "m2_v2_shop42_stackable.png"))

	case 7:
		// 42.ui 出售 tab selecting stackable 活力药草 -> shows 出售全部 / 出售!
		ws.shopSubTab = 1
		ws.pageIdx = 0
		ws.overlaySel = 0
		ws.rebuildOverlayBtns()
		g.app.Draw(screen)
		saveEbitenPNG(screen, filepath.Join(g.outDir, "m2_v2_shop42_sell.png"))

	case 8:
		// Official 217.ui Login Screen (ti.png + 16+ + v36.7 + 帮助/更新/退出 + 【电信一区】 + 登录游戏 + 协议 + ©2011 谷得游戏)
		g.app.enterLogin()
		g.app.Draw(screen)
		saveEbitenPNG(screen, filepath.Join(g.outDir, "fix_login.png"))

	case 9:
		// Official 216.ui Character Select (3-slot circular stone stage + common/300.png + SPR 6002 + 人物状态 + 删除角色)
		g.app.enterCharSelect()
		g.app.Draw(screen)
		saveEbitenPNG(screen, filepath.Join(g.outDir, "fix_char_select.png"))

	case 10:
		// Official 300.ui Character Create (full-body 518.png + 8 class portraits 517.png + paper-doll + 职业简介)
		g.app.enterCharCreate()
		g.app.Draw(screen)
		saveEbitenPNG(screen, filepath.Join(g.outDir, "fix_char_create.png"))

	case 11:
		// Official 4.ui Bag Item Popup (温馨提示 + icon/name/x1/price + rich stats + 3-col blue button grid!)
		g.app.screen = screenWorld
		ws.bagTopTab = 0
		ws.bagInStorage = false
		ws.bagInspect = false
		ws.openOverlayTab(overlayBag, 0)
		ch := srv.ActiveCharacter()
		for _, it := range ch.Inventory {
			if it.ID == 20711 {
				def := srv.Content().GetItemDef(it.ID)
				body := server.FormatItemBodyForPopup(it, def, ch, nil, nil)
				ws.pushItemPopup("温馨提示", it, def, body, []string{"装备", "宝石", "装备绑定", "装备对比", "出售", "存入仓库"}, []func(){nil, nil, nil, nil, nil, nil}, nil)
				break
			}
		}
		g.app.Draw(screen)
		saveEbitenPNG(screen, filepath.Join(g.outDir, "fix_bag_4ui.png"))
		ws.popups = nil

	case 12:
		// Map #14 Overworld at (11,34): clean minimap (no hidden holiday portals), 日常 icon, glowing 新月古镇 portal, snow!
		g.app.screen = screenWorld
		ws.closeOverlay()
		srv.UpdatePlayerPos(11, 34, 2)
		ws.playerPX = float64(11*assets.MapTileSize + 12)
		ws.playerPY = float64(34*assets.MapTileSize + 18)
		ws.centerCameraOnPlayer()
		ws.weather.SyncMap(14, "新月古镇广场")
		g.app.Draw(screen)
		saveEbitenPNG(screen, filepath.Join(g.outDir, "fix_overworld_m14.png"))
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
	assetsDir := os.Getenv("WORLDOL_ASSETS")
	if assetsDir == "" {
		assetsDir = `assets_pack`
	}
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
	ebiten.SetWindowTitle("Module 2 1:1 Visual Proof")
	if err := ebiten.RunGame(&m2CaptureGame{app: app, outDir: outDir}); err != nil {
		t.Fatalf("capture game err: %v", err)
	}
}
