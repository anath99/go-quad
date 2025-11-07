package piscine

import (
	"fmt"
	"strings"
)

// QuadA prints a rectangle of width x and height y.
// Corners: 'o', horizontal edges: '-', vertical edges: '|', interior: ' '.
func QuadA(x, y int) {
	if x <= 0 || y <= 0 {
		return // nothing to print for non-positive dimensions
	}

	// top line
	if x == 1 {
		fmt.Println("o")
	} else {
		fmt.Println("o" + strings.Repeat("-", x-2) + "o")
	}

	// middle lines (if any)
	for i := 0; i < y-2; i++ {
		if x == 1 {
			fmt.Println("|")
		} else {
			fmt.Println("|" + strings.Repeat(" ", x-2) + "|")
		}
	}

	// bottom line (only if height >= 2)
	if y >= 2 {
		if x == 1 {
			fmt.Println("o")
		} else {
			fmt.Println("o" + strings.Repeat("-", x-2) + "o")
		}
	}
}

func main() {
	// example from the prompt: width=5, height=3
	QuadA(5, 3)
}
