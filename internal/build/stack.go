// Copyright 2026 The OctoGo Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package build

import (
	"maps"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"modernc.org/ogo/internal/octogo"
)

// A goroutine runs on a stack of its own, a slot of the pool the emitted runtime
// keeps in hub RAM, and a slot has the size the C was emitted with: 256 longs unless
// --gostack asked for another. A goroutine holding a table of 512 bytes in a local
// ran past it, and the fence the runtime keeps at the slot's end said so only when
// the goroutine ENDED -- having written over whatever lay beyond, a running
// goroutine's slot among them. The backend's listing has every function's frame and
// every call, so the build reads the stack each goroutine needs off it and compiles
// the same C again with each slot what its goroutines need (compileSized): a slot a
// go statement has to itself what that goroutine needs, every slot of the shared
// pool what the deepest does (octogo.GoSlots). Nothing is asked of the program.
// Until 2026-10-17 a slot was only ever made larger, 256 longs being the least
// any had; a goroutine of the run cases needs about 160, the most of it the panic
// path's formatting.
//
// A frame is what pushregs_ saves, a long for each register it is told to (COUNT_)
// and three of its own, and what `add ptra` reserves past them; a function calling
// no other keeps its return address in the cog's hardware stack and has none. A
// call is `call #name`, and a call through a register is a call of every function
// whose address is taken on its side: the library's calls through a FILE's
// functions reach the library's handlers, the program's calls through a function
// value or a table reach the program's functions. A library function reading ptra
// into a register formats into the memory past it unreserved (the number printer
// does), which is given 256 bytes.
//
// Recursion has no depth a listing can bound, and a build starting such a goroutine
// is refused unless --gostack gives the slots a size: left to the 256 longs a slot
// held by default, it ran past them in silence, the fence saying so only when it
// ended. A recursion is a cycle of direct calls and interface calls, which reach
// what their tables' slots hold (below): an expression tree evaluated through an
// interface on a goroutine, 200 deep, was given what one pass through the cycle
// needs, and a P2-EDGE printed nothing at all. A call through a function value
// reaches what the value's type may hold, as the build's table says
// (octogo.FuncValueClasses): obeam's interpreter calls its BIFs and its instruction
// handlers through two tables of one signature and two defined types, and each
// reaches its own functions. A cycle through any other call through a register is
// walked once, the deepest simple path through
// it: such a call is WIDE, taken to reach every function whose address its side
// takes, so it closes cycles no run makes -- the library's flush calling a FILE's
// function that can reach flush again -- and a recursion only a wide call closes
// goes unseen. A recursion a function reaches by the calls it is known to make is
// one, cycle or not.
//
// A recursion where it may run -- on main's cog, and on a goroutine whose slots
// --gostack sized -- is checked as it runs (compileSized, octogo.StackChecks), and
// the listing says what the checks need: which functions the C checks, the margin
// each check covers -- its function's frame and what its calls take until the next
// check, read off the graph where a checked function calls nothing -- what the panic
// of one needs past them (the reserve), what main needs up to its checks, and the
// recursions no check covers yet.
//
// The program's side was as wide as the program: p2-11's disk cog, whose FAT code
// calls the card through an interface, was charged the deepest path through every
// PDP-11 device method a table holds, 809 longs where 432 are reachable. An
// interface call reaches only the functions its table's slot holds, which the C
// says (octogo.ScanCalls), and a call through a function value what the value's
// type may hold, so a program function whose calls through a register are all
// such calls -- in its own C and in the C of what was inlined into it, the
// functions its C calls by name and its listing does not -- reaches those, where
// the listing agrees: its calls through a register number no more than the calls
// through tables and values the C has there, a call the backend drops as dead
// being one fewer (narrowTargets). Any other function,
// and any that does not agree, reaches every taken function of its side, and what
// the tables and the types may hold says where it recurses.
//
// Until 2026-10-21 a call through a function value was every taken function's for a
// stack's size, the classes read for a recursion alone: a value is the function
// named, or the wrapper the emitter lifts for it -- a method value's, one by
// receiver, and a function of several results' -- and the table named the function.
// A goroutine of a command console calling its commands through a table, beside the
// errors package's wrapping (dom55), was charged every taken function and did not
// fit a slot without --gostack. The table names what the value is since, checked at
// run time over the run cases and the probes' programs: every call through a value
// landed on a function its type's table names. Programs written to break that found
// the one way round a value's type: a pointer to one function type read as a
// pointer to another, through unsafe.Pointer or by a conversion Go allows without
// it, which the table now answers with every function of the signature; before it
// did, a goroutine calling a Handler's deep function as an Op was given 160 longs
// where it needs 460, and printed nothing at all on a P2-EDGE.

// hubRAMBytes is the P2's Hub RAM, which a program's code, data and main stack
// share.
const hubRAMBytes = 512 << 10

// stackScratch is what a function formatting into the memory past ptra may use.
const stackScratch = 256

// cogStartLongs is what the cog's entry takes off the base of the slot before it
// calls the trampoline: _cogstart_C leaves the function and its argument there, and
// the entry reads them and starts the call one long in.
const cogStartLongs = 1

// maxInlineVisits bounds the copies of the functions inlined into one that are read
// for its calls (narrowTargets); past it the function is every taken function's.
const maxInlineVisits = 4096

// maxWalkComponent is the largest component of functions joined by indirect calls
// that is searched path by path, its visited set a bit mask; a larger one is taken
// to need every frame it holds, which no path through it exceeds.
const maxWalkComponent = 20

var (
	stackLabel  = regexp.MustCompile(`^(_\w+)$`)
	stackCount  = regexp.MustCompile(`^\s*mov\s+COUNT_, ##?(\d+)`)
	stackAdd    = regexp.MustCompile(`^\s*add\s+ptra, ##?(-?\d+)`)
	stackPush   = regexp.MustCompile(`^\s*call\s+#pushregs_\s*$`)
	stackCall   = regexp.MustCompile(`^\s*(?:if_\w+\s+)?(?:call|jmp)\s+#(_\w+)`)
	stackHelper = regexp.MustCompile(`^\s*(?:if_\w+\s+)?(?:call|callpa|callpb)\s+#(\w+)`)
	stackICall  = regexp.MustCompile(`^\s*(?:if_\w+\s+)?(?:call|calla|callb)\s+[^#\s]`)
	stackAddr   = regexp.MustCompile(`@(_\w+)`)
	stackRead   = regexp.MustCompile(`^\s*mov\s+\w+, ptra\s*$`)
	stackStatic = regexp.MustCompile(`_\d{4}$`)
	stackTramp  = regexp.MustCompile(`^_ogo_go\d+(?:_\d{4})?$`)
	// cFuncName is a function's definition in the emitted C, a one-line body
	// included: the name before the parameters, no initializer's '=' ahead of it.
	cFuncName = regexp.MustCompile(`(?m)^[A-Za-z_][^=;(\n]*?(\w+)\([^;\n]*\)[A-Za-z_ ]*\{`)
)

type stackFunc struct {
	count    int  // registers pushregs_ saves
	pushes   bool // the function has a frame
	reserve  int  // bytes add ptra reserves, and ptra++ pushes
	scratch  bool // formats into the memory past ptra
	calls    []string
	indirect int // calls through a register
	// helper is a call of a routine of the backend's that is no function of
	// the listing's, a division's, which takes a level of the cog's hardware
	// stack while it runs (hwFrames).
	helper bool
}

// goNeed is what one go statement's goroutine needs: the longs of its stack, -1
// where it recurses, and the function it runs, or where it recurses, as the C
// names it.
type goNeed struct {
	longs int
	name  string
	// atLeast is what the goroutine's chains of direct calls need, in longs, its
	// need unbounded or not, and fn its function by them.
	atLeast int
	fn      string
}

type stackEdge struct {
	to       string
	indirect bool
	// wide is an indirect call taken to reach every function whose address its
	// side takes, which closes cycles no run makes; an interface call reaches
	// what its table's slot holds, and is not wide.
	wide bool
	// recursion is a call to what a table's slot or a function value's type may
	// hold, read for a recursion alone, where the calls are not known to be all
	// the function makes through a register: the stack it takes is read off the
	// wide edges beside it.
	recursion bool
}

// stackNeeds is what a program's stacks need, read from the backend's listing of
// it: the deepest goroutine's in longs, 0 for a program that starts none, each
// goroutine's, and the main cog's in bytes, -1 where recursion through direct calls
// leaves it unbounded.
type stackNeeds struct {
	goLongs   int
	goKnown   bool   // every goroutine's need is bounded
	goName    string // the deepest goroutine's function, as the C names it
	goRecurse string // where the first goroutine of unbounded need recurses, as the C names it
	// goTramps is each goroutine's need by its trampoline, as the C names that.
	goTramps map[string]goNeed
	mainNeed int
	// mainAtLeast is what main's stack needs at the least, in bytes, recursion or
	// not: the deepest chain of direct calls entering each component of them once.
	mainAtLeast int
	// margins is what each stack check the C carries covers, in bytes, by the C
	// name of the function it is in, where no recursion it reaches is unchecked;
	// reserve is what the panic of a check needs.
	margins map[string]int
	reserve int
	// mainCut is what main's stack needs until its checks take over, each
	// checked function charged as its check reads the stack, -1 where a
	// recursion it reaches is not checked.
	mainCut int
	// recMain and recGo are the recursions main's cog and the goroutines reach that
	// no check covers, by the C names of the functions to check.
	recMain, recGo []string
	// goCut is what each goroutine needs until its checks take over, in bytes,
	// each checked function charged as its check reads the stack and the reserve
	// its panic needs, by its trampoline as the C names that; -1 where a recursion it
	// reaches is not checked. goChecked is whether it reaches a check.
	goCut     map[string]int
	goChecked map[string]bool
	// frames are the functions the C is to give a frame, by the names the C
	// gives them, for the cog's hardware stack to hold what each call keeps
	// there (hwFrames); hwDepth is the deepest that stack goes, by the listing's
	// name of where it starts, with them.
	frames  []string
	hwDepth map[string]int
}

// readStackNeeds reads a program's stack needs off the listing the backend wrote
// for it and the C it was compiled from.
func readStackNeeds(listing, c []byte) (r stackNeeds) {
	lines := strings.Split(string(listing), "\n")
	labels := map[string]bool{}
	for _, l := range lines {
		if m := stackLabel.FindStringSubmatch(l); m != nil {
			labels[m[1]] = true
		}
	}
	fns := map[string]*stackFunc{}
	taken := map[string]bool{}
	var cur *stackFunc
	var curName string
	for _, l := range lines {
		if m := stackLabel.FindStringSubmatch(l); m != nil {
			switch {
			case labels[m[1]+"_ret"]:
				cur, curName = &stackFunc{}, m[1]
				fns[m[1]] = cur
				continue
			case cur != nil && m[1] == curName+"_ret":
				cur = nil
				continue
			}
		}
		for _, m := range stackAddr.FindAllStringSubmatch(l, -1) {
			taken[m[1]] = true
		}
		if cur == nil {
			continue
		}
		if m := stackCount.FindStringSubmatch(l); m != nil {
			cur.count, _ = strconv.Atoi(m[1])
		}
		if m := stackAdd.FindStringSubmatch(l); m != nil {
			n, _ := strconv.Atoi(m[1])
			if n < 0 {
				// A frame past 2 GB, wrapped negative by the backend's 32-bit
				// arithmetic: no frame shrinks the stack, and the bound reads it
				// as larger than any Hub RAM.
				n = 1 << 31
			}
			cur.reserve += n
		}
		if strings.Contains(l, "ptra++") {
			cur.reserve += 4
		}
		if stackRead.MatchString(l) {
			cur.scratch = true
		}
		switch m := stackCall.FindStringSubmatch(l); {
		case stackPush.MatchString(l):
			cur.pushes = true
		case m == nil:
			if stackICall.MatchString(l) {
				cur.indirect++
			}
		case labels[m[1]+"_ret"]:
			cur.calls = append(cur.calls, m[1])
		}
		if m := stackHelper.FindStringSubmatch(l); m != nil && !labels[m[1]+"_ret"] && m[1] != "pushregs_" && m[1] != "popregs_" {
			cur.helper = true
		}
	}

	var tramps []string
	for n := range fns {
		if stackTramp.MatchString(n) {
			tramps = append(tramps, n)
		}
	}

	// The program's functions, by the names the C gives them; the listing writes
	// a static one with a number after it.
	own := map[string]bool{}
	for _, m := range cFuncName.FindAllSubmatch(c, -1) {
		own[string(m[1])] = true
	}
	isOwn := func(n string) bool {
		n = strings.TrimPrefix(n, "_")
		return own[n] || own[stackStatic.ReplaceAllString(n, "")]
	}
	var ownTaken, libTaken []string
	for n := range taken {
		switch {
		case fns[n] == nil || stackTramp.MatchString(n):
			// a trampoline's address goes to the cog it starts, never to a call
		case isOwn(n):
			ownTaken = append(ownTaken, n)
		default:
			libTaken = append(libTaken, n)
		}
	}

	names := make([]string, 0, len(fns))
	for n := range fns {
		names = append(names, n)
	}
	sort.Strings(names)
	scan := octogo.ScanCalls(c)
	byCName := map[string]string{}
	for _, n := range names {
		byCName[stackCName(n)] = n
	}
	frame := map[string]int{}
	succ := map[string][]stackEdge{}
	for _, n := range names {
		f := fns[n]
		fr := f.reserve
		if f.pushes {
			fr += 4 * (f.count + 3)
		}
		if f.scratch {
			fr += stackScratch
		}
		frame[n] = fr
		for _, c := range f.calls {
			succ[n] = append(succ[n], stackEdge{to: c})
		}
		if f.indirect != 0 {
			targets, wide := libTaken, true
			var recursion []string
			if isOwn(n) {
				targets = ownTaken
				switch t, known, exact := narrowTargets(n, fns, scan, byCName); {
				case exact:
					targets, wide = t, false
				case known:
					// What the tables and the values' types may hold says
					// where a recursion is; a stack is sized as before, each
					// call reaching every taken function: a listing making
					// more calls through a register than the C does makes one
					// the C read does not account for, and n is still a
					// caller of what the C calls.
					recursion = t
				}
			}
			for _, c := range targets {
				succ[n] = append(succ[n], stackEdge{to: c, indirect: true, wide: wide})
			}
			for _, c := range recursion {
				succ[n] = append(succ[n], stackEdge{to: c, indirect: true, recursion: true})
			}
		}
	}

	g := stackGraphOf(names, fns, succ, frame)
	all, direct, members, recursive, need := g.all, g.direct, g.members, g.recursive, g.need

	// Where main reaches a recursion, need has no answer, and a frame past Hub RAM
	// on the way to it went unasked: a mutant's 512 KB array result, beside a
	// recursive function, built and printed nothing at all. Any chain of direct
	// calls is one the program may make, so the deepest one entering each
	// component once is a bound from below. A goroutine's is what a slot --gostack
	// sizes is held to (goNeed.atLeast). A call through a register reaches one of
	// the functions its table's slot or its value's type may hold, whichever the
	// value holds, so the shallowest of them is a bound from below too, where the
	// C says what each call reaches (siteTargets); a call the C does not say of
	// reaches every function its side takes the address of, which is no chain.
	// Until 2026-12-15 no such call was: a goroutine whose 600-long frame was an
	// interface's method built at --gostack 200 and printed nothing (dom144).
	sited := map[string][][]string{}
	for _, n := range names {
		if fns[n].indirect != 0 && isOwn(n) {
			if calls, ok := siteTargets(n, fns, scan, byCName); ok {
				sited[n] = calls
			}
		}
	}
	least := map[int]int{}
	var atLeast func(string) int
	atLeast = func(n string) int {
		if v, ok := least[direct[n]]; ok {
			return v
		}
		// A cycle back into the component adds nothing, and one through a
		// register into a component on the way to it is answered as far as it
		// has been read: less than it needs, still a bound from below.
		least[direct[n]] = 0
		deep := 0
		for _, m := range members[all[n]] {
			if direct[m] != direct[n] {
				continue
			}
			for _, e := range succ[m] {
				if !e.indirect && direct[e.to] != direct[n] && fns[e.to] != nil {
					deep = max(deep, atLeast(e.to))
				}
			}
			for _, call := range sited[m] {
				low := -1
				for _, t := range call {
					v := 0
					if direct[t] != direct[n] && fns[t] != nil {
						v = atLeast(t)
					}
					if low < 0 || v < low {
						low = v
					}
				}
				deep = max(deep, low)
			}
		}
		v := frame[n] + deep
		least[direct[n]] = v
		return v
	}
	r.goKnown = true
	r.goTramps = map[string]goNeed{}
	sort.Strings(tramps)
	for _, t := range tramps {
		v := need(t)
		// A recursion the goroutine reaches by the calls it is known to make, a
		// function value's to what its type may hold among them.
		through := ""
		if v >= 0 {
			if through = g.recurses(t); through != "" {
				v = -1
			}
		}
		if v < 0 {
			name := through
			if name == "" {
				name = recursingName(t, succ, recursive, need)
			}
			if fc := scan.Funcs[name]; fc != nil && scan.InTable(name) && len(fc.Direct) == 1 {
				name = fc.Direct[0] // the method an interface's thunk calls
			}
			if r.goKnown {
				r.goRecurse = name
			}
			r.goKnown = false
			r.goTramps[stackCName(t)] = goNeed{-1, name, cogStartLongs + (atLeast(t)+3)/4, goroutineName(fns[t].calls, atLeast)}
			continue
		}
		longs, name := cogStartLongs+(v+3)/4, goroutineName(fns[t].calls, need)
		r.goTramps[stackCName(t)] = goNeed{longs, name, cogStartLongs + (atLeast(t)+3)/4, name}
		if longs > r.goLongs {
			r.goLongs, r.goName = longs, name
		}
	}
	r.mainNeed = need("_main")
	if g.recurses("_main") != "" {
		r.mainNeed = -1
	}
	if fns["_main"] != nil {
		r.mainAtLeast = atLeast("_main")
	}

	// The stack checks the C carries (octogo.StackChecks): a function checked as it
	// enters, and one whose only call is of a checked function the backend inlined
	// into it -- an interface's thunk, a method value's wrapper -- which so checks as
	// it enters too. A check covers what its function pushes until the next check:
	// its frame and what its calls need in the graph where a checked function calls
	// nothing, which is the check's margin.
	written, _ := octogo.StackMargins(c)
	inlinedInto := func(cn string) string { // the function inlined into cn, its one call
		fc := scan.Funcs[cn]
		if fc == nil || len(fc.Direct) != 1 || len(fc.Iface) != 0 || len(fc.FV) != 0 || fc.Other != 0 {
			return ""
		}
		// Inlined where cn's listing does not call it, gone from the listing or
		// kept for its other callers. Until 2026-12-15 only the first was, and a
		// recursion through a thunk the method was inlined into, the method kept
		// for a direct call, read as one no check covers (dom144).
		d := fc.Direct[0]
		if f := fns[byCName[cn]]; f != nil {
			for _, c := range f.calls {
				if stackCName(c) == d {
					return ""
				}
			}
		}
		return d
	}
	checked := map[string]string{} // by the listing's name, the function whose margin its check reads
	for _, n := range names {
		cn := stackCName(n)
		if _, ok := written[cn]; ok {
			checked[n] = cn
		} else if d := inlinedInto(cn); d != "" {
			if _, ok := written[d]; ok {
				checked[n] = d
			}
		}
	}
	// The panic is the reserve's, past the margins and left out of them: whatever
	// calls it calls it from no further than a margin past the check before.
	panicFn := byCName["ogo_panic"]
	cg := g
	var cut map[string][]stackEdge
	if len(checked) != 0 {
		cut = map[string][]stackEdge{}
		for n, es := range succ {
			if _, ok := checked[n]; !ok {
				for _, e := range es {
					if e.to != panicFn {
						cut[n] = append(cut[n], e)
					}
				}
			}
		}
		cg = stackGraphOf(names, fns, cut, frame)
	}
	r.margins = map[string]int{}
	for n, fn := range checked {
		deep := 0
		for _, e := range succ[n] {
			if e.to == panicFn {
				continue
			}
			if !e.wide && cg.recurses(e.to) != "" {
				deep = -1 // a recursion no check covers: a function to check, below
				break
			}
			if e.recursion {
				continue
			}
			v := cg.need(e.to)
			if v < 0 {
				deep = -1
				break
			}
			deep = max(deep, v)
		}
		if deep >= 0 {
			r.margins[fn] = max(r.margins[fn], frame[n]+deep)
		}
	}
	if panicFn != "" {
		r.reserve = max(need(panicFn), 0)
	}
	// What a stack needs until its checks take over charges each checked
	// function as its check reads the stack: the check, past the function's
	// frame, passes where the stack holds its margin and the reserve beyond, and
	// one a run reaches on its first pass is to pass wherever the stack has the
	// room the build says it needs. Until 2026-12-15 a checked function was
	// charged its frame alone, and a check whose margin, a bound from above, ran
	// past the end where the run had room panicked "goroutine stack overflow":
	// dom144's recorder, held to 2400 longs, at an interface's thunk deep in its
	// chain.
	charged := maps.Clone(frame)
	for n, cn := range checked {
		charged[n] += r.margins[cn]
	}
	r.mainCut = -1
	if fns["_main"] != nil && cg.recurses("_main") == "" {
		r.mainCut = cg.need("_main")
		if cut != nil {
			r.mainCut = stackGraphOf(names, fns, cut, charged).need("_main")
		}
	}
	// The recursions no check covers, reached from main's cog and from the
	// goroutines', by the functions to check: the program's own, an interface's
	// thunk by the method inlined into it.
	// A recursion of the calls known to make, a function value's included, is
	// asked of the calls known to be made; one of direct and interface calls is
	// asked of every call, as before.
	uncovered := func(roots []string) (to []string) {
		add := func(n string) {
			cn := stackCName(n)
			if d := inlinedInto(cn); d != "" {
				cn = d
			} else if fc := scan.Funcs[cn]; fc != nil && len(fc.Direct) == 1 && len(fc.Iface) == 0 && len(fc.FV) == 0 && fc.Other == 0 && scan.InTable(cn) {
				// A thunk calling its method, the recursion's way: the
				// method's check is on it. One calling through a table, a
				// method promoted from an embedded interface, has its own
				// (octogo's thunkStackCheck).
				cn = fc.Direct[0]
			}
			if !slices.Contains(to, cn) {
				to = append(to, cn)
			}
		}
		for _, known := range []bool{false, true} {
			seen := map[string]bool{}
			var walk func(string)
			walk = func(n string) {
				if seen[n] || fns[n] == nil {
					return
				}
				seen[n] = true
				if (known && cg.recursion[n] || !known && cg.recursive[n]) && isOwn(n) {
					add(n)
				}
				for _, e := range succ[n] {
					if known && !e.wide || !known && !e.recursion {
						walk(e.to)
					}
				}
			}
			for _, n := range roots {
				walk(n)
			}
		}
		sort.Strings(to)
		return to
	}
	r.recMain = uncovered([]string{"_main"})
	r.recGo = uncovered(tramps)
	// A goroutine in a slot --gostack sizes is held to what it needs until its
	// checks take over, as main's stack is (mainCut): its calls through a
	// register reach what their tables and values may hold, and the deepest of
	// those is what the listing says the goroutine needs. Until 2026-12-15 only
	// what its chains of direct calls need was (goNeed.atLeast), and a goroutine
	// whose 600-long frame was an interface's method of two built at --gostack
	// 200 and printed nothing; a check at the entry of each function a call
	// through a register may reach was measured instead, and it panicked where
	// the program ran, at 2384 longs where dom144's recorder needs 2369 to 2384,
	// a check's margin and the panic's reserve being bounds from above.
	//
	// What it needs is read off a graph of its own: a checked function charged
	// as its check reads the stack, and the panic of its check, the reserve the C keeps free for it, and a
	// library function's calls through a register left to the library, as the
	// floor leaves them, each taken to reach every library function whose
	// address is taken (stackEdge.wide).
	pcut, pf := map[string][]stackEdge{}, maps.Clone(charged)
	for _, n := range names {
		if _, ok := checked[n]; ok {
			pf[n] += r.reserve
			continue
		}
		for _, e := range succ[n] {
			if !e.indirect || isOwn(n) {
				pcut[n] = append(pcut[n], e)
			}
		}
	}
	pg := stackGraphOf(names, fns, pcut, pf)
	r.goCut, r.goChecked = map[string]int{}, map[string]bool{}
	for _, t := range tramps {
		seen := map[string]bool{}
		var reaches func(string) bool
		reaches = func(n string) bool {
			if seen[n] || fns[n] == nil {
				return false
			}
			seen[n] = true
			if _, ok := checked[n]; ok {
				return true
			}
			for _, e := range pcut[n] {
				if reaches(e.to) {
					return true
				}
			}
			return false
		}
		r.goCut[stackCName(t)], r.goChecked[stackCName(t)] = pg.need(t), reaches(t)
	}
	r.frames, r.hwDepth = hwFrames(names, fns, succ, g, isOwn, panicFn, append([]string{"_main"}, tramps...))
	return r
}

// stackGraph is what the stacks of a call graph need: need answers the bytes a call
// of a function may take, its frame and what it calls, -1 where a recursion leaves
// that unbounded.
type stackGraph struct {
	all, direct map[string]int // each function's component, over every call and over the direct ones
	members     map[int][]string
	recursive   map[string]bool // on a cycle of direct and interface calls
	need        func(string) int
	// recursion is a function on a cycle of the calls known to be made: direct,
	// interface and function value calls (stackEdge.recursion). recurses names, as
	// the C does, the first such function a function reaches by those calls, ""
	// for none.
	recursion map[string]bool
	recurses  func(string) string
	// known is each function's component over the calls known to be made,
	// every call but a wide one.
	known map[string]int
}

// stackGraphOf is the stacks the functions names, of the listing fns, need, by the
// calls succ and the frames frame.
func stackGraphOf(names []string, fns map[string]*stackFunc, succ map[string][]stackEdge, frame map[string]int) stackGraph {
	// A stack is sized by the calls a recursion edge is beside (stackEdge.recursion),
	// so everything but recursion and recurses reads without them.
	all := stackComponents(names, succ, func(e stackEdge) bool { return !e.recursion })
	direct := stackComponents(names, succ, func(e stackEdge) bool { return !e.indirect })
	precise := stackComponents(names, succ, func(e stackEdge) bool { return !e.wide && !e.recursion })
	members := map[int][]string{}
	preciseSize := map[int]int{}
	for _, n := range names {
		members[all[n]] = append(members[all[n]], n)
		preciseSize[precise[n]]++
	}
	recursive := map[string]bool{}
	for _, n := range names {
		if preciseSize[precise[n]] > 1 {
			recursive[n] = true
		}
		for _, e := range succ[n] {
			if !e.wide && !e.recursion && e.to == n {
				recursive[n] = true
			}
		}
	}
	known := stackComponents(names, succ, func(e stackEdge) bool { return !e.wide })
	knownSize := map[int]int{}
	for _, n := range names {
		knownSize[known[n]]++
	}
	recursion := map[string]bool{}
	for _, n := range names {
		if knownSize[known[n]] > 1 {
			recursion[n] = true
		}
		for _, e := range succ[n] {
			if !e.wide && e.to == n {
				recursion[n] = true
			}
		}
	}
	reaches := map[string]string{}
	var recurses func(string) string
	recurses = func(n string) string {
		if r, ok := reaches[n]; ok {
			return r
		}
		reaches[n] = "" // a cycle met again is answered where it began
		r := ""
		if recursion[n] {
			r = stackStatic.ReplaceAllString(strings.TrimPrefix(n, "_"), "")
		}
		for _, e := range succ[n] {
			if r != "" {
				break
			}
			if !e.wide {
				r = recurses(e.to)
			}
		}
		reaches[n] = r
		return r
	}

	memo := map[string]int{}
	var need func(string) int
	// external is the deepest stack below u through a call leaving u's component.
	external := func(u string) int {
		deep := 0
		for _, e := range succ[u] {
			if e.recursion || all[e.to] == all[u] {
				continue
			}
			v := need(e.to)
			if v < 0 {
				return -1
			}
			deep = max(deep, v)
		}
		return deep
	}
	within := func(n string) int {
		// A recursion n reaches by the calls it is known to make is a recursion,
		// cycle or not; one it reaches only through a wide call is walked once,
		// as the cycle is.
		reach, seen := []string{n}, map[string]bool{n: true}
		for len(reach) != 0 {
			u := reach[len(reach)-1]
			reach = reach[:len(reach)-1]
			if recursive[u] {
				return -1
			}
			for _, e := range succ[u] {
				if !e.wide && !e.recursion && all[e.to] == all[n] && !seen[e.to] {
					seen[e.to] = true
					reach = append(reach, e.to)
				}
			}
		}
		m := members[all[n]]
		ext := map[string]int{}
		for _, u := range m {
			v := external(u)
			if v < 0 {
				return -1
			}
			ext[u] = v
		}
		if len(m) > maxWalkComponent {
			sum, deep := 0, 0
			for _, u := range m {
				sum += frame[u]
				deep = max(deep, ext[u])
			}
			return sum + deep
		}
		idx := map[string]int{}
		for i, u := range m {
			idx[u] = i
		}
		type state struct {
			u   int
			vis uint32
		}
		dp := map[state]int{}
		var walk func(u int, vis uint32) int
		walk = func(u int, vis uint32) int {
			k := state{u, vis}
			if v, ok := dp[k]; ok {
				return v
			}
			deep := ext[m[u]]
			for _, e := range succ[m[u]] {
				if j, in := idx[e.to]; in && !e.recursion && vis&(1<<j) == 0 {
					deep = max(deep, walk(j, vis|1<<j))
				}
			}
			dp[k] = frame[m[u]] + deep
			return dp[k]
		}
		return walk(idx[n], 1<<idx[n])
	}
	need = func(n string) int {
		if v, ok := memo[n]; ok {
			return v
		}
		if fns[n] == nil {
			return 0
		}
		v := -1
		switch {
		case recursive[n]:
		case len(members[all[n]]) == 1:
			if v = external(n); v >= 0 {
				v += frame[n]
			}
		default:
			v = within(n)
		}
		memo[n] = v
		return v
	}

	return stackGraph{all: all, direct: direct, members: members, recursive: recursive, need: need, recursion: recursion, recurses: recurses, known: known}
}

// stackCName is the name the C gives the function the listing names n: without the
// listing's underscore, and without the number it gives a static function.
func stackCName(n string) string {
	return stackStatic.ReplaceAllString(strings.TrimPrefix(n, "_"), "")
}

// narrowTargets answers the functions the interface calls and the calls through
// function values of the program function n may reach, and known false where that
// is not known. The C read is n's own and that of every function it calls by name
// that n's listing does not call -- inlined into it, or gone -- the tables must hold
// something in each slot called, or the C have no table that could, which reaches
// nothing (octogo.CallScan.Targets), and the build's table must say what each type
// of value may hold (octogo.FuncValueClasses). exact says they are all the calls n
// makes through a register: every call in that C is by name, through a table or
// through a value spelled with its type (no Other), and n's listing makes no more
// calls through a register than the C makes through tables and values. The caller
// reads the targets for a recursion alone unless they are exact; anything else is
// the caller's every-taken-function.
//
// Fewer was not exact until 2026-11-12 (dom113): the backend drops a call in a
// branch it finds dead, `if u < 0` of a uint32, which the C still makes, and a
// frame parser read so was every taken function's -- a recursion's margin 4040
// bytes too large, a false stack overflow on the board. A call through a register
// in n's listing is n's own, or a copy's of a function inlined into it: one the
// listing does not call is read here, and one it calls is a callee of n's, its
// calls through a register reached through its frame, a copy in n reaching what
// the function does and less deep.
func narrowTargets(n string, fns map[string]*stackFunc, scan *octogo.CallScan, byCName map[string]string) (targets []string, known, exact bool) {
	sites, values, other, ok := cCalls(n, fns, scan)
	if !ok {
		return nil, false, false
	}
	have := map[string]bool{}
	add := func(fs []string) bool {
		for _, fn := range fs {
			ln, ok := byCName[fn]
			if !ok {
				return false
			}
			if !have[ln] {
				have[ln] = true
				targets = append(targets, ln)
			}
		}
		return true
	}
	for _, site := range sites {
		fs, ok := scan.Targets(site)
		if !ok || !add(fs) {
			return nil, false, false
		}
	}
	for _, ct := range values {
		fs, ok := scan.FuncValueTargets(ct)
		if !ok || !add(fs) {
			return nil, false, false
		}
	}
	sort.Strings(targets)
	return targets, true, other == 0 && fns[n].indirect <= len(sites)+len(values)
}

// siteTargets answers what each call the program function n makes through a
// register may reach, a call by the listing's names of its targets, where the
// C's calls are the listing's: every one through a table or a value spelled with
// its type, and as many as the listing makes. Fewer is no answer: the backend
// drops a call in a branch it finds dead (narrowTargets), and which call is gone
// the C does not say.
func siteTargets(n string, fns map[string]*stackFunc, scan *octogo.CallScan, byCName map[string]string) (calls [][]string, ok bool) {
	sites, values, other, ok := cCalls(n, fns, scan)
	if !ok || other != 0 || fns[n].indirect != len(sites)+len(values) {
		return nil, false
	}
	add := func(fs []string, ok bool) bool {
		if !ok {
			return false
		}
		var call []string
		for _, fn := range fs {
			ln, ok := byCName[fn]
			if !ok {
				return false
			}
			call = append(call, ln)
		}
		calls = append(calls, call)
		return true
	}
	for _, site := range sites {
		if !add(scan.Targets(site)) {
			return nil, false
		}
	}
	for _, ct := range values {
		if !add(scan.FuncValueTargets(ct)) {
			return nil, false
		}
	}
	return calls, true
}

// cCalls answers the calls through a register the C of the program function n
// makes: n's own and those of every function it calls by name that n's listing
// does not call -- inlined into it, or gone -- by the interface site and by the
// function value's C type, and other the rest; ok is false where the C does not
// say.
func cCalls(n string, fns map[string]*stackFunc, scan *octogo.CallScan) (sites []octogo.IfaceSite, values []string, other int, ok bool) {
	f, cn := fns[n], stackCName(n)
	if scan.Funcs[cn] == nil {
		return nil, nil, 0, false
	}
	listed := map[string]bool{}
	for _, c := range f.calls {
		listed[stackCName(c)] = true
	}
	// A function inlined twice brings its calls twice: visited once, a function
	// calling `Eval` in two places, which calls through a table, was read as
	// making one such call where its listing makes two, and was every taken
	// function's -- an expression evaluator's recursion through `evAdd` went
	// unseen. A function met again on the way to itself is no inlined copy.
	on, visits := map[string]bool{}, 0
	var visit func(string)
	visit = func(name string) {
		if on[name] || visits > maxInlineVisits {
			visits = maxInlineVisits + 1
			return
		}
		on[name] = true
		visits++
		fc := scan.Funcs[name]
		sites, values, other = append(sites, fc.Iface...), append(values, fc.FV...), other+fc.Other
		for _, d := range fc.Direct {
			if !listed[d] && scan.Funcs[d] != nil {
				visit(d)
			}
		}
		delete(on, name)
	}
	visit(cn)
	if visits > maxInlineVisits {
		return nil, nil, 0, false
	}
	return sites, values, other, true
}

// goroutineName is the function a trampoline starts, the one of its direct calls
// whose stack is deepest, with the listing's underscore and number taken off; ""
// where it calls the function through a register, a function value started.
func goroutineName(calls []string, need func(string) int) string {
	name, deep := "", -1
	for _, c := range calls {
		if strings.HasPrefix(c, "_ogo_cog_done") {
			continue
		}
		if v := need(c); v > deep {
			name, deep = c, v
		}
	}
	return stackStatic.ReplaceAllString(strings.TrimPrefix(name, "_"), "")
}

// recursingName names where a goroutine whose need is unbounded recurses: the
// first recursive function on a way from its trampoline, tramp, to one.
func recursingName(tramp string, succ map[string][]stackEdge, recursive map[string]bool, need func(string) int) string {
	seen := map[string]bool{}
	var walk func(string) string
	walk = func(n string) string {
		if recursive[n] {
			return stackStatic.ReplaceAllString(strings.TrimPrefix(n, "_"), "")
		}
		seen[n] = true
		for _, e := range succ[n] {
			if !seen[e.to] && need(e.to) < 0 {
				if r := walk(e.to); r != "" {
					return r
				}
			}
		}
		return ""
	}
	return walk(tramp)
}

// stackComponents numbers the strongly connected components of the call graph,
// over the edges it is asked to follow (Tarjan's algorithm).
func stackComponents(names []string, succ map[string][]stackEdge, follow func(stackEdge) bool) map[string]int {
	index, low := map[string]int{}, map[string]int{}
	on := map[string]bool{}
	var stack []string
	comp := map[string]int{}
	next, ncomp := 0, 0
	var visit func(string)
	visit = func(v string) {
		index[v], low[v] = next, next
		next++
		stack = append(stack, v)
		on[v] = true
		for _, e := range succ[v] {
			if !follow(e) {
				continue
			}
			if _, seen := index[e.to]; !seen {
				visit(e.to)
				low[v] = min(low[v], low[e.to])
			} else if on[e.to] {
				low[v] = min(low[v], index[e.to])
			}
		}
		if low[v] == index[v] {
			for {
				w := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				on[w] = false
				comp[w] = ncomp
				if w == v {
					break
				}
			}
			ncomp++
		}
	}
	for _, n := range names {
		if _, seen := index[n]; !seen {
			visit(n)
		}
	}
	return comp
}
