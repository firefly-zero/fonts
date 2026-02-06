package main

import (
	"github.com/firefly-zero/firefly-go/firefly"
)

type Font struct {
	name string
	file firefly.Font
}

var fonts = []*Font{
	{name: "eg_4x6"},
	{name: "eg_5x7"},
	{name: "eg_5x8"},
	{name: "eg_6x9"},
	{name: "eg_6x10"},
	{name: "eg_6x12"},
	{name: "eg_6x13"},
	{name: "eg_7x13"},
	{name: "eg_7x14"},
	{name: "eg_8x13"},
	{name: "eg_9x15"},
	{name: "eg_9x18"},
	{name: "eg_10x20"},
	{name: "ibm437b_8x8"},
	{name: "ibm437r_8x8"},
	{name: "kenney_11x14"},
	{name: "kenney_16x16"},
	{name: "mem_4x4"},
	{name: "mem_4x5"},
	{name: "mem_5x5"},
	{name: "pico8_4x6"},
	{name: "profont_5x10"},
}

const sample = `
The quick brown fox jumps over the lazy dog.
Quick nymph bugs vex fjord waltz.
Waltz, bad nymph, for quick jigs vex.
Glib jocks quiz nymph to vex dwarf.
Sphinx of black quartz, judge my vow.
How quickly daft jumping zebras vex!
The five boxing wizards jump quickly.
Jackdaws love my big sphinx of quartz.
In 1977, Joseph Weisbecker released COSMAC VIP. It was a personal computer designed
for writing and playing video games. The whole idea of video games was quite new.
Tetris was created only in 1985 (8 years after COSMAC VIP). Pong was released in 1972,
but it was an arcade game, and you would play it on a special big machine designed to
run just this one thing. The idea of a computer that is designed for games and can be
used to both write and play them was big. COSMAC VIP was powered by CHIP-8. It’s a
programming language designed to be easy to use (and to learn) and to consume very
little memory. It’s an interpreted language, which means you can write a command
(or modify existing code), press a button, and immediately see the result on the screen.
There is no long compilation step or going between computers. CHIP-8 was very fun to
use and it still has a small but passionate community of people writing games for it.
COSMAC VIP also included several games created by Joyce Weisbecker, the daughter of COSMAC’s creator. Most likely, she is the first woman video game developer in history.
We happened to be born decades after CHIP-8 and all these early computers. So, for us,
all this old tech, retro games, and early programming languages is more of a fascinating
archeological discovery than a childhood memory. And we love them not out of nostalgia
but out of appreciation of the engineering beauty, minimalism, and creativity that the
constraints of the time sparkled.
`

// App state.
var (
	index   int
	oldPad  firefly.DPad4
	oldBtns firefly.Buttons
	bg      firefly.Color = firefly.ColorWhite
	fg      firefly.Color = firefly.ColorBlack
)

func init() {
	firefly.Boot = boot
	firefly.Update = update
	firefly.Render = render
}

func boot() {
	for _, font := range fonts {
		font.file = firefly.LoadFont(font.name, nil)
	}
}

func update() {
	handlePad()
	handleButtons()
}

func handlePad() {
	pad, _ := firefly.ReadPad(firefly.Combined)
	dpad := pad.DPad4()
	pressed := dpad.JustPressed(oldPad)
	switch pressed {
	case firefly.DPad4Up, firefly.DPad4Left:
		index--
		if index < 0 {
			index = len(fonts) - 1
		}
	case firefly.DPad4Down, firefly.DPad4Right:
		index++
		if index > len(fonts)-1 {
			index = 0
		}
	}
	oldPad = dpad
}

func handleButtons() {
	btns := firefly.ReadButtons(firefly.Combined)
	pressed := btns.JustPressed(oldBtns)
	if pressed.S {
		fg++
		if fg == bg {
			fg++
		}
	}
	if pressed.N {
		fg--
		if fg == bg {
			fg--
		}
	}
	if pressed.W {
		bg--
		if fg == bg {
			bg--
		}
	}
	if pressed.E {
		bg++
		if fg == bg {
			bg++
		}
	}
	wrapColors()
	oldBtns = btns
}

func wrapColors() {
	if fg > 100 || fg == 0 {
		fg = 15
	}
	if fg > 15 {
		fg = 1
	}
	if bg > 100 || bg == 0 {
		bg = 15
	}
	if bg > 15 {
		bg = 1
	}
}

func render() {
	const margin = 4

	firefly.ClearScreen(bg)
	font := fonts[index]
	// w := font.file.CharWidth()
	h := font.file.CharHeight()
	font.file.Draw(font.name, firefly.P(margin, h+margin), fg)
	font.file.Draw(sample, firefly.P(margin, h+margin), fg)
}
