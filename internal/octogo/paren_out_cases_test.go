// Copyright 2026 The OctoGo Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package octogo

// A method called on a parenthesised head whose result travels through an out
// parameter (funcStructRet), `(a.Add(b)).Add(c)` (dom157): emitParenMethod
// wrote it as a value with no out parameter, `V_Add(t3, t5)`, C neither gcc
// nor the target's compiler builds (found/l4-paren-call-outparam). It is a
// statement into a temporary of the frame now, as the chain's own path writes
// `a.Add(b).Add(c)`. mk records the order of its calls.
func init() {
	// A struct of three float64s, 24 bytes, which the target's compiler
	// would return on its heap: geo's `p.Dot((a0.Add(a1.V)).Add(b0.Add(b1.V)))`
	// (edge_crossings.go), in an argument, a package variable, a return, a
	// chain, a literal's element and a comparison.
	emitRunCases = append(emitRunCases, emitRunCase{
		name: "a method on a parenthesised head returning a struct on the backend's heap (dom157)",
		src: `type V struct{ X, Y, Z float64 }

func (a V) Add(b V) V { return V{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }

func (a V) Dot(b V) float64 { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }

type P struct{ V }

var calls int

func mk(k int) V {
	calls = calls*10 + k
	return V{float64(k), float64(2 * k), float64(3 * k)}
}

func run(p, a0, a1, b0, b1 P) float64 {
	return p.Dot((a0.Add(a1.V)).Add(b0.Add(b1.V)))
}

var g = (mk(1).Add(mk(2))).Add(mk(3))

func get() V { return ((mk(4).Add(mk(5)))).Add(mk(6)) }

func main() {
	one := P{V{1, 2, 3}}
	println(int(run(one, one, one, one, one)))
	println(int(g.X), int(g.Y), int(g.Z), calls)
	calls = 0
	v := (mk(1).Add(mk(2))).Add(mk(3)).Add(mk(4))
	w := get()
	println(int(v.X), int(w.Z), calls)
	calls = 0
	ts := [2]V{(mk(7)).Add(mk(8)), mk(9)}
	println(int(ts[0].Y), int(ts[1].X), (mk(1).Add(mk(1))).Add(mk(1)) == V{3, 6, 9}, calls)
}
`,
		want: "56\n6 12 18 123\n10 45 1234456\n30 9 true 789111\n",
	})
	// A struct holding an array, through its out parameter since 2026-09-23:
	// a deferred call's argument on a dereference, an argument, a chain on a
	// variable, a literal's element and a comparison.
	emitRunCases = append(emitRunCases, emitRunCase{
		name: "a method on a parenthesised head returning a struct holding an array (dom157)",
		src: `type A struct {
	N int
	D [3]int
}

func (a A) Add(b A) A { return A{a.N + b.N, [3]int{a.D[0] + b.D[0], a.D[1] + b.D[1], a.D[2] + b.D[2]}} }

func (a A) Sum() int { return a.N + 10*a.D[0] + 100*a.D[1] + 1000*a.D[2] }

var calls int

func mk(k int) A {
	calls = calls*10 + k
	return A{k, [3]int{2 * k, 3 * k, 4 * k}}
}

func show(a A) { println(a.Sum()) }

func run() {
	x := mk(1)
	p := &x
	defer show((*p).Add(mk(2)))
	show((mk(3).Add(mk(4))).Add(mk(5)))
	println((x).Add(mk(6)).Sum(), calls)
	calls = 0
	ts := [2]A{(mk(7)).Add(mk(8)), mk(9)}
	println(ts[0].D[1], ts[1].N, (mk(1).Add(mk(1))).Add(mk(1)) == A{3, [3]int{6, 9, 12}})
}

func main() {
	run()
	println(calls)
}
`,
		want: "51852\n30247 123456\n45 9 true\n12963\n789111\n",
	})
}
