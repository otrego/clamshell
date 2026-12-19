package kataprob

import (
	"reflect"
	"testing"

	"github.com/otrego/clamshell/go/color"
	"github.com/otrego/clamshell/go/movetree"
	"github.com/otrego/clamshell/go/problems"
	"github.com/otrego/clamshell/go/sgf"
	"github.com/otrego/clamshell/katago"
)

// noData marks a node that has no analysis attached.
const noData = -999.0

// gameWithLeads parses rawSgf and attaches the given score leads (from
// Black's point of view) to the main line, starting at the root.
func gameWithLeads(t *testing.T, rawSgf string, leads ...float64) *movetree.MoveTree {
	t.Helper()
	g, err := sgf.Parse(rawSgf)
	if err != nil {
		t.Fatal(err)
	}
	n := g.Root
	for i, lead := range leads {
		if n == nil {
			t.Fatalf("more leads (%d) than nodes", len(leads))
		}
		if lead != noData {
			n.SetAnalysisData(&katago.AnalysisResult{
				TurnNumber: i,
				RootInfo:   &katago.RootInfo{ScoreLead: lead},
			})
		}
		n = n.Next(0)
	}
	return g
}

// pathTo is the path FindBlunders reports for a blunder at the given move
// number: one entry per node from the root to that move.
func pathTo(moveNum int) movetree.Path {
	return make(movetree.Path, moveNum+1)
}

const sixMoves = "(;GM[1]SZ[9];B[cc];W[gg];B[cg];W[gc];B[ee];W[ce])"

func TestFindBlunders(t *testing.T) {
	testCases := []struct {
		desc  string
		leads []float64
		opt   *FindBlunderOptions
		exp   []movetree.Path
	}{
		{
			desc:  "steady game",
			leads: []float64{0, 0.5, 0, 0.5, 0, 0.5, 0},
		},
		{
			desc:  "black blunders on move 3",
			leads: []float64{0, 0.5, 0, -4, -4.5, -4, -4.5},
			exp:   []movetree.Path{pathTo(3)},
		},
		{
			desc:  "white blunders on move 4",
			leads: []float64{0, 0.5, 0, 0.5, 6, 6.5, 6},
			exp:   []movetree.Path{pathTo(4)},
		},
		{
			desc:  "both players blunder",
			leads: []float64{0, 0.5, 0, -5, 3, 3.5, 3},
			exp:   []movetree.Path{pathTo(3), pathTo(4)},
		},
		{
			desc:  "a loss of exactly the threshold counts",
			leads: []float64{0, -3, -3, -3, -3, -3, -3},
			exp:   []movetree.Path{pathTo(1)},
		},
		{
			desc:  "a loss just under the threshold does not",
			leads: []float64{0, -2.9, -2.9, -2.9, -2.9, -2.9, -2.9},
		},
		{
			// Every move here swings the score 16 points in the mover's favor.
			desc:  "gaining points is not a blunder",
			leads: []float64{0, 8, -8, 8, -8, 8, -8},
		},
		{
			desc:  "an uneven start is not a blunder",
			leads: []float64{noData, -20, -20, -20, -20, -20, -20},
		},
		{
			desc:  "a move without analysis on both sides is skipped",
			leads: []float64{0, 0, noData, -9, -9, -9, -9},
		},
		{
			desc:  "custom threshold",
			leads: []float64{0, -1.5, -1.5, -1.5, 0.5, 0.5, 0.5},
			opt:   &FindBlunderOptions{PointThreshold: 1},
			exp:   []movetree.Path{pathTo(1), pathTo(4)},
		},
		{
			desc:  "only black",
			leads: []float64{0, 0.5, 0, -5, 3, 3.5, 3},
			opt:   &FindBlunderOptions{Color: color.Black},
			exp:   []movetree.Path{pathTo(3)},
		},
		{
			desc:  "only white",
			leads: []float64{0, 0.5, 0, -5, 3, 3.5, 3},
			opt:   &FindBlunderOptions{Color: color.White},
			exp:   []movetree.Path{pathTo(4)},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			g := gameWithLeads(t, sixMoves, tc.leads...)
			got, err := FindBlundersWithOptions(g, tc.opt)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.exp) {
				t.Errorf("got blunders at %v, expected %v", got, tc.exp)
			}
		})
	}
}

func TestFindBlundersDefaults(t *testing.T) {
	g := gameWithLeads(t, sixMoves, 0, 0.5, 0, -5, 3, 3.5, 3)
	got, err := FindBlunders(g)
	if err != nil {
		t.Fatal(err)
	}
	if exp := []movetree.Path{pathTo(3), pathTo(4)}; !reflect.DeepEqual(got, exp) {
		t.Errorf("got %v, expected %v", got, exp)
	}
}

func TestFindBlundersDegenerate(t *testing.T) {
	for desc, g := range map[string]*movetree.MoveTree{
		"nil tree":    nil,
		"no root":     {},
		"no analysis": gameWithLeads(t, sixMoves),
		"passes":      gameWithLeads(t, "(;GM[1]SZ[9];B[];W[];B[cc])", 0, 0, 0, 0),
		"wrong data type": func() *movetree.MoveTree {
			g := gameWithLeads(t, sixMoves)
			g.Root.Next(0).SetAnalysisData("not an analysis result")
			return g
		}(),
	} {
		got, err := FindBlunders(g)
		if err != nil || len(got) != 0 {
			t.Errorf("%s: got %v, err %v; expected nothing", desc, got, err)
		}
	}
}

// A blunder path, handed to problems.Flatten, must give the position the
// blunder was played in, with the blundering player to move.
func TestBlunderPathMakesTheProblemPosition(t *testing.T) {
	g := gameWithLeads(t, sixMoves, 0, 0.5, 0, 0.5, 6, 6.5, 6) // white's move 4
	paths, err := FindBlunders(g)
	if err != nil || len(paths) != 1 {
		t.Fatalf("got %v, err %v", paths, err)
	}
	flat, err := problems.Flatten(paths[0], g)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(flat.Root.Placements); got != 3 {
		t.Errorf("problem has %d stones, expected the 3 played before move 4", got)
	}
	if got := flat.Root.GameInfo.Player; got != color.White {
		t.Errorf("player to move is %q, expected W", got)
	}
}
