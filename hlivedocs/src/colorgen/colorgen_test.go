package colorgen

import (
	"fmt"
	"testing"
)

func TestGenerateColor(t *testing.T) {
	// Test that the same number always produces the same color
	color1 := GenerateColor(42)
	color2 := GenerateColor(42)
	if color1 != color2 {
		t.Errorf("Expected same color for same number, got %s and %s", color1, color2)
	}

	// Test that different numbers produce different colors
	color3 := GenerateColor(43)
	if color1 == color3 {
		t.Errorf("Expected different colors for different numbers, got %s for both", color1)
	}

	// Test hex color format
	if len(color1) != 7 || color1[0] != '#' {
		t.Errorf("Expected hex color format (#RRGGBB), got %s", color1)
	}

	fmt.Printf("Test colors: 42=%s, 43=%s\n", color1, color3)
}

func TestGenerateColorRGB(t *testing.T) {
	r, g, b := GenerateColorRGB(123)

	// Test that RGB values are within valid range
	if r < 0 || r > 255 || g < 0 || g > 255 || b < 0 || b > 255 {
		t.Errorf("RGB values out of range: R=%d, G=%d, B=%d", r, g, b)
	}

	fmt.Printf("RGB values for 123: R=%d, G=%d, B=%d\n", r, g, b)
}

func TestGenerateColorRGBA(t *testing.T) {
	rgba := GenerateColorRGBA(456, 0.8)

	// Test RGBA format
	expectedPrefix := "rgba("
	if len(rgba) < len(expectedPrefix) || rgba[:len(expectedPrefix)] != expectedPrefix {
		t.Errorf("Expected RGBA format, got %s", rgba)
	}

	fmt.Printf("RGBA for 456: %s\n", rgba)
}

func ExampleGenerateColor() {
	// Generate colors for different numbers
	numbers := []int{1, 2, 3, 10, 100, 1000, 10000}
	
	fmt.Println("Generated modern colors for different numbers:")
	for _, num := range numbers {
		color := GenerateColor(num)
		fmt.Printf("Number %d: %s\n", num, color)
	}
	
	// Test consistency
	color1 := GenerateColor(42)
	color2 := GenerateColor(42)
	fmt.Printf("Consistency test: %s == %s: %t\n", color1, color2, color1 == color2)
	
	// Show a range of modern colors
	fmt.Println("\nModern color palette samples:")
	for i := 1; i <= 20; i++ {
		color := GenerateColor(i)
		fmt.Printf("%s ", color)
		if i%5 == 0 {
			fmt.Println()
		}
	}
}
