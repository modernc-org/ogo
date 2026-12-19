// Copyright 2026 The OctoGo Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package octogo

import (
	"testing"
)

// TestEmitCLitSelfChain holds a chain of methods handing back their receiver,
// on a composite literal's or a local's address, to what the first is handed:
// `(&Sym{...}).Self().Self()` and `(&l).Self().Self().Reg()` kept it past the
// frame where one call was refused (rc.6's measurement of the listed gaps,
// SF-C). Main's outermost block outlives every cog.
func TestEmitCLitSelfChain(t *testing.T) {
	runcases := []lifetimeCase{
		{
			name: "r-c-ss-store",
			src: `

func run() {
	gsym = (&Sym{n: 4}).Self().Self()
}

func main() {
	run()
	report()
}
`,
			want: "cannot store the address of a composite literal",
		},
		{
			name: "r-c-sss-store",
			src: `

func run() {
	gsym = (&Sym{n: 4}).Self().Self().Self()
}

func main() {
	run()
	report()
}
`,
			want: "cannot store the address of a composite literal",
		},
		{
			name: "r-c-s-reg",
			src: `

func run() {
	(&Sym{n: 4}).Self().Reg()
}

func main() {
	run()
	report()
}
`,
			want: "cannot call Reg on ((&Sym{n: 4}).Self())",
		},
		{
			name: "r-c-ss-reg",
			src: `

func run() {
	(&Sym{n: 4}).Self().Self().Reg()
}

func main() {
	run()
	report()
}
`,
			want: "cannot call Reg on ((&Sym{n: 4}).Self().Self())",
		},
		{
			name: "r-c-s-into",
			src: `

func run() {
	(&Sym{n: 4}).Self().Into(&gsym)
}

func main() {
	run()
	report()
}
`,
			want: "cannot call Into on ((&Sym{n: 4}).Self())",
		},
		{
			name: "r-c-ss-arg",
			src: `

func run() {
	keepS((&Sym{n: 4}).Self().Self())
}

func main() {
	run()
	report()
}
`,
			want: "cannot pass the address of a composite literal",
		},
		{
			name: "r-c-ss-ret",
			src: `
func mk() *Sym { return (&Sym{n: 4}).Self().Self() }

func run() {
	gsym = mk()
}

func main() {
	run()
	report()
}
`,
			want: "cannot return the address of a composite literal",
		},
		{
			name: "r-c-s-defer-reg",
			src: `

func run() {
	defer (&Sym{n: 4}).Self().Reg()
}

func main() {
	run()
	report()
}
`,
			want: "cannot call Reg on ((&Sym{n: 4}).Self())",
		},
		{
			name: "r-c-local-ss",
			src: `

func run() {
	var l Sym
	l.n = 4
	gsym = (&l).Self().Self()
}

func main() {
	run()
	report()
}
`,
			want: "cannot store the address of local variable l in package variable gsym",
		},
		{
			name: "r-c-paren",
			src: `

func run() {
	gsym = ((&Sym{n: 4}).Self()).Self()
}

func main() {
	run()
	report()
}
`,
			want: "cannot store the address of a composite literal",
		},
		{
			name: "r-c-ss-iface",
			src: `

func run() {
	gi = (&Sym{n: 4}).Self().Self()
}

func main() {
	run()
	report()
}
`,
			want: "cannot store the address of a composite literal",
		},
		{
			name: "r-c-code-buf",
			src: `

func run() {
	keep = (&Code{n: 3}).Self().Buf()
}

func main() {
	run()
	report()
}
`,
			want: "cannot store the address of a composite literal",
		},
		{
			name: "r-c-code-ss-buf",
			src: `

func run() {
	keep = (&Code{n: 3}).Self().Self().Buf()
}

func main() {
	run()
	report()
}
`,
			want: "cannot store the address of a composite literal",
		},
		{
			name: "r-c-local-s",
			src: `

func run() {
	var l Sym
	l.n = 4
	gsym = (&l).Self()
}

func main() {
	run()
	report()
}
`,
			want: "cannot store the address of local variable l in package variable gsym",
		},
		{
			name: "r-c-local-val-ss",
			src: `

func run() {
	var l Sym
	l.n = 4
	gsym = l.Self().Self()
}

func main() {
	run()
	report()
}
`,
			want: "cannot store the address of local variable l in package variable gsym",
		},
		{
			name: "r-c-ptr-local-ss",
			src: `

func run() {
	var l Sym
	l.n = 4
	p := &l
	gsym = p.Self().Self()
}

func main() {
	run()
	report()
}
`,
			want: "cannot store p.Self()",
		},
		{
			name: "r-c-lit-ptr-ss",
			src: `

func run() {
	p := &Sym{n: 4}
	gsym = p.Self().Self()
}

func main() {
	run()
	report()
}
`,
			want: "cannot store p.Self()",
		},
		{
			name: "r-c-paren-whole",
			src: `

func run() {
	gsym = ((&Sym{n: 4}).Self())
}

func main() {
	run()
	report()
}
`,
			want: "cannot store the address of a composite literal",
		},
		{
			name: "r-c-local-ss-reg",
			src: `

func run() {
	var l Sym
	l.n = 4
	(&l).Self().Self().Reg()
}

func main() {
	run()
	report()
}
`,
			want: "cannot call Reg on (&l).Self().Self()",
		},
		{
			name: "r-c-local-val-ss-reg",
			src: `

func run() {
	var l Sym
	l.n = 4
	l.Self().Self().Reg()
}

func main() {
	run()
	report()
}
`,
			want: "cannot call Reg on l.Self().Self()",
		},
		{
			name: "r-c-lit-ptr-ss-reg",
			src: `

func run() {
	p := &Sym{n: 4}
	p.Self().Self().Reg()
}

func main() {
	run()
	report()
}
`,
			want: "cannot call Reg on p.Self().Self()",
		},
		{
			name: "r-c-paren-reg",
			src: `

func run() {
	((&Sym{n: 4}).Self()).Reg()
}

func main() {
	run()
	report()
}
`,
			want: "cannot call Reg on ((&Sym{n: 4}).Self())",
		},
		{
			name: "v-c-local-get",
			src: `

func run() {
	var l Sym
	l.n = 4
	println((&l).Self().Self().Get(), l.Self().Self().Get())
}

func main() {
	run()
	report()
}
`,
			want: "",
		},
		{
			name: "v-c-get",
			src: `

func run() {
	println((&Sym{n: 4}).Self().Self().Get())
}

func main() {
	run()
	report()
}
`,
			want: "",
		},
		{
			name: "v-c-pkg",
			src: `

func run() {
	gsym = (&gs).Self().Self()
}

func main() {
	run()
	report()
}
`,
			want: "",
		},
		{
			name: "v-c-local-use",
			src: `

func run() {
	x := (&Sym{n: 4}).Self().Self()
	println(x.Get())
}

func main() {
	run()
	report()
}
`,
			want: "",
		},
		{
			name: "v-c-code-n",
			src: `

func run() {
	println((&Code{n: 3}).Self().Self().N())
}

func main() {
	run()
	report()
}
`,
			want: "",
		},
		{
			name: "m-c-local-ss",
			src: `

func main() {
	var l Sym
	l.n = 4
	gsym = (&l).Self().Self()
	report()
}
`,
			want: "",
		},
		{
			name: "m-c-paren",
			src: `

func main() {
	gsym = ((&Sym{n: 4}).Self()).Self()
	report()
}
`,
			want: "",
		},
		{
			name: "m-c-ss-store",
			src: `

func main() {
	gsym = (&Sym{n: 4}).Self().Self()
	report()
}
`,
			want: "",
		},
		{
			name: "m-c-s-reg",
			src: `

func main() {
	(&Sym{n: 4}).Self().Reg()
	report()
}
`,
			want: "",
		},
	}
	runLifetimeCases(t, lifetimeRowDecls, runcases)
}
