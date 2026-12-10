// Copyright 2026 The OctoGo Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package build

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"modernc.org/ogo/internal/octogo"
)

// chainOf is a chain of functions in the backend's shape, f1 calling f2 and so on
// to fn, each with a frame where framed says so, the last calling last.
func chainOf(prefix string, n int, framed func(i int) bool, last ...string) []string {
	var fns []string
	for i := 1; i <= n; i++ {
		count := -1
		if framed(i) {
			count = 1
		}
		body := last
		if i < n {
			body = []string{fmt.Sprintf("call\t#%s%d", prefix, i+1)}
		}
		fns = append(fns, fnListing(fmt.Sprintf("%s%d", prefix, i), count, 0, body...))
	}
	return fns
}

// TestHWFrames reads the cog's hardware stack off listings in the backend's shape
// (hwFrames): a function without a frame keeps a level while it calls, one with a
// frame takes two as it enters and keeps none, a function of the program's without
// a frame on a cycle of the calls known to be made is given one, and the program's
// functions nearest the root of a chain past the stack's eight levels are given
// one until it fits. The library's functions are left as they are, and so is the
// way to the panic, which returns to nothing it pushed past.
func TestHWFrames(t *testing.T) {
	var cfuncs strings.Builder
	for i := 1; i <= 10; i++ {
		fmt.Fprintf(&cfuncs, "int f%d(int n) {\nint g%d(int n) {\n", i, i)
	}
	own := cfuncs.String() + "void ogo_panic(ogo_string s) {\n"
	none := func(int) bool { return false }
	// The thunk of dom138: an interface's slot holds a thunk calling the method,
	// and the method calls through the interface again.
	const thunkC = `#define ogo_iface_vt(v) (v)
struct I_vt { const char* _ogo_type; int (*ogo_m_M)(void*, int); };
typedef struct I { void* data; const I_vt* vt; } I;
typedef struct A { I next; } A;
int A_M(A* p, int n);
static int I_A_M(void* _ogo_r, int _ogo_a0) { return A_M((A*)_ogo_r, _ogo_a0); }
static const I_vt I_vt_A = { "*main.A", I_A_M };
int A_M(A* p, int n) {
	return ((const I_vt*)ogo_iface_vt(p->next.vt))->ogo_m_M(p->next.data, n - 1) + 1;
}
int main(void) {
`
	for _, tc := range []struct {
		name    string
		c       string
		listing []byte
		frames  []string
		depth   int // main's
	}{
		{
			"eight levels fit",
			own,
			listingOf(append([]string{fnListing("_main", 1, 0, "call\t#_f1")}, chainOf("_f", 8, none)...)...),
			nil, 8,
		},
		{
			// flexprop#118's nine nested calls: the first is given a frame.
			"nine levels do not",
			own,
			listingOf(append([]string{fnListing("_main", 1, 0, "call\t#_f1")}, chainOf("_f", 9, none)...)...),
			[]string{"f1"}, 8,
		},
		{
			// The deepest function has a frame: its two levels as it enters are
			// on top of the seven the chain above it keeps.
			"a frame at the bottom takes two",
			own,
			listingOf(append([]string{fnListing("_main", 1, 0, "call\t#_f1")}, chainOf("_f", 8, func(i int) bool { return i == 8 })...)...),
			[]string{"f1"}, 8,
		},
		{
			// A frame in the middle keeps no level of its own while it calls:
			// three above it, and four below.
			"a frame in the middle",
			own,
			listingOf(append([]string{fnListing("_main", 1, 0, "call\t#_f1")}, chainOf("_f", 8, func(i int) bool { return i == 4 })...)...),
			nil, 7,
		},
		{
			"two chains past the stack",
			own,
			listingOf(append(append([]string{fnListing("_main", 1, 0, "call\t#_f1", "call\t#_g1")},
				chainOf("_f", 9, none)...), chainOf("_g", 10, none)...)...),
			[]string{"f1", "g1", "g2"}, 8,
		},
		{
			// The library's chain is left as it is: no frame can be given to it.
			"the library's",
			own,
			listingOf(append([]string{fnListing("_main", 1, 0, "call\t#__lib1")}, chainOf("__lib", 9, none)...)...),
			nil, 9,
		},
		{
			// The panic returns to nothing it pushed past.
			"the way to the panic",
			own,
			listingOf(append(append([]string{fnListing("_main", 1, 0, "call\t#_f1"), fnListing("_ogo_panic_0009", -1, 0, "call\t#__lib1")},
				chainOf("_f", 6, none, "if_c\tcall\t#_ogo_panic_0009")...), chainOf("__lib", 6, none)...)...),
			nil, 6,
		},
		{
			// A division's helper is a level of its own.
			"a helper's call",
			own,
			listingOf(append([]string{fnListing("_main", 1, 0, "call\t#_f1")}, chainOf("_f", 8, none, "call\t#divide_")...)...),
			[]string{"f1"}, 8,
		},
		{
			// A cycle of direct calls through a function without a frame, which
			// the backend gives one only where the function calls itself.
			"a cycle of direct calls",
			own,
			listingOf(fnListing("_main", 1, 0, "call\t#_f1"),
				fnListing("_f1", -1, 0, "call\t#_f2"),
				fnListing("_f2", 1, 0, "if_c\tcall\t#_f1")),
			[]string{"f1"}, 2,
		},
		{
			"the thunk of a method an interface calls",
			thunkC,
			listingOf(fnListing("_main", 1, 0, "call\t#_A_M"),
				fnListing("_I_A_M_0002", -1, 0, "call\t#_A_M"),
				fnListing("_A_M", 1, 0, "call\tlocal01"),
				"ptr_a\n\tlong\t@_I_A_M_0002"),
			[]string{"I_A_M"}, 2,
		},
		{
			// A cycle only a call reaching every taken function closes is walked
			// once, as the stacks are (stack.go): such a call closes cycles no run
			// makes.
			"a cycle a wide call alone closes",
			own,
			listingOf(fnListing("_main", 1, 0, "call\t#_f1"),
				fnListing("_f1", -1, 0, "call\tlocal01"),
				fnListing("_f2", -1, 0, "call\t#_f1"),
				"ptr_a\n\tlong\t@_f2"),
			nil, 3,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := readStackNeeds(tc.listing, []byte(tc.c))
			if !slices.Equal(r.frames, tc.frames) || r.hwDepth["_main"] != tc.depth {
				t.Fatalf("frames %q, main's depth %d; want %q, %d\n%s", r.frames, r.hwDepth["_main"], tc.frames, tc.depth, tc.listing)
			}
		})
	}
}

// TestWithFrames gives a frame to the functions named, a definition on one line
// or on several, once however often it is asked.
func TestWithFrames(t *testing.T) {
	c := []byte(`static int T_A_M(void* _ogo_r, int _ogo_a0) { return A_M((A*)_ogo_r, _ogo_a0); }
static const T_vt T_vt_A = { "*main.A", T_A_M };
int A_M(A* p, int n) {
	return 0;
}
int other(int n) {
	return n;
}
`)
	want := `static int T_A_M(void* _ogo_r, int _ogo_a0) {` + hwFrameDecl + ` return A_M((A*)_ogo_r, _ogo_a0); }
static const T_vt T_vt_A = { "*main.A", T_A_M };
int A_M(A* p, int n) {` + hwFrameDecl + `
	return 0;
}
int other(int n) {
	return n;
}
`
	got := withFrames(c, []string{"T_A_M", "A_M"})
	if string(got) != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
	if again := withFrames(got, []string{"A_M", "T_A_M"}); !bytes.Equal(again, got) {
		t.Fatalf("given again:\n%s", again)
	}
}

// TestBuildHWStackFrames builds programs whose hardware stack outgrew the cog's
// eight levels on a P2-EDGE (dom138's F1): a recursion through an interface
// method too big to be inlined into its thunk, entered through the interface, and
// a chain of ten such methods behind interfaces of their own. The thunk the
// recursion goes through is given a frame, and so are the chain's nearest main
// until the rest fit, and the listing they are built to keeps within the stack.
func TestBuildHWStackFrames(t *testing.T) {
	const big = `	p.count++
	p.seen[n%4]++
	switch n % 3 {
	case 0:
		p.seen[1] += 2
	case 1:
		p.seen[2] += 3
	default:
		p.seen[3] += p.count
	}
`
	recursion := `type Walker interface {
	Depth(n int) int
}

type node struct {
	next  Walker
	count int
	seen  [4]int
}

func (p *node) Depth(n int) int {
` + big + `	if n == 0 {
		return 0
	}
	return p.next.Depth(n-1) + 1
}

func main() {
	p := &node{}
	var w Walker = p
	p.next = p
	println(w.Depth(20))
}
`
	var chain strings.Builder
	const n = 10
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&chain, "type I%d interface {\n\tRun%d(n int) int\n}\n\n", i, i)
		next := ""
		if i < n {
			next = fmt.Sprintf("\tnext I%d\n", i+1)
		}
		fmt.Fprintf(&chain, "type s%d struct {\n%s\tcount int\n\tseen  [4]int\n}\n\n", i, next)
		fmt.Fprintf(&chain, "func (p *s%d) Run%d(n int) int {\n%s", i, i, big)
		if i < n {
			fmt.Fprintf(&chain, "\treturn p.next.Run%d(n^%d) + %d\n}\n\n", i+1, i, i)
		} else {
			chain.WriteString("\treturn n * 3\n}\n\n")
		}
	}
	chain.WriteString("func main() {\n\tv10 := &s10{}\n")
	for i := n - 1; i >= 1; i-- {
		fmt.Fprintf(&chain, "\tv%d := &s%d{next: v%d}\n", i, i, i+1)
	}
	chain.WriteString("\tvar head I1 = v1\n\tprintln(head.Run1(2))\n}\n")
	thunk := regexp.MustCompile(`(?m)^(_(?:Walker|I\d+)_\w+_\d{4})\n((?:\t.*\n)*?)_\w+_ret$`)
	for _, tc := range []struct {
		name, src string
		thunks    int // the thunks of a method not inlined into them
		framed    int // those given a frame
	}{
		{"a recursion through a thunk", recursion, 1, 1},
		{"a chain of thunks", chain.String(), n, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, filepath.Join(dir, "main.ogo"), tc.src)
			var rep octogo.Report
			emit := func(extra ...octogo.EmitOption) ([]byte, []func() ([]byte, error), error) {
				pkg, err := octogo.Build(-1, []string{"main.ogo"}, os.DirFS(dir))
				if err != nil {
					t.Fatal(err)
				}
				var c bytes.Buffer
				if err := octogo.EmitC(pkg, &c, append([]octogo.EmitOption{octogo.Checked(), octogo.Inline(), octogo.FuncValueClasses(), octogo.WithReport(&rep)}, extra...)...); err != nil {
					t.Fatal(err)
				}
				return c.Bytes(), nil, nil
			}
			c, _, _ := emit()
			var said bytes.Buffer
			cFile, out := filepath.Join(dir, "prog.c"), filepath.Join(dir, "prog.binary")
			if _, err := compileSized(c, nil, emit, rep.Funcs, rep.Goroutines, cFile, out, "", filepath.Join(dir, "kept.c"), false, false, &said, &said); err != nil {
				t.Fatalf("%v\n%s", err, said.Bytes())
			}
			built, err := os.ReadFile(cFile)
			if err != nil {
				t.Fatal(err)
			}
			listing, err := os.ReadFile(filepath.Join(dir, "prog.p2asm"))
			if err != nil {
				t.Fatal(err)
			}
			forwarding, framed := 0, 0
			for _, m := range thunk.FindAllSubmatch(listing, -1) {
				if bytes.Count(m[2], []byte("\n")) <= 8 {
					forwarding++
				}
				if bytes.Contains(m[2], []byte("call\t#pushregs_")) {
					framed++
				}
			}
			if forwarding != tc.thunks || framed != tc.framed {
				t.Errorf("%d thunks calling a method, %d of them with a frame; want %d, %d\n%s", forwarding, framed, tc.thunks, tc.framed, listing)
			}
			r := readStackNeeds(listing, built)
			if len(r.frames) != 0 || r.hwDepth["_main"] > hwStackLevels {
				t.Errorf("frames %q, main's depth %d", r.frames, r.hwDepth["_main"])
			}
		})
	}
}
