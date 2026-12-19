package move

import (
	"reflect"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/otrego/clamshell/go/color"
	"github.com/otrego/clamshell/go/point"
)

func TestMoveList_String(t *testing.T) {
	mvStr := List{
		New(color.Black, point.New(1, 2)),
		New(color.White, point.New(3, 4)),
	}.String()

	exp := "{{B, {1,2}}, {W, {3,4}}}"
	if mvStr != exp {
		t.Errorf("mvlist.String()=%s, but expected %s. diff=%s", mvStr, exp, cmp.Diff(mvStr, exp))
	}
}

func TestMoveList_Sort(t *testing.T) {
	mv := List{
		New(color.Black, point.New(1, 2)),
		New(color.White, point.New(3, 4)),
		New(color.Black, point.New(2, 2)),
		New(color.White, point.New(2, 2)),
	}
	exp := List{
		New(color.Black, point.New(1, 2)),
		New(color.Black, point.New(2, 2)),
		New(color.White, point.New(2, 2)),
		New(color.White, point.New(3, 4)),
	}

	mv.Sort()
	if !reflect.DeepEqual(mv, exp) {
		t.Errorf("after sorting got %v, but expected %v. diff=%v", mv, exp,
			cmp.Diff(mv.String(), exp.String()))
	}
}

func TestMoveList_SortWithPasses(t *testing.T) {
	ml := List{
		NewPass(color.White),
		New(color.White, point.New(1, 1)),
		NewPass(color.Black),
		New(color.Black, point.New(2, 0)),
		New(color.Black, point.New(1, 5)),
	}
	ml.Sort()
	got := ml.String()
	exp := "{{B, {1,5}}, {B, {2,0}}, {B, <nil>}, {W, {1,1}}, {W, <nil>}}"
	if got != exp {
		t.Errorf("got %s, expected %s", got, exp)
	}
}
