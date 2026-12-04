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

type shopCatalogEntry struct {
	Item      server.BagItem
	Currency  string // "coins", "silver", "gold"
	UnitPrice int64
}

var shopCatalogs = [][]shopCatalogEntry{
	// Tab 0: 药品杂货
	{
		{Item: server.BagItem{ID: 10002, Name: "金创药", IconIdx: 17, Kind: "consumable", Desc: "恢复 500 点生命值"}, Currency: "coins", UnitPrice: 120},
		{Item: server.BagItem{ID: 10003, Name: "还魂甘露", IconIdx: 64, Kind: "consumable", Desc: "恢复 300 点魔法值"}, Currency: "coins", UnitPrice: 150},
		{Item: server.BagItem{ID: 10001, Name: "回城卷轴", IconIdx: 26, Kind: "consumable", Desc: "瞬移回新月古镇广场"}, Currency: "coins", UnitPrice: 200},
		{Item: server.BagItem{ID: 10004, Name: "宠物烤肉", IconIdx: 69, Kind: "consumable", Desc: "喂养宠物，提升宠物等级"}, Currency: "coins", UnitPrice: 500},
		{Item: server.BagItem{ID: 10005, Name: "世界喇叭", IconIdx: 45, Kind: "consumable", Desc: "全服世界频道喊话道具"}, Currency: "coins", UnitPrice: 800},
	},
	// Tab 1: 热门商城
	{
		{Item: server.BagItem{ID: 100156, Name: "人物经验卷(15000)", IconIdx: 73, Kind: "consumable", Desc: "立即获得 15000 经验"}, Currency: "gold", UnitPrice: 50},
		{Item: server.BagItem{ID: 100157, Name: "强化红晶石", IconIdx: 34, Kind: "material", Desc: "装备强化必备珍稀材料"}, Currency: "gold", UnitPrice: 120},
		{Item: server.BagItem{ID: 100158, Name: "神秘宠物蛋", IconIdx: 53, Kind: "consumable", Desc: "孵化稀有战宠"}, Currency: "gold", UnitPrice: 300},
		{Item: server.BagItem{ID: 100159, Name: "至尊VIP卡", IconIdx: 76, Kind: "consumable", Desc: "尊贵特权身份象征"}, Currency: "gold", UnitPrice: 500},
		{Item: server.BagItem{ID: 100160, Name: "幸运礼盒", IconIdx: 7, Kind: "consumable", Desc: "随机开出稀有宝物"}, Currency: "silver", UnitPrice: 80},
	},
	// Tab 2: 装备补给
	{
		{Item: server.BagItem{ID: 20001, Name: "圣光长剑", IconIdx: 6, Kind: "equip", Desc: "攻击+85 暴击+12"}, Currency: "silver", UnitPrice: 300},
		{Item: server.BagItem{ID: 20002, Name: "黄金大刀", IconIdx: 4, Kind: "equip", Desc: "攻击+110 破甲+15"}, Currency: "silver", UnitPrice: 450},
		{Item: server.BagItem{ID: 20003, Name: "星辰法杖", IconIdx: 14, Kind: "equip", Desc: "魔攻+120 蓝上限+180"}, Currency: "silver", UnitPrice: 420},
		{Item: server.BagItem{ID: 20004, Name: "十字圣盾", IconIdx: 54, Kind: "equip", Desc: "物防+95 格挡+18"}, Currency: "silver", UnitPrice: 360},
		{Item: server.BagItem{ID: 20005, Name: "疾风战靴", IconIdx: 9, Kind: "equip", Desc: "敏捷+20 闪避+15"}, Currency: "silver", UnitPrice: 280},
	},
}

type mapRegionGroup struct {
	Tab   string
	Items []server.QuickWarpPoint
}

var worldMapRegions = []mapRegionGroup{
	{
		Tab: "主城广场",
		Items: []server.QuickWarpPoint{
			{Name: "新月古镇广场", MapID: 14, GX: 20, GY: 20},
			{Name: "新月古镇", MapID: 5, GX: 20, GY: 15},
			{Name: "新手村", MapID: 1, GX: 19, GY: 15},
			{Name: "太阳城", MapID: 960, GX: 25, GY: 20},
			{Name: "风沙镇", MapID: 35, GX: 22, GY: 20},
			{Name: "喜庆广场", MapID: 98, GX: 20, GY: 17},
			{Name: "迎客殿", MapID: 4, GX: 14, GY: 14},
			{Name: "酒馆大街", MapID: 100, GX: 15, GY: 18},
		},
	},
	{
		Tab: "练级野外",
		Items: []server.QuickWarpPoint{
			{Name: "百草林", MapID: 2, GX: 16, GY: 16},
			{Name: "桃花溪", MapID: 3, GX: 18, GY: 16},
			{Name: "断魂坡", MapID: 6, GX: 15, GY: 16},
			{Name: "古战场外围", MapID: 7, GX: 16, GY: 16},
			{Name: "荒漠戈壁", MapID: 36, GX: 16, GY: 16},
			{Name: "幽暗森林", MapID: 20, GX: 16, GY: 16},
		},
	},
	{
		Tab: "秘境副本",
		Items: []server.QuickWarpPoint{
			{Name: "主墓室", MapID: 818, GX: 20, GY: 15},
			{Name: "烈焰洞窟", MapID: 262, GX: 15, GY: 16},
			{Name: "龙王宫殿", MapID: 6000, GX: 18, GY: 16},
			{Name: "迷失神殿", MapID: 500, GX: 16, GY: 16},
		},
	},
}

type petPreset struct {
	SprID int
	Name  string
	Trait string
}

var petPresets = []petPreset{
	{SprID: 500, Name: "苍穹神鹰", Trait: "敏捷型 · 极速突袭"},
	{SprID: 501, Name: "烈焰魔狼", Trait: "力量型 · 暴击撕咬"},
	{SprID: 502, Name: "幽冥战熊", Trait: "体质型 · 铁壁守护"},
	{SprID: 504, Name: "幻影精灵", Trait: "智力型 · 灵能治疗"},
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
		ID: "mail_welcome", Title: "开服欢迎大礼包", Body: "欢迎来到世界OL原生单机版！赠送启动黄金与经验卷。",
		Gold: 50000, Bonus: &server.BagItem{ID: 100156, Name: "人物经验卷(15000)", Count: 5, IconIdx: 73, Kind: "consumable"},
	},
	{
		ID: "mail_60fps", Title: "60FPS原生端纪念礼", Body: "全317张官版地图与595个NPC模型已完整修复，送上补给！",
		Gold: 30000, Bonus: &server.BagItem{ID: 10002, Name: "金创药", Count: 30, IconIdx: 17, Kind: "consumable"},
	},
	{
		ID: "mail_supply", Title: "冒险者强化补给箱", Body: "赠送强化红晶石与宠物口粮，祝旅途顺利！",
		Gold: 20000, Bonus: &server.BagItem{ID: 100157, Name: "强化红晶石", Count: 10, IconIdx: 34, Kind: "material"},
	},
}

func (w *WorldScene) addTabs(tabs []string, y int) {
	n := len(tabs)
	if n == 0 {
		return
	}
	totalW := 284
	gap := 4
	tw := (totalW - gap*(n-1)) / n
	for i, lbl := range tabs {
		idx := i
		st := 2
		if w.overlayTab == idx {
			st = 1
		}
		w.overlayBtns = append(w.overlayBtns, uiRectBtn{
			x: 18 + i*(tw+gap), y: y, w: tw, h: 24, label: lbl, style: st,
			onTap: func() {
				w.overlayTab = idx
				w.overlaySel = 0
				w.rebuildOverlayBtns()
			},
		})
	}
}

func drawInsetBox(screen *ebiten.Image, x, y, w, h int) {
	vector.DrawFilledRect(screen, float32(x), float32(y), float32(w), float32(h), color.RGBA{24, 28, 44, 225}, false)
	vector.StrokeRect(screen, float32(x)+0.5, float32(y)+0.5, float32(w-1), float32(h-1), 1, color.RGBA{132, 114, 78, 210}, false)
}

func (w *WorldScene) rebuildOverlayBtns() {
	w.overlayBtns = nil
	ch := w.srv.ActiveCharacter()
	if ch == nil {
		w.overlay = overlayNone
		return
	}
	const px, py, pw, ph = 10, 56, 300, 442

	switch w.overlay {
	case overlayNPC:
		if w.activeDlg == nil {
			w.overlay = overlayNone
			return
		}
		w.addCloseXBtn(14, 102, LogicalWidth-28)
		y := 274
		for _, j := range w.activeDlg.Jumps {
			jCopy := j
			lbl := jCopy.Label
			if lbl == "" {
				lbl = fmt.Sprintf("前往 %s", w.srv.Content().MapDisplayName(jCopy.Ref))
			}
			w.overlayBtns = append(w.overlayBtns, uiRectBtn{
				x: 28, y: y, w: 264, h: 28, label: lbl, style: 1,
				onTap: func() {
					if err := w.srv.Teleport(jCopy.Ref, jCopy.GX, jCopy.GY); err == nil {
						w.overlay = overlayNone
						w.activeDlg = nil
						w.SyncFromServer()
					}
				},
			})
			y += 34
			if y > 430 {
				break
			}
		}
		for _, s := range w.activeDlg.Shops {
			sCopy := s
			lbl := sCopy.Label
			if lbl == "" {
				lbl = fmt.Sprintf("打开商店 #%d", sCopy.Ref)
			}
			w.overlayBtns = append(w.overlayBtns, uiRectBtn{
				x: 28, y: y, w: 264, h: 28, label: lbl, style: 0,
				onTap: func() {
					w.activeDlg = nil
					w.openOverlayTab(overlayShop, 0)
				},
			})
			y += 34
			if y > 430 {
				break
			}
		}
		w.overlayBtns = append(w.overlayBtns, uiRectBtn{
			x: 112, y: 446, w: 96, h: 28, label: "离开", style: 4,
			onTap: func() { w.overlay = overlayNone; w.activeDlg = nil },
		})

	case overlayChar:
		w.addCloseXBtn(px, py, pw)
		w.addTabs([]string{"属性", "装备", "技能", "称号"}, 92)
		switch w.overlayTab {
		case 0: // 属性 + 加点 buttons
			stats := []struct{ key string; y int }{
				{"str", 248}, {"con", 278}, {"int", 308}, {"agi", 338},
			}
			for _, st := range stats {
				k := st.key
				w.overlayBtns = append(w.overlayBtns, uiRectBtn{
					x: 238, y: st.y, w: 54, h: 22, label: "+1点", style: 1,
					onTap: func() { w.srv.AllocateAttr(k) },
				})
			}
			w.overlayBtns = append(w.overlayBtns,
				uiRectBtn{x: 20, y: 454, w: 134, h: 28, label: "切换角色", style: 0, onTap: func() {
					w.srv.SaveNow()
					w.overlay = overlayNone
					if w.onBackLogin != nil {
						w.onBackLogin()
					}
				}},
				uiRectBtn{x: 166, y: 454, w: 134, h: 28, label: "GM 面板", style: 1, onTap: func() {
					w.openOverlay(overlayGM)
				}},
			)
		case 1: // 装备 (8 slots)
			slotPos := [][2]int{
				{26, 134}, {26, 186}, {26, 238}, {26, 290},
				{250, 134}, {250, 186}, {250, 238}, {250, 290},
			}
			for i, pos := range slotPos {
				idx := i
				w.overlayBtns = append(w.overlayBtns, uiRectBtn{
					x: pos[0], y: pos[1], w: 42, h: 42, iconSet: 701, iconFrame: 42,
					onTap: func() { w.overlaySel = idx },
				})
			}
			w.overlayBtns = append(w.overlayBtns,
				uiRectBtn{x: 20, y: 454, w: 134, h: 28, label: "打开背包换装", style: 0, onTap: func() { w.openOverlay(overlayBag) }},
				uiRectBtn{x: 166, y: 454, w: 134, h: 28, label: "装备商店", style: 1, onTap: func() { w.openOverlayTab(overlayShop, 2) }},
			)
		case 2: // 技能
			skills := []string{"基础剑法 Lv.5", "破甲连斩 Lv.3", "气劲护体 Lv.4", "轻功疾步 Lv.3", "无双必杀 Lv.2"}
			for i, sk := range skills {
				sName := sk
				w.overlayBtns = append(w.overlayBtns, uiRectBtn{
					x: 214, y: 158 + i*48, w: 78, h: 24, label: "升级(-5)", style: 1,
					onTap: func() { w.srv.UpgradeSkill(sName) },
				})
			}
		case 3: // 称号 (from real titles/titles.json!)
			titles := w.srv.Content().Titles
			if len(titles) == 0 {
				titles = []server.TitleDef{{ID: 1, Name: "给力！", Value1: 15}, {ID: 28, Name: "狂战士", Value1: 5}}
			}
			maxShow := min(6, len(titles))
			for i := 0; i < maxShow; i++ {
				tName := titles[i].Name
				st := 0
				lbl := "佩戴"
				if ch.ActiveTitle == tName {
					st = 1
					lbl = "已佩戴"
				}
				w.overlayBtns = append(w.overlayBtns, uiRectBtn{
					x: 222, y: 136 + i*44, w: 70, h: 24, label: lbl, style: st,
					onTap: func() {
						w.srv.EquipTitle(tName)
						w.rebuildOverlayBtns()
					},
				})
			}
		}

	case overlayBag:
		w.addCloseXBtn(px, py, pw)
		w.addTabs([]string{"背包1", "背包2", "仓库"}, 92)
		for slot := 0; slot < 20; slot++ {
			sIdx := slot
			col := slot % 5
			row := slot / 5
			w.overlayBtns = append(w.overlayBtns, uiRectBtn{
				x: 32 + col*52, y: 186 + row*48, w: 42, h: 42,
				iconSet: 701, iconFrame: 42,
				onTap: func() { w.bagSelIdx = sIdx },
			})
		}
		w.overlayBtns = append(w.overlayBtns,
			uiRectBtn{x: 20, y: 454, w: 90, h: 28, label: "使用/装备", style: 1, onTap: func() {
				idx := w.overlayTab*20 + w.bagSelIdx
				if w.srv.UseBagItem(idx) {
					w.SyncFromServer()
				}
			}},
			uiRectBtn{x: 116, y: 454, w: 84, h: 28, label: "前往商店", style: 0, onTap: func() {
				w.openOverlayTab(overlayShop, 0)
			}},
			uiRectBtn{x: 206, y: 454, w: 94, h: 28, label: "丢弃物品", style: 4, onTap: func() {
				idx := w.overlayTab*20 + w.bagSelIdx
				w.srv.DiscardBagItem(idx)
			}},
		)

	case overlayShop:
		w.addCloseXBtn(px, py, pw)
		w.addTabs([]string{"药品杂货", "热门商城", "装备补给"}, 92)
		tab := w.overlayTab
		if tab < 0 || tab >= len(shopCatalogs) {
			tab = 0
		}
		list := shopCatalogs[tab]
		if w.overlaySel < 0 || w.overlaySel >= len(list) {
			w.overlaySel = 0
		}
		// Authentic 42.ui top quick-buy buttons (买1 / 买10 / 买99!)
		buyNow := func(qty int) {
			if w.overlaySel >= 0 && w.overlaySel < len(list) {
				entry := list[w.overlaySel]
				w.srv.BuyShopItem(entry.Item, qty, entry.Currency, entry.UnitPrice)
			}
		}
		w.overlayBtns = append(w.overlayBtns,
			uiRectBtn{x: 162, y: 148, w: 42, h: 24, label: "买1", style: 0, onTap: func() { buyNow(1) }},
			uiRectBtn{x: 208, y: 148, w: 42, h: 24, label: "买10", style: 0, onTap: func() { buyNow(10) }},
			uiRectBtn{x: 254, y: 148, w: 42, h: 24, label: "买99", style: 1, onTap: func() { buyNow(99) }},
		)
		for i := range list {
			idx := i
			w.overlayBtns = append(w.overlayBtns, uiRectBtn{
				x: 22, y: 186 + i*44, w: 276, h: 38, label: "", style: 2,
				onTap: func() { w.overlaySel = idx },
			})
		}

	case overlayQuest:
		w.addCloseXBtn(px, py, pw)
		w.addTabs([]string{"当前任务", "日常任务"}, 92)
		if w.overlayTab == 0 {
			quests := []struct {
				title string
				mapID int
				gx, gy int
			}{
				{"[主线] 拜访新月古镇财神爷", 14, 20, 12},
				{"[主线] 前往新月古镇武器商", 5, 16, 15},
				{"[主线] 初探新手村与百草林", 1, 19, 15},
				{"[支线] 挑战太阳城试炼广场", 960, 25, 20},
				{"[支线] 探索主墓室深处", 818, 20, 15},
			}
			for i, q := range quests {
				qc := q
				w.overlayBtns = append(w.overlayBtns, uiRectBtn{
					x: 224, y: 138 + i*54, w: 68, h: 26, label: "寻路前往", style: 1,
					onTap: func() {
						w.overlay = overlayNone
						if ch.MapID != qc.mapID {
							_ = w.srv.Teleport(qc.mapID, qc.gx, qc.gy)
							w.SyncFromServer()
						} else {
							w.walkToGrid(qc.gx, qc.gy)
						}
					},
				})
			}
		} else {
			tasks := w.srv.Content().DailyTasks
			maxShow := min(5, len(tasks))
			for i := 0; i < maxShow; i++ {
				t := tasks[i]
				w.overlayBtns = append(w.overlayBtns, uiRectBtn{
					x: 224, y: 138 + i*54, w: 68, h: 26, label: "立即前往", style: 1,
					onTap: func() {
						w.overlay = overlayNone
						if err := w.srv.Teleport(t.MapID, t.PX, t.PY); err == nil {
							w.SyncFromServer()
						}
					},
				})
			}
		}

	case overlayPet:
		w.addCloseXBtn(px, py, pw)
		toggleLbl := "设为出战"
		if ch.PetActive {
			toggleLbl = "召回休息"
		}
		w.overlayBtns = append(w.overlayBtns,
			uiRectBtn{x: 24, y: 312, w: 128, h: 30, label: toggleLbl, style: 1, onTap: func() {
				w.srv.TogglePet()
				w.rebuildOverlayBtns()
			}},
			uiRectBtn{x: 168, y: 312, w: 128, h: 30, label: "喂养升级(-500铜)", style: 0, onTap: func() {
				w.srv.FeedPet()
			}},
		)
		for i, p := range petPresets {
			pc := p
			col := i % 2
			row := i / 2
			st := 2
			if ch.PetSprID == pc.SprID {
				st = 1
			}
			w.overlayBtns = append(w.overlayBtns, uiRectBtn{
				x: 24 + col*140, y: 374 + row*36, w: 132, h: 28, label: pc.Name, style: st,
				onTap: func() {
					w.srv.SwitchPetSprite(pc.SprID, pc.Name)
					w.petSpr = w.getSprite(pc.SprID)
					w.rebuildOverlayBtns()
				},
			})
		}

	case overlayAround:
		w.addCloseXBtn(px, py, pw)
		w.addTabs([]string{"附近NPC", "附近玩家", "本图传送"}, 92)
		y := 130
		shown := 0
		if w.overlayTab == 1 {
			ais := w.srv.LiveAIPlayers()
			for _, ai := range ais {
				aiCopy := ai
				lbl := fmt.Sprintf("Lv.%d %s (%s)", aiCopy.Level, aiCopy.Name, aiCopy.JobName)
				w.overlayBtns = append(w.overlayBtns, uiRectBtn{
					x: 22, y: y, w: 276, h: 30, label: lbl, style: 0,
					onTap: func() {
						w.overlay = overlayNone
						w.walkToGrid(int(aiCopy.PX)/assets.MapTileSize, int(aiCopy.PY)/assets.MapTileSize)
					},
				})
				y += 36
				shown++
				if shown >= 9 {
					break
				}
			}
		} else {
			wantPortal := (w.overlayTab == 2)
			for _, n := range w.srv.CurrentMapNPCs() {
				if n.Icon1 == 0 && n.Name == "" && n.Topic == "" {
					continue
				}
				isPortal := n.NPCType == 3 || len(n.Jump) > 0
				if wantPortal && !isPortal {
					continue
				}
				nCopy := n
				lbl := nCopy.Name
				if lbl == "" {
					lbl = nCopy.Topic
				}
				if lbl == "" {
					lbl = fmt.Sprintf("NPC #%d", nCopy.ID)
				}
				st := 0
				if isPortal {
					st = 1
					lbl = "[传送] " + lbl
				}
				w.overlayBtns = append(w.overlayBtns, uiRectBtn{
					x: 22, y: y, w: 276, h: 30, label: lbl, style: st,
					onTap: func() {
						w.overlay = overlayNone
						w.walkToGrid(nCopy.X, nCopy.Y)
						w.pendingNPC = nCopy.ID
					},
				})
				y += 36
				shown++
				if shown >= 9 {
					break
				}
			}
		}

	case overlayMap:
		w.addCloseXBtn(px, py, pw)
		w.addTabs([]string{"主城广场", "练级野外", "秘境副本"}, 92)
		tab := w.overlayTab
		if tab < 0 || tab >= len(worldMapRegions) {
			tab = 0
		}
		items := worldMapRegions[tab].Items
		for i, wp := range items {
			wpCopy := wp
			col := i % 2
			row := i / 2
			st := 0
			if ch.MapID == wpCopy.MapID {
				st = 1
			}
			w.overlayBtns = append(w.overlayBtns, uiRectBtn{
				x: 24 + col*138, y: 158 + row*42, w: 132, h: 34,
				label: wpCopy.Name, style: st,
				onTap: func() {
					if err := w.srv.Teleport(wpCopy.MapID, wpCopy.GX, wpCopy.GY); err == nil {
						w.overlay = overlayNone
						w.SyncFromServer()
					}
				},
			})
		}

	case overlayCountry:
		w.addCloseXBtn(px, py, pw)
		w.overlayBtns = append(w.overlayBtns,
			uiRectBtn{x: 26, y: 318, w: 268, h: 32, label: "领取每日领地俸禄 (+3000 铜币)", style: 1, onTap: func() {
				w.srv.GMAddCurrency(0, 0, 3000)
			}},
			uiRectBtn{x: 26, y: 362, w: 130, h: 30, label: "返回新月广场", style: 0, onTap: func() {
				if w.srv.Teleport(14, 20, 20) == nil {
					w.overlay = overlayNone
					w.SyncFromServer()
				}
			}},
			uiRectBtn{x: 164, y: 362, w: 130, h: 30, label: "前往太阳城", style: 3, onTap: func() {
				if w.srv.Teleport(960, 25, 20) == nil {
					w.overlay = overlayNone
					w.SyncFromServer()
				}
			}},
		)

	case overlaySocial:
		w.addCloseXBtn(px, py, pw)
		w.addTabs([]string{"附近玩家", "我的好友"}, 92)
		ais := w.srv.LiveAIPlayers()
		maxShow := min(6, len(ais))
		for i := 0; i < maxShow; i++ {
			ai := ais[i]
			w.overlayBtns = append(w.overlayBtns, uiRectBtn{
				x: 222, y: 138 + i*48, w: 70, h: 24, label: "加好友", style: 1,
				onTap: func() {
					w.srv.SendChat("系统", fmt.Sprintf("已向 [%s] 发送好友申请", ai.Name))
				},
			})
		}

	case overlayAchieve:
		w.addCloseXBtn(px, py, pw)
		achs := []struct {
			id   string
			ok   bool
			gold int64
			exp  int64
		}{
			{"ach_first", true, 5000, 3000},
			{"ach_lv10", ch.Level >= 10, 10000, 15000},
			{"ach_rich", ch.Gold >= 100000, 20000, 10000},
			{"ach_power", ch.Level*320+ch.Str*25+ch.Con*20+ch.Int*25+ch.Agi*20 >= 10000, 30000, 30000},
			{"ach_max", ch.Level >= 97, 100000, 0},
		}
		for i, a := range achs {
			ac := a
			claimed := ch.ClaimedAchieves != nil && ch.ClaimedAchieves[ac.id]
			lbl := "未达成"
			st := 2
			if claimed {
				lbl = "已领取"
			} else if ac.ok {
				lbl = "领奖励"
				st = 1
			}
			w.overlayBtns = append(w.overlayBtns, uiRectBtn{
				x: 222, y: 122 + i*62, w: 70, h: 26, label: lbl, style: st,
				onTap: func() {
					if !claimed && ac.ok {
						w.srv.ClaimAchievement(ac.id, ac.gold, ac.exp)
						w.rebuildOverlayBtns()
					}
				},
			})
		}

	case overlayMail:
		w.addCloseXBtn(px, py, pw)
		for i, m := range systemMails {
			mc := m
			claimed := ch.ClaimedMails != nil && ch.ClaimedMails[mc.ID]
			lbl := "领附件"
			st := 1
			if claimed {
				lbl = "已领取"
				st = 2
			}
			w.overlayBtns = append(w.overlayBtns, uiRectBtn{
				x: 222, y: 128 + i*96, w: 70, h: 26, label: lbl, style: st,
				onTap: func() {
					if !claimed {
						w.srv.ClaimMail(mc.ID, mc.Gold, mc.Bonus)
						w.rebuildOverlayBtns()
					}
				},
			})
		}

	case overlayChat:
		w.addCloseXBtn(px, py, pw)
		w.addTabs([]string{"全部", "世界", "当前", "系统"}, 92)
		phrases := []string{"大家好！", "求组队刷副本！", "新月广场逛街中", "60FPS原生版真丝滑"}
		chNames := []string{"世界", "世界", "当前", "世界"}
		for i, ph := range phrases {
			pText := ph
			cName := chNames[i]
			col := i % 2
			row := i / 2
			w.overlayBtns = append(w.overlayBtns, uiRectBtn{
				x: 20 + col*142, y: 404 + row*36, w: 138, h: 28, label: pText, style: 0,
				onTap: func() { w.srv.SendChat(cName, pText) },
			})
		}

	case overlayActivity:
		w.addCloseXBtn(px, py, pw)
		w.addTabs([]string{"每日日常", "消费返利", "七日签到"}, 92)
		switch w.overlayTab {
		case 0:
			tasks := w.srv.Content().DailyTasks
			maxShow := min(5, len(tasks))
			for i := 0; i < maxShow; i++ {
				t := tasks[i]
				w.overlayBtns = append(w.overlayBtns, uiRectBtn{
					x: 224, y: 138 + i*54, w: 68, h: 26, label: "前往", style: 1,
					onTap: func() {
						w.overlay = overlayNone
						if w.srv.Teleport(t.MapID, t.PX, t.PY) == nil {
							w.SyncFromServer()
						}
					},
				})
			}
		case 1:
			w.overlayBtns = append(w.overlayBtns,
				uiRectBtn{x: 26, y: 310, w: 268, h: 32, label: "前往热门商城选购", style: 1, onTap: func() {
					w.openOverlayTab(overlayShop, 1)
				}},
			)
		case 2:
			w.overlayBtns = append(w.overlayBtns,
				uiRectBtn{x: 60, y: 394, w: 200, h: 34, label: fmt.Sprintf("立即签到 (%d/7天)", ch.SignedDays), style: 1, onTap: func() {
					w.srv.DailySignIn()
					w.rebuildOverlayBtns()
				}},
			)
		}

	case overlaySystem:
		w.addCloseXBtn(px, py, pw)
		gridLbl := "碰撞格显示: 关"
		if w.mapRender.ShowGrid {
			gridLbl = "碰撞格显示: 开"
		}
		fpsLbl := "性能状态栏: 关"
		if w.showPerfHUD {
			fpsLbl = "性能状态栏: 开"
		}
		w.overlayBtns = append(w.overlayBtns,
			uiRectBtn{x: 26, y: 118, w: 268, h: 32, label: gridLbl, style: 0, onTap: func() {
				w.mapRender.ShowGrid = !w.mapRender.ShowGrid
				w.rebuildOverlayBtns()
			}},
			uiRectBtn{x: 26, y: 160, w: 268, h: 32, label: fpsLbl, style: 0, onTap: func() {
				w.showPerfHUD = !w.showPerfHUD
				w.rebuildOverlayBtns()
			}},
			uiRectBtn{x: 26, y: 202, w: 268, h: 32, label: "立即保存单机存档", style: 1, onTap: func() {
				w.srv.SaveNow()
				w.srv.SendChat("系统", "单机存档已手动保存至 saves/save.json")
			}},
			uiRectBtn{x: 26, y: 244, w: 268, h: 32, label: "打开 GM 控制台 / Mods 规则", style: 3, onTap: func() {
				w.openOverlay(overlayGM)
			}},
			uiRectBtn{x: 26, y: 286, w: 268, h: 32, label: "打开 Phase 1 资源调试器", style: 2, onTap: func() {
				w.overlay = overlayNone
				if w.onOpenDebug != nil {
					w.onOpenDebug()
				}
			}},
			uiRectBtn{x: 26, y: 344, w: 268, h: 32, label: "返回登录 / 切换角色", style: 4, onTap: func() {
				w.srv.SaveNow()
				w.overlay = overlayNone
				if w.onBackLogin != nil {
					w.onBackLogin()
				}
			}},
		)

	case overlayGM:
		w.addCloseXBtn(px, py, pw)
		w.overlayBtns = append(w.overlayBtns,
			uiRectBtn{x: 24, y: 126, w: 132, h: 30, label: "+10万全货币", style: 1, onTap: func() {
				w.srv.GMAddCurrency(100000, 100000, 100000)
			}},
			uiRectBtn{x: 164, y: 126, w: 132, h: 30, label: "+5万经验", style: 0, onTap: func() {
				w.srv.GMAddExp(50000)
			}},
			uiRectBtn{x: 24, y: 164, w: 86, h: 28, label: "30级", style: 0, onTap: func() { w.srv.GMSetLevel(30) }},
			uiRectBtn{x: 117, y: 164, w: 86, h: 28, label: "60级", style: 0, onTap: func() { w.srv.GMSetLevel(60) }},
			uiRectBtn{x: 210, y: 164, w: 86, h: 28, label: "满级97", style: 1, onTap: func() { w.srv.GMSetLevel(w.srv.Rules().LevelCap) }},
			uiRectBtn{x: 24, y: 224, w: 63, h: 28, label: "1x", style: 2, onTap: func() { w.setExpMult(1.0) }},
			uiRectBtn{x: 93, y: 224, w: 63, h: 28, label: "2x", style: 2, onTap: func() { w.setExpMult(2.0) }},
			uiRectBtn{x: 162, y: 224, w: 63, h: 28, label: "5x", style: 0, onTap: func() { w.setExpMult(5.0) }},
			uiRectBtn{x: 231, y: 224, w: 65, h: 28, label: "10x", style: 1, onTap: func() { w.setExpMult(10.0) }},
			uiRectBtn{x: 24, y: 262, w: 132, h: 28, label: "热重载 mods", style: 0, onTap: func() { w.srv.GMReloadRules() }},
			uiRectBtn{x: 164, y: 262, w: 132, h: 28, label: "碰撞格开关", style: 2, onTap: func() {
				w.mapRender.ShowGrid = !w.mapRender.ShowGrid
			}},
			uiRectBtn{x: 24, y: 300, w: 132, h: 28, label: "去新月广场", style: 3, onTap: func() {
				if w.srv.Teleport(14, 20, 20) == nil {
					w.overlay = overlayNone
					w.SyncFromServer()
				}
			}},
			uiRectBtn{x: 164, y: 300, w: 132, h: 28, label: "去太阳城", style: 3, onTap: func() {
				if w.srv.Teleport(960, 25, 20) == nil {
					w.overlay = overlayNone
					w.SyncFromServer()
				}
			}},
			uiRectBtn{x: 24, y: 338, w: 272, h: 28, label: "打开 Phase 1 资源调试器", style: 2, onTap: func() {
				w.overlay = overlayNone
				if w.onOpenDebug != nil {
					w.onOpenDebug()
				}
			}},
		)
	}
}

func (w *WorldScene) drawActiveOverlay(screen *ebiten.Image, ch *server.Character) {
	if w.overlay == overlayNone {
		return
	}
	fb := renderer.GetFontBook()
	vector.DrawFilledRect(screen, 0, 0, LogicalWidth, LogicalHeight, color.RGBA{0, 0, 0, 125}, false)
	const px, py, pw, ph = 10, 56, 300, 442

	switch w.overlay {
	case overlayNPC:
		if w.activeDlg == nil {
			return
		}
		drawGoldPanel(screen, w.atlas, 14, 102, LogicalWidth-28, 386, w.activeDlg.Title)
		drawInsetBox(screen, 24, 142, LogicalWidth-48, 120)
		if npcSpr := w.getSprite(w.activeDlg.NPC.Icon1); npcSpr != nil {
			w.atlas.DrawFrameScaled(screen, 701, 48, 32, 152, 56, 56)
			npcSpr.Draw(screen, 60, 200, false)
			fb.DrawWrapped(screen, w.activeDlg.Body, 96, 154, LogicalWidth-128, 11, color.RGBA{238, 244, 255, 255})
		} else {
			fb.DrawWrapped(screen, w.activeDlg.Body, 34, 154, LogicalWidth-68, 12, color.RGBA{238, 244, 255, 255})
		}
		if len(w.activeDlg.Battles) > 0 {
			fb.Draw(screen, fmt.Sprintf("[战斗配置 #%d · 阶段3开放回合制战斗]", w.activeDlg.Battles[0].Ref), 32, 244, 10, color.RGBA{255, 175, 120, 240})
		}

	case overlayChar:
		drawGoldPanel(screen, w.atlas, px, py, pw, ph, "人物信息")
		drawInsetBox(screen, 18, 122, 284, 294)
		switch w.overlayTab {
		case 0: // 属性
			w.atlas.DrawFrameScaled(screen, 701, 48, 28, 132, 60, 60)
			if w.playerSpr != nil {
				w.playerSpr.Draw(screen, 58, 184, false)
			}
			titleStr := ch.Name
			if ch.ActiveTitle != "" {
				titleStr = fmt.Sprintf("【%s】%s", ch.ActiveTitle, ch.Name)
			}
			fb.DrawBorder(screen, titleStr, 96, 134, 12, color.RGBA{255, 228, 130, 255}, color.RGBA{0, 0, 0, 240})
			fb.Draw(screen, fmt.Sprintf("Lv.%d  %s · %s", ch.Level, ch.Race, ch.Job), 96, 154, 11, color.RGBA{175, 220, 255, 255})
			power := ch.Level*320 + ch.Str*25 + ch.Con*20 + ch.Int*25 + ch.Agi*20
			fb.Draw(screen, fmt.Sprintf("战斗力: %d   剩余属性点: %d", power, ch.AttrPts), 96, 174, 10, color.RGBA{255, 200, 105, 255})

			fb.Draw(screen, fmt.Sprintf("生命 HP: %d/%d   魔法 MP: %d/%d", ch.HP, ch.MaxHP, ch.MP, ch.MaxMP), 28, 204, 10, color.RGBA{165, 245, 190, 255})
			fb.Draw(screen, fmt.Sprintf("经验: %d / %d (%.1fx)", ch.Exp, ch.MaxExp, w.srv.Rules().ExpMultiplier), 28, 224, 10, color.RGBA{200, 220, 250, 245})

			fb.Draw(screen, fmt.Sprintf("力量 STR: %d   (物攻 +%d)", ch.Str, ch.Str*4), 28, 252, 11, color.RGBA{255, 232, 210, 255})
			fb.Draw(screen, fmt.Sprintf("体质 CON: %d   (生命 +%d)", ch.Con, ch.Con*15), 28, 282, 11, color.RGBA{210, 255, 215, 255})
			fb.Draw(screen, fmt.Sprintf("智力 INT: %d   (魔攻 +%d)", ch.Int, ch.Int*4), 28, 312, 11, color.RGBA{195, 225, 255, 255})
			fb.Draw(screen, fmt.Sprintf("敏捷 AGI: %d   (闪避 +%d)", ch.Agi, ch.Agi*2), 28, 342, 11, color.RGBA{255, 245, 190, 255})
			fb.Draw(screen, fmt.Sprintf("技能点: %d   等级上限: Lv.%d", ch.SkillPts, w.srv.Rules().LevelCap), 28, 376, 10, color.RGBA{180, 205, 235, 240})
			w.drawCurrencyRow(screen, 22, 424, ch)
		case 1: // 装备
			// Draw buttons first so item icons & highlight render on top
			for _, b := range w.overlayBtns {
				drawGameButton(screen, w.atlas, b)
			}
			// Center character preview
			w.atlas.DrawFrameScaled(screen, 701, 48, 96, 152, 128, 154)
			if w.playerSpr != nil {
				w.playerSpr.Draw(screen, 160, 268, false)
			}
			fb.DrawCentered(screen, fmt.Sprintf("%s Lv.%d", ch.Name, ch.Level), 160, 160, 11, color.RGBA{255, 228, 130, 255}, color.RGBA{0, 0, 0, 240})
			equipIcons := []int{23, 11, 18, 9, 6, 54, 20, 27}
			equipNames := []string{"战神头盔", "精钢胸甲", "赤炎披风", "疾风战靴", "新手圣剑", "十字圣盾", "翡翠项链", "魔力指环"}
			slotPos := [][2]int{
				{26, 134}, {26, 186}, {26, 238}, {26, 290},
				{250, 134}, {250, 186}, {250, 238}, {250, 290},
			}
			for i, pos := range slotPos {
				w.atlas.DrawFrame(screen, 1, equipIcons[i], float64(pos[0]+5), float64(pos[1]+5), assets.TransNone, 20)
				if i == w.overlaySel {
					w.atlas.DrawFrame(screen, 701, 48, float64(pos[0]), float64(pos[1]), assets.TransNone, 20)
				}
			}
			sel := w.overlaySel % len(equipNames)
			fb.Draw(screen, fmt.Sprintf("选中装备: %s (精良 +15 战力)", equipNames[sel]), 28, 354, 11, color.RGBA{255, 230, 145, 255})
			fb.Draw(screen, "提示: 可在背包或装备商店获取更多高阶神装", 28, 380, 10, color.RGBA{180, 205, 235, 230})
			w.drawCurrencyRow(screen, 22, 424, ch)
			return
		case 2: // 技能
			fb.Draw(screen, fmt.Sprintf("当前职业: %s   可用技能点: %d", ch.Job, ch.SkillPts), 28, 130, 11, color.RGBA{255, 226, 130, 255})
			skills := []struct{ name, desc string; icon int }{
				{"基础剑法 Lv.5", "被动 · 武器物理攻击 +15%", 6},
				{"破甲连斩 Lv.3", "主动 · 造成 145% 物理伤害", 4},
				{"气劲护体 Lv.4", "被动 · 最大生命值 +220", 54},
				{"轻功疾步 Lv.3", "被动 · 闪避与出手速度 +12%", 9},
				{"无双必杀 Lv.2", "奥义 · 强力暴击斩杀敌方", 29},
			}
			for i, sk := range skills {
				ry := 152 + i*48
				w.atlas.DrawFrame(screen, 1, sk.icon, 26, float64(ry+2), assets.TransNone, 20)
				fb.Draw(screen, sk.name, 64, float64(ry+2), 11, color.RGBA{255, 238, 165, 255})
				fb.Draw(screen, sk.desc, 64, float64(ry+18), 9, color.RGBA{185, 212, 245, 235})
			}
		case 3: // 称号
			titles := w.srv.Content().Titles
			if len(titles) == 0 {
				titles = []server.TitleDef{{ID: 1, Name: "给力！", Value1: 15}, {ID: 28, Name: "狂战士", Value1: 5}}
			}
			maxShow := min(6, len(titles))
			for i := 0; i < maxShow; i++ {
				t := titles[i]
				ry := 134 + i*44
				w.atlas.DrawFrame(screen, 1, 71, 26, float64(ry), assets.TransNone, 20)
				fb.Draw(screen, fmt.Sprintf("【%s】", t.Name), 64, float64(ry+2), 12, color.RGBA{255, 228, 130, 255})
				fb.Draw(screen, fmt.Sprintf("属性加成: 全属性 +%d", max(5, t.Value1)), 64, float64(ry+19), 9, color.RGBA{160, 240, 190, 235})
			}
		}

	case overlayBag:
		// Authentic 42.ui layout: tabs + selected item header + 5x4 701[42] grid with common/1.png icons + 2.png currencies!
		drawGoldPanel(screen, w.atlas, px, py, pw, ph, "随身背包")
		drawInsetBox(screen, 18, 122, 284, 56)
		w.atlas.DrawFrameScaled(screen, 701, 48, 26, 129, 42, 42)
		realIdx := w.overlayTab*20 + w.bagSelIdx
		if realIdx >= 0 && realIdx < len(ch.Inventory) {
			it := ch.Inventory[realIdx]
			w.atlas.DrawFrame(screen, 1, server.DefaultIconForItem(it), 31, 134, assets.TransNone, 20)
			fb.DrawBorder(screen, fmt.Sprintf("%s  x%d", it.Name, it.Count), 76, 130, 12, color.RGBA{255, 228, 130, 255}, color.RGBA{0, 0, 0, 230})
			desc := it.Desc
			if desc == "" {
				desc = "官方世界OL道具，点击下方使用或装备"
			}
			fb.Draw(screen, desc, 76, 150, 9, color.RGBA{185, 215, 245, 240})
		} else {
			fb.Draw(screen, "点击下方物品槽查看详情与使用", 76, 142, 11, color.RGBA{190, 200, 220, 225})
		}
		for _, b := range w.overlayBtns {
			drawGameButton(screen, w.atlas, b)
		}
		// Render real 32x32 common/1.png item icons inside the 5x4 grid!
		baseIdx := w.overlayTab * 20
		for slot := 0; slot < 20; slot++ {
			idx := baseIdx + slot
			col := slot % 5
			row := slot / 5
			sx := float64(32 + col*52)
			sy := float64(186 + row*48)
			if slot == w.bagSelIdx {
				w.atlas.DrawFrame(screen, 701, 48, sx, sy, assets.TransNone, 20)
			}
			if idx < len(ch.Inventory) {
				it := ch.Inventory[idx]
				w.atlas.DrawFrame(screen, 1, server.DefaultIconForItem(it), sx+5, sy+5, assets.TransNone, 20)
				fb.DrawBorder(screen, fmt.Sprintf("%d", it.Count), sx+22, sy+27, 9, color.RGBA{255, 255, 255, 255}, color.RGBA{0, 0, 0, 255})
			}
		}
		w.drawCurrencyRow(screen, 22, 424, ch)
		return

	case overlayShop:
		// Authentic 42.ui shop layout: header item + 买1/买10/买99 + item rows with real common/1.png icons + 2.png currencies!
		drawGoldPanel(screen, w.atlas, px, py, pw, ph, "商城与药品店")
		drawInsetBox(screen, 18, 122, 284, 56)
		tab := w.overlayTab
		if tab < 0 || tab >= len(shopCatalogs) {
			tab = 0
		}
		list := shopCatalogs[tab]
		if w.overlaySel >= 0 && w.overlaySel < len(list) {
			sel := list[w.overlaySel]
			w.atlas.DrawFrameScaled(screen, 701, 48, 24, 129, 42, 42)
			w.atlas.DrawFrame(screen, 1, sel.Item.IconIdx, 29, 134, assets.TransNone, 20)
			fb.DrawBorder(screen, sel.Item.Name, 72, 128, 11, color.RGBA{255, 228, 130, 255}, color.RGBA{0, 0, 0, 230})
			fb.Draw(screen, sel.Item.Desc, 72, 148, 9, color.RGBA{185, 215, 245, 235})
		}
		for _, b := range w.overlayBtns {
			drawGameButton(screen, w.atlas, b)
		}
		for i, entry := range list {
			ry := 186 + i*44
			if i == w.overlaySel {
				vector.StrokeRect(screen, 22.5, float32(ry)+0.5, 275, 37, 1.5, color.RGBA{255, 214, 96, 255}, false)
			}
			w.atlas.DrawFrame(screen, 1, entry.Item.IconIdx, 28, float64(ry+3), assets.TransNone, 20)
			fb.Draw(screen, entry.Item.Name, 66, float64(ry+4), 11, color.RGBA{255, 242, 195, 255})
			fb.Draw(screen, entry.Item.Desc, 66, float64(ry+20), 9, color.RGBA{175, 200, 230, 225})
			coinFrame := 2
			if entry.Currency == "gold" {
				coinFrame = 0
			} else if entry.Currency == "silver" {
				coinFrame = 1
			}
			w.atlas.DrawFrame(screen, 2, coinFrame, 216, float64(ry+8), assets.TransNone, 20)
			fb.DrawBorder(screen, fmt.Sprintf("%d", entry.UnitPrice), 240, float64(ry+12), 11, color.RGBA{255, 230, 125, 255}, color.RGBA{0, 0, 0, 240})
		}
		w.drawCurrencyRow(screen, 22, 424, ch)
		return

	case overlayQuest:
		drawGoldPanel(screen, w.atlas, px, py, pw, ph, "任务日志")
		drawInsetBox(screen, 18, 122, 284, 326)
		if w.overlayTab == 0 {
			quests := []struct{ title, sub string }{
				{"[主线] 拜访新月古镇财神爷", "目标: 新月古镇广场 (20,12)  奖励: 黄金+5000"},
				{"[主线] 打造趁手兵器", "目标: 新月古镇武器商 (16,15)  奖励: 经验+8000"},
				{"[主线] 重返新手村", "目标: 新手村 (19,15)  奖励: 金创药x10"},
				{"[支线] 太阳城荣耀试炼", "目标: 太阳城广场 (25,20)  奖励: 称号+经验"},
				{"[支线] 探秘主墓室", "目标: 主墓室 (20,15)  奖励: 强化红晶石x5"},
			}
			for i, q := range quests {
				ry := 134 + i*54
				fb.Draw(screen, q.title, 28, float64(ry), 11, color.RGBA{255, 230, 130, 255})
				fb.Draw(screen, q.sub, 28, float64(ry+18), 9, color.RGBA{185, 215, 245, 235})
			}
		} else {
			tasks := w.srv.Content().DailyTasks
			maxShow := min(5, len(tasks))
			for i := 0; i < maxShow; i++ {
				t := tasks[i]
				ry := 134 + i*54
				fb.Draw(screen, fmt.Sprintf("[%s] %s", t.H5TypeName, t.Name), 28, float64(ry), 11, color.RGBA{255, 230, 130, 255})
				fb.Draw(screen, fmt.Sprintf("推荐 Lv.%d · 地点: %s (%d,%d)", t.ProposalLevel, w.srv.Content().MapDisplayName(t.MapID), t.PX, t.PY), 28, float64(ry+18), 9, color.RGBA{175, 235, 195, 235})
			}
		}

	case overlayPet:
		drawGoldPanel(screen, w.atlas, px, py, pw, ph, "宠物伙伴")
		drawInsetBox(screen, 18, 96, 284, 206)
		w.atlas.DrawFrameScaled(screen, 701, 48, 28, 108, 76, 86)
		if w.petSpr != nil {
			w.petSpr.Draw(screen, 66, 178, false)
		}
		status := "出战中"
		stClr := color.RGBA{130, 255, 160, 255}
		if !ch.PetActive {
			status = "休息中"
			stClr = color.RGBA{200, 205, 220, 220}
		}
		fb.DrawBorder(screen, fmt.Sprintf("%s  Lv.%d", ch.PetName, ch.PetLevel), 114, 110, 13, color.RGBA{255, 228, 130, 255}, color.RGBA{0, 0, 0, 240})
		fb.Draw(screen, "状态: "+status, 114, 132, 11, stClr)
		// Official metallic pet bars (common/707.png)
		w.atlas.DrawFrame(screen, 707, 1, 114, 154, assets.TransNone, 20)
		w.atlas.DrawFrameClippedW(screen, 707, 2, 117, 157, 1.0)
		w.atlas.DrawFrame(screen, 707, 1, 114, 168, assets.TransNone, 20)
		w.atlas.DrawFrameClippedW(screen, 707, 3, 117, 171, 0.9)
		w.atlas.DrawFrame(screen, 707, 1, 114, 182, assets.TransNone, 20)
		w.atlas.DrawFrameClippedW(screen, 707, 4, 117, 185, 0.6)
		fb.Draw(screen, fmt.Sprintf("物攻: %d   魔攻: %d   防御: %d", ch.PetLevel*38+120, ch.PetLevel*32+95, ch.PetLevel*24+80), 28, 212, 11, color.RGBA{230, 240, 255, 255})
		fb.Draw(screen, "天赋技能: 疾风连击 / 忠心护主 / 战意鼓舞", 28, 238, 10, color.RGBA{185, 220, 255, 240})
		fb.Draw(screen, "提示: 宠物会随角色一同升级，也可喂养烤肉快速成长", 28, 266, 9, color.RGBA{175, 195, 225, 220})
		fb.Draw(screen, "切换出战宠物模型 (官方 SPR #500~504):", 24, 354, 10, color.RGBA{255, 225, 135, 255})

	case overlayAround:
		drawGoldPanel(screen, w.atlas, px, py, pw, ph, "周围列表")
		drawInsetBox(screen, 18, 122, 284, 362)

	case overlayMap:
		drawGoldPanel(screen, w.atlas, px, py, pw, ph, "世界地图 · 全317图传送")
		fb.Draw(screen, fmt.Sprintf("当前位置: %s (Map #%d · %d,%d)", w.srv.Content().MapDisplayName(ch.MapID), ch.MapID, ch.GX, ch.GY), 22, 126, 10, color.RGBA{155, 245, 195, 255})
		fb.Draw(screen, "点击下方地点立即传送 (支持全服317张官版地图):", 22, 142, 9, color.RGBA{185, 212, 245, 230})

	case overlayCountry:
		drawGoldPanel(screen, w.atlas, px, py, pw, ph, "领地与国家")
		drawInsetBox(screen, 18, 98, 284, 206)
		w.atlas.DrawFrame(screen, 508, 10, 28, 110, assets.TransNone, 20)
		fb.DrawBorder(screen, "新月圣殿领地 (Lv.5)", 76, 112, 13, color.RGBA{255, 228, 130, 255}, color.RGBA{0, 0, 0, 240})
		fb.Draw(screen, "领主: 冒险者同盟 · 繁荣度: 98,500", 76, 134, 10, color.RGBA{165, 245, 195, 245})
		fb.Draw(screen, "城防等级: 5级 (稳固)", 30, 174, 11, color.RGBA{225, 238, 255, 255})
		fb.Draw(screen, "国库税收: 每日可领取领地俸禄与补给", 30, 202, 11, color.RGBA{225, 238, 255, 255})
		fb.Draw(screen, "领地建筑: 广场 / 交易所 / 铁匠铺 / 传送阵", 30, 230, 10, color.RGBA{185, 215, 245, 235})
		fb.Draw(screen, "城战系统将在阶段 5 深度开放", 30, 262, 10, color.RGBA{255, 195, 125, 230})

	case overlaySocial:
		drawGoldPanel(screen, w.atlas, px, py, pw, ph, "社交与好友")
		drawInsetBox(screen, 18, 122, 284, 356)
		ais := w.srv.LiveAIPlayers()
		if len(ais) == 0 {
			fb.Draw(screen, "当前地图暂无其他在线玩家", 36, 150, 11, color.RGBA{190, 205, 225, 230})
		} else {
			maxShow := min(6, len(ais))
			for i := 0; i < maxShow; i++ {
				ai := ais[i]
				ry := 134 + i*48
				fb.Draw(screen, fmt.Sprintf("%s  (Lv.%d %s)", ai.Name, ai.Level, ai.JobName), 28, float64(ry+2), 11, color.RGBA{255, 238, 170, 255})
				dist := int(math.Hypot(ai.PX-w.playerPX, ai.PY-w.playerPY) / assets.MapTileSize)
				fb.Draw(screen, fmt.Sprintf("状态: 在线闲逛 · 距离 %d 格", dist), 28, float64(ry+20), 9, color.RGBA{165, 235, 195, 230})
			}
		}

	case overlayAchieve:
		drawGoldPanel(screen, w.atlas, px, py, pw, ph, "成就殿堂")
		drawInsetBox(screen, 18, 98, 284, 344)
		achs := []struct{ name, desc string }{
			{"初入世界", "创建角色并踏入世界OL  [奖: 5000金+3000经验]"},
			{"崭露头角", "角色等级达到 Lv.10  [奖: 1万金+1.5万经验]"},
			{"富甲一方", "持有黄金达到 100,000  [奖: 2万金+1万经验]"},
			{"战力破万", "综合战斗力突破 10,000  [奖: 3万金+3万经验]"},
			{"满级传说", "修炼至满级 Lv.97  [奖: 10万黄金]"},
		}
		for i, a := range achs {
			ry := 114 + i*62
			w.atlas.DrawFrame(screen, 1, 71, 24, float64(ry+4), assets.TransNone, 20)
			fb.Draw(screen, a.name, 62, float64(ry+4), 12, color.RGBA{255, 228, 130, 255})
			fb.Draw(screen, a.desc, 62, float64(ry+22), 9, color.RGBA{185, 215, 245, 235})
		}
		w.drawCurrencyRow(screen, 22, 456, ch)

	case overlayMail:
		drawGoldPanel(screen, w.atlas, px, py, pw, ph, "游戏邮箱")
		drawInsetBox(screen, 18, 98, 284, 344)
		for i, m := range systemMails {
			ry := 112 + i*96
			w.atlas.DrawFrame(screen, 1, 44, 26, float64(ry+8), assets.TransNone, 20)
			fb.Draw(screen, m.Title, 64, float64(ry+4), 12, color.RGBA{255, 228, 130, 255})
			fb.DrawWrapped(screen, m.Body, 64, float64(ry+24), 152, 9, color.RGBA{200, 220, 245, 235})
			fb.Draw(screen, fmt.Sprintf("附件: 黄金+%d + %s", m.Gold, m.Bonus.Name), 64, float64(ry+62), 9, color.RGBA{150, 245, 185, 245})
		}
		w.drawCurrencyRow(screen, 22, 456, ch)

	case overlayChat:
		drawGoldPanel(screen, w.atlas, px, py, pw, ph, "聊天频道")
		drawInsetBox(screen, 18, 122, 284, 272)
		chNames := []string{"全部", "世界", "当前", "系统"}
		curCh := chNames[w.overlayTab%len(chNames)]
		msgs := w.srv.ChatMessages(curCh)
		start := 0
		if len(msgs) > 9 {
			start = len(msgs) - 9
		}
		y := 130.0
		for _, m := range msgs[start:] {
			clr := color.RGBA{235, 242, 255, 255}
			if m.Channel == "系统" {
				clr = color.RGBA{255, 215, 110, 255}
			} else if m.Channel == "世界" {
				clr = color.RGBA{135, 235, 255, 255}
			}
			fb.Draw(screen, fmt.Sprintf("[%s]%s: %s", m.Channel, m.Sender, m.Text), 24, y, 10, clr)
			y += 28
		}

	case overlayActivity:
		drawGoldPanel(screen, w.atlas, px, py, pw, ph, "活动与福利大厅")
		drawInsetBox(screen, 18, 122, 284, 336)
		switch w.overlayTab {
		case 0:
			tasks := w.srv.Content().DailyTasks
			maxShow := min(5, len(tasks))
			for i := 0; i < maxShow; i++ {
				t := tasks[i]
				ry := 134 + i*54
				fb.Draw(screen, fmt.Sprintf("%s (Lv.%d)", t.Name, t.ProposalLevel), 28, float64(ry), 11, color.RGBA{255, 230, 130, 255})
				fb.Draw(screen, fmt.Sprintf("目标: %s · 每日 %d 次", w.srv.Content().MapDisplayName(t.MapID), max(1, t.FrequencyMax)), 28, float64(ry+18), 9, color.RGBA{175, 235, 195, 235})
			}
		case 1:
			fb.DrawBorder(screen, "消费返利 · 单机零氪爽玩版", 32, 146, 12, color.RGBA{255, 228, 130, 255}, color.RGBA{0, 0, 0, 240})
			fb.Draw(screen, fmt.Sprintf("当前持有黄金: %d", ch.Gold), 32, 180, 11, color.RGBA{255, 235, 160, 255})
			fb.Draw(screen, fmt.Sprintf("当前持有金叶: %d", ch.Silver), 32, 206, 11, color.RGBA{235, 220, 165, 255})
			fb.Draw(screen, fmt.Sprintf("当前持有铜币: %d", ch.Coins), 32, 232, 11, color.RGBA{220, 200, 185, 255})
			fb.Draw(screen, "单机版所有货币均可通过日常/邮箱/GM自由获取！", 32, 268, 10, color.RGBA{165, 240, 190, 240})
		case 2:
			fb.Draw(screen, fmt.Sprintf("七日累积签到进度: %d / 7 天", ch.SignedDays), 30, 136, 12, color.RGBA{255, 228, 130, 255})
			for d := 0; d < 7; d++ {
				col := d % 4
				row := d / 4
				sx := 26 + col*68
				sy := 168 + row*104
				frame := 42
				if d < ch.SignedDays {
					frame = 48
				}
				w.atlas.DrawFrameScaled(screen, 701, frame, float64(sx), float64(sy), 60, 86)
				w.atlas.DrawFrame(screen, 1, 73, float64(sx+14), float64(sy+12), assets.TransNone, 20)
				lbl := fmt.Sprintf("第%d天", d+1)
				if d < ch.SignedDays {
					lbl = "已签"
				}
				fb.DrawCentered(screen, lbl, float64(sx+30), float64(sy+50), 10, color.RGBA{255, 236, 155, 255}, color.RGBA{0, 0, 0, 240})
				fb.DrawCentered(screen, fmt.Sprintf("%d金", (d+1)*2000), float64(sx+30), float64(sy+66), 9, color.RGBA{185, 245, 200, 255}, color.RGBA{0, 0, 0, 240})
			}
		}

	case overlaySystem:
		drawGoldPanel(screen, w.atlas, px, py, pw, ph, "系统设置")
		fb.DrawCentered(screen, "世界OL · Native 60FPS (ARM64 iOS / Windows)", LogicalWidth/2, 412, 10, color.RGBA{180, 210, 245, 235}, color.RGBA{0, 0, 0, 240})
		fb.DrawCentered(screen, "317 张官版地图 · 595 个 NPC 模型全就绪", LogicalWidth/2, 434, 10, color.RGBA{155, 240, 190, 235}, color.RGBA{0, 0, 0, 240})

	case overlayGM:
		r := w.srv.Rules()
		drawGoldPanel(screen, w.atlas, px, py, pw, ph, "GM 控制台 · 二开热配置")
		fb.Draw(screen, fmt.Sprintf("规则: 经验 %.1fx | 掉率 %.1fx | 上限 Lv.%d", r.ExpMultiplier, r.DropMultiplier, r.LevelCap), 24, 102, 10, color.RGBA{150, 245, 185, 255})
		fb.Draw(screen, "实时切换 mods/rules.json 经验倍率:", 24, 202, 11, color.RGBA{255, 224, 130, 255})
		if w.gmURL != "" {
			fb.Draw(screen, "网页GM: "+w.gmURL, 24, 386, 10, color.RGBA{135, 215, 255, 245})
			fb.Draw(screen, "(浏览器 / iOS内嵌GM页实时同步)", 24, 404, 10, color.RGBA{175, 190, 215, 220})
		}
		w.drawCurrencyRow(screen, 22, 444, ch)
	}

	for _, b := range w.overlayBtns {
		drawGameButton(screen, w.atlas, b)
	}
}
