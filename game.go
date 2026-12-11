package main

import (
	"math"
	"math/rand/v2"
)

const (
	Cols           = 7
	Rows           = 9
	FloorY         = 8.75
	BallRadius     = 0.14
	BallSpeed      = 10.5
	LaunchInterval = 0.065
	BrickPad       = 0.05
	MinAimAngle    = -math.Pi + 0.05
	MaxAimAngle    = -0.05
	MaxContinues   = 5
)

type Phase int

const (
	PhaseBoot Phase = iota
	PhaseMenu
	PhaseAiming
	PhaseShooting
	PhaseGameOver
)

type RGB struct {
	R, G, B uint8
}

type Brick struct {
	Col   int
	Row   int
	HP    int
	MaxHP int
	Flash float64
}

type Pickup struct {
	Col   int
	Row   int
	Pulse float64
}

type Ball struct {
	X, Y         float64
	VX, VY       float64
	PrevX, PrevY float64
	Trail        []Point
}

type Particle struct {
	X, Y          float64
	VX, VY        float64
	Life, MaxLife float64
	Color         RGB
}

type LastRun struct {
	Round     int
	Score     int
	Continues int
	IsNewBest bool
}

type Game struct {
	Phase             Phase
	Round             int
	Continues         int
	BestRound         int
	BestScore         int
	NewBest           bool
	Score             int
	LastRun           *LastRun
	TotalBalls        int
	PendingExtraBalls int
	BallsToLaunch     int
	LaunchTimer       float64
	LaunchX           float64
	NextLaunchX       *float64
	AimAngle          float64
	LastSide          int
	SpeedMult         int
	Style             int
	Bricks            []Brick
	Pickups           []Pickup
	Balls             []Ball
	BootBalls         []Ball
	BootTime          float64
	Particles         []Particle
	AnimTime          float64
}

func NewGame() *Game {
	g := &Game{
		Phase:      PhaseAiming,
		BestRound:  loadBestRound(),
		TotalBalls: 1,
		LaunchX:    float64(Cols) / 2.0,
		AimAngle:   -math.Pi/2.0 + 0.22,
		LastSide:   1,
		SpeedMult:  1,
		Style:      1,
	}
	g.startNextRound()
	return g
}

func NewGameWithBoot() *Game {
	g := NewGame()
	g.Phase = PhaseBoot
	g.BootTime = 0
	angles := []float64{-0.55, -1.15, -2.05, -2.55, -0.82}
	for i, ang := range angles {
		x := 1.2 + float64(i)*1.15
		y := 2.2 + float64(i%3)*1.6
		g.BootBalls = append(g.BootBalls, Ball{
			X:     x,
			Y:     y,
			VX:    math.Cos(ang) * 6.8,
			VY:    math.Sin(ang) * 6.8,
			PrevX: x,
			PrevY: y,
			Trail: []Point{{x, y}},
		})
	}
	return g
}

func (g *Game) FinishBoot() {
	if g.Phase != PhaseBoot {
		return
	}
	g.Phase = PhaseMenu
}

func (g *Game) EnterMenu(recordLastRun bool) {
	if recordLastRun && g.Round > 0 {
		g.LastRun = &LastRun{
			Round:     g.Round,
			Score:     g.Score,
			Continues: g.Continues,
			IsNewBest: g.NewBest,
		}
	}
	g.Phase = PhaseMenu
	g.Balls = g.Balls[:0]
	g.BallsToLaunch = 0
}

func (g *Game) Restart() {
	g.Phase = PhaseAiming
	g.Round = 0
	g.Continues = 0
	g.NewBest = false
	g.Score = 0
	g.TotalBalls = 1
	g.PendingExtraBalls = 0
	g.BallsToLaunch = 0
	g.LaunchTimer = 0
	g.LaunchX = float64(Cols) / 2.0
	g.NextLaunchX = nil
	g.AimAngle = -math.Pi/2.0 + 0.22
	g.LastSide = 1
	g.SpeedMult = 1
	g.Bricks = g.Bricks[:0]
	g.Pickups = g.Pickups[:0]
	g.Balls = g.Balls[:0]
	g.Particles = g.Particles[:0]
	g.startNextRound()
}

func (g *Game) SetStyle(style int) {
	if style >= 1 && style <= 9 {
		g.Style = style
	}
}

func (g *Game) AdjustAim(delta float64) {
	if g.Phase != PhaseAiming {
		return
	}
	g.AimAngle = clamp(g.AimAngle+delta, MinAimAngle, MaxAimAngle)
	const straightUp = -math.Pi / 2.0
	if g.AimAngle < straightUp-1e-4 {
		g.LastSide = -1
	} else if g.AimAngle > straightUp+1e-4 {
		g.LastSide = 1
	}
}

func (g *Game) AdjustElevation(delta float64) {
	if g.Phase != PhaseAiming {
		return
	}
	const straightUp = -math.Pi / 2.0
	if delta > 0 {
		if g.AimAngle < straightUp {
			g.AimAngle = min(straightUp, g.AimAngle+delta)
		} else if g.AimAngle > straightUp {
			g.AimAngle = max(straightUp, g.AimAngle-delta)
		}
		return
	}
	amt := -delta
	if g.AimAngle < straightUp-1e-4 || (math.Abs(g.AimAngle-straightUp) <= 1e-4 && g.LastSide < 0) {
		g.LastSide = -1
		g.AimAngle = max(MinAimAngle, g.AimAngle-amt)
	} else {
		g.LastSide = 1
		g.AimAngle = min(MaxAimAngle, g.AimAngle+amt)
	}
}

func (g *Game) AimToward(boardX, boardY float64) {
	if g.Phase != PhaseAiming {
		return
	}
	if boardY >= FloorY-0.03 {
		return
	}
	angle := math.Atan2(boardY-FloorY, boardX-g.LaunchX)
	g.AimAngle = clamp(angle, MinAimAngle, MaxAimAngle)
	const straightUp = -math.Pi / 2.0
	if g.AimAngle < straightUp-1e-4 {
		g.LastSide = -1
	} else if g.AimAngle > straightUp+1e-4 {
		g.LastSide = 1
	}
}

func (g *Game) Continue() {
	if g.Phase != PhaseGameOver || g.Continues >= MaxContinues {
		return
	}
	keptBricks := g.Bricks[:0]
	for _, b := range g.Bricks {
		if b.Row < Rows-3 {
			keptBricks = append(keptBricks, b)
		}
	}
	g.Bricks = keptBricks

	keptPickups := g.Pickups[:0]
	for _, p := range g.Pickups {
		if p.Row < Rows-1 {
			keptPickups = append(keptPickups, p)
		}
	}
	g.Pickups = keptPickups

	g.Balls = g.Balls[:0]
	g.BallsToLaunch = 0
	g.PendingExtraBalls = 0
	g.SpeedMult = 1
	g.Continues++
	g.Phase = PhaseAiming
}

func (g *Game) Shoot() {
	if g.Phase != PhaseAiming {
		return
	}
	g.Phase = PhaseShooting
	g.BallsToLaunch = g.TotalBalls
	g.LaunchTimer = 0
	g.NextLaunchX = nil
	g.PendingExtraBalls = 0
	g.spawnOneBall()
}

func (g *Game) CycleSpeed() {
	switch g.SpeedMult {
	case 1:
		g.SpeedMult = 2
	case 2:
		g.SpeedMult = 4
	default:
		g.SpeedMult = 1
	}
}

func (g *Game) RecallBalls() {
	if g.Phase != PhaseShooting {
		return
	}
	g.BallsToLaunch = 0
	g.Balls = g.Balls[:0]
	g.finishTurn()
}

func (g *Game) DangerActive() bool {
	for _, b := range g.Bricks {
		if b.Row >= Rows-2 {
			return true
		}
	}
	return false
}

func (g *Game) spawnOneBall() {
	if g.BallsToLaunch <= 0 {
		return
	}
	g.BallsToLaunch--
	vx := math.Cos(g.AimAngle) * BallSpeed
	vy := math.Sin(g.AimAngle) * BallSpeed
	y := FloorY - BallRadius - 0.01
	g.Balls = append(g.Balls, Ball{
		X:     g.LaunchX,
		Y:     y,
		VX:    vx,
		VY:    vy,
		PrevX: g.LaunchX,
		PrevY: y,
		Trail: []Point{{g.LaunchX, y}},
	})
}

func (g *Game) startNextRound() {
	g.Round++
	if g.Round > g.BestRound {
		g.BestRound = g.Round
		g.NewBest = true
		saveBestRound(g.BestRound)
	}
	if g.Score > g.BestScore {
		g.BestScore = g.Score
	}

	for i := range g.Bricks {
		g.Bricks[i].Row++
	}
	for i := range g.Pickups {
		g.Pickups[i].Row++
	}

	// Collect any pickups that reached the bottom row.
	keptPickups := g.Pickups[:0]
	for _, p := range g.Pickups {
		if p.Row >= Rows-1 {
			g.TotalBalls++
		} else {
			keptPickups = append(keptPickups, p)
		}
	}
	g.Pickups = keptPickups

	for _, b := range g.Bricks {
		if b.Row >= Rows-1 {
			g.Phase = PhaseGameOver
			g.LastRun = &LastRun{
				Round:     g.Round,
				Score:     g.Score,
				Continues: g.Continues,
				IsNewBest: g.NewBest,
			}
			return
		}
	}

	g.spawnTopRow()
}

func (g *Game) spawnTopRow() {
	cols := []int{0, 1, 2, 3, 4, 5, 6}
	rand.Shuffle(len(cols), func(i, j int) {
		cols[i], cols[j] = cols[j], cols[i]
	})

	g.Pickups = append(g.Pickups, Pickup{
		Col: cols[0],
		Row: 1,
	})

	maxBricks := 4
	if g.Round >= 4 {
		maxBricks = 5
	}
	brickCount := 2 + rand.IntN(maxBricks-1)

	for i := 1; i <= brickCount && i < len(cols); i++ {
		hp := g.Round
		if g.Round >= 3 && rand.IntN(6) == 0 {
			hp *= 2
		}
		g.Bricks = append(g.Bricks, Brick{
			Col:   cols[i],
			Row:   1,
			HP:    hp,
			MaxHP: hp,
		})
	}
}

func (g *Game) Update(realDT float64) {
	if realDT > 0.05 {
		realDT = 0.05
	}
	g.AnimTime += realDT

	if g.Phase == PhaseBoot || g.Phase == PhaseMenu {
		if g.Phase == PhaseBoot {
			g.BootTime += realDT
		}
		for i := range g.BootBalls {
			b := &g.BootBalls[i]
			b.X += b.VX * realDT
			b.Y += b.VY * realDT
			if b.X-BallRadius <= 0 {
				b.X = BallRadius + 1e-4
				b.VX = math.Abs(b.VX)
			} else if b.X+BallRadius >= float64(Cols) {
				b.X = float64(Cols) - BallRadius - 1e-4
				b.VX = -math.Abs(b.VX)
			}
			if b.Y-BallRadius <= 0 {
				b.Y = BallRadius + 1e-4
				b.VY = math.Abs(b.VY)
			} else if b.Y+BallRadius >= float64(Rows)-0.3 {
				b.Y = float64(Rows) - 0.3 - BallRadius - 1e-4
				b.VY = -math.Abs(b.VY)
			}
			if len(b.Trail) == 0 || math.Hypot(b.X-b.Trail[0].X, b.Y-b.Trail[0].Y) >= 0.05 {
				b.Trail = append([]Point{{b.X, b.Y}}, b.Trail...)
				if len(b.Trail) > 9 {
					b.Trail = b.Trail[:9]
				}
			}
		}
		if g.Phase == PhaseBoot && g.BootTime >= 1.6 {
			g.FinishBoot()
		}
		return
	}

	for i := range g.Bricks {
		if g.Bricks[i].Flash > 0 {
			g.Bricks[i].Flash = math.Max(0, g.Bricks[i].Flash-realDT)
		}
	}
	for i := range g.Pickups {
		g.Pickups[i].Pulse += realDT * 4.5
	}

	keptParticles := g.Particles[:0]
	for i := range g.Particles {
		p := &g.Particles[i]
		p.X += p.VX * realDT
		p.Y += p.VY * realDT
		p.VY += 4.5 * realDT
		p.Life -= realDT
		if p.Life > 0 {
			keptParticles = append(keptParticles, *p)
		}
	}
	g.Particles = keptParticles

	if g.Phase != PhaseShooting {
		return
	}

	simDT := realDT * float64(g.SpeedMult)
	const maxSubstep = 0.004
	steps := max(int(math.Ceil(simDT/maxSubstep)), 1)
	stepDT := simDT / float64(steps)

	for range steps {
		if g.BallsToLaunch > 0 {
			g.LaunchTimer += stepDT
			for g.LaunchTimer >= LaunchInterval && g.BallsToLaunch > 0 {
				g.LaunchTimer -= LaunchInterval
				g.spawnOneBall()
			}
		}
		g.stepBalls(stepDT)
		if len(g.Balls) == 0 && g.BallsToLaunch == 0 {
			g.finishTurn()
			break
		}
	}

	for i := range g.Balls {
		b := &g.Balls[i]
		if len(b.Trail) == 0 || math.Hypot(b.X-b.Trail[0].X, b.Y-b.Trail[0].Y) >= 0.05 {
			b.Trail = append([]Point{{b.X, b.Y}}, b.Trail...)
			if len(b.Trail) > 9 {
				b.Trail = b.Trail[:9]
			}
		}
	}
}

func (g *Game) finishTurn() {
	g.TotalBalls += g.PendingExtraBalls
	g.PendingExtraBalls = 0
	if g.NextLaunchX != nil {
		g.LaunchX = clamp(*g.NextLaunchX, 0.45, float64(Cols)-0.45)
		g.NextLaunchX = nil
	}
	g.SpeedMult = 1
	g.Phase = PhaseAiming
	g.startNextRound()
}

func (g *Game) stepBalls(dt float64) {
	boardW := float64(Cols)
	activeBalls := g.Balls[:0]

	for i := range g.Balls {
		ball := g.Balls[i]
		ball.PrevX = ball.X
		ball.PrevY = ball.Y
		ball.X += ball.VX * dt
		ball.Y += ball.VY * dt

		// Side walls
		if ball.X-BallRadius <= 0 {
			ball.X = BallRadius + 1e-4
			ball.VX = math.Abs(ball.VX)
		} else if ball.X+BallRadius >= boardW {
			ball.X = boardW - BallRadius - 1e-4
			ball.VX = -math.Abs(ball.VX)
		}

		// Ceiling
		if ball.Y-BallRadius <= 0 {
			ball.Y = BallRadius + 1e-4
			ball.VY = math.Abs(ball.VY)
		}

		// Bricks
		for bi := range g.Bricks {
			brick := &g.Bricks[bi]
			if brick.HP <= 0 {
				continue
			}
			minX := float64(brick.Col) + BrickPad
			maxX := float64(brick.Col) + 1.0 - BrickPad
			minY := float64(brick.Row) + BrickPad
			maxY := float64(brick.Row) + 1.0 - BrickPad

			cx := clamp(ball.X, minX, maxX)
			cy := clamp(ball.Y, minY, maxY)
			dx := ball.X - cx
			dy := ball.Y - cy
			distSq := dx*dx + dy*dy

			if distSq < BallRadius*BallRadius {
				if distSq > 1e-10 {
					dist := math.Sqrt(distSq)
					nx := dx / dist
					ny := dy / dist
					ball.X = cx + nx*(BallRadius+1e-4)
					ball.Y = cy + ny*(BallRadius+1e-4)
					dot := ball.VX*nx + ball.VY*ny
					if dot < 0 {
						ball.VX -= 2.0 * dot * nx
						ball.VY -= 2.0 * dot * ny
					}
				} else {
					leftPen := math.Abs(ball.X - minX)
					rightPen := math.Abs(maxX - ball.X)
					topPen := math.Abs(ball.Y - minY)
					bottomPen := math.Abs(maxY - ball.Y)
					minPen := min(min(leftPen, rightPen), min(topPen, bottomPen))
					switch minPen {
					case leftPen:
						ball.X = minX - BallRadius - 1e-4
						ball.VX = -math.Abs(ball.VX)
					case rightPen:
						ball.X = maxX + BallRadius + 1e-4
						ball.VX = math.Abs(ball.VX)
					case topPen:
						ball.Y = minY - BallRadius - 1e-4
						ball.VY = -math.Abs(ball.VY)
					default:
						ball.Y = maxY + BallRadius + 1e-4
						ball.VY = math.Abs(ball.VY)
					}
				}

				const minVY = 0.16 * BallSpeed
				if math.Abs(ball.VY) < minVY {
					if ball.VY >= 0 {
						ball.VY = minVY
					} else {
						ball.VY = -minVY
					}
				}
				mag := math.Hypot(ball.VX, ball.VY)
				if mag > 1e-6 {
					ball.VX = (ball.VX / mag) * BallSpeed
					ball.VY = (ball.VY / mag) * BallSpeed
				}

				brick.HP--
				brick.Flash = 0.085
				g.Score++

				col := BrickRGB(max(brick.HP, 1))
				count := 2
				if brick.HP == 0 {
					count = 7
				}
				for range count {
					ang := rand.Float64() * 2 * math.Pi
					spd := 1.2 + rand.Float64()*3.0
					g.Particles = append(g.Particles, Particle{
						X:       cx,
						Y:       cy,
						VX:      math.Cos(ang) * spd,
						VY:      math.Sin(ang)*spd - 0.8,
						Life:    0.25 + rand.Float64()*0.20,
						MaxLife: 0.45,
						Color:   col,
					})
				}
				break
			}
		}

		// Pickups
		keptPickups := g.Pickups[:0]
		for _, p := range g.Pickups {
			px := float64(p.Col) + 0.5
			py := float64(p.Row) + 0.5
			dx := ball.X - px
			dy := ball.Y - py
			r := BallRadius + 0.26
			if dx*dx+dy*dy <= r*r {
				g.PendingExtraBalls++
				for k := range 6 {
					ang := (float64(k) / 6.0) * 2 * math.Pi
					g.Particles = append(g.Particles, Particle{
						X:       px,
						Y:       py,
						VX:      math.Cos(ang) * 2.5,
						VY:      math.Sin(ang) * 2.5,
						Life:    0.30,
						MaxLife: 0.30,
						Color:   RGB{110, 255, 190},
					})
				}
			} else {
				keptPickups = append(keptPickups, p)
			}
		}
		g.Pickups = keptPickups

		// Purge destroyed bricks
		keptBricks := g.Bricks[:0]
		for _, b := range g.Bricks {
			if b.HP > 0 {
				keptBricks = append(keptBricks, b)
			}
		}
		g.Bricks = keptBricks

		// Floor landing
		if ball.Y+BallRadius >= FloorY && ball.VY > 0 {
			if g.NextLaunchX == nil {
				nx := clamp(ball.X, 0.45, boardW-0.45)
				g.NextLaunchX = &nx
			}
			continue
		}

		activeBalls = append(activeBalls, ball)
	}

	g.Balls = activeBalls
}

type Point struct {
	X, Y float64
}

func (g *Game) ComputeAimPreview() []Point {
	if g.Phase != PhaseAiming {
		return nil
	}
	var pts []Point
	x := g.LaunchX
	y := FloorY - BallRadius - 0.01
	vx := math.Cos(g.AimAngle)
	vy := math.Sin(g.AimAngle)
	const step = 0.045
	const maxTravel = 14.0
	boardW := float64(Cols)
	bounces := 0
	traveled := 0.0

	for traveled < maxTravel {
		x += vx * step
		y += vy * step
		traveled += step

		if x-BallRadius <= 0 {
			x = BallRadius + 1e-4
			vx = math.Abs(vx)
			bounces++
		} else if x+BallRadius >= boardW {
			x = boardW - BallRadius - 1e-4
			vx = -math.Abs(vx)
			bounces++
		}
		if y-BallRadius <= 0 {
			y = BallRadius + 1e-4
			vy = math.Abs(vy)
			bounces++
		}
		if y >= FloorY {
			break
		}

		hit := false
		for _, b := range g.Bricks {
			minX := float64(b.Col) + BrickPad
			maxX := float64(b.Col) + 1.0 - BrickPad
			minY := float64(b.Row) + BrickPad
			maxY := float64(b.Row) + 1.0 - BrickPad
			cx := clamp(x, minX, maxX)
			cy := clamp(y, minY, maxY)
			dx := x - cx
			dy := y - cy
			if dx*dx+dy*dy < BallRadius*BallRadius {
				hit = true
				break
			}
		}
		if hit {
			pts = append(pts, Point{x, y})
			break
		}

		pts = append(pts, Point{x, y})
		if bounces > 1 {
			break
		}
	}
	return pts
}

func BrickRGB(hp int) RGB {
	palette := [8]RGB{
		{68, 214, 130},  // 1..3
		{165, 224, 65},  // 4..7
		{246, 200, 58},  // 8..14
		{248, 134, 48},  // 15..24
		{242, 74, 92},   // 25..39
		{218, 68, 185},  // 40..59
		{132, 98, 246},  // 60..89
		{56, 198, 244},  // 90+
	}
	var idx int
	switch {
	case hp <= 3:
		idx = 0
	case hp <= 7:
		idx = 1
	case hp <= 14:
		idx = 2
	case hp <= 24:
		idx = 3
	case hp <= 39:
		idx = 4
	case hp <= 59:
		idx = 5
	case hp <= 89:
		idx = 6
	default:
		idx = 7
	}
	return palette[idx]
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
