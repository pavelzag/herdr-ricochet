package main

import (
	"math"
	"testing"
)

func TestWallBounceAndFloorLanding(t *testing.T) {
	g := NewGame()
	g.Bricks = nil
	g.Pickups = nil
	g.TotalBalls = 1
	g.LaunchX = 1.0
	g.AimAngle = -math.Pi + 0.45 // aim up-left toward left wall
	g.Shoot()

	if g.Phase != PhaseShooting {
		t.Fatalf("expected Shooting phase")
	}

	// Simulate up to 5 seconds; ball should bounce off left wall/ceiling and return to floor.
	for range 300 {
		g.Update(1.0 / 60.0)
		if g.Phase == PhaseAiming {
			break
		}
	}

	if g.Phase != PhaseAiming {
		t.Fatalf("expected turn to finish and return to Aiming phase")
	}
	if g.Round != 2 {
		t.Fatalf("expected round 2 after first shot, got %d", g.Round)
	}
}

func TestBrickDamageAndDestruction(t *testing.T) {
	g := NewGame()
	g.Pickups = nil
	g.Bricks = []Brick{
		{Col: 3, Row: 5, HP: 1, MaxHP: 1},
	}
	g.TotalBalls = 1
	g.LaunchX = 3.5
	g.AimAngle = -math.Pi / 2.0 // straight up into brick at col 3, row 5
	g.Shoot()

	for range 200 {
		g.Update(1.0 / 60.0)
		if g.Score >= 1 {
			break
		}
	}

	if g.Score < 1 {
		t.Fatalf("expected ball to hit brick and increment score")
	}
}

func TestPickupIncreasesBallCount(t *testing.T) {
	g := NewGame()
	g.Bricks = nil
	g.Pickups = []Pickup{
		{Col: 3, Row: 5},
	}
	g.TotalBalls = 1
	g.LaunchX = 3.5
	g.AimAngle = -math.Pi / 2.0
	g.Shoot()

	for range 300 {
		g.Update(1.0 / 60.0)
		if g.Phase == PhaseAiming {
			break
		}
	}

	// Row 5 pickup is collected during shot, AND round 2 spawns a new row (no floor pickup).
	if g.TotalBalls != 2 {
		t.Fatalf("expected TotalBalls == 2 after collecting pickup, got %d", g.TotalBalls)
	}
}

func TestGameOverWhenBrickReachesFloorRow(t *testing.T) {
	g := NewGame()
	g.Bricks = []Brick{
		{Col: 2, Row: Rows - 2, HP: 5, MaxHP: 5},
	}
	g.startNextRound()
	if g.Phase != PhaseGameOver {
		t.Fatalf("expected PhaseGameOver when brick advances into row %d", Rows-1)
	}
}

func TestContinueClearsBottomRowsAndKeepsProgress(t *testing.T) {
	g := NewGame()
	g.Round = 10
	g.TotalBalls = 12
	g.Score = 50
	g.Bricks = []Brick{
		{Col: 1, Row: 3, HP: 8, MaxHP: 8},
		{Col: 4, Row: Rows - 3, HP: 6, MaxHP: 6},
		{Col: 2, Row: Rows - 2, HP: 5, MaxHP: 5},
		{Col: 3, Row: Rows - 1, HP: 4, MaxHP: 4},
	}
	g.Phase = PhaseGameOver

	g.Continue()
	if g.Phase != PhaseAiming {
		t.Fatalf("expected PhaseAiming after Continue, got %v", g.Phase)
	}
	if g.Round != 10 || g.TotalBalls != 12 || g.Score != 50 {
		t.Fatalf("expected progress preserved after Continue")
	}
	if len(g.Bricks) != 1 || g.Bricks[0].Row != 3 {
		t.Fatalf("expected only upper bricks to remain after Continue, got %+v", g.Bricks)
	}

	// Exhaust remaining 4 continues, then verify the 6th Continue is blocked.
	for range MaxContinues - 1 {
		g.Phase = PhaseGameOver
		g.Continue()
		if g.Phase != PhaseAiming {
			t.Fatalf("expected Continue to succeed within limit")
		}
	}
	g.Phase = PhaseGameOver
	g.Continue()
	if g.Phase != PhaseGameOver {
		t.Fatalf("expected 6th Continue to be rejected when MaxContinues=%d", MaxContinues)
	}
}

func TestLowAngleClamping(t *testing.T) {
	g := NewGame()
	g.LaunchX = 3.5
	g.AimToward(6.5, FloorY-0.05)
	if g.AimAngle < MaxAimAngle-1e-6 || g.AimAngle > MaxAimAngle+1e-6 {
		t.Fatalf("expected shallow angle clamped to MaxAimAngle (%f), got %f", MaxAimAngle, g.AimAngle)
	}
}

func TestElevationUpDownBothSides(t *testing.T) {
	g := NewGame()
	// Right side: Up moves closer to -PI/2 (more negative), Down moves toward MaxAimAngle (less negative)
	g.AimAngle = -0.6
	g.LastSide = 1
	g.AdjustElevation(0.1)
	if math.Abs(g.AimAngle-(-0.7)) > 1e-6 {
		t.Fatalf("expected right-side Up to steepen to -0.7, got %f", g.AimAngle)
	}
	g.AdjustElevation(-0.2)
	if math.Abs(g.AimAngle-(-0.5)) > 1e-6 {
		t.Fatalf("expected right-side Down to flatten to -0.5, got %f", g.AimAngle)
	}

	// Left side: Up moves closer to -PI/2 (less negative), Down moves toward MinAimAngle (more negative)
	g.AimAngle = -2.4
	g.LastSide = -1
	g.AdjustElevation(0.1)
	if math.Abs(g.AimAngle-(-2.3)) > 1e-6 {
		t.Fatalf("expected left-side Up to steepen to -2.3, got %f", g.AimAngle)
	}
	g.AdjustElevation(-0.2)
	if math.Abs(g.AimAngle-(-2.5)) > 1e-6 {
		t.Fatalf("expected left-side Down to flatten to -2.5, got %f", g.AimAngle)
	}
}
