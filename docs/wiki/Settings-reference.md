# Settings reference

All settings save immediately to `%APPDATA%\SpeedEditorLR2\config.json`. Number settings show their **default** next to them; click **↺ default** to reset just that one.

## Header

| | |
|---|---|
| **Language** | English or Nederlands; also used for on-screen messages, the tray menu and the window title |
| **Lightroom** | green when the plug-in is connected |
| **Status** | *active*, *waiting* (no panel), *off*, *paused* (DaVinci Resolve is running) |
| **On / Off** | use the panel or leave it alone; the same as **On** in the tray menu |

## On-screen messages

Small notifications on screen, switched on or off per type:

| | Example |
|---|---|
| **For buttons** | ★ 3 + next |
| **Slider values** | Exposure +0.35 |
| **Page and wheel changes** | the new page or wheel function |
| **Battery and plug-in connection** | low battery, plug-in connected or disconnected |

## General

| Setting | Default | Meaning |
|---|---|---|
| **On at startup** | off | switch *On* when the app starts |
| **Release when DaVinci Resolve is running** | on | pause while `Resolve.exe` runs, so Resolve can use the panel |
| **Only active in program** | `lightroom.exe` | buttons only do something while this program is in front; empty = always |
| **Switch page automatically with the Lightroom module** | on | needs the plug-in |
| **Start with Windows** | on after first start | also in the tray menu |
| **Lamps show the photo's rating and colour label** | on | on panels that have lamps on the CAM buttons |

### Jog wheel

| Setting | Default | Meaning |
|---|---|---|
| **Use jog wheel** | on | off = the wheel does nothing |
| **Reverse wheel direction** | off | |
| **Calibrate wheel** | not needed | see [Jog wheel → Calibration](Jog-wheel#calibration-optional) |
| **Recommended values** | | sets all wheel functions to sensible steps per turn |
| **Minimum resistance** | 4° | turn this far after a pause before anything happens (not for hold + wheel) |
| **Ignore after key press** | 400 ms | ignore the wheel right after pressing a button |

### Buttons

| Setting | Default | Meaning |
|---|---|---|
| **Long press after** | 450 ms | how long to hold for a long press |

## Smart layout

**Apply** and **Previous layout back**; see [Smart layout](Smart-layout).

## Files

| File | Contents |
|---|---|
| `%APPDATA%\SpeedEditorLR2\config.json` | settings |
| `%APPDATA%\SpeedEditorLR2\log.txt` | app log |
| `%APPDATA%\SpeedEditorLR2\battery.json` | last known battery level per panel |
| `%APPDATA%\SpeedEditorLR2\config.voor-slimme-indeling.json` | your layout before *Smart layout → Apply* |
| `%APPDATA%\SpeedEditorLR2\webview\` | settings window cache |
