// Package problems turns positions in a game into standalone problems.
package problems

import (
	"fmt"

	"github.com/otrego/clamshell/go/board"
	"github.com/otrego/clamshell/go/color"
	"github.com/otrego/clamshell/go/movetree"
)

// Flatten takes a Path and a MoveTree and returns the root of the flat
// movetree. The flat movetree ignores the last two nodes of the treepath.
//
// The stones on the board become placements on the root. Board size, komi
// and the other root properties are carried over, and the player to move is
// set to whoever plays next in the position.
func Flatten(tp movetree.Path, g *movetree.MoveTree) (*movetree.MoveTree, error) {
	b, toMove, err := populate(tp, g)
	if err != nil {
		return nil, err
	}

	gflat := movetree.New()
	gflat.Root.Placements = b.StoneState()
	gflat.Root.GameInfo.Size = b.Size()
	gflat.Root.GameInfo.Player = toMove
	if g.Root.GameInfo != nil && g.Root.GameInfo.Komi != nil {
		komi := *g.Root.GameInfo.Komi
		gflat.Root.GameInfo.Komi = &komi
	}

	for key, value := range g.Root.SGFProperties {
		gflat.Root.SGFProperties[key] = value
	}

	return gflat, nil
}

// PopulateBoard populates a go board given a MoveTree and Path. Captures are
// intentionally discarded here. Returns the populated board.
func PopulateBoard(tp movetree.Path, g *movetree.MoveTree) (*board.Board, error) {
	b, _, err := populate(tp, g)
	return b, err
}

// populate plays the game out along tp, stopping two nodes short of its end,
// and returns the board and the player to move next.
func populate(tp movetree.Path, g *movetree.MoveTree) (*board.Board, color.Color, error) {
	if g == nil || g.Root == nil {
		return nil, color.Empty, fmt.Errorf("movetree has no root node")
	}
	n := g.Root
	size := 19
	toMove := color.Black
	if n.GameInfo != nil {
		if n.GameInfo.Size != 0 {
			size = n.GameInfo.Size
		}
		if n.GameInfo.Player != color.Empty {
			toMove = n.GameInfo.Player
		}
	}

	b := board.New(size)
	if err := b.SetPlacements(n.Placements); err != nil {
		return nil, color.Empty, fmt.Errorf("at the root: %w", err)
	}
	if n.Move != nil && n.Move.Color() != color.Empty {
		if _, err := b.PlaceStone(n.Move); err != nil {
			return nil, color.Empty, fmt.Errorf("at the root: %w", err)
		}
		toMove = n.Move.Color().Opposite()
	}

	// tp ends one move after the blunder, so we follow the treepath
	// to the move right before the blunder using len(tp) - 2;
	for i := 0; i < len(tp)-2; i++ {
		n = n.Next(tp[i])
		if n == nil {
			return nil, color.Empty, fmt.Errorf("treepath leads to nil movetree node")
		}
		if err := b.SetPlacements(n.Placements); err != nil {
			return nil, color.Empty, fmt.Errorf("at move %d: %w", n.MoveNum(), err)
		}
		if n.Move == nil || n.Move.Color() == color.Empty {
			// A node with no move, such as a setup or comment-only node.
			continue
		}
		if _, err := b.PlaceStone(n.Move); err != nil {
			return nil, color.Empty, fmt.Errorf("at move %d: %w", n.MoveNum(), err)
		}
		toMove = n.Move.Color().Opposite()
	}
	return b, toMove, nil
}
