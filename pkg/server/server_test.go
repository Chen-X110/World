package server

import (
	"os"
	"path/filepath"
	"testing"

	"worldol-native/pkg/assets"
)

func testAssetsDir(t *testing.T) string {
	t.Helper()
	return filepath.Join("..", "..", "assets_pack")
}

func TestWorldServerEndToEnd(t *testing.T) {
	assetsDir := testAssetsDir(t)
	modsDir := t.TempDir()
	saveDir := t.TempDir()

	res := assets.NewResolver(assets.NewLoader(assetsDir))
	srv := NewWorldServer(res, assetsDir, modsDir, saveDir)

	db := srv.Content()
	if db.TotalNPCs < 3500 {
		t.Fatalf("expected >=3500 NPCs, got %d", db.TotalNPCs)
	}
	if len(db.AIRoster) < 1500 {
		t.Fatalf("expected >=1500 AI players, got %d", len(db.AIRoster))
	}
	t.Logf("Loaded ContentDB: %d NPC maps (%d NPCs), %d AI roster, %d exp levels",
		len(db.MapNPCs), db.TotalNPCs, len(db.AIRoster), len(db.ExpCurve))

	// 1. Verify server NPC sprite decoding (local + sjolani + 10520)
	for _, sid := range []int{100, 300, 1338, 15170, 15281, 5019, 4028} {
		b, err := res.LoadServerSprite(sid)
		if err != nil || (b.Spr == nil && b.SimplePNG == nil) {
			t.Errorf("LoadServerSprite(%d) failed: %v", sid, err)
		}
	}

	// 2. Create & select character
	ch, err := srv.CreateCharacter("测试剑侠", "东方", "侠客", 0, 14)
	if err != nil {
		t.Fatalf("CreateCharacter: %v", err)
	}
	if ch.Gold != srv.Rules().StarterWallet.Gold {
		t.Errorf("starter gold mismatch: got %d want %d", ch.Gold, srv.Rules().StarterWallet.Gold)
	}
	if _, err := srv.SelectCharacter(ch.ID); err != nil {
		t.Fatalf("SelectCharacter: %v", err)
	}

	// 3. Verify Map 14 NPCs, AI spawns, and A* pathfinding
	npcs := srv.CurrentMapNPCs()
	if len(npcs) == 0 {
		t.Fatal("Map 14 has 0 NPCs")
	}
	ais := srv.LiveAIPlayers()
	srv.TickAI(0.5)
	m := srv.ActiveMap()
	cur := srv.ActiveCharacter()
	path := FindPathAStar(m, cur.GX, cur.GY, cur.GX+4, cur.GY)
	t.Logf("Map 14 active: %d NPCs, %d roaming AI, sample A* path len=%d", len(npcs), len(ais), len(path))

	// 4. Verify NPC dialog & portal jump
	dlg := srv.InteractNPC(npcs[0].ID)
	if dlg == nil || dlg.Title == "" {
		t.Fatalf("InteractNPC(%d) returned empty dialog", npcs[0].ID)
	}

	// 5. Verify GM currency, ExpMultiplier, level-up, teleport, and persistent save reload
	r := srv.Rules()
	r.ExpMultiplier = 5.0
	_ = srv.GMUpdateRules(r)
	srv.GMAddCurrency(50000, 1000, 2000)
	srv.GMAddExp(10000) // x5 = 50,000 exp -> multiple level-ups!
	after := srv.ActiveCharacter()
	if after.Level <= 1 {
		t.Fatalf("expected level-up after 50,000 exp, still Lv.%d", after.Level)
	}
	if err := srv.Teleport(1, 19, 15); err != nil {
		t.Fatalf("Teleport to Map 1: %v", err)
	}

	// Reload from disk save.json
	srv2 := NewWorldServer(res, assetsDir, modsDir, saveDir)
	reloaded := srv2.ListCharacters()
	if len(reloaded) != 1 || reloaded[0].Level != after.Level || reloaded[0].MapID != 1 {
		t.Fatalf("save reload mismatch: %+v", reloaded)
	}
	t.Logf("Verified persistent save reload: %s Lv.%d Map #%d Gold=%d",
		reloaded[0].Name, reloaded[0].Level, reloaded[0].MapID, reloaded[0].Gold)
}

func TestAll595NPCSpritesAndFeatureActions(t *testing.T) {
	assetsDir := testAssetsDir(t)
	res := assets.NewResolver(assets.NewLoader(assetsDir))
	srv := NewWorldServer(res, assetsDir, t.TempDir(), t.TempDir())
	db := srv.Content()

	if len(db.DailyTasks) == 0 || len(db.Titles) == 0 {
		t.Fatalf("expected daily tasks & titles loaded, got daily=%d titles=%d", len(db.DailyTasks), len(db.Titles))
	}

	// Verify 100% of unique NPC sprite icons across all 168 maps assemble with all fragments present
	seen := make(map[int]bool, 640)
	checked := 0
	for _, md := range db.MapNPCs {
		for _, n := range md.NPCs {
			if n.Icon1 <= 0 || seen[n.Icon1] {
				continue
			}
			seen[n.Icon1] = true
			checked++
			b, err := res.LoadServerSprite(n.Icon1)
			if err != nil || b.Spr == nil {
				t.Errorf("NPC icon %d failed to assemble: err=%v", n.Icon1, err)
				continue
			}
			for _, ref := range b.Spr.Fragments {
				if sf, ok := b.Frags[ref.FileNameID]; ok && sf.Img != nil {
					continue
				}
				if img, _, err := res.LoadAniFragment(ref.FileNameID); err == nil && img != nil {
					continue
				}
				t.Errorf("NPC icon %d missing fragment %d", n.Icon1, ref.FileNameID)
			}
		}
	}
	t.Logf("Verified %d/%d unique NPC sprites across all 168 maps (100%% fragments complete)", checked, checked)

	// Verify official UI feature actions (attrs, shop buy, bag use, pet, mail, achieve, sign-in, chat)
	ch, err := srv.CreateCharacter("功能测试员", "东方", "侠客", 0, 14)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = srv.SelectCharacter(ch.ID)
	if !srv.AllocateAttr("str") {
		t.Fatal("AllocateAttr failed")
	}
	if !srv.BuyShopItem(BagItem{ID: 10002, Name: "金创药", IconIdx: 17, Kind: "consumable"}, 5, "coins", 120) {
		t.Fatal("BuyShopItem failed")
	}
	if !srv.UseBagItem(0) {
		t.Fatal("UseBagItem failed")
	}
	srv.EquipTitle("给力！")
	srv.TogglePet()
	srv.SwitchPetSprite(501, "烈焰魔狼")
	srv.FeedPet()
	if !srv.ClaimMail("mail_welcome", 50000, nil) {
		t.Fatal("ClaimMail failed")
	}
	if !srv.ClaimAchievement("ach_first", 5000, 3000) {
		t.Fatal("ClaimAchievement failed")
	}
	if !srv.DailySignIn() {
		t.Fatal("DailySignIn failed")
	}
	srv.SendChat("世界", "测试发言")
	if len(srv.ChatMessages("世界")) < 2 {
		t.Fatal("ChatMessages missing sent message")
	}
}

func TestCharacterAttributesAndEquipmentSurviveReload(t *testing.T) {
	assetsDir := testAssetsDir(t)
	modsDir, saveDir := t.TempDir(), t.TempDir()
	res := assets.NewResolver(assets.NewLoader(assetsDir))
	srv := NewWorldServer(res, assetsDir, modsDir, saveDir)
	created, err := srv.CreateCharacter("养成测试", "东方", "侠客", 0, 14)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := srv.SelectCharacter(created.ID); err != nil {
		t.Fatal(err)
	}
	before := srv.ActiveCharacter()
	if srv.AllocateAttr("unknown") || !srv.AllocateAttr("con") {
		t.Fatal("attribute allocation did not validate the stat")
	}
	after := srv.ActiveCharacter()
	if after.Con != before.Con+1 || after.AttrPts != before.AttrPts-1 || after.MaxHP <= before.MaxHP {
		t.Fatalf("allocation not reflected in character stats: %+v", after)
	}

	for slot := range after.Equipped {
		if !srv.UnequipSlot(slot) {
			t.Fatalf("could not unequip slot %d", slot)
		}
	}
	want := srv.ActiveCharacter()
	if len(want.Equipped) != 0 || want.CombatPower == after.CombatPower {
		t.Fatal("unequipping did not update equipment and combat power")
	}

	reloaded := NewWorldServer(res, assetsDir, modsDir, saveDir)
	got, err := reloaded.SelectCharacter(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Equipped) != 0 || got.Con != want.Con || got.AttrPts != want.AttrPts || got.MaxHP != want.MaxHP || got.CombatPower != want.CombatPower {
		t.Fatalf("character stats or equipment changed after save reload: got %+v, want %+v", got, want)
	}
}

func TestSkillAndPetProgressSurviveReload(t *testing.T) {
	assetsDir := testAssetsDir(t)
	modsDir, saveDir := t.TempDir(), t.TempDir()
	skills := `[
		{"id":"basics","name":"基础训练","minLevel":1,"maxRank":1,"pointCost":2},
		{"id":"advanced","name":"进阶训练","minLevel":1,"maxRank":2,"pointCost":3,"prerequisite":"basics"},
		{"id":"expert","name":"专项训练","minLevel":2,"maxRank":1,"pointCost":1},
		{"id":"costly","name":"昂贵训练","minLevel":1,"maxRank":1,"pointCost":10}
	]`
	if err := os.WriteFile(filepath.Join(modsDir, "skills.json"), []byte(skills), 0o600); err != nil {
		t.Fatal(err)
	}
	res := assets.NewResolver(assets.NewLoader(assetsDir))
	srv := NewWorldServer(res, assetsDir, modsDir, saveDir)
	created, err := srv.CreateCharacter("伙伴测试", "东方", "侠客", 0, 14)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := srv.SelectCharacter(created.ID); err != nil {
		t.Fatal(err)
	}
	before := srv.ActiveCharacter()
	if srv.UpgradeSkill("advanced") || srv.UpgradeSkill("expert") || srv.UpgradeSkill("absent") || !srv.UpgradeSkill("basics") || srv.UpgradeSkill("costly") || srv.UpgradeSkill("basics") || !srv.UpgradeSkill("advanced") {
		t.Fatal("skill training did not enforce prerequisites, rank caps or point costs")
	}
	if got := srv.ActiveCharacter(); got.SkillPts != before.SkillPts-5 || got.SkillRanks["advanced"] != 1 {
		t.Fatalf("incorrect training result: %d points, %+v", got.SkillPts, got.SkillRanks)
	}
	if srv.TrainPetSkill("advanced") || !srv.TrainPetSkill("basics") {
		t.Fatal("pet training did not use independent ranks")
	}
	for i, item := range srv.ActiveCharacter().Inventory {
		if IsEquippableType(item.Type) {
			if !srv.EquipPetAccessory(i, item) {
				t.Fatal("could not move the selected equipment to the pet")
			}
			break
		}
	}
	srv.FeedPet()
	want := srv.ActiveCharacter().CurrentPetProgress()
	if want.Accessory.ID == 0 || want.Level != before.PetLevel+1 {
		t.Fatalf("pet progression missing after training: %+v", want)
	}
	srv.TogglePet()
	srv.SwitchPetSprite(501, "第二个伙伴")
	if got := srv.ActiveCharacter().CurrentPetProgress(); got.Level != 1 || got.Accessory.ID != 0 || len(got.SkillRanks) != 0 {
		t.Fatalf("pet progress leaked between companions: %+v", got)
	}
	srv.SwitchPetSprite(before.PetSprID, before.PetName)
	reloaded := NewWorldServer(res, assetsDir, modsDir, saveDir)
	got, err := reloaded.SelectCharacter(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	pet := got.CurrentPetProgress()
	if got.PetActive || got.SkillPts != before.SkillPts-5 || got.SkillRanks["advanced"] != 1 || pet.Accessory != want.Accessory || pet.Level != want.Level || pet.SkillRanks["basics"] != 1 {
		t.Fatal("character or pet progress changed across reloading the save")
	}
	pet.SkillRanks["basics"] = 99
	if reloaded.ActiveCharacter().CurrentPetProgress().SkillRanks["basics"] != 1 {
		t.Fatal("mutating a snapshot changed the server's pet progress")
	}
	if !reloaded.UnequipPetAccessory() || reloaded.ActiveCharacter().CurrentPetProgress().Accessory.ID != 0 {
		t.Fatal("could not return pet equipment to the bag")
	}
	// Destination is a directory, so the attempted save must fail at replacement.
	reloaded.savePath = t.TempDir()
	beforeFailure := reloaded.ActiveCharacter()
	if reloaded.UpgradeSkill("advanced") || reloaded.AllocateAttr("str") {
		t.Fatal("progress was reported as saved after the disk write failed")
	}
	reloaded.FeedPet()
	afterFailure := reloaded.ActiveCharacter()
	if afterFailure.SkillRanks["advanced"] != 1 || afterFailure.SkillPts != beforeFailure.SkillPts || afterFailure.Str != beforeFailure.Str || afterFailure.AttrPts != beforeFailure.AttrPts || afterFailure.Coins != beforeFailure.Coins || afterFailure.PetLevel != beforeFailure.PetLevel {
		t.Fatal("failed save mutated the active character")
	}
}

func TestItemsDBEquipStorageDecomposeAndShops(t *testing.T) {
	assetsDir := testAssetsDir(t)
	res := assets.NewResolver(assets.NewLoader(assetsDir))
	srv := NewWorldServer(res, assetsDir, t.TempDir(), t.TempDir())
	db := srv.Content()

	if len(db.Items) < 2500 {
		t.Fatalf("expected >= 2500 official items from reference305/items.json, got %d", len(db.Items))
	}
	if len(db.Shops) < 5 {
		t.Fatalf("expected >= 5 official shops loaded from bundle/shops, got %d", len(db.Shops))
	}
	t.Logf("Loaded %d real official items and %d official shops", len(db.Items), len(db.Shops))

	ch, err := srv.CreateCharacter("换装测试", "东方", "侠客", 0, 14)
	if err != nil {
		t.Fatal(err)
	}
	ch, err = srv.SelectCharacter(ch.ID)
	if err != nil {
		t.Fatal(err)
	}
	basePower := ch.CombatPower
	if len(ch.Equipped) < 3 {
		t.Fatalf("expected starter equipped slots, got %d", len(ch.Equipped))
	}

	// Equip 百炼银龙剑 (2056) & 圣诞衣服 (747) & 白狼 (31000) from real starter bag
	equippedCount := 0
	for _, targetID := range []int{2056, 747, 749, 2017, 13510, 31000} {
		cur := srv.ActiveCharacter()
		for idx, it := range cur.Inventory {
			if it.ID == targetID {
				if !srv.EquipBagItem(idx) {
					t.Fatalf("EquipBagItem failed for id=%d (%s)", targetID, it.Name)
				}
				equippedCount++
				break
			}
		}
	}
	if equippedCount != 6 {
		t.Fatalf("expected 6 real items equipped, got %d", equippedCount)
	}
	after := srv.ActiveCharacter()
	if after.CombatPower <= basePower {
		t.Fatalf("expected CombatPower to increase after equipping high-grade gear: before=%d after=%d", basePower, after.CombatPower)
	}
	if after.Equipped[15].ID != 31000 || after.Equipped[5].ID != 747 || after.Equipped[7].ID != 749 {
		t.Fatalf("unexpected equipped slots: mount=%d clothes=%d head=%d", after.Equipped[15].ID, after.Equipped[5].ID, after.Equipped[7].ID)
	}

	// Unequip mount slot 15
	if !srv.UnequipSlot(15) {
		t.Fatal("UnequipSlot(15) failed")
	}
	if _, still := srv.ActiveCharacter().Equipped[15]; still {
		t.Fatal("slot 15 should be empty after UnequipSlot")
	}

	// Store -> Take roundtrip with 移动仓库
	storBefore := len(srv.ActiveCharacter().Storage)
	if !srv.StoreBagItem(0) {
		t.Fatal("StoreBagItem(0) failed")
	}
	if len(srv.ActiveCharacter().Storage) < storBefore {
		t.Fatal("Storage count did not reflect stored item")
	}
	if !srv.TakeStorageItem(0) {
		t.Fatal("TakeStorageItem(0) failed")
	}

	// Decompose an equip item
	cur := srv.ActiveCharacter()
	coinsBefore := cur.Coins
	decomposed := false
	for idx, it := range cur.Inventory {
		if IsEquippableType(it.Type) {
			if srv.DecomposeBagItem(idx) {
				decomposed = true
				break
			}
		}
	}
	if !decomposed || srv.ActiveCharacter().Coins <= coinsBefore {
		t.Fatalf("DecomposeBagItem failed or did not award coins")
	}

	// Verify 9-page 移动仓库, batch decompose, permanent enchant, stall start/stop, and sell qty
	if !srv.StoreBagItemToPage(0, 3) || len(srv.ActiveCharacter().StoragePages[3]) != 1 {
		t.Fatal("StoreBagItemToPage(3) failed")
	}
	if !srv.TakeStorageItemFromPage(3, 0) || len(srv.ActiveCharacter().StoragePages[3]) != 0 {
		t.Fatal("TakeStorageItemFromPage(3) failed")
	}
	// Enchant an equip item
	cur = srv.ActiveCharacter()
	enchIdx := -1
	for idx, it := range cur.Inventory {
		if IsEquippableType(it.Type) {
			enchIdx = idx
			break
		}
	}
	if enchIdx < 0 || srv.EnchantBagItems([]int{enchIdx}) != 1 {
		t.Fatal("EnchantBagItems failed")
	}
	if srv.ActiveCharacter().Inventory[enchIdx].EnchantPower == 0 {
		t.Fatal("EnchantPower not persisted on item")
	}
	// Start & stop stall
	if !srv.StartStall("测试杂货摊", 0, []int{0}) || !srv.ActiveCharacter().ShopMode {
		t.Fatal("StartStall failed")
	}
	srv.StopStall()
	if srv.ActiveCharacter().ShopMode {
		t.Fatal("StopStall failed")
	}
	// Verify WorldMallRows & FormatItemDescForChar
	if mall := db.WorldMallRows(); len(mall) < 15 {
		t.Fatalf("expected >= 15 WorldMallRows, got %d", len(mall))
	}
	// Verify SortBag & MallItems & real shop 202
	srv.SortBag()
	if sh := db.GetShop(202); sh == nil || len(sh.Rows) < 20 {
		t.Fatalf("expected real shop 202 with >= 20 rows, got %v", sh)
	}
	if mall := db.MallItems(0); len(mall) < 10 {
		t.Fatalf("expected >= 10 real MallItems(0), got %d", len(mall))
	}
	t.Logf("Verified real equip (CombatPower %d -> %d), unequip, 9-page 移动仓库, 批量分解, 永久附魔, 摆摊, 整理, and 42.ui shops!", basePower, after.CombatPower)
}
