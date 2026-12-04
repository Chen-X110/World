package mods

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Wallet struct {
	Gold   int64 `json:"gold"`
	Silver int64 `json:"silver"`
	Coins  int64 `json:"coins"`
}

// Rules controls personal modding overrides without touching base/official data.
type Rules struct {
	ProfileName             string  `json:"profileName"`
	StarterWallet           Wallet  `json:"starterWallet"`
	LevelCap                int     `json:"levelCap"`
	ExpMultiplier           float64 `json:"expMultiplier"`
	DropMultiplier          float64 `json:"dropMultiplier"`
	ScrollOneLevel          bool    `json:"scrollOneLevel"`
	ExchangeUnlimitedStock  bool    `json:"exchangeUnlimitedStock"`
	UpgradeSuccessRateBonus float64 `json:"upgradeSuccessRateBonus"`
	ShowPerfOverlay         bool    `json:"showPerfOverlay"`
	GmHttpAddr              string  `json:"gmHttpAddr"`
}

func DefaultRules() Rules {
	return Rules{
		ProfileName:             "原汁原味官方版 · 默认配置",
		StarterWallet:           Wallet{Gold: 999999, Silver: 999999, Coins: 999999},
		LevelCap:                97,
		ExpMultiplier:           1.0,
		DropMultiplier:          1.0,
		ScrollOneLevel:          true,
		ExchangeUnlimitedStock:  true,
		UpgradeSuccessRateBonus: 0,
		ShowPerfOverlay:         true,
		GmHttpAddr:              "127.0.0.1:8079",
	}
}

func LoadRules(modsDir string) Rules {
	r := DefaultRules()
	if modsDir == "" {
		return r
	}
	raw, err := os.ReadFile(filepath.Join(modsDir, "rules.json"))
	if err != nil {
		return r
	}
	_ = json.Unmarshal(raw, &r)
	if r.LevelCap <= 0 {
		r.LevelCap = 97
	}
	if r.ExpMultiplier <= 0 {
		r.ExpMultiplier = 1.0
	}
	if r.DropMultiplier <= 0 {
		r.DropMultiplier = 1.0
	}
	return r
}
