package board

import (
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/otrego/clamshell/go/color"
	"github.com/otrego/clamshell/go/move"
	"github.com/otrego/clamshell/go/point"
)

func TestNewBoard(t *testing.T) {
	testCases := []struct {
		desc string
		b    *Board
		exp  int
	}{
		{
			desc: "9x9 board",
			b:    New(9),
			exp:  9,
		},
		{
			desc: "19x19 board",
			b:    New(19),
			exp:  19,
		},
		{
			desc: "13x13 board",
			b:    New(13),
			exp:  13,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			got1 := len(tc.b.board)
			got2 := len(tc.b.board[0])
			if got1 != tc.exp || got2 != tc.exp {
				t.Errorf("got %dx%d, expected %v", got1, got2, tc.exp)
			}
		})
	}
}

func TestString(t *testing.T) {

	testCases := []struct {
		desc string
		b    *Board
		exp  string
	}{
		{
			desc: "empty 9x9 board",
			b:    New(9),
			exp: "[. . . . . . . . .]\n" +
				"[. . . . . . . . .]\n" +
				"[. . . . . . . . .]\n" +
				"[. . . . . . . . .]\n" +
				"[. . . . . . . . .]\n" +
				"[. . . . . . . . .]\n" +
				"[. . . . . . . . .]\n" +
				"[. . . . . . . . .]\n" +
				"[. . . . . . . . .]",
		},
		{
			desc: "some White and Black added 9x9 board",
			b: &Board{[][]color.Color{{"", "", "", "", "", "", "B", "W", ""},
				{"B", "", "", "", "", "B", "W", "W", ""},
				{"B", "", "", "W", "", "", "B", "W", ""},
				{"W", "", "", "", "", "B", "B", "W", ""},
				{"", "", "", "B", "W", "B", "W", "B", "W"},
				{"", "B", "", "", "", "", "W", "B", "B"},
				{"", "", "W", "", "B", "", "W", "", ""},
				{"", "", "", "", "", "", "", "", ""},
				{"", "", "", "", "", "", "", "", ""}},
				nil,
			},
			exp: "[. . . . . . B W .]\n" +
				"[B . . . . B W W .]\n" +
				"[B . . W . . B W .]\n" +
				"[W . . . . B B W .]\n" +
				"[. . . B W B W B W]\n" +
				"[. B . . . . W B B]\n" +
				"[. . W . B . W . .]\n" +
				"[. . . . . . . . .]\n" +
				"[. . . . . . . . .]",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {

			got := tc.b.String()
			if got != tc.exp {
				t.Errorf("got %s, exptected %s", got, tc.exp)
			}
		})
	}
}

func TestCapturedStones(t *testing.T) {
	testCases := []struct {
		desc string
		b    *Board
		pt   *point.Point
		exp  []*point.Point
	}{
		{
			desc: "empty board",
			b:    New(9),
			pt:   point.New(5, 5),
			exp:  nil,
		},
		{
			desc: "some White and Black added 9x9 board, no captures",
			b: &Board{[][]color.Color{{"", "", "", "", "", "", "B", "W", ""},
				{"B", "", "", "", "", "B", "W", "W", ""},
				{"B", "", "", "W", "", "", "B", "W", ""},
				{"W", "", "", "", "", "B", "B", "W", ""},
				{"", "", "", "B", "W", "B", "W", "B", "W"},
				{"", "B", "", "", "", "", "W", "B", "B"},
				{"", "", "W", "", "B", "", "W", "", ""},
				{"", "", "", "", "", "", "", "", ""},
				{"", "", "", "", "", "", "", "", ""}},
				nil,
			},
			pt:  point.New(5, 5),
			exp: nil,
		},
		{
			desc: "deep liberty",
			b: &Board{[][]color.Color{{"", "", "", "", "", "", "", "", ""},
				{"", "B", "B", "B", "B", "B", "B", "", ""},
				{"", "B", "W", "W", "W", "W", "W", "", ""},
				{"", "B", "W", "B", "B", "B", "B", "", ""},
				{"", "B", "W", "B", "W", "W", "B", "", ""},
				{"", "B", "W", "B", "B", "W", "B", "", ""},
				{"", "B", "W", "W", "W", "W", "B", "", ""},
				{"", "B", "B", "B", "B", "B", "B", "", ""},
				{"", "", "", "", "", "", "", "", ""}},
				nil,
			},
			pt:  point.New(4, 4),
			exp: nil,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			got := tc.b.capturedStones(tc.pt)
			if fmt.Sprintf("%v", got) != fmt.Sprintf("%v", tc.exp) {
				t.Errorf("got %v, but expected %v", got, tc.exp)
			}
		})
	}
}

func TestRemoveCapturedStones(t *testing.T) {
	testCases := []struct {
		desc string
		b    *Board
		m    *move.Move
		exp  string
	}{
		{
			desc: "4 captures",
			b: &Board{[][]color.Color{{"", "", "", "", "B", "", "", "", ""},
				{"", "", "", "B", "W", "B", "", "", ""},
				{"", "", "", "B", "W", "B", "", "", ""},
				{"", "B", "B", "B", "W", "B", "B", "B", ""},
				{"B", "W", "W", "W", "B", "W", "W", "W", "B"},
				{"", "B", "B", "B", "W", "B", "B", "B", ""},
				{"", "", "", "B", "W", "B", "", "", ""},
				{"", "", "", "B", "W", "B", "", "", ""},
				{"", "", "", "", "B", "", "", "", ""}},
				nil,
			},
			m: move.New(color.Black, point.New(4, 4)),
			exp: "[. . . . B . . . .]\n" +
				"[. . . B . B . . .]\n" +
				"[. . . B . B . . .]\n" +
				"[. B B B . B B B .]\n" +
				"[B . . . B . . . B]\n" +
				"[. B B B . B B B .]\n" +
				"[. . . B . B . . .]\n" +
				"[. . . B . B . . .]\n" +
				"[. . . . B . . . .]",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			capturedStones := tc.b.findCapturedGroups(tc.m)
			tc.b.removeCapturedStones(capturedStones)
			got := tc.b.String()
			if got != tc.exp {
				t.Errorf("got %v, but expected %v", got, tc.exp)
			}
		})
	}
}

func TestSetPlacements(t *testing.T) {
	testCases := []struct {
		desc   string
		ml     move.List
		expErr error
	}{
		{
			desc: "current placements",
			ml: move.List{
				move.New(color.White, point.New(1, 4)),
				move.New(color.White, point.New(2, 4)),
				move.New(color.White, point.New(3, 4)),

				move.New(color.White, point.New(4, 1)),
				move.New(color.White, point.New(4, 2)),
				move.New(color.White, point.New(4, 3)),

				move.New(color.White, point.New(4, 5)),
				move.New(color.White, point.New(4, 6)),
				move.New(color.White, point.New(4, 7)),

				move.New(color.White, point.New(5, 4)),
				move.New(color.White, point.New(6, 4)),
				move.New(color.White, point.New(7, 4)),
			},
		},
		{
			desc: "current placements",
			ml: move.List{
				move.New(color.White, point.New(1, 4)),
				move.New(color.White, point.New(2, 4)),
				move.New(color.White, point.New(3, 4)),

				move.New(color.White, point.New(4, 1)),
				move.New(color.White, point.New(4, 2)),
				move.New(color.White, point.New(4, 3)),

				move.New(color.White, point.New(4, 5)),
				move.New(color.White, point.New(4, 6)),
				move.New(color.White, point.New(4, 7)),

				move.New(color.White, point.New(5, 4)),
				move.New(color.White, point.New(6, 4)),
				move.New(color.White, point.New(7, 4)),

				move.New(color.Black, point.New(4, 4)),
			},
			expErr: ErrInvalidBoardState,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			b := New(19)
			err := b.SetPlacements(tc.ml)
			if !errors.Is(err, tc.expErr) {
				t.Fatalf("got err %v, but expected %v", err, tc.expErr)
			}
			if err != nil {
				return
			}
		})
	}
}
func TestPlaceStone(t *testing.T) {
	testCases := []struct {
		desc        string
		b           *Board
		m           *move.Move
		exp         string
		expCaptures move.List
		expErr      error
	}{
		{
			desc: "successful added stone -- bottom right",
			b:    New(9),
			m:    move.New(color.Black, point.New(8, 8)),
			exp: "[. . . . . . . . .]\n" +
				"[. . . . . . . . .]\n" +
				"[. . . . . . . . .]\n" +
				"[. . . . . . . . .]\n" +
				"[. . . . . . . . .]\n" +
				"[. . . . . . . . .]\n" +
				"[. . . . . . . . .]\n" +
				"[. . . . . . . . .]\n" +
				"[. . . . . . . . B]",
		},
		{
			desc: "successful added stone -- top left",
			b:    New(9),
			m:    move.New(color.Black, point.New(0, 0)),
			exp: "[B . . . . . . . .]\n" +
				"[. . . . . . . . .]\n" +
				"[. . . . . . . . .]\n" +
				"[. . . . . . . . .]\n" +
				"[. . . . . . . . .]\n" +
				"[. . . . . . . . .]\n" +
				"[. . . . . . . . .]\n" +
				"[. . . . . . . . .]\n" +
				"[. . . . . . . . .]",
		},
		{
			desc: "successful added stone -- top left capture",
			b: &Board{
				board: [][]color.Color{
					{"", "W", "B", "", "", "", "", "", ""},
					{"", "B", "", "", "", "", "", "", ""},
					{"", "", "", "", "", "", "", "", ""},
					{"", "", "", "", "", "", "", "", ""},
					{"", "", "", "", "", "", "", "", ""},
					{"", "", "", "", "", "", "", "", ""},
					{"", "", "", "", "", "", "", "", ""},
					{"", "", "", "", "", "", "", "", ""},
					{"", "", "", "", "", "", "", "", ""}},
			},
			m: move.New(color.Black, point.New(0, 0)),
			// Not a ko: the capturing stone has a second liberty.
			exp: "[B . B . . . . . .]\n" +
				"[. B . . . . . . .]\n" +
				"[. . . . . . . . .]\n" +
				"[. . . . . . . . .]\n" +
				"[. . . . . . . . .]\n" +
				"[. . . . . . . . .]\n" +
				"[. . . . . . . . .]\n" +
				"[. . . . . . . . .]\n" +
				"[. . . . . . . . .]",
			expCaptures: move.List{move.New(color.White, point.New(1, 0))},
		},
		{
			desc: "4 capture groups",
			b: &Board{
				board: [][]color.Color{
					{"", "", "", "", "B", "", "", "", ""},
					{"", "", "", "B", "W", "B", "", "", ""},
					{"", "", "", "B", "W", "B", "", "", ""},
					{"", "B", "B", "B", "W", "B", "B", "B", ""},
					{"B", "W", "W", "W", "", "W", "W", "W", "B"},
					{"", "B", "B", "B", "W", "B", "B", "B", ""},
					{"", "", "", "B", "W", "B", "", "", ""},
					{"", "", "", "B", "W", "B", "", "", ""},
					{"", "", "", "", "B", "", "", "", ""}},
			},
			m: move.New(color.Black, point.New(4, 4)),
			expCaptures: move.List{
				move.New(color.White, point.New(1, 4)),
				move.New(color.White, point.New(2, 4)),
				move.New(color.White, point.New(3, 4)),

				move.New(color.White, point.New(4, 1)),
				move.New(color.White, point.New(4, 2)),
				move.New(color.White, point.New(4, 3)),

				move.New(color.White, point.New(4, 5)),
				move.New(color.White, point.New(4, 6)),
				move.New(color.White, point.New(4, 7)),

				move.New(color.White, point.New(5, 4)),
				move.New(color.White, point.New(6, 4)),
				move.New(color.White, point.New(7, 4)),
			},
			exp: "[. . . . B . . . .]\n" +
				"[. . . B . B . . .]\n" +
				"[. . . B . B . . .]\n" +
				"[. B B B . B B B .]\n" +
				"[B . . . B . . . B]\n" +
				"[. B B B . B B B .]\n" +
				"[. . . B . B . . .]\n" +
				"[. . . B . B . . .]\n" +
				"[. . . . B . . . .]",
		},
		{
			desc: "test out of bounds",
			b: &Board{
				board: [][]color.Color{{"", "", "", "", "", "", "", "", ""},
					{"", "", "", "", "", "", "", "", ""},
					{"", "", "", "", "", "", "", "", ""},
					{"", "", "", "", "B", "", "", "", ""},
					{"", "", "", "B", "", "B", "", "", ""},
					{"", "", "", "B", "B", "W", "", "", ""},
					{"", "", "", "", "W", "", "", "", ""},
					{"", "", "", "", "", "", "", "", ""},
					{"", "", "", "", "", "", "", "", ""}},
			},
			m:      move.New(color.White, point.New(33, 4)),
			expErr: ErrIllegalMove,
		},
		{
			desc: "test occupied",
			b: &Board{
				board: [][]color.Color{{"", "", "", "", "", "", "", "", ""},
					{"", "", "", "", "", "", "", "", ""},
					{"", "", "", "", "", "", "", "", ""},
					{"", "", "", "", "B", "", "", "", ""},
					{"", "", "", "B", "", "B", "", "", ""},
					{"", "", "", "B", "B", "W", "", "", ""},
					{"", "", "", "", "W", "", "", "", ""},
					{"", "", "", "", "", "", "", "", ""},
					{"", "", "", "", "", "", "", "", ""}},
			},
			m:      move.New(color.White, point.New(4, 3)),
			expErr: ErrIllegalMove,
		},
		{
			desc: "test suicidal",
			b: &Board{
				board: [][]color.Color{{"", "", "", "", "", "", "", "", ""},
					{"", "", "", "", "", "", "", "", ""},
					{"", "", "", "", "", "", "", "", ""},
					{"", "", "", "", "B", "", "", "", ""},
					{"", "", "", "B", "", "B", "", "", ""},
					{"", "", "", "B", "B", "W", "", "", ""},
					{"", "", "", "", "W", "", "", "", ""},
					{"", "", "", "", "", "", "", "", ""},
					{"", "", "", "", "", "", "", "", ""}},
			},
			m:      move.New(color.White, point.New(4, 4)),
			expErr: ErrIllegalMove,
		},
		{
			desc: "test ko",
			b: &Board{
				board: [][]color.Color{{"", "", "", "", "", "", "", "", ""},
					{"", "", "", "", "", "", "", "", ""},
					{"", "", "", "", "", "", "", "", ""},
					{"", "", "", "", "B", "", "", "", ""},
					{"", "", "", "B", "", "B", "", "", ""},
					{"", "", "", "W", "B", "W", "", "", ""},
					{"", "", "", "", "W", "", "", "", ""},
					{"", "", "", "", "", "", "", "", ""},
					{"", "", "", "", "", "", "", "", ""}},
				ko: point.New(4, 4),
			},
			m:      move.New(color.White, point.New(4, 4)),
			expErr: ErrIllegalMove,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			capt, err := tc.b.PlaceStone(tc.m)
			got := tc.b.String()

			if !errors.Is(err, tc.expErr) {
				t.Fatalf("got error %v, but expected error %v", err, tc.expErr)
			}
			if err != nil {
				return
			}

			if !reflect.DeepEqual(capt, tc.expCaptures) {
				t.Errorf("Got captures:%v, but expected captures:%v; diff=%v", capt, tc.expCaptures,
					cmp.Diff(capt.String(), tc.expCaptures.String()))
			}

			if got != tc.exp {
				t.Errorf("got board:\n%v, but expected board:\n%v", got, tc.exp)
			}
		})
	}
}

func TestClone(t *testing.T) {
	b := &Board{
		board: [][]color.Color{{"", "", "", "", "", "", "", "", ""},
			{"", "", "", "", "", "", "", "", ""},
			{"", "", "", "", "", "", "", "", ""},
			{"", "", "", "", "B", "", "", "", ""},
			{"", "", "", "B", "", "B", "", "", ""},
			{"", "", "", "W", "B", "W", "", "", ""},
			{"", "", "", "", "W", "", "", "", ""},
			{"", "", "", "", "", "", "", "", ""},
			{"", "", "", "", "", "", "", "", ""}},
		ko: point.New(4, 5),
	}

	newb := b.Clone()

	if !reflect.DeepEqual(b, newb) {
		t.Fatalf("b.Clone()=%v, but expected %v. diff=%v", b.String(), newb.String(), cmp.Diff(b.String(), newb.String()))
	}
}

func TestStoneState(t *testing.T) {
	b := New(5)
	err := b.SetPlacements(move.List{
		move.New(color.Black, point.New(2, 3)),
		move.New(color.White, point.New(2, 4)),
		move.New(color.White, point.New(1, 1)),
	})
	if err != nil {
		t.Fatal(err)
	}

	fbstate := b.StoneState()
	expState := move.List{
		move.New(color.White, point.New(1, 1)),
		move.New(color.Black, point.New(2, 3)),
		move.New(color.White, point.New(2, 4)),
	}
	if !reflect.DeepEqual(fbstate, expState) {
		t.Errorf("got stone state %v, but expected %v", fbstate, expState)
	}
}

func TestFullBoardState(t *testing.T) {
	b := New(5)
	err := b.SetPlacements(move.List{
		move.New(color.Black, point.New(2, 3)),
		move.New(color.White, point.New(2, 4)),
		move.New(color.White, point.New(1, 1)),
	})
	if err != nil {
		t.Fatal(err)
	}

	fbstate := b.FullBoardState()
	expState := [][]color.Color{
		[]color.Color{color.Empty, color.Empty, color.Empty, color.Empty, color.Empty},
		[]color.Color{color.Empty, color.White, color.Empty, color.Empty, color.Empty},
		[]color.Color{color.Empty, color.Empty, color.Empty, color.Empty, color.Empty},
		[]color.Color{color.Empty, color.Empty, color.Black, color.Empty, color.Empty},
		[]color.Color{color.Empty, color.Empty, color.White, color.Empty, color.Empty},
	}
	if !cmp.Equal(fbstate, expState) {
		t.Errorf("got full stone state %v, but expected %v. diff=%v", fbstate, expState, cmp.Diff(fbstate, expState))
	}
}

// boardFromRows sets up a position; rows use X for black and O for white.
func boardFromRows(t *testing.T, rows ...string) *Board {
	t.Helper()
	b := NewRect(len(rows[0]), len(rows))
	var ml move.List
	for y, r := range rows {
		for x, ch := range r {
			switch ch {
			case 'X':
				ml = append(ml, move.New(color.Black, point.New(x, y)))
			case 'O':
				ml = append(ml, move.New(color.White, point.New(x, y)))
			}
		}
	}
	if err := b.SetPlacements(ml); err != nil {
		t.Fatal(err)
	}
	return b
}

// A capturing move may join a friendly group that has no liberties until the
// capture is made. That group must stay on the board.
func TestPlaceStoneKeepsOwnGroupWhenCapturing(t *testing.T) {
	b := boardFromRows(t,
		"....",
		"XXOO",
		"XOXO",
		"XO.X",
	)
	// White at (2,3) captures the black stones at (2,2) and (3,3). Before
	// they come off, the white group (1,2), (1,3), (2,3) has no liberty.
	captured, err := b.PlaceStone(move.New(color.White, point.New(2, 3)))
	if err != nil {
		t.Fatal(err)
	}
	if len(captured) != 2 {
		t.Errorf("captured %v, want the two black stones", captured)
	}
	for _, m := range captured {
		if m.Color() != color.Black {
			t.Errorf("captured %v, want only black stones", captured)
		}
	}
	for _, p := range []*point.Point{point.New(1, 2), point.New(1, 3), point.New(2, 3)} {
		if got := b.colorAt(p); got != color.White {
			t.Errorf("point %v is %q, want white", p, got)
		}
	}
	for _, p := range []*point.Point{point.New(2, 2), point.New(3, 3)} {
		if got := b.colorAt(p); got != color.Empty {
			t.Errorf("captured point %v is %q, want empty", p, got)
		}
	}
}

// A group touching the move on two sides is captured once, not twice.
func TestPlaceStoneCapturedGroupReportedOnce(t *testing.T) {
	b := boardFromRows(t,
		"XXO",
		"X.O",
		"OO.",
	)
	captured, err := b.PlaceStone(move.New(color.White, point.New(1, 1)))
	if err != nil {
		t.Fatal(err)
	}
	if len(captured) != 3 {
		t.Errorf("captured %v, want 3 stones", captured)
	}
}

func TestPlaceStonePass(t *testing.T) {
	b := boardFromRows(t,
		".XO.",
		"XO.O",
		".XO.",
		"....",
	)
	if _, err := b.PlaceStone(move.New(color.Black, point.New(2, 1))); err != nil {
		t.Fatal(err)
	}
	if b.Ko() == nil {
		t.Fatal("expected a ko after the capture")
	}
	captured, err := b.PlaceStone(move.NewPass(color.White))
	if err != nil || captured != nil {
		t.Fatalf("pass: captured %v, err %v", captured, err)
	}
	if b.Ko() != nil {
		t.Errorf("ko is %v after a pass, want nil", b.Ko())
	}
}

func TestPlaceStoneBadMoves(t *testing.T) {
	b := New(9)
	for desc, m := range map[string]*move.Move{
		"nil move":      nil,
		"no color":      move.New(color.Empty, point.New(1, 1)),
		"out of bounds": move.New(color.Black, point.New(9, 0)),
		"negative":      move.New(color.Black, point.New(-1, 0)),
	} {
		if _, err := b.PlaceStone(m); !errors.Is(err, ErrIllegalMove) {
			t.Errorf("%s: got err %v, want ErrIllegalMove", desc, err)
		}
	}
	// The zero-size board has no points, and must not panic.
	if _, err := New(0).PlaceStone(move.New(color.Black, point.New(0, 0))); !errors.Is(err, ErrIllegalMove) {
		t.Errorf("zero board: got err %v", err)
	}
	if got := New(0).String(); got != "" {
		t.Errorf("zero board String() = %q", got)
	}
}

// Capturing a single stone only makes a ko when the capturing stone could be
// retaken at once: it must stand alone with the captured point as its only
// liberty.
func TestSingleCaptureThatIsNotKo(t *testing.T) {
	testCases := []struct {
		desc string
		rows []string
	}{
		{
			desc: "capturing stone joins a group",
			rows: []string{
				".OX",
				"XX.",
				"...",
			},
		},
		{
			desc: "capturing stone has a second liberty",
			rows: []string{
				".OX",
				".X.",
				"...",
			},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			b := boardFromRows(t, tc.rows...)
			captured, err := b.PlaceStone(move.New(color.Black, point.New(0, 0)))
			if err != nil || len(captured) != 1 {
				t.Fatalf("captured %v, err %v", captured, err)
			}
			if b.Ko() != nil {
				t.Errorf("ko = %v, want none", b.Ko())
			}
		})
	}
}

func TestKoRetakeIsIllegalThenLegal(t *testing.T) {
	b := boardFromRows(t,
		".XO..",
		"XO.O.",
		".XO..",
		".....",
		".....",
	)
	if _, err := b.PlaceStone(move.New(color.Black, point.New(2, 1))); err != nil {
		t.Fatal(err)
	}
	before := b.String()
	if _, err := b.PlaceStone(move.New(color.White, point.New(1, 1))); !errors.Is(err, ErrIllegalMove) {
		t.Fatalf("immediate retake: err %v, want ErrIllegalMove", err)
	}
	if b.String() != before {
		t.Errorf("board changed by an illegal move:\n%s", b.String())
	}
	// After an exchange elsewhere the ko may be retaken.
	if _, err := b.PlaceStone(move.New(color.White, point.New(4, 4))); err != nil {
		t.Fatal(err)
	}
	if _, err := b.PlaceStone(move.New(color.Black, point.New(0, 4))); err != nil {
		t.Fatal(err)
	}
	if _, err := b.PlaceStone(move.New(color.White, point.New(1, 1))); err != nil {
		t.Errorf("retake after exchange: %v", err)
	}
}

func TestSetPlacementsValidation(t *testing.T) {
	t.Run("pass placement", func(t *testing.T) {
		if err := New(9).SetPlacements(move.List{move.NewPass(color.Black)}); !errors.Is(err, ErrInvalidBoardState) {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("out of bounds", func(t *testing.T) {
		if err := New(9).SetPlacements(move.List{move.New(color.Black, point.New(3, 9))}); !errors.Is(err, ErrInvalidBoardState) {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("placement captures a neighbor", func(t *testing.T) {
		b := boardFromRows(t,
			".X..",
			"XO..",
			".X..",
			"....",
		)
		before := b.String()
		// Filling White's last liberty leaves a dead stone on the board.
		err := b.SetPlacements(move.List{move.New(color.Black, point.New(2, 1))})
		if !errors.Is(err, ErrInvalidBoardState) {
			t.Fatalf("err = %v, want ErrInvalidBoardState", err)
		}
		if b.String() != before {
			t.Errorf("board changed by a rejected placement:\n%s", b.String())
		}
	})
	t.Run("empty placement clears a point", func(t *testing.T) {
		b := boardFromRows(t, "X..", "...", "...")
		if err := b.SetPlacements(move.List{move.New(color.Empty, point.New(0, 0))}); err != nil {
			t.Fatal(err)
		}
		if got := b.At(point.New(0, 0)); got != color.Empty {
			t.Errorf("At = %q", got)
		}
	})
}

func TestAtAndSize(t *testing.T) {
	b := boardFromRows(t, "X..", ".O.", "...")
	if b.Size() != 3 {
		t.Errorf("Size = %d", b.Size())
	}
	for _, tc := range []struct {
		pt  *point.Point
		exp color.Color
	}{
		{point.New(0, 0), color.Black},
		{point.New(1, 1), color.White},
		{point.New(2, 2), color.Empty},
		{point.New(3, 0), color.Empty},
		{point.New(0, -1), color.Empty},
		{nil, color.Empty},
	} {
		if got := b.At(tc.pt); got != tc.exp {
			t.Errorf("At(%v) = %q, want %q", tc.pt, got, tc.exp)
		}
	}
}
