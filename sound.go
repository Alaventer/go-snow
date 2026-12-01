package main

// Звуки синтезируются при старте:
//   sndSweep  — щётка по снегу (курсор смахивает сугроб);
//   sndCrunch — хруст снега под ногами (лавина, снеговик, комья);
//   sndTinkle — звон льда; sndBoom — взрыв;
//   sndShot   — дробовик; sndMeow — кот.
// Снежные звуки собраны из множества коротких «зёрен» шума,
// поэтому не звенят, как один длинный щелчок.

import (
	"math"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2/audio"
)

const (
	sndSweep = iota
	sndCrunch
	sndTinkle
	sndBoom
	sndShot
	sndMeow
	nSounds
)

const sampleRate = 44100

var (
	actx     *audio.Context
	sounds   [nSounds][][]byte
	lastPlay [nSounds]time.Time
)

// Вызывать только из игрового потока.
func play(kind int, vol float64) {
	if vol < 0.02 || !cfg.Load().Sound {
		return
	}
	if actx == nil {
		actx = audio.NewContext(sampleRate)
		gens := [nSounds]func() []byte{genSweep, genCrunch, genTinkle, genBoom, genShot, genMeow}
		for k, gen := range gens {
			for v := 0; v < 4; v++ { // несколько вариантов, чтобы не повторялось
				sounds[k] = append(sounds[k], gen())
			}
		}
	}
	now := time.Now()
	if now.Sub(lastPlay[kind]) < 90*time.Millisecond {
		return
	}
	lastPlay[kind] = now
	v := sounds[kind]
	p := actx.NewPlayerFromBytes(v[rand.Intn(len(v))])
	p.SetVolume(min(vol, 1))
	p.Play()
}

// 16 бит, стерео; левый и правый канал слегка различаются.
func pcm(dur float64, f func(t float64) (l, r float64)) []byte {
	n := int(dur * sampleRate)
	b := make([]byte, n*4)
	for i := 0; i < n; i++ {
		l, r := f(float64(i) / sampleRate)
		sl := int16(max(-1, min(1, l)) * 32767)
		sr := int16(max(-1, min(1, r)) * 32767)
		b[4*i], b[4*i+1] = byte(sl), byte(sl>>8)
		b[4*i+2], b[4*i+3] = byte(sr), byte(sr>>8)
	}
	return b
}

// Полосовой шум: убираем низ (никакого «бума») и самый резкий верх.
type band struct{ lo, hi, kLo, kHi float64 }

func (b *band) next(x float64) float64 {
	b.hi += (x - b.hi) * b.kHi
	b.lo += (b.hi - b.lo) * b.kLo
	return b.hi - b.lo
}

func noise() float64 { return rand.Float64()*2 - 1 }

// Щётка: мягкое нарастание, шорох из тысяч мелких ворсинок, затухание,
// звук к концу становится глуше.
func genSweep() []byte {
	dur := 0.28 + rand.Float64()*0.1
	bl := band{kLo: 0.06, kHi: 0.55}
	br := band{kLo: 0.06, kHi: 0.55}
	grain := 0.0
	return pcm(dur, func(t float64) (float64, float64) {
		p := t / dur
		env := math.Sin(math.Pi*math.Min(1, p*3.5)/2) * (1 - p) * (1 - p)
		if rand.Float64() < 0.004 { // ворсинки цепляют снег
			grain = 0.6 + rand.Float64()*0.6
		}
		grain *= 0.993
		bl.kHi, br.kHi = 0.55-0.3*p, 0.55-0.3*p
		m := 0.45 + grain
		return bl.next(noise()) * env * m * 0.9, br.next(noise()) * env * m * 0.9
	})
}

// Хруст снега под ногами: плотная серия коротких щелчков кристаллов,
// сначала часто, потом реже.
func genCrunch() []byte {
	dur := 0.3 + rand.Float64()*0.12
	bl := band{kLo: 0.04, kHi: 0.45}
	br := band{kLo: 0.04, kHi: 0.45}
	gl, gr := 0.0, 0.0
	return pcm(dur, func(t float64) (float64, float64) {
		p := t / dur
		density := math.Min(1, p*12) * math.Exp(-p*4)
		if rand.Float64() < density*0.012 {
			gl = 0.4 + rand.Float64()*0.8
		}
		if rand.Float64() < density*0.012 {
			gr = 0.4 + rand.Float64()*0.8
		}
		gl *= 0.965 // каждое зерно ~1 мс
		gr *= 0.965
		bed := density * 0.15 // тихая «подушка» шороха
		return bl.next(noise()) * (gl + bed), br.next(noise()) * (gr + bed)
	})
}

func genTinkle() []byte {
	f := 2600 + rand.Float64()*1400
	return pcm(0.4, func(t float64) (float64, float64) {
		w := 2 * math.Pi * f * t
		v := math.Exp(-t*12) * (0.5*math.Sin(w) +
			0.3*math.Sin(w*2.76)*math.Exp(-t*20) +
			0.2*math.Sin(w*5.4)*math.Exp(-t*35)) * 0.45
		return v, v
	})
}

func genBoom() []byte {
	lp, lp2 := 0.0, 0.0
	return pcm(1.0, func(t float64) (float64, float64) {
		lp += (noise() - lp) * 0.08
		lp2 += (lp - lp2) * 0.08
		e := math.Exp(-t*4.5) * (1 - math.Exp(-t*300))
		v := (lp2*4 + 0.4*math.Sin(2*math.Pi*55*t)) * e * 0.8
		return v, v
	})
}

// Дробовик: резкий хлопок с коротким «хвостом» эха.
func genShot() []byte {
	bl := band{kLo: 0.02, kHi: 0.6}
	lp := 0.0
	return pcm(0.45, func(t float64) (float64, float64) {
		x := noise()
		lp += (x - lp) * 0.05
		crack := bl.next(x) * math.Exp(-t*45)
		thump := lp * 6 * math.Exp(-t*14)
		echo := 0.0
		if t > 0.09 {
			echo = bl.next(noise()) * 0.25 * math.Exp(-(t-0.09)*25)
		}
		v := (crack + thump + echo) * (1 - math.Exp(-t*2000)) * 0.9
		return v, v
	})
}

// «Мяу»: гармоники голоса с плывущей высотой тона через две форманты,
// гласная переходит «и» → «а» → «у».
func genMeow() []byte {
	dur := 0.55 + rand.Float64()*0.2
	base := 480 + rand.Float64()*140
	phase := 0.0
	return pcm(dur, func(t float64) (float64, float64) {
		p := t / dur
		f0 := base * (0.9 + 0.6*math.Pow(math.Sin(math.Pi*p), 0.8) - 0.2*p)
		phase += 2 * math.Pi * f0 / sampleRate
		f1 := 650 + 550*math.Sin(math.Pi*p) // первая форманта открывается к «а»
		f2 := 2000 - 1100*p                 // вторая уходит вниз к «у»
		v := 0.0
		for k := 1; k <= 14; k++ {
			fk := float64(k) * f0
			a := math.Exp(-sq((fk-f1)/260)) + 0.6*math.Exp(-sq((fk-f2)/380)) + 0.12/float64(k)
			v += a * math.Sin(float64(k)*phase)
		}
		env := math.Min(1, t/0.05) * math.Min(1, (dur-t)/(dur*0.35))
		v *= env * 0.13
		return v, v
	})
}

func sq(x float64) float64 { return x * x }
