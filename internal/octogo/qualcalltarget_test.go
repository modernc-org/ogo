// Copyright 2026 The OctoGo Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package octogo

import "testing"

// TestQualifiedCallTarget asks a target reached past a call into another
// package, `lib.PM(1).Wins[2] = 7`: the call's result is what is assigned
// through, not the function. A chain longer than a field after the call was
// refused, "cannot assign to lib.PM" (dom143, found/l1-header-call-target), and
// that refusal was all that held what Go rejects beside it.
func TestQualifiedCallTarget(t *testing.T) {
	for _, test := range []struct{ stmt, want string }{
		{`lib.PM(1).Wins[2] = 7`, ""},
		{`lib.PM(1).Wins[2]++`, ""},
		{`lib.PM(1).Sub.A[1] += 7`, ""},
		{`lib.PS(1)[1] = 7`, ""},
		{`n := 0; lib.PM(1).Sub.A[1], n = 7, 1; _ = n`, ""},
		{`n := 0; if lib.PM(1).Wins[2] = 7; n == 0 {}`, ""},
		{`lib.PM(1).wins[2] = 7`, "cannot refer to unexported field wins"},
		{`lib.PM(1).Wins[2] = "x"`, `cannot use "x" of type string as type int`},
		{`lib.PM(1) = nil`, "cannot assign to lib.PM"},
	} {
		t.Run(test.stmt, func(t *testing.T) { qualChainBuild(t, "", test.stmt, test.want) })
	}
}
