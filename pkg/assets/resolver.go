package assets

import (
	"encoding/json"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"sync"
)

const bundleReleaseRel = "bundle/data/releases/2026.11.29.1"

// Resolver provides unified cached lookup for maps, map tiles+palettes,
// sprites (.spr + ani .fr/.png/.pl + .pd packs), common ImageSets, and .ui files.
type Resolver struct {
	loader *Loader

	mu         sync.RWMutex
	mapPack    *PairedPack
	aniFrPack  *PairedPack
	aniOffset  map[int]*OffsetPack
	commonImgs map[int]image.Image
	commonFRs  map[int][]FrameRect
	uiFiles    map[int]*UIFile
	fonts      map[int]*PixelFont
	maps       map[int]*GameMap
	mapNames   map[int]string

	srvSprIndexed  bool
	srvSprPaths    map[int]string
	srvSimplePaths map[int]string
	srvFramePaths  map[int]string
}

func NewResolver(loader *Loader) *Resolver {
	r := &Resolver{
		loader:     loader,
		aniOffset:  make(map[int]*OffsetPack, 64),
		commonImgs: make(map[int]image.Image, 128),
		commonFRs:  make(map[int][]FrameRect, 128),
		uiFiles:    make(map[int]*UIFile, 64),
		fonts:      make(map[int]*PixelFont, 8),
		maps:       make(map[int]*GameMap, 16),
		mapNames:   make(map[int]string, 128),
	}
	r.initBasePacks()
	return r
}

func (r *Resolver) Loader() *Loader { return r.loader }

func (r *Resolver) initBasePacks() {
	if pd, err := r.loader.ReadFile("map/1.pd"); err == nil {
		if pn, err := r.loader.ReadFile("map/1.pn"); err == nil {
			r.mapPack, _ = ParsePairedPD(pd, pn)
		}
	}
	if pd, err := r.loader.ReadFile("ani/3.pd"); err == nil {
		if pn, err := r.loader.ReadFile("ani/3.pn"); err == nil {
			r.aniFrPack, _ = ParsePairedPD(pd, pn)
		}
	}
	if raw, err := r.loader.ReadFile(bundleReleaseRel + "/base/mapNames.json"); err == nil {
		var doc struct {
			Records []struct {
				MapID int    `json:"mapID"`
				Name  string `json:"name"`
			} `json:"records"`
		}
		if json.Unmarshal(raw, &doc) == nil {
			for _, rec := range doc.Records {
				if rec.MapID > 0 && rec.Name != "" {
					r.mapNames[rec.MapID] = rec.Name
				}
			}
		}
	}
}

func (r *Resolver) getAniOffsetPack(packID int) *OffsetPack {
	if packID < 0 {
		return nil
	}
	r.mu.RLock()
	p, ok := r.aniOffset[packID]
	r.mu.RUnlock()
	if ok {
		return p
	}
	raw, err := r.loader.ReadFile(fmt.Sprintf("ani/%d.pd", packID))
	if err == nil {
		p, _ = ParseOffsetPD(raw)
	}
	r.mu.Lock()
	r.aniOffset[packID] = p
	r.mu.Unlock()
	return p
}

// LoadMap parses and caches maps305/<mapID>.json (full real tile IDs), falling back to maps305-m/<mapID>.m.gz.
func (r *Resolver) LoadMap(mapID int) (*GameMap, error) {
	r.mu.RLock()
	if m, ok := r.maps[mapID]; ok {
		r.mu.RUnlock()
		return m, nil
	}
	r.mu.RUnlock()

	var m *GameMap
	var err error
	if raw, jerr := r.loader.ReadFile(fmt.Sprintf("%s/maps305/%d.json", bundleReleaseRel, mapID)); jerr == nil {
		m, err = ParseMapJSON(raw, mapID)
	} else if raw, gerr := r.loader.ReadFile(fmt.Sprintf("%s/maps305-m/%d.m.gz", bundleReleaseRel, mapID)); gerr == nil {
		m, err = ParseMapGZ(raw, mapID)
	} else {
		return nil, fmt.Errorf("map %d not found in maps305 or maps305-m", mapID)
	}
	if err != nil {
		return nil, err
	}
	if m.Name == "" {
		if name, ok := r.mapNames[mapID]; ok {
			m.Name = name
		}
	}
	r.mu.Lock()
	r.maps[mapID] = m
	r.mu.Unlock()
	return m, nil
}

// LoadMapImage decodes a map tile PNG with optional palette swap from:
// 1) pre-colored maptiles/<key>.png or maptiles/<id>_<pal>.png
// 2) base PNG from map/1.pd -> maptiles/<id>.png -> maptiles-wire37/<id>.png
// 3) optional palette swap from mappalettes/<id>_<pal>.bin
func (r *Resolver) LoadMapImage(ref MapImageRef) (image.Image, error) {
	// 1. Direct pre-colored key hit (e.g. "2_1.png", "10019.png")
	if ref.Key != "" {
		if b, err := r.loader.ReadFile(fmt.Sprintf("%s/maptiles/%s.png", bundleReleaseRel, ref.Key)); err == nil {
			return DecodeColorPNG(b, nil)
		}
		if b, err := r.loader.ReadFile(fmt.Sprintf("%s/maptiles-wire37/%s.png", bundleReleaseRel, ref.Key)); err == nil {
			return DecodeColorPNG(b, nil)
		}
		if b, err := r.loader.ReadFile(fmt.Sprintf("%s/maptiles-extra/%s.png", bundleReleaseRel, ref.Key)); err == nil {
			return DecodeColorPNG(b, nil)
		}
	}
	if ref.PalID > 0 {
		if b, err := r.loader.ReadFile(fmt.Sprintf("%s/maptiles/%d_%d.png", bundleReleaseRel, ref.NameID, ref.PalID)); err == nil {
			return DecodeColorPNG(b, nil)
		}
		if b, err := r.loader.ReadFile(fmt.Sprintf("%s/maptiles-extra/%d_%d.png", bundleReleaseRel, ref.NameID, ref.PalID)); err == nil {
			return DecodeColorPNG(b, nil)
		}
	}

	// 2. Base PNG lookup (map/1.pd -> maptiles/ -> maptiles-wire37/ -> maptiles-extra/)
	var pngBytes []byte
	if r.mapPack != nil && ref.NameID > 0 && ref.NameID <= 32767 {
		pngBytes = r.mapPack.Get(int16(ref.NameID))
	}
	if len(pngBytes) == 0 {
		if b, err := r.loader.ReadFile(fmt.Sprintf("%s/maptiles/%d.png", bundleReleaseRel, ref.NameID)); err == nil {
			pngBytes = b
		}
	}
	if len(pngBytes) == 0 {
		if b, err := r.loader.ReadFile(fmt.Sprintf("%s/maptiles-wire37/%d.png", bundleReleaseRel, ref.NameID)); err == nil {
			pngBytes = b
		}
	}
	if len(pngBytes) == 0 {
		if b, err := r.loader.ReadFile(fmt.Sprintf("%s/maptiles-extra/%d.png", bundleReleaseRel, ref.NameID)); err == nil {
			pngBytes = b
		}
	}
	if len(pngBytes) == 0 {
		return nil, fmt.Errorf("map tile %d (key=%q, pal=%d) not found", ref.NameID, ref.Key, ref.PalID)
	}

	// 3. Optional palette swap
	var plBytes []byte
	if ref.PalID > 0 {
		if b, err := r.loader.ReadFile(fmt.Sprintf("%s/mappalettes/%d_%d.bin", bundleReleaseRel, ref.NameID, ref.PalID)); err == nil {
			plBytes = b
		}
	}
	return DecodeColorPNG(pngBytes, plBytes)
}

// LoadCommonImageSet returns common/<id>.png and common/<id>.fr.
func (r *Resolver) LoadCommonImageSet(id int) (image.Image, []FrameRect, error) {
	r.mu.RLock()
	img := r.commonImgs[id]
	frs := r.commonFRs[id]
	r.mu.RUnlock()
	if img != nil {
		return img, frs, nil
	}
	var err error
	img, err = r.loader.LoadPNG(fmt.Sprintf("common/%d.png", id))
	if err != nil {
		return nil, nil, err
	}
	frs, _ = r.loader.LoadFR(fmt.Sprintf("common/%d.fr", id))
	r.mu.Lock()
	r.commonImgs[id] = img
	r.commonFRs[id] = frs
	r.mu.Unlock()
	return img, frs, nil
}

// LoadUI parses and caches ui/<id>.ui.
func (r *Resolver) LoadUI(id int) (*UIFile, error) {
	r.mu.RLock()
	if u, ok := r.uiFiles[id]; ok {
		r.mu.RUnlock()
		return u, nil
	}
	r.mu.RUnlock()
	raw, err := r.loader.ReadFile(fmt.Sprintf("ui/%d.ui", id))
	if err != nil {
		return nil, err
	}
	u, err := ParseUIFile(raw, id)
	if err != nil {
		return nil, err
	}
	r.mu.Lock()
	r.uiFiles[id] = u
	r.mu.Unlock()
	return u, nil
}

// LoadSPR loads a sprite definition by numeric ID from ani/ani2/ or ani/*.pd offset packs.
func (r *Resolver) LoadSPR(id int) (*SpriteDef, error) {
	var raw []byte
	if b, err := r.loader.ReadFile(fmt.Sprintf("ani/ani2/sprite_%d.spr", id)); err == nil {
		raw = b
	} else if b, err := r.loader.ReadFile(fmt.Sprintf("ani/ani2/%d.spr", id)); err == nil {
		raw = b
	} else if b, err := r.loader.ReadFile(fmt.Sprintf("ani/%d.spr", id)); err == nil {
		raw = b
	} else if p := r.getAniOffsetPack(AniSprPackID(id)); p != nil {
		raw = p.Get(int16(id))
	}
	if len(raw) == 0 {
		return nil, fmt.Errorf("spr %d not found", id)
	}
	return ParseSPR(raw)
}

// LoadAniFragment loads an ani fragment (.fr + color-swapped .png) matching FragmentFile.createFragmentFile.
func (r *Resolver) LoadAniFragment(fileID int16) (image.Image, []FrameRect, error) {
	id := int(fileID)
	colorOff := (id - 1) & 3
	baseID := id
	useColor := colorOff > 0 && IsNeedChangeColorID(id)
	if useColor {
		baseID = id - colorOff
	}

	// 1. Load .fr (from ani2/, ani/, or ani/3.pd)
	var frRaw []byte
	for _, cid := range []int{baseID, id} {
		if b, err := r.loader.ReadFile(fmt.Sprintf("ani/ani2/%d.fr", cid)); err == nil {
			frRaw = b
			break
		}
		if r.aniFrPack != nil {
			if b := r.aniFrPack.Get(int16(cid)); len(b) > 0 {
				frRaw = b
				break
			}
		}
	}
	if len(frRaw) == 0 {
		return nil, nil, fmt.Errorf("ani fr %d not found", id)
	}
	frs, err := ParseAniFR(frRaw)
	if err != nil {
		return nil, nil, err
	}

	// 2. Load base PNG
	var pngRaw []byte
	if b, err := r.loader.ReadFile(fmt.Sprintf("ani/ani2/%d.png", baseID)); err == nil {
		pngRaw = b
	} else if b, err := r.loader.ReadFile(fmt.Sprintf("ani/%d.png", baseID)); err == nil {
		pngRaw = b
	} else if p := r.getAniOffsetPack(AniPngPackID(baseID)); p != nil {
		pngRaw = p.Get(int16(baseID))
	}
	if len(pngRaw) == 0 {
		return nil, frs, fmt.Errorf("ani png %d (for %d) not found", baseID, id)
	}

	// 3. Optional .pl palette swap
	var plRaw []byte
	if useColor {
		if b, err := r.loader.ReadFile(fmt.Sprintf("ani/ani2/%d.pl", id)); err == nil {
			plRaw = b
		} else if p := r.getAniOffsetPack(AniPlPackID(id)); p != nil {
			plRaw = p.Get(int16(id))
		}
	}

	img, err := DecodeColorPNG(pngRaw, plRaw)
	if err != nil {
		return nil, frs, err
	}
	return img, frs, nil
}

// ListAvailableMapIDs returns sorted numeric map IDs available in maps305.
func (r *Resolver) ListAvailableMapIDs() []int {
	dir := filepath.Join(r.loader.Root(), filepath.FromSlash(bundleReleaseRel+"/maps305"))
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	out := make([]int, 0, len(entries))
	for _, e := range entries {
		name := e.Name()
		if len(name) > 5 && name[len(name)-5:] == ".json" {
			if id, err := strconv.Atoi(name[:len(name)-5]); err == nil {
				out = append(out, id)
			}
		}
	}
	sort.Ints(out)
	return out
}
