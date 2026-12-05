package client

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"path/filepath"
	"runtime"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"worldol-native/pkg/assets"
	"worldol-native/pkg/client/renderer"
	"worldol-native/pkg/server"
)

const (
	LogicalWidth  = 320
	LogicalHeight = 568
	HiDPIScale    = 2
)

type gameScreen int

const (
	screenLogin gameScreen = iota
	screenCharSelect
	screenCharCreate
	screenWorld
	screenDebug
)

type debugMode int

const (
	dbgMap debugMode = iota
	dbgUI
	dbgSPR
)

var presetNames = []string{"剑心无尘", "破晓星河", "沧海月明", "青莲剑仙", "凌云傲雪", "风华绝代"}

// App is the Phase 2 full playable native Ebitengine client + embedded Go WorldServer.
type App struct {
	loader   *assets.Loader
	res      *assets.Resolver
	atlas    *renderer.UIAtlas
	srv      *server.WorldServer
	manifest *assets.Manifest
	gmURL    string

	screen  gameScreen
	loginBg *ebiten.Image
	world   *WorldScene

	// Character select / create state
	selCharIdx    int
	createRaceIdx int
	createJobIdx  int
	createSex     int
	createNameIdx int
	createCityIdx int
	previewMale   *renderer.SpritePlayer
	previewFemale *renderer.SpritePlayer
	screenBtns    []uiRectBtn
	statusMsg     string

	// Phase 1 Resource Debugger (still accessible 1-click from Login or World HUD)
	dbgMode     debugMode
	dbgMapRend  *renderer.MapRenderer
	dbgMapIDs   []int
	dbgMapIdx   int
	dbgUIRend   *renderer.UIPreviewRenderer
	dbgUIIDs    []int
	dbgUIIdx    int
	dbgSprPlay  *renderer.SpritePlayer
	dbgSprIDs   []int
	dbgSprIdx   int
	dbgSprMirr  bool
	dbgSprAnim  int
	dbgBtns     []uiRectBtn
	dragging    bool
	dragTouchID ebiten.TouchID
	lastDragX   int
	lastDragY   int

	tick       uint64
	memMB      float64
	lastMem    time.Time
	pixelBuf   *ebiten.Image
	overlayBuf *ebiten.Image
}

func NewApp(assetsDir, modsDir string) *App {
	saveDir := filepath.Join(filepath.Dir(assetsDir), "..", "saves")
	return NewAppWithSaveDir(assetsDir, modsDir, saveDir)
}

func NewAppWithSaveDir(assetsDir, modsDir, saveDir string) *App {
	loader := assets.NewLoader(assetsDir)
	res := assets.NewResolver(loader)
	atlas := renderer.NewUIAtlas(res)
	srv := server.NewWorldServer(res, assetsDir, modsDir, saveDir)
	gmURL := srv.StartGMHTTP()

	a := &App{
		loader:     loader,
		res:        res,
		atlas:      atlas,
		srv:        srv,
		gmURL:      gmURL,
		screen:     screenLogin,
		dbgMode:    dbgMap,
		dbgMapRend: renderer.NewMapRenderer(res),
		dbgUIRend:  renderer.NewUIPreviewRenderer(res, LogicalWidth, LogicalHeight-36),
		dbgMapIDs:  []int{14, 5, 960, 1, 35, 98, 818, 100},
		dbgUIIDs:   []int{211, 213, 216, 42, 100, 102, 317},
		dbgSprIDs:  []int{100, 200, 300, 500, 600, 1209, 1216, 1217, 1303, 1338},
		pixelBuf:   ebiten.NewImage(LogicalWidth, LogicalHeight),
		overlayBuf: ebiten.NewImage(LogicalWidth, LogicalHeight),
	}
	if m, err := loader.LoadManifest(); err == nil {
		a.manifest = m
	}
	if img, err := loader.LoadPNG("common/ti.png"); err == nil {
		a.loginBg = ebiten.NewImageFromImage(img)
	}
	a.previewMale, _ = renderer.NewSpritePlayer(res, 100)
	a.previewFemale, _ = renderer.NewSpritePlayer(res, 300)

	// Append all 317 maps for debugger
	if avail := res.ListAvailableMapIDs(); len(avail) > 0 {
		seen := make(map[int]bool, len(a.dbgMapIDs))
		for _, id := range a.dbgMapIDs {
			seen[id] = true
		}
		for _, id := range avail {
			if !seen[id] {
				a.dbgMapIDs = append(a.dbgMapIDs, id)
			}
		}
	}

	a.world = NewWorldScene(srv, res, atlas, gmURL,
		func() { a.enterDebug() },
		func() { a.enterCharSelect() },
	)

	a.buildLoginBtns()
	a.buildDebugBtns()
	return a
}

func (a *App) enterLogin() {
	a.screen = screenLogin
	a.statusMsg = ""
	a.buildLoginBtns()
}

func (a *App) enterCharSelect() {
	a.screen = screenCharSelect
	a.statusMsg = ""
	chars := a.srv.ListCharacters()
	if a.selCharIdx >= len(chars) {
		a.selCharIdx = 0
	}
	a.buildCharSelectBtns()
}

func (a *App) enterCharCreate() {
	a.screen = screenCharCreate
	a.statusMsg = ""
	a.buildCharCreateBtns()
}

func (a *App) enterWorldWithChar(charID int) {
	if _, err := a.srv.SelectCharacter(charID); err != nil {
		a.statusMsg = err.Error()
		return
	}
	a.world.SyncFromServer()
	a.screen = screenWorld
}

func (a *App) enterDebug() {
	if a.dbgMapRend.Map() == nil {
		a.dbgLoadMap()
		a.dbgLoadUI()
		a.dbgLoadSPR()
	}
	a.screen = screenDebug
}

func (a *App) buildLoginBtns() {
	a.screenBtns = []uiRectBtn{
		{x: 56, y: 376, w: 208, h: 42, label: "进入世界 (单机原生版)", style: 1, onTap: func() {
			chars := a.srv.ListCharacters()
			if len(chars) == 0 {
				a.enterCharCreate()
			} else {
				a.enterCharSelect()
			}
		}},
		{x: 56, y: 428, w: 208, h: 34, label: "资源调试器 (地图 / UI / SPR)", style: 2, onTap: func() {
			a.enterDebug()
		}},
	}
}

func (a *App) buildCharSelectBtns() {
	chars := a.srv.ListCharacters()
	btns := make([]uiRectBtn, 0, len(chars)+3)
	for i, c := range chars {
		idx := i
		label := fmt.Sprintf("%s · Lv.%d %s %s", c.Name, c.Level, c.Race, c.Job)
		st := 2
		if idx == a.selCharIdx {
			st = 0
		}
		btns = append(btns, uiRectBtn{
			x: 24, y: 214 + i*42, w: 272, h: 34, label: label, style: st,
			onTap: func() {
				a.selCharIdx = idx
				a.buildCharSelectBtns()
			},
		})
	}
	if len(chars) > 0 {
		btns = append(btns, uiRectBtn{
			x: 24, y: 404, w: 132, h: 38, label: "进入游戏", style: 1,
			onTap: func() {
				if a.selCharIdx >= 0 && a.selCharIdx < len(chars) {
					a.enterWorldWithChar(chars[a.selCharIdx].ID)
				}
			},
		})
	}
	if len(chars) < 4 {
		btns = append(btns, uiRectBtn{
			x: 164, y: 404, w: 132, h: 38, label: "创建新角色", style: 3,
			onTap: func() { a.enterCharCreate() },
		})
	}
	btns = append(btns, uiRectBtn{
		x: 96, y: 454, w: 128, h: 30, label: "返回标题页", style: 2,
		onTap: func() { a.enterLogin() },
	})
	a.screenBtns = btns
}

func (a *App) buildCharCreateBtns() {
	race := server.RacePresets[a.createRaceIdx]
	if a.createJobIdx >= len(race.Jobs) {
		a.createJobIdx = 0
	}
	cities := []struct {
		name  string
		mapID int
	}{
		{"新月古镇广场", 14},
		{"新手村", 1},
		{"太阳城", 960},
		{"风沙镇", 35},
	}
	if a.createCityIdx >= len(cities) {
		a.createCityIdx = 0
	}

	btns := []uiRectBtn{
		// Race selector
		{x: 24, y: 214, w: 46, h: 28, label: "<", style: 2, onTap: func() {
			a.createRaceIdx = (a.createRaceIdx + len(server.RacePresets) - 1) % len(server.RacePresets)
			a.createJobIdx = 0
			a.buildCharCreateBtns()
		}},
		{x: 250, y: 214, w: 46, h: 28, label: ">", style: 2, onTap: func() {
			a.createRaceIdx = (a.createRaceIdx + 1) % len(server.RacePresets)
			a.createJobIdx = 0
			a.buildCharCreateBtns()
		}},
		// Job selector
		{x: 24, y: 252, w: 46, h: 28, label: "<", style: 2, onTap: func() {
			jobs := server.RacePresets[a.createRaceIdx].Jobs
			a.createJobIdx = (a.createJobIdx + len(jobs) - 1) % len(jobs)
			a.buildCharCreateBtns()
		}},
		{x: 250, y: 252, w: 46, h: 28, label: ">", style: 2, onTap: func() {
			jobs := server.RacePresets[a.createRaceIdx].Jobs
			a.createJobIdx = (a.createJobIdx + 1) % len(jobs)
			a.buildCharCreateBtns()
		}},
		// Sex selector
		{x: 24, y: 290, w: 132, h: 28, label: "男侠", style: boolStyle(a.createSex == 0), onTap: func() {
			a.createSex = 0
			a.buildCharCreateBtns()
		}},
		{x: 164, y: 290, w: 132, h: 28, label: "女侠", style: boolStyle(a.createSex == 1), onTap: func() {
			a.createSex = 1
			a.buildCharCreateBtns()
		}},
		// Name preset selector
		{x: 24, y: 328, w: 46, h: 28, label: "换名", style: 0, onTap: func() {
			a.createNameIdx = (a.createNameIdx + 1) % len(presetNames)
			a.buildCharCreateBtns()
		}},
		// Start city selector
		{x: 24, y: 366, w: 46, h: 28, label: "换城", style: 0, onTap: func() {
			a.createCityIdx = (a.createCityIdx + 1) % len(cities)
			a.buildCharCreateBtns()
		}},
		// Confirm Create & Enter World!
		{x: 24, y: 418, w: 180, h: 38, label: "创建角色并进入世界", style: 1, onTap: func() {
			r := server.RacePresets[a.createRaceIdx]
			job := r.Jobs[a.createJobIdx%len(r.Jobs)]
			name := presetNames[a.createNameIdx%len(presetNames)]
			city := cities[a.createCityIdx%len(cities)]
			ch, err := a.srv.CreateCharacter(name, r.Name, job, a.createSex, city.mapID)
			if err != nil {
				a.statusMsg = err.Error()
				return
			}
			a.enterWorldWithChar(ch.ID)
		}},
		{x: 212, y: 418, w: 84, h: 38, label: "返回", style: 4, onTap: func() {
			if len(a.srv.ListCharacters()) > 0 {
				a.enterCharSelect()
			} else {
				a.enterLogin()
			}
		}},
	}
	a.screenBtns = btns
}

func boolStyle(active bool) int {
	if active {
		return 1
	}
	return 2
}

// --- Phase 1 Debug Previewer Helpers ---

func (a *App) buildDebugBtns() {
	by := LogicalHeight - 30
	a.dbgBtns = []uiRectBtn{
		{x: 4, y: by, w: 44, h: 24, label: "MAP", style: 2, onTap: func() { a.dbgMode = dbgMap }},
		{x: 52, y: by, w: 36, h: 24, label: "UI", style: 2, onTap: func() { a.dbgMode = dbgUI }},
		{x: 92, y: by, w: 40, h: 24, label: "SPR", style: 2, onTap: func() { a.dbgMode = dbgSPR }},
		{x: 136, y: by, w: 56, h: 24, label: "回游戏", style: 1, onTap: func() {
			if a.srv.ActiveCharacter() != nil {
				a.screen = screenWorld
			} else {
				a.enterLogin()
			}
		}},
		{x: 196, y: by, w: 28, h: 24, label: "<", style: 2, onTap: a.dbgStepPrev},
		{x: 228, y: by, w: 28, h: 24, label: ">", style: 2, onTap: a.dbgStepNext},
		{x: 260, y: by, w: 56, h: 24, label: "OPT", style: 2, onTap: a.dbgToggleOpt},
	}
}

func (a *App) dbgLoadMap() {
	if len(a.dbgMapIDs) > 0 {
		_ = a.dbgMapRend.LoadMap(a.dbgMapIDs[a.dbgMapIdx])
	}
}
func (a *App) dbgLoadUI() {
	if len(a.dbgUIIDs) > 0 {
		_ = a.dbgUIRend.LoadUI(a.dbgUIIDs[a.dbgUIIdx])
	}
}
func (a *App) dbgLoadSPR() {
	if len(a.dbgSprIDs) > 0 {
		a.dbgSprPlay, _ = renderer.NewSpritePlayer(a.res, a.dbgSprIDs[a.dbgSprIdx])
		a.dbgSprAnim = 0
	}
}
func (a *App) dbgStepPrev() {
	switch a.dbgMode {
	case dbgMap:
		a.dbgMapIdx = (a.dbgMapIdx + len(a.dbgMapIDs) - 1) % len(a.dbgMapIDs)
		a.dbgLoadMap()
	case dbgUI:
		a.dbgUIIdx = (a.dbgUIIdx + len(a.dbgUIIDs) - 1) % len(a.dbgUIIDs)
		a.dbgLoadUI()
	case dbgSPR:
		a.dbgSprIdx = (a.dbgSprIdx + len(a.dbgSprIDs) - 1) % len(a.dbgSprIDs)
		a.dbgLoadSPR()
	}
}
func (a *App) dbgStepNext() {
	switch a.dbgMode {
	case dbgMap:
		a.dbgMapIdx = (a.dbgMapIdx + 1) % len(a.dbgMapIDs)
		a.dbgLoadMap()
	case dbgUI:
		a.dbgUIIdx = (a.dbgUIIdx + 1) % len(a.dbgUIIDs)
		a.dbgLoadUI()
	case dbgSPR:
		a.dbgSprIdx = (a.dbgSprIdx + 1) % len(a.dbgSprIDs)
		a.dbgLoadSPR()
	}
}
func (a *App) dbgToggleOpt() {
	switch a.dbgMode {
	case dbgMap:
		a.dbgMapRend.ShowGrid = !a.dbgMapRend.ShowGrid
	case dbgUI:
		a.dbgUIRend.WireMode = !a.dbgUIRend.WireMode
	case dbgSPR:
		if a.dbgSprPlay != nil && a.dbgSprPlay.AnimCount() > 1 {
			a.dbgSprAnim = (a.dbgSprAnim + 1) % a.dbgSprPlay.AnimCount()
			a.dbgSprPlay.SetAnimIndex(a.dbgSprAnim)
		} else {
			a.dbgSprMirr = !a.dbgSprMirr
		}
	}
}

// --- Ebitengine Game Interface ---

func (a *App) Update() error {
	a.tick++
	if time.Since(a.lastMem) > time.Second {
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		a.memMB = float64(ms.Alloc) / (1024 * 1024)
		a.lastMem = time.Now()
	}

	// Collect single tap (mouse click OR touch press) mapped cleanly back to 320x568 logical coordinates
	tapped := false
	tapX, tapY := 0, 0
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		mx, my := ebiten.CursorPosition()
		tapX, tapY = mx/HiDPIScale, my/HiDPIScale
		tapped = true
	}
	var justTouches []ebiten.TouchID
	justTouches = inpututil.AppendJustPressedTouchIDs(justTouches)
	if len(justTouches) > 0 {
		tx, ty := ebiten.TouchPosition(justTouches[0])
		tapX, tapY = tx/HiDPIScale, ty/HiDPIScale
		tapped = true
	}

	switch a.screen {
	case screenLogin, screenCharSelect, screenCharCreate:
		if a.previewMale != nil {
			a.previewMale.Update()
		}
		if a.previewFemale != nil {
			a.previewFemale.Update()
		}
		if tapped {
			for _, b := range a.screenBtns {
				if b.hit(tapX, tapY) {
					b.onTap()
					break
				}
			}
		}

	case screenWorld:
		if tapped {
			a.world.HandleTap(tapX, tapY)
		}
		a.world.Update()

	case screenDebug:
		a.updateDebug(tapped, tapX, tapY, justTouches)
	}
	return nil
}

func (a *App) updateDebug(tapped bool, tapX, tapY int, justTouches []ebiten.TouchID) {
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowLeft) {
		a.dbgStepPrev()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowRight) {
		a.dbgStepNext()
	}
	if tapped {
		for _, b := range a.dbgBtns {
			if b.hit(tapX, tapY) {
				b.onTap()
				return
			}
		}
		if a.dbgMode == dbgMap && tapY < LogicalHeight-36 {
			a.dragging = true
			a.lastDragX, a.lastDragY = tapX, tapY
			if len(justTouches) > 0 {
				a.dragTouchID = justTouches[0]
			} else {
				a.dragTouchID = -1
			}
		}
	}
	if a.dragging {
		if a.dragTouchID >= 0 {
			tx, ty := ebiten.TouchPosition(a.dragTouchID)
			tx /= HiDPIScale
			ty /= HiDPIScale
			if tx == 0 && ty == 0 {
				a.dragging = false
			} else {
				a.dbgMapRend.CamX -= float64(tx - a.lastDragX)
				a.dbgMapRend.CamY -= float64(ty - a.lastDragY)
				a.dbgMapRend.ClampCamera(LogicalWidth, LogicalHeight-36)
				a.lastDragX, a.lastDragY = tx, ty
			}
		} else if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
			mx, my := ebiten.CursorPosition()
			mx /= HiDPIScale
			my /= HiDPIScale
			a.dbgMapRend.CamX -= float64(mx - a.lastDragX)
			a.dbgMapRend.CamY -= float64(my - a.lastDragY)
			a.dbgMapRend.ClampCamera(LogicalWidth, LogicalHeight-36)
			a.lastDragX, a.lastDragY = mx, my
		} else {
			a.dragging = false
		}
	}
	if a.dbgMode == dbgMap {
		a.dbgMapRend.Update()
	} else if a.dbgMode == dbgSPR && a.dbgSprPlay != nil {
		a.dbgSprPlay.Update()
	}
}

func (a *App) Draw(hiScreen *ebiten.Image) {
	fb := renderer.GetFontBook()
	fb.BeginHiDPI(HiDPIScale)
	defer fb.EndHiDPI()

	a.pixelBuf.Fill(color.RGBA{12, 16, 28, 255})
	switch a.screen {
	case screenLogin:
		a.drawLoginScreen(a.pixelBuf)
	case screenCharSelect:
		a.drawCharSelectScreen(a.pixelBuf)
	case screenCharCreate:
		a.drawCharCreateScreen(a.pixelBuf)
	case screenWorld:
		a.world.DrawBase(a.pixelBuf, ebiten.ActualFPS(), a.memMB)
	case screenDebug:
		a.drawDebugScreen(a.pixelBuf)
	}

	// Blit razor-sharp 320x568 pixel art at 2x Nearest onto 640x1136 HiDPI screen
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(HiDPIScale, HiDPIScale)
	op.Filter = ebiten.FilterNearest
	hiScreen.DrawImage(a.pixelBuf, op)

	// Flush Pass 1 Chinese text directly at crisp native 2x HiDPI!
	fb.FlushHiDPI(hiScreen)

	// Pass 2: if a WorldScene modal overlay is open, composite cleanly ABOVE world labels!
	if a.screen == screenWorld && a.world.HasOverlay() {
		a.overlayBuf.Clear()
		a.world.DrawOverlay(a.overlayBuf)
		op2 := &ebiten.DrawImageOptions{}
		op2.GeoM.Scale(HiDPIScale, HiDPIScale)
		op2.Filter = ebiten.FilterNearest
		hiScreen.DrawImage(a.overlayBuf, op2)
		fb.FlushHiDPI(hiScreen)

		// Pass 3: secondary official popup modals (14.ui / 15.ui / 16.ui) above overlay text!
		if a.world.HasPopups() {
			a.overlayBuf.Clear()
			a.world.DrawPopups(a.overlayBuf)
			hiScreen.DrawImage(a.overlayBuf, op2)
			fb.FlushHiDPI(hiScreen)
		}
	}
}

func (a *App) drawBackdrop(screen *ebiten.Image) {
	if a.loginBg != nil {
		b := a.loginBg.Bounds()
		scale := math.Max(float64(LogicalWidth)/float64(b.Dx()), float64(LogicalHeight)/float64(b.Dy()))
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate((float64(LogicalWidth)-float64(b.Dx())*scale)/2, (float64(LogicalHeight)-float64(b.Dy())*scale)/2)
		screen.DrawImage(a.loginBg, op)
	}
}

func (a *App) drawLoginScreen(screen *ebiten.Image) {
	a.drawBackdrop(screen)
	vector.DrawFilledRect(screen, 0, 0, LogicalWidth, LogicalHeight, color.RGBA{4, 6, 12, 95}, false)

	fb := renderer.GetFontBook()
	drawGoldPanel(screen, a.atlas, 24, 68, LogicalWidth-48, 98, "")
	fb.DrawCentered(screen, "世 界 O L", LogicalWidth/2, 86, 28, color.RGBA{255, 226, 120, 255}, color.RGBA{30, 14, 4, 255})
	fb.DrawCentered(screen, "原生 60FPS 单机典藏版 · 支持自由二开", LogicalWidth/2, 126, 12, color.RGBA{220, 236, 255, 255}, color.RGBA{10, 12, 20, 240})

	// Info strip
	drawGoldPanel(screen, a.atlas, 24, 478, LogicalWidth-48, 70, "")
	r := a.srv.Rules()
	fb.DrawCentered(screen, fmt.Sprintf("内置Go服务端就绪 · %d张地图 · %d个NPC", len(a.dbgMapIDs), a.srv.Content().TotalNPCs), LogicalWidth/2, 492, 10, color.RGBA{150, 240, 185, 255}, color.RGBA{0, 0, 0, 220})
	fb.DrawCentered(screen, fmt.Sprintf("规则: %s (%.1fx经验)", r.ProfileName, r.ExpMultiplier), LogicalWidth/2, 510, 10, color.RGBA{255, 224, 130, 240}, color.RGBA{0, 0, 0, 220})
	fb.DrawCentered(screen, fmt.Sprintf("FPS: %.0f | RAM: %.1fMB | GM: %s", ebiten.ActualFPS(), a.memMB, a.gmURL), LogicalWidth/2, 526, 9, color.RGBA{175, 195, 230, 220}, color.RGBA{0, 0, 0, 200})

	for _, b := range a.screenBtns {
		drawGameButton(screen, a.atlas, b)
	}
}

func (a *App) drawCharSelectScreen(screen *ebiten.Image) {
	a.drawBackdrop(screen)
	vector.DrawFilledRect(screen, 0, 0, LogicalWidth, LogicalHeight, color.RGBA{4, 6, 12, 165}, false)
	drawGoldPanel(screen, a.atlas, 14, 26, LogicalWidth-28, 476, "选择角色 · 单机存档")

	chars := a.srv.ListCharacters()
	fb := renderer.GetFontBook()
	a.atlas.DrawFrameScaled(screen, 701, 48, 92, 66, 136, 126)
	if a.selCharIdx >= 0 && a.selCharIdx < len(chars) {
		c := chars[a.selCharIdx]
		sp := a.previewMale
		if c.Sex == 1 {
			sp = a.previewFemale
		}
		if sp != nil {
			sp.Draw(screen, LogicalWidth/2, 152, false)
		}
		fb.DrawCentered(screen, fmt.Sprintf("%s · %s", c.Name, a.srv.Content().MapDisplayName(c.MapID)), LogicalWidth/2, 174, 11, color.RGBA{255, 228, 125, 255}, color.RGBA{0, 0, 0, 230})
	} else {
		fb.DrawCentered(screen, "暂无角色，请点击创建", LogicalWidth/2, 122, 12, color.RGBA{200, 215, 240, 220}, color.RGBA{0, 0, 0, 200})
	}

	for _, b := range a.screenBtns {
		drawGameButton(screen, a.atlas, b)
	}
}

func (a *App) drawCharCreateScreen(screen *ebiten.Image) {
	a.drawBackdrop(screen)
	vector.DrawFilledRect(screen, 0, 0, LogicalWidth, LogicalHeight, color.RGBA{4, 6, 12, 170}, false)
	drawGoldPanel(screen, a.atlas, 14, 24, LogicalWidth-28, 460, "创建新角色")

	fb := renderer.GetFontBook()
	a.atlas.DrawFrameScaled(screen, 701, 48, 96, 62, 128, 128)
	sp := a.previewMale
	if a.createSex == 1 {
		sp = a.previewFemale
	}
	if sp != nil {
		sp.Draw(screen, LogicalWidth/2, 152, false)
	}

	race := server.RacePresets[a.createRaceIdx]
	job := race.Jobs[a.createJobIdx%len(race.Jobs)]
	name := presetNames[a.createNameIdx%len(presetNames)]
	cityNames := []string{"新月古镇广场", "新手村", "太阳城", "风沙镇"}
	city := cityNames[a.createCityIdx%len(cityNames)]

	fb.DrawCentered(screen, "种族: "+race.Name, LogicalWidth/2, 221, 13, color.RGBA{255, 230, 140, 255}, color.RGBA{0, 0, 0, 230})
	fb.DrawCentered(screen, "职业: "+job, LogicalWidth/2, 259, 13, color.RGBA{160, 230, 255, 255}, color.RGBA{0, 0, 0, 230})
	fb.Draw(screen, "角色名: "+name, 82, 335, 13, color.RGBA{255, 245, 210, 255})
	fb.Draw(screen, "出生城: "+city, 82, 373, 13, color.RGBA{150, 245, 180, 255})

	if a.statusMsg != "" {
		fb.DrawCentered(screen, a.statusMsg, LogicalWidth/2, 464, 11, color.RGBA{255, 110, 110, 255}, color.RGBA{0, 0, 0, 220})
	}
	for _, b := range a.screenBtns {
		drawGameButton(screen, a.atlas, b)
	}
}

func (a *App) drawDebugScreen(screen *ebiten.Image) {
	viewH := LogicalHeight - 36
	switch a.dbgMode {
	case dbgMap:
		a.dbgMapRend.Draw(screen, LogicalWidth, viewH)
	case dbgUI:
		for y := 0; y < viewH; y += 16 {
			for x := 0; x < LogicalWidth; x += 16 {
				c := color.RGBA{22, 26, 40, 255}
				if ((x/16)+(y/16))%2 == 0 {
					c = color.RGBA{30, 35, 52, 255}
				}
				vector.DrawFilledRect(screen, float32(x), float32(y), 16, 16, c, false)
			}
		}
		a.dbgUIRend.Draw(screen)
	case dbgSPR:
		cx, cy := float32(LogicalWidth/2), float32(viewH/2+40)
		vector.StrokeLine(screen, cx-60, cy, cx+60, cy, 1, color.RGBA{90, 110, 150, 120}, false)
		vector.StrokeLine(screen, cx, cy-80, cx, cy+40, 1, color.RGBA{90, 110, 150, 120}, false)
		if a.dbgSprPlay != nil {
			a.dbgSprPlay.Draw(screen, float64(cx), float64(cy), a.dbgSprMirr)
		}
	}

	vector.DrawFilledRect(screen, 0, float32(LogicalHeight-36), LogicalWidth, 36, color.RGBA{10, 13, 22, 238}, false)
	for _, b := range a.dbgBtns {
		bCopy := b
		if (b.label == "MAP" && a.dbgMode == dbgMap) || (b.label == "UI" && a.dbgMode == dbgUI) || (b.label == "SPR" && a.dbgMode == dbgSPR) {
			bCopy.style = 1
		}
		drawGameButton(screen, a.atlas, bCopy)
	}

	vector.DrawFilledRect(screen, 4, 4, 232, 34, color.RGBA{8, 10, 18, 190}, false)
	var detail string
	switch a.dbgMode {
	case dbgMap:
		if m := a.dbgMapRend.Map(); m != nil {
			detail = fmt.Sprintf("Map #%d (%dx%d) Grid:%v", m.MapID, m.Cols, m.Rows, a.dbgMapRend.ShowGrid)
		}
	case dbgUI:
		if u := a.dbgUIRend.UI(); u != nil {
			detail = fmt.Sprintf("UI %d.ui (%d widgets)", u.ID, u.CountWidgets())
		}
	case dbgSPR:
		if a.dbgSprPlay != nil && a.dbgSprPlay.Def != nil {
			detail = fmt.Sprintf("SPR #%d (%d frames)", a.dbgSprPlay.ID, len(a.dbgSprPlay.Def.Frames))
		}
	}
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("DEBUG | FPS:%.0f RAM:%.1fMB\n%s", ebiten.ActualFPS(), a.memMB, detail), 8, 6)
}

func (a *App) Layout(outsideWidth, outsideHeight int) (int, int) {
	return LogicalWidth * HiDPIScale, LogicalHeight * HiDPIScale
}

var _ image.Image // keep image import used if needed
