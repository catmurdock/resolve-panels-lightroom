# Customizing buttons

Click a button in the settings window, or press it on the Speed Editor. On the right you get the editor with three tabs: **Press**, **Long press** and **Hold + wheel**.

![Button editor](https://github.com/catmurdock/resolve-panels-lightroom/raw/main/docs/images/button.png)

- **Pick an action** from the list (grouped: rating, flags, labels, navigation, view, develop, plug-in sliders, page and wheel, ...).
- Or **record a key combination**: click *Record* and press the keys.
- Or type it into the field (see the reference below).
- **✕ Clear** removes the action.
- **↺ Default for this button** appears when the button differs from the default; it resets only that button on that page.
- On a page other than *General*, changing a button gives it an **own setting for this page**; **↺ Back to General** removes that again.

## Press, long press, hold + wheel

- **Press:** runs when you press the button. If the button also has *hold + wheel*, it runs when you let go without turning.
- **Long press:** runs after holding for *Long press after* ms (default 450). The press action is then skipped.
- **Hold + wheel:** while held, the wheel runs this function instead of the active wheel function. Same fields as a [wheel function](Jog-wheel#wheel-functions).

## Action reference

### Keys

`Key` or `Modifier+Key`, for example `P`, `Shift+3`, `Ctrl+Shift+C`, `Ctrl+[`, `Left`, `F5`.

| | |
|---|---|
| Modifiers | `Ctrl`, `Shift`, `Alt`, `Win` |
| Letters and digits | `A`–`Z`, `0`–`9` |
| Function keys | `F1`–`F24` |
| Navigation | `Left`, `Right`, `Up`, `Down`, `Home`, `End`, `PageUp`, `PageDown` |
| Other | `Space`, `Enter`, `Esc`, `Tab`, `Backspace`, `Delete`, `Insert`, `CapsLock` |
| Symbols | `;` `=` `,` `-` `.` `/` `` ` `` `[` `\` `]` `'` |

`Ctrl++` is not possible (use `Ctrl+=`, which Lightroom treats the same).

### Macros

Several actions separated by `;`, up to 8, run one after the other:

```
P;Right          pick and go to the next photo
Shift+5;page:develop
```

### Pages and wheel

| Action | Does |
|---|---|
| `page:next` | next page (General → Library → Develop → Other) |
| `page:global`, `page:library`, `page:develop`, `page:other` | go to that page (until Lightroom changes module) |
| `page:auto` | follow Lightroom's module again |
| `wheel:toggle`, `wheel:on`, `wheel:off` | jog wheel on/off |

### Lightroom plug-in

Needs the [Lightroom plug-in](Lightroom-plug-in). Without it, the app falls back to keyboard shortcuts where possible and shows a message.

| Action | Does |
|---|---|
| `lr:inc:<Slider>` / `lr:dec:<Slider>` | slider one step up / down (Lightroom's own step) |
| `lr:inc:<Slider>:<value>` | slider up by a fixed value, snapped to that grid, e.g. `lr:inc:Exposure:0.05` |
| `lr:reset:<Slider>` | slider to its default |
| `lr:cmd:autotone` | Auto tone |
| `lr:cmd:autowb` | Auto white balance |
| `lr:cmd:resetall` | Reset all develop settings |
| `lr:module:<name>` | switch module: `library`, `develop`, `map`, `book`, `slideshow`, `print`, `web` |

Sliders: `Exposure`, `Contrast`, `Highlights`, `Shadows`, `Whites`, `Blacks`, `Temperature`, `Tint`, `Texture`, `Clarity`, `Dehaze`, `Vibrance`, `Saturation`.

> `lr:cmd:*` commands switch Lightroom to Develop first. In Library, use the keyboard shortcut `Ctrl+U` for auto tone instead.

## Saving and sharing

- Settings save automatically to `%APPDATA%\SpeedEditorLR2\config.json`.
- **Export** writes them to a file of your choice, **Import** reads one back.
- **Restore defaults** resets everything; individual settings have their own **↺ default** link.
