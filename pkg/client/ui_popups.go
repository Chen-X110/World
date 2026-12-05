package client

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"worldol-native/pkg/client/renderer"
	"worldol-native/pkg/server"
)

// popupModal represents one official secondary modal on top of the active screen
// (4.ui EquipPop item detail + 3-col blue button grid, 16.ui ChoiceMenu, 15.ui AreaMessageWin, 14.ui TwiceSure).
type popupModal struct {
	ui      *renderer.LiveUI
	actions []func()
	onYes   func()
	onNo    func()
}

// pushItemPopup opens official 4.ui combined Item Detail + 3-column blue action button grid
// (1:1 with UIAction.createPlayerEquipPopMenu + UIHandler.updateDataToEquipPopUI, base.apk.1.1).
func (w *WorldScene) pushItemPopup(title string, it server.BagItem, def *server.ItemDef, richBody string, btnLabels []string, actions []func(), compareSpr *renderer.SpritePlayer) {
	lu := w.loadOfficialUI(4, false)
	if lu == nil {
		return
	}
	if title == "" {
		title = "温馨提示"
	}
	lu.SetText(10, title)
	// Hide floors-chest icon unless applicable (UIHandler.java:11285)
	if chestIc := lu.Find(11); chestIc != nil {
		chestIc.Visible = false
	}
	// Populate official item header row + scrollable rich body in GTextArea ev=2
	grade := it.Grade
	price := it.Price
	if def != nil {
		grade = def.Grade
		if price <= 0 {
			price = def.Price
		}
	}
	icFrame := it.IconIdx
	if icFrame <= 0 {
		icFrame = server.DefaultIconForItem(it)
	}
	if ta := lu.Find(2); ta != nil {
		ta.ItemHdr = &renderer.UIItemHeader{
			IconSet:   1,
			IconFrame: icFrame,
			Grade:     grade,
			Name:      it.Name,
			NameHex:   server.GradeColorHex(grade),
			Qty:       it.Count,
			Price:     price,
		}
		ta.Text = richBody
		ta.ScrollY = 0
		if compareSpr != nil {
			ta.VmData[5] = 158
		} else {
			ta.VmData[5] = 212
		}
	}
	// Optional equip-compare paper-doll panel (4.ui lib[1] ev=7, UIHandler.java:11241-11274)
	if compareSpr != nil && lu.Root != nil {
		if cmpPanel := lu.CloneLib(1); cmpPanel != nil {
			if gi := renderer.FindNodeByEvent(cmpPanel, 9); gi != nil {
				gi.Sprite = compareSpr
				gi.SpriteOffY = 6
			}
			// Insert between title bar (index 0) and GTextArea (index 1)
			kids := lu.Root.Children
			if len(kids) >= 2 {
				newKids := make([]*renderer.UINode, 0, len(kids)+1)
				newKids = append(newKids, kids[0], cmpPanel)
				newKids = append(newKids, kids[1:]...)
				lu.Root.Children = newKids
			}
		}
	}
	// Populate 3-column blue action button grid inside GWindow ev=4 (UIAction.java:3370-3407)
	rows := 0
	if win := lu.Find(4); win != nil {
		maxBtns := len(btnLabels)
		if maxBtns > len(win.Children) {
			maxBtns = len(win.Children)
		}
		active := make([]*renderer.UINode, 0, maxBtns)
		for i := 0; i < maxBtns; i++ {
			btn := win.Children[i]
			btn.Visible = true
			btn.Text = btnLabels[i]
			btn.Tag = "popup_choice"
			btn.TagIdx = i
			btn.Clickable = true
			active = append(active, btn)
		}
		win.Children = active
		if len(active) > 0 {
			rows = (len(active) + 2) / 3
		}
		winH := rows*34 + 14
		win.VmData[4] = 260
		win.VmData[5] = int32(winH)
		win.VmData[13], win.VmData[15] = 260, int32(winH)
		win.VmData[12], win.VmData[14] = 260, int32(winH)
	}
	if lu.Root != nil {
		totalH := 25 + 212 + rows*34 + 22
		if compareSpr != nil {
			totalH = 25 + 78 + 158 + rows*34 + 22
		}
		lu.Root.VmData[4] = 260
		lu.Root.VmData[5] = int32(totalH)
		lu.Root.VmData[12], lu.Root.VmData[13] = 260, 260
		lu.Root.VmData[14], lu.Root.VmData[15] = int32(totalH), int32(totalH)
	}
	lu.CenterOnScreen()
	w.popups = append(w.popups, &popupModal{ui: lu, actions: actions})
}

// pushChoiceMenu opens official 16.ui floating option list (1:1 with UIHandler.createChoiceMenu).
func (w *WorldScene) pushChoiceMenu(labels []string, actions []func()) {
	lu := w.loadOfficialUI(16, false)
	if lu == nil {
		return
	}
	if win := lu.Find(2); win != nil {
		win.Children = nil
		for i, lbl := range labels {
			row := lu.CloneLib(0)
			if row == nil {
				continue
			}
			row.Text = lbl
			row.Tag = "popup_choice"
			row.TagIdx = i
			row.Clickable = true
			win.Children = append(win.Children, row)
		}
		win.VmData[4] = 240
		win.VmData[5] = int32(len(labels)*44 + 20)
	}
	if lu.Root != nil {
		lu.Root.VmData[4] = 270
		lu.Root.VmData[5] = int32(len(labels)*44 + 50)
		lu.Root.VmData[8], lu.Root.VmData[9], lu.Root.VmData[10], lu.Root.VmData[11] = 15, 15, 15, 15
	}
	lu.CenterOnScreen()
	w.popups = append(w.popups, &popupModal{ui: lu, actions: actions})
}

// pushDetailWindow opens official 15.ui rich-color (/cRRGGBB.../p) info card + buttons
// (1:1 with UIHandler.createAreaMessageWin & WorldMap.doViewMapData).
func (w *WorldScene) pushDetailWindow(title, richBody string, btnLabels []string, actions []func()) {
	lu := w.loadOfficialUI(15, false)
	if lu == nil {
		return
	}
	if lu.Root != nil && len(lu.Root.Children) > 0 && title != "" {
		lu.Root.Children[0].Text = title
	}
	lu.SetText(1, richBody)
	if win := lu.Find(2); win != nil {
		win.Children = nil
		for i, lbl := range btnLabels {
			row := lu.CloneLib(0)
			if row == nil {
				continue
			}
			row.Text = lbl
			row.Tag = "popup_choice"
			row.TagIdx = i
			row.Clickable = true
			win.Children = append(win.Children, row)
		}
		win.VmData[4] = 255
		win.VmData[5] = int32(len(btnLabels)*44 + 24)
	}
	if lu.Root != nil {
		lu.Root.VmData[4] = 285
		lu.Root.VmData[5] = int32(256 + len(btnLabels)*44 + 34)
		lu.Root.VmData[8], lu.Root.VmData[9], lu.Root.VmData[10], lu.Root.VmData[11] = 10, 10, 10, 10
	}
	lu.CenterOnScreen()
	w.popups = append(w.popups, &popupModal{ui: lu, actions: actions})
}

// pushConfirmDialog opens official 14.ui confirmation dialog (1:1 with UIHandler.createTwiceSureUI).
func (w *WorldScene) pushConfirmDialog(title, richBody string, onYes func()) {
	lu := w.loadOfficialUI(14, false)
	if lu == nil {
		return
	}
	lu.SetText(4, title)
	if ta := lu.Find(1); ta != nil {
		ta.VmData[5] = 130
		ta.Text = richBody
	}
	if b2 := lu.Find(2); b2 != nil {
		b2.Tag = "popup_yes"
		b2.Clickable = true
	}
	if b3 := lu.Find(3); b3 != nil {
		b3.Tag = "popup_no"
		b3.Clickable = true
	}
	if lu.Root != nil {
		lu.Root.VmData[4] = 284
		lu.Root.VmData[5] = 216
		lu.Root.VmData[8], lu.Root.VmData[9], lu.Root.VmData[10], lu.Root.VmData[11] = 10, 10, 10, 10
	}
	lu.CenterOnScreen()
	w.popups = append(w.popups, &popupModal{ui: lu, onYes: onYes})
}

func (w *WorldScene) popPopup() {
	if len(w.popups) > 0 {
		w.popups = w.popups[:len(w.popups)-1]
	}
}

func (w *WorldScene) handleTopPopupTap(tx, ty int) bool {
	if len(w.popups) == 0 {
		return false
	}
	top := w.popups[len(w.popups)-1]
	hit := top.ui.HitTest(tx, ty)
	if hit == nil {
		// Tapping outside 4.ui or 16.ui dismisses cleanly (matching base.apk.1.1)
		if top.ui.ID == 16 || top.ui.ID == 4 {
			w.popPopup()
		}
		return true
	}
	if hit.VmData[19] == 998 || hit.Tag == "popup_no" {
		w.popPopup()
		if top.onNo != nil {
			top.onNo()
		}
		return true
	}
	if hit.Tag == "popup_yes" {
		w.popPopup()
		if top.onYes != nil {
			top.onYes()
		}
		return true
	}
	if hit.Tag == "popup_choice" {
		idx := hit.TagIdx
		w.popPopup()
		if idx >= 0 && idx < len(top.actions) && top.actions[idx] != nil {
			top.actions[idx]()
		}
		return true
	}
	return true
}

func (w *WorldScene) HasPopups() bool {
	return len(w.popups) > 0
}

func (w *WorldScene) DrawPopups(screen *ebiten.Image) {
	for _, p := range w.popups {
		vector.DrawFilledRect(screen, 0, 0, LogicalWidth, LogicalHeight, color.RGBA{0, 0, 0, 145}, false)
		p.ui.Draw(screen)
	}
}
