# herdr-ricochet

**Ricochet** — a smooth 60 FPS arcade brick-breaker plugin for [Herdr](https://herdr.dev), written in Go by Pavel Zagalsky (`zagalsky@gmail.com`).

## Requirements

- [Go](https://go.dev/) 1.24+ (used by `[[build]]` during `herdr plugin install`)

## Features

- **Braille sub-pixel rendering** (`2×4` dots per terminal cell) for smooth ball physics, motion trails, and impact particles
- **Tactical Cyber HUD Main Menu** with last-run summary, `Space` to start, and return-to-menu after Game Over
- **9 ball & trail styles** (`1`–`9`): Classic, Fire, Laser, Rainbow, Plasma, Matrix, Solar, Retro, Ghost
- **Up to 5 continues** per run (clears bottom 3 rows), `1× / 2× / 4×` fast-forward, and `B` early ball recall
- **Keyboard + safe mouse controls** (`←/→/↑/↓` with `Shift` fine-aim, drag-to-shoot) and saved best-round tracking in `HERDR_PLUGIN_STATE_DIR`
- **Popup & split modes**: launches as a centered floating popup by default (`play`), or in a tiled split (`play-split`)

## Install from Marketplace / GitHub

```bash
herdr plugin install pavelzag/herdr-ricochet
```

Or link locally:

```bash
go build -o herdr-ricochet .
herdr plugin link /Users/pavelzagalsky/Projects/herdr-ricochet
```

## Launch

```bash
# Floating popup modal
herdr plugin pane open --plugin pavelzag.ricochet --entrypoint play

# Tiled split pane
herdr plugin pane open --plugin pavelzag.ricochet --entrypoint play-split
```

Optional keybinding in Herdr `config.toml`:

```toml
[[keys.command]]
key = "prefix+g"
type = "plugin_action"
command = "pavelzag.ricochet.open"
description = "play ricochet"
```
