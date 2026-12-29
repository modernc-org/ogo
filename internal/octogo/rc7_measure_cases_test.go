// Copyright 2026 The OctoGo Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package octogo

// The fixes of v1.0.0-rc.7's measurement (build/probes/tools/release/gaps7).
func init() {
	// printf's %T of a static type is folded into the format's text, and an
	// array of no elements prints "[]" from its type alone: both evaluated
	// the operand only where it called or received, so one that can only
	// panic, `7/z` with z zero or `g2[j]` past the end, printed the type or
	// "[]" where Go panics (SF1, F2-printfT-eval and F3-empty-array-print).
	// Asked first, before a later argument binds what may panic, and alone.
	emitRunCases = append(emitRunCases, emitRunCase{
		name:   "printf's %T of an operand that may panic, alone and first (rc.7's measurement)",
		panics: true,
		src: `type A struct{ v int }

var calls int

func k() int {
	calls++
	return 1
}

func f(z int, p *A, s []int, j int) {
	printf("%T %T %T\n", s[k()], p != nil, z)
	println("before")
	printf("x %T\n", 7/z)
	println("after")
}

func main() {
	f(0, nil, []int{1, 2}, 5)
}
`,
		want: "int bool int\nbefore\npanic: integer divide by zero",
	}, emitRunCase{
		name:   "an array of no elements printed from an operand that may panic (rc.7's measurement)",
		panics: true,
		src: `var g2 [2][0]int

func f(j int) {
	printf("%v %d\n", g2[1], g2[0])
	println("before")
	printf("x %v\n", g2[j])
	println("after")
}

func main() {
	f(5)
}
`,
		want: "[] []\nbefore\npanic: index out of range",
	})
	// A type assertion on a parenthesised head, `(r.src).(*A)`, `(get()).(J)`,
	// `(getR().src).(J).N()`: typed by nothing, it went into an interface bare,
	// C neither compiler builds, and one on a call was "not supported yet",
	// with no position (L1, F1-paren-assert-iface). The parentheses group
	// nothing, and the chain is read as written without them. calls records
	// the order of the calls.
	emitRunCases = append(emitRunCases, emitRunCase{
		name: "a type assertion on a parenthesised head going into an interface (rc.7's measurement)",
		src: `type I interface{ M() int }

type J interface {
	M() int
	N() int
}

type A struct{ v int }

func (a *A) M() int { return a.v }

func (a *A) N() int { return a.v + 1 }

type R struct{ src I }

var (
	ga    = A{v: 7}
	calls int
)

func get() I {
	calls = calls*10 + 1
	return &ga
}

func getR() R {
	calls = calls*10 + 2
	return R{src: &ga}
}

func useAny(x any) bool {
	p, ok := x.(*A)
	return ok && p.v == 7
}

func useI(x I) int { return x.M() }

func f(r R) any { return (r.src).(*A) }

func main() {
	r := R{src: &ga}
	println(useAny((r.src).(*A)), useI((r.src).(J)), useAny((get()).(*A)), useI((getR().src).(J)))
	var a any = (r.src).(*A)
	var b I
	b = (get()).(J)
	_, isJ := b.(J)
	xs := []any{(r.src).(*A), (getR().src).(*A)}
	println(a == xs[0], isJ, f(r) == a, len(xs), (r.src).(J).N(), calls)
}
`,
		want: "true 7 true 7\ntrue true true 2 8 1212\n",
	})
	// A literal of an array with an empty extent further in, `[2][0]int{{},
	// {}}`, `[][0]int{{}, {}}`: its rows were written `{0}` each, which gcc
	// refuses, and at file scope the target's compiler crashed, "integer divide
	// by zero" (L2, F4-zero-array-elems-lit). They have no bytes, and are
	// declared without an initializer.
	emitRunCases = append(emitRunCases, emitRunCase{
		name: "literals of arrays with an empty extent further in (rc.7's measurement)",
		src: `type E struct{ n int }

var (
	gs = [][0]int{{}, {}}
	ga = [2][0]int{{}, {}}
	g2 = [][2][0]int{{{}, {}}}
	ge = [][0]E{{}, {}, {}}
)

func main() {
	s := [][0]int{{}, {}}
	a := [3][0]int{{}, {}, {}}
	pa, pq := &ga, &a
	println(len(gs), len(g2), len(g2[0]), len(ge), len(s), pa != nil, pq != nil, len(a[2]))
	gs[1] = [0]int{}
	printf("%v %v %v %v\n", gs, g2, ge, s)
}
`,
		want: "2 1 2 3 2 true true 0\n[[] []] [[[] []]] [[] [] []] [[] []]\n",
	})
}
