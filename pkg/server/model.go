package server

import "time"

type RacePreset struct {
	ID    int
	Name  string
	Jobs  []string
	MapID int
}

var RacePresets = []RacePreset{
	{ID: 0, Name: "东方", Jobs: []string{"侠客", "法师", "战士"}, MapID: 1},
	{ID: 1, Name: "西方", Jobs: []string{"战士", "圣骑士", "法师"}, MapID: 14},
	{ID: 2, Name: "修真", Jobs: []string{"修真者", "法师", "侠客"}, MapID: 5},
	{ID: 3, Name: "蛮族", Jobs: []string{"战士", "猎人", "锤师"}, MapID: 35},
}

type BagItem struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	Count        int    `json:"count"`
	IconIdx      int    `json:"iconIdx,omitempty"`      // common/1.png frame index (0..79)
	Type         int    `json:"type,omitempty"`         // official Item.type (0..39)
	Grade        int    `json:"grade,omitempty"`        // official Item.grade (0..5)
	EquipIcon    int    `json:"equipIcon,omitempty"`    // official GameSprite fragment ID
	Price        int    `json:"price,omitempty"`        // official sell price in coins
	Binded       bool   `json:"binded,omitempty"`       // true once equipped/auto-bound
	Star         int    `json:"star,omitempty"`         // enhancement star level
	GemCount     int    `json:"gemCount,omitempty"`     // inlaid gem count
	EnchantPower int    `json:"enchantPower,omitempty"` // official Define.POWER_* enchant stat
	EnchantValue int    `json:"enchantValue,omitempty"` // enchant bonus value
	StallPrice   int    `json:"stallPrice,omitempty"`   // player stall asking price in coins
	Kind         string `json:"kind,omitempty"`         // consumable / equip / material
	Desc         string `json:"desc,omitempty"`
}

type ChatMessage struct {
	Channel string // "世界", "当前", "系统"
	Sender  string
	Text    string
}

type Character struct {
	ID              int                 `json:"id"`
	Name            string              `json:"name"`
	Race            string              `json:"race"`
	Faction         string              `json:"faction,omitempty"`  // 阵营 (3.ui ev=14)
	Hometown        string              `json:"hometown,omitempty"` // 属地 (3.ui ev=92)
	Country         string              `json:"country,omitempty"`  // 国家 (3.ui ev=17)
	Rank            string              `json:"rank,omitempty"`     // 官阶 (3.ui ev=16)
	Job             string              `json:"job"`
	Sex             int                 `json:"sex"` // 0=男(SPR 100), 1=女(SPR 300)
	SprID           int                 `json:"sprId"`
	Level           int                 `json:"level"`
	Exp             int64               `json:"exp"`
	MaxExp          int64               `json:"maxExp"`
	HP              int                 `json:"hp"`
	MaxHP           int                 `json:"maxHp"`
	MP              int                 `json:"mp"`
	MaxMP           int                 `json:"maxMp"`
	Str             int                 `json:"str"`
	Con             int                 `json:"con"`
	Int             int                 `json:"int"`
	Agi             int                 `json:"agi"`
	Wis             int                 `json:"wis,omitempty"` // 感知 (3.ui ev=28)
	AtkMin          int                 `json:"atkMin,omitempty"`
	AtkMax          int                 `json:"atkMax,omitempty"`
	DefStr          int                 `json:"defStr,omitempty"`
	DefAgi          int                 `json:"defAgi,omitempty"`
	DefMag          int                 `json:"defMag,omitempty"`
	CombatPower     int                 `json:"combatPower,omitempty"`
	SkillPts        int                 `json:"skillPts"`
	SkillRanks      map[string]int      `json:"skillRanks,omitempty"`
	AttrPts         int                 `json:"attrPts"`
	Gold            int64               `json:"gold"`
	Silver          int64               `json:"silver"`
	Coins           int64               `json:"coins"`
	MapID           int                 `json:"mapId"`
	GX              int                 `json:"gx"`
	GY              int                 `json:"gy"`
	Dir             int                 `json:"dir"` // 0=right, 1=left, 2=down, 3=up
	Inventory       []BagItem           `json:"inventory"`
	Equipped        map[int]BagItem     `json:"equipped"`               // slotPos 0..17 -> real equipped BagItem
	Storage         []BagItem           `json:"storage,omitempty"`      // legacy page 1 storage (migrated to StoragePages[1])
	StoragePages    map[int][]BagItem   `json:"storagePages,omitempty"` // 移动仓库 1..9 (MoveWarehouse.java)
	ShopMode        bool                `json:"shopMode,omitempty"`     // true when player stall is open
	ShopName        string              `json:"shopName,omitempty"`     // player stall title
	ShopType        int                 `json:"shopType,omitempty"`     // 0=普通摆摊, 1=附魔摆摊
	StallItems      []BagItem           `json:"stallItems,omitempty"`   // items listed on player's active stall
	ActiveTitle     string              `json:"activeTitle,omitempty"`
	PetName         string              `json:"petName,omitempty"`
	PetSprID        int                 `json:"petSprId,omitempty"`
	PetActive       bool                `json:"petActive,omitempty"`
	PetLevel        int                 `json:"petLevel,omitempty"`
	PetTraining     map[int]PetProgress `json:"petTraining,omitempty"`
	ClaimedMails    map[string]bool     `json:"claimedMails,omitempty"`
	ClaimedAchieves map[string]bool     `json:"claimedAchieves,omitempty"`
	QuestLog        []QuestEntry        `json:"questLog,omitempty"` // 任务面板 (37.ui) 已接/已完成任务
	SignedDays      int                 `json:"signedDays,omitempty"`
	VIPLevel        int                 `json:"vipLevel,omitempty"`
	VIPExp          int64               `json:"vipExp,omitempty"`
	RechargeTotal   int64               `json:"rechargeTotal,omitempty"`
	CreatedAt       time.Time           `json:"createdAt"`
}

type AccountSave struct {
	Version    int          `json:"version"`
	LastCharID int          `json:"lastCharId"`
	NextCharID int          `json:"nextCharId"`
	Characters []*Character `json:"characters"`
}

// QuestEntry is one row of the official 任务 panel (37.ui):
// 主线任务 / 支线任务 group header + quest name + 完成 state.
type QuestEntry struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Group string `json:"group,omitempty"` // 主线任务 / 支线任务
	Done  bool   `json:"done,omitempty"`
	Step  int    `json:"step,omitempty"` // 当前进度
	Total int    `json:"total,omitempty"`
}

// LiveAIPlayer represents a roaming AI citizen in the current map.
type LiveAIPlayer struct {
	ID        int
	Name      string
	JobName   string
	Level     int
	Sex       int
	SprID     int
	PX, PY    float64
	TargetX   float64
	TargetY   float64
	FacingR   bool
	Walking   bool
	WaitTimer float64
}

// NPCDialog is returned when the player taps/interacts with an NPC.
type NPCDialog struct {
	NPC     NPCDef
	Title   string
	Body    string
	Jumps   []JumpOption
	Shops   []ShopOption
	Battles []BattleOption
}

// QuickWarpPoint defines handy city shortcuts for the GM panel & world map.
type QuickWarpPoint struct {
	Name  string
	MapID int
	GX    int
	GY    int
}

var QuickWarps = []QuickWarpPoint{
	{Name: "新手村", MapID: 1, GX: 19, GY: 15},
	{Name: "新月古镇广场", MapID: 14, GX: 20, GY: 20},
	{Name: "新月古镇", MapID: 5, GX: 20, GY: 15},
	{Name: "太阳城", MapID: 960, GX: 25, GY: 20},
	{Name: "风沙镇", MapID: 35, GX: 22, GY: 20},
	{Name: "喜庆广场", MapID: 98, GX: 20, GY: 17},
	{Name: "断魂坡", MapID: 6, GX: 15, GY: 16},
	{Name: "主墓室", MapID: 818, GX: 20, GY: 15},
}
