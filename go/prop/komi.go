package prop

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/otrego/clamshell/go/movetree"
)

var ErrKomi = errors.New("error converting komi property KM")

// komiConv converts the komi property KM.
//
// Any finite number is accepted. Most games use whole or half points, but
// records in the wild also carry negative komi (reverse komi in handicap
// games) and quarter points (7.5 written as 3.75 by servers that count in
// stones), and a game record should not be unreadable because of them.
var komiConv = &SGFConverter{
	Props: []Prop{"KM"},
	Scope: RootScope,
	From: func(n *movetree.Node, prop string, data []string) error {
		if len(data) != 1 {
			return fmt.Errorf("requires exactly 1 value, but had %d: %w", len(data), ErrKomi)
		}
		komi, err := strconv.ParseFloat(strings.TrimSpace(data[0]), 64)
		if err != nil {
			return fmt.Errorf("parsing %q as a number: %v: %w", data[0], err, ErrKomi)
		}
		if math.IsNaN(komi) || math.IsInf(komi, 0) {
			return fmt.Errorf("value %q is not a finite number: %w", data[0], ErrKomi)
		}
		if n.GameInfo == nil {
			// For safety, make sure to set create gameinfo if it doesn't exist.
			n.GameInfo = &movetree.GameInfo{}
		}
		n.GameInfo.Komi = new(float64)
		*n.GameInfo.Komi = komi
		return nil
	},
	To: func(n *movetree.Node) (string, error) {
		if n.GameInfo == nil {
			return "", nil
		}
		if n.GameInfo.Komi == nil {
			return "", nil
		}
		komi := *n.GameInfo.Komi
		if math.IsNaN(komi) || math.IsInf(komi, 0) {
			return "", fmt.Errorf("komi value %f is not a finite number: %w", komi, ErrKomi)
		}
		// Whole and half points are written with one decimal ("6.5", "0.0");
		// anything else with as many digits as it needs.
		prec := -1
		if komi*2 == math.Trunc(komi*2) {
			prec = 1
		}
		return fmt.Sprintf("KM[%s]", strconv.FormatFloat(komi, 'f', prec, 64)), nil
	},
}
