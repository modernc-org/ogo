// Copyright 2026 The OctoGo Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package octogo

import "testing"

// calledTargetDecls are the one-package side of TestCalledTargetType.
const calledTargetDecls = `type meter struct {
	n    int
	wins [3]int
}

var m meter

func pm(k int) *meter { return &m }

func pi(k int) *int { return &m.n }

func ps(k int) []int { return m.wins[:] }

func (x *meter) me(k int) *meter { return x }

func twoS() (string, int) { return "s", 1 }

var chs = make(chan string, 1)

`

// TestCalledTargetType asks the type of what is stored into a target a call
// heads -- through a method's result, a pointer a call hands back, a
// parenthesised dereference of one, another package's function -- in a
// statement, a list, one call's several results, a compound assignment, a header,
// a for clause and a receive clause. The walks the checks ask typed no call but a
// function's at the head, and a string or a float went into an int as far as the
// C compiler, which took the float (dom143's F2,
// found/l1-header-call-target/rej3 and rej4). And what a call hands back by
// value is no place in a for's init or an if's step either, which nothing asked
// there: `for lib.SV(1).N = 7; ...` stored into a temporary (rej5).
func TestCalledTargetType(t *testing.T) {
	const str = `cannot use "x" of type string as type int`
	for _, test := range []struct{ stmt, want string }{
		{`*pi(1) = "x"`, str},
		{`*pi(1) = 1.5`, "truncated"},
		{`(*pm(1)).n = "x"`, str},
		{`m.me(1).wins[2] = "x"`, str},
		{`m.me(1).wins[2] = 1.5`, "truncated"},
		{`n := 0; m.me(1).n, n = "x", 1; _ = n`, str},
		{`n := 0; (*pm(1)).n, n = twoS(); _ = n`, "cannot use result 1 of twoS()"},
		{`n := 0; (*m.me(1)).n, n = twoS(); _ = n`, "cannot use result 1 of twoS()"},
		{`n := 0; if pm(1).n = "x"; n == 0 {}`, str},
		{`n := 0; if ps(1)[1] += "x"; n == 0 {}`, str},
		{`n := 0; switch *pi(1) = "x"; n {}`, str},
		{`n := 0; for pm(1).n = "x"; n < 1; n++ {}`, str},
		{`for i := 0; i < 1; *pi(1), i = "x", i+1 {}`, str},
		{`chs <- "s"; select { case pm(1).n = <-chs: }`, "cannot use <-chs of type string as type int"},
		{`lib.PM(1).N = "x"`, str},
		{`lib.PM(1).Wins[0] = "x"`, str},
		{`*lib.PI(1) = 1.5`, "truncated"},
		{`(*lib.PM(1)).N = "x"`, str},
		{`lib.M.Me(1).Wins[0] = "x"`, str},
		{`lib.PS(1)[1] = "x"`, str},
		{`n := 0; if lib.PM(1).N = "x"; n == 0 {}`, str},
		{`n := 0; (*lib.PM(1)).N, n = twoS(); _ = n`, "cannot use result 1 of twoS()"},
		{`n := 0; for lib.SV(1).N = 7; n < 1; n++ {}`, "cannot assign to lib.SV(1).N (neither addressable"},
		{`n := 0; if lib.SA(1)[0]++; n == 0 {}`, "cannot assign to lib.SA(1)[0] (neither addressable"},
		{`n := 0; for lib.Str(1)[0] = 'x'; n < 1; n++ {}`, "cannot assign to lib.Str(1)[0] (neither addressable"},
		{`n := 0; switch lib.Str(1)[0] = 'x'; n {}`, "cannot assign to lib.Str(1)[0] (neither addressable"},
		{`lib.PM(1).S[0] += 1`, "cannot assign to lib.PM(1).S[0] (neither addressable"},
		{`*pi(1) = 7`, ""},
		{`n := 0; (*pm(1)).n, n = 7, 1; _ = n`, ""},
		{`n := 0; if pm(1).wins[1] = 7; n == 0 {}`, ""},
		{`lib.PM(1).N = 7`, ""},
		{`*lib.PI(1) += 2`, ""},
		{`lib.M.Me(1).Wins[0] = 7`, ""},
	} {
		t.Run(test.stmt, func(t *testing.T) { qualChainBuild(t, calledTargetDecls, test.stmt, test.want) })
	}
}
