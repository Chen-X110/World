package server

import (
	"fmt"
	"sort"
	"strings"
)

// DefaultIconForItem returns a sensible official common/1.png frame index for legacy saves.
func DefaultIconForItem(it BagItem) int {
	if it.IconIdx > 0 {
		return it.IconIdx
	}
	switch {
	case strings.Contains(it.Name, "经验"):
		return 73
	case strings.Contains(it.Name, "回城"):
		return 26
	case strings.Contains(it.Name, "金创") || strings.Contains(it.Name, "红药"):
		return 17
	case strings.Contains(it.Name, "甘露") || strings.Contains(it.Name, "魔") || strings.Contains(it.Name, "蓝药"):
		return 64
	case strings.Contains(it.Name, "烤肉") || strings.Contains(it.Name, "口粮"):
		return 69
	case strings.Contains(it.Name, "剑") || strings.Contains(it.Name, "刀"):
		return 6
	case strings.Contains(it.Name, "盾"):
		return 54
	case strings.Contains(it.Name, "强化"):
		return 34
	case strings.Contains(it.Name, "礼") || strings.Contains(it.Name, "箱"):
		return 7
	case strings.Contains(it.Name, "蛋"):
		return 53
	default:
		return 28
	}
}

// buildStarterInventory builds an authentic starter bag directly from reference305/items.json.
func buildStarterInventory(db *ContentDB) []BagItem {
	type spec struct {
		id    int
		count int
	}
	realIDs := []spec{
		{22, 50},    // 活力药草
		{21, 20},    // 治疗药水
		{351, 15},   // 法力药水
		{40003, 10}, // 传送石
		{2056, 1},   // 百炼银龙剑 (单手剑 icon=8030)
		{20711, 1},  // 虎啸长刀 (双手刀 icon=8197)
		{20003, 1},  // 宽宏之杖 (法杖 icon=8397)
		{20512, 1},  // 击天长弓 (长弓 icon=8652)
		{747, 1},    // 圣诞衣服 (胸 icon=6137)
		{748, 1},    // 圣诞长裤 (裤 icon=7089)
		{749, 1},    // 圣诞帽 (头 icon=10077)
		{2017, 1},   // 萍踪护肩 (肩 icon=4027)
		{13510, 1},  // 侠义披风 (背 icon=5001)
		{31000, 1},  // 白狼 (坐骑 icon=14017)
		{31001, 1},  // 猛虎坐骑 (坐骑 icon=14009)
		{9002, 1},   // 御风护手
		{9004, 1},   // 御风护腰
		{9006, 1},   // 御风软靴
		{11648, 1},  // MJ魔戒
		{14003, 1},  // 力量项链
		{3192, 1},   // 战士秘卷-钢铁意志
		{40021, 5},  // 装备强化卷
	}
	out := make([]BagItem, 0, len(realIDs))
	if db != nil && len(db.Items) > 0 {
		for _, sp := range realIDs {
			if def := db.GetItemDef(sp.id); def != nil {
				bi := BagItemFromDef(def, sp.count)
				if sp.id == 2056 {
					bi.Star = 5
					bi.GemCount = 3
				} else if sp.id == 747 || sp.id == 20711 {
					bi.Star = 3
					bi.GemCount = 1
				}
				out = append(out, bi)
			}
		}
	}
	if len(out) == 0 {
		out = append(out, BagItem{ID: 22, Name: "活力药草", Count: 50, IconIdx: 37, Type: 28, Grade: 2, Kind: "consumable"})
	}
	return out
}

func buildStarterEquipped(db *ContentDB) map[int]BagItem {
	eq := make(map[int]BagItem, 4)
	if db == nil {
		return eq
	}
	// Starter authentic gear worn on paper-doll (slot 8=weapon, 5=clothes, 12=trousers)
	for slot, id := range map[int]int{
		8:  20300, // 青铜剑 (8001)
		5:  2101,  // 云卿锦袍 (6082)
		12: 2009,  // 萍踪护腿 (7049)
	} {
		if def := db.GetItemDef(id); def != nil {
			eq[slot] = BagItemFromDef(def, 1)
		}
	}
	return eq
}

func buildStarterStorage(db *ContentDB) []BagItem {
	out := make([]BagItem, 0, 4)
	if db == nil {
		return out
	}
	for _, sp := range []struct{ id, cnt int }{{15000, 1}, {13512, 1}, {31002, 1}, {1000, 20}} {
		if def := db.GetItemDef(sp.id); def != nil {
			out = append(out, BagItemFromDef(def, sp.cnt))
		}
	}
	return out
}

func enrichBagItem(it *BagItem, db *ContentDB) {
	if it == nil {
		return
	}
	if db != nil {
		if def := db.GetItemDef(it.ID); def != nil {
			it.Name = def.Name
			it.Type = def.Type
			it.Grade = def.Grade
			it.EquipIcon = def.Icon
			it.Price = def.Price
			it.IconIdx = CommonBagIcon(def)
			if IsEquippableType(def.Type) {
				it.Kind = "equip"
			} else if def.Type == 25 || def.Type == 29 || def.Type == 30 || def.Type == 33 {
				it.Kind = "material"
			} else {
				it.Kind = "consumable"
			}
			if it.Desc == "" {
				it.Desc = def.Info
			}
			return
		}
	}
	if it.IconIdx == 0 {
		it.IconIdx = DefaultIconForItem(*it)
	}
}

func ensureCharExtra(c *Character, db *ContentDB) {
	if c == nil {
		return
	}
	if c.PetName == "" {
		c.PetName = "苍穹神鹰"
	}
	if c.PetSprID <= 0 {
		c.PetSprID = 500
		c.PetActive = true
	}
	if c.PetLevel <= 0 {
		c.PetLevel = 9
	}
	if c.ClaimedMails == nil {
		c.ClaimedMails = map[string]bool{}
	}
	if c.ClaimedAchieves == nil {
		c.ClaimedAchieves = map[string]bool{}
	}
	if len(c.QuestLog) == 0 {
		// Default quest log mirrors the reference account: one completed
		// 主线任务 in the 37.ui 任务 panel (逃脱的礼物, mission 1800).
		c.QuestLog = []QuestEntry{{ID: 1800, Name: "逃脱的礼物", Group: "主线任务", Done: true, Step: 1, Total: 1}}
	}
	legacyEquipment := c.Equipped == nil
	if legacyEquipment {
		c.Equipped = buildStarterEquipped(db)
		if c.Equipped == nil {
			c.Equipped = make(map[int]BagItem)
		}
	}
	// Migrate legacy mock starter items (IDs 100156/10001..10004/20001) gracefully by adding real reference305 gear
	hasRealEquip := false
	for i := range c.Inventory {
		enrichBagItem(&c.Inventory[i], db)
		if db != nil && db.GetItemDef(c.Inventory[i].ID) != nil && IsEquippableType(c.Inventory[i].Type) {
			hasRealEquip = true
		}
	}
	if legacyEquipment && !hasRealEquip && db != nil && len(db.Items) > 0 {
		for _, realIt := range buildStarterInventory(db) {
			addItemLocked(c, realIt)
		}
	}
	if c.StoragePages == nil {
		c.StoragePages = make(map[int][]BagItem, 9)
	}
	if len(c.Storage) > 0 && len(c.StoragePages[1]) == 0 {
		c.StoragePages[1] = c.Storage
	}
	if len(c.StoragePages[1]) == 0 && db != nil && len(db.Items) > 0 {
		c.StoragePages[1] = buildStarterStorage(db)
		c.Storage = c.StoragePages[1]
	}
	for slot, eq := range c.Equipped {
		enrichBagItem(&eq, db)
		eq.Binded = true
		c.Equipped[slot] = eq
	}
	for p, list := range c.StoragePages {
		for i := range list {
			enrichBagItem(&list[i], db)
		}
		c.StoragePages[p] = list
	}
	c.Storage = c.StoragePages[1]
}

// AllocateAttr spends 1 AttrPt into str/con/int/agi and updates HP/MP.
func (ws *WorldServer) AllocateAttr(stat string) bool {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	c := ws.activeChar
	if c == nil || c.AttrPts <= 0 {
		ws.setNoticeLocked("当前没有可分配的属性点")
		return false
	}
	before := cloneCharacter(c)
	switch stat {
	case "str":
		c.Str++
	case "con":
		c.Con++
	case "int":
		c.Int++
	case "agi":
		c.Agi++
	default:
		return false
	}
	c.AttrPts--
	recalcCharacterStats(c, ws.content)
	if !ws.persistProgressLocked(c, before) {
		return false
	}
	ws.setNoticeLocked(fmt.Sprintf("属性加点成功 (剩余属性点: %d)", c.AttrPts))
	return true
}

// EquipTitle equips or clears a character title.
func (ws *WorldServer) EquipTitle(title string) {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	c := ws.activeChar
	if c == nil {
		return
	}
	c.ActiveTitle = title
	ws.persistSaveLocked()
	ws.setNoticeLocked(fmt.Sprintf("已佩戴称号: 【%s】", title))
}

func addItemLocked(c *Character, item BagItem) {
	if item.Count <= 0 {
		return
	}
	if item.IconIdx == 0 {
		item.IconIdx = DefaultIconForItem(item)
	}
	for i := range c.Inventory {
		if c.Inventory[i].ID == item.ID && c.Inventory[i].Name == item.Name {
			c.Inventory[i].Count += item.Count
			return
		}
	}
	c.Inventory = append(c.Inventory, item)
}

// UseBagItem uses or equips an item at bag index, applying its real gameplay effect.
func (ws *WorldServer) UseBagItem(idx int) bool {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	c := ws.activeChar
	if c == nil || idx < 0 || idx >= len(c.Inventory) {
		return false
	}
	ensureCharExtra(c, ws.content)
	it := &c.Inventory[idx]
	name := it.Name

	if it.Kind == "equip" || IsEquippableType(it.Type) {
		return ws.equipBagItemLocked(c, idx)
	}

	switch {
	case strings.Contains(name, "经验"):
		scaled := int64(15000.0 * ws.rules.ExpMultiplier)
		c.Exp += scaled
		for c.Level < ws.rules.LevelCap {
			req := ws.content.RequiredExpForLevel(c.Level)
			if req <= 0 || c.Exp < req {
				break
			}
			c.Exp -= req
			c.Level++
			c.AttrPts += 3
			c.SkillPts += c.Level * 10
		}
		recalcCharacterStats(c, ws.content)
		c.HP = c.MaxHP
		c.MP = c.MaxMP
		ws.setNoticeLocked(fmt.Sprintf("使用 %s，经验 +%d (Lv.%d)", name, scaled, c.Level))
	case strings.Contains(name, "回城") || strings.Contains(name, "传送石"):
		_ = ws.enterMapLocked(14, 20, 20)
		ws.setNoticeLocked(fmt.Sprintf("使用 %s，已返回新月古镇广场", name))
	case strings.Contains(name, "金创") || strings.Contains(name, "治疗") || strings.Contains(name, "红药") || strings.Contains(name, "活力药草"):
		c.HP += 500
		if c.HP > c.MaxHP {
			c.HP = c.MaxHP
		}
		ws.setNoticeLocked(fmt.Sprintf("使用 %s，HP 恢复至 %d/%d", name, c.HP, c.MaxHP))
	case strings.Contains(name, "甘露") || strings.Contains(name, "法力") || strings.Contains(name, "蓝药"):
		c.MP += 300
		if c.MP > c.MaxMP {
			c.MP = c.MaxMP
		}
		ws.setNoticeLocked(fmt.Sprintf("使用 %s，MP 恢复至 %d/%d", name, c.MP, c.MaxMP))
	case strings.Contains(name, "烤肉") || strings.Contains(name, "口粮"):
		c.PetLevel++
		ws.setNoticeLocked(fmt.Sprintf("喂养宠物 %s，宠物升至 Lv.%d!", c.PetName, c.PetLevel))
	case it.Type == 31: // 技能书
		c.SkillPts += 25
		ws.setNoticeLocked(fmt.Sprintf("研习 [%s]，技能点 +25 (当前 %d)", name, c.SkillPts))
	default:
		ws.setNoticeLocked(fmt.Sprintf("使用了 %s", name))
	}

	it.Count--
	if it.Count <= 0 {
		c.Inventory = append(c.Inventory[:idx], c.Inventory[idx+1:]...)
	}
	ws.persistSaveLocked()
	return true
}

// EquipBagItem equips an equipment item from bag into its official PlayerBag slot (0..17).
func (ws *WorldServer) EquipBagItem(idx int) bool {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	c := ws.activeChar
	if c == nil || idx < 0 || idx >= len(c.Inventory) {
		return false
	}
	ensureCharExtra(c, ws.content)
	return ws.equipBagItemLocked(c, idx)
}

func (ws *WorldServer) equipBagItemLocked(c *Character, idx int) bool {
	it := c.Inventory[idx]
	slots := EquipSlotsForType(it.Type)
	if len(slots) == 0 {
		ws.setNoticeLocked(fmt.Sprintf("[%s] 无法装备", it.Name))
		return false
	}
	before := cloneCharacter(c)
	if c.Equipped == nil {
		c.Equipped = make(map[int]BagItem, 8)
	}
	// Choose target slot (official PlayerBag.equipItem / equipWeapon rules)
	targetSlot := slots[0]
	if len(slots) == 2 {
		if IsTwoHandWeaponType(it.Type) {
			// Two-hand weapon occupies slot 8 and returns slot 10 to bag if occupied
			targetSlot = 8
			if off, ok := c.Equipped[10]; ok {
				delete(c.Equipped, 10)
				off.Count = 1
				c.Inventory = append(c.Inventory, off)
			}
		} else {
			// Single-hand weapon or ring: prefer empty slot among [slots[0], slots[1]]
			if _, used0 := c.Equipped[slots[0]]; used0 {
				if _, used1 := c.Equipped[slots[1]]; !used1 {
					// If slot 8 currently has a two-hand weapon, replace slot 8 instead of dual-wielding
					if slots[0] == 8 && IsTwoHandWeaponType(c.Equipped[8].Type) {
						targetSlot = 8
					} else {
						targetSlot = slots[1]
					}
				}
			}
		}
	}

	// Remove 1 copy from bag
	toEquip := it
	toEquip.Count = 1
	if c.Inventory[idx].Count > 1 {
		c.Inventory[idx].Count--
	} else {
		c.Inventory = append(c.Inventory[:idx], c.Inventory[idx+1:]...)
	}

	// Swap any previously equipped item back to bag
	if prev, ok := c.Equipped[targetSlot]; ok {
		prev.Count = 1
		c.Inventory = append(c.Inventory, prev)
	}
	toEquip.Binded = true
	c.Equipped[targetSlot] = toEquip
	recalcCharacterStats(c, ws.content)
	if !ws.persistProgressLocked(c, before) {
		return false
	}
	ws.setNoticeLocked(fmt.Sprintf("已装备 [%s] (战力 %d)", toEquip.Name, c.CombatPower))
	return true
}

// UnequipSlot unequips an item from official equip slot 0..17 back to the bag.
func (ws *WorldServer) UnequipSlot(slot int) bool {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	c := ws.activeChar
	if c == nil || c.Equipped == nil {
		return false
	}
	eq, ok := c.Equipped[slot]
	if !ok {
		return false
	}
	before := cloneCharacter(c)
	delete(c.Equipped, slot)
	eq.Count = 1
	c.Inventory = append(c.Inventory, eq)
	recalcCharacterStats(c, ws.content)
	if !ws.persistProgressLocked(c, before) {
		return false
	}
	ws.setNoticeLocked(fmt.Sprintf("已卸下 [%s] 并放回背包", eq.Name))
	return true
}

// DecomposeBagItem dismantles an equipment item into coins & material (2.ui 分解 tab).
func (ws *WorldServer) DecomposeBagItem(idx int) bool {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	c := ws.activeChar
	if c == nil || idx < 0 || idx >= len(c.Inventory) {
		return false
	}
	ensureCharExtra(c, ws.content)
	it := c.Inventory[idx]
	if it.Kind != "equip" && !IsEquippableType(it.Type) {
		ws.setNoticeLocked("只有装备可以进行分解")
		return false
	}
	gainCoins := int64(max(200, (it.Grade+1)*450+it.Price/4))
	c.Coins += gainCoins
	c.Inventory[idx].Count--
	if c.Inventory[idx].Count <= 0 {
		c.Inventory = append(c.Inventory[:idx], c.Inventory[idx+1:]...)
	}
	if def := ws.content.GetItemDef(40021); def != nil && it.Grade >= 2 {
		addItemLocked(c, BagItemFromDef(def, 1))
		ws.setNoticeLocked(fmt.Sprintf("分解 [%s] 获得 %d 铜币 + 装备强化卷 x1", it.Name, gainCoins))
	} else {
		ws.setNoticeLocked(fmt.Sprintf("分解 [%s] 获得 %d 铜币", it.Name, gainCoins))
	}
	ws.persistSaveLocked()
	return true
}

// DecomposeBagItems dismantles a batch of bag indices (2.ui + 67.ui 分解 queue).
func (ws *WorldServer) DecomposeBagItems(indices []int) (int, int64) {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	c := ws.activeChar
	if c == nil || len(indices) == 0 {
		return 0, 0
	}
	ensureCharExtra(c, ws.content)
	// Deduplicate and sort descending so slice removal stays accurate
	uniq := make([]int, 0, len(indices))
	seen := make(map[int]bool, len(indices))
	for _, idx := range indices {
		if idx >= 0 && idx < len(c.Inventory) && !seen[idx] {
			seen[idx] = true
			uniq = append(uniq, idx)
		}
	}
	sort.Sort(sort.Reverse(sort.IntSlice(uniq)))

	count := 0
	var totalCoins int64
	scrolls := 0
	for _, idx := range uniq {
		it := c.Inventory[idx]
		if it.Kind != "equip" && !IsEquippableType(it.Type) {
			continue
		}
		gain := int64(max(200, (it.Grade+1)*450+it.Price/4))
		totalCoins += gain
		if it.Grade >= 2 {
			scrolls++
		}
		c.Inventory[idx].Count--
		if c.Inventory[idx].Count <= 0 {
			c.Inventory = append(c.Inventory[:idx], c.Inventory[idx+1:]...)
		}
		count++
	}
	if count == 0 {
		ws.setNoticeLocked("请选择可分解的装备")
		return 0, 0
	}
	c.Coins += totalCoins
	if scrolls > 0 {
		if def := ws.content.GetItemDef(40021); def != nil {
			addItemLocked(c, BagItemFromDef(def, scrolls))
		}
		ws.setNoticeLocked(fmt.Sprintf("批量分解 %d 件装备：铜币 +%d，装备强化卷 +%d", count, totalCoins, scrolls))
	} else {
		ws.setNoticeLocked(fmt.Sprintf("批量分解 %d 件装备：铜币 +%d", count, totalCoins))
	}
	ws.persistSaveLocked()
	return count, totalCoins
}

// EnchantBagItems applies real permanent enchant stats to queued bag equipment (2.ui + 67.ui 附魔).
func (ws *WorldServer) EnchantBagItems(indices []int) int {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	c := ws.activeChar
	if c == nil || len(indices) == 0 {
		return 0
	}
	ensureCharExtra(c, ws.content)
	enchPool := [][2]int{
		{58, 28}, // 劈砍攻击 +28
		{59, 28}, // 穿刺攻击 +28
		{60, 32}, // 魔法攻击 +32
		{61, 45}, // 劈砍防御 +45
		{63, 45}, // 魔法防御 +45
		{11, 180}, // 生命上限 +180
		{53, 18}, // 出手速度 +18
		{57, 15}, // 致命一击 +15
	}
	done := 0
	var lastDesc string
	for _, idx := range indices {
		if idx < 0 || idx >= len(c.Inventory) {
			continue
		}
		it := &c.Inventory[idx]
		if it.Kind != "equip" && !IsEquippableType(it.Type) {
			continue
		}
		if c.Coins < 1000 {
			ws.setNoticeLocked("铜币不足 (每件附魔需要 1000 铜币)")
			break
		}
		c.Coins -= 1000
		pick := enchPool[ws.rng.Intn(len(enchPool))]
		it.EnchantPower = pick[0]
		it.EnchantValue = pick[1] + it.Grade*8
		it.Star = min(10, it.Star+1)
		lastDesc = fmt.Sprintf("[%s] 附魔成功：%s", it.Name, formatPowerLine(it.EnchantPower, it.EnchantValue))
		done++
	}
	if done > 0 {
		ws.persistSaveLocked()
		if done == 1 {
			ws.setNoticeLocked(lastDesc)
		} else {
			ws.setNoticeLocked(fmt.Sprintf("已成功附魔 %d 件装备！(消耗 %d 铜币)", done, done*1000))
		}
	}
	return done
}

// StartStall opens the player's official stall (ShopItem.doPlayerShopStartMsg, common/9.png sign on map).
func (ws *WorldServer) StartStall(shopName string, shopType int, bagIndices []int) bool {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	c := ws.activeChar
	if c == nil {
		return false
	}
	if len(bagIndices) == 0 {
		ws.setNoticeLocked("请先点击下方背包物品上架到摆摊货架")
		return false
	}
	if shopName == "" {
		if shopType == 1 {
			shopName = c.Name + "的附魔摊"
		} else {
			shopName = c.Name + "的杂货摊"
		}
	}
	stall := make([]BagItem, 0, len(bagIndices))
	for _, idx := range bagIndices {
		if idx >= 0 && idx < len(c.Inventory) {
			it := c.Inventory[idx]
			if it.StallPrice <= 0 {
				it.StallPrice = max(500, it.Price)
			}
			stall = append(stall, it)
		}
	}
	if len(stall) == 0 {
		return false
	}
	c.ShopMode = true
	c.ShopName = shopName
	c.ShopType = shopType
	c.StallItems = stall
	ws.persistSaveLocked()
	ws.setNoticeLocked(fmt.Sprintf("摆摊成功：【%s】已上架 %d 件商品", shopName, len(stall)))
	return true
}

// StopStall closes the player's active stall.
func (ws *WorldServer) StopStall() {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	c := ws.activeChar
	if c == nil {
		return
	}
	c.ShopMode = false
	c.ShopName = ""
	c.StallItems = nil
	ws.persistSaveLocked()
	ws.setNoticeLocked("已收摊")
}

// StoreBagItem moves an item from bag into 移动仓库 page 1.
func (ws *WorldServer) StoreBagItem(idx int) bool {
	return ws.StoreBagItemToPage(idx, 1)
}

// StoreBagItemToPage moves an item from bag into 移动仓库 page (1..9, MoveWarehouse.java).
func (ws *WorldServer) StoreBagItemToPage(idx, page int) bool {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	c := ws.activeChar
	if c == nil || idx < 0 || idx >= len(c.Inventory) {
		return false
	}
	if page < 1 || page > 9 {
		page = 1
	}
	ensureCharExtra(c, ws.content)
	it := c.Inventory[idx]
	c.Inventory = append(c.Inventory[:idx], c.Inventory[idx+1:]...)
	list := c.StoragePages[page]
	merged := false
	if it.Kind != "equip" && !IsEquippableType(it.Type) {
		for i := range list {
			if list[i].ID == it.ID && list[i].Name == it.Name {
				list[i].Count += it.Count
				merged = true
				break
			}
		}
	}
	if !merged {
		list = append(list, it)
	}
	c.StoragePages[page] = list
	c.Storage = c.StoragePages[1]
	ws.persistSaveLocked()
	ws.setNoticeLocked(fmt.Sprintf("已将 [%s] 存入移动仓库%d", it.Name, page))
	return true
}

// TakeStorageItem moves an item from 移动仓库 page 1 back to bag.
func (ws *WorldServer) TakeStorageItem(idx int) bool {
	return ws.TakeStorageItemFromPage(1, idx)
}

// TakeStorageItemFromPage moves an item from 移动仓库 page (1..9) back to bag.
func (ws *WorldServer) TakeStorageItemFromPage(page, idx int) bool {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	c := ws.activeChar
	if c == nil {
		return false
	}
	if page < 1 || page > 9 {
		page = 1
	}
	ensureCharExtra(c, ws.content)
	list := c.StoragePages[page]
	if idx < 0 || idx >= len(list) {
		return false
	}
	it := list[idx]
	list = append(list[:idx], list[idx+1:]...)
	c.StoragePages[page] = list
	c.Storage = c.StoragePages[1]
	if it.Kind == "equip" || IsEquippableType(it.Type) {
		c.Inventory = append(c.Inventory, it)
	} else {
		addItemLocked(c, it)
	}
	ws.persistSaveLocked()
	ws.setNoticeLocked(fmt.Sprintf("已从移动仓库%d取出 [%s]", page, it.Name))
	return true
}

// SellBagItem sells an entire stack from bag at an NPC shop for coins.
func (ws *WorldServer) SellBagItem(idx int) bool {
	return ws.SellBagItemQty(idx, 0) // 0 = sell all
}

// SellBagItemQty sells qty items (or all if qty<=0 or >=count) from bag for coins.
func (ws *WorldServer) SellBagItemQty(idx, qty int) bool {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	c := ws.activeChar
	if c == nil || idx < 0 || idx >= len(c.Inventory) {
		return false
	}
	it := &c.Inventory[idx]
	sellCnt := it.Count
	if qty > 0 && qty < sellCnt {
		sellCnt = qty
	}
	if sellCnt <= 0 {
		sellCnt = 1
	}
	unit := it.Price
	if unit <= 0 {
		if def := ws.content.GetItemDef(it.ID); def != nil && def.Price > 0 {
			unit = def.Price
		} else {
			unit = 50
		}
	}
	gain := int64(max(10, unit/2)) * int64(sellCnt)
	name := it.Name
	c.Coins += gain
	it.Count -= sellCnt
	if it.Count <= 0 {
		c.Inventory = append(c.Inventory[:idx], c.Inventory[idx+1:]...)
	}
	ws.persistSaveLocked()
	ws.setNoticeLocked(fmt.Sprintf("出售 [%s] x%d 获得 %d 铜币", name, sellCnt, gain))
	return true
}

// DiscardBagItem removes 1 stack from bag.
func (ws *WorldServer) DiscardBagItem(idx int) {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	c := ws.activeChar
	if c == nil || idx < 0 || idx >= len(c.Inventory) {
		return
	}
	name := c.Inventory[idx].Name
	c.Inventory = append(c.Inventory[:idx], c.Inventory[idx+1:]...)
	ws.persistSaveLocked()
	ws.setNoticeLocked(fmt.Sprintf("已丢弃 %s", name))
}

// BindBagItem binds an unbound equipment item in the bag (UIAction.EVENT_ALL_ITEM_BIND).
func (ws *WorldServer) BindBagItem(idx int) bool {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	c := ws.activeChar
	if c == nil || idx < 0 || idx >= len(c.Inventory) {
		return false
	}
	it := &c.Inventory[idx]
	if it.Binded {
		ws.setNoticeLocked(fmt.Sprintf("[%s] 已经是绑定状态", it.Name))
		return false
	}
	it.Binded = true
	ws.persistSaveLocked()
	ws.setNoticeLocked(fmt.Sprintf("已成功绑定装备 [%s]", it.Name))
	return true
}

// BindEquippedSlot binds an equipped item in the given slot.
func (ws *WorldServer) BindEquippedSlot(slot int) bool {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	c := ws.activeChar
	if c == nil {
		return false
	}
	eq, ok := c.Equipped[slot]
	if !ok {
		return false
	}
	if eq.Binded {
		ws.setNoticeLocked(fmt.Sprintf("[%s] 已经是绑定状态", eq.Name))
		return false
	}
	eq.Binded = true
	c.Equipped[slot] = eq
	recalcCharacterStats(c, ws.content)
	ws.persistSaveLocked()
	ws.setNoticeLocked(fmt.Sprintf("已成功绑定装备 [%s]", eq.Name))
	return true
}

// UpgradeStarBagItem upgrades a bound equipment's star level (11190 升星).
func (ws *WorldServer) UpgradeStarBagItem(idx int) bool {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	c := ws.activeChar
	if c == nil || idx < 0 || idx >= len(c.Inventory) {
		return false
	}
	it := &c.Inventory[idx]
	cost := int64((it.Star + 1) * 2000)
	if c.Coins < cost {
		ws.setNoticeLocked(fmt.Sprintf("铜币不足，升星需要 %d 铜币", cost))
		return false
	}
	if it.Star >= 12 {
		ws.setNoticeLocked(fmt.Sprintf("[%s] 已达最高星级", it.Name))
		return false
	}
	c.Coins -= cost
	it.Binded = true
	it.Star++
	ws.persistSaveLocked()
	ws.setNoticeLocked(fmt.Sprintf("[%s] 升星成功！当前 +%d★", it.Name, it.Star))
	return true
}

// UpgradeStarEquippedSlot upgrades an equipped item's star level.
func (ws *WorldServer) UpgradeStarEquippedSlot(slot int) bool {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	c := ws.activeChar
	if c == nil {
		return false
	}
	eq, ok := c.Equipped[slot]
	if !ok {
		return false
	}
	cost := int64((eq.Star + 1) * 2000)
	if c.Coins < cost {
		ws.setNoticeLocked(fmt.Sprintf("铜币不足，升星需要 %d 铜币", cost))
		return false
	}
	if eq.Star >= 12 {
		ws.setNoticeLocked(fmt.Sprintf("[%s] 已达最高星级", eq.Name))
		return false
	}
	c.Coins -= cost
	eq.Binded = true
	eq.Star++
	c.Equipped[slot] = eq
	recalcCharacterStats(c, ws.content)
	ws.persistSaveLocked()
	ws.setNoticeLocked(fmt.Sprintf("[%s] 升星成功！当前 +%d★", eq.Name, eq.Star))
	return true
}

// SocketGemBagItem inlays a gem into a bag equipment item (EVENT_ALL_ITEM_INLAY).
func (ws *WorldServer) SocketGemBagItem(idx int) bool {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	c := ws.activeChar
	if c == nil || idx < 0 || idx >= len(c.Inventory) {
		return false
	}
	it := &c.Inventory[idx]
	if it.GemCount >= 3 {
		ws.setNoticeLocked(fmt.Sprintf("[%s] 宝石孔位已满 (3/3)", it.Name))
		return false
	}
	const cost int64 = 1500
	if c.Coins < cost {
		ws.setNoticeLocked("铜币不足，镶嵌宝石需要 1500 铜币")
		return false
	}
	c.Coins -= cost
	it.GemCount++
	ws.persistSaveLocked()
	ws.setNoticeLocked(fmt.Sprintf("[%s] 镶嵌宝石成功 (%d/3)", it.Name, it.GemCount))
	return true
}

// SocketGemEquippedSlot inlays a gem into an equipped item.
func (ws *WorldServer) SocketGemEquippedSlot(slot int) bool {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	c := ws.activeChar
	if c == nil {
		return false
	}
	eq, ok := c.Equipped[slot]
	if !ok {
		return false
	}
	if eq.GemCount >= 3 {
		ws.setNoticeLocked(fmt.Sprintf("[%s] 宝石孔位已满 (3/3)", eq.Name))
		return false
	}
	const cost int64 = 1500
	if c.Coins < cost {
		ws.setNoticeLocked("铜币不足，镶嵌宝石需要 1500 铜币")
		return false
	}
	c.Coins -= cost
	eq.GemCount++
	c.Equipped[slot] = eq
	recalcCharacterStats(c, ws.content)
	ws.persistSaveLocked()
	ws.setNoticeLocked(fmt.Sprintf("[%s] 镶嵌宝石成功 (%d/3)", eq.Name, eq.GemCount))
	return true
}

// SortBag merges stackable items and sorts by official PlayerBag.refreshBag order (type -> grade desc -> id).
func (ws *WorldServer) SortBag() {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	c := ws.activeChar
	if c == nil {
		return
	}
	merged := make([]BagItem, 0, len(c.Inventory))
	for _, it := range c.Inventory {
		if it.Count <= 0 {
			continue
		}
		found := false
		if it.Kind != "equip" && !IsEquippableType(it.Type) {
			for i := range merged {
				if merged[i].ID == it.ID && merged[i].Name == it.Name {
					merged[i].Count += it.Count
					found = true
					break
				}
			}
		}
		if !found {
			merged = append(merged, it)
		}
	}
	sort.SliceStable(merged, func(i, j int) bool {
		if merged[i].Type != merged[j].Type {
			return merged[i].Type < merged[j].Type
		}
		if merged[i].Grade != merged[j].Grade {
			return merged[i].Grade > merged[j].Grade
		}
		return merged[i].ID < merged[j].ID
	})
	c.Inventory = merged
	ws.persistSaveLocked()
	ws.setNoticeLocked("背包整理完成")
}

// BuyShopItem purchases qty of a shop item using gold/silver/coins.
func (ws *WorldServer) BuyShopItem(item BagItem, qty int, currency string, unitPrice int64) bool {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	c := ws.activeChar
	if c == nil || qty <= 0 {
		return false
	}
	total := unitPrice * int64(qty)
	switch currency {
	case "gold":
		if c.Gold < total {
			ws.setNoticeLocked(fmt.Sprintf("黄金不足 (需要 %d)", total))
			return false
		}
		c.Gold -= total
	case "silver":
		if c.Silver < total {
			ws.setNoticeLocked(fmt.Sprintf("金叶不足 (需要 %d)", total))
			return false
		}
		c.Silver -= total
	default:
		if c.Coins < total {
			ws.setNoticeLocked(fmt.Sprintf("铜币不足 (需要 %d)", total))
			return false
		}
		c.Coins -= total
	}
	item.Count = qty
	addItemLocked(c, item)
	ws.persistSaveLocked()
	ws.setNoticeLocked(fmt.Sprintf("购买成功: %s x%d", item.Name, qty))
	return true
}

// TogglePet switches active pet battle/rest state.
func (ws *WorldServer) TogglePet() {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	c := ws.activeChar
	if c == nil {
		return
	}
	ensureCharExtra(c, ws.content)
	before := cloneCharacter(c)
	c.PetActive = !c.PetActive
	if !ws.persistProgressLocked(c, before) {
		return
	}
	if c.PetActive {
		ws.setNoticeLocked(fmt.Sprintf("宠物 [%s] 已设为出战状态", c.PetName))
	} else {
		ws.setNoticeLocked(fmt.Sprintf("宠物 [%s] 已召回休息", c.PetName))
	}
}

// SwitchPet的外观 cycles between official pet sprites (500, 501, 502, 504).
func (ws *WorldServer) SwitchPetSprite(sprID int, name string) {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	c := ws.activeChar
	if c == nil {
		return
	}
	if sprID <= 0 || name == "" {
		return
	}
	ensureCharExtra(c, ws.content)
	if sprID == c.PetSprID {
		return
	}
	before := cloneCharacter(c)
	c.savePetProgress(c.CurrentPetProgress())
	c.PetSprID = sprID
	c.PetName = name
	c.PetLevel = max(1, c.PetTraining[sprID].Level)
	if !ws.persistProgressLocked(c, before) {
		return
	}
	ws.setNoticeLocked("已选择宠物 " + name)
}

// FeedPet upgrades pet level using coins.
func (ws *WorldServer) FeedPet() {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	c := ws.activeChar
	if c == nil {
		return
	}
	ensureCharExtra(c, ws.content)
	if c.Coins < 500 {
		ws.setNoticeLocked("铜币不足 (喂养需要 500 铜币)")
		return
	}
	before := cloneCharacter(c)
	c.Coins -= 500
	c.PetLevel++
	if !ws.persistProgressLocked(c, before) {
		return
	}
	ws.setNoticeLocked(fmt.Sprintf("宠物 [%s] 升至 Lv.%d!", c.PetName, c.PetLevel))
}

// ClaimMail grants one-time mail rewards.
func (ws *WorldServer) ClaimMail(mailID string, gold int64, bonus *BagItem) bool {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	c := ws.activeChar
	if c == nil {
		return false
	}
	ensureCharExtra(c, ws.content)
	if c.ClaimedMails[mailID] {
		ws.setNoticeLocked("该邮件附件已领取")
		return false
	}
	c.ClaimedMails[mailID] = true
	c.Gold += gold
	if bonus != nil {
		addItemLocked(c, *bonus)
	}
	ws.persistSaveLocked()
	ws.setNoticeLocked(fmt.Sprintf("邮件附件已领取！黄金 +%d", gold))
	return true
}

// ClaimAchievement grants one-time achievement rewards.
func (ws *WorldServer) ClaimAchievement(achID string, gold int64, exp int64) bool {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	c := ws.activeChar
	if c == nil {
		return false
	}
	ensureCharExtra(c, ws.content)
	if c.ClaimedAchieves[achID] {
		ws.setNoticeLocked("该成就奖励已领取")
		return false
	}
	c.ClaimedAchieves[achID] = true
	c.Gold += gold
	if exp > 0 {
		c.Exp += exp
	}
	ws.persistSaveLocked()
	ws.setNoticeLocked(fmt.Sprintf("成就达成！黄金 +%d，经验 +%d", gold, exp))
	return true
}

// DailySignIn claims next daily sign-in reward (up to 7 days).
func (ws *WorldServer) DailySignIn() bool {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	c := ws.activeChar
	if c == nil {
		return false
	}
	if c.SignedDays >= 7 {
		ws.setNoticeLocked("本周 7 日签到已全部完成！")
		return false
	}
	c.SignedDays++
	rewardGold := int64(c.SignedDays * 2000)
	c.Gold += rewardGold
	addItemLocked(c, BagItem{ID: 100156, Name: "人物经验卷(15000)", Count: 2, IconIdx: 73, Kind: "consumable"})
	ws.persistSaveLocked()
	ws.setNoticeLocked(fmt.Sprintf("第 %d 天签到成功！黄金 +%d, 经验卷 x2", c.SignedDays, rewardGold))
	return true
}

// ChatMessages returns recent chat log entries.
func (ws *WorldServer) ChatMessages(channel string) []ChatMessage {
	ws.mu.RLock()
	defer ws.mu.RUnlock()
	var out []ChatMessage
	for _, m := range ws.chatLog {
		if channel == "" || channel == "全部" || m.Channel == channel {
			out = append(out, m)
		}
	}
	return out
}

// SendChat appends a player message to the chat log.
func (ws *WorldServer) SendChat(channel, text string) {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	sender := "冒险者"
	if ws.activeChar != nil {
		sender = ws.activeChar.Name
	}
	ws.chatLog = append(ws.chatLog, ChatMessage{Channel: channel, Sender: sender, Text: text})
	if len(ws.chatLog) > 40 {
		ws.chatLog = ws.chatLog[len(ws.chatLog)-40:]
	}
	ws.setNoticeLocked(fmt.Sprintf("[%s] %s: %s", channel, sender, text))
}
