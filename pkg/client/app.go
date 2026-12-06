package client

import (
	"fmt"
	"image/color"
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
	// base.apk.1.1 lays its UI out in a 320x568 space (iPhone-5 era canvas) and
	// then scales 1.125x to fill a 360x640 dp surface. Verified by locating the
	// official 508/29 充值 frame: base art lands at logical(312,99) on a 360x640
	// shot = (315,88) here, i.e. the .ui bound itself. Keep 320x568.
	LogicalWidth  = 320
	LogicalHeight = 568
	HiDPIScale    = 2
)

type gameScreen int

const (
	screenStartup gameScreen = iota
	screenLogin
	screenServerSelect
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
	audio    *sceneAudio

	screen       gameScreen
	debugReturn  gameScreen
	startupLogo  *ebiten.Image
	startupBg    *ebiten.Image
	startupTip   *ebiten.Image
	startupUntil time.Time
	loginBg      *ebiten.Image
	world        *WorldScene
	quit         bool

	// Official LiveUI account screens, with a separately composited modal when open.
	loginUI           *renderer.LiveUI
	loginSprites      []*renderer.SpritePlayer
	serverSelectUI    *renderer.LiveUI
	authModal         *renderer.LiveUI
	authConfirm       func()
	charSelectUI      *renderer.LiveUI
	charCreateUI      *renderer.LiveUI
	loginAgreed       bool
	loginServerIdx    int
	loginServerChosen bool
	charPage          int
	selCharIdx        int
	createPresetIdx   int
	createModelIdx    int
	createNameIdx     int
	emptySlotSpr      *renderer.SpritePlayer
	selectFxSpr       *renderer.SpritePlayer
	charSlotSprs      [3]*renderer.SpritePlayer
	createPreviewSpr  *renderer.SpritePlayer
	previewMale       *renderer.SpritePlayer
	previewFemale     *renderer.SpritePlayer
	statusMsg         string
	gmPanel           bool // base GM pill helper panel (login / char-select)
	connectTry        int  // base.apk "尝试连接N,请耐心等候..." retry counter
	noticeTick        int  // frames spent on the login notice band

	// Phase 1 Resource Debugger (F12 or the World HUD)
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
		loader:      loader,
		res:         res,
		atlas:       atlas,
		srv:         srv,
		gmURL:       gmURL,
		screen:      screenStartup,
		audio:       newSceneAudio(loader, saveDir),
		loginAgreed: true,
		dbgMode:     dbgMap,
		dbgMapRend:  renderer.NewMapRenderer(res),
		dbgUIRend:   renderer.NewUIPreviewRenderer(res, LogicalWidth, LogicalHeight-36),
		dbgMapIDs:   []int{14, 5, 960, 1, 35, 98, 818, 100},
		dbgUIIDs:    []int{211, 213, 216, 42, 100, 102, 317},
		dbgSprIDs:   []int{100, 200, 300, 500, 600, 1209, 1216, 1217, 1303, 1338},
		pixelBuf:    ebiten.NewImage(LogicalWidth, LogicalHeight),
		overlayBuf:  ebiten.NewImage(LogicalWidth, LogicalHeight),
	}
	if m, err := loader.LoadManifest(); err == nil {
		a.manifest = m
	}
	a.loadStartupImages()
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

	a.buildLoginUI()
	a.buildDebugBtns()
	return a
}

func (a *App) enterLogin() {
	a.screen = screenLogin
	a.statusMsg = ""
	if a.connectTry <= 0 {
		a.connectTry = 2 // base.apk.1.1 starts the notice band at "尝试连接2"
	}
	a.noticeTick = 0
	a.buildLoginUI()
}

func (a *App) enterCharSelect() {
	a.screen = screenCharSelect
	a.statusMsg = ""
	a.selCharIdx = 0
	a.buildCharSelectUI()
}

func (a *App) enterCharCreate() {
	a.screen = screenCharCreate
	a.statusMsg = ""
	a.buildCharCreateUI()
}

func (a *App) enterWorldWithChar(charID int) {
	if _, err := a.srv.SelectCharacter(charID); err != nil {
		a.statusMsg = err.Error()
		return
	}
	a.world.SyncFromServer()
	a.screen = screenWorld
}

// QuickStart jumps straight into the live world using the saved (or a newly
// created) character. Intended for desktop debugging and modding — skips the
// startup/login/char-select screens entirely.
func (a *App) QuickStart() {
	var id int
	if chars := a.srv.ListCharacters(); len(chars) > 0 {
		id = chars[0].ID
		for _, c := range chars {
			if c.ID == a.srv.LastCharID() {
				id = c.ID
				break
			}
		}
	}
	if id == 0 {
		if c, err := a.srv.CreateCharacter("世界旅者", "东方", "侠客", 0, 14); err == nil {
			id = c.ID
		}
	}
	if id != 0 {
		a.enterWorldWithChar(id)
	}
}

func (a *App) enterDebug() {
	if a.dbgMapRend.Map() == nil {
		a.dbgLoadMap()
		a.dbgLoadUI()
		a.dbgLoadSPR()
	}
	a.debugReturn = a.screen
	a.screen = screenDebug
}

func (a *App) leaveDebug() {
	a.dragging = false
	a.screen = a.debugReturn
}

// --- Phase 1 Debug Previewer Helpers ---

func (a *App) buildDebugBtns() {
	by := LogicalHeight - 30
	a.dbgBtns = []uiRectBtn{
		{x: 4, y: by, w: 44, h: 24, label: "MAP", style: 2, onTap: func() { a.dbgMode = dbgMap }},
		{x: 52, y: by, w: 36, h: 24, label: "UI", style: 2, onTap: func() { a.dbgMode = dbgUI }},
		{x: 92, y: by, w: 40, h: 24, label: "SPR", style: 2, onTap: func() { a.dbgMode = dbgSPR }},
		{x: 136, y: by, w: 56, h: 24, label: "回游戏", style: 1, onTap: a.leaveDebug},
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

	if inpututil.IsKeyJustPressed(ebiten.KeyF12) {
		if a.screen == screenDebug {
			a.leaveDebug()
		} else {
			a.enterDebug()
		}
	}
	if a.authModal != nil && a.screen != screenDebug {
		a.updateAuthModal(tapped, tapX, tapY)
		tapped = false
		if a.quit {
			return ebiten.Termination
		}
		a.updateSceneAudio(false)
		return nil
	}

	switch a.screen {
	case screenStartup:
		a.updateStartup(tapped || inpututil.IsKeyJustPressed(ebiten.KeyEnter))

	case screenLogin:
		for _, sprite := range a.loginSprites {
			sprite.Update()
		}
		// base.apk.1.1 counts up its connection retry every ~2s on the notice band
		a.noticeTick++
		if a.noticeTick >= 120 {
			a.noticeTick = 0
			a.connectTry++
			if a.connectTry > 9 {
				a.connectTry = 1
			}
		}
		if tapped {
			a.handleLoginTap(tapX, tapY)
		}

	case screenServerSelect:
		if tapped {
			a.handleServerSelectTap(tapX, tapY)
		} else if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			a.enterLogin()
		}

	case screenCharSelect:
		if a.selectFxSpr != nil {
			a.selectFxSpr.Update()
		}
		for _, sp := range a.charSlotSprs {
			if sp != nil {
				sp.Update()
			}
		}
		if tapped {
			a.handleCharSelectTap(tapX, tapY)
		}

	case screenCharCreate:
		if a.createPreviewSpr != nil {
			a.createPreviewSpr.Update()
		}
		if tapped {
			a.handleCharCreateTap(tapX, tapY)
		}

	case screenWorld:
		if tapped {
			a.world.HandleTap(tapX, tapY)
		}
		a.world.Update()

	case screenDebug:
		a.updateDebug(tapped, tapX, tapY, justTouches)
	}
	a.updateSceneAudio(tapped)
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

	a.pixelBuf.Fill(color.RGBA{0, 0, 0, 255})
	switch a.screen {
	case screenStartup:
		a.drawStartup(a.pixelBuf)
	case screenLogin:
		a.drawOfficialLoginScreen(a.pixelBuf)
	case screenServerSelect:
		a.serverSelectUI.Draw(a.pixelBuf)
	case screenCharSelect:
		a.drawOfficialCharSelectScreen(a.pixelBuf)
	case screenCharCreate:
		a.drawOfficialCharCreateScreen(a.pixelBuf)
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

	if a.authModal != nil && a.screen != screenDebug {
		a.overlayBuf.Fill(color.RGBA{A: 128})
		a.authModal.Draw(a.overlayBuf)
		hiScreen.DrawImage(a.overlayBuf, op)
		fb.FlushHiDPI(hiScreen)
	}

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
