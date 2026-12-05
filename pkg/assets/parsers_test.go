package assets

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func assetsRoot(t *testing.T) string {
	t.Helper()
	root := filepath.Join("..", "..", "assets_pack")
	if _, err := os.Stat(root); err != nil {
		t.Skipf("assets_pack not found at %s", root)
	}
	return root
}

func TestParseAllAniFR(t *testing.T) {
	dir := filepath.Join(assetsRoot(t), "ani")
	count, frames := 0, 0
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(strings.ToLower(d.Name()), ".fr") {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		frs, err := ParseAniFR(raw)
		if err != nil {
			t.Errorf("ParseAniFR(%s): %v", d.Name(), err)
			return nil
		}
		count++
		frames += len(frs)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if count == 0 {
		t.Fatal("expected >0 ani/**/*.fr files")
	}
	t.Logf("Parsed %d ani/**/*.fr files (%d frames) with 0 errors", count, frames)
}

func TestParseAllPDAndPN(t *testing.T) {
	root := assetsRoot(t)

	// 1. Paired packs: map/1.pd + map/1.pn and ani/3.pd + ani/3.pn
	for _, pair := range [][2]string{
		{"map/1.pd", "map/1.pn"},
		{"ani/3.pd", "ani/3.pn"},
	} {
		pd, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(pair[0])))
		if err != nil {
			t.Fatalf("read %s: %v", pair[0], err)
		}
		pn, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(pair[1])))
		if err != nil {
			t.Fatalf("read %s: %v", pair[1], err)
		}
		pack, err := ParsePairedPD(pd, pn)
		if err != nil {
			t.Fatalf("ParsePairedPD(%s): %v", pair[0], err)
		}
		t.Logf("Parsed paired %s: %d ids, %d blobs", pair[0], len(pack.IDs), len(pack.Items))
	}

	// 2. Offset packs: all other ani/*.pd
	entries, err := os.ReadDir(filepath.Join(root, "ani"))
	if err != nil {
		t.Fatal(err)
	}
	offPacks, totalEntries := 0, 0
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".pd") || e.Name() == "3.pd" {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(root, "ani", e.Name()))
		if err != nil {
			t.Fatalf("read ani/%s: %v", e.Name(), err)
		}
		op, err := ParseOffsetPD(raw)
		if err != nil {
			t.Errorf("ParseOffsetPD(ani/%s): %v", e.Name(), err)
			continue
		}
		offPacks++
		totalEntries += len(op.IDs)
	}
	t.Logf("Parsed %d ani/*.pd offset packs (%d indexed blobs) with 0 errors", offPacks, totalEntries)
}

func TestParseAllSPR(t *testing.T) {
	dir := filepath.Join(assetsRoot(t), "ani")
	count, totalFrames, totalAnims := 0, 0, 0
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(strings.ToLower(d.Name()), ".spr") {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		s, err := ParseSPR(raw)
		if err != nil {
			t.Errorf("ParseSPR(%s): %v", d.Name(), err)
			return nil
		}
		count++
		totalFrames += len(s.Frames)
		totalAnims += len(s.Animations)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if count == 0 {
		t.Fatal("expected >0 .spr files")
	}
	t.Logf("Parsed %d .spr animations (%d frames, %d anim sequences) with 0 errors", count, totalFrames, totalAnims)
}

func TestParseAllPixelFonts(t *testing.T) {
	root := assetsRoot(t)
	for _, sz := range []int{12, 14, 16, 18, 20} {
		p := filepath.Join(root, "common", strconv.Itoa(sz)+".t")
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("read %d.t: %v", sz, err)
		}
		f, err := ParsePixelFont(raw, sz)
		if err != nil {
			t.Fatalf("ParsePixelFont(%d.t): %v", sz, err)
		}
		t.Logf("Parsed common/%d.t: %d glyphs", sz, len(f.Glyphs))
	}
}

func TestPaletteSwapDecode(t *testing.T) {
	root := assetsRoot(t)
	// Test a real map tile + mappalette pair (106.png or 106 from map/1.pd + 106_1.bin)
	pd, err := os.ReadFile(filepath.Join(root, "map", "1.pd"))
	if err != nil {
		t.Fatal(err)
	}
	pn, err := os.ReadFile(filepath.Join(root, "map", "1.pn"))
	if err != nil {
		t.Fatal(err)
	}
	pack, err := ParsePairedPD(pd, pn)
	if err != nil {
		t.Fatal(err)
	}
	palDir := filepath.Join(root, "bundle", "data", "releases", "2026.11.29.1", "mappalettes")
	tileDir := filepath.Join(root, "bundle", "data", "releases", "2026.11.29.1", "maptiles")
	tested := 0
	entries, _ := os.ReadDir(palDir)
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".bin") {
			continue
		}
		parts := strings.Split(strings.TrimSuffix(e.Name(), ".bin"), "_")
		if len(parts) != 2 {
			continue
		}
		id, _ := strconv.Atoi(parts[0])
		pngBytes, err := os.ReadFile(filepath.Join(tileDir, parts[0]+".png"))
		if err != nil {
			pngBytes = pack.Get(int16(id))
		}
		if len(pngBytes) == 0 {
			continue
		}
		plBytes, err := os.ReadFile(filepath.Join(palDir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		img, err := DecodeColorPNG(pngBytes, plBytes)
		if err != nil {
			t.Errorf("DecodeColorPNG(%s): %v", e.Name(), err)
			continue
		}
		if img.Bounds().Dx() <= 0 || img.Bounds().Dy() <= 0 {
			t.Errorf("DecodeColorPNG(%s): empty bounds", e.Name())
		}
		tested++
		if tested >= 25 {
			break
		}
	}
	if tested == 0 {
		t.Fatal("no map palette swaps tested")
	}
	t.Logf("Successfully palette-swapped & decoded %d PNG+PL pairs with 0 errors", tested)
}

func TestParseAll317Maps(t *testing.T) {
	dir := filepath.Join(assetsRoot(t), "bundle", "data", "releases", "2026.11.29.1", "maps305-m")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".m.gz") {
			continue
		}
		idStr := strings.TrimSuffix(e.Name(), ".m.gz")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatalf("read %s: %v", e.Name(), err)
		}
		m, err := ParseMapGZ(raw, id)
		if err != nil {
			t.Errorf("ParseMapGZ(%s): %v", e.Name(), err)
			continue
		}
		if m.Cols <= 0 || m.Rows <= 0 {
			t.Errorf("map %d invalid dims %dx%d", id, m.Cols, m.Rows)
		}
		count++
	}
	if count < 300 {
		t.Fatalf("expected >=300 maps, parsed %d", count)
	}
	t.Logf("Parsed all %d binary .m.gz maps with 0 errors", count)
}

func TestParseAllBaseUI(t *testing.T) {
	root := assetsRoot(t)
	manifest, err := NewLoader(root).LoadManifest()
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "ui")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	count, totalWidgets := 0, 0
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".ui") {
			continue
		}
		id, _ := strconv.Atoi(strings.TrimSuffix(e.Name(), ".ui"))
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatalf("read %s: %v", e.Name(), err)
		}
		u, err := ParseUIFile(raw, id)
		if err != nil {
			t.Errorf("ParseUIFile(%s): %v", e.Name(), err)
			continue
		}
		count++
		totalWidgets += u.CountWidgets()
	}
	if want := manifest.FilesByGroup["ui"]; want <= 0 || count != want {
		t.Fatalf("expected %d .ui files from %s, parsed %d", want, manifest.BaseSource, count)
	}
	t.Logf("Parsed %d .ui files from %s (%d total widgets)", count, manifest.BaseSource, totalWidgets)
}

func TestParseAll317MapsJSON(t *testing.T) {
	dir := filepath.Join(assetsRoot(t), "bundle", "data", "releases", "2026.11.29.1", "maps305")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".json") || e.Name() == "manifest.json" {
			continue
		}
		id, err := strconv.Atoi(strings.TrimSuffix(e.Name(), ".json"))
		if err != nil {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatalf("read %s: %v", e.Name(), err)
		}
		m, err := ParseMapJSON(raw, id)
		if err != nil {
			t.Errorf("ParseMapJSON(%s): %v", e.Name(), err)
			continue
		}
		if m.Cols <= 0 || m.Rows <= 0 {
			t.Errorf("map json %d invalid dims %dx%d", id, m.Cols, m.Rows)
		}
		count++
	}
	if count < 300 {
		t.Fatalf("expected >=300 json maps, parsed %d", count)
	}
	t.Logf("Parsed all %d maps305/*.json master maps with 0 errors", count)
}

func TestResolverEndToEnd(t *testing.T) {
	res := NewResolver(NewLoader(assetsRoot(t)))

	// Verify core common PNGs decode cleanly (no NHP DRM bytes)
	for _, rel := range []string{"common/ti.png", "common/508.png", "common/510.png", "common/1.png", "logo/0.png"} {
		if img, err := res.Loader().LoadPNG(rel); err != nil || img == nil {
			t.Errorf("LoadPNG(%s) failed: %v", rel, err)
		}
	}

	// Verify core maps resolve 100% of their tile images
	for _, mapID := range []int{1, 5, 14, 960} {
		m, err := res.LoadMap(mapID)
		if err != nil {
			t.Fatalf("LoadMap(%d): %v", mapID, err)
		}
		loadedTiles := 0
		for _, ref := range m.Images {
			if img, err := res.LoadMapImage(ref); err == nil && img != nil {
				loadedTiles++
			} else {
				t.Errorf("Map %d missing image %+v: %v", mapID, ref, err)
			}
		}
		t.Logf("Map %d (%s %dx%d): resolved %d/%d map tile images", mapID, m.Name, m.Cols, m.Rows, loadedTiles, len(m.Images))
	}

	// Verify UI 211 (main HUD) loads + resolves its common ImageSets
	u, err := res.LoadUI(211)
	if err != nil {
		t.Fatalf("LoadUI(211): %v", err)
	}
	t.Logf("UI 211.ui: %d widgets, %d lib templates", u.CountWidgets(), len(u.Library))

	// Verify SPR 100, 1217, 1303 resolve 100% of their fragments
	for _, sid := range []int{100, 1217, 1303} {
		sp, err := res.LoadSPR(sid)
		if err != nil {
			t.Errorf("LoadSPR(%d): %v", sid, err)
			continue
		}
		okFrags := 0
		for _, ref := range sp.Fragments {
			if img, _, err := res.LoadAniFragment(ref.FileNameID); err == nil && img != nil {
				okFrags++
			} else {
				t.Errorf("SPR #%d missing fragment %d: %v", sid, ref.FileNameID, err)
			}
		}
		t.Logf("SPR #%d: %d frames, %d anims, resolved %d/%d fragment sheets", sid, len(sp.Frames), len(sp.Animations), okFrags, len(sp.Fragments))
	}
}
