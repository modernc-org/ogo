// Copyright 2026 The OctoGo Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package octogo

// Types defined over a struct type by name, `type R B` (dom156): `typedef B
// R;` is C wherever B's tag is, and the forward declarations write it
// (resolveDefinedForwards). Left a unit of the typedef section it waited for
// B's body, behind what B's body waited for.
func init() {
	// A slice of R where B's body holds a slice: the slice's typedef stood
	// ahead of `typedef B R;`, C no compiler builds (dom156, knxnet's
	// DescriptionRes; found/l1-defined-struct-slice).
	emitRunCases = append(emitRunCases, emitRunCase{
		name: "a slice and a pointer of a type defined over a struct holding a slice (dom156)",
		src: `type F struct {
	v int
}

type B struct {
	x    int
	fs   []F
	next *R
}

type R B

type R2 R

type H struct {
	p *R
}

type A [3]R

type FT func(p *R) int

var pool [4]R

var pool2 [2]R2

var back [2]F

var h H

var a A

func get(p *R) int { return p.x * 10 }

var fv FT = get

func main() {
	s := pool[:]
	s[1].x = 7
	s[1].fs = back[:1]
	s[1].fs[0].v = 3
	s[1].next = &s[2]
	s[2].x = 8
	h.p = &s[1]
	a[2] = *h.p
	t := pool2[:]
	t[0].x = 9
	println(len(s), s[1].x, s[1].fs[0].v, s[1].next.x, h.p.x, a[2].next.x, len(t), t[0].x, fv(&s[2]))
}
`,
		want: "4 7 3 8 7 8 2 9 80\n",
	})
	// A struct holding an R by value where B holds a *R: B's unit and R's
	// waited on each other, the section was written out of the cycle in no
	// order, and the holder's body could come before B's. gcc refuses it,
	// "field has incomplete type"; the target's compiler built it, with what
	// follows the holder placed as if R had no bytes: on a P2-EDGE c's fields,
	// the array and the package variable after it read wrong, or the program
	// hung before its first line (dom156, found/l1-defined-struct-slice/cycle,
	// in v1.0.0-rc.6).
	emitRunCases = append(emitRunCases, emitRunCase{
		name: "a struct holding by value a type defined over a struct pointing to it (dom156)",
		src: `type B struct {
	x    int
	next *R
}

type R B

type R2 R

var other R

type C struct {
	r R
	y int
}

type D struct {
	y int
	r R2
}

var c C

var d D

var cs [2]C

var after [3]int

func bump(c C) C {
	c.r.x++
	c.y += 10
	return c
}

func main() {
	after[0], after[1], after[2] = 7, 8, 10
	c.r.x = 5
	c.y = 6
	c.r.next = &other
	other.x = 9
	d.y = 1
	d.r.x = 2
	d.r.next = &other
	for i := range cs {
		cs[i].r.x = 10 + i
		cs[i].y = 20 + i
		cs[i].r.next = &c.r
	}
	e := bump(c)
	println(c.r.x, c.y, c.r.next.x, d.y, d.r.x, d.r.next.x)
	println(cs[0].r.x, cs[0].y, cs[1].r.x, cs[1].y, cs[1].r.next.x)
	println(e.r.x, e.y, e.r.next.x, after[0], after[1], after[2])
}
`,
		want: "5 6 9 1 2 9\n10 20 11 21 5\n6 16 9 7 8 10\n",
	})
}
