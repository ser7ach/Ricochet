package main

import (
	"bytes"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"image/color"
	"math"
	"time"
)

type Renderer struct {
	backgroundImg      *ebiten.Image
	arrowImg           *ebiten.Image
	helpOverlayImg     *ebiten.Image
	puckDrawOptions    *ebiten.DrawImageOptions
	arrowDrawOptions   *ebiten.DrawImageOptions
	defaultFaceSource  *text.GoTextFaceSource
	orbitronFaceSource *text.GoTextFaceSource
	boldFaceSource     *text.GoTextFaceSource
}

func NewRenderer() *Renderer {
	return &Renderer{
		puckDrawOptions:  &ebiten.DrawImageOptions{},
		arrowDrawOptions: &ebiten.DrawImageOptions{},
	}
}

func (r *Renderer) DrawGame(screen *ebiten.Image, g *Game) {
	// Draw background
	screen.DrawImage(r.backgroundImg, nil)
	// Calculate interpolation factor for smooth rendering
	alpha := ebiten.ActualFPS() / 60.0
	// Draw all pucks
	for _, p := range g.Pucks {
		drawX := p.PrevX*(1-alpha) + p.X*alpha
		drawY := p.PrevY*(1-alpha) + p.Y*alpha
		op := r.puckDrawOptions
		op.GeoM.Reset()
		op.GeoM.Translate(-PuckRadius, -PuckRadius)
		op.GeoM.Rotate(p.Angle)
		op.GeoM.Translate(drawX, drawY)
		screen.DrawImage(p.Img, op)
	}
	// Draw UI for selected puck
	selPuck := g.Pucks[g.Selected]
	selDrawX := selPuck.PrevX*(1-alpha) + selPuck.X*alpha
	selDrawY := selPuck.PrevY*(1-alpha) + selPuck.Y*alpha
	// Draw arrow if puck is stopped
	if !selPuck.IsMoving() {
		r.drawArrow(screen, selDrawX, selDrawY, g.StrikeDirX, g.StrikeDirY)
		r.drawCrosshair(screen, g.virtualCursorX, g.virtualCursorY, g.cursorAnimTime)
	}
	// Draw property indicators
	if time.Now().Before(g.showPropertiesUntil) {
		r.drawProperties(screen, selDrawX, selDrawY, g)
	}
	// Draw welcome message
	if time.Now().Before(g.showWelcomeUntil) {
		r.drawWelcomeMessage(screen)
	}
	// Draw restart message
	if time.Now().Before(g.showRestartUntil) {
		r.drawRestartMessage(screen)
	}
	// Draw help screen
	if g.showHelp {
		r.drawHelpScreen(screen)
	}
}

func (r *Renderer) drawArrow(screen *ebiten.Image, x, y, dirX, dirY float64) {
	arrowOp := r.arrowDrawOptions
	arrowOp.GeoM.Reset()
	_, arrowH := r.arrowImg.Bounds().Dx(), r.arrowImg.Bounds().Dy()
	arrowOp.GeoM.Translate(0, -float64(arrowH)/2)
	angle := math.Atan2(dirY, dirX)
	arrowOp.GeoM.Rotate(angle)
	arrowX := x + dirX*(PuckRadius+float64(arrowH)/2-30)
	arrowY := y + dirY*(PuckRadius+float64(arrowH)/2-30)
	arrowOp.GeoM.Translate(arrowX, arrowY)
	screen.DrawImage(r.arrowImg, arrowOp)
}

func (r *Renderer) drawCrosshair(screen *ebiten.Image, x, y, animTime float64) {
	minBrightness := 120.0
	maxBrightness := 255.0
	brightness := (math.Sin(animTime) + 1) / 2.0
	colorVal := uint8(minBrightness + brightness*(maxBrightness-minBrightness))
	clr := color.RGBA{R: 255, G: colorVal, B: colorVal, A: 200}
	size := 15.0
	circleRadius := 12.0
	// Draw circle ring
	for j := -circleRadius - 1; j <= circleRadius+1; j++ {
		for i := -circleRadius - 1; i <= circleRadius+1; i++ {
			distSq := i*i + j*j
			if distSq >= (circleRadius-0.5)*(circleRadius-0.5) && distSq <= (circleRadius+0.5)*(circleRadius+0.5) {
				px, py := int(x+i), int(y+j)
				screen.Set(px, py, clr)
			}
		}
	}
	// Draw crosshair lines
	for i := -size; i <= size; i++ {
		for j := -1; j <= 1; j++ {
			// Horizontal
			px, py := int(x+i), int(y+float64(j))
			if px >= 0 && px < ScreenWidth && py >= 0 && py < ScreenHeight {
				screen.Set(px, py, clr)
			}
			// Vertical
			px, py = int(x+float64(j)), int(y+i)
			if px >= 0 && px < ScreenWidth && py >= 0 && py < ScreenHeight {
				screen.Set(px, py, clr)
			}
		}
	}
	// Center dot
	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			px, py := int(x)+dx, int(y)+dy
			if px >= 0 && px < ScreenWidth && py >= 0 && py < ScreenHeight {
				screen.Set(px, py, clr)
			}
		}
	}
}

func (r *Renderer) drawProperties(screen *ebiten.Image, x, y float64, g *Game) {
	forceStr, forceColor := getBipolarValueStringAndColor(g.StrikeSpeed, MinForce, MaxForce, false)
	r.drawPropertyText(screen, x, y-14, "Force: ", forceStr, 13, forceColor)
	frictionStr, frictionColor := getBipolarValueStringAndColor(float64(g.FrictionLevels[g.Selected]), 1, 20, false)
	r.drawPropertyText(screen, x, y+2, "Friction: ", frictionStr, 13, frictionColor)
	massStr, massColor := getBipolarValueStringAndColor(g.Pucks[g.Selected].Mass, MinMass, MaxMass, false)
	r.drawPropertyText(screen, x, y+18, "Mass: ", massStr, 13, massColor)
}

func (r *Renderer) drawPropertyText(screen *ebiten.Image, x, y float64, label, value string, size float64, valueColor color.Color) {
	face := &text.GoTextFace{Source: r.defaultFaceSource, Size: size}
	combinedText := label + value
	totalW, totalH := text.Measure(combinedText, face, 0)
	labelW, _ := text.Measure(label, face, 0)
	startX := x - totalW/2
	startY := y - totalH/2
	// Draw shadow
	shadowOp := &text.DrawOptions{}
	shadowOp.GeoM.Translate(startX+1, startY+1)
	shadowOp.ColorScale.ScaleWithColor(color.Black)
	text.Draw(screen, combinedText, face, shadowOp)
	// Draw label
	labelOp := &text.DrawOptions{}
	labelOp.GeoM.Translate(startX, startY)
	labelOp.ColorScale.ScaleWithColor(color.White)
	text.Draw(screen, label, face, labelOp)
	// Draw value
	valueOp := &text.DrawOptions{}
	valueOp.GeoM.Translate(startX+labelW, startY)
	valueOp.ColorScale.ScaleWithColor(valueColor)
	text.Draw(screen, value, face, valueOp)
}

func (r *Renderer) drawWelcomeMessage(screen *ebiten.Image) {
	line1 := "WELCOME TO RICOCHET"
	line2 := "F1 for help"
	textColor := color.RGBA{R: 192, G: 192, B: 192, A: 255}
	line1X := float64(ScreenWidth / 2)
	line1Y := float64(ScreenHeight/2) - 20
	r.drawOutlinedText(screen, line1, line1X, line1Y, 48, textColor, r.orbitronFaceSource)
	line1Face := &text.GoTextFace{Source: r.orbitronFaceSource, Size: 48}
	line1W, _ := text.Measure(line1, line1Face, 0)
	line2Face := &text.GoTextFace{Source: r.orbitronFaceSource, Size: 20}
	line2W, _ := text.Measure(line2, line2Face, 0)
	line2X := (line1X + line1W/2) - (line2W / 2)
	line2Y := line1Y + 48
	r.drawShadowedText(screen, line2, line2X, line2Y, 20, textColor, r.orbitronFaceSource)
}

func (r *Renderer) drawRestartMessage(screen *ebiten.Image) {
	restartStr := "RESTART"
	textColor := color.RGBA{R: 192, G: 192, B: 192, A: 255}
	x := float64(ScreenWidth / 2)
	y := float64(ScreenHeight / 2)
	r.drawOutlinedText(screen, restartStr, x, y, 64, textColor, r.orbitronFaceSource)
}

func (r *Renderer) drawHelpScreen(screen *ebiten.Image) {
	screen.DrawImage(r.helpOverlayImg, nil)
	textColor := color.RGBA{R: 180, G: 180, B: 180, A: 255}
	x := float64(ScreenWidth / 2)
	y := 150.0
	helpLines := []string{
		"F1 : TOGGLE HELP",
		"",
		"1-9, 0 : SELECT PUCK",
		"MOUSE : AIM DIRECTION",
		"LEFT-CLICK : SHOOT PUCK",
		"RIGHT-CLICK : STOP ALL PUCKS",
		"",
		"MOUSE WHEEL : ADJUST SHOOTING FORCE",
		"Q / W : DECREASE / INCREASE FRICTION",
		"A / S : DECREASE / INCREASE MASS",
		"Z / X : APPLY INSTANT SPIN",
		"",
		"← / → : CHANGE MUSIC",
		"↑ / ↓ : MUSIC VOLUME",
		"",
		"R : RESTART",
		"",
		"CLICK 'X' TO EXIT",
	}
	r.drawHelpText(screen, helpLines, x, y, 22, textColor)
}

func (r *Renderer) drawOutlinedText(screen *ebiten.Image, str string, x, y, size float64, clr color.Color, source *text.GoTextFaceSource) {
	face := &text.GoTextFace{Source: source, Size: size}
	op := &text.DrawOptions{}
	op.GeoM.Translate(x, y)
	op.PrimaryAlign = text.AlignCenter
	op.SecondaryAlign = text.AlignCenter
	// Draw outline
	offsets := []struct{ dx, dy float64 }{{-1, -1}, {-1, 1}, {1, -1}, {1, 1}, {-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	op.ColorScale.ScaleWithColor(color.Black)
	for _, offset := range offsets {
		op.GeoM.Translate(offset.dx, offset.dy)
		text.Draw(screen, str, face, op)
		op.GeoM.Translate(-offset.dx, -offset.dy)
	}
	// Draw main text
	op.ColorScale.Reset()
	op.ColorScale.ScaleWithColor(clr)
	text.Draw(screen, str, face, op)
}

func (r *Renderer) drawShadowedText(screen *ebiten.Image, str string, x, y, size float64, clr color.Color, source *text.GoTextFaceSource) {
	face := &text.GoTextFace{Source: source, Size: size}
	op := &text.DrawOptions{}
	op.GeoM.Translate(x, y)
	op.PrimaryAlign = text.AlignCenter
	op.SecondaryAlign = text.AlignCenter
	// Shadow
	op.GeoM.Translate(1, 1)
	op.ColorScale.ScaleWithColor(color.Black)
	text.Draw(screen, str, face, op)
	op.GeoM.Translate(-1, -1)
	// Main text
	op.ColorScale.Reset()
	op.ColorScale.ScaleWithColor(clr)
	text.Draw(screen, str, face, op)
}

func (r *Renderer) drawHelpText(screen *ebiten.Image, lines []string, x, y, size float64, clr color.Color) {
	face := &text.GoTextFace{Source: r.defaultFaceSource, Size: size}
	m := face.Metrics()
	lineHeight := m.HAscent + m.HDescent + m.HLineGap
	brightColor := color.White
	currentY := y
	for _, line := range lines {
		if line == "" {
			currentY += lineHeight
			continue
		}
		parts := bytes.SplitN([]byte(line), []byte(" : "), 2)
		if len(parts) == 2 {
			leftPart := string(parts[0]) + " : "
			rightPart := string(parts[1])
			leftFace := &text.GoTextFace{Source: r.boldFaceSource, Size: size}
			rightFace := &text.GoTextFace{Source: r.defaultFaceSource, Size: size}
			leftW, _ := text.Measure(leftPart, leftFace, 0)
			rightW, _ := text.Measure(rightPart, rightFace, 0)
			totalW := leftW + rightW
			startX := x - totalW/2
			// Shadow
			shadowOp := &text.DrawOptions{}
			shadowOp.GeoM.Translate(startX+1, currentY+1)
			shadowOp.ColorScale.ScaleWithColor(color.Black)
			text.Draw(screen, leftPart, leftFace, shadowOp)
			text.Draw(screen, rightPart, rightFace, shadowOp)
			// Main text
			leftOp := &text.DrawOptions{}
			leftOp.GeoM.Translate(startX, currentY)
			leftOp.ColorScale.ScaleWithColor(brightColor)
			text.Draw(screen, leftPart, leftFace, leftOp)
			rightOp := &text.DrawOptions{}
			rightOp.GeoM.Translate(startX+leftW, currentY)
			rightOp.ColorScale.ScaleWithColor(clr)
			text.Draw(screen, rightPart, rightFace, rightOp)
		} else {
			// Simple centered line
			opShadow := &text.DrawOptions{}
			opShadow.PrimaryAlign = text.AlignCenter
			opShadow.SecondaryAlign = text.AlignCenter
			opShadow.GeoM.Translate(x+1, currentY+1)
			opShadow.ColorScale.ScaleWithColor(color.Black)
			text.Draw(screen, line, face, opShadow)
			op := &text.DrawOptions{}
			op.PrimaryAlign = text.AlignCenter
			op.SecondaryAlign = text.AlignCenter
			op.GeoM.Translate(x, currentY)
			op.ColorScale.ScaleWithColor(clr)
			text.Draw(screen, line, face, op)
		}
		currentY += lineHeight
	}
}
