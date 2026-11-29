# Resolve Panels for Lightroom

Turn a **Blackmagic DaVinci Resolve Speed Editor** into a controller for **Adobe Lightroom Classic** on Windows.

![Device overview](https://github.com/catmurdock/resolve-panels-lightroom/raw/main/docs/images/overview.png)

The app sits in the system tray, reads the Speed Editor directly (USB or Bluetooth) and sends Lightroom either keyboard shortcuts or, through its own **Lightroom plug-in**, direct slider changes. Rate, flag and label photos with your left hand, browse and adjust with the jog wheel in your right.

## Start here

1. **[Installation](Installation)**: download, first start, the Lightroom plug-in
2. **[Getting started](Getting-started)**: the overview, the settings window, pages per module
3. **[Smart layout](Smart-layout)**: the recommended button layout, one click to apply

## Guides

- **[Jog wheel](Jog-wheel)**: steps per turn, fixed values per step, acceleration, minimum resistance
- **[Customizing buttons](Customizing-buttons)**: press, long press, hold + wheel, macros, every action
- **[Lightroom plug-in](Lightroom-plug-in)**: what it does in Library and Develop
- **[Devices](Devices)**: battery, USB/Bluetooth, several panels, other Blackmagic hardware
- **[Settings reference](Settings-reference)**: every option explained
- **[Troubleshooting](Troubleshooting)**: common problems and log files

## For developers

- **[Building from source](Building-from-source)**
- **[How it works](How-it-works)**: HID protocol, plug-in link, file locations

## Status

| Device | Status |
|---|---|
| DaVinci Resolve Speed Editor (USB) | ✅ supported |
| DaVinci Resolve Speed Editor (Bluetooth) | ✅ supported, tested |
| DaVinci Resolve Editor Keyboard | 🟡 recognised, not supported yet |
| DaVinci Resolve Replay Editor | 🟡 recognised, not supported yet |
| Micro / Mini / Advanced colour panels | ❌ protocol unknown |

Want to help with another panel? See [Devices → Adding a device](Devices#adding-support-for-another-panel).

---

*Independent project, not affiliated with Blackmagic Design or Adobe.*
