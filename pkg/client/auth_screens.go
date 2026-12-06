package client

import (
	"fmt"
	"image/color"
	"math"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"worldol-native/pkg/assets"
	"worldol-native/pkg/client/renderer"
	"worldol-native/pkg/server"
)

// Official CreatPlayer.java:102-135 8-class presets for 300.ui (common/517 frames 0..7 & common/518..525).
var createClassPresets = []struct {
	Race      string
	Job       string
	Sex       int
	CommonImg int // 518..525 full-body artwork
	Desc      string
}{
	{"东方", "侠客", 0, 518, "东方侠客：身法轻灵，擅长剑术与近身连击，兼具闪避与高爆发物理输出，是东方阵营最具代表性的游侠职业。"},
	{"东方", "修真", 0, 519, "东方修真：精通五行法术与御气之道，擅长群体仙法伤害、控场与辅助增益，法力深厚。"},
	{"东方", "侠客", 1, 520, "东方女侠：剑气如虹，灵动迅捷，精通长剑与暗器连招，攻守兼备。"},
	{"东方", "修真", 1, 521, "东方女修真：通晓奇门遁甲与治愈真法，既可召唤雷火杀敌，亦可为队友疗伤护法。"},
	{"西方", "战士", 0, 522, "西方战士：重甲铁壁，力大无穷，擅长重剑与战斧劈砍，拥有极高的生命值与护甲防御。"},
	{"西方", "法师", 0, 523, "西方男法师：掌控元素奥秘与暗影魔力，擅长毁灭性远程魔法与法杖强攻。"},
	{"西方", "战士", 1, 524, "西方女战士：英姿飒爽的圣殿骑士，擅长枪盾突击与团队防御光环。"},
	{"西方", "法师", 1, 525, "西方女法师：天生魔导亲和，擅长冰火奥术爆发与诅咒削弱，输出惊人。"},
}

var loginServerNames = []string{"【电信一区】"}

// updateAuthModal handles taps on the separately composited account/auth popup layer.
func (a *App) updateAuthModal(tapped bool, tx, ty int) {
	if !tapped || a.authModal == nil {
		return
	}
	hit := a.authModal.HitTest(tx, ty)
	if hit == nil {
		return
	}
	switch hit.Tag {
	case "auth_confirm":
		if a.authConfirm != nil {
			a.authConfirm()
		}
	case "auth_cancel":
		a.authModal = nil
		a.authConfirm = nil
	}
}

// handleServerSelectTap handles taps on the official server-selection screen.
func (a *App) handleServerSelectTap(tx, ty int) {
	if a.serverSelectUI == nil {
		a.enterLogin()
		return
	}
	hit := a.serverSelectUI.HitTest(tx, ty)
	if hit == nil {
		return
	}
	switch hit.Tag {
	case "server_confirm", "server_ok":
		a.enterLogin()
	case "server_back":
		a.enterLogin()
	}
}

func (a *App) buildLoginUI() {
	lu, err := renderer.NewLiveUI(a.res, a.atlas, 217, LogicalWidth, LogicalHeight)
	if err != nil {
		return
	}
	// The base 217.ui encodes the viewport-relative bounds and both animated layers.
	a.loginSprites = nil
	for i, child := range lu.File.Root.Children {
		if child.Type != assets.WidgetGGameIcon {
			continue
		}
		for _, op := range child.Ops {
			if op.Op != 22 || len(op.Ints) != 1 {
				continue
			}
			if sprite, err := renderer.NewSpritePlayer(a.res, int(op.Ints[0])); err == nil {
				node := lu.Root.Children[i]
				node.Sprite = sprite
				node.SpriteOffX = int(node.VmData[17])
				// Restore GGameIcon's bottom origin after LiveUI's eight-pixel inset.
				node.SpriteOffY = int(node.VmData[18]) + 8
				a.loginSprites = append(a.loginSprites, sprite)
			}
		}
	}
	// UIHandler.createLoginMenuUI hides controls whose channel configuration is empty.
	lu.SetVisible(11279, false)
	lu.SetText(6, loginServerNames[a.loginServerIdx%len(loginServerNames)])
	for _, event := range []int32{5, 7, 10, 11, 12, 13, 11261, 11262, 998} {
		if node := lu.Find(event); node != nil {
			node.Clickable = true
		}
	}
	if agree := lu.Find(10); agree != nil {
		agree.Focused = a.loginAgreed
	}
	a.loginUI = lu
}

func (a *App) buildCharSelectUI() {
	lu, err := renderer.NewLiveUI(a.res, a.atlas, 216, LogicalWidth, 480)
	if err != nil {
		return
	}
	lu.OffsetY = (LogicalHeight - 480) / 2 // 44px exact official letterbox centering!

	// 1:1 with GameCanvas.doCharList (GameCanvas.java:720-735): hide phone/ID bind overlays & page arrows (<2 pages)
	lu.SetVisible(15, false)
	lu.SetVisible(16, false)
	lu.SetVisible(2, false)
	lu.SetVisible(24, false)

	chars := a.srv.ListCharacters()
	// 3 rotating slots: slot 0..2 mapped to [front-center, left, right]
	if a.selCharIdx < 0 || a.selCharIdx > 2 {
		a.selCharIdx = 0
	}
	slotOrder := [3]int{
		(a.selCharIdx + 2) % 3, // child 0: right pedestal (204, 87)
		(a.selCharIdx + 1) % 3, // child 1: left pedestal  (28, 87)
		a.selCharIdx,           // child 2: front-center   (116, 134)
	}
	if a.emptySlotSpr == nil {
		if img, err := a.loader.LoadPNG("common/300.png"); err == nil {
			a.emptySlotSpr = renderer.NewSimpleImageSprite(ebiten.NewImageFromImage(img))
		}
	}
	if a.selectFxSpr == nil {
		a.selectFxSpr, _ = renderer.NewSpritePlayer(a.res, 6002)
	}

	a.charSlotSprs = [3]*renderer.SpritePlayer{}
	var selChar *server.Character
	if a.selCharIdx >= 0 && a.selCharIdx < len(chars) {
		selChar = chars[a.selCharIdx]
	}

	// Populate GWindow ev=1 (3 circular stone pedestal GGameIcon slots)
	if win := lu.Find(1); win != nil {
		for ci := 0; ci < len(win.Children) && ci < 3; ci++ {
			gi := win.Children[ci]
			sIdx := slotOrder[ci]
			gi.Tag = "char_slot"
			gi.TagIdx = sIdx
			gi.Clickable = true
			if sIdx < len(chars) {
				ch := chars[sIdx]
				sp, _ := renderer.NewPaperDollSprite(a.res, buildPaperDollSpec(ch))
				if sp == nil {
					if ch.Sex == 1 {
						sp = a.previewFemale
					} else {
						sp = a.previewMale
					}
				}
				a.charSlotSprs[ci] = sp
				gi.Sprite = sp
				if ci == 2 {
					gi.SpriteOffY = -58 // center stone stage feet alignment
				} else {
					gi.SpriteOffY = -36 // back-left / back-right pedestal feet alignment
				}
			} else {
				gi.Sprite = a.emptySlotSpr
				if ci == 2 {
					gi.SpriteOffY = -52
				} else {
					gi.SpriteOffY = -28
				}
			}
		}
	}

	// Populate GWindow ev=23 child 2 with official SPR 6002 floating cyan diamond + sparkles!
	if fxWin := lu.Find(23); fxWin != nil {
		for ci, gi := range fxWin.Children {
			if ci == 2 && a.selectFxSpr != nil {
				gi.Sprite = a.selectFxSpr
				if selChar != nil {
					gi.SpriteOffY = -126
				} else {
					gi.SpriteOffY = -120
				}
			} else {
				gi.Sprite = nil
			}
		}
	}

	// Populate GTextArea ev=5 with exact ListPlayer.getPlayerListInfo (ListPlayer.java:1069-1084)
	if info := lu.Find(5); info != nil {
		info.TextAnchor = 17 // horizontally centered lines!
		info.TextColor = 0xD8DCE8
		if selChar != nil {
			sexStr := "男"
			if selChar.Sex == 1 {
				sexStr = "女"
			}
			mapName := a.srv.Content().MapDisplayName(selChar.MapID)
			info.Text = fmt.Sprintf("%s(%s) %d级\n%s %s\n地图:%s",
				selChar.Name, sexStr, selChar.Level, selChar.Race, selChar.Job, mapName)
		} else {
			info.Text = "空角色栏\n点击上方「创建角色」或「进入游戏」\n即可创建新角色进入世界"
		}
	}

	// Official brown-gold 进入游戏 (ev=3), red 删除角色 (ev=4), X close (ev=998)
	if bEnter := lu.Find(3); bEnter != nil {
		bEnter.Tag = "char_enter"
		bEnter.Clickable = true
	}
	if bDel := lu.Find(4); bDel != nil {
		bDel.Visible = (selChar != nil)
		bDel.Tag = "char_delete"
		bDel.Clickable = true
	}
	if bClose := lu.Find(998); bClose != nil {
		bClose.Tag = "char_close"
		bClose.Clickable = true
	}
	a.charSelectUI = lu
}

func (a *App) buildCharCreateUI() {
	lu, err := renderer.NewLiveUI(a.res, a.atlas, 300, LogicalWidth, 480)
	if err != nil {
		return
	}
	lu.OffsetY = (LogicalHeight - 480) / 2

	if a.createPresetIdx < 0 || a.createPresetIdx >= len(createClassPresets) {
		a.createPresetIdx = 0
	}
	p := createClassPresets[a.createPresetIdx]

	// Full-body class illustration (GIcon ev=30002 -> common/518..525 frame 0, CreatPlayer.java:109-135)
	if art := lu.Find(30002); art != nil {
		art.IconImgID = p.CommonImg
		art.IconFrame = 0
	}

	// 8 class portrait buttons (GWindow ev=30001 -> common/517 frames 0..7)
	if win := lu.Find(30001); win != nil {
		for i, btn := range win.Children {
			btn.Tag = "create_class"
			btn.TagIdx = i
			btn.Clickable = true
			btn.Focused = (i == a.createPresetIdx)
		}
	}

	// Live paper-doll preview (GGameIcon ev=1)
	tmpCh := &server.Character{
		Sex:  p.Sex,
		Race: p.Race,
		Job:  p.Job,
		SprID: func() int {
			if p.Sex == 1 {
				return 300
			}
			return 100
		}(),
	}
	a.createPreviewSpr, _ = renderer.NewPaperDollSprite(a.res, buildPaperDollSpec(tmpCh))
	if a.createPreviewSpr == nil {
		if p.Sex == 1 {
			a.createPreviewSpr = a.previewFemale
		} else {
			a.createPreviewSpr = a.previewMale
		}
	}
	if gi := lu.Find(1); gi != nil {
		gi.Sprite = a.createPreviewSpr
		gi.SpriteOffY = -4
	}

	// Style selector (ev=30003 left, ev=30004 right, ev=30005 label)
	if stLbl := lu.Find(30005); stLbl != nil {
		stLbl.Text = fmt.Sprintf("造型%d", a.createModelIdx%4+1)
		stLbl.Tag = "create_name"
		stLbl.Clickable = true
	}
	if bPrev := lu.Find(30003); bPrev != nil {
		bPrev.Tag = "create_style_prev"
		bPrev.Clickable = true
	}
	if bNext := lu.Find(30004); bNext != nil {
		bNext.Tag = "create_style_next"
		bNext.Clickable = true
	}

	// Job description + preset character name (GTextArea ev=7)
	name := presetNames[a.createNameIdx%len(presetNames)]
	if ta := lu.Find(7); ta != nil {
		ta.TextColor = 0xE2E8F5
		ta.Text = fmt.Sprintf("/cFFD860角色名：%s/p  /c7CE8FF(%s·%s)/p\n%s", name, p.Race, p.Job, p.Desc)
		ta.Tag = "create_name"
		ta.Clickable = true
	}

	// Confirm create button (ev=6) & X close (ev=998)
	if bOk := lu.Find(6); bOk != nil {
		bOk.Tag = "create_confirm"
		bOk.Clickable = true
	}
	if bClose := lu.Find(998); bClose != nil {
		bClose.Tag = "create_close"
		bClose.Clickable = true
	}
	a.charCreateUI = lu
}

func (a *App) handleLoginTap(tx, ty int) {
	if a.gmPanel {
		if tx >= 88 && tx <= 232 && ty >= 330 && ty <= 358 {
			a.gmPanel = false
		}
		return
	}
	// base.apk.1.1 GM pill: centre (26,104) r=15 on the login / char-select screens
	if (tx-26)*(tx-26)+(ty-104)*(ty-104) <= 15*15 {
		a.gmPanel = true
		return
	}
	if a.loginUI == nil {
		return
	}
	hit := a.loginUI.HitTest(tx, ty)
	if hit == nil {
		return
	}
	switch hit.Tag {
	case "login_server":
		a.loginServerIdx = (a.loginServerIdx + 1) % len(loginServerNames)
		a.buildLoginUI()
	case "login_agree":
		a.loginAgreed = !a.loginAgreed
		a.buildLoginUI()
	case "login_enter":
		if !a.loginAgreed {
			a.statusMsg = "请先勾选同意《许可及服务协议》及《隐私政策》"
			return
		}
		a.statusMsg = ""
		chars := a.srv.ListCharacters()
		if len(chars) == 0 {
			a.enterCharCreate()
		} else {
			a.enterCharSelect()
		}
	case "login_help":
		a.statusMsg = fmt.Sprintf("原生60FPS单机版 · %d张地图 · GM:%s", len(a.dbgMapIDs), a.gmURL)
	case "login_debug":
		a.enterDebug()
	case "login_exit":
		os.Exit(0)
	}
}

func (a *App) handleCharSelectTap(tx, ty int) {
	if a.gmPanel {
		if tx >= 88 && tx <= 232 && ty >= 330 && ty <= 358 {
			a.gmPanel = false
		}
		return
	}
	if (tx-26)*(tx-26)+(ty-104)*(ty-104) <= 15*15 {
		a.gmPanel = true
		return
	}
	if a.charSelectUI == nil {
		return
	}
	hit := a.charSelectUI.HitTest(tx, ty)
	if hit == nil {
		return
	}
	chars := a.srv.ListCharacters()
	switch hit.Tag {
	case "char_slot":
		sIdx := hit.TagIdx
		if sIdx >= len(chars) {
			// Empty slot -> open official 300.ui Create Character!
			a.enterCharCreate()
			return
		}
		if sIdx == a.selCharIdx {
			a.enterWorldWithChar(chars[sIdx].ID)
			return
		}
		a.selCharIdx = sIdx
		a.buildCharSelectUI()
	case "char_enter":
		if a.selCharIdx >= 0 && a.selCharIdx < len(chars) {
			a.enterWorldWithChar(chars[a.selCharIdx].ID)
		} else {
			a.enterCharCreate()
		}
	case "char_delete":
		if a.selCharIdx >= 0 && a.selCharIdx < len(chars) {
			a.srv.DeleteCharacter(chars[a.selCharIdx].ID)
			if a.selCharIdx > 0 {
				a.selCharIdx--
			}
			a.buildCharSelectUI()
		}
	case "char_close":
		a.enterLogin()
	}
}

func (a *App) handleCharCreateTap(tx, ty int) {
	if a.charCreateUI == nil {
		return
	}
	hit := a.charCreateUI.HitTest(tx, ty)
	if hit == nil {
		return
	}
	switch hit.Tag {
	case "create_class":
		a.createPresetIdx = hit.TagIdx
		a.buildCharCreateUI()
	case "create_style_prev":
		a.createModelIdx = (a.createModelIdx + 3) % 4
		a.createNameIdx = (a.createNameIdx + len(presetNames) - 1) % len(presetNames)
		a.buildCharCreateUI()
	case "create_style_next":
		a.createModelIdx = (a.createModelIdx + 1) % 4
		a.createNameIdx = (a.createNameIdx + 1) % len(presetNames)
		a.buildCharCreateUI()
	case "create_name":
		a.createNameIdx = (a.createNameIdx + 1) % len(presetNames)
		a.buildCharCreateUI()
	case "create_confirm":
		p := createClassPresets[a.createPresetIdx%len(createClassPresets)]
		name := presetNames[a.createNameIdx%len(presetNames)]
		ch, err := a.srv.CreateCharacter(name, p.Race, p.Job, p.Sex, 14)
		if err != nil {
			a.statusMsg = err.Error()
			return
		}
		a.enterWorldWithChar(ch.ID)
	case "create_close":
		if len(a.srv.ListCharacters()) > 0 {
			a.enterCharSelect()
		} else {
			a.enterLogin()
		}
	}
}

func (a *App) drawOfficialLoginScreen(screen *ebiten.Image) {
	// 1:1 with GameCanvas.paintMainMenu (GameCanvas.java:1091-1100): ti.png + 217.ui + v36.7 + ©2011 谷得游戏
	if a.loginBg != nil {
		b := a.loginBg.Bounds()
		scale := math.Max(float64(LogicalWidth)/float64(b.Dx()), float64(LogicalHeight)/float64(b.Dy()))
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate((float64(LogicalWidth)-float64(b.Dx())*scale)/2, (float64(LogicalHeight)-float64(b.Dy())*scale)/2)
		screen.DrawImage(a.loginBg, op)
	}
	if a.loginUI != nil {
		a.loginUI.Draw(screen)
	}
	fb := renderer.GetFontBook()
	// Exact GameCanvas.java:1098-1099 version & copyright
	tw, _ := fb.Measure("v36.7", 12)
	fb.DrawBorder(screen, "v36.7", float64(LogicalWidth)-tw-3, 4, 11, color.RGBA{255, 255, 255, 255}, color.RGBA{0, 0, 0, 230})
	fb.DrawCentered(screen, "©2011 谷得游戏", 159, 543, 15, color.RGBA{255, 255, 255, 255}, color.RGBA{0, 0, 0, 235})
	a.drawConnectNotice(screen, fb)
	a.drawGMPill(screen)
}

// drawConnectNotice reproduces the base.apk.1.1 connection band measured off a
// MuMu screenshot at logical (66,268) 186x32: cream fill, dark hairlines, black
// text starting 9px in, and the short progress underline under the middle.
func (a *App) drawConnectNotice(screen *ebiten.Image, fb *renderer.FontBook) {
	const bx, by, bw, bh = 66.0, 268.0, 186.0, 32.0
	vector.DrawFilledRect(screen, bx, by, bw, bh, color.RGBA{255, 231, 165, 255}, false)
	vector.DrawFilledRect(screen, bx, by, bw, 1.2, color.RGBA{126, 92, 42, 210}, false)
	vector.DrawFilledRect(screen, bx, by+bh-1.2, bw, 1.2, color.RGBA{126, 92, 42, 210}, false)
	msg := a.statusMsg
	if msg == "" {
		try := a.connectTry
		if try <= 0 {
			try = 2
		}
		msg = fmt.Sprintf("尝试连接%d,请耐心等候...", try)
	}
	fb.Draw(screen, msg, bx+13, by+6, 10, color.RGBA{36, 30, 22, 255})
	// thin progress underline, measured (130,295) 62x3 in base
	vector.DrawFilledRect(screen, 130, 294, 62, 2.5, color.RGBA{96, 70, 36, 235}, false)
}

func (a *App) drawOfficialCharSelectScreen(screen *ebiten.Image) {
	// Official base.apk.1.1 renders pure black letterbox bars with 216.ui centered at y=44
	screen.Fill(color.RGBA{0, 0, 0, 255})
	if a.charSelectUI != nil {
		a.charSelectUI.Draw(screen)
	}
	a.drawGMPill(screen)
}

// drawGMPill paints the base.apk.1.1 GM button (gold disc measured at centre
// 27.5,98.5 r=18) plus its small helper panel with the local WorldServer URL.
func (a *App) drawGMPill(screen *ebiten.Image) {
	fb := renderer.GetFontBook()
	vector.DrawFilledCircle(screen, 27.5, 98.5, 18, color.RGBA{222, 188, 108, 245}, false)
	vector.StrokeCircle(screen, 27.5, 98.5, 18, 1.4, color.RGBA{255, 246, 206, 255}, false)
	fb.DrawCentered(screen, "GM", 27.5, 92, 13, color.RGBA{74, 44, 14, 255}, color.RGBA{255, 246, 210, 120})
	if !a.gmPanel {
		return
	}
	a.atlas.DrawOfficialWindow(screen, 60, 200, 200, 160, "GM 面板")
	chars := a.srv.ListCharacters()
	fb.Draw(screen, fmt.Sprintf("角色: %d  地图: %d", len(chars), len(a.dbgMapIDs)), 76, 246, 11, color.RGBA{255, 236, 178, 255})
	fb.Draw(screen, "后台:", 76, 266, 11, color.RGBA{255, 236, 178, 255})
	if a.gmURL != "" {
		fb.Draw(screen, a.gmURL, 76, 282, 9, color.RGBA{150, 240, 255, 255})
	}
	a.atlas.DrawOfficialButton(screen, 88, 330, 144, 28, "关闭", 1)
}

func (a *App) drawOfficialCharCreateScreen(screen *ebiten.Image) {
	screen.Fill(color.RGBA{0, 0, 0, 255})
	if a.charCreateUI != nil {
		a.charCreateUI.Draw(screen)
	}
	if a.statusMsg != "" {
		renderer.GetFontBook().DrawCentered(screen, a.statusMsg, LogicalWidth/2, LogicalHeight-24, 11, color.RGBA{255, 110, 110, 255}, color.RGBA{0, 0, 0, 235})
	}
}
