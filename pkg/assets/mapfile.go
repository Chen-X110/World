package assets

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const MapTileSize = 24

type MapImageRef struct {
	NameID int32
	PalID  int8
	Key    string // optional raw key from maps305/*.json (e.g. "3406", "2_1", "10019")
}

type TileEntry struct {
	MapImgIndex int16
	CoordX      int16
	CoordY      int16
	Transform   uint8
}

type LayerKind uint8

const (
	LayerTile   LayerKind = 2
	LayerPixel  LayerKind = 3
	LayerPlayer LayerKind = 4
)

type PixelObject struct {
	X, Y      int16
	ImgIndex  int16
	Transform uint8
}

type PlayerLayerObj struct {
	CenterX   int16
	BottomY   int16
	ImgIndex  int16
	Transform int8 // <0 => mapSprite (-1 rotated, -2 normal); >=0 => MIDP transform
}

type MapLayer struct {
	Kind LayerKind

	// LayerTile: [row][col] tile index (-1 = empty)
	Tiles [][]int16

	// LayerPixel: free-positioned decoration sprites
	Pixels []PixelObject

	// LayerPlayer: Y-sorted buildings/trees/animated map sprites
	MapSpriteIDs []int16
	RowObjects   [][]PlayerLayerObj // indexed by grid row
}

// GameMap represents a decoded WorldOL .m / .m.gz map matching com.hz.map.GameMap.fromBytes.
type GameMap struct {
	MapID      int
	Name       string
	Cols       int
	Rows       int
	Width      int
	Height     int
	Images     []MapImageRef
	TileSet    []TileEntry
	CrossData  []int32
	Layers     []MapLayer
	PlayerIdx  int
}

func isRotateRowCol(t uint8) bool {
	return t == 4 || t == 5 || t == 6 || t == 7
}

// ParseMapGZ decompresses a .m.gz file and parses the binary GameMap.
func ParseMapGZ(gzData []byte, mapID int) (*GameMap, error) {
	gr, err := gzip.NewReader(bytes.NewReader(gzData))
	if err != nil {
		return nil, fmt.Errorf("map %d gzip header: %w", mapID, err)
	}
	defer gr.Close()
	raw, err := io.ReadAll(gr)
	if err != nil {
		return nil, fmt.Errorf("map %d gzip read: %w", mapID, err)
	}
	return ParseMapBinary(raw, mapID)
}

// ParseMapBinary decodes uncompressed GameMap bytes 1:1 with com.hz.map.GameMap.fromBytes.
func ParseMapBinary(data []byte, mapID int) (*GameMap, error) {
	off := 0
	readU8 := func() (uint8, error) {
		if off >= len(data) {
			return 0, fmt.Errorf("map %d: EOF at %d", mapID, off)
		}
		v := data[off]
		off++
		return v, nil
	}
	readI16 := func() (int16, error) {
		if off+2 > len(data) {
			return 0, fmt.Errorf("map %d: EOF reading int16 at %d", mapID, off)
		}
		v := int16(binary.BigEndian.Uint16(data[off : off+2]))
		off += 2
		return v, nil
	}
	readI32 := func() (int32, error) {
		if off+4 > len(data) {
			return 0, fmt.Errorf("map %d: EOF reading int32 at %d", mapID, off)
		}
		v := int32(binary.BigEndian.Uint32(data[off : off+4]))
		off += 4
		return v, nil
	}
	readUTF := func() (string, error) {
		if off+2 > len(data) {
			return "", fmt.Errorf("map %d: EOF reading UTF len at %d", mapID, off)
		}
		n := int(binary.BigEndian.Uint16(data[off : off+2]))
		off += 2
		if off+n > len(data) {
			return "", fmt.Errorf("map %d: EOF reading UTF(%d) at %d", mapID, n, off)
		}
		s := string(data[off : off+n])
		off += n
		return s, nil
	}

	name, err := readUTF()
	if err != nil {
		return nil, err
	}
	cols, err := readU8()
	if err != nil {
		return nil, err
	}
	rows, err := readU8()
	if err != nil {
		return nil, err
	}

	m := &GameMap{
		MapID:     mapID,
		Name:      name,
		Cols:      int(cols),
		Rows:      int(rows),
		Width:     int(cols) * MapTileSize,
		Height:    int(rows) * MapTileSize,
		PlayerIdx: -1,
	}

	// 1. Map images table
	nImgs, err := readU8()
	if err != nil {
		return nil, err
	}
	m.Images = make([]MapImageRef, nImgs)
	for i := 0; i < int(nImgs); i++ {
		nid, err := readI16()
		if err != nil {
			return nil, err
		}
		pid, err := readU8()
		if err != nil {
			return nil, err
		}
		m.Images[i] = MapImageRef{NameID: int32(nid), PalID: int8(pid)}
	}

	// 2. TileSet table (fromTileSetBytes)
	totalTiles, err := readU8()
	if err != nil {
		return nil, err
	}
	groupCountRaw, err := readU8()
	if err != nil {
		return nil, err
	}
	groupCount := int(int8(groupCountRaw))
	if groupCount < 0 {
		groupCount = int(groupCountRaw)
	}
	type tileGroup struct {
		imgIdx int16
		trans  uint8
		cols   int
		rows   int
	}
	groups := make([]tileGroup, groupCount)
	for i := 0; i < groupCount; i++ {
		imgIdx, err := readU8()
		if err != nil {
			return nil, err
		}
		tr, err := readU8()
		if err != nil {
			return nil, err
		}
		gc, err := readU8()
		if err != nil {
			return nil, err
		}
		gr, err := readU8()
		if err != nil {
			return nil, err
		}
		groups[i] = tileGroup{imgIdx: int16(imgIdx), trans: tr, cols: int(int8(gc)), rows: int(int8(gr))}
	}
	m.TileSet = make([]TileEntry, totalTiles)
	ti := 0
	for _, g := range groups {
		if g.cols <= 0 || g.rows <= 0 {
			continue
		}
		count := g.cols * g.rows
		for k := 0; k < count && ti < len(m.TileSet); k++ {
			var cx, cy int16
			if isRotateRowCol(g.trans) {
				cx = int16((k % g.rows) * MapTileSize)
				cy = int16((k / g.rows) * MapTileSize)
			} else {
				cx = int16((k % g.cols) * MapTileSize)
				cy = int16((k / g.cols) * MapTileSize)
			}
			m.TileSet[ti] = TileEntry{
				MapImgIndex: g.imgIdx,
				CoordX:      cx,
				CoordY:      cy,
				Transform:   g.trans,
			}
			ti++
		}
	}

	// 3. Collision bitmask (crossData)
	crossLenRaw, err := readU8()
	if err != nil {
		return nil, err
	}
	crossLen := int(crossLenRaw)
	m.CrossData = make([]int32, crossLen)
	for i := 0; i < crossLen; i++ {
		v, err := readI32()
		if err != nil {
			return nil, err
		}
		m.CrossData[i] = v
	}

	// 4. Layers
	layerCountRaw, err := readU8()
	if err != nil {
		return nil, err
	}
	layerCount := int(layerCountRaw)
	m.Layers = make([]MapLayer, layerCount)
	for li := 0; li < layerCount; li++ {
		kindRaw, err := readU8()
		if err != nil {
			return nil, err
		}
		layer := MapLayer{Kind: LayerKind(kindRaw)}
		switch layer.Kind {
		case LayerTile:
			grid := make([][]int16, m.Rows)
			for r := 0; r < m.Rows; r++ {
				if off+m.Cols > len(data) {
					return nil, fmt.Errorf("map %d: EOF in TileLayer row %d", mapID, r)
				}
				row := make([]int16, m.Cols)
				for c := 0; c < m.Cols; c++ {
					v := data[off+c]
					if v == 255 {
						row[c] = -1
					} else {
						row[c] = int16(v)
					}
				}
				off += m.Cols
				grid[r] = row
			}
			layer.Tiles = grid

		case LayerPixel:
			cnt, err := readI16()
			if err != nil {
				return nil, err
			}
			if cnt < 0 {
				return nil, fmt.Errorf("map %d: negative PixelLayer count %d", mapID, cnt)
			}
			px := make([]PixelObject, cnt)
			for i := 0; i < int(cnt); i++ {
				x, err := readI16()
				if err != nil {
					return nil, err
				}
				y, err := readI16()
				if err != nil {
					return nil, err
				}
				imgIdx, err := readU8()
				if err != nil {
					return nil, err
				}
				tr, err := readU8()
				if err != nil {
					return nil, err
				}
				px[i] = PixelObject{X: x, Y: y, ImgIndex: int16(imgIdx), Transform: tr}
			}
			layer.Pixels = px

		case LayerPlayer:
			m.PlayerIdx = li
			sprCntRaw, err := readU8()
			if err != nil {
				return nil, err
			}
			sprCnt := int(sprCntRaw)
			layer.MapSpriteIDs = make([]int16, sprCnt)
			for i := 0; i < sprCnt; i++ {
				sid, err := readI16()
				if err != nil {
					return nil, err
				}
				layer.MapSpriteIDs[i] = sid
			}
			objCnt, err := readI16()
			if err != nil {
				return nil, err
			}
			if objCnt < 0 {
				return nil, fmt.Errorf("map %d: negative PlayerLayer obj count %d", mapID, objCnt)
			}
			layer.RowObjects = make([][]PlayerLayerObj, m.Rows)
			for i := 0; i < int(objCnt); i++ {
				cx, err := readI16()
				if err != nil {
					return nil, err
				}
				by, err := readI16()
				if err != nil {
					return nil, err
				}
				imgIdx, err := readU8()
				if err != nil {
					return nil, err
				}
				tr, err := readU8()
				if err != nil {
					return nil, err
				}
				row := int(by) / MapTileSize
				if row >= 0 && row < m.Rows {
					layer.RowObjects[row] = append(layer.RowObjects[row], PlayerLayerObj{
						CenterX:   cx,
						BottomY:   by,
						ImgIndex:  int16(imgIdx),
						Transform: int8(tr),
					})
				}
			}
		default:
			return nil, fmt.Errorf("map %d: unknown layer kind %d at %d", mapID, kindRaw, off)
		}
		m.Layers[li] = layer
	}

	return m, nil
}

// IsCanPass checks walkability of grid cell (gx, gy) matching GameMap.isCanPass.
func (m *GameMap) IsCanPass(gx, gy int) bool {
	if len(m.CrossData) == 0 {
		return true
	}
	if gx < 0 || gy < 0 || gx >= m.Cols || gy >= m.Rows {
		return false
	}
	bitIdx := m.Cols*gy + gx
	word := bitIdx >> 5
	if word < 0 || word >= len(m.CrossData) {
		return true
	}
	return (m.CrossData[word] & (1 << uint(bitIdx&31))) == 0
}

type rawMapJSON struct {
	MW     int               `json:"mW"`
	MH     int               `json:"mH"`
	TW     int               `json:"tW"`
	TH     int               `json:"tH"`
	Blocks []int             `json:"blocks"`
	Tiles  [][]any           `json:"tiles"`
	Layers []rawMapLayerJSON `json:"layers"`
}

type rawMapLayerJSON struct {
	Type int     `json:"type"`
	Data []int   `json:"data"`
	Obj  [][]any `json:"obj"`
}

func jsonInt(v any) int {
	switch x := v.(type) {
	case float64:
		return int(x)
	case int:
		return x
	case string:
		n, _ := strconv.Atoi(x)
		return n
	default:
		return 0
	}
}

func jsonString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case float64:
		return strconv.Itoa(int(x))
	default:
		return fmt.Sprint(v)
	}
}

func parseMapImageKey(key string) MapImageRef {
	ref := MapImageRef{Key: key}
	if idx := strings.IndexByte(key, '_'); idx > 0 {
		if n, err := strconv.Atoi(key[:idx]); err == nil {
			ref.NameID = int32(n)
		}
		if p, err := strconv.Atoi(key[idx+1:]); err == nil {
			ref.PalID = int8(p)
		}
	} else if n, err := strconv.Atoi(key); err == nil {
		ref.NameID = int32(n)
	}
	return ref
}

// ParseMapJSON decodes a bundle maps305/<id>.json master map into GameMap.
// JSON layers are stored top-to-bottom; we reverse them into GameMap's bottom-to-top draw order.
func ParseMapJSON(data []byte, mapID int) (*GameMap, error) {
	var raw rawMapJSON
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("map json %d: %w", mapID, err)
	}
	tw := raw.TW
	if tw <= 0 {
		tw = MapTileSize
	}
	th := raw.TH
	if th <= 0 {
		th = MapTileSize
	}
	cols := raw.MW / tw
	rows := raw.MH / th
	if cols <= 0 || rows <= 0 {
		return nil, fmt.Errorf("map json %d: invalid size %dx%d", mapID, raw.MW, raw.MH)
	}

	m := &GameMap{
		MapID:     mapID,
		Cols:      cols,
		Rows:      rows,
		Width:     cols * MapTileSize,
		Height:    rows * MapTileSize,
		PlayerIdx: -1,
	}

	imgIndex := make(map[string]int16, 128)
	internImg := func(key string) int16 {
		if idx, ok := imgIndex[key]; ok {
			return idx
		}
		idx := int16(len(m.Images))
		m.Images = append(m.Images, parseMapImageKey(key))
		imgIndex[key] = idx
		return idx
	}

	// 1. Expand TileSet from tiles: [[imgKey, trans, cols, rows], ...]
	for _, tg := range raw.Tiles {
		if len(tg) < 4 {
			continue
		}
		imgIdx := internImg(jsonString(tg[0]))
		tr := uint8(jsonInt(tg[1]))
		gc := jsonInt(tg[2])
		gr := jsonInt(tg[3])
		if gc <= 0 || gr <= 0 {
			continue
		}
		count := gc * gr
		for k := 0; k < count; k++ {
			var cx, cy int16
			if isRotateRowCol(tr) {
				cx = int16((k % gr) * MapTileSize)
				cy = int16((k / gr) * MapTileSize)
			} else {
				cx = int16((k % gc) * MapTileSize)
				cy = int16((k / gc) * MapTileSize)
			}
			m.TileSet = append(m.TileSet, TileEntry{
				MapImgIndex: imgIdx,
				CoordX:      cx,
				CoordY:      cy,
				Transform:   tr,
			})
		}
	}

	// 2. Pack blocks[] into CrossData bitmask matching GameMap.isCanPass
	totalCells := cols * rows
	words := (totalCells + 31) / 32
	m.CrossData = make([]int32, words)
	for i := 0; i < totalCells && i < len(raw.Blocks); i++ {
		if raw.Blocks[i] != 0 {
			m.CrossData[i>>5] |= 1 << uint(i&31)
		}
	}

	// 3. Convert layers in reverse order (top-to-bottom JSON -> bottom-to-top GameMap)
	m.Layers = make([]MapLayer, 0, len(raw.Layers))
	for i := len(raw.Layers) - 1; i >= 0; i-- {
		rl := raw.Layers[i]
		layer := MapLayer{Kind: LayerKind(rl.Type)}
		switch layer.Kind {
		case LayerTile:
			grid := make([][]int16, rows)
			for r := 0; r < rows; r++ {
				row := make([]int16, cols)
				for c := 0; c < cols; c++ {
					idx := r*cols + c
					if idx < len(rl.Data) {
						v := rl.Data[idx]
						if v == -1 || v == 255 {
							row[c] = -1
						} else if v < -1 {
							// Java signed byte (-128..-2) -> unsigned tile index (128..254)
							row[c] = int16(v + 256)
						} else {
							row[c] = int16(v)
						}
					} else {
						row[c] = -1
					}
				}
				grid[r] = row
			}
			layer.Tiles = grid

		case LayerPixel:
			px := make([]PixelObject, 0, len(rl.Obj))
			for _, o := range rl.Obj {
				if len(o) < 7 || jsonInt(o[0]) != 2 {
					continue
				}
				imgIdx := internImg(jsonString(o[1]))
				px = append(px, PixelObject{
					X:         int16(jsonInt(o[2])),
					Y:         int16(jsonInt(o[3])),
					ImgIndex:  imgIdx,
					Transform: uint8(jsonInt(o[6])),
				})
			}
			layer.Pixels = px

		case LayerPlayer:
			m.PlayerIdx = len(m.Layers)
			layer.RowObjects = make([][]PlayerLayerObj, rows)
			sprIndex := make(map[int16]int16)
			internSpr := func(sid int16) int16 {
				if idx, ok := sprIndex[sid]; ok {
					return idx
				}
				idx := int16(len(layer.MapSpriteIDs))
				layer.MapSpriteIDs = append(layer.MapSpriteIDs, sid)
				sprIndex[sid] = idx
				return idx
			}
			for _, o := range rl.Obj {
				if len(o) < 6 {
					continue
				}
				kind := jsonInt(o[0])
				if kind == 2 && len(o) >= 7 {
					imgIdx := internImg(jsonString(o[1]))
					x := jsonInt(o[2])
					y := jsonInt(o[3])
					w := jsonInt(o[4])
					h := jsonInt(o[5])
					tr := int8(jsonInt(o[6]))
					cx := int16(x + w/2)
					by := int16(y + h)
					row := int(by) / MapTileSize
					if row < 0 {
						row = 0
					}
					if row >= rows {
						row = rows - 1
					}
					layer.RowObjects[row] = append(layer.RowObjects[row], PlayerLayerObj{
						CenterX:   cx,
						BottomY:   by,
						ImgIndex:  imgIdx,
						Transform: tr,
					})
				} else if kind == 4 && len(o) >= 6 {
					// Animated map sprite: [4, ?, x, y, rotated, spriteID]
					cx := int16(jsonInt(o[2]))
					by := int16(jsonInt(o[3]))
					rot := jsonInt(o[4])
					sid := int16(jsonInt(o[5]))
					sIdx := internSpr(sid)
					tr := int8(-2) // MAP_SPRITE_ROTATE_NO
					if rot != 0 {
						tr = -1 // MAP_SPRITE_ROTATE_YES
					}
					row := int(by) / MapTileSize
					if row < 0 {
						row = 0
					}
					if row >= rows {
						row = rows - 1
					}
					layer.RowObjects[row] = append(layer.RowObjects[row], PlayerLayerObj{
						CenterX:   cx,
						BottomY:   by,
						ImgIndex:  sIdx,
						Transform: tr,
					})
				}
			}
		}
		m.Layers = append(m.Layers, layer)
	}

	return m, nil
}
