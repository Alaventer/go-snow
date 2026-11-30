package main

// Значок в трее и меню.

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"math"
	"runtime"
	"sync/atomic"

	"fyne.io/systray"
)

const tipDefault = "Snow — снегопад на рабочем столе"

var (
	quit  atomic.Bool
	fwReq atomic.Bool // запрос салюта из меню
	menu  struct {
		modes                               [4]*systray.MenuItem
		pause, auto, sound, allMon, autorun *systray.MenuItem
	}
)

func runTray() {
	go func() {
		runtime.LockOSThread() // у трея свой поток с очередью сообщений
		systray.Run(onTrayReady, func() {})
	}()
}

func onClick(it *systray.MenuItem, f func()) {
	go func() {
		for range it.ClickedCh {
			f()
			syncMenu()
		}
	}()
}

func onTrayReady() {
	systray.SetIcon(snowIcon())
	systray.SetTooltip(tipDefault)

	mi := systray.AddMenuItem("Интенсивность", "")
	for k, name := range []string{"Лёгкий снег", "Снегопад", "Метель", "Как за окном (погода)"} {
		k := k
		it := mi.AddSubMenuItemCheckbox(name, "", false)
		menu.modes[k] = it
		onClick(it, func() { updateSettings(func(s *Settings) { s.Intensity = k }) })
	}
	menu.pause = systray.AddMenuItemCheckbox("Пауза", "", false)
	onClick(menu.pause, func() { updateSettings(func(s *Settings) { s.Paused = !s.Paused }) })
	menu.auto = systray.AddMenuItemCheckbox("Пауза в играх и презентациях", "", false)
	onClick(menu.auto, func() { updateSettings(func(s *Settings) { s.AutoPause = !s.AutoPause }) })
	menu.sound = systray.AddMenuItemCheckbox("Звук", "", false)
	onClick(menu.sound, func() { updateSettings(func(s *Settings) { s.Sound = !s.Sound }) })
	menu.allMon = systray.AddMenuItemCheckbox("На всех мониторах", "", false)
	onClick(menu.allMon, func() { updateSettings(func(s *Settings) { s.AllMon = !s.AllMon }) })
	menu.autorun = systray.AddMenuItemCheckbox("Запускать вместе с Windows", "", false)
	onClick(menu.autorun, func() { setAutostart(!autostartEnabled()) })

	systray.AddSeparator()
	onClick(systray.AddMenuItem("Салют!", "Новогодний фейерверк"), func() { fwReq.Store(true) })
	onClick(systray.AddMenuItem("Город для погоды…", "Открыть настройки в Блокноте"), func() {
		saveSettings(cfg.Load())
		openInNotepad(cfgPath())
	})
	systray.AddSeparator()
	onClick(systray.AddMenuItem("Об авторе", "Михаил Малышев, @tsingular"), func() { go showAbout() })
	exit := systray.AddMenuItem("Выход", "Закрыть Snow")
	go func() {
		<-exit.ClickedCh
		quit.Store(true)
		systray.Quit()
	}()

	syncMenu()
	go watchSettings()
	go weatherLoop()
}

func setCheck(it *systray.MenuItem, on bool) {
	if on {
		it.Check()
	} else {
		it.Uncheck()
	}
}

func syncMenu() {
	if menu.autorun == nil {
		return
	}
	s := cfg.Load()
	for k, it := range menu.modes {
		setCheck(it, s.Intensity == k)
	}
	setCheck(menu.pause, s.Paused)
	setCheck(menu.auto, s.AutoPause)
	setCheck(menu.sound, s.Sound)
	setCheck(menu.allMon, s.AllMon)
	setCheck(menu.autorun, autostartEnabled())
}

// Рисует снежинку 32×32 и упаковывает её в .ico (PNG внутри ICO).
func snowIcon() []byte {
	const n = 32
	segs := flakeSegs(0, 15.5, 15.5, 13.5)
	clamp := func(v float64) float64 { return math.Max(0, math.Min(1, v)) }

	img := image.NewNRGBA(image.Rect(0, 0, n, n))
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			d := 99.0
			for _, s := range segs {
				d = math.Min(d, segDist(float64(x)+0.5, float64(y)+0.5, s))
			}
			fa, oa := clamp(1.9-d), clamp(3.0-d) // заливка и тёмный контур
			a := fa + oa*(1-fa)
			if a <= 0 {
				continue
			}
			mix := func(f, o float64) uint8 { return uint8((f*fa + o*oa*(1-fa)) / a) }
			img.SetNRGBA(x, y, color.NRGBA{mix(215, 25), mix(240, 55), mix(255, 100), uint8(a * 255)})
		}
	}

	var p bytes.Buffer
	png.Encode(&p, img)
	var ico bytes.Buffer
	binary.Write(&ico, binary.LittleEndian, []uint16{0, 1, 1})                 // ICONDIR
	ico.Write([]byte{n, n, 0, 0})                                              // ширина, высота, палитра, резерв
	binary.Write(&ico, binary.LittleEndian, []uint16{1, 32})                   // planes, bpp
	binary.Write(&ico, binary.LittleEndian, []uint32{uint32(p.Len()), 6 + 16}) // размер, смещение
	ico.Write(p.Bytes())
	return ico.Bytes()
}
