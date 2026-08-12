# Eggzy — Go port

[![Latest release](https://img.shields.io/github/v/release/chrplr/eggzy-go)](https://github.com/chrplr/eggzy-go/releases/latest)

**▶ Play it in your browser: <https://chrplr.github.io/eggzy-go/>**

A Go re-implementation of the Pygame Zero game **Eggzy** from *Code the Classics
Volume 2* (Raspberry Pi Press), built on
[go-sdl3](https://github.com/Zyko0/go-sdl3) and the
[pgzgo](https://github.com/chrplr/pgzgo) harness.

All images, sounds and music are embedded, so `go build` produces a single
self-contained binary that needs no asset files at run time.

## Controls

| Action | Keyboard | Gamepad |
|--------|----------|---------|
| Move   | Arrow keys | D-pad or left stick |
| Jump   | Space / Enter | A |
| Dash   | Z | B |
| Start  | Space / Enter | A |
| Quit   | Esc | Start |

Gamepad support is native-only; the in-browser build is keyboard-only.

**Playing on a non-US keyboard?** The game reads *physical key positions* (US QWERTY layout), not the printed letters — so on an AZERTY or QWERTZ keyboard a labelled key may sit somewhere else. Find each key on the picture below and press the same spot on your own board.

![Keyboard controls for Eggzy](keyboard.svg)

## How to play

**The goal.** In each level, **collect all the gems** to unlock the exit door, then reach the door to move on. The levels loop endlessly and get harder each time around.

**Race the clock.** A countdown timer at the top of the screen is your lifeline — when it hits zero, the game is over. Every gem you grab tops the timer up, so collecting them keeps you alive as well as opening the door. There are no lives; the clock is the only thing that ends your run.

**Moving.** Run and **jump** with the movement keys; press jump again against a wall to **wall-jump** up narrow gaps, and **dash** for a quick burst of horizontal speed to cross gaps or reach far gems.

**Enemies.** **Stomp** enemies by landing on top of them. Touch one from the side or below and you're knocked back, losing momentum and precious seconds — so line up your jumps.

## Download

Prebuilt, self-contained binaries — no install, no dependencies, assets embedded.
Grab the latest for your platform:

- **Linux** (amd64) — [eggzy-linux-amd64.tar.gz](https://github.com/chrplr/eggzy-go/releases/latest/download/eggzy-linux-amd64.tar.gz)
- **macOS** (Apple Silicon) — [eggzy-macos-arm64.tar.gz](https://github.com/chrplr/eggzy-go/releases/latest/download/eggzy-macos-arm64.tar.gz)
- **Windows** (amd64) — [eggzy-windows-amd64.zip](https://github.com/chrplr/eggzy-go/releases/latest/download/eggzy-windows-amd64.zip)

All versions are on the [releases page](https://github.com/chrplr/eggzy-go/releases).

## Run

```sh
go run .
```

go-sdl3 bundles the SDL3, SDL3_image and SDL3_mixer libraries and extracts them at
startup, so no system SDL install is needed.

## Headless self-test

```sh
go run . -selftest   # steps the game logic without a window, then exits
```

## Provenance & license

Ported to Go from the Python original in *Code the Classics Volume 2*. The game
design and original assets are © their respective authors / Raspberry Pi Press.

The original Python code and assets are in Raspberry Pi Press's [Code the Classics — Volume 2](https://github.com/raspberrypipress/Code-the-Classics-Vol2) repository.

Copyright (C) 2026 Christophe Pallier.

The Go source code of this port is licensed under the [Apache License, Version 2.0](LICENSE)
(`SPDX-License-Identifier: Apache-2.0`). That licence covers the Go source only —
the game design and original assets remain © their respective authors /
Raspberry Pi Press.

See `Python_and_Go_implementation_comparison.md` for a walkthrough of how the port
maps onto the original.
