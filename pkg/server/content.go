package server

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const bundleRel = "bundle/data/releases/2026.11.29.1"

type JumpOption struct {
	Label string `json:"label"`
	Ref   int    `json:"ref"`
	GX    int    `json:"gx"`
	GY    int    `json:"gy"`
}

type ShopOption struct {
	Label string `json:"label"`
	Ref   int    `json:"ref"`
}

type BattleOption struct {
	Label string `json:"label"`
	Ref   int    `json:"ref"`
}

type NPCDef struct {
	ID           int            `json:"id"`
	Sign         int            `json:"sign"`
	NPCType      int            `json:"npcType"` // 0=NPC, 1=Monster, 2=Board, 3=Portal, 5=Facility
	Icon1        int            `json:"icon1"`
	BusinessIcon int            `json:"businessIcon"`
	Name         string         `json:"name"`
	Welcome      string         `json:"welcome"`
	TalkDetail   string         `json:"talkDetail"`
	Topic        string         `json:"topic"`
	Direction    int            `json:"direction"`
	X            int            `json:"x"`
	Y            int            `json:"y"`
	RangeX       int            `json:"rangeX"`
	RangeY       int            `json:"rangeY"`
	MissionData  []int          `json:"missionData"`
	Jump         []JumpOption   `json:"jump"`
	Shop         []ShopOption   `json:"shop"`
	Battle       []BattleOption `json:"battle"`
}

type MapNPCData struct {
	MapID int      `json:"mapId"`
	Name  string   `json:"name"`
	Spawn []int    `json:"spawn"`
	NPCs  []NPCDef `json:"npcs"`
}

type AIRosterEntry struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Job         int    `json:"job"`
	JobName     string `json:"jobName"`
	Level       int    `json:"level"`
	Sex         int    `json:"sex"`
	Camp        string `json:"camp"`
	Personality string `json:"personality"`
}

type AISpawnSpec struct {
	AIID int `json:"aiId"`
	X    int `json:"x"`
	Y    int `json:"y"`
}

type ExpLevelSpec struct {
	Level        int   `json:"level"`
	RequiredExp  int64 `json:"requiredExp"`
	SkillPoints  int   `json:"skillPointsOnUpgrade"`
	AttrPoints   int   `json:"attributePointsOnUpgrade"`
}

type DailyTaskDef struct {
	Name          string `json:"name"`
	ProposalLevel int    `json:"proposalLevel"`
	FrequencyMax  int    `json:"frequencyMax"`
	MapID         int    `json:"mapId"`
	PX            int    `json:"px"`
	PY            int    `json:"py"`
	NPCID         int    `json:"npcID"`
	H5TypeName    string `json:"h5TypeName"`
}

type TitleDef struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Power1 int    `json:"power1"`
	Value1 int    `json:"value1"`
	Power2 int    `json:"power2"`
	Value2 int    `json:"value2"`
}

// ContentDB holds read-only game content loaded directly from assets_pack/bundle/.
type ContentDB struct {
	MapNames   map[int]string
	MapNPCs    map[int]*MapNPCData
	AIRoster   map[int]AIRosterEntry
	AISpawns   map[int][]AISpawnSpec
	ExpCurve   map[int]ExpLevelSpec
	DailyTasks []DailyTaskDef
	Titles     []TitleDef
	TotalNPCs  int
}

func LoadContentDB(assetsDir string) *ContentDB {
	db := &ContentDB{
		MapNames: make(map[int]string, 192),
		MapNPCs:  make(map[int]*MapNPCData, 192),
		AIRoster: make(map[int]AIRosterEntry, 2048),
		AISpawns: make(map[int][]AISpawnSpec, 192),
		ExpCurve: make(map[int]ExpLevelSpec, 100),
	}
	base := filepath.Join(assetsDir, filepath.FromSlash(bundleRel))

	// 1. base/mapNames.json
	if raw, err := os.ReadFile(filepath.Join(base, "base", "mapNames.json")); err == nil {
		var doc struct {
			Records []struct {
				MapID int    `json:"mapID"`
				Name  string `json:"name"`
			} `json:"records"`
		}
		if json.Unmarshal(raw, &doc) == nil {
			for _, rec := range doc.Records {
				if rec.MapID > 0 && rec.Name != "" {
					db.MapNames[rec.MapID] = rec.Name
				}
			}
		}
	}

	// 2. npcs/npcs.json
	if raw, err := os.ReadFile(filepath.Join(base, "npcs", "npcs.json")); err == nil {
		var doc struct {
			Maps []MapNPCData `json:"maps"`
		}
		if json.Unmarshal(raw, &doc) == nil {
			for i := range doc.Maps {
				m := doc.Maps[i]
				cp := m
				db.MapNPCs[m.MapID] = &cp
				db.TotalNPCs += len(m.NPCs)
				if m.Name != "" && db.MapNames[m.MapID] == "" {
					db.MapNames[m.MapID] = m.Name
				}
			}
		}
	}
	// Guarantee classic city names
	defaults := map[int]string{
		1:   "新手村",
		2:   "百草林",
		3:   "桃花溪",
		4:   "迎客殿",
		5:   "新月古镇",
		6:   "断魂坡",
		14:  "新月古镇广场",
		35:  "风沙镇",
		98:  "喜庆广场",
		818: "主墓室",
		960: "太阳城",
	}
	for id, name := range defaults {
		if db.MapNames[id] == "" {
			db.MapNames[id] = name
		}
	}

	// 3. aiplayers/roster.json + world_plan.json
	if raw, err := os.ReadFile(filepath.Join(base, "aiplayers", "roster.json")); err == nil {
		var doc struct {
			Players []AIRosterEntry `json:"players"`
		}
		if json.Unmarshal(raw, &doc) == nil {
			for _, p := range doc.Players {
				db.AIRoster[p.ID] = p
			}
		}
	}
	if raw, err := os.ReadFile(filepath.Join(base, "aiplayers", "world_plan.json")); err == nil {
		var doc struct {
			Maps []struct {
				MapID  int           `json:"mapId"`
				Spawns []AISpawnSpec `json:"spawns"`
			} `json:"maps"`
		}
		if json.Unmarshal(raw, &doc) == nil {
			for _, m := range doc.Maps {
				db.AISpawns[m.MapID] = m.Spawns
			}
		}
	}

	// 4. expcurve/levels.json
	if raw, err := os.ReadFile(filepath.Join(base, "expcurve", "levels.json")); err == nil {
		var doc struct {
			Levels []ExpLevelSpec `json:"levels"`
		}
		if json.Unmarshal(raw, &doc) == nil {
			for _, lv := range doc.Levels {
				db.ExpCurve[lv.Level] = lv
			}
		}
	}

	// 5. daily/tasks.json (official daily activity board)
	if raw, err := os.ReadFile(filepath.Join(base, "daily", "tasks.json")); err == nil {
		var doc struct {
			Tasks []DailyTaskDef `json:"tasks"`
		}
		if json.Unmarshal(raw, &doc) == nil {
			db.DailyTasks = doc.Tasks
		}
	}

	// 6. titles/titles.json (official title catalogue)
	if raw, err := os.ReadFile(filepath.Join(base, "titles", "titles.json")); err == nil {
		var doc struct {
			Titles []TitleDef `json:"titles"`
		}
		if json.Unmarshal(raw, &doc) == nil {
			db.Titles = doc.Titles
		}
	}

	return db
}

func (db *ContentDB) MapDisplayName(mapID int) string {
	if name, ok := db.MapNames[mapID]; ok && name != "" {
		return name
	}
	return fmt.Sprintf("地图#%d", mapID)
}

func (db *ContentDB) RequiredExpForLevel(lv int) int64 {
	if spec, ok := db.ExpCurve[lv]; ok && spec.RequiredExp > 0 {
		return spec.RequiredExp
	}
	if lv >= 97 {
		return 0
	}
	return int64(lv * lv * 200)
}
