package client

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"worldol-native/pkg/client/renderer"
)

// popupModal represents one official secondary modal on top of the active screen
// (16.ui ChoiceMenu, 15.ui AreaMessageWin detail card, 14.ui TwiceSure confirm dialog).
type popupModal struct {
	ui      *renderer.LiveUI
	actions []func()
	onYes   func()
	onNo    func()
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
		// Tapping outside a 16.ui choice menu dismisses it cleanly
		if top.ui.ID == 16 {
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
