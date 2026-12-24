// Copyright 2026 The OctoGo Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package octogo

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

// boardBaud is the user baud rate of flexcc-emitted P2 programs (loadp2's default
// 115200 garbles them). It mirrors loadp2.DefaultUserBaud, duplicated
// here to avoid importing that package (which pulls in the large transpiled
// loader) into the checker's test binary.
const boardBaud = 230400

// boardCaseTimeout bounds one program's load + run + capture. A load is ~0.6 s
// and the programs finish instantly, so a match normally lands in ~2 s; the slack
// covers serial latency and the concurrency rendezvous cases. A case that never
// matches waits the whole window.
const boardCaseTimeout = 12 * time.Second

// boardAttempts is how many times a case is loaded before it is failed, to ride
// out the occasional dropped serial handshake. A miscompile prints the same wrong
// output on every attempt, so retries only absorb transient flakes.
const boardAttempts = 3

// TestTargetBuild compiles every emitRunCases program with the real backend --
// `ogo build`, so checker -> C -> flexcc -> P2 binary, the path a user runs. It
// only compiles: running the programs is TestOnBoard's job and needs hardware.
//
// It exists because TestEmitCRun's host C compiler is not a stand-in for flexcc.
// The two disagree on what they accept, not just on what they warn about: flexcc
// cannot lower a compound literal of a struct that has an array field, so `b :=
// B{}` compiled cleanly on the host and failed for the target with "Unable to
// multiply assign this target", naming C the user never wrote. Nothing caught that
// until a board happened to be plugged in. This test needs no board, so the whole
// class of target-only compile break now fails in the default `go test ./...`.
func TestTargetBuild(t *testing.T) {
	ogo := buildOgoCLI(t)
	for _, test := range emitRunCases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel() // separate processes, so the builds are independent
			dir := t.TempDir()
			if err := boardBuild(ogo, dir, "prog", test.src, filepath.Join(dir, "prog.binary"), test.backendWarning); err != nil {
				t.Errorf("%v", err)
			}
		})
	}
}

// TestTargetBuildMultiPkg compiles a program that spans packages with the real
// backend. The single-file corpus says nothing about a package boundary, and that
// boundary is where the lowering is about nothing but names: every top-level symbol
// is mangled into its package's namespace and the whole program becomes one
// translation unit.
func TestTargetBuildMultiPkg(t *testing.T) {
	ogo := buildOgoCLI(t)
	dir := t.TempDir()
	if err := boardBuildTree(ogo, dir, multiPkgProgram, filepath.Join(dir, "prog.binary"), ""); err != nil {
		t.Errorf("%v", err)
	}
}

// TestOnBoardMultiPkg runs the multi-package program on real hardware, which
// TestTargetBuildMultiPkg only compiles. The two are the pair TestTargetBuild and
// TestOnBoard are: compiling proves flexcc accepts the emitted C, running proves it
// lowered it to what the program means.
func TestOnBoardMultiPkg(t *testing.T) {
	port := os.Getenv("OGO_BOARD_PORT")
	if port == "" {
		t.Skip("set OGO_BOARD_PORT (e.g. /dev/ttyUSB0) to run the on-board tests")
	}
	ogo := buildOgoCLI(t)
	dir := t.TempDir()
	bin := filepath.Join(dir, "prog.binary")
	if err := boardBuildTree(ogo, dir, multiPkgProgram, bin, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	for attempt := 1; ; attempt++ {
		out, matched := boardLoad(ogo, port, bin, multiPkgWant)
		if matched {
			return
		}
		if attempt == boardAttempts {
			t.Errorf("board output did not contain %q after %d attempts\ngot:\n%s", multiPkgWant, boardAttempts, out)
			return
		}
		boardRetry(t, attempt, "", out)
	}
}

// smithSeeds is how many fuzzer-generated programs the target tests take. Each is
// a full flexcc build (and, on a board, a load), so this is a sample of the corpus
// TestOracle runs on the host, not the whole of it. A board seed costs about 1.3 s,
// which is what bounds this: the rest of the on-board suite takes about 3.5 min and
// this should stay a small part of that.
//
// Swept to 160 seeds on a P2-EDGE after the two optimizer passes behind the backend
// defects were turned off (see internal/build): 320 subtests, no failure and no
// skip. Widen it again to hunt -- that sweep is how both defects were found.
//
// SWEPT TO 400 ON 2026-08-09/10, AND SEEDS 74 AND 323 FAIL ON THE BOARD. They are
// TWO defects, not one, and only one of them is ours to wait on:
//
//   - Seed 74 is a division by a CONSTANT miscompiled next to a never-taken call.
//     Reduced to 25 lines in doc/const-divide-miscompile.c. The pinned backend gets
//     it wrong and spin2cpp MASTER GETS IT RIGHT, so it is already fixed upstream
//     and there is nothing to report -- what would clear it here is regenerating
//     internal/flexcc once a release carries the fix.
//   - Seed 323 is an unwritten local array element meeting a general multiply.
//     Reduced to EIGHT lines in doc/array-multiply-miscompile.c. Master is wrong
//     too, so it is live upstream and is the one to report. It is close kin to
//     flexprop issue 103 and strictly simpler than that one -- no call, no global
//     -- and the #103 fix does not cover it: master corrects #103's reproducer and
//     not this. REPORTED as flexprop issue 105 on 2026-08-11.
//
// Both compute the wrong checksum on a P2 and the right one on the host, so the
// emitted C is right and the target's compiler is not; the compiler at 7113ce0
// miscompiles both identically, so they predate the work that found them. To
// reproduce either:
//
//	ogo smith -seed 74 > prog.ogo    # then strip the checksum guard, print the
//	                                 # value, and compare host against board
//
// What is known, from building the emitted C directly with a ~15-line driver
// calling flexcc.Main, which lets any flags be tried in about ten seconds each:
//
//   - -O0 computes both correctly, so it is the optimizer.
//   - Seed 74 is corrected by -Ono-regs; seed 323 is NOT -- it merely changes to a
//     DIFFERENT wrong value. That difference is what first suggested two defects,
//     and testing against master confirmed it.
//   - No cheaper single pass helps: no-local-reuse, no-cse, no-const,
//     no-aggressive-mem, no-remove-dead, no-branch-convert, no-tail-calls,
//     no-loop-basic, no-loop-reduce, no-inline-single and
//     no-merge-duplicate-functions each leave seed 74 wrong.
//   - -Ono-regs is not adoptable anyway: it was measured at 68% more code (see
//     internal/build), and it does not fix seed 323.
//   - Both are HEISENBUGS. Printing the operands of the expression that diverges
//     makes them compute correctly, so they cannot be watched -- reduce with a
//     delta debugger over "gcc output != board output", never by adding prints.
//
// smithSeeds stays at 24 so this suite remains a fast, green sample. The failing
// seeds are NOT excused here: excusing a backend defect in outgrewCog is exactly
// what was removed so a recurrence fails loudly, and the same reasoning applies to
// a skip list. They are recorded here instead, to be picked up deliberately.
const smithSeeds = 24

// outgrewCog reports whether a build failed because the program does not fit the
// cog's code window -- "fit 480 failed: pc is 493" from the assembler -- or the
// backend's budget of local registers for one function, "Internal error exceeded
// local register limit", which is the same overflow met a step earlier: seed 1249's
// main hits the second, and with the small-function inliner off, which moves those
// locals back out of main, the first.
//
// It is the ONLY build failure a generated program may be excused. A backend
// defect used to be excused here too, until the optimizer passes behind it were
// turned off (see internal/build); with them off a recurrence has to fail loudly,
// which is the point of not keeping the excuse around.
//
// That is a property of the target, not a defect: a generated program is one very
// long main, and past some size it no longer fits. It bounds how much the
// generator may add rather than saying anything is wrong, so a seed that hits it
// is skipped and reported as skipped. A hand-written case must never hit it, which
// is why this is not in boardBuild.
func outgrewCog(err error) bool {
	msg := err.Error()
	return strings.Contains(msg, "fit 480 failed") || strings.Contains(msg, "exceeded local register limit")
}

// smithProgram generates one fuzzer program by running the `ogo smith` subcommand.
//
// Going through the CLI rather than importing the generator is what keeps this
// test here at all: internal/smith imports this package, so an import of it from
// package octogo's own tests would be a cycle.
func smithProgram(t *testing.T, ogo string, seed int) string {
	t.Helper()
	var out, errb bytes.Buffer
	cmd := exec.Command(ogo, "smith", "-seed", strconv.Itoa(seed))
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		t.Fatalf("ogo smith -seed %d: %v\n%s", seed, err, errb.String())
	}
	return out.String()
}

// TestTargetBuildSmith compiles fuzzer-generated programs with the real backend.
//
// TestOracle proves the generated program computes what the generator predicted,
// but it compiles with the host C compiler, which is not flexcc: the two have been
// observed to disagree on what they accept, not just on what they warn about. A
// generated program is also unlike anything in the hand-written corpus -- deeply
// nested, wide expressions, many names -- so it is the one thing likely to find a
// backend limit nobody wrote a case for.
func TestTargetBuildSmith(t *testing.T) {
	ogo := buildOgoCLI(t)
	for seed := 1; seed <= smithSeeds; seed++ {
		t.Run(strconv.Itoa(seed), func(t *testing.T) {
			t.Parallel()
			src := smithProgram(t, ogo, seed)
			dir := t.TempDir()
			if err := boardBuild(ogo, dir, "prog", src, filepath.Join(dir, "prog.binary"), ""); err != nil {
				if outgrewCog(err) {
					t.Skip(err.Error())
				}
				t.Errorf("%v\n--- program ---\n%s", err, src)
			}
		})
	}
}

// TestOnBoardSmith runs fuzzer-generated programs on real hardware.
//
// This is the oracle closing its last gap. A generated program self-checks a
// running checksum the generator computed as it emitted the code, so a wrong
// answer anywhere in the chain -- this compiler, flexcc, or the P2 itself --
// panics instead of printing OctoSmith OK. Until now that check only ever ran
// against the host shim, so it said nothing about the target, which is the only
// machine the language is for.
func TestOnBoardSmith(t *testing.T) {
	port := os.Getenv("OGO_BOARD_PORT")
	if port == "" {
		t.Skip("set OGO_BOARD_PORT (e.g. /dev/ttyUSB0) to run the on-board tests")
	}
	ogo := buildOgoCLI(t)
	const want = "OctoSmith OK"
	for seed := 1; seed <= smithSeeds; seed++ {
		t.Run(strconv.Itoa(seed), func(t *testing.T) {
			src := smithProgram(t, ogo, seed)
			dir := t.TempDir()
			bin := filepath.Join(dir, "prog.binary")
			if err := boardBuild(ogo, dir, "prog", src, bin, ""); err != nil {
				if outgrewCog(err) {
					t.Skip(err.Error())
				}
				t.Fatalf("build: %v", err)
			}
			for attempt := 1; ; attempt++ {
				out, matched := boardLoad(ogo, port, bin, want)
				if matched {
					return
				}
				// A checksum failure is a miscompile, not a flaky serial line, so
				// report it at once rather than retrying it boardAttempts times --
				// and so is a call count gone wrong, a call run twice or not at all.
				if strings.Contains(out, "Checksum Failure") || strings.Contains(out, "Call Count Failure") {
					t.Errorf("the generated program's checksum or call count did not hold ON THE BOARD "+
						"(it holds on the host, so this is the backend or the target)\ngot:\n%s"+
						"\n--- program ---\n%s", out, src)
					return
				}
				if attempt == boardAttempts {
					t.Errorf("board output did not contain %q after %d attempts\ngot:\n%s"+
						"\n--- program ---\n%s", want, boardAttempts, out, src)
					return
				}
				boardRetry(t, attempt, "", out)
			}
		})
	}
}

// TestTargetBuildFlags compiles the same corpus in the other two configurations
// `ogo build` offers. --unchecked emits different C -- an index, a divisor and a
// shift count lose their guards, and a helper that carried one loses that branch --
// and --release changes what a panic does. Each can break on its own, and every
// other target test builds with neither.
func TestTargetBuildFlags(t *testing.T) {
	ogo := buildOgoCLI(t)
	for _, flag := range []string{"--unchecked", "--release"} {
		t.Run(flag, func(t *testing.T) {
			for _, test := range emitRunCases {
				t.Run(test.name, func(t *testing.T) {
					t.Parallel()
					dir := t.TempDir()
					if err := boardBuild(ogo, dir, "prog", test.src, filepath.Join(dir, "prog.binary"), test.backendWarning, flag); err != nil {
						t.Errorf("%v", err)
					}
				})
			}
		})
	}
}

// TestTargetGoStack pins the flag that moves a goroutine's stack. The default is
// what every other target-build test uses, so what is checked here is that the flag
// is accepted at its bounds, refused outside them, and that a program built with it
// still builds for the board.
//
// What it cannot check without hardware is the part that matters -- that the deeper
// stack is actually deeper -- which is measured on a P2-EDGE instead: a goroutine
// recursing 400 deep panics "goroutine stack overflow" at the default and returns
// cleanly at 2048.
func TestTargetGoStack(t *testing.T) {
	ogo := buildOgoCLI(t)
	// A goroutine that prints needs more than the least slot by its chains of
	// direct calls, which --gostack is held to: at 64 it ran past its slot.
	const prints = "func w() { println(1) }\n\nfunc main() { go w() }\n"
	const counts = "var x int\n\nfunc w() { x++ }\n\nfunc main() { go w() }\n"
	for _, test := range []struct{ name, src, arg, wantErr string }{
		{arg: "64", src: counts},
		{arg: "256"},
		{arg: "8192"},
		{arg: "63", wantErr: "must be between 64 and 8192"},
		{arg: "8193", wantErr: "must be between 64 and 8192"},
		{arg: "many", wantErr: "wants a number of longs"},
		{name: "64 for a print", arg: "64", wantErr: "the goroutine started at prog.ogo:3, w, needs a stack of at least"},
	} {
		name, src := test.name, test.src
		if name == "" {
			name = test.arg
		}
		if src == "" {
			src = prints
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			err := boardBuild(ogo, dir, "prog", src, filepath.Join(dir, "prog.binary"), "", "--gostack", test.arg)
			switch {
			case test.wantErr == "":
				if err != nil {
					t.Errorf("--gostack %s: %v", test.arg, err)
				}
			case err == nil:
				t.Errorf("--gostack %s was accepted; want %q", test.arg, test.wantErr)
			case !strings.Contains(err.Error(), test.wantErr):
				t.Errorf("--gostack %s: %v, want %q", test.arg, err, test.wantErr)
			}
		})
	}
}

// buildOgoCLI builds the ogo command once for a test to shell out to.
func buildOgoCLI(t *testing.T) string {
	t.Helper()
	ogo := filepath.Join(t.TempDir(), "ogo")
	if out, err := exec.Command("go", "build", "-o", ogo, "modernc.org/ogo").CombinedOutput(); err != nil {
		t.Fatalf("go build ogo: %v\n%s", err, out)
	}
	return ogo
}

// TestOnBoard runs the emitRunCases table on a real Propeller 2 board: for each
// program it drives `ogo build` (checker -> C -> flexcc -> .binary) and then `ogo
// loadp2 -t` to load and run it, and checks the serial output. It is the hardware
// counterpart of TestEmitCRun, which exercises the same table on the host through
// a C compiler and the pthread shim.
//
// It is skipped unless OGO_BOARD_PORT names the board's serial port, so the
// default `go test ./...` (including on the board machine and in CI) never touches
// hardware:
//
//	OGO_BOARD_PORT=/dev/ttyUSB0 go test ./internal/octogo/ -run TestOnBoard -v
//
// The loader talks to one board at a time, so the cases run sequentially. Loads
// are RAM loads (non-destructive); each resets the P2, so cases do not interfere.
func TestOnBoard(t *testing.T) {
	port := os.Getenv("OGO_BOARD_PORT")
	if port == "" {
		t.Skip("set OGO_BOARD_PORT (e.g. /dev/ttyUSB0) to run the on-board tests")
	}

	// Build the ogo CLI once; the cases shell out to it for build and load. A
	// subprocess isolates loadp2, which drives the real serial port and terminal
	// and keeps global state, and lets a hung load be killed by timeout.
	ogo := buildOgoCLI(t)

	// Preflight: confirm the board answers before running the whole table, so a
	// disconnected or unpowered board fails fast with a clear message instead of
	// timing out on every case.
	dir := t.TempDir()
	preflight := filepath.Join(dir, "preflight.binary")
	if err := boardBuild(ogo, dir, "preflight", "func main() { println(\"OGO-PREFLIGHT-OK\") }\n", preflight, ""); err != nil {
		t.Fatalf("preflight build: %v", err)
	}
	if out, matched := boardLoad(ogo, port, preflight, "OGO-PREFLIGHT-OK"); !matched {
		t.Fatalf("board not responding on %s (is the P2-EDGE connected, powered, and the port right?)\ncaptured:\n%s", port, out)
	}

	for _, test := range emitRunCases {
		t.Run(test.name, func(t *testing.T) {
			// main.ogo, as the host runs name it: a test's message names its file.
			bin := filepath.Join(dir, "prog.binary")
			if err := boardBuild(ogo, dir, "main", test.src, bin, test.backendWarning); err != nil {
				t.Fatalf("build: %v", err)
			}
			// A panic case aborts through ogo_panic, which prints "panic: <msg>"
			// on the serial line and halts the cog; any other case must print its
			// expected output. A panic case's output is read on for a moment past
			// "panic:", for the rest of its line, and held to contain the case's
			// want, as TestEmitCRun holds the host's. Read as far as "panic:" alone,
			// a print that wrote a part of its line before its argument panicked
			// passed on the board, and so did DIFFERENCES.md's program printing
			// what Go does not, and a panic's string written past its end.
			stop, grace := test.want, time.Duration(0)
			if test.panics {
				stop, grace = "panic:", 500*time.Millisecond
			}
			// The serial load is occasionally flaky (a dropped handshake makes
			// loadp2 exit early), so retry a no-match a couple of times. A real
			// miscompile is deterministic -- it prints the same wrong output every
			// time -- so retries never mask one, they only absorb transient hiccups.
			var out string
			var matched bool
			for attempt := 0; attempt < boardAttempts && !matched; attempt++ {
				if attempt > 0 {
					boardRetry(t, attempt, "", out)
				}
				out, matched = boardLoadGrace(ogo, port, bin, stop, grace)
				if test.panics {
					matched = matched && strings.Contains(stripTestTimes(out), test.want)
				}
			}
			if !matched {
				what := strconv.Quote(test.want)
				if test.panics {
					what = "a panic, and " + what
				}
				t.Errorf("board output did not contain %s after %d attempts\ngot:\n%s", what, boardAttempts, out)
			}
		})
	}
}

// boardBuild writes src to <dir>/<name>.ogo and compiles it to a P2 binary at out
// with `ogo build`. Checks are left on (the default), so the panic cases trap.
//
// A successful build that printed anything is also a failure, unless what it
// printed contains allowWarning. The C backend warns where it ought to refuse --
// it takes a duplicate declaration in one block, says "Redefining x", ignores the
// second and builds -- so a diagnostic it emits is the only sign that the emitted
// C is wrong in a way the exit status will not show. A clean build is silent, so
// anything at all is worth reading.
func boardBuild(ogo, dir, name, src, out, allowWarning string, flags ...string) error {
	srcFile := filepath.Join(dir, name+".ogo")
	if err := os.WriteFile(srcFile, []byte(src), 0o644); err != nil {
		return err
	}
	return boardBuildPaths(ogo, out, allowWarning, flags, srcFile)
}

// boardBuildTree writes a whole program -- a main package plus the packages it
// imports, keyed by path relative to dir -- and builds the directory, which is how
// `ogo build` is given a multi-package program.
func boardBuildTree(ogo, dir string, files map[string]string, out, allowWarning string, flags ...string) error {
	for name, src := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			return err
		}
	}
	return boardBuildPaths(ogo, out, allowWarning, flags, dir)
}

// boardBuildPaths runs `ogo build` over the given source argument and holds it to
// the same standard either way: a successful build must also be silent.
func boardBuildPaths(ogo, out, allowWarning string, flags []string, src string) error {
	args := append([]string{"build", "-o", out}, flags...)
	if allowWarning != "" {
		// `ogo build` fails on a backend diagnostic of its own accord since
		// 2026-10-04; one a case records as examined is let through for the
		// check below to match.
		args = append(args, "--allow-backend-warnings")
	}
	b, err := exec.Command(ogo, append(args, src)...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("ogo build: %v\n%s", err, b)
	}
	switch chatter := strings.TrimSpace(string(b)); {
	case chatter == "":
	case allowWarning != "" && strings.Contains(chatter, allowWarning):
		// A diagnostic this case records as examined and harmless.
	default:
		return fmt.Errorf("ogo build succeeded but the backend reported:\n%s\n"+
			"A backend diagnostic means the emitted C is suspect even though the build passed. "+
			"Fix the emitter, or record it in the case's backendWarning field with the reason it is harmless.", chatter)
	}
	if err := heapFree(out); err != nil {
		return err
	}
	return stackGivenBack(out)
}

// heapFree holds a target build to no call of the backend's heap. The language
// has none, and the target's compiler keeps one all the same: a struct it does not
// return in registers it returns in a copy allocated from a garbage-collected heap
// of 1 KB, at every return, the collector scanning Hub RAM when it fills -- 71 ms
// for one call in a program of p2-11's size (heapReturned, emit.go). The emitter
// writes every such result through an out parameter, and this is what says none
// was missed: every program a test builds for the target, the run cases among
// them, is read for a call of the allocator in its listing, written beside the
// binary.
func heapFree(out string) error {
	listing, err := os.ReadFile(strings.TrimSuffix(out, filepath.Ext(out)) + ".p2asm")
	if err != nil {
		return fmt.Errorf("reading the listing to check for the backend's heap: %v", err)
	}
	var fn string
	var in []string
	for _, line := range strings.Split(string(listing), "\n") {
		switch {
		case listingFunc(line):
			fn = line
		case strings.Contains(line, "#__system___gc_alloc_managed"): // a call, conditional or not
			in = append(in, fn)
		}
	}
	if len(in) != 0 {
		return fmt.Errorf("the backend allocates on its heap, in %s: a result the emitter returns by value that the target's compiler returns in a heap copy (see heapReturned)", strings.Join(in, ", "))
	}
	return nil
}

// stackGivenBack holds a target build to no function that takes stack it does not
// give back. The target's compiler copies a struct argument it passes by reference
// into memory it takes on the stack, `add ptra, #N`, and a frame's `mov ptra, fp`
// is what gives the memory back; a function with no frame of its own, one that only
// hands a struct on, left the stack higher by the copy at every call until
// internal/functions.c.diff's second hunk, and a loop of such calls ran it past the
// end of Hub RAM (doc/struct-argument-copy-frameless.c). Every program a test builds
// for the target is read for such a function in its listing, as for the heap.
func stackGivenBack(out string) error {
	listing, err := os.ReadFile(strings.TrimSuffix(out, filepath.Ext(out)) + ".p2asm")
	if err != nil {
		return fmt.Errorf("reading the listing to check the stack is given back: %v", err)
	}
	var fn string
	var took, framed bool
	var in []string
	for _, line := range strings.Split(string(listing), "\n") {
		if listingFunc(line) {
			if fn != "" && line == fn+"_ret" && took && !framed {
				in = append(in, fn)
			}
			fn, took, framed = line, false, false
			if strings.HasSuffix(line, "_ret") {
				fn = ""
			}
			continue
		}
		f := strings.Fields(line)
		if fn == "" || len(f) == 0 {
			continue
		}
		if strings.HasPrefix(f[0], "if_") {
			f = f[1:] // a condition prefix, ` if_e	add	ptra, #4`
		}
		switch {
		case len(f) >= 3 && f[0] == "add" && f[1] == "ptra," && strings.HasPrefix(f[2], "#"):
			took = true
		case len(f) >= 3 && f[0] == "mov" && f[1] == "ptra," && f[2] == "fp", strings.Contains(line, "pushregs_"):
			framed = true
		}
	}
	if len(in) != 0 {
		return fmt.Errorf("the backend takes stack it does not give back, in %s: a function with no frame that copies a struct argument (see doc/struct-argument-copy-frameless.c)", strings.Join(in, ", "))
	}
	return nil
}

// listingFunc reports whether a line of the backend's listing is a label of a
// function: a name alone on its line, not one of the labels inside a body (LR__).
func listingFunc(line string) bool {
	if line == "" || strings.HasPrefix(line, "LR__") {
		return false
	}
	for i, c := range line {
		if !(c == '_' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || i > 0 && '0' <= c && c <= '9') {
			return false
		}
	}
	return true
}

// boardLoad loads binary with `ogo loadp2 -t` and reads the board's serial output
// until it contains stop (success) or boardCaseTimeout elapses. It returns the
// cleaned output and whether stop was seen.
//
// loadp2 -t does not exit on its own, so it must be told to stop once the match
// lands. It is NOT SIGKILLed: an abruptly killed loadp2 leaves the serial port in
// a state (baud, modem lines) that wedges the board for subsequent loads -- the
// board then stops responding until it is physically reset. Instead we send
// Ctrl-] (0x1d), loadp2's documented "leave terminal mode" key, on its stdin, so
// it closes the port cleanly and exits 0. SIGKILL remains only as a last resort
// if a genuinely hung load ignores Ctrl-].
func boardLoad(ogo, port, binary, stop string) (string, bool) {
	return boardLoadGrace(ogo, port, binary, stop, 0)
}

// boardRetry logs that a board test loads a program again, and what the attempt
// that failed printed. A log said only "retry" until 2026-12-24, and nothing
// told the loader's failure -- its own ERROR line, the program never run --
// from a program printing something else: dom153's gates retried one case
// twice, and run alone it printed what it should three times and the fourth
// load ended in the loader's "timeout waiting for checksum at end". reason is
// what the test found wrong, "transient serial flake" where it says nothing
// more, and with no reason the line holds those words, once: the gates count
// retries by them.
func boardRetry(t *testing.T, attempt int, reason, out string) {
	t.Helper()
	if reason == "" {
		reason = "transient serial flake"
	}
	t.Logf("retry %d/%d (%s): attempt %d printed %s", attempt, boardAttempts-1, reason, attempt, boardRetryQuote(out))
}

// boardRetryMax is how much of a failed attempt's output boardRetry shows: its
// first and its last boardRetryMax/2 bytes, where it is longer. The loader's
// failure is a line of its own at the start or the end.
const boardRetryMax = 512

// boardRetryQuote renders a failed attempt's output for a retry's line: its
// length, then a Go string literal that strconv.Unquote gives back byte for
// byte, or where it is long two of them, its head and its tail. Every "-", and
// the F of every "FAIL", is written as an escape: a retried `ogo test` prints
// go test's lines, and the gates count the log's "--- PASS", "--- FAIL" and
// "--- SKIP" and ask that it hold no "FAIL", so the counts are the tests' own.
func boardRetryQuote(out string) string {
	q := func(s string) string {
		s = strconv.Quote(s)
		s = strings.ReplaceAll(s, "-", `\x2d`)
		return strings.ReplaceAll(s, "FAIL", `\x46AIL`)
	}
	if len(out) <= boardRetryMax {
		return fmt.Sprintf("%d bytes: %s", len(out), q(out))
	}
	h := boardRetryMax / 2
	return fmt.Sprintf("%d bytes, the middle %d not shown: %s ... %s", len(out), len(out)-2*h, q(out[:h]), q(out[len(out)-h:]))
}

// TestBoardRetryQuote holds a retry's rendering of a failed attempt to what it
// says: one line, the output given back byte for byte by strconv.Unquote, its
// head and its tail where it is long, and no "FAIL" or "--- " for a gate to
// count, however much of go test's output the attempt printed.
func TestBoardRetryQuote(t *testing.T) {
	gotest := "=== RUN   TestA\n--- FAIL: TestA (0.00s)\n--- PASS: TestB (0.00s)\n--- SKIP: TestC (0.00s)\nFAIL\nexit status 1\n"
	loader := "ERROR: timeout waiting for checksum at end: got 2\n"
	odd := "\xff\x00\\x2d-\\-\"FAIL\"\r\n\u00c4"
	long := strings.Repeat(gotest, 20) + loader
	lit := regexp.MustCompile(`"(?:[^"\\]|\\.)*"`)
	for _, out := range []string{"", loader, gotest, odd, gotest + odd, long} {
		got := boardRetryQuote(out)
		for _, bad := range []string{"FAIL", "--- ", "\n", "\r"} {
			if strings.Contains(got, bad) {
				t.Errorf("%q: the rendering holds %q:\n%s", out, bad, got)
			}
		}
		if !strings.HasPrefix(got, fmt.Sprintf("%d bytes", len(out))) {
			t.Errorf("%q: the rendering does not begin with its length: %s", out, got)
		}
		var back []string
		for _, l := range lit.FindAllString(got, -1) {
			u, err := strconv.Unquote(l)
			if err != nil {
				t.Fatalf("%q: %s does not unquote: %v", out, l, err)
			}
			back = append(back, u)
		}
		if len(out) <= boardRetryMax {
			if len(back) != 1 || back[0] != out {
				t.Errorf("%q: gives back %q", out, back)
			}
			continue
		}
		h := boardRetryMax / 2
		if len(back) != 2 || back[0] != out[:h] || back[1] != out[len(out)-h:] {
			t.Errorf("%q: gives back %q, want its first and last %d bytes", out, back, h)
		}
		if want := fmt.Sprintf("the middle %d not shown", len(out)-2*h); !strings.Contains(got, want) {
			t.Errorf("%q: %s does not say %q", out, got, want)
		}
	}
}

// boardLoadGrace is boardLoad reading on for grace after stop has come, which is how
// a test sees that nothing FOLLOWS what a program printed.
func boardLoadGrace(ogo, port, binary, stop string, grace time.Duration) (string, bool) {
	// -t echoes the program's serial output; -NOEOF keeps terminal mode alive
	// despite the stdin pipe carrying no keystrokes until we send Ctrl-].
	cmd := exec.Command(ogo, "loadp2", "-t", "-NOEOF", "-p", port, "-b", strconv.Itoa(boardBaud), binary)
	stdinR, stdinW, err := os.Pipe()
	if err != nil {
		return "pipe: " + err.Error(), false
	}
	outR, outW, err := os.Pipe()
	if err != nil {
		stdinR.Close()
		stdinW.Close()
		return "pipe: " + err.Error(), false
	}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = stdinR, outW, outW
	if err := cmd.Start(); err != nil {
		stdinR.Close()
		stdinW.Close()
		outR.Close()
		outW.Close()
		return "start: " + err.Error(), false
	}
	stdinR.Close() // the child holds its own copies; drop ours so a dead child EOFs outR
	outW.Close()

	// quit asks loadp2 to leave terminal mode and close the port cleanly. Writing
	// to a stdin whose reader has exited just errors, which is fine to ignore.
	quit := func() { stdinW.Write([]byte{0x1d}) }

	// One reader goroutine owns the accumulator, so there is no shared-state race.
	// On a match it asks loadp2 to quit, then drains to EOF (which arrives once
	// loadp2 has closed the port and exited).
	type result struct {
		out     string
		matched bool
	}
	resc := make(chan result, 1)
	go func() {
		var buf bytes.Buffer
		tmp := make([]byte, 4096)
		matched := false
		for {
			n, rerr := outR.Read(tmp)
			if n > 0 {
				buf.Write(tmp[:n])
				if !matched && strings.Contains(cleanBoardOutput(buf.String()), stop) {
					matched = true
					if grace == 0 {
						quit()
					} else {
						time.AfterFunc(grace, quit)
					}
				}
			}
			if rerr != nil {
				resc <- result{cleanBoardOutput(buf.String()), matched}
				return
			}
		}
	}()

	// If the output never matches, ask loadp2 to quit at the deadline; only if that
	// is ignored -- a genuinely hung load -- fall back to SIGKILL, the one path that
	// can wedge the board, reached only on a real failure.
	nudge := time.AfterFunc(boardCaseTimeout, quit)
	kill := time.AfterFunc(boardCaseTimeout+3*time.Second, func() { _ = cmd.Process.Kill() })

	r := <-resc
	nudge.Stop()
	kill.Stop()
	_ = cmd.Wait()
	stdinW.Close()
	outR.Close()
	return r.out, r.matched
}

// cleanBoardOutput normalizes captured serial output for comparison: the P2 ends
// lines with CRLF, so strip the carriage returns to match the tables' "\n", and
// drop loadp2's terminal-mode banner line.
func cleanBoardOutput(s string) string {
	s = strings.ReplaceAll(s, "\r", "")
	var b strings.Builder
	for _, line := range strings.Split(s, "\n") {
		if strings.Contains(line, "Entering terminal mode") {
			continue
		}
		b.WriteString(stripTestTime(line))
		b.WriteByte('\n')
	}
	return b.String()
}

// stripTestTime drops the time a result line of the testing package ends with, "---
// PASS: TestX (0.01s)", as go test -v ends it: it is how long the test took, which
// varies from run to run -- on the board a test's log goes out over the serial line
// in it -- and the run cases' expectations leave it out. TestTestTimes holds its
// form.
func stripTestTime(line string) string {
	if m := testTimeRE.FindStringSubmatchIndex(line); m != nil {
		return line[:m[2]]
	}
	return line
}

var testTimeRE = regexp.MustCompile(`^\s*--- (?:PASS|FAIL|SKIP): .*?( \(\d+\.\d\ds\))$`)

// stripTestTimes is stripTestTime of every line of s.
func stripTestTimes(s string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = stripTestTime(line)
	}
	return strings.Join(lines, "\n")
}
