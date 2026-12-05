package client

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/mp3"

	"worldol-native/pkg/assets"
)

type audioSettings struct {
	Background bool `json:"bgm_on"`
	Effects    bool `json:"sfx_on"`
}

type sceneAudio struct {
	loader      *assets.Loader
	settings    audioSettings
	settingsPath string
	context     *audio.Context
	background  *audio.Player
	track       string
	effects     map[string][]byte
	lastTap     time.Time
}

func newSceneAudio(loader *assets.Loader, saveDir string) *sceneAudio {
	s := &sceneAudio{
		loader: loader,
		settings: audioSettings{Background: true, Effects: true},
		settingsPath: filepath.Join(saveDir, "audio.json"),
		effects: make(map[string][]byte),
	}
	if raw, err := os.ReadFile(s.settingsPath); err == nil {
		settings := s.settings
		if json.Unmarshal(raw, &settings) == nil {
			s.settings = settings
		}
	}
	return s
}

func (s *sceneAudio) decode(name string) (*mp3.Stream, error) {
	raw, err := s.loader.ReadFile("music/" + name + ".mp3")
	if err != nil {
		return nil, err
	}
	if s.context == nil {
		s.context = audio.CurrentContext()
		if s.context == nil {
			s.context = audio.NewContext(44100)
		}
	}
	return mp3.DecodeWithSampleRate(s.context.SampleRate(), bytes.NewReader(raw))
}

func (s *sceneAudio) playTrack(name string) {
	if name == s.track {
		return
	}
	s.track = name
	if s.background != nil {
		_ = s.background.Close()
		s.background = nil
	}
	s.resumeTrack()
}

func (s *sceneAudio) resumeTrack() {
	if !s.settings.Background || s.track == "" {
		return
	}
	if s.background == nil {
		stream, err := s.decode(s.track)
		if err == nil {
			s.background, err = s.context.NewPlayer(audio.NewInfiniteLoop(stream, stream.Length()))
		}
		if err != nil {
			log.Printf("WorldOL background music %s: %v", s.track, err)
			return
		}
	}
	s.background.Play()
}

func (s *sceneAudio) playEffect(name string) {
	if !s.settings.Effects {
		return
	}
	pcm, cached := s.effects[name]
	if !cached {
		stream, err := s.decode(name)
		if err == nil {
			pcm, err = io.ReadAll(stream)
		}
		s.effects[name] = pcm
		if err != nil {
			log.Printf("WorldOL sound effect %s: %v", name, err)
			return
		}
	}
	if len(pcm) > 0 {
		s.context.NewPlayerFromBytes(pcm).Play()
	}
}

func (s *sceneAudio) toggleBackground() {
	s.settings.Background = !s.settings.Background
	if s.settings.Background {
		s.resumeTrack()
	} else if s.background != nil {
		s.background.Pause()
	}
	s.saveSettings()
}

func (s *sceneAudio) toggleEffects() {
	s.settings.Effects = !s.settings.Effects
	s.saveSettings()
}

func (s *sceneAudio) saveSettings() {
	dir := filepath.Dir(s.settingsPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		log.Printf("WorldOL audio settings: %v", err)
		return
	}
	tmp, err := os.CreateTemp(dir, "audio-*.json")
	if err != nil {
		log.Printf("WorldOL audio settings: %v", err)
		return
	}
	writeErr := json.NewEncoder(tmp).Encode(s.settings)
	closeErr := tmp.Close()
	if writeErr == nil && closeErr == nil {
		if err := os.Rename(tmp.Name(), s.settingsPath); err == nil {
			return
		} else {
			writeErr = err
		}
	}
	log.Printf("WorldOL audio settings: write=%v close=%v", writeErr, closeErr)
}

func (a *App) updateSceneAudio(tapped bool) {
	if a.audio == nil {
		return
	}
	switch a.screen {
	case screenStartup, screenLogin, screenCharSelect, screenCharCreate:
		a.audio.playTrack("main")
	case screenWorld:
		if a.world.battle != nil {
			a.audio.playTrack("att")
		} else {
			// Audio.onStage(20) uses city.mp3 in the supplied Android build.
			a.audio.playTrack("city")
		}
	}
	if tapped && time.Since(a.audio.lastTap) >= 80*time.Millisecond {
		a.audio.lastTap = time.Now()
		a.audio.playEffect("tap")
	}
}
