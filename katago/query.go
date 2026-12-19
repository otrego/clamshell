package katago

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/golang/glog"
	"github.com/google/uuid"
	"github.com/otrego/clamshell/go/color"
	"github.com/otrego/clamshell/go/move"
	"github.com/otrego/clamshell/go/movetree"
	"github.com/otrego/clamshell/go/point"
)

var ErrQueryCreation = errors.New("error creating query")

// Query is a katago analysis query. Here we use pointer values for primitives
// when types are optional.
type Query struct {
	// ID is a *required* arbitrary identifier for the analysis.
	ID string `json:"id"`

	// InitialStones are the initial stones on the board.
	InitialStones []Move `json:"initialStones,omitempty"`

	// InitialPlayer is the initial player
	InitialPlayer string `json:"initialPlayer,omitempty"`

	// Moves are the moves played in the game.
	Moves []Move `json:"moves"`

	// Rules are a *required* string shorthand for the rules. Technically this can
	// either be a string or a full
	Rules Rules `json:"rules"`

	// Komi is the komi to be used. Generally this is implied by the rules, so
	// doesn't need to be set. Note that the komi should be integers or half
	// integers: ex: 8, 7.5, 6.5 etc.
	Komi *float64 `json:"komi,omitempty"`

	// BoardXSize is the width of the board
	BoardXSize int `json:"boardXSize,omitempty"`

	// BoardXSize is the width of the board
	BoardYSize int `json:"boardYSize,omitempty"`

	// AnalyzeTurns is the turns of the game to analyze. If this field is not
	// specified, defaults to analyzing the last turn only.
	AnalyzeTurns []int `json:"analyzeTurns,omitempty"`

	// MaxVisits is the maximum number of visits to use. If not specified,
	// defaults to the value in the analysis config file. If specified, overrides
	// it.
	MaxVisits *int `json:"maxVisits,omitempty"`

	OverrideSettings map[string]interface{} `json:"overrideSettings,omitempty"`

	// Not yet supported options
	// See: https://github.com/lightvector/KataGo/blob/master/docs/Analysis_Engine.md
	// whiteHandicapBonus
	// rootPolicyTemperature
	// rootFpuReductionMax
	// includeOwnership
	// includePolicy
	// includePVVisits
	// avoidMoves
	// allowMoves
	// priority
}

// NewQuery creates an analysis Query object with default parameters
func NewQuery() *Query {
	return &Query{
		ID:               uuid.New().String(),
		Rules:            TrompTaylorRules,
		OverrideSettings: make(map[string]interface{}),
	}
}

// Move is a string-tuple having the form [<MOVE>, <POS>].
// For example : ["B", "C4"]
type Move [2]string

// Rules are rule-alias strings.
type Rules string

const (
	// TrompTaylorRules are modern area scoring rules.
	TrompTaylorRules Rules = "tromp-taylor"
	// ChineseRules are traditional chinese rules with simple ko.
	ChineseRules Rules = "chinese"
	// ChineseOGSRules are chinese rules as implemented in OGS/KGS.
	ChineseOGSRules Rules = "chinese-ogs"
	// NewZealandRules are new-zealand rules, which also use area scoring.
	NewZealandRules Rules = "new-zealand"
	// Japanese Rules (equiv to korean) are traditional territory scoring rules.
	Japanese Rules = "japanese"
)

// ToJSON converts a query to JSON.
func (q *Query) ToJSON() ([]byte, error) {
	return json.Marshal(q)
}

// movetreeConverter is used to convert movetrees into query objects.
type movetreeConverter struct {
	g *movetree.MoveTree
}

// point converts a point to a GTP point.
//
// Columns are lettered from the left, skipping I. Rows are numbered from the
// bottom of the board, which is the opposite of the SGF convention used by
// point.Point, where y=0 is the top row. So {0,0} on a 19x19 board is A19.
func (gc *movetreeConverter) point(pt *point.Point) string {
	if pt == nil {
		// We treat nil points as passes.
		return "pass"
	}

	const a = 'A'
	const i = 'I'
	val := rune(a + pt.X())
	if val >= i {
		// I is strictly not allowed.
		val++
	}
	return fmt.Sprintf("%c%d", val, gc.boardSize()-pt.Y())
}

// move converts from a movetree-move to a move-array with a GTP Point. This is a
// format peculiar to Katago.
func (gc *movetreeConverter) move(mv *move.Move) Move {
	return Move{string(mv.Color()), gc.point(mv.Point())}
}

// initialStones converts the initial placements (e.g., handicap stones) into
// the initial stones for the analysis.
func (gc *movetreeConverter) initialStones() []Move {
	var out []Move
	for _, mv := range gc.g.Root.Placements {
		out = append(out, gc.move(mv))
	}
	return out
}

// initialPlayer sets the initial player. By default, katago assumes
// black-to-play, so this isn't necessary.
func (gc *movetreeConverter) initialPlayer() string {
	if gi := gc.g.Root.GameInfo; gi != nil {
		// The SGF parser stores the root PL property here.
		return string(gi.Player)
	}
	return ""
}

// mainBranchMoves gets moves along the primary branch (0th-variation).
func (gc *movetreeConverter) mainBranchMoves(startFrom, maxMove int) []Move {
	out := []Move{}
	for n := gc.g.Root; ; n = n.Children[0] {
		if maxMove > 0 && n.MoveNum() > (maxMove+startFrom-1) {
			break
		}
		if n.Move != nil && n.Move.Color() != color.Empty {
			out = append(out, gc.move(n.Move))
		}
		if len(n.Children) == 0 {
			// No more children; terminate traversal.
			break
		}
	}
	return out
}

// knownRules are the rule-set names katago accepts.
var knownRules = map[Rules]bool{
	TrompTaylorRules: true,
	ChineseRules:     true,
	ChineseOGSRules:  true,
	"chinese-kgs":    true,
	Japanese:         true,
	"korean":         true,
	"aga":            true,
	"bga":            true,
	"french":         true,
	NewZealandRules:  true,
	"stone-scoring":  true,
	"aga-button":     true,
}

// rules gets the relevant rule-set from the SGF RU property, returning
// TrompTaylorRules if it is not provided or is not one katago knows. SGF
// files spell the names freely ("Japanese", "Chinese", "NZ"), so the value is
// normalized first; an unknown name would make katago reject the whole query.
func (gc *movetreeConverter) rules() Rules {
	val, ok := gc.g.Root.SGFProperties["RU"]
	if !ok || len(val) == 0 {
		return TrompTaylorRules
	}
	name := strings.ToLower(strings.TrimSpace(val[0]))
	name = strings.ReplaceAll(name, " ", "-")
	switch name {
	case "nz":
		name = string(NewZealandRules)
	case "tromp/taylor":
		name = string(TrompTaylorRules)
	}
	if knownRules[Rules(name)] {
		return Rules(name)
	}
	glog.Warningf("unknown rules %q; using %s", val[0], TrompTaylorRules)
	return TrompTaylorRules
}

// komi gets the komi value, parsed as a float. Note that the decimal-part can
// only be exactl 0.5 or 0.
func (gc *movetreeConverter) komi() (*float64, error) {
	if gc.g.Root.GameInfo != nil && gc.g.Root.GameInfo.Komi != nil {

		km := *gc.g.Root.GameInfo.Komi

		// Modf keeps the sign, so compare the size of the fraction.
		_, fp := math.Modf(km)
		fp = math.Abs(fp)
		if !(fp == 0.5 || fp == 0.0) {
			return nil, fmt.Errorf("the only decimal-value allowed for komi is 0.0 or 0.5. komi was %f: %w", km, ErrQueryCreation)
		}
		return &km, nil
	}
	return nil, nil
}

// boardSize gets the size of the go board. Only sizes ups to 25 are allowed,
// but should typically be 19, 13, or 9.
func (gc *movetreeConverter) boardSize() int {
	if gi := gc.g.Root.GameInfo; gi != nil && gi.Size != 0 {
		return gi.Size
	}
	return 19
}

// analyzeMainBranch analyzes the main branch of the movetree.
func (gc *movetreeConverter) analyzeMainBranch(startFrom, maxMoves int) []int {
	var out []int
	numAnalyzed := 0
	if maxMoves == 0 {
		maxMoves = 1000
	}
	for n := gc.g.Root; n != nil; n = n.Next(0) {
		if n.MoveNum() >= startFrom && numAnalyzed < maxMoves {
			out = append(out, n.MoveNum())
			numAnalyzed++
		}
	}
	return out
}

// NewInt creates an integer pointer.
func NewInt(i int) *int {
	return &i
}

// QueryOptions contains options for constructing a Query from a movetree.
type QueryOptions struct {
	// MaxMoves is used to provide a max when analyzing moves. By default, analyze the
	// whole movetree. Largely used for debugging.
	MaxMoves *int

	// StartFrom indicates which move to start from. By default, start from the
	// first move (but not the root).
	StartFrom *int

	// AnalysisDepth indicates how deep to print analyses. If not specified,
	// defaults to 0 (no depth to analysis).
	AnalysisDepth *int

	// MaxVisits indicates the maximum number of visits to perform during
	// analysis. If not specified, defaults to 10.
	MaxVisits *int
}

// defaultOptions adds defaults to query options
func defaultOptions(opts *QueryOptions) *QueryOptions {
	// defaults for the query options.
	d := &QueryOptions{
		MaxMoves:      NewInt(0),
		StartFrom:     NewInt(1),
		AnalysisDepth: NewInt(0),
		MaxVisits:     NewInt(10),
	}
	if opts == nil {
		opts = &QueryOptions{}
	}

	if opts.MaxMoves != nil {
		d.MaxMoves = opts.MaxMoves
	}
	if opts.StartFrom != nil {
		d.StartFrom = opts.StartFrom
	}
	if opts.AnalysisDepth != nil {
		d.AnalysisDepth = opts.AnalysisDepth
	}
	if opts.MaxVisits != nil {
		d.MaxVisits = opts.MaxVisits
	}

	return d
}

// AnalysisQueryFromGame creates a Katago query object from a go-game.
func AnalysisQueryFromGame(g *movetree.MoveTree, inOpts *QueryOptions) (*Query, error) {
	if g == nil || g.Root == nil {
		return nil, fmt.Errorf("movetree has no root node: %w", ErrQueryCreation)
	}
	q := NewQuery()
	gc := &movetreeConverter{g: g}
	opts := defaultOptions(inOpts)

	q.InitialStones = gc.initialStones()
	q.InitialPlayer = gc.initialPlayer()
	q.Moves = gc.mainBranchMoves(*opts.StartFrom, *opts.MaxMoves)
	q.Rules = gc.rules()
	q.MaxVisits = opts.MaxVisits

	km, err := gc.komi()
	if err != nil {
		return nil, err
	}
	q.Komi = km

	sz := gc.boardSize()

	q.BoardYSize = sz
	q.BoardXSize = sz
	q.OverrideSettings["analysisPVLen"] = strconv.Itoa(*opts.AnalysisDepth)
	q.AnalyzeTurns = gc.analyzeMainBranch(*opts.StartFrom, *opts.MaxMoves)

	return q, nil
}
