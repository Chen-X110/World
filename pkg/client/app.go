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
	"worldol-native/pkg/client/renderer"
	"worldol-native/pkg/server/mods"
)

const (
	LogicalWidth  = 320
	LogicalHeight = 568
)

type previewMode int

const (
	modeMap previewMode = iota
	modeUI
	modeSPR
	modeLogin
)

type hitButton struct {
	x, y, w, h int
	label      string
	onTap      func()
}

// App is the Phase 1 interactive native Ebitengine client shell:
// renders real official v37.1 + base binary maps, sprites (.spr + .pl),
// and .ui layouts at native 60fps on DirectX (Windows) and Metal (iOS).
type App struct {
	loader   *assets.Loader
	res      *assets.Resolver
	rules    mods.Rules
	manifest *assets.Manifest

	mode    previewMode
	loginBg *ebiten.Image

	// Map preview state
	mapRender *renderer.MapRenderer
	mapIDs    []int
	mapIdx    int
	mapErr    string

	// UI preview state
	uiRender *renderer.UIPreviewRenderer
	uiIDs    []int
	uiIdx    int
	uiErr    string

	// SPR preview state
	sprPlayer *renderer.SpritePlayer
	sprIDs    []int
	sprIdx    int
	sprMirror bool
	sprAnim   int
	sprErr    string

	// Drag camera state (mouse + single-finger touch)
	dragging    bool
	dragTouchID ebiten.TouchID
	lastDragX   int
	lastDragY   int

	buttons []hitButton
	tick    uint64
	memMB   float64
	lastMem time.Time
}

func NewApp(assetsDir, modsDir string) *App {
	loader := assets.NewLoader(assetsDir)
	res := assets.NewResolver(loader)

	a := &App{
		loader:    loader,
		res:       res,
		rules:     mods.LoadRules(modsDir),
		mode:      modeMap,
		mapRender: renderer.NewMapRenderer(res),
		uiRender:  renderer.NewUIPreviewRenderer(res, LogicalWidth, LogicalHeight-36),
		mapIDs:    []int{14, 5, 960, 1, 19, 35, 100, 200},
		uiIDs:     []int{211, 213, 216, 42, 100, 102, 317},
		sprIDs:    []int{100, 200, 300, 500, 600, 1209, 1216, 1217, 1303, 1338},
	}

	if m, err := loader.LoadManifest(); err == nil {
		a.manifest = m
	}
	if img, err := loader.LoadPNG("common/ti.png"); err == nil {
		a.loginBg = ebiten.NewImageFromImage(img)
	}

	// Append all remaining available maps after our featured cities
	if avail := res.ListAvailableMapIDs(); len(avail) > 0 {
		seen := make(map[int]bool, len(a.mapIDs))
		for _, id := range a.mapIDs {
			seen[id] = true
		}
		for _, id := range avail {
			if !seen[id] {
				a.mapIDs = append(a.mapIDs, id)
			}
		}
	}

	a.loadCurrentMap()
	a.loadCurrentUI()
	a.loadCurrentSPR()
	if a.mapErr != "" {
		// Graceful fallback (e.g. cloud CI without full maps305-m pack)
		a.mode = modeLogin
	}
	a.rebuildButtons()
	return a
}

func (a *App) loadCurrentMap() {
	if len(a.mapIDs) == 0 {
		a.mapErr = "no maps found"
		return
	}
	id := a.mapIDs[a.mapIdx]
	if err := a.mapRender.LoadMap(id); err != nil {
		a.mapErr = fmt.Sprintf("map %d: %v", id, err)
	} else {
		a.mapErr = ""
	}
}

func (a *App) loadCurrentUI() {
	if len(a.uiIDs) == 0 {
		return
	}
	id := a.uiIDs[a.uiIdx]
	if err := a.uiRender.LoadUI(id); err != nil {
		a.uiErr = fmt.Sprintf("ui %d: %v", id, err)
	} else {
		a.uiErr = ""
	}
}

func (a *App) loadCurrentSPR() {
	if len(a.sprIDs) == 0 {
		return
	}
	id := a.sprIDs[a.sprIdx]
	sp, err := renderer.NewSpritePlayer(a.res, id)
	if err != nil {
		a.sprPlayer = nil
		a.sprErr = fmt.Sprintf("spr %d: %v", id, err)
	} else {
		a.sprPlayer = sp
		a.sprAnim = 0
		a.sprErr = ""
	}
}

func (a *App) rebuildButtons() {
	by := LogicalHeight - 30
	a.buttons = []hitButton{
		{x: 4, y: by, w: 46, h: 24, label: "MAP", onTap: func() { a.mode = modeMap }},
		{x: 54, y: by, w: 38, h: 24, label: "UI", onTap: func() { a.mode = modeUI }},
		{x: 96, y: by, w: 44, h: 24, label: "SPR", onTap: func() { a.mode = modeSPR }},
		{x: 144, y: by, w: 50, h: 24, label: "LOGIN", onTap: func() { a.mode = modeLogin }},
		{x: 202, y: by, w: 28, h: 24, label: "<", onTap: a.stepPrev},
		{x: 234, y: by, w: 28, h: 24, label: ">", onTap: a.stepNext},
		{x: 266, y: by, w: 50, h: 24, label: "OPT", onTap: a.toggleOption},
	}
}

func (a *App) stepPrev() {
	switch a.mode {
	case modeMap:
		a.mapIdx = (a.mapIdx - 1 + len(a.mapIDs)) % len(a.mapIDs)
		a.loadCurrentMap()
	case modeUI:
		a.uiIdx = (a.uiIdx - 1 + len(a.uiIDs)) % len(a.uiIDs)
		a.loadCurrentUI()
	case modeSPR:
		a.sprIdx = (a.sprIdx - 1 + len(a.sprIDs)) % len(a.sprIDs)
		a.loadCurrentSPR()
	}
}

func (a *App) stepNext() {
	switch a.mode {
	case modeMap:
		a.mapIdx = (a.mapIdx + 1) % len(a.mapIDs)
		a.loadCurrentMap()
	case modeUI:
		a.uiIdx = (a.uiIdx + 1) % len(a.uiIDs)
		a.loadCurrentUI()
	case modeSPR:
		a.sprIdx = (a.sprIdx + 1) % len(a.sprIDs)
		a.loadCurrentSPR()
	}
}

func (a *App) toggleOption() {
	switch a.mode {
	case modeMap:
		a.mapRender.ShowGrid = !a.mapRender.ShowGrid
	case modeUI:
		a.uiRender.WireMode = !a.uiRender.WireMode
	case modeSPR:
		if a.sprPlayer != nil && len(a.sprPlayer.Def.Animations) > 1 {
			a.sprAnim = (a.sprAnim + 1) % len(a.sprPlayer.Def.Animations)
			a.sprPlayer.SetAnimIndex(a.sprAnim)
		} else {
			a.sprMirror = !a.sprMirror
		}
	}
}

func (a *App) handleTap(x, y int) bool {
	for _, b := range a.buttons {
		if x >= b.x && x <= b.x+b.w && y >= b.y && y <= b.y+b.h {
			if b.onTap != nil {
				b.onTap()
			}
			return true
		}
	}
	return false
}

func (a *App) Update() error {
	a.tick++

	// Keyboard shortcuts for fast desktop browsing
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowLeft) {
		a.stepPrev()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowRight) {
		a.stepNext()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		a.toggleOption()
	}
	if inpututil.IsKeyJustPressed(ebiten.Key1) {
		a.mode = modeMap
	}
	if inpututil.IsKeyJustPressed(ebiten.Key2) {
		a.mode = modeUI
	}
	if inpututil.IsKeyJustPressed(ebiten.Key3) {
		a.mode = modeSPR
	}
	if inpututil.IsKeyJustPressed(ebiten.Key4) {
		a.mode = modeLogin
	}

	// WASD camera pan on desktop
	if a.mode == modeMap {
		const panSpd = 6.0
		if ebiten.IsKeyPressed(ebiten.KeyW) {
			a.mapRender.CamY -= panSpd
		}
		if ebiten.IsKeyPressed(ebiten.KeyS) {
			a.mapRender.CamY += panSpd
		}
		if ebiten.IsKeyPressed(ebiten.KeyA) {
			a.mapRender.CamX -= panSpd
		}
		if ebiten.IsKeyPressed(ebiten.KeyD) {
			a.mapRender.CamX += panSpd
		}
	}

	// Mouse click / drag
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		x, y := ebiten.CursorPosition()
		if !a.handleTap(x, y) && a.mode == modeMap {
			a.dragging = true
			a.dragTouchID = -1
			a.lastDragX, a.lastDragY = x, y
		}
	}
	if a.dragging && a.dragTouchID == -1 {
		if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
			x, y := ebiten.CursorPosition()
			a.mapRender.CamX -= float64(x - a.lastDragX)
			a.mapRender.CamY -= float64(y - a.lastDragY)
			a.lastDragX, a.lastDragY = x, y
		} else {
			a.dragging = false
		}
	}

	// Touch tap / drag (iOS)
	for _, tid := range inpututil.AppendJustPressedTouchIDs(nil) {
		x, y := ebiten.TouchPosition(tid)
		if !a.handleTap(x, y) && a.mode == modeMap && !a.dragging {
			a.dragging = true
			a.dragTouchID = tid
			a.lastDragX, a.lastDragY = x, y
		}
	}
	if a.dragging && a.dragTouchID >= 0 {
		if inpututil.IsTouchJustReleased(a.dragTouchID) {
			a.dragging = false
		} else {
			x, y := ebiten.TouchPosition(a.dragTouchID)
			a.mapRender.CamX -= float64(x - a.lastDragX)
			a.mapRender.CamY -= float64(y - a.lastDragY)
			a.lastDragX, a.lastDragY = x, y
		}
	}

	if a.mode == modeMap {
		a.mapRender.ClampCamera(LogicalWidth, LogicalHeight-36)
		a.mapRender.Update()
	} else if a.mode == modeSPR && a.sprPlayer != nil {
		a.sprPlayer.Update()
	}

	if time.Since(a.lastMem) >= time.Second {
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		a.memMB = float64(ms.Alloc) / (1024 * 1024)
		a.lastMem = time.Now()
	}
	return nil
}

func (a *App) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{12, 16, 26, 255})

	switch a.mode {
	case modeMap:
		a.mapRender.Draw(screen, LogicalWidth, LogicalHeight-36)
		if a.mapErr != "" {
			ebitenutil.DebugPrintAt(screen, a.mapErr, 12, 120)
		}

	case modeUI:
		// Draw subtle checkerboard backdrop so transparent official UI frames stand out
		for y := 0; y < LogicalHeight-36; y += 16 {
			for x := 0; x < LogicalWidth; x += 16 {
				if ((x/16)+(y/16))%2 == 0 {
					vector.DrawFilledRect(screen, float32(x), float32(y), 16, 16, color.RGBA{22, 26, 36, 255}, false)
				}
			}
		}
		a.uiRender.Draw(screen)
		if a.uiErr != "" {
			ebitenutil.DebugPrintAt(screen, a.uiErr, 12, 120)
		}

	case modeSPR:
		// Draw reference crosshair at center
		cx, cy := float32(LogicalWidth/2), float32(LogicalHeight/2-20)
		vector.StrokeLine(screen, cx-60, cy, cx+60, cy, 1, color.RGBA{80, 120, 180, 140}, false)
		vector.StrokeLine(screen, cx, cy-60, cx, cy+60, 1, color.RGBA{80, 120, 180, 140}, false)
		if a.sprPlayer != nil {
			a.sprPlayer.Draw(screen, float64(cx), float64(cy), a.sprMirror)
		} else if a.sprErr != "" {
			ebitenutil.DebugPrintAt(screen, a.sprErr, 12, 120)
		}

	case modeLogin:
		if a.loginBg != nil {
			b := a.loginBg.Bounds()
			op := &ebiten.DrawImageOptions{}
			scale := math.Max(float64(LogicalWidth)/float64(b.Dx()), float64(LogicalHeight-36)/float64(b.Dy()))
			op.GeoM.Scale(scale, scale)
			op.GeoM.Translate((float64(LogicalWidth)-float64(b.Dx())*scale)/2, (float64(LogicalHeight-36)-float64(b.Dy())*scale)/2)
			op.Filter = ebiten.FilterLinear
			screen.DrawImage(a.loginBg, op)
		}
	}

	// Compact top-left status HUD
	if a.rules.ShowPerfOverlay {
		vector.DrawFilledRect(screen, 4, 4, 240, 44, color.RGBA{0, 0, 0, 170}, false)
		line2 := ""
		switch a.mode {
		case modeMap:
			if m := a.mapRender.Map(); m != nil {
				line2 = fmt.Sprintf("Map #%d (%dx%d) Grid:%v", m.MapID, m.Cols, m.Rows, a.mapRender.ShowGrid)
			}
		case modeUI:
			if u := a.uiRender.UI(); u != nil {
				line2 = fmt.Sprintf("UI %d.ui (%d widgets) Wire:%v", u.ID, u.CountWidgets(), a.uiRender.WireMode)
			}
		case modeSPR:
			if a.sprPlayer != nil {
				line2 = fmt.Sprintf("SPR #%d Anim:%d/%d", a.sprPlayer.ID, a.sprAnim+1, max(1, len(a.sprPlayer.Def.Animations)))
			}
		case modeLogin:
			line2 = "Official v37.1 Login (ti.png)"
		}
		ebitenutil.DebugPrintAt(screen, fmt.Sprintf("FPS:%.0f RAM:%.1fMB | Phase 1\n%s\nDrag=Pan  </>=Switch  OPT=Toggle", ebiten.ActualFPS(), a.memMB, line2), 8, 6)
	}

	// Bottom interactive toolbar (touch & mouse friendly)
	vector.DrawFilledRect(screen, 0, float32(LogicalHeight-36), float32(LogicalWidth), 36, color.RGBA{10, 12, 18, 235}, false)
	for idx, b := range a.buttons {
		bg := color.RGBA{38, 46, 66, 255}
		if (idx == 0 && a.mode == modeMap) || (idx == 1 && a.mode == modeUI) || (idx == 2 && a.mode == modeSPR) || (idx == 3 && a.mode == modeLogin) {
			bg = color.RGBA{185, 135, 38, 255}
		}
		vector.DrawFilledRect(screen, float32(b.x), float32(b.y), float32(b.w), float32(b.h), bg, false)
		vector.StrokeRect(screen, float32(b.x), float32(b.y), float32(b.w), float32(b.h), 1, color.RGBA{180, 195, 220, 180}, false)
		ebitenutil.DebugPrintAt(screen, b.label, b.x+6, b.y+5)
	}
}

func (a *App) Layout(outsideWidth, outsideHeight int) (int, int) {
	return LogicalWidth, LogicalHeight
}

// Unused import guard for image.Rect in future UI overlays.
var _ = image.ZR
