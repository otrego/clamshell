// Package snapshot makes a flattened, abstracted snapshot of a game
// position.
//
// This is based on the flattener logic from glift-core:
// https://github.com/artemispax/glift-core/tree/master/src/flattener
package snapshot

import (
	"errors"

	"github.com/otrego/clamshell/go/bbox"
	"github.com/otrego/clamshell/go/board"
	"github.com/otrego/clamshell/go/movetree"
)

// Options contains options for creating flattened snapshots.
type Options struct {
	// CropBox allows users to specify a crop-specification.
	CropBox *bbox.CropBox
}

// Create a new Snapshot from a given movetree and path. A nil opts, or one
// without a CropBox, shows the whole board.
func Create(mt *movetree.MoveTree, pos movetree.Path, opts *Options) (*Snapshot, error) {
	if mt == nil || mt.Root == nil {
		return nil, errors.New("movetree has no root node")
	}
	size := 19
	if mt.Root.GameInfo != nil && mt.Root.GameInfo.Size != 0 {
		size = mt.Root.GameInfo.Size
	}
	n := pos.Apply(mt.Root)
	b, _, err := pos.ApplyToBoard(mt.Root, board.New(size))
	if err != nil {
		return nil, err
	}
	var cbox *bbox.CropBox
	if opts != nil {
		cbox = opts.CropBox
	}
	sb, err := createBoard(b, cbox)
	if err != nil {
		return nil, err
	}
	return &Snapshot{
		Comment: n.Comment,
		Board:   sb,
	}, nil
}

// A Snapshot represents a specific board position, which can be used during
// image generation.
type Snapshot struct {
	// Comment for this position.
	Comment string

	// Board contains the symbolic representation of the display of the board.
	Board *Board
}
