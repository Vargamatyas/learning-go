package repaint

import "fmt"

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

// repaintColor returns the complementary of the color received as argument or an error for an unknown color.
func repaintColor(color string) (string, error) {
	switch color {
	case "violet":
		return "amber", nil
	case "amber":
		return "violet", nil
	default:
		return "", fmt.Errorf("unknown color %q", color)
	}
}
