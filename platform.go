package main

// Общее для всех платформ. Каждый файл platform_<os>.go реализует:
//
//	nativeLogical, multiMonitor        — константы
//	enumWindows() []sysWin             — окна сверху вниз по z-порядку, кроме нашего
//	overlayFound() bool                — нашли ли своё окно
//	setupOverlay(r rect, first, ok)    — убрать из панели задач/Dock, растянуть на r
//	showOverlay(on bool)
//	monitors() []rect
//	cursorPos() (x, y int32)
//	foreground() uintptr               — активное окно
//	idleSeconds(), cpuLoad() float32
//	fullscreenBusy() bool              — игра, видео на весь экран, презентация
//	autostartEnabled() bool, setAutostart(bool)
//	showAbout(), openInEditor(path)
//	platformTray(onReady), platformFirstUpdate()

const (
	aboutText  = "Snow — снегопад на рабочем столе\n\nАвтор: Михаил Малышев\nTelegram: @tsingular"
	channelURL = "https://t.me/tsingular"
)

// Прямоугольник в системных координатах: пиксели на Windows и Linux, точки на macOS.
type rect struct{ L, T, R, B int32 }

type sysWin struct {
	h    uintptr // идентификатор окна
	r    rect
	tray bool // панель задач / док-панель
}

func sameRects(a, b []rect) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func covers(w, m rect) bool { return w.L <= m.L && w.T <= m.T && w.R >= m.R && w.B >= m.B }
