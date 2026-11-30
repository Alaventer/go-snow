package main

// Настройки в %APPDATA%\Snow\settings.json и автозапуск через реестр.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	"golang.org/x/sys/windows/registry"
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
	d, err := os.UserConfigDir() // %APPDATA%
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

const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`

func autostartEnabled() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	_, _, err = k.GetStringValue("Snow")
	return err == nil
}

func setAutostart(on bool) {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	if on {
		if exe, err := os.Executable(); err == nil {
			k.SetStringValue("Snow", `"`+exe+`"`)
		}
	} else {
		k.DeleteValue("Snow")
	}
}
