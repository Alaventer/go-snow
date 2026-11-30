package main

// Настройки: %APPDATA%\Snow\settings.json на Windows,
// ~/Library/Application Support/Snow на macOS, ~/.config/Snow на Linux.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"
)

const (
	modeLight = iota
	modeSnow
	modeBlizzard
	modeWeather
)

type Settings struct {
	Intensity int    `json:"intensity"` // 0 лёгкий, 1 снегопад, 2 метель, 3 как за окном
	City      string `json:"city"`      // город для режима «как за окном»
	Paused    bool   `json:"paused"`
	AutoPause bool   `json:"autoPause"` // пауза в играх, видео на весь экран, презентациях
	Sound     bool   `json:"sound"`
	AllMon    bool   `json:"allMonitors"`
}

var cfg atomic.Pointer[Settings]

func cfgPath() string {
	d, err := os.UserConfigDir()
	if err != nil {
		d = "."
	}
	return filepath.Join(d, "Snow", "settings.json")
}

func loadSettings() {
	s := &Settings{Intensity: modeSnow, City: "Москва", AutoPause: true, AllMon: true}
	if b, err := os.ReadFile(cfgPath()); err == nil {
		json.Unmarshal(b, s)
	}
	cfg.Store(s)
}

func saveSettings(s *Settings) {
	p := cfgPath()
	os.MkdirAll(filepath.Dir(p), 0o755)
	b, _ := json.MarshalIndent(s, "", "  ")
	os.WriteFile(p, b, 0o644)
}

func updateSettings(f func(*Settings)) {
	s := *cfg.Load()
	f(&s)
	cfg.Store(&s)
	saveSettings(&s)
}

// Перечитывает файл, если его поменяли руками (например, сменили город).
func watchSettings() {
	var last time.Time
	if fi, err := os.Stat(cfgPath()); err == nil {
		last = fi.ModTime()
	}
	for {
		time.Sleep(2 * time.Second)
		if fi, err := os.Stat(cfgPath()); err == nil && fi.ModTime().After(last) {
			last = fi.ModTime()
			loadSettings()
			syncMenu()
		}
	}
}
