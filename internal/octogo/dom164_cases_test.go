// Copyright 2026 The OctoGo Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package octogo

// The fixes of dom164 (build/probes/domain/dom164/found).
func init() {
	// A constant divisor of a 64-bit division in a literal's element was
	// spelled as a literal's value, `32768` and `-1` with no suffix, and went to
	// ogo_div_int64_t as one word after a 64-bit expression: the target's
	// compiler warned "Bad number of parameters", and the build was refused as
	// ogo's fault (L1, found/l1-div-in-literal). A keyed field, an array's
	// element, a package variable's literal.
	emitRunCases = append(emitRunCases, emitRunCase{
		name: "a constant 64-bit divisor in a literal's element, after an expression (dom164)",
		src: `type E int64

type S struct {
	a int32
	q E
}

type H struct{ v E }

var h = H{v: 86835200007}

var pv = S{a: 2, q: h.v * 3 / E(-1)}

func mk(x E) S { return S{a: 1, q: x * 3 / E(1<<15)} }

func rem(x E) [2]E { return [2]E{x * 3 % E(1<<15), -x / E(-1)} }

func main() {
	s := mk(86835200000)
	println(s.a, s.q)
	s = mk(-86835200001)
	println(s.a, s.q)
	r := rem(86835200003)
	println(r[0], r[1])
	println(pv.a, pv.q)
}
`,
		want: "1 7950000\n1 -7950000\n9 86835200003\n2 -260505600021\n",
	}, emitRunCase{
		// A function of two statements on a recursion was marked for the
		// backend to inline, and its inliner copied g, of an int64 and a
		// float32, into itself until the build was killed, where the same g
		// over ints stayed a call (L2, found/l2-recursive-build-hang). f and h
		// are a recursion through two names.
		name: "a small function on a recursion, of an int64 and a float32 (dom164)",
		src: `func g(a int64, b float32) float32 {
	if a == 1 {
		return b
	}
	return float32(a%7) + g(1, b)*2
}

func f(n int64) int64 {
	if n <= 0 {
		return 0
	}
	return h(n-1) + 1
}

func h(n int64) int64 {
	if n <= 0 {
		return 0
	}
	return f(n-2) + 2
}

func main() {
	println(g(86835200003, 3), g(-86835200001, 2.5))
	println(f(7), h(7))
}
`,
		want: "12 1\n7 8\n",
	})
}
