package assets

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// ServerSpriteBundle holds a decoded 10520 server sprite (either a full SpriteDef + embedded fragments,
// or a single whole-image SimplePNG from sjolani/sprites).
type ServerSpriteBundle struct {
	Spr       *SpriteDef
	SimplePNG image.Image
	Frags     map[int16]ServerFrag
}

type ServerFrag struct {
	Img    image.Image
	Frames []FrameRect
}

// indexServerSprites lazily scans bundle sprites/raw, sjolani/raw, and h5sprites/raw.
func (r *Resolver) initServerSpriteIndex() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.srvSprIndexed {
		return
	}
	r.srvSprIndexed = true
	r.srvSprPaths = make(map[int]string, 3000)
	r.srvSimplePaths = make(map[int]string, 512)
	r.srvFramePaths = make(map[int]string, 512)

	root := r.loader.Root()
	// Scan in priority order: sprites/raw (real37 > h5sprites > ani3701), ani3701/raw, h5sprites/raw, sjolani/raw
	scanDirs := []string{
		filepath.Join(root, filepath.FromSlash(bundleReleaseRel+"/sprites/raw")),
		filepath.Join(root, filepath.FromSlash(bundleReleaseRel+"/ani3701/raw")),
		filepath.Join(root, filepath.FromSlash(bundleReleaseRel+"/h5sprites/raw")),
		filepath.Join(root, filepath.FromSlash(bundleReleaseRel+"/sjolani/raw")),
	}
	for _, dir := range scanDirs {
		_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			name := d.Name()
			if strings.HasPrefix(name, "simple_") && strings.HasSuffix(name, ".png") {
				idStr := strings.TrimSuffix(strings.TrimPrefix(name, "simple_"), ".png")
				if id, err := strconv.Atoi(idStr); err == nil {
					if _, exists := r.srvSimplePaths[id]; !exists {
						r.srvSimplePaths[id] = path
					}
				}
			} else if strings.HasPrefix(name, "sprite_") && strings.HasSuffix(name, "_10520.bin") {
				idStr := strings.TrimSuffix(strings.TrimPrefix(name, "sprite_"), "_10520.bin")
				if id, err := strconv.Atoi(idStr); err == nil {
					if _, exists := r.srvSprPaths[id]; !exists {
						r.srvSprPaths[id] = path
					}
				}
			} else if strings.HasPrefix(name, "ani_") && strings.HasSuffix(name, "_10520.bin") {
				idStr := strings.TrimSuffix(strings.TrimPrefix(name, "ani_"), "_10520.bin")
				if id, err := strconv.Atoi(idStr); err == nil {
					if _, exists := r.srvSprPaths[id]; !exists {
						r.srvSprPaths[id] = path
					}
				}
			} else if strings.HasPrefix(name, "h5_") && strings.HasSuffix(name, "_10520.bin") {
				idStr := strings.TrimSuffix(strings.TrimPrefix(name, "h5_"), "_10520.bin")
				if id, err := strconv.Atoi(idStr); err == nil {
					if _, exists := r.srvSprPaths[id]; !exists {
						r.srvSprPaths[id] = path
					}
				}
			} else if strings.HasPrefix(name, "frame_") && strings.HasSuffix(name, ".bin") {
				idStr := strings.TrimSuffix(strings.TrimPrefix(name, "frame_"), ".bin")
				if id, err := strconv.Atoi(idStr); err == nil {
					if _, exists := r.srvFramePaths[id]; !exists {
						r.srvFramePaths[id] = path
					}
				}
			}
			return nil
		})
	}
}

func inflate10520Payload(raw []byte) ([]byte, error) {
	if len(raw) < 6 {
		return nil, fmt.Errorf("10520 payload too short (%d)", len(raw))
	}
	gzData := raw
	// Most bundle 10520 files begin with [u32 big-endian len][1F 8B gzip...]
	if raw[0] != 0x1F || raw[1] != 0x8B {
		if len(raw) > 4 && raw[4] == 0x1F && raw[5] == 0x8B {
			gzData = raw[4:]
		} else if len(raw) > 2 && raw[2] == 0x1F && raw[3] == 0x8B {
			gzData = raw[2:]
		} else {
			return raw, nil
		}
	}
	gr, err := gzip.NewReader(bytes.NewReader(gzData))
	if err != nil {
		return nil, err
	}
	defer gr.Close()
	return io.ReadAll(gr)
}

func parse10520Binary(data []byte, wantID int) (*SpriteDef, map[int16]ServerFrag, error) {
	off := 0
	readU8 := func() (uint8, error) {
		if off >= len(data) {
			return 0, io.EOF
		}
		v := data[off]
		off++
		return v, nil
	}
	readI16 := func() (int16, error) {
		if off+2 > len(data) {
			return 0, io.EOF
		}
		v := int16(binary.BigEndian.Uint16(data[off : off+2]))
		off += 2
		return v, nil
	}
	readArray := func() ([]byte, error) {
		n, err := readI16()
		if err != nil {
			return nil, err
		}
		if n <= 0 {
			return nil, nil
		}
		if off+int(n) > len(data) {
			return nil, io.EOF
		}
		b := make([]byte, n)
		copy(b, data[off:off+int(n)])
		off += int(n)
		return b, nil
	}

	var spr *SpriteDef
	frags := make(map[int16]ServerFrag)

	// 1. fromSpr
	sprCnt, err := readU8()
	if err != nil {
		return nil, nil, err
	}
	for i := 0; i < int(sprCnt); i++ {
		sid, err := readI16()
		if err != nil {
			break
		}
		b, err := readArray()
		if err != nil {
			break
		}
		if len(b) > 0 && (int(sid) == wantID || spr == nil) {
			if parsed, perr := ParseSPR(b); perr == nil {
				spr = parsed
			}
		}
	}

	// 2. fromFr
	if off < len(data) {
		frCnt, err := readU8()
		if err == nil {
			for i := 0; i < int(frCnt); i++ {
				fid, err := readI16()
				if err != nil {
					break
				}
				frBytes, err := readArray()
				if err != nil {
					break
				}
				pngBytes, err := readArray()
				if err != nil {
					break
				}
				if len(frBytes) > 0 && len(pngBytes) > 0 {
					frs, err1 := ParseAniFR(frBytes)
					img, err2 := DecodeColorPNG(pngBytes, nil)
					if err1 == nil && err2 == nil {
						frags[fid] = ServerFrag{Img: img, Frames: frs}
					}
				}
			}
		}
	}
	return spr, frags, nil
}

// LoadServerSprite loads an NPC/monster sprite by ID from local ani/ OR bundle 10520/sjolani pools.
func (r *Resolver) LoadServerSprite(id int) (*ServerSpriteBundle, error) {
	r.initServerSpriteIndex()

	// 1. Try standard client SPR first (e.g. 100..3999, 1338 portals, etc.)
	if sp, err := r.LoadSPR(id); err == nil && sp != nil {
		return &ServerSpriteBundle{Spr: sp}, nil
	}

	// 2. Prioritize materialized 10520 server sprite binary (assembled animation!) BEFORE simple_<id>.png!
	r.mu.RLock()
	simplePath := r.srvSimplePaths[id]
	sprPath := r.srvSprPaths[id]
	r.mu.RUnlock()

	if sprPath != "" {
		raw, err := os.ReadFile(sprPath)
		if err == nil {
			inflated, err := inflate10520Payload(raw)
			if err == nil {
				sp, frags, err := parse10520Binary(inflated, id)
				if err == nil && sp != nil {
					for _, ref := range sp.Fragments {
						if _, ok := frags[ref.FileNameID]; ok {
							continue
						}
						r.mu.RLock()
						fp := r.srvFramePaths[int(ref.FileNameID)]
						r.mu.RUnlock()
						if fp != "" {
							if fraw, ferr := os.ReadFile(fp); ferr == nil {
								if finf, ferr := inflate10520Payload(fraw); ferr == nil {
									if _, ffrags, ferr := parse10520Binary(finf, 0); ferr == nil {
										for k, v := range ffrags {
											frags[k] = v
										}
									}
								}
							}
						}
					}
					return &ServerSpriteBundle{Spr: sp, Frags: frags}, nil
				}
			}
		}
	}

	// 3. Fallback to simple whole-image PNG ONLY if no 10520 assembled sprite exists
	if simplePath != "" {
		if raw, err := os.ReadFile(simplePath); err == nil {
			if img, err := DecodeColorPNG(raw, nil); err == nil {
				return &ServerSpriteBundle{SimplePNG: img}, nil
			}
		}
	}

	return nil, fmt.Errorf("server sprite %d not found", id)
}
