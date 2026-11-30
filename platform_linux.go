//go:build linux

package main

// Linux: X11 через github.com/jezek/xgb (EWMH-свойства, RandR, MIT-SCREEN-SAVER),
// /proc/stat для нагрузки, ~/.config/autostart для автозапуска.
// В сеансе Wayland окна нативных Wayland-приложений не видны, снег ложится
// только на окна XWayland и на низ экрана.

import (
	"bufio"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"fyne.io/systray"
	"github.com/jezek/xgb"
	"github.com/jezek/xgb/randr"
	"github.com/jezek/xgb/screensaver"
	"github.com/jezek/xgb/xproto"
)

const (
	nativeLogical = false // X11 — физические пиксели
	multiMonitor  = true
)

var (
	xc           *xgb.Conn
	root         xproto.Window
	atoms        = map[string]xproto.Atom{}
	ourWin       xproto.Window
	hasSS, hasRR bool
	lastFg       uintptr
	xFailed      bool
)

func xconn() bool {
	if xc != nil {
		return true
	}
	if xFailed {
		return false
	}
	c, err := xgb.NewConn()
	if err != nil {
		xFailed = true
		return false
	}
	xc = c
	root = xproto.Setup(c).DefaultScreen(c).Root
	hasSS = screensaver.Init(c) == nil
	hasRR = randr.Init(c) == nil
	return true
}

func atom(name string) xproto.Atom {
	if a, ok := atoms[name]; ok {
		return a
	}
	r, err := xproto.InternAtom(xc, false, uint16(len(name)), name).Reply()
	if err != nil {
		return 0
	}
	atoms[name] = r.Atom
	return r.Atom
}

func prop32(w xproto.Window, name string) []uint32 {
	r, err := xproto.GetProperty(xc, false, w, atom(name), xproto.GetPropertyTypeAny, 0, 4096).Reply()
	if err != nil || r.Format != 32 {
		return nil
	}
	out := make([]uint32, 0, len(r.Value)/4)
	for i := 0; i+4 <= len(r.Value); i += 4 {
		out = append(out, xgb.Get32(r.Value[i:]))
	}
	return out
}

func hasAtom(list []uint32, name string) bool {
	a := uint32(atom(name))
	for _, v := range list {
		if v == a {
			return true
		}
	}
	return false
}

// Внешние границы окна вместе с рамкой оконного менеджера.
func frame(w xproto.Window) (rect, bool) {
	g, err := xproto.GetGeometry(xc, xproto.Drawable(w)).Reply()
	if err != nil {
		return rect{}, false
	}
	t, err := xproto.TranslateCoordinates(xc, w, root, 0, 0).Reply()
	if err != nil {
		return rect{}, false
	}
	x, y := int32(t.DstX), int32(t.DstY)
	r := rect{x, y, x + int32(g.Width), y + int32(g.Height)}
	if e := prop32(w, "_NET_FRAME_EXTENTS"); len(e) == 4 { // left, right, top, bottom
		r.L -= int32(e[0])
		r.R += int32(e[1])
		r.T -= int32(e[2])
		r.B += int32(e[3])
	}
	return r, true
}

// ---------- окна ----------

func enumWindows() []sysWin {
	if !xconn() {
		return nil
	}
	pid := uint32(os.Getpid())
	cur := prop32(root, "_NET_CURRENT_DESKTOP")
	if a := prop32(root, "_NET_ACTIVE_WINDOW"); len(a) > 0 {
		lastFg = uintptr(a[0])
	}
	list := prop32(root, "_NET_CLIENT_LIST_STACKING") // снизу вверх
	var out []sysWin
	for k := len(list) - 1; k >= 0; k-- {
		w := xproto.Window(list[k])
		if p := prop32(w, "_NET_WM_PID"); len(p) > 0 && p[0] == pid {
			ourWin = w
			continue
		}
		if hasAtom(prop32(w, "_NET_WM_STATE"), "_NET_WM_STATE_HIDDEN") {
			continue
		}
		if d := prop32(w, "_NET_WM_DESKTOP"); len(d) > 0 && len(cur) > 0 && d[0] != cur[0] && d[0] != 0xFFFFFFFF {
			continue // на другом рабочем столе
		}
		typ := prop32(w, "_NET_WM_WINDOW_TYPE")
		if hasAtom(typ, "_NET_WM_WINDOW_TYPE_DESKTOP") {
			continue
		}
		r, ok := frame(w)
		if !ok || r.R-r.L < 40 || r.B-r.T < 20 {
			continue
		}
		out = append(out, sysWin{h: uintptr(w), r: r, tray: hasAtom(typ, "_NET_WM_WINDOW_TYPE_DOCK")})
	}
	return out
}

func overlayFound() bool { return ourWin != 0 }

func monitors() []rect {
	if !xconn() {
		return nil
	}
	var out []rect
	if hasRR {
		if res, err := randr.GetScreenResourcesCurrent(xc, root).Reply(); err == nil {
			for _, c := range res.Crtcs {
				ci, err := randr.GetCrtcInfo(xc, c, res.ConfigTimestamp).Reply()
				if err != nil || ci.Width == 0 || ci.Height == 0 {
					continue
				}
				r := rect{int32(ci.X), int32(ci.Y), int32(ci.X) + int32(ci.Width), int32(ci.Y) + int32(ci.Height)}
				dup := false
				for _, o := range out {
					dup = dup || o == r // зеркальные мониторы
				}
				if !dup {
					out = append(out, r)
				}
			}
		}
	}
	if len(out) == 0 {
		s := xproto.Setup(xc).DefaultScreen(xc)
		out = append(out, rect{0, 0, int32(s.WidthInPixels), int32(s.HeightInPixels)})
	}
	return out
}

// ---------- система ----------

func cursorPos() (int32, int32) {
	if !xconn() {
		return 0, 0
	}
	p, err := xproto.QueryPointer(xc, root).Reply()
	if err != nil {
		return 0, 0
	}
	return int32(p.RootX), int32(p.RootY)
}

func foreground() uintptr { return lastFg }

func idleSeconds() float32 {
	if !xconn() || !hasSS {
		return 0
	}
	r, err := screensaver.QueryInfo(xc, xproto.Drawable(root)).Reply()
	if err != nil {
		return 0
	}
	return float32(r.MsSinceUserInput) / 1000
}

var prevBusy, prevTotal uint64

func cpuLoad() float32 {
	f, err := os.Open("/proc/stat")
	if err != nil {
		return 0
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	if !sc.Scan() {
		return 0
	}
	fields := strings.Fields(sc.Text()) // cpu user nice system idle iowait irq softirq steal
	var total, idle uint64
	for i, s := range fields[1:] {
		v, _ := strconv.ParseUint(s, 10, 64)
		total += v
		if i == 3 || i == 4 {
			idle += v
		}
	}
	busy := total - idle
	db, dt := busy-prevBusy, total-prevTotal
	prevBusy, prevTotal = busy, total
	if dt == 0 {
		return 0
	}
	return min(max(float32(db)/float32(dt), 0), 1)
}

func fullscreenBusy() bool {
	if !xconn() {
		return false
	}
	a := prop32(root, "_NET_ACTIVE_WINDOW")
	return len(a) > 0 && hasAtom(prop32(xproto.Window(a[0]), "_NET_WM_STATE"), "_NET_WM_STATE_FULLSCREEN")
}

// ---------- наше окно ----------

func addState(w xproto.Window, a, b string) {
	ev := xproto.ClientMessageEvent{Format: 32, Window: w, Type: atom("_NET_WM_STATE"),
		Data: xproto.ClientMessageDataUnionData32New([]uint32{1, uint32(atom(a)), uint32(atom(b)), 1, 0})} // 1 = _NET_WM_STATE_ADD
	xproto.SendEvent(xc, false, root, xproto.EventMaskSubstructureRedirect|xproto.EventMaskSubstructureNotify, string(ev.Bytes()))
}

func setupOverlay(r rect, first, ok bool) {
	if !xconn() || ourWin == 0 {
		return
	}
	if first {
		addState(ourWin, "_NET_WM_STATE_SKIP_TASKBAR", "_NET_WM_STATE_SKIP_PAGER")
		addState(ourWin, "_NET_WM_STATE_ABOVE", "_NET_WM_STATE_STICKY")
	}
	if ok {
		xproto.ConfigureWindow(xc, ourWin,
			xproto.ConfigWindowX|xproto.ConfigWindowY|xproto.ConfigWindowWidth|xproto.ConfigWindowHeight,
			[]uint32{uint32(r.L), uint32(r.T), uint32(r.R - r.L), uint32(r.B - r.T)})
	}
}

// На паузе окно остаётся, просто ничего не рисуется: скрытие и показ
// окна в X11 сбрасывают его состояние у оконного менеджера.
func showOverlay(on bool) {}

// ---------- автозапуск ----------

func desktopPath() string {
	d, err := os.UserConfigDir()
	if err != nil {
		d = "."
	}
	return filepath.Join(d, "autostart", "snow.desktop")
}

func autostartEnabled() bool {
	_, err := os.Stat(desktopPath())
	return err == nil
}

func setAutostart(on bool) {
	if !on {
		os.Remove(desktopPath())
		return
	}
	exe, err := os.Executable()
	if err != nil {
		return
	}
	os.MkdirAll(filepath.Dir(desktopPath()), 0o755)
	os.WriteFile(desktopPath(), []byte("[Desktop Entry]\nType=Application\nName=Snow\n"+
		"Exec=\""+exe+"\"\nX-GNOME-Autostart-enabled=true\n"), 0o644)
}

// ---------- оболочка ----------

func openInEditor(path string) { exec.Command("xdg-open", path).Start() }

func showAbout() {
	err := exec.Command("zenity", "--question", "--title=Об авторе", "--text="+aboutText,
		"--ok-label=Открыть канал", "--cancel-label=Закрыть").Run()
	if errors.Is(err, exec.ErrNotFound) {
		err = exec.Command("kdialog", "--title", "Об авторе", "--yesno", aboutText+"\n\nОткрыть канал в Telegram?").Run()
	}
	if err == nil || errors.Is(err, exec.ErrNotFound) {
		exec.Command("xdg-open", channelURL).Start()
	}
}

// ---------- трей (StatusNotifierItem через D-Bus) ----------

func platformTray(onReady func()) {
	go func() {
		runtime.LockOSThread()
		systray.Run(onReady, func() {})
	}()
}

func platformFirstUpdate() {}
