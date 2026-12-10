// Copyright 2026 The OctoGo Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package octogo

import (
	"fmt"
	"strings"
)

// The cog's hardware stack holds eight return addresses, and a function the
// backend gives no frame keeps its own there while it calls (internal/build,
// hwstack.go). An interface's thunk, a call of the method and a return, has none
// where the method is too big to be inlined into it, so a recursion through the
// interface held a level for every round, and a chain of such methods one for
// every link: text/template/parse's Copy and String returned into a loop they had
// left on a P2-EDGE (dom138's F1). These run cases are the shapes that printed
// nothing on the board, each a method big enough to stay out of its thunk.
func init() {
	emitRunCases = append(emitRunCases,
		emitRunCase{
			// Entered from main through the interface, so the first thunk's
			// return into main is the level lost: six deep printed nothing more.
			name: "a recursion through an interface method's thunk, entered through the interface",
			src: `type Walker interface {
	Depth(n int, s string) int
}

type node struct {
	next  Walker
	tag   string
	count int
	seen  [4]int
}

func (p *node) Depth(n int, s string) int {
	p.count++
	p.seen[n%4]++
	if len(s) > 0 && s[0] == 'x' {
		p.tag = s
	}
	switch n % 3 {
	case 0:
		p.seen[1] += 2
	case 1:
		p.seen[2] += 3
	default:
		p.seen[3] += len(p.tag)
	}
	if n == 0 {
		return 0
	}
	return p.next.Depth(n-1, s) + 1
}

func main() {
	p := &node{}
	var w Walker = p
	p.next = p
	for _, n := range []int{3, 5, 6, 7, 8, 9, 12, 20} {
		println(n, w.Depth(n, "xy"))
	}
	println(p.count, p.seen[0], p.seen[1], p.seen[2], p.seen[3], p.tag)
}
`,
			want: "3 3\n5 5\n6 6\n7 7\n8 8\n9 9\n12 12\n20 20\n78 23 78 93 65 xy\n",
		},
		emitRunCase{
			// No recursion: ten thunks, each of a method calling the next
			// through an interface of its own.
			name: "a chain of ten decorators behind interfaces of their own",
			src:  hwStackChain(10, false),
			want: "0 48\n1 45\n2 54\n3 3 3 1\n",
		},
		emitRunCase{
			name: "a chain of ten decorators behind interfaces of their own, on a goroutine",
			src:  hwStackChain(10, true),
			want: "0 48\n1 45\n2 54\n3 3 3 1\n",
		},
	)
}

// hwStackChain is a chain of n decorators, each of another type behind an
// interface of its own and each method too big to be inlined into its thunk,
// called three times from main or, where onGoroutine says so, from a goroutine.
func hwStackChain(n int, onGoroutine bool) string {
	var b strings.Builder
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&b, "type I%d interface {\n\tRun%d(x int) int\n}\n\n", i, i)
	}
	for i := 1; i <= n; i++ {
		next := ""
		if i < n {
			next = fmt.Sprintf("\tnext I%d\n", i+1)
		}
		fmt.Fprintf(&b, "type s%d struct {\n%s\tcount int\n\tseen  [4]int\n}\n\n", i, next)
		fmt.Fprintf(&b, `func (s *s%d) Run%d(x int) int {
	s.count++
	s.seen[x%%4]++
	switch x %% 3 {
	case 0:
		s.seen[1] += 2
	case 1:
		s.seen[2] += 3
	default:
		s.seen[3] += s.count
	}
`, i, i)
		if i < n {
			fmt.Fprintf(&b, "\treturn s.next.Run%d(x^%d) + %d\n}\n\n", i+1, i, i)
		} else {
			b.WriteString("\treturn x * 3\n}\n\n")
		}
	}
	const loop = "\tfor x := 0; x < 3; x++ {\n\t\tprintln(x, head.Run1(x))\n\t}\n"
	if onGoroutine {
		b.WriteString("func worker(head I1, done chan bool) {\n" + loop + "\tdone <- true\n}\n\n")
	}
	fmt.Fprintf(&b, "func main() {\n\tv%d := &s%d{}\n", n, n)
	for i := n - 1; i >= 1; i-- {
		fmt.Fprintf(&b, "\tv%d := &s%d{next: v%d}\n", i, i, i+1)
	}
	b.WriteString("\tvar head I1 = v1\n")
	if onGoroutine {
		b.WriteString("\tdone := make(chan bool)\n\tgo worker(head, done)\n\t<-done\n")
	} else {
		b.WriteString(loop)
	}
	fmt.Fprintf(&b, "\tprintln(v1.count, v1.seen[1], v%d.count, v%d.seen[3])\n}\n", n, n)
	return b.String()
}
