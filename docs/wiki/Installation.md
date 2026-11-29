# Installation

## Requirements

- **Windows 10 or 11**, 64-bit
- **WebView2 runtime**, used for the settings window. It is part of Windows 11 and of current Microsoft Edge installs. If the settings window stays blank, install the *Evergreen runtime* from Microsoft.
- **Adobe Lightroom Classic** (the plug-in uses SDK 6+ features)
- A **DaVinci Resolve Speed Editor**, connected with USB-C or paired over Bluetooth

## Install

1. Download **`SpeedEditorLR2.exe`** from the [latest release](https://github.com/catmurdock/resolve-panels-lightroom/releases/latest).
2. Put it in a folder that stays put, for example `Documents\SpeedEditorLR`. The app updates itself in that folder (see [Updating](#updating)).
3. Double-click it.
   - **Windows SmartScreen** may say it protected your PC, because the exe is not code-signed. Click **More info → Run anyway**.
4. On the first start:
   - the **settings window** opens;
   - an icon appears in the **system tray** (next to the clock);
   - **Start with Windows** is switched on (you can turn it off in the tray menu);
   - the **Lightroom plug-in** is installed to `%APPDATA%\Adobe\Lightroom\Modules\SpeedEditorLR.lrplugin`.
5. **Restart Lightroom Classic once** so it loads the plug-in. The *Lightroom Classic* card on the overview should turn green: *Connected · v2.x · installed*.
6. Switch the app **On** with the switch at the top right of the window, or **On** in the tray menu.

> The app starts **Off** by default, so the Speed Editor stays free for DaVinci Resolve. Turn on *On at startup* in the settings if you only use it with Lightroom.

## Connect the Speed Editor

- **USB:** plug it in. Nothing else is needed.
- **Bluetooth:** pair it once in Windows Settings → Bluetooth & devices → Add device. The device card then shows *Bluetooth* and the battery level.

**Close DaVinci Resolve** while you use the panel with Lightroom: only one program can drive it at a time. By default the app releases the panel automatically while `Resolve.exe` is running.

## Updating

Two ways:

- Download the new `SpeedEditorLR2.exe`, quit the app from the tray menu, replace the file, and start it again.
- Or, without quitting: save the new file as **`SpeedEditorLR2.update.exe`** next to the running exe. Within a few seconds the app swaps itself and restarts, and stays **On** if it was on.

When the built-in plug-in is newer than the installed one, the app updates the plug-in by itself. Reload it in Lightroom (**File → Plug-in Manager → Speed Editor LR → Reload Plug-in**) or restart Lightroom.

## Uninstall

1. Quit the app from the tray menu. Turn off *Start with Windows* first if you like; otherwise remove `SpeedEditorLR` under *Settings → Apps → Startup*.
2. Delete the exe.
3. Delete `%APPDATA%\SpeedEditorLR2` (settings and log).
4. In Lightroom, **File → Plug-in Manager → Speed Editor LR → Remove**, or delete `%APPDATA%\Adobe\Lightroom\Modules\SpeedEditorLR.lrplugin`.
