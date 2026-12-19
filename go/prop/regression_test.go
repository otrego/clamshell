package prop

import (
	"errors"
	"testing"

	"github.com/otrego/clamshell/go/color"
	"github.com/otrego/clamshell/go/move"
	"github.com/otrego/clamshell/go/movetree"
	"github.com/otrego/clamshell/go/point"
)

func TestSizeColonForm(t *testing.T) {
	n := movetree.NewNode()
	if err := ProcessPropertyData(n, "SZ", []string{"13:13"}); err != nil {
		t.Fatal(err)
	}
	if n.GameInfo.Size != 13 {
		t.Errorf("size = %d, expected 13", n.GameInfo.Size)
	}

	n = movetree.NewNode()
	if err := ProcessPropertyData(n, "SZ", []string{"19:13"}); !errors.Is(err, ErrSize) {
		t.Errorf("rectangular board: got err %v, expected ErrSize", err)
	}
}

// PL is a setup property and may appear on any node. Off the root it must
// not fail the parse, and must be written back.
func TestPlayerToMoveOffRoot(t *testing.T) {
	root := movetree.NewNode()
	child := movetree.NewNode()
	root.AddChild(child)

	if err := ProcessPropertyData(child, "PL", []string{"W"}); err != nil {
		t.Fatalf("PL on a non-root node: %v", err)
	}
	if child.GameInfo != nil {
		t.Errorf("non-root node got GameInfo %v", child.GameInfo)
	}
	out, err := ConvertNode(child)
	if err != nil {
		t.Fatal(err)
	}
	if out != "PL[W]" {
		t.Errorf("got %q, expected PL[W]", out)
	}
}

// Root-only properties are still rejected elsewhere.
func TestRootScopeOffRoot(t *testing.T) {
	root := movetree.NewNode()
	child := movetree.NewNode()
	root.AddChild(child)
	for _, p := range []string{"SZ", "KM"} {
		if err := ProcessPropertyData(child, p, []string{"9"}); !errors.Is(err, ErrConvertingProp) {
			t.Errorf("%s on a non-root node: got err %v, expected ErrConvertingProp", p, err)
		}
	}
}

func TestOldStylePass(t *testing.T) {
	testCases := []struct {
		desc     string
		size     int
		expPass  bool
		expPoint *point.Point
	}{
		{desc: "19x19: tt is a pass", size: 19, expPass: true},
		{desc: "9x9: tt is a pass", size: 9, expPass: true},
		{desc: "unspecified size is 19x19", size: 0, expPass: true},
		{desc: "21x21: tt is a real point", size: 21, expPoint: point.New(19, 19)},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			root := movetree.NewNode()
			root.GameInfo = &movetree.GameInfo{Size: tc.size}
			child := movetree.NewNode()
			root.AddChild(child)
			if err := ProcessPropertyData(child, "B", []string{"tt"}); err != nil {
				t.Fatal(err)
			}
			if got := child.Move.IsPass(); got != tc.expPass {
				t.Fatalf("IsPass = %v, expected %v", got, tc.expPass)
			}
			if !tc.expPass && !child.Move.Point().Equal(tc.expPoint) {
				t.Errorf("point = %v, expected %v", child.Move.Point(), tc.expPoint)
			}
		})
	}
}

func TestCompressedPlacements(t *testing.T) {
	n := movetree.NewNode()
	if err := ProcessPropertyData(n, "AB", []string{"aa:ba", "dd"}); err != nil {
		t.Fatal(err)
	}
	if len(n.Placements) != 3 {
		t.Fatalf("got %d placements, expected 3: %v", len(n.Placements), n.Placements)
	}
	out, err := ConvertNode(n)
	if err != nil {
		t.Fatal(err)
	}
	if out != "AB[aa][ba][dd]" {
		t.Errorf("got %q", out)
	}
}

func TestConvertNodeEscapesRawValues(t *testing.T) {
	n := movetree.NewNode()
	n.SGFProperties["GC"] = []string{"see [1] and [2]"}
	n.SGFProperties["XX"] = nil // no values: not valid SGF, so not written
	out, err := ConvertNode(n)
	if err != nil {
		t.Fatal(err)
	}
	if exp := `GC[see [1\] and [2\]]`; out != exp {
		t.Errorf("got %q, expected %q", out, exp)
	}
}

func TestConvertNodeBadMoves(t *testing.T) {
	n := movetree.NewNode()
	n.Move = move.New(color.Empty, point.New(1, 1))
	if _, err := ConvertNode(n); !errors.Is(err, ErrMove) {
		t.Errorf("colorless move: got err %v, expected ErrMove", err)
	}

	n = movetree.NewNode()
	n.Placements = move.List{move.NewPass(color.Black)}
	if _, err := ConvertNode(n); !errors.Is(err, point.ErrSGFConversion) {
		t.Errorf("placement without a point: got err %v, expected ErrSGFConversion", err)
	}
}
