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
	overlayAround
)

// WorldScene drives live in-game exploration with 100% official WorldOL HUD artwork
// (matching 211.ui & base.apk.1.1: portrait ring, metallic HP/MP/EXP bars, pet box,
// floating gold GM pill, 战斗力 pixel digits, real painted minimap, 2-row collapsible 508.png dock).
type WorldScene struct {
	srv         *server.WorldServer
	res         *assets.Resolver
	atlas       *renderer.UIAtlas
	mapRender   *renderer.MapRenderer
	spriteCache map[int]*renderer.SpritePlayer

	curMapID    int
	playerPX    float64
	playerPY    float64
	playerMirr  bool
	playerSpr   *renderer.SpritePlayer
	headMale    *renderer.SpritePlayer
	headFemale  *renderer.SpritePlayer
	petSpr      *renderer.SpritePlayer
	pointerSpr  *renderer.SpritePlayer
	destFxSpr   *renderer.SpritePlayer
	path        [][2]int
	pendingNPC  int

	dockExpanded bool
	overlay      worldOverlay
	activeDlg    *server.NPCDialog
	bagSelIdx    int
	overlayBtns  []uiRectBtn
	hudBtns      []uiRectBtn
	gmURL        string
	onOpenDebug  func()
	onBackLogin  func()
}

func NewWorldScene(srv *server.WorldServer, res *assets.Resolver, atlas *renderer.UIAtlas, gmURL string, onOpenDebug, onBackLogin func()) *WorldScene {
	ws := &WorldScene{
		srv:          srv,
		res:          res,
		atlas:        atlas,
		mapRender:    renderer.NewMapRenderer(res),
		spriteCache:  make(map[int]*renderer.SpritePlayer, 64),
		dockExpanded: true, // matches base.apk.1.1 default expanded 2-row dock
		gmURL:        gmURL,
		onOpenDebug:  onOpenDebug,
		onBackLogin:  onBackLogin,
	}
	ws.headMale, _ = renderer.NewSpritePlayer(res, 1213)
	ws.headFemale, _ = renderer.NewSpritePlayer(res, 1214)
	ws.petSpr, _ = renderer.NewSpritePlayer(res, 500)
	ws.pointerSpr, _ = renderer.NewSpritePlayer(res, 1216)
	ws.destFxSpr, _ = renderer.NewSpritePlayer(res, 1216)
	if ws.destFxSpr != nil {
		ws.destFxSpr.SetAnimIndex(1)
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
	w.mapRender.CamX = w.playerPX - float64(LogicalWidth)/2
	w.mapRender.CamY = w.playerPY - float64(LogicalHeight)/2
	w.mapRender.ClampCamera(LogicalWidth, LogicalHeight)
}

func (w *WorldScene) buildHUDBtns() {
	// Exact official 211.ui coordinates matching base.apk.1.1 screenshot!
	row1Y := LogicalHeight - 50
	row2Y := LogicalHeight - 102
	collapseFrame := 4 // 收起
	if !w.dockExpanded {
		collapseFrame = 5 // 菜单
	}

	btns := []uiRectBtn{
		// Top-left portrait click -> 人物属性
		{x: 2, y: 2, w: 54, h: 52, onTap: func() { w.openOverlay(overlayChar) }},
		// Floating gold GM pill right under portrait (matching base.apk.1.1!)
		{x: 6, y: 50, w: 26, h: 26, onTap: func() { w.openOverlay(overlayGM) }},
		// Top-right minimap click -> 世界传送地图
		{x: LogicalWidth - 74, y: 2, w: 72, h: 72, onTap: func() { w.openOverlay(overlayWarp) }},

		// Left side official icons (日常 / 消费 / 累积)
		{x: 2, y: 185, w: 44, h: 45, iconSet: 510, iconFrame: 28, onTap: func() { w.openOverlay(overlayGM) }},
		{x: 2, y: 274, w: 44, h: 44, iconSet: 510, iconFrame: 19, onTap: func() { w.openOverlay(overlayBag) }},
		{x: 2, y: 322, w: 44, h: 44, iconSet: 510, iconFrame: 20, onTap: func() { w.openOverlay(overlayGM) }},

		// Right side official icons (充值 / 商城)
		{x: LogicalWidth - 44, y: 92, w: 44, h: 50, iconSet: 508, iconFrame: 29, onTap: func() { w.openOverlay(overlayGM) }},
		{x: LogicalWidth - 44, y: 142, w: 44, h: 44, iconSet: 510, iconFrame: 9, onTap: func() { w.openOverlay(overlayBag) }},

		// Bottom Row 1 (always visible): 聊天 + 任务 / 背包 / 人物 / 周围 / 领地 / 收起
		{x: 0, y: row1Y + 4, w: 76, h: 44, onTap: func() { w.openOverlay(overlayAround) }},
		{x: 78, y: row1Y, w: 40, h: 50, iconSet: 508, iconFrame: 0, onTap: func() { w.openOverlay(overlayAround) }},   // 任务
		{x: 118, y: row1Y, w: 40, h: 50, iconSet: 508, iconFrame: 1, onTap: func() { w.openOverlay(overlayBag) }},     // 背包
		{x: 158, y: row1Y, w: 40, h: 50, iconSet: 508, iconFrame: 2, onTap: func() { w.openOverlay(overlayChar) }},    // 人物
		{x: 198, y: row1Y, w: 40, h: 50, iconSet: 508, iconFrame: 3, onTap: func() { w.openOverlay(overlayAround) }},  // 周围
		{x: 238, y: row1Y, w: 40, h: 50, iconSet: 508, iconFrame: 10, onTap: func() { w.openOverlay(overlayWarp) }},   // 领地/传送
		{x: 278, y: row1Y, w: 40, h: 50, iconSet: 508, iconFrame: collapseFrame, onTap: func() {
			w.dockExpanded = !w.dockExpanded
			w.buildHUDBtns()
		}},
	}

	if w.dockExpanded {
		// Bottom Row 2 (official 211.ui GWindow ev=3): 地图 / 社交 / 药品 / 成就 / 宠物 / 邮件 / 系统
		btns = append(btns,
			uiRectBtn{x: 38, y: row2Y, w: 40, h: 50, iconSet: 508, iconFrame: 21, onTap: func() { w.openOverlay(overlayWarp) }},   // 地图
			uiRectBtn{x: 78, y: row2Y, w: 40, h: 50, iconSet: 508, iconFrame: 12, onTap: func() { w.openOverlay(overlayAround) }}, // 社交
			uiRectBtn{x: 118, y: row2Y, w: 40, h: 50, iconSet: 508, iconFrame: 11, onTap: func() { w.openOverlay(overlayBag) }},   // 药品
			uiRectBtn{x: 158, y: row2Y, w: 40, h: 50, iconSet: 508, iconFrame: 28, onTap: func() { w.openOverlay(overlayChar) }},  // 成就
			uiRectBtn{x: 198, y: row2Y, w: 40, h: 50, iconSet: 508, iconFrame: 8, onTap: func() { w.openOverlay(overlayChar) }},   // 宠物
			uiRectBtn{x: 238, y: row2Y, w: 40, h: 50, iconSet: 508, iconFrame: 9, onTap: func() { w.openOverlay(overlayGM) }},     // 邮件/GM福利
			uiRectBtn{x: 278, y: row2Y, w: 40, h: 50, iconSet: 508, iconFrame: 7, onTap: func() {                                  // 系统 -> 调试器/切换角色
				if w.onOpenDebug != nil {
					w.onOpenDebug()
				}
			}},
		)
	}
	w.hudBtns = btns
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

func (w *WorldScene) addCloseXBtn(panelX, panelY, panelW int) {
	// Official shield X close button (common/701.png frame 12) at top-right corner!
	w.overlayBtns = append(w.overlayBtns, uiRectBtn{
		x: panelX + panelW - 26, y: panelY - 6, w: 30, h: 30,
		iconSet: 701, iconFrame: 12,
		onTap: func() { w.overlay = overlayNone; w.activeDlg = nil },
	})
}

func (w *WorldScene) rebuildOverlayBtns() {
	w.overlayBtns = nil
	switch w.overlay {
	case overlayNPC:
		if w.activeDlg == nil {
			w.overlay = overlayNone
			return
		}
		w.addCloseXBtn(14, 110, LogicalWidth-28)
		y := 294
		for _, j := range w.activeDlg.Jumps {
			jCopy := j
			lbl := jCopy.Label
			if lbl == "" {
				lbl = fmt.Sprintf("前往 %s", w.srv.Content().MapDisplayName(jCopy.Ref))
			}
			w.overlayBtns = append(w.overlayBtns, uiRectBtn{
				x: 28, y: y, w: 264, h: 30, label: lbl, style: 1,
				onTap: func() {
					if err := w.srv.Teleport(jCopy.Ref, jCopy.GX, jCopy.GY); err == nil {
						w.overlay = overlayNone
						w.activeDlg = nil
						w.SyncFromServer()
					}
				},
			})
			y += 36
			if y > 435 {
				break
			}
		}
		for _, s := range w.activeDlg.Shops {
			sCopy := s
			lbl := sCopy.Label
			if lbl == "" {
				lbl = fmt.Sprintf("商店 #%d (阶段4开放)", sCopy.Ref)
			}
			w.overlayBtns = append(w.overlayBtns, uiRectBtn{
				x: 28, y: y, w: 264, h: 28, label: lbl, style: 0,
				onTap: func() { w.overlay = overlayNone },
			})
			y += 32
			if y > 435 {
				break
			}
		}
		w.overlayBtns = append(w.overlayBtns, uiRectBtn{
			x: 112, y: 446, w: 96, h: 30, label: "离开", style: 4,
			onTap: func() { w.overlay = overlayNone; w.activeDlg = nil },
		})

	case overlayChar:
		w.addCloseXBtn(14, 72, LogicalWidth-28)
		w.overlayBtns = append(w.overlayBtns,
			uiRectBtn{x: 28, y: 424, w: 124, h: 30, label: "切换角色", style: 0, onTap: func() {
				w.srv.SaveNow()
				w.overlay = overlayNone
				if w.onBackLogin != nil {
					w.onBackLogin()
				}
			}},
			uiRectBtn{x: 168, y: 424, w: 124, h: 30, label: "打开 GM 面板", style: 1, onTap: func() {
				w.openOverlay(overlayGM)
			}},
		)

	case overlayBag:
		w.addCloseXBtn(14, 72, LogicalWidth-28)
		// Official 5x4 bag slot grid hitboxes (matching 42.ui!)
		for slot := 0; slot < 20; slot++ {
			sIdx := slot
			col := slot % 5
			row := slot / 5
			w.overlayBtns = append(w.overlayBtns, uiRectBtn{
				x: 34 + col*52, y: 178 + row*48, w: 42, h: 42,
				iconSet: 701, iconFrame: 42,
				onTap: func() {
					w.bagSelIdx = sIdx
				},
			})
		}
		w.overlayBtns = append(w.overlayBtns,
			uiRectBtn{x: 28, y: 426, w: 124, h: 28, label: "使用选中道具", style: 1, onTap: func() {
				ch := w.srv.ActiveCharacter()
				if ch != nil && w.bagSelIdx >= 0 && w.bagSelIdx < len(ch.Inventory) {
					w.srv.GMAddExp(15000)
				}
			}},
			uiRectBtn{x: 168, y: 426, w: 124, h: 28, label: "关闭背包", style: 4, onTap: func() {
				w.overlay = overlayNone
			}},
		)

	case overlayWarp:
		w.addCloseXBtn(14, 72, LogicalWidth-28)
		for i, wp := range server.QuickWarps {
			wpCopy := wp
			col := i % 2
			row := i / 2
			w.overlayBtns = append(w.overlayBtns, uiRectBtn{
				x: 28 + col*136, y: 126 + row*42, w: 128, h: 34,
				label: wpCopy.Name, style: 0,
				onTap: func() {
					if err := w.srv.Teleport(wpCopy.MapID, wpCopy.GX, wpCopy.GY); err == nil {
						w.overlay = overlayNone
						w.SyncFromServer()
					}
				},
			})
		}

	case overlayAround:
		w.addCloseXBtn(14, 72, LogicalWidth-28)
		npcs := w.srv.CurrentMapNPCs()
		y := 116
		shown := 0
		for _, n := range npcs {
			if n.Name == "" && n.Topic == "" {
				continue
			}
			nCopy := n
			lbl := nCopy.Name
			if lbl == "" {
				lbl = nCopy.Topic
			}
			st := 0
			if nCopy.NPCType == 3 || len(nCopy.Jump) > 0 {
				st = 1
				lbl = "[传送] " + lbl
			}
			w.overlayBtns = append(w.overlayBtns, uiRectBtn{
				x: 28, y: y, w: 264, h: 30, label: lbl, style: st,
				onTap: func() {
					w.overlay = overlayNone
					w.walkToGrid(nCopy.X, nCopy.Y)
					w.pendingNPC = nCopy.ID
				},
			})
			y += 34
			shown++
			if shown >= 9 {
				break
			}
		}

	case overlayGM:
		w.addCloseXBtn(14, 72, LogicalWidth-28)
		w.overlayBtns = append(w.overlayBtns,
			uiRectBtn{x: 26, y: 132, w: 130, h: 30, label: "+10万全货币", style: 1, onTap: func() {
				w.srv.GMAddCurrency(100000, 100000, 100000)
			}},
			uiRectBtn{x: 164, y: 132, w: 130, h: 30, label: "+5万经验", style: 0, onTap: func() {
				w.srv.GMAddExp(50000)
			}},
			uiRectBtn{x: 26, y: 170, w: 84, h: 28, label: "30级", style: 0, onTap: func() { w.srv.GMSetLevel(30) }},
			uiRectBtn{x: 118, y: 170, w: 84, h: 28, label: "60级", style: 0, onTap: func() { w.srv.GMSetLevel(60) }},
			uiRectBtn{x: 210, y: 170, w: 84, h: 28, label: "满级97", style: 1, onTap: func() { w.srv.GMSetLevel(w.srv.Rules().LevelCap) }},
			uiRectBtn{x: 26, y: 230, w: 62, h: 28, label: "1x", style: 2, onTap: func() { w.setExpMult(1.0) }},
			uiRectBtn{x: 94, y: 230, w: 62, h: 28, label: "2x", style: 2, onTap: func() { w.setExpMult(2.0) }},
			uiRectBtn{x: 162, y: 230, w: 62, h: 28, label: "5x", style: 0, onTap: func() { w.setExpMult(5.0) }},
			uiRectBtn{x: 230, y: 230, w: 64, h: 28, label: "10x", style: 1, onTap: func() { w.setExpMult(10.0) }},
			uiRectBtn{x: 26, y: 268, w: 130, h: 28, label: "热重载 mods", style: 0, onTap: func() { w.srv.GMReloadRules() }},
			uiRectBtn{x: 164, y: 268, w: 130, h: 28, label: "碰撞格开关", style: 2, onTap: func() {
				w.mapRender.ShowGrid = !w.mapRender.ShowGrid
			}},
			uiRectBtn{x: 26, y: 306, w: 130, h: 28, label: "去新月广场", style: 3, onTap: func() {
				if w.srv.Teleport(14, 20, 20) == nil {
					w.overlay = overlayNone
					w.SyncFromServer()
				}
			}},
			uiRectBtn{x: 164, y: 306, w: 130, h: 28, label: "去太阳城", style: 3, onTap: func() {
				if w.srv.Teleport(960, 25, 20) == nil {
					w.overlay = overlayNone
					w.SyncFromServer()
				}
			}},
			uiRectBtn{x: 26, y: 344, w: 268, h: 28, label: "打开 Phase 1 资源调试器", style: 2, onTap: func() {
				w.overlay = overlayNone
				if w.onOpenDebug != nil {
					w.onOpenDebug()
				}
			}},
		)
	}
}

func (w *WorldScene) setExpMult(mult float64) {
	r := w.srv.Rules()
	r.ExpMultiplier = mult
	_ = w.srv.GMUpdateRules(r)
}

func (w *WorldScene) HandleTap(tx, ty int) {
	if w.overlay != overlayNone {
		for _, b := range w.overlayBtns {
			if b.hit(tx, ty) {
				b.onTap()
				return
			}
		}
		return
	}

	// Official HUD buttons (top-left portrait, GM pill, minimap, side icons, bottom 2-row dock)
	for _, b := range w.hudBtns {
		if b.hit(tx, ty) {
			b.onTap()
			return
		}
	}

	worldX := float64(tx) + w.mapRender.CamX
	worldY := float64(ty) + w.mapRender.CamY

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
	if ch := w.srv.ActiveCharacter(); ch != nil && ch.MapID != w.curMapID {
		w.SyncFromServer()
	}

	const dt = 1.0 / 60.0
	w.srv.TickAI(dt)
	w.mapRender.Update()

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
	if w.pointerSpr != nil {
		w.pointerSpr.Update()
	}
	if w.destFxSpr != nil {
		w.destFxSpr.Update()
	}
	for _, sp := range w.spriteCache {
		if sp != nil && sp != w.playerSpr {
			sp.Update()
		}
	}

	w.centerCameraOnPlayer()
}

func (w *WorldScene) HasOverlay() bool { return w.overlay != overlayNone }

// DrawBase renders the full-screen map, Y-sorted characters/NPCs/AI, and authentic 211.ui HUD
// onto the 320x568 pixelBuf (text is queued for HiDPI 2x flush).
func (w *WorldScene) DrawBase(screen *ebiten.Image, fps float64, memMB float64) {
	ch := w.srv.ActiveCharacter()
	if ch == nil {
		return
	}

	npcs := w.srv.CurrentMapNPCs()
	ais := w.srv.LiveAIPlayers()
	entities := make([]renderer.WorldEntity, 0, len(npcs)+len(ais)+1)

	for _, n := range npcs {
		lbl := n.Name
		if lbl == "" && n.Topic != "" {
			lbl = n.Topic
		}
		// Exact PlayerLayer.java official colors: #1CFFFF cyan NPC, #FF1E14 red monster
		clr := color.RGBA{28, 255, 255, 255}
		isPortal := n.NPCType == 3 || len(n.Jump) > 0
		isMonster := n.NPCType == 1
		if isPortal {
			clr = color.RGBA{120, 255, 200, 255}
		} else if isMonster {
			clr = color.RGBA{255, 45, 30, 255}
		}
		qSign := n.Sign
		if qSign == 0 && len(n.MissionData) > 0 && !isMonster && !isPortal {
			qSign = 1 // show golden '!' on mission NPCs
		}
		entities = append(entities, renderer.WorldEntity{
			PX:        float64(n.X*assets.MapTileSize + 12),
			PY:        float64(n.Y*assets.MapTileSize + 18),
			Mirror:    n.Direction == 1,
			Sprite:    w.getSprite(n.Icon1),
			Label:     lbl,
			LabelClr:  clr,
			QuestSign: qSign,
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
			Label:    ai.Name,
			LabelClr: color.RGBA{255, 255, 255, 255},
			IsAI:     true,
		})
	}
	// Official WorldOL: own player has floating crystal (SPR #1216) above head, no cluttered name text!
	entities = append(entities, renderer.WorldEntity{
		PX:            w.playerPX,
		PY:            w.playerPY,
		Mirror:        w.playerMirr,
		Sprite:        w.playerSpr,
		OverlaySprite: w.pointerSpr,
		IsPlayer:      true,
	})

	var dest *[2]float64
	if len(w.path) > 0 {
		last := w.path[len(w.path)-1]
		d := [2]float64{float64(last[0]*assets.MapTileSize + 12), float64(last[1]*assets.MapTileSize + 12)}
		dest = &d
	}

	// 1. FULL-SCREEN 320x568 native map + Y-sorted characters + painted minimap with common/4.png icons!
	w.mapRender.DrawWorld(screen, w.atlas, LogicalWidth, LogicalHeight, entities, dest, w.destFxSpr, false)

	fb := renderer.GetFontBook()

	// 2. AUTHENTIC TOP-LEFT OFFICIAL HUD (1:1 with MuMu base.apk.1.1 screen_main.png!)
	// 2a. Silver circular portrait ring (common/216.png frame 0) + dedicated head-only sprite (SPR 1213/1214!)
	w.atlas.DrawFrameScaled(screen, 216, 0, 2, 0, 56, 56)
	headSpr := w.headMale
	if ch.Sex == 1 {
		headSpr = w.headFemale
	}
	if headSpr != nil {
		headSpr.Draw(screen, 29, 31, false)
	}
	// Crisp official common/1002.png pixel digits for Player Level & VIP "0"
	w.atlas.DrawPixelDigitsCentered(screen, 1002, fmt.Sprintf("%d", ch.Level), 29, 44)
	w.atlas.DrawPixelDigitsCentered(screen, 1002, "0", 48, 5)

	// 2b. Official metallic HP / MP / EXP bars (common/707.png frames 1, 2, 3, 4)
	hpRatio := float64(ch.HP) / float64(max(1, ch.MaxHP))
	mpRatio := float64(ch.MP) / float64(max(1, ch.MaxMP))
	expRatio := 0.25
	if ch.MaxExp > 0 {
		expRatio = float64(ch.Exp) / float64(ch.MaxExp)
	}
	w.atlas.DrawFrame(screen, 707, 1, 58, 13, assets.TransNone, 20)
	w.atlas.DrawFrameClippedW(screen, 707, 2, 61, 16, hpRatio)
	w.atlas.DrawFrame(screen, 707, 1, 58, 25, assets.TransNone, 20)
	w.atlas.DrawFrameClippedW(screen, 707, 3, 61, 28, mpRatio)
	w.atlas.DrawFrame(screen, 707, 1, 58, 37, assets.TransNone, 20)
	w.atlas.DrawFrameClippedW(screen, 707, 4, 61, 40, expRatio)

	// 2c. Official Pet golden frame + pet portrait + 3 mini bars (common/707.png)
	w.atlas.DrawFrame(screen, 707, 0, 106, 7, assets.TransNone, 20)
	if w.petSpr != nil {
		w.petSpr.Draw(screen, 122, 33, false)
	}
	w.atlas.DrawPixelDigitsCentered(screen, 1002, "1", 122, 39)
	w.atlas.DrawFrame(screen, 707, 5, 141, 14, assets.TransNone, 20)
	w.atlas.DrawFrameClippedW(screen, 707, 6, 144, 17, 1.0)
	w.atlas.DrawFrame(screen, 707, 5, 141, 24, assets.TransNone, 20)
	w.atlas.DrawFrameClippedW(screen, 707, 7, 144, 27, 1.0)
	w.atlas.DrawFrame(screen, 707, 5, 141, 34, assets.TransNone, 20)
	w.atlas.DrawFrameClippedW(screen, 707, 8, 144, 37, 0.5)

	// 2d. Official 战斗力 flame banner (common/237.png) + gold pixel digits (common/238.png)
	power := ch.Level*320 + ch.Str*25 + ch.Con*20 + ch.Int*25 + ch.Agi*20
	w.atlas.DrawFrame(screen, 237, 0, 4, 64, assets.TransNone, 20)
	w.atlas.DrawPixelDigits(screen, 238, fmt.Sprintf("%d", power), 55, 68)

	// 2e. Floating golden circular GM button right below portrait (1:1 with MuMu base.apk.1.1!)
	vector.DrawFilledCircle(screen, 17, 58, 11, color.RGBA{222, 188, 108, 240}, false)
	vector.StrokeCircle(screen, 17, 58, 11, 1, color.RGBA{255, 242, 186, 255}, false)
	fb.DrawCentered(screen, "GM", 17, 53, 8, color.RGBA{42, 24, 6, 255}, color.RGBA{255, 244, 200, 120})

	// 3. TOP-RIGHT MINIMAP COORD BADGE (official common/1002.png pixel digits!) & CRISP MAP NAME
	coordStr := fmt.Sprintf("%d %d", ch.GX, ch.GY)
	vector.DrawFilledRect(screen, float32(LogicalWidth-56), 0, 38, 10, color.RGBA{0, 0, 0, 235}, false)
	vector.StrokeRect(screen, float32(LogicalWidth-56), 0, 38, 10, 1, color.RGBA{240, 240, 240, 225}, false)
	w.atlas.DrawPixelDigitsCentered(screen, 1002, coordStr, float64(LogicalWidth-37), 2)
	mapTitle := w.srv.Content().MapDisplayName(ch.MapID)
	fb.DrawCentered(screen, mapTitle, float64(LogicalWidth-40), 75, 11, color.RGBA{255, 255, 255, 255}, color.RGBA{0, 0, 0, 255})

	// 4. OFFICIAL FLOATING SIDE & BOTTOM ICON DOCKS (508.png + 510.png + 701.png[38]!)
	row1Y := LogicalHeight - 50
	w.atlas.DrawFrame(screen, 701, 38, 8, float64(row1Y+22), assets.TransNone, 20)
	w.atlas.DrawFrame(screen, 508, 13, 0, float64(row1Y+5), assets.TransNone, 20)
	fb.DrawBorder(screen, "聊天", 35, float64(row1Y+28), 11, color.RGBA{240, 242, 248, 255}, color.RGBA{0, 0, 0, 255})

	for _, b := range w.hudBtns {
		if b.iconSet > 0 {
			drawGameButton(screen, w.atlas, b)
		}
	}

	// 5. Toast notification banner
	if msg := w.srv.Notice(); msg != "" {
		w.atlas.DrawFrameScaled(screen, 701, 28, 18, 96, LogicalWidth-36, 24)
		fb.DrawCentered(screen, msg, LogicalWidth/2, 101, 11, color.RGBA{255, 238, 150, 255}, color.RGBA{0, 0, 0, 255})
	}
}

// DrawOverlay renders the active modal window (Bag/Char/NPC/Warp/GM) in a separate clean layer
// so world NPC names never bleed over open modal windows!
func (w *WorldScene) DrawOverlay(screen *ebiten.Image) {
	ch := w.srv.ActiveCharacter()
	if ch == nil || w.overlay == overlayNone {
		return
	}
	w.drawActiveOverlay(screen, ch)
}

func (w *WorldScene) drawActiveOverlay(screen *ebiten.Image, ch *server.Character) {
	if w.overlay == overlayNone {
		return
	}
	fb := renderer.GetFontBook()
	vector.DrawFilledRect(screen, 0, 0, LogicalWidth, LogicalHeight, color.RGBA{0, 0, 0, 115}, false)

	switch w.overlay {
	case overlayNPC:
		if w.activeDlg == nil {
			return
		}
		drawGoldPanel(screen, w.atlas, 14, 110, LogicalWidth-28, 382, w.activeDlg.Title)
		fb.DrawWrapped(screen, w.activeDlg.Body, 28, 152, LogicalWidth-56, 12, color.RGBA{238, 244, 255, 255})
		if len(w.activeDlg.Battles) > 0 {
			fb.Draw(screen, fmt.Sprintf("[战斗配置 #%d · 阶段3开放回合制战斗]", w.activeDlg.Battles[0].Ref), 28, 270, 10, color.RGBA{255, 175, 120, 240})
		}

	case overlayChar:
		drawGoldPanel(screen, w.atlas, 14, 72, LogicalWidth-28, 398, "人物属性")
		// Portrait + sprite showcase
		w.atlas.DrawFrameScaled(screen, 701, 48, 28, 112, 56, 56)
		if w.playerSpr != nil {
			w.playerSpr.Draw(screen, 56, 160, false)
		}
		fb.DrawBorder(screen, fmt.Sprintf("%s  Lv.%d", ch.Name, ch.Level), 94, 114, 13, color.RGBA{255, 228, 130, 255}, color.RGBA{0, 0, 0, 230})
		fb.Draw(screen, fmt.Sprintf("%s · %s", ch.Race, ch.Job), 94, 134, 11, color.RGBA{175, 215, 255, 255})
		fb.Draw(screen, fmt.Sprintf("所在: %s (%d,%d)", w.srv.Content().MapDisplayName(ch.MapID), ch.GX, ch.GY), 94, 152, 10, color.RGBA{165, 240, 185, 240})

		y := 182.0
		lines := []string{
			fmt.Sprintf("生命 HP: %d / %d", ch.HP, ch.MaxHP),
			fmt.Sprintf("魔法 MP: %d / %d", ch.MP, ch.MaxMP),
			fmt.Sprintf("经验 EXP: %d / %d (%.1fx 倍率)", ch.Exp, ch.MaxExp, w.srv.Rules().ExpMultiplier),
			fmt.Sprintf("力量: %d    体质: %d", ch.Str, ch.Con),
			fmt.Sprintf("智力: %d    敏捷: %d", ch.Int, ch.Agi),
			fmt.Sprintf("属性点: %d    技能点: %d", ch.AttrPts, ch.SkillPts),
			fmt.Sprintf("等级上限: Lv.%d (mods/rules.json)", w.srv.Rules().LevelCap),
		}
		for _, ln := range lines {
			fb.Draw(screen, ln, 30, y, 12, color.RGBA{235, 242, 255, 255})
			y += 26
		}
		w.drawCurrencyRow(screen, 26, 384, ch)

	case overlayBag:
		// Authentic 42.ui layout: top selected item header + 5x4 official 701[42] item grid + 2.png currency footer!
		drawGoldPanel(screen, w.atlas, 14, 72, LogicalWidth-28, 398, "随身背包")
		// Selected item preview bar (matching 42.ui top section)
		w.atlas.DrawFrameScaled(screen, 701, 48, 28, 114, 42, 42)
		if w.bagSelIdx >= 0 && w.bagSelIdx < len(ch.Inventory) {
			it := ch.Inventory[w.bagSelIdx]
			fb.DrawBorder(screen, it.Name, 78, 116, 12, color.RGBA{255, 228, 130, 255}, color.RGBA{0, 0, 0, 230})
			fb.Draw(screen, fmt.Sprintf("数量: x%d  (点击下方使用)", it.Count), 78, 138, 10, color.RGBA{185, 215, 245, 240})
		} else {
			fb.Draw(screen, "请选择下方物品槽", 78, 128, 11, color.RGBA{190, 200, 220, 220})
		}
		// Draw 5x4 grid buttons first, then overlay item labels & highlight selected gold frame (701[48])
		for _, b := range w.overlayBtns {
			drawGameButton(screen, w.atlas, b)
		}
		if w.bagSelIdx >= 0 && w.bagSelIdx < 20 {
			col := w.bagSelIdx % 5
			row := w.bagSelIdx / 5
			w.atlas.DrawFrame(screen, 701, 48, float64(34+col*52), float64(178+row*48), assets.TransNone, 20)
		}
		for i, it := range ch.Inventory {
			if i >= 20 {
				break
			}
			col := i % 5
			row := i / 5
			sx := float64(34 + col*52)
			sy := float64(178 + row*48)
			short := string([]rune(it.Name)[:min(2, len([]rune(it.Name)))])
			fb.DrawCentered(screen, short, sx+20, sy+8, 11, color.RGBA{255, 230, 140, 255}, color.RGBA{0, 0, 0, 240})
			fb.DrawBorder(screen, fmt.Sprintf("%d", it.Count), sx+22, sy+26, 9, color.RGBA{255, 255, 255, 255}, color.RGBA{0, 0, 0, 255})
		}
		w.drawCurrencyRow(screen, 26, 384, ch)
		return

	case overlayWarp:
		drawGoldPanel(screen, w.atlas, 14, 72, LogicalWidth-28, 398, "世界地图 · 快捷传送")
		fb.Draw(screen, "选择主城立即传送 (全服 317 张图已就绪):", 28, 108, 10, color.RGBA{185, 215, 250, 235})

	case overlayAround:
		drawGoldPanel(screen, w.atlas, 14, 72, LogicalWidth-28, 398, "周围 NPC 与传送点")

	case overlayGM:
		r := w.srv.Rules()
		drawGoldPanel(screen, w.atlas, 14, 72, LogicalWidth-28, 398, "GM 控制台 · 二开热配置")
		fb.Draw(screen, fmt.Sprintf("规则: 经验 %.1fx | 掉率 %.1fx | 上限 Lv.%d", r.ExpMultiplier, r.DropMultiplier, r.LevelCap), 26, 110, 10, color.RGBA{150, 245, 185, 255})
		fb.Draw(screen, "实时切换 mods/rules.json 经验倍率:", 26, 208, 11, color.RGBA{255, 224, 130, 255})
		if w.gmURL != "" {
			fb.Draw(screen, "网页GM: "+w.gmURL, 26, 390, 10, color.RGBA{135, 215, 255, 245})
			fb.Draw(screen, "(浏览器 / iOS内嵌GM页实时同步)", 26, 408, 10, color.RGBA{175, 190, 215, 220})
		}
	}

	for _, b := range w.overlayBtns {
		drawGameButton(screen, w.atlas, b)
	}
}

// drawCurrencyRow renders official gold ingot / golden leaf / copper coin icons from common/2.png!
func (w *WorldScene) drawCurrencyRow(screen *ebiten.Image, x, y int, ch *server.Character) {
	fb := renderer.GetFontBook()
	w.atlas.DrawFrame(screen, 2, 0, float64(x), float64(y), assets.TransNone, 20)
	fb.DrawBorder(screen, fmt.Sprintf("%d", ch.Gold), float64(x+24), float64(y+4), 11, color.RGBA{255, 230, 120, 255}, color.RGBA{0, 0, 0, 240})
	w.atlas.DrawFrame(screen, 2, 1, float64(x+94), float64(y+2), assets.TransNone, 20)
	fb.DrawBorder(screen, fmt.Sprintf("%d", ch.Silver), float64(x+116), float64(y+4), 11, color.RGBA{245, 220, 145, 255}, color.RGBA{0, 0, 0, 240})
	w.atlas.DrawFrame(screen, 2, 2, float64(x+184), float64(y+2), assets.TransNone, 20)
	fb.DrawBorder(screen, fmt.Sprintf("%d", ch.Coins), float64(x+204), float64(y+4), 11, color.RGBA{230, 200, 180, 255}, color.RGBA{0, 0, 0, 240})
}
