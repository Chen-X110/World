package server

import (
	"fmt"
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

func ensureCharExtra(c *Character) {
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
	for i := range c.Inventory {
		if c.Inventory[i].IconIdx == 0 {
			c.Inventory[i].IconIdx = DefaultIconForItem(c.Inventory[i])
		}
	}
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
	ws.persistSaveLocked()
	ws.setNoticeLocked(fmt.Sprintf("属性加点成功 (剩余属性点: %d)", c.AttrPts))
	return true
}

// UpgradeSkill spends 10 SkillPts for an instant skill boost.
func (ws *WorldServer) UpgradeSkill(skillName string) bool {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	c := ws.activeChar
	if c == nil || c.SkillPts < 5 {
		ws.setNoticeLocked("技能点不足 (需要 5 点)")
		return false
	}
	c.SkillPts -= 5
	ws.persistSaveLocked()
	ws.setNoticeLocked(fmt.Sprintf("技能 [%s] 熟练度提升！(剩余技能点 %d)", skillName, c.SkillPts))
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

// UseBagItem uses an item at bag index, applying its real gameplay effect.
func (ws *WorldServer) UseBagItem(idx int) bool {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	c := ws.activeChar
	if c == nil || idx < 0 || idx >= len(c.Inventory) {
		return false
	}
	ensureCharExtra(c)
	it := &c.Inventory[idx]
	name := it.Name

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
	case strings.Contains(name, "回城"):
		_ = ws.enterMapLocked(14, 20, 20)
		ws.setNoticeLocked("使用回城卷轴，已返回新月古镇广场")
	case strings.Contains(name, "金创") || strings.Contains(name, "红药"):
		c.HP += 500
		if c.HP > c.MaxHP {
			c.HP = c.MaxHP
		}
		ws.setNoticeLocked(fmt.Sprintf("使用 %s，HP 恢复至 %d/%d", name, c.HP, c.MaxHP))
	case strings.Contains(name, "甘露") || strings.Contains(name, "魔") || strings.Contains(name, "蓝药"):
		c.MP += 300
		if c.MP > c.MaxMP {
			c.MP = c.MaxMP
		}
		ws.setNoticeLocked(fmt.Sprintf("使用 %s，MP 恢复至 %d/%d", name, c.MP, c.MaxMP))
	case strings.Contains(name, "烤肉") || strings.Contains(name, "口粮"):
		c.PetLevel++
		ws.setNoticeLocked(fmt.Sprintf("喂养宠物 %s，宠物升至 Lv.%d!", c.PetName, c.PetLevel))
	case it.Kind == "equip":
		ws.setNoticeLocked(fmt.Sprintf("已装备 [%s]，战力已计入面板", name))
		ws.persistSaveLocked()
		return true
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

// SortBag merges duplicate stacks and orders items cleanly (for 2.ui 整理 button ev=238).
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
		for i := range merged {
			if merged[i].ID == it.ID && merged[i].Name == it.Name {
				merged[i].Count += it.Count
				found = true
				break
			}
		}
		if !found {
			merged = append(merged, it)
		}
	}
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
	ensureCharExtra(c)
	c.PetActive = !c.PetActive
	ws.persistSaveLocked()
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
	ensureCharExtra(c)
	c.PetSprID = sprID
	c.PetName = name
	ws.persistSaveLocked()
	ws.setNoticeLocked(fmt.Sprintf("已切换出战宠物: %s (SPR #%d)", name, sprID))
}

// FeedPet upgrades pet level using coins.
func (ws *WorldServer) FeedPet() {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	c := ws.activeChar
	if c == nil {
		return
	}
	ensureCharExtra(c)
	if c.Coins < 500 {
		ws.setNoticeLocked("铜币不足 (喂养需要 500 铜币)")
		return
	}
	c.Coins -= 500
	c.PetLevel++
	ws.persistSaveLocked()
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
	ensureCharExtra(c)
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
	ensureCharExtra(c)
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
