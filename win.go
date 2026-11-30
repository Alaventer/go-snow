package main

// WinAPI: окна, мониторы, курсор, простой/нагрузка, полноэкранный режим,
// управление нашим окном, «Об авторе».

import (
	"os"
	"runtime"
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	dwmapi   = syscall.NewLazyDLL("dwmapi.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")

	pEnumWindows       = user32.NewProc("EnumWindows")
	pIsVisible         = user32.NewProc("IsWindowVisible")
	pIsIconic          = user32.NewProc("IsIconic")
	pGetPID            = user32.NewProc("GetWindowThreadProcessId")
	pGetClassName      = user32.NewProc("GetClassNameW")
	pGetTextLen        = user32.NewProc("GetWindowTextLengthW")
	pGetCursorPos      = user32.NewProc("GetCursorPos")
	pGetLongPtr        = user32.NewProc("GetWindowLongPtrW")
	pSetLongPtr        = user32.NewProc("SetWindowLongPtrW")
	pShowWindow        = user32.NewProc("ShowWindow")
	pSetWindowPos      = user32.NewProc("SetWindowPos")
	pMessageBox        = user32.NewProc("MessageBoxW")
	pGetForeground     = user32.NewProc("GetForegroundWindow")
	pMonitorFromWindow = user32.NewProc("MonitorFromWindow")
	pGetMonitorInfo    = user32.NewProc("GetMonitorInfoW")
	pEnumMonitors      = user32.NewProc("EnumDisplayMonitors")
	pGetLastInput      = user32.NewProc("GetLastInputInfo")
	pGetTickCount      = kernel32.NewProc("GetTickCount")
	pGetSystemTimes    = kernel32.NewProc("GetSystemTimes")
	pDwmGetAttribute   = dwmapi.NewProc("DwmGetWindowAttribute")
	pShellExecute      = shell32.NewProc("ShellExecuteW")
	pQueryUNS          = shell32.NewProc("SHQueryUserNotificationState")
)

type rect struct{ L, T, R, B int32 }
type sysWin struct {
	h    uintptr
	r    rect
	tray bool // панель задач
}

func className(h uintptr) string {
	var buf [64]uint16
	pGetClassName.Call(h, uintptr(unsafe.Pointer(&buf[0])), 64)
	return syscall.UTF16ToString(buf[:])
}

// Реальные границы окна без невидимой рамки.
func frameRect(h uintptr) (rect, bool) {
	var r rect
	res, _, _ := pDwmGetAttribute.Call(h, 9, uintptr(unsafe.Pointer(&r)), 16)
	return r, res == 0
}

// ---------- список окон ----------

var (
	myPID   = uint32(os.Getpid())
	myHWND  uintptr // наше окно со снегом
	scanned []sysWin
	enumCB  = syscall.NewCallback(func(h, _ uintptr) uintptr {
		if v, _, _ := pIsVisible.Call(h); v == 0 {
			return 1
		}
		if v, _, _ := pIsIconic.Call(h); v != 0 {
			return 1
		}
		var pid uint32
		pGetPID.Call(h, uintptr(unsafe.Pointer(&pid)))
		if pid == myPID {
			if myHWND == 0 {
				myHWND = h
			}
			return 1
		}
		var cloaked uint32 // скрытые UWP-окна
		pDwmGetAttribute.Call(h, 14, uintptr(unsafe.Pointer(&cloaked)), 4)
		if cloaked != 0 {
			return 1
		}
		cls := className(h)
		if cls == "Progman" || cls == "WorkerW" {
			return 1
		}
		tray := cls == "Shell_TrayWnd" || cls == "Shell_SecondaryTrayWnd"
		if n, _, _ := pGetTextLen.Call(h); n == 0 && !tray {
			return 1
		}
		r, ok := frameRect(h)
		if !ok || r.R-r.L < 40 || r.B-r.T < 20 {
			return 1
		}
		scanned = append(scanned, sysWin{h, r, tray})
		return 1
	})
)

func enumWindows() {
	scanned = scanned[:0]
	pEnumWindows.Call(enumCB, 0)
}

// ---------- мониторы ----------

var (
	monRects []rect
	monCB    = syscall.NewCallback(func(_, _, lprc, _ uintptr) uintptr {
		monRects = append(monRects, *(*rect)(unsafe.Pointer(lprc)))
		return 1
	})
)

func monitors() []rect {
	monRects = monRects[:0]
	pEnumMonitors.Call(0, 0, monCB, 0)
	return monRects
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

// ---------- система ----------

func cursorPos() (int32, int32) {
	var pt struct{ X, Y int32 }
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	return pt.X, pt.Y
}

func foreground() uintptr {
	h, _, _ := pGetForeground.Call()
	return h
}

// Сколько секунд не трогали мышь и клавиатуру.
func idleSeconds() float32 {
	li := struct{ Size, Time uint32 }{8, 0}
	pGetLastInput.Call(uintptr(unsafe.Pointer(&li)))
	t, _, _ := pGetTickCount.Call()
	return float32(uint32(t)-li.Time) / 1000
}

var prevIdle, prevTotal uint64

// Загрузка процессора 0..1 с прошлого вызова.
func cpuLoad() float32 {
	var idle, kern, user uint64
	pGetSystemTimes.Call(uintptr(unsafe.Pointer(&idle)), uintptr(unsafe.Pointer(&kern)), uintptr(unsafe.Pointer(&user)))
	total := kern + user // kernel уже включает idle
	di, dt := idle-prevIdle, total-prevTotal
	prevIdle, prevTotal = idle, total
	if dt == 0 {
		return 0
	}
	return min(max(1-float32(di)/float32(dt), 0), 1)
}

// Идёт ли игра, видео на весь экран или презентация.
func fullscreenBusy() bool {
	var st int32
	if r, _, _ := pQueryUNS.Call(uintptr(unsafe.Pointer(&st))); r == 0 && (st == 2 || st == 3 || st == 4) {
		return true
	}
	h := foreground()
	if h == 0 || h == myHWND {
		return false
	}
	switch className(h) {
	case "Progman", "WorkerW", "Shell_TrayWnd":
		return false
	}
	r, ok := frameRect(h)
	if !ok {
		return false
	}
	m, _, _ := pMonitorFromWindow.Call(h, 2) // MONITOR_DEFAULTTONEAREST
	mi := struct {
		Size      uint32
		Mon, Work rect
		Flags     uint32
	}{Size: 40}
	pGetMonitorInfo.Call(m, uintptr(unsafe.Pointer(&mi)))
	return r.L <= mi.Mon.L && r.T <= mi.Mon.T && r.R >= mi.Mon.R && r.B >= mi.Mon.B
}

// ---------- управление нашим окном ----------
// Выполняется в отдельном потоке: из игрового потока Ebitengine это
// может привести к взаимоблокировке.

var winCh = make(chan func(), 32)

func init() {
	go func() {
		runtime.LockOSThread()
		for f := range winCh {
			f()
		}
	}()
}

func winDo(f func()) {
	select {
	case winCh <- f:
	default:
	}
}

// Убирает окно с панели задач и из Alt+Tab (остаётся только значок в трее).
func hideFromTaskbar(h uintptr) {
	const (
		toolWindow = 0x00000080
		appWindow  = 0x00040000
		noActivate = 0x08000000
	)
	idx := -20 // GWL_EXSTYLE
	st, _, _ := pGetLongPtr.Call(h, uintptr(idx))
	st = st&^appWindow | toolWindow | noActivate
	pShowWindow.Call(h, 0) // SW_HIDE
	pSetLongPtr.Call(h, uintptr(idx), st)
	pShowWindow.Call(h, 4) // SW_SHOWNOACTIVATE
}

func showWin(h uintptr, on bool) {
	if on {
		pShowWindow.Call(h, 4) // SW_SHOWNOACTIVATE
	} else {
		pShowWindow.Call(h, 0) // SW_HIDE
	}
}

func placeWin(h uintptr, r rect) {
	topmost := -1 // HWND_TOPMOST
	pSetWindowPos.Call(h, uintptr(topmost), uintptr(r.L), uintptr(r.T),
		uintptr(r.R-r.L), uintptr(r.B-r.T), 0x10) // SWP_NOACTIVATE
}

// ---------- оболочка ----------

func utf16(s string) uintptr {
	p, _ := syscall.UTF16PtrFromString(s)
	return uintptr(unsafe.Pointer(p))
}

func openInNotepad(path string) {
	pShellExecute.Call(0, utf16("open"), utf16("notepad.exe"), utf16(`"`+path+`"`), 0, 1)
}

func showAbout() {
	const text = "Snow — снегопад на рабочем столе\n\n" +
		"Автор: Михаил Малышев\n" +
		"Telegram: @tsingular\n\n" +
		"Открыть канал в Telegram?"
	// MB_YESNO | MB_ICONINFORMATION | MB_TOPMOST
	if r, _, _ := pMessageBox.Call(0, utf16(text), utf16("Об авторе"), 0x4|0x40|0x40000); r == 6 { // IDYES
		pShellExecute.Call(0, utf16("open"), utf16("https://t.me/tsingular"), 0, 0, 1)
	}
}
