package renderer

import (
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
	imgs := make([]*ebiten.Image, len(m.Images))
	for i, ref := range m.Images {
		if goImg, err := mr.res.LoadMapImage(ref); err == nil && goImg != nil {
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
	mr.miniMap = buildMiniMapImage(m)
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

func buildMiniMapImage(m *assets.GameMap) *ebiten.Image {
	w := m.Cols*2 + 4
	h := m.Rows*2 + 4
	if w <= 0 || h <= 0 {
		return nil
	}
	img := ebiten.NewImage(w, h)
	img.Fill(color.RGBA{30, 34, 48, 210})
	walkable := color.RGBA{130, 148, 120, 230}
	for r := 0; r < m.Rows; r++ {
		for c := 0; c < m.Cols; c++ {
			if m.IsCanPass(c, r) {
				vector.DrawFilledRect(img, float32(2+c*2), float32(2+r*2), 2, 2, walkable, false)
			}
		}
	}
	return img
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

func (mr *MapRenderer) Draw(screen *ebiten.Image, viewW, viewH int) {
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
					// Seamless fallback on base ground layer if a server-only tile is missing
					// or an isolated empty cell peeks out under a building corner.
					if img == nil && isBaseTileLayer {
						fbTid := -1
						if tid >= 0 {
							// Prefer nearest valid neighbor tile on the same base layer so local ground shade matches!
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
							// Fill isolated empty ground cell only if bordered by >=2 valid ground cells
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
			rowEnd := endGy + 6
			if rowEnd >= m.Rows {
				rowEnd = m.Rows - 1
			}
			for r := startGy; r <= rowEnd; r++ {
				if r < 0 || r >= len(layer.RowObjects) {
					continue
				}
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

	// Draw top-right minimap box (matching official 70x70 minimap)
	if mr.miniMap != nil {
		const mmSize = 68
		mmX := float32(viewW - mmSize - 4)
		mmY := float32(4)
		vector.DrawFilledRect(screen, mmX-1, mmY-1, mmSize+2, mmSize+2, color.RGBA{255, 255, 255, 200}, false)
		mb := mr.miniMap.Bounds()
		sx := float64(mmSize) / float64(mb.Dx())
		sy := float64(mmSize) / float64(mb.Dy())
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(sx, sy)
		op.GeoM.Translate(float64(mmX), float64(mmY))
		screen.DrawImage(mr.miniMap, op)
		// Camera viewport indicator on minimap
		cx := mmX + float32((mr.CamX/float64(m.Width))*mmSize)
		cy := mmY + float32((mr.CamY/float64(m.Height))*mmSize)
		cw := float32((float64(viewW) / float64(m.Width)) * mmSize)
		ch := float32((float64(viewH) / float64(m.Height)) * mmSize)
		vector.StrokeRect(screen, cx, cy, cw, ch, 1, color.RGBA{80, 230, 255, 220}, false)
	}
}
