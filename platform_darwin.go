//go:build darwin

package main

// macOS: CoreGraphics (окна, курсор, мониторы, простой), Cocoa (наше окно, Dock),
// LaunchAgent для автозапуска, osascript для диалога.
// Координаты CoreGraphics — точки от левого верхнего угла основного экрана,
// они совпадают с логическими координатами Ebitengine.

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa -framework CoreGraphics -framework ApplicationServices
#import <Cocoa/Cocoa.h>
#import <ApplicationServices/ApplicationServices.h>
#include <mach/mach.h>
#include <dispatch/dispatch.h>

typedef struct { double x, y, w, h; long num; int pid; } SnowWin;

extern void goMainCall(void);
static void snowTramp(void *ctx) { goMainCall(); }
static void snowRunOnMain(void) { dispatch_async_f(dispatch_get_main_queue(), NULL, snowTramp); }

static int snowFrontPID(void) {
	NSRunningApplication *a = [[NSWorkspace sharedWorkspace] frontmostApplication];
	return a ? (int)a.processIdentifier : -1;
}

// Обычные окна (слой 0) чужих процессов на экране, спереди назад.
static int snowWindows(SnowWin *out, int max, int mypid) {
	CFArrayRef list = CGWindowListCopyWindowInfo(
		kCGWindowListOptionOnScreenOnly | kCGWindowListExcludeDesktopElements, kCGNullWindowID);
	if (!list) return 0;
	int n = 0;
	CFIndex cnt = CFArrayGetCount(list);
	for (CFIndex i = 0; i < cnt && n < max; i++) {
		CFDictionaryRef d = (CFDictionaryRef)CFArrayGetValueAtIndex(list, i);
		int layer = 0, pid = 0;
		long num = 0;
		double alpha = 1;
		CFNumberRef v;
		if ((v = (CFNumberRef)CFDictionaryGetValue(d, kCGWindowLayer))) CFNumberGetValue(v, kCFNumberIntType, &layer);
		if ((v = (CFNumberRef)CFDictionaryGetValue(d, kCGWindowOwnerPID))) CFNumberGetValue(v, kCFNumberIntType, &pid);
		if ((v = (CFNumberRef)CFDictionaryGetValue(d, kCGWindowNumber))) CFNumberGetValue(v, kCFNumberLongType, &num);
		if ((v = (CFNumberRef)CFDictionaryGetValue(d, kCGWindowAlpha))) CFNumberGetValue(v, kCFNumberDoubleType, &alpha);
		if (layer != 0 || pid == mypid || alpha <= 0.01) continue;
		CFDictionaryRef b = (CFDictionaryRef)CFDictionaryGetValue(d, kCGWindowBounds);
		CGRect r;
		if (!b || !CGRectMakeWithDictionaryRepresentation(b, &r)) continue;
		out[n].x = r.origin.x; out[n].y = r.origin.y;
		out[n].w = r.size.width; out[n].h = r.size.height;
		out[n].num = num; out[n].pid = pid;
		n++;
	}
	CFRelease(list);
	return n;
}

static int snowMonitors(double *out, int max) {
	CGDirectDisplayID ids[16];
	uint32_t n = 0;
	if (CGGetActiveDisplayList(16, ids, &n) != kCGErrorSuccess) return 0;
	int k = 0;
	for (uint32_t i = 0; i < n && k < max; i++) {
		CGRect r = CGDisplayBounds(ids[i]);
		out[4*k] = r.origin.x; out[4*k+1] = r.origin.y;
		out[4*k+2] = r.size.width; out[4*k+3] = r.size.height;
		k++;
	}
	return k;
}

static void snowCursor(double *x, double *y) {
	CGEventRef e = CGEventCreate(NULL);
	CGPoint p = CGEventGetLocation(e);
	CFRelease(e);
	*x = p.x; *y = p.y;
}

static double snowIdle(void) {
	return CGEventSourceSecondsSinceLastEventType(kCGEventSourceStateCombinedSessionState, kCGAnyInputEventType);
}

static void snowCPU(unsigned long long *busy, unsigned long long *total) {
	host_cpu_load_info_data_t info;
	mach_msg_type_number_t cnt = HOST_CPU_LOAD_INFO_COUNT;
	if (host_statistics(mach_host_self(), HOST_CPU_LOAD_INFO, (host_info_t)&info, &cnt) != KERN_SUCCESS) {
		*busy = 0; *total = 0;
		return;
	}
	unsigned long long u = info.cpu_ticks[CPU_STATE_USER], s = info.cpu_ticks[CPU_STATE_SYSTEM];
	unsigned long long nc = info.cpu_ticks[CPU_STATE_NICE], idl = info.cpu_ticks[CPU_STATE_IDLE];
	*busy = u + s + nc;
	*total = u + s + nc + idl;
}

// Дальше — только из главного потока.

static NSWindow *snowOverlay(void) { // наше окно — самое большое окно приложения
	NSWindow *best = nil;
	CGFloat area = 0;
	for (NSWindow *w in [NSApp windows]) {
		NSRect f = [w frame];
		if (f.size.width * f.size.height > area) {
			area = f.size.width * f.size.height;
			best = w;
		}
	}
	return best;
}

static void snowSetup(double x, double y, double w, double h, int first, int ok) {
	if (first) [NSApp setActivationPolicy:NSApplicationActivationPolicyAccessory]; // без значка в Dock
	NSWindow *win = snowOverlay();
	if (!win) return;
	if (first) {
		[win setCollectionBehavior:NSWindowCollectionBehaviorCanJoinAllSpaces |
			NSWindowCollectionBehaviorStationary | NSWindowCollectionBehaviorIgnoresCycle |
			NSWindowCollectionBehaviorFullScreenAuxiliary];
		[win setHasShadow:NO];
	}
	if (ok) { // Cocoa считает y от нижнего края основного экрана
		CGFloat ph = CGDisplayBounds(CGMainDisplayID()).size.height;
		[win setFrame:NSMakeRect(x, ph - (y + h), w, h) display:YES];
	}
}

static void snowFocus(int on) {
	NSWindow *win = snowOverlay();
	if (!win || !on) return;
	[NSApp activateIgnoringOtherApps:YES];
	[win makeKeyAndOrderFront:nil];
}

static int snowMouseDown(void) {
	return CGEventSourceButtonState(kCGEventSourceStateCombinedSessionState, kCGMouseButtonLeft) ? 1 : 0;
}

static void snowShow(int on) {
	NSWindow *win = snowOverlay();
	if (!win) return;
	if (on) [win orderFrontRegardless];
	else [win orderOut:nil];
}
*/
import "C"

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"fyne.io/systray"
)

const (
	nativeLogical = true  // точки CoreGraphics = логические пиксели Ebitengine
	multiMonitor  = false // у каждого монитора macOS свой Space, окно на все сразу не растянуть
)

// ---------- главный поток ----------

var mainQ = make(chan func(), 32)

func runOnMain(f func()) {
	select {
	case mainQ <- f:
		C.snowRunOnMain()
	default:
	}
}

//export goMainCall
func goMainCall() {
	select {
	case f := <-mainQ:
		f()
	default:
	}
}

// ---------- окна ----------

var (
	winBuf [512]C.SnowWin
	lastFg uintptr
)

func enumWindows() []sysWin {
	n := int(C.snowWindows(&winBuf[0], C.int(len(winBuf)), C.int(os.Getpid())))
	front := int(C.snowFrontPID())
	out := make([]sysWin, 0, n)
	lastFg = 0
	for i := 0; i < n; i++ {
		w := winBuf[i]
		if lastFg == 0 && int(w.pid) == front {
			lastFg = uintptr(w.num)
		}
		if w.w < 40 || w.h < 20 {
			continue
		}
		out = append(out, sysWin{h: uintptr(w.num),
			r: rect{int32(w.x), int32(w.y), int32(w.x + w.w), int32(w.y + w.h)}})
	}
	return out
}

func overlayFound() bool { return true } // Update вызывается, значит окно уже есть

func monitors() []rect {
	var buf [64]C.double
	n := int(C.snowMonitors(&buf[0], 16))
	out := make([]rect, 0, n)
	for k := 0; k < n; k++ {
		x, y, w, h := int32(buf[4*k]), int32(buf[4*k+1]), int32(buf[4*k+2]), int32(buf[4*k+3])
		out = append(out, rect{x, y, x + w, y + h})
	}
	return out
}

// ---------- система ----------

func cursorPos() (int32, int32) {
	var x, y C.double
	C.snowCursor(&x, &y)
	return int32(x), int32(y)
}

func foreground() uintptr { return lastFg }

func idleSeconds() float32 { return float32(C.snowIdle()) }

var prevBusy, prevTotal C.ulonglong

func cpuLoad() float32 {
	var busy, total C.ulonglong
	C.snowCPU(&busy, &total)
	db, dt := busy-prevBusy, total-prevTotal
	prevBusy, prevTotal = busy, total
	if dt == 0 {
		return 0
	}
	return min(max(float32(db)/float32(dt), 0), 1)
}

// Верхнее окно активного приложения закрывает весь монитор.
func fullscreenBusy() bool {
	ws := enumWindows()
	for _, w := range ws {
		if w.h != lastFg {
			continue
		}
		for _, m := range monitors() {
			if covers(w.r, m) {
				return true
			}
		}
	}
	return false
}

// ---------- наше окно ----------

func setupOverlay(r rect, first, ok bool) {
	runOnMain(func() {
		C.snowSetup(C.double(r.L), C.double(r.T), C.double(r.R-r.L), C.double(r.B-r.T),
			C.int(b2i(first)), C.int(b2i(ok)))
	})
}

func showOverlay(on bool) {
	runOnMain(func() { C.snowShow(C.int(b2i(on))) })
}

func focusOverlay(on bool) {
	runOnMain(func() { C.snowFocus(C.int(b2i(on))) })
}

func mouseDown() bool { return C.snowMouseDown() != 0 }

func platformCheck() {}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// ---------- автозапуск: ~/Library/LaunchAgents ----------

func agentPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "LaunchAgents", "com.tsingular.snow.plist")
}

func autostartEnabled() bool {
	_, err := os.Stat(agentPath())
	return err == nil
}

func setAutostart(on bool) {
	if !on {
		os.Remove(agentPath())
		return
	}
	exe, err := os.Executable()
	if err != nil {
		return
	}
	plist := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key><string>com.tsingular.snow</string>
	<key>ProgramArguments</key><array><string>` + exe + `</string></array>
	<key>RunAtLoad</key><true/>
</dict>
</plist>
`
	os.MkdirAll(filepath.Dir(agentPath()), 0o755)
	os.WriteFile(agentPath(), []byte(plist), 0o644)
}

// ---------- оболочка ----------

func openInEditor(path string) { exec.Command("open", "-t", path).Start() }

func showAbout() {
	text := `"` + strings.ReplaceAll(aboutText, "\n", `" & return & "`) + `"`
	script := `display dialog ` + text + ` with title "Об авторе" buttons {"Закрыть", "Открыть канал"} default button 2`
	out, err := exec.Command("osascript", "-e", script).Output()
	if err == nil && strings.Contains(string(out), "Открыть") {
		exec.Command("open", channelURL).Start()
	}
}

// ---------- трей (строка меню) ----------
// И Ebitengine, и строка меню живут в главном потоке, поэтому трей
// запускается во внешнем цикле Ebitengine, как только тот заработает.

var trayStart func()

func platformTray(onReady func()) {
	trayStart, _ = systray.RunWithExternalLoop(onReady, func() {})
}

func platformFirstUpdate() {
	if trayStart != nil {
		runOnMain(trayStart)
	}
}
