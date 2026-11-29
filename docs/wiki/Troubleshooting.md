# Troubleshooting

## The Lightroom card says *Not connected*

1. Is Lightroom Classic running? The plug-in only exists inside Lightroom.
2. **File → Plug-in Manager**: is *Speed Editor LR* listed and enabled? If not: **Reinstall** on the overview, then restart Lightroom.
3. After an app update: **Reload Plug-in** in the Plug-in Manager, or restart Lightroom.
4. The app and the plug-in talk over `localhost` port **58771**. A security tool that blocks local connections can get in the way.
5. Check both [log files](#log-files).

## The panel does nothing

- Is the app **On** (switch at the top right, or the tray menu)?
- Is **Lightroom in front**? By default buttons only work in `lightroom.exe` (*Only active in program*).
- Is **DaVinci Resolve** running? The app then pauses (status *paused*) so Resolve can use the panel.
- No card on the overview? Plug the panel in again, or turn Bluetooth off and on. Close other programs that may hold the panel (Resolve, other controller tools).
- *Sign-in failed* on the card: unplug and reconnect; the panel has to accept the sign-in handshake again.

## The wheel is too fast, too slow, or jumps

- Use **General → Jog wheel → Recommended values**, then fine-tune **Steps per turn** per function.
- For exposure: set **Per step** (e.g. `0.05`) for clean values, and leave **Acceleration** on for big changes.
- A small nudge after a pause does nothing: lower **Minimum resistance** (degrees).
- Accidental movement while pressing CAM keys: raise **Ignore after key press**, or toggle the wheel off with *LIVE O/WR*.

## Lightroom is slow to show the change

This is Lightroom re-rendering the photo. The app does not queue up turns, and the new value shows in the on-screen message right away. Speed-ups: Smart Previews for editing, GPU acceleration, fewer selected photos in Library. See [Lightroom plug-in → Speed](Lightroom-plug-in#speed).

## Lamps don't show the rating

Some panels have no lamps on the CAM buttons. The other lamps (JOG/SHTL/SCRL, the wheel mode) still work.

## Windows says the app is unsafe

The exe is not code-signed, so SmartScreen may warn. Click **More info → Run anyway**, or [build it yourself](Building-from-source).

## Settings window is blank

Install or repair the **Microsoft Edge WebView2 Runtime**.

## Log files

| | |
|---|---|
| App | `%APPDATA%\SpeedEditorLR2\log.txt` |
| Plug-in | `%APPDATA%\Adobe\Lightroom\Modules\SpeedEditorLR.lrplugin\SpeedEditorLR.log` |

Messages are in Dutch for now. When opening an issue, attach both logs and describe what you pressed or turned.
