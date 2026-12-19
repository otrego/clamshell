package prop

import (
	"math"
	"testing"

	"github.com/otrego/clamshell/go/movetree"
)

func TestConvertFromSGF_Komi(t *testing.T) {
	testCases := []fromSGFTestCase{
		{
			desc: "Komi",
			prop: "KM",
			data: []string{"3.5"},
			makeExpNode: func(n *movetree.Node) {
				n.GameInfo = &movetree.GameInfo{
					Komi: new(float64),
				}
				*n.GameInfo.Komi = 3.5
			},
		},
		{
			desc: "quarter-point komi",
			prop: "KM",
			data: []string{"3.75"},
			makeExpNode: func(n *movetree.Node) {
				n.GameInfo = &movetree.GameInfo{
					Komi: new(float64),
				}
				*n.GameInfo.Komi = 3.75
			},
		},
		{
			desc: "negative (reverse) komi",
			prop: "KM",
			data: []string{"-5.5"},
			makeExpNode: func(n *movetree.Node) {
				n.GameInfo = &movetree.GameInfo{
					Komi: new(float64),
				}
				*n.GameInfo.Komi = -5.5
			},
		},
		{
			desc: "trailing zeros and spaces",
			prop: "KM",
			data: []string{" 6.50 "},
			makeExpNode: func(n *movetree.Node) {
				n.GameInfo = &movetree.GameInfo{
					Komi: new(float64),
				}
				*n.GameInfo.Komi = 6.5
			},
		},
		{
			desc:        "not a number",
			prop:        "KM",
			data:        []string{"six"},
			makeExpNode: func(n *movetree.Node) {},
			expErr:      ErrKomi,
		},
		{
			desc:        "not finite",
			prop:        "KM",
			data:        []string{"NaN"},
			makeExpNode: func(n *movetree.Node) {},
			expErr:      ErrKomi,
		},
		{
			desc:        "no values",
			prop:        "KM",
			data:        []string{},
			makeExpNode: func(n *movetree.Node) {},
			expErr:      ErrKomi,
		},
		{
			desc:        "two values",
			prop:        "KM",
			data:        []string{"6.5", "7.5"},
			makeExpNode: func(n *movetree.Node) {},
			expErr:      ErrKomi,
		},
	}

	testConvertFromSGFCases(t, testCases)
}

func TestConvertNode_Komi(t *testing.T) {
	testCases := []convertNodeTestCase{
		{
			desc: "komi",
			makeNode: func(n *movetree.Node) {
				n.GameInfo = &movetree.GameInfo{
					Komi: new(float64),
				}
				*n.GameInfo.Komi = 3.5
			},
			expOut: "KM[3.5]",
		},
		{
			desc: "komi, nil",
			makeNode: func(n *movetree.Node) {
				n.GameInfo = &movetree.GameInfo{}
			},
			expOut: "",
		},
		{
			desc: "komi, gameInfo nil",
			makeNode: func(n *movetree.Node) {
				n.GameInfo = nil
			},
			expOut: "",
		},
		{
			desc: "komi, gameInfo nil",
			makeNode: func(n *movetree.Node) {
				n.GameInfo = nil
			},
			expOut: "",
		},
		{
			desc: "komi, quarter point",
			makeNode: func(n *movetree.Node) {
				n.GameInfo = &movetree.GameInfo{
					Komi: new(float64),
				}
				*n.GameInfo.Komi = 3.25
			},
			expOut: "KM[3.25]",
		},
		{
			desc: "komi, negative",
			makeNode: func(n *movetree.Node) {
				n.GameInfo = &movetree.GameInfo{
					Komi: new(float64),
				}
				*n.GameInfo.Komi = -0.5
			},
			expOut: "KM[-0.5]",
		},
		{
			desc: "komi, whole number",
			makeNode: func(n *movetree.Node) {
				n.GameInfo = &movetree.GameInfo{
					Komi: new(float64),
				}
				*n.GameInfo.Komi = 7
			},
			expOut: "KM[7.0]",
		},
		{
			desc: "komi, not finite",
			makeNode: func(n *movetree.Node) {
				n.GameInfo = &movetree.GameInfo{
					Komi: new(float64),
				}
				*n.GameInfo.Komi = math.Inf(1)
			},
			expErr: ErrKomi,
		},
	}

	testConvertNodeCases(t, testCases)
}
