package client

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"

	"worldol-native/pkg/server"
)

func (w *WorldScene) buildPetProgression(ch *server.Character) {
	w.addProgressionTabs([]string{"伙伴", "属性", "装备", "技能"})
	switch w.overlayTab {
	case 0:
		for i, pet := range petPresets {
			w.addProgressionButton(20, 162+36*i, 280, pet.Name, func() {
				w.srv.SwitchPetSprite(pet.SprID, pet.Name)
				if current := w.srv.ActiveCharacter(); current != nil {
					w.petSpr = w.getSprite(current.PetSprID)
				}
				w.rebuildOverlayBtns()
			})
		}
		action := "出战"
		if ch.PetActive {
			action = "休息"
		}
		w.addProgressionButton(20, 324, 100, action, func() { w.srv.TogglePet(); w.rebuildOverlayBtns() })
		w.addProgressionButton(140, 324, 160, "喂养 · 500 铜币", w.srv.FeedPet)
	case 2:
		if ch.CurrentPetProgress().Accessory.ID > 0 {
			w.addProgressionButton(228, 132, 72, "卸下", func() { w.srv.UnequipPetAccessory(); w.rebuildOverlayBtns() })
		}
		items := petAccessoryChoices(ch)
		w.addProgressionPagination(len(items), petChoicesPerPage)
		for i, choice := range progressionPage(items, w.pageIdx, petChoicesPerPage) {
			w.addProgressionButton(230, 207+38*i, 70, "装备", func() {
				w.srv.EquipPetAccessory(choice.index, choice.item)
				w.rebuildOverlayBtns()
			})
		}
	case 3:
		skills := w.srv.Skills()
		w.addProgressionPagination(len(skills), skillsPerPage)
		for i, skill := range progressionPage(skills, w.pageIdx, skillsPerPage) {
			w.addProgressionButton(226, 153+76*i, 74, "训练", func() { w.srv.TrainPetSkill(skill.ID) })
		}
	}
}

const petChoicesPerPage = 6

type petAccessoryChoice struct {
	index int
	item  server.BagItem
}

func petAccessoryChoices(ch *server.Character) []petAccessoryChoice {
	var choices []petAccessoryChoice
	for i, item := range ch.Inventory {
		if item.Count > 0 && server.IsEquippableType(item.Type) {
			choices = append(choices, petAccessoryChoice{index: i, item: item})
		}
	}
	return choices
}

func (w *WorldScene) drawPetProgression(screen *ebiten.Image, ch *server.Character) {
	w.drawProgressionFrame(screen, "宠物养成")
	pet := ch.CurrentPetProgress()
	draw := func(text string, y int) { drawProgressionText(screen, text, 20, y, progressionText) }
	switch w.overlayTab {
	case 0:
		state := "休息中"
		if ch.PetActive {
			state = "出战中"
		}
		draw(fmt.Sprintf("%s · %d 级 · %s", ch.PetName, pet.Level, state), 132)
	case 1:
		stats := w.srv.Content().PetStats(pet)
		draw(fmt.Sprintf("%s · %d 级", ch.PetName, pet.Level), 132)
		draw(fmt.Sprintf("生命 %d", stats.Health), 176)
		draw(fmt.Sprintf("攻击 %d", stats.Attack), 216)
		draw(fmt.Sprintf("防御 %d", stats.Defense), 256)
	case 2:
		name := pet.Accessory.Name
		if pet.Accessory.ID <= 0 {
			name = "未装备"
		}
		draw("当前装备", 122)
		drawProgressionTextWithin(screen, name, 20, 151, 198, progressionText)
		draw("背包中可用装备", 183)
		items := petAccessoryChoices(ch)
		if len(items) == 0 {
			draw("暂无可用装备", 214)
		}
		for i, choice := range progressionPage(items, w.pageIdx, petChoicesPerPage) {
			drawProgressionTextWithin(screen, fmt.Sprintf("%s ×%d", choice.item.Name, choice.item.Count), 20, 214+38*i, 198, progressionText)
		}
	case 3:
		draw(fmt.Sprintf("%s · %d 级", ch.PetName, pet.Level), 130)
		skills := w.srv.Skills()
		if len(skills) == 0 {
			draw("当前没有可训练的技能", 168)
		}
		for i, skill := range progressionPage(skills, w.pageIdx, skillsPerPage) {
			y := 152 + 76*i
			rank := pet.SkillRanks[skill.ID]
			drawProgressionTextWithin(screen, fmt.Sprintf("%s  %d / %d", skill.Name, rank, skill.MaxRank), 20, y, 196, progressionText)
			if rank < skill.MaxRank {
				drawProgressionText(screen, fmt.Sprintf("下一级需要宠物 %d 级", skill.MinLevel+rank), 20, y+22, progressionMuted)
			}
		}
	}
}
