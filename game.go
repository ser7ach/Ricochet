package main

import (
	"bytes"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"image"
	"image/color"
	"log"
	"math"
	"math/rand"
	"time"
)

type Game struct {
	Pucks               []*Puck
	Selected            int
	StrikeDirX          float64
	StrikeDirY          float64
	StrikeSpeed         float64
	FrictionLevels      []int
	showWelcomeUntil    time.Time
	showRestartUntil    time.Time
	showPropertiesUntil time.Time
	showHelp            bool
	helpToggleCooldown  int
	virtualCursorX      float64
	virtualCursorY      float64
	lastMouseX          int
	lastMouseY          int
	cursorAnimTime      float64
	manualSpinThisFrame bool
	allPuckImages       []*ebiten.Image
	audio               *AudioManager
	renderer            *Renderer
}

func NewGame() *Game {
	initialMX, initialMY := ebiten.CursorPosition()
	return &Game{
		Selected:           0,
		StrikeDirX:         1,
		StrikeDirY:         0,
		StrikeSpeed:        5,
		FrictionLevels:     make([]int, PuckCount),
		showWelcomeUntil:   time.Now().Add(5 * time.Second),
		helpToggleCooldown: 30,
		virtualCursorX:     float64(initialMX),
		virtualCursorY:     float64(initialMY),
		lastMouseX:         initialMX,
		lastMouseY:         initialMY,
		audio:              NewAudioManager(),
		renderer:           NewRenderer(),
	}
}

func (g *Game) Initialize() error {
	// Initialize friction levels
	for i := 0; i < PuckCount; i++ {
		g.FrictionLevels[i] = 1
	}
	// Load audio
	if err := g.audio.LoadSounds(); err != nil {
		return err
	}
	// Load fonts
	if err := g.loadFonts(); err != nil {
		return err
	}
	// Load images
	if err := g.loadImages(); err != nil {
		return err
	}
	// Initialize pucks
	g.restartGame(true)
	// Start music
	g.audio.PlayTrack(rand.Intn(len(g.audio.musicTracks)))
	return nil
}

func (g *Game) loadFonts() error {
	var err error
	g.renderer.defaultFaceSource, err = text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		return err
	}
	g.renderer.boldFaceSource, err = text.NewGoTextFaceSource(bytes.NewReader(gobold.TTF))
	if err != nil {
		return err
	}
	orbitronBytes, err := embeddedAssets.ReadFile("assets/font/orbitron-black.ttf")
	if err != nil {
		return err
	}
	g.renderer.orbitronFaceSource, err = text.NewGoTextFaceSource(bytes.NewReader(orbitronBytes))
	return err
}

func (g *Game) loadImages() error {
	// Load arrow
	arrowFile, err := embeddedAssets.Open("assets/image/arrow.png")
	if err != nil {
		return err
	}
	defer arrowFile.Close()
	arrowImg, _, err := image.Decode(arrowFile)
	if err != nil {
		return err
	}
	g.renderer.arrowImg = ebiten.NewImageFromImage(arrowImg)
	g.renderer.arrowDrawOptions.Filter = ebiten.FilterLinear
	// Load random background
	backgroundImages := []string{"background_1.png", "background_2.png", "background_3.png"}
	randomBg := backgroundImages[rand.Intn(len(backgroundImages))]
	bgFile, err := embeddedAssets.Open("assets/image/" + randomBg)
	if err != nil {
		return err
	}
	defer bgFile.Close()
	bgImg, _, err := image.Decode(bgFile)
	if err != nil {
		return err
	}
	g.renderer.backgroundImg = ebiten.NewImageFromImage(bgImg)
	// Create help overlay
	g.renderer.helpOverlayImg = ebiten.NewImage(ScreenWidth, ScreenHeight)
	g.renderer.helpOverlayImg.Fill(color.RGBA{0, 0, 0, 180}) // Semi-transparent black
	// Load puck images
	puckImageNames := []string{
		"blue_1.png", "blue_2.png", "blue_3.png", "blue_4.png", "blue_5.png",
		"blue_6.png", "blue_7.png", "blue_8.png", "green_1.png", "green_2.png",
		"orange_1.png", "orange_2.png", "orange_3.png", "orange_4.png",
		"pink.png", "purple_1.png", "purple_2.png", "purple_3.png",
	}
	for _, name := range puckImageNames {
		imgFile, err := embeddedAssets.Open("assets/image/" + name)
		if err != nil {
			log.Printf("Warning: could not load puck image %s: %v", name, err)
			continue
		}
		img, _, err := image.Decode(imgFile)
		imgFile.Close()
		if err != nil {
			log.Printf("Warning: could not decode puck image %s: %v", name, err)
			continue
		}
		g.allPuckImages = append(g.allPuckImages, ebiten.NewImageFromImage(img))
	}
	g.renderer.puckDrawOptions.Filter = ebiten.FilterLinear
	return nil
}

func (g *Game) Update() error {
	g.handleInput()
	g.updatePhysics()
	g.updateAudio()
	g.handleCollisions()
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.renderer.DrawGame(screen, g)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}

func (g *Game) handleInput() {
	g.cursorAnimTime += 0.1
	g.manualSpinThisFrame = false
	if g.helpToggleCooldown > 0 {
		g.helpToggleCooldown--
	}
	// F1 for help toggle
	if g.helpToggleCooldown == 0 && inpututil.IsKeyJustPressed(ebiten.KeyF1) {
		g.showHelp = !g.showHelp
		if g.showHelp {
			ebiten.SetCursorMode(ebiten.CursorModeVisible)
		} else {
			ebiten.SetCursorMode(ebiten.CursorModeCaptured)
		}
		g.helpToggleCooldown = 30
		return
	}
	var propertyChanged bool
	// Puck selection (1-9, 0)
	for i := 0; i < PuckCount; i++ {
		key := ebiten.Key(0)
		if i < 9 {
			key = ebiten.Key1 + ebiten.Key(i)
		} else if i == 9 {
			key = ebiten.Key0
		}
		if key != 0 && ebiten.IsKeyPressed(key) {
			g.Selected = i
			propertyChanged = true
		}
	}
	// Mouse wheel for force
	_, wheelY := ebiten.Wheel()
	if wheelY != 0 {
		g.StrikeSpeed = clamp(g.StrikeSpeed+wheelY, MinForce, MaxForce)
		propertyChanged = true
	}
	// Q/W for friction
	if ebiten.IsKeyPressed(ebiten.KeyQ) {
		g.FrictionLevels[g.Selected] = max(g.FrictionLevels[g.Selected]-1, 1)
		g.Pucks[g.Selected].Friction = frictionLevelToValue(g.FrictionLevels[g.Selected])
		propertyChanged = true
	}
	if ebiten.IsKeyPressed(ebiten.KeyW) {
		g.FrictionLevels[g.Selected] = min(g.FrictionLevels[g.Selected]+1, 20)
		g.Pucks[g.Selected].Friction = frictionLevelToValue(g.FrictionLevels[g.Selected])
		propertyChanged = true
	}
	// A/S for mass
	if ebiten.IsKeyPressed(ebiten.KeyA) {
		g.Pucks[g.Selected].Mass = math.Max(g.Pucks[g.Selected].Mass-0.1, MinMass)
		propertyChanged = true
	}
	if ebiten.IsKeyPressed(ebiten.KeyS) {
		g.Pucks[g.Selected].Mass = math.Min(g.Pucks[g.Selected].Mass+0.1, MaxMass)
		propertyChanged = true
	}
	// Z/X for spin
	if ebiten.IsKeyPressed(ebiten.KeyZ) {
		puck := g.Pucks[g.Selected]
		puck.AngularVelocity = clamp(puck.AngularVelocity-0.05, -MaxSpinSpeed, MaxSpinSpeed)
		propertyChanged = true
		g.manualSpinThisFrame = true
	}
	if ebiten.IsKeyPressed(ebiten.KeyX) {
		puck := g.Pucks[g.Selected]
		puck.AngularVelocity = clamp(puck.AngularVelocity+0.05, -MaxSpinSpeed, MaxSpinSpeed)
		propertyChanged = true
		g.manualSpinThisFrame = true
	}
	if propertyChanged {
		g.showPropertiesUntil = time.Now().Add(3 * time.Second)
	}
	// R to restart
	if inpututil.IsKeyJustPressed(ebiten.KeyR) && time.Now().After(g.showWelcomeUntil) {
		g.restartGame(false)
		g.showRestartUntil = time.Now().Add(2 * time.Second)
		return
	}
	// Music controls
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) {
		g.audio.AdjustVolume(0.1)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) {
		g.audio.AdjustVolume(-0.1)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowRight) {
		g.audio.NextTrack()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowLeft) {
		g.audio.PreviousTrack()
	}
	if g.showHelp {
		return
	}
	// Update virtual cursor
	if ebiten.CursorMode() != ebiten.CursorModeCaptured {
		ebiten.SetCursorMode(ebiten.CursorModeCaptured)
	}
	mx, my := ebiten.CursorPosition()
	deltaX := float64(mx - g.lastMouseX)
	deltaY := float64(my - g.lastMouseY)
	g.lastMouseX = mx
	g.lastMouseY = my
	g.virtualCursorX = clamp(g.virtualCursorX+deltaX, 0, ScreenWidth-1)
	g.virtualCursorY = clamp(g.virtualCursorY+deltaY, 0, ScreenHeight-1)
	// Update strike direction
	selPuck := g.Pucks[g.Selected]
	dx := g.virtualCursorX - selPuck.X
	dy := g.virtualCursorY - selPuck.Y
	d := math.Hypot(dx, dy)
	if d > 0.1 {
		g.StrikeDirX = dx / d
		g.StrikeDirY = dy / d
	}
	// Left click to shoot
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		if !selPuck.IsMoving() {
			g.audio.PlaySound(g.audio.throwSound, g.StrikeSpeed, selPuck.X)
			selPuck.VX = g.StrikeDirX * g.StrikeSpeed
			selPuck.VY = g.StrikeDirY * g.StrikeSpeed
		}
	}
	// Right click to stop all
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight) {
		for _, p := range g.Pucks {
			p.Stop()
		}
	}
}

func (g *Game) updatePhysics() {
	for i, p := range g.Pucks {
		manualSpin := (i == g.Selected && g.manualSpinThisFrame)
		p.UpdatePhysics(manualSpin)
		p.HandleWallCollision(func(speed, x float64) {
			g.audio.PlaySound(g.audio.wallHitSound, speed, x)
		})
	}
}

func (g *Game) updateAudio() {
	const minSpinForSound = 0.09
	for _, p := range g.Pucks {
		p.spinAngleAccumulator += p.AngularVelocity
		if math.Abs(p.spinAngleAccumulator) >= 2*math.Pi {
			if math.Abs(p.AngularVelocity) > minSpinForSound {
				spinRatio := math.Min(math.Abs(p.AngularVelocity)/MaxSpinSpeed, 1.0)
				linearSpeed := math.Hypot(p.VX, p.VY)
				linearRatio := math.Min(linearSpeed/MaxForce, 1.0)
				liveliness := (spinRatio * 0.4) + (linearRatio * 0.6)
				volumeParam := liveliness * MaxForce
				g.audio.PlaySound(g.audio.spinSound, volumeParam, p.X)
			}
			p.spinAngleAccumulator -= math.Copysign(2*math.Pi, p.spinAngleAccumulator)
		}
	}
}

func (g *Game) handleCollisions() {
	for i := 0; i < len(g.Pucks); i++ {
		for j := i + 1; j < len(g.Pucks); j++ {
			ResolveCollision(g.Pucks[i], g.Pucks[j], func(speed, x float64) {
				g.audio.PlaySound(g.audio.puckHitSound, speed, x)
			})
		}
	}
}

func (g *Game) restartGame(isInitial bool) {
	if !isInitial {
		g.audio.PlaySound(g.audio.restartSound, MaxForce, ScreenWidth/2)
	}
	// Reset game properties to default on manual restart
	if !isInitial {
		g.StrikeSpeed = 5.0
		for i := 0; i < PuckCount; i++ {
			g.FrictionLevels[i] = 1
		}
		g.Selected = 0 // Reset selection to the first puck
		// Mass is reset when pucks are recreated below
	}
	// Stop all pucks
	for _, p := range g.Pucks {
		p.Stop()
		p.spinAngleAccumulator = 0
	}
	// Shuffle puck images
	rand.Shuffle(len(g.allPuckImages), func(i, j int) {
		g.allPuckImages[i], g.allPuckImages[j] = g.allPuckImages[j], g.allPuckImages[i]
	})
	// Reset pucks with new positions
	g.Pucks = g.Pucks[:0]
	for i := 0; i < PuckCount; i++ {
		for {
			x := float64(rand.Intn(ScreenWidth-2*int(PuckRadius))) + PuckRadius
			y := float64(rand.Intn(ScreenHeight-2*int(PuckRadius))) + PuckRadius
			overlap := false
			for _, p := range g.Pucks {
				if math.Hypot(p.X-x, p.Y-y) < 2*PuckRadius {
					overlap = true
					break
				}
			}
			if !overlap {
				g.Pucks = append(g.Pucks, &Puck{
					X:        x,
					Y:        y,
					PrevX:    x,
					PrevY:    y,
					Mass:     PuckMass,
					Friction: frictionLevelToValue(g.FrictionLevels[i]),
					Img:      g.allPuckImages[i],
				})
				break
			}
		}
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
