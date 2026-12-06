package multidimchess

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

type Position struct {
	Coordinates []int
}

type Piece struct {
	Type     string // e.g. Queen, King, Bishop, etc.
	Color    string // White or Black
	Position Position
}

type Board struct {
	Pieces []Piece
}

const minimumDimensions = 32

func copyPosition(p Position) Position {
	dimensions := minimumDimensions
	if len(p.Coordinates) > dimensions {
		dimensions = len(p.Coordinates)
	}

	coordinates := make([]int, dimensions)
	copy(coordinates, p.Coordinates)
	return Position{Coordinates: coordinates}
}

func copyPiece(p Piece) Piece {
	p.Position = copyPosition(p.Position)
	return p
}

func copyBoard(b Board) Board {
	pieces := make([]Piece, len(b.Pieces))
	for i, piece := range b.Pieces {
		pieces[i] = copyPiece(piece)
	}
	return Board{Pieces: pieces}
}
