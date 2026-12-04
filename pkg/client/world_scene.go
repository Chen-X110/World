package client

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"worldol-native/pkg/assets"
	"worldol-native/pkg/client/renderer"
	"worldol-native/pkg/server"
)

type worldOverlay int

const (
	overlayNone worldOverlay = iota
	overlayNPC
	overlayChar
	overlayBag
	overlayWarp
	overlayGM
)

// WorldScene drives live in-game exploration: player movement, A* tap-to-walk,
// Y-sorted NPCs/Portals/AI players, authentic HUD, dialogs, and live GM panel.
type WorldScene struct {
	srv         *server.WorldServer
	res         *assets.Resolver
	mapRender   *renderer.MapRenderer
	spriteCache map[int]*renderer.SpritePlayer

	curMapID   int
	playerPX   float64
	playerPY   float64
	playerMirr bool
	playerSpr  *renderer.SpritePlayer
	path       [][2]int
	pendingNPC int // NPC ID to open dialog with upon arrival

	overlay     worldOverlay
	activeDlg   *server.NPCDialog
	overlayBtns []uiRectBtn
	hudBtns     []uiRectBtn
	gmURL       string
	onOpenDebug func()
	onBackLogin func()
}

func NewWorldScene(srv *server.WorldServer, res *assets.Resolver, gmURL string, onOpenDebug, onBackLogin func()) *WorldScene {
	ws := &WorldScene{
		srv:         srv,
		res:         res,
		mapRender:   renderer.NewMapRenderer(res),
		spriteCache: make(map[int]*renderer.SpritePlayer, 64),
		gmURL:       gmURL,
		onOpenDebug: onOpenDebug,
		onBackLogin: onBackLogin,
	}
	ws.buildHUDBtns()
	return ws
}

func (w *WorldScene) getSprite(id int) *renderer.SpritePlayer {
	if id <= 0 {
		return nil
	}
	if sp, ok := w.spriteCache[id]; ok {
		return sp
	}
	// Keep sprite cache bounded so mobile RAM stays tiny
	if len(w.spriteCache) > 80 {
		w.spriteCache = make(map[int]*renderer.SpritePlayer, 64)
	}
	sp, err := renderer.NewSpritePlayer(w.res, id)
	if err != nil {
		w.spriteCache[id] = nil
		return nil
	}
	w.spriteCache[id] = sp
	return sp
}

func (w *WorldScene) SyncFromServer() {
	ch := w.srv.ActiveCharacter()
	if ch == nil {
		return
	}
	if w.curMapID != ch.MapID || w.mapRender.Map() == nil {
		if err := w.mapRender.LoadMap(ch.MapID); err == nil {
			w.curMapID = ch.MapID
		}
		w.path = nil
		w.pendingNPC = 0
		w.playerPX = float64(ch.GX*assets.MapTileSize + 12)
		w.playerPY = float64(ch.GY*assets.MapTileSize + 18)
	}
	w.playerSpr = w.getSprite(ch.SprID)
	w.centerCameraOnPlayer()
}

func (w *WorldScene) centerCameraOnPlayer() {
	viewH := LogicalHeight - 38
	w.mapRender.CamX = w.playerPX - float64(LogicalWidth)/2
	w.mapRender.CamY = w.playerPY - float64(viewH)/2
	w.mapRender.ClampCamera(LogicalWidth, viewH)
}

func (w *WorldScene) buildHUDBtns() {
	by := LogicalHeight - 34
	w.hudBtns = []uiRectBtn{
		{x: 4, y: by, w: 58, h: 28, label: "角色", style: 0, onTap: func() { w.openOverlay(overlayChar) }},
		{x: 66, y: by, w: 58, h: 28, label: "背包", style: 0, onTap: func() { w.openOverlay(overlayBag) }},
		{x: 128, y: by, w: 58, h: 28, label: "传送", style: 3, onTap: func() { w.openOverlay(overlayWarp) }},
		{x: 190, y: by, w: 62, h: 28, label: "GM面板", style: 1, onTap: func() { w.openOverlay(overlayGM) }},
		{x: 256, y: by, w: 60, h: 28, label: "调试器", style: 2, onTap: func() {
			if w.onOpenDebug != nil {
				w.onOpenDebug()
			}
		}},
	}
}

func (w *WorldScene) openOverlay(ov worldOverlay) {
	if w.overlay == ov {
		w.overlay = overlayNone
		w.overlayBtns = nil
		return
	}
	w.overlay = ov
	w.rebuildOverlayBtns()
}

func (w *WorldScene) rebuildOverlayBtns() {
	w.overlayBtns = nil
	switch w.overlay {
	case overlayNPC:
		if w.activeDlg == nil {
			w.overlay = overlayNone
			return
		}
		y := 300
		for _, j := range w.activeDlg.Jumps {
			jCopy := j
			lbl := jCopy.Label
			if lbl == "" {
				lbl = fmt.Sprintf("前往 %s", w.srv.Content().MapDisplayName(jCopy.Ref))
			}
			w.overlayBtns = append(w.overlayBtns, uiRectBtn{
				x: 28, y: y, w: 264, h: 28, label: "✦ " + lbl, style: 3,
				onTap: func() {
					if err := w.srv.Teleport(jCopy.Ref, jCopy.GX, jCopy.GY); err == nil {
						w.overlay = overlayNone
						w.activeDlg = nil
						w.SyncFromServer()
					}
				},
			})
			y += 34
			if y > 440 {
				break
			}
		}
		for _, s := range w.activeDlg.Shops {
			sCopy := s
			lbl := sCopy.Label
			if lbl == "" {
				lbl = fmt.Sprintf("打开商店 #%d (阶段4开放)", sCopy.Ref)
			}
			w.overlayBtns = append(w.overlayBtns, uiRectBtn{
				x: 28, y: y, w: 264, h: 26, label: "❖ " + lbl, style: 0,
				onTap: func() { w.overlay = overlayNone },
			})
			y += 30
			if y > 440 {
				break
			}
		}
		w.overlayBtns = append(w.overlayBtns, uiRectBtn{
			x: 110, y: 454, w: 100, h: 28, label: "关闭对话", style: 4,
			onTap: func() { w.overlay = overlayNone; w.activeDlg = nil },
		})

	case overlayChar:
		w.overlayBtns = []uiRectBtn{
			{x: 28, y: 422, w: 126, h: 28, label: "切换角色", style: 0, onTap: func() {
				w.srv.SaveNow()
				w.overlay = overlayNone
				if w.onBackLogin != nil {
					w.onBackLogin()
				}
			}},
			{x: 166, y: 422, w: 126, h: 28, label: "关闭", style: 4, onTap: func() { w.overlay = overlayNone }},
		}

	case overlayBag:
		w.overlayBtns = []uiRectBtn{
			{x: 28, y: 422, w: 126, h: 28, label: "吃经验卷 (+15000)", style: 1, onTap: func() {
				w.srv.GMAddExp(15000)
			}},
			{x: 166, y: 422, w: 126, h: 28, label: "关闭", style: 4, onTap: func() { w.overlay = overlayNone }},
		}

	case overlayWarp:
		for i, wp := range server.QuickWarps {
			wpCopy := wp
			col := i % 2
			row := i / 2
			w.overlayBtns = append(w.overlayBtns, uiRectBtn{
				x: 24 + col*140, y: 128 + row*40, w: 132, h: 32,
				label: wpCopy.Name, style: 0,
				onTap: func() {
					if err := w.srv.Teleport(wpCopy.MapID, wpCopy.GX, wpCopy.GY); err == nil {
						w.overlay = overlayNone
						w.SyncFromServer()
					}
				},
			})
		}
		w.overlayBtns = append(w.overlayBtns, uiRectBtn{
			x: 110, y: 430, w: 100, h: 28, label: "关闭", style: 4,
			onTap: func() { w.overlay = overlayNone },
		})

	case overlayGM:
		w.overlayBtns = []uiRectBtn{
			{x: 24, y: 126, w: 132, h: 30, label: "+10万 金/银/铜", style: 1, onTap: func() {
				w.srv.GMAddCurrency(100000, 100000, 100000)
			}},
			{x: 164, y: 126, w: 132, h: 30, label: "+5万 经验(含倍率)", style: 3, onTap: func() {
				w.srv.GMAddExp(50000)
			}},
			{x: 24, y: 164, w: 86, h: 28, label: "直达30级", style: 0, onTap: func() { w.srv.GMSetLevel(30) }},
			{x: 117, y: 164, w: 86, h: 28, label: "直达60级", style: 0, onTap: func() { w.srv.GMSetLevel(60) }},
			{x: 210, y: 164, w: 86, h: 28, label: "直达满级", style: 1, onTap: func() { w.srv.GMSetLevel(w.srv.Rules().LevelCap) }},
			// Live mods/rules.json multipliers!
			{x: 24, y: 226, w: 62, h: 26, label: "1x经验", style: 2, onTap: func() { w.setExpMult(1.0) }},
			{x: 94, y: 226, w: 62, h: 26, label: "2x经验", style: 2, onTap: func() { w.setExpMult(2.0) }},
			{x: 164, y: 226, w: 62, h: 26, label: "5x经验", style: 0, onTap: func() { w.setExpMult(5.0) }},
			{x: 234, y: 226, w: 62, h: 26, label: "10x经验", style: 1, onTap: func() { w.setExpMult(10.0) }},
			{x: 24, y: 262, w: 132, h: 28, label: "热重载 mods/rules", style: 3, onTap: func() {
				w.srv.GMReloadRules()
			}},
			{x: 164, y: 262, w: 132, h: 28, label: "显示/隐藏碰撞格", style: 2, onTap: func() {
				w.mapRender.ShowGrid = !w.mapRender.ShowGrid
			}},
			{x: 24, y: 300, w: 272, h: 28, label: "快速传送 → 新月古镇广场", style: 0, onTap: func() {
				if w.srv.Teleport(14, 20, 20) == nil {
					w.overlay = overlayNone
					w.SyncFromServer()
				}
			}},
			{x: 24, y: 336, w: 272, h: 28, label: "快速传送 → 太阳城 (Map #960)", style: 0, onTap: func() {
				if w.srv.Teleport(960, 25, 20) == nil {
					w.overlay = overlayNone
					w.SyncFromServer()
				}
			}},
			{x: 110, y: 422, w: 100, h: 28, label: "关闭 GM", style: 4, onTap: func() { w.overlay = overlayNone }},
		}
	}
}

func (w *WorldScene) setExpMult(mult float64) {
	r := w.srv.Rules()
	r.ExpMultiplier = mult
	_ = w.srv.GMUpdateRules(r)
}

func (w *WorldScene) HandleTap(tx, ty int) {
	// 1. If an overlay is open, route taps to overlay buttons (or dismiss if outside)
	if w.overlay != overlayNone {
		for _, b := range w.overlayBtns {
			if b.hit(tx, ty) {
				b.onTap()
				return
			}
		}
		return
	}

	// 2. Bottom HUD bar
	for _, b := range w.hudBtns {
		if b.hit(tx, ty) {
			b.onTap()
			return
		}
	}

	// 3. Map viewport tap (world coords)
	viewH := LogicalHeight - 38
	if ty >= viewH {
		return
	}
	// Tap top-right minimap -> open quick warp
	if tx >= LogicalWidth-76 && ty <= 76 {
		w.openOverlay(overlayWarp)
		return
	}

	worldX := float64(tx) + w.mapRender.CamX
	worldY := float64(ty) + w.mapRender.CamY

	// Check if user tapped an NPC or Portal first (generous 28px touch hitbox)
	npcs := w.srv.CurrentMapNPCs()
	bestNPC := -1
	bestDist := 32.0
	for _, n := range npcs {
		nx := float64(n.X*assets.MapTileSize + 12)
		ny := float64(n.Y*assets.MapTileSize + 12)
		d := math.Hypot(worldX-nx, worldY-ny)
		if d < bestDist {
			bestDist = d
			bestNPC = n.ID
		}
	}
	if bestNPC >= 0 {
		for _, n := range npcs {
			if n.ID == bestNPC {
				nx := float64(n.X*assets.MapTileSize + 12)
				ny := float64(n.Y*assets.MapTileSize + 18)
				// If already close, open immediately; else pathfind to NPC!
				if math.Hypot(w.playerPX-nx, w.playerPY-ny) <= 64 {
					w.openNPCDialog(n.ID)
				} else {
					w.walkToGrid(n.X, n.Y)
					w.pendingNPC = n.ID
				}
				return
			}
		}
	}

	// Otherwise A* walk to tapped ground tile!
	gx := int(worldX) / assets.MapTileSize
	gy := int(worldY) / assets.MapTileSize
	w.pendingNPC = 0
	w.walkToGrid(gx, gy)
}

func (w *WorldScene) openNPCDialog(npcID int) {
	dlg := w.srv.InteractNPC(npcID)
	if dlg == nil {
		return
	}
	// Instant portal convenience: if it's a pure portal (npcType==3) with 1 jump & no dialog text, open dialog with 1-click jump button
	w.activeDlg = dlg
	w.overlay = overlayNPC
	w.rebuildOverlayBtns()
}

func (w *WorldScene) walkToGrid(tgx, tgy int) {
	m := w.mapRender.Map()
	if m == nil {
		return
	}
	cgx := int(w.playerPX) / assets.MapTileSize
	cgy := int(w.playerPY) / assets.MapTileSize
	path := server.FindPathAStar(m, cgx, cgy, tgx, tgy)
	if len(path) > 0 {
		w.path = path
	}
}

func (w *WorldScene) Update() {
	// Detect external GM HTTP teleport or level change
	if ch := w.srv.ActiveCharacter(); ch != nil && ch.MapID != w.curMapID {
		w.SyncFromServer()
	}

	const dt = 1.0 / 60.0
	w.srv.TickAI(dt)
	w.mapRender.Update()

	// Keyboard WASD / Arrow movement on Windows when no overlay is open
	moving := false
	if w.overlay == overlayNone {
		var kx, ky float64
		if ebiten.IsKeyPressed(ebiten.KeyA) || ebiten.IsKeyPressed(ebiten.KeyArrowLeft) {
			kx -= 1
		}
		if ebiten.IsKeyPressed(ebiten.KeyD) || ebiten.IsKeyPressed(ebiten.KeyArrowRight) {
			kx += 1
		}
		if ebiten.IsKeyPressed(ebiten.KeyW) || ebiten.IsKeyPressed(ebiten.KeyArrowUp) {
			ky -= 1
		}
		if ebiten.IsKeyPressed(ebiten.KeyS) || ebiten.IsKeyPressed(ebiten.KeyArrowDown) {
			ky += 1
		}
		if kx != 0 || ky != 0 {
			w.path = nil
			w.pendingNPC = 0
			m := w.mapRender.Map()
			const speed = 115.0 * dt
			nx := w.playerPX + kx*speed
			ny := w.playerPY + ky*speed
			ngx := int(nx) / assets.MapTileSize
			ngy := int(ny) / assets.MapTileSize
			if m != nil && m.IsCanPass(ngx, ngy) {
				w.playerPX = nx
				w.playerPY = ny
				if kx > 0 {
					w.playerMirr = true
				} else if kx < 0 {
					w.playerMirr = false
				}
				w.srv.UpdatePlayerPos(ngx, ngy, 0)
				moving = true
			}
		}
	}

	// Follow A* path
	if !moving && len(w.path) > 0 {
		next := w.path[0]
		tx := float64(next[0]*assets.MapTileSize + 12)
		ty := float64(next[1]*assets.MapTileSize + 18)
		dx := tx - w.playerPX
		dy := ty - w.playerPY
		dist := math.Hypot(dx, dy)
		const step = 112.0 * dt
		if dist <= step {
			w.playerPX = tx
			w.playerPY = ty
			w.path = w.path[1:]
			w.srv.UpdatePlayerPos(next[0], next[1], 0)
		} else {
			w.playerPX += (dx / dist) * step
			w.playerPY += (dy / dist) * step
			if dx > 1 {
				w.playerMirr = true
			} else if dx < -1 {
				w.playerMirr = false
			}
		}
		moving = true
		if len(w.path) == 0 && w.pendingNPC > 0 {
			nid := w.pendingNPC
			w.pendingNPC = 0
			w.openNPCDialog(nid)
		}
	}

	// Update animated sprites
	if w.playerSpr != nil {
		if w.playerSpr.AnimCount() >= 2 {
			if moving {
				w.playerSpr.SetAnimIndex(1)
			} else {
				w.playerSpr.SetAnimIndex(0)
			}
		}
		w.playerSpr.Update()
	}
	for _, sp := range w.spriteCache {
		if sp != nil && sp != w.playerSpr {
			sp.Update()
		}
	}

	w.centerCameraOnPlayer()
}

func (w *WorldScene) Draw(screen *ebiten.Image, fps float64, memMB float64) {
	ch := w.srv.ActiveCharacter()
	if ch == nil {
		return
	}
	viewH := LogicalHeight - 38

	// Assemble Y-sorted WorldEntities: NPCs + Portals + Roaming AI + Local Player
	npcs := w.srv.CurrentMapNPCs()
	ais := w.srv.LiveAIPlayers()
	entities := make([]renderer.WorldEntity, 0, len(npcs)+len(ais)+1)

	for _, n := range npcs {
		lbl := n.Name
		if lbl == "" && n.Topic != "" {
			lbl = n.Topic
		}
		clr := color.RGBA{110, 245, 130, 255} // classic green NPC name
		isPortal := n.NPCType == 3 || len(n.Jump) > 0
		isMonster := n.NPCType == 1
		if isPortal {
			clr = color.RGBA{90, 235, 255, 255}
		} else if isMonster {
			clr = color.RGBA{255, 120, 110, 255}
		}
		entities = append(entities, renderer.WorldEntity{
			PX:        float64(n.X*assets.MapTileSize + 12),
			PY:        float64(n.Y*assets.MapTileSize + 18),
			Mirror:    n.Direction == 1,
			Sprite:    w.getSprite(n.Icon1),
			Label:     lbl,
			LabelClr:  clr,
			IsPortal:  isPortal,
			IsMonster: isMonster,
		})
	}
	for _, ai := range ais {
		entities = append(entities, renderer.WorldEntity{
			PX:       ai.PX,
			PY:       ai.PY,
			Mirror:   ai.FacingR,
			Sprite:   w.getSprite(ai.SprID),
			Label:    fmt.Sprintf("%s", ai.Name),
			SubLabel: fmt.Sprintf("Lv.%d %s", ai.Level, ai.JobName),
			LabelClr: color.RGBA{165, 215, 255, 255},
			IsAI:     true,
		})
	}
	entities = append(entities, renderer.WorldEntity{
		PX:       w.playerPX,
		PY:       w.playerPY,
		Mirror:   w.playerMirr,
		Sprite:   w.playerSpr,
		Label:    fmt.Sprintf("%s (Lv.%d)", ch.Name, ch.Level),
		LabelClr: color.RGBA{255, 230, 96, 255},
		IsPlayer: true,
	})

	var dest *[2]float64
	if len(w.path) > 0 {
		last := w.path[len(w.path)-1]
		d := [2]float64{float64(last[0]*assets.MapTileSize + 12), float64(last[1]*assets.MapTileSize + 12)}
		dest = &d
	}

	// 1. Render full native map + Y-sorted entities + minimap
	w.mapRender.DrawWorld(screen, LogicalWidth, viewH, entities, dest)

	fb := renderer.GetFontBook()

	// 2. Top-left Player Status HUD
	vector.DrawFilledRect(screen, 4, 4, 178, 54, color.RGBA{14, 20, 34, 210}, false)
	vector.StrokeRect(screen, 4, 4, 178, 54, 1, color.RGBA{204, 168, 86, 220}, false)
	fb.DrawBorder(screen, fmt.Sprintf("%s  Lv.%d", ch.Name, ch.Level), 10, 7, 12, color.RGBA{255, 230, 120, 255}, color.RGBA{8, 8, 12, 240})
	fb.Draw(screen, fmt.Sprintf("%s·%s", ch.Race, ch.Job), 124, 9, 10, color.RGBA{175, 210, 255, 240})
	drawStatBar(screen, 10, 24, 164, 8, int64(ch.HP), int64(ch.MaxHP), color.RGBA{210, 48, 48, 255})
	drawStatBar(screen, 10, 34, 164, 7, int64(ch.MP), int64(ch.MaxMP), color.RGBA{46, 118, 224, 255})
	drawStatBar(screen, 10, 44, 164, 5, ch.Exp, ch.MaxExp, color.RGBA{235, 190, 48, 255})
	if w.srv.Rules().ShowPerfOverlay {
		fb.DrawBorder(screen, fmt.Sprintf("%.0fFPS %.1fMB", fps, memMB), 6, 61, 9, color.RGBA{150, 245, 180, 220}, color.RGBA{0, 0, 0, 200})
	}

	// Map name & coords under top-right minimap
	mapTitle := fmt.Sprintf("%s (%d,%d)", w.srv.Content().MapDisplayName(ch.MapID), ch.GX, ch.GY)
	fb.DrawCentered(screen, mapTitle, float64(LogicalWidth-38), 75, 10, color.RGBA{255, 246, 210, 255}, color.RGBA{10, 12, 18, 230})

	// 3. Toast notification banner
	if msg := w.srv.Notice(); msg != "" {
		vector.DrawFilledRect(screen, 14, 94, LogicalWidth-28, 22, color.RGBA{16, 26, 46, 225}, false)
		vector.StrokeRect(screen, 14, 94, LogicalWidth-28, 22, 1, color.RGBA{230, 192, 96, 230}, false)
		fb.DrawCentered(screen, msg, LogicalWidth/2, 99, 11, color.RGBA{255, 238, 160, 255}, color.RGBA{0, 0, 0, 220})
	}

	// 4. Bottom HUD Bar
	vector.DrawFilledRect(screen, 0, float32(LogicalHeight-38), LogicalWidth, 38, color.RGBA{12, 16, 28, 245}, false)
	vector.DrawFilledRect(screen, 0, float32(LogicalHeight-38), LogicalWidth, 1, color.RGBA{204, 168, 86, 220}, false)
	for _, b := range w.hudBtns {
		drawGameButton(screen, b)
	}

	// 5. Active Overlay Window
	w.drawActiveOverlay(screen, ch)
}

func (w *WorldScene) drawActiveOverlay(screen *ebiten.Image, ch *server.Character) {
	if w.overlay == overlayNone {
		return
	}
	fb := renderer.GetFontBook()
	vector.DrawFilledRect(screen, 0, 0, LogicalWidth, LogicalHeight-38, color.RGBA{0, 0, 0, 130}, false)

	switch w.overlay {
	case overlayNPC:
		if w.activeDlg == nil {
			return
		}
		drawGoldPanel(screen, 16, 120, LogicalWidth-32, 372, w.activeDlg.Title)
		fb.DrawWrapped(screen, w.activeDlg.Body, 28, 158, LogicalWidth-56, 12, color.RGBA{238, 244, 255, 255})
		if len(w.activeDlg.Battles) > 0 {
			fb.Draw(screen, fmt.Sprintf("[战斗配置 #%d · 阶段3实装回合制战斗]", w.activeDlg.Battles[0].Ref), 28, 276, 10, color.RGBA{255, 160, 120, 240})
		}

	case overlayChar:
		drawGoldPanel(screen, 16, 86, LogicalWidth-32, 376, "角色属性面板")
		y := 124.0
		lines := []string{
			fmt.Sprintf("角色名: %s   (ID:%d)", ch.Name, ch.ID),
			fmt.Sprintf("种族/职业: %s · %s", ch.Race, ch.Job),
			fmt.Sprintf("等级: Lv.%d / 上限 %d", ch.Level, w.srv.Rules().LevelCap),
			fmt.Sprintf("经验: %d / %d (%.1fx 倍率)", ch.Exp, ch.MaxExp, w.srv.Rules().ExpMultiplier),
			fmt.Sprintf("生命 HP: %d / %d", ch.HP, ch.MaxHP),
			fmt.Sprintf("魔法 MP: %d / %d", ch.MP, ch.MaxMP),
			fmt.Sprintf("力量:%d  体质:%d  智力:%d  敏捷:%d", ch.Str, ch.Con, ch.Int, ch.Agi),
			fmt.Sprintf("剩余属性点:%d   技能点:%d", ch.AttrPts, ch.SkillPts),
			fmt.Sprintf("黄金:%d  金叶:%d  铜币:%d", ch.Gold, ch.Silver, ch.Coins),
			fmt.Sprintf("当前位置: %s (%d,%d)", w.srv.Content().MapDisplayName(ch.MapID), ch.GX, ch.GY),
		}
		for _, ln := range lines {
			fb.Draw(screen, ln, 28, y, 12, color.RGBA{235, 242, 255, 255})
			y += 26
		}

	case overlayBag:
		drawGoldPanel(screen, 16, 86, LogicalWidth-32, 376, "随身背包")
		fb.Draw(screen, fmt.Sprintf("黄金:%d  金叶:%d  铜币:%d", ch.Gold, ch.Silver, ch.Coins), 28, 122, 11, color.RGBA{255, 224, 110, 255})
		y := 150.0
		for _, item := range ch.Inventory {
			vector.DrawFilledRect(screen, 26, float32(y-2), LogicalWidth-52, 26, color.RGBA{30, 40, 64, 220}, false)
			vector.StrokeRect(screen, 26, float32(y-2), LogicalWidth-52, 26, 1, color.RGBA{100, 125, 168, 180}, false)
			fb.Draw(screen, fmt.Sprintf("%s  x%d", item.Name, item.Count), 34, y+4, 12, color.RGBA{240, 248, 255, 255})
			y += 32
		}

	case overlayWarp:
		drawGoldPanel(screen, 16, 86, LogicalWidth-32, 384, "世界大地图 · 一键传送")
		fb.Draw(screen, "点击下方主城立即传送 (全服 317 张图已就绪):", 26, 112, 10, color.RGBA{180, 210, 250, 230})

	case overlayGM:
		r := w.srv.Rules()
		drawGoldPanel(screen, 16, 82, LogicalWidth-32, 380, "GM 控制台 · mods 热改")
		fb.Draw(screen, fmt.Sprintf("当前规则: 经验 %.1fx | 掉率 %.1fx | 上限 Lv.%d", r.ExpMultiplier, r.DropMultiplier, r.LevelCap), 24, 110, 10, color.RGBA{150, 240, 175, 255})
		fb.Draw(screen, "实时修改 mods/rules.json 经验倍率 (立即落盘):", 24, 206, 11, color.RGBA{255, 220, 120, 255})
		if w.gmURL != "" {
			fb.Draw(screen, "网页版GM控制台: "+w.gmURL, 24, 380, 10, color.RGBA{130, 210, 255, 240})
			fb.Draw(screen, "(可在电脑浏览器或iOS内嵌页实时调参)", 24, 396, 10, color.RGBA{170, 185, 210, 220})
		}
	}

	for _, b := range w.overlayBtns {
		drawGameButton(screen, b)
	}
}
