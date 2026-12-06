package richterscale

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

// describeEarthquake returns the "description" of a given magnitude value on the Richter scale.
func describeEarthquake(magnitude float32) string {
	switch {
	case magnitude < 2:
		return "micro"
	case magnitude < 3:
		return "very minor"
	case magnitude < 4:
		return "minor"
	case magnitude < 5:
		return "light"
	case magnitude < 6:
		return "moderate"
	case magnitude < 7:
		return "strong"
	case magnitude < 8:
		return "major"
	case magnitude < 10:
		return "great"
	default:
		return "massive"
	}
}
