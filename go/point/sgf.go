package point

import (
	"errors"
	"fmt"
)

// ErrSGFConversion is returned when a point cannot be converted to or from
// its two-letter SGF form.
var ErrSGFConversion = errors.New("error converting sgf point")

// SGFConversionErr is the old name for ErrSGFConversion.
//
// Deprecated: use ErrSGFConversion.
var SGFConversionErr = ErrSGFConversion

// pointToSgfMap is a translation reference between int Point
// and string SGF-Point (rune) values
var pointToSgfMap = map[int]rune{
	0: 'a', 1: 'b', 2: 'c', 3: 'd', 4: 'e', 5: 'f', 6: 'g',
	7: 'h', 8: 'i', 9: 'j', 10: 'k', 11: 'l', 12: 'm', 13: 'n',
	14: 'o', 15: 'p', 16: 'q', 17: 'r', 18: 's', 19: 't', 20: 'u',
	21: 'v', 22: 'w', 23: 'x', 24: 'y', 25: 'z', 26: 'A', 27: 'B',
	28: 'C', 29: 'D', 30: 'E', 31: 'F', 32: 'G', 33: 'H', 34: 'I',
	35: 'J', 36: 'K', 37: 'L', 38: 'M', 39: 'N', 40: 'O', 41: 'P',
	42: 'Q', 43: 'R', 44: 'S', 45: 'T', 46: 'U', 47: 'V', 48: 'W',
	49: 'X', 50: 'Y', 51: 'Z',
}

// sgfToPointMap is a translation reference between string SGF-Point
// (rune) values and int Point values
var sgfToPointMap = func(m map[int]rune) map[rune]int {
	out := make(map[rune]int)
	for key, val := range m {
		out[val] = key
	}
	return out
}(pointToSgfMap)

// NewFromSGF converts an SGF point (two letter string) to a Point. The letters
// a-z stand for 0-25 and A-Z for 26-51.
func NewFromSGF(sgfPt string) (*Point, error) {
	if len(sgfPt) != 2 {
		return nil, fmt.Errorf("%w: sgf point must be two letters, but was %q", ErrSGFConversion, sgfPt)
	}
	intX, ok := sgfToPointMap[rune(sgfPt[0])]
	if !ok {
		return nil, fmt.Errorf("%w: bad x-value in sgf point %q; only a-z and A-Z are allowed", ErrSGFConversion, sgfPt)
	}
	intY, ok := sgfToPointMap[rune(sgfPt[1])]
	if !ok {
		return nil, fmt.Errorf("%w: bad y-value in sgf point %q; only a-z and A-Z are allowed", ErrSGFConversion, sgfPt)
	}
	return New(intX, intY), nil
}

// NewListFromSGF converts an SGF point-list value to points. The value is
// either a single point ("ab") or a compressed rectangle ("aa:cc"), which
// stands for every point from the top-left corner to the bottom-right one.
func NewListFromSGF(sgfPts string) ([]*Point, error) {
	if len(sgfPts) != 5 || sgfPts[2] != ':' {
		pt, err := NewFromSGF(sgfPts)
		if err != nil {
			return nil, err
		}
		return []*Point{pt}, nil
	}
	tl, err := NewFromSGF(sgfPts[:2])
	if err != nil {
		return nil, err
	}
	br, err := NewFromSGF(sgfPts[3:])
	if err != nil {
		return nil, err
	}
	if tl.X() > br.X() || tl.Y() > br.Y() {
		return nil, fmt.Errorf("%w: rectangle %q must run from top-left to bottom-right", ErrSGFConversion, sgfPts)
	}
	var out []*Point
	for y := tl.Y(); y <= br.Y(); y++ {
		for x := tl.X(); x <= br.X(); x++ {
			out = append(out, New(x, y))
		}
	}
	return out, nil
}

// toSGF converts a point to an SGF coordinate.
func toSGF(pt *Point) (string, error) {
	if pt == nil {
		return "", fmt.Errorf("%w: nil point", ErrSGFConversion)
	}
	if pt.X() < 0 || pt.X() > 51 || pt.Y() < 0 || pt.Y() > 51 {
		return "", fmt.Errorf("%w: points must be between 0 and 51 inclusive, found %v", ErrSGFConversion, pt.String())
	}
	return string(pointToSgfMap[pt.X()]) + string(pointToSgfMap[pt.Y()]), nil
}
