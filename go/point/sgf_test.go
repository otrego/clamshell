package point

import (
	"errors"
	"reflect"
	"testing"
)

func TestNewListFromSGF(t *testing.T) {
	testCases := []struct {
		desc   string
		in     string
		exp    []*Point
		expErr error
	}{
		{
			desc: "single point",
			in:   "cd",
			exp:  []*Point{New(2, 3)},
		},
		{
			desc: "rectangle",
			in:   "aa:cb",
			exp: []*Point{
				New(0, 0), New(1, 0), New(2, 0),
				New(0, 1), New(1, 1), New(2, 1),
			},
		},
		{
			desc: "rectangle of one point",
			in:   "bb:bb",
			exp:  []*Point{New(1, 1)},
		},
		{
			desc:   "rectangle given bottom-right first",
			in:     "cc:aa",
			expErr: ErrSGFConversion,
		},
		{
			desc:   "bad corner",
			in:     "aa:c!",
			expErr: ErrSGFConversion,
		},
		{
			desc:   "empty",
			in:     "",
			expErr: ErrSGFConversion,
		},
		{
			desc:   "too long",
			in:     "aabbcc",
			expErr: ErrSGFConversion,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			got, err := NewListFromSGF(tc.in)
			if !errors.Is(err, tc.expErr) {
				t.Fatalf("got err %v, expected %v", err, tc.expErr)
			}
			if !reflect.DeepEqual(got, tc.exp) {
				t.Errorf("got %v, expected %v", got, tc.exp)
			}
		})
	}
}

func TestToSGFNilPoint(t *testing.T) {
	var pt *Point
	if _, err := pt.ToSGF(); !errors.Is(err, ErrSGFConversion) {
		t.Errorf("got err %v, expected ErrSGFConversion", err)
	}
}

func TestDeprecatedErrorName(t *testing.T) {
	if !errors.Is(SGFConversionErr, ErrSGFConversion) {
		t.Error("SGFConversionErr should remain an alias of ErrSGFConversion")
	}
}
