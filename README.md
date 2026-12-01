# ❄ Snow

Snowfall for your desktop on **Windows, macOS and Linux**. Snow piles up on the edges of your windows and taskbar, icicles grow, your idle mouse cursor freezes over, and you can knock it all down with the mouse.

It is a single small Go binary with no installer. It runs from the system tray (the menu bar on macOS), renders on the GPU and pauses itself when you are in a game or presentation.

> Author: **Mikhail Malyshev** · Telegram [@tsingular](https://t.me/tsingular)

## Demo

[Watch the demo video](go-snow-demo.mp4)

---

## Features

### Snow
- **Parallax depth.** Three layers of flakes. Distant ones are small and translucent, close ones are large and slightly blurred.
- **Real snowflakes.** Four six-armed crystal patterns, each slowly rotating.
- **Wind and blizzards.** The wind changes smoothly and brings random gusts. Strong wind blows snow off the tops of drifts and carries it to other windows.

### Snow that lives on your desktop
- **Drifts on windows.** Snow settles on the top edge of every visible window, the taskbar and the bottom of each screen. Edges hidden behind other windows stay clean.
- **Falling snow.** Move, resize, minimize or close a window and its snow falls off.
- **Icicles** grow under deep drifts and sparkle now and then.
- **Avalanches.** An overloaded edge of a drift slides off in a slab.
- **Snowmen.** When enough snow piles up on the taskbar or the bottom of the screen, a snowman builds itself, complete with coal eyes, a carrot nose and a bucket hat.
- **Warm window.** Snow and icicles on the window you are working in slowly melt and drip.
- **Thaw drips.** Leave the PC alone for a minute and icicles start dripping.

### Mouse physics
- **Collisions.** The cursor is a solid body. Flakes bounce off it with realistic momentum transfer and friction, and air drag slows them back to their natural fall.
- **Air wake.** A moving cursor drags the surrounding air, swirling nearby flakes along.
- **Knock snow down.** Swipe fast through a drift or an icicle and it bursts into clumps and ice shards that fly in the direction of the swipe.
- **Draw in the snow.** Move slowly and the cursor presses a trench into the drift, pushing snow aside into ridges.
- **Frozen cursor.** Keep the mouse still and it gets an ice crust, a snow cap and tiny icicles. Move it and the ice shatters.
- **No sweep-through.** Fast swipes are tested along their whole path, so nothing slips through.

### A cat lives on your windows
A voxel ginger cat wanders in from the edge of the screen and patrols the top edges of your windows, sweeping the snow off them with its paw.

- **Getting around.** It climbs up window sides, leaps from window to window on a real ballistic arc and lands with a little squash.
- **Downtime.** Now and then it sits down to wash.
- **Scaring it off.** Shoot near it, swipe it with the mouse or bump it with the worm, and it jumps, meows and runs off the screen.
- **Coming back.** It returns five minutes later from the other side.

The animation is procedural: a diagonal-pair walk, a gallop when fleeing, a swaying tail, ears that flatten when scared, and blinking.

### Easter egg: worm with a bazooka
When a snowman has stood for 15 seconds, a voxel worm parachutes in next to it. Click it, or pick **Worm** in the tray menu, to take control. The controls are shown at the top of the screen in Worm Mode.

| Key | Action |
|---|---|
| ← → | Walk. In the air, steer a little. On the rope, swing |
| ↑ ↓ | Aim. On the rope, shorten or lengthen it |
| Enter | Jump forward (~70 px) |
| Backspace | Backflip, higher (~95 px), to get onto other windows |
| 1 | Shotgun: 7 pellets per shot, a snowman takes a few hits from range |
| 2 | Bazooka: hold Space to charge (up to 3 s), release to fire |
| 3 | Grappling hook: throw it at a window edge, then swing on a rope that does not stretch |
| Space | Fire. With the hook, throw it, or let go when hanging |
| Esc | Back to the desktop |

- **Shots.** Rockets fly with gravity and wind and leave craters in the snow. Ammo is unlimited.
- **Missing.** If you miss, the snowman hops away to another spot.
- **Rope physics.** The rope is a pendulum: it pulls only when taut, and pumping ← → in time builds up the swing.
- **Input.** While you play, the overlay takes the mouse and keyboard. It gives them back on Esc or when you switch to another window.

### Smart behaviour
- **Weather mode.** Mirrors the real snowfall and wind in your city via [Open-Meteo](https://open-meteo.com) (free, no API key).
- **CPU load.** The busier your PC, the heavier the snowfall.
- **Auto-pause.** Pauses during fullscreen games, videos and presentations. The window is hidden while paused, so it uses almost no GPU.
- **Multi-monitor.** Snow falls on all screens, each with its own ground (Windows and Linux).
- **Sound (optional).** Brush-on-snow swishes, snow crunch, ice tinkle, shotgun, booms and a meowing cat. Everything is synthesized at runtime with no audio files: snow sounds are built from tiny noise grains, and the meow is a voice source shaped by moving formants.
- **New Year fireworks.** On January 1st at 00:00 the sky lights up for three minutes, half of the bursts shaped like snowflakes. You can also launch them any time from the tray.

---

## Platforms

| | Windows 10/11 | macOS 12+ | Linux |
|---|---|---|---|
| Snow on windows | ✅ | ✅ | ✅ X11 (Wayland: XWayland windows only) |
| Tray / menu bar | ✅ | ✅ | ✅ needs StatusNotifierItem support |
| All monitors | ✅ | primary screen | ✅ |
| Auto-pause | games, video, presentations | fullscreen apps | fullscreen windows |
| Autostart | registry (`Run` key) | LaunchAgent | `~/.config/autostart` |

## Build

You need [Go](https://go.dev/dl) 1.27.4 or newer.

### Windows

```bat
git clone https://github.com/mb-mal/go-snow.git
cd go-snow
build.bat
```

The script produces `snow.exe` without a console window. No C compiler is needed.

### macOS

Install the Xcode Command Line Tools first (`xcode-select --install`), then:

```sh
git clone https://github.com/mb-mal/go-snow.git
cd go-snow
./build.sh
open Snow.app
```

The script builds `Snow.app`, which runs without a Dock icon and is ad-hoc signed for local use.

### Linux

Install the libraries Ebitengine needs. On Debian or Ubuntu:

```sh
sudo apt install gcc pkg-config libgl1-mesa-dev libxcursor-dev libxi-dev \
  libxinerama-dev libxrandr-dev libxxf86vm-dev libasound2-dev
```

Then build and run:

```sh
git clone https://github.com/mb-mal/go-snow.git
cd go-snow
./build.sh
./snow
```

Linux notes:

- **A compositor is required.** Without one the transparent overlay turns black, so Snow checks at startup and exits with a hint. On lightweight desktops (LXDE, Openbox, i3) run [picom](https://github.com/yshui/picom):
  ```sh
  picom --backend glx &
  ```
  The `glx` backend is noticeably smoother than `xrender` when you drag windows.
- **Tray.** The tray icon uses StatusNotifierItem. Panels without it (LXDE, plain Openbox) need a bridge such as [snixembed](https://git.sr.ht/~steef/snixembed); otherwise Snow shows a warning. Snow still works without a tray: edit `~/.config/Snow/settings.json` and quit with `pkill snow`.
- **Openbox before 3.7** ignored the click-through input shape on its window frame. Snow clears the input shape of its frame itself, so clicks pass through there too.
- **About dialog** uses `zenity` or `kdialog` if available.

### Manual build

```sh
go build -ldflags="-s -w" -o snow .                        # macOS, Linux
go build -ldflags="-s -w -H windowsgui" -o snow.exe .      # Windows
```

## Usage

Run the app. A snowflake icon appears in the system tray (menu bar on macOS), and the snow does not block clicks.

| Tray menu item | What it does |
|---|---|
| **Intensity** | Light snow, Snowfall, Blizzard, or Like outside (live weather) |
| **Pause** | Stop the snow and hide the overlay |
| **Pause in games and presentations** | Auto-pause in fullscreen apps |
| **Sound** | Turn sound effects on or off (off by default) |
| **On all monitors** | Snow on every screen or only the primary one (Windows, Linux) |
| **Start at login** | Add to or remove from autostart (current user) |
| **Fireworks!** | Launch fireworks for 20 seconds |
| **Worm** | Start Worm Mode right away |
| **City for weather…** | Open the settings file in a text editor |
| **About** | Author info and a link to the Telegram channel |
| **Exit** | Quit |

> The tray menu itself is in Russian; the table above gives English translations.

### Settings

Settings are stored in `settings.json` and picked up automatically after you save the file:

- Windows: `%APPDATA%\Snow\settings.json`
- macOS: `~/Library/Application Support/Snow/settings.json`
- Linux: `~/.config/Snow/settings.json`



```json
{
  "intensity": 1,
  "city": "Moscow",
  "paused": false,
  "autoPause": true,
  "sound": false,
  "allMonitors": true
}
```

| Key | Values |
|---|---|
| `intensity` | `0` light, `1` snowfall, `2` blizzard, `3` live weather |
| `city` | Any city name for weather mode, e.g. `"Berlin"` or `"New York"` |

### Tuning

Physics and look are controlled by constants at the top of `main.go`:

| Constant | Meaning |
|---|---|
| `maxSnow`, `bigSnow` | Max drift height on windows and on the taskbar or ground |
| `maxIce` | Max icicle length |
| `curR` | Radius of the cursor's collision body |
| `bounce` | Bounciness of snow hitting the cursor (0 to 1) |
| `airDrag` | How fast flakes return to their natural fall speed |
| `knockV` | Swipe speed that knocks snow off instead of pressing a trench |
| `layers` | Size, speed, opacity and wind response of each parallax layer |

---

## How it works

- **Overlay.** A transparent, borderless, always-on-top [Ebitengine](https://ebitengine.org) window covers the screens. Mouse input passes through it, and it is hidden from the taskbar, Alt+Tab and the Dock.
- **Windows.** About 10 times a second the app reads the real window frames in z-order. Each top edge becomes a ledge made of 4-px columns, and occlusion by higher windows is checked per column. The window list comes from:
  - Windows: `EnumWindows` + `DwmGetWindowAttribute`
  - macOS: `CGWindowListCopyWindowInfo`, which needs no Screen Recording permission because only window bounds are read
  - Linux: EWMH `_NET_CLIENT_LIST_STACKING` over X11 via [xgb](https://github.com/jezek/xgb), pure Go
- **Rendering.** Everything is drawn from one generated texture atlas in one or two batched draw calls per frame. The simulation runs at 30 ticks per second.
- **Cursor.** It is a massive moving body. Collisions reflect the normal component of the relative velocity with a restitution coefficient and damp the tangential part with friction.
- **macOS main thread.** The menu bar item is started inside Ebitengine's Cocoa loop (`systray.RunWithExternalLoop`), so both share the main thread.

### Project layout

| File | Contents |
|---|---|
| `main.go` | Constants, game loop, entry point |
| `snow.go` | World and physics: drifts, flakes, wind, cursor, avalanches, snowmen, fireworks |
| `render.go` | Texture atlas and batched rendering |
| `platform.go` | Shared types and the platform API description |
| `platform_windows.go` | WinAPI, registry autostart |
| `platform_darwin.go` | CoreGraphics and Cocoa (cgo), LaunchAgent autostart |
| `platform_linux.go` | X11 via xgb, `/proc/stat`, XDG autostart |
| `tray.go` | Tray icon and menu |
| `settings.go` | JSON settings |
| `weather.go` | Open-Meteo client |
| `sound.go` | Procedural sound effects |
| `worm.go` | Easter egg: worm with shotgun, bazooka and grappling hook |
| `cat.go` | The voxel cat |

## Known limitations

- **Wayland.** Native Wayland windows do not expose their positions, so snow only settles on XWayland windows and the bottom of the screen. Log in to an X11 session for the full effect.
- **macOS multiple displays.** Each display has its own Space, so snow covers the primary display only.
- **macOS menu bar.** Snow falls under the menu bar, not over it.
- **Mixed DPI.** With different scaling across monitors (for example 100% and 150%) on Windows or Linux, drifts on the secondary screen may be slightly offset.
- **Frozen cursor.** The effect is drawn for the standard arrow at its default size.
- **Auto-pause.** If it triggers when it should not, turn off **Pause in games and presentations**.

## Credits

- [Ebitengine](https://ebitengine.org): 2D engine and audio
- [fyne.io/systray](https://github.com/fyne-io/systray): tray icon
- [jezek/xgb](https://github.com/jezek/xgb): X11 protocol in pure Go
- [Open-Meteo](https://open-meteo.com): weather data

Made by **Mikhail Malyshev**. Follow [@tsingular](https://t.me/tsingular) on Telegram.
