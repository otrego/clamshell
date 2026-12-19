package board

import (
	"container/list"
	"errors"
	"fmt"
	"strings"

	"github.com/otrego/clamshell/go/color"
	"github.com/otrego/clamshell/go/move"
	"github.com/otrego/clamshell/go/point"
)

var (
	// ErrInvalidBoardState is returned when stones without liberties would be
	// left on the board, or when a placement is not on the board.
	ErrInvalidBoardState = errors.New("invalid board state")
	// ErrIllegalMove is returned when a move breaks the rules.
	ErrIllegalMove = errors.New("illegal move")

	// InvalidBoardState is the old name for ErrInvalidBoardState.
	//
	// Deprecated: use ErrInvalidBoardState.
	InvalidBoardState = ErrInvalidBoardState
	// IllegalMove is the old name for ErrIllegalMove.
	//
	// Deprecated: use ErrIllegalMove.
	IllegalMove = ErrIllegalMove
)

// Board Contains the board, capturesStones, and ko
// ko contains a point that is illegal to recapture due to Ko.
type Board struct {
	// The board, arranged in rows (rather than columns).
	board [][]color.Color
	ko    *point.Point
}

// New creates a new size x size board. A size below 1 gives an empty board
// on which every point is out of bounds.
func New(size int) *Board {
	if size < 0 {
		size = 0
	}
	board := Board{
		make([][]color.Color, size),
		nil,
	}

	for i := 0; i < size; i++ {
		board.board[i] = make([]color.Color, size)
	}
	return &board
}

// Size returns the number of rows on the board.
func (b *Board) Size() int { return len(b.board) }

// At returns the color at point pt. Points off the board are Empty.
func (b *Board) At(pt *point.Point) color.Color {
	if pt == nil || !b.inBounds(pt) {
		return color.Empty
	}
	return b.colorAt(pt)
}

// PlaceStone adds a stone to the board and removes captured stones (if any).
// It returns the captured stones, or an error if any Go (baduk) rules were
// broken, in which case the board is unchanged.
//
// A pass (a move with no point) is always legal. It captures nothing and
// lifts the ko restriction.
func (b *Board) PlaceStone(m *move.Move) (move.List, error) {
	if m == nil {
		return nil, fmt.Errorf("%w: nil move", ErrIllegalMove)
	}
	if m.Color() != color.Black && m.Color() != color.White {
		return nil, fmt.Errorf("%w: move %v has no player color", ErrIllegalMove, m)
	}
	if m.IsPass() {
		b.ko = nil
		return nil, nil
	}
	if !b.inBounds(m.Point()) {
		return nil, fmt.Errorf("%w: move %v out of bounds for %dx%d board",
			ErrIllegalMove, m.Point(), b.Size(), b.Size())
	}
	if b.colorAt(m.Point()) != color.Empty {
		return nil, fmt.Errorf("%w: move %v already occupied", ErrIllegalMove, m.Point())
	}

	b.setColor(m)

	capturedStones := b.findCapturedGroups(m)
	if len(capturedStones) == 0 && len(b.capturedStones(m.Point())) != 0 {
		b.setColor(move.New(color.Empty, m.Point()))
		return nil, fmt.Errorf("%w: move %v is suicidal", ErrIllegalMove, m.Point())
	}
	// Retaking a ko captures exactly the one stone that made it. A move at
	// the ko point that captures more than that changes the position and is
	// legal.
	if len(capturedStones) == 1 && b.ko != nil && b.ko.Equal(m.Point()) {
		b.setColor(move.New(color.Empty, m.Point()))
		return nil, fmt.Errorf("%w: %v is an illegal ko move", ErrIllegalMove, m.Point())
	}

	// convert the captured stones into Move objects for convience.
	var captured move.List
	opp := m.Color().Opposite()
	for _, pt := range capturedStones {
		captured = append(captured, move.New(opp, pt))
	}
	captured.Sort()

	b.removeCapturedStones(capturedStones)
	b.ko = b.koAfter(m.Point(), capturedStones)
	return captured, nil
}

// koAfter returns the point that may not be retaken after a move at pt that
// captured the given stones, or nil if the move did not start a ko.
//
// Capturing a single stone is not enough to make a ko. The capturing stone
// must itself stand alone with the captured point as its only liberty, so
// that retaking would recreate the previous position.
func (b *Board) koAfter(pt *point.Point, capturedStones []*point.Point) *point.Point {
	if len(capturedStones) != 1 {
		return nil
	}
	liberties := 0
	for _, n := range b.getNeighbors(pt) {
		if !b.inBounds(n) {
			continue
		}
		switch b.colorAt(n) {
		case color.Empty:
			liberties++
		case b.colorAt(pt):
			return nil // part of a larger group
		}
	}
	if liberties != 1 {
		return nil
	}
	return capturedStones[0]
}

// findCapturedGroups returns the opposing stones captured by *Move m.
//
// Only neighbors of the opposite color are examined. A neighboring group of
// the mover's own color may have no liberties until the captured stones are
// removed, and must not be treated as captured. A group that touches the
// move on more than one side is returned once.
func (b *Board) findCapturedGroups(m *move.Move) []*point.Point {
	pt := m.Point()
	opp := m.Color().Opposite()

	points := b.getNeighbors(pt)
	capturedStones := make([]*point.Point, 0)
	seen := make(map[point.Point]bool)
	for _, point := range points {
		if !b.inBounds(point) || b.colorAt(point) != opp || seen[*point] {
			continue
		}
		for _, captured := range b.capturedStones(point) {
			if !seen[*captured] {
				seen[*captured] = true
				capturedStones = append(capturedStones, captured)
			}
		}
	}
	return capturedStones
}

// removeCapturedStones removes the captured stones from
// the board.
func (b *Board) removeCapturedStones(capturedStones []*point.Point) {
	for _, point := range capturedStones {
		b.setColor(move.New(color.Empty, point))
	}
}

// capturedStones returns the captured stones in group containing Point pt.
// returns nil if no stones were captured.
func (b *Board) capturedStones(pt *point.Point) []*point.Point {
	stoneGroup, captured := b.getStoneGroup(pt)
	if captured {
		return stoneGroup
	}
	return nil
}

// getStoneGroup returns all the points in a stone group containing point pt
// and true if the group is captured
func (b *Board) getStoneGroup(pt *point.Point) ([]*point.Point, bool) {
	expanded := make(map[point.Point]bool)
	captured := true
	// current group color
	c := b.colorAt(pt)

	queue := list.New()
	queue.PushBack(pt)
	for queue.Len() > 0 {
		e := queue.Front()
		queue.Remove(e)
		pt1, ok := e.Value.(*point.Point)
		if !ok {
			panic("e.Value was not of type point.Point")
		}

		if !b.inBounds(pt1) {
			continue
		} else if b.colorAt(pt1) == color.Empty {
			captured = false
		} else if b.colorAt(pt1) == c && !expanded[*pt1] {
			expanded[*pt1] = true
			points := b.getNeighbors(pt1)
			for _, point := range points {
				queue.PushBack(point)
			}
		}
	}

	// The stones in this group
	stoneGroup := make([]*point.Point, len(expanded))
	i := 0
	for key := range expanded {
		stoneGroup[i] = point.New(key.X(), key.Y())
		i++
	}
	return stoneGroup, captured
}

// inBounds returns true if x and y are in bounds
// on the board, false otherwise.
func (b *Board) inBounds(pt *point.Point) bool {
	var x, y int = pt.X(), pt.Y()
	return x >= 0 && y >= 0 && y < len(b.board) && x < len(b.board[y])
}

// colorAt returns the color at point pt.
func (b *Board) colorAt(pt *point.Point) color.Color {
	var x, y int = pt.X(), pt.Y()
	return b.board[y][x]
}

// setColor sets the color m.Color at point m.Point.
func (b *Board) setColor(m *move.Move) {
	var x, y int = m.Point().X(), m.Point().Y()
	b.board[y][x] = m.Color()
}

// getNeighbors returns a list of points neighboring point pt.
// Neighboring points could be out of bounds.
func (b *Board) getNeighbors(pt *point.Point) []*point.Point {
	points := make([]*point.Point, 4)
	points[0] = point.New(pt.X()+1, pt.Y())
	points[1] = point.New(pt.X()-1, pt.Y())
	points[2] = point.New(pt.X(), pt.Y()+1)
	points[3] = point.New(pt.X(), pt.Y()-1)
	return points
}

// SetPlacements force-places moves on the go-board, without performing capture
// logic. A move with the Empty color clears its point. If a placement is not
// on the board, or stones without liberties would be left on the board, an
// error is returned and the board is unchanged.
func (b *Board) SetPlacements(ml move.List) error {
	for _, m := range ml {
		if m == nil || m.IsPass() {
			return fmt.Errorf("%w: placement %v has no point", ErrInvalidBoardState, m)
		}
		if !b.inBounds(m.Point()) {
			return fmt.Errorf("%w: placement %v is out of bounds for %dx%d board",
				ErrInvalidBoardState, m.Point(), b.Size(), b.Size())
		}
	}

	saved := b.FullBoardState()
	for _, m := range ml {
		b.setColor(m)
	}

	// Validate we have a valid board position -- i.e., one without captures
	// lying on the board. A placement can take the last liberty of a group
	// next to it, so neighbors are checked as well as the placed stones.
	explored := make(map[point.Point]bool)
	for _, m := range ml {
		for _, pt := range append(b.getNeighbors(m.Point()), m.Point()) {
			if !b.inBounds(pt) || explored[*pt] || b.colorAt(pt) == color.Empty {
				continue
			}
			stoneGroup, captured := b.getStoneGroup(pt)
			if captured {
				b.board = saved
				return fmt.Errorf("%w: stones at points %v are captured", ErrInvalidBoardState, stoneGroup)
			}
			for _, point := range stoneGroup {
				explored[*point] = true
			}
		}
	}
	return nil
}

// Ko returns the ko point.
func (b *Board) Ko() *point.Point {
	return b.ko
}

// Clone makes a board copy.
func (b *Board) Clone() *Board {
	newb := &Board{
		ko:    b.ko,
		board: make([][]color.Color, len(b.board)),
	}
	for i, row := range b.board {
		newRow := make([]color.Color, len(row))
		copy(newRow, row)
		newb.board[i] = newRow
	}
	return newb
}

// StoneState returns an array of all the current stone positions.
func (b *Board) StoneState() move.List {
	var moves move.List
	for i := 0; i < len(b.board); i++ {
		for j := 0; j < len(b.board[i]); j++ {
			if b.board[i][j] != color.Empty {
				moves = append(moves,
					move.New(b.board[i][j], point.New(j, i)))
			}
		}
	}
	return moves
}

// FullBoardState returns the full board state.
func (b *Board) FullBoardState() [][]color.Color {
	out := make([][]color.Color, len(b.board))
	for i, row := range b.board {
		out[i] = make([]color.Color, len(row))
		copy(out[i], row)
	}
	return out
}

// String returns a string representation of this board.
// For example:
//
//	b.Board {{B, W, B,  },
//	         {W,  , B, B},
//	         { ,  , W,  },
//	         {B,  , W,  }}
//
//	Becomes  [B W B .]
//	         [W . B B]
//	         [. . W .]
//	         [B . W .]
func (b *Board) String() string {
	var sb strings.Builder
	for i := 0; i < len(b.board); i++ {
		// To increase useability of this String function,
		// color.Empty is converted from "" to ".".
		str := make([]string, len(b.board[i]))
		for j := 0; j < len(b.board[i]); j++ {
			if b.ko != nil && b.ko.X() == j && b.ko.Y() == i {
				str[j] = "*"
			} else if b.board[i][j] == color.Empty {
				str[j] = "."
			} else {
				str[j] = string(b.board[i][j])
			}
		}
		sb.WriteString(fmt.Sprintf("%v\n", str))
	}
	return strings.TrimSpace(sb.String())
}
