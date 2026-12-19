// Package kataprob finds problems from games that have katago-analysis data
// attached. It is assumed that all games have the relevant katago analysis data
// attached before this point.
package kataprob

import (
	"github.com/golang/glog"
	"github.com/otrego/clamshell/go/color"
	"github.com/otrego/clamshell/go/movetree"
	"github.com/otrego/clamshell/katago"
)

// DefaultPointThreshold is the number of points a move must lose to be
// called a blunder when no other threshold is given.
const DefaultPointThreshold = 3.0

// FindBlunderOptions contains options for blunder detection.
type FindBlunderOptions struct {
	// PointThreshold is the number of points a move must lose to count as a
	// blunder. Zero or less means DefaultPointThreshold.
	PointThreshold float64

	// Color limits the search to one player's blunders. Empty means both.
	Color color.Color
}

// FindBlunders finds the moves on the main line that lost at least
// DefaultPointThreshold points, for either player.
//
// The score leads attached to the game must be from Black's point of view
// (positive means Black is ahead), which is what katago reports when its
// analysis config has reportAnalysisWinratesAs = BLACK.
//
// Each returned path has one entry per node from the root to the blundering
// move, the root included. Read as an ordinary path from the root it
// therefore ends one move after the blunder, which is the form
// problems.Flatten expects.
func FindBlunders(g *movetree.MoveTree) ([]movetree.Path, error) {
	return FindBlundersWithOptions(g, nil)
}

// FindBlundersWithOptions is FindBlunders with a chosen threshold and,
// optionally, for one player only.
func FindBlundersWithOptions(g *movetree.MoveTree, opt *FindBlunderOptions) ([]movetree.Path, error) {
	threshold := DefaultPointThreshold
	only := color.Empty
	if opt != nil {
		if opt.PointThreshold > 0 {
			threshold = opt.PointThreshold
		}
		only = opt.Color
	}

	var cur movetree.Path
	var found []movetree.Path
	if g == nil || g.Root == nil {
		return found, nil
	}

	for n := g.Root; n != nil; n = n.Next(0) {
		cur = append(cur, n.VarNum())

		if n.Move == nil || n.Parent == nil {
			continue // the root, or a node without a move
		}
		mover := n.Move.Color()
		if mover != color.Black && mover != color.White {
			continue
		}
		if only != color.Empty && mover != only {
			continue
		}

		// A move is judged by the score before it (the analysis of the
		// position it was played in) and after it. Without both there is
		// nothing to compare; in particular the first analyzed position is
		// never a blunder just because the game was already uneven.
		before, ok := scoreLead(n.Parent)
		if !ok {
			continue
		}
		after, ok := scoreLead(n)
		if !ok {
			continue
		}

		// Leads are Black's, so Black loses points when the lead falls and
		// White loses points when it rises.
		loss := before - after
		if mover == color.White {
			loss = -loss
		}
		glog.V(3).Infof("move %d (%s): lead %v -> %v, loss %v", n.MoveNum(), mover, before, after, loss)

		if loss >= threshold {
			found = append(found, cur.Clone())
		}
	}

	return found, nil
}

// scoreLead returns the score lead katago attached to a node, if any.
func scoreLead(n *movetree.Node) (float64, bool) {
	res, ok := n.AnalysisData().(*katago.AnalysisResult)
	if !ok || res == nil || res.RootInfo == nil {
		return 0, false
	}
	return res.RootInfo.ScoreLead, true
}
