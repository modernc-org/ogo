// Copyright 2026 The OctoGo Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package octogo

import (
	"bytes"
	"slices"
)

// A function marked for the backend to inline (inlineCandidate) is copied into
// the functions that call it, and a function on a recursion into itself: the
// backend's inliner did that without end for a marked function of two statements
// calling itself with an int64 or a float32 parameter, where the same function over
// ints stayed a call, and `ogo build` never ended; a cycle of two functions did the
// same (dom164, found/l2-recursive-build-hang). So the C is read as the inliner
// reads it, once it is written, and a marked function on a cycle of it loses its
// mark.
//
// It is the text dropUnreachedData reads, in the same shape (funcHeaderName): a
// function's body is the rest of its header's line where that line ends in "}",
// or the lines up to one that is "}", and a function defined in two branches of a
// conditional is one function of two bodies. An edge is an identifier of a body
// naming a function the C defines -- a call, or an address taken, which a
// constant the backend propagates could make a call -- but not a member, after "."
// or "->", nor anything inside a string, a character constant or a comment. A call
// through an interface's table or a function value names no function, and the
// inliner cannot follow it either. What this cannot read it leaves as it was.
func unmarkRecursions(c []byte) []byte {
	mark := []byte(" " + inlineMark + " {")
	if !bytes.Contains(c, mark) {
		return c
	}
	lines := bytes.Split(c, []byte("\n"))
	type span struct{ from, to int } // lines [from, to]
	defs := map[string][]span{}
	for i := 0; i < len(lines); i++ {
		name := funcHeaderName(lines[i])
		if name == "" {
			continue
		}
		if bytes.HasSuffix(bytes.TrimSpace(lines[i]), []byte("}")) {
			defs[name] = append(defs[name], span{i, i}) // a body of one line
			continue
		}
		j := i + 1
		for j < len(lines) && string(lines[j]) != "}" {
			j++
		}
		if j == len(lines) {
			return c // not the shape this reads: leave it
		}
		defs[name] = append(defs[name], span{i, j})
		i = j
	}
	names := make([]string, 0, len(defs))
	for name := range defs {
		names = append(names, name)
	}
	slices.Sort(names)
	succ := map[string][]string{}
	for _, name := range names {
		to := map[string]bool{}
		for _, s := range defs[name] {
			inComment := false
			header := lines[s.from]
			cIdentsOutsideText(header[bytes.IndexByte(header, '{')+1:], &inComment, func(id []byte) {
				if _, ok := defs[string(id)]; ok {
					to[string(id)] = true
				}
			})
			for k := s.from + 1; k < s.to; k++ {
				cIdentsOutsideText(lines[k], &inComment, func(id []byte) {
					if _, ok := defs[string(id)]; ok {
						to[string(id)] = true
					}
				})
			}
		}
		for w := range to {
			succ[name] = append(succ[name], w)
		}
		slices.Sort(succ[name])
	}
	// Tarjan's strongly connected components: a function is on a cycle where its
	// component has two functions or more, or it names itself.
	onCycle := map[string]bool{}
	index, low := map[string]int{}, map[string]int{}
	onStack := map[string]bool{}
	var stack []string
	var strong func(v string)
	strong = func(v string) {
		index[v], low[v] = len(index), len(index)
		stack = append(stack, v)
		onStack[v] = true
		for _, w := range succ[v] {
			if _, seen := index[w]; !seen {
				strong(w)
				low[v] = min(low[v], low[w])
			} else if onStack[w] {
				low[v] = min(low[v], index[w])
			}
		}
		if low[v] != index[v] {
			return
		}
		var scc []string
		for {
			w := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			onStack[w] = false
			scc = append(scc, w)
			if w == v {
				break
			}
		}
		if len(scc) > 1 || slices.Contains(succ[v], v) {
			for _, w := range scc {
				onCycle[w] = true
			}
		}
	}
	for _, name := range names {
		if _, seen := index[name]; !seen {
			strong(name)
		}
	}
	changed := false
	for _, name := range names {
		if !onCycle[name] {
			continue
		}
		for _, s := range defs[name] {
			if h := lines[s.from]; s.from != s.to && bytes.HasSuffix(h, mark) {
				lines[s.from] = append(h[:len(h)-len(mark):len(h)-len(mark)], " {"...)
				changed = true
			}
		}
	}
	if !changed {
		return c
	}
	out := bytes.Join(lines, []byte("\n"))
	if !bytes.Contains(out, mark) {
		// No function is marked now, so nothing uses the mark's definition.
		out = bytes.Replace(out, []byte(inlineMacro), nil, 1)
	}
	return out
}

// cIdentsOutsideText calls f with each identifier of the C line b that is not a
// member, after "." or "->", nor inside a string, a character constant or a
// comment; *inComment carries a /* comment from one line to the next.
func cIdentsOutsideText(b []byte, inComment *bool, f func(id []byte)) {
	word := func(ch byte) bool {
		return ch == '_' || ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9'
	}
	for i := 0; i < len(b); {
		if *inComment {
			j := bytes.Index(b[i:], []byte("*/"))
			if j < 0 {
				return
			}
			i += j + 2
			*inComment = false
			continue
		}
		ch := b[i]
		switch {
		case ch == '/' && i+1 < len(b) && b[i+1] == '/':
			return
		case ch == '/' && i+1 < len(b) && b[i+1] == '*':
			*inComment = true
			i += 2
		case ch == '"' || ch == '\'':
			i++
			for i < len(b) && b[i] != ch {
				if b[i] == '\\' {
					i++
				}
				i++
			}
			i++
		case ch >= '0' && ch <= '9':
			for i < len(b) && (word(b[i]) || b[i] == '.') {
				i++ // a number, its suffix and its exponent's letter among it
			}
		case word(ch):
			j := i
			for j < len(b) && word(b[j]) {
				j++
			}
			k := i - 1
			for k >= 0 && (b[k] == ' ' || b[k] == '\t') {
				k--
			}
			if !(k >= 0 && b[k] == '.' || k >= 1 && b[k] == '>' && b[k-1] == '-') {
				f(b[i:j])
			}
			i = j
		default:
			i++
		}
	}
}
