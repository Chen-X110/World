package renderer

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"worldol-native/pkg/assets"
)

// MapRenderer renders a parsed assets.GameMap at native 60fps on Metal/DirectX.
type MapRenderer struct {
	res             *assets.Resolver
	curMap          *assets.GameMap
	images          []*ebiten.Image
	sprites         []*SpritePlayer
	miniMap         *ebiten.Image
	firstTileLayer  int
	fallbackTileIdx int
	CamX            float64
	CamY            float64
	ShowGrid        bool
}

func NewMapRenderer(res *assets.Resolver) *MapRenderer {
	return &MapRenderer{res: res}
}

func (mr *MapRenderer) Map() *assets.GameMap { return mr.curMap }

func (mr *MapRenderer) LoadMap(mapID int) error {
	m, err := mr.res.LoadMap(mapID)
	if err != nil {
		return err
	}
	goImgs := make([]image.Image, len(m.Images))
	imgs := make([]*ebiten.Image, len(m.Images))
	for i, ref := range m.Images {
		if goImg, err := mr.res.LoadMapImage(ref); err == nil && goImg != nil {
			goImgs[i] = goImg
			imgs[i] = ebiten.NewImageFromImage(goImg)
		}
	}
	var sprs []*SpritePlayer
	if m.PlayerIdx >= 0 && m.PlayerIdx < len(m.Layers) {
		pl := m.Layers[m.PlayerIdx]
		sprs = make([]*SpritePlayer, len(pl.MapSpriteIDs))
		for i, sid := range pl.MapSpriteIDs {
			if sp, err := NewSpritePlayer(mr.res, int(sid)); err == nil {
				sprs[i] = sp
			}
		}
	}

	mr.curMap = m
	mr.images = imgs
	mr.sprites = sprs
	mr.miniMap = buildMiniMapImage(m, goImgs)
	mr.firstTileLayer = -1
	mr.fallbackTileIdx = -1
	for li := range m.Layers {
		if m.Layers[li].Kind == assets.LayerTile {
			mr.firstTileLayer = li
			// Pick most-used valid ground tile as seamless fallback for the 14 maps missing server-streamed tiles
			counts := make(map[int]int, 64)
			bestTid, bestCnt := -1, 0
			for _, row := range m.Layers[li].Tiles {
				for _, tid16 := range row {
					tid := int(tid16)
					if tid < 0 || tid >= len(m.TileSet) {
						continue
					}
					te := m.TileSet[tid]
					if int(te.MapImgIndex) >= len(imgs) || imgs[te.MapImgIndex] == nil {
						continue
					}
					counts[tid]++
					if counts[tid] > bestCnt {
						bestCnt = counts[tid]
						bestTid = tid
					}
				}
			}
			mr.fallbackTileIdx = bestTid
			break
		}
	}
	// Center camera near middle of map
	mr.CamX = float64(m.Width)/2 - 160
	mr.CamY = float64(m.Height)/2 - 284
	mr.ClampCamera(320, 568)
	return nil
}

// buildMiniMapImage renders an authentic painted color thumbnail of the map
// (matching GameMap.drawSmallMap in base.apk.1.1: 2x2 px per tile sampled from real tile layers).
func buildMiniMapImage(m *assets.GameMap, goImgs []image.Image) *ebiten.Image {
	w := m.Cols * 2
	h := m.Rows * 2
	if w <= 0 || h <= 0 {
		return nil
	}
	rgba := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(rgba.Pix); i += 4 {
		rgba.Pix[i] = 36
		rgba.Pix[i+1] = 44
		rgba.Pix[i+2] = 56
		rgba.Pix[i+3] = 255
	}
	for li := range m.Layers {
		L := &m.Layers[li]
		if L.Kind != assets.LayerTile {
			continue
		}
		for r := 0; r < m.Rows; r++ {
			for c := 0; c < m.Cols; c++ {
				tid := int(L.Tiles[r][c])
				if tid < 0 || tid >= len(m.TileSet) {
					continue
				}
				te := m.TileSet[tid]
				if int(te.MapImgIndex) >= len(goImgs) || goImgs[te.MapImgIndex] == nil {
					continue
				}
				src := goImgs[te.MapImgIndex]
				sb := src.Bounds()
				for dy := 0; dy < 2; dy++ {
					for dx := 0; dx < 2; dx++ {
						sx := sb.Min.X + int(te.CoordX) + dx*12 + 6
						sy := sb.Min.Y + int(te.CoordY) + dy*12 + 6
						if sx >= sb.Min.X && sx < sb.Max.X && sy >= sb.Min.Y && sy < sb.Max.Y {
							cr, cg, cb, ca := src.At(sx, sy).RGBA()
							if ca > 0x4000 {
								rgba.SetRGBA(c*2+dx, r*2+dy, color.RGBA{uint8(cr >> 8), uint8(cg >> 8), uint8(cb >> 8), 255})
							}
						}
					}
				}
			}
		}
	}
	return ebiten.NewImageFromImage(rgba)
}

func (mr *MapRenderer) ClampCamera(viewW, viewH int) {
	if mr.curMap == nil {
		return
	}
	maxX := float64(mr.curMap.Width - viewW)
	maxY := float64(mr.curMap.Height - viewH)
	if maxX < 0 {
		mr.CamX = maxX / 2
	} else {
		if mr.CamX < 0 {
			mr.CamX = 0
		}
		if mr.CamX > maxX {
			mr.CamX = maxX
		}
	}
	if maxY < 0 {
		mr.CamY = maxY / 2
	} else {
		if mr.CamY < 0 {
			mr.CamY = 0
		}
		if mr.CamY > maxY {
			mr.CamY = maxY
		}
	}
}

func (mr *MapRenderer) Update() {
	for _, sp := range mr.sprites {
		if sp != nil {
			sp.Update()
		}
	}
}

// WorldEntity represents a live character, NPC, portal, or AI player rendered inside LayerPlayer with Y-sorting.
type WorldEntity struct {
	PX, PY        float64
	Mirror        bool
	Dir           int // 0=left, 1=right, 2=up, 3=down
	Sprite        *SpritePlayer
	OverlaySprite *SpritePlayer // e.g. SPR #1216 floating player crystal above head
	Label         string
	SubLabel      string
	LabelClr      color.RGBA
	QuestSign     int // 1=gold '!' (accept), 2=grey '?', 3=gold '?' (submit)
	IsPlayer      bool
	IsPortal      bool
	IsMonster     bool
	IsAI          bool
}

func (mr *MapRenderer) Draw(screen *ebiten.Image, viewW, viewH int) {
	mr.DrawWorld(screen, nil, viewW, viewH, nil, nil, nil, true)
}

func (mr *MapRenderer) DrawWorld(screen *ebiten.Image, atlas *UIAtlas, viewW, viewH int, entities []WorldEntity, destMarker *[2]float64, destSprite *SpritePlayer, showCamBox bool) {
	m := mr.curMap
	if m == nil {
		return
	}
	offX := -mr.CamX
	offY := -mr.CamY

	startGx := int(mr.CamX) / assets.MapTileSize
	if startGx < 0 {
		startGx = 0
	}
	endGx := (int(mr.CamX) + viewW) / assets.MapTileSize
	if endGx >= m.Cols {
		endGx = m.Cols - 1
	}
	startGy := int(mr.CamY) / assets.MapTileSize
	if startGy < 0 {
		startGy = 0
	}
	endGy := (int(mr.CamY) + viewH) / assets.MapTileSize
	if endGy >= m.Rows {
		endGy = m.Rows - 1
	}

	var rowEntities map[int][]int
	if len(entities) > 0 {
		rowEntities = make(map[int][]int, len(entities))
		for idx, e := range entities {
			r := int(e.PY) / assets.MapTileSize
			if r < 0 {
				r = 0
			}
			if r >= m.Rows {
				r = m.Rows - 1
			}
			rowEntities[r] = append(rowEntities[r], idx)
		}
	}

	fb := GetFontBook()
	entitiesDrawn := false

	drawEntity := func(e *WorldEntity) {
		sx := e.PX + offX
		sy := e.PY + offY
		if sx < -60 || sx > float64(viewW+60) || sy < -80 || sy > float64(viewH+80) {
			return
		}
		// Subtle ground shadow
		vector.DrawFilledCircle(screen, float32(sx), float32(sy-1), 8, color.RGBA{0, 0, 0, 75}, false)
		if e.Sprite != nil {
			e.Sprite.Draw(screen, sx, sy, e.Mirror)
		} else {
			fill := color.RGBA{70, 190, 255, 230}
			if e.IsMonster {
				fill = color.RGBA{225, 75, 75, 230}
			} else if e.IsPortal {
				fill = color.RGBA{90, 240, 190, 230}
			} else if e.IsPlayer {
				fill = color.RGBA{255, 210, 70, 245}
			}
			vector.DrawFilledCircle(screen, float32(sx), float32(sy-14), 7, fill, false)
		}
		topY := sy - e.Sprite.TopHeight()
		// Player overhead glowing crystal (SPR #1216) matching base.apk.1.1!
		if e.OverlaySprite != nil {
			e.OverlaySprite.Draw(screen, sx, topY-6, false)
		}
		// NPC overhead quest sign (common/11.png: 2=gold '!', 0=gold '?', 1=grey '?')
		if atlas != nil && e.QuestSign > 0 {
			signFrame := 2
			if e.QuestSign == 3 {
				signFrame = 0
			} else if e.QuestSign == 2 {
				signFrame = 1
			}
			atlas.DrawFrame(screen, 11, signFrame, sx, topY-14, assets.TransNone, 33)
		}
		if e.Label != "" {
			clr := e.LabelClr
			if clr.A == 0 {
				clr = color.RGBA{255, 255, 255, 255}
			}
			fb.DrawCentered(screen, e.Label, sx, topY-13, 11, clr, color.RGBA{0, 0, 0, 255})
		}
		if e.SubLabel != "" {
			fb.DrawCentered(screen, e.SubLabel, sx, topY-25, 9, color.RGBA{185, 235, 255, 245}, color.RGBA{0, 0, 0, 240})
		}
	}

	for li := range m.Layers {
		layer := &m.Layers[li]
		switch layer.Kind {
		case assets.LayerTile:
			isBaseTileLayer := (li == mr.firstTileLayer)
			for r := startGy; r <= endGy; r++ {
				row := layer.Tiles[r]
				dy := float64(r*assets.MapTileSize) + offY
				for c := startGx; c <= endGx; c++ {
					tid := int(row[c])
					var img *ebiten.Image
					var te assets.TileEntry
					if tid >= 0 && tid < len(m.TileSet) {
						te = m.TileSet[tid]
						if int(te.MapImgIndex) < len(mr.images) {
							img = mr.images[te.MapImgIndex]
						}
					}
					if img == nil && isBaseTileLayer {
						fbTid := -1
						if tid >= 0 {
							for rad := 1; rad <= 3 && fbTid < 0; rad++ {
								for _, d := range [8][2]int{{0, -rad}, {0, rad}, {-rad, 0}, {rad, 0}, {-rad, -rad}, {-rad, rad}, {rad, -rad}, {rad, rad}} {
									nr, nc := r+d[0], c+d[1]
									if nr >= 0 && nr < m.Rows && nc >= 0 && nc < m.Cols {
										nt := int(layer.Tiles[nr][nc])
										if nt >= 0 && nt < len(m.TileSet) {
											nte := m.TileSet[nt]
											if int(nte.MapImgIndex) < len(mr.images) && mr.images[nte.MapImgIndex] != nil {
												fbTid = nt
												break
											}
										}
									}
								}
							}
							if fbTid < 0 {
								fbTid = mr.fallbackTileIdx
							}
						} else {
							validNbrs := 0
							for _, d := range [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
								nr, nc := r+d[0], c+d[1]
								if nr >= 0 && nr < m.Rows && nc >= 0 && nc < m.Cols {
									nt := int(layer.Tiles[nr][nc])
									if nt >= 0 && nt < len(m.TileSet) {
										nte := m.TileSet[nt]
										if int(nte.MapImgIndex) < len(mr.images) && mr.images[nte.MapImgIndex] != nil {
											validNbrs++
											if fbTid < 0 {
												fbTid = nt
											}
										}
									}
								}
							}
							if validNbrs < 2 {
								fbTid = -1
							}
						}
						if fbTid >= 0 && fbTid < len(m.TileSet) {
							te = m.TileSet[fbTid]
							if int(te.MapImgIndex) < len(mr.images) {
								img = mr.images[te.MapImgIndex]
							}
						}
					}
					if img == nil {
						continue
					}
					dx := float64(c*assets.MapTileSize) + offX
					DrawTransformedRegion(screen, img, int(te.CoordX), int(te.CoordY), assets.MapTileSize, assets.MapTileSize, te.Transform, dx, dy, 20)
				}
			}
			// Draw destination click ripple right above ground tiles
			if isBaseTileLayer && destMarker != nil {
				mx := destMarker[0] + offX
				my := destMarker[1] + offY
				if destSprite != nil {
					destSprite.Draw(screen, mx, my, false)
				} else {
					vector.StrokeCircle(screen, float32(mx), float32(my), 8, 1.5, color.RGBA{100, 255, 160, 220}, false)
				}
			}

		case assets.LayerPixel:
			for _, px := range layer.Pixels {
				if px.ImgIndex < 0 || int(px.ImgIndex) >= len(mr.images) {
					continue
				}
				img := mr.images[px.ImgIndex]
				if img == nil {
					continue
				}
				dx := float64(px.X) + offX
				dy := float64(px.Y) + offY
				b := img.Bounds()
				if dx+float64(b.Dx()) < 0 || dx > float64(viewW) || dy+float64(b.Dy()) < 0 || dy > float64(viewH) {
					continue
				}
				DrawTransformedRegion(screen, img, 0, 0, b.Dx(), b.Dy(), px.Transform, dx, dy, 20)
			}

		case assets.LayerPlayer:
			entitiesDrawn = true
			rowEnd := endGy + 6
			if rowEnd >= m.Rows {
				rowEnd = m.Rows - 1
			}
			for r := startGy; r <= rowEnd; r++ {
				if r >= 0 && r < len(layer.RowObjects) {
					for _, obj := range layer.RowObjects[r] {
						dx := float64(obj.CenterX) + offX
						dy := float64(obj.BottomY) + offY
						if obj.Transform < 0 {
							if obj.ImgIndex >= 0 && int(obj.ImgIndex) < len(mr.sprites) && mr.sprites[obj.ImgIndex] != nil {
								mr.sprites[obj.ImgIndex].Draw(screen, dx, dy, obj.Transform == -1)
							}
						} else {
							if obj.ImgIndex < 0 || int(obj.ImgIndex) >= len(mr.images) {
								continue
							}
							img := mr.images[obj.ImgIndex]
							if img == nil {
								continue
							}
							b := img.Bounds()
							if dx+float64(b.Dx()) < 0 || dx-float64(b.Dx()) > float64(viewW) || dy < 0 || dy-float64(b.Dy()) > float64(viewH) {
								continue
							}
							DrawTransformedRegion(screen, img, 0, 0, b.Dx(), b.Dy(), uint8(obj.Transform), dx, dy, 33)
						}
					}
				}
				if idxs, ok := rowEntities[r]; ok {
					for _, idx := range idxs {
						drawEntity(&entities[idx])
					}
				}
			}
		}
	}
	if !entitiesDrawn && len(entities) > 0 {
		for i := range entities {
			drawEntity(&entities[i])
		}
	}

	if mr.ShowGrid {
		blocked := color.RGBA{220, 40, 40, 80}
		for r := startGy; r <= endGy; r++ {
			for c := startGx; c <= endGx; c++ {
				if !m.IsCanPass(c, r) {
					vector.DrawFilledRect(screen, float32(float64(c*24)+offX), float32(float64(r*24)+offY), 24, 24, blocked, false)
				}
			}
		}
	}

	// Draw top-right minimap box (matching base.apk.1.1: 70x70 painted terrain + common/4.png official icons!)
	if mr.miniMap != nil {
		const mmSize = 70
		mmX := float32(viewW - mmSize - 2)
		mmY := float32(2)
		vector.DrawFilledRect(screen, mmX-1, mmY-1, mmSize+2, mmSize+2, color.RGBA{235, 235, 235, 220}, false)
		mb := mr.miniMap.Bounds()
		sx := float64(mmSize) / float64(mb.Dx())
		sy := float64(mmSize) / float64(mb.Dy())
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(sx, sy)
		op.GeoM.Translate(float64(mmX), float64(mmY))
		screen.DrawImage(mr.miniMap, op)

		// Official common/4.png minimap icons (0:?, 1:!, 2:player arrow, 3:monster, 4:portal, 7:NPC green dot)
		var playerEnt *WorldEntity
		for i := range entities {
			e := &entities[i]
			if e.IsPlayer {
				playerEnt = e
				continue
			}
			ex := float64(mmX) + (e.PX/float64(m.Width))*mmSize
			ey := float64(mmY) + (e.PY/float64(m.Height))*mmSize
			if atlas != nil {
				if e.IsPortal {
					atlas.DrawFrame(screen, 4, 4, ex, ey, assets.TransNone, 3)
				} else if e.IsMonster {
					atlas.DrawFrame(screen, 4, 3, ex, ey, assets.TransNone, 3)
				} else if !e.IsAI {
					atlas.DrawFrame(screen, 4, 7, ex, ey, assets.TransNone, 3)
					if e.QuestSign == 1 {
						atlas.DrawFrame(screen, 4, 1, ex, ey-4, assets.TransNone, 3)
					} else if e.QuestSign == 3 {
						atlas.DrawFrame(screen, 4, 0, ex, ey-4, assets.TransNone, 3)
					}
				}
			} else if !e.IsAI {
				vector.DrawFilledCircle(screen, float32(ex), float32(ey), 1.6, color.RGBA{110, 240, 120, 220}, false)
			}
		}
		if playerEnt != nil {
			px := float64(mmX) + (playerEnt.PX/float64(m.Width))*mmSize
			py := float64(mmY) + (playerEnt.PY/float64(m.Height))*mmSize
			if atlas != nil {
				tr := uint8(assets.TransNone)
				if playerEnt.Mirror {
					tr = assets.TransRot270
				}
				atlas.DrawFrame(screen, 4, 2, px, py, tr, 3)
			} else {
				vector.DrawFilledCircle(screen, float32(px), float32(py), 2.5, color.RGBA{80, 235, 255, 255}, false)
			}
		}
		if showCamBox {
			cx := mmX + float32((mr.CamX/float64(m.Width))*mmSize)
			cy := mmY + float32((mr.CamY/float64(m.Height))*mmSize)
			cw := float32((float64(viewW) / float64(m.Width)) * mmSize)
			ch := float32((float64(viewH) / float64(m.Height)) * mmSize)
			vector.StrokeRect(screen, cx, cy, cw, ch, 1, color.RGBA{80, 230, 255, 190}, false)
		}
	}
}
