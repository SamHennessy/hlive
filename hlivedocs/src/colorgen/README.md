# Color Generator Package

A Go package that generates unique CSS colors for whole numbers. Each number will always produce the same color, making it useful for creating visual distinctions between different items or categories.

## Features

- **Deterministic**: Same number always produces the same color
- **Distinct**: Different numbers produce different colors
- **Modern Palette**: Uses contemporary design system colors
- **CSS Ready**: Returns colors in hex (#RRGGBB) and RGBA formats
- **Visual Appeal**: Carefully curated colors with proper saturation and lightness

## Installation

```bash
go get github.com/SamHennessy/hlive/hlivedocs/src/colorgen
```

## Usage

### Basic Usage

```go
package main

import (
    "fmt"
    "github.com/SamHennessy/hlive/hlivedocs/src/colorgen"
)

func main() {
    // Generate a hex color
    color := colorgen.GenerateColor(42)
    fmt.Println(color) // Output: #d45235
    
    // Generate RGBA color with alpha
    rgba := colorgen.GenerateColorRGBA(42, 0.8)
    fmt.Println(rgba) // Output: rgba(212, 82, 53, 0.80)
    
    // Get RGB values as integers
    r, g, b := colorgen.GenerateColorRGB(42)
    fmt.Printf("R=%d, G=%d, B=%d\n", r, g, b)
}
```

### CSS Usage Examples

```go
// Generate colors for different elements
userColor := colorgen.GenerateColor(userID)
categoryColor := colorgen.GenerateColor(categoryID)

// Use in CSS
fmt.Printf("background-color: %s;\n", userColor)
fmt.Printf("border-color: %s;\n", categoryColor)
fmt.Printf("box-shadow: 0 2px 4px %s;\n", colorgen.GenerateColorRGBA(itemID, 0.3))
```

### Example Output

```
Number 1: #6366f1  (Modern Indigo)
Number 2: #8b5cf6  (Modern Violet)
Number 3: #ec4899  (Modern Pink)
Number 10: #f97316 (Modern Orange)
Number 100: #22c55e (Modern Green)
Number 1000: #06b6d4 (Modern Cyan)
Number 10000: #3b82f6 (Modern Blue)
```

## API Reference

### `GenerateColor(number int) string`
Returns a hex color string (#RRGGBB) for the given number.

### `GenerateColorRGB(number int) (r, g, b int)`
Returns RGB values as integers (0-255) for the given number.

### `GenerateColorRGBA(number int, alpha float64) string`
Returns an RGBA color string with the specified alpha value (0.0-1.0).

## How It Works

The package uses a modern approach combining:

1. **Curated Color Palette**: Based on contemporary design systems (Tailwind CSS, Material Design)
2. **Hash-based Selection**: Uses FNV-1a hash to consistently select from the palette
3. **Smart Variations**: Applies three different variations (pastel, standard, saturated) for variety
4. **Color Manipulation**: Converts between hex, RGB, and HSL for precise control

The result is a collection of modern, visually appealing colors that work well together in web applications.

## Testing

Run the tests to see the color generator in action:

```bash
go test ./src/colorgen -v
```

This will show example colors and verify that the same number always produces the same color. 