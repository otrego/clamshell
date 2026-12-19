package sgf_test

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/otrego/clamshell/go/color"
	"github.com/otrego/clamshell/go/move"
	"github.com/otrego/clamshell/go/movetree"
	"github.com/otrego/clamshell/go/point"
	"github.com/otrego/clamshell/go/prop"
	"github.com/otrego/clamshell/go/sgf"
)

// A bad property used to be reported only when another property followed it
// in the same node. At the end of a node, variation or file the error was
// dropped and the property silently lost.
func TestBadPropertyAtEndOfNodeIsReported(t *testing.T) {
	testCases := []struct {
		desc string
		sgf  string
	}{
		{desc: "followed by another property", sgf: "(;GM[1];B[a]C[x])"},
		{desc: "followed by a new node", sgf: "(;GM[1];B[a];W[bb])"},
		{desc: "followed by a variation", sgf: "(;GM[1];B[a](;W[bb])(;W[cc]))"},
		{desc: "at the end of the file", sgf: "(;GM[1];B[a])"},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			_, err := sgf.Parse(tc.sgf)
			if !errors.Is(err, sgf.ErrParse) {
				t.Errorf("got err %v, expected a parse error for the one-letter point", err)
			}
		})
	}
}

// onlyReader hides every method but Read, as a file or network stream would.
type onlyReader struct{ r io.Reader }

func (o onlyReader) Read(p []byte) (int, error) { return o.r.Read(p) }

func TestFromReaderAcceptsAnyReader(t *testing.T) {
	g, err := sgf.FromReader(onlyReader{strings.NewReader("(;GM[1]SZ[9];B[cc];W[dd])")}).Parse()
	if err != nil {
		t.Fatal(err)
	}
	if g.Root.GameInfo.Size != 9 {
		t.Errorf("size = %d, expected 9", g.Root.GameInfo.Size)
	}
	if n := g.Root.Next(0); n == nil || n.Move == nil || !n.Move.Point().Equal(point.New(2, 2)) {
		t.Errorf("first move was not read: %v", n)
	}
}

func TestParseErrorPosition(t *testing.T) {
	_, err := sgf.Parse("(;GM[1]\n;B[aa]\n;W[bb]!)")
	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), "line 3, column 7") {
		t.Errorf("error should point at line 3, column 7: %v", err)
	}
}

func TestSerializeReportsNodeErrors(t *testing.T) {
	g := movetree.New()
	child := movetree.NewNode()
	// A point this far off the board has no SGF form.
	child.Move = move.New(color.Black, point.New(99, 99))
	g.Root.AddChild(child)

	out, err := sgf.Serialize(g)
	if !errors.Is(err, point.ErrSGFConversion) {
		t.Errorf("got %q, err %v; expected ErrSGFConversion", out, err)
	}

	// The same for the root node itself.
	g = movetree.New()
	g.Root.GameInfo.Size = 99
	if _, err := sgf.Serialize(g); !errors.Is(err, prop.ErrSize) {
		t.Errorf("got err %v, expected ErrSize", err)
	}
}

func TestRoundTrips(t *testing.T) {
	testCases := []struct {
		desc string
		sgf  string
		exp  string // expected output, if different from the input
	}{
		{
			desc: "brackets in a raw property",
			sgf:  `(;SZ[19]CA[UTF-8]FF[4]GC[see [1\] and [2\]]GM[1])`,
		},
		{
			desc: "brackets in a comment",
			sgf:  `(;SZ[19]C[a [b\] c]CA[UTF-8]FF[4]GM[1])`,
		},
		{
			desc: "player to move on a later setup node",
			sgf:  "(;SZ[9]CA[UTF-8]FF[4]GM[1];AB[cc]PL[W];W[dd])",
		},
		{
			desc: "quarter-point and reverse komi",
			sgf:  "(;SZ[19]KM[-3.75]CA[UTF-8]FF[4]GM[1])",
		},
		{
			desc: "compressed placements are expanded",
			sgf:  "(;SZ[19]AB[aa:ba]CA[UTF-8]FF[4]GM[1])",
			exp:  "(;SZ[19]AB[aa][ba]CA[UTF-8]FF[4]GM[1])",
		},
		{
			desc: "old-style pass becomes a modern pass",
			sgf:  "(;SZ[19]CA[UTF-8]FF[4]GM[1];B[tt];W[])",
			exp:  "(;SZ[19]CA[UTF-8]FF[4]GM[1];B[];W[])",
		},
		{
			desc: "board size in columns:rows form",
			sgf:  "(;SZ[13:13]CA[UTF-8]FF[4]GM[1])",
			exp:  "(;SZ[13]CA[UTF-8]FF[4]GM[1])",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			g, err := sgf.Parse(tc.sgf)
			if err != nil {
				t.Fatal(err)
			}
			got, err := sgf.Serialize(g)
			if err != nil {
				t.Fatal(err)
			}
			exp := tc.exp
			if exp == "" {
				exp = tc.sgf
			}
			if got != exp {
				t.Errorf("got  %s\nwant %s", got, exp)
			}
			if _, err := sgf.Parse(got); err != nil {
				t.Errorf("output does not parse: %v", err)
			}
		})
	}
}

func TestParseSetsParents(t *testing.T) {
	g, err := sgf.Parse("(;GM[1];B[aa](;W[bb];B[cc])(;W[dd]))")
	if err != nil {
		t.Fatal(err)
	}
	g.Root.Traverse(func(n *movetree.Node) {
		if n == g.Root {
			if n.Parent != nil {
				t.Errorf("root has a parent")
			}
			return
		}
		if n.Parent == nil {
			t.Errorf("node at move %d, variation %d has no parent", n.MoveNum(), n.VarNum())
		} else if n.Root() != g.Root {
			t.Errorf("node at move %d does not lead back to the root", n.MoveNum())
		}
	})
}
