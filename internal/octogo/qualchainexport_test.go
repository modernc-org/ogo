// Copyright 2026 The OctoGo Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package octogo

import (
	"strings"
	"testing"
	"testing/fstest"
)

// qualChainLib is the package the qualified chain tests reach into: exported and
// unexported fields at every level, reached through a variable, an element of a
// slice and of an array, a pointer, a function's result and a method's; a string,
// a struct and an array handed back by value.
const qualChainLib = `type Meter struct {
	N    int
	Wins [3]int
	wins [3]int
	sub  Sub
	Sub  Sub
	P    *int
	S    string
}

type Sub struct {
	N int
	n int
	A [2]int
}

var M Meter

var MS = []Meter{{}, {}}

var MA [2]Meter

var PMV = &M

var Cell int

func PM(k int) *Meter { return &M }

func PI(k int) *int { return &Cell }

func PS(k int) []int { return M.Wins[:] }

func SV(k int) Meter { return M }

func SA(k int) [3]int { return M.Wins }

func Str(k int) string { return "abc" }

func (x *Meter) Me(k int) *Meter { return x }
`

// qualChainBuild builds stmt in main's body, in a function literal held by a
// package variable and in one nested in main, beside qualChainLib, and asks that
// each refuses it in want's words, or builds it where want is "".
func qualChainBuild(t *testing.T, decls, stmt, want string) {
	t.Helper()
	var msgs []string
	for _, src := range []string{
		"func main() {\n\t" + stmt + "\n}\n",
		"var f = func() {\n\t" + stmt + "\n}\n\nfunc main() { f() }\n",
		"func main() {\n\tg := func() {\n\t\t" + stmt + "\n\t}\n\tg()\n}\n",
	} {
		src = "import \"lib\"\n\nvar _ = lib.M\n\n" + decls + src
		fsys := fstest.MapFS{
			"main.ogo":    &fstest.MapFile{Data: []byte(src)},
			"lib/lib.ogo": &fstest.MapFile{Data: []byte(qualChainLib)},
		}
		msg := ""
		if _, err := Build(-1, []string{"main.ogo"}, fsys); err != nil {
			msg = err.Error()
			if _, after, ok := strings.Cut(msg, ": "); ok {
				msg = after // the position differs
			}
		}
		if want == "" && msg != "" || want != "" && !strings.Contains(msg, want) {
			t.Fatalf("got %q, want %q, in\n%s", msg, want, src)
		}
		msgs = append(msgs, msg)
	}
	if msgs[1] != msgs[0] || msgs[2] != msgs[0] {
		t.Fatalf("in a body %q, in literals %q and %q", msgs[0], msgs[1], msgs[2])
	}
}

// TestQualifiedChainExport holds the export rule along a chain from another
// package's name, read and written, in a statement and in a header: an
// unexported field reached past an element, a pointer, a second field, a call or
// a method's call. Only `lib.M.wins` alone, and a chain with a call read as a
// value, were asked; through any other chain another package's unexported field
// was read and written (dom143's F1, found/l1-header-call-target/rej2).
func TestQualifiedChainExport(t *testing.T) {
	const unexp = "cannot refer to unexported field"
	for _, test := range []struct{ stmt, want string }{
		{`lib.M.wins[0] = 7`, unexp},
		{`n := lib.M.wins[0]; _ = n`, unexp},
		{`lib.M.Sub.n = 7`, unexp},
		{`n := lib.M.Sub.n; _ = n`, unexp},
		{`lib.M.sub.A[0] = 7`, unexp},
		{`lib.MS[0].wins[1] = 7`, unexp},
		{`n := lib.MS[1].Sub.n; _ = n`, unexp},
		{`n := lib.MA[0].sub.N; _ = n`, unexp},
		{`lib.PMV.wins[1]++`, unexp},
		{`lib.PMV.Sub.n += 2`, unexp},
		{`lib.M.Me(1).wins[0] = 7`, unexp},
		{`lib.M.Me(1).Sub.n = 7`, unexp},
		{`lib.PMV.Me(1).wins[0] = 7`, unexp},
		{`n := 0; lib.M.Sub.n, n = 7, 1; _ = n`, unexp},
		{`n := 0; if lib.M.Sub.n = 7; n == 0 {}`, unexp},
		{`n := 0; if lib.MS[0].wins[0]++; n == 0 {}`, unexp},
		{`lib.M.Sub.A[0] = 7`, ""},
		{`n := lib.MS[1].Sub.N; _ = n`, ""},
		{`lib.M.Me(1).Sub.A[1] = 7`, ""},
		{`lib.PMV.Wins[2] = 7`, ""},
		{`n := lib.PM(1).Sub.N; _ = n`, ""},
	} {
		t.Run(test.stmt, func(t *testing.T) { qualChainBuild(t, "", test.stmt, test.want) })
	}
}
