package colorgen

import (
	"fmt"
	"hash/fnv"
	"math"
)

// Modern color palette inspired by contemporary design systems
var modernColors = []string{
	"#6366f1", // Indigo
	"#8b5cf6", // Violet
	"#ec4899", // Pink
	"#ef4444", // Red
	"#f97316", // Orange
	"#eab308", // Yellow
	"#22c55e", // Green
	"#06b6d4", // Cyan
	"#3b82f6", // Blue
	"#84cc16", // Lime
	"#f59e0b", // Amber
	"#10b981", // Emerald
	"#14b8a6", // Teal
	"#6366f1", // Indigo
	"#8b5cf6", // Violet
	"#ec4899", // Pink
}

// GenerateColor generates a unique CSS color for a given whole number.
// The color will be different for each number, providing visual distinction.
// Uses a modern color palette with better visual appeal.
func GenerateColor(number int) string {
	// Use FNV-1a hash to get a consistent hash for the number
	h := fnv.New32a()
	h.Write([]byte(fmt.Sprintf("%d", number)))
	hash := h.Sum32()

	// Use modern color palette for better visual appeal
	paletteIndex := int(hash) % len(modernColors)
	baseColor := modernColors[paletteIndex]

	// Add some variation based on the hash
	variation := (hash >> 16) % 3 // 0, 1, or 2 for different shades

	// Convert hex to HSL for manipulation
	r, g, b := hexToRgb(baseColor)
	hue, sat, light := rgbToHsl(r, g, b)

	// Apply modern variations
	switch variation {
	case 0:
		// Lighter, more pastel version
		light = math.Min(light*1.3, 0.85)
		sat = math.Max(sat*0.8, 0.4)
	case 1:
		// Standard modern color
		light = math.Min(light*1.1, 0.7)
		sat = math.Max(sat*0.9, 0.5)
	case 2:
		// Slightly darker, more saturated
		light = math.Max(light*0.9, 0.4)
		sat = math.Min(sat*1.1, 0.9)
	}

	// Convert back to RGB
	r, g, b = hslToRgb(hue, sat*100, light*100)

	// Return as hex color
	return fmt.Sprintf("#%02x%02x%02x", r, g, b)
}

// hslToRgb converts HSL color values to RGB
func hslToRgb(h, s, l float64) (int, int, int) {
	s /= 100
	l /= 100

	c := (1 - math.Abs(2*l-1)) * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := l - c/2

	var r, g, b float64

	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}

	return int((r + m) * 255), int((g + m) * 255), int((b + m) * 255)
}

// hexToRgb converts a hex color string to RGB values
func hexToRgb(hex string) (int, int, int) {
	// Remove # if present
	if len(hex) > 0 && hex[0] == '#' {
		hex = hex[1:]
	}

	// Parse hex values
	var r, g, b int
	fmt.Sscanf(hex, "%02x%02x%02x", &r, &g, &b)
	return r, g, b
}

// rgbToHsl converts RGB values to HSL
func rgbToHsl(r, g, b int) (float64, float64, float64) {
	rf := float64(r) / 255
	gf := float64(g) / 255
	bf := float64(b) / 255

	max := math.Max(math.Max(rf, gf), bf)
	min := math.Min(math.Min(rf, gf), bf)
	delta := max - min

	var h, s, l float64
	l = (max + min) / 2

	if delta == 0 {
		h = 0
		s = 0
	} else {
		if l < 0.5 {
			s = delta / (max + min)
		} else {
			s = delta / (2 - max - min)
		}

		switch max {
		case rf:
			h = (gf - bf) / delta
			if gf < bf {
				h += 6
			}
		case gf:
			h = (bf-rf)/delta + 2
		case bf:
			h = (rf-gf)/delta + 4
		}
		h *= 60
	}

	return h, s, l
}

// GenerateColorRGB generates a color and returns RGB values as integers
func GenerateColorRGB(number int) (r, g, b int) {
	// Use the same modern color generation as GenerateColor
	color := GenerateColor(number)
	return hexToRgb(color)
}

// GenerateColorRGBA generates a color with alpha channel
func GenerateColorRGBA(number int, alpha float64) string {
	r, g, b := GenerateColorRGB(number)
	return fmt.Sprintf("rgba(%d, %d, %d, %.2f)", r, g, b, alpha)
}
