package board

import (
	"errors"
	"math/rand"
	"reflect"
	"testing"

	"github.com/otrego/clamshell/go/color"
	"github.com/otrego/clamshell/go/move"
	"github.com/otrego/clamshell/go/point"
)

func black(x, y int) *move.Move { return move.New(color.Black, point.New(x, y)) }
func white(x, y int) *move.Move { return move.New(color.White, point.New(x, y)) }

func TestNewRect(t *testing.T) {
	b := NewRect(5, 3)
	if b.Width() != 5 || b.Height() != 3 || b.Size() != 3 {
		t.Errorf("got width %d, height %d, size %d; expected 5, 3, 3", b.Width(), b.Height(), b.Size())
	}
	if _, err := b.PlaceStone(black(4, 2)); err != nil {
		t.Errorf("bottom-right corner: %v", err)
	}
	for _, m := range []*move.Move{black(5, 0), black(0, 3), black(3, 4)} {
		if _, err := b.PlaceStone(m); !errors.Is(err, ErrIllegalMove) {
			t.Errorf("%v is off a 5x3 board: got err %v", m, err)
		}
	}

	sq := New(9)
	if sq.Width() != 9 || sq.Height() != 9 || sq.Size() != 9 {
		t.Errorf("New(9): got width %d, height %d, size %d", sq.Width(), sq.Height(), sq.Size())
	}

	for _, dims := range [][2]int{{0, 0}, {0, 5}, {5, 0}, {-1, 5}, {5, -1}} {
		e := NewRect(dims[0], dims[1])
		if e.Width() != 0 || e.Height() != 0 {
			t.Errorf("NewRect(%d, %d): got %dx%d, expected an empty board", dims[0], dims[1], e.Width(), e.Height())
		}
		if _, err := e.PlaceStone(black(0, 0)); !errors.Is(err, ErrIllegalMove) {
			t.Errorf("NewRect(%d, %d): a move on an empty board: got err %v", dims[0], dims[1], err)
		}
	}
}

// The short side of a rectangular board is an edge like any other.
func TestRectangularCapture(t *testing.T) {
	b := boardFromRows(t,
		"...XO",
		".....",
	)
	if b.Width() != 5 || b.Height() != 2 {
		t.Fatalf("got a %dx%d board, expected 5x2", b.Width(), b.Height())
	}
	captured, err := b.PlaceStone(black(4, 1))
	if err != nil {
		t.Fatal(err)
	}
	if exp := (move.List{white(4, 0)}); !reflect.DeepEqual(captured, exp) {
		t.Errorf("captured %v, expected %v", captured, exp)
	}
}

func TestIsLegal(t *testing.T) {
	b := boardFromRows(t,
		".XO..",
		"XO.O.",
		".XO..",
		".X...",
		"X.X..",
	)
	testCases := []struct {
		desc string
		m    *move.Move
		exp  bool
	}{
		{"empty point", black(4, 4), true},
		{"capture", black(2, 1), true},
		{"pass", move.NewPass(color.White), true},
		{"occupied", white(1, 0), false},
		{"off the board", black(5, 5), false},
		{"suicide", white(1, 4), false},
		{"no color", move.New(color.Empty, point.New(4, 4)), false},
		{"nil", nil, false},
	}
	before := b.String()
	for _, tc := range testCases {
		if got := b.IsLegal(tc.m); got != tc.exp {
			t.Errorf("%s: IsLegal(%v) = %v, expected %v", tc.desc, tc.m, got, tc.exp)
		}
		if after := b.String(); after != before {
			t.Fatalf("%s: IsLegal changed the board:\n%s\nwas\n%s", tc.desc, after, before)
		}
	}

	// Retaking the ko is illegal, and asking does not lift the restriction.
	if _, err := b.PlaceStone(black(2, 1)); err != nil {
		t.Fatal(err)
	}
	if b.IsLegal(white(1, 1)) {
		t.Error("retaking the ko should be illegal")
	}
	if b.Ko() == nil || !b.Ko().Equal(point.New(1, 1)) {
		t.Errorf("ko point is %v after IsLegal, expected {1,1}", b.Ko())
	}
}

func TestForceStoneOrdinaryMoves(t *testing.T) {
	rows := []string{
		".XO..",
		"XO.O.",
		".XO..",
		".....",
		".....",
	}
	for _, m := range []*move.Move{black(4, 4), black(2, 1), white(3, 3), move.NewPass(color.Black)} {
		placed, forced := boardFromRows(t, rows...), boardFromRows(t, rows...)
		expCaptured, err := placed.PlaceStone(m)
		if err != nil {
			t.Fatal(err)
		}
		captured, err := forced.ForceStone(m)
		if err != nil {
			t.Fatalf("ForceStone(%v): %v", m, err)
		}
		if !reflect.DeepEqual(captured, expCaptured) {
			t.Errorf("ForceStone(%v) captured %v, PlaceStone captured %v", m, captured, expCaptured)
		}
		if forced.String() != placed.String() {
			t.Errorf("ForceStone(%v) gave\n%s\nPlaceStone gave\n%s", m, forced, placed)
		}
	}
}

func TestForceStoneSuicide(t *testing.T) {
	testCases := []struct {
		desc       string
		rows       []string
		m          *move.Move
		expRemoved move.List
	}{
		{
			desc: "single stone",
			rows: []string{
				".X.",
				"X.X",
				".X.",
			},
			m:          white(1, 1),
			expRemoved: move.List{white(1, 1)},
		},
		{
			desc: "a group dies with the stone that fills its last liberty",
			rows: []string{
				"OX..",
				".X..",
				"XX..",
				"....",
			},
			m:          white(0, 1),
			expRemoved: move.List{white(0, 0), white(0, 1)},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			b := boardFromRows(t, tc.rows...)
			before := b.String()
			if _, err := b.PlaceStone(tc.m); !errors.Is(err, ErrIllegalMove) {
				t.Fatalf("PlaceStone: got err %v, expected the move to be illegal", err)
			}
			if b.String() != before {
				t.Fatal("PlaceStone changed the board on an illegal move")
			}

			removed, err := b.ForceStone(tc.m)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(removed, tc.expRemoved) {
				t.Errorf("removed %v, expected %v", removed, tc.expRemoved)
			}
			for _, m := range tc.expRemoved {
				if got := b.At(m.Point()); got != color.Empty {
					t.Errorf("%v is still %q", m.Point(), got)
				}
			}
			if b.Ko() != nil {
				t.Errorf("ko point is %v after a suicide, expected none", b.Ko())
			}
			assertNoDeadStones(t, b)
		})
	}
}

// A server that accepted a ko retake is followed, and the ko moves with it.
func TestForceStoneIgnoresKo(t *testing.T) {
	b := boardFromRows(t,
		".XO..",
		"XO.O.",
		".XO..",
		".....",
		".....",
	)
	if _, err := b.PlaceStone(black(2, 1)); err != nil {
		t.Fatal(err)
	}
	if _, err := b.PlaceStone(white(1, 1)); !errors.Is(err, ErrIllegalMove) {
		t.Fatalf("PlaceStone: retaking the ko gave err %v", err)
	}

	captured, err := b.ForceStone(white(1, 1))
	if err != nil {
		t.Fatal(err)
	}
	if exp := (move.List{black(2, 1)}); !reflect.DeepEqual(captured, exp) {
		t.Errorf("captured %v, expected %v", captured, exp)
	}
	if b.Ko() == nil || !b.Ko().Equal(point.New(2, 1)) {
		t.Errorf("ko point is %v, expected {2,1}", b.Ko())
	}

	// A forced pass lifts the restriction like any other.
	if _, err := b.ForceStone(move.NewPass(color.Black)); err != nil {
		t.Fatal(err)
	}
	if b.Ko() != nil {
		t.Errorf("ko point is %v after a pass, expected none", b.Ko())
	}
}

func TestForceStoneBadMoves(t *testing.T) {
	b := boardFromRows(t,
		".X.",
		"...",
		"...",
	)
	before := b.String()
	for desc, m := range map[string]*move.Move{
		"nil":           nil,
		"no color":      move.New(color.Empty, point.New(0, 0)),
		"off the board": black(3, 0),
		"negative":      black(-1, 0),
		"occupied":      white(1, 0),
	} {
		if _, err := b.ForceStone(m); !errors.Is(err, ErrIllegalMove) {
			t.Errorf("%s: got err %v, expected ErrIllegalMove", desc, err)
		}
		if b.String() != before {
			t.Fatalf("%s: the board changed", desc)
		}
	}
}

// assertNoDeadStones fails if any group on the board has no liberties.
func assertNoDeadStones(t *testing.T, b *Board) {
	t.Helper()
	seen := make(map[point.Point]bool)
	for _, m := range b.StoneState() {
		if seen[*m.Point()] {
			continue
		}
		group, dead := b.getStoneGroup(m.Point())
		if dead {
			t.Fatalf("group at %v has no liberties:\n%s", m.Point(), b)
		}
		for _, pt := range group {
			seen[*pt] = true
		}
	}
}

// Random games, checked after every move: IsLegal agrees with PlaceStone, a
// refused move changes nothing, the stones removed account for the change in
// the stone count, and no group is ever left without liberties.
func TestRandomGamesKeepTheBoardConsistent(t *testing.T) {
	for _, dims := range [][2]int{{1, 1}, {2, 3}, {5, 5}, {6, 4}, {7, 7}, {9, 9}} {
		w, h := dims[0], dims[1]
		for seed := int64(1); seed <= 4; seed++ {
			r := rand.New(rand.NewSource(seed))
			b := NewRect(w, h)
			c := color.Black
			for i := 0; i < 600; i++ {
				m := move.New(c, point.New(r.Intn(w), r.Intn(h)))
				if r.Intn(20) == 0 {
					m = move.NewPass(c)
				}
				// Most moves follow the rules; some are forced.
				forced := r.Intn(4) == 0

				before, stones := b.String(), len(b.StoneState())
				legal := b.IsLegal(m)
				if b.String() != before {
					t.Fatalf("%dx%d seed %d move %d: IsLegal(%v) changed the board", w, h, seed, i, m)
				}

				var removed move.List
				var err error
				if forced {
					removed, err = b.ForceStone(m)
					if legal && err != nil {
						t.Fatalf("%dx%d seed %d move %d: ForceStone refused the legal move %v: %v", w, h, seed, i, m, err)
					}
				} else {
					removed, err = b.PlaceStone(m)
					if legal != (err == nil) {
						t.Fatalf("%dx%d seed %d move %d: IsLegal(%v) = %v but PlaceStone gave err %v", w, h, seed, i, m, legal, err)
					}
				}

				if err != nil {
					if b.String() != before {
						t.Fatalf("%dx%d seed %d move %d: refused move %v changed the board", w, h, seed, i, m)
					}
				} else {
					placed := 1
					if m.IsPass() {
						placed = 0
					}
					if got, exp := len(b.StoneState()), stones+placed-len(removed); got != exp {
						t.Fatalf("%dx%d seed %d move %d: %v left %d stones, expected %d (removed %v)\nbefore\n%s\nafter\n%s",
							w, h, seed, i, m, got, exp, removed, before, b)
					}
					for _, rm := range removed {
						if b.At(rm.Point()) != color.Empty {
							t.Fatalf("%dx%d seed %d move %d: removed stone %v is still on the board", w, h, seed, i, rm)
						}
					}
					assertNoDeadStones(t, b)
				}
				c = c.Opposite()
			}
		}
	}
}
