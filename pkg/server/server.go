package server

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"sync"
	"time"

	"worldol-native/pkg/assets"
	"worldol-native/pkg/server/mods"
)

// WorldServer is the in-process Go game server (single binary on Windows & iOS).
type WorldServer struct {
	mu        sync.RWMutex
	content   *ContentDB
	res       *assets.Resolver
	assetsDir string
	modsDir   string
	skills    []SkillDefinition
	savePath  string
	rules     mods.Rules
	save      AccountSave

	activeChar *Character
	activeMap  *assets.GameMap
	liveAI     []*LiveAIPlayer
	rng        *rand.Rand
	notice     string
	noticeAt   time.Time
	chatLog    []ChatMessage
}

func NewWorldServer(res *assets.Resolver, assetsDir, modsDir, saveDir string) *WorldServer {
	if saveDir == "" {
		saveDir = filepath.Join(filepath.Dir(assetsDir), "..", "saves")
	}
	ws := &WorldServer{
		content:   LoadContentDB(assetsDir),
		res:       res,
		assetsDir: assetsDir,
		modsDir:   modsDir,
		skills:    loadSkills(modsDir),
		savePath:  filepath.Join(saveDir, "save.json"),
		rules:     mods.LoadRules(modsDir),
		rng:       rand.New(rand.NewSource(time.Now().UnixNano())),
	}
	ws.loadSave()
	ws.chatLog = []ChatMessage{
		{Channel: "系统", Sender: "公告", Text: "欢迎来到世界OL原生单机版 (60FPS Metal/DX)"},
		{Channel: "世界", Sender: "财神爷", Text: "新月古镇广场好礼不断，点击邮件可领开服福利！"},
		{Channel: "当前", Sender: "侠客训练师", Text: "点击人物面板可自由加点、佩戴称号与查看装备。"},
	}
	return ws
}

func (ws *WorldServer) Content() *ContentDB { return ws.content }

// LastCharID returns the most recently selected character id (0 if none).
func (ws *WorldServer) LastCharID() int {
	ws.mu.RLock()
	defer ws.mu.RUnlock()
	return ws.save.LastCharID
}

func (ws *WorldServer) Rules() mods.Rules {
	ws.mu.RLock()
	defer ws.mu.RUnlock()
	return ws.rules
}

func (ws *WorldServer) Notice() string {
	ws.mu.RLock()
	defer ws.mu.RUnlock()
	if ws.notice != "" && time.Since(ws.noticeAt) < 4*time.Second {
		return ws.notice
	}
	return ""
}

// SetNotice publishes a short banner message (used by HUD toggles such as 自动战斗).
func (ws *WorldServer) SetNotice(msg string) {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	ws.setNoticeLocked(msg)
}

func (ws *WorldServer) setNoticeLocked(msg string) {
	ws.notice = msg
	ws.noticeAt = time.Now()
}

func (ws *WorldServer) loadSave() {
	ws.save = AccountSave{Version: 1, NextCharID: 1001}
	raw, err := os.ReadFile(ws.savePath)
	if err != nil {
		return
	}
	if err := json.Unmarshal(raw, &ws.save); err != nil {
		ws.save = AccountSave{Version: 1, NextCharID: 1001}
	}
	if ws.save.NextCharID < 1001 {
		ws.save.NextCharID = 1001 + len(ws.save.Characters)
	}
}

func (ws *WorldServer) persistSaveLocked() error {
	dir := filepath.Dir(ws.savePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(&ws.save, "", "  ")
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".save-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(raw)
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), ws.savePath)
}

func (ws *WorldServer) persistProgressLocked(c, before *Character) bool {
	if err := ws.persistSaveLocked(); err != nil {
		*c = *before
		ws.setNoticeLocked("养成进度保存失败，请重试")
		return false
	}
	return true
}

func (ws *WorldServer) ListCharacters() []*Character {
	ws.mu.RLock()
	defer ws.mu.RUnlock()
	out := make([]*Character, len(ws.save.Characters))
	for i, c := range ws.save.Characters {
		out[i] = cloneCharacter(c)
	}
	return out
}

func cloneCharacter(c *Character) *Character {
	if c == nil {
		return nil
	}
	cp := *c
	cp.SkillRanks = maps.Clone(c.SkillRanks)
	cp.PetTraining = maps.Clone(c.PetTraining)
	for id, pet := range cp.PetTraining {
		pet.SkillRanks = maps.Clone(pet.SkillRanks)
		cp.PetTraining[id] = pet
	}
	if len(c.Inventory) > 0 {
		cp.Inventory = make([]BagItem, len(c.Inventory))
		copy(cp.Inventory, c.Inventory)
	}
	if len(c.Storage) > 0 {
		cp.Storage = make([]BagItem, len(c.Storage))
		copy(cp.Storage, c.Storage)
	}
	if len(c.StoragePages) > 0 {
		cp.StoragePages = make(map[int][]BagItem, len(c.StoragePages))
		for k, v := range c.StoragePages {
			s := make([]BagItem, len(v))
			copy(s, v)
			cp.StoragePages[k] = s
		}
	}
	if len(c.StallItems) > 0 {
		cp.StallItems = make([]BagItem, len(c.StallItems))
		copy(cp.StallItems, c.StallItems)
	}
	cp.Equipped = maps.Clone(c.Equipped)
	cp.ClaimedMails = maps.Clone(c.ClaimedMails)
	cp.ClaimedAchieves = maps.Clone(c.ClaimedAchieves)
	return &cp
}

func (ws *WorldServer) ActiveCharacter() *Character {
	ws.mu.RLock()
	defer ws.mu.RUnlock()
	return cloneCharacter(ws.activeChar)
}

func (ws *WorldServer) ActiveMap() *assets.GameMap {
	ws.mu.RLock()
	defer ws.mu.RUnlock()
	return ws.activeMap
}

func (ws *WorldServer) CurrentMapNPCs() []NPCDef {
	ws.mu.RLock()
	defer ws.mu.RUnlock()
	if ws.activeChar == nil {
		return nil
	}
	if md, ok := ws.content.MapNPCs[ws.activeChar.MapID]; ok {
		out := make([]NPCDef, len(md.NPCs))
		copy(out, md.NPCs)
		return out
	}
	return nil
}

func (ws *WorldServer) LiveAIPlayers() []LiveAIPlayer {
	ws.mu.RLock()
	defer ws.mu.RUnlock()
	out := make([]LiveAIPlayer, len(ws.liveAI))
	for i, a := range ws.liveAI {
		out[i] = *a
	}
	return out
}

func recalcCharacterStats(c *Character, db *ContentDB) {
	if c.Level < 1 {
		c.Level = 1
	}
	bonusHP := 0
	bonusMP := 0
	atkMin := 12 + c.Str*2 + c.Level*3
	atkMax := 20 + c.Str*3 + c.Level*5
	defStr := 10 + c.Con*2 + c.Level*2
	defAgi := 10 + c.Agi*2 + c.Level*2
	defMag := 10 + c.Int*2 + c.Level*2

	for _, eq := range c.Equipped {
		applyPower := func(pID, pVal int) {
			switch pID {
			case 11: // POWER_HPMAX
				bonusHP += pVal
			case 13: // POWER_MPMAX
				bonusMP += pVal
			case 58, 59, 60: // POWER_ATK_STR / AGI / MAGIC
				atkMin += pVal
				atkMax += pVal
			case 61: // POWER_DEF_STR
				defStr += pVal
			case 62: // POWER_DEF_AGI
				defAgi += pVal
			case 63: // POWER_DEF_MAGIC
				defMag += pVal
			}
		}
		if eq.EnchantPower > 0 && eq.EnchantValue != 0 {
			applyPower(eq.EnchantPower, eq.EnchantValue)
		}
		if db != nil {
			if def := db.GetItemDef(eq.ID); def != nil {
				atkMin += def.AtkMin
				atkMax += def.AtkMax
				defStr += def.DefStr
				defAgi += def.DefAgi
				defMag += def.DefMag
				for _, pv := range [][2]int{{def.Power1, def.PowerValue1}, {def.Power2, def.PowerValue2}, {def.Power3, def.PowerValue3}} {
					applyPower(pv[0], pv[1])
				}
				if eq.Binded || def.AutoBinding != 0 {
					applyPower(def.BindPower1, def.BindPowerVal1)
					applyPower(def.BindPower2, def.BindPowerVal2)
				}
			}
		}
	}

	c.MaxHP = 220 + c.Level*68 + c.Con*15 + bonusHP
	c.MaxMP = 120 + c.Level*36 + c.Int*12 + bonusMP
	if c.HP <= 0 || c.HP > c.MaxHP {
		c.HP = c.MaxHP
	}
	if c.MP <= 0 || c.MP > c.MaxMP {
		c.MP = c.MaxMP
	}
	c.AtkMin = atkMin
	c.AtkMax = atkMax
	c.DefStr = defStr
	c.DefAgi = defAgi
	c.DefMag = defMag
	c.CombatPower = c.Level*320 + (atkMin+atkMax)*4 + (defStr+defAgi+defMag)*2 + (c.Str+c.Con+c.Int+c.Agi)*18 + len(c.Equipped)*180
	c.MaxExp = db.RequiredExpForLevel(c.Level)
}

func (ws *WorldServer) CreateCharacter(name, race, job string, sex int, startMapID int) (*Character, error) {
	ws.mu.Lock()
	defer ws.mu.Unlock()

	if len(ws.save.Characters) >= 4 {
		return nil, fmt.Errorf("最多创建 4 个角色")
	}
	if name == "" {
		name = fmt.Sprintf("世界旅者%d", ws.save.NextCharID%1000)
	}
	if startMapID <= 0 {
		startMapID = 14 // 新月古镇广场
	}
	sprID := 100
	if sex == 1 {
		sprID = 300
	}
	c := &Character{
		ID:              ws.save.NextCharID,
		Name:            name,
		Race:            race,
		Job:             job,
		Sex:             sex,
		SprID:           sprID,
		Level:           1,
		Exp:             0,
		Str:             12,
		Con:             12,
		Int:             12,
		Agi:             12,
		SkillPts:        10,
		AttrPts:         3,
		Gold:            ws.rules.StarterWallet.Gold,
		Silver:          ws.rules.StarterWallet.Silver,
		Coins:           ws.rules.StarterWallet.Coins,
		MapID:           startMapID,
		GX:              20,
		GY:              20,
		Dir:             3,
		Inventory:       buildStarterInventory(ws.content),
		Equipped:        buildStarterEquipped(ws.content),
		Storage:         buildStarterStorage(ws.content),
		ActiveTitle:     "给力！",
		PetName:         "苍穹神鹰",
		PetSprID:        500,
		PetActive:       true,
		PetLevel:        9,
		ClaimedMails:    map[string]bool{},
		ClaimedAchieves: map[string]bool{},
		CreatedAt:       time.Now(),
	}
	ensureCharExtra(c, ws.content)
	recalcCharacterStats(c, ws.content)
	ws.save.NextCharID++
	ws.save.Characters = append(ws.save.Characters, c)
	ws.save.LastCharID = c.ID
	ws.persistSaveLocked()

	return cloneCharacter(c), nil
}

// DeleteCharacter removes a character from the local save (216.ui 删除角色).
func (ws *WorldServer) DeleteCharacter(charID int) bool {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	for i, c := range ws.save.Characters {
		if c.ID == charID {
			ws.save.Characters = append(ws.save.Characters[:i], ws.save.Characters[i+1:]...)
			if ws.activeChar != nil && ws.activeChar.ID == charID {
				ws.activeChar = nil
			}
			if ws.save.LastCharID == charID {
				ws.save.LastCharID = 0
				if len(ws.save.Characters) > 0 {
					ws.save.LastCharID = ws.save.Characters[0].ID
				}
			}
			ws.persistSaveLocked()
			return true
		}
	}
	return false
}

func (ws *WorldServer) SelectCharacter(charID int) (*Character, error) {
	ws.mu.Lock()
	defer ws.mu.Unlock()

	var target *Character
	for _, c := range ws.save.Characters {
		if c.ID == charID {
			target = c
			break
		}
	}
	if target == nil {
		return nil, fmt.Errorf("角色 %d 不存在", charID)
	}
	ws.activeChar = target
	ensureCharExtra(ws.activeChar, ws.content)
	recalcCharacterStats(ws.activeChar, ws.content)
	ws.save.LastCharID = target.ID
	if err := ws.enterMapLocked(target.MapID, target.GX, target.GY); err != nil {
		// Fallback to Map 14 if saved map fails
		_ = ws.enterMapLocked(14, 20, 20)
	}
	ws.persistSaveLocked()
	ws.setNoticeLocked(fmt.Sprintf("欢迎回到世界OL · %s", ws.content.MapDisplayName(target.MapID)))
	return cloneCharacter(target), nil
}

func findNearestWalkable(m *assets.GameMap, gx, gy int) (int, int) {
	if m == nil {
		return gx, gy
	}
	if gx < 0 {
		gx = m.Cols / 2
	}
	if gy < 0 {
		gy = m.Rows / 2
	}
	if gx >= m.Cols {
		gx = m.Cols - 1
	}
	if gy >= m.Rows {
		gy = m.Rows - 1
	}
	if m.IsCanPass(gx, gy) {
		return gx, gy
	}
	for rad := 1; rad < 20; rad++ {
		for dy := -rad; dy <= rad; dy++ {
			for dx := -rad; dx <= rad; dx++ {
				if m.IsCanPass(gx+dx, gy+dy) {
					return gx + dx, gy + dy
				}
			}
		}
	}
	return m.Cols / 2, m.Rows / 2
}

func (ws *WorldServer) enterMapLocked(mapID, gx, gy int) error {
	m, err := ws.res.LoadMap(mapID)
	if err != nil {
		return err
	}
	if gx <= 0 && gy <= 0 {
		if md, ok := ws.content.MapNPCs[mapID]; ok && len(md.Spawn) >= 2 {
			gx, gy = md.Spawn[0], md.Spawn[1]
		} else {
			gx, gy = m.Cols/2, m.Rows/2
		}
	}
	gx, gy = findNearestWalkable(m, gx, gy)
	ws.activeMap = m
	if ws.activeChar != nil {
		ws.activeChar.MapID = mapID
		ws.activeChar.GX = gx
		ws.activeChar.GY = gy
	}
	ws.spawnAIPlayersLocked(mapID, m)
	return nil
}

func (ws *WorldServer) spawnAIPlayersLocked(mapID int, m *assets.GameMap) {
	ws.liveAI = nil
	spawns := ws.content.AISpawns[mapID]
	// Limit active roaming AI actors per map for clean readability & 60fps
	maxAI := 12
	if len(spawns) < maxAI {
		maxAI = len(spawns)
	}
	for i := 0; i < maxAI; i++ {
		sp := spawns[i]
		entry, ok := ws.content.AIRoster[sp.AIID]
		if !ok {
			entry = AIRosterEntry{
				ID:      sp.AIID,
				Name:    fmt.Sprintf("侠客%d", sp.AIID%1000),
				JobName: "战士",
				Level:   25 + (i * 5 % 60),
				Sex:     i & 1,
			}
		}
		gx, gy := findNearestWalkable(m, sp.X, sp.Y)
		sprID := 100
		if entry.Sex == 1 {
			sprID = 300
		}
		px := float64(gx*assets.MapTileSize + 12)
		py := float64(gy*assets.MapTileSize + 18)
		ws.liveAI = append(ws.liveAI, &LiveAIPlayer{
			ID:        entry.ID,
			Name:      entry.Name,
			JobName:   entry.JobName,
			Level:     entry.Level,
			Sex:       entry.Sex,
			SprID:     sprID,
			PX:        px,
			PY:        py,
			TargetX:   px,
			TargetY:   py,
			WaitTimer: float64(1 + ws.rng.Intn(4)),
		})
	}
}

func (ws *WorldServer) TickAI(dt float64) {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	m := ws.activeMap
	if m == nil || len(ws.liveAI) == 0 {
		return
	}
	const aiSpeed = 38.0 // px/sec
	for _, ai := range ws.liveAI {
		if ai.Walking {
			dx := ai.TargetX - ai.PX
			dy := ai.TargetY - ai.PY
			dist := math.Hypot(dx, dy)
			step := aiSpeed * dt
			if dist <= step || dist < 1 {
				ai.PX = ai.TargetX
				ai.PY = ai.TargetY
				ai.Walking = false
				ai.WaitTimer = 2.0 + ws.rng.Float64()*4.0
			} else {
				ai.PX += (dx / dist) * step
				ai.PY += (dy / dist) * step
				if dx > 1 {
					ai.FacingR = true
				} else if dx < -1 {
					ai.FacingR = false
				}
			}
		} else {
			ai.WaitTimer -= dt
			if ai.WaitTimer <= 0 {
				cgx := int(ai.PX) / assets.MapTileSize
				cgy := int(ai.PY) / assets.MapTileSize
				ngx := cgx + ws.rng.Intn(7) - 3
				ngy := cgy + ws.rng.Intn(7) - 3
				if m.IsCanPass(ngx, ngy) {
					ai.TargetX = float64(ngx*assets.MapTileSize + 12)
					ai.TargetY = float64(ngy*assets.MapTileSize + 18)
					ai.Walking = true
				} else {
					ai.WaitTimer = 1.5
				}
			}
		}
	}
}

func (ws *WorldServer) UpdatePlayerPos(gx, gy, dir int) {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	if ws.activeChar == nil {
		return
	}
	ws.activeChar.GX = gx
	ws.activeChar.GY = gy
	ws.activeChar.Dir = dir
}

func (ws *WorldServer) SaveNow() {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	ws.persistSaveLocked()
}

func (ws *WorldServer) Teleport(mapID, gx, gy int) error {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	if ws.activeChar == nil {
		return fmt.Errorf("未选择角色")
	}
	if err := ws.enterMapLocked(mapID, gx, gy); err != nil {
		return err
	}
	ws.persistSaveLocked()
	ws.setNoticeLocked(fmt.Sprintf("已传送至 %s (Map #%d)", ws.content.MapDisplayName(mapID), mapID))
	return nil
}

func (ws *WorldServer) InteractNPC(npcID int) *NPCDialog {
	ws.mu.RLock()
	defer ws.mu.RUnlock()
	if ws.activeChar == nil {
		return nil
	}
	md := ws.content.MapNPCs[ws.activeChar.MapID]
	if md == nil {
		return nil
	}
	for _, n := range md.NPCs {
		if n.ID == npcID {
			title := n.Name
			if title == "" && n.Topic != "" {
				title = n.Topic
			}
			if title == "" {
				title = fmt.Sprintf("NPC#%d", n.ID)
			}
			body := n.TalkDetail
			if body == "" {
				body = n.Welcome
			}
			if body == "" {
				body = n.Topic
			}
			if body == "" {
				body = "你好，冒险者！欢迎来到世界OL原生单机版。"
			}
			return &NPCDialog{
				NPC:     n,
				Title:   title,
				Body:    body,
				Jumps:   n.Jump,
				Shops:   n.Shop,
				Battles: n.Battle,
			}
		}
	}
	return nil
}

// --- GM & Modding Commands ---

func (ws *WorldServer) GMAddCurrency(gold, silver, coins int64) {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	if ws.activeChar == nil {
		return
	}
	ws.activeChar.Gold += gold
	ws.activeChar.Silver += silver
	ws.activeChar.Coins += coins
	ws.persistSaveLocked()
	ws.setNoticeLocked(fmt.Sprintf("GM 发放货币: 金+%d 银+%d 铜+%d", gold, silver, coins))
}

func (ws *WorldServer) GMSetLevel(level int) {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	if ws.activeChar == nil {
		return
	}
	if level < 1 {
		level = 1
	}
	if level > ws.rules.LevelCap {
		level = ws.rules.LevelCap
	}
	diff := level - ws.activeChar.Level
	ws.activeChar.Level = level
	ws.activeChar.Exp = 0
	if diff > 0 {
		ws.activeChar.AttrPts += diff * 3
		ws.activeChar.SkillPts += diff * 50
	}
	recalcCharacterStats(ws.activeChar, ws.content)
	ws.activeChar.HP = ws.activeChar.MaxHP
	ws.activeChar.MP = ws.activeChar.MaxMP
	ws.persistSaveLocked()
	ws.setNoticeLocked(fmt.Sprintf("GM 等级已设为 Lv.%d (上限 %d)", level, ws.rules.LevelCap))
}

func (ws *WorldServer) GMAddExp(amount int64) {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	if ws.activeChar == nil || amount <= 0 {
		return
	}
	scaled := int64(float64(amount) * ws.rules.ExpMultiplier)
	ws.activeChar.Exp += scaled
	leveled := 0
	for ws.activeChar.Level < ws.rules.LevelCap {
		req := ws.content.RequiredExpForLevel(ws.activeChar.Level)
		if req <= 0 || ws.activeChar.Exp < req {
			break
		}
		ws.activeChar.Exp -= req
		ws.activeChar.Level++
		ws.activeChar.AttrPts += 3
		ws.activeChar.SkillPts += ws.activeChar.Level * 10
		leveled++
	}
	recalcCharacterStats(ws.activeChar, ws.content)
	if leveled > 0 {
		ws.activeChar.HP = ws.activeChar.MaxHP
		ws.activeChar.MP = ws.activeChar.MaxMP
		ws.setNoticeLocked(fmt.Sprintf("获得经验 +%d，升至 Lv.%d!", scaled, ws.activeChar.Level))
	} else {
		ws.setNoticeLocked(fmt.Sprintf("获得经验 +%d (%.1fx 倍率)", scaled, ws.rules.ExpMultiplier))
	}
	ws.persistSaveLocked()
}

func (ws *WorldServer) GMReloadRules() mods.Rules {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	ws.rules = mods.LoadRules(ws.modsDir)
	ws.setNoticeLocked(fmt.Sprintf("已热重载 mods/rules.json (经验 %.1fx / 等级上限 %d)", ws.rules.ExpMultiplier, ws.rules.LevelCap))
	return ws.rules
}

func (ws *WorldServer) GMUpdateRules(r mods.Rules) error {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	if r.LevelCap <= 0 {
		r.LevelCap = 97
	}
	if r.ExpMultiplier <= 0 {
		r.ExpMultiplier = 1.0
	}
	if r.DropMultiplier <= 0 {
		r.DropMultiplier = 1.0
	}
	ws.rules = r
	if ws.modsDir != "" {
		_ = os.MkdirAll(ws.modsDir, 0755)
		if raw, err := json.MarshalIndent(r, "", "  "); err == nil {
			_ = os.WriteFile(filepath.Join(ws.modsDir, "rules.json"), raw, 0644)
		}
	}
	ws.setNoticeLocked(fmt.Sprintf("mods 规则已保存生效 (经验 %.1fx / 掉率 %.1fx)", r.ExpMultiplier, r.DropMultiplier))
	return nil
}

// FindPathAStar computes a shortest walkable grid path from (sx,sy) to (tx,ty).
func FindPathAStar(m *assets.GameMap, sx, sy, tx, ty int) [][2]int {
	if m == nil || (sx == tx && sy == ty) {
		return nil
	}
	if !m.IsCanPass(tx, ty) {
		tx, ty = findNearestWalkable(m, tx, ty)
		if sx == tx && sy == ty {
			return nil
		}
	}
	total := m.Cols * m.Rows
	if total <= 0 {
		return nil
	}
	idxOf := func(x, y int) int { return y*m.Cols + x }
	start := idxOf(sx, sy)
	goal := idxOf(tx, ty)

	gScore := make([]int, total)
	parent := make([]int, total)
	closed := make([]bool, total)
	for i := range gScore {
		gScore[i] = 1 << 29
		parent[i] = -1
	}
	gScore[start] = 0
	open := []int{start}
	inOpen := make([]bool, total)
	inOpen[start] = true

	heur := func(x, y int) int {
		dx := x - tx
		if dx < 0 {
			dx = -dx
		}
		dy := y - ty
		if dy < 0 {
			dy = -dy
		}
		return dx + dy
	}

	dirs := [4][2]int{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}
	steps := 0
	for len(open) > 0 && steps < 4000 {
		steps++
		bestI := 0
		bestF := 1 << 30
		for i, n := range open {
			f := gScore[n] + heur(n%m.Cols, n/m.Cols)
			if f < bestF {
				bestF = f
				bestI = i
			}
		}
		cur := open[bestI]
		open[bestI] = open[len(open)-1]
		open = open[:len(open)-1]
		inOpen[cur] = false
		if cur == goal {
			var rev [][2]int
			for p := goal; p != -1 && p != start; p = parent[p] {
				rev = append(rev, [2]int{p % m.Cols, p / m.Cols})
			}
			for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
				rev[i], rev[j] = rev[j], rev[i]
			}
			return rev
		}
		closed[cur] = true
		cx, cy := cur%m.Cols, cur/m.Cols
		for _, d := range dirs {
			nx, ny := cx+d[0], cy+d[1]
			if nx < 0 || ny < 0 || nx >= m.Cols || ny >= m.Rows || !m.IsCanPass(nx, ny) {
				continue
			}
			ni := idxOf(nx, ny)
			if closed[ni] {
				continue
			}
			ng := gScore[cur] + 1
			if ng < gScore[ni] {
				gScore[ni] = ng
				parent[ni] = cur
				if !inOpen[ni] {
					open = append(open, ni)
					inOpen[ni] = true
				}
			}
		}
	}
	return nil
}
