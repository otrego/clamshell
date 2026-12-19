package symbol

import "testing"

func TestUnicodeString(t *testing.T) {
	if got := TopLeft.UnicodeString(); got != "┏" {
		t.Errorf("expected TopLeft.UnicodeString() == \"┏\", but was %q", got)
	}

	if got := Symbol(100).UnicodeString(); got != "?" {
		t.Errorf("expected unknown.UnicodeString() == \"?\", but was %q", got)
	}
}

func TestEverySymbolHasAString(t *testing.T) {
	all := []Symbol{
		TopLeft, TopRight, BottomLeft, BottomRight, TopEdge, BottomEdge,
		LeftEdge, RightEdge, Center, StarPoint, BlackStone, WhiteStone,
		Triangle, Square, Circle, Xmark, TextLabel,
	}
	seen := make(map[string]Symbol)
	for _, s := range all {
		str := s.UnicodeString()
		if str == "?" || str == "" {
			t.Errorf("symbol %d has no string", s)
		}
		if other, dup := seen[str]; dup {
			t.Errorf("symbols %d and %d share the string %q", other, s, str)
		}
		seen[str] = s
	}
	if got := Symbol(-1).UnicodeString(); got != "?" {
		t.Errorf("unknown symbol: got %q, expected ?", got)
	}
}
