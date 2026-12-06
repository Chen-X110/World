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
		w.buildPetProgression(ch)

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

// Official GIcon.COLOR_ITEM_SET 7-color table (GIcon.java:12)
var officialItemSetColors = []int32{7660543, 16759296, 8257324, 12803839, 16731469, 16772656, 2980768}

func (w *WorldScene) activeBagQueue() *[]int {
	switch w.bagTopTab {
	case 1:
		return &w.bagStallQueue
	case 2:
		return &w.bagDecomposeQueue
	case 3:
		return &w.bagEnchantQueue
	default:
		return nil
	}
}

func sanitizeQueue(q *[]int, maxLen int) {
	if q == nil {
		return
	}
	out := (*q)[:0]
	seen := make(map[int]bool, len(*q))
	for _, idx := range *q {
		if idx >= 0 && idx < maxLen && !seen[idx] {
			seen[idx] = true
			out = append(out, idx)
		}
	}
	*q = out
}

func queueContains(q []int, idx int) bool {
	for _, v := range q {
		if v == idx {
			return true
		}
	}
	return false
}

func toggleQueueIndex(q *[]int, idx int) bool {
	if q == nil {
		return false
	}
	for i, v := range *q {
		if v == idx {
			*q = append((*q)[:i], (*q)[i+1:]...)
			return false
		}
	}
	if len(*q) >= 27 {
		return false
	}
	*q = append(*q, idx)
	return true
}

func (w *WorldScene) equippedCompareForItem(ch *server.Character, it server.BagItem) (*server.BagItem, *server.ItemDef) {
	if ch == nil || ch.Equipped == nil || !server.IsEquippableType(it.Type) {
		return nil, nil
	}
	slots := server.EquipSlotsForType(it.Type)
	for _, s := range slots {
		if eq, ok := ch.Equipped[s]; ok {
			cp := eq
			return &cp, w.srv.Content().GetItemDef(cp.ID)
		}
	}
	return nil, nil
}

// =========================================================================
// 2. OFFICIAL BAG + EQUIPMENT SCREEN (2.ui + 67.ui — 1:1 with UIHandler.java:12103-12360!)
// =========================================================================
func (w *WorldScene) buildOfficialBagUI(ch *server.Character) {
	w.rebuildPlayerPaperDoll(ch)
	sanitizeQueue(&w.bagStallQueue, len(ch.Inventory))
	sanitizeQueue(&w.bagDecomposeQueue, len(ch.Inventory))
	sanitizeQueue(&w.bagEnchantQueue, len(ch.Inventory))
	if w.bagStoragePage < 1 || w.bagStoragePage > 9 {
		w.bagStoragePage = 1
	}

	lu := w.loadOfficialUI(2, false)
	if lu == nil {
		return
	}
	// Hide alternate panel (ev=42) when showing equipment arc (ev=30)
	if p42 := lu.Find(42); p42 != nil {
		p42.Visible = false
	}
	// Top tabs: 装备(0) / 摆摊(1) / 分解(2) / 附魔(3) (ev=240) with official +3px focus sink (UIHandler.java:12136)
	if topTabs := lu.Find(240); topTabs != nil {
		for i, c := range topTabs.Children {
			c.Focused = (i == w.bagTopTab)
			c.FocusOffY = 3
			c.Tag = "bag_top_tab"
			c.TagIdx = i
			c.Clickable = true
		}
	}
	// Middle bag page tabs: 背包1 / 背包2 (ev=32)
	if bagTabs := lu.Find(32); bagTabs != nil {
		for i, c := range bagTabs.Children {
			c.Focused = (!w.bagInStorage && i == w.overlayTab)
			c.Tag = "bag_page_tab"
			c.TagIdx = i
			c.Clickable = true
		}
	}
	// 移动仓库 dropdown button (ev=11371 / 11372 — MoveWarehouse.java:38: 移动仓库1..9!)
	for _, evID := range []int32{11371, 11372} {
		if mw := lu.Find(evID); mw != nil {
			mw.Tag = "bag_storage_menu"
			mw.Clickable = true
			mw.Focused = w.bagInStorage
			if evID == 11372 {
				if w.bagInStorage {
					mw.Text = fmt.Sprintf("移动仓库%d", w.bagStoragePage)
				} else {
					mw.Text = "移动仓库"
				}
			}
		}
	}
	// 查询 button (ev=11316 — EVENT_ALL_MENU_SHOW_STAR: toggles star/gem badges on icons!)
	if qBtn := lu.Find(11316); qBtn != nil {
		qBtn.Tag = "bag_toggle_inspect"
		qBtn.Clickable = true
		if w.bagInspect {
			qBtn.Text = "关闭"
		} else {
			qBtn.Text = "查询"
		}
	}

	// Compute active item-set highlight colors (UIHandler.java:12289-12300)
	setCounts := make(map[int]int)
	for _, eq := range ch.Equipped {
		if def := w.srv.Content().GetItemDef(eq.ID); def != nil && def.ItemSet > 0 {
			setCounts[def.ItemSet]++
		}
	}
	setColorMap := make(map[int]int32)
	colorIdx := 0
	for setID, cnt := range setCounts {
		if cnt >= 2 {
			setColorMap[setID] = officialItemSetColors[colorIdx%len(officialItemSetColors)]
			colorIdx++
		}
	}

	// Upper panel: ev=30 (装备 paper-doll + 18 slots) vs official 67.ui ev=39 (摆摊/分解/附魔)
	eqWin := lu.Find(30)
	if w.bagTopTab == 0 {
		if eqWin != nil {
			eqWin.Visible = true
			if gi := lu.Find(33); gi != nil {
				gi.Sprite = w.playerSpr
				if _, mounted := ch.Equipped[15]; mounted {
					gi.SpriteOffY = -58 // lift mounted paper-doll cleanly above 手/鞋/裤 slots
				} else {
					gi.SpriteOffY = -48
				}
			}
			for _, c := range eqWin.Children {
				if c.Type == assets.WidgetGIcon {
					slotPos := int(c.VmData[19])
					c.Tag = "equip_slot"
					c.TagIdx = slotPos
					c.Clickable = true
					if eq, ok := ch.Equipped[slotPos]; ok {
						c.IconImgID = 1
						c.IconFrame = eq.IconIdx
						if c.IconFrame <= 0 {
							c.IconFrame = server.DefaultIconForItem(eq)
						}
						c.IconGrade = eq.Grade
						if def := w.srv.Content().GetItemDef(eq.ID); def != nil && def.ItemSet > 0 {
							c.IconSetColor = setColorMap[def.ItemSet]
						}
						if w.bagInspect {
							c.IconStar = eq.Star
							c.IconGem = eq.GemCount
						}
					} else {
						c.IconImgID = 1
						c.IconFrame = -1
						c.IconGrade = -1
					}
				}
			}
		}
	} else {
		if eqWin != nil {
			eqWin.Visible = false
		}
		// Load official 67.ui upper panel (ev=39) matching UIHandler.java:12119-12253!
		if aux, err := renderer.NewLiveUI(w.res, w.atlas, 67, LogicalWidth, 480); err == nil {
			if p39 := aux.Find(39); p39 != nil {
				p39.NoLayout = true
				p39.VmData[2] = 0
				p39.VmData[3] = 36
				if p39.VmData[4] <= 0 {
					p39.VmData[4] = LogicalWidth
				}
				if p39.VmData[5] <= 0 {
					p39.VmData[5] = 196
				}
				// Official 普通摆摊 / 附魔摆摊 dropdown (EVENT_ALL_ENCHANT_SELL = 11356/11357, UIHandler.java:12237)
				if pSell := renderer.FindNodeByEvent(p39, 11356); pSell != nil {
					pSell.Visible = (w.bagTopTab == 1)
					pSell.Tag = "bag_stall_type"
					pSell.Clickable = true
					if lbl := renderer.FindNodeByEvent(pSell, 11357); lbl != nil {
						if w.bagShopType == 1 {
							lbl.Text = "附魔摆摊"
						} else {
							lbl.Text = "普通摆摊"
						}
						lbl.Tag = "bag_stall_type"
						lbl.Clickable = true
					}
				}
				if btn43 := renderer.FindNodeByEvent(p39, 43); btn43 != nil {
					switch w.bagTopTab {
					case 1:
						if ch.ShopMode {
							btn43.Text = "收摊"
						} else {
							btn43.Text = "开始摆摊"
						}
					case 2:
						btn43.Text = "分解"
					case 3:
						btn43.Text = "附魔"
					}
					btn43.Tag = "bag_aux_action"
					btn43.TagIdx = w.bagTopTab
					btn43.Clickable = true
				}
				// Populate 67.ui upper queue slots (ev=41) strictly from active queue (UIHandler.java:12167-12187)!
				if slotWin := renderer.FindNodeByEvent(p39, 41); slotWin != nil {
					qPtr := w.activeBagQueue()
					var q []int
					if qPtr != nil {
						q = *qPtr
					}
					for i, sl := range slotWin.Children {
						if i < len(q) && q[i] < len(ch.Inventory) {
							it := ch.Inventory[q[i]]
							sl.IconImgID = 1
							sl.IconFrame = it.IconIdx
							sl.IconGrade = it.Grade
							if it.Count > 1 {
								sl.NumText = fmt.Sprintf("%d", it.Count)
							} else {
								sl.NumText = ""
							}
							if w.bagInspect {
								sl.IconStar = it.Star
								sl.IconGem = it.GemCount
							}
							sl.Tag = "bag_aux_slot"
							sl.TagIdx = q[i]
							sl.Clickable = true
						} else {
							sl.IconImgID = 1
							sl.IconFrame = -1
							sl.IconGrade = -1
							sl.NumText = ""
							sl.Tag = ""
							sl.Clickable = false
						}
					}
				}
				lu.Root.Children = append(lu.Root.Children, p39)
			}
		}
	}

	// Populate exact 4x8 = 30 tight official bag slots (GWindow ev=34): 背包1/2 or 移动仓库1..9!
	items := ch.Inventory
	baseIdx := w.overlayTab * 30
	selItemName := ""
	if w.bagInStorage {
		items = ch.StoragePages[w.bagStoragePage]
		baseIdx = 0
		if len(items) == 0 {
			selItemName = fmt.Sprintf("移动仓库%d (空)", w.bagStoragePage)
		}
	}

	var activeQ []int
	if qPtr := w.activeBagQueue(); qPtr != nil && !w.bagInStorage {
		activeQ = *qPtr
	}

	if bagWin := lu.Find(34); bagWin != nil {
		for i, slot := range bagWin.Children {
			slot.Tag = "bag_slot"
			slot.TagIdx = i
			slot.Clickable = true
			slot.Focused = (i == w.bagSelIdx)
			realIdx := baseIdx + i
			if realIdx >= 0 && realIdx < len(items) {
				it := items[realIdx]
				slot.IconImgID = 1
				slot.IconFrame = it.IconIdx
				if slot.IconFrame <= 0 {
					slot.IconFrame = server.DefaultIconForItem(it)
				}
				slot.IconGrade = it.Grade
				slot.IconMask = queueContains(activeQ, realIdx)
				if w.bagInspect {
					slot.IconStar = it.Star
					slot.IconGem = it.GemCount
				}
				if it.Count > 1 {
					slot.NumText = fmt.Sprintf("%d", it.Count)
				} else {
					slot.NumText = ""
				}
				if i == w.bagSelIdx {
					// base prints the 2.ui name strip in plain white regardless of
					// item grade (verified against the live client), so no /c tag.
					if it.Count > 1 {
						selItemName = fmt.Sprintf("%s x %d", it.Name, it.Count)
					} else {
						selItemName = it.Name
					}
				}
			} else {
				slot.IconImgID = 1
				slot.IconFrame = -1
				slot.IconGrade = -1
				slot.IconMask = false
				slot.NumText = ""
			}
		}
	}
	if selItemName == "" {
		switch w.bagTopTab {
		case 1:
			selItemName = fmt.Sprintf("摆摊货架: 已上架 %d 件 (点下方物品加入)", len(w.bagStallQueue))
		case 2:
			selItemName = fmt.Sprintf("待分解装备: %d 件 (点下方装备加入)", len(w.bagDecomposeQueue))
		case 3:
			selItemName = fmt.Sprintf("待附魔装备: %d 件 (点下方装备加入)", len(w.bagEnchantQueue))
		default:
			selItemName = "点击选中物品，再次点击打开操作菜单"
		}
	}
	lu.SetText(31, selItemName) // 2.ui ev=38 slot row / ev=31 name strip
	lu.SetText(907, formatCompactNum(ch.Gold))
	lu.SetText(908, formatCompactNum(ch.Silver))
	lu.SetText(909, formatCompactNum(ch.Coins))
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
	win := lu.Find(1)
	if win == nil {
		lu.Layout()
		w.liveUI = lu
		return
	}
	win.Children = nil
	w.questRowIDs = w.questRowIDs[:0]

	// Base lays the 任务 tab out as code-drawn group bars + row templates taken
	// from 37.ui lib[0] (280x40: 列1 + 详细 button). Geometry measured off the
	// real client: bar 25 tall, row 27 tall, 4px gaps, list starts 4px inside
	// ev=1 (15,47 290x418).
	const barH, rowH, gap, listW = 25, 27, 4, 290
	curY := 4
	idx := 0

	addBar := func(title string, fill, edge, text uint32) {
		bar := lu.CloneLib(2)
		if bar == nil {
			return
		}
		bar.VmData[2], bar.VmData[3] = 0, int32(curY)
		bar.VmData[4], bar.VmData[5] = listW, barH
		bar.NoLayout = true
		fc, fa := fill&0xFFFFFF, fill&0xFF000000
		ec := edge & 0xFFFFFF
		bar.Paint = func(dst *ebiten.Image, x, y, w, h int) {
			fillRGBA := color.RGBA{uint8(fc >> 16), uint8(fc >> 8), uint8(fc), uint8(fa >> 24)}
			edgeRGBA := color.RGBA{uint8(ec >> 16), uint8(ec >> 8), uint8(ec), 255}
			vector.DrawFilledRect(dst, float32(x), float32(y), float32(w), float32(h), edgeRGBA, false)
			vector.DrawFilledRect(dst, float32(x+1), float32(y+1), float32(w-2), float32(h-2), fillRGBA, false)
			// top bevel highlight + bottom shadow, matching base's inline bar
			hi := color.RGBA{255, 255, 255, 38}
			vector.DrawFilledRect(dst, float32(x+1), float32(y+1), float32(w-2), 1, hi, false)
			sh := color.RGBA{0, 0, 0, 70}
			vector.DrawFilledRect(dst, float32(x+1), float32(y+h-2), float32(w-2), 1, sh, false)
			// end ornaments (small gold triangles at both inner ends)
			for _, ox := range []int{x + 3, x + w - 9} {
				for i := 0; i < 5; i++ {
					vector.DrawFilledRect(dst, float32(ox+i), float32(y+5+i), 1, float32(h-10-2*i), edgeRGBA, false)
				}
			}
		}
		if l := renderer.FindNodeByEvent(bar, 15); l != nil {
			l.Text = title
			l.TextColor = int32(text)
			l.TextAnchor = 3
		}
		win.Children = append(win.Children, bar)
		curY += barH + gap
	}

	addRow := func(name, btn, tag string, done, hi bool) {
		row := lu.CloneLib(0)
		if row == nil {
			return
		}
		row.VmData[2], row.VmData[3] = 0, int32(curY)
		row.VmData[4], row.VmData[5] = listW, rowH
		row.NoLayout = true
		row.Focused = hi
		row.Tag = tag
		row.TagIdx = idx
		row.Clickable = true
		if l7 := renderer.FindNodeByEvent(row, 7); l7 != nil {
			l7.Text = name
			if done {
				l7.Text = name + "/c00CC00[完成]/p"
			}
			l7.TextColor = 0xFFFFFF
			l7.Tag = tag
			l7.TagIdx = idx
			l7.Clickable = true
		}
		if l9 := renderer.FindNodeByEvent(row, 9); l9 != nil {
			l9.Text = btn
			l9.Tag = tag
			l9.TagIdx = idx
			l9.Clickable = true
		}
		win.Children = append(win.Children, row)
		curY += rowH + gap
		idx++
	}

	if w.overlayTab == 0 {
		// 挑战任务(n/m) group — official counts come from the challenge board.
		chDone, chTotal := w.questChallengeCounts(ch)
		addBar(fmt.Sprintf("挑战任务(%d/%d)", chDone, chTotal),
			0xFF3E3544, 0xFF8A6A3A, 0xFFD9BA79)
		addRow("全部完成", "查看", "quest_all_go", false, true)

		// 主线任务 group — the character's own quest log.
		addBar("主线任务", 0xFF743642, 0xFF9A6A3A, 0xFFE8A0A0)
		rows := 0
		for _, q := range ch.QuestLog {
			if q.Group != "" && q.Group != "主线任务" {
				continue
			}
			w.questRowIDs = append(w.questRowIDs, q.ID)
			addRow(q.Name, "详细", "quest_main_go", q.Done, false)
			rows++
		}
		if rows == 0 {
			addRow("暂无可接任务", "详细", "quest_main_go", false, false)
		}
	} else {
		tasks := w.srv.Content().DailyTasks
		addBar(fmt.Sprintf("日常活动(%d)", len(tasks)), 0xFF3E3544, 0xFF8A6A3A, 0xFFD9BA79)
		for i := 0; i < min(8, len(tasks)); i++ {
			addRow(fmt.Sprintf("%s (Lv.%d)", tasks[i].Name, tasks[i].ProposalLevel), "前往", "quest_daily_go", false, false)
		}
		if len(tasks) == 0 {
			addRow("今日活动已全部完成", "查看", "quest_daily_go", true, false)
		}
	}
	lu.Layout()
	w.liveUI = lu
}

// questChallengeCounts returns the 挑战任务 progress shown in the 37.ui header.
func (w *WorldScene) questChallengeCounts(ch *server.Character) (int, int) {
	done, total := 0, 0
	for _, q := range ch.QuestLog {
		if q.Group == "挑战任务" {
			total++
			if q.Done {
				done++
			}
		}
	}
	return done, total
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
			if !isVisibleMapNPC(n) {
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
// 9. OFFICIAL SHOP & WORLD MALL (42.ui — 1:1 with UIHandler.createShopItemUI:9077-9577!)
// =========================================================================
type resolvedShopRow struct {
	Item      server.BagItem
	Def       *server.ItemDef
	Currency  string // "gold" / "silver" / "coins"
	UnitPrice int64
	HotType   int // 1=热卖 (4230), 2=新品 (4231)
}

func (w *WorldScene) resolveShopRows() (string, []resolvedShopRow) {
	db := w.srv.Content()
	var rows []server.ShopRowDef
	title := "物品商店"
	shopID := w.activeShopID
	if shopID <= 0 {
		shopID = 202
	}
	if shopID == 4 {
		title = "世界商城"
		rows = db.WorldMallRows()
	} else if sh := db.GetShop(shopID); sh != nil {
		if sh.Name != "" {
			title = sh.Name
		}
		rows = sh.Rows
	}
	out := make([]resolvedShopRow, 0, len(rows))
	for _, r := range rows {
		def := db.GetItemDef(r.ItemID)
		if def == nil {
			continue
		}
		curr := "coins"
		price := int64(r.Money[2])
		if r.Money[0] > 0 {
			curr = "gold"
			price = int64(r.Money[0])
		} else if r.Money[1] > 0 {
			curr = "silver"
			price = int64(r.Money[1])
		} else if price <= 0 {
			price = int64(max(100, def.Price))
		}
		out = append(out, resolvedShopRow{
			Item:      server.BagItemFromDef(def, 1),
			Def:       def,
			Currency:  curr,
			UnitPrice: price,
			HotType:   r.HotType,
		})
	}
	return title, out
}

func (w *WorldScene) buildOfficialShopUI(ch *server.Character) {
	// 1:1 with ShopItem.openItemShop -> UIHandler.createShopItemUI(42.ui):
	// BOTH World Mall (shopID=4) and NPC Shops (202/204/etc.) use official 42.ui!
	lu := w.loadOfficialUI(42, false)
	if lu == nil {
		return
	}
	// Top tabs ev=240: 购买(0) / 出售(1) with exact +3px focus sink (UIHandler.java:9242)
	if tabs := lu.Find(240); tabs != nil {
		tabNames := []string{"购买", "出售"}
		for i, c := range tabs.Children {
			if i < len(tabNames) {
				c.Text = tabNames[i]
			}
			c.Focused = (i == w.shopSubTab)
			c.FocusOffY = 3
			c.Tag = "shop_mode_tab"
			c.TagIdx = i
			c.Clickable = true
		}
	}

	isSell := (w.shopSubTab == 1)
	perPage := 12
	if win := lu.Find(4212); win != nil && len(win.Children) > 0 {
		perPage = len(win.Children)
	}

	var selItem *server.BagItem
	var selDef *server.ItemDef
	var selCurr string = "coins"
	var selPrice int64

	if isSell {
		// 出售页签 (UIHandler.java:9250-9255): lists player's real inventory!
		maxPage := max(0, (len(ch.Inventory)-1)/max(1, perPage))
		if w.pageIdx > maxPage {
			w.pageIdx = maxPage
		}
		start := w.pageIdx * perPage
		pageCnt := max(0, min(perPage, len(ch.Inventory)-start))
		if w.overlaySel >= pageCnt {
			w.overlaySel = 0
		}
		if win := lu.Find(4212); win != nil {
			for i, card := range win.Children {
				realIdx := start + i
				if realIdx >= len(ch.Inventory) {
					card.Visible = false
					continue
				}
				it := ch.Inventory[realIdx]
				sellUnit := max(10, max(50, it.Price)/2)
				card.Visible = true
				card.Focused = (i == w.overlaySel)
				card.Tag = "shop_sell_card"
				card.TagIdx = realIdx
				card.Clickable = true
				if ic := renderer.FindNodeByEvent(card, 4219); ic != nil {
					ic.IconImgID = 1
					ic.IconFrame = it.IconIdx
					ic.IconGrade = it.Grade
					ic.Focused = (i == w.overlaySel)
					if it.Count > 1 {
						ic.NumText = fmt.Sprintf("%d", it.Count)
					} else {
						ic.NumText = ""
					}
				}
				if h1 := renderer.FindNodeByEvent(card, 4230); h1 != nil {
					h1.Visible = false
				}
				if h2 := renderer.FindNodeByEvent(card, 4231); h2 != nil {
					h2.Visible = false
				}
				if nm := renderer.FindNodeByEvent(card, 4218); nm != nil {
					nm.Text = fmt.Sprintf("/c%s%s/p", server.GradeColorHex(it.Grade), it.Name)
				}
				if pr := renderer.FindNodeByEvent(card, 4217); pr != nil {
					pr.Text = fmt.Sprintf("%d", sellUnit)
				}
				if ci := renderer.FindNodeByEvent(card, 4224); ci != nil {
					ci.IconFrame = 2 // coins
				}
			}
		}
		if start+w.overlaySel < len(ch.Inventory) {
			it := ch.Inventory[start+w.overlaySel]
			selItem = &it
			selDef = w.srv.Content().GetItemDef(it.ID)
			selCurr = "coins"
			selPrice = int64(max(10, max(50, it.Price)/2) * max(1, it.Count))
		}
	} else {
		_, list := w.resolveShopRows()
		maxPage := max(0, (len(list)-1)/max(1, perPage))
		if w.pageIdx > maxPage {
			w.pageIdx = maxPage
		}
		start := w.pageIdx * perPage
		pageList := list
		if start < len(list) {
			end := min(len(list), start+perPage)
			pageList = list[start:end]
		} else {
			pageList = nil
		}
		if w.overlaySel >= len(pageList) {
			w.overlaySel = 0
		}
		if win := lu.Find(4212); win != nil {
			for i, card := range win.Children {
				if i >= len(pageList) {
					card.Visible = false
					continue
				}
				e := pageList[i]
				card.Visible = true
				card.Focused = (i == w.overlaySel)
				card.Tag = "shop_card"
				card.TagIdx = start + i
				card.Clickable = true
				if ic := renderer.FindNodeByEvent(card, 4219); ic != nil {
					ic.IconImgID = 1
					ic.IconFrame = e.Item.IconIdx
					ic.IconGrade = e.Item.Grade
					ic.Focused = (i == w.overlaySel)
				}
				// Official hot/new corner markers (UIHandler.java:9309-9321: 4230=热卖, 4231=新品)
				if h1 := renderer.FindNodeByEvent(card, 4230); h1 != nil {
					h1.Visible = (e.HotType == 1)
				}
				if h2 := renderer.FindNodeByEvent(card, 4231); h2 != nil {
					h2.Visible = (e.HotType == 2)
				}
				if nm := renderer.FindNodeByEvent(card, 4218); nm != nil {
					nm.Text = fmt.Sprintf("/c%s%s/p", server.GradeColorHex(e.Item.Grade), e.Item.Name)
				}
				if pr := renderer.FindNodeByEvent(card, 4217); pr != nil {
					pr.Text = fmt.Sprintf("%d", e.UnitPrice)
				}
				if ci := renderer.FindNodeByEvent(card, 4224); ci != nil {
					ci.IconFrame = currencyFrame(e.Currency)
				}
			}
		}
		if w.overlaySel < len(pageList) {
			e := pageList[w.overlaySel]
			it := e.Item
			selItem = &it
			selDef = e.Def
			selCurr = e.Currency
			selPrice = e.UnitPrice
		}
	}

	// Update top operate bar 1:1 with UIHandler.updateDataToShopItemInfo (UIHandler.java:9456-9554)!
	canEquip := selItem != nil && server.IsEquippableType(selItem.Type)
	isStackable := selDef != nil && selDef.StackNum > 1
	if selItem != nil && selItem.Count > 1 {
		isStackable = true
	}

	// 1. Live try-on paper-doll preview (ev=4228) & detail panel shift (ev=4229)!
	previewIcon := lu.Find(4228)
	if previewIcon != nil {
		if canEquip {
			previewIcon.Visible = true
			previewIcon.Sprite = w.getComparePaperDoll(ch, *selItem)
			if selItem.Type == 11 {
				previewIcon.SpriteOffY = 10
			} else {
				previewIcon.SpriteOffY = 12
			}
		} else {
			previewIcon.Visible = false
			previewIcon.Sprite = nil
		}
	}
	if detPanel := lu.Find(4229); detPanel != nil {
		if canEquip && previewIcon != nil {
			detPanel.VmData[2] = previewIcon.VmData[2] + previewIcon.VmData[4] + 10
		} else {
			detPanel.VmData[2] = 15
		}
	}

	// 2. Top selected icon (4207 — clickable to open 15.ui rich detail!), name (4209), currency (4223), price (4206)
	if ic := lu.Find(4207); ic != nil {
		if selItem != nil {
			ic.Visible = true
			ic.IconImgID = 1
			ic.IconFrame = selItem.IconIdx
			ic.IconGrade = selItem.Grade
			ic.Tag = "shop_sel_detail"
			ic.Clickable = true
		} else {
			ic.Visible = false
		}
	}
	if nm := lu.Find(4209); nm != nil {
		if selItem != nil {
			nm.Visible = true
			nm.Text = fmt.Sprintf("/c%s%s/p", server.GradeColorHex(selItem.Grade), selItem.Name)
			nm.Tag = "shop_sel_detail"
			nm.Clickable = true
		} else {
			nm.Visible = false
		}
	}
	if cm := lu.Find(4223); cm != nil {
		if selItem != nil {
			cm.Visible = true
			cm.IconFrame = currencyFrame(selCurr)
		} else {
			cm.Visible = false
		}
	}
	if pLbl := lu.Find(4206); pLbl != nil {
		if selItem != nil {
			pLbl.Visible = true
			pLbl.Text = fmt.Sprintf("%d", selPrice)
			pLbl.TextAnchor = 20
		} else {
			pLbl.Visible = false
		}
	}

	// 3. Exact official operate buttons visibility (UIHandler.java:9516-9540)!
	//    Stackable buy: [买99个 (4208)] [买30个 (4210)] [买1个 (4211)]
	//    Non-stackable equipment buy: ONLY [购买 (4211)]!
	//    Stackable sell: [出售全部 (4210)] [出售 (4211)]
	//    Non-stackable sell: ONLY [出售 (4211)]!
	b99 := lu.Find(4208)
	b30 := lu.Find(4210)
	b1 := lu.Find(4211)
	if b99 != nil {
		b99.Visible = false
	}
	if b30 != nil {
		b30.Visible = false
	}
	if b1 != nil {
		b1.Visible = false
	}
	if selItem != nil {
		if !isSell {
			if isStackable {
				if b99 != nil {
					b99.Visible = true
					b99.Text = "买99个"
				}
				if b30 != nil {
					b30.Visible = true
					b30.Text = "买30个"
				}
				if b1 != nil {
					b1.Visible = true
					b1.Text = "买1个"
				}
			} else if b1 != nil {
				b1.Visible = true
				b1.Text = "购买"
			}
		} else {
			if isStackable {
				if b30 != nil {
					b30.Visible = true
					b30.Text = "出售全部"
				}
				if b1 != nil {
					b1.Visible = true
					b1.Text = "出售"
				}
			} else if b1 != nil {
				b1.Visible = true
				b1.Text = "出售"
			}
		}
	}

	lu.SetText(907, formatCompactNum(ch.Gold))
	lu.SetText(908, formatCompactNum(ch.Silver))
	lu.SetText(909, formatCompactNum(ch.Coins))
	lu.Layout()
	w.liveUI = lu
}

// buildOfficialCharUI renders the official 3.ui character sheet — the same file
// base.apk.1.1 opens from the portrait — and fills it with the live character:
// 昵称/等级/属地/阵营/ID/国家/官阶, 生命/法力/经验 bars and the five 角色属性 rows.
func (w *WorldScene) buildOfficialCharUI(ch *server.Character) {
	lu := w.loadOfficialUI(3, false)
	if lu == nil {
		return
	}

	// Top tabs (GWindow ev=2): 基本 / 属性 / 技能 / 社会
	if bar := lu.Find(2); bar != nil {
		names := []string{"基本", "属性", "技能", "社会"}
		for i, c := range bar.Children {
			if i < len(names) {
				c.Text = names[i]
			}
			c.Focused = (i == w.overlayTab%len(names))
			c.Tag = "char_tab"
			c.TagIdx = i
			c.Clickable = true
		}
	}
	if x := lu.Find(998); x != nil {
		x.Tag = "overlay_close"
		x.Clickable = true
	}

	// 3.ui keeps the sample values in Text and paints NumText on top, so writing the
	// real value means replacing Text and clearing NumText — otherwise both show.
	setNum := func(ev int32, s string) {
		if n := lu.Find(ev); n != nil {
			n.Text = s
			n.NumText = ""
		}
	}

	dash := func(s string) string {
		if s == "" {
			return "-"
		}
		return s
	}
	faction := ch.Faction
	if faction == "" {
		faction = ch.Race
	}
	lu.SetText(52, ch.Name)
	lu.SetText(91, fmt.Sprintf("%d级%s", ch.Level, ch.Job))
	lu.SetText(92, dash(ch.Hometown))
	lu.SetText(14, dash(faction))
	lu.SetText(51, fmt.Sprintf("%d", ch.ID))
	setNum(17, dash(ch.Country))
	setNum(16, dash(ch.Rank))
	lu.SetTextExact("85", fmt.Sprintf("%d", ch.AttrPts))
	// 3.ui ships a 确定 button (ev=44) for the sample layout; base shows no such
	// button in the 基本 tab, so hide it the way the official client does.
	lu.SetVisible(44, false)

	setBar := func(barEv, txtEv int32, cur, maxV int64) {
		shown := maxV
		if maxV < 1 {
			maxV = 1
		}
		if b := lu.Find(barEv); b != nil {
			b.BarCur = int(cur)
			b.BarMax = int(maxV)
		}
		setNum(txtEv, fmt.Sprintf("%d/%d", cur, shown))
	}
	setBar(8, 9, int64(ch.HP), int64(ch.MaxHP))
	setBar(10, 11, int64(ch.MP), int64(ch.MaxMP))
	setBar(12, 13, ch.Exp, ch.MaxExp)

	// 五行角色属性: 力量(24) 体质(25) 敏捷(26) 智力(27) 感知(28)
	rows := []struct {
		ev   int32
		name string
		val  int
		stat string
	}{
		{24, "力量", ch.Str, "str"},
		{25, "体质", ch.Con, "con"},
		{26, "敏捷", ch.Agi, "agi"},
		{27, "智力", ch.Int, "int"},
		{28, "感知", ch.Wis, "wis"},
	}
	for i, r := range rows {
		line := lu.Find(r.ev)
		if line == nil {
			continue
		}
		if nm := renderer.FindNodeByEvent(line, 43); nm != nil {
			nm.Text = r.name
		}
		if cur := renderer.FindNodeByEvent(line, 41); cur != nil {
			cur.Text = fmt.Sprintf("%d", r.val)
		}
		if cost := renderer.FindNodeByEvent(line, 42); cost != nil {
			cost.Text = fmt.Sprintf("%d", r.val)
			cost.NumText = ""
		}
		if minus := renderer.FindNodeByEvent(line, 19); minus != nil {
			minus.Tag = "char_attr_minus"
			minus.TagIdx = i
			minus.Clickable = r.stat != ""
		}
		if plus := renderer.FindNodeByEvent(line, 18); plus != nil {
			plus.Tag = "char_attr_plus"
			plus.TagIdx = i
			plus.Clickable = r.stat != ""
		}
	}

	// 角色立绘 (GGameIcon ev=7): base shows the live paper-doll including the
	// mount, so use the same sprite the world scene wears.
	w.rebuildPlayerPaperDoll(ch)
	if ic := lu.Find(7); ic != nil && w.playerSpr != nil {
		ic.Sprite = w.playerSpr
		if _, mounted := ch.Equipped[15]; mounted {
			ic.SpriteOffY = 14
		} else {
			ic.SpriteOffY = 22
		}
	}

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
		for i, battle := range w.activeDlg.Battles {
			if battle.Label != "" {
				addChoice(battle.Label, "npc_battle", i)
			}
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
	case "bag_top_tab":
		w.bagTopTab = hit.TagIdx
		w.rebuildOverlayBtns()
	case "bag_page_tab":
		w.bagInStorage = false
		w.overlayTab = hit.TagIdx
		w.bagSelIdx = 0
		w.rebuildOverlayBtns()
	case "bag_storage_menu":
		// 1:1 MoveWarehouse.java:38 — popup 16.ui choice menu for 移动仓库1..移动仓库9!
		opts := make([]string, 0, 10)
		cbs := make([]func(), 0, 10)
		for p := 1; p <= 9; p++ {
			pageNum := p
			cnt := len(ch.StoragePages[pageNum])
			lbl := fmt.Sprintf("移动仓库%d (%d)", pageNum, cnt)
			opts = append(opts, lbl)
			cbs = append(cbs, func() {
				w.bagInStorage = true
				w.bagStoragePage = pageNum
				w.bagSelIdx = 0
				w.rebuildOverlayBtns()
			})
		}
		opts = append(opts, "返回背包")
		cbs = append(cbs, func() {
			w.bagInStorage = false
			w.bagSelIdx = 0
			w.rebuildOverlayBtns()
		})
		w.pushChoiceMenu(opts, cbs)
	case "bag_toggle_inspect":
		// 1:1 EVENT_ALL_MENU_SHOW_STAR: toggles star/gem badges right on every GIcon!
		w.bagInspect = !w.bagInspect
		w.rebuildOverlayBtns()
	case "bag_stall_type":
		// 1:1 Enchant.doChangeShopTypeMenu (Enchant.java:300): 普通摆摊 / 附魔摆摊
		w.pushChoiceMenu(
			[]string{"普通摆摊", "附魔摆摊", "取消"},
			[]func(){
				func() { w.bagShopType = 0; w.rebuildOverlayBtns() },
				func() { w.bagShopType = 1; w.rebuildOverlayBtns() },
				nil,
			},
		)
	case "equip_slot":
		slotPos := hit.TagIdx
		if eq, ok := ch.Equipped[slotPos]; ok {
			def := w.srv.Content().GetItemDef(eq.ID)
			body := server.FormatItemBodyForPopup(eq, def, ch, nil, nil)
			opts := []string{"卸下", "宝石"}
			cbs := []func(){
				func() {
					if w.srv.UnequipSlot(slotPos) {
						w.SyncFromServer()
					}
					w.rebuildOverlayBtns()
				},
				func() {
					if w.srv.SocketGemEquippedSlot(slotPos) {
						w.SyncFromServer()
					}
					w.rebuildOverlayBtns()
				},
			}
			if !eq.Binded {
				opts = append(opts, "装备绑定")
				cbs = append(cbs, func() {
					if w.srv.BindEquippedSlot(slotPos) {
						w.SyncFromServer()
					}
					w.rebuildOverlayBtns()
				})
			} else {
				opts = append(opts, "装备升星")
				cbs = append(cbs, func() {
					if w.srv.UpgradeStarEquippedSlot(slotPos) {
						w.SyncFromServer()
					}
					w.rebuildOverlayBtns()
				})
			}
			w.pushItemPopup("温馨提示", eq, def, body, opts, cbs, nil)
		}
	case "bag_aux_slot":
		// Clicking an item in 67.ui upper queue removes it cleanly from the queue (UIHandler.java:12167)!
		if qPtr := w.activeBagQueue(); qPtr != nil {
			toggleQueueIndex(qPtr, hit.TagIdx)
			w.rebuildOverlayBtns()
		}
	case "bag_aux_action":
		switch w.bagTopTab {
		case 1: // 摆摊: 开始摆摊 / 收摊
			if ch.ShopMode {
				w.srv.StopStall()
				w.bagStallQueue = nil
				w.rebuildOverlayBtns()
				return
			}
			if len(w.bagStallQueue) == 0 {
				w.srv.SendChat("系统", "请先点击下方背包物品上架到摆摊货架")
				return
			}
			stallTitle := ch.Name + "的精品小摊"
			if w.bagShopType == 1 {
				stallTitle = ch.Name + "的附魔工坊"
			}
			w.pushConfirmDialog("开始摆摊", fmt.Sprintf("摊位名：/cFFD860%s/p\n上架商品：/c00FF00%d 件/p\n确认在当前位置开启摆摊吗？", stallTitle, len(w.bagStallQueue)), func() {
				if w.srv.StartStall(stallTitle, w.bagShopType, w.bagStallQueue) {
					w.rebuildOverlayBtns()
				}
			})
		case 2: // 批量分解 (67.ui ev=43)
			if len(w.bagDecomposeQueue) == 0 {
				w.srv.SendChat("系统", "请先点击下方背包装备加入分解列表")
				return
			}
			cnt := len(w.bagDecomposeQueue)
			qCopy := append([]int(nil), w.bagDecomposeQueue...)
			w.pushConfirmDialog("批量分解确认", fmt.Sprintf("确定要批量分解上方 /cFFFF00%d 件装备/p 吗？\n分解后装备消失并获得铜币与强化卷。", cnt), func() {
				w.srv.DecomposeBagItems(qCopy)
				w.bagDecomposeQueue = nil
				w.rebuildOverlayBtns()
			})
		case 3: // 装备附魔 (67.ui ev=43)
			if len(w.bagEnchantQueue) == 0 {
				w.srv.SendChat("系统", "请先点击下方背包装备加入附魔列表")
				return
			}
			cnt := len(w.bagEnchantQueue)
			qCopy := append([]int(nil), w.bagEnchantQueue...)
			w.pushConfirmDialog("装备附魔确认", fmt.Sprintf("为 /c42ADF8%d 件装备/p 注入永久附魔属性并提升星级？\n消耗：/cFFD700%d 铜币/p", cnt, cnt*1000), func() {
				w.srv.EnchantBagItems(qCopy)
				w.bagEnchantQueue = nil
				w.rebuildOverlayBtns()
			})
		}
	case "bag_slot":
		// 1:1 Official feel: 1st tap selects slot & updates item bar; 2nd tap on already-selected slot acts/opens menu!
		wasSelected := (w.bagSelIdx == hit.TagIdx)
		w.bagSelIdx = hit.TagIdx
		if w.bagInStorage {
			list := ch.StoragePages[w.bagStoragePage]
			if !wasSelected {
				w.rebuildOverlayBtns()
				return
			}
			if hit.TagIdx >= 0 && hit.TagIdx < len(list) {
				it := list[hit.TagIdx]
				def := w.srv.Content().GetItemDef(it.ID)
				comp, compDef := w.equippedCompareForItem(ch, it)
				body := server.FormatItemBodyForPopup(it, def, ch, comp, compDef)
				slotIdx := hit.TagIdx
				w.pushItemPopup("温馨提示", it, def, body, []string{"取出仓库", "关闭"}, []func(){
					func() {
						w.srv.TakeStorageItemFromPage(w.bagStoragePage, slotIdx)
						w.rebuildOverlayBtns()
					},
					nil,
				}, nil)
			}
			return
		}
		realIdx := w.overlayTab*30 + hit.TagIdx
		// In 摆摊(1) / 分解(2) / 附魔(3) modes, tapping a bag item toggles it directly into 67.ui upper queue!
		if w.bagTopTab != 0 {
			if realIdx >= 0 && realIdx < len(ch.Inventory) {
				it := ch.Inventory[realIdx]
				isEq := it.Kind == "equip" || server.IsEquippableType(it.Type)
				if (w.bagTopTab == 2 || w.bagTopTab == 3) && !isEq {
					w.srv.SendChat("系统", fmt.Sprintf("[%s] 不是装备，无法加入此队列", it.Name))
				} else if qPtr := w.activeBagQueue(); qPtr != nil {
					toggleQueueIndex(qPtr, realIdx)
				}
			}
			w.rebuildOverlayBtns()
			return
		}
		// Standard 装备 tab: 1st tap selects, 2nd tap opens official 4.ui 温馨提示 Item Detail + 3-col Blue Button Grid!
		if !wasSelected {
			w.rebuildOverlayBtns()
			return
		}
		if realIdx >= 0 && realIdx < len(ch.Inventory) {
			it := ch.Inventory[realIdx]
			def := w.srv.Content().GetItemDef(it.ID)
			isEq := it.Kind == "equip" || server.IsEquippableType(it.Type)
			comp, compDef := w.equippedCompareForItem(ch, it)
			body := server.FormatItemBodyForPopup(it, def, ch, nil, nil)
			var opts []string
			var cbs []func()
			if isEq {
				// 1:1 with UIAction.updatePlayerEquipPopMenu (UIAction.java:3226-3278)
				opts = append(opts, "装备")
				cbs = append(cbs, func() {
					if w.srv.UseBagItem(realIdx) {
						w.SyncFromServer()
					}
					w.rebuildOverlayBtns()
				})
				opts = append(opts, "宝石")
				cbs = append(cbs, func() {
					if w.srv.SocketGemBagItem(realIdx) {
						w.SyncFromServer()
					}
					w.rebuildOverlayBtns()
				})
				if !it.Binded {
					opts = append(opts, "装备绑定")
					cbs = append(cbs, func() {
						if w.srv.BindBagItem(realIdx) {
							w.SyncFromServer()
						}
						w.rebuildOverlayBtns()
					})
				} else {
					opts = append(opts, "装备升星")
					cbs = append(cbs, func() {
						if w.srv.UpgradeStarBagItem(realIdx) {
							w.SyncFromServer()
						}
						w.rebuildOverlayBtns()
					})
				}
				if comp != nil {
					opts = append(opts, "装备对比")
					cbs = append(cbs, func() {
						cmpBody := server.FormatItemBodyForPopup(it, def, ch, comp, compDef)
						cmpSpr := w.getComparePaperDoll(ch, it)
						w.pushItemPopup("装备对比", it, def, cmpBody, []string{"装备", "关闭"}, []func(){
							func() {
								if w.srv.UseBagItem(realIdx) {
									w.SyncFromServer()
								}
								w.rebuildOverlayBtns()
							},
							nil,
						}, cmpSpr)
					})
				}
				opts = append(opts, "出售")
				cbs = append(cbs, func() {
					w.pushConfirmDialog("出售确认", fmt.Sprintf("确定要出售 /c%s%s/p 吗？", server.GradeColorHex(it.Grade), it.Name), func() {
						w.srv.SellBagItemQty(realIdx, 1)
						w.rebuildOverlayBtns()
					})
				})
				opts = append(opts, "存入仓库")
				cbs = append(cbs, func() {
					w.srv.StoreBagItemToPage(realIdx, w.bagStoragePage)
					w.rebuildOverlayBtns()
				})
			} else {
				opts = append(opts, "使用")
				cbs = append(cbs, func() {
					if w.srv.UseBagItem(realIdx) {
						w.SyncFromServer()
					}
					w.rebuildOverlayBtns()
				})
				opts = append(opts, "出售")
				cbs = append(cbs, func() {
					w.pushConfirmDialog("出售确认", fmt.Sprintf("确定要出售 /c%s%s x%d/p 吗？", server.GradeColorHex(it.Grade), it.Name, it.Count), func() {
						w.srv.SellBagItemQty(realIdx, 0)
						w.rebuildOverlayBtns()
					})
				})
				opts = append(opts, "存入仓库")
				cbs = append(cbs, func() {
					w.srv.StoreBagItemToPage(realIdx, w.bagStoragePage)
					w.rebuildOverlayBtns()
				})
				opts = append(opts, "丢弃")
				cbs = append(cbs, func() {
					w.pushConfirmDialog("丢弃确认", fmt.Sprintf("确定要丢弃 /cFFFF00%s x%d/p 吗？", it.Name, it.Count), func() {
						w.srv.DiscardBagItem(realIdx)
						w.rebuildOverlayBtns()
					})
				})
			}
			w.pushItemPopup("温馨提示", it, def, body, opts, cbs, nil)
		}
	case "quest_tab":
		w.overlayTab = hit.TagIdx
		w.rebuildOverlayBtns()
	case "quest_main_go":
		// 详细 walks the player to the mission's NPC (lorifix37/quests.json mapId+npcId).
		if hit.TagIdx < 0 || hit.TagIdx >= len(w.questRowIDs) {
			return
		}
		db := w.srv.Content()
		m := db.GetMission(w.questRowIDs[hit.TagIdx])
		if m == nil || m.MapID <= 0 {
			return
		}
		tx, ty := m.RadarGx, m.RadarGy
		if data := db.MapNPCs[m.MapID]; data != nil {
			for _, n := range data.NPCs {
				if n.ID == m.NpcID {
					tx, ty = n.X, n.Y
					break
				}
			}
		}
		if tx <= 0 || ty <= 0 {
			return
		}
		w.closeOverlay()
		if ch.MapID != m.MapID {
			_ = w.srv.Teleport(m.MapID, tx, ty)
			w.SyncFromServer()
		} else {
			w.walkToGrid(tx, ty)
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
	case "around_tab":
		w.overlayTab = hit.TagIdx
		w.pageIdx = 0
		w.rebuildOverlayBtns()
	case "around_walk":
		if w.overlayTab == 0 {
			idx := 0
			for _, n := range w.srv.CurrentMapNPCs() {
				if !isVisibleMapNPC(n) {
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
	case "shop_mode_tab":
		w.shopSubTab = hit.TagIdx
		w.pageIdx = 0
		w.overlaySel = 0
		w.rebuildOverlayBtns()
	case "shop_sel_detail":
		// Clicking top icon (4207) or name (4209) opens official 15.ui item detail + equipped comparison!
		if w.shopSubTab == 1 {
			realIdx := w.pageIdx*12 + w.overlaySel
			if realIdx >= 0 && realIdx < len(ch.Inventory) {
				it := ch.Inventory[realIdx]
				comp, compDef := w.equippedCompareForItem(ch, it)
				rich := server.FormatItemDescForChar(it, w.srv.Content().GetItemDef(it.ID), ch, comp, compDef)
				w.pushDetailWindow("物品详情", rich, []string{"出售", "关闭"}, []func(){
					func() { w.srv.SellBagItemQty(realIdx, 1); w.rebuildOverlayBtns() },
					nil,
				})
			}
		} else {
			_, list := w.resolveShopRows()
			realIdx := w.pageIdx*12 + w.overlaySel
			if realIdx >= 0 && realIdx < len(list) {
				e := list[realIdx]
				comp, compDef := w.equippedCompareForItem(ch, e.Item)
				rich := server.FormatItemDescForChar(e.Item, e.Def, ch, comp, compDef)
				w.pushDetailWindow("商品详情", rich, []string{"购买", "关闭"}, []func(){
					func() { w.srv.BuyShopItem(e.Item, 1, e.Currency, e.UnitPrice); w.rebuildOverlayBtns() },
					nil,
				})
			}
		}
	case "shop_sell_card":
		realIdx := hit.TagIdx
		if realIdx >= 0 && realIdx < len(ch.Inventory) {
			localIdx := realIdx % 12
			if w.overlaySel != localIdx {
				w.overlaySel = localIdx
				w.rebuildOverlayBtns()
				return
			}
			it := ch.Inventory[realIdx]
			comp, compDef := w.equippedCompareForItem(ch, it)
			rich := server.FormatItemDescForChar(it, w.srv.Content().GetItemDef(it.ID), ch, comp, compDef)
			w.pushDetailWindow("物品详情", rich, []string{"出售", "关闭"}, []func(){
				func() { w.srv.SellBagItemQty(realIdx, 1); w.rebuildOverlayBtns() },
				nil,
			})
		}
	case "shop_card":
		_, list := w.resolveShopRows()
		idx := hit.TagIdx
		if idx >= 0 && idx < len(list) {
			localIdx := idx % 12
			if w.overlaySel != localIdx {
				// 1st tap selects item & updates live try-on paper-doll + top buy buttons (1:1 UIHandler.java)!
				w.overlaySel = localIdx
				w.rebuildOverlayBtns()
				return
			}
			// 2nd tap opens 15.ui rich detail with equipped comparison!
			e := list[idx]
			comp, compDef := w.equippedCompareForItem(ch, e.Item)
			rich := server.FormatItemDescForChar(e.Item, e.Def, ch, comp, compDef)
			w.pushDetailWindow("商品详情", rich, []string{"购买", "关闭"}, []func(){
				func() { w.srv.BuyShopItem(e.Item, 1, e.Currency, e.UnitPrice); w.rebuildOverlayBtns() },
				nil,
			})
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
	case "char_tab":
		if w.overlayTab != hit.TagIdx {
			w.overlayTab = hit.TagIdx
			w.rebuildOverlayBtns()
		}
	case "char_attr_plus":
		stats := []string{"str", "con", "agi", "int"}
		if hit.TagIdx >= 0 && hit.TagIdx < len(stats) && ch != nil {
			w.srv.AllocateAttr(stats[hit.TagIdx])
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
		shopRef := 204
		if w.activeDlg != nil && hit.TagIdx >= 0 && hit.TagIdx < len(w.activeDlg.Shops) && w.activeDlg.Shops[hit.TagIdx].Ref > 0 {
			shopRef = w.activeDlg.Shops[hit.TagIdx].Ref
		}
		w.activeShopID = shopRef
		w.shopSubTab = 0
		w.activeDlg = nil
		w.openOverlayTab(overlayShop, 0)
	case "npc_battle":
		if w.activeDlg != nil && hit.TagIdx >= 0 && hit.TagIdx < len(w.activeDlg.Battles) {
			w.startBattle(w.activeDlg.Battles[hit.TagIdx].Ref)
		}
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
		case 4208, 4210, 4211: // 42.ui 买99个/买30个/买1个 (or 出售全部/出售 in sell tab, UIHandler.java:9516-9540!)
			if w.shopSubTab == 1 {
				realIdx := w.pageIdx*12 + w.overlaySel
				if realIdx < 0 || realIdx >= len(ch.Inventory) {
					return
				}
				it := ch.Inventory[realIdx]
				if ev == 4210 { // 出售全部
					w.pushConfirmDialog("出售确认", fmt.Sprintf("确定出售全部 /c%s%s x%d/p 吗？", server.GradeColorHex(it.Grade), it.Name, it.Count), func() {
						w.srv.SellBagItemQty(realIdx, 0)
						w.rebuildOverlayBtns()
					})
				} else if ev == 4211 { // 出售 1 个
					w.srv.SellBagItemQty(realIdx, 1)
					w.rebuildOverlayBtns()
				}
				return
			}
			qty := 1
			if ev == 4208 {
				qty = 99
			} else if ev == 4210 {
				qty = 30
			}
			_, list := w.resolveShopRows()
			realIdx := w.pageIdx*12 + w.overlaySel
			if realIdx >= 0 && realIdx < len(list) {
				e := list[realIdx]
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

	switch w.overlay {
	case overlayChar:
		// Official 3.ui character sheet; falls back to the simple sheet only if the
		// widget file could not be parsed.
		if w.liveUI != nil {
			vector.DrawFilledRect(screen, 0, 0, LogicalWidth, LogicalHeight, color.RGBA{0, 0, 0, 255}, false)
			w.liveUI.Draw(screen)
			return
		}
		w.drawCharacterProgression(screen, ch)
		return
	case overlayPet:
		w.drawPetProgression(screen, ch)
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

	// 2. Official Full-Screen .ui Screen (exact pure black 0,0,0 letterbox matching base.apk.1.1!)
	if w.liveUI != nil {
		if w.overlay == overlayNPC {
			vector.DrawFilledRect(screen, 0, 0, LogicalWidth, LogicalHeight, color.RGBA{0, 0, 0, 125}, false)
		} else {
			vector.DrawFilledRect(screen, 0, 0, LogicalWidth, LogicalHeight, color.RGBA{0, 0, 0, 255}, false)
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
