package bbox

import (
	"fmt"

	"github.com/otrego/clamshell/go/point"
)

// A CropBox is a bounding box that contains a strict subset of a board.
type CropBox struct {
	BBox         *BoundingBox
	OriginalSize int
}

// CroppingPreset is a convenience enum for specifying a cropping direction.
type CroppingPreset int

const (
	//TopLeft see below
	// X -
	// - -
	TopLeft CroppingPreset = iota

	//TopRight see below
	// - X
	// - -
	TopRight

	//BottomRight see below
	// - -
	// - X
	BottomRight

	//BottomLeft see below
	// - -
	// X -
	BottomLeft

	//Top see below
	// X X
	// - -
	Top

	//Left see below
	// X -
	// X -
	Left

	//Right see below
	// - X
	// - X
	Right

	//Bottom see below
	// - -
	// X X
	Bottom

	//All see below
	// X X
	// X X
	All
)

// CropBoxFromPreset creates a cropping box from the original board size
// (typically 9, 13, 19).
//
// Following the SGF convention, the top left is 0,0. X counts columns and Y
// counts rows. The bottom-right point of the box is exclusive, so Width and
// Height are the number of columns and rows shown and the whole board is
// (0,0) to (boardSize,boardSize).
//
// A half shows one line past the middle of the board, and a corner is one
// line wider than it is tall. Opposite presets mirror each other: on a 19x19
// board Left is columns 0-10 and Right is columns 8-18.
func CropBoxFromPreset(p CroppingPreset, boardSize int) (*CropBox, error) {
	if boardSize < 1 {
		return nil, fmt.Errorf("error while creating cropbox: board size was %d, but must be at least 1", boardSize)
	}
	bs := boardSize
	clamp := func(v int) int {
		return max(0, min(v, bs))
	}

	// near is where a left or top half ends; far is where the mirrored right
	// or bottom half begins. The wide variants are for the long side of a
	// corner.
	near := clamp(bs/2 + 2)
	nearWide := clamp(bs/2 + 3)
	far := bs - near
	farWide := bs - nearWide

	top, left, bot, right := 0, 0, bs, bs

	switch p {
	case All: // nothing to change
	case Left:
		right = near
	case Right:
		left = far
	case Top:
		bot = near
	case Bottom:
		top = far
	case TopLeft:
		bot = near
		right = nearWide
	case TopRight:
		bot = near
		left = farWide
	case BottomLeft:
		top = far
		right = nearWide
	case BottomRight:
		top = far
		left = farWide
	default:
		return nil, fmt.Errorf("error while creating cropbox: unknown cropping preset %d", p)
	}
	bb, err := New(point.New(left, top), point.New(right, bot))
	if err != nil {
		return nil, fmt.Errorf("error while creating cropbox: %v", err)
	}
	return &CropBox{
		BBox:         bb,
		OriginalSize: boardSize,
	}, nil
}
