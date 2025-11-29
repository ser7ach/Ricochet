package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	"math"
)

type Puck struct {
	X, Y                 float64
	PrevX, PrevY         float64
	VX, VY               float64
	Angle                float64
	AngularVelocity      float64
	Mass                 float64
	Friction             float64
	Img                  *ebiten.Image
	spinAngleAccumulator float64
}

// UpdatePhysics updates the puck's position and applies physics
func (p *Puck) UpdatePhysics(manualSpin bool) {
	p.PrevX, p.PrevY = p.X, p.Y
	// Apply linear motion
	p.X += p.VX
	p.Y += p.VY
	// Apply Magnus effect (spin-to-lateral force)
	p.applyMagnusEffect()
	// Apply linear friction
	p.VX *= (1 - p.Friction)
	p.VY *= (1 - p.Friction)
	// Apply rotational decay (unless manually spinning)
	if !manualSpin {
		p.AngularVelocity *= (1 - p.Friction)
	}
	// Clamp spin
	p.AngularVelocity = clamp(p.AngularVelocity, -MaxSpinSpeed, MaxSpinSpeed)
	// Advance angle
	p.Angle += p.AngularVelocity
	// Gradual tail decay when nearly stopped
	speed := math.Hypot(p.VX, p.VY)
	if speed < 2.5 && !manualSpin {
		normFric := (p.Friction - MinFriction) / (MaxFriction - MinFriction)
		killMultAtZero := 0.985 + normFric*0.015
		fraction := 1.0 - math.Min(speed/2.5, 1.0)
		extraMult := 1.0 + fraction*(killMultAtZero-1.0)
		p.AngularVelocity *= extraMult
	}
}

// applyMagnusEffect applies spin-induced lateral force
func (p *Puck) applyMagnusEffect() {
	speed := math.Hypot(p.VX, p.VY)
	if speed > 0.0001 && math.Abs(p.AngularVelocity) > 1e-6 {
		perpX := -p.VY / speed
		perpY := p.VX / speed
		spinToAccelK := 0.015
		speedFalloff := 0.18
		frBoost := 1.0 + (0.1-p.Friction)/0.1*0.9
		latAccel := p.AngularVelocity * spinToAccelK * (1.0 / (1.0 + speed*speedFalloff)) * frBoost
		p.VX += perpX * latAccel
		p.VY += perpY * latAccel
	}
}

// HandleWallCollision checks and handles wall collisions
func (p *Puck) HandleWallCollision(playSound func(float64, float64)) {
	wallSpinFactor := 0.002
	wallSpinToVelFactor := 0.14
	if p.X < PuckRadius && p.VX < 0 {
		p.VX = -p.VX
		playSound(math.Abs(p.VX), p.X)
		p.AngularVelocity += p.VY * wallSpinFactor
		p.VY += p.AngularVelocity * wallSpinToVelFactor
		p.X = PuckRadius
	} else if p.X > ScreenWidth-PuckRadius && p.VX > 0 {
		p.VX = -p.VX
		playSound(math.Abs(p.VX), p.X)
		p.AngularVelocity -= p.VY * wallSpinFactor
		p.VY -= p.AngularVelocity * wallSpinToVelFactor
		p.X = ScreenWidth - PuckRadius
	}
	if p.Y < PuckRadius && p.VY < 0 {
		p.VY = -p.VY
		playSound(math.Abs(p.VY), p.X)
		p.AngularVelocity -= p.VX * wallSpinFactor
		p.VX -= p.AngularVelocity * wallSpinToVelFactor
		p.Y = PuckRadius
	} else if p.Y > ScreenHeight-PuckRadius && p.VY > 0 {
		p.VY = -p.VY
		playSound(math.Abs(p.VY), p.X)
		p.AngularVelocity += p.VX * wallSpinFactor
		p.VX += p.AngularVelocity * wallSpinToVelFactor
		p.Y = ScreenHeight - PuckRadius
	}
}

// Stop halts all movement
func (p *Puck) Stop() {
	p.VX = 0
	p.VY = 0
	p.AngularVelocity = 0
}

// IsMoving returns true if the puck is moving significantly
func (p *Puck) IsMoving() bool {
	return math.Hypot(p.VX, p.VY) >= 0.1
}

func clamp(value, min, max float64) float64 {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}
