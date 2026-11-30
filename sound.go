package main

// Звуки синтезируются при старте: хруст снега, звон льда, хлопок салюта.

import (
	"math"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2/audio"
)

const (
	sndCrunch = iota
	sndTinkle
	sndBoom
)

const sampleRate = 44100

var (
	actx     *audio.Context
	sounds   [3][][]byte
	lastPlay [3]time.Time
)

// Вызывать только из игрового потока.
func play(kind int, vol float64) {
	if vol < 0.02 || !cfg.Load().Sound {
		return
	}
	if actx == nil {
		actx = audio.NewContext(sampleRate)
		for k := 0; k < 3; k++ {
			sounds[sndCrunch] = append(sounds[sndCrunch], genCrunch())
			sounds[sndTinkle] = append(sounds[sndTinkle], genTinkle())
			sounds[sndBoom] = append(sounds[sndBoom], genBoom())
		}
	}
	now := time.Now()
	if now.Sub(lastPlay[kind]) < 70*time.Millisecond {
		return
	}
	lastPlay[kind] = now
	v := sounds[kind]
	p := actx.NewPlayerFromBytes(v[rand.Intn(len(v))])
	p.SetVolume(min(vol, 1))
	p.Play()
}

// 16 бит, стерео.
func pcm(dur float64, f func(t float64) float64) []byte {
	n := int(dur * sampleRate)
	b := make([]byte, n*4)
	for i := 0; i < n; i++ {
		v := max(-1, min(1, f(float64(i)/sampleRate)))
		s := int16(v * 32767)
		b[4*i], b[4*i+1] = byte(s), byte(s>>8)
		b[4*i+2], b[4*i+3] = byte(s), byte(s>>8)
	}
	return b
}

func genCrunch() []byte {
	lp := 0.0
	k := 0.25 + rand.Float64()*0.2
	return pcm(0.16, func(t float64) float64 {
		x := rand.Float64()*2 - 1
		if rand.Float64() < 0.015 { // отдельные «щелчки» кристаллов
			x *= 5
		}
		lp += (x - lp) * k
		return lp * math.Exp(-t*25) * (1 - math.Exp(-t*500)) * 0.7
	})
}

func genTinkle() []byte {
	f := 2600 + rand.Float64()*1400
	return pcm(0.4, func(t float64) float64 {
		w := 2 * math.Pi * f * t
		return math.Exp(-t*12) * (0.5*math.Sin(w) +
			0.3*math.Sin(w*2.76)*math.Exp(-t*20) +
			0.2*math.Sin(w*5.4)*math.Exp(-t*35)) * 0.45
	})
}

func genBoom() []byte {
	lp, lp2 := 0.0, 0.0
	return pcm(1.0, func(t float64) float64 {
		x := rand.Float64()*2 - 1
		lp += (x - lp) * 0.08
		lp2 += (lp - lp2) * 0.08
		e := math.Exp(-t*4.5) * (1 - math.Exp(-t*300))
		return (lp2*4 + 0.4*math.Sin(2*math.Pi*55*t)) * e * 0.8
	})
}
