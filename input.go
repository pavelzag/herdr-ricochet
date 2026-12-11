package main

import (
	"os"
	"strconv"
	"strings"
)

type KeyKind int

const (
	KeyNone KeyKind = iota
	KeyChar
	KeyLeft
	KeyRight
	KeyUp
	KeyDown
	KeyEnter
	KeyEsc
	KeyCtrlC
)

type MouseKind int

const (
	MouseNone MouseKind = iota
	MouseMove
	MouseDown
	MouseUp
)

type InputEvent struct {
	Key    KeyKind
	Rune   rune
	Shift  bool
	Mouse  MouseKind
	MouseX int
	MouseY int
}

func startInputReader(ch chan<- InputEvent) {
	go func() {
		buf := make([]byte, 256)
		var pending []byte
		for {
			n, err := os.Stdin.Read(buf)
			if err != nil || n == 0 {
				return
			}
			pending = append(pending, buf[:n]...)
			for len(pending) > 0 {
				ev, consumed := parseNextEvent(pending)
				if consumed == 0 {
					// Incomplete escape sequence; wait for more bytes, unless buffer grows large.
					if len(pending) > 32 {
						pending = pending[1:]
						continue
					}
					break
				}
				pending = pending[consumed:]
				if ev.Key != KeyNone || ev.Mouse != MouseNone {
					ch <- ev
				}
			}
		}
	}()
}

func parseNextEvent(b []byte) (InputEvent, int) {
	if len(b) == 0 {
		return InputEvent{}, 0
	}
	c := b[0]
	if c == 0x03 {
		return InputEvent{Key: KeyCtrlC}, 1
	}
	if c == '\r' || c == '\n' {
		return InputEvent{Key: KeyEnter}, 1
	}
	if c != 0x1b {
		if c >= 0x20 && c < 0x7f {
			shift := c >= 'A' && c <= 'Z'
			return InputEvent{Key: KeyChar, Rune: rune(c), Shift: shift}, 1
		}
		return InputEvent{}, 1
	}

	// Escape sequence
	if len(b) == 1 {
		return InputEvent{Key: KeyEsc}, 1
	}
	if b[1] != '[' && b[1] != 'O' {
		return InputEvent{Key: KeyEsc}, 1
	}
	if b[1] == 'O' {
		if len(b) < 3 {
			return InputEvent{}, 0
		}
		switch b[2] {
		case 'D':
			return InputEvent{Key: KeyLeft}, 3
		case 'C':
			return InputEvent{Key: KeyRight}, 3
		case 'A':
			return InputEvent{Key: KeyUp}, 3
		case 'B':
			return InputEvent{Key: KeyDown}, 3
		}
		return InputEvent{}, 3
	}

	// CSI sequence: \x1b[ ... <final byte 0x40..0x7E>
	// SGR mouse: \x1b[<btn;x;yM or m
	if len(b) >= 3 && b[2] == '<' {
		for i := 3; i < len(b); i++ {
			if b[i] == 'M' || b[i] == 'm' {
				ev := parseSGRMouse(string(b[3:i]), b[i] == 'M')
				return ev, i + 1
			}
		}
		return InputEvent{}, 0
	}

	for i := 2; i < len(b); i++ {
		if b[i] >= 0x40 && b[i] <= 0x7e {
			seq := string(b[2 : i+1])
			return parseCSI(seq), i + 1
		}
	}
	return InputEvent{}, 0
}

func parseCSI(seq string) InputEvent {
	if len(seq) == 0 {
		return InputEvent{}
	}
	final := seq[len(seq)-1]
	params := seq[:len(seq)-1]
	shift := strings.Contains(params, ";2")
	switch final {
	case 'D':
		return InputEvent{Key: KeyLeft, Shift: shift}
	case 'C':
		return InputEvent{Key: KeyRight, Shift: shift}
	case 'A':
		return InputEvent{Key: KeyUp, Shift: shift}
	case 'B':
		return InputEvent{Key: KeyDown, Shift: shift}
	}
	return InputEvent{}
}

func parseSGRMouse(body string, pressed bool) InputEvent {
	parts := strings.Split(body, ";")
	if len(parts) != 3 {
		return InputEvent{}
	}
	btn, err1 := strconv.Atoi(parts[0])
	mx, err2 := strconv.Atoi(parts[1])
	my, err3 := strconv.Atoi(parts[2])
	if err1 != nil || err2 != nil || err3 != nil {
		return InputEvent{}
	}
	x := mx - 1
	y := my - 1

	isMotion := (btn & 32) != 0
	baseBtn := btn & 3
	if isMotion {
		return InputEvent{Mouse: MouseMove, MouseX: x, MouseY: y}
	}
	if baseBtn == 0 {
		if pressed {
			return InputEvent{Mouse: MouseDown, MouseX: x, MouseY: y}
		}
		return InputEvent{Mouse: MouseUp, MouseX: x, MouseY: y}
	}
	return InputEvent{}
}
