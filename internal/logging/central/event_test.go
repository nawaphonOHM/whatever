/* This is the text that must appear at the top of source files. */

package central

import (
	"testing"
)

func TestExitFlagString(t *testing.T) {
	// Cover all known values and unknown values on either side of the range.
	cases := []struct {
		want string
		flag ExitFlag
	}{
		{"ExitNone", ExitNone},
		{"ExitGraceful", ExitGraceful},
		{"ExitAbnormal", ExitAbnormal},
		{"ExitUnknown", ExitFlag(-1)},
		{"ExitUnknown", ExitAbnormal + 1},
	}

	for _, tc := range cases {
		if got := tc.flag.String(); got != tc.want {
			t.Errorf("ExitFlag(%d).String() = %q, want %q", tc.flag, got, tc.want)
		}
	}
}
