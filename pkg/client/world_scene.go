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
	overlayQuest
	overlayPet
	overlayShop
	overlayAround
	overlayMap
	overlayCountry
	overlaySocial
	overlayAchieve
	overlayMail
	overlayChat
	overlayActivity
	overlaySystem
	overlayGM
)

// WorldScene drives live in-game exploration with 100% official WorldOL HUD artwork
// (matching 211.ui & base.apk.1.1: portrait ring, metallic HP/MP/EXP bars, pet box,
// floating gold GM pill, 战斗力 pixel digits, official scrolling minimap, 2-row collapsible 508.png dock).
type WorldScene struct {
	srv         *server.WorldServer
	res         *assets.Resolver
	atlas       *renderer.UIAtlas
	mapRender   *renderer.MapRenderer
	spriteCache map[int]*renderer.SpritePlayer

	curMapID       int
	playerPX       float64
	playerPY       float64
	playerMirr     bool
	playerDir      int // 0=right, 1=left, 2=down, 3=up
	playerSpr      *renderer.SpritePlayer
	playerHead     *renderer.SpritePlayer
	playerPDKey    string
	headMale       *renderer.SpritePlayer
	headFemale     *renderer.SpritePlayer
	petSpr         *renderer.SpritePlayer
	pointerSpr     *renderer.SpritePlayer
	destFxSpr      *renderer.SpritePlayer
	path           [][2]int
	pendingNPC     int
	battle         *battleScene
	battleCooldown int
	autoFight      bool // 自动战斗 toggle (HUD 529/5 button)

	dockExpanded      bool
	showPerfHUD       bool
	weather           WeatherSystem
	overlay           worldOverlay
	overlayTab        int
	overlaySel        int
	pageIdx           int
	bagTopTab         int  // 0=装备, 1=摆摊, 2=分解, 3=附魔 (2.ui ev=240)
	bagInStorage      bool // true when viewing 移动仓库 in 2.ui
	bagStoragePage    int  // 1..9 (移动仓库1..移动仓库9, MoveWarehouse.java)
	bagInspect        bool // true when 查询 star/gem badge mode is active
	bagShopType       int  // 0=普通摆摊, 1=附魔摆摊 (Enchant.java)
	bagStallQueue     []int
	bagDecomposeQueue []int
	bagEnchantQueue   []int
	activeShopID      int // real shop ID opened from NPC or HUD (4=世界商城, 202=补给商人, 204=装备商人)
	shopSubTab        int // 42.ui 0=购买 / 1=出售
	shopPreviewSpr    *renderer.SpritePlayer
	shopPreviewKey    string
	stallSignImg      *ebiten.Image // official common/9.png player stall sign
	mapRegionIdx      int
	wmTick            int
	wmImg             *ebiten.Image
	liveUI            *renderer.LiveUI
	subUI             *renderer.LiveUI
	popups            []*popupModal
	activeDlg         *server.NPCDialog
	bagSelIdx         int
	questRowIDs       []int // mission IDs backing the visible 37.ui 任务 rows
	overlayBtns       []uiRectBtn
	hudBtns           []uiRectBtn
	gmURL             string
	onOpenDebug       func()
	onBackLogin       func()
}

func NewWorldScene(srv *server.WorldServer, res *assets.Resolver, atlas *renderer.UIAtlas, gmURL string, onOpenDebug, onBackLogin func()) *WorldScene {
	ws := &WorldScene{
		srv:          srv,
		res:          res,
		atlas:        atlas,
		mapRender:    renderer.NewMapRenderer(res),
		spriteCache:  make(map[int]*renderer.SpritePlayer, 64),
		dockExpanded: true, // matches base.apk.1.1 default expanded 2-row dock
		mapRegionIdx: -1,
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
	if len(w.spriteCache) > 256 {
		w.spriteCache = make(map[int]*renderer.SpritePlayer, 128)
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
	w.rebuildPlayerPaperDoll(ch)
	if ch.PetSprID > 0 {
		if ps := w.getSprite(ch.PetSprID); ps != nil {
			w.petSpr = ps
		}
	}
	w.centerCameraOnPlayer()
}

// buildPaperDollSpec builds the exact GameSprite appearance spec from the character's live equipped slots.
func buildPaperDollSpec(ch *server.Character) renderer.PaperDollSpec {
	spec := renderer.PaperDollSpec{
		Sex: ch.Sex & 1,
	}
	if ch.Equipped == nil {
		return spec
	}
	if eq, ok := ch.Equipped[7]; ok && eq.EquipIcon > 0 {
		spec.HelmetIcon = eq.EquipIcon
	}
	// Clothes (slot 5) overridden by Fashion (slot 3) if worn
	if eq, ok := ch.Equipped[5]; ok && eq.EquipIcon > 0 {
		spec.ClothesIcon = eq.EquipIcon
	}
	if eq, ok := ch.Equipped[3]; ok && eq.EquipIcon > 0 {
		spec.ClothesIcon = eq.EquipIcon
	}
	if eq, ok := ch.Equipped[12]; ok && eq.EquipIcon > 0 {
		spec.TrousersIcon = eq.EquipIcon
	}
	if eq, ok := ch.Equipped[13]; ok && eq.EquipIcon > 0 {
		spec.ShoulderIcon = eq.EquipIcon
	}
	if eq, ok := ch.Equipped[4]; ok && eq.EquipIcon > 0 {
		spec.BackIcon = eq.EquipIcon
	}
	if eq, ok := ch.Equipped[8]; ok && (eq.EquipIcon > 0 || eq.Type > 0) {
		spec.WeaponLeftIcon = eq.EquipIcon
		spec.WeaponLeftType = eq.Type
	}
	if eq, ok := ch.Equipped[10]; ok && (eq.EquipIcon > 0 || eq.Type > 0) {
		spec.WeaponRightIcon = eq.EquipIcon
		spec.WeaponRightType = eq.Type
	}
	if eq, ok := ch.Equipped[15]; ok && eq.EquipIcon > 0 {
		spec.MountIcon = eq.EquipIcon
	}
	return spec
}

func (w *WorldScene) rebuildPlayerPaperDoll(ch *server.Character) {
	if ch == nil {
		return
	}
	spec := buildPaperDollSpec(ch)
	key := spec.Key()
	if w.playerSpr != nil && w.playerPDKey == key {
		return
	}
	if sp, err := renderer.NewPaperDollSprite(w.res, spec); err == nil && sp != nil {
		w.playerSpr = sp
		w.playerPDKey = key
	} else {
		w.playerSpr = w.getSprite(ch.SprID)
		w.playerPDKey = key
	}
	if hs, err := renderer.NewHeadPortraitSprite(w.res, spec); err == nil && hs != nil {
		w.playerHead = hs
	}
}

// getComparePaperDoll implements com.hz.actor.Player.getCompareSprite(myPlayer, item) 1:1:
// previews the player's live paper-doll wearing the selected shop/bag equipment!
func (w *WorldScene) getComparePaperDoll(ch *server.Character, item server.BagItem) *renderer.SpritePlayer {
	if ch == nil || !server.IsEquippableType(item.Type) {
		return nil
	}
	spec := buildPaperDollSpec(ch)
	// Official Player.getCompareSprite: stand unmounted when previewing weapons/armor so
	// the preview fits crisply inside 42.ui's 4228 GGameIcon without overlapping 4207!
	if item.Type != 11 {
		spec.MountIcon = 0
	}
	slots := server.EquipSlotsForType(item.Type)
	if len(slots) > 0 && (item.EquipIcon > 0 || item.Type > 0) {
		switch slots[0] {
		case 7:
			spec.HelmetIcon = item.EquipIcon
		case 3, 5:
			spec.ClothesIcon = item.EquipIcon
		case 12:
			spec.TrousersIcon = item.EquipIcon
		case 13:
			spec.ShoulderIcon = item.EquipIcon
		case 4:
			spec.BackIcon = item.EquipIcon
		case 8:
			spec.WeaponLeftIcon = item.EquipIcon
			spec.WeaponLeftType = item.Type
			if server.IsTwoHandWeaponType(item.Type) {
				spec.WeaponRightIcon = 0
				spec.WeaponRightType = 0
			}
		case 15:
			spec.MountIcon = item.EquipIcon
		}
	}
	key := spec.Key()
	if w.shopPreviewSpr != nil && w.shopPreviewKey == key {
		return w.shopPreviewSpr
	}
	sp, err := renderer.NewPaperDollSprite(w.res, spec)
	if err != nil || sp == nil {
		return w.playerSpr
	}
	w.shopPreviewSpr = sp
	w.shopPreviewKey = key
	return sp
}

func (w *WorldScene) centerCameraOnPlayer() {
	w.mapRender.CamX = w.playerPX - float64(LogicalWidth)/2
	w.mapRender.CamY = w.playerPY - float64(LogicalHeight)/2
	w.mapRender.ClampCamera(LogicalWidth, LogicalHeight)
}

func (w *WorldScene) buildHUDBtns() {
	// Coordinates measured off base.apk.1.1 (1440x2560 shot, 4.5 device px per
	// logical px) with tools/matchimg + tools/sprfind, so every dock icon lands
	// on the same pixel as the official client:
	//   bottom row 1 (聊天 + 任务/背包/人物/周围/领地/收起) top y = 524
	//   bottom row 2 (地图/社交/药品/成就/宠物/邮件/系统)     top y = 472
	row1Y := 520
	row2Y := 468
	row1X := 80
	row2X := 42
	step := 40
	collapseFrame := 4 // 收起
	if !w.dockExpanded {
		collapseFrame = 5 // 菜单
	}

	btns := []uiRectBtn{
		// Top-left portrait click -> 人物属性
		{x: 2, y: 2, w: 54, h: 52, onTap: func() { w.openOverlayTab(overlayChar, 0) }},
		// Top-left pet box click -> 宠物伙伴
		{x: 106, y: 7, w: 72, h: 42, onTap: func() { w.openOverlay(overlayPet) }},
		// 队伍 (official 510/24, base lands at logical 44,88 right of the GM pill)
		{x: 44, y: 88, w: 44, h: 44, iconSet: 510, iconFrame: 24, onTap: func() { w.openOverlayTab(overlaySocial, 0) }},
		// Floating gold GM pill right under portrait (centre 33,99 r=20)
		{x: 10, y: 79, w: 36, h: 36, onTap: func() { w.openOverlay(overlayGM) }},
		// Top-right minimap click -> 世界传送地图
		{x: LogicalWidth - 74, y: 2, w: 72, h: 72, onTap: func() { w.openOverlayTab(overlayMap, 0) }},

		// Left side official icons, straight out of 211.ui: 510/11 @2,87 /
		// 510/19 @2,273 / 510/20 @0,320
		{x: 2, y: 87, w: 38, h: 38, iconSet: 510, iconFrame: 11, onTap: func() { w.openOverlayTab(overlayActivity, 0) }},
		{x: 2, y: 273, w: 40, h: 45, iconSet: 510, iconFrame: 19, onTap: func() { w.openOverlayTab(overlayActivity, 1) }},
		{x: 0, y: 320, w: 45, h: 45, iconSet: 510, iconFrame: 20, onTap: func() { w.openOverlayTab(overlayActivity, 2) }},

		// Right side column (211.ui: 充值 275,88 / 商城 275,135 / 自动 277,175 /
		// 助手 278,224 / 510-3 276,272 / 510-12 277,320)
		{x: 276, y: 89, w: 44, h: 45, iconSet: 508, iconFrame: 29, onTap: func() { w.openOverlayTab(overlayActivity, 1) }},
		{x: 274, y: 139, w: 45, h: 45, iconSet: 510, iconFrame: 9, onTap: func() {
			w.activeShopID = 4
			w.shopSubTab = 0
			w.openOverlayTab(overlayShop, 0)
		}},
		{x: 277, y: 175, w: 45, h: 45, iconSet: 529, iconFrame: 5, onTap: func() {
			w.autoFight = !w.autoFight
			if w.autoFight {
				w.srv.SetNotice("自动战斗：开")
			} else {
				w.srv.SetNotice("自动战斗：关")
			}
		}},
		{x: 278, y: 224, w: 45, h: 45, iconSet: 510, iconFrame: 7, onTap: func() { w.openOverlay(overlayGM) }},
		{x: 276, y: 272, w: 45, h: 45, iconSet: 510, iconFrame: 3, onTap: func() { w.openOverlayTab(overlayActivity, 0) }},
		{x: 277, y: 320, w: 45, h: 45, iconSet: 510, iconFrame: 12, onTap: func() { w.openOverlayTab(overlayMail, 0) }},

		// Bottom Row 1 (always visible): 聊天 + 任务 / 背包 / 人物 / 周围 / 领地 / 收起
		{x: 0, y: row1Y, w: 76, h: 44, onTap: func() { w.openOverlayTab(overlayChat, 0) }},
		{x: row1X, y: row1Y, w: 40, h: 50, iconSet: 508, iconFrame: 0, onTap: func() { w.openOverlayTab(overlayQuest, 0) }},           // 任务
		{x: row1X + step, y: row1Y, w: 40, h: 50, iconSet: 508, iconFrame: 1, onTap: func() { w.openOverlayTab(overlayBag, 0) }},      // 背包
		{x: row1X + 2*step, y: row1Y, w: 40, h: 50, iconSet: 508, iconFrame: 2, onTap: func() { w.openOverlayTab(overlayChar, 0) }},   // 人物
		{x: row1X + 3*step, y: row1Y, w: 40, h: 50, iconSet: 508, iconFrame: 3, onTap: func() { w.openOverlayTab(overlayAround, 0) }}, // 周围
		{x: row1X + 4*step, y: row1Y, w: 40, h: 50, iconSet: 508, iconFrame: 10, onTap: func() { w.openOverlay(overlayCountry) }},     // 领地
		{x: row1X + 5*step, y: row1Y, w: 40, h: 50, iconSet: 508, iconFrame: collapseFrame, onTap: func() {
			w.dockExpanded = !w.dockExpanded
			w.buildHUDBtns()
		}},
	}

	if w.dockExpanded {
		// Bottom Row 2 (official 211.ui GWindow ev=3): 地图 / 社交 / 药品 / 成就 / 宠物 / 邮件 / 系统
		btns = append(btns,
			uiRectBtn{x: row2X, y: row2Y, w: 40, h: 50, iconSet: 508, iconFrame: 21, onTap: func() { w.openOverlayTab(overlayMap, 0) }},           // 地图
			uiRectBtn{x: row2X + step, y: row2Y, w: 40, h: 50, iconSet: 508, iconFrame: 12, onTap: func() { w.openOverlayTab(overlaySocial, 0) }}, // 社交
			uiRectBtn{x: row2X + 2*step, y: row2Y, w: 40, h: 50, iconSet: 508, iconFrame: 11, onTap: func() {
				w.activeShopID = 202
				w.shopSubTab = 0
				w.openOverlayTab(overlayShop, 0)
			}}, // 药品
			uiRectBtn{x: row2X + 3*step, y: row2Y, w: 40, h: 50, iconSet: 508, iconFrame: 28, onTap: func() { w.openOverlay(overlayAchieve) }}, // 成就
			uiRectBtn{x: row2X + 4*step, y: row2Y, w: 40, h: 50, iconSet: 508, iconFrame: 8, onTap: func() { w.openOverlay(overlayPet) }},      // 宠物
			uiRectBtn{x: row2X + 5*step, y: row2Y, w: 40, h: 50, iconSet: 508, iconFrame: 9, onTap: func() { w.openOverlay(overlayMail) }},     // 邮件
			uiRectBtn{x: row2X + 6*step, y: row2Y, w: 40, h: 50, iconSet: 508, iconFrame: 7, onTap: func() { w.openOverlay(overlaySystem) }},   // 系统
		)
	}
	w.hudBtns = btns
}

func (w *WorldScene) openOverlay(ov worldOverlay) {
	if w.overlay == ov {
		w.closeOverlay()
		return
	}
	w.overlay = ov
	w.overlayTab = 0
	w.overlaySel = 0
	w.pageIdx = 0
	w.mapRegionIdx = -1
	w.rebuildOverlayBtns()
}

func (w *WorldScene) openOverlayTab(ov worldOverlay, tab int) {
	if w.overlay == ov && w.overlayTab == tab {
		w.closeOverlay()
		return
	}
	w.overlay = ov
	w.overlayTab = tab
	w.overlaySel = 0
	w.pageIdx = 0
	w.mapRegionIdx = -1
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

func (w *WorldScene) setExpMult(mult float64) {
	r := w.srv.Rules()
	r.ExpMultiplier = mult
	_ = w.srv.GMUpdateRules(r)
}

func (w *WorldScene) HandleTap(tx, ty int) {
	if w.battle != nil {
		w.handleBattleTap(tx, ty)
		return
	}
	if w.overlay != overlayNone {
		w.handleOverlayTap(tx, ty)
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
		if !isVisibleMapNPC(n) {
			continue
		}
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
				if n.NPCType == 1 {
					w.pendingNPC = 0
					w.walkToGrid(n.X, n.Y)
				} else if math.Hypot(w.playerPX-nx, w.playerPY-ny) <= 64 {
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
	if dlg == nil || dlg.NPC.NPCType == 1 {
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
	if w.battle != nil {
		w.updateBattle()
		return
	}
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
					w.playerDir = 0
				} else if kx < 0 {
					w.playerMirr = false
					w.playerDir = 1
				} else if ky < 0 {
					w.playerDir = 3
				} else if ky > 0 {
					w.playerDir = 2
				}
				w.srv.UpdatePlayerPos(ngx, ngy, w.playerDir)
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
			w.srv.UpdatePlayerPos(next[0], next[1], w.playerDir)
		} else {
			w.playerPX += (dx / dist) * step
			w.playerPY += (dy / dist) * step
			if math.Abs(dx) >= math.Abs(dy) {
				if dx > 1 {
					w.playerMirr = true
					w.playerDir = 0
				} else if dx < -1 {
					w.playerMirr = false
					w.playerDir = 1
				}
			} else if dy < -1 {
				w.playerDir = 3
			} else if dy > 1 {
				w.playerDir = 2
			}
		}
		moving = true
	}
	if w.overlay == overlayNone {
		if w.checkBattleProximity() {
			return
		}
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
	w.wmTick++
	if wch := w.srv.ActiveCharacter(); wch != nil {
		w.weather.SyncMap(wch.MapID, w.srv.Content().MapDisplayName(wch.MapID))
	}
	w.weather.Update()
	// Mouse-wheel scrolling for official LiveUI lists (109.ui / 37.ui / 314.ui / 64.ui / 73.ui)
	if w.overlay != overlayNone {
		_, wy := ebiten.Wheel()
		if wy != 0 {
			cx, cy := ebiten.CursorPosition()
			lx, ly := cx/2, cy/2
			delta := int(-wy * 28)
			if len(w.popups) > 0 {
				w.popups[len(w.popups)-1].ui.ScrollAt(lx, ly, delta)
			} else if w.subUI != nil {
				w.subUI.ScrollAt(lx, ly, delta)
			} else if w.liveUI != nil {
				w.liveUI.ScrollAt(lx, ly, delta)
			}
		}
	}
	if w.petSpr != nil {
		w.petSpr.Update()
	}
	if w.pointerSpr != nil {
		w.pointerSpr.Update()
	}
	if w.destFxSpr != nil {
		w.destFxSpr.Update()
	}
	if w.shopPreviewSpr != nil {
		w.shopPreviewSpr.Update()
	}
	for _, sp := range w.spriteCache {
		if sp != nil && sp != w.playerSpr {
			sp.Update()
		}
	}

	// 自动战斗: with the toggle on, engage the closest monster once the settlement
	// cooldown is over (official 529/5 自动 button behavior).
	if w.autoFight && w.battle == nil && w.battleCooldown == 0 && w.overlay == overlayNone {
		best, bestDist := 0, 6.0
		for _, n := range w.srv.CurrentMapNPCs() {
			if n.NPCType != 1 || !isVisibleMapNPC(n) {
				continue
			}
			d := math.Hypot(float64(n.X)-w.playerPX/assets.MapTileSize, float64(n.Y)-w.playerPY/assets.MapTileSize)
			if d < bestDist {
				best, bestDist = n.ID, d
			}
		}
		if best != 0 {
			w.startBattle(best)
		}
	}

	w.centerCameraOnPlayer()
}

// isVisibleMapNPC reproduces com.hz.actor.NPC.isVisible() (NPC.java:486-488: (status & 1) != 0).
func isVisibleMapNPC(n server.NPCDef) bool {
	if (n.Status & 1) == 0 {
		return false
	}
	return !(n.Icon1 == 0 && n.Name == "" && n.Topic == "")
}

func (w *WorldScene) HasOverlay() bool { return w.overlay != overlayNone }

// DrawBase renders the full-screen map, Y-sorted characters/NPCs/AI, and authentic 211.ui HUD
// onto the 320x568 pixelBuf (text is queued for HiDPI 2x flush).
func (w *WorldScene) DrawBase(screen *ebiten.Image, fps float64, memMB float64) {
	if w.battle != nil {
		w.drawBattle(screen)
		return
	}
	ch := w.srv.ActiveCharacter()
	if ch == nil {
		return
	}

	npcs := w.srv.CurrentMapNPCs()
	ais := w.srv.LiveAIPlayers()
	entities := make([]renderer.WorldEntity, 0, len(npcs)+len(ais)+1)

	for _, n := range npcs {
		// 1:1 with GameMap.drawSmallMap & NPC.isVisible(): skip inactive/hidden holiday NPCs & portals!
		if !isVisibleMapNPC(n) {
			continue
		}
		lbl := n.Name
		if lbl == "" && n.Topic != "" {
			lbl = n.Topic
		}
		// Exact GameMap.java:583-591 & NPC.java:522-524 portal condition:
		// ONLY npcType==3 (NPC_JUMP_MAP), npcType==8 (NPC_JUMP_MAP_AREA), or (status & 32) != 0 (isJumpIcon)!
		clr := color.RGBA{28, 255, 255, 255}
		isPortal := n.NPCType == 3 || n.NPCType == 8 || (n.Status&32) != 0
		isMonster := n.NPCType == 1
		if isPortal {
			clr = color.RGBA{85, 238, 255, 255}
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
	// Official WorldOL: own player has floating crystal (SPR #1216) above head, or stall sign when in ShopMode!
	playerLabel := ""
	if ch.ShopMode {
		playerLabel = "【摊】" + ch.ShopName
	}
	entities = append(entities, renderer.WorldEntity{
		PX:            w.playerPX,
		PY:            w.playerPY,
		Mirror:        w.playerMirr,
		Dir:           w.playerDir,
		Sprite:        w.playerSpr,
		OverlaySprite: w.pointerSpr,
		Label:         playerLabel,
		LabelClr:      color.RGBA{255, 224, 90, 255},
		IsPlayer:      true,
	})

	if ch.PetActive && w.petSpr != nil {
		entities = append(entities, renderer.WorldEntity{
			PX: w.playerPX - 18, PY: w.playerPY + 6,
			Sprite: w.petSpr, Mirror: w.playerMirr,
		})
	}

	var dest *[2]float64
	if len(w.path) > 0 {
		last := w.path[len(w.path)-1]
		d := [2]float64{float64(last[0]*assets.MapTileSize + 12), float64(last[1]*assets.MapTileSize + 12)}
		dest = &d
	}

	// 1. FULL-SCREEN 320x568 native map + Y-sorted characters + painted minimap with common/4.png icons!
	// World-layer captions (NPC names, sub-labels) go straight into the 320x568 buffer
	// like base.apk.1.1 does, so the HUD painted afterwards covers them instead of
	// having deferred HiDPI text blit on top of the dock icons.
	fb := renderer.GetFontBook()
	fb.EndHiDPI()
	w.mapRender.DrawWorld(screen, w.atlas, LogicalWidth, LogicalHeight, entities, dest, w.destFxSpr, false)
	fb.BeginHiDPI(HiDPIScale)
	// 1b. Official Weather.run(g) snow particles on winter/holiday maps (GameCanvas.java:971)
	w.weather.SyncMap(ch.MapID, w.srv.Content().MapDisplayName(ch.MapID))
	w.weather.Draw(screen)

	// 2. AUTHENTIC TOP-LEFT OFFICIAL HUD (1:1 with MuMu base.apk.1.1 screen_main.png!)
	// 2a. Silver circular portrait ring (common/216.png frame 0) + dedicated head-only sprite (SPR 1213/1214!)
	w.atlas.DrawFrameScaled(screen, 216, 0, 2, 0, 56, 56)
	headSpr := w.playerHead
	if headSpr == nil {
		headSpr = w.headMale
		if ch.Sex == 1 {
			headSpr = w.headFemale
		}
	}
	if headSpr != nil {
		headSpr.Draw(screen, 29, 31, false)
	}
	// Crisp official common/1002.png pixel digits for Player Level & VIP "0"
	w.atlas.DrawPixelDigitsCentered(screen, 1002, fmt.Sprintf("%d", ch.Level), 29, 44)
	// VIP badge: dark rounded plate with light rim, white "0" (base.apk.1.1 at 43..58 x 5..17)
	vector.DrawFilledRect(screen, 43, 5, 15, 12, color.RGBA{18, 18, 20, 235}, false)
	vector.StrokeRect(screen, 43.5, 5.5, 14, 11, 1, color.RGBA{205, 205, 205, 235}, false)
	w.atlas.DrawPixelDigitsCentered(screen, 1002, "0", 50, 7)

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
	//     GameCanvas only paints the pet box while a pet is out (PetActive).
	if ch.PetActive {
		w.atlas.DrawFrame(screen, 707, 0, 106, 7, assets.TransNone, 20)
		if w.petSpr != nil {
			w.petSpr.Draw(screen, 122, 33, false)
		}
		petLv := ch.PetLevel
		if petLv <= 0 {
			petLv = 9
		}
		w.atlas.DrawPixelDigitsCentered(screen, 1002, fmt.Sprintf("%d", petLv), 122, 39)
		w.atlas.DrawFrame(screen, 707, 5, 141, 14, assets.TransNone, 20)
		w.atlas.DrawFrameClippedW(screen, 707, 6, 144, 17, 1.0)
		w.atlas.DrawFrame(screen, 707, 5, 141, 24, assets.TransNone, 20)
		w.atlas.DrawFrameClippedW(screen, 707, 7, 144, 27, 1.0)
		w.atlas.DrawFrame(screen, 707, 5, 141, 34, assets.TransNone, 20)
		w.atlas.DrawFrameClippedW(screen, 707, 8, 144, 37, 0.5)
	}

	// 2d. Official 战斗力 flame banner (common/237.png) + gold pixel digits (common/238.png)
	power := ch.CombatPower
	if power <= 0 {
		power = ch.Level*320 + ch.Str*25 + ch.Con*20 + ch.Int*25 + ch.Agi*20
	}
	w.atlas.DrawFrame(screen, 237, 0, 4, 64, assets.TransNone, 20)
	w.atlas.DrawPixelDigits(screen, 238, fmt.Sprintf("%d", power), 55, 68)

	// 2e. Floating golden circular GM button — measured off base.apk.1.1 in-game:
	// spans x 10.6..45.6, y 79.4..115 => centre (28,97) r=17.5, "GM" ≈18x7.5 logical
	vector.DrawFilledCircle(screen, 28, 97, 17.5, color.RGBA{222, 188, 108, 245}, false)
	vector.StrokeCircle(screen, 28, 97, 17.5, 1.3, color.RGBA{255, 246, 206, 255}, false)
	fb.DrawCentered(screen, "GM", 28, 92, 11, color.RGBA{74, 44, 14, 255}, color.RGBA{255, 246, 210, 120})

	// 3. TOP-RIGHT MINIMAP COORD BADGE (official common/1002.png pixel digits!) & CRISP MAP NAME
	coordStr := fmt.Sprintf("%d %d", ch.GX, ch.GY)
	vector.DrawFilledRect(screen, float32(LogicalWidth-56), 0, 38, 10, color.RGBA{0, 0, 0, 235}, false)
	vector.StrokeRect(screen, float32(LogicalWidth-56), 0, 38, 10, 1, color.RGBA{240, 240, 240, 225}, false)
	w.atlas.DrawPixelDigitsCentered(screen, 1002, coordStr, float64(LogicalWidth-37), 2)
	mapTitle := w.srv.Content().MapDisplayName(ch.MapID)
	fb.DrawCentered(screen, mapTitle, float64(LogicalWidth-40), 75, 11, color.RGBA{255, 255, 255, 255}, color.RGBA{0, 0, 0, 255})

	// 4. OFFICIAL FLOATING SIDE & BOTTOM ICON DOCKS (508.png + 510.png + 701.png[38]!)
	// 聊天 button: official 508/13 mascot (bubble + orange face) at logical(3,525),
	// the 701/38 plate is drawn scaled into the base's measured 45x17 box at (25,543).
	w.atlas.DrawFrame(screen, 508, 13, 3, 525, assets.TransNone, 20)
	w.atlas.DrawFrameScaled(screen, 701, 38, 25, 543, 45, 17)
	fb.DrawBorder(screen, "聊天", 33, 547, 11, color.RGBA{240, 244, 240, 255}, color.RGBA{0, 0, 0, 255})

	for _, b := range w.hudBtns {
		if b.iconSet > 0 {
			drawGameButton(screen, w.atlas, b)
		}
	}

	// 5. Optional perf HUD (toggleable in 系统设置) & Toast notification banner
	if w.showPerfHUD {
		vector.DrawFilledRect(screen, 4, 86, 128, 16, color.RGBA{0, 0, 0, 175}, false)
		fb.Draw(screen, fmt.Sprintf("FPS:%.0f RAM:%.1fMB #%d", fps, memMB, ch.MapID), 8, 89, 9, color.RGBA{130, 255, 175, 255})
	}
	if msg := w.srv.Notice(); msg != "" {
		// 211.ui GLinePanel @0,62 320x32 — the official scrolling notice band, which
		// sits above the GM disc instead of on top of it.
		w.atlas.DrawFrameScaled(screen, 701, 28, 4, 62, LogicalWidth-8, 30)
		fb.DrawCentered(screen, msg, LogicalWidth/2, 70, 11, color.RGBA{255, 238, 150, 255}, color.RGBA{0, 0, 0, 255})
	}
}

// DrawOverlay renders the active modal window in a separate clean layer
// so world NPC names never bleed over open modal windows!
func (w *WorldScene) DrawOverlay(screen *ebiten.Image) {
	ch := w.srv.ActiveCharacter()
	if ch == nil || w.overlay == overlayNone {
		return
	}
	w.drawActiveOverlay(screen, ch)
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
