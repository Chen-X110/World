package assets

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseAllCommonFR(t *testing.T) {
	dir := filepath.Join("..", "..", "assets_pack", "common")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Skipf("assets_pack/common not present: %v", err)
	}
	parsed := 0
	totalFrames := 0
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".fr") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatalf("read %s: %v", e.Name(), err)
		}
		frames, err := ParseFR(raw)
		if err != nil {
			t.Errorf("ParseFR(%s) failed: %v", e.Name(), err)
			continue
		}
		parsed++
		totalFrames += len(frames)
	}
	if parsed == 0 {
		t.Fatal("expected >0 .fr files in common/")
	}
	t.Logf("Parsed %d official v37.1 .fr files (%d total frames) with 0 errors", parsed, totalFrames)
}
