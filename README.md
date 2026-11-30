# ❄ Snow

Snowfall for your Windows desktop. Snow piles up on the edges of your windows and taskbar, icicles grow, your idle mouse cursor freezes over, and you can knock it all down with the mouse.

It is a single small Go binary with no installer. It runs from the system tray, renders on the GPU and hides itself when you are in a game or presentation.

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

### Smart behaviour
- **Weather mode.** Mirrors the real snowfall and wind in your city via [Open-Meteo](https://open-meteo.com) (free, no API key).
- **CPU load.** The busier your PC, the heavier the snowfall.
- **Auto-pause.** Pauses during fullscreen games, videos and presentations. The window is hidden while paused, so it uses almost no GPU.
- **Multi-monitor.** Snow falls on all screens, each with its own ground.
- **Sound (optional).** Snow crunch, ice tinkle and firework booms, synthesized at runtime with no audio files.
- **New Year fireworks.** On January 1st at 00:00 the sky lights up for three minutes, half of the bursts shaped like snowflakes. You can also launch them any time from the tray.

---

## Requirements

- Windows 10 or 11 (64-bit)
- [Go](https://go.dev/dl) 1.27.4 or newer, only for building

## Build

Clone the repository and run `build.bat`:

```bat
git clone https://github.com/mb-mal/go-snow.git
cd go-snow
build.bat
```

The script fetches the dependencies and produces `snow.exe` without a console window. To build manually:

```bat
go build -ldflags="-s -w -H windowsgui" -o snow.exe .
```

### Build on macOS or Linux

The application uses Windows APIs and runs on Windows only. On macOS or Linux, you can cross-compile a 64-bit Windows executable with Go 1.27.4 or newer:

```sh
git clone https://github.com/mb-mal/go-snow.git
cd go-snow
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w -H windowsgui" -o snow.exe .
```

Copy the resulting `snow.exe` to a Windows 10 or 11 PC to run it. A native macOS or Linux version requires a port of the Windows-specific integration.

## Usage

Run `snow.exe`. A snowflake icon appears in the system tray, and the snow does not block clicks.

| Tray menu item | What it does |
|---|---|
| **Intensity** | Light snow, Snowfall, Blizzard, or Like outside (live weather) |
| **Pause** | Stop the snow and hide the overlay |
| **Pause in games and presentations** | Auto-pause in fullscreen apps |
| **Sound** | Turn sound effects on or off (off by default) |
| **On all monitors** | Snow on every screen or only the primary one |
| **Start with Windows** | Add to or remove from autostart (current user) |
| **Fireworks!** | Launch fireworks for 20 seconds |
| **City for weather…** | Open the settings file in Notepad |
| **About** | Author info and a link to the Telegram channel |
| **Exit** | Quit |

> The tray menu itself is in Russian; the table above gives English translations.

### Settings

Settings live in `%APPDATA%\Snow\settings.json` and are picked up automatically after you save the file:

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

- **Overlay.** A transparent, borderless, always-on-top [Ebitengine](https://ebitengine.org) window covers the screens. Mouse input passes through it, and it is hidden from the taskbar and Alt+Tab.
- **Windows.** About 10 times a second, `EnumWindows` and `DwmGetWindowAttribute` return the real window frames in z-order. Each top edge becomes a ledge made of 4-px columns, and occlusion by higher windows is checked per column.
- **Rendering.** Everything is drawn from one generated texture atlas in one or two batched draw calls per frame. The simulation runs at 30 ticks per second.
- **Cursor.** It is a massive moving body. Collisions reflect the normal component of the relative velocity with a restitution coefficient and damp the tangential part with friction.

### Project layout

| File | Contents |
|---|---|
| `main.go` | Constants, game loop, entry point |
| `snow.go` | World and physics: drifts, flakes, wind, cursor, avalanches, snowmen, fireworks |
| `render.go` | Texture atlas and batched rendering |
| `win.go` | WinAPI: windows, monitors, cursor, idle and CPU, fullscreen detection |
| `tray.go` | Tray icon and menu |
| `settings.go` | JSON settings and autostart |
| `weather.go` | Open-Meteo client |
| `sound.go` | Procedural sound effects |

## Known limitations

- Windows only. On Linux, try [xsnow](https://www.ratrabbit.nl/ratrabbit/xsnow/).
- With mixed DPI scaling across monitors (for example 100% and 150%), drifts on the secondary screen may be slightly offset.
- The frozen-cursor effect is drawn for the standard arrow at its default size.
- If auto-pause triggers when it should not, turn off **Pause in games and presentations**.

## Credits

- [Ebitengine](https://ebitengine.org): 2D engine and audio
- [fyne.io/systray](https://github.com/fyne-io/systray): tray icon
- [Open-Meteo](https://open-meteo.com): weather data

Made by **Mikhail Malyshev**. Follow [@tsingular](https://t.me/tsingular) on Telegram.
