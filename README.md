# Resolve Panels for Lightroom

Use a **Blackmagic DaVinci Resolve Speed Editor** as a hardware controller for **Adobe Lightroom Classic** on Windows: rate and flag photos, browse, and adjust exposure, contrast, shadows and more with the jog wheel, with no MIDI software in between.

![Device overview](docs/images/overview.png)

> **Status:** tested with the **DaVinci Resolve Speed Editor** over **Bluetooth and USB**. Other Blackmagic panels (Editor Keyboard, Replay Editor) are recognised and shown, but not supported yet. See [Devices](../../wiki/Devices).

## Features

- **Tray app with a settings window.** Click a button on the on-screen layout (or press it on the device) to change what it does.
- **Lightroom plug-in.** Controls sliders directly, in **Develop** and in **Library** (on all selected photos, like Quick Develop), and reports the module, rating, label and flag back to the app.
- **Precise jog wheel.** Set it in *steps per turn*. Fixed values per step are snapped to a grid (e.g. Exposure in 0.05 steps). Speed-based acceleration keeps slow turns fine and fast turns quick.
- **Hold + turn.** Hold a button with your left hand and turn the wheel with your right to adjust that slider. 13 sliders are mapped in Lightroom's order.
- **Pages per module.** Library, Develop and other modules each get their own layout, following *General* unless you change a button. The page switches automatically with Lightroom.
- **Press, long press, hold + wheel, and macros** (several actions on one button).
- **On-screen notifications** (e.g. "Exposure +0.35"), each type can be switched on or off.
- **Device cards** with battery level and USB/Bluetooth. Several devices can be connected at once.
- **Smart layout.** One click gives a left-hand/right-hand layout, and one click brings your old layout back.
- **Self-updating:** drop a new `SpeedEditorLR2.update.exe` next to the running exe.
- English and Dutch interface.

| | |
|---|---|
| ![Settings](docs/images/settings.png) | ![Hold + wheel](docs/images/hold-slider.png) |

## Quick start

1. Download `SpeedEditorLR2.exe` from [Releases](../../releases) and put it in a folder of your own, for example `Documents\SpeedEditorLR`.
2. Run it. The settings window opens and an icon appears in the system tray. Windows SmartScreen may warn because the exe is not signed: click *More info → Run anyway*.
3. The Lightroom plug-in is installed automatically. **Restart Lightroom Classic once.**
4. Turn the app **On** (switch at the top right, or in the tray menu), connect the Speed Editor via USB or Bluetooth, and click **Smart layout → Apply**.

Full guide: **[Wiki](../../wiki)**

## Requirements

- Windows 10 or 11 (64-bit) with the WebView2 runtime (included in Windows 11 and current Edge)
- Adobe Lightroom Classic (current versions; the plug-in needs SDK 6 or newer)
- A DaVinci Resolve Speed Editor (USB or Bluetooth). **Close DaVinci Resolve** while using it with Lightroom. By default the app pauses itself while Resolve is running.

## Building

```
build.cmd
```

or

```
go build -trimpath -ldflags "-s -w -H=windowsgui" -o SpeedEditorLR2.exe .
```

Requires Go 1.24+. See [Building from source](../../wiki/Building-from-source).

## Credits

- Speed Editor protocol (authentication, reports, LEDs): the reverse-engineering work of **Sylvain Munaut** ([smunaut/blackmagic-misc](https://github.com/smunaut/blackmagic-misc)).
- Libraries: [fyne.io/systray](https://github.com/fyne-io/systray), [jchv/go-webview2](https://github.com/jchv/go-webview2), [golang.org/x/sys](https://pkg.go.dev/golang.org/x/sys).

## Disclaimer

This is an independent project, not affiliated with or endorsed by Blackmagic Design or Adobe. *DaVinci Resolve*, *Speed Editor* and *Blackmagic Design* are trademarks of Blackmagic Design Pty. Ltd. *Lightroom* is a trademark of Adobe Inc.

## License

[MIT](LICENSE)
