package snapshot

import (
	"fmt"
	"strings"

	"github.com/otrego/clamshell/go/bbox"
	"github.com/otrego/clamshell/go/board"
	"github.com/otrego/clamshell/go/point"
	"github.com/otrego/clamshell/snapshot/symbol"
)

// createBoard creates a Board snapshot from some board state. A nil cbox
// means the whole board.
func createBoard(b *board.Board, cbox *bbox.CropBox) (*Board, error) {
	size := b.Size()
	if cbox == nil {
		var err error
		if cbox, err = bbox.CropBoxFromPreset(bbox.All, size); err != nil {
			return nil, err
		}
	}
	bb := cbox.BBox
	if bb == nil || cbox.OriginalSize != size {
		return nil, fmt.Errorf("crop box is for a board of size %d, but the board is %dx%d", cbox.OriginalSize, size, size)
	}
	if bb.Left() < 0 || bb.Top() < 0 || bb.Right() > size || bb.Bottom() > size {
		return nil, fmt.Errorf("crop box %v-%v does not fit on a %dx%d board", bb.TopLeft(), bb.BotRight(), size, size)
	}

	// Intersections are indexed from the corner of the crop box, so the first
	// row and column are always 0 whatever part of the board is shown.
	intz := make([][]*Intersection, bb.Height())
	for r := range intz {
		intz[r] = make([]*Intersection, bb.Width())
		for c := range intz[r] {
			pt := point.New(bb.Left()+c, bb.Top()+r)
			intz[r][c] = &Intersection{
				Point: pt,
				Base:  baseSymbol(pt, size),
				Stone: symbol.StoneFromColor(b.At(pt)),
			}
		}
	}
	return &Board{
		Intersections: intz,
		CropBox:       cbox,
	}, nil
}

// baseSymbol picks the board symbol under a point: a corner, an edge, a star
// point or an ordinary intersection.
func baseSymbol(pt *point.Point, size int) symbol.Symbol {
	x, y, last := pt.X(), pt.Y(), size-1
	switch {
	case x == 0 && y == 0:
		return symbol.TopLeft
	case x == last && y == 0:
		return symbol.TopRight
	case x == 0 && y == last:
		return symbol.BottomLeft
	case x == last && y == last:
		return symbol.BottomRight
	case y == 0:
		return symbol.TopEdge
	case y == last:
		return symbol.BottomEdge
	case x == 0:
		return symbol.LeftEdge
	case x == last:
		return symbol.RightEdge
	case isStarPoint(x, y, size):
		return symbol.StarPoint
	}
	return symbol.Center
}

// starLines are the lines that carry star points on the standard boards.
var starLines = map[int][]int{
	9:  {2, 4, 6},
	13: {3, 6, 9},
	19: {3, 9, 15},
}

func isStarPoint(x, y, size int) bool {
	lines := starLines[size]
	onLine := func(v int) bool {
		for _, l := range lines {
			if l == v {
				return true
			}
		}
		return false
	}
	if !onLine(x) || !onLine(y) {
		return false
	}
	if size == 9 {
		// 9x9 has the four corner points and the center only.
		mid := size / 2
		return (x == mid) == (y == mid)
	}
	return true
}

// Board is a snapshot-board representation. It can be cropped.
type Board struct {
	// Intersections contain the intersections for the board, in rows. They
	// are indexed from the top-left corner of the crop box; each
	// intersection's Point says where it is on the full board.
	Intersections [][]*Intersection

	// The CropBox for the board, specifying the original size and the cropped
	// bounding box.
	CropBox *bbox.CropBox
}

// String draws the board with one character per intersection. This method is
// primarily for debugging.
func (b *Board) String() string {
	var sb strings.Builder
	for i, row := range b.Intersections {
		if i > 0 {
			sb.WriteString("\n")
		}
		for _, n := range row {
			sb.WriteString(n.TopLayerUnicodeString())
		}
	}
	return sb.String()
}
