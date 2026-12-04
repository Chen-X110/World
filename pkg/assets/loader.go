package assets

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	_ "image/png"
	"os"
	"path/filepath"
	"sync"
)

// Manifest records asset extraction stats written by extract_assets.ps1.
type Manifest struct {
	OfficialSource  string  `json:"officialSource"`
	BaseSource      string  `json:"baseSource"`
	OfficialFiles   int     `json:"officialFiles"`
	BaseAniFallback int     `json:"baseAniFallback"`
	BaseBundleFiles int     `json:"baseBundleFiles"`
	BaseGmFiles     int     `json:"baseGmFiles"`
	TotalFiles      int     `json:"totalFiles"`
	TotalSizeMB     float64 `json:"totalSizeMB"`
}

// FrameRect is a single sprite slice decoded from an official WorldOL .fr file.
// Binary format verified against official v37.1 & base v36.7:
//   uint8 count
//   count * { uint8 index, int16BE x, int16BE y, int16BE w, int16BE h }
type FrameRect struct {
	Index  uint8
	X, Y   int16
	W, H   int16
}

// ParseFR decodes a binary .fr atlas descriptor.
func ParseFR(data []byte) ([]FrameRect, error) {
	if len(data) < 1 {
		return nil, fmt.Errorf("fr: empty payload")
	}
	count := int(data[0])
	need := 1 + count*9
	if len(data) < need {
		return nil, fmt.Errorf("fr: truncated (count=%d need=%d got=%d)", count, need, len(data))
	}
	out := make([]FrameRect, count)
	off := 1
	for i := 0; i < count; i++ {
		out[i] = FrameRect{
			Index: data[off],
			X:     int16(binary.BigEndian.Uint16(data[off+1 : off+3])),
			Y:     int16(binary.BigEndian.Uint16(data[off+3 : off+5])),
			W:     int16(binary.BigEndian.Uint16(data[off+5 : off+7])),
			H:     int16(binary.BigEndian.Uint16(data[off+7 : off+9])),
		}
		off += 9
	}
	return out, nil
}

// Loader provides thread-safe read access to the unified assets_pack directory.
type Loader struct {
	root string
	mu   sync.RWMutex
	fr   map[string][]FrameRect
}

func NewLoader(root string) *Loader {
	return &Loader{
		root: root,
		fr:   make(map[string][]FrameRect, 256),
	}
}

func (l *Loader) Root() string { return l.root }

func (l *Loader) ReadFile(rel string) ([]byte, error) {
	full := filepath.Join(l.root, filepath.FromSlash(rel))
	return os.ReadFile(full)
}

func (l *Loader) LoadPNG(rel string) (image.Image, error) {
	raw, err := l.ReadFile(rel)
	if err != nil {
		return nil, err
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	return img, err
}

func (l *Loader) LoadFR(rel string) ([]FrameRect, error) {
	l.mu.RLock()
	if cached, ok := l.fr[rel]; ok {
		l.mu.RUnlock()
		return cached, nil
	}
	l.mu.RUnlock()

	raw, err := l.ReadFile(rel)
	if err != nil {
		return nil, err
	}
	frames, err := ParseFR(raw)
	if err != nil {
		return nil, err
	}

	l.mu.Lock()
	l.fr[rel] = frames
	l.mu.Unlock()
	return frames, nil
}

func (l *Loader) LoadManifest() (*Manifest, error) {
	raw, err := l.ReadFile("asset_manifest.json")
	if err != nil {
		return nil, err
	}
	var m Manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	return &m, nil
}
