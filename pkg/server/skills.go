package server

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// SkillDefinition describes an available training option from mods/skills.json.
type SkillDefinition struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	MinLevel     int    `json:"minLevel"`
	MaxRank      int    `json:"maxRank"`
	PointCost    int    `json:"pointCost"`
	Prerequisite string `json:"prerequisite,omitempty"`
}

func loadSkills(modsDir string) []SkillDefinition {
	raw, err := os.ReadFile(filepath.Join(modsDir, "skills.json"))
	if err != nil {
		return nil
	}
	var skills []SkillDefinition
	if json.Unmarshal(raw, &skills) != nil {
		return nil
	}
	seen := make(map[string]bool, len(skills))
	valid := skills[:0]
	for _, skill := range skills {
		if skill.ID == "" || skill.Name == "" || skill.MinLevel < 1 || skill.MaxRank < 1 || skill.PointCost < 1 || seen[skill.ID] || skill.Prerequisite == skill.ID {
			continue
		}
		seen[skill.ID] = true
		valid = append(valid, skill)
	}
	return valid
}

func (ws *WorldServer) Skills() []SkillDefinition {
	return append([]SkillDefinition(nil), ws.skills...)
}

// UpgradeSkill learns or raises a configured skill by one rank.
func (ws *WorldServer) UpgradeSkill(skillID string) bool {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	c := ws.activeChar
	if c == nil {
		return false
	}
	for _, skill := range ws.skills {
		if skill.ID != skillID {
			continue
		}
		rank := c.SkillRanks[skill.ID]
		switch {
		case rank >= skill.MaxRank:
			ws.setNoticeLocked("该技能已满级")
		case c.Level < skill.MinLevel:
			ws.setNoticeLocked(fmt.Sprintf("需要人物等级 %d", skill.MinLevel))
		case skill.Prerequisite != "" && c.SkillRanks[skill.Prerequisite] < 1:
			ws.setNoticeLocked("请先学习前置技能")
		case c.SkillPts < skill.PointCost:
			ws.setNoticeLocked(fmt.Sprintf("技能点不足，需要 %d 点", skill.PointCost))
		default:
			before := cloneCharacter(c)
			if c.SkillRanks == nil {
				c.SkillRanks = make(map[string]int)
			}
			c.SkillPts -= skill.PointCost
			c.SkillRanks[skill.ID] = rank + 1
			if !ws.persistProgressLocked(c, before) {
				return false
			}
			ws.setNoticeLocked(fmt.Sprintf("%s已提升至 %d 级", skill.Name, rank+1))
			return true
		}
		return false
	}
	ws.setNoticeLocked("技能不存在")
	return false
}
