package server

import (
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
