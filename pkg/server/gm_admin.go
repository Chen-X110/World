package server

import (
	"fmt"
	"strconv"
)

// This file exposes the GM workbench (assets/gm/index.html) operations against
// the LIVE in-memory world. Every mutation targets a real Character held by the
// running WorldServer and persists through the normal save pipeline.

// workbenchView renders a Character with every field name/alias the GM page
// expects (str/con/agi/ilt/wis/hp/mp/cp/sp/money...), so attribute read-back
// stays consistent with what the page writes.
func workbenchView(c *Character) map[string]any {
	if c == nil {
		return nil
	}
	m := map[string]any{
		"id": c.ID, "characterID": c.ID, "charID": c.ID,
		"name": c.Name, "race": c.Race, "job": c.Job, "ClassID": c.ClassID(),
		"sex": c.Sex, "sprId": c.SprID,
		"level": c.Level, "Level": c.Level, "exp": c.Exp, "maxExp": c.MaxExp,
		"hp": c.HP, "HP": c.HP, "maxHp": c.MaxHP,
		"mp": c.MP, "MP": c.MP, "maxMp": c.MaxMP,
		"str": c.Str, "STR": c.Str,
		"con": c.Con, "CON": c.Con,
		"agi": c.Agi, "AGI": c.Agi,
		"ilt": c.Int, "ILT": c.Int, "int": c.Int,
		"wis": c.Int, "WIS": c.Int,
		"cp": c.CombatPower, "CP": c.CombatPower,
		"sp": c.SkillPts, "SP": c.SkillPts,
		"skillPts": c.SkillPts, "attrPts": c.AttrPts,
		"gold": c.Gold, "silver": c.Silver, "coins": c.Coins,
		"money": c.Gold, "money1": c.Silver, "money2": c.Coins,
		"mapID": c.MapID, "mapId": c.MapID,
		"X": c.GX, "Y": c.GY, "gx": c.GX, "gy": c.GY, "dir": c.Dir,
		"vipLevel": c.VIPLevel, "vip": c.VIPLevel,
		"vipExp": c.VIPExp, "rechargeTotal": c.RechargeTotal,
		"petName": c.PetName, "petLevel": c.PetLevel,
		"inventory": c.Inventory, "equipped": c.Equipped,
		"skills": c.SkillRanks, "petTraining": c.PetTraining,
		"live": true,
	}
	return m
}

// ClassID is a stable numeric class id derived from job name for the page.
func (c *Character) ClassID() int {
	switch c.Job {
	case "法师":
		return 2
	case "战士", "圣骑士", "猎人", "锤师":
		return 3
	case "修真者":
		return 4
	default:
		return 1
	}
}

func (ws *WorldServer) adminChar(id int) *Character {
	ws.mu.RLock()
	defer ws.mu.RUnlock()
	if id == 0 {
		if ws.activeChar != nil {
			return ws.activeChar
		}
		if ws.save.LastCharID > 0 {
			id = ws.save.LastCharID
		}
	}
	for _, c := range ws.save.Characters {
		if c.ID == id {
			return c
		}
	}
	return nil
}

// AdminState returns one summary per live character plus world stats.
func (ws *WorldServer) AdminState() map[string]any {
	ws.mu.RLock()
	defer ws.mu.RUnlock()
	list := make([]map[string]any, 0, len(ws.save.Characters))
	for _, c := range ws.save.Characters {
		list = append(list, workbenchView(c))
	}
	return map[string]any{
		"ok":         true,
		"characters": list,
		"sessions":   list,
		"rules":      ws.rules,
		"server": map[string]any{
			"engine": "Go WorldServer (in-memory)",
			"npcMaps": len(ws.content.MapNPCs), "npcs": ws.content.TotalNPCs,
			"aiRoster": len(ws.content.AIRoster), "expLevels": len(ws.content.ExpCurve),
			"liveAI": len(ws.liveAI), "activeMap": ws.activeMapID(),
		},
		"warps": QuickWarps,
	}
}

func (ws *WorldServer) activeMapID() int {
	if ws.activeChar != nil {
		return ws.activeChar.MapID
	}
	return 0
}

// AdminExport returns the whole live save (all characters, full detail).
// Each character is rendered with every field alias the workbench expects so
// the attribute page can read back ilt/wis/cp/sp/money reliably.
func (ws *WorldServer) AdminExport() map[string]any {
	ws.mu.RLock()
	defer ws.mu.RUnlock()
	list := make([]map[string]any, 0, len(ws.save.Characters))
	for _, c := range ws.save.Characters {
		view := workbenchView(c)
		view["vipExp"] = c.VIPExp
		view["rechargeTotal"] = c.RechargeTotal
		view["signedDays"] = c.SignedDays
		list = append(list, view)
	}
	return map[string]any{
		"ok": true, "version": ws.save.Version,
		"lastCharId": ws.save.LastCharID, "nextCharId": ws.save.NextCharID,
		"characters": list,
	}
}

func adminInt(v any) int {
	switch x := v.(type) {
	case float64:
		return int(x)
	case int:
		return x
	case int64:
		return int(x)
	case string:
		n, _ := strconv.Atoi(x)
		return n
	default:
		return 0
	}
}

func adminInt64(v any) int64 {
	switch x := v.(type) {
	case float64:
		return int64(x)
	case int:
		return int64(x)
	case int64:
		return x
	case string:
		n, _ := strconv.ParseInt(x, 10, 64)
		return n
	default:
		return 0
	}
}

func (ws *WorldServer) adminMutate(id int, fn func(*Character) error) error {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	var c *Character
	if id == 0 {
		c = ws.activeChar
		if c == nil && ws.save.LastCharID > 0 {
			id = ws.save.LastCharID
		}
	}
	if c == nil {
		for _, x := range ws.save.Characters {
			if x.ID == id {
				c = x
				break
			}
		}
	}
	if c == nil {
		return fmt.Errorf("角色不存在")
	}
	if err := fn(c); err != nil {
		return err
	}
	recalcCharacterStats(c, ws.content)
	return ws.persistSaveLocked()
}

// AdminSetLevel sets an absolute level on a live character.
func (ws *WorldServer) AdminSetLevel(id, level int) error {
	if level < 1 {
		level = 1
	}
	cap := ws.Rules().LevelCap
	if cap > 0 && level > cap {
		level = cap
	}
	return ws.adminMutate(id, func(c *Character) error {
		diff := level - c.Level
		c.Level = level
		c.Exp = 0
		if diff > 0 {
			c.AttrPts += diff * 3
			c.SkillPts += diff * 50
		}
		c.HP, c.MP = c.MaxHP, c.MaxMP
		return nil
	})
}

// AdminSetAttributes applies absolute str/con/agi/ilt/wis/hp/mp/cp plus sp delta.
// Go models intellect once (Int) and combat power / skill points are derived or
// dedicated fields, so ilt/wis fold into Int and cp/sp map to their real fields.
func (ws *WorldServer) AdminSetAttributes(id int, b map[string]any) error {
	return ws.adminMutate(id, func(c *Character) error {
		for _, key := range []string{"str", "con", "agi", "hp", "mp"} {
			if _, ok := b[key]; ok {
				v := adminInt(b[key])
				switch key {
				case "str": c.Str = v
				case "con": c.Con = v
				case "agi": c.Agi = v
				case "hp": c.HP = v
				case "mp": c.MP = v
				}
			}
		}
		if _, ok := b["ilt"]; ok { c.Int = adminInt(b["ilt"]) }
		if _, ok := b["wis"]; ok { c.Int = adminInt(b["wis"]) }
		if _, ok := b["cp"]; ok { c.CombatPower = adminInt(b["cp"]) }
		if _, ok := b["sp"]; ok {
			target := adminInt(b["sp"])
			if target >= 0 {
				c.SkillPts = target
			} else {
				c.SkillPts += target
			}
		}
		if c.HP < 1 { c.HP = 1 }
		if c.MP < 0 { c.MP = 0 }
		return nil
	})
}

func (ws *WorldServer) AdminSetMoney(id int, b map[string]any) error {
	return ws.adminMutate(id, func(c *Character) error {
		pick := func(keys ...string) (int64, bool) {
			for _, k := range keys {
				if _, ok := b[k]; ok { return adminInt64(b[k]), true }
			}
			return 0, false
		}
		if v, ok := pick("gold", "money"); ok { c.Gold = v }
		if v, ok := pick("silver", "money1"); ok { c.Silver = v }
		if v, ok := pick("coins", "money2"); ok { c.Coins = v }
		return nil
	})
}

func (ws *WorldServer) AdminSetVip(id int, b map[string]any) error {
	return ws.adminMutate(id, func(c *Character) error {
		if _, ok := b["level"]; ok { c.VIPLevel = adminInt(b["level"]) }
		if _, ok := b["exp"]; ok { c.VIPExp = adminInt64(b["exp"]) }
		if _, ok := b["rechargeTotal"]; ok { c.RechargeTotal = adminInt64(b["rechargeTotal"]) }
		return nil
	})
}

func (ws *WorldServer) AdminGrantItem(id, defID, count int) error {
	if count < 1 { count = 1 }
	return ws.adminMutate(id, func(c *Character) error {
		name := fmt.Sprintf("物品 %d", defID)
		if d := ws.content.GetItemDef(defID); d != nil && d.Name != "" { name = d.Name }
		for i := range c.Inventory {
			if c.Inventory[i].ID == defID {
				c.Inventory[i].Count += count
				return nil
			}
		}
		c.Inventory = append(c.Inventory, BagItem{ID: defID, Name: name, Count: count})
		return nil
	})
}

func (ws *WorldServer) AdminSetSkill(id, skillID, level int) error {
	return ws.adminMutate(id, func(c *Character) error {
		if c.SkillRanks == nil { c.SkillRanks = map[string]int{} }
		key := strconv.Itoa(skillID)
		if level <= 0 {
			delete(c.SkillRanks, key)
		} else {
			c.SkillRanks[key] = level
		}
		return nil
	})
}

func (ws *WorldServer) AdminSetPet(id int, b map[string]any) error {
	return ws.adminMutate(id, func(c *Character) error {
		name := adminString(b["name"])
		if name == "" { name = "宠物" }
		c.PetName = name
		if _, ok := b["level"]; ok { c.PetLevel = adminInt(b["level"]) }
		return nil
	})
}

func adminString(v any) string {
	if s, ok := v.(string); ok { return s }
	return ""
}

func (ws *WorldServer) AdminTeleport(id, mapID, gx, gy int) error {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	var c *Character
	if id == 0 { c = ws.activeChar }
	if c == nil {
		for _, x := range ws.save.Characters { if x.ID == id { c = x; break } }
	}
	if c == nil { return fmt.Errorf("角色不存在") }
	if mapID <= 0 { mapID = 14 }
	if gx <= 0 { gx = 20 }
	if gy <= 0 { gy = 20 }
	prev := ws.activeChar
	ws.activeChar = c
	err := ws.enterMapLocked(mapID, gx, gy)
	if err != nil { ws.activeChar = prev; return err }
	if err := ws.persistSaveLocked(); err != nil { ws.activeChar = prev; return err }
	return nil
}
