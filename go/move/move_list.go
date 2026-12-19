package move

import (
	"sort"
	"strings"
)

// List is a convenience helper for a list of moves.
type List []*Move

// Sort the list of moves (in-place), in order to have a well-ordered
// collection of moves.
//
// The rules:
//   - Black moves are sorted before White and then Empty (although we don't
//     generally allow empty moves.
//   - X values are compared next
//   - Y values are compared last
//   - Passes, which have no point, come after the other moves of their color.
func (m List) Sort() {
	sort.SliceStable(m, func(i, j int) bool {
		if m[i].Color() != m[j].Color() {
			return m[i].Color().Ordinal() < m[j].Color().Ordinal()
		}
		pi, pj := m[i].Point(), m[j].Point()
		if pi == nil || pj == nil {
			return pi != nil && pj == nil
		}
		if pi.X() != pj.X() {
			return pi.X() < pj.X()
		}
		return pi.Y() < pj.Y()
	})
}

// String returns the string for of the List.
func (m List) String() string {
	var sb strings.Builder
	sb.WriteString("{")
	for i, mv := range m {
		sb.WriteString(mv.String())
		if i < len(m)-1 {
			sb.WriteString(", ")
		}
	}
	sb.WriteString("}")
	return sb.String()
}
