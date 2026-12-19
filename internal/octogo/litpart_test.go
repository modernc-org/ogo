// Copyright 2026 The OctoGo Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package octogo

import (
	"bytes"
	"strings"
	"testing"
	"testing/fstest"
)

// lifetimeCase is a program and the words EmitC refuses it with, "" for a
// program it must build.
type lifetimeCase struct {
	name string
	src  string
	want string
}

// runLifetimeCases builds each case, its source after decls, and asks EmitC,
// checked, for its C: a case with a want must be refused in those words, any
// other built.
func runLifetimeCases(t *testing.T, decls string, cases []lifetimeCase) {
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			fsys := fstest.MapFS{"main.ogo": &fstest.MapFile{Data: []byte(decls + test.src)}}
			pkg, err := Build(-1, []string{"main.ogo"}, fsys)
			if err != nil {
				t.Fatalf("Build: %v", err)
			}
			var buf bytes.Buffer
			err = EmitC(pkg, &buf, Checked())
			switch {
			case test.want == "":
				if err != nil {
					t.Errorf("EmitC: unexpected refusal: %v", err)
				}
			case err == nil:
				t.Errorf("EmitC: accepted; want %q", test.want)
			case !strings.Contains(err.Error(), test.want):
				t.Errorf("EmitC error %q does not mention %q", err, test.want)
			}
		})
	}
}

// litPartDecls are TestEmitCLitPartRecv's declarations, every case's source
// following them.
const litPartDecls = `type Sym struct{ s string }

type H struct {
	k int
	y Sym
	n int
	a [2]int
}

type HH struct{ h H }

type E struct{ H }

var (
	gsym *Sym
	gp   *int
	gH   = H{n: 9}
)

func (s *Sym) Reg() { gsym = s }

func (s *Sym) Self() *Sym { return s }

func (s *Sym) Get() string { return s.s }

func (s *Sym) Set(v string) { s.s = v }

func (s *Sym) Into(p **Sym) { *p = s }

func (s *Sym) Via() { keep(s) }

func keep(s *Sym) { gsym = s }

func use(p *int) int { return *p + 1 }
`

// lifetimeRowDecls are the declarations of rc.6's lifetime rows of SF-B, SF-C,
// SF-E and SF-G, every case's source following them: clobber overwrites the
// stack a dead frame held, and report prints what the package variables reach.
const lifetimeRowDecls = `type Sym struct{ n int }

type Code struct {
	n   int
	buf [4]byte
}

type W struct {
	ex []byte
	w  *int
}

type O struct {
	in *W
	c  *Code
}

type OO struct{ o *O }

type A struct{ p *[4]byte }

type Reger interface{ Reg() }

type Getter interface{ Get() int }

type Selfer interface{ Self() *Sym }

type Intoer interface{ Into(p **Sym) }

type Exer interface{ Ex() []byte }

type hold struct{ r Reger }

type ha struct{ a interface{} }

var (
	gsym *Sym
	gs   Sym
	gc   *Code
	gwp  *W
	gbp  *byte
	gcode = Code{n: 7}
	gw   W
	gex  []byte
	keep []byte
	gi   Reger
	pkg  = 5
	go1  = O{in: &gw}
)

func (s *Sym) Reg()          { gsym = s }
func (s *Sym) Get() int      { return s.n }
func (s *Sym) Self() *Sym    { return s }
func (s *Sym) Into(p **Sym)  { *p = s }
func (c *Code) Buf() []byte  { return c.buf[:] }
func (c *Code) Self() *Code  { return c }
func (c *Code) N() int       { return c.n }
func (z *W) Ex() []byte      { return z.ex }
func (z *W) Keep()           { gwp = z }
func keepS(s *Sym)           { gsym = s }
func keepB(b []byte)         { gex = b }
func exOf(o *O) []byte       { return (*o.in).ex }

func clobber() int {
	var b [64]int
	for i := range b {
		b[i] = 1000 + i
	}
	s := 0
	for i := range b {
		s += b[i]
	}
	return s
}

func report() {
	if gsym != nil {
		println("gsym", gsym.n)
	}
	if gc != nil {
		println("gc", gc.n, gc.buf[1])
	}
	if gwp != nil {
		println("gwp", len(gwp.ex))
	}
	if gbp != nil {
		println("gbp", *gbp)
	}
	if len(keep) > 1 {
		println("keep", keep[1])
	}
	if len(gex) > 1 {
		println("gex", gex[1])
	}
	if len(gw.ex) > 1 {
		println("gw", gw.ex[1])
	}
	println(gs.n, gcode.n, gi == nil, pkg, go1.in == nil)
}
`

// TestEmitCLitPartRecv holds a part of a composite literal a local pointer
// holds -- a field, an element, through a star -- to the lifetime rules a
// local's part is held to: a method keeping its receiver, a store of its
// address, a method handing it back. Each was asked of the bare pointer alone
// and built, the literal kept past the frame (rc.6's measurement of the listed
// gaps, SF-A). Main's outermost block outlives every cog.
func TestEmitCLitPartRecv(t *testing.T) {
	runcases := []lifetimeCase{
		{
			name: "field of a literal held",
			src: `

func run() {
	h := &H{y: Sym{s: "kept"}}
	h.y.Reg()
}

func main() {
	run()
	println(gsym == nil, gp == nil, gH.n)
}
`,
			want: "cannot call Reg on h.y",
		},
		{
			name: "field set after",
			src: `

func run() {
	h := &H{}
	h.y.s = "kept"
	h.y.Reg()
}

func main() {
	run()
	println(gsym == nil, gp == nil, gH.n)
}
`,
			want: "cannot call Reg on h.y",
		},
		{
			name: "field address stored",
			src: `

func run() {
	h := &H{y: Sym{s: "kept"}}
	gsym = &h.y
}

func main() {
	run()
	println(gsym == nil, gp == nil, gH.n)
}
`,
			want: "cannot store &h.y",
		},
		{
			name: "field address called",
			src: `

func run() {
	h := &H{y: Sym{s: "kept"}}
	(&h.y).Reg()
}

func main() {
	run()
	println(gsym == nil, gp == nil, gH.n)
}
`,
			want: "cannot call Reg on h.y",
		},
		{
			name: "field address passed",
			src: `

func run() {
	h := &H{y: Sym{s: "kept"}}
	keep(&h.y)
}

func main() {
	run()
	println(gsym == nil, gp == nil, gH.n)
}
`,
			want: "cannot pass &h.y",
		},
		{
			name: "field into",
			src: `

func run() {
	h := &H{y: Sym{s: "kept"}}
	h.y.Into(&gsym)
}

func main() {
	run()
	println(gsym == nil, gp == nil, gH.n)
}
`,
			want: "cannot call Into on h.y",
		},
		{
			name: "field via",
			src: `

func run() {
	h := &H{y: Sym{s: "kept"}}
	h.y.Via()
}

func main() {
	run()
	println(gsym == nil, gp == nil, gH.n)
}
`,
			want: "cannot call Via on h.y",
		},
		{
			name: "field self",
			src: `

func run() {
	h := &H{y: Sym{s: "kept"}}
	gsym = h.y.Self()
}

func main() {
	run()
	println(gsym == nil, gp == nil, gH.n)
}
`,
			want: "cannot store local h",
		},
		{
			name: "field through a star",
			src: `

func run() {
	h := &H{y: Sym{s: "kept"}}
	(*h).y.Reg()
}

func main() {
	run()
	println(gsym == nil, gp == nil, gH.n)
}
`,
			want: "cannot call Reg on h",
		},
		{
			name: "two levels",
			src: `

func run() {
	hh := &HH{h: H{y: Sym{s: "kept"}}}
	hh.h.y.Reg()
}

func main() {
	run()
	println(gsym == nil, gp == nil, gH.n)
}
`,
			want: "cannot call Reg on hh.h.y",
		},
		{
			name: "declared by var",
			src: `

func run() {
	var h = &H{y: Sym{s: "kept"}}
	h.y.Reg()
}

func main() {
	run()
	println(gsym == nil, gp == nil, gH.n)
}
`,
			want: "cannot call Reg on h.y",
		},
		{
			name: "promoted field",
			src: `

func run() {
	e := &E{H: H{y: Sym{s: "kept"}}}
	e.y.Reg()
}

func main() {
	run()
	println(gsym == nil, gp == nil, gH.n)
}
`,
			want: "cannot call Reg on e.y",
		},
		{
			name: "array element",
			src: `

func run() {
	a := &[1]Sym{{s: "kept"}}
	a[0].Reg()
}

func main() {
	run()
	println(gsym == nil, gp == nil, gH.n)
}
`,
			want: "cannot call Reg on a[0]",
		},
		{
			name: "array element self",
			src: `

func run() {
	a := &[1]Sym{{s: "kept"}}
	gsym = a[0].Self()
}

func main() {
	run()
	println(gsym == nil, gp == nil, gH.n)
}
`,
			want: "cannot store local a",
		},
		{
			name: "array through a star",
			src: `

func run() {
	a := &[1]Sym{{s: "kept"}}
	(*a)[0].Reg()
}

func main() {
	run()
	println(gsym == nil, gp == nil, gH.n)
}
`,
			want: "cannot call Reg on a",
		},
		{
			name: "array through a star self",
			src: `

func run() {
	a := &[1]Sym{{s: "kept"}}
	gsym = (*a)[0].Self()
}

func main() {
	run()
	println(gsym == nil, gp == nil, gH.n)
}
`,
			want: "cannot store (*a)[0].Self()",
		},
		{
			name: "slice through a star",
			src: `

func run() {
	s := &[]Sym{{s: "kept"}}
	(*s)[0].Reg()
}

func main() {
	run()
	println(gsym == nil, gp == nil, gH.n)
}
`,
			want: "cannot call Reg on *s",
		},
		{
			name: "slice through a star self",
			src: `

func run() {
	s := &[]Sym{{s: "kept"}}
	gsym = (*s)[0].Self()
}

func main() {
	run()
	println(gsym == nil, gp == nil, gH.n)
}
`,
			want: "cannot store (*s)[0].Self()",
		},
		{
			name: "slice through a star address",
			src: `

func run() {
	s := &[]Sym{{s: "kept"}}
	gsym = &(*s)[0]
}

func main() {
	run()
	println(gsym == nil, gp == nil, gH.n)
}
`,
			want: "cannot store &(*s)[0]",
		},
		{
			name: "slice copied out",
			src: `

func run() {
	p := &[]Sym{{s: "kept"}}
	t := *p
	t[0].Reg()
}

func main() {
	run()
	println(gsym == nil, gp == nil, gH.n)
}
`,
			want: "cannot call Reg on t",
		},
		{
			name: "literal pointer self",
			src: `

func run() {
	h := &Sym{s: "kept"}
	gsym = h.Self()
}

func main() {
	run()
	println(gsym == nil, gp == nil, gH.n)
}
`,
			want: "cannot store h.Self()",
		},
		{
			name: "ok field address used",
			src: `

func run() {
	h := &H{n: 4}
	p := &h.n
	*p = 5
	println(h.n, use(&h.n))
}

func main() {
	run()
	println(gsym == nil, gp == nil, gH.n)
}
`,
			want: "",
		},
		{
			name: "ok element address used",
			src: `

func run() {
	h := &H{a: [2]int{1, 2}}
	q := &h.a[1]
	*q = 7
	println(h.a[1], use(q))
}

func main() {
	run()
	println(gsym == nil, gp == nil, gH.n)
}
`,
			want: "",
		},
		{
			name: "ok get",
			src: `

func run() {
	h := &H{y: Sym{s: "x"}}
	println(h.y.Get())
}

func main() {
	run()
	println(gsym == nil, gp == nil, gH.n)
}
`,
			want: "",
		},
		{
			name: "ok set",
			src: `

func run() {
	h := &H{y: Sym{s: "x"}}
	h.y.Set("z")
	println(h.y.s)
}

func main() {
	run()
	println(gsym == nil, gp == nil, gH.n)
}
`,
			want: "",
		},
		{
			name: "ok self kept local",
			src: `

func run() {
	h := &H{y: Sym{s: "x"}}
	x := h.y.Self()
	println(x.s)
}

func main() {
	run()
	println(gsym == nil, gp == nil, gH.n)
}
`,
			want: "",
		},
		{
			name: "ok slice get",
			src: `

func run() {
	s := &[]Sym{{s: "q"}}
	println((*s)[0].Get(), len(*s))
}

func main() {
	run()
	println(gsym == nil, gp == nil, gH.n)
}
`,
			want: "",
		},
		{
			name: "ok package variable",
			src: `

func run() {
	h := &gH
	gp = &h.n
	h.y.Reg()
	println(*gp)
}

func main() {
	run()
	println(gsym == nil, gp == nil, gH.n)
}
`,
			want: "",
		},
		{
			name: "ok two levels get",
			src: `

func run() {
	hh := &HH{h: H{y: Sym{s: "t"}}}
	println(hh.h.y.Get())
}

func main() {
	run()
	println(gsym == nil, gp == nil, gH.n)
}
`,
			want: "",
		},
		{
			name: "main field address",
			src: `

func main() {
	h := &H{n: 4}
	gp = &h.n
	println(gsym == nil, gp == nil, gH.n)
}
`,
			want: "",
		},
		{
			name: "main field reg",
			src: `

func main() {
	h := &H{y: Sym{s: "m"}}
	h.y.Reg()
	println(gsym == nil, gp == nil, gH.n)
}
`,
			want: "",
		},
		{
			name: "main field self",
			src: `

func main() {
	h := &H{y: Sym{s: "m"}}
	gsym = h.y.Self()
	println(gsym == nil, gp == nil, gH.n)
}
`,
			want: "",
		},
		{
			name: "main slice through a star",
			src: `

func main() {
	s := &[]Sym{{s: "m"}}
	(*s)[0].Reg()
	println(gsym == nil, gp == nil, gH.n)
}
`,
			want: "",
		},
	}
	runLifetimeCases(t, litPartDecls, runcases)
}

// TestEmitCLitFieldRecv is TestEmitCLitPartRecv for a literal's address held by
// a field, an element or a nested field of a local, `o := O{c: &Code{...}};
// keep = o.c.Buf()` (rc.6's measurement of the listed gaps, SF-G).
func TestEmitCLitFieldRecv(t *testing.T) {
	runcases := []lifetimeCase{
		{
			name: "r-g-field-buf",
			src: `

func run() {
	o := O{c: &Code{n: 3}}
	keep = o.c.Buf()
}

func main() {
	run()
	report()
}
`,
			want: "cannot store local o",
		},
		{
			name: "r-g-ptr-o",
			src: `

func run() {
	o := &O{c: &Code{n: 3}}
	keep = o.c.Buf()
}

func main() {
	run()
	report()
}
`,
			want: "cannot store local o",
		},
		{
			name: "r-g-self",
			src: `

func run() {
	o := O{c: &Code{n: 3}}
	gc = o.c.Self()
}

func main() {
	run()
	report()
}
`,
			want: "cannot store local o",
		},
		{
			name: "r-g-self-buf",
			src: `

func run() {
	o := O{c: &Code{n: 3}}
	keep = o.c.Self().Buf()
}

func main() {
	run()
	report()
}
`,
			want: "cannot store local o",
		},
		{
			name: "r-g-arr",
			src: `

func run() {
	cs := [1]*Code{&Code{n: 3}}
	keep = cs[0].Buf()
}

func main() {
	run()
	report()
}
`,
			want: "cannot store local cs",
		},
		{
			name: "r-g-slice",
			src: `

func run() {
	cs := []*Code{&Code{n: 3}}
	keep = cs[0].Buf()
}

func main() {
	run()
	report()
}
`,
			want: "cannot store local cs",
		},
		{
			name: "r-g-nested",
			src: `

func run() {
	oo := OO{o: &O{c: &Code{n: 3}}}
	keep = oo.o.c.Buf()
}

func main() {
	run()
	report()
}
`,
			want: "cannot store local oo",
		},
		{
			name: "r-g-arg",
			src: `

func run() {
	o := O{c: &Code{n: 3}}
	keepB(o.c.Buf())
}

func main() {
	run()
	report()
}
`,
			want: "cannot pass local o",
		},
		{
			name: "r-g-ret",
			src: `
func mk() []byte {
	o := O{c: &Code{n: 3}}
	return o.c.Buf()
}

func run() {
	keep = mk()
}

func main() {
	run()
	report()
}
`,
			want: "cannot return local o",
		},
		{
			name: "r-g-range",
			src: `

func run() {
	for _, c := range []*Code{&Code{n: 3}} {
		keep = c.Buf()
	}
}

func main() {
	run()
	report()
}
`,
			want: "cannot store c.Buf()",
		},
		{
			name: "r-g-local-code",
			src: `

func run() {
	var lc Code
	o := O{c: &lc}
	keep = o.c.Buf()
}

func main() {
	run()
	report()
}
`,
			want: "cannot store the address of local variable lc in package variable keep",
		},
		{
			name: "v-g-n",
			src: `

func run() {
	o := O{c: &Code{n: 3}}
	println(o.c.N())
}

func main() {
	run()
	report()
}
`,
			want: "",
		},
		{
			name: "v-g-pkg",
			src: `

func run() {
	o := O{c: &gcode}
	keep = o.c.Buf()
}

func main() {
	run()
	report()
}
`,
			want: "",
		},
		{
			name: "v-g-local-buf",
			src: `

func run() {
	o := O{c: &Code{n: 3}}
	b := o.c.Buf()
	println(len(b), b[0])
}

func main() {
	run()
	report()
}
`,
			want: "",
		},
		{
			name: "v-g-self-n",
			src: `

func run() {
	o := O{c: &Code{n: 3}}
	println(o.c.Self().N())
}

func main() {
	run()
	report()
}
`,
			want: "",
		},
		{
			name: "m-g-field-buf",
			src: `

func main() {
	o := O{c: &Code{n: 3}}
	keep = o.c.Buf()
	report()
}
`,
			want: "",
		},
		{
			name: "m-g-self",
			src: `

func main() {
	o := O{c: &Code{n: 3}}
	gc = o.c.Self()
	report()
}
`,
			want: "",
		},
		{
			name: "m-g-nested",
			src: `

func main() {
	oo := OO{o: &O{c: &Code{n: 3}}}
	keep = oo.o.c.Buf()
	report()
}
`,
			want: "",
		},
	}
	runLifetimeCases(t, lifetimeRowDecls, runcases)
}
