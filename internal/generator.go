// Copyright 2026 The OctoGo Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build ignore

package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"modernc.org/ccgo/v4/lib"
	"modernc.org/gc/v3"
	undup "modernc.org/undup/lib"
)

const (
	cloneDir    = "flexprop"
	flexpropURL = "https://github.com/totalspectrum/flexprop.git"
	// flexpropRef pins the flexprop source so backend regeneration is
	// reproducible. v7.7.0 (released 2026-07-17) is the latest flexprop release as
	// of 2026-10-08; upstream cuts releases roughly every 1-2 months, and a fix can
	// sit on spin2cpp's master for longer than that -- which is what spin2cppRef,
	// below, is for.
	//
	// All five committed backends were regenerated against this pair on
	// 2026-12-05 with ccgo v4.36.1 and libc v1.77.1, go.mod's (flexprop at
	// v7.7.0, spin2cpp at spin2cppRef, the five spin2cppDiffs applied).
	// scripts/flexcc built for each of the five platforms compiles the doc/
	// reproducers and a scripts/dumpcorpus.sh dump of the run cases and fuzzer seeds
	// 1-400 to one and the same scripts/cccorpus.sh list -- windows/amd64's taken
	// under wine -- and that list is a native build's of the same tree. The
	// regeneration before, the second of 2026-11-05, was without outasm.c.diff's
	// third change and functions.c.diff's third hunk; the one earlier that day without optimize_ir.c.diff's
	// second hunk either; 2026-10-28's without asm_peep.c.diff either; 2026-10-25's and 2026-10-14's
	// without functions.c.diff's second hunk either, and the one of 2026-10-14
	// without outasm.c.diff's second hunk either; 2026-10-13's without
	// functions.c.diff and outasm.c.diff; the one before it,
	// 2026-10-08, at 1d709b25 with optimize_ir.c.diff's two hunks; 2026-10-02's at
	// eb263961 with its first hunk alone; and 2026-09-21's, ccgo v4.34.6's, with no
	// fix carried.
	//
	// The first generation, 2026-07-20, had both at v7.7.0; the second, 2026-08-29,
	// had spin2cpp at 2bd01c4c; the third, 2026-09-15, had it at 3840014f plus
	// optimize_ir.c.diff, three optimizer fixes carried ahead of upstream until
	// upstream's own landed; the fourth and fifth, 2026-09-21 and 2026-10-02, at
	// eb263961 (v7.7.3). To adopt a new pin: bump it, `rm -rf flexprop
	// flexprop_install`, rerun `go generate` (or the per-target command below), and
	// re-run the doc/ reproducers on a board, pinned against regenerated, before
	// touching any workaround they guard. The flexcc --help golden in
	// internal/flexcc/all_test.go normalizes its version line, so it needs no edit
	// unless the help text changed.
	//
	// Five backends are generated from this pin, BY HAND, each on a machine of its
	// own; the transpiled Go is then committed. Nothing regenerates them
	// automatically -- there is no CI in this repository, and the builder fleet has
	// no part in it. That is the point: because the backends are committed Go,
	// `make release` cross-builds every target from one host with no native
	// toolchain anywhere.
	//
	//	target          where                        command
	//	---------------------------------------------------------------------------
	//	linux/amd64     the amd64 dev box            cd internal && go generate
	//	linux/arm64     an arm64 linux box           cd internal && go run generator.go
	//	windows/amd64   the linux/amd64 box (cross)  TARGET_GOOS=windows \
	//	                                             TARGET_GOARCH=amd64 \
	//	                                             go run generator.go
	//	darwin/arm64    an arm64 mac                 cd internal && go run generator.go
	//	darwin/amd64    the SAME arm64 mac, Rosetta  arch -x86_64 <amd64-go> run \
	//	                                             generator.go
	//
	// Prerequisites, per target:
	//
	//   - all: git and a network (the generator clones totalspectrum/flexprop at
	//     flexpropRef), and enough disk for the clone plus a ~10 MB emitted file.
	//   - linux/*: nothing else. ccgo runs under `-exec make`, so the ccgo CLI is
	//     not needed. An arm64 linux box may need tk8.6-dev for the flexprop build.
	//   - windows/amd64: x86_64-w64-mingw32-gcc AND the ccgo CLI on PATH (this path
	//     drives ccgo directly rather than through make), the version go.mod pins.
	//     The emitted file is not gofmt-clean; the generator gofmts the package
	//     itself before the undup fold (gofmtFlexcc), whichever target it made.
	//   - darwin/*: clang, and the homebrew gmake and gsed -- macOS ships BSD make
	//     and sed, which the flexprop Makefile and the main2lib seds cannot use.
	//     darwin/amd64 additionally needs an amd64 go toolchain and an amd64 ccgo,
	//     both run under `arch -x86_64` on the arm64 mac.
	//
	// Generating a second target without resetting accumulates both into the undup
	// fold, which is intended: run darwin/amd64 after darwin/arm64 on the same mac.
	// See transpileWindows and transpileDarwin for what each does beyond this.
	//
	// The machines take their turns one at a time, each starting from the fold the
	// previous one left: the fold spans all five targets, so two of them working
	// from one base write conflicting ccgo.go and ccgo_g_* files. A clone an
	// earlier run left on a machine is used only at the pins with exactly the diffs
	// applied (checkClone); one at an earlier pin -- what the builders held on
	// 2026-09-21 -- is refused, with the `rm -rf flexprop flexprop_install` that
	// clears it. Then the regeneration is measured, not assumed: build
	// scripts/flexcc for all five platforms, compile doc/ and a
	// scripts/dumpcorpus.sh dump with each through scripts/cccorpus.sh, and require
	// the five lists to be identical to each other and to a native build's of
	// spin2cppRef (-I its include/). That shows a backend building anything
	// differently from its pin, whatever the cause, which a successful run does not.
	//
	// The hostnames used when each target was first generated were `darwin-m1` (both
	// darwin backends) and `rpi5` (linux/arm64), reachable over ssh from the first
	// dev box -- and NOT from the second one (Devuan, since 2026-09-16): neither
	// name resolves there and the builder fleet is out of its reach, so the arm64
	// and darwin regenerations are run from a machine that reaches them. They are
	// recorded because the question "where was this made?" has already been asked
	// once and could not be answered from the repository; correct them here if the
	// machines change.
	flexpropRef = "v7.7.0"
	// spin2cppRef pins the COMPILER inside that wrapper: flexprop is the GUI and the
	// packaging around spin2cpp, which it carries as a submodule, and a fix lands in
	// spin2cpp weeks before a flexprop release carries it. This commit is spin2cpp's
	// master of 2026-10-13, adopted the same day for upstream's fix of flexprop#122
	// (b5993a84: `(z << 32) >> 32` of an unsigned long long, which the code
	// generator refused, doc/uint64-shift-32-pair.c), and carrying our two merged
	// pull requests: #516 (63ef4515), the TransformConstDst fix optimize_ir.c.diff
	// carried as its first hunk until then, and #517 (05730c47), -Oinline-pushregs,
	// an optimization `ogo build` does not ask for. The pin before it, 1d709b25 of
	// 2026-10-05, was adopted 2026-10-08 for upstream's fixes of flexprop#114
	// (bf72f733: C's mixed-sign comparison and division typed as C types them,
	// doc/mixed-sign-operands.c) and #115 (639a8c8e: an octal escape of three
	// digits at most, doc/octal-escape-past-three-digits.c), both written from the
	// changes reported with them; the regeneration that adopted it was for
	// optimize_ir.c.diff's second hunk. The pin before that was the tag v7.7.3
	// (eb263961, 2026-09-20), the commit flexprop's master points at, adopted
	// 2026-09-21 for upstream's own fixes of flexprop#109, #110 and #111, three
	// silent optimizer faults (doc/add-immediate-carry.c,
	// doc/conditional-load-dropped.c, doc/signed-compare-overflow.c) the pin before
	// it, 3840014f of 2026-09-15, carried fixes for as optimize_ir.c.diff. The first
	// pin past v7.7.0 was 2bd01c4c (2026-08-29), adopted for the two miscompiles a
	// release had not shipped after nine days, flexprop#105 and the constant divide,
	// plus the peephole fault that forced -Ono-peephole
	// (doc/array-multiply-miscompile.c, doc/const-divide-miscompile.c,
	// doc/optimizer-dangling-label.c). flexprop master differs from v7.7.0 only by
	// its Changelog and this pointer, so the wrapper stays at its tag. Empty means
	// the submodule commit flexpropRef itself pins.
	spin2cppRef = "b5993a84a8076854375f58883e783d33729a3868"
	installDir  = "flexprop_install"
)

var (
	// gmake/gsed are GNU make and GNU sed. The main2lib seds use GNU-only syntax
	// (\<, \(...\)) and the flexprop Makefile assumes GNU make, so on darwin -- where
	// /usr/bin/{make,sed} are BSD -- the homebrew g-prefixed tools are used instead.
	gmake  = gnuTool("make", "gmake")
	goarch = env("TARGET_GOARCH", env("GOARCH", runtime.GOARCH))
	goos   = env("TARGET_GOOS", env("GOOS", runtime.GOOS))
	gsed   = gnuTool("sed", "gsed")
	// spin2cppDiffs are applied to spin2cpp after its checkout, in order.
	// mcpp_main.c.diff adapts the sources to the transpile (it removes a setjmp). A
	// fix carried ahead of upstream is listed here too, and goes with the
	// spin2cppRef that carries upstream's own fix -- once its reproducer prints
	// gcc's values under a native build of that commit without the diff. A first
	// optimize_ir.c.diff was carried from 2026-09-15 to 2026-09-21 (flexprop#109,
	// #110, #111). The one carried since 2026-10-08 keeps the CORDIC reordering from
	// taking a CONDITIONAL write for a definition of its register
	// (FindBlockForReorderingDownward), which moved a maximum's conditional move
	// below a QMUL past code overwriting the register it keeps where it does not run
	// (doc/cordic-reorder-conditional-move.c; found by fuzzer seed 6978). From
	// 2026-10-02 to 2026-10-13 it carried a first hunk too, keeping the optimizer
	// from folding the flags of a CONDITIONAL instruction whose operands became
	// constants as though it always ran (TransformConstDst; flexprop#118,
	// doc/conditional-compare-fold.c), until the pin reached spin2cpp 63ef4515,
	// which merged that hunk unchanged as our PR #516. functions.c.diff and
	// outasm.c.diff, carried since 2026-10-14, are two silent faults of a value of
	// two to four longs, which the target passes and returns in registers: an
	// ARGUMENT of one whose expression has a side effect was evaluated once per
	// long, `take(*get())` calling get twice for a struct of two ints and
	// `takeS(strs[idx()])` idx twice for an OctoGo string (the split into longs
	// repeated the expression; doc/multi-long-arg-evaluated-per-long.c), and a
	// MEMBER past the first long of one a call returns was read from a register
	// nothing wrote (doc/member-of-struct-result.c). outasm.c.diff's second hunk,
	// since 2026-10-25, is no fault but a cost: a local of several longs held in
	// registers, a struct or a 64-bit value, kept its longs in consecutive registers
	// for the whole function, so every slice value a function passed to a call held
	// three registers to its end, and a Go-shaped main outgrew the cog
	// (doc/complit-arg-registers.c). SplitLocalStructs splits such a local into one
	// local a long where nothing reads its longs as a block -- its address taken for
	// an indexed access, inline assembly, a SETQ burst -- and the optimizer reuses
	// their registers as it reuses a scalar's. functions.c.diff's second hunk, since
	// 2026-10-28, is a silent fault: a struct argument the target passes by reference
	// to a copy -- one over four longs, or with a member that is not a long -- is
	// copied into memory AstFuncTempMemory takes on the stack, and it did not mark
	// the function as one using alloca, by which the backend gives a function a frame
	// and the inliner leaves it alone. A function needing no frame of its own, one
	// that only hands a struct on, `return int(t.abs()%3600) / 60` as Go's time
	// writes Minute, left the stack higher by the copy at every call, and a loop of
	// such calls ran the stack past the end of Hub RAM; so did an inlined copy in its
	// caller's loop (doc/struct-argument-copy-frameless.c; found by dom78's mutants).
	// asm_peep.c.diff, since 2026-11-05, is a silent fault: the peephole that
	// deletes `and x, #M` after `shr x, #N` where M covers every bit the shift can
	// leave set (FixupShrAndImm) counted them one short, `(1U<<(31 - N)) - 1` for
	// `0xFFFFFFFFU >> N`, and deleted an AND it needed -- after a shift by 31 every
	// one, `x >> 31 & m` the top bit whatever m, and `v >> 30 & 1`, `w >> 24 & 0x7f`
	// reading the top bit too (doc/shift-right-mask-dropped.c; found by dom101's
	// mutants, one built to the original's binary byte for byte).
	// optimize_ir.c.diff's second hunk, since the same day's second regeneration,
	// is a loud fault: where a call the backend inlines leaves a branch dead,
	// EliminateDeadCode deletes the dead code but what is volatile, and a SETQ
	// OptimizeReadWrite marked kept stayed while the block store it modifies went;
	// once the rest of the function was gone the SETQ was its last instruction, and
	// the pass, marking the instruction after a SETQ kept, read through a NULL. A
	// build switch, `func tracing() bool { return false }`, an early return on it
	// and a zeroed array stored before another store, crashed the backend
	// (doc/dead-block-store-crash.c; found by dom102's mutants). The SETQ keeps the
	// instruction it modifies now, and the mark asks for one. outasm.c.diff's
	// third change, since 2026-12-05, is a silent fault: a member of a local struct
	// held in registers is a subregister of its first register, and ApplyArrayIndex
	// and OffsetMemory folded the subregister's offset where only the constant
	// index's path reads it, so an array member past the first long indexed by a
	// variable was read and written at the struct's first register plus the index:
	// `s.v[i]` of a local `struct { int w; int v[3]; }` read s.w for s.v[0], a store
	// wrote over it (doc/reg-struct-array-index.c; found by dom133's program, its
	// test of mgl32's quaternions). The variable index's path adds the
	// subregister's offset now. The emitter's workaround, regHeldArrayField, stays.
	// functions.c.diff's third hunk, since the same day, is a silent fault:
	// AddInitializers initializes a local struct held in registers member by
	// member, and an array member given a single value -- the 0 of `{0}` for a
	// struct leading with an array, its braces elided, or the 0 a member past the
	// end of the list is given -- was assigned it whole, which set the first
	// element and left the rest as the registers held them: `var s T` of a
	// `struct { A [3]int; N int }` read s.A[1] and s.A[2] as garbage
	// (doc/reg-struct-zero-init.c; found measuring the regeneration of the third
	// change). A single value for an array is a list of one now, its first
	// element's, the rest zeroed as C says. The emitter's workaround, zeroInFull,
	// stays.
	spin2cppDiffs = []string{"mcpp_main.c.diff", "optimize_ir.c.diff", "functions.c.diff", "outasm.c.diff", "asm_peep.c.diff"}
	target        = fmt.Sprintf("%s/%s", goos, goarch)
)

// gnuTool returns gnu on a darwin host (where the base tool is the BSD variant) and
// dflt elsewhere (where it is already GNU).
func gnuTool(dflt, gnu string) string {
	if runtime.GOOS == "darwin" {
		return gnu
	}
	return dflt
}

func fail(rc int, msg string, args ...any) {
	fmt.Fprintln(os.Stderr, strings.TrimSpace(fmt.Sprintf(msg, args...)))
	os.Exit(rc)
}

func shell(inDir, cmd string, args ...string) (err error) {
	fmt.Printf("%s: %s %v\n", inDir, cmd, args)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)

	defer cancel()

	p := exec.CommandContext(ctx, cmd, args...)
	p.Dir = inDir
	p.Stdout = os.Stdout
	p.Stderr = os.Stderr
	return p.Run()
}

func env(name, deflt string) (r string) {
	r = deflt
	if s := os.Getenv(name); s != "" {
		r = s
	}
	return r
}

func main() {
	if ccgo.IsExecEnv() {
		if err := ccgo.NewTask(goos, goarch, os.Args, os.Stdout, os.Stderr, nil).Main(); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
		return
	}

	wd, err := os.Getwd()
	if err != nil {
		fail(1, "os.Getwd: err=%v", err)
	}

	if wd, err = filepath.Abs(wd); err != nil {
		fail(1, "filepath.Abs(%q): err=%v", wd, err)
	}

	switch target {
	case "linux/amd64", "linux/arm64", "windows/amd64", "darwin/amd64", "darwin/arm64":
		// ok
	default:
		fail(1, "unsupported target: %s", target)
	}

	fi, err := os.Stat(cloneDir)
	if err != nil && !os.IsNotExist(err) {
		fail(1, "stat(%s): err=%v", cloneDir, err)
	}

	if err == nil && !fi.IsDir() {
		fail(1, "%s expected to not exist or to be a directory", cloneDir)
	}

	if err != nil { // cloneDir does not exist
		if err := shell("", "git", "clone", "--recursive", flexpropURL); err != nil {
			fail(1, "git clone: err=%v", err)
		}

		if err := shell(cloneDir, "git", "checkout", flexpropRef); err != nil {
			fail(1, "git checkout %s: err=%v", flexpropRef, err)
		}

		if err := shell(cloneDir, "git", "submodule", "update", "--init", "--recursive"); err != nil {
			fail(1, "git submodule update: err=%v", err)
		}

		if spin2cppRef != "" {
			spin2cppDir := filepath.Join(cloneDir, "spin2cpp")
			if err := shell(spin2cppDir, "git", "fetch", "origin", spin2cppRef); err != nil {
				fail(1, "git fetch %s: err=%v", spin2cppRef, err)
			}

			if err := shell(spin2cppDir, "git", "checkout", spin2cppRef); err != nil {
				fail(1, "git checkout %s: err=%v", spin2cppRef, err)
			}
		}

		for _, diff := range spin2cppDiffs {
			if err := shell(filepath.Join(cloneDir, "spin2cpp"), "git", "apply", filepath.Join(wd, diff)); err != nil {
				fail(1, "git apply %s: err=%v", diff, err)
			}
		}
	}

	// A clone found here is transpiled as it is, so it must be the one the pins and
	// the diffs describe. A fresh one is checked too, so that the check runs every
	// time and not only on the day it matters.
	checkClone(wd)

	flexccDir := filepath.Join(wd, "flexcc")
	if err := os.MkdirAll(flexccDir, 0755); err != nil {
		fail(1, "os.MkdirAll(%q): err=%v", flexccDir, err)
	}

	// Regeneration is wrapped in an undup expand/dedup so the committed backends stay
	// folded with none of the manual steps done in the wrong order: reconstruct the
	// full per-target files from the prior fold, (re)generate this target over its
	// file, gofmt so shared decls are byte-canonical across targets, then re-fold.
	undupExpand(flexccDir)

	// The linux/amd64 backend is transpiled natively (ccgo -exec make);
	// windows/amd64 is cross-compiled on this linux host with MinGW. Both hand off
	// the emitted package-main Go to main2lib, which threads a *CC state struct and
	// re-homes it into package flexcc.
	var flexccGoSrc string
	switch goos {
	case "windows":
		flexccGoSrc = transpileWindows(wd)
	case "darwin":
		flexccGoSrc = transpileDarwin(wd)
	default:
		flexccGoSrc = transpileLinux(wd, flexccDir)
	}
	flexccGoDest := filepath.Join(flexccDir, fmt.Sprintf("ccgo_%s_%s.go", goos, goarch))
	main2lib(flexccGoDest, flexccGoSrc)

	gofmtFlexcc(flexccDir)
	undupDedup(flexccDir)
}

// checkClone refuses a clone that is not at the pins with exactly spin2cppDiffs
// applied. main transpiles whatever clone it finds, and one an earlier run left
// is at the earlier pin: on 2026-09-21 both builders still held the 2026-09-15
// clone, 3840014f with optimize_ir.c.diff applied, and a regeneration from it
// would have succeeded -- its backend building 13 of 1632 corpus programs
// differently from the pin's, which only a corpus comparison shows. Removing the
// clone first was a step written down; this makes it one that cannot be missed.
//
// The builds leave tracked files alone -- the objects and what bison, xxd and
// pandoc generate are all untracked -- so a clone an earlier run at the same pins
// built, darwin/arm64's before darwin/amd64's, passes.
func checkClone(wd string) {
	stale := func(format string, args ...any) {
		fail(1, "%s: %s\nremove it -- rm -rf %s %s -- and run the generator again", cloneDir, fmt.Sprintf(format, args...), cloneDir, installDir)
	}
	atPin := func(dir, ref string) {
		want, err := gitOut(dir, "rev-parse", "--verify", ref+"^{commit}")
		if err != nil {
			stale("%s has no commit %s: %v", dir, ref, err)
		}
		have, err := gitOut(dir, "rev-parse", "HEAD")
		if err != nil {
			stale("%v", err)
		}
		if have != want {
			stale("%s is at %s, not at %s", dir, have, ref)
		}
	}

	atPin(cloneDir, flexpropRef)
	spin2cppDir := filepath.Join(cloneDir, "spin2cpp")
	ref := spin2cppRef
	if ref == "" { // the commit flexpropRef records for its submodule
		var err error
		if ref, err = gitOut(cloneDir, "rev-parse", "HEAD:spin2cpp"); err != nil {
			stale("%v", err)
		}
	}
	atPin(spin2cppDir, ref)

	// Each diff applied, and nothing else changed: the tracked files that differ
	// from the pin are the ones the diffs touch, by as many lines.
	want := map[string][2]int{}
	for _, diff := range spin2cppDiffs {
		path := filepath.Join(wd, diff)
		if _, err := gitOut(spin2cppDir, "apply", "--check", "--reverse", path); err != nil {
			stale("%s is not applied in %s: %v", diff, spin2cppDir, err)
		}
		s, err := gitOut(spin2cppDir, "apply", "--numstat", path)
		if err == nil {
			err = numstat(want, s)
		}
		if err != nil {
			fail(1, "%s: %v", diff, err)
		}
	}
	have := map[string][2]int{}
	s, err := gitOut(spin2cppDir, "diff", "--numstat", "HEAD")
	if err == nil {
		err = numstat(have, s)
	}
	if err != nil {
		stale("%v", err)
	}
	if !maps.Equal(have, want) {
		stale("%s changes other than %s:\n%s", spin2cppDir, strings.Join(spin2cppDiffs, ", "), s)
	}
}

// gitOut runs git in dir and returns its standard output, trimmed.
func gitOut(dir string, args ...string) (string, error) {
	var stderr bytes.Buffer
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if s := strings.TrimSpace(stderr.String()); s != "" {
			err = fmt.Errorf("%v: %s", err, s)
		}
		return "", fmt.Errorf("git %s: %v", strings.Join(args, " "), err)
	}
	return strings.TrimSpace(string(out)), nil
}

// numstat adds the lines added and deleted per path, as `git --numstat` prints
// them, to m.
func numstat(m map[string][2]int, s string) error {
	for _, line := range strings.Split(s, "\n") {
		if line == "" {
			continue
		}
		f := strings.SplitN(line, "\t", 3)
		if len(f) != 3 {
			return fmt.Errorf("unexpected numstat line %q", line)
		}
		add, err := strconv.Atoi(f[0])
		if err != nil {
			return fmt.Errorf("unexpected numstat line %q", line)
		}
		del, err := strconv.Atoi(f[1])
		if err != nil {
			return fmt.Errorf("unexpected numstat line %q", line)
		}
		v := m[f[2]]
		m[f[2]] = [2]int{v[0] + add, v[1] + del}
	}
	return nil
}

// undupBase / undupPattern identify the flexcc backend group undup folds: the
// per-target ccgo_<goos>_<goarch>.go files and the shared ccgo.go they collapse
// into.
const (
	undupBase    = "ccgo"
	undupPattern = "ccgo_*.go"
)

// undupExpand reconstructs the full per-target ccgo_*.go files from a prior undup
// fold (the shared ccgo.go), removing that shared file, so the regen and the
// following undupDedup see full inputs -- undup.Dedup reads only the per-target
// files and would silently drop a fold left in place. It is a no-op when the
// backend is not folded (no ccgo.go), e.g. a first-ever generation.
func undupExpand(flexccDir string) {
	if _, err := os.Stat(filepath.Join(flexccDir, undupBase+".go")); err != nil {
		if os.IsNotExist(err) {
			return
		}
		fail(1, "stat %s.go: err=%v", undupBase, err)
	}
	r, err := undup.Expand(flexccDir, undupBase)
	if err != nil {
		fail(1, "undup expand: err=%v", err)
	}
	fmt.Printf("undup expand: %d targets reconstructed\n", r.Targets)
}

// undupDedup folds the byte-identical top-level decls shared by the per-target
// ccgo_*.go backends into the build-tagged shared ccgo.go, verifying each target
// reconstructs byte-for-byte before writing anything. Its inputs must be
// gofmt-canonical (see gofmtFlexcc) or the freshly generated target's decls will
// not match the expand-reconstructed ones and would not fold.
func undupDedup(flexccDir string) {
	r, err := undup.Dedup(flexccDir, undupBase, undupPattern)
	if err != nil {
		fail(1, "undup dedup: err=%v", err)
	}
	fmt.Printf("undup dedup: %d targets, %d decls, %.2fx (%d -> %d bytes)\n",
		r.Targets, r.TotalDecls, r.Ratio(), r.InBytes, r.OutBytes)
}

// gofmtFlexcc runs gofmt -s -w over the flexcc package. main2lib emits via sed,
// not gofmt, and undup keys decls on their exact bytes, so the per-target files
// must be canonicalized before the fold. Doing it here (rather than leaving it to
// generate.go's go:generate gofmt step, which runs too late -- after undupDedup)
// also removes the need to gofmt by hand after a manual windows regen.
func gofmtFlexcc(flexccDir string) {
	if err := shell("", "gofmt", "-s", "-w", flexccDir); err != nil {
		fail(1, "gofmt %s: err=%v", flexccDir, err)
	}
}

// transpileLinux transpiles flexcc for linux/amd64 the native way: `ccgo -exec
// make` stands in for the C compiler across every flexprop translation unit and
// the final link, emitting spin2cpp/build/flexcc.go. It also refreshes the
// embedded P2 include tree and flexprop license; those artifacts are
// target-independent but are produced here because this is the path that runs
// the flexprop `install`. Returns the emitted flexcc.go path for main2lib.
func transpileLinux(wd, flexccDir string) string {
	flexccGoSrc := filepath.Join(wd, cloneDir, "spin2cpp", "build", "flexcc.go")
	installDir := filepath.Join(wd, installDir)
	installDir2 := filepath.Join(installDir, "flexprop")
	os.RemoveAll(installDir)
	os.Remove(flexccGoSrc)
	if err := os.MkdirAll(installDir2, 0755); err != nil {
		fail(1, "os.MkdirAll(%q): err=%v", installDir2, err)
	}

	args := []string{
		"ccgo",

		"--prefix-enumerator=_",
		"--prefix-external=x__",
		"--prefix-macro=m_",
		"--prefix-static-internal=s__",
		"--prefix-static-none=s__",
		"--prefix-tagged-enum=_",
		"--prefix-tagged-struct=_",
		"--prefix-tagged-union=_",
		"--prefix-typename=_",
		"--prefix-undefined=_",
		"-DNDEBUG",
		"-extended-errors",
		"-ignore-link-errors",
		// On linux/arm64 the host glibc <signal.h> (pulled in for SIGINT handling)
		// drags in aarch64 structs 16-byte aligned via __int128, which modernc.org/cc
		// otherwise rejects ("unsupported alignment 16"); flexcc never references them.
		// Inert on linux/amd64 (no over-aligned structs in that header set).
		"-ignore-unsupported-alignment",

		"-exec",
		"make",
		"-C", cloneDir,
		"clean",
		"install",
		fmt.Sprintf("INSTALL=%s", installDir),
	}

	fmt.Printf("%v\n", args)
	if err := ccgo.NewTask(goos, goarch, args, os.Stdout, os.Stderr, nil).Main(); err != nil {
		fail(1, "ccgo -exec: err=%v", err)
	}

	// Bundle the installed flexprop P2 include/lib tree next to the transpiled
	// compiler so the in-repo flexcc is self-contained (see flexcc/p2include.go),
	// and carry flexprop's license for attribution.
	if err := writeP2Include(filepath.Join(installDir, "include"), filepath.Join(flexccDir, "p2include.tar.gz")); err != nil {
		fail(1, "writeP2Include: err=%v", err)
	}
	if err := copyFile(filepath.Join(wd, cloneDir, "License.txt"), filepath.Join(flexccDir, "LICENSE-flexprop")); err != nil {
		fail(1, "copy flexprop license: err=%v", err)
	}
	return flexccGoSrc
}

// transpileWindows cross-compiles flexcc for windows/amd64 on this linux/amd64
// host, mirroring modernc.org/loadp2's windows path. It runs in two phases: a
// native `make` (real gcc) to produce the generated C sources ccgo needs, then a
// single direct ccgo pass over the whole flexcc link unit with the MinGW
// toolchain. Returns the emitted flexcc.go path for main2lib.
//
// `-exec make` is deliberately not reused here: in exec mode ccgo wraps the
// compiler make invokes, but it can't retarget those wrapped compiles at MinGW,
// so it would preprocess the windows code with linux headers. The direct pass
// with `--cpp x86_64-w64-mingw32-gcc` is the only way to get the windows
// headers/predefines. The P2 include tree and license are target-independent, so
// this path leaves the committed copies (produced by transpileLinux) untouched.
func transpileWindows(wd string) string {
	// spin2cppDir is relative to the process working directory (internal/) so that
	// ccgo, run with that as its cwd (see shell), records clean relative source
	// paths in the generated file's header rather than absolute host paths.
	spin2cppDir := filepath.Join(cloneDir, "spin2cpp")

	// Phase 1: native build so the generated C sources exist before ccgo reads
	// them — the three bison grammars (build/*.tab.c) and the xxd'd sys/*.spin.h
	// that spinc.c and outasm.c #include. The native host binaries it also produces
	// are discarded; the point is those generated prerequisites. Build the default
	// `all` target (not `build/flexcc` directly), because only `all` carries the
	// $(BUILD) mkdir prerequisite that creates build/ before the -MMD compiles write
	// their .d files there. `clean` first so a prior linux `-exec make` run's build/
	// (ccgo .o.go files) can't confuse make's native compile.
	if err := shell(spin2cppDir, gmake, "clean"); err != nil {
		fail(1, "windows: make clean: err=%v", err)
	}
	if err := shell(spin2cppDir, gmake, "OPT=-O1"); err != nil {
		fail(1, "windows: native make: err=%v", err)
	}

	// Phase 2: cross-transpile just the flexcc link unit. -D_X86INTRIN_H_INCLUDED=1
	// keeps MinGW's <winnt.h> from pulling in <x86intrin.h> (the avx512bf16 __bf16
	// intrinsic modernc.org/cc can't parse); -ignore-link-errors leaves the windows
	// CRT/Win32 symbols modernc.org/libc lacks as bare package-level names for
	// flexcc/supplement_windows_amd64.go to define. The flag set otherwise matches
	// transpileLinux's so the two backends stay structurally comparable.
	const xgcc = "x86_64-w64-mingw32-gcc"
	args := []string{
		"--goos", "windows", "--goarch", "amd64",
		"--cpp", xgcc, "-map", "gcc=" + xgcc,

		"--prefix-enumerator=_",
		"--prefix-external=x__",
		"--prefix-macro=m_",
		"--prefix-static-internal=s__",
		"--prefix-static-none=s__",
		"--prefix-tagged-enum=_",
		"--prefix-tagged-struct=_",
		"--prefix-tagged-union=_",
		"--prefix-typename=_",
		"--prefix-undefined=_",
		"-DNDEBUG",
		"-DFLEXSPIN_BUILD",
		"-D_X86INTRIN_H_INCLUDED=1",
		"-O1",
		"-I.", "-I./backends", "-I./frontends", "-Ibuild",
		"-extended-errors",
		"-ignore-link-errors",
		"-ignore-unsupported-alignment",
		"-eval-all-macros",
		"-o", "build/flexcc_windows.go",
	}
	args = append(args, resolveFlexccSources(spin2cppDir)...)
	if err := shell(spin2cppDir, "ccgo", args...); err != nil {
		fail(1, "windows: ccgo cross-transpile: err=%v", err)
	}
	return filepath.Join(wd, cloneDir, "spin2cpp", "build", "flexcc_windows.go")
}

// transpileDarwin transpiles flexcc for darwin natively on a darwin host --
// darwin/arm64 directly, darwin/amd64 on an arm64 mac under Rosetta 2 (run the
// generator with the amd64 go+ccgo toolchain under `arch -x86_64`, per cron2.sh).
// It mirrors transpileWindows rather than transpileLinux: a native `gmake` (real
// clang) produces the generated C sources, then a single direct ccgo pass over the
// whole flexcc link unit compiles it with clang for the darwin headers/predefines.
//
// `-exec make` is avoided for the same reason as windows -- in exec mode ccgo would
// also transpile the flexspin host tool, dragging the macOS system/Mach headers
// through modernc.org/cc, which trips on their over-aligned and framework types.
// The P2 include tree and license are target-independent (produced by
// transpileLinux), so this path leaves the committed copies untouched.
func transpileDarwin(wd string) string {
	spin2cppDir := filepath.Join(cloneDir, "spin2cpp")

	// Phase 1: native build so the bison grammars (build/*.tab.c) and the xxd'd
	// sys/*.spin.h exist before ccgo reads them. See transpileWindows phase 1.
	if err := shell(spin2cppDir, gmake, "clean"); err != nil {
		fail(1, "darwin: make clean: err=%v", err)
	}
	if err := shell(spin2cppDir, gmake, "OPT=-O1"); err != nil {
		fail(1, "darwin: native make: err=%v", err)
	}

	// clang predefines MACOSX on macOS, so lexer.c pulls <mach-o/dyld.h> (for
	// _NSGetExecutablePath, used to find the install dir) -- which drags in
	// <mach/message.h>, whose structs modernc.org/cc cannot size ("struct changed
	// size unexpectedly"). flexcc gets its includes from the embedded P2 tar, so the
	// executable path is unused; shadow the header with a minimal shim that declares
	// only _NSGetExecutablePath, on an -I dir searched before the SDK. The symbol
	// resolves via flexcc/supplement_darwin.go.
	shimDir := filepath.Join(spin2cppDir, ".ccgo-shim")
	if err := os.MkdirAll(filepath.Join(shimDir, "mach-o"), 0o755); err != nil {
		fail(1, "darwin: mkdir shim: err=%v", err)
	}
	const dyldShim = `#ifndef _CCGO_MACH_O_DYLD_SHIM_H
#define _CCGO_MACH_O_DYLD_SHIM_H
#include <stdint.h>
int _NSGetExecutablePath(char *buf, uint32_t *bufsize);
#endif
`
	if err := os.WriteFile(filepath.Join(shimDir, "mach-o", "dyld.h"), []byte(dyldShim), 0o644); err != nil {
		fail(1, "darwin: write dyld shim: err=%v", err)
	}

	// Phase 2: transpile just the flexcc link unit with clang for the darwin
	// headers/predefines. The flag set matches transpileWindows' (and so
	// transpileLinux's) apart from the toolchain: --cpp clang instead of MinGW, and
	// none of the windows-only intrinsic guard. -ignore-link-errors leaves the libc
	// symbols modernc.org/libc lacks or stubs on darwin as bare package-level names
	// for flexcc/supplement_darwin.go to define.
	args := []string{
		"--goos", "darwin", "--goarch", goarch,
		"--cpp", "clang",

		"--prefix-enumerator=_",
		"--prefix-external=x__",
		"--prefix-macro=m_",
		"--prefix-static-internal=s__",
		"--prefix-static-none=s__",
		"--prefix-tagged-enum=_",
		"--prefix-tagged-struct=_",
		"--prefix-tagged-union=_",
		"--prefix-typename=_",
		"--prefix-undefined=_",
		"-DNDEBUG",
		"-DFLEXSPIN_BUILD",
		"-O1",
		// macOS <sys/cdefs.h> defaults _FORTIFY_SOURCE to 2, rewriting str/mem calls
		// to __builtin___*_chk fortify builtins that ccgo emits as unresolved iqlibc
		// helpers. Linux at these flags does not fortify; -D_FORTIFY_SOURCE=0 (the
		// header keys off the level, so this must be a define, not -U -- which the
		// header would just re-default back to 2) makes both backends use the plain,
		// libc-backed calls.
		"-D_FORTIFY_SOURCE=0",
		"-I", ".ccgo-shim", // must precede the SDK: shadows <mach-o/dyld.h>
		"-I.", "-I./backends", "-I./frontends", "-Ibuild",
		"-extended-errors",
		"-ignore-link-errors",
		"-ignore-unsupported-alignment",
		"-eval-all-macros",
		"-o", "build/flexcc_darwin.go",
	}
	args = append(args, resolveFlexccSources(spin2cppDir)...)
	if err := shell(spin2cppDir, "ccgo", args...); err != nil {
		fail(1, "darwin: ccgo transpile: err=%v", err)
	}
	return filepath.Join(wd, cloneDir, "spin2cpp", "build", "flexcc_darwin.go")
}

// flexccVPATH mirrors the spin2cpp Makefile's VPATH: the directories, in search
// order, where the flexcc translation units live. resolveFlexccSources searches
// it to turn the Makefile's bare source basenames into paths, exactly as make
// does. Order matters: dofmt.c exists in both util/ and include/libsys/, and
// util/ must win — include/libsys/ is P2 target code, not part of the compiler,
// and is not on the Makefile VPATH.
var flexccVPATH = []string{
	".", "util", "frontends", "frontends/basic", "frontends/spin", "frontends/c",
	"backends", "frontends/bf", "backends/asm", "backends/cpp", "backends/bytecode",
	"backends/dat", "backends/nucode", "backends/objfile", "backends/zip",
	"backends/compress", "backends/compress/lz4", "mcpp",
}

// flexccSources is the flexcc link unit — flexcc.c cmdline.c $(OBJS) — taken
// verbatim and in order from the spin2cpp Makefile (v7.7.0). The linux backend
// gets the identical set implicitly via `ccgo -exec make`; the windows cross pass
// invokes ccgo directly and so must name each source. If this drifts from a
// future flexprop the cross-transpile fails loudly with undefined symbols, which
// is the signal to re-sync it. The three bison outputs (build/*.tab.c) are
// appended by resolveFlexccSources since they live in build/, not on VPATH.
var flexccSources = []string{
	"flexcc.c", "cmdline.c",
	// SPINSRCS = common.c case.c spinc.c $(LEXSRCS) functions.c ... version.c becommon.c brkdebug.c printdebug.c
	"common.c", "case.c", "spinc.c",
	// LEXSRCS = lexer.c uni2sjis.c symbol.c ast.c expr.c $(UTIL) preprocess.c
	"lexer.c", "uni2sjis.c", "symbol.c", "ast.c", "expr.c",
	// UTIL
	"dofmt.c", "flexbuf.c", "lltoa_prec.c", "strupr.c", "strrev.c", "strdupcat.c",
	"to_utf8.c", "from_utf8.c", "sha256.c", "softcordic.c",
	"preprocess.c",
	"functions.c", "cse.c", "loops.c", "hloptimize.c", "hltransform.c", "types.c",
	"pasm.c", "outdat.c", "outlst.c", "outobj.c", "spinlang.c", "basiclang.c",
	"clang.c", "bflang.c",
	// PASMBACK
	"outasm.c", "assemble_ir.c", "optimize_ir.c", "asm_peep.c", "inlineasm.c", "compress_ir.c",
	// BCBACK
	"outbc.c", "bcbuffers.c", "bcir.c", "bc_spin1.c",
	// NUBACK
	"outnu.c", "nuir.c", "nupeep.c",
	// CPPBACK
	"outcpp.c", "cppfunc.c", "outgas.c", "cppexpr.c", "cppbuiltin.c",
	// COMPBACK
	"compress.c", "lz4.c", "lz4hc.c",
	// ZIPBACK
	"outzip.c", "zip.c",
	// MCPP
	"directive.c", "expand.c", "mbchar.c", "mcpp_eval.c", "mcpp_main.c", "mcpp_system.c", "mcpp_support.c",
	"version.c", "becommon.c", "brkdebug.c", "printdebug.c",
}

// resolveFlexccSources resolves every flexccSources basename against flexccVPATH
// (relative to spin2cppDir) and appends the three generated bison grammars from
// build/. The returned paths are relative to spin2cppDir, which is ccgo's working
// directory for the cross pass.
func resolveFlexccSources(spin2cppDir string) []string {
	r := make([]string, 0, len(flexccSources)+3)
	for _, base := range flexccSources {
		found := ""
		for _, d := range flexccVPATH {
			if _, err := os.Stat(filepath.Join(spin2cppDir, d, base)); err == nil {
				found = filepath.Join(d, base)
				break
			}
		}
		if found == "" {
			fail(1, "windows: flexcc source not found via VPATH: %s", base)
		}
		r = append(r, found)
	}
	return append(r, "build/spin.tab.c", "build/basic.tab.c", "build/cgram.tab.c")
}

// writeP2Include packs every regular file under srcDir into a deterministic
// gzip-compressed tar at destFile: entries sorted by slash-path, fixed mode and
// mtime, no uid/gid, so identical input yields identical bytes (no spurious
// regen diffs). The result is embedded by internal/flexcc/p2include.go and
// extracted at runtime to give flexcc its include path. Symlinks/specials are
// rejected because p2include.go's untar only materializes dirs and regular files.
func writeP2Include(srcDir, destFile string) error {
	var files []string
	err := filepath.WalkDir(srcDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type()&fs.ModeSymlink != 0 {
			return fmt.Errorf("symlink not supported in P2 include tree: %s", p)
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("non-regular file in P2 include tree: %s", p)
		}
		files = append(files, p)
		return nil
	})
	if err != nil {
		return err
	}
	sort.Strings(files)

	var buf bytes.Buffer
	gw, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return err
	}
	tw := tar.NewWriter(gw)
	epoch := time.Unix(0, 0).UTC()
	for _, p := range files {
		rel, err := filepath.Rel(srcDir, p)
		if err != nil {
			return err
		}
		body, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		hdr := &tar.Header{
			Typeflag: tar.TypeReg,
			Name:     filepath.ToSlash(rel),
			Mode:     0o644,
			Size:     int64(len(body)),
			ModTime:  epoch,
			Format:   tar.FormatGNU,
		}
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		if _, err := tw.Write(body); err != nil {
			return err
		}
	}
	if err := tw.Close(); err != nil {
		return err
	}
	if err := gw.Close(); err != nil {
		return err
	}
	return os.WriteFile(destFile, buf.Bytes(), 0o644)
}

func copyFile(src, dst string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, b, 0o644)
}

func main2lib(destFn, srcFn string) {
	b, err := os.ReadFile(srcFn)
	if err != nil {
		fail(1, "os.ReadFile(%q): err=%v", srcFn, err)
	}

	ba := bytes.Split(b, []byte{'\n'})
	pref := []byte("//")
	pat := []byte{'{'}
	repl := []byte("<left-brace>")
	for i, v := range ba {
		if tv := bytes.TrimSpace(v); !bytes.HasPrefix(tv, pref) {
			continue
		}

		ba[i] = bytes.ReplaceAll(v, pat, repl)
	}
	b = bytes.Join(ba, []byte{'\n'})

	ast, err := gc.ParseFile(srcFn, b)
	if err != nil {
		fail(1, "gc.ParseFile(%s): err=%v", srcFn, err)
	}

	buf := bytes.NewBuffer(nil)
	w := func(s string, args ...interface{}) {
		fmt.Fprintf(buf, s, args...)
	}

	src := ast.SourceFile
	w("%s\n", src.PackageClause.Source(true))
	if src.ImportDeclList != nil {
		w("%s\n", src.ImportDeclList.Source(true))
	}

	vars := map[*gc.VarDeclNode]string{}
	xvars := map[string]*gc.VarDeclNode{}
	funcs := map[string]struct{}{}
	initFuncs := map[string]*gc.FunctionDeclNode{}
	initNum := 0
	for l := src.TopLevelDeclList; l != nil; l = l.List {
		switch x := l.TopLevelDecl.(type) {
		case *gc.FunctionDeclNode:
			switch nm := x.FunctionName.IDENT.Src(); {
			case nm == "__ccgo_fp":
				// nop
			case nm == "main":
				// nop
			case nm == "init":
				// nop
			default:
				funcs[nm] = struct{}{}
			}
		}
	}
	var a []string
	for l := src.TopLevelDeclList; l != nil; l = l.List {
		switch x := l.TopLevelDecl.(type) {
		case *gc.VarDeclNode:
			if x.LPAREN.IsValid() {
				w("%s\n\n", x.Source(true))
				break
			}

			switch y := x.VarSpec.(type) {
			case *gc.VarSpecNode:
				nm := y.IDENT.Src()
				if !strings.HasPrefix(nm, "x__") && !strings.HasPrefix(nm, "s__") {
					w("%s\n\n", x.Source(true))
					break
				}

				vars[x] = nm
				xvars[nm] = x
			default:
				w("%s\n\n", x.Source(true))
			}
		case *gc.ConstDeclNode:
			w("%s\n\n", x.Source(true))
		case *gc.TypeDeclNode:
			w("%s\n\n", x.Source(true))
		case *gc.FunctionDeclNode:
			switch nm := x.FunctionName.IDENT.Src(); {
			case nm == "__ccgo_fp":
				w("%s\n\n", x.Source(true))
				continue
			case nm == "main":
				// nop
			case nm == "init":
				s := x.Source(true)
				initNum++
				nm := fmt.Sprintf("%s%v", nm, initNum)
				initFuncs[nm] = x
				ix := strings.Index(s, "func init")
				// func init
				head := s[:ix]
				tail := s[ix+9:]
				tail = rename(tail, funcs)
				w("%sfunc (cc *CC) init%v%s\n\n", head, initNum, tail)
			default:
				s := x.Source(true)
				ix := strings.Index(s, "{")
				// func foo(tls *libc.TLS... {
				head := s[:ix]
				head = strings.Replace(head, "(tls *libc.TLS", "(tls *libc.TLS, cc *CC", 1)
				tail := s[ix:]
				tail = rename(tail, funcs)
				w("%s%s\n\n", head, tail)

			}
		default:
			fail(1, "%T", x)
		}
	}

	w("\n\ntype CC struct{\n")
	w("fopen map[uintptr]struct{}\n")
	w("mallocs map[uintptr]struct{}\n")
	w("stderr io.Writer\n")
	w("stdin io.Reader\n")
	w("stdout io.Writer\n")
	a = a[:0]
	for k := range xvars {
		a = append(a, k)
	}
	slices.Sort(a)
	initializers := map[string]gc.Node{}
	for _, nm := range a {
		vd := xvars[nm]
		vs := vd.VarSpec.(*gc.VarSpecNode)
		switch {
		case vs.TypeNode != nil:
			w("%s %s\n", nm, vs.TypeNode.Source(true))
			if vs.ExpressionList != nil {
				fail(1, "TODO")
			}
		default:
			switch x := vs.ExpressionList.Expression.(type) {
			case *gc.CompositeLitNode:
				initializers[nm] = x
				w("%s %s\n", nm, x.LiteralType.Source(true))
			case *gc.PrimaryExprNode:
				initializers[nm] = x
				w("%s %s\n", nm, primaryExprType(x))
			case *gc.OperandNode:
				if x.OperandName != nil {
					initializers[nm] = x
					w("%s %s\n", nm, x.OperandName.Source(true))
					break
				}

				if x.TypeArgs != nil {
					fail(1, "%T\n%s", x, x.Source(false))
				}

				if x.LiteralValue != nil {
					fail(1, "%T\n%s", x, x.Source(false))
				}

				fail(1, "TODO")
			case *gc.BinaryExpressionNode:
				initializers[nm] = x
				w("%s %s\n", nm, exprType(x))
			case *gc.UnaryExprNode:
				initializers[nm] = x
				w("%s %s\n", nm, exprType(x))
			default:
				fail(1, "%T(A) %v: %s", x, x.Position(), x.Source(false))
			}

		}
	}
	w("}\n\n")
	w("func newCC(pinner *runtime.Pinner) (cc *CC) {\n")
	w(`cc = &CC{
		fopen: map[uintptr]struct{}{},
		mallocs: map[uintptr]struct{}{},
	}
`)
	w("pinner.Pin(cc)\n")
	a = a[:0]
	for k := range initializers {
		a = append(a, k)
	}
	slices.Sort(a)
	for _, nm := range a {
		w("cc.%s = %s\n", nm, rename(initializers[nm].Source(true), funcs))
	}
	a = a[:0]
	for k := range initFuncs {
		a = append(a, k)
	}
	slices.Sort(a)
	for _, nm := range a {
		w("cc.%s()\n", nm)
	}
	w("return cc")
	w("}\n")

	// Fix qsort comparators. The per-function rewrite above gives every function
	// an extra cc *CC parameter, but libc.Xqsort invokes its comparator through
	// the C ABI func(*libc.TLS, uintptr, uintptr) int32 and cannot pass cc. For
	// each comparator F registered via __ccgo_fp inside a libc.Xqsort call, emit a
	// top-level trampoline F__ccb with that exact signature which recovers the
	// active *CC from ccCurrent (a package global set at Main entry, see
	// flexcc.go) and forwards to F, and point the call site at F__ccb. Assumes the
	// comparator is written inline as __ccgo_fp(F) on the Xqsort call line, which
	// holds for every qsort in the pinned flexprop source.
	gen := buf.String()
	var cbs []string
	seen := map[string]struct{}{}
	gen = qsortCbRE.ReplaceAllStringFunc(gen, func(m string) string {
		fn := qsortCbRE.FindStringSubmatch(m)[1]
		if _, ok := seen[fn]; !ok {
			seen[fn] = struct{}{}
			cbs = append(cbs, fn)
		}
		return strings.Replace(m, "__ccgo_fp("+fn+")", "__ccgo_fp("+fn+"__ccb)", 1)
	})
	buf.Reset()
	buf.WriteString(gen)
	slices.Sort(cbs)
	for _, fn := range cbs {
		w("\nfunc %s__ccb(tls *libc.TLS, a uintptr, b uintptr) int32 {\n\treturn %s(tls, ccCurrent, a, b)\n}\n", fn, fn)
	}

	if err := os.WriteFile(destFn, buf.Bytes(), 0660); err != nil {
		fail(1, "%v", err)
	}

	// libc.X__builtin_snprintf(
	// libc.X__builtin_vsnprintf(
	// libc.Xexit(
	// libc.Xfclose(
	// libc.Xfopen(
	// libc.Xfprintf(
	// libc.Xfreopen(
	// libc.Xprintf(
	// libc.Xsprintf(
	// libc.Xvfprintf(
	// libc.calloc(
	// libc.free(
	// libc.malloc(
	// libc.realloc(

	sedArgs := []string{"-i",
		"-e", `s/package main/package flexcc/g`,
		"-e", `s/"reflect"/"io";"reflect";"runtime"/g`,
		"-e", `s/\<libc\.Int32FromInt32$/int32/g`,
		"-e", `s/\<libc\.UintptrFromInt32$/uintptr/g`,
		"-e", `s/\<libc\.BoolUint8$/uint8/g`,
		"-e", `s/(\*(\*func(\*libc\.TLS/(*(*func(*libc.TLS, *CC/g`,

		"-e", `s/libc.Xcalloc(tls,/calloc(tls, cc,/g`,
		"-e", `s/libc.Xexit(tls,/exit(tls, cc,/g`,
		"-e", `s/libc.Xfclose(tls,/fclose(tls, cc,/g`,
		"-e", `s/libc.Xfopen(tls,/fopen(tls, cc,/g`,
		"-e", `s/libc.Xfprintf(tls,/fprintf(tls, cc,/g`,
		"-e", `s/libc.Xfree(tls,/free(tls, cc,/g`,
		"-e", `s/libc.Xfreopen(tls,/freopen(tls, cc,/g`,
		"-e", `s/libc.Xmalloc(tls,/malloc(tls, cc,/g`,
		"-e", `s/libc.Xprintf(tls,/printf(tls, cc,/g`,
		"-e", `s/libc.Xrealloc(tls,/realloc(tls, cc,/g`,
		"-e", `s/libc.Xvfprintf(tls,/vfprintf(tls, cc,/g`,
	}

	// strupr and strrev come from util/ only on darwin (linux and windows resolve
	// them to libc), so only there do they get *CC-threaded -- and the threading
	// mis-forms their signature into `(tls, cc *libc.TLS, ...)` (both params typed
	// *libc.TLS) instead of `(tls *libc.TLS, cc *CC, ...)`. The bodies are correct;
	// only these two leaf signatures need the type split restored.
	if goos == "darwin" {
		sedArgs = append(sedArgs,
			"-e", `s/func x__strupr(tls, cc \*libc.TLS,/func x__strupr(tls *libc.TLS, cc *CC,/`,
			"-e", `s/func x__strrev(tls, cc \*libc.TLS,/func x__strrev(tls *libc.TLS, cc *CC,/`,

			// Redirect the two libc functions that are panic(todo()) stubs for darwin
			// to the hand-written implementations in supplement_darwin.go. On linux
			// these are real libc entries and must not be rewritten.
			"-e", `s/libc.Xungetc(tls,/xUngetc(tls,/g`,
			"-e", `s/libc.Xabort(tls)/xAbort(tls)/g`,
		)
	}

	// The windows backend needs fixups the linux one does not, so they are gated on
	// the target rather than relying on the patterns being absent from linux.
	if goos == "windows" {
		sedArgs = append(sedArgs,
			// Codegen the Go compiler rejects (each a single occurrence): getcwd is
			// mapped to libc.Xgetcwd but with an int32 length that will not convert to
			// its Tsize_t parameter; and miniz's ~mask folds to the constant -4096,
			// which cannot convert to uint32 (complementing the uint32 is equivalent).
			"-e", `s/libc.Xgetcwd(tls, \([^,]*\), int32(260))/libc.Xgetcwd(tls, \1, libc.Tsize_t(260))/g`,
			"-e", `s/uint32(^int32(_TDEFL_MAX_PROBES_MASK))/(^uint32(_TDEFL_MAX_PROBES_MASK))/g`,

			// Redirect the libc functions that are panic(todo()) stubs for windows to
			// the hand-written implementations in supplement_windows_amd64.go. On linux
			// these are real libc entries and must not be rewritten. Xstat is itself
			// real but forwards to the Xstat64 stub, so it is redirected too.
			"-e", `s/libc.XGetModuleFileNameA(tls,/xGetModuleFileNameA(tls,/g`,
			"-e", `s/libc.Xtime(tls,/xTime(tls,/g`,
			"-e", `s/libc.Xungetc(tls,/xUngetc(tls,/g`,
			"-e", `s/libc.Xabort(tls)/xAbort(tls)/g`,
			"-e", `s/libc.Xstat(tls,/xStat(tls,/g`,
		)
	}

	sedArgs = append(sedArgs, destFn)
	if err := shell("", gsed, sedArgs...); err != nil {
		fail(1, "%v: err=%v", gsed, err)
	}
}

var (
	re  = regexp.MustCompile(`\b[sx]__[a-zA-Z0-9_]+\b`)
	re2 = regexp.MustCompile(`\b[sx]__[a-zA-Z0-9_]+\b\(tls`)
	re3 = regexp.MustCompile(`}\)\)\)\(tls\b`)
	// qsortCbRE matches a libc.Xqsort call whose comparator is registered inline
	// as __ccgo_fp(F), capturing F. Used to trampoline C-ABI qsort comparators
	// (see main2lib). [^\n]* keeps the match on one line; the anchoring on
	// __ccgo_fp( makes it capture the comparator, not any s__ identifier that
	// appears earlier in the Xqsort arguments (e.g. cc.s__globalBytecodes).
	qsortCbRE = regexp.MustCompile(`libc\.Xqsort\([^\n]*__ccgo_fp\(([sx]__[A-Za-z0-9_]+)\)\)`)
)

func rename(s string, funcs map[string]struct{}) string {
	s = re.ReplaceAllStringFunc(s, func(s string) string {
		if _, ok := funcs[s]; !ok {
			return "cc." + s
		}

		return s
	})
	s = re2.ReplaceAllStringFunc(s, func(s string) string {
		return s + ", cc"
	})
	return re3.ReplaceAllStringFunc(s, func(s string) string {
		return s + ", cc"
	})
}

func primaryExprType(n *gc.PrimaryExprNode) string {
	if n.Postfix != nil {
		return n.PrimaryExpr.Source(true)
	}

	switch x := n.PrimaryExpr.(type) {
	default:
		fail(1, "%T(B) %v: %s", x, x.Position(), x.Source(false))
	}

	panic("unrechable")
}

func exprType(n gc.Expression) string {
	for {
		switch x := n.(type) {
		case *gc.BinaryExpressionNode:
			n = x.LHS
		case *gc.PrimaryExprNode:
			if x.Postfix != nil {
				return x.PrimaryExpr.Source(true)
			}

			fail(1, "%T(D) %v: %s", x, x.Position(), x.Source(false))
		case *gc.OperandNameNode:
			switch s := strings.TrimSpace(x.Source(false)); s {
			case "__ccgo_ts":
				return "uintptr"
			default:
				fail(1, "%T(E) %v: %s %q", x, x.Position(), x.Source(false), s)
			}
		case *gc.UnaryExprNode:
			n = x.UnaryExpr
		default:
			fail(1, "%T(C) %v: %s", x, x.Position(), x.Source(false))
		}
	}
}
