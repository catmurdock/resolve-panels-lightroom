# Devices

## Device cards

Every connected panel gets a card on the overview:

- top left: **connection** (USB or Bluetooth) and status (*Active*, *Connecting…*, *Sign-in failed*, *Connection lost*);
- top right: **battery** (red at 15% or less, green while charging);
- **⋯** menu: *Open settings*, *Blink lights*, *Rename*.

The battery is read as soon as the panel connects, and the last known level is remembered, so it shows right away after a restart. Below 15% you get an on-screen warning.

The tray icon tooltip and menu show the same: status, page, connection and battery (the lowest one with several panels).

## Several panels

Every connected Speed Editor works at the same time, each with its own buttons, wheel and lamps; the settings are shared. To tell them apart:

- press a button: that panel's card lights up;
- **⋯ → Blink lights**: all lamps of that panel blink for 3 seconds;
- **⋯ → Rename**, e.g. *Desk* or *Laptop*.

The same panel connected over USB **and** Bluetooth is shown once when Windows reports its serial number; otherwise it may appear twice.

## Other Blackmagic hardware

The app recognises these by their USB product ID and shows a grey card *Recognised, but this device is not supported yet*. It does not open them.

| Device | Product IDs | Notes |
|---|---|---|
| Speed Editor | `1EDB:DA0E` | supported |
| Editor Keyboard | `1EDB:DA0B`, `1EDB:DA10` | same protocol family as the Speed Editor (CommandPost supports both), different key codes |
| Replay Editor | `1EDB:DA11` | |

The Micro, Mini and Advanced colour panels are not recognised: their protocol is not publicly documented.

## Adding support for another panel

Help is welcome, especially from someone who owns the panel:

1. In `devtypes.go`, set `Supported: true` for the type (the product IDs are already there).
2. Log what it sends: in `session()` (`devices.go`) log every report, e.g. `logf("%x", rep)`. The Editor Keyboard is expected to use the same sign-in, wheel report `0x03`, button report `0x04` and battery report `0x07`, with other key codes.
3. Record the key codes and lamps per type (now `keyNames` / `ledBits` in `speededitor.go`).
4. Give the type its own layout in the settings window (`LAYOUT` in `settings.html`) and its own default buttons (`config.go`).
5. Add an illustration for the card: `ill(type)` in `settings.html`.

Open an issue with the logged reports if you want to start.
