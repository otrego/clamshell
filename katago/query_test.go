package katago

import (
	"errors"
	"reflect"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/otrego/clamshell/go/movetree"
	"github.com/otrego/clamshell/go/sgf"
)

func TestCreateQuery_Defaults(t *testing.T) {
	q := NewQuery()
	if q == nil {
		t.Fatal("nil query")
	}
	if q.ID == "" {
		t.Error("empty ID for query")
	}
	if q.Rules != TrompTaylorRules {
		t.Errorf("got rules %v, but expected %v", q.Rules, TrompTaylorRules)
	}

	_, err := q.ToJSON()
	if err != nil {
		t.Errorf("unexpected error during marshaling: %v", err)
	}
}

func TestCreateAnalysis(t *testing.T) {
	defaultQuery := func() *Query {
		return &Query{
			ID:        "fakeid",
			Rules:     TrompTaylorRules,
			MaxVisits: NewInt(10),
			Moves:     []Move{},
			OverrideSettings: map[string]interface{}{
				"analysisPVLen": "0",
			},
			BoardXSize: 19,
			BoardYSize: 19,
		}
	}

	testCases := []struct {
		desc     string
		sgf      string
		opts     *QueryOptions
		expQuery *Query
		expErr   error
	}{
		{
			desc:     "basic case",
			sgf:      "(;GM[1])",
			expQuery: defaultQuery(),
		},
		{
			desc: "basic case: analyze root",
			sgf:  "(;GM[1])",
			opts: &QueryOptions{
				StartFrom: NewInt(0),
			},
			expQuery: func() *Query {
				q := defaultQuery()
				q.AnalyzeTurns = []int{0}
				return q
			}(),
		},
		{
			desc: "Analyze some moves",
			sgf:  "(;GM[1];B[aa];W[bb];B[cc];W[dd])",
			expQuery: func() *Query {
				q := defaultQuery()
				q.Moves = []Move{
					Move{"B", "A19"},
					Move{"W", "B18"},
					Move{"B", "C17"},
					Move{"W", "D16"},
				}
				q.AnalyzeTurns = []int{1, 2, 3, 4}
				return q
			}(),
		},
		{
			desc: "Analyze some moves: Start From",
			sgf:  "(;GM[1];B[aa];W[bb];B[cc];W[dd])",
			opts: &QueryOptions{
				StartFrom: NewInt(3),
			},
			expQuery: func() *Query {
				q := defaultQuery()
				q.Moves = []Move{
					Move{"B", "A19"},
					Move{"W", "B18"},
					Move{"B", "C17"},
					Move{"W", "D16"},
				}
				q.AnalyzeTurns = []int{3, 4}
				return q
			}(),
		},
		{
			desc: "Analyze some moves: Max moves",
			sgf:  "(;GM[1];B[aa];W[bb];B[cc];W[dd])",
			opts: &QueryOptions{
				MaxMoves: NewInt(2),
			},
			expQuery: func() *Query {
				q := defaultQuery()
				q.Moves = []Move{
					Move{"B", "A19"},
					Move{"W", "B18"},
				}
				q.AnalyzeTurns = []int{1, 2}
				return q
			}(),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			g, err := sgf.Parse(tc.sgf)
			if err != nil {
				t.Fatal(err)
			}
			got, err := AnalysisQueryFromGame(g, tc.opts)
			if !errors.Is(err, tc.expErr) {
				t.Fatalf("got error %v, but expected %v", err, tc.expErr)
			}
			if err != nil {
				return
			}

			// Set some values to improve the equals/diff
			got.ID = "fakeid"

			gj, err := got.ToJSON()
			if err != nil {
				t.Fatal(err)
			}
			ej, err := tc.expQuery.ToJSON()
			if err != nil {
				t.Fatal(err)
			}
			gjs, ejs := string(gj), string(ej)
			if !cmp.Equal(gjs, ejs) {
				t.Errorf("AnalysisQueryFromGame =>\n%v\nwanted\n%v\ndiff=%v", gjs, ejs, cmp.Diff(ejs, gjs))
			}

			// For pasting into katago:
			// t.Error(gjs)
		})
	}
}

func queryFromSGF(t *testing.T, rawSgf string) *Query {
	t.Helper()
	g, err := sgf.Parse(rawSgf)
	if err != nil {
		t.Fatal(err)
	}
	q, err := AnalysisQueryFromGame(g, nil)
	if err != nil {
		t.Fatal(err)
	}
	return q
}

// GTP rows are numbered from the bottom of the board; SGF rows from the top.
func TestGTPPoints(t *testing.T) {
	testCases := []struct {
		desc string
		sgf  string
		exp  []Move
	}{
		{
			desc: "19x19 corners and the column after H",
			sgf:  "(;GM[1];B[aa];W[sa];B[as];W[ss];B[hd];W[id])",
			exp:  []Move{{"B", "A19"}, {"W", "T19"}, {"B", "A1"}, {"W", "T1"}, {"B", "H16"}, {"W", "J16"}},
		},
		{
			desc: "9x9",
			sgf:  "(;GM[1]SZ[9];B[aa];W[ii];B[ee])",
			exp:  []Move{{"B", "A9"}, {"W", "J1"}, {"B", "E5"}},
		},
		{
			desc: "pass",
			sgf:  "(;GM[1]SZ[9];B[cc];W[])",
			exp:  []Move{{"B", "C7"}, {"W", "pass"}},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			q := queryFromSGF(t, tc.sgf)
			if !reflect.DeepEqual(q.Moves, tc.exp) {
				t.Errorf("got moves %v, expected %v", q.Moves, tc.exp)
			}
		})
	}
}

func TestQueryInitialStonesAndPlayer(t *testing.T) {
	q := queryFromSGF(t, "(;GM[1]SZ[9]AB[cc][gg]PL[W];W[ee])")
	if exp := []Move{{"B", "C7"}, {"B", "G3"}}; !reflect.DeepEqual(q.InitialStones, exp) {
		t.Errorf("got initial stones %v, expected %v", q.InitialStones, exp)
	}
	if q.InitialPlayer != "W" {
		t.Errorf("got initial player %q, expected W", q.InitialPlayer)
	}
	if q := queryFromSGF(t, "(;GM[1];B[aa])"); q.InitialPlayer != "" {
		t.Errorf("got initial player %q, expected it to be unset", q.InitialPlayer)
	}
}

func TestQueryRules(t *testing.T) {
	for ru, exp := range map[string]Rules{
		"Japanese":     Japanese,
		"japanese":     Japanese,
		" Chinese ":    ChineseRules,
		"AGA":          "aga",
		"Korean":       "korean",
		"NZ":           NewZealandRules,
		"New Zealand":  NewZealandRules,
		"Tromp-Taylor": TrompTaylorRules,
		"house rules":  TrompTaylorRules,
	} {
		q := queryFromSGF(t, "(;GM[1]RU["+ru+"];B[aa])")
		if q.Rules != exp {
			t.Errorf("RU[%s]: got rules %q, expected %q", ru, q.Rules, exp)
		}
	}
}

func TestQueryKomi(t *testing.T) {
	for _, tc := range []struct {
		km     string
		exp    float64
		expErr error
	}{
		{km: "6.5", exp: 6.5},
		{km: "0", exp: 0},
		{km: "-5.5", exp: -5.5},
		{km: "3.75", expErr: ErrQueryCreation},
	} {
		g, err := sgf.Parse("(;GM[1]KM[" + tc.km + "];B[aa])")
		if err != nil {
			t.Fatal(err)
		}
		q, err := AnalysisQueryFromGame(g, nil)
		if !errors.Is(err, tc.expErr) {
			t.Errorf("KM[%s]: got err %v, expected %v", tc.km, err, tc.expErr)
			continue
		}
		if err == nil && (q.Komi == nil || *q.Komi != tc.exp) {
			t.Errorf("KM[%s]: got komi %v, expected %v", tc.km, q.Komi, tc.exp)
		}
	}
}

func TestQueryFromEmptyTree(t *testing.T) {
	if _, err := AnalysisQueryFromGame(&movetree.MoveTree{}, nil); !errors.Is(err, ErrQueryCreation) {
		t.Errorf("got err %v, expected ErrQueryCreation", err)
	}
}
