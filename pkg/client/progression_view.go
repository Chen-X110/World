package client

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"worldol-native/pkg/client/renderer"
	"worldol-native/pkg/server"
)

const skillsPerPage = 4

var (
	progressionText  = color.RGBA{237, 246, 247, 255}
	progressionMuted = color.RGBA{165, 196, 202, 255}
)

func (w *WorldScene) addProgressionButton(x, y, width int, label string, onTap func()) {
	w.overlayBtns = append(w.overlayBtns, uiRectBtn{x: x, y: y, w: width, h: 30, label: label, onTap: onTap})
}

func (w *WorldScene) addProgressionTabs(labels []string) {
	w.addProgressionButton(248, 24, 52, "关闭", w.closeOverlay)
	for i, label := range labels {
		w.addProgressionButton(20+72*i, 78, 64, label, func() {
			w.overlayTab = i
			w.pageIdx = 0
			w.rebuildOverlayBtns()
		})
		if w.overlayTab == i {
			w.overlayBtns[len(w.overlayBtns)-1].style = 1
		}
	}
}

func (w *WorldScene) buildCharacterProgression() {
	w.addProgressionTabs([]string{"概况", "属性", "技能", "社会"})
	switch w.overlayTab {
	case 1:
		for i, stat := range []string{"str", "con", "agi", "int"} {
			w.addProgressionButton(232, 152+40*i, 68, "加 1 点", func() { w.srv.AllocateAttr(stat) })
		}
	case 2:
		skills := w.srv.Skills()
		w.addProgressionPagination(len(skills), skillsPerPage)
		for i, skill := range progressionPage(skills, w.pageIdx, skillsPerPage) {
			w.addProgressionButton(226, 153+76*i, 74, "修习", func() { w.srv.UpgradeSkill(skill.ID) })
		}
	}
}

func (w *WorldScene) drawCharacterProgression(screen *ebiten.Image, ch *server.Character) {
	w.drawProgressionFrame(screen, "人物养成")
	draw := func(text string, y int) { drawProgressionText(screen, text, 20, y, progressionText) }
	switch w.overlayTab {
	case 0:
		draw(fmt.Sprintf("%s · %d 级 %s", ch.Name, ch.Level, ch.Job), 132)
		draw(fmt.Sprintf("生命 %d / %d", ch.HP, ch.MaxHP), 178)
		draw(fmt.Sprintf("法力 %d / %d", ch.MP, ch.MaxMP), 216)
		draw(fmt.Sprintf("经验 %d / %d", ch.Exp, ch.MaxExp), 254)
		draw(fmt.Sprintf("战力 %d", ch.CombatPower), 292)
		draw(fmt.Sprintf("当前穿戴 %d 件装备", len(ch.Equipped)), 330)
	case 1:
		draw(fmt.Sprintf("可分配属性点 %d", ch.AttrPts), 130)
		for i, stat := range []struct {
			name  string
			value int
		}{{"力量", ch.Str}, {"体质", ch.Con}, {"敏捷", ch.Agi}, {"智力", ch.Int}} {
			draw(fmt.Sprintf("%s  %d", stat.name, stat.value), 159+40*i)
		}
		draw(fmt.Sprintf("攻击 %d–%d", ch.AtkMin, ch.AtkMax), 338)
		draw(fmt.Sprintf("物防 %d   敏防 %d   法防 %d", ch.DefStr, ch.DefAgi, ch.DefMag), 376)
	case 2:
		draw(fmt.Sprintf("可用技能点 %d", ch.SkillPts), 130)
		skills := w.srv.Skills()
		if len(skills) == 0 {
			draw("当前没有可学习的技能", 168)
		}
		for i, skill := range progressionPage(skills, w.pageIdx, skillsPerPage) {
			y := 152 + 76*i
			drawProgressionTextWithin(screen, fmt.Sprintf("%s  %d / %d", skill.Name, ch.SkillRanks[skill.ID], skill.MaxRank), 20, y, 196, progressionText)
			requirement := fmt.Sprintf("人物 %d 级 · %d 技能点", skill.MinLevel, skill.PointCost)
			for _, prerequisite := range skills {
				if prerequisite.ID == skill.Prerequisite {
					requirement += " · 前置 " + prerequisite.Name
					break
				}
			}
			drawProgressionTextWithin(screen, requirement, 20, y+22, 196, progressionMuted)
			drawProgressionText(screen, skill.Description, 20, y+42, progressionMuted)
		}
	case 3:
		title := ch.ActiveTitle
		if title == "" {
			title = "未佩戴"
		}
		draw("当前称号  "+title, 132)
		draw("出身  "+ch.Race, 170)
	}
}

func progressionPage[T any](entries []T, page, pageSize int) []T {
	start := min(page*pageSize, len(entries))
	return entries[start:min(start+pageSize, len(entries))]
}

func (w *WorldScene) addProgressionPagination(count, pageSize int) {
	w.pageIdx = min(w.pageIdx, max(0, (count-1)/pageSize))
	if w.pageIdx > 0 {
		w.addProgressionButton(20, 465, 66, "上一页", func() {
			w.pageIdx--
			w.rebuildOverlayBtns()
		})
	}
	if (w.pageIdx+1)*pageSize < count {
		w.addProgressionButton(234, 465, 66, "下一页", func() {
			w.pageIdx++
			w.rebuildOverlayBtns()
		})
	}
}

func (w *WorldScene) drawProgressionFrame(screen *ebiten.Image, title string) {
	vector.DrawFilledRect(screen, 0, 0, LogicalWidth, LogicalHeight, color.RGBA{15, 28, 36, 255}, false)
	drawProgressionText(screen, title, 20, 32, progressionText)
	for _, b := range w.overlayBtns {
		fill := color.RGBA{35, 71, 79, 255}
		if b.style == 1 {
			fill = color.RGBA{38, 106, 102, 255}
		}
		vector.DrawFilledRect(screen, float32(b.x), float32(b.y), float32(b.w), float32(b.h), fill, false)
		renderer.GetFontBook().DrawCentered(screen, b.label, float64(b.x+b.w/2), float64(b.y+7), 12, progressionText, color.RGBA{})
	}
	if notice := w.srv.Notice(); notice != "" {
		drawProgressionText(screen, notice, 20, 523, progressionMuted)
	}
}

func drawProgressionText(screen *ebiten.Image, text string, x, y int, tint color.RGBA) {
	drawProgressionTextWithin(screen, text, x, y, LogicalWidth-x-20, tint)
}

func drawProgressionTextWithin(screen *ebiten.Image, text string, x, y, width int, tint color.RGBA) {
	const size = 12
	font := renderer.GetFontBook()
	text = strings.Join(strings.Fields(text), " ")
	if measured, _ := font.Measure(text, size); measured > float64(width) {
		runes := []rune(text)
		for n := len(runes) - 1; n >= 0; n-- {
			candidate := string(runes[:n]) + "…"
			if measured, _ := font.Measure(candidate, size); measured <= float64(width) {
				text = candidate
				break
			}
		}
	}
	font.Draw(screen, text, float64(x), float64(y), size, tint)
}
