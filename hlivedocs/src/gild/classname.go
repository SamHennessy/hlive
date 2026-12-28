package gild

import "strings"

// classFor derives a single CSS class name for a tree-sitter capture name,
// e.g. "function.builtin" -> "gild-function-builtin".
func classFor(prefix, capture string) string {
	return prefix + strings.ReplaceAll(capture, ".", "-")
}
