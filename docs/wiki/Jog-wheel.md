# Jog wheel

![Wheel settings](https://github.com/catmurdock/resolve-panels-lightroom/raw/main/docs/images/wheel.png)

## Wheel functions

**SHTL**, **JOG** and **SCRL** each hold a wheel function. Press one to switch; its lamp shows which one is active. Every page (General, Library, Develop, Other) can have its own three. Pick one from the **Wheel function** list, or build your own:

| Field | Meaning |
|---|---|
| **Name** | shown in on-screen messages |
| **Left / Right** | action when turning left / right: a key (`Left`, `Ctrl+-`) or a plug-in action (`lr:dec:Exposure:0.05`) |
| **Per step** | plug-in sliders only: a fixed value per step, e.g. `0.05`. Empty = Lightroom's own step size. |
| **Steps per turn** | how often something happens in one full turn of the wheel |
| **Min. ms** | the shortest time between two steps |
| **Acceleration** | turning slowly = normal steps; faster = bigger steps, up to 5× |

## Precise sliders

For plug-in sliders (`lr:inc` / `lr:dec`) the wheel works on **distance**: the same turn always gives the same result, and nothing is thrown away. With a fixed **per step** value, the result is **snapped to that grid**: with 0.05, Exposure goes 0.33 → 0.35 → 0.40, or 0.33 → 0.30 the other way. You always land on clean values.

Example: Exposure, 0.05 per step, 40 steps per turn → **2 stops per full turn**, one step every 9°.

**Acceleration** depends on how fast you turn:

| Speed | Step size |
|---|---|
| up to 45° per second | ×1 (precise) |
| 90° per second | ×2 |
| 225° per second and faster | ×5 |

It stays on the grid when accelerating.

## Keyboard functions

For functions that send keys (browse photos, zoom, ...) extra turning **is** thrown away once the *Min. ms* limit is reached, so Lightroom never falls behind. A fast spin does not make you scroll through hundreds of photos.

## Minimum resistance and accidental touches

Two settings under **General → Jog wheel** protect against bumping the wheel:

- **Minimum resistance** (degrees). After a short rest (0.4 s), you must turn at least this far before anything happens. Default 4°. It is **not** used for hold + wheel.
- **Ignore after key press** (ms). Wheel movement right after pressing or releasing a button is ignored. Default 400 ms. Handy for the CAM keys right next to the wheel.

Also: **Use jog wheel** (off = the wheel does nothing), **Reverse wheel direction**, and the `wheel:toggle` action (*LIVE O/WR* in the smart layout).

## Recommended values

**General → Jog wheel → Recommended values** sets every wheel function at once to:

| Function | Steps per turn |
|---|---|
| Browse photos | 24 (15° per photo) |
| Browse fast | 48 |
| Zoom | 8 |
| Select slider | 12 |
| Exposure with fixed steps | 2 stops per turn |
| Other plug-in sliders | 40 |
| Stars | 6 |
| Minimum resistance | 4° |

## Calibration (optional)

The Speed Editor reports **360 units per tick** and about **3600 ticks per turn** (≈ 1,296,000 units). The app uses that by default, so calibration is not needed. To measure your own panel: **General → Jog wheel → Calibrate**, put a mark (e.g. the finger hole) at the top, turn **exactly one turn in one direction**, then **Save**. A measurement more than 25% off is refused (usually from turning back and forth).
