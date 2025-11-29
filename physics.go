package main

import "math"

// ResolveCollision handles elastic collision between two pucks
func ResolveCollision(a, b *Puck, playSound func(float64, float64)) {
	dx := b.X - a.X
	dy := b.Y - a.Y
	dist := math.Hypot(dx, dy)
	if dist == 0 || dist > 2*PuckRadius {
		return
	}
	// Separate overlapping pucks
	overlap := 2*PuckRadius - dist
	nx, ny := dx/dist, dy/dist
	a.X -= nx * overlap / 2
	a.Y -= ny * overlap / 2
	b.X += nx * overlap / 2
	b.Y += ny * overlap / 2
	// Relative velocity
	dvx := b.VX - a.VX
	dvy := b.VY - a.VY
	vn := dvx*nx + dvy*ny
	if vn > 0 {
		return // Moving apart
	}
	// Determine which puck is hitting
	v_an := a.VX*nx + a.VY*ny
	v_bn := b.VX*nx + b.VY*ny
	approach_a := math.Max(v_an, 0.0)
	approach_b := math.Max(-v_bn, 0.0)
	var hitter, hittee *Puck
	if approach_a >= approach_b {
		hitter = a
		hittee = b
	} else {
		hitter = b
		hittee = a
	}
	// Friction-aware grip
	avgFriction := (a.Friction + b.Friction) / 2.0
	grip := avgFriction / 0.05
	// Play collision sound
	collisionX := (a.X + b.X) / 2.0
	playSound(math.Abs(vn), collisionX)
	// Elastic collision impulse
	restitution := 0.85
	m1 := a.Mass
	m2 := b.Mass
	impulse := -(1 + restitution) * m1 * m2 * vn / (m1 + m2)
	a.VX -= impulse * nx / m1
	a.VY -= impulse * ny / m1
	b.VX += impulse * nx / m2
	b.VY += impulse * ny / m2
	// Tangential spin from glancing
	vt := dvx*ny - dvy*nx
	spinImpulseFactor := 0.005 * grip
	a.AngularVelocity -= vt * spinImpulseFactor
	b.AngularVelocity -= vt * spinImpulseFactor
	// Spin transfer
	spinExchange := hitter.AngularVelocity * 0.45 * grip
	hitter.AngularVelocity -= spinExchange * (hittee.Mass / (hitter.Mass + hittee.Mass))
	hittee.AngularVelocity -= spinExchange * (hitter.Mass / (hitter.Mass + hittee.Mass))
	// Side kick from spin
	relSpin := a.AngularVelocity - b.AngularVelocity
	sideKick := relSpin * 0.35 * grip
	tanX := -ny
	tanY := nx
	a.VX += tanX * (sideKick / (a.Mass + b.Mass))
	a.VY += tanY * (sideKick / (a.Mass + b.Mass))
	b.VX -= tanX * (sideKick / (a.Mass + b.Mass))
	b.VY -= tanY * (sideKick / (a.Mass + b.Mass))
}
