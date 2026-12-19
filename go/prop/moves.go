package prop

import (
	"errors"
	"fmt"

	"github.com/otrego/clamshell/go/color"
	"github.com/otrego/clamshell/go/move"
	"github.com/otrego/clamshell/go/movetree"
)

var ErrMove = errors.New("error converting move property B or W")

// movesConv is an SGF converter for moves B,W.
var movesConv = &SGFConverter{
	Props: []Prop{"B", "W"},
	Scope: AllScope,
	From: func(n *movetree.Node, prop string, data []string) error {
		col, err := color.FromSGFProp(prop)
		if err != nil {
			return err
		}
		if n.Move != nil {
			return fmt.Errorf("found two moves on one node at move: %w", ErrMove)
		}
		if len(data) != 1 && len(data) != 0 {
			return fmt.Errorf("expected black move data to have exactly one value or zero values: %w", ErrMove)
		}
		if len(data) == 0 {
			data = []string{""}
		}
		if data[0] == "tt" && boardSize(n) <= 19 {
			// Older SGF versions write a pass as "tt" on boards up to 19x19,
			// where that point is off the board.
			data[0] = ""
		}
		move, err := move.FromSGFPoint(col, data[0])
		if err != nil {
			return err
		}
		n.Move = move
		return nil
	},
	To: func(n *movetree.Node) (string, error) {
		mv := n.Move
		if mv == nil {
			return "", nil
		}
		var col string
		if mv.Color() == color.Black {
			col = "B"
		} else if mv.Color() == color.White {
			col = "W"
		} else {
			return "", fmt.Errorf("move %v has no player color: %w", mv, ErrMove)
		}
		if mv.IsPass() {
			// Return non-nil slice to indicate it should be stored.
			return col + "[]", nil
		}
		sgfPt, err := mv.Point().ToSGF()
		if err != nil {
			return "", err
		}
		return col + "[" + sgfPt + "]", nil
	},
}

// boardSize finds the board size for the tree that n belongs to, treating an
// unspecified size as 19.
func boardSize(n *movetree.Node) int {
	root := n.Root()
	if root.GameInfo == nil || root.GameInfo.Size == 0 {
		return 19
	}
	return root.GameInfo.Size
}
