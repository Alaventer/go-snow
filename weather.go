package main

// Режим «как за окном»: снег и ветер из Open-Meteo (бесплатно, без ключа).

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"sync/atomic"
	"time"

	"fyne.io/systray"
)

type weather struct {
	Snow  float32 // снегопад, см за последний час
	Wind  float32 // горизонтальная составляющая ветра, м/с (+ вправо)
	Speed float32 // скорость ветра, м/с
	City  string
}

var (
	wx    atomic.Pointer[weather]
	httpc = &http.Client{Timeout: 10 * time.Second}
)

func getJSON(u string, v any) error {
	r, err := httpc.Get(u)
	if err != nil {
		return err
	}
	defer r.Body.Close()
	if r.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", r.StatusCode)
	}
	return json.NewDecoder(r.Body).Decode(v)
}

func fetchWeather(city string) (*weather, error) {
	var geo struct {
		Results []struct {
			Name                string
			Latitude, Longitude float64
		}
	}
	if err := getJSON("https://geocoding-api.open-meteo.com/v1/search?count=1&language=ru&name="+url.QueryEscape(city), &geo); err != nil {
		return nil, err
	}
	if len(geo.Results) == 0 {
		return nil, fmt.Errorf("город не найден: %s", city)
	}
	g := geo.Results[0]
	var f struct {
		Current struct {
			Snowfall float64 `json:"snowfall"`
			Wind     float64 `json:"wind_speed_10m"`
			Dir      float64 `json:"wind_direction_10m"`
		} `json:"current"`
	}
	u := fmt.Sprintf("https://api.open-meteo.com/v1/forecast?latitude=%.3f&longitude=%.3f"+
		"&current=snowfall,wind_speed_10m,wind_direction_10m&wind_speed_unit=ms", g.Latitude, g.Longitude)
	if err := getJSON(u, &f); err != nil {
		return nil, err
	}
	c := f.Current
	// направление — откуда дует; западный ветер (270°) несёт снег вправо
	return &weather{
		Snow:  float32(c.Snowfall),
		Wind:  float32(-math.Sin(c.Dir*math.Pi/180) * c.Wind),
		Speed: float32(c.Wind),
		City:  g.Name,
	}, nil
}

func weatherLoop() {
	var last time.Time
	var lastCity string
	for {
		s := cfg.Load()
		if s.Intensity == modeWeather && (s.City != lastCity || time.Since(last) > 15*time.Minute) {
			lastCity, last = s.City, time.Now()
			if w, err := fetchWeather(s.City); err == nil {
				wx.Store(w)
				systray.SetTooltip(fmt.Sprintf("Snow — %s: снег %.1f см/ч, ветер %.0f м/с", w.City, w.Snow, w.Speed))
			} else {
				last = time.Now().Add(-14 * time.Minute) // повторить через минуту
				systray.SetTooltip("Snow — погода недоступна: " + err.Error())
			}
		}
		if s.Intensity != modeWeather && lastCity != "" {
			lastCity = ""
			systray.SetTooltip(tipDefault)
		}
		time.Sleep(5 * time.Second)
	}
}
