package main

import (
	"fmt"
	"os"
	"os/exec"
	"time"

	"golang.org/x/term"
)

func runOpenAction() int {
	herdr := os.Getenv("HERDR_BIN_PATH")
	if herdr == "" {
		herdr = "herdr"
	}
	pluginID := os.Getenv("HERDR_PLUGIN_ID")
	if pluginID == "" {
		pluginID = "pavelzag.ricochet"
	}
	cmd := exec.Command(herdr, "plugin", "pane", "open", "--plugin", pluginID, "--entrypoint", "play")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return exitErr.ExitCode()
		}
		fmt.Fprintf(os.Stderr, "failed to open Ricochet pane: %v\n", err)
		return 1
	}
	return 0
}

func main() {
	for _, arg := range os.Args[1:] {
		if arg == "--open" {
			os.Exit(runOpenAction())
		}
	}

	if err := runGame(); err != nil {
		fmt.Fprintf(os.Stderr, "herdr-ricochet error: %v\n", err)
		os.Exit(1)
	}
}

func runGame() error {
	fd := int(os.Stdin.Fd())
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		return err
	}
	defer func() {
		// Disable SGR mouse + any-event tracking, show cursor, leave alt screen, restore raw mode.
		_, _ = os.Stdout.WriteString("\x1b[?1006l\x1b[?1003l\x1b[?1000l\x1b[?25h\x1b[?1049l")
		_ = term.Restore(fd, oldState)
	}()

	// Enter alt screen, hide cursor, enable SGR mouse tracking (clicks + motion).
	_, _ = os.Stdout.WriteString("\x1b[?1049h\x1b[?25l\x1b[?1000h\x1b[?1003h\x1b[?1006h\x1b[2J")

	termW, termH, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || termW <= 0 || termH <= 0 {
		termW, termH = 50, 32
	}

	layout := ComputeLayout(termW, termH)
	renderer := NewRenderer(termW, termH)
	game := NewGameWithBoot()

	inputCh := make(chan InputEvent, 128)
	startInputReader(inputCh)

	resizeCh := make(chan struct{}, 4)
	watchResize(resizeCh)

	const frameDur = time.Second / 60
	ticker := time.NewTicker(frameDur)
	defer ticker.Stop()

	inputState := &inputState{muteMouseMove: true}
	lastTick := time.Now()
	if err := renderer.Draw(game, layout); err != nil {
		return err
	}

	for {
		select {
		case <-resizeCh:
			if w, h, err := term.GetSize(int(os.Stdout.Fd())); err == nil && w > 0 && h > 0 {
				termW, termH = w, h
				layout = ComputeLayout(termW, termH)
				renderer.Resize(termW, termH)
			}

		case <-ticker.C:
			// Drain all queued input events before stepping physics.
		drainLoop:
			for {
				select {
				case ev := <-inputCh:
					if quit := handleInput(ev, game, layout, inputState); quit {
						return nil
					}
				default:
					break drainLoop
				}
			}

			now := time.Now()
			dt := now.Sub(lastTick).Seconds()
			lastTick = now

			game.Update(dt)
			if err := renderer.Draw(game, layout); err != nil {
				return err
			}
		}
	}
}

type inputState struct {
	muteMouseMove bool
	dragging      bool
	dragMoved     bool
	dragStartX    int
	dragStartY    int
}

func handleInput(ev InputEvent, g *Game, l Layout, st *inputState) bool {
	if ev.Mouse != MouseNone {
		bx, by, ok := l.MouseToBoard(ev.MouseX, ev.MouseY)
		switch ev.Mouse {
		case MouseMove:
			if g.Phase == PhaseAiming && st.dragging && ok {
				dx := ev.MouseX - st.dragStartX
				dy := ev.MouseY - st.dragStartY
				if dx*dx+dy*dy >= 4 {
					st.dragMoved = true
				}
				if st.dragMoved {
					g.AimToward(bx, by)
				}
			} else if g.Phase == PhaseAiming && !st.muteMouseMove && ok {
				g.AimToward(bx, by)
			}
		case MouseDown:
			if g.Phase == PhaseAiming && ok {
				st.dragging = true
				st.dragMoved = false
				st.dragStartX = ev.MouseX
				st.dragStartY = ev.MouseY
			}
		case MouseUp:
			wasMoved := st.dragging && st.dragMoved
			st.dragging = false
			st.dragMoved = false
			if g.Phase == PhaseAiming && wasMoved && ok {
				g.AimToward(bx, by)
				g.Shoot()
			}
		}
		return false
	}

	step := 0.018
	if ev.Shift {
		step = 0.006
	}

	switch ev.Key {
	case KeyCtrlC:
		return true
	case KeyEsc:
		if g.Phase == PhaseAiming || g.Phase == PhaseShooting || g.Phase == PhaseGameOver {
			g.EnterMenu(true)
			return false
		}
		return true
	case KeyLeft:
		g.AdjustAim(-step)
	case KeyRight:
		g.AdjustAim(step)
	case KeyUp:
		g.AdjustElevation(step)
	case KeyDown:
		g.AdjustElevation(-step)
	case KeyEnter:
		switch g.Phase {
		case PhaseBoot:
			g.FinishBoot()
		case PhaseMenu:
			g.Restart()
		case PhaseAiming:
			g.Shoot()
		case PhaseShooting:
			g.CycleSpeed()
		case PhaseGameOver:
			if g.Continues < MaxContinues {
				g.Continue()
			} else {
				g.EnterMenu(true)
			}
		}
	case KeyChar:
		switch ev.Rune {
		case 'q', 'Q':
			if g.Phase == PhaseAiming || g.Phase == PhaseShooting || g.Phase == PhaseGameOver {
				g.EnterMenu(true)
				return false
			}
			return true
		case ' ':
			switch g.Phase {
			case PhaseBoot:
				g.FinishBoot()
			case PhaseMenu:
				g.Restart()
			case PhaseAiming:
				g.Shoot()
			case PhaseShooting:
				g.CycleSpeed()
			case PhaseGameOver:
				g.EnterMenu(true)
			}
		case 'r', 'R':
			if g.Phase != PhaseBoot && g.Phase != PhaseMenu {
				g.Restart()
			}
		case 'c', 'C':
			g.Continue()
		case 'a', 'A', 'h', 'H':
			g.AdjustAim(-step)
		case 'd', 'D', 'l', 'L':
			g.AdjustAim(step)
		case 'w', 'W', 'k', 'K':
			g.AdjustElevation(step)
		case 's', 'S', 'j', 'J':
			g.AdjustElevation(-step)
		case ',':
			g.AdjustAim(-0.006)
		case '.':
			g.AdjustAim(0.006)
		case 'm', 'M':
			st.muteMouseMove = !st.muteMouseMove
		case '1', '2', '3', '4', '5', '6', '7', '8', '9':
			g.SetStyle(int(ev.Rune - '0'))
		case 'f', 'F':
			if g.Phase == PhaseShooting {
				g.CycleSpeed()
			}
		case 'b', 'B':
			g.RecallBalls()
		}
	}
	return false
}
