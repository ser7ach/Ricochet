package main

import (
	"image/color"
	"math"
)

// getBipolarValueStringAndColor determines the color and string for a value
func getBipolarValueStringAndColor(val, min, max float64, bipolar bool) (string, color.Color) {
	var str string
	if val == float64(int(val)) {
		str = itoa(int(val))
	} else {
		str = formatFloat(val)
	}
	var ratio float64
	if bipolar {
		ratio = math.Abs(val) / max
	} else {
		ratio = (val - min) / (max - min)
	}
	if ratio < 0.33 {
		return str, color.RGBA{R: 0, G: 255, B: 0, A: 255} // Green
	} else if ratio < 0.66 {
		return str, color.RGBA{R: 255, G: 165, B: 0, A: 255} // Orange
	}
	return str, color.RGBA{R: 255, G: 0, B: 0, A: 255} // Red
}

// itoa converts int to string without fmt
func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	neg := false
	if i < 0 {
		neg = true
		i = -i
	}
	var b [20]byte
	bp := len(b)
	for i > 0 {
		bp--
		b[bp] = byte('0' + i%10)
		i /= 10
	}
	if neg {
		bp--
		b[bp] = '-'
	}
	return string(b[bp:])
}

// formatFloat converts float to string with 1 decimal place
func formatFloat(f float64) string {
	i := int(f * 10)
	return itoa(i/10) + "." + itoa(i%10)
}
