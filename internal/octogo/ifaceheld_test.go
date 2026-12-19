// Copyright 2026 The OctoGo Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package octogo

import (
	"testing"
)

// TestEmitCIfaceHeldLit holds an interface holding a composite literal's
// address, or a local's through an assertion or a conversion, to the rules a
// method keeping its receiver is held to: `var i Reger = &Sym{...}; i.Reg()`,
// `x.(*Sym).Reg()`, `Reger(&l).Reg()` built (rc.6's measurement of the listed
// gaps, SF-B). Main's outermost block outlives every cog.
func TestEmitCIfaceHeldLit(t *testing.T) {
	runcases := []lifetimeCase{
		{
			name: "r-b-decl-reg",
			src: `

func run() {
	var i Reger = &Sym{n: 4}
	i.Reg()
}

func main() {
	run()
	report()
}
`,
			want: "cannot call Reg on i",
		},
		{
			name: "r-b-assign-reg",
			src: `

func run() {
	var i Reger
	i = &Sym{n: 4}
	i.Reg()
}

func main() {
	run()
	report()
}
`,
			want: "cannot call Reg on i",
		},
		{
			name: "r-b-short-conv",
			src: `

func run() {
	i := Reger(&Sym{n: 4})
	i.Reg()
}

func main() {
	run()
	report()
}
`,
			want: "cannot call Reg on i",
		},
		{
			name: "r-b-conv-call",
			src: `

func run() {
	Reger(&Sym{n: 4}).Reg()
}

func main() {
	run()
	report()
}
`,
			want: "cannot call Reg on Reger(&Sym{n: 4})",
		},
		{
			name: "r-b-conv-call-local",
			src: `

func run() {
	var l Sym
	l.n = 4
	Reger(&l).Reg()
}

func main() {
	run()
	report()
}
`,
			want: "cannot call Reg on Reger(&l)",
		},
		{
			name: "r-b-conv-call-defer",
			src: `

func run() {
	defer Reger(&Sym{n: 4}).Reg()
}

func main() {
	run()
	report()
}
`,
			want: "cannot call Reg on Reger(&Sym{n: 4})",
		},
		{
			name: "r-b-defer",
			src: `

func run() {
	var i Reger = &Sym{n: 4}
	defer i.Reg()
}

func main() {
	run()
	report()
}
`,
			want: "cannot call Reg on i",
		},
		{
			name: "r-b-into",
			src: `

func run() {
	var i Intoer = &Sym{n: 4}
	i.Into(&gsym)
}

func main() {
	run()
	report()
}
`,
			want: "cannot call Into (through Intoer) on i",
		},
		{
			name: "r-b-self-val",
			src: `

func run() {
	var i Selfer = &Sym{n: 4}
	gsym = i.Self()
}

func main() {
	run()
	report()
}
`,
			want: "cannot store i.Self()",
		},
		{
			name: "r-b-assert-ptr",
			src: `

func run() {
	var x interface{} = &Sym{n: 4}
	x.(*Sym).Reg()
}

func main() {
	run()
	report()
}
`,
			want: "cannot call Reg on x.(*Sym)",
		},
		{
			name: "r-b-assert-iface",
			src: `

func run() {
	var x interface{} = &Sym{n: 4}
	x.(Reger).Reg()
}

func main() {
	run()
	report()
}
`,
			want: "cannot call Reg on x.(Reger)",
		},
		{
			name: "r-b-assert-val",
			src: `

func run() {
	var x interface{} = &Sym{n: 4}
	gsym = x.(*Sym)
}

func main() {
	run()
	report()
}
`,
			want: "cannot store local x",
		},
		{
			name: "r-b-assert-local",
			src: `

func run() {
	var l Sym
	l.n = 4
	var x interface{} = &l
	x.(*Sym).Reg()
}

func main() {
	run()
	report()
}
`,
			want: "cannot call Reg on l",
		},
		{
			name: "r-b-assert-iface-local",
			src: `

func run() {
	var l Sym
	l.n = 4
	var x interface{} = &l
	x.(Reger).Reg()
}

func main() {
	run()
	report()
}
`,
			want: "cannot call Reg on l",
		},
		{
			name: "r-b-assert-bind",
			src: `

func run() {
	var x interface{} = &Sym{n: 4}
	p := x.(*Sym)
	p.Reg()
}

func main() {
	run()
	report()
}
`,
			want: "cannot call Reg on p",
		},
		{
			name: "r-b-assert-into",
			src: `

func run() {
	var x interface{} = &Sym{n: 4}
	x.(Intoer).Into(&gsym)
}

func main() {
	run()
	report()
}
`,
			want: "cannot call Into (through Intoer) on x.(Intoer)",
		},
		{
			name: "r-b-assert-of-field",
			src: `

func run() {
	h := ha{a: &Sym{n: 4}}
	h.a.(*Sym).Reg()
}

func main() {
	run()
	report()
}
`,
			want: "cannot call Reg on h.a.(*Sym)",
		},
		{
			name: "r-b-field",
			src: `

func run() {
	h := hold{r: &Sym{n: 4}}
	h.r.Reg()
}

func main() {
	run()
	report()
}
`,
			want: "cannot call Reg on h",
		},
		{
			name: "r-b-slice",
			src: `

func run() {
	rs := []Reger{&Sym{n: 4}}
	rs[0].Reg()
}

func main() {
	run()
	report()
}
`,
			want: "cannot call Reg on rs",
		},
		{
			name: "r-b-arr",
			src: `

func run() {
	rs := [1]Reger{&Sym{n: 4}}
	rs[0].Reg()
}

func main() {
	run()
	report()
}
`,
			want: "cannot call Reg on rs",
		},
		{
			name: "r-b-iface-iface",
			src: `

func run() {
	var x interface{} = &Sym{n: 4}
	var r Reger = x.(Reger)
	r.Reg()
}

func main() {
	run()
	report()
}
`,
			want: "cannot call Reg on r",
		},
		{
			name: "v-b-pkg",
			src: `

func run() {
	var i Reger = &gs
	i.Reg()
}

func main() {
	run()
	report()
}
`,
			want: "",
		},
		{
			name: "v-b-get",
			src: `

func run() {
	var i Getter = &Sym{n: 4}
	println(i.Get())
}

func main() {
	run()
	report()
}
`,
			want: "",
		},
		{
			name: "v-b-assert-get",
			src: `

func run() {
	var x interface{} = &Sym{n: 4}
	println(x.(*Sym).Get())
}

func main() {
	run()
	report()
}
`,
			want: "",
		},
		{
			name: "v-b-assert-iface-get",
			src: `

func run() {
	var x interface{} = &Sym{n: 4}
	println(x.(Getter).Get())
}

func main() {
	run()
	report()
}
`,
			want: "",
		},
		{
			name: "v-b-conv-get",
			src: `

func run() {
	println(Getter(&Sym{n: 4}).Get())
}

func main() {
	run()
	report()
}
`,
			want: "",
		},
		{
			name: "v-b-conv-pkg-reg",
			src: `

func run() {
	Reger(&gs).Reg()
}

func main() {
	run()
	report()
}
`,
			want: "",
		},
		{
			name: "v-b-assert-pkg",
			src: `

func run() {
	var x interface{} = &gs
	x.(*Sym).Reg()
}

func main() {
	run()
	report()
}
`,
			want: "",
		},
		{
			name: "v-b-assert-iface-pkg",
			src: `

func run() {
	var x interface{} = &gs
	x.(Reger).Reg()
}

func main() {
	run()
	report()
}
`,
			want: "",
		},
		{
			name: "v-b-field-pkg",
			src: `

func run() {
	h := hold{r: &gs}
	h.r.Reg()
}

func main() {
	run()
	report()
}
`,
			want: "",
		},
		{
			name: "v-b-self-local",
			src: `

func run() {
	var i Selfer = &Sym{n: 4}
	p := i.Self()
	println(p.n)
}

func main() {
	run()
	report()
}
`,
			want: "",
		},
		{
			name: "m-b-decl-reg",
			src: `

func main() {
	var i Reger = &Sym{n: 4}
	i.Reg()
	report()
}
`,
			want: "",
		},
		{
			name: "m-b-assert-ptr",
			src: `

func main() {
	var x interface{} = &Sym{n: 4}
	x.(*Sym).Reg()
	report()
}
`,
			want: "",
		},
		{
			name: "m-b-assert-iface",
			src: `

func main() {
	var x interface{} = &Sym{n: 4}
	x.(Reger).Reg()
	report()
}
`,
			want: "",
		},
		{
			name: "m-b-conv-call",
			src: `

func main() {
	Reger(&Sym{n: 4}).Reg()
	report()
}
`,
			want: "",
		},
		{
			name: "m-b-field",
			src: `

func main() {
	h := hold{r: &Sym{n: 4}}
	h.r.Reg()
	report()
}
`,
			want: "",
		},
		{
			name: "m-b-into",
			src: `

func main() {
	var i Intoer = &Sym{n: 4}
	i.Into(&gsym)
	report()
}
`,
			want: "",
		},
		{
			name: "m-b-assert-bind",
			src: `

func main() {
	var x interface{} = &Sym{n: 4}
	p := x.(*Sym)
	p.Reg()
	report()
}
`,
			want: "",
		},
	}
	runLifetimeCases(t, lifetimeRowDecls, runcases)
}
