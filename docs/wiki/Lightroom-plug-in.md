# Lightroom plug-in

The app talks to Lightroom in two ways:

1. **Keyboard shortcuts** for everything Lightroom has a shortcut for (ratings, flags, views, ...). These work without the plug-in.
2. The **Speed Editor LR plug-in** for what shortcuts cannot do well: changing sliders by an exact amount, and telling the app what Lightroom is doing.

## What the plug-in does

| | |
|---|---|
| **Sliders in Develop** | directly through Lightroom's develop controller; immediate and exact |
| **Sliders in Library** | on **all selected photos**, each from its own value, like *Quick Develop*. Every change is one undo step (*Speed Editor: Exposure*). |
| **Reports back** | module, rating, colour label and flag of the active photo, so the page switches by itself and the lamps can follow the photo |
| **Values on screen** | the new value (e.g. *Exposure +0.35*) appears immediately, even while Lightroom is still rendering |

Turning the wheel quickly never builds a queue: all turns are added up and applied in one go per slider. When Lightroom is busy, the next update simply contains more steps.

## Install and update

The app installs the plug-in by itself (also after an update) to:

```
%APPDATA%\Adobe\Lightroom\Modules\SpeedEditorLR.lrplugin
```

Lightroom loads plug-ins from that folder automatically. After an install or update:

- **restart Lightroom**, or
- **File → Plug-in Manager → Speed Editor LR → Reload Plug-in**.

The overview shows the state under **Connections → Lightroom Classic**, with a **Reinstall** button. Lightroom also shows *Speed Editor LR 2.x active* briefly at start-up.

## Status window inside Lightroom

**Library → Plug-in Extras → Speed Editor LR – status** (also under *File → Plug-in Extras*) shows the plug-in version, whether the app is connected, and the last messages.

## Speed

Lightroom has to re-render the preview after every change; with raw files that can take a moment. To make it faster:

- **Preferences → Performance → Use Smart Previews instead of Originals for image editing**, then build Smart Previews (*Library → Previews → Build Smart Previews*);
- **Use Graphics Processor**: *Auto* or *Custom*;
- in Library, select only the photos you really want to change.

## Log file

`%APPDATA%\Adobe\Lightroom\Modules\SpeedEditorLR.lrplugin\SpeedEditorLR.log`: start-up, connection, errors, and how long a Library change took when it was slow. Log messages are in Dutch for now.
