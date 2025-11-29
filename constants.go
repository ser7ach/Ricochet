package main

const (
	ScreenWidth  = 1200
	ScreenHeight = 800
	PuckRadius   = 50
	PuckMass     = 1.0
	PuckCount    = 10
	MaxSpinSpeed = 2.0
	// Physics constants
	MinFriction = 0.005
	MaxFriction = 0.100
	MinMass     = 0.5
	MaxMass     = 10.0
	// UI constants
	MinForce = 1.0
	MaxForce = 20.0
)

// frictionLevelToValue maps user friction level (1-20) to actual friction value (0.005-0.100)
func frictionLevelToValue(level int) float64 {
	if level < 1 {
		level = 1
	}
	if level > 20 {
		level = 20
	}
	return MinFriction + (float64(level-1)/19.0)*(MaxFriction-MinFriction)
}
