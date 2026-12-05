package client

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"worldol-native/pkg/assets"
	"worldol-native/pkg/client/renderer"
	"worldol-native/pkg/server"
)

const officialUIOffY = (LogicalHeight - 480) / 2 // 44px top/bottom framing for 320x480 official .ui screens

type shopCatalogEntry struct {
	Item      server.BagItem
	Currency  string // "coins", "silver", "gold"
	UnitPrice int64
}

var shopCatalogs = [][]shopCatalogEntry{
	// 0: 药品杂货 (42.ui)
	{
		{Item: server.BagItem{ID: 10002, Name: "金创药", IconIdx: 17, Kind: "consumable", Desc: "恢复 500 点生命值"}, Currency: "coins", UnitPrice: 120},
		{Item: server.BagItem{ID: 10003, Name: "还魂甘露", IconIdx: 64, Kind: "consumable", Desc: "恢复 300 点魔法值"}, Currency: "coins", UnitPrice: 150},
		{Item: server.BagItem{ID: 10001, Name: "回城卷轴", IconIdx: 26, Kind: "consumable", Desc: "瞬移回新月古镇广场"}, Currency: "coins", UnitPrice: 200},
		{Item: server.BagItem{ID: 10004, Name: "宠物烤肉", IconIdx: 69, Kind: "consumable", Desc: "喂养宠物，提升宠物等级"}, Currency: "coins", UnitPrice: 500},
		{Item: server.BagItem{ID: 10005, Name: "世界喇叭", IconIdx: 45, Kind: "consumable", Desc: "全服世界频道喊话道具"}, Currency: "coins", UnitPrice: 800},
		{Item: server.BagItem{ID: 10006, Name: "活力药草", IconIdx: 37, Kind: "consumable", Desc: "恢复体力与生命"}, Currency: "coins", UnitPrice: 90},
	},
	// 1: 热门商城 (201.ui)
	{
		{Item: server.BagItem{ID: 100156, Name: "人物经验卷", IconIdx: 73, Kind: "consumable", Desc: "立即获得 15000 经验"}, Currency: "gold", UnitPrice: 50},
		{Item: server.BagItem{ID: 100157, Name: "强化红晶石", IconIdx: 34, Kind: "material", Desc: "装备强化必备珍稀材料"}, Currency: "gold", UnitPrice: 120},
		{Item: server.BagItem{ID: 100158, Name: "神秘宠物蛋", IconIdx: 53, Kind: "consumable", Desc: "孵化稀有战宠"}, Currency: "gold", UnitPrice: 300},
		{Item: server.BagItem{ID: 100159, Name: "至尊VIP卡", IconIdx: 76, Kind: "consumable", Desc: "尊贵特权身份象征"}, Currency: "gold", UnitPrice: 500},
		{Item: server.BagItem{ID: 100160, Name: "幸运礼盒", IconIdx: 7, Kind: "consumable", Desc: "随机开出稀有宝物"}, Currency: "silver", UnitPrice: 80},
		{Item: server.BagItem{ID: 20001, Name: "圣光长剑", IconIdx: 6, Kind: "equip", Desc: "攻击+85 暴击+12"}, Currency: "silver", UnitPrice: 300},
		{Item: server.BagItem{ID: 20002, Name: "黄金大刀", IconIdx: 4, Kind: "equip", Desc: "攻击+110 破甲+15"}, Currency: "silver", UnitPrice: 450},
		{Item: server.BagItem{ID: 20003, Name: "星辰法杖", IconIdx: 14, Kind: "equip", Desc: "魔攻+120 蓝上限+180"}, Currency: "silver", UnitPrice: 420},
		{Item: server.BagItem{ID: 20004, Name: "十字圣盾", IconIdx: 54, Kind: "equip", Desc: "物防+95 格挡+18"}, Currency: "silver", UnitPrice: 360},
		{Item: server.BagItem{ID: 20005, Name: "疾风战靴", IconIdx: 9, Kind: "equip", Desc: "敏捷+20 闪避+15"}, Currency: "silver", UnitPrice: 280},
	},
}

type petPreset struct {
	SprID int
	Name  string
}

var petPresets = []petPreset{
	{SprID: 500, Name: "苍穹神鹰"},
	{SprID: 501, Name: "烈焰魔狼"},
	{SprID: 502, Name: "幽冥战熊"},
	{SprID: 504, Name: "幻影精灵"},
}

type mailEntry struct {
	ID    string
	Title string
	Body  string
	Gold  int64
	Bonus *server.BagItem
}

var systemMails = []mailEntry{
	{
		ID: "mail_welcome", Title: "开服欢迎大礼包 (+5万金)", Body: "赠送启动黄金与经验卷",
		Gold: 50000, Bonus: &server.BagItem{ID: 100156, Name: "人物经验卷(15000)", Count: 5, IconIdx: 73, Kind: "consumable"},
	},
	{
		ID: "mail_60fps", Title: "60FPS原生端纪念礼 (+3万金)", Body: "全317张官版地图与595个NPC就绪",
		Gold: 30000, Bonus: &server.BagItem{ID: 10002, Name: "金创药", Count: 30, IconIdx: 17, Kind: "consumable"},
	},
	{
		ID: "mail_supply", Title: "冒险者强化补给箱 (+2万金)", Body: "强化红晶石补给",
		Gold: 20000, Bonus: &server.BagItem{ID: 100157, Name: "强化红晶石", Count: 10, IconIdx: 34, Kind: "material"},
	},
}

func formatCompactNum(v int64) string {
	if v >= 100000 {
		return fmt.Sprintf("%d万", v/10000)
	}
	return fmt.Sprintf("%d", v)
}

func (w *WorldScene) loadOfficialUI(uiID int, full568 bool) *renderer.LiveUI {
	h := 480
	offY := officialUIOffY
	if full568 {
		h = LogicalHeight
		offY = 0
	}
	lu, err := renderer.NewLiveUI(w.res, w.atlas, uiID, LogicalWidth, h)
	if err != nil {
		return nil
	}
	lu.OffsetY = offY
	lu.Layout()
	return lu
}

func (w *WorldScene) closeOverlay() {
	w.overlay = overlayNone
	w.liveUI = nil
	w.subUI = nil
	w.popups = nil
	w.activeDlg = nil
	w.overlayBtns = nil
	w.mapRegionIdx = -1
}

// rebuildOverlayBtns builds the REAL official .ui screen (LiveUI) for the active overlay!
func (w *WorldScene) rebuildOverlayBtns() {
	w.overlayBtns = nil
	w.liveUI = nil
	w.subUI = nil
	ch := w.srv.ActiveCharacter()
	if ch == nil {
		w.overlay = overlayNone
		return
	}

	switch w.overlay {
	case overlayMap:
		// 1:1 with com.hz.main.WorldMap: common/wm.png (320x480) + 110.ui return arrow + 109.ui sub-map list!
		w.liveUI = w.loadOfficialUI(110, true)
		if w.mapRegionIdx >= 0 && w.mapRegionIdx < len(w.srv.Content().WorldMaps) {
			w.buildWorldMapSubList(w.srv.Content().WorldMaps[w.mapRegionIdx])
		}

	case overlayBag:
		w.buildOfficialBagUI(ch)

	case overlayChar:
		w.buildOfficialCharUI(ch)

	case overlayQuest:
		w.buildOfficialQuestUI(ch)

	case overlayPet:
		w.buildOfficialPetUI(ch)

	case overlayAround:
		w.buildOfficialAroundUI(ch)

	case overlayCountry:
		w.buildOfficialCountryUI(ch)

	case overlaySocial:
		w.buildOfficialSocialUI(ch)

	case overlayShop:
		w.buildOfficialShopUI(ch)

	case overlayAchieve:
		w.buildOfficialAchieveUI(ch)

	case overlayMail:
		w.buildOfficialMailUI(ch)

	case overlayChat:
		w.buildOfficialChatUI(ch)

	case overlayActivity:
		w.buildOfficialActivityUI(ch)

	case overlaySystem:
		w.buildOfficialSystemUI(ch)

	case overlayNPC:
		w.buildOfficialNPCUI(ch)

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
					w.closeOverlay()
					w.SyncFromServer()
				}
			}},
			uiRectBtn{x: 164, y: 306, w: 130, h: 28, label: "去太阳城", style: 3, onTap: func() {
				if w.srv.Teleport(960, 25, 20) == nil {
					w.closeOverlay()
					w.SyncFromServer()
				}
			}},
			uiRectBtn{x: 26, y: 344, w: 268, h: 28, label: "打开 Phase 1 资源调试器", style: 2, onTap: func() {
				w.closeOverlay()
				if w.onOpenDebug != nil {
					w.onOpenDebug()
				}
			}},
		)
	}
}

// =========================================================================
// 1. OFFICIAL WORLD MAP SUB-LIST (109.ui)
// =========================================================================
func (w *WorldScene) buildWorldMapSubList(reg server.WorldMapRegion) {
	lu := w.loadOfficialUI(109, false)
	if lu == nil {
		return
	}
	lu.SetText(10906, reg.Name)
	if win := lu.Find(10902); win != nil {
		win.VmData[5] = 412
		win.Children = nil
		for i, ent := range reg.Entries {
			row := lu.CloneLib(0)
			if row == nil {
				continue
			}
			row.Tag = "wm_jump"
			row.TagIdx = i
			row.Clickable = true
			if lbl := renderer.FindNodeByEvent(row, 10905); lbl != nil {
				lbl.Text = ent.Name
				lbl.Tag = "wm_jump"
				lbl.TagIdx = i
				lbl.Clickable = true
			}
			if btn := renderer.FindNodeByEvent(row, 10904); btn != nil {
				btn.Text = "详细"
				btn.Tag = "wm_jump"
				btn.TagIdx = i
				btn.Clickable = true
			}
			win.Children = append(win.Children, row)
		}
	}
	lu.Layout()
	w.subUI = lu
}

// =========================================================================
// 2. OFFICIAL BAG + EQUIPMENT SCREEN (2.ui — 1:1 with base.apk.1.1!)
// =========================================================================
func (w *WorldScene) buildOfficialBagUI(ch *server.Character) {
	lu := w.loadOfficialUI(2, false)
	if lu == nil {
		return
	}
	// Hide alternate stall/enchant panel (ev=42) when showing equipment arc (ev=30)
	if p42 := lu.Find(42); p42 != nil {
		p42.Visible = false
	}
	// Top tabs: 装备 / 摆摊 / 分解 / 附魔 (ev=240)
	if topTabs := lu.Find(240); topTabs != nil {
		for i, c := range topTabs.Children {
			c.Focused = (i == 0)
			c.Tag = "bag_top_tab"
			c.TagIdx = i
			c.Clickable = true
		}
	}
	// Middle bag page tabs: 背包1 / 背包2 (ev=32)
	if bagTabs := lu.Find(32); bagTabs != nil {
		for i, c := range bagTabs.Children {
			c.Focused = (i == w.overlayTab)
			c.Tag = "bag_page_tab"
			c.TagIdx = i
			c.Clickable = true
		}
	}
	// Live character sprite in center of circular-arc equip panel (ev=33)
	if gi := lu.Find(33); gi != nil {
		gi.Sprite = w.playerSpr
		gi.SpriteOffY = -48
	}
	// Show sample equipped starter gear on circular-arc slots (matching base.apk.1.1!)
	eqIcons := map[int32]int{
		3:  11, // 时/护甲
		8:  6,  // 主手武器
		15: 22, // 坐骑
	}
	if eqWin := lu.Find(30); eqWin != nil {
		for _, c := range eqWin.Children {
			if c.Type == assets.WidgetGIcon {
				c.Tag = "equip_slot"
				c.TagIdx = int(c.VmData[19])
				c.Clickable = true
				if ic, ok := eqIcons[c.VmData[19]]; ok {
					c.IconImgID = 1
					c.IconFrame = ic
				}
			}
		}
	}
	// Populate exact 4x8 = 30 tight official bag slots (GWindow ev=34)!
	baseIdx := w.overlayTab * 30
	selItemName := "点击下方物品槽选中，再次点击使用/装备"
	if bagWin := lu.Find(34); bagWin != nil {
		for i, slot := range bagWin.Children {
			slot.Tag = "bag_slot"
			slot.TagIdx = i
			slot.Clickable = true
			slot.Focused = (i == w.bagSelIdx)
			realIdx := baseIdx + i
			if realIdx < len(ch.Inventory) {
				it := ch.Inventory[realIdx]
				slot.IconImgID = 1
				slot.IconFrame = server.DefaultIconForItem(it)
				slot.NumText = fmt.Sprintf("%d", it.Count)
				if i == w.bagSelIdx {
					selItemName = fmt.Sprintf("%s x %d (再点一次使用)", it.Name, it.Count)
				}
			} else {
				slot.IconImgID = 1
				slot.IconFrame = -1
				slot.NumText = ""
			}
		}
	}
	lu.SetText(231, selItemName)
	lu.SetText(907, formatCompactNum(ch.Gold))
	lu.SetText(908, formatCompactNum(ch.Silver))
	lu.SetText(909, formatCompactNum(ch.Coins))
	lu.Layout()
	w.liveUI = lu
}

// =========================================================================
// 3. OFFICIAL CHARACTER SCREEN (3.ui — 基本 / 属性 / 技能 / 社会)
// =========================================================================
func (w *WorldScene) buildOfficialCharUI(ch *server.Character) {
	lu := w.loadOfficialUI(3, false)
	if lu == nil {
		return
	}
	if tabs := lu.Find(2); tabs != nil {
		for i, c := range tabs.Children {
			c.Focused = (i == w.overlayTab)
			c.Tag = "char_tab"
			c.TagIdx = i
			c.Clickable = true
		}
	}
	lu.SetText(52, ch.Name)
	lu.SetText(91, fmt.Sprintf("%d级%s", ch.Level, ch.Job))
	lu.SetText(92, w.srv.Content().MapDisplayName(ch.MapID))
	lu.SetText(14, ch.Race)
	lu.SetText(51, fmt.Sprintf("%d", ch.ID))
	lu.SetText(17, "新月圣殿")
	title := ch.ActiveTitle
	if title == "" {
		title = "冒险者"
	}
	lu.SetText(16, title)
	if gi := lu.Find(7); gi != nil {
		gi.Sprite = w.playerSpr
		gi.SpriteOffY = -12
	}
	if b := lu.Find(8); b != nil {
		b.BarCur, b.BarMax = ch.HP, max(1, ch.MaxHP)
	}
	lu.SetText(9, fmt.Sprintf("%d/%d", ch.HP, ch.MaxHP))
	if b := lu.Find(10); b != nil {
		b.BarCur, b.BarMax = ch.MP, max(1, ch.MaxMP)
	}
	lu.SetText(11, fmt.Sprintf("%d/%d", ch.MP, ch.MaxMP))
	if b := lu.Find(12); b != nil {
		b.BarCur, b.BarMax = int(ch.Exp), max(1, int(ch.MaxExp))
	}
	lu.SetText(13, fmt.Sprintf("%d/%d", ch.Exp, ch.MaxExp))
	lu.SetText(6, fmt.Sprintf("%d", ch.AttrPts))

	// Populate the 5 attribute rows (力量 ev=24, 体质 ev=25, 敏捷 ev=26, 智力 ev=27, 感知 ev=28)
	rows := []struct {
		ev   int32
		key  string
		val  int
		derv int
	}{
		{24, "str", ch.Str, ch.Str * 4},
		{25, "con", ch.Con, ch.Con * 15},
		{26, "agi", ch.Agi, ch.Agi * 2},
		{27, "int", ch.Int, ch.Int * 4},
		{28, "int", ch.Int, ch.Int * 3},
	}
	for _, r := range rows {
		if pn := lu.Find(r.ev); pn != nil {
			if l41 := renderer.FindNodeByEvent(pn, 41); l41 != nil {
				l41.Text = fmt.Sprintf("%d", r.val)
			}
			if l42 := renderer.FindNodeByEvent(pn, 42); l42 != nil {
				l42.Text = fmt.Sprintf("+%d", r.derv)
			}
			if plus := renderer.FindNodeByEvent(pn, 18); plus != nil {
				plus.IconImgID = 701
				plus.IconFrame = 15
				plus.Tag = "char_add_" + r.key
				plus.Clickable = true
			}
			if minus := renderer.FindNodeByEvent(pn, 19); minus != nil {
				minus.IconImgID = 701
				minus.IconFrame = 14
			}
		}
	}
	lu.Layout()
	w.liveUI = lu
}

// =========================================================================
// 4. OFFICIAL QUEST SCREEN (37.ui — 任务 / 活动 / 晋升 / 活跃)
// =========================================================================
func (w *WorldScene) buildOfficialQuestUI(ch *server.Character) {
	lu := w.loadOfficialUI(37, false)
	if lu == nil {
		return
	}
	if tabs := lu.Find(11); tabs != nil {
		for i, c := range tabs.Children {
			c.Focused = (i == w.overlayTab)
			c.Tag = "quest_tab"
			c.TagIdx = i
			c.Clickable = true
		}
	}
	if win := lu.Find(1); win != nil {
		win.Children = nil
		if w.overlayTab == 0 {
			titles := []string{
				"[主线] 拜访新月古镇广场财神爷 (前往)",
				"[主线] 前往新月古镇武器与防具商 (前往)",
				"[主线] 探索新手村与百草林 (前往)",
				"[支线] 挑战太阳城荣耀广场 (前往)",
				"[支线] 深入主墓室探索宝藏 (前往)",
			}
			for i, t := range titles {
				row := lu.CloneLib(0)
				if row == nil {
					continue
				}
				row.Tag = "quest_main_go"
				row.TagIdx = i
				row.Clickable = true
				if l7 := renderer.FindNodeByEvent(row, 7); l7 != nil {
					l7.Text = t
					l7.Tag = "quest_main_go"
					l7.TagIdx = i
					l7.Clickable = true
				}
				if l9 := renderer.FindNodeByEvent(row, 9); l9 != nil {
					l9.Text = "前往"
					l9.Tag = "quest_main_go"
					l9.TagIdx = i
					l9.Clickable = true
				}
				win.Children = append(win.Children, row)
			}
		} else {
			tasks := w.srv.Content().DailyTasks
			for i := 0; i < min(8, len(tasks)); i++ {
				row := lu.CloneLib(0)
				if row == nil {
					continue
				}
				row.Tag = "quest_daily_go"
				row.TagIdx = i
				row.Clickable = true
				if l7 := renderer.FindNodeByEvent(row, 7); l7 != nil {
					l7.Text = fmt.Sprintf("[%s] %s (Lv.%d)", tasks[i].H5TypeName, tasks[i].Name, tasks[i].ProposalLevel)
					l7.Tag = "quest_daily_go"
					l7.TagIdx = i
					l7.Clickable = true
				}
				if l9 := renderer.FindNodeByEvent(row, 9); l9 != nil {
					l9.Text = "前往"
					l9.Tag = "quest_daily_go"
					l9.TagIdx = i
					l9.Clickable = true
				}
				win.Children = append(win.Children, row)
			}
		}
	}
	lu.Layout()
	w.liveUI = lu
}

// =========================================================================
// 5. OFFICIAL PET SCREEN (52.ui — 宠物 / 属性 / 装备 / 技能)
// =========================================================================
func (w *WorldScene) buildOfficialPetUI(ch *server.Character) {
	lu := w.loadOfficialUI(52, false)
	if lu == nil {
		return
	}
	if tabs := lu.Find(2); tabs != nil {
		for i, c := range tabs.Children {
			c.Focused = (i == w.overlayTab)
			c.Tag = "pet_tab"
			c.TagIdx = i
			c.Clickable = true
		}
	}
	lu.SetText(52, ch.PetName)
	lu.SetText(50, fmt.Sprintf("%d级", ch.PetLevel))
	lu.SetText(62, fmt.Sprintf("%d", 90+ch.PetLevel))
	if gi := lu.Find(7); gi != nil {
		gi.Sprite = w.petSpr
		gi.SpriteOffY = -58
	}
	lu.SetText(24, fmt.Sprintf("%d", 40+ch.PetLevel*8))
	lu.SetText(25, fmt.Sprintf("%d", 36+ch.PetLevel*7))
	if bw := lu.Find(59); bw != nil {
		for i, btn := range bw.Children {
			btn.Tag = "pet_btn"
			btn.TagIdx = i
			btn.Clickable = true
			if i == 1 {
				if ch.PetActive {
					btn.Text = "休息"
				} else {
					btn.Text = "出战"
				}
			} else if i == 3 {
				btn.Text = "喂养"
			}
		}
	}
	lu.Layout()
	w.liveUI = lu
}

// =========================================================================
// 6. OFFICIAL AROUND SCREEN (73.ui — 周围 / 队伍)
// =========================================================================
func (w *WorldScene) buildOfficialAroundUI(ch *server.Character) {
	lu := w.loadOfficialUI(73, false)
	if lu == nil {
		return
	}
	if tabs := lu.Find(240); tabs != nil {
		for i, c := range tabs.Children {
			c.Focused = (i == w.overlayTab)
			c.Tag = "around_tab"
			c.TagIdx = i
			c.Clickable = true
		}
	}
	if gi := lu.Find(7313); gi != nil {
		gi.Sprite = w.playerSpr
		gi.SpriteOffY = -4
	}
	type cardItem struct {
		spr   *renderer.SpritePlayer
		title string
		name  string
		sub   string
		gx    int
		gy    int
		npcID int
	}
	var cards []cardItem
	if w.overlayTab == 0 {
		for _, n := range w.srv.CurrentMapNPCs() {
			if n.Icon1 == 0 && n.Name == "" && n.Topic == "" {
				continue
			}
			nm := n.Name
			if nm == "" {
				nm = n.Topic
			}
			tp := "NPC"
			if n.NPCType == 3 || len(n.Jump) > 0 {
				tp = "传送门"
			} else if n.NPCType == 1 {
				tp = "怪物"
			}
			cards = append(cards, cardItem{
				spr: w.getSprite(n.Icon1), title: tp, name: nm,
				sub: fmt.Sprintf("坐标(%d,%d)", n.X, n.Y), gx: n.X, gy: n.Y, npcID: n.ID,
			})
		}
	} else {
		for _, ai := range w.srv.LiveAIPlayers() {
			cards = append(cards, cardItem{
				spr: w.getSprite(ai.SprID), title: fmt.Sprintf("%d级%s", ai.Level, ai.JobName),
				name: ai.Name, sub: "在线玩家", gx: int(ai.PX) / assets.MapTileSize, gy: int(ai.PY) / assets.MapTileSize,
			})
		}
	}
	start := w.pageIdx * 4
	if start >= len(cards) {
		start = 0
		w.pageIdx = 0
	}
	if listWin := lu.Find(7302); listWin != nil {
		for i, row := range listWin.Children {
			idx := start + i
			if idx >= len(cards) {
				row.Visible = false
				continue
			}
			c := cards[idx]
			row.Visible = true
			row.Tag = "around_walk"
			row.TagIdx = idx
			row.Clickable = true
			if g := renderer.FindNodeByEvent(row, 30000); g != nil {
				g.Sprite = c.spr
				g.SpriteOffY = -6
			}
			if l := renderer.FindNodeByEvent(row, 30004); l != nil {
				l.Text = c.title
			}
			if l := renderer.FindNodeByEvent(row, 30001); l != nil {
				l.Text = c.name
			}
			if l := renderer.FindNodeByEvent(row, 30005); l != nil {
				l.Text = c.sub
			}
			if l := renderer.FindNodeByEvent(row, 30038); l != nil {
				l.Text = ""
			}
			for _, bp := range []struct {
				ev  int32
				lbl string
			}{{30009, "寻路前往"}, {30010, "对话"}, {30011, "查看"}} {
				if b := renderer.FindNodeByEvent(row, bp.ev); b != nil {
					b.Text = bp.lbl
					b.Tag = "around_walk"
					b.TagIdx = idx
					b.Clickable = true
				}
			}
		}
	}
	lu.SetText(904, fmt.Sprintf("%d/%d", w.pageIdx+1, max(1, (len(cards)+3)/4)))
	lu.Layout()
	w.liveUI = lu
}

// =========================================================================
// 7. OFFICIAL COUNTRY / TERRITORY SCREEN (79.ui)
// =========================================================================
func (w *WorldScene) buildOfficialCountryUI(ch *server.Character) {
	lu := w.loadOfficialUI(79, false)
	if lu == nil {
		return
	}
	if tabs := lu.Find(7442); tabs != nil {
		for i, c := range tabs.Children {
			c.Focused = (i == w.overlayTab)
			c.Tag = "country_tab"
			c.TagIdx = i
			c.Clickable = true
		}
	}
	lu.SetText(7434, "新月圣殿领主")
	lu.SetText(7433, "98500")
	lu.SetText(7420, "5% (点击领俸禄)")
	lu.SetText(7435, "10/10")
	if p := lu.Find(7420); p != nil {
		p.Tag = "country_salary"
		p.Clickable = true
	}
	lu.Layout()
	w.liveUI = lu
}

// =========================================================================
// 8. OFFICIAL SOCIAL SCREEN (60.ui)
// =========================================================================
func (w *WorldScene) buildOfficialSocialUI(ch *server.Character) {
	lu := w.loadOfficialUI(60, false)
	if lu == nil {
		return
	}
	if tabs := lu.Find(240); tabs != nil {
		for i, c := range tabs.Children {
			c.Focused = (i == w.overlayTab)
			c.Tag = "social_tab"
			c.TagIdx = i
			c.Clickable = true
		}
	}
	if p := lu.Find(6008); p != nil {
		p.Visible = false
	}
	ais := w.srv.LiveAIPlayers()
	if win := lu.Find(6001); win != nil {
		for i, row := range win.Children {
			if i >= len(ais) {
				row.Visible = false
				continue
			}
			row.Visible = true
			row.Tag = "social_add"
			row.TagIdx = i
			row.Clickable = true
			if l := renderer.FindNodeByEvent(row, 6002); l != nil {
				l.Text = fmt.Sprintf("%s (Lv.%d %s)", ais[i].Name, ais[i].Level, ais[i].JobName)
			}
			if l := renderer.FindNodeByEvent(row, 6007); l != nil {
				l.Text = "在线"
			}
		}
	}
	lu.Layout()
	w.liveUI = lu
}

// =========================================================================
// 9. OFFICIAL SHOP (42.ui) & MALL (201.ui)
// =========================================================================
func (w *WorldScene) buildOfficialShopUI(ch *server.Character) {
	isMall := (w.overlayTab == 1)
	if isMall {
		lu := w.loadOfficialUI(201, false)
		if lu == nil {
			return
		}
		lu.SetText(20101, "世界商城")
		// Hide alternate score footers (20104, 20109, 20110) so gold/silver/coins footer (20103) is crisp!
		for _, ev := range []int32{20104, 20109, 20110} {
			if p := lu.Find(ev); p != nil {
				p.Visible = false
			}
		}
		list := shopCatalogs[1]
		if w.overlaySel >= len(list) {
			w.overlaySel = 0
		}
		if win := lu.Find(20102); win != nil {
			for i, card := range win.Children {
				if i >= len(list) {
					card.Visible = false
					continue
				}
				e := list[i]
				card.Visible = true
				card.Focused = (i == w.overlaySel)
				card.Tag = "shop_card"
				card.TagIdx = i
				card.Clickable = true
				if ic := renderer.FindNodeByEvent(card, 917); ic != nil {
					ic.IconImgID = 1
					ic.IconFrame = e.Item.IconIdx
					ic.Focused = (i == w.overlaySel)
				}
				if nm := renderer.FindNodeByEvent(card, 918); nm != nil {
					nm.Text = e.Item.Name
				}
				if pr := renderer.FindNodeByEvent(card, 961); pr != nil {
					pr.Text = fmt.Sprintf("%d", e.UnitPrice)
				}
				if ci := renderer.FindNodeByEvent(card, 962); ci != nil {
					ci.IconFrame = currencyFrame(e.Currency)
				}
			}
		}
		if hdr := lu.Find(20107); hdr != nil && w.overlaySel < len(list) {
			e := list[w.overlaySel]
			if ic := renderer.FindNodeByEvent(hdr, 917); ic != nil {
				ic.IconImgID = 1
				ic.IconFrame = e.Item.IconIdx
			}
			if nm := renderer.FindNodeByEvent(hdr, 918); nm != nil {
				nm.Text = e.Item.Name + " (再点购买)"
			}
			if pr := renderer.FindNodeByEvent(hdr, 961); pr != nil {
				pr.Text = fmt.Sprintf("%d", e.UnitPrice)
			}
			if ci := renderer.FindNodeByEvent(hdr, 962); ci != nil {
				ci.IconFrame = currencyFrame(e.Currency)
			}
		}
		lu.SetText(907, formatCompactNum(ch.Gold))
		lu.SetText(908, formatCompactNum(ch.Silver))
		lu.SetText(909, formatCompactNum(ch.Coins))
		lu.Layout()
		w.liveUI = lu
		return
	}

	// 42.ui 药品商店!
	lu := w.loadOfficialUI(42, false)
	if lu == nil {
		return
	}
	list := shopCatalogs[0]
	if w.overlaySel >= len(list) {
		w.overlaySel = 0
	}
	if tabs := lu.Find(240); tabs != nil {
		for i, c := range tabs.Children {
			c.Focused = (i == 0)
		}
	}
	if win := lu.Find(4212); win != nil {
		for i, card := range win.Children {
			if i >= len(list) {
				card.Visible = false
				continue
			}
			e := list[i]
			card.Visible = true
			card.Focused = (i == w.overlaySel)
			card.Tag = "shop_card"
			card.TagIdx = i
			card.Clickable = true
			if ic := renderer.FindNodeByEvent(card, 4219); ic != nil {
				ic.IconImgID = 1
				ic.IconFrame = e.Item.IconIdx
				ic.Focused = (i == w.overlaySel)
			}
			if nm := renderer.FindNodeByEvent(card, 4218); nm != nil {
				nm.Text = e.Item.Name
			}
			if pr := renderer.FindNodeByEvent(card, 4217); pr != nil {
				pr.Text = fmt.Sprintf("%d", e.UnitPrice)
			}
			if ci := renderer.FindNodeByEvent(card, 4224); ci != nil {
				ci.IconFrame = currencyFrame(e.Currency)
			}
		}
	}
	if w.overlaySel < len(list) {
		e := list[w.overlaySel]
		if ic := lu.Find(4207); ic != nil {
			ic.IconImgID = 1
			ic.IconFrame = e.Item.IconIdx
		}
		lu.SetText(4209, e.Item.Name)
		lu.SetText(4206, fmt.Sprintf("%d", e.UnitPrice))
	}
	lu.SetText(907, formatCompactNum(ch.Gold))
	lu.SetText(908, formatCompactNum(ch.Silver))
	lu.SetText(909, formatCompactNum(ch.Coins))
	lu.Layout()
	w.liveUI = lu
}

func currencyFrame(c string) int {
	switch c {
	case "gold":
		return 0
	case "silver":
		return 1
	default:
		return 2
	}
}

// =========================================================================
// 10. OFFICIAL ACHIEVE (91.ui), MAIL (44.ui), CHAT (64.ui), DAILY (314.ui / 184.ui / 167.ui), SYSTEM (87.ui), NPC (46.ui)
// =========================================================================
func (w *WorldScene) buildOfficialAchieveUI(ch *server.Character) {
	lu := w.loadOfficialUI(91, false)
	if lu == nil {
		return
	}
	// Populate official achievement rows using 91.ui LIB[1]
	achs := []struct{ id, title string }{
		{"ach_first", "初入世界 (+5000黄金) — 点击领奖"},
		{"ach_lv10", "崭露头角 Lv.10 (+1万黄金)"},
		{"ach_rich", "富甲一方 10万金 (+2万黄金)"},
		{"ach_power", "战力破万 (+3万黄金)"},
		{"ach_max", "满级传说 Lv.97 (+10万黄金)"},
	}
	for i, a := range achs {
		row := lu.CloneLib(1)
		if row == nil {
			continue
		}
		row.VmData[2] = 8
		row.VmData[3] = int32(46 + i*72)
		row.NoLayout = true
		lbl := a.title
		if ch.ClaimedAchieves != nil && ch.ClaimedAchieves[a.id] {
			lbl += " [已领取]"
		}
		row.Text = lbl
		row.Tag = "ach_claim"
		row.TagIdx = i
		row.Clickable = true
		lu.Root.Children = append(lu.Root.Children, row)
	}
	lu.Layout()
	w.liveUI = lu
}

func (w *WorldScene) buildOfficialMailUI(ch *server.Character) {
	lu := w.loadOfficialUI(44, false)
	if lu == nil {
		return
	}
	if p16 := lu.Find(16); p16 != nil {
		p16.Visible = false
	}
	if p9 := lu.Find(9); p9 != nil {
		p9.Visible = false
	}
	if win := lu.Find(2); win != nil {
		for i, row := range win.Children {
			if i >= len(systemMails) {
				row.Visible = false
				continue
			}
			m := systemMails[i]
			row.Visible = true
			row.Tag = "mail_claim"
			row.TagIdx = i
			row.Clickable = true
			claimed := ch.ClaimedMails != nil && ch.ClaimedMails[m.ID]
			if l6 := renderer.FindNodeByEvent(row, 6); l6 != nil {
				l6.Text = m.Title
			}
			if l7 := renderer.FindNodeByEvent(row, 7); l7 != nil {
				if claimed {
					l7.Text = "已领取"
				} else {
					l7.Text = "领附件"
				}
			}
		}
	}
	lu.Layout()
	w.liveUI = lu
}

func (w *WorldScene) buildOfficialChatUI(ch *server.Character) {
	lu := w.loadOfficialUI(64, false)
	if lu == nil {
		return
	}
	chNames := []string{"全部", "系统", "世界", "当前"}
	if tabs := lu.Find(5); tabs != nil {
		for i, c := range tabs.Children {
			c.Focused = (i == w.overlayTab)
			c.Tag = "chat_tab"
			c.TagIdx = i
			c.Clickable = true
		}
	}
	if win := lu.Find(1); win != nil {
		win.Children = nil
		msgs := w.srv.ChatMessages(chNames[w.overlayTab%len(chNames)])
		start := max(0, len(msgs)-10)
		for _, m := range msgs[start:] {
			row := lu.CloneLib(0)
			if row == nil {
				continue
			}
			row.Text = fmt.Sprintf("[%s]%s: %s", m.Channel, m.Sender, m.Text)
			win.Children = append(win.Children, row)
		}
	}
	if inp := lu.Find(4); inp != nil {
		inp.Tag = "chat_quick_send"
		inp.Clickable = true
	}
	lu.Layout()
	w.liveUI = lu
}

func (w *WorldScene) buildOfficialActivityUI(ch *server.Character) {
	switch w.overlayTab {
	case 1:
		w.liveUI = w.loadOfficialUI(184, false) // 消费返利
	case 2:
		w.liveUI = w.loadOfficialUI(167, false) // 累积充值/签到
	default:
		lu := w.loadOfficialUI(314, false) // 日常活动 (314.ui!)
		if lu == nil {
			return
		}
		if tabs := lu.Find(31401); tabs != nil {
			for i, c := range tabs.Children {
				if c.VmData[19] != 998 {
					c.Focused = (i == 0)
				}
			}
		}
		if win := lu.Find(31409); win != nil {
			win.Children = nil
			tasks := w.srv.Content().DailyTasks
			for i := 0; i < min(5, len(tasks)); i++ {
				card := lu.CloneLib(0)
				if card == nil {
					continue
				}
				card.Tag = "quest_daily_go"
				card.TagIdx = i
				card.Clickable = true
				if gi := renderer.FindNodeByEvent(card, 31415); gi != nil {
					gi.Sprite = w.petSpr
					gi.SpriteOffY = -4
				}
				if nm := renderer.FindNodeByEvent(card, 31418); nm != nil {
					nm.Text = "《" + tasks[i].Name + "》"
				}
				if prog := renderer.FindNodeByEvent(card, 31419); prog != nil {
					prog.Text = w.srv.Content().MapDisplayName(tasks[i].MapID)
				}
				if cnt := renderer.FindNodeByEvent(card, 31421); cnt != nil {
					cnt.Text = fmt.Sprintf("0/%d", max(1, tasks[i].FrequencyMax))
				}
				if lv := renderer.FindNodeByEvent(card, 31423); lv != nil {
					lv.Text = fmt.Sprintf("%d级", max(1, tasks[i].ProposalLevel))
				}
				if stamp := renderer.FindNodeByEvent(card, 31430); stamp != nil {
					stamp.Visible = false
				}
				if btn := renderer.FindNodeByEvent(card, 31426); btn != nil {
					// 31426 already uses official painted "参加>" button graphic!
					btn.Text = ""
					btn.Tag = "quest_daily_go"
					btn.TagIdx = i
					btn.Clickable = true
				}
				win.Children = append(win.Children, card)
			}
		}
		lu.Layout()
		w.liveUI = lu
	}
}

func (w *WorldScene) buildOfficialSystemUI(ch *server.Character) {
	lu := w.loadOfficialUI(87, false)
	if lu == nil {
		return
	}
	gridLbl := "碰撞格: 关"
	if w.mapRender.ShowGrid {
		gridLbl = "碰撞格: 开"
	}
	fpsLbl := "性能显示: 关"
	if w.showPerfHUD {
		fpsLbl = "性能显示: 开"
	}
	entries := []string{
		gridLbl,
		fpsLbl,
		"保存单机存档",
		"GM 控制台",
		"Phase1调试器",
		"切换角色",
	}
	if win := lu.Find(8702); win != nil {
		win.Children = nil
		for i, lbl := range entries {
			btn := lu.CloneLib(0)
			if btn == nil {
				continue
			}
			btn.Text = lbl
			btn.Tag = "sys_btn"
			btn.TagIdx = i
			btn.Clickable = true
			win.Children = append(win.Children, btn)
		}
	}
	lu.Layout()
	w.liveUI = lu
}

func (w *WorldScene) buildOfficialNPCUI(ch *server.Character) {
	if w.activeDlg == nil {
		w.closeOverlay()
		return
	}
	lu := w.loadOfficialUI(46, false)
	if lu == nil {
		return
	}
	// Center 46.ui root cleanly at x=27, y=70 (46.ui uses centered negative coords relative to root)
	lu.Root.VmData[2] = 158
	lu.Root.VmData[3] = 38
	lu.SetText(1, w.activeDlg.Title)
	lu.SetText(5, w.activeDlg.Body)
	if gi := lu.Find(2); gi != nil {
		gi.Sprite = w.getSprite(w.activeDlg.NPC.Icon1)
	}
	if rew := lu.Find(7); rew != nil {
		rew.Visible = false
	}
	if cw := lu.Find(6); cw != nil {
		cw.Children = nil
		addChoice := func(label, tag string, idx int) {
			btn := lu.CloneLib(0)
			if btn == nil {
				return
			}
			btn.Text = label
			btn.Tag = tag
			btn.TagIdx = idx
			btn.Clickable = true
			cw.Children = append(cw.Children, btn)
		}
		for i, j := range w.activeDlg.Jumps {
			lbl := j.Label
			if lbl == "" {
				lbl = "前往 " + w.srv.Content().MapDisplayName(j.Ref)
			}
			addChoice(lbl, "npc_jump", i)
		}
		for i, s := range w.activeDlg.Shops {
			lbl := s.Label
			if lbl == "" {
				lbl = fmt.Sprintf("打开商店 #%d", s.Ref)
			}
			addChoice(lbl, "npc_shop", i)
		}
		addChoice("离开", "npc_close", 0)
	}
	lu.Layout()
	w.liveUI = lu
}

// =========================================================================
// UNIFIED TAP HANDLER FOR OFFICIAL LiveUI + WORLD MAP + GM
// =========================================================================
func (w *WorldScene) handleOverlayTap(tx, ty int) {
	// 0. Topmost secondary popup modal (14.ui confirm / 15.ui rich detail / 16.ui choice menu)
	if w.handleTopPopupTap(tx, ty) {
		return
	}

	// 1. Sub-UI modal on top (e.g. 109.ui sub-map list over WorldMap)
	if w.subUI != nil {
		if hit := w.subUI.HitTest(tx, ty); hit != nil {
			if hit.VmData[19] == 998 {
				w.subUI = nil
				w.mapRegionIdx = -1
				return
			}
			if hit.Tag == "wm_jump" && w.mapRegionIdx >= 0 && w.mapRegionIdx < len(w.srv.Content().WorldMaps) {
				reg := w.srv.Content().WorldMaps[w.mapRegionIdx]
				if hit.TagIdx >= 0 && hit.TagIdx < len(reg.Entries) {
					ent := reg.Entries[hit.TagIdx]
					desc := ent.Desc
					if desc == "" {
						desc = fmt.Sprintf("/c00FF00准备前往 %s/p", ent.Name)
					}
					// Exact WorldMap.java:347-359 flow: open 15.ui rich-color map description + 传送/返回!
					w.pushDetailWindow(ent.Name, desc, []string{"传送进入", "返回"}, []func(){
						func() {
							if ent.RealMapID > 0 && w.srv.Teleport(ent.RealMapID, 0, 0) == nil {
								w.closeOverlay()
								w.SyncFromServer()
							}
						},
						nil,
					})
				}
				return
			}
		}
		return
	}

	// 2. World Map continent tap (wm.png + 110.ui return arrow)
	if w.overlay == overlayMap {
		if w.liveUI != nil {
			if hit := w.liveUI.HitTest(tx, ty); hit != nil && hit.VmData[19] == 998 {
				w.closeOverlay()
				return
			}
		}
		// Check top-right return arrow fallback area & all 14 continent pins on wm.png (y shifted by officialUIOffY)
		if tx >= 265 && ty <= 54 {
			w.closeOverlay()
			return
		}
		bestIdx := -1
		bestDist := 42
		for i, reg := range w.srv.Content().WorldMaps {
			px := reg.X
			py := reg.Y + officialUIOffY
			dx := tx - px
			if dx < 0 {
				dx = -dx
			}
			dy := ty - py
			if dy < 0 {
				dy = -dy
			}
			if dx+dy < bestDist {
				bestDist = dx + dy
				bestIdx = i
			}
		}
		if bestIdx >= 0 {
			w.mapRegionIdx = bestIdx
			w.buildWorldMapSubList(w.srv.Content().WorldMaps[bestIdx])
		}
		return
	}

	// 3. Official LiveUI hit-testing
	if w.liveUI != nil {
		if hit := w.liveUI.HitTest(tx, ty); hit != nil {
			ev := hit.VmData[19]
			if ev == 998 {
				w.closeOverlay()
				return
			}
			w.dispatchLiveUIEvent(hit, ev)
			return
		}
		// Top-right close fallback
		if tx >= 274 && ty >= officialUIOffY && ty <= officialUIOffY+40 {
			w.closeOverlay()
			return
		}
		return
	}

	// 4. GM Panel buttons
	for _, b := range w.overlayBtns {
		if b.hit(tx, ty) {
			b.onTap()
			return
		}
	}
}

func (w *WorldScene) dispatchLiveUIEvent(hit *renderer.UINode, ev int32) {
	ch := w.srv.ActiveCharacter()
	if ch == nil {
		return
	}
	switch hit.Tag {
	case "bag_page_tab":
		w.overlayTab = hit.TagIdx
		w.bagSelIdx = 0
		w.rebuildOverlayBtns()
	case "bag_slot":
		w.bagSelIdx = hit.TagIdx
		w.rebuildOverlayBtns()
		realIdx := w.overlayTab*30 + hit.TagIdx
		if realIdx >= 0 && realIdx < len(ch.Inventory) {
			it := ch.Inventory[realIdx]
			useLbl := "使用"
			if it.Kind == "equip" {
				useLbl = "装备"
			}
			// Exact official 16.ui choice menu -> 15.ui rich detail / 14.ui discard confirm!
			w.pushChoiceMenu(
				[]string{useLbl, "查看详情", "丢弃", "取消"},
				[]func(){
					func() {
						if w.srv.UseBagItem(realIdx) {
							w.SyncFromServer()
						}
						w.rebuildOverlayBtns()
					},
					func() {
						desc := it.Desc
						if desc == "" {
							desc = "官方世界OL道具"
						}
						rich := fmt.Sprintf("/cFFD860%s/p  (数量: /c00FF00x%d/p)\n\n%s", it.Name, it.Count, desc)
						w.pushDetailWindow("物品详情", rich, []string{useLbl, "关闭"}, []func(){
							func() {
								if w.srv.UseBagItem(realIdx) {
									w.SyncFromServer()
								}
								w.rebuildOverlayBtns()
							},
							nil,
						})
					},
					func() {
						w.pushConfirmDialog("丢弃确认", fmt.Sprintf("确定要丢弃 /cFFFF00%s x%d/p 吗？", it.Name, it.Count), func() {
							w.srv.DiscardBagItem(realIdx)
							w.rebuildOverlayBtns()
						})
					},
					nil,
				},
			)
		}
	case "char_tab":
		w.overlayTab = hit.TagIdx
		w.rebuildOverlayBtns()
	case "char_add_str":
		w.srv.AllocateAttr("str")
		w.rebuildOverlayBtns()
	case "char_add_con":
		w.srv.AllocateAttr("con")
		w.rebuildOverlayBtns()
	case "char_add_agi":
		w.srv.AllocateAttr("agi")
		w.rebuildOverlayBtns()
	case "char_add_int":
		w.srv.AllocateAttr("int")
		w.rebuildOverlayBtns()
	case "quest_tab":
		w.overlayTab = hit.TagIdx
		w.rebuildOverlayBtns()
	case "quest_main_go":
		targets := [][3]int{{14, 20, 12}, {5, 16, 15}, {1, 19, 15}, {960, 25, 20}, {818, 20, 15}}
		if hit.TagIdx >= 0 && hit.TagIdx < len(targets) {
			t := targets[hit.TagIdx]
			w.closeOverlay()
			if ch.MapID != t[0] {
				_ = w.srv.Teleport(t[0], t[1], t[2])
				w.SyncFromServer()
			} else {
				w.walkToGrid(t[1], t[2])
			}
		}
	case "quest_daily_go":
		tasks := w.srv.Content().DailyTasks
		if hit.TagIdx >= 0 && hit.TagIdx < len(tasks) {
			t := tasks[hit.TagIdx]
			w.closeOverlay()
			if w.srv.Teleport(t.MapID, t.PX, t.PY) == nil {
				w.SyncFromServer()
			}
		}
	case "pet_tab":
		w.overlayTab = hit.TagIdx
		w.rebuildOverlayBtns()
	case "pet_btn":
		switch hit.TagIdx {
		case 0: // 宠物列表 -> cycle pet preset
			nextIdx := 0
			for i, p := range petPresets {
				if p.SprID == ch.PetSprID {
					nextIdx = (i + 1) % len(petPresets)
					break
				}
			}
			p := petPresets[nextIdx]
			w.srv.SwitchPetSprite(p.SprID, p.Name)
			w.petSpr = w.getSprite(p.SprID)
		case 1:
			w.srv.TogglePet()
		case 3:
			w.srv.FeedPet()
		}
		w.rebuildOverlayBtns()
	case "around_tab":
		w.overlayTab = hit.TagIdx
		w.pageIdx = 0
		w.rebuildOverlayBtns()
	case "around_walk":
		if w.overlayTab == 0 {
			idx := 0
			for _, n := range w.srv.CurrentMapNPCs() {
				if n.Icon1 == 0 && n.Name == "" && n.Topic == "" {
					continue
				}
				if idx == hit.TagIdx {
					w.closeOverlay()
					w.walkToGrid(n.X, n.Y)
					w.pendingNPC = n.ID
					return
				}
				idx++
			}
		} else {
			ais := w.srv.LiveAIPlayers()
			if hit.TagIdx >= 0 && hit.TagIdx < len(ais) {
				ai := ais[hit.TagIdx]
				w.closeOverlay()
				w.walkToGrid(int(ai.PX)/assets.MapTileSize, int(ai.PY)/assets.MapTileSize)
			}
		}
	case "country_tab":
		w.overlayTab = hit.TagIdx
		w.rebuildOverlayBtns()
	case "country_salary":
		w.srv.GMAddCurrency(0, 0, 3000)
	case "social_tab":
		w.overlayTab = hit.TagIdx
		w.rebuildOverlayBtns()
	case "social_add":
		ais := w.srv.LiveAIPlayers()
		if hit.TagIdx >= 0 && hit.TagIdx < len(ais) {
			w.srv.SendChat("系统", fmt.Sprintf("已添加 [%s] 为好友", ais[hit.TagIdx].Name))
		}
	case "shop_card":
		cat := 0
		if w.overlayTab == 1 {
			cat = 1
		}
		list := shopCatalogs[cat]
		if hit.TagIdx >= 0 && hit.TagIdx < len(list) {
			if w.overlaySel == hit.TagIdx {
				e := list[hit.TagIdx]
				w.srv.BuyShopItem(e.Item, 1, e.Currency, e.UnitPrice)
			} else {
				w.overlaySel = hit.TagIdx
			}
			w.rebuildOverlayBtns()
		}
	case "ach_claim":
		achs := []struct {
			id   string
			gold int64
			exp  int64
		}{
			{"ach_first", 5000, 3000}, {"ach_lv10", 10000, 15000},
			{"ach_rich", 20000, 10000}, {"ach_power", 30000, 30000}, {"ach_max", 100000, 0},
		}
		if hit.TagIdx >= 0 && hit.TagIdx < len(achs) {
			a := achs[hit.TagIdx]
			w.srv.ClaimAchievement(a.id, a.gold, a.exp)
			w.rebuildOverlayBtns()
		}
	case "mail_claim":
		if hit.TagIdx >= 0 && hit.TagIdx < len(systemMails) {
			m := systemMails[hit.TagIdx]
			w.srv.ClaimMail(m.ID, m.Gold, m.Bonus)
			w.rebuildOverlayBtns()
		}
	case "chat_tab":
		w.overlayTab = hit.TagIdx
		w.rebuildOverlayBtns()
	case "chat_quick_send":
		w.srv.SendChat("世界", "世界OL 60FPS 原生单机版真丝滑！")
		w.rebuildOverlayBtns()
	case "sys_btn":
		switch hit.TagIdx {
		case 0:
			w.mapRender.ShowGrid = !w.mapRender.ShowGrid
			w.rebuildOverlayBtns()
		case 1:
			w.showPerfHUD = !w.showPerfHUD
			w.rebuildOverlayBtns()
		case 2:
			w.srv.SaveNow()
			w.srv.SendChat("系统", "单机存档已保存")
		case 3:
			w.openOverlay(overlayGM)
		case 4:
			w.closeOverlay()
			if w.onOpenDebug != nil {
				w.onOpenDebug()
			}
		case 5:
			w.srv.SaveNow()
			w.closeOverlay()
			if w.onBackLogin != nil {
				w.onBackLogin()
			}
		}
	case "npc_jump":
		if w.activeDlg != nil && hit.TagIdx >= 0 && hit.TagIdx < len(w.activeDlg.Jumps) {
			j := w.activeDlg.Jumps[hit.TagIdx]
			if w.srv.Teleport(j.Ref, j.GX, j.GY) == nil {
				w.closeOverlay()
				w.SyncFromServer()
			}
		}
	case "npc_shop":
		w.activeDlg = nil
		w.openOverlayTab(overlayShop, 0)
	case "npc_close":
		w.closeOverlay()
	default:
		// Native .ui event codes (整理=238, 全部领取=15, 上一页=902, 下一页=903, 确定=44)
		switch ev {
		case 238: // 2.ui 整理
			w.srv.SortBag()
			w.rebuildOverlayBtns()
		case 15: // 44.ui 全部领取邮件
			for _, m := range systemMails {
				w.srv.ClaimMail(m.ID, m.Gold, m.Bonus)
			}
			w.rebuildOverlayBtns()
		case 902: // 上一页
			if w.pageIdx > 0 {
				w.pageIdx--
				w.rebuildOverlayBtns()
			}
		case 903: // 下一页
			w.pageIdx++
			w.rebuildOverlayBtns()
		case 44: // 3.ui 确定
			w.srv.SaveNow()
		case 4208, 4210, 4211: // 42.ui 买99个 / 买30个 / 买1个
			qty := 1
			if ev == 4208 {
				qty = 99
			} else if ev == 4210 {
				qty = 30
			}
			list := shopCatalogs[0]
			if w.overlaySel >= 0 && w.overlaySel < len(list) {
				e := list[w.overlaySel]
				w.srv.BuyShopItem(e.Item, qty, e.Currency, e.UnitPrice)
				w.rebuildOverlayBtns()
			}
		}
	}
}

// =========================================================================
// RENDERING OFFICIAL LiveUI & WORLD MAP
// =========================================================================
func (w *WorldScene) drawActiveOverlay(screen *ebiten.Image, ch *server.Character) {
	if w.overlay == overlayNone {
		return
	}

	// 1. Official Full-Screen World Map (common/wm.png + 110.ui + 14 official region pins + optional 109.ui sub-list!)
	if w.overlay == overlayMap {
		vector.DrawFilledRect(screen, 0, 0, LogicalWidth, LogicalHeight, color.RGBA{0, 0, 0, 255}, false)
		if w.wmImg == nil {
			if goImg, err := w.res.Loader().LoadPNG("common/wm.png"); err == nil && goImg != nil {
				w.wmImg = ebiten.NewImageFromImage(goImg)
			}
		}
		if w.wmImg != nil {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(0, float64(officialUIOffY))
			op.Filter = ebiten.FilterNearest
			screen.DrawImage(w.wmImg, op)
		}
		// Draw exact WorldMap.java yellow dots (0xFFC800) + animated orange '!' markers (common/11.png frame 2)!
		bob := 0.0
		if (w.wmTick/20)%2 == 1 {
			bob = 2.0
		}
		for _, reg := range w.srv.Content().WorldMaps {
			px := float32(reg.X)
			py := float32(reg.Y + officialUIOffY)
			vector.DrawFilledCircle(screen, px, py, 4.2, color.RGBA{255, 200, 0, 255}, false)
			vector.StrokeCircle(screen, px, py, 4.2, 1, color.RGBA{90, 50, 0, 220}, false)
			if reg.HasSign {
				w.atlas.DrawFrame(screen, 11, 2, float64(px), float64(py)-6-bob, assets.TransNone, 33)
			}
		}
		if w.liveUI != nil {
			w.liveUI.Draw(screen)
		}
		if w.subUI != nil {
			vector.DrawFilledRect(screen, 0, 0, LogicalWidth, LogicalHeight, color.RGBA{0, 0, 0, 120}, false)
			w.subUI.Draw(screen)
		}
		return
	}

	// 2. Official Full-Screen .ui Screen (2.ui, 3.ui, 37.ui, 42.ui, 44.ui, 46.ui, 52.ui, 60.ui, 64.ui, 73.ui, 79.ui, 87.ui, 91.ui, 167.ui, 184.ui, 201.ui, 314.ui)
	if w.liveUI != nil {
		if w.overlay == overlayNPC {
			vector.DrawFilledRect(screen, 0, 0, LogicalWidth, LogicalHeight, color.RGBA{0, 0, 0, 125}, false)
		} else {
			vector.DrawFilledRect(screen, 0, 0, LogicalWidth, LogicalHeight, color.RGBA{12, 14, 22, 255}, false)
		}
		w.liveUI.Draw(screen)
		return
	}

	// 3. GM Console
	fb := renderer.GetFontBook()
	vector.DrawFilledRect(screen, 0, 0, LogicalWidth, LogicalHeight, color.RGBA{0, 0, 0, 125}, false)
	if w.overlay == overlayGM {
		r := w.srv.Rules()
		drawGoldPanel(screen, w.atlas, 14, 72, LogicalWidth-28, 398, "GM 控制台 · 二开热配置")
		fb.Draw(screen, fmt.Sprintf("规则: 经验 %.1fx | 掉率 %.1fx | 上限 Lv.%d", r.ExpMultiplier, r.DropMultiplier, r.LevelCap), 26, 110, 10, color.RGBA{150, 245, 185, 255})
		fb.Draw(screen, "实时切换 mods/rules.json 经验倍率:", 26, 208, 11, color.RGBA{255, 224, 130, 255})
		if w.gmURL != "" {
			fb.Draw(screen, "网页GM: "+w.gmURL, 26, 390, 10, color.RGBA{135, 215, 255, 245})
			fb.Draw(screen, "(浏览器 / iOS内嵌GM页实时同步)", 26, 408, 10, color.RGBA{175, 190, 215, 220})
		}
		w.drawCurrencyRow(screen, 24, 434, ch)
	}
	for _, b := range w.overlayBtns {
		drawGameButton(screen, w.atlas, b)
	}
}
