package snapshot

import (
	"strings"
	"testing"

	"github.com/otrego/clamshell/go/bbox"
	"github.com/otrego/clamshell/go/movetree"
	"github.com/otrego/clamshell/go/point"
	"github.com/otrego/clamshell/go/sgf"
	"github.com/otrego/clamshell/snapshot/symbol"
)

const nineByNine = "(;GM[1]SZ[9]C[start];B[cc];W[gg]C[after two];B[ag])"

func mustParse(t *testing.T, raw string) *movetree.MoveTree {
	t.Helper()
	g, err := sgf.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func rows(lines ...string) string { return strings.Join(lines, "\n") }

func TestCreate(t *testing.T) {
	testCases := []struct {
		desc       string
		path       movetree.Path
		opts       *Options
		expComment string
		expBoard   string
	}{
		{
			desc:       "empty board at the root",
			path:       movetree.Path{},
			expComment: "start",
			expBoard: rows(
				"┏┳┳┳┳┳┳┳┓",
				"┣╋╋╋╋╋╋╋┫",
				"┣╋✻╋╋╋✻╋┫",
				"┣╋╋╋╋╋╋╋┫",
				"┣╋╋╋✻╋╋╋┫",
				"┣╋╋╋╋╋╋╋┫",
				"┣╋✻╋╋╋✻╋┫",
				"┣╋╋╋╋╋╋╋┫",
				"┗┻┻┻┻┻┻┻┛",
			),
		},
		{
			desc:       "stones cover the board symbols",
			path:       movetree.Path{0, 0, 0},
			opts:       &Options{},
			expComment: "",
			expBoard: rows(
				"┏┳┳┳┳┳┳┳┓",
				"┣╋╋╋╋╋╋╋┫",
				"┣╋●╋╋╋✻╋┫",
				"┣╋╋╋╋╋╋╋┫",
				"┣╋╋╋✻╋╋╋┫",
				"┣╋╋╋╋╋╋╋┫",
				"●╋✻╋╋╋○╋┫",
				"┣╋╋╋╋╋╋╋┫",
				"┗┻┻┻┻┻┻┻┛",
			),
		},
		{
			desc:       "cropped to the bottom right",
			path:       movetree.Path{0, 0},
			opts:       &Options{CropBox: mustCrop(t, bbox.BottomRight, 9)},
			expComment: "after two",
			expBoard: rows(
				"╋╋╋╋╋╋┫",
				"╋╋✻╋╋╋┫",
				"╋╋╋╋╋╋┫",
				"✻╋╋╋○╋┫",
				"╋╋╋╋╋╋┫",
				"┻┻┻┻┻┻┛",
			),
		},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			snap, err := Create(mustParse(t, nineByNine), tc.path, tc.opts)
			if err != nil {
				t.Fatal(err)
			}
			if snap.Comment != tc.expComment {
				t.Errorf("comment = %q, expected %q", snap.Comment, tc.expComment)
			}
			if got := snap.Board.String(); got != tc.expBoard {
				t.Errorf("got board\n%s\nexpected\n%s", got, tc.expBoard)
			}
		})
	}
}

func mustCrop(t *testing.T, p bbox.CroppingPreset, size int) *bbox.CropBox {
	t.Helper()
	cb, err := bbox.CropBoxFromPreset(p, size)
	if err != nil {
		t.Fatal(err)
	}
	return cb
}

// Intersections are indexed from the crop box corner but keep their place on
// the full board.
func TestCroppedIntersectionsKeepTheirPoints(t *testing.T) {
	snap, err := Create(mustParse(t, nineByNine), movetree.Path{0, 0}, &Options{CropBox: mustCrop(t, bbox.BottomRight, 9)})
	if err != nil {
		t.Fatal(err)
	}
	first := snap.Board.Intersections[0][0]
	if !first.Point.Equal(point.New(2, 3)) {
		t.Errorf("first intersection is at %v, expected {2,3}", first.Point)
	}
	white := snap.Board.Intersections[3][4]
	if !white.Point.Equal(point.New(6, 6)) || white.Stone != symbol.WhiteStone || white.Base != symbol.StarPoint {
		t.Errorf("got %+v, expected the white stone on the star point at {6,6}", white)
	}
}

func TestStarPoints(t *testing.T) {
	for size, exp := range map[int]int{9: 5, 13: 9, 19: 9, 7: 0} {
		got := 0
		for y := 0; y < size; y++ {
			for x := 0; x < size; x++ {
				if baseSymbol(point.New(x, y), size) == symbol.StarPoint {
					got++
				}
			}
		}
		if got != exp {
			t.Errorf("%dx%d: %d star points, expected %d", size, size, got, exp)
		}
	}
}

func TestCreateErrors(t *testing.T) {
	g := mustParse(t, nineByNine)
	if _, err := Create(nil, nil, nil); err == nil {
		t.Error("nil movetree: expected an error")
	}
	if _, err := Create(g, nil, &Options{CropBox: mustCrop(t, bbox.All, 19)}); err == nil {
		t.Error("crop box for another board size: expected an error")
	}
	illegal := mustParse(t, "(;GM[1]SZ[9];B[cc];W[cc])")
	if _, err := Create(illegal, movetree.Path{0, 0}, nil); err == nil {
		t.Error("illegal move on the path: expected an error")
	}
}

// With no size given the board is 19x19.
func TestCreateDefaultSize(t *testing.T) {
	g := mustParse(t, "(;GM[1];B[pd])")
	g.Root.GameInfo.Size = 0
	snap, err := Create(g, movetree.Path{0}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(snap.Board.Intersections); got != 19 {
		t.Errorf("got %d rows, expected 19", got)
	}
}
