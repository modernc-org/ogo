// Copyright 2026 The OctoGo Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package octogo

import (
	"fmt"
	"strings"
)

// The target's compiler evaluates an expression to 80 levels deep and refuses a
// deeper one, "Expression too complicated or symbol definition loop", and the
// emitter wrote a chain of && or || a level a term over lists a program's size
// decides: every type implementing an interface an assertion, a case or
// errors.As asks for, every unsafe.Sizeof site of the layout check, a struct's
// fields where it is compared, a case's values. fmt's Stringer over knx-go's 174
// DPTs and a layout check of 151 sizes did not build (dom156,
// found/l2-expr-depth); chainC halves such a run past 32 terms. This case asks
// each of them at 100.
func init() {
	const n = 100
	var b strings.Builder
	b.WriteString(`import (
	"errors"
	"unsafe"
)

type Stringer interface {
	String() string
}

type Coded interface {
	Error() string
	Code() int
}

`)
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "type T%d int\n\nfunc (t *T%d) String() string { return \"T%d\" }\n\nfunc (t *T%d) Error() string { return \"E%d\" }\n\nfunc (t *T%d) Code() int { return int(*t) + %d }\n\n", i, i, i, i, i, i, i)
	}
	b.WriteString("type Plain int\n\ntype Big struct {\n")
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "\tf%d int\n", i)
	}
	b.WriteString(`}

var big1, big2 Big

func show(a any) string {
	if s, ok := a.(Stringer); ok {
		return s.String()
	}
	return "?"
}

func name(a any) string {
	return a.(Stringer).String()
}

func kind(a any) string {
	switch v := a.(type) {
	case Stringer:
		return v.String()
	case *Plain:
		return "plain"
	}
	return "?"
}

func listed(a any) string {
	switch a.(type) {
	case `)
	for i := 0; i < n-1; i++ {
		if i != 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "*T%d", i)
	}
	fmt.Fprintf(&b, `:
		return "listed"
	case *T%d:
		return "last"
	}
	return "?"
}

func code(err error) int {
	var c Coded
	if errors.As(err, &c) {
		return c.Code()
	}
	return -1
}

func pick(s string) int {
	switch s {
	case `, n-1)
	for i := 0; i < n; i++ {
		if i != 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "\"k%d\"", i)
	}
	b.WriteString(`:
		return 1
	}
	return 0
}

func cond(x int) int {
	switch {
	case `)
	for i := 0; i < n; i++ {
		if i != 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "x == %d", 3*i)
	}
	fmt.Fprintf(&b, `:
		return 1
	}
	return 0
}

type Bare struct{}

func (e *Bare) Error() string { return "bare" }

func main() {
	var x T5
	var y T%d = 1
	var p Plain
	var eb Bare
	println(show(&x), show(&y), show(&p), show(nil))
	println(name(&x), name(&y))
	println(kind(&x), kind(&y), kind(&p), kind(nil))
	println(listed(&x), listed(&y), listed(&p))
	println(code(&x), code(&y), code(&eb))
	var size uintptr
`, n-1)
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "\tsize += unsafe.Sizeof(T%d(0))\n", i)
	}
	fmt.Fprintf(&b, `	println(size)
	println(big1 == big2)
	big2.f%d = 1
	println(big1 == big2, big1 != big2)
	big1.f%d = 1
	println(big1 == big2)
	println(pick("k0"), pick("k%d"), pick("k%d"))
	println(cond(0), cond(%d), cond(1))
}
`, n-1, n-1, n-1, n, 3*(n-1))
	emitRunCases = append(emitRunCases, emitRunCase{
		name: "chains over 100 types, sites, fields and values (dom156)",
		src:  b.String(),
		want: fmt.Sprintf(`T5 T%[1]d ? ?
T5 T%[1]d
T5 T%[1]d plain ?
listed last ?
5 %[2]d -1
%[3]d
true
false true
true
1 1 0
1 1 0
`, n-1, n, 4*n),
	})
}
