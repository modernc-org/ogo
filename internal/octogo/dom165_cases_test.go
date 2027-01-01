// Copyright 2027 The OctoGo Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package octogo

import (
	"bytes"
	"strings"
	"testing"
	"testing/fstest"
)

// The fix of dom165 (build/probes/domain/dom165/found/f1-blank-func-checks).
func init() {
	// Functions and methods named _ are written under numbered names, as
	// init's are, and never called: the stringer's guards at the extent's
	// edge, a function of several results and one of a struct result, which
	// the C returns through an out parameter, two methods of one type, one of
	// an array result, and a guard in a function of another name beside
	// them.
	emitRunCases = append(emitRunCases, emitRunCase{
		name: "functions and methods named _ of results and parameters (dom165)",
		src: `type T int

type S struct {
	a, b int
	c    [3]int
}

const A, B, C = 1, 2, 3

func _() {
	var x [3]struct{}
	_ = x[A-1]
	_ = x[B-1]
	_ = x[C-1]
}

func _(a, b int) (int, int) { return b, a }

func _() S {
	var x [3]int
	_ = x[1:3]
	_ = x[3:]
	return S{a: 1}
}

func (p *T) _() [2]int { return [2]int{int(*p), 2} }

func (t T) _(n int) int { return n * int(t) }

func guard() {
	var x [3]struct{}
	_ = x[C-1]
}

func main() {
	var t T = 5
	guard()
	println(A+B+C, int(t))
}
`,
		want: "6 5\n",
	})
}

// TestEmitCBlankFuncChecks holds a function or a method named _ to what Go asks
// of its body: rc.7 wrote nothing of one, so the checks only the emitter makes
// were asked of nothing, and stringer's own guard, `_ = x[ToNearestAway-1]`
// past the end of its array, built (dom165's m0315; d9be1b9).
func TestEmitCBlankFuncChecks(t *testing.T) {
	for _, test := range []struct{ name, src, want string }{
		{
			name: "stringer's guard past the end",
			src:  "const A = 2\n\nfunc _() {\n\tvar x [1]struct{}\n\t_ = x[A-1]\n}\n",
			want: "5:8: invalid argument: index 1 out of bounds [0:1]",
		},
		{
			name: "a slice bound past the extent",
			src:  "func _() {\n\tvar x [2]int\n\t_ = x[1:3]\n}\n",
			want: "3:10: invalid argument: index 3 out of bounds [0:3]",
		},
		{
			name: "a method named _",
			src:  "type T int\n\nfunc (T) _() {\n\tvar x [1]int\n\t_ = x[2]\n}\n",
			want: "5:8: invalid argument: index 2 out of bounds [0:1]",
		},
		{
			name: "the second of two functions named _",
			src:  "func _() {\n\tvar x [1]int\n\t_ = x[0]\n}\n\nfunc _() int {\n\tvar x [1]int\n\treturn x[3]\n}\n",
			want: "8:11: invalid argument: index 3 out of bounds [0:1]",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			src := test.src + "\nfunc main() {\n\tprintln(1)\n}\n"
			fsys := fstest.MapFS{"main.ogo": &fstest.MapFile{Data: []byte(src)}}
			pkg, err := Build(-1, []string{"main.ogo"}, fsys)
			if err != nil {
				t.Fatalf("Build: %v", err)
			}
			var buf bytes.Buffer
			if err := EmitC(pkg, &buf, Checked()); err == nil {
				t.Fatalf("EmitC accepted\n%s\nand wrote\n%s", src, buf.String())
			} else if !strings.Contains(err.Error(), test.want) {
				t.Errorf("EmitC error %q does not contain %q", err, test.want)
			}
		})
	}
}
