// Copyright 2026 The OctoGo Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package octogo

import (
	"testing"
)

// TestEmitCStarChain holds a value read through a star over an operand that is
// no name -- `(*o.in).ex`, `*o.in`, `&(*o.in)`, `(*o.c).Buf()` -- to what the
// operand reaches, as the shorthand `o.in.ex` is read through o; each kept a
// local array's view or a literal past the frame (rc.6's measurement of the
// listed gaps, SF-E). Main's outermost block outlives every cog.
func TestEmitCStarChain(t *testing.T) {
	runcases := []lifetimeCase{
		{
			name: "r-e-star-chain-self",
			src: `

func run() {
	o := O{c: &Code{n: 3}}
	gc = (*o.c).Self()
}

func main() {
	run()
	report()
}
`,
			want: "cannot store o.c",
		},
		{
			name: "r-e-star-elem-method",
			src: `

func run() {
	ws := []*W{&W{ex: []byte{1, 2}}}
	gex = (*ws[0]).Ex()
}

func main() {
	run()
	report()
}
`,
			want: "cannot store (*ws[0]).Ex()",
		},
		{
			name: "v-e-star-pkg-method",
			src: `

func run() {
	o := O{in: &gw}
	gex = (*o.in).Ex()
}

func main() {
	run()
	report()
}
`,
			want: "",
		},
		{
			name: "r-e-star-field",
			src: `

func run() {
	var a [4]byte
	a[1] = 42
	o := &O{in: &W{ex: a[:]}}
	gex = (*o.in).ex
}

func main() {
	run()
	report()
}
`,
			want: "cannot store (*o.in).ex",
		},
		{
			name: "r-e-star-whole",
			src: `

func run() {
	var a [4]byte
	a[1] = 42
	o := &O{in: &W{ex: a[:]}}
	gw = *o.in
}

func main() {
	run()
	report()
}
`,
			want: "cannot store *o.in",
		},
		{
			name: "r-e-local-o",
			src: `

func run() {
	var a [4]byte
	a[1] = 42
	o := O{in: &W{ex: a[:]}}
	gex = (*o.in).ex
}

func main() {
	run()
	report()
}
`,
			want: "cannot store (*o.in).ex",
		},
		{
			name: "r-e-local-w",
			src: `

func run() {
	var a [4]byte
	a[1] = 42
	w := W{ex: a[:]}
	o := &O{in: &w}
	gex = (*o.in).ex
}

func main() {
	run()
	report()
}
`,
			want: "cannot store (*o.in).ex",
		},
		{
			name: "r-e-star-star",
			src: `

func run() {
	var a [4]byte
	a[1] = 42
	o := &O{in: &W{ex: a[:]}}
	gex = (*(*o).in).ex
}

func main() {
	run()
	report()
}
`,
			want: "cannot store (*(*o).in).ex",
		},
		{
			name: "r-e-three",
			src: `

func run() {
	var a [4]byte
	a[1] = 42
	oo := &OO{o: &O{in: &W{ex: a[:]}}}
	gex = (*(*(*oo).o).in).ex
}

func main() {
	run()
	report()
}
`,
			want: "cannot store (*(*(*oo).o).in).ex",
		},
		{
			name: "r-e-mixed",
			src: `

func run() {
	var a [4]byte
	a[1] = 42
	oo := &OO{o: &O{in: &W{ex: a[:]}}}
	gex = (*oo.o.in).ex
}

func main() {
	run()
	report()
}
`,
			want: "cannot store (*oo.o.in).ex",
		},
		{
			name: "r-e-elem",
			src: `

func run() {
	var a [4]byte
	a[1] = 42
	ws := []*W{&W{ex: a[:]}}
	gex = (*ws[0]).ex
}

func main() {
	run()
	report()
}
`,
			want: "cannot store (*ws[0]).ex",
		},
		{
			name: "r-e-arr-elem",
			src: `

func run() {
	var a [4]byte
	a[1] = 42
	ws := [1]*W{&W{ex: a[:]}}
	gex = (*ws[0]).ex
}

func main() {
	run()
	report()
}
`,
			want: "cannot store (*ws[0]).ex",
		},
		{
			name: "r-e-arg",
			src: `

func run() {
	var a [4]byte
	a[1] = 42
	o := &O{in: &W{ex: a[:]}}
	keepB((*o.in).ex)
}

func main() {
	run()
	report()
}
`,
			want: "cannot pass (*o.in).ex",
		},
		{
			name: "r-e-ret",
			src: `
func mk() []byte {
	var a [4]byte
	a[1] = 42
	o := &O{in: &W{ex: a[:]}}
	return (*o.in).ex
}

func run() {
	gex = mk()
}

func main() {
	run()
	report()
}
`,
			want: "cannot return (*o.in).ex",
		},
		{
			name: "r-e-reslice",
			src: `

func run() {
	var a [4]byte
	a[1] = 42
	o := &O{in: &W{ex: a[:]}}
	gex = (*o.in).ex[1:]
}

func main() {
	run()
	report()
}
`,
			want: "cannot store (*o.in).ex[1:]",
		},
		{
			name: "r-e-addr-elem",
			src: `

func run() {
	var a [4]byte
	a[1] = 42
	o := &O{in: &W{ex: a[:]}}
	gbp = &(*o.in).ex[1]
}

func main() {
	run()
	report()
}
`,
			want: "cannot store &(*o.in).ex[1]",
		},
		{
			name: "r-e-method",
			src: `

func run() {
	var a [4]byte
	a[1] = 42
	o := &O{in: &W{ex: a[:]}}
	gex = (*o.in).Ex()
}

func main() {
	run()
	report()
}
`,
			want: "cannot store (*o.in).Ex()",
		},
		{
			name: "r-e-method-keep",
			src: `

func run() {
	var a [4]byte
	a[1] = 42
	o := &O{in: &W{ex: a[:]}}
	(*o.in).Keep()
}

func main() {
	run()
	report()
}
`,
			want: "cannot call Keep on a temporary of this function",
		},
		{
			name: "r-e-arr-ptr",
			src: `

func run() {
	var a [4]byte
	a[1] = 42
	x := A{p: &a}
	gex = (*x.p)[:]
}

func main() {
	run()
	report()
}
`,
			want: "cannot store (*x.p)[:]",
		},
		{
			name: "r-e-arr-ptr-elem",
			src: `

func run() {
	var a [4]byte
	a[1] = 42
	x := A{p: &a}
	gbp = &(*x.p)[1]
}

func main() {
	run()
	report()
}
`,
			want: "cannot store &(*x.p)[1]",
		},
		{
			name: "r-e-whole-addr",
			src: `

func run() {
	var a [4]byte
	a[1] = 42
	o := &O{in: &W{ex: a[:]}}
	gwp = &(*o.in)
}

func main() {
	run()
	report()
}
`,
			want: "cannot store o.in",
		},
		{
			name: "r-e-iface",
			src: `

func run() {
	var a [4]byte
	a[1] = 42
	o := &O{in: &W{ex: a[:]}}
	var x Exer = &(*o.in)
	gex = x.Ex()
}

func main() {
	run()
	report()
}
`,
			want: "cannot store x.Ex()",
		},
		{
			name: "v-e-pkg",
			src: `

func run() {
	o := O{in: &gw}
	gex = (*o.in).ex
}

func main() {
	run()
	report()
}
`,
			want: "",
		},
		{
			name: "v-e-pkg-whole",
			src: `

func run() {
	o := O{in: &gw}
	gw = *o.in
}

func main() {
	run()
	report()
}
`,
			want: "",
		},
		{
			name: "v-e-param",
			src: `

func run() {
	gex = exOf(&go1)
}

func main() {
	run()
	report()
}
`,
			want: "",
		},
		{
			name: "v-e-int",
			src: `

func run() {
	o := &O{in: &W{w: &pkg}}
	println(*(*o.in).w)
}

func main() {
	run()
	report()
}
`,
			want: "",
		},
		{
			name: "v-e-local-use",
			src: `

func run() {
	var a [4]byte
	a[1] = 42
	o := &O{in: &W{ex: a[:]}}
	x := (*o.in).ex
	println(x[1])
}

func main() {
	run()
	report()
}
`,
			want: "",
		},
		{
			name: "v-e-shorthand-pkg",
			src: `

func run() {
	o := O{in: &gw}
	gex = o.in.ex
}

func main() {
	run()
	report()
}
`,
			want: "",
		},
		{
			name: "v-e-len",
			src: `

func run() {
	var a [4]byte
	a[1] = 42
	o := &O{in: &W{ex: a[:]}}
	println(len((*o.in).ex), (*o.in).ex[1])
}

func main() {
	run()
	report()
}
`,
			want: "",
		},
		{
			name: "m-e-method",
			src: `

func main() {
	var a [4]byte
	a[1] = 42
	o := &O{in: &W{ex: a[:]}}
	gex = (*o.in).Ex()
	report()
}
`,
			want: "",
		},
		{
			name: "m-e-whole-addr",
			src: `

func main() {
	var a [4]byte
	a[1] = 42
	o := &O{in: &W{ex: a[:]}}
	gwp = &(*o.in)
	report()
}
`,
			want: "",
		},
		{
			name: "m-e-star-field",
			src: `

func main() {
	var a [4]byte
	a[1] = 42
	o := &O{in: &W{ex: a[:]}}
	gex = (*o.in).ex
	report()
}
`,
			want: "",
		},
		{
			name: "m-e-star-whole",
			src: `

func main() {
	var a [4]byte
	a[1] = 42
	o := &O{in: &W{ex: a[:]}}
	gw = *o.in
	report()
}
`,
			want: "",
		},
		{
			name: "m-e-arr-ptr",
			src: `

func main() {
	var a [4]byte
	a[1] = 42
	x := A{p: &a}
	gex = (*x.p)[:]
	report()
}
`,
			want: "",
		},
		{
			name: "r-g-star",
			src: `

func run() {
	o := O{c: &Code{n: 3}}
	keep = (*o.c).Buf()
}

func main() {
	run()
	report()
}
`,
			want: "cannot store o.c",
		},
	}
	runLifetimeCases(t, lifetimeRowDecls, runcases)
}

// starCallDecls are the declarations of TestEmitCStarCall's cases.
const starCallDecls = `type N struct {
	next *N
	v    int
	b    []byte
}

func second(p *N) *N { return p.next.next }

type Q struct {
	b []byte
	n int
}

func (q Q) vone() []byte { return q.b }

func (q Q) vtwo() ([]byte, int) { return q.b, len(q.b) }

var (
	garr = [4]byte{11, 22, 33, 44}
	gs   []byte
	gc2  N
	keep *N
)
`

// TestEmitCStarCall holds a value read through a star over a call to what the
// call's summary says it reaches, `*second(&x)` as `p := second(&x); *p`: a
// view of a local array two pointers past x kept past the frame (rc.6's SF-E,
// found beside gaps6's N11-copy-value). And a struct literal's address called
// on is the literal's to the rules, which read what its elements reach: the
// first SF-E fix refused `(&Q{b: garr[:]}).vone()`, package storage
// (sweeps/lit-heads).
func TestEmitCStarCall(t *testing.T) {
	runLifetimeCases(t, starCallDecls, []lifetimeCase{
		{
			name: "a call's result read through a star, a view of a local array",
			src: `
func run() {
	var arr [4]byte
	y := N{v: 7, b: arr[:]}
	m := N{next: &y}
	x := N{next: &m}
	v := *second(&x)
	gc2 = v
	keep = &gc2
}

func main() {
	run()
	println(keep.v, len(gs))
}
`,
			want: "cannot store local v",
		},
		{
			name: "a literal's address called on, package storage returned",
			src: `
func g() []byte { return (&Q{b: garr[:]}).vone() }

func main() {
	b := g()
	println(len(b), b[0], keep == nil, gc2.v)
}
`,
		},
		{
			name: "a literal's address called on, package storage stored",
			src: `
func run() { gs, _ = (&Q{b: garr[:]}).vtwo() }

func main() {
	run()
	println(len(gs), keep == nil, gc2.v)
}
`,
		},
		{
			name: "a literal's address called on, a local array's view returned",
			src: `
func g() []byte {
	var arr [4]byte
	return (&Q{b: arr[:]}).vone()
}

func main() {
	b := g()
	println(len(b), len(gs), keep == nil, gc2.v)
}
`,
			want: "cannot return (&Q{b: arr[:]}).vone()",
		},
	})
}
