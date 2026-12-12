// Copyright (C) 2026 Christophe Pallier
//
// SPDX-License-Identifier: Apache-2.0

package main

import "github.com/Zyko0/go-sdl3/sdl"

// keyDown / keyJustPressed read the harness keyboard snapshot (held and
// rising-edge). Pressed is edge-detected against the previous frame, so unlike
// the original it is safe to call more than once per frame.
func keyDown(sc sdl.Scancode) bool        { return app.Keyboard.Held(sc) }
func keyJustPressed(sc sdl.Scancode) bool { return app.Keyboard.Pressed(sc) }

// padDeadZone is how far the left stick must be pushed to count as a
// direction (the same value as the Volume 2 ports' joystick dead-zone).
const padDeadZone = 0.6

// The gamepad (one controller, for player 1): the d-pad, or the left stick past
// the dead-zone, as digital directions; either face button (A/B) as a button.
func padLeft() bool          { return app.Gamepad.Left() || app.Gamepad.AxisX() <= -padDeadZone }
func padRight() bool         { return app.Gamepad.Right() || app.Gamepad.AxisX() >= padDeadZone }
func padUp() bool            { return app.Gamepad.Up() || app.Gamepad.AxisY() <= -padDeadZone }
func padDown() bool          { return app.Gamepad.Down() || app.Gamepad.AxisY() >= padDeadZone }
func padButtonPressed() bool { return app.Gamepad.Button0Pressed() || app.Gamepad.Button1Pressed() }

// padMenuPrev is the gamepad's vertical direction at the last padMenuMove call.
var padMenuPrev int

// padMenuMove returns -1/1 when the gamepad is newly pushed up/down, else 0, so
// a push moves the menu selection once, like a key press, not every frame.
func padMenuMove() int {
	d := 0
	if padUp() {
		d = -1
	} else if padDown() {
		d = 1
	}
	moved := 0
	if d != padMenuPrev {
		moved = d
	}
	padMenuPrev = d
	return moved
}

// startPressed reports a fresh press of a menu start key — Space, Enter or a
// gamepad face button.
func startPressed() bool {
	return keyJustPressed(sdl.SCANCODE_SPACE) ||
		keyJustPressed(sdl.SCANCODE_RETURN) ||
		keyJustPressed(sdl.SCANCODE_KP_ENTER) ||
		padButtonPressed()
}

// Controls maps one player's keys and reports movement/shoot intents. Player 1
// can also use the gamepad (pad).
type Controls struct {
	up, down, left, right, shootKey sdl.Scancode
	pad                             bool
}

func NewControls(playerNum int) *Controls {
	if playerNum == 0 {
		return &Controls{
			up: sdl.SCANCODE_UP, down: sdl.SCANCODE_DOWN,
			left: sdl.SCANCODE_LEFT, right: sdl.SCANCODE_RIGHT,
			shootKey: sdl.SCANCODE_SPACE,
			pad:      true,
		}
	}
	return &Controls{
		up: sdl.SCANCODE_W, down: sdl.SCANCODE_S,
		left: sdl.SCANCODE_A, right: sdl.SCANCODE_D,
		shootKey: sdl.SCANCODE_LSHIFT,
	}
}

// move returns the movement vector for the held direction keys, scaled by speed.
func (c *Controls) move(speed float64) Vec2 {
	dx, dy := 0.0, 0.0
	if keyDown(c.left) || (c.pad && padLeft()) {
		dx = -1
	} else if keyDown(c.right) || (c.pad && padRight()) {
		dx = 1
	}
	if keyDown(c.up) || (c.pad && padUp()) {
		dy = -1
	} else if keyDown(c.down) || (c.pad && padDown()) {
		dy = 1
	}
	return Vec2{dx, dy}.Mul(speed)
}

func (c *Controls) shoot() bool {
	return keyJustPressed(c.shootKey) || (c.pad && padButtonPressed())
}
