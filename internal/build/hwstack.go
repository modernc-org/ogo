// Copyright 2026 The OctoGo Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package build

import (
	"bytes"
	"slices"
	"sort"
)

// A call on the P2 keeps its return address in the cog's hardware stack, eight
// levels deep; a push past the eighth loses the oldest, and a pop past the last
// pushed reads the bottom level again. The backend gives a function a frame where
// it has a register to save across a call, a variable on the stack or a recursion
// of direct calls (spin2cpp's NeedFramePointer, functions.c's IsCalledFrom), and a
// frame takes the return address off the hardware stack into the hub (pushregs_).
// A function with no frame keeps it there while it calls. The backend sees no
// recursion through a call through a register, and an interface's thunk, a call
// of the method and a return, keeps nothing across the call: a recursion through
// an interface method too large to inline into its thunk held a level of the
// hardware stack for every round. text/template/parse's Copy and String, a
// node's method calling its children's through the Node interface, ran past the
// eight over pipelines nested in parentheses, and parse_test.go's test returned
// into the loop it had left (dom138); a recursion six deep entered through the
// interface printed nothing after it on a P2-EDGE. And so does any chain of functions
// without a frame deeper than the stack: nine distinct functions did
// (flexprop#118). The stack checks never saw it: such a recursion takes no hub
// stack at all.
//
// The listing says which functions have a frame and what each calls, so the
// build reads off it how deep the hardware stack goes (hwFrames) and compiles the
// program again with a frame given to the functions that need one: every
// function of the program's C on a cycle of the calls known to be made, and then
// the program's functions on the deepest chains until each is within the stack.
// A frame is a local whose address is taken (withFrames), which the backend puts
// on the stack.

// hwStackLevels is the depth of a cog's hardware stack.
const hwStackLevels = 8

// hwFrameRounds is how many times a program is compiled again for the frames its
// hardware stack needs: a frame given changes what the backend inlines and where
// it saves registers, and so the listing the next frames are read off.
const hwFrameRounds = 4

// hwFrames answers which functions of the program's C, by the names the C gives
// them, a frame is to be given for the hardware stack to hold what every run of
// the program may keep there, and the levels each root, main and the goroutines'
// trampolines, takes with those frames. It reads the graph of readStackNeeds:
// names, fns, succ and g, isOwn telling the program's functions, panicFn the
// panic's, which returns to no level it pushed past.
//
// A function with a frame takes two levels as it enters, its return and the call
// of pushregs_, and none while it calls; one without takes one, its return, and
// keeps it while it calls. A cycle of calls is walked once, each function on it
// without a frame a level.
func hwFrames(names []string, fns map[string]*stackFunc, succ map[string][]stackEdge, g stackGraph, isOwn func(string) bool, panicFn string, roots []string) (frames []string, depth map[string]int) {
	hasCalls := func(n string) bool {
		f := fns[n]
		return len(f.calls) != 0 || f.indirect != 0 || f.helper
	}
	framed := map[string]bool{}
	for _, n := range names {
		framed[n] = fns[n].pushes
	}
	chosen := map[string]bool{}
	knownSize := map[int]int{}
	for _, n := range names {
		knownSize[g.known[n]]++
	}
	// A function without a frame on a cycle of the calls known to be made holds
	// a level for every round of it.
	for _, n := range names {
		if framed[n] || !isOwn(n) || !hasCalls(n) {
			continue
		}
		for _, e := range succ[n] {
			if !e.wide && e.to != panicFn && fns[e.to] != nil && g.known[e.to] == g.known[n] && (e.to == n || knownSize[g.known[n]] > 1) {
				chosen[n] = true
				break
			}
		}
	}
	follow := func(e stackEdge) bool { return !e.recursion && e.to != panicFn && fns[e.to] != nil }
	var memo map[int]int
	var levels func(c int) int
	levels = func(c int) int {
		if v, ok := memo[c]; ok {
			return v
		}
		memo[c] = 0 // the component's own calls are counted below
		m := g.members[c]
		cycle := len(m) > 1
		held, entry, ext := 0, 1, 0
		for _, n := range m {
			if framed[n] || chosen[n] {
				entry = 2
			} else if hasCalls(n) {
				held++
			}
			if fns[n].helper {
				ext = max(ext, 1)
			}
			for _, e := range succ[n] {
				if !follow(e) {
					continue
				}
				if g.all[e.to] == c {
					cycle = true
					continue
				}
				ext = max(ext, levels(g.all[e.to]))
			}
		}
		var v int
		switch {
		case cycle:
			v = held + max(ext, entry)
		case held != 0:
			v = 1 + ext // its return, kept while it calls
		default:
			v = max(entry, ext)
		}
		memo[c] = v
		return v
	}
	deepest := func(root string) (v int) {
		memo = map[int]int{}
		return levels(g.all[root])
	}
	// The deepest chains past the stack, a function without a frame given one
	// nearest the root of each until it fits or the program's functions on it all
	// have one: what is left is the library's.
	for _, root := range roots {
		if fns[root] == nil {
			continue
		}
		for deepest(root) > hwStackLevels {
			c, picked := g.all[root], false
			for !picked {
				for _, n := range g.members[c] {
					if !framed[n] && !chosen[n] && isOwn(n) && hasCalls(n) {
						chosen[n], picked = true, true
					}
				}
				if picked {
					break
				}
				next, deep := -1, -1
				for _, n := range g.members[c] {
					for _, e := range succ[n] {
						if follow(e) && g.all[e.to] != c {
							if v := memo[g.all[e.to]]; v > deep {
								next, deep = g.all[e.to], v
							}
						}
					}
				}
				if next < 0 {
					break
				}
				c = next
			}
			if !picked {
				break
			}
		}
	}
	depth = map[string]int{}
	for _, root := range roots {
		if fns[root] != nil {
			depth[root] = deepest(root)
		}
	}
	for n := range chosen {
		if cn := stackCName(n); !slices.Contains(frames, cn) {
			frames = append(frames, cn)
		}
	}
	sort.Strings(frames)
	return frames, depth
}

// hwFrameDecl is what gives a function a frame: a local whose address is taken,
// which the backend puts on the stack.
const hwFrameDecl = " int ogo_frame_; (void)&ogo_frame_;"

// withFrames is c with a frame given to each function it names fns
// (hwFrameDecl), its definition's opening brace followed by the declaration.
func withFrames(c []byte, fns []string) []byte {
	if len(fns) == 0 {
		return c
	}
	want := map[string]bool{}
	for _, f := range fns {
		want[f] = true
	}
	var b bytes.Buffer
	last := 0
	for _, m := range cFuncName.FindAllSubmatchIndex(c, -1) {
		name := string(c[m[2]:m[3]])
		if !want[name] || bytes.HasPrefix(c[m[1]:], []byte(hwFrameDecl)) {
			continue
		}
		b.Write(c[last:m[1]])
		b.WriteString(hwFrameDecl)
		last = m[1]
	}
	b.Write(c[last:])
	return b.Bytes()
}

// framedPlainer is plainer with the frames fns given (withFrames).
func framedPlainer(plainer []func() ([]byte, error), fns []string) []func() ([]byte, error) {
	if len(fns) == 0 {
		return plainer
	}
	set := make([]func() ([]byte, error), len(plainer))
	for i, f := range plainer {
		set[i] = func() ([]byte, error) {
			p, err := f()
			if err != nil {
				return nil, err
			}
			return withFrames(p, fns), nil
		}
	}
	return set
}
