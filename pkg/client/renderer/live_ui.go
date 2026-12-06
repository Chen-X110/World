package renderer

import (
	"fmt"
	"image/color"
	"os"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"worldol-native/pkg/assets"
)

// uiDebugOn enables event-ID audit logging (WORLDOL_UI_DEBUG=1).
var uiDebugOn = os.Getenv("WORLDOL_UI_DEBUG") != ""

// UIItemHeader renders the official 4.ui top item strip inside GTextArea:
// [ic<grade> + common/1 icon] [colored item name] x <Qty> [coin icon] <Price>
type UIItemHeader struct {
	IconSet   int
	IconFrame int
	Grade     int
	Name      string
	NameHex   string
	Qty       int
	Price     int
}

// UINode is a live, laid-out, mutable instance of an official WorldOL .ui widget
// (1:1 with com.hz.gui.GWidget / GContainer / GLabel / GIcon / GGameIcon / GWindow).
type UINode struct {
	Type    assets.WidgetType
	VmData  [21]int32 // [2..5]=x,y,w,h, [8..11]=insets L,T,R,B, [12..15]=maxW,minW,maxH,minH, [17..18]=offX,offY, [19]=eventType, [20]=settings
	AbsX    int
	AbsY    int
	Visible bool
	Focused bool
	OutView bool

	LayoutData [6]int32 // [0]=mode(0=none,1=H,2=V,4=G,8=G2,17=Border), [1]=hGap, [2]=vGap, [3]=align(256/512/1024), [4..5]=rows/cols or cellW/H
	NoLayout   bool
	Scale      bool
	BorderType int // -1=none, 0=North,1=South,2=West,3=East,4=Center

	ColorTable      []int32
	FocusColorTable []int32
	ShadeTable      []int32
	FocusShadeTable []int32
	FragTable       []int32
	FocusFragTable  []int32
	CornerSetID     int
	TopFrame        int
	BotFrame        int

	// GLabel / GTextArea / GImageNumer
	Text          string
	TextColor     int32
	SelTextColor  int32
	TextBorderClr int32
	TextAnchor    int
	BgImgID       int
	BgFrame       int
	BgSelFrame    int
	BgAnchor      int

	// GIcon / GGameIcon
	IconImgID    int
	IconFrame    int
	IconGrade    int   // -1 = none, 0..5 = official common/ic<grade>.png rarity backdrop
	IconSetColor int32 // >0 = official GIcon.COLOR_ITEM_SET 1px inner border
	IconStar     int   // >0 = star badge count (common/28.png frame 1) shown in 查询 mode
	IconGem      int   // >0 = gem badge count (common/28.png frame 0) shown in 查询 mode
	IconMask     bool  // true = official translucent dark mask (GIcon.hasMask)
	FocusOffY    int   // Y shift when Focused (e.g. +3 on 2.ui/42.ui top tabs)
	IconTrans    uint8
	IconAnchor   int

	// Paint draws a custom background/ornament for this node before its text.
	// Used where base draws a widget in code rather than from .ui art
	// (e.g. 37.ui group header bars in the 任务 panel).
	Paint func(dst *ebiten.Image, x, y, w, h int)
	NumSetID     int
	NumText      string
	Sprite     *SpritePlayer
	SpriteOffX int
	SpriteOffY int

	// Optional 4.ui official item header row inside GTextArea (icon + colored name + xQty + coin + price)
	ItemHdr *UIItemHeader

	// GGameBar
	BarBg    int32
	BarFg    int32
	BarCur   int
	BarMax   int

	// Interactive metadata
	Tag       string
	TagIdx    int
	Clickable bool
	ScrollY   int // vertical scroll offset for layoutV containers
	ContentH  int // total layoutV content height (for scrollbar & clamping)

	Children []*UINode
}

// LiveUI is an instantiated, interactive official WorldOL .ui screen.
type LiveUI struct {
	ID      int
	File    *assets.UIFile
	Root    *UINode
	Atlas   *UIAtlas
	Res     *assets.Resolver
	ScreenW int
	ScreenH int
	OffsetY int
	FontH   int
	ScrollY map[int32]int // optional per-window scroll offset
}

func NewLiveUI(res *assets.Resolver, atlas *UIAtlas, uiID, screenW, screenH int) (*LiveUI, error) {
	f, err := res.LoadUI(uiID)
	if err != nil {
		return nil, err
	}
	lu := &LiveUI{
		ID:      uiID,
		File:    f,
		Atlas:   atlas,
		Res:     res,
		ScreenW: screenW,
		ScreenH: screenH,
		FontH:   16,
		ScrollY: make(map[int32]int),
	}
	lu.Root = lu.buildNode(f.Root)
	lu.Layout()
	return lu, nil
}

func (lu *LiveUI) CloneLib(libIdx int) *UINode {
	if lu == nil || lu.File == nil || libIdx < 0 || libIdx >= len(lu.File.Library) {
		return nil
	}
	return lu.buildNode(lu.File.Library[libIdx])
}

func (lu *LiveUI) buildNode(w *assets.UIWidget) *UINode {
	if w == nil {
		return nil
	}
	n := &UINode{
		Type:          w.Type,
		VmData:        w.VmData,
		Visible:       true,
		Scale:         true,
		BorderType:    -1,
		TextColor:     0xFFFFFF,
		SelTextColor:  -1,
		TextBorderClr: -1,
		TextAnchor:    3,
		IconAnchor:    20,
		IconGrade:     -1,
		BgSelFrame:    -1,
		BarBg:         -1,
		BarFg:         -1,
		BarCur:        75,
		BarMax:        100,
		TagIdx:        -1,
	}
	// Default event setting flags from vmData[20]
	if (n.VmData[20] & 16) != 0 {
		n.NoLayout = true
	}
	if (n.VmData[20] & 1) != 0 {
		n.Focused = true
	}
	// Resolve initial bounds expressions stored in vmData if needed
	for _, op := range w.Ops {
		lu.applyOp(n, op)
	}
	// Add static children from .ui definition
	for _, c := range w.Children {
		if cn := lu.buildNode(c); cn != nil {
			n.Children = append(n.Children, cn)
		}
	}
	return n
}

func (lu *LiveUI) checkInt(v int32) int {
	return assets.CheckUIExpr(v, lu.ScreenW, lu.ScreenH, lu.FontH)
}

func (lu *LiveUI) applyOp(n *UINode, op assets.UIAttrOp) {
	switch op.Op {
	case 0: // setBorder(L, T, R, B)
		if len(op.Ints) == 4 {
			n.VmData[8] = op.Ints[0]
			n.VmData[9] = op.Ints[1]
			n.VmData[10] = op.Ints[2]
			n.VmData[11] = op.Ints[3]
		}
	case 1: // setBounds(x, y, w, h)
		if len(op.Ints) == 4 {
			x := int32(lu.checkInt(op.Ints[0]))
			y := int32(lu.checkInt(op.Ints[1]))
			w := int32(lu.checkInt(op.Ints[2]))
			h := int32(lu.checkInt(op.Ints[3]))
			n.VmData[2], n.VmData[3], n.VmData[4], n.VmData[5] = x, y, w, h
			if n.VmData[13] == 0 {
				n.VmData[13] = w
			}
			if n.VmData[15] == 0 {
				n.VmData[15] = h
			}
			if n.VmData[12] == 0 {
				n.VmData[12] = w
			}
			if n.VmData[14] == 0 {
				n.VmData[14] = h
			}
		}
	case 2: // setLayoutMode(6 ints)
		if len(op.Ints) == 6 {
			for i := 0; i < 6; i++ {
				n.LayoutData[i] = op.Ints[i]
			}
		}
	case 3: // setFocusColorTable
		n.FocusColorTable = op.Ints
	case 4: // setNeedLayout(!flag)
		n.NoLayout = op.Flag
	case 5: // setPos(x, y)
		if len(op.Ints) == 2 {
			n.VmData[2] = int32(lu.checkInt(op.Ints[0]))
			n.VmData[3] = int32(lu.checkInt(op.Ints[1]))
		}
	case 6: // setMinSize(w, h)
		if len(op.Ints) == 2 {
			n.VmData[13] = int32(lu.checkInt(op.Ints[0]))
			n.VmData[15] = int32(lu.checkInt(op.Ints[1]))
			if n.VmData[4] < n.VmData[13] {
				n.VmData[4] = n.VmData[13]
			}
			if n.VmData[5] < n.VmData[15] {
				n.VmData[5] = n.VmData[15]
			}
		}
	case 7: // setMaxSize(w, h)
		if len(op.Ints) == 2 {
			n.VmData[12] = int32(lu.checkInt(op.Ints[0]))
			n.VmData[14] = int32(lu.checkInt(op.Ints[1]))
		}
	case 8: // setOffsetXY
		if len(op.Ints) == 2 {
			n.VmData[17] = op.Ints[0]
			n.VmData[18] = op.Ints[1]
		}
	case 9: // setSize(w, h)
		if len(op.Ints) == 2 {
			w := int32(lu.checkInt(op.Ints[0]))
			h := int32(lu.checkInt(op.Ints[1]))
			n.VmData[4], n.VmData[5] = w, h
			if n.VmData[13] == 0 {
				n.VmData[13] = w
			}
			if n.VmData[15] == 0 {
				n.VmData[15] = h
			}
		}
	case 11, 12:
		if isLinePanelWidget(n.Type) {
			n.ColorTable = op.Ints
			if len(op.Ints2) >= 3 {
				n.CornerSetID = int(op.Ints2[0])
				n.TopFrame = int(op.Ints2[1])
				n.BotFrame = int(op.Ints2[2])
			}
		} else if isLabelWidget(n.Type) {
			n.Text = op.Str
			if len(op.Ints) >= 3 {
				n.TextColor = op.Ints[0]
				n.SelTextColor = op.Ints[1]
				n.TextAnchor = int(op.Ints[2])
			}
		}
	case 13, 14:
		n.ColorTable = op.Ints
		if len(op.Ints2) >= 2 {
			n.CornerSetID = int(op.Ints2[0])
			n.TopFrame = int(op.Ints2[1])
			n.BotFrame = n.TopFrame
			if len(op.Ints2) >= 3 {
				n.BotFrame = int(op.Ints2[2])
			}
		}
	case 15: // GIcon.setIconData(imgSetID, frameIdx, trans, anchor)
		if len(op.Ints) >= 4 {
			n.IconImgID = int(op.Ints[0])
			n.IconFrame = int(op.Ints[1])
			n.IconTrans = uint8(op.Ints[2])
			n.IconAnchor = int(op.Ints[3])
		}
	case 16: // GLabel.setBackground(imgSetID, frameIdx, selFrameIdx, anchor)
		if len(op.Ints) >= 4 {
			n.BgImgID = int(op.Ints[0])
			n.BgFrame = int(op.Ints[1])
			n.BgSelFrame = int(op.Ints[2])
			n.BgAnchor = int(op.Ints[3])
		}
	case 19: // GContainer.batchAdd(libIdx, count, posXY[], texts[], events[])
		if len(op.Ints) >= 2 && lu.File != nil {
			libIdx := int(op.Ints[0])
			count := int(op.Ints[1])
			if libIdx >= 0 && libIdx < len(lu.File.Library) {
				tpl := lu.File.Library[libIdx]
				for i := 0; i < count; i++ {
					cl := lu.buildNode(tpl)
					if cl == nil {
						continue
					}
					if isLabelWidget(cl.Type) || cl.Type == assets.WidgetGTextArea {
						if i < len(op.Strings) {
							cl.Text = op.Strings[i]
						} else {
							cl.Text = ""
						}
					}
					if i*2+1 < len(op.Ints2) {
						cl.VmData[2] = int32(lu.checkInt(op.Ints2[i*2]))
						cl.VmData[3] = int32(lu.checkInt(op.Ints2[i*2+1]))
					}
					if i < len(op.Ints3) {
						cl.VmData[19] = op.Ints3[i]
					}
					cl.TagIdx = i
					n.Children = append(n.Children, cl)
				}
			}
		}
	case 21: // GGameIcon.setBackground(imgSetID, frameIdx, anchor)
		if len(op.Ints) >= 3 {
			n.BgImgID = int(op.Ints[0])
			n.BgFrame = int(op.Ints[1])
			n.BgAnchor = int(op.Ints[2])
		}
	case 23: // GLabel.setBorderColor
		if len(op.Ints) >= 1 {
			n.TextBorderClr = op.Ints[0]
		}
	case 24: // GGameBar.setBgColor
		if len(op.Ints) >= 1 {
			n.BarBg = op.Ints[0]
		}
	case 25: // GGameBar.setFgColor
		if len(op.Ints) >= 1 {
			n.BarFg = op.Ints[0]
		}
	case 26: // GGameBar.setValue(cur, max)
		if len(op.Ints) >= 2 {
			n.BarCur = int(op.Ints[0])
			n.BarMax = int(op.Ints[1])
		}
	case 27: // GTextArea.setData(text, color, ...)
		n.Text = op.Str
		if len(op.Ints) >= 1 {
			n.TextColor = op.Ints[0]
		}
	case 30: // GWindow.setFocus(idx)
		if len(op.Ints) >= 1 {
			fi := int(op.Ints[0])
			if fi >= 0 && fi < len(n.Children) {
				n.Children[fi].Focused = true
			}
		}
	case 31: // GIcon.setNumberData
		if len(op.Ints) >= 1 {
			n.NumSetID = int(op.Ints[0])
		}
	case 36: // setShadeColorTable
		n.ShadeTable = op.Ints
	case 37: // setFocusShadeColorTable
		n.FocusShadeTable = op.Ints
	case 40: // GImageNumer.setData(imgSetID, ...)
		if len(op.Ints) >= 1 {
			n.NumSetID = int(op.Ints[0])
		}
	case 41: // GImageNumer.setNumerString
		n.NumText = op.Str
	case 42: // setColorTable
		n.ColorTable = op.Ints
	case 43: // setFragmentTable (coordinates may be CheckUIExpr!)
		resolved := make([]int32, len(op.Ints))
		for i, v := range op.Ints {
			resolved[i] = int32(lu.checkInt(v))
		}
		n.FragTable = resolved
	case 44: // setFocusFragmentTable
		resolved := make([]int32, len(op.Ints))
		for i, v := range op.Ints {
			resolved[i] = int32(lu.checkInt(v))
		}
		n.FocusFragTable = resolved
	}
}

// --- Layout Engine (1:1 with com.hz.gui.GContainer.layout2 + align) ---

func (lu *LiveUI) Layout() {
	if lu == nil || lu.Root == nil {
		return
	}
	layoutNode(lu.Root)
	alignNode(lu.Root)
	computeAbs(lu.Root, 0, lu.OffsetY)
}

func isContainerNode(n *UINode) bool {
	return n.Type >= 50
}

func perfectW(n *UINode) int {
	w := int(n.VmData[13])
	if w <= 0 || int(n.VmData[4]) > w {
		w = int(n.VmData[4])
	}
	return w
}

func perfectH(n *UINode) int {
	h := int(n.VmData[15])
	if h <= 0 || int(n.VmData[5]) > h {
		h = int(n.VmData[5])
	}
	return h
}

func layoutNode(n *UINode) {
	if n == nil || !isContainerNode(n) {
		return
	}
	mode := n.LayoutData[0]
	switch mode {
	case 0:
		for _, c := range n.Children {
			if c != nil && !c.NoLayout && isContainerNode(c) {
				layoutNode(c)
			}
		}
	case 1: // Horizontal layout (layoutH)
		curX := int(n.VmData[8])
		hGap := int(n.LayoutData[1])
		maxH := 0
		for _, c := range n.Children {
			if c == nil || c.NoLayout || !c.Visible {
				continue
			}
			if isContainerNode(c) {
				layoutNode(c)
			}
			cw := perfectW(c)
			ch := perfectH(c)
			c.VmData[2] = int32(curX)
			c.VmData[3] = n.VmData[9]
			c.VmData[4] = int32(cw)
			c.VmData[5] = int32(ch)
			curX += cw + hGap
			if ch > maxH {
				maxH = ch
			}
		}
	case 2: // Vertical layout (layoutV) with auto-sizing (GContainer.java:405-431) & real scrolling!
		vGap := int(n.LayoutData[2])
		topPad := int(n.VmData[9])
		botPad := int(n.VmData[11])
		leftPad := int(n.VmData[8])
		rightPad := int(n.VmData[10])
		innerW := int(n.VmData[4]) - leftPad - rightPad
		curY := topPad
		maxChildW := 0
		visCount := 0
		for _, c := range n.Children {
			if c == nil || c.NoLayout || !c.Visible {
				continue
			}
			if isContainerNode(c) {
				layoutNode(c)
			}
			cw := perfectW(c)
			if cw <= 0 && innerW > 0 {
				cw = innerW
			}
			ch := perfectH(c)
			c.VmData[2] = int32(leftPad)
			c.VmData[3] = int32(curY - n.ScrollY)
			c.VmData[4] = int32(cw)
			c.VmData[5] = int32(ch)
			curY += ch + vGap
			if cw > maxChildW {
				maxChildW = cw
			}
			visCount++
		}
		totalH := topPad + botPad
		if visCount > 0 {
			totalH = curY - vGap + botPad
		}
		n.ContentH = totalH
		// Auto-size container when initial width or height is 0 (14.ui / 15.ui / 16.ui / 46.ui!)
		if n.VmData[4] <= 0 && maxChildW > 0 {
			w := leftPad + maxChildW + rightPad
			if int(n.VmData[12]) > 0 && w > int(n.VmData[12]) {
				w = int(n.VmData[12])
			}
			n.VmData[4] = int32(w)
		}
		if n.VmData[5] <= 0 && totalH > 0 {
			h := totalH
			if int(n.VmData[14]) > 0 && h > int(n.VmData[14]) {
				h = int(n.VmData[14])
			}
			n.VmData[5] = int32(h)
		}
		// Clamp ScrollY and flag out-of-view rows cleanly
		viewH := int(n.VmData[5]) - topPad - botPad
		maxScroll := max(0, totalH-int(n.VmData[5]))
		if n.ScrollY < 0 {
			n.ScrollY = 0
		}
		if n.ScrollY > maxScroll {
			n.ScrollY = maxScroll
		}
		// Re-apply clamped ScrollY and visibility check
		curY = topPad
		for _, c := range n.Children {
			if c == nil || c.NoLayout || !c.Visible {
				continue
			}
			cy := curY - n.ScrollY
			ch := int(c.VmData[5])
			c.VmData[3] = int32(cy)
			c.OutView = (viewH > 0 && (cy < topPad-2 || cy+ch > int(n.VmData[5])-botPad+2))
			curY += ch + vGap
		}
	case 4: // Fixed rows/cols Grid (layoutG)
		rows := int(n.LayoutData[4])
		cols := int(n.LayoutData[5])
		hGap := int(n.LayoutData[1])
		vGap := int(n.LayoutData[2])
		if rows > 0 && cols > 0 {
			innerW := int(n.VmData[4] - n.VmData[8] - n.VmData[10])
			innerH := int(n.VmData[5] - n.VmData[9] - n.VmData[11])
			cellW := ((innerW + hGap) / cols) - hGap
			cellH := ((innerH + vGap) / rows) - vGap
			layoutGridNode(n, int(n.VmData[8]), int(n.VmData[9]), innerW, innerH, cellW, cellH, rows, cols)
		}
	case 8: // Fixed cellW/cellH Grid (layoutG2)
		cellW := int(n.LayoutData[4])
		cellH := int(n.LayoutData[5])
		hGap := int(n.LayoutData[1])
		vGap := int(n.LayoutData[2])
		if cellW > 0 && cellH > 0 {
			innerW := int(n.VmData[4] - n.VmData[8] - n.VmData[10])
			innerH := int(n.VmData[5] - n.VmData[9] - n.VmData[11])
			cols := (innerW + hGap) / (cellW + hGap)
			rows := (innerH + vGap) / (cellH + vGap)
			if cols < 1 {
				cols = 1
			}
			if rows < 1 {
				rows = 1
			}
			layoutGridNode(n, int(n.VmData[8]), int(n.VmData[9]), innerW, innerH, cellW, cellH, rows, cols)
		}
	default:
		for _, c := range n.Children {
			if c != nil && !c.NoLayout && isContainerNode(c) {
				layoutNode(c)
			}
		}
	}
}

func layoutGridNode(n *UINode, x0, y0, innerW, innerH, cellW, cellH, rows, cols int) {
	hGap := int(n.LayoutData[1])
	vGap := int(n.LayoutData[2])
	startX := x0 + (innerW-((cellW+hGap)*cols))/2
	startY := y0 + (innerH-((cellH+vGap)*rows))/2
	idx := 0
	for _, c := range n.Children {
		if c == nil || !c.Visible {
			continue
		}
		if c.NoLayout {
			continue
		}
		r := idx / cols
		col := idx % cols
		px := startX + (cellW+hGap)*col + hGap/2
		py := startY + (cellH+vGap)*r + vGap/2
		c.VmData[2] = int32(px)
		c.VmData[3] = int32(py)
		c.VmData[4] = int32(cellW)
		c.VmData[5] = int32(cellH)
		c.OutView = (idx >= rows*cols)
		if isContainerNode(c) {
			layoutNode(c)
		}
		idx++
	}
}

func alignNode(n *UINode) {
	if n == nil || !isContainerNode(n) {
		return
	}
	al := n.LayoutData[3]
	mode := n.LayoutData[0]
	visChildren := make([]*UINode, 0, len(n.Children))
	for _, c := range n.Children {
		if c != nil && !c.NoLayout && c.Visible {
			visChildren = append(visChildren, c)
		}
	}
	innerW := int(n.VmData[4] - n.VmData[8] - n.VmData[10])
	innerH := int(n.VmData[5] - n.VmData[9] - n.VmData[11])

	switch al {
	case 256: // Stretch/distribute
		if mode == 2 {
			for _, c := range visChildren {
				if innerW > 0 {
					c.VmData[4] = int32(innerW)
				}
			}
		} else if mode == 1 && len(visChildren) > 0 {
			hGap := int(n.LayoutData[1])
			slotW := (innerW - (len(visChildren)-1)*hGap) / len(visChildren)
			for i, c := range visChildren {
				c.VmData[2] = n.VmData[8] + int32((slotW+hGap)*i)
				c.VmData[4] = int32(slotW)
			}
		}
	case 512: // Center horizontally
		for _, c := range visChildren {
			c.VmData[2] = c.VmData[2] + int32((innerW-int(c.VmData[4]))/2)
		}
	case 1024: // Center vertically
		for _, c := range visChildren {
			c.VmData[3] = c.VmData[3] + int32((innerH-int(c.VmData[5]))/2)
		}
	}
	for _, c := range n.Children {
		if c != nil && isContainerNode(c) {
			alignNode(c)
		}
	}
}

func computeAbs(n *UINode, parentX, parentY int) {
	if n == nil {
		return
	}
	n.AbsX = parentX + int(n.VmData[2])
	n.AbsY = parentY + int(n.VmData[3])
	for _, c := range n.Children {
		computeAbs(c, n.AbsX, n.AbsY)
	}
}

// --- Tree Query & Mutation Helpers ---

func (lu *LiveUI) Find(ev int32) *UINode {
	if lu == nil {
		return nil
	}
	return FindNodeByEvent(lu.Root, ev)
}

func FindNodeByEvent(n *UINode, ev int32) *UINode {
	if n == nil {
		return nil
	}
	if n.VmData[19] == ev {
		return n
	}
	for _, c := range n.Children {
		if hit := FindNodeByEvent(c, ev); hit != nil {
			return hit
		}
	}
	return nil
}

func (lu *LiveUI) FindAll(ev int32) []*UINode {
	var out []*UINode
	var walk func(*UINode)
	walk = func(n *UINode) {
		if n == nil {
			return
		}
		if n.VmData[19] == ev {
			out = append(out, n)
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(lu.Root)
	return out
}

func (lu *LiveUI) SetText(ev int32, text string) {
	if n := lu.Find(ev); n != nil {
		n.Text = text
		return
	}
	// WORLDOL_UI_DEBUG surfaces event IDs that do not exist in the loaded .ui —
	// those calls silently do nothing and leave the sample string on screen.
	if uiDebugOn {
		fmt.Printf("ui-debug: %d.ui has no ev=%d (SetText %q)\n", lu.ID, ev, text)
	}
}

// SetVisible toggles widget visibility by event ID (1:1 with GWidget.setShow).
func (lu *LiveUI) SetVisible(ev int32, v bool) {
	if n := lu.Find(ev); n != nil {
		n.Visible = v
	}
}

// SetTextExact rewrites every node whose Text equals old. Some .ui sample strings
// carry no event ID (e.g. 3.ui's 可分配属性 counter), so they can only be matched
// by content. Returns how many nodes were rewritten.
func (lu *LiveUI) SetTextExact(old, new string) int {
	n := 0
	var walk func(x *UINode)
	walk = func(x *UINode) {
		if x.Text == old {
			x.Text = new
			n++
		}
		for _, c := range x.Children {
			walk(c)
		}
	}
	walk(lu.Root)
	return n
}

func (lu *LiveUI) SetNumber(ev int32, text string) {
	if n := lu.Find(ev); n != nil {
		n.NumText = text
	}
}

func (lu *LiveUI) SetSprite(ev int32, spr *SpritePlayer) {
	if n := lu.Find(ev); n != nil {
		n.Sprite = spr
	}
}

func (lu *LiveUI) SetFocusIndex(windowEv int32, idx int) {
	win := lu.Find(windowEv)
	if win == nil {
		return
	}
	for i, c := range win.Children {
		c.Focused = (i == idx)
	}
}

// HitTest finds the deepest visible clickable/event-bearing widget containing (x, y).
// Official close buttons (ev=998) are always checked with highest priority so wide top tab bars
// (e.g. GWindow ev=240 w=320 in 2.ui/3.ui) never swallow close taps.
func (lu *LiveUI) HitTest(x, y int) *UINode {
	if lu == nil || lu.Root == nil {
		return nil
	}
	if closeBtn := lu.Find(998); closeBtn != nil && closeBtn.Visible {
		w, h := int(closeBtn.VmData[4]), int(closeBtn.VmData[5])
		if w > 0 && h > 0 && x >= closeBtn.AbsX && x < closeBtn.AbsX+w && y >= closeBtn.AbsY && y < closeBtn.AbsY+h {
			return closeBtn
		}
	}
	return hitNode(lu.Root, x, y)
}

func hitNode(n *UINode, x, y int) *UINode {
	if n == nil || !n.Visible || n.OutView {
		return nil
	}
	w, h := int(n.VmData[4]), int(n.VmData[5])
	// Search children in reverse draw order (topmost first)
	for i := len(n.Children) - 1; i >= 0; i-- {
		if hit := hitNode(n.Children[i], x, y); hit != nil {
			return hit
		}
	}
	if w > 0 && h > 0 && x >= n.AbsX && x < n.AbsX+w && y >= n.AbsY && y < n.AbsY+h {
		if n.Clickable || n.Tag != "" {
			return n
		}
		// Only leaf event-bearing widgets (not full-width containers) catch generic event taps
		if !isContainerNode(n) && n.VmData[19] >= 0 {
			return n
		}
	}
	return nil
}

// --- Rendering (1:1 with GameView.drawFrameBox + HiDPI FontBook) ---

func (lu *LiveUI) Draw(screen *ebiten.Image) {
	if lu == nil || lu.Root == nil {
		return
	}
	lu.drawNode(screen, lu.Root)
}

func (lu *LiveUI) drawNode(screen *ebiten.Image, n *UINode) {
	if n == nil || !n.Visible || n.OutView {
		return
	}
	x, y := n.AbsX, n.AbsY
	if n.Focused && n.FocusOffY != 0 {
		y += n.FocusOffY
	}
	w, h := int(n.VmData[4]), int(n.VmData[5])

	// Pick normal vs focus styling tables (official WorldOL red/gold focus switching!)
	ct := n.ColorTable
	if n.Focused && len(n.FocusColorTable) > 0 {
		ct = n.FocusColorTable
	}
	st := n.ShadeTable
	if n.Focused && len(n.FocusShadeTable) > 0 {
		st = n.FocusShadeTable
	}
	ft := n.FragTable
	if n.Focused && len(n.FocusFragTable) > 0 {
		ft = n.FocusFragTable
	}

	// 1. FrameBox
	if (len(ct) > 0 || len(ft) > 0 || n.CornerSetID > 0) && w > 0 && h > 0 {
		if len(ct) == 0 {
			ct = []int32{-1}
		}
		lu.drawFrameBox(screen, x, y, w, h, ct, st, ft, n.CornerSetID, n.TopFrame, n.BotFrame)
	}
	// 1b. custom paint hook (code-drawn bars that have no .ui art)
	if n.Paint != nil && w > 0 && h > 0 {
		n.Paint(screen, x, y, w, h)
	}

	// 2. GGameBar
	if n.Type == assets.WidgetGGameBar && w > 0 && h > 0 {
		if c, ok := javaColorToRGBA(n.BarBg); ok {
			vector.DrawFilledRect(screen, float32(x), float32(y), float32(w), float32(h), c, false)
		}
		ratio := 0.75
		if n.BarMax > 0 {
			ratio = float64(n.BarCur) / float64(n.BarMax)
			if ratio < 0 {
				ratio = 0
			}
			if ratio > 1 {
				ratio = 1
			}
		}
		if c, ok := javaColorToRGBA(n.BarFg); ok {
			fw := int(float64(w-2) * ratio)
			if fw > 0 {
				vector.DrawFilledRect(screen, float32(x+1), float32(y+1), float32(fw), float32(max(1, h-2)), c, false)
			}
		}
	}

	// 3. Background image (opcode 16 / 21)
	if n.BgImgID > 0 {
		bf := n.BgFrame
		if n.Focused && n.BgSelFrame >= 0 {
			bf = n.BgSelFrame
		} else if n.Focused && n.BgImgID == 701 && n.BgFrame == 42 {
			bf = 48 // official golden slot highlight
		}
		bx, by := float64(x), float64(y)
		anc := 20
		if n.BgAnchor == 3 {
			bx += float64(w) / 2
			by += float64(h) / 2
			anc = 3
		}
		lu.Atlas.DrawFrame(screen, n.BgImgID, bf, bx, by, assets.TransNone, anc)
	}

	// 4. Icon image (opcode 15 or dynamically bound common/1.png item icon + official common/ic0..ic5 rarity backdrop!)
	if n.IconImgID > 0 && n.IconFrame >= 0 {
		if n.IconGrade >= 0 && n.IconGrade <= 5 {
			lu.Atlas.DrawBackIcon(screen, n.IconGrade, float64(x)+float64(w)/2, float64(y)+float64(h)/2)
		}
		ix, iy := float64(x), float64(y)
		anc := 20
		if n.IconAnchor == 3 {
			ix += float64(w) / 2
			iy += float64(h) / 2
			anc = 3
		} else if n.Type == assets.WidgetGIcon && n.IconImgID == 1 && w >= 36 && h >= 36 {
			// Center 32x32 common/1.png item icon cleanly inside 40x40 701[42] slot
			ix += float64(w-32) / 2
			iy += float64(h-32) / 2
		}
		lu.Atlas.DrawFrame(screen, n.IconImgID, n.IconFrame, ix, iy, assets.TranslateTransform(int8(n.IconTrans)), anc)
		// Official GIcon.drawSet (GIcon.java:35-45): 1px colored set border when 2+ set pieces equipped
		if n.IconSetColor > 0 && w > 8 && h > 8 {
			if sc, ok := javaColorToRGBA(n.IconSetColor); ok {
				vector.StrokeRect(screen, float32(x+3), float32(y+3), float32(w-7), float32(h-7), 1, sc, false)
			}
		}
	}

	// 4b. Official GIcon star/gem badges in 查询 mode (GIcon.java:184-199: common/28.png starSet + 1002 digits)
	if (n.IconStar > 0 || n.IconGem > 0) && w > 12 && h > 12 {
		sx := float64(x + w - 12)
		sy := float64(y + h - 13)
		gemShift := 0.0
		if n.IconStar > 0 {
			lu.Atlas.DrawFrame(screen, 28, 1, sx, sy, assets.TransNone, 3)
			lu.Atlas.DrawPixelDigits(screen, 1002, fmt.Sprintf("%d", n.IconStar), sx+2, sy)
			gemShift = 16
		}
		if n.IconGem > 0 {
			gx := sx - gemShift
			lu.Atlas.DrawFrame(screen, 28, 0, gx, sy, assets.TransNone, 3)
			lu.Atlas.DrawPixelDigits(screen, 1002, fmt.Sprintf("%d", n.IconGem), gx+2, sy)
		}
	}

	// 4c. Official GIcon dark mask (GIcon.java:200-208: item queued in stall/decompose/enchant or sold-out)
	if n.IconMask && w > 0 && h > 0 {
		vector.DrawFilledRect(screen, float32(x+1), float32(y+1), float32(max(1, w-2)), float32(max(1, h-2)), color.RGBA{0, 0, 0, 145}, false)
	}

	// 5. GGameIcon live animated SpritePlayer (player / pet / monster!)
	if n.Sprite != nil && w > 0 && h > 0 {
		sx := float64(x + w/2 + n.SpriteOffX)
		sy := float64(y + h - 8 + n.SpriteOffY)
		n.Sprite.Draw(screen, sx, sy, false)
	}

	// 6. GImageNumer or GIcon stack count badge
	if n.NumText != "" && w > 0 && h > 0 {
		setID := n.NumSetID
		if setID <= 0 {
			setID = 1002
		}
		if n.Type == assets.WidgetGImageNum {
			lu.Atlas.DrawPixelDigitsCentered(screen, setID, n.NumText, float64(x+w/2), float64(y+(h-8)/2))
		} else {
			// Bottom-right item stack count (matching base.apk.1.1 50/20/5!)
			GetFontBook().DrawBorder(screen, n.NumText, float64(x+w-len(n.NumText)*6-2), float64(y+h-11), 9, color.RGBA{255, 255, 255, 255}, color.RGBA{0, 0, 0, 255})
		}
	}

	// 7. Crisp HiDPI CJK text (GLabel / GPixelLabel / GTextArea / empty GIcon slot placeholder)
	showText := (n.Text != "" || n.ItemHdr != nil) && w > 0 && h > 0
	if n.Type == assets.WidgetGIcon && n.IconImgID > 0 && n.IconFrame >= 0 {
		showText = false // don't paint "武"/"骑" placeholder text on top of an equipped icon!
	}
	if showText {
		tc := n.TextColor
		if n.Focused && n.SelTextColor != -1 {
			tc = n.SelTextColor
		}
		fg, ok := javaColorToRGBA(tc)
		if !ok {
			fg = color.RGBA{255, 255, 255, 255}
		}
		bd := color.RGBA{0, 0, 0, 220}
		if bc, ok := javaColorToRGBA(n.TextBorderClr); ok {
			bd = bc
		}
		fb := GetFontBook()
		fs := 11
		if h <= 16 {
			fs = 9
		} else if h >= 26 && len([]rune(stripWorldColorTags(n.Text))) <= 6 {
			fs = 12
		}
		if n.Type == assets.WidgetGTextArea {
			bodyY := float64(y + 6)
			if hdr := n.ItemHdr; hdr != nil && lu.Atlas != nil {
				// Official 4.ui Item.getNameInfo() header strip: [Icon] [Name] x Qty [Coin] Price
				ix := float64(x + 7)
				iy := float64(y + 5)
				if hdr.Grade >= 0 {
					lu.Atlas.DrawBackIcon(screen, hdr.Grade, ix, iy)
				}
				if hdr.IconSet > 0 && hdr.IconFrame >= 0 {
					lu.Atlas.DrawFrame(screen, hdr.IconSet, hdr.IconFrame, ix+12, iy+12, assets.TransNone, 3)
				}
				nameClr := fg
				if c, ok := parseHexRGB(hdr.NameHex); ok {
					nameClr = c
				}
				tx := ix + 29
				ty := iy + 6
				fb.DrawBorder(screen, hdr.Name, tx, ty, 11, nameClr, color.RGBA{0, 0, 0, 230})
				nw, _ := fb.Measure(hdr.Name, 11)
				tx += nw + 5
				qty := hdr.Qty
				if qty <= 0 {
					qty = 1
				}
				qtyStr := fmt.Sprintf("x %d", qty)
				fb.DrawBorder(screen, qtyStr, tx, ty, 11, color.RGBA{235, 235, 235, 255}, color.RGBA{0, 0, 0, 220})
				qw, _ := fb.Measure(qtyStr, 11)
				tx += qw + 5
				if hdr.Price > 0 && tx+24 < float64(x+w-8) {
					lu.Atlas.DrawFrame(screen, 2, 2, tx+6, ty+5, assets.TransNone, 3)
					fb.DrawBorder(screen, fmt.Sprintf("%d", hdr.Price), tx+14, ty, 11, color.RGBA{235, 215, 160, 255}, color.RGBA{0, 0, 0, 220})
				}
				bodyY = float64(y + 33)
			}
			if n.Text != "" {
				if n.TextAnchor == 17 || n.TextAnchor == 3 || n.TextAnchor == 1 {
					fb.DrawRichCenteredLines(screen, n.Text, float64(x+w/2), bodyY-float64(n.ScrollY), fs, fg)
				} else {
					endY := fb.DrawRichWrappedClipped(screen, n.Text, float64(x+7), bodyY-float64(n.ScrollY), float64(max(24, w-18)), bodyY-2, float64(y+h-4), fs, fg)
					n.ContentH = int(endY - (bodyY - float64(n.ScrollY)) + (bodyY - float64(y)))
					if n.ContentH > h+2 {
						maxScr := n.ContentH - h
						if n.ScrollY > maxScr {
							n.ScrollY = maxScr
						}
						if n.ScrollY < 0 {
							n.ScrollY = 0
						}
						trackH := float32(h - 10)
						ratio := float32(h) / float32(n.ContentH)
						thumbH := max(float32(18), trackH*ratio)
						thumbY := float32(y+5) + (trackH-thumbH)*(float32(n.ScrollY)/float32(max(1, maxScr)))
						vector.DrawFilledRect(screen, float32(x+w-5), float32(y+5), 3, trackH, color.RGBA{24, 28, 42, 175}, false)
						vector.DrawFilledRect(screen, float32(x+w-5), thumbY, 3, thumbH, color.RGBA{235, 238, 245, 235}, false)
					}
				}
			}
		} else {
			if cOverride, ok := extractLeadingColorTag(n.Text); ok {
				fg = cOverride
			}
			cleanText := stripWorldColorTags(n.Text)
			ty := float64(y + (h-fs)/2 - 1)
			if n.TextAnchor == 3 || n.TextAnchor == 17 || n.TextAnchor == 1 || (n.TextAnchor&1) != 0 {
				fb.DrawCentered(screen, cleanText, float64(x+w/2), ty, fs, fg, bd)
			} else if (n.TextAnchor & 8) != 0 {
				tw, _ := fb.Measure(cleanText, fs)
				fb.DrawBorder(screen, cleanText, float64(x+w)-tw-3, ty, fs, fg, bd)
			} else {
				fb.DrawBorder(screen, cleanText, float64(x+4), ty, fs, fg, bd)
			}
		}
	}

	// 8. Children
	for _, c := range n.Children {
		lu.drawNode(screen, c)
	}

	// 9. Official scrollbar indicator when a vertical list overflows
	if n.LayoutData[0] == 2 && n.ContentH > h+4 && h > 24 && w > 24 {
		trackH := float32(h - 8)
		ratio := float32(h) / float32(n.ContentH)
		thumbH := max(float32(16), trackH*ratio)
		maxScr := float32(max(1, n.ContentH-h))
		thumbY := float32(y+4) + (trackH-thumbH)*(float32(n.ScrollY)/maxScr)
		vector.DrawFilledRect(screen, float32(x+w-5), float32(y+4), 3, trackH, color.RGBA{22, 26, 40, 180}, false)
		vector.DrawFilledRect(screen, float32(x+w-5), thumbY, 3, thumbH, color.RGBA{222, 186, 98, 235}, false)
	}
}

// ScrollAt scrolls the deepest scrollable vertical list or GTextArea under (x, y) by deltaY pixels.
func (lu *LiveUI) ScrollAt(x, y, deltaY int) bool {
	if lu == nil || lu.Root == nil || deltaY == 0 {
		return false
	}
	var walk func(*UINode) bool
	walk = func(n *UINode) bool {
		if n == nil || !n.Visible {
			return false
		}
		for i := len(n.Children) - 1; i >= 0; i-- {
			if walk(n.Children[i]) {
				return true
			}
		}
		w, h := int(n.VmData[4]), int(n.VmData[5])
		if (n.LayoutData[0] == 2 || n.Type == assets.WidgetGTextArea) && n.ContentH > h+2 && x >= n.AbsX && x < n.AbsX+w && y >= n.AbsY && y < n.AbsY+h {
			n.ScrollY += deltaY
			if n.ScrollY < 0 {
				n.ScrollY = 0
			}
			if maxScr := n.ContentH - h; n.ScrollY > maxScr {
				n.ScrollY = maxScr
			}
			if n.LayoutData[0] == 2 {
				lu.Layout()
			}
			return true
		}
		return false
	}
	return walk(lu.Root)
}

// CenterOnScreen centers an auto-sized modal (14.ui / 15.ui / 16.ui / 46.ui) cleanly inside 320x480.
func (lu *LiveUI) CenterOnScreen() {
	if lu == nil || lu.Root == nil {
		return
	}
	lu.Layout()
	w, h := int(lu.Root.VmData[4]), int(lu.Root.VmData[5])
	if w > 0 && w < lu.ScreenW {
		lu.Root.VmData[2] = int32((lu.ScreenW - w) / 2)
	}
	if h > 0 && h < lu.ScreenH {
		lu.Root.VmData[3] = int32((lu.ScreenH - h) / 2)
	}
	lu.Layout()
}

func extractLeadingColorTag(s string) (color.RGBA, bool) {
	if len(s) >= 8 && s[0] == '/' && s[1] == 'c' {
		if c, ok := parseHexRGB(s[2:8]); ok {
			return c, true
		}
	}
	return color.RGBA{}, false
}

func parseHexRGB(h string) (color.RGBA, bool) {
	if len(h) != 6 {
		return color.RGBA{}, false
	}
	var v uint32
	for i := 0; i < 6; i++ {
		ch := h[i]
		var d uint32
		switch {
		case ch >= '0' && ch <= '9':
			d = uint32(ch - '0')
		case ch >= 'a' && ch <= 'f':
			d = uint32(ch - 'a' + 10)
		case ch >= 'A' && ch <= 'F':
			d = uint32(ch - 'A' + 10)
		default:
			return color.RGBA{}, false
		}
		v = (v << 4) | d
	}
	return color.RGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 255}, true
}

func stripWorldColorTags(s string) string {
	if !strings.Contains(s, "/") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] == '/' && i+1 < len(s) {
			if s[i+1] == 'c' && i+8 <= len(s) {
				i += 8
				continue
			}
			if s[i+1] == 'p' {
				i += 2
				continue
			}
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

func (lu *LiveUI) drawFrameBox(screen *ebiten.Image, x, y, w, h int, colorTable, shadeTable, fragTable []int32, cornerSetID, topFrame, botFrame int) {
	if len(colorTable) == 0 || w <= 0 || h <= 0 {
		return
	}
	ix, iy, iw, ih := x, y, w, h
	hasImgBorder := false
	for i := 1; i < len(colorTable); i++ {
		cv := colorTable[i]
		if cv < 0 {
			ix += 2
			iy += 2
			iw -= 4
			ih -= 4
			hasImgBorder = true
			break
		}
		if c, ok := javaColorToRGBA(cv); ok && iw > 0 && ih > 0 {
			vector.DrawFilledRect(screen, float32(ix), float32(iy), float32(iw), float32(ih), c, false)
		}
		ix++
		iy++
		iw -= 2
		ih -= 2
	}
	if colorTable[0] != -1 && iw > 0 && ih > 0 {
		if c, ok := javaColorToRGBA(colorTable[0]); ok {
			vector.DrawFilledRect(screen, float32(ix), float32(iy), float32(iw), float32(ih), c, false)
		}
	}
	if len(shadeTable) >= 2 && colorTable[0] != -1 && iw > 0 && ih > 0 {
		if sc, ok := javaColorToRGBA(shadeTable[0]); ok {
			sc.A = 60
			vector.DrawFilledRect(screen, float32(ix), float32(iy), float32(iw), float32(max(1, ih/3)), sc, false)
		}
	}
	nextFrag := 0
	if len(fragTable) >= 6 && fragTable[5] < 0 {
		ox, oy := int(fragTable[2]), int(fragTable[3])
		lu.drawTiled(screen, ix+ox, iy+oy, max(0, iw-ox), max(0, ih-oy), int(fragTable[0]), int(fragTable[1]))
		nextFrag = 6
	}
	if cornerSetID > 0 {
		lu.drawCorners(screen, ix, iy, iw, ih, cornerSetID, topFrame, botFrame)
	}
	if hasImgBorder && len(colorTable) >= 5 {
		imgSetID := int(-colorTable[1])
		tc, ls, tb := int(colorTable[2]), int(colorTable[3]), int(colorTable[4])
		bc, rs, bb := tc, ls, tb
		if len(colorTable) >= 8 {
			bc, rs, bb = int(colorTable[5]), int(colorTable[6]), int(colorTable[7])
		}
		lu.drawImageBox(screen, x, y, w, h, imgSetID, tc, ls, tb, bc, rs, bb)
	}
	for i := nextFrag; i+5 < len(fragTable); i += 6 {
		imgID := int(fragTable[i])
		frIdx := int(fragTable[i+1])
		ox := int(fragTable[i+2])
		oy := int(fragTable[i+3])
		tr := assets.TranslateTransform(int8(fragTable[i+4]))
		anc := int(fragTable[i+5])
		if anc < 0 {
			lu.drawTiled(screen, ix+ox, iy+oy, max(0, iw-ox), max(0, ih-oy), imgID, frIdx)
		} else {
			if anc == 0 {
				anc = 20
			}
			lu.Atlas.DrawFrame(screen, imgID, frIdx, float64(x+ox), float64(y+oy), tr, anc)
		}
	}
}

func (lu *LiveUI) drawTiled(screen *ebiten.Image, x, y, w, h, setID, frameIdx int) {
	s := lu.Atlas.get(setID)
	if s == nil || s.img == nil || frameIdx < 0 || frameIdx >= len(s.frames) || w <= 0 || h <= 0 {
		return
	}
	fr := s.frames[frameIdx]
	fw, fh := int(fr.W), int(fr.H)
	if fw <= 0 || fh <= 0 {
		return
	}
	for py := y; py < y+h; py += fh {
		dh := min(fh, y+h-py)
		for px := x; px < x+w; px += fw {
			dw := min(fw, x+w-px)
			DrawTransformedRegion(screen, s.img, int(fr.X), int(fr.Y), dw, dh, assets.TransNone, float64(px), float64(py), 20)
		}
	}
}

func (lu *LiveUI) drawCorners(screen *ebiten.Image, x, y, w, h, setID, topFrame, botFrame int) {
	s := lu.Atlas.get(setID)
	if s == nil || s.img == nil {
		return
	}
	if topFrame >= 0 && topFrame < len(s.frames) {
		fr := s.frames[topFrame]
		DrawTransformedRegion(screen, s.img, int(fr.X), int(fr.Y), int(fr.W), int(fr.H), assets.TransNone, float64(x), float64(y), 20)
		DrawTransformedRegion(screen, s.img, int(fr.X), int(fr.Y), int(fr.W), int(fr.H), assets.TransMirror, float64(x+w-int(fr.W)), float64(y), 20)
	}
	if botFrame >= 0 && botFrame < len(s.frames) {
		fr := s.frames[botFrame]
		DrawTransformedRegion(screen, s.img, int(fr.X), int(fr.Y), int(fr.W), int(fr.H), assets.TransMirrorRot180, float64(x), float64(y+h-int(fr.H)), 20)
		DrawTransformedRegion(screen, s.img, int(fr.X), int(fr.Y), int(fr.W), int(fr.H), assets.TransRot180, float64(x+w-int(fr.W)), float64(y+h-int(fr.H)), 20)
	}
}

func (lu *LiveUI) drawImageBox(screen *ebiten.Image, x, y, w, h, setID, tc, ls, tb, bc, rs, bb int) {
	s := lu.Atlas.get(setID)
	if s == nil || s.img == nil || w <= 0 || h <= 0 {
		return
	}
	if tb >= 0 && tb < len(s.frames) {
		fr := s.frames[tb]
		if fr.W > 0 {
			for px := x; px < x+w; px += int(fr.W) {
				dw := min(int(fr.W), x+w-px)
				DrawTransformedRegion(screen, s.img, int(fr.X), int(fr.Y), dw, int(fr.H), assets.TransNone, float64(px), float64(y), 20)
			}
		}
	}
	if bb >= 0 && bb < len(s.frames) {
		fr := s.frames[bb]
		if fr.W > 0 {
			for px := x; px < x+w; px += int(fr.W) {
				dw := min(int(fr.W), x+w-px)
				DrawTransformedRegion(screen, s.img, int(fr.X), int(fr.Y), dw, int(fr.H), assets.TransMirrorRot180, float64(px), float64(y+h-int(fr.H)), 20)
			}
		}
	}
	if ls >= 0 && ls < len(s.frames) {
		fr := s.frames[ls]
		if fr.H > 0 {
			for py := y; py < y+h; py += int(fr.H) {
				dh := min(int(fr.H), y+h-py)
				DrawTransformedRegion(screen, s.img, int(fr.X), int(fr.Y), int(fr.W), dh, assets.TransNone, float64(x), float64(py), 20)
			}
		}
	}
	if rs >= 0 && rs < len(s.frames) {
		fr := s.frames[rs]
		if fr.H > 0 {
			for py := y; py < y+h; py += int(fr.H) {
				dh := min(int(fr.H), y+h-py)
				DrawTransformedRegion(screen, s.img, int(fr.X), int(fr.Y), int(fr.W), dh, assets.TransMirror, float64(x+w-int(fr.W)), float64(py), 20)
			}
		}
	}
	lu.drawCorners(screen, x, y, w, h, setID, tc, bc)
}
