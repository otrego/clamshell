package bbox

import (
	"testing"
)

func TestCropBoxFromPreset(t *testing.T) {
	testCases := []struct {
		desc           string
		croppingPreset CroppingPreset
		boardSize      int
		// Expected columns [left, right) and rows [top, bottom).
		left, top, right, bottom int
	}{
		{desc: "All", croppingPreset: All, boardSize: 19, left: 0, top: 0, right: 19, bottom: 19},

		// Halves: 11 of the 19 lines, one past the middle.
		{desc: "Left", croppingPreset: Left, boardSize: 19, left: 0, top: 0, right: 11, bottom: 19},
		{desc: "Right", croppingPreset: Right, boardSize: 19, left: 8, top: 0, right: 19, bottom: 19},
		{desc: "Top", croppingPreset: Top, boardSize: 19, left: 0, top: 0, right: 19, bottom: 11},
		{desc: "Bottom", croppingPreset: Bottom, boardSize: 19, left: 0, top: 8, right: 19, bottom: 19},

		// Corners: 12 columns by 11 rows.
		{desc: "TopLeft", croppingPreset: TopLeft, boardSize: 19, left: 0, top: 0, right: 12, bottom: 11},
		{desc: "TopRight", croppingPreset: TopRight, boardSize: 19, left: 7, top: 0, right: 19, bottom: 11},
		{desc: "BottomLeft", croppingPreset: BottomLeft, boardSize: 19, left: 0, top: 8, right: 12, bottom: 19},
		{desc: "BottomRight", croppingPreset: BottomRight, boardSize: 19, left: 7, top: 8, right: 19, bottom: 19},

		{desc: "9x9 Left", croppingPreset: Left, boardSize: 9, left: 0, top: 0, right: 6, bottom: 9},
		{desc: "9x9 Right", croppingPreset: Right, boardSize: 9, left: 3, top: 0, right: 9, bottom: 9},
		{desc: "13x13 TopRight", croppingPreset: TopRight, boardSize: 13, left: 4, top: 0, right: 13, bottom: 8},

		// Boards too small to crop keep everything.
		{desc: "3x3 TopLeft", croppingPreset: TopLeft, boardSize: 3, left: 0, top: 0, right: 3, bottom: 3},
		{desc: "1x1 BottomRight", croppingPreset: BottomRight, boardSize: 1, left: 0, top: 0, right: 1, bottom: 1},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			got, err := CropBoxFromPreset(tc.croppingPreset, tc.boardSize)
			if err != nil {
				t.Fatal(err)
			}
			if got.OriginalSize != tc.boardSize {
				t.Errorf("OriginalSize = %d, expected %d", got.OriginalSize, tc.boardSize)
			}
			b := got.BBox
			if b.Left() != tc.left || b.Top() != tc.top || b.Right() != tc.right || b.Bottom() != tc.bottom {
				t.Errorf("got columns [%d,%d) rows [%d,%d), expected columns [%d,%d) rows [%d,%d)",
					b.Left(), b.Right(), b.Top(), b.Bottom(), tc.left, tc.right, tc.top, tc.bottom)
			}
		})
	}
}

// Opposite presets must be mirror images of each other on every board size.
func TestCropBoxPresetsMirror(t *testing.T) {
	for size := 1; size <= 25; size++ {
		for _, pair := range [][2]CroppingPreset{{Left, Right}, {TopLeft, TopRight}, {BottomLeft, BottomRight}} {
			a, err := CropBoxFromPreset(pair[0], size)
			if err != nil {
				t.Fatal(err)
			}
			b, err := CropBoxFromPreset(pair[1], size)
			if err != nil {
				t.Fatal(err)
			}
			if a.BBox.Width() != b.BBox.Width() || a.BBox.Left() != size-b.BBox.Right() {
				t.Errorf("size %d: presets %d and %d are not mirrored: columns [%d,%d) and [%d,%d)",
					size, pair[0], pair[1], a.BBox.Left(), a.BBox.Right(), b.BBox.Left(), b.BBox.Right())
			}
		}
		for _, pair := range [][2]CroppingPreset{{Top, Bottom}, {TopLeft, BottomLeft}, {TopRight, BottomRight}} {
			a, _ := CropBoxFromPreset(pair[0], size)
			b, _ := CropBoxFromPreset(pair[1], size)
			if a.BBox.Height() != b.BBox.Height() || a.BBox.Top() != size-b.BBox.Bottom() {
				t.Errorf("size %d: presets %d and %d are not mirrored: rows [%d,%d) and [%d,%d)",
					size, pair[0], pair[1], a.BBox.Top(), a.BBox.Bottom(), b.BBox.Top(), b.BBox.Bottom())
			}
		}
	}
}

func TestCropBoxFromPresetErrors(t *testing.T) {
	if _, err := CropBoxFromPreset(All, 0); err == nil {
		t.Error("board size 0: expected an error")
	}
	if _, err := CropBoxFromPreset(CroppingPreset(99), 19); err == nil {
		t.Error("unknown preset: expected an error")
	}
}
