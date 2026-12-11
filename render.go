package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

var (
	bgOuter     = RGB{13, 16, 23}
	bgBoard     = RGB{9, 11, 17}
	borderFG    = RGB{58, 70, 94}
	textMuted   = RGB{130, 142, 168}
	textBright  = RGB{236, 242, 255}
	accentCyan  = RGB{72, 218, 255}
	accentGreen = RGB{98, 245, 165}
	accentGold  = RGB{252, 205, 72}
	accentRed   = RGB{245, 82, 98}
)

type Cell struct {
	Ch   rune
	FG   RGB
	BG   RGB
	Bold bool
}

func defaultCell() Cell {
	return Cell{Ch: ' ', FG: textBright, BG: bgOuter, Bold: false}
}

type Layout struct {
	TermW  int
	TermH  int
	BoardX int
	BoardY int
	BoardW int
	BoardH int
	CellW  int
	CellH  int
}

func ComputeLayout(termW, termH int) Layout {
	availW := max(termW-2, 0)
	availH := max(termH-5, 0)

	cellH := 3
	cellW := 6
	for _, h := range []int{4, 3, 2, 1} {
		w := h * 2
		if w*Cols <= availW && h*Rows <= availH {
			cellH = h
			cellW = w
			break
		}
		if h == 1 {
			cellH = max(availH/Rows, 1)
			cellW = max(availW/Cols, 3)
		}
	}

	boardW := min(cellW*Cols, max(availW, Cols*3))
	boardH := min(cellH*Rows, max(availH, Rows))
	boardX := max((termW-(boardW+2))/2, 0) + 1
	boardY := 2 + max((availH-boardH)/2, 0)

	return Layout{
		TermW:  termW,
		TermH:  termH,
		BoardX: boardX,
		BoardY: boardY,
		BoardW: boardW,
		BoardH: boardH,
		CellW:  cellW,
		CellH:  cellH,
	}
}

func (l Layout) MouseToBoard(mx, my int) (float64, float64, bool) {
	if l.BoardW <= 0 || l.BoardH <= 0 {
		return 0, 0, false
	}
	if mx < l.BoardX || mx >= l.BoardX+l.BoardW || my < l.BoardY || my >= l.BoardY+l.BoardH {
		return 0, 0, false
	}
	bx := (float64(mx-l.BoardX) + 0.5) / float64(l.BoardW) * float64(Cols)
	by := (float64(my-l.BoardY) + 0.5) / float64(l.BoardH) * float64(Rows)
	return bx, by, true
}

type Renderer struct {
	width     int
	height    int
	front     []Cell
	back      []Cell
	forceFull bool
	out       *bufio.Writer
	sb        strings.Builder
}

func NewRenderer(width, height int) *Renderer {
	r := &Renderer{
		out: bufio.NewWriterSize(os.Stdout, 64*1024),
	}
	r.Resize(width, height)
	return r
}

func (r *Renderer) Resize(width, height int) {
	r.width = max(width, 1)
	r.height = max(height, 1)
	n := r.width * r.height
	r.front = make([]Cell, n)
	r.back = make([]Cell, n)
	def := defaultCell()
	for i := range n {
		r.front[i] = def
		r.back[i] = def
	}
	r.forceFull = true
}

func (r *Renderer) clearBack() {
	def := defaultCell()
	for i := range r.back {
		r.back[i] = def
	}
}

func (r *Renderer) set(x, y int, ch rune, fg, bg RGB, bold bool) {
	if x < 0 || x >= r.width || y < 0 || y >= r.height {
		return
	}
	r.back[y*r.width+x] = Cell{Ch: ch, FG: fg, BG: bg, Bold: bold}
}

func (r *Renderer) writeStr(x, y int, s string, fg, bg RGB, bold bool) {
	i := 0
	for _, ch := range s {
		cx := x + i
		if cx >= r.width {
			break
		}
		r.set(cx, y, ch, fg, bg, bold)
		i++
	}
}

func (r *Renderer) Draw(g *Game, l Layout) error {
	if r.width != l.TermW || r.height != l.TermH {
		r.Resize(l.TermW, l.TermH)
	}
	r.clearBack()

	if l.TermW < 24 || l.TermH < 14 {
		msg := "Pane too small for Ricochet"
		x := max((l.TermW-len(msg))/2, 0)
		y := l.TermH / 2
		r.writeStr(x, y, msg, accentRed, bgOuter, true)
		return r.flush()
	}

	r.drawHUD(g, l)
	r.drawBoardFrame(g, l)
	r.drawBrailleLayer(g, l)
	if g.Phase != PhaseBoot && g.Phase != PhaseMenu {
		r.drawPickups(g, l)
		r.drawBricks(g, l)
		r.drawLauncher(g, l)
	}
	r.drawFooter(g, l)

	if g.Phase == PhaseBoot {
		r.drawBootSplash(g, l)
	} else if g.Phase == PhaseMenu {
		r.drawMainMenu(g, l)
	} else if g.Phase == PhaseGameOver {
		r.drawGameOver(g, l)
	}

	return r.flush()
}

type BallStyle struct {
	Name   string
	Accent RGB
	Ball   RGB
	Trail  []RGB
}

var ballStyles = [9]BallStyle{
	{Name: "Classic", Accent: RGB{72, 218, 255}, Ball: RGB{235, 248, 255}, Trail: []RGB{{72, 218, 255}, {48, 150, 210}}},
	{Name: "Fire", Accent: RGB{255, 123, 41}, Ball: RGB{255, 228, 107}, Trail: []RGB{{255, 132, 36}, {225, 55, 30}}},
	{Name: "Laser", Accent: RGB{255, 79, 216}, Ball: RGB{0, 245, 255}, Trail: []RGB{{255, 79, 216}, {157, 78, 221}}},
	{Name: "Rainbow", Accent: RGB{255, 110, 199}, Ball: RGB{255, 255, 255}, Trail: []RGB{{255, 77, 109}, {255, 180, 0}, {56, 229, 77}, {0, 187, 249}, {155, 93, 229}}},
	{Name: "Plasma", Accent: RGB{181, 123, 255}, Ball: RGB{233, 213, 255}, Trail: []RGB{{181, 123, 255}, {108, 48, 185}}},
	{Name: "Matrix", Accent: RGB{57, 255, 136}, Ball: RGB{128, 255, 170}, Trail: []RGB{{57, 255, 136}, {22, 156, 76}}},
	{Name: "Solar", Accent: RGB{255, 209, 71}, Ball: RGB{255, 243, 176}, Trail: []RGB{{255, 209, 71}, {251, 133, 0}}},
	{Name: "Retro", Accent: RGB{92, 225, 230}, Ball: RGB{255, 255, 255}, Trail: []RGB{{92, 225, 230}, {56, 136, 184}}},
	{Name: "Ghost", Accent: RGB{165, 180, 252}, Ball: RGB{224, 231, 255}, Trail: []RGB{{165, 180, 252}, {99, 102, 241}}},
}

func activeStyle(g *Game) BallStyle {
	idx := g.Style - 1
	if idx < 0 || idx >= len(ballStyles) {
		idx = 0
	}
	return ballStyles[idx]
}

func (r *Renderer) drawHUD(g *Game, l Layout) {
	hudY := max(l.BoardY-2, 0)
	leftX := max(l.BoardX-1, 0)
	totalW := l.BoardW + 2
	st := activeStyle(g)

	r.writeStr(leftX, hudY, " RICOCHET ", bgOuter, st.Accent, true)
	stats := fmt.Sprintf(" R%d ×%d HI %d %d:%s", g.Round, g.TotalBalls, g.BestRound, max(g.Style, 1), st.Name)
	r.writeStr(leftX+11, hudY, stats, textBright, bgOuter, true)

	if g.Phase == PhaseShooting {
		speedStr := fmt.Sprintf(" %dx ", g.SpeedMult)
		sx := leftX + max(totalW-len(speedStr), 0)
		badgeBG := RGB{46, 56, 76}
		badgeFG := textBright
		if g.SpeedMult == 2 {
			badgeBG = accentGold
			badgeFG = bgOuter
		} else if g.SpeedMult >= 4 {
			badgeBG = accentRed
			badgeFG = bgOuter
		}
		r.writeStr(sx, hudY, speedStr, badgeFG, badgeBG, true)
	} else {
		scoreStr := fmt.Sprintf("PTS %d", g.Score)
		sx := leftX + max(totalW-len(scoreStr), 0)
		r.writeStr(sx, hudY, scoreStr, textMuted, bgOuter, false)
	}
}

func (r *Renderer) drawBoardFrame(g *Game, l Layout) {
	x0 := l.BoardX - 1
	y0 := l.BoardY - 1
	x1 := l.BoardX + l.BoardW
	y1 := l.BoardY + l.BoardH

	bFG := borderFG
	if g.DangerActive() && int(g.AnimTime*5.0)%2 == 0 {
		bFG = accentRed
	}

	r.set(x0, y0, '╭', bFG, bgOuter, false)
	r.set(x1, y0, '╮', bFG, bgOuter, false)
	r.set(x0, y1, '╰', bFG, bgOuter, false)
	r.set(x1, y1, '╯', bFG, bgOuter, false)

	for x := x0 + 1; x < x1; x++ {
		r.set(x, y0, '─', bFG, bgOuter, false)
		r.set(x, y1, '─', bFG, bgOuter, false)
	}
	for y := y0 + 1; y < y1; y++ {
		r.set(x0, y, '│', bFG, bgOuter, false)
		r.set(x1, y, '│', bFG, bgOuter, false)
	}

	for y := l.BoardY; y < l.BoardY+l.BoardH; y++ {
		for x := l.BoardX; x < l.BoardX+l.BoardW; x++ {
			r.set(x, y, ' ', textBright, bgBoard, false)
		}
	}

	dangerY := l.BoardY + int(float64(Rows-1)/float64(Rows)*float64(l.BoardH))
	if dangerY > l.BoardY && dangerY < l.BoardY+l.BoardH {
		lineFG := RGB{28, 34, 48}
		if g.DangerActive() {
			lineFG = RGB{145, 42, 54}
		}
		for x := l.BoardX; x < l.BoardX+l.BoardW; x++ {
			if (x-l.BoardX)%2 == 0 {
				r.set(x, dangerY, '┈', lineFG, bgBoard, false)
			}
		}
	}
}

func (r *Renderer) drawBrailleLayer(g *Game, l Layout) {
	bw := l.BoardW
	bh := l.BoardH
	if bw <= 0 || bh <= 0 {
		return
	}
	dotW := bw * 2
	dotH := bh * 4

	masks := make([]uint8, bw*bh)
	prios := make([]uint8, bw*bh)
	colors := make([]RGB, bw*bh)

	plotDot := func(bx, by float64, prio uint8, color RGB) {
		if bx < 0 || bx >= float64(Cols) || by < 0 || by >= float64(Rows) {
			return
		}
		dx := int(math.Floor((bx / float64(Cols)) * float64(dotW)))
		dy := int(math.Floor((by / float64(Rows)) * float64(dotH)))
		if dx < 0 || dx >= dotW || dy < 0 || dy >= dotH {
			return
		}
		cx := dx / 2
		cy := dy / 4
		idx := cy*bw + cx
		masks[idx] |= brailleBit(dx%2, dy%4)
		if prio >= prios[idx] {
			prios[idx] = prio
			colors[idx] = color
		}
	}

	// 1. Aim preview
	st := activeStyle(g)
	if g.Phase == PhaseAiming {
		preview := g.ComputeAimPreview()
		total := max(len(preview), 1)
		for i, pt := range preview {
			if i%3 == 0 {
				fade := 1.0 - (float64(i)/float64(total))*0.55
				c := RGB{
					uint8(float64(st.Accent.R) * fade),
					uint8(float64(st.Accent.G) * fade),
					uint8(float64(st.Accent.B) * fade),
				}
				plotDot(pt.X, pt.Y, 1, c)
			}
		}
	}

	// 2. Particles
	for _, p := range g.Particles {
		alpha := clamp(p.Life/p.MaxLife, 0.15, 1.0)
		c := RGB{
			uint8(float64(p.Color.R) * alpha),
			uint8(float64(p.Color.G) * alpha),
			uint8(float64(p.Color.B) * alpha),
		}
		plotDot(p.X, p.Y, 2, c)
	}

	// 3. Balls + multi-point trails
	dotDX := float64(Cols) / float64(dotW)
	dotDY := float64(Rows) / float64(dotH)
	drawBalls := g.Balls
	if g.Phase == PhaseBoot || g.Phase == PhaseMenu {
		drawBalls = g.BootBalls
	}
	for _, ball := range drawBalls {
		if len(ball.Trail) >= 2 {
			for i := 0; i < len(ball.Trail)-1; i++ {
				a := ball.Trail[i]
				b := ball.Trail[i+1]
				for s := range 3 {
					u := float64(s) / 3.0
					t := (float64(i) + u) / float64(len(ball.Trail)-1)
					px := a.X + (b.X-a.X)*u
					py := a.Y + (b.Y-a.Y)*u
					cIdx := min(len(st.Trail)-1, int(t*float64(len(st.Trail))))
					plotDot(px, py, 3, st.Trail[cIdx])
				}
			}
		}

		const rad = 0.13
		for oy := -2; oy <= 2; oy++ {
			for ox := -2; ox <= 2; ox++ {
				if g.Style != 8 && ox*ox+oy*oy > 5 {
					continue
				}
				sx := float64(ox) * dotDX * 0.85
				sy := float64(oy) * dotDY * 0.85
				if g.Style == 8 || sx*sx+sy*sy <= rad*rad {
					plotDot(ball.X+sx, ball.Y+sy, 4, st.Ball)
				}
			}
		}
	}

	for cy := range bh {
		for cx := range bw {
			idx := cy*bw + cx
			m := masks[idx]
			if m != 0 {
				ch := rune(0x2800 + int(m))
				r.set(l.BoardX+cx, l.BoardY+cy, ch, colors[idx], bgBoard, prios[idx] >= 4)
			}
		}
	}
}

func (r *Renderer) drawPickups(g *Game, l Layout) {
	for _, p := range g.Pickups {
		cx := l.BoardX + p.Col*l.CellW + l.CellW/2
		cy := l.BoardY + p.Row*l.CellH + l.CellH/2
		fg := RGB{62, 185, 120}
		if math.Sin(p.Pulse)*0.5+0.5 > 0.45 {
			fg = accentGreen
		}
		if l.CellW >= 5 {
			r.writeStr(max(cx-1, l.BoardX), cy, "(+)", fg, bgBoard, true)
		} else {
			r.set(cx, cy, '◎', fg, bgBoard, true)
		}
	}
}

func (r *Renderer) drawBricks(g *Game, l Layout) {
	for _, b := range g.Bricks {
		base := BrickRGB(b.HP)
		flashT := clamp(b.Flash/0.085, 0, 1)
		tile := RGB{
			R: lerpU8(base.R, 255, flashT),
			G: lerpU8(base.G, 255, flashT),
			B: lerpU8(base.B, 255, flashT),
		}

		lum := 0.299*float64(tile.R) + 0.587*float64(tile.G) + 0.114*float64(tile.B)
		textFG := RGB{250, 252, 255}
		if lum > 155 {
			textFG = RGB{14, 17, 24}
		}

		x0 := l.BoardX + b.Col*l.CellW
		y0 := l.BoardY + b.Row*l.CellH
		w := l.CellW
		if l.CellW >= 5 {
			w--
		}
		h := l.CellH
		label := strconv.Itoa(b.HP)

		if h >= 3 {
			for dx := range w {
				r.set(x0+dx, y0, '▄', tile, bgBoard, false)
				for dy := 1; dy < h-1; dy++ {
					r.set(x0+dx, y0+dy, ' ', textFG, tile, true)
				}
				r.set(x0+dx, y0+h-1, '▀', tile, bgBoard, false)
			}
			midY := y0 + h/2
			tx := x0 + max((w-len(label))/2, 0)
			r.writeStr(tx, midY, label, textFG, tile, true)
		} else {
			for dy := range h {
				for dx := range w {
					r.set(x0+dx, y0+dy, ' ', textFG, tile, true)
				}
			}
			midY := y0 + h/2
			tx := x0 + max((w-len(label))/2, 0)
			r.writeStr(tx, midY, label, textFG, tile, true)
		}
	}
}

func (r *Renderer) drawLauncher(g *Game, l Layout) {
	lx := l.BoardX + int(clamp(math.Round((g.LaunchX/float64(Cols))*float64(l.BoardW)), 0, float64(max(l.BoardW-1, 0))))
	ly := l.BoardY + int(clamp(math.Round((FloorY/float64(Rows))*float64(l.BoardH)), 0, float64(max(l.BoardH-1, 0))))

	if g.Phase == PhaseAiming || g.BallsToLaunch > 0 {
		st := activeStyle(g)
		ch := '●'
		if g.Style == 8 {
			ch = '■'
		} else if g.Style == 7 {
			ch = '✦'
		} else if g.Style == 3 || g.Style == 6 {
			ch = '◎'
		}
		r.set(lx, ly, ch, st.Accent, bgBoard, true)
		rem := g.TotalBalls
		if g.Phase != PhaseAiming {
			rem = g.BallsToLaunch
		}
		tag := fmt.Sprintf("x%d", rem)
		tagX := min(lx+1, l.BoardX+max(l.BoardW-len(tag), 0))
		r.writeStr(tagX, ly, tag, textBright, bgBoard, true)

		if g.Phase == PhaseAiming {
			elevRad := -g.AimAngle
			if elevRad > math.Pi/2 {
				elevRad = math.Pi + g.AimAngle
			}
			elevDeg := int(math.Round(elevRad * 180.0 / math.Pi))
			dir := "↗"
			if math.Abs(g.AimAngle-(-math.Pi/2.0)) < 0.03 {
				dir = "↑"
			} else if g.AimAngle < -math.Pi/2.0 {
				dir = "↖"
			}
			angStr := fmt.Sprintf("%s %d°", dir, elevDeg)
			angX := l.BoardX + 1
			if g.LaunchX <= float64(Cols)*0.5 {
				angX = l.BoardX + max(l.BoardW-len([]rune(angStr))-1, 0)
			}
			r.writeStr(angX, ly, angStr, st.Accent, bgBoard, true)
		}
	}

	if g.NextLaunchX != nil {
		rx := l.BoardX + int(clamp(math.Round((*g.NextLaunchX/float64(Cols))*float64(l.BoardW)), 0, float64(max(l.BoardW-1, 0))))
		r.set(rx, ly, '◉', accentGreen, bgBoard, true)
	}
}

func (r *Renderer) drawFooter(g *Game, l Layout) {
	y := l.BoardY + l.BoardH + 1
	if y >= l.TermH {
		return
	}
	var hint string
	switch g.Phase {
	case PhaseBoot:
		hint = "by Pavel Zagalsky · zagalsky@gmail.com"
	case PhaseMenu:
		hint = "Space Play · 1-9 Style · Esc/Q Quit"
	case PhaseAiming:
		hint = "←/→/↑/↓ Aim · Space Shoot · 1-9 Style · Esc Menu"
	case PhaseShooting:
		hint = "Space/F Speed · B Recall · 1-9 Style · Esc Menu"
	case PhaseGameOver:
		if g.Continues < MaxContinues {
			hint = fmt.Sprintf("C/Enter Cont (%d left) · Space Menu", MaxContinues-g.Continues)
		} else {
			hint = "Space/Enter Main Menu · 1-9 Style"
		}
	}
	x := max((l.TermW-len([]rune(hint)))/2, 0)
	r.writeStr(x, y, hint, textMuted, bgOuter, false)
}

func (r *Renderer) drawMainMenu(g *Game, l Layout) {
	boxW := min(38, l.BoardW)
	boxH := min(13, l.BoardH)
	x0 := l.BoardX + (l.BoardW-boxW)/2
	y0 := l.BoardY + (l.BoardH-boxH)/2
	cardBG := RGB{18, 23, 36}
	st := activeStyle(g)

	for y := y0; y < y0+boxH; y++ {
		for x := x0; x < x0+boxW; x++ {
			r.set(x, y, ' ', textBright, cardBG, false)
		}
	}
	for x := x0; x < x0+boxW; x++ {
		r.set(x, y0, '─', borderFG, cardBG, false)
		r.set(x, y0+boxH-1, '─', borderFG, cardBG, false)
	}
	for y := y0; y < y0+boxH; y++ {
		r.set(x0, y, '│', borderFG, cardBG, false)
		r.set(x0+boxW-1, y, '│', borderFG, cardBG, false)
	}
	r.set(x0, y0, '╭', borderFG, cardBG, false)
	r.set(x0+boxW-1, y0, '╮', borderFG, cardBG, false)
	r.set(x0, y0+boxH-1, '╰', borderFG, cardBG, false)
	r.set(x0+boxW-1, y0+boxH-1, '╯', borderFG, cardBG, false)

	// Left accent rail
	r.set(x0+2, y0+1, '▌', st.Accent, cardBG, true)
	r.set(x0+2, y0+2, '▌', st.Accent, cardBG, true)
	r.writeStr(x0+4, y0+1, "RICOCHET", textBright, cardBG, true)
	r.writeStr(x0+4, y0+2, "Precision Brick Breaker", textMuted, cardBG, false)

	lastStr := "LAST: —"
	if g.LastRun != nil {
		lastStr = fmt.Sprintf("LAST: R%d · %d pts", g.LastRun.Round, g.LastRun.Score)
	}
	bestStr := fmt.Sprintf("BEST: R%d", g.BestRound)
	styleStr := fmt.Sprintf("STYLE %d:%s", max(g.Style, 1), st.Name)

	r.writeStr(x0+3, y0+4, lastStr, accentGreen, cardBG, true)
	r.writeStr(x0+3, y0+5, bestStr, accentGold, cardBG, true)
	r.writeStr(x0+3, y0+6, styleStr, st.Accent, cardBG, true)

	playBtn := " [ SPACE · START NEW RUN ] "
	r.writeStr(x0+max((boxW-len(playBtn))/2, 0), y0+8, playBtn, bgOuter, st.Accent, true)

	credit := "Pavel Zagalsky · zagalsky@gmail.com"
	r.writeStr(x0+max((boxW-len(credit))/2, 0), y0+max(boxH-2, 0), credit, textMuted, cardBG, false)
}

func (r *Renderer) drawBootSplash(g *Game, l Layout) {
	boxW := min(36, l.BoardW)
	boxH := min(10, l.BoardH)
	x0 := l.BoardX + (l.BoardW-boxW)/2
	y0 := l.BoardY + (l.BoardH-boxH)/2
	cardBG := RGB{18, 23, 36}
	st := activeStyle(g)

	for y := y0; y < y0+boxH; y++ {
		for x := x0; x < x0+boxW; x++ {
			r.set(x, y, ' ', textBright, cardBG, false)
		}
	}
	for x := x0; x < x0+boxW; x++ {
		r.set(x, y0, '─', st.Accent, cardBG, false)
		r.set(x, y0+boxH-1, '─', st.Accent, cardBG, false)
	}
	for y := y0; y < y0+boxH; y++ {
		r.set(x0, y, '│', st.Accent, cardBG, false)
		r.set(x0+boxW-1, y, '│', st.Accent, cardBG, false)
	}
	r.set(x0, y0, '╭', st.Accent, cardBG, false)
	r.set(x0+boxW-1, y0, '╮', st.Accent, cardBG, false)
	r.set(x0, y0+boxH-1, '╰', st.Accent, cardBG, false)
	r.set(x0+boxW-1, y0+boxH-1, '╯', st.Accent, cardBG, false)

	title := "  R I C O C H E T  "
	r.writeStr(x0+max((boxW-len(title))/2, 0), y0+1, title, bgOuter, st.Accent, true)

	sub := "ARCADE BRICK BREAKER"
	r.writeStr(x0+max((boxW-len(sub))/2, 0), y0+3, sub, textMuted, cardBG, false)

	// Animated progress bar
	barW := max(boxW-8, 6)
	filled := int(math.Round(clamp(g.BootTime/1.6, 0, 1) * float64(barW)))
	bx := x0 + (boxW-barW)/2
	by := y0 + 4
	for i := range barW {
		ch := '░'
		col := RGB{40, 50, 72}
		if i < filled {
			ch = '█'
			col = st.Accent
		}
		r.set(bx+i, by, ch, col, cardBG, false)
	}

	credit := "by Pavel Zagalsky"
	r.writeStr(x0+max((boxW-len(credit))/2, 0), y0+6, credit, textBright, cardBG, true)

	email := "Email: zagalsky@gmail.com"
	r.writeStr(x0+max((boxW-len(email))/2, 0), y0+7, email, accentCyan, cardBG, false)

	skip := "Press Space to start"
	r.writeStr(x0+max((boxW-len(skip))/2, 0), y0+max(boxH-2, 0), skip, textMuted, cardBG, false)
}

func (r *Renderer) drawGameOver(g *Game, l Layout) {
	boxW := min(26, l.BoardW)
	boxH := min(8, l.BoardH)
	x0 := l.BoardX + (l.BoardW-boxW)/2
	y0 := l.BoardY + (l.BoardH-boxH)/2
	cardBG := RGB{24, 28, 40}

	for y := y0; y < y0+boxH; y++ {
		for x := x0; x < x0+boxW; x++ {
			r.set(x, y, ' ', textBright, cardBG, false)
		}
	}
	for x := x0; x < x0+boxW; x++ {
		r.set(x, y0, '─', accentRed, cardBG, false)
		r.set(x, y0+boxH-1, '─', accentRed, cardBG, false)
	}
	for y := y0; y < y0+boxH; y++ {
		r.set(x0, y, '│', accentRed, cardBG, false)
		r.set(x0+boxW-1, y, '│', accentRed, cardBG, false)
	}
	r.set(x0, y0, '╭', accentRed, cardBG, false)
	r.set(x0+boxW-1, y0, '╮', accentRed, cardBG, false)
	r.set(x0, y0+boxH-1, '╰', accentRed, cardBG, false)
	r.set(x0+boxW-1, y0+boxH-1, '╯', accentRed, cardBG, false)

	title := "GAME OVER"
	r.writeStr(x0+(boxW-len(title))/2, y0+1, title, accentRed, cardBG, true)

	rLine := fmt.Sprintf("Round: %d  Best: %d", g.Round, g.BestRound)
	r.writeStr(x0+max((boxW-len(rLine))/2, 0), y0+3, rLine, textBright, cardBG, true)

	if g.NewBest {
		nb := "★ NEW BEST ROUND! ★"
		r.writeStr(x0+max((boxW-len([]rune(nb)))/2, 0), y0+4, nb, accentGold, cardBG, true)
	}

	prompt := "[R] Restart  [Q] Quit"
	if g.Continues < MaxContinues {
		prompt = fmt.Sprintf("[C] Cont (%d)  [R] Restart  [Q] Quit", MaxContinues-g.Continues)
	}
	boxW = max(boxW, min(len(prompt)+4, l.BoardW))
	x0 = l.BoardX + (l.BoardW-boxW)/2
	r.writeStr(x0+max((boxW-len(prompt))/2, 0), y0+max(boxH-2, 0), prompt, accentCyan, cardBG, true)
}

func (r *Renderer) flush() error {
	r.sb.Reset()
	r.sb.WriteString("\x1b[?2026h")

	var hasLast bool
	var lastFG, lastBG RGB
	var lastBold bool
	lastCX, lastCY := -1, -1

	for y := range r.height {
		for x := range r.width {
			idx := y*r.width + x
			c := r.back[idx]
			if !r.forceFull && c == r.front[idx] {
				continue
			}
			r.front[idx] = c

			if lastCX != x || lastCY != y {
				fmt.Fprintf(&r.sb, "\x1b[%d;%dH", y+1, x+1)
			}
			if !hasLast || lastFG != c.FG {
				fmt.Fprintf(&r.sb, "\x1b[38;2;%d;%d;%dm", c.FG.R, c.FG.G, c.FG.B)
				lastFG = c.FG
			}
			if !hasLast || lastBG != c.BG {
				fmt.Fprintf(&r.sb, "\x1b[48;2;%d;%d;%dm", c.BG.R, c.BG.G, c.BG.B)
				lastBG = c.BG
			}
			if !hasLast || lastBold != c.Bold {
				if c.Bold {
					r.sb.WriteString("\x1b[1m")
				} else {
					r.sb.WriteString("\x1b[22m")
				}
				lastBold = c.Bold
			}
			hasLast = true
			r.sb.WriteRune(c.Ch)
			lastCX = x + 1
			lastCY = y
		}
	}

	r.forceFull = false
	r.sb.WriteString("\x1b[0m\x1b[?2026l")

	if _, err := r.out.WriteString(r.sb.String()); err != nil {
		return err
	}
	return r.out.Flush()
}

func brailleBit(subX, subY int) uint8 {
	switch subX {
	case 0:
		switch subY {
		case 0:
			return 0x01
		case 1:
			return 0x02
		case 2:
			return 0x04
		case 3:
			return 0x40
		}
	case 1:
		switch subY {
		case 0:
			return 0x08
		case 1:
			return 0x10
		case 2:
			return 0x20
		case 3:
			return 0x80
		}
	}
	return 0
}

func lerpU8(a, b uint8, t float64) uint8 {
	v := math.Round(float64(a) + float64(int(b)-int(a))*t)
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}
