package server

import "fmt"

// PetProgress belongs to one pet, keyed by sprite ID for legacy save compatibility.
type PetProgress struct {
	Level      int            `json:"level"`
	Accessory  BagItem        `json:"accessory"`
	SkillRanks map[string]int `json:"skillRanks,omitempty"`
}

func (c *Character) CurrentPetProgress() PetProgress {
	pet := c.PetTraining[c.PetSprID]
	pet.Level = c.PetLevel
	return pet
}

func (c *Character) savePetProgress(pet PetProgress) {
	if c.PetTraining == nil {
		c.PetTraining = make(map[int]PetProgress)
	}
	c.PetTraining[c.PetSprID] = pet
}

type PetStats struct {
	Health  int
	Attack  int
	Defense int
}

func (db *ContentDB) PetStats(pet PetProgress) PetStats {
	stats := PetStats{Health: 70 + 14*pet.Level, Attack: 8 + 4*pet.Level, Defense: 6 + 3*pet.Level}
	if def := db.GetItemDef(pet.Accessory.ID); def != nil {
		stats.Attack += max(0, def.AtkMax)
		stats.Defense += max(0, def.DefStr)
	}
	return stats
}

func (ws *WorldServer) EquipPetAccessory(index int, expected BagItem) bool {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	c := ws.activeChar
	if c == nil || c.PetSprID <= 0 || index < 0 || index >= len(c.Inventory) {
		return false
	}
	item := c.Inventory[index]
	if item != expected || item.Count < 1 || !IsEquippableType(item.Type) {
		ws.setNoticeLocked("该物品已变化或无法装备")
		return false
	}
	before := cloneCharacter(c)
	pet := c.CurrentPetProgress()
	if item.Count == 1 {
		c.Inventory = append(c.Inventory[:index], c.Inventory[index+1:]...)
	} else {
		c.Inventory[index].Count--
	}
	if pet.Accessory.ID > 0 {
		c.Inventory = append(c.Inventory, pet.Accessory)
	}
	item.Count = 1
	pet.Accessory = item
	c.savePetProgress(pet)
	if !ws.persistProgressLocked(c, before) {
		return false
	}
	ws.setNoticeLocked("已为宠物装备 " + item.Name)
	return true
}

func (ws *WorldServer) UnequipPetAccessory() bool {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	c := ws.activeChar
	if c == nil || c.PetSprID <= 0 {
		return false
	}
	pet := c.CurrentPetProgress()
	if pet.Accessory.ID <= 0 {
		return false
	}
	before := cloneCharacter(c)
	c.Inventory = append(c.Inventory, pet.Accessory)
	pet.Accessory = BagItem{}
	c.savePetProgress(pet)
	if !ws.persistProgressLocked(c, before) {
		return false
	}
	ws.setNoticeLocked("宠物装备已放回背包")
	return true
}

func (ws *WorldServer) TrainPetSkill(skillID string) bool {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	c := ws.activeChar
	if c == nil || c.PetSprID <= 0 {
		return false
	}
	pet := c.CurrentPetProgress()
	for _, skill := range ws.skills {
		if skill.ID != skillID {
			continue
		}
		rank := pet.SkillRanks[skill.ID]
		switch {
		case rank >= skill.MaxRank:
			ws.setNoticeLocked("该技能已满级")
		case pet.Level < skill.MinLevel || pet.Level-skill.MinLevel < rank:
			ws.setNoticeLocked("宠物等级不足")
		case skill.Prerequisite != "" && pet.SkillRanks[skill.Prerequisite] < 1:
			ws.setNoticeLocked("请先训练前置技能")
		default:
			before := cloneCharacter(c)
			if pet.SkillRanks == nil {
				pet.SkillRanks = make(map[string]int)
			}
			pet.SkillRanks[skill.ID] = rank + 1
			c.savePetProgress(pet)
			if !ws.persistProgressLocked(c, before) {
				return false
			}
			ws.setNoticeLocked(fmt.Sprintf("宠物的%s已提升至 %d 级", skill.Name, rank+1))
			return true
		}
		return false
	}
	ws.setNoticeLocked("技能不存在")
	return false
}
