package problems_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/otrego/clamshell/go/board"
	"github.com/otrego/clamshell/go/color"
	"github.com/otrego/clamshell/go/movetree"
	"github.com/otrego/clamshell/go/problems"
	"github.com/otrego/clamshell/go/sgf"
)

func TestFlatten(t *testing.T) {

	testCases := []struct {
		desc string
		tp   string
		sgf  string
	}{
		{
			desc: "entire game flatten",
			tp:   "0x140",
			sgf: `(;FF[4]CA[UTF-8]GM[1]DT[2020-08-05]PB[player1]PW[player2]
				BR[2k]WR[5d]TM[259200]OT[86400fischer]RE[W+R]SZ[19]
				KM[6.5]RU[Japanese];B[pd];W[dc];B[qp];W[cq];B[np]
				;W[qf];B[nc];W[qd];B[qc];W[rc];B[qe];W[rd]
				;B[re];W[pe];B[rf];W[pc];B[od];W[pb];B[qg]
				;W[df];B[oh];W[lq];B[lo];W[jp];B[mq];W[lp]
				;B[mo];W[qo];B[pp];W[rp];B[rq];W[pl]
				;B[qm];W[ql];B[qn];W[qi];B[nl];W[nk]
				;B[ok];W[ol];B[oj];W[nm];B[ml];W[mm];B[ll]
				;W[lm];B[jo];W[io];B[jn];W[kl];B[mj];W[kk];B[lj]
				;W[jm];B[ip];W[hp];B[iq];W[in];B[hq];W[gp]
				;B[gq];W[fq];B[kp];W[dk];B[fp];W[fr];B[fo]
				;W[gn];B[im];W[hn];B[jq];W[il];B[cp];W[dq]
				;B[bk];W[ck];B[bl];W[cm];B[ci];W[bm];B[bf]
				;W[cf];B[bg];W[be];B[ai];W[ic];B[om];W[lc]
				;B[hd];W[hc];B[db];W[cc];B[fd];W[ch];B[bh]
				;W[ge];B[gd];W[je];B[gf];W[gg];B[hf];W[hg]
				;B[if];W[kg];B[fg];W[fh];B[jh];W[ni];B[oi]
				;W[kh];B[eh];W[eg];B[ff];W[gi];B[fb];W[ec]
				;B[eb];W[gb];B[fc];W[cb];B[jf];W[kf];B[ke]
				;W[le];B[kd];W[ld];B[ji];W[ki];B[kj];W[jj]
				;B[ij];W[jk];B[nj];W[ee];B[jd];W[id];B[ie]
				;W[fe])`,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			tp, err := movetree.ParsePath(tc.tp)
			if err != nil {
				t.Fatal(err)
			}
			g, err := sgf.Parse(tc.sgf)
			if err != nil {
				t.Fatal(err)
			}

			bWant, err := problems.PopulateBoard(tp, g)
			if err != nil {
				t.Fatal(err)
			}

			// Test that the boards are identical
			tpRoot, err := movetree.ParsePath("0x2")
			if err != nil {
				t.Fatal(err)
			}
			gFlat, err := problems.Flatten(tp, g)
			if err != nil {
				t.Fatal(err)
			}
			bGot, err := problems.PopulateBoard(tpRoot, gFlat)
			if err != nil {
				t.Fatal(err)
			}

			if bWant.String() != bGot.String() {
				t.Errorf("wanted %s but got %s", bWant.String(), bGot.String())
			}

			// Test that the root properties are carried over.
			if !reflect.DeepEqual(g.Root.SGFProperties, gFlat.Root.SGFProperties) {
				t.Errorf("wanted properties %v\n but got %v", g.Root.SGFProperties, gFlat.Root.SGFProperties)
			}
			if gFlat.Root.GameInfo.Komi == nil || *gFlat.Root.GameInfo.Komi != 6.5 {
				t.Errorf("komi was not carried over: %v", gFlat.Root.GameInfo.Komi)
			}
			// 138 moves were played, so Black is next.
			if got := gFlat.Root.GameInfo.Player; got != color.Black {
				t.Errorf("player to move = %q, expected B", got)
			}
			if _, err := sgf.Serialize(gFlat); err != nil {
				t.Errorf("flattened problem does not serialize: %v", err)
			}
		})
	}
}

func TestPopulateBoard(t *testing.T) {
	testCases := []struct {
		desc      string
		sgf       string
		tp        movetree.Path
		expStones int
		expErr    error
	}{
		{
			desc:      "passes are skipped, not fatal",
			sgf:       "(;GM[1]SZ[9];B[cc];W[];B[dd];W[ee];B[ff])",
			tp:        movetree.Path{0, 0, 0, 0, 0},
			expStones: 2,
		},
		{
			desc:      "handicap stones that touch are placed, not played",
			sgf:       "(;GM[1]SZ[9]AB[aa][ab][ba]AW[bb];W[cc];B[dd];W[ee])",
			tp:        movetree.Path{0, 0, 0},
			expStones: 5,
		},
		{
			desc:      "placements later in the game are applied",
			sgf:       "(;GM[1]SZ[9];B[cc];AB[gg][hh];W[dd];B[ee];W[ff])",
			tp:        movetree.Path{0, 0, 0, 0, 0},
			expStones: 4,
		},
		{
			desc:      "board size defaults to 19",
			sgf:       "(;GM[1];B[ss];W[aa];B[bb])",
			tp:        movetree.Path{0, 0, 0},
			expStones: 1,
		},
		{
			desc:   "an illegal move is reported",
			sgf:    "(;GM[1]SZ[9];B[cc];W[cc];B[dd];W[ee])",
			tp:     movetree.Path{0, 0, 0, 0},
			expErr: board.ErrIllegalMove,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			g, err := sgf.Parse(tc.sgf)
			if err != nil {
				t.Fatal(err)
			}
			b, err := problems.PopulateBoard(tc.tp, g)
			if !errors.Is(err, tc.expErr) {
				t.Fatalf("got err %v, expected %v", err, tc.expErr)
			}
			if err != nil {
				return
			}
			if got := len(b.StoneState()); got != tc.expStones {
				t.Errorf("got %d stones, expected %d:\n%s", got, tc.expStones, b)
			}
		})
	}
}

func TestPopulateBoardBadPath(t *testing.T) {
	g, err := sgf.Parse("(;GM[1]SZ[9];B[cc])")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := problems.PopulateBoard(movetree.Path{0, 0, 0, 0, 0}, g); err == nil {
		t.Error("path past the end of the game: expected an error")
	}
	if _, err := problems.PopulateBoard(nil, &movetree.MoveTree{}); err == nil {
		t.Error("tree with no root: expected an error")
	}
}
