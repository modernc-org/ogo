# Changelog

Notable changes per release. The **Language** section is what changes for code you
write; the rest is the toolchain around it.

OctoGo is an early preview and its version numbers say so: releases are cut from
`master` roughly weekly, and each one may reject a program the last one accepted —
those are called out under **Behaviour changes**, and they are almost always the
compiler catching something it should have caught before.

Releases before v0.9.0 predate this file; see
[the releases page](https://github.com/modernc-org/ogo/releases).

A released section is frozen: it says what that release did, and a later fix to the
same area is a new entry under **Unreleased**, not an edit to the old one. Amending a
shipped section tells a reader on that version that they have behaviour they do not.
`git show vX.Y.Z:CHANGELOG.md` is the check.

## Unreleased

### Fixed

- **A wrong program accepted, silent, in v1.0.0-rc.7 alone: a constant index
  or slice bound past an array's end in a function or a method named `_`**,
  `func _() { var x [1]struct{}; _ = x[A-1] }` with A past 1, the guard go
  generate's stringer writes beside each String method, or `_ = x[1:3]` of a
  `[2]int`. Go refuses such a program, "index 1 out of bounds [0:1]"; rc.7
  wrote nothing of a function named `_`, taking the checker's word for all Go
  asks of its body, and these bounds are checked where the C is written, so
  the program built, and a stringer's guard caught no constant renumbered
  under it. Such a function or method is written again, under a numbered C
  name, so two of them are no redefinition, and every check a function of
  another name is given is asked of it. Found by dom165's mutants.

## v1.0.0-rc.7

The seventh release candidate for v1.0, tagged after three clean rounds in a
row, dom162, dom163 and dom164, as rc.1 and rc.4 were. Of the sixteen rounds
since rc.6 -- fifteen domain programs and the gaps listed for users measured
again for these notes -- six found silent faults, each fixed here; the last
three found none, and dom164's two loud faults are fixed here too. Rounds
against rc.7 count from 0 of 3, and its two weeks in public from its release:
v1.0.0 is the candidate that passes three more clean rounds and two weeks in
public with no silent fault found.

### Fixed

- **A build refused as ogo's fault: a constant divisor of a 64-bit division
  in a composite literal's element, after an expression**, `S{q: x * 3 /
  E(1<<15)}` or `[2]E{-x / E(-1), 0}` for a 64-bit E. The divisor was spelled
  as a literal's own value, `32768` and `-1` with no width, and the target's
  compiler passed it as one word where the division helper takes two: it
  warned "Bad number of parameters in call to ogo_div_int64_t", and `ogo
  build` refused the program. Where the dividend was a name, a field or a call
  the backend widened it right and the program built and ran right. The
  divisor is spelled at 64 bits wherever the division stands now. Found by
  dom164's sweep of its mutants' rows.
- **A build that never ended: a small function on a recursion, of a 64-bit or
  a float32 parameter**, `func g(a int64, b float32) float32 { if a == 1 {
  return b }; return float32(a%7) + g(1, b)*2 }`. A function of a few
  statements is marked for the backend to inline, and the backend's inliner
  copied this one into itself until the build was killed; over ints it kept
  it a call, and two functions calling each other did the same. A function
  on a recursion of the C, through itself or through others, keeps no mark
  now; a call through an interface or a function value is none, the inliner
  following neither. Found by dom164.
- **A wrong program accepted, silent: a constant slice bound past an array's
  or a constant string's end, with another bound a variable**,
  `s.srcBuf[i:bufLen]` of a `[bufLen - 1]byte`, `a[i:5]` or `a[:i:5]` of a
  `[4]int`, `"abc"[i:5]`. Go refuses such a program, "index 5 out of bounds
  [0:5]"; the bounds were asked only where every one of them was a constant,
  so with a variable beside a wrong one the program built, and panicked as
  it ran, or with `--unchecked` read past the array. Each constant
  bound is checked on its own now, and the order among those known, as Go
  checks them. So it was for an array, a field's array through a pointer, a
  pointer to an array, a defined array type, a package array and a string
  constant, since v0.11.0, v1.0.0-rc.6 among them. Found by dom161's
  mutants.
- **A wrong binary, silent: printf's `%T` of an operand that may panic, and a
  print of an array of no elements**, `printf("%T\n", 7/z)` with z zero,
  `printf("%T\n", p.v)` of a nil p, `printf("%v\n", a[j])` of a `[2][0]int`
  with j past its end: the type is folded into the format, and an array of no
  elements prints `[]` from its type, and either evaluated the operand only
  where it calls or receives. So the line printed where Go panics, and the
  program went on. So it was for `%T` alone, first or with a width, and for an
  array of no elements under any verb, of ints, structs or Stringers, the
  operand a division, an index, a dereference, a field through a nil pointer,
  a slice's bounds or an assertion; a `%T` after another argument, two of
  them and a deferred printf panicked as Go's. The operand is evaluated now,
  for its panic, where it stands. 54 rows of the measurement's printed where
  Go panics on the host, and the target's builds were silent; by the source
  since v0.23.0 for `%T`, printf's first, and v0.41.0 for an array of no
  elements, v1.0.0-rc.6 among them. Found by v1.0.0-rc.7's measurement of
  the listed gaps.
- **A build refused, loud: a type assertion on a parenthesised head where an
  interface stands**, `useAny((r.src).(*A))`, `return (r.src).(J)`, `a ==
  (r.src).(*A)`, an append of one: the assertion was typed by nothing, and
  the C passed the asserted pointer bare for an interface, which neither
  compiler builds. On a call, `(get()).(*A)`, `(getR().src).(J).N()`, it was
  "this form is not supported yet", with no position, and a parenthesised
  head was refused in a declaration, an assignment, a field and a literal,
  "an interface holds a pointer", where Go takes it. The parentheses group
  nothing, and the chain is read as it is written without them. Loud: no
  binary was ever wrong. 97 rows of the measurement's 648 were C gcc refuses
  and 188 refusals, every one of the 82 built for the target refused by the
  backend; v1.0.0-rc.6 writes the same C. Found by v1.0.0-rc.7's measurement,
  beside dom153's listed row of an assertion past a chain's first step.
- **A build refused, loud: a literal of an array with an empty extent further
  in**, `[2][0]int{{}, {}}`, `[][0]int{{}, {}}`, `[][2][0]int{{{}, {}}}`: its
  rows were written `{0}` each, an element they do not have. gcc refused it,
  and at file scope the target's compiler crashed, "integer divide by zero";
  in a function the target built it right. They have no bytes, and are
  declared without an initializer now, where their values do nothing. Loud:
  no binary was ever wrong. A struct's field of such an array, `S{z:
  [2][0]int{{}, {}}}`, is still refused, the row of a field of no bytes in an
  initializer. Found by v1.0.0-rc.7's measurement.
- **A build refused, loud: a method whose result travels through an out
  parameter, called on a parenthesised call where a value stands**,
  `p.Dot((a0.Add(a1.V)).Add(b0.Add(b1.V)))` of a struct of three float64s:
  the C called the method with no out parameter. gcc refused it, and so did
  the target's compiler, or it warned, which `ogo build` refuses. So it was
  for a struct of more than 16 bytes, which the target's compiler would
  return on its heap, and for a struct holding an array, with a call in
  parentheses as the head, `(a.Add(b)).Add(c)`, `(mk()).Add(c)` and the
  same in two pairs, wherever a value goes but a call statement. The call is
  a statement into a temporary of the frame now, as `a.Add(b).Add(c)` is
  written. Loud: no binary was ever wrong. 108 of the sweep's 360 rows by
  master before the fix, whose emitParenMethod is v1.0.0-rc.6's byte for
  byte; by the source since v0.43.0 for a struct holding an array and v0.55.0
  for one the heap would return. Found by dom157, github.com/golang/geo's edge
  crossings.
- **A wrong binary, silent: a struct holding by value a type defined over a
  struct that holds a pointer to it**, `type B struct { x int; next *R }`,
  `type R B` and a `struct { r R; y int }`: the typedefs of B and R waited on
  each other, the C declared the holding struct before B's body, and gcc
  refused it, "field has incomplete type", where the target's compiler built
  a binary placing what follows the struct as if R had no bytes. On a
  P2-EDGE such programs printed the struct's other fields, the variables
  after it and a copy passed by value wrong, or hung before their first
  line; a local holder printed right. A type defined over a struct or an
  interface by name is declared with the structs' forward declarations now,
  before any type's body. In v1.0.0-rc.6, measured. Found by dom156's sweep
  of the slice's fault in the next entry.
- **A build refused, loud: a slice of a type defined over a struct holding a
  slice**, `type R B` of a `B struct { fs []F }` beside a `[]R`, and so where
  B held an array of slices or a struct holding one: the C declared the
  slice of R before `typedef B R;`, "unknown type name" to gcc and to the
  target's compiler, and `ogo build` called it a fault of its own. Loud: no
  binary was ever wrong. In v1.0.0-rc.6, measured. Found by dom156,
  knx-go's DescriptionRes.
- **A build refused, loud: a run of more than 79 tests the C writes as one
  expression**, which the target's compiler refuses, "Expression too
  complicated or symbol definition loop" (it evaluates 80 levels), and
  `ogo build` called a fault of its own: an assertion or a type switch case
  of an interface, which tests every type implementing it, fmt's
  `p.arg.(Stringer)` over 187 types among them; errors.As; the layout check,
  a test for every `unsafe.Sizeof` site; `==` of a struct of more than 79
  fields; a case of more than 79 values or tests; and a program's own run of
  `&&` or `||` of more than 79 operands. Such a run is written in halves now,
  the same tests in the same order. Still refused: a run of 80 operands or
  more of any other operator, `a + b + ...`, and a type switch case naming
  more than about 130 concrete types, for each of which the target's
  compiler takes a cog register. Loud: no binary was ever wrong. In
  v1.0.0-rc.6, measured. Found by dom156, knx-go's 174 DPTs under fmt.
- **A false refusal: a field of a function type called on a variable of a
  type defined over a struct type**, `p.fn(21)` of a `p *R` for `type R B`
  and a `B struct { fn func(int) int }`, was refused "type R has no method
  fn": the checker read R's fields off R's own declaration, which holds
  none. It builds now, its arguments asked as any call through a function
  value is. In v1.0.0-rc.6, measured. Found by dom156's sweep of its loud
  fault of a slice of a type defined over a struct.
- **A build refused, loud: two functions or two methods of one type named
  `_`**, which Go checks and nothing can call: `func _() { var x [1]struct{};
  _ = x[a-1] }` twice, the compile-time checks `go generate`'s stringer writes,
  were `void _(void)` twice in the C, "redefinition" in gcc and "redefining
  function or subroutine" in the target's compiler, and `ogo build` called it a
  fault of its own. Nothing of a function named `_` is written now; its body is
  checked as before. Loud: no binary was ever wrong. Found by dom154,
  github.com/pierrec/lz4's `func _()` checks beside its stringers.
- **Programs Go rejects built, silent: a method or a field named `_`
  selected, and an interface declaring a method `_`**: `t._()` called a method `func (T) _()`, `s._()`
  called it promoted through an embedded field, and `f := T._` took it as a
  method expression, where Go says "t._ undefined (type T has no field or
  method _)"; and `type I interface { _() }` built, where Go says "methods
  must have a unique non-blank name". A method named `_` is in no method set
  now, and an interface's is refused in Go's words. And a blank field was
  selected as any field: `s._ = 1`, `println(s._)` and a key, `S{_: 1}`,
  built. Every selector of `_` is refused now, "cannot refer to blank field
  or method", and the key as Go refuses it. In v1.0.0-rc.6, measured: ten of
  the rows' programs Go rejects built there. Found by dom154, the rows of its
  L2 below.
- **A false refusal: two methods of one type named `_`**, `func (T) _() {}`
  beside `func (t *T) _(n int) int`, were refused "method T._ redeclared",
  where Go's rule is about the non-blank names. They build now, their bodies
  checked as any method's. Found by dom154's gates, a run case of L2's.
- **A refusal with no position: an interface a package variable's
  initializer widens to another**, `var derived = wrap("%w: more", base)` of
  an error handed to a `...any` parameter, as lz4's `fmt.Errorf` in a package
  variable is: "a package variable of interface type needs a variable to
  widen" named no line. It names the value's now. Still refused: a package
  variable's initializer has no frame to bind the widened value in. Found by
  dom154.
- **A wrong panic message, silent: a failed assertion of an interface to
  another named no missing method, or another than Go's**: `var v any = &t;
  j := v.(J)` of a `*T` whose `N(x int)` is J's `N(x int) int` of another
  signature panicked "interface conversion: *main.T is not main.J: missing
  method " where Go names N. Where the type lacked a later method too, the
  panic named that one; where it held a method through an embedded interface
  field, or a promoted method of another signature, it named the wrong one.
  The method named is now the first the type does not hold with its
  signature, in the order Go's runtime searches them. Whether the assertion
  holds was right. In every release since v0.49.0. Found by dom153, in a
  sweep of type assertions narrowing a refusal.
- **A program Go rejects built, silent: a conversion to a slice or an array
  type written out was typed by nothing**: `rs = append(rs, [32]byte(s))` into
  a `[][31]byte` built and ran, a 32-byte value as a 31-byte element, and so did
  an `[8]byte(s)` into a `[][8]uint16`, a `[32]byte(s)` appended to a `[]byte`,
  one sent on a `chan [31]byte`, one handed to a `...[31]byte` parameter, and a
  variable declared from one, `x := [32]byte(s)`; `([]int)(xs)` appended to a
  `[][]byte` too. Where the emitter compares the C types itself -- a return, a
  declaration, an assignment, an argument, a literal -- the same was refused
  with no position. The conversion now has its type wherever its value goes,
  and each is refused in Go's words. In every release since the bare
  conversion was taken (v0.43.0), measured in v1.0.0-rc.6. Found by dom153's
  mutants, a refusal with no position read for its cause.
- **A program Go rejects built, silent: a channel variable declared from a
  value of a defined channel type lost the type's name**: `x := C(c)` of a `type
  C chan int`, then `var d D = x` of a `type D chan int`, built, a C taken for a
  D, where `var d D = C(c)` and `var x C = c; var d D = x` were refused. `ogo
  build` wrote its binary with no warning, and it printed 1 on a P2-EDGE.
  Measured in v1.0.0-rc.6. Found by dom153's L2 rows, the fix of a conversion
  to a channel type asked without the conversion.
- **A program Go rejects refused as a fault of ogo's: append asked a channel
  element nothing**: `cs = append(cs, c)` of a `chan int` into a `[]chan
  string` went to the C compiler, whose warning about a pointer to another cell
  stopped the build with "the C compiler warned about the C ogo wrote". It is
  refused in Go's words, as every other store of a channel is. Measured in
  v1.0.0-rc.6. Found as the one above.
- **Refused with no position: a conversion to a channel type written out**,
  `(chan int)(c)`, `(<-chan T)(x)`, `(chan<- T)(x)`, wherever it stood: as a
  value, a send's channel, a receive's, a select's, len's and cap's operand,
  printf's argument. It is its operand's channel now, of the type written, and
  asked what Go asks of it: a channel of the element, its direction only
  narrowed. A send whose channel is one, `(<-chan int)(c) <- 1`, had been asked
  no question of a send at all. Refused beside it: a send to an element of a
  slice of an array of channels, `cs := back[:0]; cs[0] <- v` ("cannot send to
  non-channel"), and `x := (Row)(a)` of a defined array type ("cannot copy this
  into Row"). Three programs earlier sweeps had left refused now build and
  print what Go prints: `x := (chan int)(nil)`, the same with `((nil))`, and
  `cs = append(cs, (chan int)(c))`. Found by dom153's mutants, a refusal with
  no position.
- **A build refused by the target's C compiler: a struct of more than four
  longs passed by value and named like a member the function selects**, `func
  set(k *key, p params)` storing `k.p = p` of a `params` of five ints or more,
  five float32s or five pointers: "Expecting identifier after '.'" from `ogo
  build`, where the host built it. The backend keeps such a struct whole, as it
  keeps one with a byte, a 64-bit or an aggregate member, which the parameter's
  renaming asked for; its size was not asked. Loud: no binary was ever wrong.
  In every release since the gate (2026-10-06), measured in v1.0.0-rc.6.
  Found by dom152, Go's crypto/mldsa, whose
  `newPublicKey(pub *PublicKey, pk []byte, p parameters)` stores `pub.p = p` of
  eight ints.
- **A wrong answer, silent: an array value an index reaches by a call ran
  after a call beside it**: `pair{r: l3[f()][g()], n: h()}` called `h`
  first, keyed or positional, nested or in an array literal, the array being
  copied into its element after the literal is built; and `append(s,
  l2[f()], l2[g()])`, or `append(s, l2[f()], mk(), ...)` of a call returning
  an array, ran the values in C's order or the call first. Each is evaluated
  in Go's order now. A call's arguments were right. In every release checked
  (v1.0.0-rc.6). Found by dom150, sweeping its F1's row.
- **Refused, loud: an append of a two-dimensional array value**: `gs =
  append(gs, l4[1])` of a `[][2][4]byte` wrote a helper taking a pointer to
  a byte, which gcc refused and the target's compiler warned about, so `ogo
  build` wrote no binary; the ok form too. It builds now. In every release
  checked (v1.0.0-rc.6). Found by dom150.
- **A wrong answer, silent: `==` and `!=` of arrays and structs ran the
  right operand's calls first**: `grid[f()][g()] == grid[h()][k()]`, of two
  arrays, of two structs or of a struct holding an array, wrote both operands
  as the arguments of the equality helper, whose order C leaves open, and the
  host's compiler evaluated them right to left; a literal on the right,
  `rows[f()] == [2]byte{byte(g()), 0}`, was bound ahead of the statement and
  ran first on the board as well. The left operand is bound first now where
  both do something. Strings, numbers and interfaces were right. In every
  release checked (v1.0.0-rc.6). Found by dom150, sweeping its F1's row.
- **A wrong answer, silent: a slice of an array's row two index levels down
  or more called its indexes several times**: `copy(p.ids[f()][g()][:], src)`
  of a field `[3][3][4]byte` called `f` four times, and so did a row's slice
  copied from, bound, handed on, asked its length or ranged; and in
  `l3[i][j][k():]` the bound's call ran before the row's last index. The type
  the emitter asked of such a row rendered the row, and what the rendering
  bound to keep Go's order went into the statement at each asking. Each
  index is called once now, in Go's order. A row one level down,
  `p2[i][:]`, and an element read or stored were right. In every release
  checked (v1.0.0-rc.6). Found by dom150, a crane's copy of a container's
  number into its slot.
## v1.0.0-rc.6

The sixth release candidate for v1.0, tagged out of order as rc.5 was: not
after three clean rounds in a row, but so that the fixes made since rc.5 are in
a release. Of the twenty-three rounds since rc.5, fifteen found silent faults;
and this candidate's own validation, measuring again the gaps its notes list,
found eight more, each fixed here. The count is 0: rc.6 starts no clock of its
own, and v1.0.0 still waits on a candidate tagged after three clean rounds in a
row, then three more and two weeks in public.

### Language

- **[DIFFERENCES.md](DIFFERENCES.md) says that the sign of a NaN an operation
  makes is not gc's**: Go leaves it to the implementation, and gc's ports
  differ themselves on `inf - inf`. OctoGo's `float64` sets the sign bit of the
  NaN an invalid operation makes and keeps it through arithmetic, `nan * -1`
  among it, where every port of gc flips it there; a `float32` NaN's bits
  are the C compiler's, 0x7ff00000 on the board, a quiet NaN no port of gc
  makes. Only a program
  reading a NaN's bits sees it. Its example is a test, run on the host and on
  the board. Found by dom143, a mutant of the Vorbis decoder whose float32
  arithmetic made NaNs.
- **[DIFFERENCES.md](DIFFERENCES.md) says that an operand beside a call is read in
  its turn**: OctoGo evaluates a call's arguments and an assignment's values left to
  right, so `println(c.n, c.get(), c.inc())` prints `7 7 8`, where gc runs the calls
  first and reads `c.n` after them, `8 7 8`. Go leaves that order to the
  implementation, and specs.go said OctoGo's; the page a Go programmer reads first
  did not. Its example is a test, run on the host and on the board. Found by dom134.
- **[DIFFERENCES.md](DIFFERENCES.md) says that `unsafe.Sizeof`, `Alignof` and
  `Offsetof` answer the target's layout**, which aligns a field of four bytes or
  more on four, an array of bytes among them, where gc aligns an array as its
  element: a `struct{ ID uint32; Length uint8; Data [8]byte; IsRemote bool }`
  takes 20 bytes here and 16 in gc. specs.go said so; the page a Go programmer
  reads first did not. Its example is a test, run on the host and on the board.
  Found by dom127, can-go's TestFrame_Size.
- **specs.go and [DIFFERENCES.md](DIFFERENCES.md) say where unreachable code is
  refused**: after a terminating statement as Go's specification defines one --
  a `return`, a `goto`, a `panic`, a `for` with no condition and no `break`, ...
  -- where `go vet` reports it too. A statement after a `break` or a `continue`,
  which vet reports as well, builds and runs as Go's does; specs.go said the
  refusal stood "exactly where go vet reports it". Found by dom142, a mutant
  that put a statement after a `continue`.
- **[DIFFERENCES.md](DIFFERENCES.md) lists a `printf` verb that does not suit its
  argument among what is refused**, `%s` of an `int32`, where `fmt.Printf` prints
  `%!s(int32=7)` and `go vet` reports it. specs.go said so; the page a Go
  programmer reads first did not. Found by dom142, a mutant that swapped two of
  a printf's argument lines.

### Behaviour changes

- **A `--gostack` slot is held to what its goroutine needs through calls of
  interfaces and function values**: a goroutine whose deep frame was an
  interface's method, a function value's or a method value's, or that called
  through a table of functions, built at `--gostack 200` where it needs 655
  longs, ran past its slot over what follows it, and printed nothing, on the
  board. The build held the slot only to the goroutine's chains of direct
  calls. A slot is held now to what the goroutine needs by the backend's
  listing until a check of its recursion takes over, the room the check
  asks for among it, each call through a register at the deepest function it
  may reach, and where the listing cannot
  say that, to its deepest chain of calls, each such call at the shallowest
  function it may reach; a smaller one is refused, "needs a stack of 655 longs
  ... more than the 200 --gostack gives it". And a method promoted from an
  embedded interface, on a recursion, is checked where it is called: a
  goroutine recursing through such methods alone ran past its slot in silence.
  In v1.0.0-rc.5; v0.50.0 printed the rows right. Found by dom144, whose
  tachograph's recorder cog, its deep frames behind interfaces, needs 2,653
  longs by the listing and built in a slot of fewer.
- **What is stored where a call leads is asked its type, and whether it is a
  place**: `*pi(1) = 1.5`, `(*pm(1)).n = "x"`, `m.me(1).wins[2] = 1.5`,
  `lib.PM(1).N = "x"` and `*lib.PI(1) = 1.5` -- alone, in a list, from one
  call's several results, by a compound assignment, in a header or a receive
  clause -- were asked nothing of the value: a float went into the int,
  truncated, on the host and on the board, and a string to the C compilers,
  which refused it, `ogo build` calling it a fault of its own. And what a call
  hands back by value was taken as a place in a for's init, `for sv(1).n = 7;
  ...` and `for lib.SA(1)[0] = 7; ...`, a store into a temporary nobody reads.
  Both are refused in Go's words. In every release checked (v0.50.0,
  v1.0.0-rc.5). Found by dom143, sweeping what Go refuses beside the targets a
  call heads.
- **An unexported field of another package is refused wherever a chain reaches
  it**: `n := lib.M.Sub.n`, `lib.MS[0].wins[1] = 7`, `lib.PMV.wins[1]++` and
  `lib.M.Me(1).wins[0] = 7` read or wrote another package's unexported field
  past the chain's first step, programs Go rejects ("cannot refer to unexported
  field"). Only a field right after the package's variable or function was
  asked, and a chain with a call read as a value. They are refused in Go's
  words, read or written, in a statement and in a header. In every release
  checked (v0.50.0, v1.0.0-rc.5). Found by dom143, sweeping what Go refuses
  beside the targets a call heads.
- **A `defer` between a label and a goto back to it is refused, as one in a
  `for` loop is**: the goto makes a loop, and Go defers a call for every pass.
  OctoGo keeps one slot of a defer's arguments, and the call ran once, with
  the last pass's: `again: defer note(i + 1); i++; if i < n { goto again }`
  ran note(3) alone where Go runs note(3), note(2) and note(1), on the host
  and on the board. A defer before the label, after the goto, or one a
  forward goto jumps past runs once and builds as before. In every release
  (v0.50.0 and v1.0.0-rc.5 checked). Found by dom140, probing the shape of
  x/net's html tokenizer, whose readScript defers ahead of a state machine of
  gotos.
- **A type switch binding the name of its operand, `switch x := x.(type)`, has
  its clauses checked as any other's**: a duplicate case (`case *T:`, `case
  nil:` or an interface twice), `var t *T = x` or `x == 3` in a clause of
  several types or in the default built, programs Go rejects, and an impossible
  case, an undefined type, a constant for a type or a method the clause's type
  lacks were refused by the C emitter, most with no position. The clauses found
  the binding for the operand, and it had no type. They are refused in Go's
  words, at Go's lines, and so in the init form, `switch x := x; x :=
  x.(type)`, and of a field, `switch h := h.i.(type)`. In every release
  (v0.50.0 and v1.0.0-rc.5 checked). Found by dom138, a mutant of its
  template interpreter.
- **A function literal's parameter or named result declared again at the top of
  its body is refused, as Go refuses it**: `func(n int) int { n := 5; return n
  }` ("no new variables on left side of :="), `var n int`, `const n = 4`, `type
  n int` and `var s = ...` of a result `s` ("n redeclared in this block"), in a
  literal in a function, at package level, or behind `go` or `defer`, built
  where Go rejects them, five of them for the target with no word. A declared
  function's were refused already. Found by dom137.
- **nil in parentheses is refused where Go refuses nil**: `var a [2]int =
  (nil)`, `var s S = (nil)` of a struct type and `(nil) == (nil)` built, three
  programs Go rejects; they are refused in Go's words, as a bare nil is. And
  `(nil)()` was C no C compiler builds; it is refused as `nil()` is. Found by
  dom135.

### Toolchain

- **The C backend carries two more fixes of its own**, regenerated on all five
  platforms on 2026-12-05 at the same spin2cpp pin: a variable index into an
  array member of a small local struct the backend holds in registers reads and
  writes the member's own registers (internal/outasm.c.diff), and an array
  member given a single value, the 0 of `{0}`, has every element initialized
  (internal/functions.c.diff); both faults are below, with what the emitter
  writes to route around them, which stays. Of 1752 programs (doc/, the run
  cases, seeds 1-400, the domain programs and the two faults' rows) the 23 the
  fixes build differently run on a P2-EDGE as on the host, and the five
  platforms build them alike.

### Fixed

- **A wrong answer, silent: a chain of methods handing back their receiver,
  on a literal's or a local's address**: `gsym = (&Sym{...}).Self().Self()`,
  `(&Sym{...}).Self().Reg()` and `(&l).Self().Self().Reg()` kept the literal or
  the local past the frame, where one call is refused. Each call of the chain
  is asked as the first is now. In every release checked (v1.0.0-rc.5). Found
  by rc.6's measurement of the listed gaps.
- **A wrong answer, silent: a value read through a star over a chain**:
  `gex = (*o.in).ex`, `gw = *o.in`, `gwp = &(*o.in)`, `gex = (*o.in).Ex()`
  and `keep = (*o.c).Buf()` of an `o` whose field holds a literal's or a
  local's address kept a local array's view or the literal past the frame,
  where `o.in.ex` is refused, and so did `v := *second(&x)` of a local array's
  view two pointers past x: a star over a name was asked, and over anything
  else nothing was. Refused now as the shorthand is; and so is a local slice's
  header read through a pointer conversion, `g = *(*[]byte)(unsafe.Pointer(&s))`
  of an `s` viewing a local array, which kept the view too. In every release
  checked (v1.0.0-rc.5). Found by rc.6's measurement of the listed gaps, the
  row of rc.5's fix of `(*z).ex`.
- **A wrong answer, silent: an interface holding a literal's address, handed
  to a method that keeps it**: `var i Reger = &Sym{...}; i.Reg()` built, the
  package variable the method stores its receiver in pointing into a dead
  frame; so did `x.(*Sym).Reg()` and `x.(Reger).Reg()` of an `x` holding a
  local's or a literal's address, and `Reger(&l).Reg()`. Refused now as
  `p.Reg()` of a pointer to the same is; main's outermost block may still. In
  every release checked (v1.0.0-rc.5). Found by rc.6's measurement of the
  listed gaps.
- **A wrong answer, silent: a part of a composite literal a local pointer
  holds, kept past the frame**: `h := &H{y: Sym{...}}; h.y.Reg()` of a method
  keeping its receiver, `gsym = &h.y`, `gsym = h.y.Self()`, `a := &[1]Sym{...};
  a[0].Reg()` and `s := &[]Sym{...}; (*s)[0].Reg()` built, where the same on a
  local is refused, and the package variable pointed into a dead frame; so did
  a literal's address a field holds, `o := O{c: &Code{...}}; keep =
  o.c.Buf()`. Refused now as a local's part is; main's outermost block, which
  outlives every cog, may still. In every release checked (v1.0.0-rc.5). Found
  by rc.6's measurement of the listed gaps, the rows of rc.5's fix of a
  literal a local pointer holds.
- **A program Go rejects, built: an element of an array a call hands back
  was typed by its Kind**: `t := mk(); var b byte = t[1]` of a `func mk()
  [4]R`, `type R uint8`, built where Go refuses it, and so did the same
  through a pointer to an array or a slice a call returns, one of a call's
  several results and another package's call, and `case byte(2):` in a switch
  on an R. The element is of the type the result is written with now, as
  `var t [4]R` has it. In every release checked (v1.0.0-rc.5). Found by rc.6's
  measurement of the listed gaps, dom114's listed rows.
- **A program Go rejects, built: a typed float constant's step past its
  type**: `float32(1e38) * 10 / 10`, `float64(1e308) * 10 / 10` and `F(1e308)
  * 10 / 10` of a `type F float64` fold back into range, and built, where Go
  refuses the step past the type as it refuses an integer constant's; an
  array's length, `[int8(100) * 2 / 2]int`, asked neither. Refused now at the
  step. In every release checked (v1.0.0-rc.5). Found by rc.6's measurement
  of the listed gaps.
- **A program Go rejects, built: a conversion to a type in parentheses was no
  constant**: `(byte)(255) + 1`, `-(int8)(-128)`, `(int8)(m)` of a constant
  past an int8, `case (int8)(200):` in a switch on an int8, `case (int)(1):`
  beside `case int(1):` and `[3]int{(int)(3): 5}` built, where Go refuses each
  as it refuses the conversion written `byte(255)`, and the C wrapped the
  value. The checker asked for a constant conversion only of a type's name;
  `(T)(x)` is read as `T(x)` now, by the checker and by the emitter's folds,
  so `var a [(int)(3)]int`, a constant index and a constant's value written
  so are constants too, where they were refused or computed at run time. In
  every release checked (v1.0.0-rc.5). Found by rc.6's measurement of the
  listed gaps, the row of dom127's conversion in parentheses.
- **A wrong answer, silent: a method a type declares itself lost to the
  method of an interface it embeds**: `t.M(b)` of a struct embedding an
  interface `I`, with `func (t *T) M` of its own, called `I`'s, on the
  variable, on a pointer and through an interface the struct was put in, and
  panicked "nil pointer dereference" where `I` was nil. Go's selector rule is
  one search over fields, declared methods and an embedded interface's
  methods, the shallowest winning, and each kind was searched for alone: a
  method declared two levels down was called where an interface one level
  down has the method, a function field two levels down likewise; a method
  one level down was typed as an interface's two levels down, C no compiler
  builds; a type whose field shadows an interface's method was taken to
  implement the interface; and a declared method and an interface's, or two
  interfaces', at one depth, which Go refuses as an "ambiguous selector",
  built and called the first. They are resolved by Go's one search now, and
  the ambiguous ones refused. In every release checked (v1.0.0-rc.5). Found
  by dom149, pion/rtcp's RunLengthChunk beside the PacketStatusChunk
  interface it embeds.
- **A wrong answer, silent: a for clause declaring several names read
  them in its condition as the variables outside the loop are typed**:
  `for a, b := 0, -7; b/2 == -3; {` where an outer `b` is a `uint32`
  divided unsigned, and the loop ran no pass where Go runs one; so did a
  remainder, and an `int8`'s sum wrapped by the outer variable's width or
  not at all. Where the outer name is of another kind, or no variable
  outside has it, `for n, err := 0, error(nil); err == nil; {`, the C was
  one no compiler builds. The condition is written after the names are
  declared now, as it was for one name and for a call's several results;
  every run case and fuzzer seed compiles to the same C as before. In
  every release checked (v1.0.0-rc.5). Found by dom148, x/text's
  unicode/norm on the host.
- **A function ending in a select whose every clause returns builds on the
  host**: `select { case v := <-ch: return v }` as a function's last
  statement, which Go takes for a terminating statement, wrote C the host's
  compiler refused, "control reaches end of non-void function", under
  `-Werror`; the target built it. The C says now that nothing follows such
  a select, to the host's compiler alone; the target's binaries are
  unchanged. In every release checked (v1.0.0-rc.5). Found by dom147, the
  sweep of its silent fault's rows on the host, a select's clause hiding a
  named result.
- **A wrong answer, silent: a named result hidden by an inner declaration was
  not what a deferred call changed**: where a declaration of an inner block
  hides a named result, `if err := check(); err != nil { return err }` under
  `defer wrap(&err)`, the return stored its value into the inner variable,
  and the deferred call changed a result that still held its old value; the
  caller got the value as listed, not what the deferred call left. Every kind
  of result, every declaration form that hides one. And a bare `return` where
  a variable, a constant or a type hides a result, which Go refuses ("result
  parameter err not in scope at return"), built; it is refused now. A type
  switch's clause hiding the result, `return *r`, was refused, its lifetime
  asked of the inner pointer. In every release checked (v1.0.0-rc.5). Found by
  dom147, golang.org/x/mod's module.CheckPath.
- **A wrong answer, silent: a pointer to an interface in a type switch's case
  was taken for the interface**: `case *I:` of an interface `I` was a clause
  for every type implementing `I`, so a `*I` went to the default and a `*D`
  implementing `I` to the `*I` clause, the name bound to it; and a case or an
  assertion of `*I` under an interface asking for a method, which Go finds
  impossible, built. `case *error:` and `case *any:` were refused with no
  position. In every release checked (v1.0.0-rc.5). Found by dom146, sweeping
  the row of `case *error:`, which its first fix left refused.
- **A program whose C runs past line 32,767 builds**: `ogo build` refused it
  as a fault of ogo's, "the C compiler warned about the C ogo wrote", for the
  backend's preprocessor's `Line number "32768" got beyond range`. 32,767 is
  the least line number C90 asks a compiler to count to, and the preprocessor
  checks the line it counts against it only to warn: the lines past it are
  counted right, and the binary is the one `--allow-backend-warnings` built.
  The warning is passed over now, and not shown. A program of about 30,000
  lines met it. Loud: no binary is changed. In every release since v0.49.0,
  which made a backend warning fail the build. Found by dom146, the round's
  own program once its cell was written.
- **The address of a variable of a basic type appended to a slice of an
  interface**, `append(all, &x)` of an `int` into a `[]any` or any other
  interface slice, was refused "cannot use &x (int) as any value in append":
  the address was taken for its pointee, a value of a basic type, which no
  interface holds here. A struct's or an array's address went in, and an
  `int`'s did everywhere else a value goes into an interface. In every
  release checked (v1.0.0-rc.5). Found by dom146, msgp's tests appending
  `&ints[i]` to a `[]interface{}`.
- **A wrong answer, silent: a value of one empty interface viewed as another
  held nothing**: `var a any = p` of a `type P interface{}` holding a `*int`,
  a `**int`, a `*[2]int`, a pointer to a slice or to any type the program
  gives no name, and the same handed on, returned or assigned, gave an `any`
  a type switch took for nil, `%T` printed `<nil>` and an assertion failed;
  and a `case any:` binding or a `v.(any)` of a value of any interface did so
  whatever the value held. Go's holds the pointer. The view chose its table
  among the types the program names, and `case any:` and `.(any)` among none.
  A view of one empty interface as another now asks every table the program
  makes for the first, and a view into an empty interface every type
  implementing the source. In every release checked (v1.0.0-rc.5). Found by
  dom146, sweeping a refusal met porting msgp's tests.
- **A recursion's first check passes where the build said the stack fits**:
  a check at the entry of a function on a recursion asks for the deepest the
  function may go before the next check, past its own frame, a call through
  an interface or a function value reaching the deepest function it may; and
  the build held `main`'s stack, and a goroutine's `--gostack` slot, to the
  function's frame alone there. A program whose Hub RAM left `main` the stack
  the build said it needed, a goroutine the slot it said fits, panicked
  "goroutine stack overflow" at its first check where Go runs and the run
  had room: the recursion's end could call an interface's method of 400
  longs, and called one of 1. The build charges a checked function now as
  its check reads the stack, and a stack or a slot short of that is refused.
  Loud: no binary is changed, and none ran on past its stack. In every
  release since the checks (v1.0.0-rc.5 checked). Found by dom144, where
  F1's checks of interfaces' thunks stood deep in the recorder's chain.
- **A place a call leads to, stepped or assigned in a header**: `if pm(1).n++;
  ...`, `switch *pi(1) += 2; ...`, `for pm(1).wins[0] = 0; ...`, a for's post
  `(*pm(1)).n++`, a list's `*pi(1), n = 7, 1` and a receive clause's
  `pm(1).n = <-ch` were refused by the C emitter, "unsupported target in an init
  statement" and the like, with no position, where a statement of its own
  built. They build, each call made once and in Go's order, on the host and on
  the board. Loud: no binary was ever wrong. In every release checked (v0.50.0,
  v1.0.0-rc.5). Found by dom143, probing its DAC cog's `if inWin++; inWin ==
  meterN` over a call's result.
- **A program Go refuses is refused in Go's words: a byte of a string stepped or
  incremented**, `g.s[0] += 1`, `p.s[1]--`, `ss[0][1] |= 2`, `psp(1).s[0]++` or
  `(*ps)[0] = 'x'` of a `ps *string`, in a statement or a header, went to the C
  compilers, which refused an assignment to a cast, `ogo build` calling it a
  fault of its own. Only `=` was asked, and a name's own byte, `s[0]++`. Loud: no
  binary was ever wrong. In every release checked (v0.50.0, v1.0.0-rc.5). Found
  by dom143, sweeping what Go refuses beside the targets a call heads.
- **A field or an element of what another package's function returns,
  assigned**: `lib.PM(1).Wins[2] = 7`, `lib.PS(1)[1] = 7` and `lib.PM(1).Sub.A[1]
  += 7` were refused, "cannot assign to lib.PM", as if the function were
  assigned to; a single field, `lib.PM(1).N = 7`, built. They build. In every
  release checked (v0.50.0, v1.0.0-rc.5). Found by dom143, sweeping the targets
  a call heads across a package boundary.
- **A build refused by both C compilers, or by `ogo build`: nil handed to a
  goroutine or to a deferred call**. `go worker(nil)` for a slice parameter
  was written `0` into the goroutine's slot, as was nil at a deferred
  function literal's slice parameter, and a variadic pack's slice element of
  a deferred call: "incompatible types" from gcc, "Expected multiple values"
  from the target's compiler. `defer f(nil)` and `defer t.m(nil)` for a
  slice, a pointer, a channel, a function or an `unsafe.Pointer` parameter
  were refused as "cannot infer the type of a deferred call argument". nil
  is now its parameter's zero, as a plain call writes it. Loud: no binary
  was ever wrong. Found by dom141: an induction hardening line's plant cog
  started with no saved state.
- **A build that took past ten minutes: an interface value viewed as another
  interface over many types**, twenty types put into an interface and a value
  of it handed as an `any` ten times in one function, kept `ogo build` in the
  target's C compiler for more than ten minutes (ten types, 47 s). Each such
  view tests which type the value holds, and the tests were written as a chain
  of `else if`, whose jumps the backend's dead-register pass follows ahead
  eight deep, every way. The tests are written each on its own, the same
  meaning, since a value holds one type: the program builds in a second. In
  every release checked (v0.50.0, v1.0.0-rc.5). Found by dom139: x/net's bpf
  tests, its twenty instruction types.
- **A build refused by both C compilers: a negative constant negated in a
  composite literal's element**, `LoadExtension{Num: Extension(-extOffset +
  k)}` of a `const extOffset = -0x1000`, or `[]int32{-small}` of a `const small
  int32 = -7`, or a package variable's `var p int = -c`, was written
  `--4096`, a decrement: "lvalue required as decrement operand" from gcc,
  "Internal Error: emitting move to immediate" from `ogo build`. A constant
  there is written as its value, and the minus before it read the
  constant's name, not the value's sign. Loud: no binary was ever wrong. In
  every release checked (v0.50.0, v1.0.0-rc.5). Found by dom139: x/net's
  bpf, its LoadExtension.
- **A wrong answer, silent: an interface value assigned a nil interface of
  another interface type was not nil**: `a = y` of an `any` holding a pointer
  and a nil `I`, or of an `any` given an `I` a call returns nil, left
  `a == nil` false where Go's is true, on the host and on the board. The store
  wrote the nil data word and set the table only where the source holds a
  type, so the target kept its old table. A declaration was right, its
  variable declared zero first; an assignment to a variable, a package
  variable or through a pointer was not. The store clears the table first. In
  every release checked (v0.50.0, v1.0.0-rc.5). Found by dom139, reading the
  emitter's rebind while timing x/net's bpf tests.
- **A wrong answer, silent, on the board: a recursion through an interface
  method, or a chain of methods called through interfaces**, `return
  p.next.Depth(n-1) + 1` six deep through a `Walker`, returned to a call it had
  left or printed nothing more, where the host was right. A call keeps its return
  address in the cog's hardware stack, eight levels deep, and the target's C
  compiler gives a function a frame, which moves the address to the hub, only
  where it saves a register across a call, holds a variable on the stack or calls
  itself by name. The function an interface's table holds for a method too big to
  be inlined into it, a call of the method and a return, has none: a recursion
  through the interface held a level every round, and a chain of ten such methods
  behind interfaces of their own, no recursion at all, ran past the eight too. The
  build reads how deep the stack goes off the backend's listing and gives a frame
  to each of the program's functions that needs one: every one on a recursion, and
  those nearest main or a goroutine on a chain past eight levels. Such a frame
  takes 28 bytes of the stack while its function runs: a goroutine that recurses
  through an interface method on a `--gostack` sized to the old need may run
  short, which its stack check says. In every release since interfaces (v0.50.0
  and v1.0.0-rc.5 checked on the board). Found by dom138: text/template/parse's
  Copy and String, through the Node interface.
- **A wrong answer, silent: a function literal's parameter or named result
  assigned by `:=`**, `n, m := two(n)` at the top of `func(n int) int { ... }`,
  declared a second n where Go assigns the parameter: the target's compiler took
  the new variable over the parameter in silence, so a pointer taken to the
  parameter before it read the old value (304 on the board where Go prints
  3104), and of a named result, `s, k := two(n)` with a bare return, the C
  neither C compiler builds, or "declared and not used: s". It is the
  parameter, as in a declared function. In every release since function
  literals (v0.50.0 and v1.0.0-rc.5 checked). Found by dom137: jsonparser's
  tests, whose literals redeclare their results.
- **A type switch case in parentheses**, `case (*T):` or `case ((*T)):`,
  which the checker took, was refused with no position ("a type switch case
  names a pointer type, an interface type, or nil"); it is the case it
  encloses. An interface, a type written out or `*(T)` in parentheses are still
  refused, at their line. Found by dom138, the row of a mutant's case.
- **printf or println of a slice or an array of slices**, `printf("%v",
  paths)` of a `[][]string`, which is not printed yet, was refused with no
  position ("printing a slice or array of []string is not supported yet"); it
  says where. Found by dom137, jsonparser's tests.
- **A wrong answer, silent: a package variable's literal holding an array a
  call returns**, an element of a slice or a field of a struct, `var vecs =
  []T{{"a", arr(1)}, {"b", arr(2)}}` or `var v = T{"a", arr(1), num(1)}` for a
  `func arr(byte) [4]byte`, made each call twice: once in Go's order, and again
  where the element was filled, so a call that counts or allocates did it twice
  and out of order. Each call is made once now, in Go's order. In every
  release (v0.50.0 and v1.0.0-rc.5 checked). Found by dom136: blake256's
  compress tests, whose table of hex-decoded blocks took 960 bytes more than
  Go's.
- **A silent fault: nil in parentheses**, `(nil)`, was no nil to the compiler,
  so a slice, an interface or an error given one was written the integer 0. On
  the board `return (nil)` of a slice handed back a slice of length 1, of an
  interface or an error one that was not nil, and `S{(nil), 1}` of a slice field
  read the next field as 0, where the host's C compiler refused the C. In an
  assignment, an argument, a comparison, a send, an append or a declaration it
  was refused. It is nil now wherever nil is, through any number of
  parentheses. In every release (v0.50.0 and v1.0.0-rc.5 checked). Found by
  dom135's sweep of a declaration's nil.
- **A variable of a defined slice type, or of an alias of one, declared with
  the value nil**, `var r L = nil` for a `type L []int`, alone, in a list or a
  group, and the package list `var x, y L = nil, nil` (and `var x, y []int =
  nil, nil` written out), was C neither C compiler builds ("the C compiler
  refused the C ogo wrote for this program"): nil was written as the integer 0
  where the slice's header goes. It is the nil slice, as `var r []int = nil`
  alone is. In every release (v0.50.0 and v1.0.0-rc.5 checked). Found by
  dom135, boombuler/barcode's aztec simplifyStates.
- **The value a range clause declares over a defined slice or array type of
  pointers, or an alias of one**, `for _, s := range ss` of a `type SS []*S`,
  handed on as a pointer, `f(s)`, `s.better(s)` or `var p *S = s`, was refused
  ("cannot use s (a value) as *S value in argument to f"); it is the pointer it
  is. In every release (v0.50.0 and v1.0.0-rc.5 checked). Found by dom135,
  boombuler/barcode's aztec stateSlice.
- **The value a range clause declares over a conversion of a local slice**,
  `for _, s := range ([]*S)(states)` or `SS(states)`, was taken to hold a
  pointer into the slice's own storage, and handing it back or storing it in a
  package variable was refused ("holds a pointer into local states"); it holds
  what the slice's elements hold, as over `states` itself. Not in a release:
  v1.0.0-rc.5 builds these programs, and the fix after it that refuses a
  local's address kept through a conversion (dom127's) refused them too. Found
  by dom135.
- **A call of the function value a method returns, of several results**, `a,
  b, c := e.get()(5)` (boombuler/barcode's qr, `Numeric.getEncoder()(content,
  ecl)`), on a value, a pointer, a field or an element, was refused
  ("assignment mismatch: 3 variables but 1 value"), the method's results
  counted for the call's. It runs as a call through a variable of the value
  does: the method first, then the arguments, then the call. In every release
  (v0.50.0 and v1.0.0-rc.5 checked). Found by dom135.
- **A loud fault: a pointer to a literal of a struct written out holding an
  interface or a function**, `&struct{ e error }{}`, or `any`, or an interface
  written out, or `&struct{ f func(int) int }{add}`, was C naming a type nothing
  declared, which both C compilers refuse ("the C compiler refused the C ogo
  wrote for this program"). A pass asking the literal's type forgets what the
  asking minted, and it forgot the type's typedefs and kept its name, so the use
  after it wrote none. In every release since v0.58.0 (v1.0.0-rc.4 and rc.5
  checked; v0.57.0 builds it). Found by dom134's sweep of the positions a struct
  with an embedded field is written in.
- **A field or a method promoted through an embedded field, read or called on
  a struct literal where it stands**, `T{B{7}}.x` or `T{&B{7}}.inc()` of a `type
  T struct{ B }` or `struct{ *B }`, was refused with no position ("undefined
  (type T has no field or method x)"), and so was a method of an embedded
  interface: the type's own members were asked and not what its embedded fields
  promote. Such a member reads as it does on a variable now, in a declaration,
  printf and a call forwarding its several results among the rest, and a view a
  promoted method hands back of what the literal holds is refused past the frame,
  as Go's would be a heap allocation. In every release (v0.50.0 and v1.0.0-rc.5
  checked). Found by dom134's sweep of embedded fields.
- **A struct type written out with an embedded field that names no type it
  can**, `[]struct{ string; int32 }` or `var t struct{ Undef }`, in a variable's
  declaration, a literal, a signature, an element type or a field, was refused
  with no position ("an embedded field must be a struct type of this package");
  it is reported where it is written, as in a declared struct: a predeclared
  type embedded is not supported yet (specs.go), an undefined name is undefined,
  and an embedded `unsafe.Pointer` is refused in Go's words. And `any` embedded,
  declared or written out, valid Go, was refused with no position: it is a field
  now, as `error` is. In every release (v0.50.0 and v1.0.0-rc.5 checked). Found
  by dom134, the tests of twuillemin/modes's bitutils.
- **A wrong answer, silent: an untyped constant expression dividing by a float
  constant, where a float32 takes it**, `var a float32 = 4.0 / 5.477`, was 0.8
  where Go's is 0.73032683, `7 / 2.0` was 3 and `2.5 / 0.5` panicked "integer
  divide by zero", on the host and on the board, in a declaration, an
  assignment, a field, an element, an argument, a return or a package
  variable, of float32 or of a type defined over it. The expression was not
  folded, as it was before float64 became IEEE binary64, but written for C to
  compute, its divisor through the guard for an integer divisor, which
  truncated it. And a negated untyped float constant in a literal or a
  package initializer, `[]float32{-neg}` of a `const neg = -2.5`, was written
  as a decrement, which both C compilers refuse. In every release since
  float64 is binary64 (v0.59.0 on; v1.0.0-rc.5 checked, and v0.50.0 builds
  both right). Found by dom133, go-gl/mathgl's TestQuatNormalize.
- **A wrong answer, silent, on the board: an array field of a small local
  struct indexed by a variable**, `q.V[i]` of a `struct { W float32; V
  [3]float32 }`, read `q.W` for `q.V[0]`, and a store `q.V[i] = x` wrote over
  the field before, where the host was right. The target's C compiler keeps a
  local struct of 16 bytes or fewer whose members are all four-byte values or
  arrays of them in registers, unless its address is taken, and a variable
  index into such an array member past the struct's first word dropped the
  member's offset: a fault of flexprop's backend, in every release measured
  (7.6.2, and upstream's master of 2026-12-02). Such a field is now selected
  through the struct's address, which keeps it in memory. In every release of
  OctoGo (v0.50.0 and v1.0.0-rc.5 checked on the board). Found by dom133,
  go-gl/mathgl's TestQuatMulIdentity.
- **A wrong answer, silent, on the board: the zero value of a small struct
  holding an array**, `var s T` of a `struct { A [3]int; N int }`, read
  `s.A[1]` and `s.A[2]` as whatever the registers held, where the host read
  zeros; so did a `[4]float32`, a `[2]*int` or an array of four-byte structs
  leading a struct, declared alone, in a list or in a loop's body. The target's
  C compiler keeps such a struct in registers and initializes it member by
  member, and an array member the zero written `{0}` gave no braces of its own
  had its first word written and no more: a fault of flexprop's backend. The
  zero of such a struct is now written out in full, every array member braced.
  In every release of OctoGo (v0.50.0 and v1.0.0-rc.5 checked on the board).
  Found measuring dom133's backend fix, by F3's row of a struct declared
  without a value.
- **A build refused by both C compilers: constants assigned together to
  float64 targets**, `a, b = 0, 1` of two float64s, a field, an element, a
  pointee or a type defined over float64 among them, and geodesic's `sig12,
  m12x, s12x = 0, 0, 0`: "incompatible types in assignment" from `ogo build`.
  Each value was bound to a temporary of the target's type only where the
  target was an integer, a float32 or a C double, and a float64 is two words
  since it became IEEE binary64 (v0.59.0), so an untyped constant's temporary
  was an int. Loud: no binary was ever wrong. In every release since float64
  is binary64 (v0.59.0 on; v1.0.0-rc.5 checked, and v0.50.0, whose float64 was
  a float, builds it). Found by dom132, tidwall/geodesic's GenInverse.
- **A build refused by the target's C compiler: a struct with a 64-bit member
  passed by value and named like a member the function selects**, `func (set
  *Set) DTStart(dtstart time.Time)` storing `set.dtstart = dtstart`, or a
  `func keep(h *holder, n span)` of a `span{n int64}` storing `h.n`: "Expecting
  identifier after '.'" from `ogo build`, where the host built it. The backend
  keeps such a struct whole, as it keeps one with a byte or an aggregate
  member, which the parameter's renaming asked for; a member wider than a long
  was not asked. Loud: no binary was ever wrong. In every release checked.
  Found by dom131, rrule-go's Set over Go's time.Time.
- **A wrong answer, silent: a blank target of a list whose value may panic was
  not evaluated**: `_, _ = a[i], 0` past the end of `a`, `y, _ := 1, *p` of a
  nil `p` and `_, _ = 0, n / z` of a zero `z` ran on where Go panics, measured
  on a P2-EDGE; and a blank name of a package list declaration, `var _, _ =
  register(), 0` or `var g, _ = 1, xs[i]`, ran nothing at all, a call
  included. The single forms, `_ = a[i]` and `var _ = register()`, were
  right. In every release. Found by dom130, pion/opus's SILK decoder.
- **A wrong answer, silent: a call heading a chain through an interface's
  method was made twice**: `len(m.D().xs)`, `m.D().xs[1]`, `x := m.D().xs` and
  `len(m.D().arr)` called `D` twice where Go calls it once, measured on a
  P2-EDGE (a range over `m.D().xs` called it once). A reader taking a chain's
  base by name binds the call, and the chain written again made it again: a
  direct call's chain reads the binding by its position, and an interface's
  read nothing. A function value's call, `fv().xs[1]`, was made once and the
  value bound twice, a temporary nothing read, which the host's compiler
  refused. In every release checked. Found by dom127, can-go's cantext and
  canjson, `len(m.Descriptor().Signals)`.
- **A wrong answer, silent: a conversion written around a literal made it more
  than once**: `([]int)([]int{f(), 7})`, the spelling a code generator writes,
  made the literal, and ran its calls, twice at package scope and four times in
  a function, measured on a P2-EDGE: the typing walk asked the conversion's
  operand by rendering it. In every release checked. Found by dom127, can-go's
  generated database, `(*descriptor.Message)(&descriptor.Message{...})` and its
  slices throughout.
- **A wrong answer, silent: a conversion of a value that reaches the frame kept
  it past the frame**: a slice literal, a local array's view or a local's address
  converted to a slice or an interface type, `[]int([]int{1, 2})`,
  `([]int)(a[:])`, `(Nums)(...)`, `(I)(&q)`, was returned, stored in a package
  variable or handed to a goroutine, and the program read a dead frame, measured
  on a P2-EDGE: only `Nums(x)`, a call of a name, was read by the lifetime rules.
  Each is refused now, as the value written without the conversion is. In every
  release checked. Found by dom127's sweep of the conversions (conv-paren).
- **A program Go refuses is refused: a slice or a pointer of a struct written
  out given one of another struct**, its fields in another order, of other names
  or of other types, `var b []struct{ i uint8; bit bool } = a` for an `a
  []struct{ bit bool; i uint8 }`, or a defined struct's against one written out
  with its fields, `var v *S = h` for an `h *struct{ x int }`. The first went
  to the C compilers, which refused the two C types, `ogo build` calling it a
  fault of its own; the second built, the struct written out being given S's C
  type, a program Go rejects accepted. The checker compared the two types and
  had no name to say a struct written out by, and a local pointer to one had no
  type recorded at all. An array of them and a struct value were refused
  already. In every release checked. Found by dom127's mutants, can-go's
  TestData_Bit table.
- **A blank package variable of a literal's address builds on the host**: `var _
  I = &T{}`, Go's assertion that `*T` implements `I`, declared the static object
  the address is and nothing read it, an unused variable to the host's compiler,
  which refused the build. The target's build was right. In rc.4 and rc.5,
  since a blank variable's initializer is asked whether it may panic (v0.50.0
  left the initializer out). Found by dom127, can-go's `var _ Def =
  &VersionDef{}`.

## v1.0.0-rc.5

The fifth release candidate for v1.0, tagged out of order: not after three
clean rounds in a row, but so that the fixes made since rc.4 are in a release.
Of the eighteen rounds since rc.4, thirteen found silent faults; and this
candidate's own validation, measuring again the gaps its notes list, found two
more and a third beside them. Each is fixed here. The count is 0: rc.5 starts
no clock of its own, and v1.0.0 still waits on a candidate tagged after three
clean rounds in a row, then three more and two weeks in public.

### Language

- **[DIFFERENCES.md](DIFFERENCES.md) says what a float converted to an integer
  it does not fit gives**: Go leaves the value to the implementation and gc's
  ports differ, an `int32` of a NaN -2147483648 on 386 and amd64 and 0 on arm and
  arm64. OctoGo's `float64` gives amd64's `int64` and the low word of it for 32
  bits, a NaN 0; a `float32` out of range converts as the C compiler does, on the
  host and the board differently. Its example is a test, run on the host and on
  the board.
- **[DIFFERENCES.md](DIFFERENCES.md) says that two cogs printing at once mix
  their output**: a print writes as it goes, and on the board another cog's
  characters may land between any two of its own, where Go keeps each print's
  output together. A program whose cogs print does it from one cog or orders
  the prints. A panic's message is such a print: another cog may print into
  it, or panic too and mix its own message in, where Go ends the program at the
  first panic and writes its message alone. Its example, a cog's line landing
  in the middle of another's, is a test, run on the host and on the board.
- **An AND NOT of a constant past 64 bits on the way builds**: `x &^
  (mask&(1<<64-1))` of a 128-bit mask, Go 1.27's net/textproto's header bytes,
  and `x &^= C` alike, were refused, "constant mask overflows every integer
  type": the complement asked a 64-bit fold, which stopped at the mask's name.
  The exact value is folded now, as it was for `&`.
- **A method of several results promoted through a field is called**:
  `code, msg, err := c.Text.ReadResponse(250)` of Go's net/smtp,
  ReadResponse being textproto's Reader's, which the Conn in `c.Text` embeds,
  was "multiple-assignment target/result count mismatch", and a return
  forwarding its results was refused too.

### Behaviour changes

- **A byte order mark anywhere but a file's beginning is refused**, as gc
  refuses it, "invalid BOM in the middle of the file": one in a rune literal,
  a string, a raw string or a comment built. And one beginning the file is
  let stand, as Go lets it, where it was "invalid token"; `ogo fmt` drops
  it, as gofmt does. In every release.
- **What gc refuses of a `//go:` directive is refused**: only `//go:noescape`
  was asked where it stands, so a program gc refuses for any other directive
  built -- `//go:noinline` inside a body or above a variable, `//go:build` past
  the first declaration, `//go:embed` without the embed package, `//go:linkname`
  in a file not importing unsafe or naming nothing the package declares, the
  runtime's, the standard library's and cgo's directives. Each is refused in
  gc's words, as gc refuses it in the file's twin, the file with a package
  clause in front, which puts every `//go:build` below one. A directive gc takes
  is taken, and means nothing here but `//go:noescape`. Of 606 programs, each
  directive gc knows at each place one stands, 419 built that gc refuses; none
  now. In every release.

### Toolchain

- **`ogo fmt` writes an empty composite literal on one line, as gofmt does**:
  `[]int{` with `}` on the next line, and so a struct type's literal and a
  `:=` of one, kept their line break, where go/printer prints a literal's
  elements through its expression list, which writes no line break for none,
  `[]int{}`. A comment between the braces keeps its lines. Found running
  dom122's program through `scripts/fmtcmp.sh`; of the 64 domain programs no
  other changes, and no tracked file. It changes no program's tokens.
- **`ogo fmt` lays out three more shapes as gofmt does**, each found running
  dom116's port of freetype and golang.org/x/image through both. A binary
  expression in a composite literal handed to a call of several arguments,
  `h(1, C{R: uint16(x/m) + c.R})`, was written `+c.R`, at the call's depth,
  where go/printer prints a literal's elements at a depth of their own; dom107's
  image/draw lays out alike. An operand in parentheses in a run of `||`, `&&`
  and comparisons, `i != 0 && (i&(i-1)) == 0`, was spaced `(i & (i - 1))`, the
  run's operands taken for one level where go/printer counts each by its place
  in the tree the precedences make. And a signature continued past its first
  parameter, `func g(a int,` and `b int) error {` on the next line, lost the
  next line's indentation, which go/printer gives a parameter list from its
  first line break on. None of them changes what a program does.
  `scripts/fmtcmp.sh` caps its build and each file's formatting, as every
  run of the formatter is capped.
- **`ogo fmt` no longer changes the tokens of `a & ^b`**: an AND before a unary
  `^` or `&` was written tight where gofmt keeps it spaced, so `a & ^b` became
  `a&^b`, AND NOT, and `a & &b` became `a&&b`, a logical AND -- in a call of
  several arguments, or beside a tighter operator, `a & ^b + c*d`. AND NOT
  gives the same value, so no program that builds changed what it does; but
  `a & &b`, which no program builds, could become one that does. go/printer's
  `&^` and `&&` pairs keep the blanks now, as its `/ *` pair did here already.
  In every release checked (v0.57.0, v0.58.0, rc.4's).
- **`ogo fmt` lays out five more shapes as gofmt does**, each found running
  every earlier round's program through `scripts/fmtcmp.sh`. A unary operator
  after `|`, `/`, `%`, a shift or `&^` binds as the operator's spacing says,
  `a|^b` (dom95's md5), where it took a blank. A list whose elements all stand
  on its opening bracket's line is put on that line, its terminating comma
  dropped, however the source broke the line before the closing bracket:
  `{"a", "b",` with `},` on the next line is `{"a", "b"},` (dom84). A blank
  follows a `/* */` comment the line's next token follows, `{` and `/* 257 */
  0,` on the next line (dom104), `g( /* c */ x)`. A return of composite
  literals written across lines is not indented as a whole (go.dev/issue/7195;
  dom88). And a file's leading blank lines are dropped (dom81). Of the 68
  sources, 8 were laid out otherwise than by gofmt after the entry above and 4
  are now; 35 lines are newly gofmt's, none is lost.

### Fixed

- **A wrong answer, silent: a view of a local array kept past its frame through
  a dereference written out**: `z := &W{ex: a[:]}; gex = (*z).ex` kept the view
  in a package variable, read after the frame as another call's stack, where
  `gex = z.ex` was refused; so did `gs = *p` and `(*p)[0]` of a `p := &[][]byte{a[:]}`,
  a method's result through the star, `keep = (*p).Buf()`, and a return, an
  argument and a `var` declaration alike. Through a pointer holding a local's
  address the star was asked what the local holds, and through one holding a
  composite literal's address nothing was asked. And through two stars,
  `(**zz).ex` for `zz := &z`, nothing was asked of any pointer, a local's
  among them. Each is refused now as the shorthand is. A field read through a
  pointer to a literal is refused even where it holds nothing of the frame, as
  `z.ex` was (a gap, listed), so `(*em).err`, which dom120's notes gave as the
  spelling that builds, is refused too, and dom120's port with it: one such
  read, through a method storing the literal's own address in the field,
  handed out a dead frame's. Found measuring the gaps listed for rc.5. In every
  release checked (v0.50.0, rc.4).
- **A wrong answer, silent: a composite literal's address kept past its frame
  by a method keeping its receiver**: `(&Sym{s: "kept"}).Reg()`, `p :=
  &Sym{...}; p.Reg()`, `h := H{p: &Sym{...}}; h.p.Reg()` and a promotion through
  an embedded pointer given a literal's address, for a `func (s *Sym) Reg() {
  gsym = s }`, left gsym pointing into a dead frame; a method keeping its
  receiver in a pool entry, or storing it through an argument, the same. The
  same call on a local variable was refused, and `keep(&Sym{...})` too. The
  receiver rules asked what a local pointer points at only where its mark named
  a local, and a pointer method on a pointer in parentheses was asked nothing.
  Found measuring the gaps listed for rc.5. In every release checked (v0.50.0,
  rc.4).
- **A program Go refuses, built: a method's result on a run of operators in
  parentheses**: `var y uint8 = (n - m).One()` of a `type N int`, which Go
  refuses, "cannot use (n - m).One() (value of int type N) as uint8 value", built
  and printed what C truncated, 23 for 300007; an assignment, an argument, a field
  and a comparison the same. The checker typed a unary operator's operand and no
  run of binary ones, so a method called on one had its result typed by nothing.
  A run is of its operands' type now, the first that is no constant and no
  shift's count. The same made `take((a - b).Two())` one argument to the count,
  "not enough arguments in call to take". Found by dom125's port of meeus. In
  every release checked (v0.50.0, rc.4).
- **A program Go refuses, built: a field of a variable declared from a literal
  of a struct written out**: `q := struct{ p int }{300}; var y uint8 = q.p`,
  which Go refuses, built and printed 44; `var y float32 = q.p`, `var q =
  struct{...}{...}`, `&struct{...}{...}`, a method on a field, `q.p.One()`, and
  a chain on such a literal in a return, `return struct{ p N }{n}.p`, the same.
  The checker typed a variable from a named literal, a bracketed one and a
  conversion, and not from `struct{...}{...}`, so every field of it was asked
  nothing. Found by dom125's sweep of its parenthesised heads. In every release
  checked.
- **A wrong answer, silent: a view of a local array kept past its frame through
  a method of several results**: `t := S(buf[:]); k, n := t.two(); gk = k`, for
  a value method `func (s S) two() (S, int) { return s[:2], len(s) }` of a
  `type S []byte`, stored the view in a package variable, read after the frame
  as another call's stack. The summary of each result asked what the result hands
  back of the parameters and of the receiver, and not of what the receiver holds,
  so the view's result was clean. The one-result method and a function of
  several results were refused. Found by dom125's sweep of its parenthesised
  heads. In rc.4.
- **A method of several results on a parenthesised operand builds**: `s, c :=
  (a - b).Sincos()`, meeus's, `(x).Two()` and `(pv).PTwo()` were refused,
  "multiple assignment requires a single function call on the right-hand side",
  with no position, and as the arguments of a call or a return's results they
  were C no compiler builds. The operand is bound ahead of the statement where it
  is a value, and a variable or a chain in the parentheses is the call written
  without them, a pointer method's receiver the variable itself. In every
  release checked.
- **A wrong answer, silent: a view of a local array kept past its frame through
  a method called on a conversion or a call in parentheses**: `gk =
  (S(buf[:])).one()`, refused written without the parentheses, kept the view in
  a package variable. The lifetime rules read through parentheses holding a
  variable and its steps, and not a conversion or a call. Found by dom125's sweep
  of its parenthesised heads. In every release checked.
- **A wrong answer, silent: a view of a local array kept past its frame through
  a struct literal read or called on where it stands**: `return Q{b:
  buf[:]}.b`, `return Q{b: buf[:]}.get()`, `k, _ := Q{b: buf[:]}.two()`, the
  same in parentheses, `(&Q{...}).b`, and a struct written out, handed the view
  on, read after the frame as another call's stack; and `q := &Q{b: buf[:]}; k, _
  := q.two()` through a method of several results. The lifetime rules asked what
  a literal's elements reach where the literal is handed on, and not where a
  part of it is read or a method is called on it, and a method on a variable
  holding a literal's address was asked by one result's type. Found by dom125's
  gates, dom110's listed `(&addrParser{...}).parseSingleAddress()` building
  with the fix above. In every release checked. A pointer method through a
  literal's address, and a method of several results through a variable holding
  one, are refused where a result can hold a reference, as a method of one
  result through such a variable was (a gap, listed), and so is dom110's port.
- **A label on an empty statement builds**: `L: ;`, a label alone on a line
  before a `;`, and a label before a block's `}`, which Go builds and ccgo
  writes at every label, were refused, "label L not defined" for the `goto`
  and "L: evaluated but not used" for the label. The parser makes no
  statement of an empty one, and the checker and the emitter took a label only
  where a statement followed its `:`. In every release checked (v0.50.0,
  rc.4).
- **A `fallthrough` into a clause of labeled gotos builds**: a switch written
  as a chain of ifs repeats the clause a `fallthrough` goes to in the clause
  before it, and each copy declared the clause's labels again. That was C no
  compiler builds, "duplicate label". Each copy's labels are its own now; a goto
  reaches a clause's labels only from inside it. ccgo's mquickjs has the shape,
  `default: fallthrough` into a clause of labeled gotos. In every release
  checked.
- **A conversion through an alias of a predeclared type builds**: `size_t(n)`
  for a `type size_t = uint64`, as ccgo writes C's typedefs, was no conversion
  to the emitter. `m := size_t(n) + 1` was refused with no position, "cannot
  infer a type for the declaration of m", and `m = size_t(n) + 1` called a C
  function nothing declares, C no compiler builds. In every release checked.
- **`ogo fmt` keeps the empty statement a label stands on**: it dropped the `;`
  of `L: ;`, where gofmt writes `L:` and the `;` on a line of its own. The
  label then stood on the next statement, and a `continue L` Go refuses, the
  label not being on a loop, built after `ogo fmt`. A case's empty statement,
  `case 1: ;`, is dropped as gofmt drops it.

- **A wrong answer, silent: a local's address kept past its frame through a
  name two type switches of one function bind**: `switch t := raw.(type) {
  case Reader: keep(t) }` and a later `switch t := v.(type)` in the same
  function: the lifetime summary kept one operand for the name, the later
  switch's, so the first keeping its binding was a store of what the second
  switched on, and a caller handing in a local's address was let through to
  read the dead frame after (`stats.LoadRawData`'s shape). Each switch's
  operand is the name's now, and such a program is refused as one whose
  switches bind two names was. In every release checked (v0.50.0, rc.4).
- **A wrong answer, silent: a local's address kept past its frame through a
  method called on a local name two declarations give two types**: `{ var s
  H; s.stash(p) }` beside `{ var s K; ... }`: the summaries' map from a
  local's name to its type named neither, so the call was of no method, and
  what H's `stash` kept of p was kept in silence. A call on such a name is
  the method of the declaration whose scope holds the call now, a copy `s :=
  *q` and a range value among the declarations. In every release checked.
- **A wrong answer, silent: a local's address kept past its frame through a
  method called on a local bound by a copy of a package variable, a call's
  result or a range value**: `x := ks[0]; x.stash(p)`, `x := get()`, `x :=
  pk`, `for _, x := range ks`, `ls[0].stash(p)` of a local slice: the
  summaries typed a local receiver by a written type, a composite literal or
  a copy of a parameter alone, so the call was of no method, and what `stash`
  kept of p was kept in silence; so was a store into an element of a local
  holding a package slice, `x := ks; x[0].hold(p)`. A local receiver is of
  the type every binding of it gives it now, the one whose scope holds the
  call where they give two. In every release checked.
- **A wrong answer, silent: `%T` of a type holding an interface written out
  was spelled as a diagnostic spells it**: `*[]interface{}` where Go prints
  `*[]interface {}`, `[]interface{ M(T) int }` where Go prints `[]interface {
  M(main.T) int }`, an unexported method unqualified, `[]any` the same. It is
  spelled as Go's reflect spells it now: the methods in order, an unexported
  one qualified by its package, each method's types named as `%T` names them.
  `interface{ Error() string }` written out stays `error` under `%T`, one type
  with it here ([DIFFERENCES.md](DIFFERENCES.md)). In every release checked.
- **A package variable one file declares from a constant builds where another
  file of the package uses it**: `var big = 1 << 3` in one file and
  `println(big + 1)` in another crashed the checker, the initializer read by
  the other file's tokens; handing it where Go refuses it, `take(big)` for a
  defined type's parameter, crashed it too, and is refused in Go's terms now.
  In every release checked.
- **A slice of an interface written out whose methods take a slice, a
  function or a channel, or which embeds an interface, builds**: the slice's
  header was written ahead of the interface's declarations, C no compiler
  builds (`unknown type name 'ogo_anonface4'`). A pointer to such an interface
  needs its declarations now, as a pointer to an anonymous struct does. In
  every release checked.
- **A type switch case of a pointer to a type holding an interface written
  out binds its name**: `case *[]interface{}: r = *t`, `*[2]interface{}`,
  `*[]interface{ M() }`, were refused, "cannot indirect t: it is an
  interface": the case's spelling was none the duplicate check compares, and
  the clause was left unbound. v0.50.0 built it; rc.4 refused it.
  `case *interface{}:` is still refused.
- **A method of several results on what a call hands back, of a defined slice
  type, builds**: `a, b := get().Split()` for a `type D []int`, in a
  declaration or an assignment, was refused with no position, "multiple-
  assignment target/result count mismatch". In every release checked.
- **A wrong answer, silent: printf of a value of a defined array type with a
  String() or an Error() method printed the array**: a `uuid.UUID`, a `[16]byte`
  with a String(), printed by `%v` as its bytes, `[244 122 193 ...]`, and by `%s`
  as their text, where fmt prints what String() returns; `%q`, `%x` and `%X` the
  same. The method of a struct or an integer type was called; an array has no C
  value type, and its defined type, which has the method, was never asked. It is
  asked now, at the top, in a struct's exported field under %v, as the rows of an
  array of the type and of a call's result. %s of such a type with an Error() was
  refused, "printf: %s wants a string, not E", and a pointer to one was C naming
  the question's stand-in for the value, `ogo_nil_U_ptr(_)`, which no compiler
  builds: both print the method's text. Under a width, and in a struct printed by
  %s, %q, %x or with a width, a field of such a type is refused, as a field of
  any type with a String() is: it was printed as the array. Found by dom123's
  mutants of google/uuid's tests. In every release checked (v0.50.0, rc.4).
- **A struct holding a function that returns the struct among several results
  builds**: `type state struct { fn func(int) (state, int) }`, a parser's state
  function held in a struct, passed the checker and the emitter and was C both
  compilers refused, "field '_0' has incomplete type": the results' struct held
  the struct by value ahead of its declaration, which needed the function type,
  which was taken to need its results. Where the declarations form such a
  cycle, the function type asks only for the pointer its results are written
  through, and the results' struct takes a tag declared ahead of them; a
  program with no such cycle has the C it had. The function type among its
  own several results, `type parseFn func(*Node) (parseFn, error)`, is still
  refused. Found by dom123's port of gobwas/glob's parser. In every release
  checked (v0.50.0, rc.4).
- **A program Go refuses, built: a typed constant's arithmetic past its type
  in a condition, a switch's tag, a case or an index**: `if n > maxInt*128/r {`
  of a `const maxInt = int(^uint(0) >> 1)`, which Go refuses, "maxInt * 128
  (constant 274877906816 of type int) overflows int", was asked nothing, and
  built for the board the C wrapped the constant to -128, so `tooBig(1000, 1)`
  answered true. An assignment, an argument and a return asked each step of
  the constant's fold; an if's and a for's condition, a switch's tag, a case
  and an index did not, for every integer type. They ask now. Found by
  dom122's mutants of scrypt's parameter check. In every release checked
  (v0.50.0, rc.4).
- **A wrong answer, silent: a method's result called on a conversion to a
  pointer type was printed as an int**: `println(1, (*A)(&b).Big(), 2)` of a
  uint64 result printed "1 -1589934543 2" on the host, where Go prints "1
  7000000049 2", and "1 -1589934543, 1 2" on the board; a string, a float64,
  a float32, an int64 and a bool result went wrong alike, under print and
  printf's %v too, through `(*A)(h.p)` as through `(*A)(&b)`. The result was
  typed by nothing, and a value typed by nothing is printed by %d. `x :=
  (*A)(&b).Big()` was refused, "cannot infer a type for the declaration of
  "x"", with no position. The result has its method's type now. Found by the
  run case of the type defined over a struct type (below), on the board. In
  every release checked (v0.50.0, rc.4).
- **A program Go refuses, built: a call's several results forwarded whole were
  held to the places they go to by their Kinds alone**: `var a, b int8 =
  readings()` of a `func readings() (uint8, uint8)` declared a and b as the
  results' uint8s, the written type dropped, and `takeInts(bytes2())` of
  []byte results for []int parameters, `p, q = ptrs()` of *int results into
  *uint variables, `return send()` of a `chan<- int` for a `chan int`, an
  interface result for a pointer and a value of a Kind for an interface built,
  the C compiler converting them in silence where it did not refuse the C.
  Each result is held to Go's assignability where it goes -- an argument list,
  a method's, a function value's, a variadic one's, an assignment, a typed var
  declaration and a return -- in one package and across two. Found writing a
  test of the refusals near a conversion's call (below). In every release
  checked (v0.50.0, rc.4).
- **A wrong answer, silent: a var group's later spec read an earlier one's
  name before the group declared it**: `var ( a = 62 - uint64(t); b =
  uint64((1 << (a - 1)) - 1) )` in a function computed b from whatever a stood
  outside the group, a package variable's or an outer block's, wherever b's
  value was bound ahead of the statement -- a shift of an untyped constant in a
  conversion, an element of a call's array result, a field of a call's struct
  result, an element of a literal -- in a loop's body and a case clause alike;
  with no other a, the C did not compile. Each spec of a group is declared
  with what its value binds written right before it now. Found porting
  klauspost/compress's fse, whose normalizeCount2 declares `vStepLog` and
  `mid` so. In every release checked (v0.50.0, rc.4), on the board as on the
  host.
- **A constant of a defined type going into an interface is refused where it
  stands**: `return ErrX`, `f(ErrX)`, `var e error = ErrX`, `e = ErrX` and
  `W{err: ErrX}` of a `const ErrX = E("x failed")` whose E has an Error method
  are refused, "cannot use ErrX (constant of type E) as error value in return
  statement: an interface holds a pointer here", as a variable of the type is:
  a return and an argument wrote the constant where the interface's two words
  go, which the C compiler refused, and a declaration and a literal's field
  were refused by the emitter with no position. Its address goes in, a
  variable's. Found porting x448/float16, whose FromNaN32ps returns its
  ErrInvalidNaNValue. In every release checked (v0.50.0, rc.4).
- **A false "goroutine stack overflow" on the board: a function calling
  through an interface no type is put into was taken to call every function
  whose address is taken**. Go's fmt asks a value for a Formatter, and a
  program with no Formatter has no table of one, which the stack bound read as
  "unknown": fmt's handleMethods was given a stack check's margin of 9243
  bytes where it needs 2799, and an error printed 7 KB into main's stack
  stopped the program, with Hub RAM to spare. Such a call reaches nothing now,
  an interface holding only tables of its own type. Found by dom119's mutants,
  two of whose decoding errors stopped so where Go prints them. The same since
  the stack bound read interface calls (v0.58.0 and rc.4 alike).
- **A package array given an empty literal of arrays or of structs leading
  with one builds for the board**: `var t = [256][256]byte{}`, as
  vivint/infectious writes its multiplication table, and `[3]q{}` of a struct
  whose first field is an array, were written `static ... = {0};`, which the
  target's compiler refuses for a static, "Internal compiler error, expected
  initializer list", while the host's takes it. Such a variable is written
  with no initializer, as one declared without a value is. Found porting
  infectious. In every release checked (v0.50.0, rc.4).
- **The address of a parenthesised array operand declares a pointer**: `s :=
  &(precomputed[k])`, as x/crypto's blake2s writes its rounds, `var q =
  &(av)` and `r := &(pa)[k]`, of an array, were refused with no position,
  "cannot infer a type for the declaration of "s"": the type was read off a
  name or a chain, and not through the parentheses. A typed declaration, an
  assignment, an argument and a return took them, and so did a struct or a
  number in the parentheses. Found porting blake2s; rc.4 refused it too.
- **A type defined over a struct type has the methods its embedded fields
  promote**: `type digest64 digest128`, as twmb/murmur3 defines it over a
  digest128 that embeds a digest, was refused as lacking digest's methods,
  "digest64 does not implement Hash (missing method BlockSize)" and "type
  digest64 has no method Size", in a call, through its address, in an
  interface and in a method expression, defined one level deep or two, while
  its promoted fields were read. Found porting murmur3. In every release
  checked (v0.50.0, rc.4).
- **A method of several results called on a conversion to a pointer type
  builds**: `return (*digest128)(d).Write(p)`, `a, b := (*T)(p).Two()`, `var
  u, v = ((*T)(p)).Two()` and `show((*T)(p).Two())` were refused with no
  position, "a return supplying every result needs a call whose results are
  exactly int, error" and "multiple assignment requires a single function call
  on the right-hand side", and the argument list by the checker, "not enough
  arguments in call to show", the call counted one value. The converted
  pointer is bound once, and the call's results are counted and typed as the
  method's. Found porting murmur3, whose digest64's Sum64 writes `h1, _ :=
  (*digest128)(d).Sum128()`. In every release checked (v0.50.0, rc.4).
- **A type switch case naming `error` or `any` builds**: `switch v :=
  x.(type) { case error: ... }`, and `case any:`, were refused by the
  emitter, "a type switch case names a pointer type, an interface type, or
  nil", with no position, where the checker took them: the universe's
  interfaces resolve to no declaration, and the case asked for one. Found
  porting Go's fmt, whose handleMethods asks error before Stringer.
- **A slice read out of a struct that views a local array, its elements
  appended to a slice handed back, builds**: `b = append(b, p.buf...)`, and
  the same through `t := p.buf`, a reslice or a pointer to the struct, were
  refused, "cannot return local b, which holds a pointer into local back",
  and `copy(b[n:], p.buf)` "cannot copy p.buf into b[n:]: its elements hold
  a pointer into local back": the mark a slice takes from a struct's field
  was read as what its elements reach. A slice whose elements hold neither a
  reference nor a string reaches nothing through them; a string, which may
  be a Builder's view of a local array, is still asked. Found porting Go's
  fmt, whose Appendf appends its printer's text.
- **A wrong answer, silent, on the host: a constant an int holds by way of a
  value it does not was unsigned**: `1<<31 - 1 - 1`, `1<<31 - 1`, `2147483648 -
  2` and `(1 << 31) / 2`, ints to Go, were written as computed, through
  `2147483648U`, and C computes them in unsigned int: beside a signed
  operand, `i > 1<<31-1-1` was true for an `i` of -1, `k / (1<<31 - 2)` 1 for
  -2147483646, a remainder, a case and a loop's condition alike, an int's or
  an int32's, and under a unary minus or `^`, `-(1<<31 - 2)`, an int64's
  too. The board was right, its compiler folding the constant wider
  than C says; the host's C was wrong, and under `-Wextra` a sign-compare
  warning. Go 1.27's math/rand met it: Shuffle of no elements entered the loop
  it keeps for counts past 2^31, `i > 1<<31-1-1` for an i of -1, and panicked
  in `Int63n(0)`. Such a constant is its value's literal now. In
  every release checked (v0.50.0, v0.58.0, rc.4).
- **A wrong answer, silent: a call statement through a nil function value of
  no result went on as if made**: `tab[i](x)`, an element of an array or a
  slice of functions of no result called as a statement, was written with no
  nil check, where Go panics "invalid memory address or nil pointer
  dereference": the board called address zero and went on past the call, and
  the host crashed with its output unwritten. So were an element through a
  pointer to an array, a struct's array's element, a 2-D table's and a
  function a call hands back, `pick(k)(x)`; a variable, a field, a call with
  results, `defer` and `go` were checked. x/image's vp8 met it, its
  predictors a table of functions called as `predFunc8[p](d, y, x)`. Since
  v0.49.0, whose nil check of a call through a value missed this one.
- **A wrong answer, silent: a rune literal of an escape past 0x7f was U+FFFD**:
  `'\x80'` to `'\xff'` and `'\200'` to `'\377'` are the code points they
  spell, `'\x80'` 128, and each was 65533 wherever the compiler wrote it, 253
  in a byte: a local, a store, a package variable, a literal's field, an
  argument, a result, arithmetic, a comparison, a switch case, println. The
  literal was unquoted as a string and its one byte decoded as UTF-8. A
  constant folded with another, `string(r)` of one and an array length were
  right. x/text's charmap tests met it, a table of byte values written as
  rune literals. In every release.
- **A wrong answer, silent: a bare return handed back nothing for a result with
  no variable of its own**: a blank result, `(_ Frame, err error)`, or one the
  body never names, was 0 to a bare return. An array's copy came from address
  0, the Hub RAM's first bytes on the board (on the host a crash), and an
  interface, a struct, a string, a slice or a float64 made C neither compiler
  takes; a blank array result alone was refused. Each is the zero of its type
  now. x/net's http2 framer met it, its parsers returning `(_ Frame, err
  error)` bare. In every release checked.
- **A callee copying the bytes of a struct parameter's slice into its receiver
  builds**: `f.wbuf = append(f.wbuf, p.BlockFragment...)`, and copy, an
  element's store or a range of them alike, was taken to keep what p's slices
  view, so every caller handing it a view of a local array was refused --
  x/net's Framer.WriteHeaders. What is copied keeps nothing now where its type
  holds no reference and no string; a value that points into the caller's
  frame is refused as before.
- **printf's `%v` of a pointer to a pointer of a Stringer is refused**: Go gives
  a `**T` no methods and prints the pointer, and the C called String through
  both pointers, which neither C compiler took. It is refused as `%v` of a
  pointer is, `%T` printing its type and println its address.
- **A recursion's check stops no program early for a call the backend drops
  as dead**: a call through an interface or a function value in a branch the
  backend finds dead -- `if u < 0` of a uint32, `%v` of a nil error, a branch
  an inlined call's constant argument leaves dead -- is still in the C, and the
  build took the function making it for one calling every function whose
  address is taken. A recursion's check and a goroutine's slot took the deepest
  of them: a mutant of x/net's http2 framer stopped with "goroutine stack
  overflow" on the board, a frame parser's margin 4040 bytes too large, where
  Go prints all its output, and a function on no recursion but one through such
  a call was checked at every entry. A listing making fewer such calls than the
  C reaches what the C's calls do now. In every release since v0.58.0.
- **A wrong answer, silent: a composite literal's value was put where it does
  not belong, or run out of Go's order**: a literal binds its values that do
  something to temporaries in the order written, and a value bound so -- a call,
  its argument a literal -- was rendered with the literal around it still taking
  the copies C cannot put in an initializer. So the argument's field of a struct
  holding an array, `Outer{Pre: f(), Es: elemsOf(Elem{Hdr{Name: mk("abc")}, 1}),
  Post: f()}`, was copied into the outer literal at the path it has in the
  argument: the outer's own field of that path took the value where it has one,
  and the element kept a zero one; where it has none, neither compiler built
  it. And a value of a struct holding an array bound nothing, so it ran before
  the values written before it: `Outer{Pre: pre(), N: mk("x"), Post: pre()}`
  called mk first. x/net's dnsmessage tests met both, their messages' resources
  being literals of Names a call makes. Each value fills its own storage now,
  bound in its turn. In every release checked.
- **A program Go rejects, silent: a target through a star of a call's several
  results was asked nothing**: `*q, err = mk()` for a q nothing declares, or a q
  that is no pointer, went to the C compiler, and built where a C name of q stood
  in its scope -- another case clause's, a mutant of dnsmessage's
  unpackResourceBody. It is refused now as Go refuses it, "undefined: q",
  "invalid operation: cannot indirect q (variable of type int)", at the head and
  as a later target, through a field or an element too.
- **A literal's pointer bound for its order builds in an interface field**:
  `Outer{Pre: f(), B: &T{x: f()}, Post: f()}` for an interface field B was
  refused, "internal error: a literal's value bound to keep evaluation order was
  not read through its temporary", and a call standing as an interface field, its
  argument a literal holding an array, had the argument's copy written through
  the interface, which neither compiler built.
- **A wrong answer, silent: an array of bools handed back overran the caller's
  frame on the board**: the target's C compiler answers 4 for `sizeof(_Bool)`,
  where a bool takes one byte in an array, a struct and a variable, and the
  copy of an array of bools through the caller's storage -- a result, alone or
  beside others -- was sized by it, four times the array. Go 1.27's
  strings.TrimLeft of a cutset of two makes such an array, `makeASCIISet`'s
  `[256]bool`, and a program calling it ran no further on the board; the host
  was right. A bool's size is spelled as the byte it takes now
  (doc/bool-sizeof.c). In every release checked.
- **A named result beside a function literal's own builds on the host**: a
  literal's result list and its naked return, `addrErr := func(addr, why
  string) (host, port string, err error)` of Go's net.SplitHostPort, were taken
  for mentions of the enclosing function's named results, which were declared
  and, unused, refused by -Werror on the host; the target's builds were not
  affected. What a literal says is its own, since it captures nothing. In every
  release checked.
- **A string holding a trigraph builds on the host**: `"=?UTF-8?Q??="`, a test
  of Go's mime, was written as a C literal holding `??=`, which C reads as `#`
  and the host's compiler, told it is GNU C, leaves and warns of, so -Werror
  refused the build; the target's compiler reads no trigraph and printed Go's
  text. The second question mark is written `\?` now. In every release
  checked.

## v1.0.0-rc.4

The fourth release candidate for v1.0. Of the rounds run since rc.3, twelve found
silent faults, and so did a measurement of the gaps the rounds had listed, made
when the candidate first came due; their fixes are here, and the last three
rounds, dom106 to dom108, were clean in a row. Its three clean rounds and its two
weeks in public count from here.

### Language

- **A pointer to a pointer a call hands back compares with nil**: `pos, parent
  := t.locate(k)` of a `**node`, and then `*pos == nil`, go/token's tree, was
  refused, "nil is no value of struct", and so were `*p == &n`, `*p != q` and a
  switch's `case nil:` on `*p`, for a `**T` bound from a call's result, a
  method's or a field's: the variable's type was read off the name of what it
  points at, two stars down. In every release checked.
- **A package variable reads a value list declared below it**: `var d = v + y`
  above `var v, y = 5, 3` was refused, "cannot infer a type for the package
  variable d", where a variable declared alone, or `var a, b = f()`, was read
  from above, and so was a list holding an array or a slice literal. In every
  release checked.
- **An empty slice declared and handed back builds**: `buf := []byte{}` returned
  through a call, net/netip's MarshalText of the zero Addr, was refused, "cannot
  return a slice backed by local buf", where `return []byte{}` built, and so were
  `make([]byte, 0)` returned and either kept in a package variable or sent. With
  no elements nothing is read or written through it, and it reaches nothing of
  the frame. In every release checked.
- **A pointer bound in a list is bound as one declared alone**: `p2, p :=
  &powers[i/2], &powers[i]` and then `*p = p.sqr(stk, *p2)`, math/big's
  expNNWindowed, was refused, "cannot store p.sqr(stk, *p2), which holds a pointer
  into local powers through *p: what it reaches is not known to be this
  function's storage", where the two declared one at a time built: a list's
  values were not each its name's. A list whose value names one of its targets,
  `p, q := &gs, p`, still binds nothing. In every release checked.
- **A method of several results on a conversion builds**: `_, x =
  nat(nil).div(stk, nil, x, m)`, math/big's, was refused, "multiple-assignment
  target/result count mismatch", and so were `return nat(b).two()` and a call
  handed its results, "a return supplying every result needs a call whose results
  are exactly ...". In every release checked.
- **An empty slice literal may be handed back**: `return []byte{},
  &IllegalDataAddress`, a Modbus server's answer to a bad request, was refused,
  "cannot return a slice literal, whose backing array is this function's", and so
  was keeping one in a package variable or a struct a function returns. With no
  elements its length and capacity are 0, so nothing is read or written through
  it. It is not nil, as in Go.
- **A copy of what a typed constant's method hands back builds**: `p := pos` for a
  `pos := Position.Pixel()` of a `const Position PixelRole` was refused where a
  Pixel goes, "cannot use p of type uint32 as type Pixel" (rsc.io/qr's coding), and
  so was a method called on the copy: the call was typed by nothing, and its
  variable had only the underlying type.
- **A slice of what a call hands back of a string is a string**: `name :=
  arena.String()[m:]`, `nm := f()[m:]` of a function, a method or a function
  value was refused as a string argument, compared with a string or assigned to
  one, "it is a slice".
- **A parameter, a named result or a receiver named like a package variable is
  its own**: `modes = modes[:PinCount]` in TinyGo's mcp23017, whose parameter
  `modes` shares a package constant's name, was taken for a store into the
  package's name, and every caller handing it a local's slice was refused, "its
  parameter 1 is stored where it outlives every frame". In every release checked.
  A local of an inner block named so is still taken for the package's.
- **byte is uint8 and rune is int32 in an append**: `b0 = append(b0, dir)` of a
  uint8 dir into a []byte, TinyGo's LoRaWAN MIC, was refused, "cannot use dir
  (variable of type uint8) as byte value in append", and so was a byte appended
  to a []uint8, a rune to a []int32 and an int32 to a []rune: the two names of
  one type were compared as names. Every other position took them. In every
  release checked.
- **An alias of a predeclared type is that type**: for a `type B = byte`, a byte
  or a uint8 was refused where a B goes -- a declaration, an argument, a result,
  a literal, a field, an append -- "cannot use v of type uint8 as type B", and so
  was another package's `lib.B`. In every release checked.
- **A uintptr compared keeps nothing**: Go's own overlap check,
  `uintptr(unsafe.Pointer(&x[0])) <= uintptr(unsafe.Pointer(&y[len(y)-1]))` as
  AES's Encrypt calls it, made the function taken to keep its slices, and a
  caller handing it a local buffer was refused, "its parameter 1 is stored where
  it outlives every frame". A conversion that is all of a comparison's operand
  makes a bool and goes nowhere, and so does one computed with on the way to the
  comparison, `(uintptr(unsafe.Pointer(dst)) | ...) & (wordSize-1) == 0`, Go's
  subtle.xorBytes's alignment check, which every SHAKE's Write calls; one stored
  or handed on is still taken to keep what it reaches. In every release checked.
- **A switch's clause may declare a name another clause declared**: `g2, ok :=
  g2.(*Ring)` in one case of a type switch and `g2, ok := g2.(*Polygon)` in the
  next, paulmach/orb's Equal, was refused, "multiple assignment requires a single
  function call on the right-hand side": the second clause read g2 as the first
  had declared it. In every release checked since v0.50.0.
- **A block's local shadowing a variable leaves the variable its own**: `if k == 1
  { n := Cells{1, 2, n}; ... }` and then `return n` of an int parameter n was
  refused, "cannot return a slice backed by local n", and so was a pointer
  parameter stored after an inner block declared a pointer of its name to a
  local: the block's end gave the variable what the local held. In every release
  checked since v0.50.0.
- **A call returning an array may be a variadic call's fixed argument**:
  `sum(row(1), 4, 5)` was refused, "a call returning an array must be bound to a
  variable first", where a call that is not variadic took it. In every release
  checked since v0.50.0.
- **A method value of a type defined over a scalar may be taken**: `s.Split(c.split)`
  for a `type countdown int`, bufio's own test, was refused, "type countdown has no
  field split", and so was `g.c.m` and `g[1].m` of a defined slice type a field or
  an element holds. In every release checked.
- **A variable of a defined array type may be given a literal of the type it is
  over**: after `var g C = [3]int{1, 2, 3}` for a `type C [3]int`, `g.m(1)` was
  refused, "unknown package g", at package scope and in a function. In every
  release checked.
- **A `*Builder` handed to an interface is refused as what it is**: the message
  said "missing method Write", a method the Builder has; no interface holds a
  Builder yet, and the message says so.

- **A method on a call's result handed len or cap of a local slice may be
  handed back**: `n := NewNat().reset(len(x.limbs) + len(y.limbs))` and `return
  newModulus(n.trim())`, bigmod's NewModulusProduct, was refused, "cannot return
  local n, which holds a pointer into local x", where `n = ...` and a direct
  return built: the declaration's walk went into the call's arguments and took a
  number, len's or cap's, for what reaches the slice. In every release checked.

### Behaviour changes

- **What a pointer to a pointer a call hands back points at meets no struct**:
  `*p == n` and `var x node = *p`, for a `p := f()` of a `**node` and a node n,
  both of which Go refuses, passed the checker, and the target's compiler refused
  the C, "a fault of ogo's", as the host's did; they are refused in Go's terms
  now. In every release checked.
- **What a typed constant's method hands back goes only where its type does**:
  `var u uint32 = pos` for a `pos := Position.Pixel()` of a Pixel built, and so did
  the value put into another defined type, a uint32 parameter or arithmetic with a
  uint32 -- each a program Go refuses -- across a package boundary too, `pos :=
  lib.Position.Pixel()`. In every release checked since v0.40.0.
- **What a method hands back of what a parameter holds is the caller's**: `func
  deep(v *V) *int { return v.w.ptr() }`, `ptr` handing back `w.p`, built where `gp
  = deep(&v)` kept the address of a local `v.w.p` points at, and the package
  variable read a dead frame; so did a value method, the result bound to a local
  of the callee first, a method of V doing the same, `u.pv.w.ptr()` two pointers
  past the parameter, and a slice handed back so. The callee's summary made no
  edge for a receiver in what a parameter holds. Each is refused now, "cannot
  store &v, whose contents hold a pointer into local x in package variable gp".
  Two pointers past the parameter is refused over package storage too: what a
  parameter holds is recorded one level deep. In every release checked since
  v0.40.0.
- **A Builder held in a struct holds the bytes it was made over**: `gs =
  field(&w)`, `field` handing back `w.sb.String()` of a Builder made over a local
  array, built, and the package string viewed the dead frame's bytes; so did a
  method handing back the String and the same through a parameter's field. A
  Builder was counted as holding no reference where a summary asked a struct's
  fields. In every release checked since v0.40.0.
- **A slice of a call's string goes only where a string does**: `nm :=
  f()[m:]` was a slice to the checker, and `nm[0] = 120`, `nm[0]++`, `nm =
  nil`, `nm == nil` and `var b []byte = nm` built -- programs Go refuses -- the
  first two writing into the string. In rc.3, rc.2 and v0.58.0; v0.40.0's backend
  refused the C.
- **A string's byte has no address**: `&s[0]`, `&t.name[1]`, `&f()[0]` and
  `&(s[0])` built, a pointer into a string, through which a store wrote the
  string; and so did `&(f())`, a call in parentheses. Each is refused as Go
  refuses it, "cannot take address of s[0] (value of type byte)". In rc.3, rc.2
  and v0.58.0; v0.40.0's backend refused the C.
- **A pointer given a local's address before a declaration shadows it keeps the
  address**: `p = &x` and then `p := 5` in a block, and `gp = p` after it, built
  and stored the local's address in the package variable, the declaration having
  dropped what p held; so did returning p, and a slice given a view of a local
  array before a clause declared its name. Each is refused now. In every release
  checked since v0.50.0.
- **An untyped constant handed to printf takes its default type**:
  `printf("%d", 1<<31)` built and printed -2147483648, and `printf("%v",
  2<<30+1<<29)` -1610612736, each a program Go refuses, the constant overflowing
  the int an `...any` argument takes it as; `printf("%v", 1e309)` reached C, which
  refused it. And so did testing's Log, Logf, Error, Errorf and their kin. Each
  is refused now, "constant 2147483648 overflows int", as print's and println's
  were. In every release checked since v0.50.0.
- **A method's receiver holds what it is called on, taken whole**: `keep =
  a[0].id()` for an `id` handing back its value receiver, `func (z nat) id() nat
  { return z }`, and `a[0]` a slice over a local array, built, and the package
  variable read a dead frame; so did a field's, a pointer's target's and a
  local's, `lx := nat(buf[:]); keep = lx.id()`, a method keeping its receiver,
  `lx.store()` of a `keep = z`, sending it, deferred or started on a cog, a
  pointer method keeping `*z`, and the same through a function the receiver is a
  parameter of, `fstore(buf[:])` of a `p.store()`, or on a conversion,
  `nat(buf[:]).store()` and `return nat(b).id()`. A value receiver taken whole
  was summarised as handing on nothing of it, its parts alone being what it
  holds; a slice's view of a local array, which no holder mark says, was not
  asked of a receiver at all; and a method called on a conversion was no method
  call to the summaries. And a store through a value receiver's view,
  `gp.set(&x)` of a `func (z ptrs) set(p *int) { z[0] = p }`, which v0.40.0
  refused, built too. Each is refused now, "cannot store a slice backed by local
  lx in package variable keep". In rc.3, rc.2 and v0.58.0.
- **A part read out of a holder holds what the holder may**: `fsaveS(hs[0])` for
  an `fsaveS(h H)` keeping `h.s`, `hs[0]` an element of a local array holding a
  local's view, built, and the package slice viewed the dead frame; `fsaveS(h)`
  of a local was refused. In rc.3, rc.2 and v0.58.0.
- **A print whose argument panics writes nothing of its line**, as Go's:
  `printf("got %v\nwant %v\n", got.Pix, want.Pix)` of a nil got, image/gif's
  tests, wrote "got " and then panicked. println and print did the same after a
  string or a slice, and on the board after plain integers too, wherever an
  argument could panic: a nil pointer's field, an index or a slice out of range,
  a division by zero, a negative shift, an assertion. Go evaluates every
  argument before it writes, and DIFFERENCES.md's "A print writes what it
  evaluated before a later argument panics" is gone. And of two arguments that
  panic, `println(a[k], p.x)`, the second panicked first on the host, which the
  entry did not say, in every release checked. An argument that may panic costs
  a temporary bound ahead of the statement.
- **A field of a variable typed by a struct written out is checked**: `for _, tt
  := range tests` over a `[]struct{...}`, Go's table of test cases, and `tt :=
  ts[0]`, `tt := mk()`, `p := &g`, and a variable declared `*struct{...}`, had
  their fields asked nothing, so `tt.n = tt.f` of an int and a float32, `tt.a ==
  tt.n` of a struct and an int, `!tt.e` of an error and `tt.p < tt.p` of
  pointers built, where Go reports each, and so did the same of another
  package's struct. A variable declared with the struct's type was checked. In
  every release checked.
- **An unused import is reported wherever Go reports one**: an import whose name
  was a field's, `s.bytes`, a local's, `strings := 3`, or a local's selector was
  taken for used, and an import a package the main package imports did not use
  was not reported at all, so programs `go build` rejects built. A package's name
  is used where it heads a selector. In every release.
- **An initialization cycle Go reports is refused**: `var fv = g` with g reading
  fv built, and so did a cycle through a package slice whose literal holds a call
  or an interface value, `var tab = []int{f(), 2}` with f reading tab: the
  ordering pass saw neither cycle. Each is refused now, "initialization cycle for
  fv". In every release checked.
- **A Builder is held by no interface asking for a method, however it is
  declared**: `sb := NewBuilder(back[:])` and then `keepS(&sb)` of a `keepS(s
  Stringer)` storing `s.String()` in a package string built, and the string
  viewed the dead frame's array; so did `var sb = NewBuilder(...)`, a pointer
  bound to its address, a field and an element of one, into an interface by an
  argument, a declaration, an assignment, a literal's field or a send. A Builder
  declared `var sb Builder` and a `*Builder` parameter were refused already, and
  each of these is now, "a Builder is held by no interface yet". In every
  release checked.

### Toolchain

- **An error that names a position names it first, `file:line:column:`**: a
  refusal the emitter makes, a lifetime one among them, was written "emit:
  main.ogo:3:9: ...", and `ogo fmt` wrote a source that does not parse
  after "err=fmt err: " on standard input and after "format error a.ogo: " for a
  file, so a reader of the lines, an editor's among them, took "emit: main.ogo"
  for the file or missed the error; fmt also ended with "err=<nil>" after the
  errors of the files it was given. Nothing is written to standard output for a
  source fmt cannot parse, and the command exits 1, as before. Some of the
  emitter's refusals name no position yet: `emit: cannot infer a type for the
  declaration of "p"`, and the one of a duplicate index in an array literal.
- **`ogo help` says what was left unsaid, for a program that drives ogo, an
  editor among them** (asked for by an IDE's handoff): the exit statuses, 0, 1
  and 2; that an error's file is named relative to the build's root, its column
  in bytes; that `ogo fmt` formats standard input to standard output; and of `ogo
  run`, the line that opens the terminal on standard output, that Ctrl-Z leaves
  it as Ctrl-] does and so does the end of standard input, that the board's
  lines end in CR LF, and the status run exits with when left. Measured on a
  P2-EDGE over plain pipes.

### Fixed

- **An interface converted to another builds on the host at any depth**:
  handing a `WriteCloser` to a parameter of type `Writer` wrote the rebind of its
  table as an `if` at column 0, and where the statement after it stood at the
  column the `if`'s body began, gcc's -Wmisleading-indentation took it for a
  body the `if` does not guard and -Werror refused the host's build, in a test
  and in scripts/probe.sh; the target's builds were not affected. The rebind is
  indented at the statement's depth. In every release checked.
- **A wrong answer, silent: a Builder is held by no interface, one asking for
  nothing among them**: `var a any = &sb` and then `_, ok := a.(interface{ Len()
  int })` answered false, and a type switch's case of an interface the Builder's
  methods satisfy was not taken, where Go's are true: the assertions test the
  types that have a method table, and the Builder has none, its methods written
  where they are called. An interface asking for a method was refused since rc.4's
  recheck; one asking for nothing is now, "a Builder is held by no interface yet",
  in every position a value goes into one. In every release checked.
- **A test package asserting to an interface asking for Log builds, and a
  testing.T is held by no interface**: `if l, ok := a.(logger); ok { l.Log() }`
  for a `logger` asking for `Log(args ...any)` wrote C naming a testing_T_Log
  nothing defines, which the C compilers refused, in every test package and every
  program holding a testing.T, whether or not one went into the interface: the
  assertions test every type implementing it, and testing's Log and its kin have
  no body, being written where they are called. The assertions leave T and B out
  now, and no interface holds one, "testing.T is held by no interface yet", a
  method table being no place for a message decorated with its caller's line; nor
  is `f := tt.Logf`, `w.Logf` of a type embedding one, or `(*testing.T).Log`, called
  or not, a value: "is not a value yet". Each built bad C. Measured in
  v1.0.0-rc.3. An interface asking for none of them, only Run or Name, held a T
  there and is refused now too, since what it holds may be asserted to the others.
- **A method of several results on what a field holding a function returns
  builds**: `q, err := c.newPoint().SetBytes(Q)`, ecdsa's Curve, was refused,
  "multiple-assignment target/result count mismatch", with no position, in a
  declaration, an assignment, a `var` and an if's header, and `return
  c.newPoint().SetBytes(b)` was "a return supplying every result needs a call
  whose results are exactly ..."; a call handed its results,
  `show(c.newPoint().SetBytes(b))`, wrote C both C compilers refused. The field
  was taken for a method of the struct's type, of which there was none. A method
  of one result, and an array element holding a function, built. In every release
  checked.
- **errors.New taken as a value is refused where it is named**: `f :=
  errors.New`, `_ = errors.New`, an argument, a package variable and a typed
  function value built C naming an errors_New nothing defines, which the target's
  compiler and the host's linker refused. New makes its error where the call
  stands, and a call through a value has nowhere to make one, so the value is
  refused, "errors.New is not a value yet", at its name. Since the errors package.

- **A wrong answer, silent: a blank package variable's initializer that may
  panic is evaluated**: `var _ = xs[i]` with i past the end, `var _ = *p` of a
  nil p and `var _ = 7 / zero` were left out for calling nothing, and main ran,
  where Go panics before it. In every release.
- **A range body declaring again what its clause declares builds**: `for i, v
  := range s { v := v }`, the idiom of every Go before 1.22, and `for l := range
  10 { l := l }`, declared the variable a second time in one C block, which the
  host's compiler refused as a redefinition and the target's warned of, so no
  binary was written: over a slice, an array, an integer, a string or a row,
  with `:=` or `var`. Such a body is a block of its own now. A declaration
  nested in the body, and an assigning clause's body, built already. In every
  release checked.
- **An operand compared with itself builds on the host**: `x != x`, Go's NaN
  test and what `cmp.Compare` reads instantiated for an integer type, was written
  as it stands, which the host's compiler warns is always false or always true,
  so no such program built under the host shim the tests run on: of an integer, a
  bool or a pointer, a field, an element, arithmetic or a shift. The target took
  it. It is folded to its answer now, as Go's compiler folds it, the operand
  still read; one whose check may panic, an index or a dereference, is written
  as before, which the host's compiler takes. A float is Go's NaN test and is
  left alone. In every release checked.
- **A store in a branch a switch's call leaves dead builds**: `func tracing()
  bool { return false }` and then `if !tracing() { return }` before `buf =
  [16]byte{}` and another store made the C backend crash, "flexcc crashed:
  runtime error: invalid memory address or nil pointer dereference": inlining
  the call left the branch dead, and deleting it the backend kept the SETQ of the
  zeroed array's block store, deleted the store and then read past the SETQ left
  last in the function. The backend keeps the two together now
  (internal/optimize_ir.c.diff, carried ahead of upstream;
  doc/dead-block-store-crash.c). No binary was ever wrong. In every release.
- **A cast ogo writes over a slice of an array handed to a call builds**:
  `digits[nibble(v[:], i)]` of a string constant, a string variable's byte at
  such an index or at `len(v[:])`, and Go's arithmetic on a narrow type over such
  a call -- `byte(1) + nib(v[:], 1)`, `nib(v[:], 1) * 100`, `<< 6`, `-nib(v[:],
  1)`, an int16's sum -- failed the build, "Bad number of parameters in call to
  nibble" or "request for member len in something not an object": the C backend
  cannot compile a compound literal inside a cast, which ogo bound for a
  conversion and not for the casts it writes itself. In every release checked.
  Found by an IBM 3624 natural PIN's decimalization.
- **A wrong answer, silent, measured on a P2-EDGE: a whole float constant past
  the int64s given to a uint64**: `var uint64pow10 = [...]uint64{1, 1e1, ...,
  1e19}`, as Go's strconv writes it, stored 18446744071562067968 for 1e19 where
  Go stores 10000000000000000000, and an ogo running on an arm64 host stored
  2147483647: the C said 1e19, a double, which the target's C compiler converts
  through 32 bits. So did a package variable, a literal's element or a field of
  1<<63 up to 2^64-1 written as a float, `1.5e19`; in a function the same
  constant failed the build, refused or warned about by the C compiler. It is
  written as the integer Go makes of it now. In every release checked.
- **A wrong answer, silent, measured on a P2-EDGE: a mask after a shift right was
  dropped**: `v >> 30 & 1` of a uint32 read bits 30 and 31, `w >> 24 & 0x7f`
  eight bits, `x >> 31 & m` the top bit whatever m, the C backend's peephole
  deleting an AND whose mask covers every bit below the shift's top one and not
  the top one itself, as though the shift left one bit fewer than it does. A
  mask the backend writes as another instruction first -- four or eight low
  bits, or a run of low bits over nine -- was kept, so the field read wrong was
  one ending at bit 30 of up to nine bits, or one with bits above it in the
  mask. ML-KEM's compress mutated from `>> 31 & 1` to `>> 31 & 0` built to the
  binary it was. The backend keeps the mask now (internal/asm_peep.c.diff,
  carried ahead of upstream; doc/shift-right-mask-dropped.c). In every release.
- **A range variable named like a package constant is the loop's variable**:
  `for k, zeta := range zetas` beside a `const k = 3`, Go's ML-KEM tests, was
  written as the constant, `for (int 3 = 0; 3 < 128; 3++)`, which the C compiler
  refused, and so was every range's key, a channel's element and a string's
  rune; nested, the inner loop's body read the constant, "index 8 out of
  bounds". A range's value and every other declaration were written as names.
  In every release checked.
- **What a method of an asserted type hands back has its type**:
  `println(i.(*T).Name())` printed the string's pointer and length, an int64's
  and a float64's two words, a uint32 past 2^31 negative and a float32's bits,
  on the board and the host alike, a call on an assertion of a name being typed
  by nothing; printf of it was refused, "cannot tell the type of this argument",
  `m0 = m0.(*image.Paletted).SubImage(r)`, image/gif's tests, "an interface
  holds a pointer: write the address of a variable", with no position, and `j :=
  i.(*T).Sub(1)` could not infer a type for j. An assertion of a field, an
  element or a call's result was typed. In every release checked.
- **An empty literal stored into a struct holding an array is zeroed in
  place**: `*w = Writer{}`, compress/lzw's Reset, made the 64 KB zero Writer on
  the stack and copied it in, and a program calling it was refused for the Hub
  RAM, "main's stack needs at least 74044 bytes"; so did `ws[i] = W{}` and
  `h.w = W{}` of any such struct, at the cost of its size, where Go zeroes it
  where it stands. In every release checked.
- **An empty array literal stored is zeroed in place**: `*p = [512]int{}`, `l =
  [N]T{}`, `rows[i] = [M]T{}`, `r.a = [N]T{}` and `return [N]T{}` each made a
  zero array of the full size on the stack and copied it in, where Go zeroes
  the array where it stands. In every release checked.
- **A panic writes its string as Go's runtime does**: `panic(s[:5])` of "hello
  world" wrote "panic: hello world", a string a function sliced wrote the rest of
  the string after it, and a message a Builder made, image's "Rectangle has huge
  or negative dimensions" over an arena, wrote what the buffer held past it: a
  plain string was written up to a NUL, and one holding a NUL ended there. Nor
  was a newline followed by Go's tab, in a plain string, in what an Error or a
  String method hands back, or in a defined string type's value. And `defer
  panic(s)` evaluated s again at the return and wrote what s had become, "panic:
  later" where Go writes "panic: first", on the board, where the host's compiler
  refused the C; of a local s it was refused, "panic is supported only with a
  string argument yet". In every release checked.
- **Package variables are initialized in Go's order, step by step**: a variable
  waiting on one declared after it, `var a = f(1, b)` above b, ran after every
  variable declared after it that was ready, where Go runs it as soon as b is
  done; an initializer reading a package slice filled at package initialization
  -- a literal holding a call or an interface value -- declared above it read
  zeros; a variable of a `var (...)` group declared with its type, `n int =
  f()`, or of an interface type ran after the rest of the group, the group's in
  reverse; a blank variable's initializer, `var _ = register()`, never ran; and
  a variable with a constant value or none, `var v = 5`, `var y int`, was taken
  as initialized from the start, so an initializer reading it ran before one Go
  runs first -- `var d = v + y` above `var i = setY()` and `var v = 5` read y
  before setY set it. In every release checked.
- **A package variable is initialized when Go initializes it, by the methods
  its initializer calls**: a variable declared in an `if`, a `for` or a `switch`
  header, `if v := z; v > 0`, in a function an initializer calls, read nothing
  to the ordering pass, and the initializer ran before z and read its zero
  value; and a method called on a receiver the pass could not type -- declared
  by `:=` from a literal or a call, a field, an element, a range value, what a
  call hands back, a Builder -- was taken for every method of its name, so an
  initializer ran after a variable another type's method of that name reads,
  where Go runs it before, or was refused as a cycle Go does not see. In every
  release checked.
- **A name C leaves to the implementation builds**: `gen, asm :=
  New().(*digest), New().(*digest)`, Go's crypto/md5 test, was declared `asm` in
  the C, which GNU C takes for a keyword, and the host's compiler refused it; and
  a name of two leading underscores, or of one and a capital, `__restrict`,
  `__asm__`, `__attribute__`, `__inline`, `_Pragma`, was refused by the target's
  compiler, or crashed it. Each is renamed in the C now, as C's own keywords are.
  In every release checked.
- **A chain past a typed constant's method builds**: `Position.Pixel().Next()` and
  `Position.Box().P` named the constant in the C, which has no such symbol, and no
  C compiler took it.
- **printf's text past ASCII prints as written**: `printf("tilt %d µg\n", x)`
  printed "Âµg": the format's literal text was copied a byte at a time, each
  byte taken for the rune of its number, so every character past ASCII came out
  as the two or three runes of its bytes -- on the host and the board, in rc.3,
  rc.2 and v0.58.0. The text of an argument, `%s` of "µg", was right.
- **A method called through an interface in a field, an element or a call's
  result is handed its arguments as its parameters are**: `d.Conn.Tx(b, nil)`,
  periph.io's mmr, wrote `0` for the nil slice, and a variadic method's arguments
  went unpacked; neither C compiler took it. The call on an interface variable
  was right.
- **A switch clause's declarations end with the clause**: a clause reading a name
  an earlier clause had declared read it by that declaration's type -- the uint32
  parameter `n` of a `default:` after a `case *Rect:` declaring `n := int8(-3)`
  printed -294967296 for 4000000000 and was divided as an int8, a float32 printed
  as a uint64 -- in a type switch and a switch on a value alike; and in a switch
  lowered to a chain, the body a fallthrough leads to read the name the falling
  clause had declared, its `n := int8(3)` printed for the parameter. In every
  release checked since v0.50.0.
- **A variadic call evaluates its fixed arguments first**: the packed arguments
  were evaluated ahead of the call and the fixed ones in it, so `f(t(1), t(2),
  t(3))` for a `func f(a int, xs ...int)` called t(2), t(3) and then t(1), on the
  host and the board. Each fixed argument is bound first, in order, where an
  argument can change state, as a call's are. In every release checked since
  v0.50.0.
- **A variadic call's fixed arguments are handed over as a call's are**:
  `Round(&last, 1000)`, paulmach/orb's Round of a Geometry, passed the pointer
  where the interface value goes, and neither C compiler took it; nor a nil handed
  to a slice parameter, nor another interface's value to be widened. In every
  release checked since v0.50.0.
- **A string or a slice handed to a function value through a call of a call
  arrives whole**: `cb(pass(mk(7)))`, cb a package variable, a field, an element
  or a call's result of a function type and `pass(mk(7))` a string or a slice,
  handed the callee garbage on the board, a length of -83709610, in silence; the
  host was right. In every release checked since v0.58.0.
- **A string or a slice a function value returns may be handed on**:
  `ln(fv("abc"))`, fv a package variable, a field, an element or a call's result,
  made the target's compiler read the result as one word, "Bad number of
  parameters in call to ln", and the build was refused (Go's regexp tests,
  `stringBytes(replFuncCurrent(...))`). In every release checked since v0.50.0.
- **nil may be written to a slice an element or a chain reaches**:
  `p.Inst[ix].Next = nil`, Go's regexp's cleanupOnePass, `ts[1].s = nil`,
  `(*p).s = nil`, `ss[1] = nil` of a [][]int and `ts[0].s, ts[1].s = nil, nil`
  were written as the integer 0, which neither C compiler took. In every release
  checked since v0.50.0.
- **A name rebound by many calls each handed it builds**: `t, err =
  p.parseClass(t)` and a dozen siblings in Go's regexp/syntax parser took the
  compiler past its memory: what reached an argument was followed through every
  set of the calls on the way, and twelve calls were 740 MB, fourteen out of
  memory. In every release checked since v0.50.0.
- **Type-elided rows of a defined slice type in a package literal build**: `var ls =
  [2]list{{9}, {8, 7, 6, 5}}` for a `type list []int` was written as a static
  initializer reading the rows' headers, which the target's compiler refused
  ("request for member ptr in something not an object"), and a struct field of
  them was refused, "a type-elided slice literal is not supported here yet". In
  every release checked.
- **bytes.TrimSpace of nothing but white space is nil, as Go's is**: it was an empty
  slice, so a test of `== nil` on it, as bufio's Scanner makes of the token a split
  function hands it, said otherwise than Go: a split function trimming the fields of
  a line handed back an empty token at every separator, and the scan never ended.
  Since v0.41.0.
- **A slice declared without a value builds under a name C's library has**: `var
  abs []Word`, math/big's NewInt, was declared as `abs` and read as `ogo_kw_abs`,
  and no C compiler took it; so was `var printf []int = nil`. In every release
  checked.
- **A method on a field of a pointer to an anonymous struct builds**: `p :=
  &struct{ v nat }{...}; p.v.id()` named a type `ogo_anon0` nothing declared, the
  question the lifetime rules asked of the call having minted its typedef and
  forgotten it while keeping its name. In rc.3, rc.2 and v0.58.0; v0.40.0 did
  not parse the literal.
- **`ogo build --report` itemizes the data of a program that asks
  `unsafe.Sizeof`**: the check of the target's layout the build writes after main
  was taken for one of the program's objects, and the table measuring their sizes,
  written before main, did not build, so the report said "not itemized". Since
  v0.58.0.

## v1.0.0-rc.3

The third release candidate for v1.0. Of the three rounds run against rc.2 the
first two were clean, and the third found two silent faults -- one of the C
backend's, which the emitter now writes around, and a goroutine's last byte lost
at the program's end -- and their fixes are this candidate. Its three clean rounds
and its two weeks in public count from here.

### Language

- **len and cap of a package array declared below are constants**: `var stepErrs
  [len(plan)]StepError` above a `var plan [8]Step` was refused, "non-constant
  array bound", and so were `const n = len(plan)` above it and a type's or a
  field's bound naming plan anywhere, "len is not a constant": Go's package
  declarations are in no order. Where reading the array's type runs into a
  declaration still being resolved -- `const n = len(plan)` for a `var plan [4]S`
  and a `type S struct{ v [n]int }` -- Go reports a cycle, and the program is
  refused as before. A type naming such an array whose element type is declared
  below the type is still refused.
- **A value list of package arrays and slices builds**: `var p, q = [2]int{1, 2},
  [5]int{3}` was refused, "cannot infer a type for the package variable p", and
  so were the same with the type written, `var a, b [2]int8 = ...` ("unsupported
  type"), a list of slice literals, of makes and of calls returning an array. Such
  a list is written name by name, as a local one is.
- **A struct literal's methods chain**: `r := P{1, 2}.Add(q).Add(q)`, `x :=
  P{7, 8}.Add(q).X`, a method of the pointer, the interface or the defined slice
  one hands back, and `x, y := P{9, 9}.Add(q).Two()` were refused, "cannot infer a
  type" and "multiple assignment requires a single function call": a literal took
  one call and no more.

### Toolchain

- **`ogo run -9 dir` serves dir to the program as a file system**, as loadp2's
  `-9` does: the loader answers the 9P2000 messages a program sends over the
  serial line after the bytes 0xFF 0x01. It took `ogo build` and `ogo loadp2 -t
  -9 dir` before. Asked for by OctoForth, whose INCLUDE reads the host's files
  so.

### Fixed

- **A wrong answer, silent, measured on a P2-EDGE: a compound assignment whose
  operand is an element of a row**: `eg -= palette[k][1]`, for a `palette
  [][4]int32` or a `[3][4]int32`, subtracted from eg a register nothing had
  written, on the target only. A checked build, the default, reads every index but
  a constant one through a bounds check, a call, and the C backend's rewrite of
  `x op= y` loaded nothing for an element whose row index holds a call: image/draw's
  Floyd-Steinberg dithering, ported, dithered to noise. `+=`, `-=`, `*=`, `&=`,
  `|=` and `^=`, of an element at a constant column past the first, of a row of an
  array, of a slice of arrays or of three dimensions, the row index a variable or a
  call; an element of 8 or 16 bits was refused or crashed the backend instead.
  Column 0, the plain form `x = x - y` and a sum or a product of the element were
  right. Such an operand is read into a temporary first
  (doc/compound-row-element.c). In every release checked since v0.40.0.
- **`if src, ok := src.(*Uniform); ok` builds**: the comma-ok assertion declaring
  the name it asserts, x/image/vector's own idiom, read the new variable in its own
  C initializer, and the C compiler refused the C ogo wrote.
- **The address of a struct parameter or a value receiver in an interface
  builds**: `Index(&c)` for a `c ColorRGBA64`, a struct of uint16s, drew a backend
  warning about the conversion to the interface's data word, and the build was
  refused, a backend warning failing it.
- **A wrong answer, silent, measured on a P2-EDGE: the last byte a goroutine
  printed before main returned**: main, ending the program, stopped every other cog
  at once, and a stopped cog resets the smart pins it drives, the serial line's
  among them where no other cog drives it: the byte being shifted out was lost, a
  goroutine's last newline arriving as 0xfe in every run. The end takes the stdio
  lock now, so no cog begins a print after main's return, and drains the line
  before it stops the others; a panic begun meanwhile is let print and ends the
  program, as before. In every release since v0.50.0.
- **A parameter or a local named like a package function is no function value**:
  `func next(step int)` beside a `func step()` made step a value of its signature,
  and every call through a value of it was taken to reach step: main paid stack
  checks for a recursion no run makes, and a goroutine calling step was refused,
  "recurses through step, so its stack has no bound".

## v1.0.0-rc.2

The second release candidate for v1.0. Both rounds run against rc.1 found silent
faults -- six, each in every release checked, one of them in the C backend, which
is fixed there and regenerated on all five platforms -- and their fixes are this
candidate. Its three clean rounds and its two weeks in public count from here.

### Language

- **A []byte a method hands back builds where a callee keeps its bytes**: `b :=
  bt.Marshal(frame[:0])` for a bt holding views of the frame, passed on to a
  callee keeping what b's elements reach, was refused, "b, whose contents hold a
  pointer into a slice literal's backing array": the contents of a slice of bytes
  or numbers reach nothing, whatever marks the slice carries.

### Behaviour changes

- **A view of a view a callee keeps is refused**: `func keep(b []byte) { g =
  b[1:][:2] }`, called with a slice of a local array, kept that array past its
  frame -- `2 0` printed where Go prints `2 2` -- and so did `b[:3][1:]`, a
  three-index step, three steps, `(b[1:])[:2]`, the same through a pointer to an
  array, and the view handed back, `return b[1:][:2]`, as protowire's
  ConsumeBytes does: the summaries read a slice step after another as the
  parameter's contents, not as a view of its backing. And a slice step after a
  slice expression in parentheses, `g = (a[:])[1:]` in the function that declares
  a, was no view of the frame at all. Each is refused now, as `b[1:]` was, in every
  release.
- **What a call hands back HOLDS is asked where the result is bound**: `b :=
  get(s); gk = b[0]`, for a `get` handing back a slice s whose elements point at
  the caller's locals, kept a local's address past the frame -- `231` printed where
  Go prints `7` -- and so did `var b = ...`, `b = ...`, a reslice or a copy of b, a
  callee keeping b, `spread(frame[:0], s)` appending s onto a buffer, and a field
  read through a call's result, `idH(&h).s`: a binding asked the call nothing of
  what its elements reach. And a method handing back what its receiver holds,
  `return h.s`, `return h.s[:1]`, `return append(b, h.s...)`, by pointer or by
  value, or through another method or a function, was summarised as handing back
  nothing, so `gk = h.get()[0]` kept the address too. Each is refused now where
  what is handed back holds a reference to the frame, as `gk = h.s[0]` is, in every
  release.
- **What a method hands back of what its receiver holds is asked in a callee
  too**: `func (t *T) move() { t.q[0] = t.getp()[0] }`, for a `getp` handing back
  `t.p`, kept the caller's local address that t.p held in package storage -- `32766`
  printed where Go prints `41` -- and so did a callee storing it in a package
  variable, handing it to a keeper, sending it or handing it back, by a pointer or
  a value receiver, a parameter or a field. A caller's own statement had asked it
  since the last entry; a callee's summary did not. Each is refused now, in every
  release checked since v0.50.0.

### Fixed

- **A wrong answer, silent, measured on a P2-EDGE: a function that only hands a
  struct on left the stack higher at every call**: `func (t Time) Minute() int {
  return int(t.abs()%3600) / 60 }`, as Go's time package writes it, or any
  function passing a struct parameter on to a call and keeping nothing of its own,
  took a copy of the struct on the stack for the call and never gave it back, the
  C backend giving such a function no frame to give it back by. A loop of such
  calls ran the stack past the end of Hub RAM and the program stopped, printing
  nothing more and no panic: a cron search over Go's time died after 10835 passes.
  A struct over four longs, or with a member that is not a long -- an int64, a
  float64, a byte, a nested struct -- is copied so. The backend gives such a
  function a frame now (internal/functions.c.diff, carried ahead of upstream). In
  every release checked since v0.40.0.
- **A wrong answer, silent, measured on a P2-EDGE: a struct embedding an array
  type**: for a `type D struct { T; z int }` over a `type T [3]int32`, `D{v, 4}`
  with v an array variable, a parameter, an element or a package variable put
  v's address in the member -- a call through an interface on such a D printed
  225637752 where Go prints 375000 -- and `d == e` was false for equal values, on
  the host too. A copy of such a D, a call or a return by value, a send and an
  append did not build for the target. Each is Go's now, in every release
  checked since v0.40.0.
- **A Swap of a local slice's elements builds**: `func (s *byKey) Swap(i, j int) {
  s.r[i], s.r[j] = s.r[j], s.r[i] }`, called on a local slice of pointers, or of
  structs holding a string, directly or through an interface as sort.Sort calls
  it, was refused, "what its receiver holds is stored where it outlives every
  frame": a store two pointers past the receiver was taken to land where no rule
  can name. A value read from the elements it is stored among moves within them,
  and keeps nothing more.
- **An integer constant computed through a float is the integer Go computes**:
  `const p int = 0.29 * 100` was written as its expression, which C computed in
  doubles -- 28 on the host where Go prints 29 -- and on a P2-EDGE, whose double
  has 32 bits, `const k int64 = 9.2 * 1e18` printed -2147483648 and a `uint32` of
  4.294967295e9 printed 2147483648, the build giving no warning; Go 1.20's
  `absoluteToInternal`, `(absoluteZeroYear - internalYear) * 365.2425 *
  secondsPerDay`, was refused by the host's compiler, and `iota * 0.5 * 2` by the
  target's. Each is folded exactly now, as a variable's value and an expression
  in a function were, in every release checked since v0.50.0.
- **A slice of slices of pointers, and a type named like a pointer, build**: an
  append to a `[][]*int` wrote C naming a typedef nobody declared,
  `ogo_slice_int**`, which both compilers refused, and a `[][]my_ptr` for a `type
  my_ptr int` was "cannot index": a slice type's element was read back off its C
  name with every "_ptr" taken for a star. It is the element the type was made
  with now. And two element types spelled as one C name are two: a `[][]*int`
  and a `[]*[]int`, a `[]*Point` and a `[]Point_ptr`, their channels and appends,
  and the nil checks of a `**Point` and a `*Point_ptr` -- a program with both did
  not build, an "_ptr" the element spelled itself being read as a star.
- **An empty array of structs as a struct literal's field builds on the host**:
  `W{&pkg, [2]In{}}` for an `arr [2]In` was written `{0}`, which the host's
  compiler warns leaves the elements short of braces, so no such program built
  under the host shim the tests run on; the target took it. It is written out in
  full now, as an array given fewer elements than its length is.

## v1.0.0-rc.1

The first release candidate for v1.0. Three rounds in a row -- each a new domain
program written as Go, and its 400 mutants run against Go on the host and on a
P2-EDGE -- found no silent fault. From here `master` takes fixes only. v1.0.0
follows when a candidate has passed three more such rounds and two weeks in public
with no silent fault found; a silent fault found is fixed in the next candidate,
and both counts start again.

### Behaviour changes

- **A bare return returns the named results, to the lifetime rules too**: `func
  f(buf []byte) (k []byte) { k = buf; return }` was taken to hand nothing back, so
  a caller storing what it returned kept a view of its own frame -- `gk =
  f(local[:])`, the frame gone, printed `70 0 0 0` where Go prints `10 11 12 13` --
  and so did a method handing back its receiver in a named result, a function
  literal, an interface's method and two results set in a list, in every release.
  Each is refused now, as the same function returning `k` by name was.
- **What a callee stores through a local's address is what the local holds, to
  the lifetime rules too**: `var k []byte; set(&k, buf); return k`, for a `set`
  storing its second parameter through its first, handed the caller's buffer back
  unrecorded -- the call's own check marked k inside the function, and the summary
  its callers are judged by read k as holding nothing -- so `gk = f(local[:])` kept
  a view of the caller's dead frame, `70 0 0 0` where Go prints `10 11 12 13`. So
  did a method storing into a local receiver, a store through a local pointer to
  the local, `errors.As` into a local that is returned, a local struct a callee
  fills, the local kept in a package variable or stored through an out parameter,
  and a deferred call setting a named result after `return nil`, in every release.
  Each is refused now, and so is the deferred call's store after a return handing
  on a call of several results, `defer put(&k, buf); return split(buf)`.
- **A parameter is of the function's block, as Go declares it**: a parameter, a
  result and the receiver live as long as the body's outermost locals, so one may
  hold a view or an address of the other -- `var zero [32]byte; if len(salt) == 0 {
  salt = zero[:] }`, `p = &x` -- in a function and in a function literal. It was
  refused, "declare it where salt is", advice no program could follow. What such a
  name takes out of the frame is refused as before, and so is a bare return of a
  named result holding the frame's storage.
- **A goto back runs again what follows its label**: each declaration there is a
  new variable each time, as a loop body's is, so a view or an address of one kept
  past the next pass by a variable declared before the label is refused. It kept
  the first pass's storage, which the next pass zeroed and wrote over -- `3` where
  Go prints `1` -- in every release.

### Toolchain

- **`ogo run` and `ogo test` say where their reading of the board ends**: the
  loader takes the bytes 0xFF 0x00 a program writes for its exit sequence, so
  `ogo run`'s terminal ends there with the byte after them as its exit status, and
  `ogo test` reports a package whose test writes them "[the board produced no
  result]". Their help says so; a program sending binary data over its serial
  line is read with another terminal.

### Fixed

- **An array of structs that hold an array, as a literal's field, is copied
  whole**: `S{7, g}` for an `es [3]E`, E holding an array, copied the first element
  alone and left the others zero -- `7 1 0 0` on a P2-EDGE where Go prints `7 1 3
  6` -- in a package variable, a nested literal, an array's and a slice's element,
  a result, a send, an argument and through an address, in every release. The
  host's compiler refused that C with a warning, so no test had run it.
- **What a call of several results hands back is asked of each result**: `k, err
  := s.key(&r, buf[:])` gave err the provenance of the local buffer too, so `if err
  != nil { return err }` -- reading into a buffer of one's own and passing on what
  went wrong -- was refused, "cannot return local err, which holds a pointer into
  local buf". A result whose expressions in the callee's returns reach no
  parameter, no receiver and nothing a parameter points at carries nothing of the
  call's. So it is through a method on what a chain reaches, `gw.auth.Open(buf[:0],
  ...)`, an interface's method (by every implementation's results), a call two
  levels down, `b, err := inner(buf)` in the callee, and a callee forwarding a call
  of several results, `return c.openGeneric(dst, ...)`, the shape of an AEAD's
  Open. A call through a function value is judged as the whole call still.
- **A deferred call's change to a named result is what a forwarded call returns**:
  `defer inc(&a); return two()` returned `1 2` where Go returns `11 2`, and a
  deferred call reading the results saw zeros -- in the registers and through the
  caller's storage, for a method, an interface, a function value and a result
  widened, in every release. Go assigns the call's results to the results and then
  runs the defers.
- **nil, and a pointer, stored through a pointer to an interface or a slice**:
  `*p = nil` for a `p *error` or a `*[]byte`, and `*p = &x`, were written as stores
  of one word, C that neither compiler takes -- "the C compiler refused the C ogo
  wrote".
- **A store through a name that holds a pointer lands where the name points**:
  `f.fs = fs; f.name = name`, a method filling a caller's struct with a pointer to
  itself, was taken to store the name into the receiver -- "cannot pass sb.String()
  ... to Create: it is stored in the receiver vol" for a name built in a local
  buffer and a File of the same frame -- and so was a callee handed such a local,
  `fill(&l, p)`, and a method called on it. And a receiver holding a package error,
  `b.err = err` with `err = ErrShortWrite`, made every store through it one into
  the package variable, refusing a buffered writer over a local one. A store goes
  past what the name points at only through the pointer it holds, `f.fs.p = p`,
  and that is refused as before.
- **A string a Builder over a local array hands out is a view of that frame,
  wherever it goes**: `s := sb.String(); gs = s` kept the frame's bytes in a package
  variable -- eight NUL bytes printed where Go prints `"sensor-1"` -- and so did a
  reslice of it, a struct's field or an array's element given it and read back out,
  a helper building it over the caller's bytes, `return sb.String()`, a callee
  keeping it or handing a field of it back, a range value over a literal holding it,
  one of several results, `t, _ := strings.CutPrefix(s, "f")`, and a send, in every
  release; only `gs = sb.String()` written out was refused. Each is refused now. A
  constant string field beside a buffer, `h := H{buf: a[:], name: "x"}; g =
  h.name`, is taken still; a callee keeping such a field is refused with the
  buffer, the summaries giving a string field no provenance of its own.
- **A struct passed by value, named like a member the function selects, builds for
  the target**: `func (d dir) create(..., it *dirIter)` storing `it.d = d`, for a
  `dir{fs *FS; first uint16}`, was "the C compiler refused the C ogo wrote" --
  "Expecting identifier after '.'" -- though it ran on the host. The target's
  compiler refuses such a member wherever the parameter's struct has a member
  narrower than a long or an aggregate one, whatever struct the member is of; only
  a member of the parameter's own struct was routed around
  (doc/param-named-like-any-member.c).
- **A Builder over a local array is a view of that frame wherever it is held**:
  `w.sb = NewBuilder(back[:]); gw = w` kept a Builder over a dead frame in a package
  variable, every later write through it writing into that frame, and `gs =
  w.sb.String()`, `gs = bs[0].String()` and a method handing back its field
  Builder's String kept its bytes, in every release: only a Builder declared over
  the array was followed. Each is refused now. And an array of Builders, `var bs
  [2]Builder`, where nothing else named the type, was "the C compiler refused the C
  ogo wrote": the Builder's helpers named types no C declared.
- **A slice of an array of a defined array type is a slice of that type**: for a
  struct's `addrs [4]IP` over `type IP [4]byte`, `c.addrs[:n]` was an `[][4]uint8`
  -- `%T` printed that where Go prints `[]main.IP`, in every release -- so `copy(out,
  c.addrs[:n])` into an `[]IP` was refused as two types, and so were `var t []IP =
  c.addrs[1:]`, passing it to an `[]IP` parameter and a method of an element; a
  chain through a pointer, an element of an array of structs and a row of a two
  dimensional field, `gs.grid[1][:]`, the same. A row of an array of a defined type,
  `m[:]` of a `[2][3]Row`, is a `[][3]main.Row` now, where it was `[][3][2]int16`.
- **A callee appending its parameter's elements keeps what they reach, not the
  parameter**: `w.b = append(w.b, v...)` in a method was taken to keep v's backing,
  so every caller handing it a view of a local array -- `w.add(ip[:]...)` for a
  `[4]byte`, the options of a DHCP message -- was refused, "cannot pass a slice
  backed by local ip to add: it is stored in the receiver w"; and so was a local
  array of pointers into package storage, appended through a parameter, a result,
  an out parameter or a forwarded call. What the elements reach is what is kept:
  bytes nothing, and a pointer to a local is refused as before.
- **A buffer rebound through a call statement after statement compiles in time**:
  `t = put(t, ...)` written eight times in a function of a parameter t took the
  compiler more than a hundred seconds, and forty -- a MIDI track built in a
  buffer -- never finished, in every release. The lifetime summaries followed the
  calls a name holds in every order they could be taken in; what each value reaches
  is kept now, sixty such statements compile in a tenth of a second, and a view of
  a local handed back through them is refused as before.

## v0.59.0

### Behaviour changes

- **A float64 is IEEE double precision**, as Go's is: 53 bits of significand,
  every operation rounded to nearest even, computed in software (the P2 has no
  floating-point hardware), where it was a float32 under its Go name. `var x
  float64 = 16777217; println(int(x - 16777216))` printed 0 on a P2-EDGE and prints
  1, as Go does, and DIFFERENCES.md's first entry is gone. `math` is Go's own pure
  Go source over it, and declares MaxFloat64 and SmallestNonzeroFloat64. It costs:
  an addition about 860 clocks at 160 MHz (a float32's 660), a division 2,900
  (560), math.Sin 34,000 where the float32 library took 4,000; 6 KB of code where a
  program uses one; a goroutine that prints one a stack of 1,536 longs. A program
  with no float64 builds to the binary it did. unsafe.Sizeof of a float64 is 8.
- **A store into another package's variable is asked what it stores**: `lib.K =
  "a"` for a `var K = 7`, a `var K = Two()` or any other written without a type
  was taken, and on a P2-EDGE `lib.K = 1.5` stored 1 -- and so was every store
  through a pointer to one, whatever lib wrote: `*lib.P8 = 300` of an int8 printed
  44, and `**lib.PPK = "a"`, `*lib.PK += 1.5` and `(*lib.PS).F = "a"` went to the C
  compiler, as did the reads `var y string = *lib.PK` and `var y int8 = **lib.PPKc`
  of a lib.C. Each is refused as Go refuses it.
- **A store through a chain in parentheses is asked what it stores**: `(*h.p).F =
  1.5` built, and stored 1 on a P2-EDGE, and `(*h.pa)[0] = "a"`, `(**h.pp).F =
  "a"`, `(*px) += 1.5`, `(h).n += 1.5` and a header's `for (*h.p).F = "a"; ...`
  were taken.
- **A value written as a run of prefix operators has a type, and each operator is
  asked of it**: `x := <-*pch`, `x, ok := <-*pch`, `x := -**pp8` and `x := *&t`
  declared a variable no use of which was asked anything -- on a P2-EDGE `x = 300`
  of an int8 built and printed 44, and `x = "a"` into a struct and `x.nope()` went
  to the C compiler -- and an operator over what a dereference or a receive yields
  was asked nothing either: `-*pb` negated a bool, `!*p8` was C's logical not of an
  int8, and `-<-*pch`, `&<-*pch` and `<-*pchs` of a send-only channel reached C.
  Each is refused as Go refuses it.
- **A slice of what a pointer to an array points at is asked where that array
  lives**: `h := H{p: &a}; return h.p[1:]` of a local array a built, and on a
  P2-EDGE the slice read the dead frame -- `104 836` where Go prints `5 6` -- and
  so did `(*h.p)[1:]`, `(**ppa)[1:]`, `(*ps[0])[1:]`, `w.h.p[1:]`, `pick(&h)[1:]`
  and a reslice of each, stored in a package variable, passed to a callee keeping
  it or sent, and a callee returning `(*h.p)[1:]` of its parameter. Each is
  refused as a view of a local, as `return a[1:]` is. And `(*ppa)[1:]` of a `ppa
  := &pa` whose pa points at a package array, refused as a view of pa, is taken.
- **A reslice of a view is asked what the view is of**: `var a [3]int16; gs =
  a[:][1:]`, `gs = a[1:][1:]` and `gs = h.s.g[:][1:]` of a local kept a view of it
  in a package variable, in every release, where `s := a[:]; gs = s[1:]` was
  refused. Each is refused as that is.
- **An address through a dereference in parentheses points where Go's does**:
  `&(*h.p)[1]`, `&(**ppa)[0]` and `&(**pps).f` were "cannot use ... (a value) as
  *int16" wherever the checker asked -- a typed declaration, an assignment to a
  pointer, a return -- and where it did not, into a field, an element or a
  declared variable, the lifetime rules asked nothing: `ghp.p = &(*pa)[1]` of a
  local array kept a dead frame's address, `-32768` for `5` on a P2-EDGE. Each is
  asked of what the pointer points at, refused where that is a local and taken
  where it is not; a callee's `return &h.p[1]` and `return &(**pp)[1]` hand back
  what its parameter points at, so `addrF(&h)` over a package array is taken.
- **A value of a predeclared type is told from a defined type over it wherever
  the walk types it**: `var y T = -*p16` for a `type T int16`, `takeT(<-*pc16)`,
  `var y int16 = -**ppt` of a T, `var z T = arr[0]` of a `type A [3]int16`, `var
  z T = (*pa)[0]` and `2 * arr[0]` were taken, and so was a variable declared from
  any of them, `z := arr[0] + 1; var w T = z`, where Go wants a conversion.
- **A range over a channel that is no name, and a select's receive from one, give
  the variable the channel's element**: `for y := range *pch` of a chan int16 typed
  y as an int, so `y = 70000` built and printed 4464 on a P2-EDGE where Go refuses
  it, and an
  index of a received `*[3]int16` was refused; `range h.c`, `range get()` and
  `case y := <-*pca:` gave y no type, and `case y := <-ca:` none its index had, so
  `var z int8 = y[1]` of an int16 element was taken.
- **An address over a run of prefix operators is an address**: `(*int8)(&**pp16)`
  read an int16 as an int8, `for ...; &*p8 = 2 {` was taken, and so was `range
  &*p16`. Each is refused as Go refuses it.
- **`^` takes an integer**: `^f` of a float32 or a float64 variable built, and on
  a P2-EDGE `println(^f, ^g)` of 2.5 and 1 printed `-3 -2`, where Go refuses it.
- **A pointer to a pointer to a variable written without a type is typed**: `f :=
  7; pf := &f; ppf := &pf; **ppf = 1.5` built, and printed 1 on a P2-EDGE where Go
  refuses the store, and `var s string = **ppf` went to the C compiler -- for `f :=
  2.5`, `s := "x"`, `f := int8(7)`, `c := C(5)` and `fn := two` alike. Each such
  use is asked what it is asked of a variable with its type written.
- **A method storing its receiver's address into the receiver keeps the local it
  is called on as holding a pointer into itself**: for an `Init` threading a free
  list through a pool, `w.free = &w.pool[0]`, a local `var w W; w.Init()` was
  taken to hold nothing of its own, so `g = w.free`, `return w.alloc()` and `g =
  w.first()` handed a dead frame's address out, in silence -- also through a
  method calling Init on its receiver, a function calling it on its parameter and
  a method handing its receiver to one. Each is refused now, as the same store
  written in the function was. Go moves such a local to the heap; a pointer read
  out of it and dropped in the frame is taken, and a package-level pool, the
  usual place for one, is as before.
- **A callee storing its parameter through stars over a parenthesised chain keeps
  it where it outlives every frame**: `func put(t *T, v *int) { *(t.pp) = v }`,
  and `**(&t.pp) = v` and `*((t.pp)) = v` the same, was summarised as storing
  nothing, so `put(&gt, &x)` for a local x kept x's address in the package
  variable gt.pp points at -- in v0.58.0, which made the form compile. Each is
  refused now as `*t.pp = v` is.
- **A store through a pointer to an element or a field is asked what it stores**:
  `p := &a[1]; *p = 300` of an int8 element built, and printed 44 on a P2-EDGE
  where Go refuses it, and `*p = "x"`, `u := &t.n; *u = 500` and `q := &b[0].n`
  alike went through, where `p := &x` and `var p *int8 = &a[1]` were refused.
- **A typed float constant converted to an integer is the value Go gives it**:
  `const B float64 = 0.1; const K = int(B*3*10)` built, and printed 3 on a P2-EDGE
  built by v0.58.0, where Go refuses it -- B*3 is 0.30000000000000004 to Go and ten
  of it 3.0000000000000004, no integer. The checker rounds a typed float to its
  type where it is declared, converted and computed, as Go does.

### Language

- **`%#U` writes the character after the number** where it prints, "U+00E9 'é'",
  as fmt does, under a width, '-' and a precision; it was refused.
- **Arrays are swapped through pointers in a multiple assignment**: `*x, *y = *y,
  *x` for two pointers to arrays, the row swap of a pivoting elimination, was "a
  dereferenced array target is not supported yet", where `*x = *y` built.
- **The math package is the whole of Go's**: Sinh, Cosh, Tanh, Asinh, Acosh,
  Atanh, Cbrt, Hypot, Dim, Max, Min, Remainder, Nextafter, Nextafter32, Expm1,
  Log1p, Logb, Ilogb, Pow10, Sincos, Erf, Erfc, Erfinv, Erfcinv, Gamma, Lgamma,
  J0, J1, Jn, Y0, Y1, Yn and FMA, beside the functions it had, each Go's own pure
  Go source and every value Go's on a P2-EDGE. A program carries the functions it
  calls and their tables, and no other, and the compiler emits only those: a
  program calling math.Sqrt takes it 0.19 seconds, most of them the check of the
  package, where it took 0.24 before.

### Toolchain

- **`_examples/vacuum`**: a vacuum system's PLC, after the Spin2 one Rayman
  posted on the Parallax forum -- a scan loop driving pumps and valves and a front
  panel on I2C expanders, a Modbus RTU server and the gauges' serial lines on cogs
  of their own, interlocks, a safe state, an LCD status screen -- its hardware
  modelled, so it imports nothing and is held to Go's output on the host and the
  board. **`_examples/spin2drivers`** calls the two Spin2 drivers that PLC runs
  on, jm_i2c and isp_octoport_serial, unchanged, from packages of bodyless
  functions.
- **A function passing many slices or strings to calls fits a cog**: the backend
  kept every value of several words a function held in registers -- a slice
  passed as an argument, a string, a 64-bit value -- in registers of its own to
  the end of the function, so a Go-shaped main of a few dozen `f(buf[i:])` calls
  ran out of the cog's 480 and had to be split ("fit 480 failed"). A fix of the
  backend's own (spin2cpp's SplitLocalStructs, carried in internal/outasm.c.diff)
  gives such a value one register a word, which the optimizer reuses as it
  reuses an int's: a probe's main took 117 registers and takes 9, and a program
  built before is smaller, 2.4 KB of p2-11's 390. A program that would outgrow
  Hub RAM with the functions ogo marks for inlining is built without the marks,
  as one that would outgrow the cog was.
- **[DIFFERENCES.md](DIFFERENCES.md) says a deadlock is not reported**: with no
  scheduler behind the cogs, a program whose goroutines all wait waits for ever,
  where Go ends it with "all goroutines are asleep". Its example is a test, run on
  the host for three seconds and on the board.
- **A program carries the data the code it runs names**: a function of a
  package the compiler carries as source -- math, testing, errors, strings,
  bytes -- that the program never calls is not written, and neither is a table
  or a constant only such functions read. The backend dropped those functions but
  kept their data: a program calling math.Sqrt carried 800 bytes of math's tables
  and constants, a test program up to 644 bytes of the testing package's. Of the
  run cases, the 23 that import such a package are smaller and every other one is
  the binary it was; so are obeam's VMs, by 692 bytes.

### Fixed

- **A slice declared in an inner block may hold a view of an outer one's
  storage, and be given to a slice outside**: `next := rest[1:]; rest = next` in a
  loop's body, `tok, after, _ := bytes.Cut(rest, sep); rest = after`, and
  `{ s := buf[:n]; tail = s }` over a function's array were refused as "a slice
  backed by local next ... does not outlive the block", the rule asking the
  slice's own block where its storage's belonged. A view of the inner block's own
  storage is refused as before. And the refusal of a method value whose receiver a
  local reaches, `in := c.pins.Input`, no longer advises a function literal, which
  would capture the local: it says to call the method.
- **`%q` escapes a rune that does not print, as Go does**: a valid UTF-8
  sequence was written as it stood whatever its rune, so `%q` of a C1 control, a
  no-break space, a soft hyphen, a line separator or an unassigned rune wrote its
  bytes where Go writes `\u0085`, `\u00a0`, `\u00ad`, `\u2028` or `\u0378` --
  as a string, a byte slice and a rune, under every flag but '#'. specs.go said so;
  the table of what prints that it called too big for the target is 1,750 bytes,
  carried by a program that quotes.
- **A typed float constant is rounded at each step of its type**, as Go rounds
  one: `const F float32 = 0.1`, `F*3*11` printed 3.3 on a P2-EDGE built by v0.58.0
  where Go prints 3.3000002, and `const G = F*3*11` and `var g float32 = F*3*17`
  the same -- the expression was computed exactly and rounded once at the end.
- **A chain of calls that rebinds the same names compiles**: `p1, p2 = g(p1, z2)`
  and the like, a 128-bit arithmetic routine's shape, took the compiler 1.3
  seconds for six statements and ran it out of memory at eight, in every release;
  each now takes milliseconds. The lifetime analysis followed every argument
  through every call its names had held, and now leaves a number or a bool, which
  can hold no reference, alone.

- **A struct or an array holding float64s is compared with `==` and `!=`**, and
  switched on: NaN unequal to itself, the two zeros equal, as Go compares them.
  Since a float64 is two words, `C{x, 1} == C{y, 1}` for a `struct{ re, im
  float64 }` was refused by the C compiler of both the host and the target.

- **A float32 prints in Go's shortest form near its upper neighbour**: 202 of
  1,992,125 float32s printed a digit short under print, println, %v and %g --
  2.4154078e+09 for Go's 2.4154079e+09 -- the shortest-form walk lacking Go's
  upperdelta, which allows rounding up only once the digits have parted from the
  upper bound's. In every release.

- **A table of elements wider than a long, indexed by variables**: `c :=
  grid[y][x]` of a `[3][4]Cell` of two int32 fields read garbage on a P2-EDGE and
  `grid[y][x] = c` stored nothing, in every release, and so did a two-dimensional
  table of strings, interface values or slices. The target's compiler reads and
  writes such an element wrong when a row index holds a call, and a checked build's
  bound check is one (doc/wide-row-call-index.c). The rows of an int64 table were
  written through their first element's address since v0.49.0; those of every
  element of more than four bytes are now.
- **An interface value in a buffered channel**: `make(chan I, 3)`, and a channel of a
  struct or an array holding an interface, kept every value in one slot, so every
  receive gave the last value sent. The compiler took an interface for a type of no
  bytes, in every release since buffered channels came in v0.54.0.
- **An interface read through an index that calls is read once**: `ga[at(1)] == x`,
  `x != ga[at(1)]`, `case ga[at(1)]:` and `ga[at(1)].m()` wrote the element once for
  each of its two words and called at(1) twice, on the host and on a P2-EDGE, in
  v0.58.0 too.
- **Two indexes that call run in the order written**: `gq[at(1)][at(2)]` left their
  order to C, and the target's compiler called at(2) first wherever the element was
  wider than a long. The earlier index is bound first now, and a list assignment
  binds its targets' indexes in order whenever two of them call.
- **A target's index operands run before the value stored**: `ghp.ps[at(1)] =
  ga[at(4)]`, `(*h.pa)[at(1)] = f()` and `pt(1).ps[at(2)] = f()`, a target reached
  through a chain or a dereference, ran the value first on the host -- one C
  assignment, its order the C compiler's -- and `ghp.ps[at(1)], y = two()` ran two()
  before at(1), in every release. A target of one index on a variable was bound so
  already.
- **A string or a slice read through an index that calls, then indexed or sliced**:
  `gsl(1)[at(2)][1]`, `gss(1)[at(2)][1:]` and `pa(1)[at(2)][1]` called at(2) twice
  or three times, on the host too, in v0.58.0 too.
- **An array argument beside one that calls**: `f(at(3), gs[at(1)])` for a slice of
  arrays bound the array with an initializer C has none of, which gcc refused and
  the target's compiler built, the callee reading garbage; `f(at(3), ga[at(1)])` of
  an array of arrays and `f(at(3), pt(1).v)` called at(1) or pt(1) first. An array
  received into a list's declaration, `x, n := <-rc, at(3)`, or a loop header's,
  `for y := <-rc; ; {}`, printed garbage on the board, in v0.58.0 too. `defer
  take(ga[at(1)])` of an array of arrays declared its capture `= 0`, which gcc
  refused. `for z := mk(); ; {}` of a call returning an array, "cannot infer the type
  of a for-loop init variable" before, builds.
- **A call in an index with steps after it runs once**: `*s[idx()].ps[2] = 9` and
  `*a[idx()].ps[0] += 4` ran idx() twice, on the host too, the slice's text
  written for its .ptr and again for its .len; a read, `v := *s[idx()].ps[1]`,
  `len(s[idx()].ps)`, `vs[idx()].xs[2]`, bound a slice header of three words from
  text holding the call, which the target's compiler copies a word at a time, so
  idx() ran three times on a P2-EDGE; and an increment, `s[idx()].xs[one()]++`,
  ran it twice. In v0.58.0 too. The pointer such an index yields, or the address of
  the struct element, is bound first, one word.
- **A chain in parentheses names the storage it reads**: `f := &(h.s).n; *f = 40`
  took the address of a field of a copy of h.s and left h as it was, as did
  `&(arr[1]).n` and `&(gh.s).n` -- in v0.58.0 too, where `var f *int = &(h.s).n`
  was refused as a value instead -- and `(h.s).g[:]`, `(h.s).n` and `&(gss[1]).g[1]`
  of a struct holding an array were "not supported yet" or "cannot slice
  unaddressable value". Each is the chain written without the parentheses now, its
  address and its views refused where they keep a local, as those are.
- **The address of a field through a dereference in parentheses is the field's**:
  `f := &(*h.ps).f`, `&(**pps).f` and `&(*get()).f` took the address of a field of
  a copy of the struct, so `*f = 40` left the struct as it was -- `4 0` where Go
  prints `40 7`, on a P2-EDGE, in v0.58.0 too -- and `(**pps).g[:]` of an array
  field was "cannot slice unaddressable value". An index that writes the struct,
  `(*get()).g[bump()]`, read the copy taken before it.
- **An array a pointer points at, read or sliced through parentheses**:
  `(*h.p)[1]`, `(*get())[2]` and `(**ppa)[0]` built to C the target's compiler
  took and read garbage from -- `-2558 -25744 1` for `2 3 1` on a P2-EDGE -- and
  `(*h.p)[1:]` sliced a copy, so a store through the slice never reached the
  array; and an array received, `(<-cv)[1]`, built the same copy. In v0.58.0 too.
- **A range over an array reached through a run of prefix operators, `range
  **ppa`, `range *<-ch`, or received, `range <-cv`**, was refused as "ranging an
  integer yields only the index".
- **A receive inside a run of prefix operators is typed**: `x := ^<-*pc8` and `x :=
  *<-*pcp` were "cannot infer a type for the declaration of x".
- **The address of a field or an element that is a pointer is a pointer to a
  pointer**: `pp := &w.head`, `pp := &slots[i]` and `var pp = &l.head` -- the
  cursor of the list idiom `for pp := &l.head; *pp != nil; pp = &(*pp).next` --
  typed `*pp` as the struct two steps away, and `*pp != nil` was refused as "nil
  is no value of struct" -- of another package's too, `pp := &lib.L.Head`. And
  `pp := &hd` for a pointer variable hd gave its
  method calls nothing to be asked of: `(*pp).m(1)` of a method nobody declared
  and `(*pp).get("a")` of an int parameter went to the C compiler. Found by a
  domain program of a timer wheel and an LRU cache over static node pools.
- **A store through a parenthesised chain compiles**: `(t.p) = v`, `(t.np).q = 7`,
  `(t.xs[0]) += 10` and `(arr[1]).q = 11`, as a list's target, `y, (t.np).q = 2,
  21`, and in a select's receive clause, `case (t.n).q = <-ch:`, were "only
  assignment to a simple variable" or "unsupported target", where Go reads the
  parentheses as nothing.
- **A narrow value negated or complemented through a pointer is a value of its
  type**: on a P2-EDGE `-*p8` for an int8 of -128 printed 128 where Go has -128,
  and `-*pu8` and `^*pu8` of a uint8 5 printed 4294967291 and 4294967290 where Go
  has 251 and 250; on the host `int(-*p8)` and `-*p8 == i8` were wrong too. A run
  of prefix operators, `-*p`, `!*pb`, `- -*p`, is lowered an operator at a time,
  each as one over a variable is.
- **Every pointer a dereference goes through takes the nil check**: a star after
  another prefix operator, `!*pb`, `-*p`, `^*p`, and every level of `**pp` and
  `***ppp`, read through a nil pointer in a checked build read address zero, the
  target's boot area, where Go panics; `**pp = v`, `**pp += 1`, `**h.pp = v` and
  `y, **pp = 1, v` checked only the outer pointer, and wrote there. Each panics
  "nil pointer dereference" now.
- **A list assignment through a pointer no variable holds compiles**: `*(t.p), y =
  9, 10`, `(*h.pp).n, y = 5, 6`, `y, *(t).p = 1, 2` and `**(pr).q, y = 33, 2`, in
  a value list, a call's results, a comma-ok, and a select's receive clause, `case
  (*h.pp).n = <-ch:`, were "only assignment to a simple variable", "unsupported
  target in a multiple assignment" or "unsupported target in a receive clause",
  where the single target compiled. Each pointer is read before the first store,
  as Go reads it: `(*h.pp).n, h.pp = 5, &m` writes what h.pp pointed at.

## v0.58.0

### Behaviour changes

- **A slice of the array a pointer parameter points at is that parameter's
  storage**: `func view(r *R) []byte { return r.buf[:] }` called as `gs =
  view(&r)` for a local r kept a slice of r's array in a package variable after
  run returned, a later read finding other bytes; so did the method form,
  `r.bytes()`, one promoted from an embedded struct, `(*r).buf[:]`, an `append`
  into `r.buf[:0]`, a relay through another call, and a callee storing such a
  view in a package variable or sending it to another cog. Each is refused now,
  as `&r.buf[0]` was. A slice of a slice FIELD, `r.xs[1:]`, views what the field
  holds, as before.
- **A method called through a dereference is asked what it keeps of the pointer it
  is called on**: `gp = (*h).self()`, for a method handing back its receiver, kept
  a local's address in a package variable where `gp = h.self()` was refused;
  `(*q).Keep()` for a `q *Keeper`, an interface holding a local's address, let the
  method keep it, in the function or in a callee handed q; and a callee calling a
  method on a pointer it loaded out of its parameter, `p := *hh; p.keep()`, was
  taken to keep nothing of what the caller handed it. Each is refused now as its
  plain spelling is.
- **A field promoted through an embedded pointer is stored through that pointer,
  and a promoted method is called on the member it is promoted from**: for a `type
  P struct{ *T }`, `pp := P{T: &g}; pp.p = &x` put a local's address in g, as did
  `func put(h *P, v *int) { h.p = v }` called with a local's address, `&pp.p` passed
  to a function storing through it, and a method promoted through any embedded
  field, `h.set(v)` for a `type E struct{ T }` -- which the lifetime rules did not
  follow at all, so `put(&ge, &x)` kept x's address in the package variable ge.
  Each is refused now as its explicit spelling, `pp.T.p = &x` or `h.T.set(v)`, was;
  a field or a method promoted through an embedded value is the storage of what it
  is part of, as before.
- **A callee storing its parameter past what it was handed keeps it where it
  outlives every frame**: `func put(h *U, v *int) { h.q.p = v }` stores v through
  h.q, a pointer loaded out of the caller's storage, and `put(&lu, &x)` was taken for
  a local lu as a store into lu -- where lu.q pointed into a package variable, which
  kept x's address after the frame ended, a later read finding other bytes. Every
  shape of it now refuses a local's address passed for v, as Go moves such a local
  to the heap: `(*hh).p = v` for a `**T`, `p := *hh; p.p = v`, a field of a parameter
  passed by value or of the receiver, a slice field's element and `copy` into one, a
  local holding a call's result, and a method or a function storing through what it
  is handed, called on `p := *hh`, `u.q`, `*hh` or `get()`. So does a store through
  a local bound any other way: an element a range clause reads, `for _, h := range
  hs { h.p = v }`, a for clause's variable, one of a call's several results, `h, n
  := u.two()`, an assertion's into a deeper chain, a value received, a type
  switch's name, a literal's field, `w := W{q: u.q}; w.q.p = v`, a method's or a
  function value's result -- and a store whose target the compiler cannot type,
  which may go through any pointer. A store into what the parameter itself points
  at, `h.p = v`, is decided at the call site as before, and a store of what holds
  no reference, as a Swap's of its elements, keeps nothing.
- **A slot `--gostack` asks for is refused when it is smaller than what a goroutine
  needs at the least**, by the chains of direct calls the backend's listing shows:
  such a goroutine ran past its slot into what follows, in silence. `--gostack 400`
  for a goroutine holding a 4000-byte array built, and a goroutine needing more
  than the 8192 longs of the largest slot, which the build refuses, built with
  `--gostack 8192`. The error says what it needs: "the goroutine started at
  main.ogo:20, work, needs a stack of at least 1050 longs by the backend's listing,
  more than the 400 --gostack gives it". What a call through a register reaches is
  no chain the floor counts, so a frame behind one is still the size's to cover.
- **A goroutine recursing through an interface is refused unless `--gostack` sizes
  the stacks**, as one recursing through direct calls has been since v0.51.0: the
  build sized a cycle through an interface call for one pass, so an expression tree
  evaluated on a goroutine through `Expr.Eval`, `a.l.Eval() + a.r.Eval()`, was
  given 176 longs, and 200 deep it printed nothing at all on a P2-EDGE; in the 256
  longs v0.57.0 gave every slot, 20 deep printed its answer and 60 deep nothing.
  The error names the method. A recursion a function reaches by its own calls
  inside a cycle no run makes is one now, so `main`'s stack, reaching one through a
  test runner, is reported as what it needs at the least.
- **A goroutine recursing through a call of a function value is refused unless
  `--gostack` sizes the stacks, and `main` recursing through one is checked**, as
  one through a direct or an interface call is: such a call was taken to reach
  every function whose address the program takes, which closes cycles no run makes
  -- obeam's BIF and instruction-handler tables, of one signature, each reached the
  other's functions -- so a cycle through one was sized for one pass, and on a
  P2-EDGE `main` recursing through a callback printed its first line and then
  nothing. A call through a value now reaches what the value's type may hold: the
  functions the program made values of that type, or every function of its
  signature the program uses as a value where the program has a value of the type
  written out, `func(int) int`, or converts one defined type of it to another. A
  stack's size is read the same way (Toolchain, below).
- **A recursion that runs out of stack panics before it writes past the end**:
  `main` recursing too deep ran on past the top of Hub RAM, a P2-EDGE printing
  nothing more, and a goroutine recursing in a slot `--gostack` sized ran over what
  followed its slot, the fence saying so only if it ended. The build puts a check at
  the entry of each function on a recursion where it may run -- three instructions
  on `main`'s cog, about ten on a goroutine's -- which panics `goroutine stack
  overflow` with what the panic needs, about 600 bytes, still free: a recursion has
  that much less of its stack than before, and one that just fitted may panic now.
  `ogo build --report` names the functions checked, and says what `main`'s stack
  needs up to them.
- **The names a local `var` declares from one value of several are typed**: `var
  sum, diff = sums(10, 3)`, `var v, ok = <-ch` and `var q, ok = x.(*P)` gave their
  names no type, so `var s string = sum` went to the C compiler and `q.y` was the
  emitter's error; `:=` and a package-level `var` had typed them all along. And a
  call through a value of another package's function type has its arguments
  checked, `c(x)` for an `int` x where the type wants a `lib.Celsius`.
- **Two defined types are two types in every position**: two function types
  defined over one signature, `type handler func(int) int` and `type bif func(int)
  int`, were one type to every rule but a range's assignment -- the signatures were
  all that was compared -- and a `handler` went wherever a `bif` was wanted: a
  declaration, an assignment, an argument, a return, a send, an element, a field.
  And four positions asked no type's identity at all: a package-level `var` of a
  written type, an element `append`ed, results forwarded whole, `take(two())`, and
  a name a `:=` list assigns, `b, x := a, 2`. A struct of another type went in
  there, of any layout, so did a function of another signature, and in the last a
  string where an `int` was wanted.
- **Another package's names in a function literal are checked as in a function's
  body**: a literal's scope reaches the file's, where the imports are, and the
  rules that take a name the scope does not find for a qualifier found the import
  itself. So `strings.ToUpper(s)`, which OctoGo's `strings` does not have, went to
  the C compiler as a call of nothing, and a call of the wrong count or types, of an
  unexported function or of a constant, and a store of the wrong type into another
  package's variable, were all taken in a literal.
- **A state function that keeps what it is handed is refused through a value of
  its type**, as any other function is: for a type naming itself, `type State
  func(*M) State`, a call through a package variable, a table, a field or a state's
  result was judged by none of the type's functions, so `cur(&m)` for a local m was
  taken where the state stores its parameter in a package variable -- a pointer
  into a frame that had returned. The same program over a type that does not name
  itself was refused.
- **The elements of a literal of a struct type written out are checked**: in
  `[...]struct{ name string; h H }{{"a", f}, ...}`, the table a loop ranges over,
  each element was asked nothing -- a value of any type went into a field, and a
  function literal there was a body no rule read, so a call of an `int`, a `return`
  without its value, an unused variable and a constant's overflow went to the C
  compiler.

### Toolchain

- **`ogo test` ends a failing run with a plain `FAIL`, as `go test` does**, where it
  printed how many of the tests and benchmarks had failed, `FAIL 1 of 3`; and a
  run that names its packages, `ogo test .` or `ogo test ./...`, ends in go test's
  last `FAIL` when one failed. A package that does not build is go test's `FAIL
  <import path> [build failed]` when it is the only one too, where its error alone
  was printed; `-c` with one package still fails with the error alone.
- **`ogo build --report` says what a binary takes of the P2**: Hub RAM by its parts
  (the cog runtime, code, string literals, the program's data, each Spin2 object's
  DAT, the library's) and what `main`'s stack needs beside them; each goroutine's
  slot, what its goroutine needs and the `go` statement it is for; the hardware
  locks; the program's data by package variable, each with what its value is made
  of -- a slice's backing, a channel's cell, buffer and lock, what `&T{}` and
  `errors.New` made -- and its largest functions by their Go names. The sizes are
  the backend's own: the layout read off a listing of the binary's addresses, the
  data measured by building the program again with a table of each object's size.

- **A go statement that runs once has a stack of its own, sized for its
  goroutine**: the goroutine pool had seven slots, one for each cog but main's,
  each the size the deepest goroutine needs, 256 longs at least. Where every go
  statement of a program runs at most once in its run -- in no loop and no function
  literal, in `main`, an `init` or a function the program calls once from such a
  place, which is how drivers are started -- each has a slot of its own and there
  are no others, its stack what the backend's listing says its goroutine needs. A
  program with a go statement that may run again keeps the seven slots, now each
  what the deepest goroutine needs with no least size. p2-11, four goroutines started
  once, kept 14 KB of stacks and keeps 4 KB; a goroutine that sends on a channel
  needs 160 longs, most of it the panic path's formatting. obeam, whose seven
  schedulers start in a loop, builds to the same bytes as before.

- **A goroutine calling through a function value has the stack what the value's
  type may hold needs**, as one calling through an interface has what its table's
  slot holds: such a call was taken to reach every function the program takes the
  address of. A goroutine running a console's command table beside the errors
  package's wrapping, whose Error calls `e.Err.Error()` and so recurses through the
  interface, was refused unless `--gostack` sized the slots -- in the name of an
  Error method it never calls -- and a goroutine calling small handlers was given
  what the program's deepest taken function needs. Of 717 programs starting
  goroutines none has a larger slot and 80 have smaller ones, a worker cog 160
  longs where it had 304. obeam's seven schedulers, calling the BIFs and the
  instruction handlers through tables, take 704 longs a slot where they took 800,
  2.6 KB of Hub RAM, and 528 where 592 in the unchecked VM; p2-11, which calls
  through no function value, builds to the same bytes. A pointer to one function
  type read as a pointer to another, `*(*Op)(unsafe.Pointer(&h))` or `(*Op)(&h)`,
  gives each type every function of its signature.

- **A goroutine's stack refused by `ogo build` or `ogo test` is named as the program
  names it**: "a goroutine recurses through (*sorts.reverse).Less" and "goroutine
  (*W).work needs a stack of ..." where the C's `sorts_reverse_Less` and `W_work`
  stood, and a function literal by where it stands, "the function literal at
  main.ogo:12". Every build now records its functions' names, as `--report` did,
  which leaves the binary as it was.

### Fixed

- **A list assignment through a pointer stores the value its pointee's type
  gives**: `*pu, k = 1<<40, 2` for a `pu *uint64` stored 0 -- on a P2-EDGE as on
  the host -- the constant bound to an `int`, since the list form gave a starred
  target no type; and `*pp, k = nil, 1` was "cannot infer the type of a value in a
  multiple assignment". A list through a star over a chain, `*r.ctl, *r.cnt, k =
  0xffffffff, 1<<40, 1`, compiles, each place fixed before the first store as Go
  fixes it -- `*t.p, t.p = 4, &b` writes what t.p pointed at -- where it was "this
  assignment form is not supported here"; and so does a store through a star over
  parentheses with nothing after them, `*(t.p) = v` and `*(p) = v`, which was "only
  assignment to a simple variable".
- **A method value taken through a dereference is refused in the checker's words**:
  `f := (*hh).get`, `(**hh).get`, `(*h).get` and `take((*gp).get)` were "cannot
  infer a type" or "cannot read *hh through this suffix" from the emitter. Go
  evaluates the dereference when the value is taken and saves what it reads, which
  a method value bound when the program is built cannot, as for `h.get`; a
  function literal calling `(*hh).get` is the way round.
- **A slice of an array reached through a pointer is a view of what the pointer
  holds**: for a `type UE struct{ *R }`, `ue := UE{R: &g}; gs = ue.buf[:]` was
  refused as a view of local ue, and so were `v.p.buf[:]` for a field `p *R` and
  `func view(u UE) []byte { return u.buf[:] }` -- Go takes all three, the array
  being in g. Where the pointer holds a local's address, the store is refused
  naming that local.
- **What a pointer to a pointer points at is a pointer**: `p := *hh` for an `hh
  **Node` declared with its type, a parameter or a variable, or read out of a field
  or an element, was typed a `Node`, so a list walked through its cursor, `for p :=
  *hh; p != nil; p = p.next`, was refused as "cannot use p.next (an address) as
  Node value in assignment".
- **A method called through a pointer to a pointer compiles**: `(*hh).set(v)` for an
  `hh **T` was "unknown package hh", `(**hh).set(v)` "cannot call pointer method set
  on T", and `defer (*hh).set(v)` and `go (*hh).set(v)` were refused too. The call is
  on the pointer hh points at, as in Go, and is asked what that pointer holds: called
  on a local's address, a method keeping its receiver, or storing a local's address
  in it, is refused.
- **The address of a field promoted through an embedded pointer is what that pointer
  holds**: for a `type P struct{ *T }`, `pp := P{T: &g}; gn = &pp.n` and `func
  addr(pp P) *int { return &pp.n }` were "the address of local variable pp", which
  Go takes -- the address is in what pp.T points at. Where that is a local, the
  store is refused for it, "holds a pointer into local t".
- **A store through stars over a parenthesised head compiles**, `*(*q).p = 6`,
  `*(t).p += 2`, `**(get()).in.pp = v`, as `*q.p = 6` did: it was "only assignment to
  a simple variable". So does a read through a parenthesised call's result whose
  struct holds an array, `(getv()).n`, as `getv().n` did: it was "this form is not
  supported yet". A callee storing its parameter through such a target is summarised
  as storing it, so a caller passing a local's address is refused as for `*h.pp = v`.
  `ogo fmt` drops a doubled pair after the stars as gofmt does, `*((p)) = 5` to
  `*(p) = 5`.
- **A defined array type is called by its name** in the messages and in `ogo build
  --report`, as Go calls it: a method of `type Nat [8]uint32` was `(*mp.[8]uint32).Add`
  in the report, a variable of it `[8]uint32`, and `a == b` of a `type Row [3][]int`
  "invalid operation: [3][]int cannot be compared". A refused comparison names its
  operands too, in Go's words: "invalid operation: a == b (Row cannot be compared)".
- **A store through two dereferences compiles, `(**q).b = 7`**, and so does a read
  through one of a struct holding an array, `x := (**q).b` and `(*get()).arr[1]`:
  the first was "only assignment to a simple variable", the second "this form is not
  supported yet".
- **A value of a type that resolves to nothing earns Go's one error**, "undefined:
  lib.Nope", where a second said the value's type implemented no interface it was
  put in, naming as missing whichever method a map handed out first -- one method
  in one run and another in the next.
- **A conversion to a pointer type of any shape a type in parentheses has
  compiles**: `(**int)(unsafe.Pointer(&p))`, `(**T)(&pt)`, `(***int)(p)`, `(*chan
  int)(p)`, `(*error)(p)`, `(*unsafe.Pointer)(p)` and `(*interface{ M() })(p)` were
  refused -- "cannot use type int as a value", or a declaration nothing could type
  -- where Go takes them; only `*T`, `*lib.T`, `*int` and `*[N]T` were read. One of
  a pointer to another base type is refused in Go's words, "cannot convert &q
  (value of type **int32) to type **int". A pointer to a struct or a function type
  written out, `(*struct{ x int })(p)`, still does not parse.
- **A method called on what a pointer to an interface points at is the
  interface's**: `(*p).Area()` for a `p *S` -- through a name, a call's result, a
  field, two pointers, deferred or started on a cog -- went to the C compiler as a
  call of `S_Area`, which nothing defines, and the build failed with ogo's "please
  report it". And `p.Area()`, which Go refuses, failed the same way; it is refused as
  Go refuses it, "p.Area undefined (type *S is pointer to interface, not
  interface)".
- **A constant argument of a uint64 past the int64 range is passed as Go has it**:
  `f(M / 3)` for a `const M uint64 = math.MaxUint64` passed 0 and `f(M % 7)` the
  largest uint64, on the host and on a P2, through a function, a method and a
  function value alike: the constant was divided as the negative number its bits
  are in an int64. A variadic argument, a variable's initializer and every operand
  of an expression were right.
- **A uint64 remainder by the largest uint64 is no longer 0**: `x % M` for a `const
  M uint64 = math.MaxUint64` -- `math.MaxUint64` itself, an untyped `1<<64 - 1`,
  any spelling through a name, and `x %= M` -- was 0 where Go has x, on the host
  and on a P2: the emitter wrote it as the multiplication by zero that a remainder
  by -1 is, the constant's bits being -1's in an int64. The literal and
  `^uint64(0)` were right. Found by the fuzzer's board sweep.
- **A shift by a count of a typed constant is taken at any size, as Go takes it**:
  `x >> M` for a `const M uint64 = math.MaxUint64`, or a count of type uint64 of
  `1 << 40`, was refused as an untyped constant overflowing a uint, which Go asks
  only of an untyped count. It is 0, and -1 for a negative value shifted right. A
  negative typed count is refused in Go's words, "negative shift count K (constant
  -1 of type int)".
- **A load is no longer lost to the Go runtime's signals**: `ogo run`, `ogo test`
  and `modernc.org/ogo/loadp2` load through the transpiled loader in a Go
  process, whose threads the Go runtime preempts with signals, and a signal cutting
  a write to the port short ended the load in "Error writing port", one
  interrupting the wait for the P2's answer in a timeout -- obeam, loading through
  the package on macOS, lost 8 loads of 10 so. The loader (modernc.org/loadp2
  v0.3.2) now writes what is left and waits out what is left of its timeout. On a
  P2-EDGE, with SIGURG sent to every thread every 100 µs, 20 loads of 20 succeeded
  where 5 of 5 had failed, and the board tests retried 2 loads where their last
  fourteen runs had retried 5 to 26.
- **A goroutine that prints while `main` prints what it waits for runs**: `go
  work(5); println(<-out)`, with `work` printing a number before it sends, printed
  nothing at all on a P2-EDGE, where Go prints both, and a goroutine's panic while
  `main` waited in such a print never said so. The target's compiler writes a
  `printf` of a constant format as its own print calls under its I/O lock and
  evaluates the arguments inside the lock, so `main` held the lock while it waited
  and the goroutine waited for the lock. A print's argument that has an effect -- a
  receive, a call -- is evaluated before the print now, one argument as several
  were. Only a goroutine printing strings alone, which goes out a byte at a time
  without the lock, had been spared.
- **A function value declared from a call's several results can be called**: `h,
  n := lookup()` for a `func lookup() (Handler, int)` of a defined function type
  was "cannot call non-function h" -- in a statement, an `if`, `switch` or `for`
  header, a package-level `var` and from a method's results -- where `var h, n =
  lookup()` was taken. And a call through a value of another package's function
  type is checked in that package's terms: `c(lib.Celsius(3))` for a `type Conv
  func(c Celsius) int` of lib's was refused where the calling package has a
  `Celsius` of its own.

## v0.57.0

### Fixed

- **A 64-bit value shifted left by 32 builds wherever it stands**: `ogo build`
  refused `(int64(num) << 32) / int64(den)`, the first line of a Q32.32 division,
  over a warning of the target's C compiler about code that was right, and so it
  refused the shift as the operand of a remainder, a shift by a variable, `min`,
  `max`, a conversion to a float, a print, a send, an append and a division
  assigned. Built past the warning, those programs printed Go's values on a
  P2-EDGE. Found writing fixed-point filters.
- **A shift assigned through a pointer shifts every bit out at the width**: `*p <<=
  n` and `*p >>= n`, and the same through `**pp`, were C's own operators, so on a
  P2-EDGE a count of 32 or more was taken modulo 32 -- a uint16 shifted by 192 kept
  its value -- where Go gives 0, or -1 for a negative value shifted right. A
  division assigned the same way, `*p /= d` of a signed value, took no check of
  its divisor either. Through a variable, a field or an element they were right.
- **A division assigned to an unsigned integer panics on a zero divisor**: `z /= d`
  and `z %= d` of an unsigned z, wherever z stands, gave a value on a P2-EDGE --
  255 for a uint8 -- where Go panics "integer divide by zero". `z / d` was right.
- **A shift by a uint64 count of 2^63 or more shifts every bit out**: a checked
  build panicked "negative shift amount", reading the count as a signed number.
- **An unsigned division by a constant just below 2^32 divides**: `x / 0xffffffff`
  of a uint32, a uint or a uintptr was -x on a P2-EDGE, `x / 0xfffffffe` was x >> 1
  and `x % 0xfffffffe` x & 1 -- each divisor 2^32 - 2^k that the target's C
  compiler reads as the negative power of two its bits make. Such a division is
  written as the comparison it comes to. Found on the board, where the host's
  compiler had it right.

### Toolchain

- **The loader is a package other programs can import**: `modernc.org/ogo/loadp2`,
  until now `internal/loadp2` -- Load, Capture and SubCommand, the transpiled
  loadp2 with the read baud and clock a program built by OctoGo is loaded with.
  Capture runs the calling program again as `loadp2 ...`, which its main hands to
  SubCommand, as ogo's does.
- **A switch on an integer of 32 bits or fewer whose every case is a constant is a
  C switch**, which the target's C compiler dispatches through a table of jumps
  where the cases are dense. A case costs the same wherever it is written, as in Go,
  whose compiler sorts such cases too, and a `fallthrough` no longer writes the next
  clause's body out again. Measured on a P2-EDGE in p2-11's emulator, whose cases
  are ordered by a profile: a case that was deep in a chain is up to 18% faster, one
  written first 2 to 5% slower, and the mean of 51 instruction shapes is unchanged.
  Any other switch is still a chain of compares, a 64-bit tag among them: the
  target's C compiler hangs on a switch on a 64-bit value, and builds without end
  one whose cases are further apart than 2147483647, which it cannot sort, so such
  a switch is a chain too. A program that outgrows
  a cog's registers is built again with its switches chains, and then without its
  functions inlined either, so nothing that built before fails to build: the
  target's compiler gives registers back between a C switch's arms in some
  functions and fewer in others.
- **`ogo smith` writes switches of constant cases on every integer type**: tags of
  8, 16, 32 and 64 bits, signed and unsigned, a defined type's constants, a tag
  shifted, masked or calling, cases near the tag, far from it and at the ends of its
  type, a default anywhere, fallthrough into the next clause and out of a default, a
  break inside a clause, a switch inside one, and a switch in a loop continued and
  broken out of by its label. Its switches had been on an int, every case next to
  the tag and nothing falling through. A compiler that dropped the fallthrough, or
  wrote the default last, fails a quarter to a half of the seeds carrying the part,
  which the rest of the fuzzer passed.
- **`ogo smith` writes what Go defines and C does not**: arithmetic that overflows
  at every integer type, int among them, the most negative value divided by -1 and
  its remainder, shifts by counts of every integer type at the width and past it, a
  uint64's past 2^63 among them, a negative value shifted left, conversions that
  truncate and extend, each assigned through a local, a package variable, an
  element at a constant index and at one a call returns and a pointer, increments
  past the end, and the test a program writes for an overflow, `(x + 1) > x`. Its
  arithmetic had kept to what C defines, so none of this was generated, and the
  first sweeps found the four faults above. A compiler whose shifts ignore the
  width, or whose division forgets the most negative value over -1, fails half the
  seeds carrying the part, which the rest of the fuzzer passed.

## v0.56.2

### Toolchain

- **`ogo smith` reaches a function value through a package variable**, which a
  checked build calls through its nil check, and hands it a single 64-bit argument
  -- a widening conversion and a call's result among the shapes drawn -- and reads
  a 64-bit result of one in operations. The part's function values had been locals
  bound to one function, which are called directly and never met the fault fixed
  below. Built by v0.56.1, seven of seven seeds carrying the new shapes fail on a
  P2-EDGE, each built in silence; with this compiler seeds 1-2000 pass on the host
  and of seeds 1-200 on the board 187 pass and 13 outgrow a cog, none failing.

### Fixed

- **A 64-bit constant beside an argument that does something arrived cut to its
  low word**, in silence, on the board and on the host alike: `take(1<<40,
  side())` printed 1 for Go's 1099511627777, and so did the same through a method,
  an interface and a deferred call. When an argument of a call does something,
  every argument is bound to a variable in order, and a wide constant was bound at
  the type it would default to, an `int`. In every release; found by the fuzzer's
  host oracle.

- **A widening conversion or a call's result handed to a function value as a
  64-bit argument arrived wrong**, on the board and in silence, the host right,
  in v0.56.1 too: `cv(int64(i32))` printed 1623844961 for 9, and `cv(id(3))` and
  `u(uint64(x))` arrived with garbage in their high word. v0.56.1 bound the
  operations and the constants handed to a function value; every 64-bit argument
  there that is not a name is bound now (doc/call-arg-after-expr.c).

- **A function value's 64-bit result reads in an operation**: `w(x) + 1`, `w(x)
  >> 32`, `u(x) % 7` and `pick()(x) + 2` were refused by the target's C compiler,
  "Bad number of parameters in call to _int64_add", and `take(w(x), 3)` warned
  about code that passes the value wrong, so `ogo build` refused it too. Such a
  result is bound to a variable first.

## v0.56.1

### Language

- **`//go:noescape` above a function a Spin2 object implements says its method
  keeps nothing it is handed**, as Go's directive says it of a function its
  assembly implements: a local buffer may go to a checksum or a copy written in
  PASM, `crc8(&buf[0], n)`, which was refused as kept by a driver's cog. The
  compiler takes the directive's word, as gc does; what a goroutine is handed is
  asked as before. Anywhere else the directive is refused in gc's words, "misplaced
  compiler directive", and above a function with a body "can only use
  //go:noescape with external func implementations". With a space, `//
  go:noescape`, it is a comment.

### Behaviour changes

- **A `//go:noescape` that stands where gc refuses one is refused**, in gc's
  words: above a declaration other than a function's, inside a body or after code
  on its line, "misplaced compiler directive", and above a function with a body,
  "can only use //go:noescape with external func implementations". The comment
  had meant nothing before, so a program carrying one out of place, which Go would
  not build, built.

### Toolchain

- **`ogo fmt` writes a doc comment as gofmt does**: its text as go/doc/comment
  writes it -- an indented line set off as code, a list's items -- a directive
  moved to its end behind a `//` line, and a doc comment of nothing but `//` lines
  taken out. Each had been written as it stood. A comment above an `import` is
  left alone, as gofmt leaves it.

- **`ogo fmt` spaces the length of an array type a composite literal or a
  conversion begins with as gofmt does**, `[Rows + 1]string{...}`, where it wrote
  `[Rows+1]` as it writes a subscript: go/printer prints a type's length as an
  expression of its own, wherever the literal stands. Found in p2-11's sources,
  every one of which now lays out as gofmt lays it out.

- **`ogo smith` hands a 64-bit operation on before arguments of other types**:
  three programs in four declare functions taking an int64 or a uint64 and then
  floats, narrow integers, 64-bit values and bools, and a procedure calling them
  with a negation, a negative constant, each binary operator or a shift -- by
  exactly 32 either way among them -- for the first argument, and constants,
  variables and expressions of each type after it: directly, through a function
  value, through an interface's method, as a variadic call, and as a method of a
  64-bit defined type whose receiver is the operation. No generated program had
  passed an operation before an argument of another type, the shape the backend
  misconverted (below). Built by the compiler before that fix, every one of the
  first 24 seeds carrying it is refused or fails on a P2-EDGE; its first board
  sweep with the fix found the function-value member of the same fault (below).
  With this compiler seeds 1-2000 pass on the host (1514 carry it), and of seeds
  1-200 on a P2-EDGE 187 pass and 13 outgrow a cog, none failing. It draws from a
  source of its own, so the rest of each seed's program is what it was.

### Fixed

- **An argument after a 64-bit operation reached the callee converted to the
  wrong type, or not at all**, on the board and in silence, the host right: for a
  `scale(a int64, gain float32, k int64)`, `scale(-m, gain, k)` handed the gain
  over converted to an integer, 0 for 2.5; `mix(m*2, i, 2.5)` handed the int32 i
  over as the bits of a float; `kf(m>>1, 3)` the constant 3 unconverted. A 64-bit
  operation -- a negation, any binary operator, a shift, a negative constant --
  followed by another argument did this, and so did one where a value receiver of
  a 64-bit type stands, `(q * 2).Mix(gain, k)` and `Q(-5).Mix(gain, k)`, through a
  method, an interface, a function value and a variadic call alike. The target's
  C compiler passes such an operation as a pair of words and then misreads every
  argument after it; the operation is bound to a variable first now
  (doc/call-arg-after-expr.c). A constant to a 64-bit parameter, the one form
  that had been routed around, was right already.

- **A 64-bit value handed to a function value arrived wrong, or did not build**,
  on the board and in silence, the host right: through a package variable, a field,
  a local in an inner block or a call's result, `cb(m, 30, m*3)` printed 110104252
  for 868, `c1(m*3)` and `cb(x, -5)` the same -- every 64-bit operation and
  negative constant, in any place, the last included -- and a positive constant,
  `cb(3, 1<<40)`, was refused by the C compiler, "internal error: pointer does not
  reference memory". A checked build calls a function value through its nil check,
  a pointer a call returns, and the target's C compiler passes the high word of
  such an argument wrong there; such an argument is bound to a variable first now
  (doc/call-arg-after-expr.c). In every release; found by the fuzzer's board
  sweep of the part written for the fix above.

- **A 64-bit value shifted left by 32 passed to a function builds**,
  `cordic.DivMod(uint64(rpm*poles)<<32, d)`: the target's C compiler warned
  "Unable to widen function result" about it, though it passed it right, and `ogo
  build` refused the program as a fault of its own.

- **A struct holding an empty struct or an interface compares, and so does an
  array of either**, as Go compares them: `w1 == w2` for a `struct{ n int; e E }`
  with `type E struct{}`, `[2]E{} == [2]E{}`, and a struct with a `Shape` field
  equal where the two interfaces hold the same pointer. Each went to the C compiler
  as C's `==` of two structs, which it refused. A method called on a literal of an
  empty struct type, `E{}.Two()`, builds; it was "cannot infer a type" with no
  position.

## v0.56.0

### Language

- **`string(b)` of a byte slice where nothing keeps the string reads the bytes
  where they are**, as Go's compiler does: compared, `string(word) == "SET"`,
  switched on with a constant in every case, `switch string(word) { case "SET":
  ... }`, and measured, `len(string(b))`. Each was refused as needing allocation,
  which is how a command word read from a device is dispatched. Anywhere else --
  stored, passed, concatenated, or compared with an operand that calls a function,
  which could change the bytes first -- the conversion is still refused, and the
  message says where it is not. A defined type over `[]byte` converts too,
  `string(raw)`, which the checker refused as "cannot convert".
- **`[]byte(s)` and `[]rune(s)` of a string variable where nothing keeps the slice
  read the string where it is**, as Go's compiler does: ranged over, `for _, c :=
  range []byte(line)`, measured, `len([]rune(name))` counting the runes, and
  `[]byte(s)` as the source of a copy or an append, `copy(buf, []byte(s))`. Each was
  refused as needing allocation, and a checksum over a line written the Go way did
  not build. A range over `[]rune(s)` decodes the runes in turn, its key counting
  them as Go's does. Kept anywhere -- declared, passed, resliced, deferred -- the
  copy is still refused, and the message says where the conversion works.
- **A forward `goto` in main no longer takes the lifetime of main's outermost
  block away**: a channel made there, or a local's address, may go to a goroutine
  in a main that ends with `goto fail` too. Only a goto back can run a declaration
  again, and only that one is refused now; any goto had been.
- **A method value of a field or an element, `dev.Reg.get` or `rs[2].get`, binds
  its receiver as one of a variable named alone does**, wherever the receiver's
  address is fixed when the program is built: a package-level variable followed by
  fields of struct values and constant indexes into arrays, another package's
  included. A table of switches over an instrument's parts, `[...]func(bool){
  inst.motor.Enable, inst.heater.Enable}`, did not build. What Go reads when the
  value is taken -- a pointer on the way, a slice's header, an index that is not a
  constant -- is refused by the checker, which says which, with a function literal
  calling the method as the way round; every such form had been refused with one
  message, and the emitter's "rs[2] has no field get" before that. Two forms the
  checker passed and the emitter refused with no position, "cannot infer a type",
  work too: a method value of a variable of a defined array type, `row.bump`, and
  of a field of another package's type, `s.q.Inc`. A method promoted through an
  unnamed struct's embedded pointer, `x.get` of an `x struct{ *Reg }`, is refused by
  the checker, as one through a defined struct's is.
- **A call statement of no result, or of several it discards, through another
  package's element, field or call works**: `lib.Handlers[0]()`, `lib.Dev.OnTick()`,
  `lib.Pick(1)()`. Each was "only <pkg>.<Func>(args) or builtin(args) call
  statements are supported yet", where the same through this package's variables,
  deferred or started on a cog, worked.
- **A message naming a channel's type says `chan bool`**, where it said the C
  type's name, "%d wants an integer, not ogo_chan__Bool".

### Behaviour changes

- **A byte of a string reached through a field, a call or parentheses has the type
  byte**: `c := l.src[l.pos]`, `gl.src[0]`, `(*l).src[0]`, and `l.src[i] + 1`
  where it stands. It had no type, so a variable declared from one could be
  indexed, called, used with `||` and assigned a string, all of which Go refuses
  and which are refused now. Found by the mutants of a lexer.

- **The arguments of a method called on a name and followed by more steps are
  checked in a statement**, `p.Add(1).Show()` standing alone or under `defer` or
  `go`, as they were in a value: a string handed to an int32, an argument too many
  and an int64 where a defined type over it is wanted compiled there, and are
  refused now. Found by the mutants of a domain program.

### Toolchain

- **`ogo test` prints what `go test -v` prints where tools read it**: each result
  line ends with the time the test took, `--- PASS: TestX (0.01s)`, measured on the
  board; `PASS` follows the last test where none failed; and the package's line
  names it by its import path where an `ogo.mod` says what the module is, ending
  with the time the run took on the board, the load left out:
  `ok  example.com/rheo/src 0.016s`. A package without test files is
  `? example.com/rheo/x [no test files]`, as go test says it, and one built
  with `-c` is named so too. A reader of go test's output -- go-junit-report, an editor's test view -- reads ogo test's as it
  reads go test's; it read no times and no package line it knew.

- **The C backend carries two fixes of its own**, regenerated the same day at the
  same spin2cpp master: an argument of several words whose expression does
  something is evaluated once (functions.c.diff), and a field of a struct a call
  returns is read where the call left it (outasm.c.diff); both below and in doc/.
  Measured natively before adoption: spin2cpp's own tests pass as without, and of
  1423 programs -- the run cases, 400 fuzzer programs and the reproducers -- 192
  build differently, every one printing on a P2-EDGE what it printed before, most
  of them now checking a pointer for nil once where they checked it once per word.
- **`ogo smith` checks what main computes before its statements where main
  computes it**: the package variables initialized in dependency order, the static
  tables and the aggregates' procedure were folded into the checksum, and a
  statement after them that loses the checksum's bits --
  `octosmith_checksum ^ octosmith_checksum` was one a generated expression could be --
  lost them too. The aggregates' procedure returning one more than it should
  passed in 41 of the 72 seeds of 1-100 that have one. Each value is now compared
  with the generator's where main computes it, and a difference panics naming the
  part.
- **`ogo smith` reads its checksum nowhere but where it folds a value into it.** A
  generated expression could draw the checksum as an operand and a compound
  assignment take it as a target -- `octosmith_checksum ^ octosmith_checksum`,
  `octosmith_checksum <<= e` -- and either lost whatever had been folded before: a
  value planted wrong at the start of main went unseen in 110 of seeds 1-200, the
  statements before such a one checked by the call count alone. Every fold is now
  one to one, and all 200 catch it. Every seed's program changes with it: seeds
  1-2000 pass on the host, and of seeds 1-200 on a P2-EDGE 191 pass and 9 outgrow
  a cog, none failing.
- **`ogo smith` passes values of several words where a call stands**: three
  programs in four declare a struct of two to four 32-bit fields, an int64, a
  string, a slice and an interface value, and a procedure handing each by value
  where the expression computing it calls a function that counts its calls -- an
  element indexed by a call, a dereference and a field read through a pointer a
  call returns, a value receiver, a function value, a later argument, a string
  comparison and a send -- and reading `len(<-ch)`, `cap(<-ch)` and a field past
  the first word of a struct a call returns. No generated program had passed such
  a value where a call stands, the shape the backend evaluated once per word until
  the fix below. Built by v0.55.0's compiler, 15 of the 24 seeds the board test
  runs fail on a P2-EDGE, every one that carries it and fits a cog. With this
  backend, seeds 1-2000 pass on the host (1480 carry it), and of seeds 1-200 on a
  P2-EDGE 189 pass and 11 outgrow a cog -- two of them for its registers -- none
  failing. It draws from a source of its own, so the rest of each seed's program is
  what it was.

- **`ogo smith` writes embedded structs, variadic calls and `string(b)` where it
  stands**: one program in two declares a struct embedded by value and one by
  pointer in an outer struct whose own field shadows the inner one's, an interface
  the outer type implements through promoted methods, a variadic function and a byte
  buffer, and a procedure reading, writing and shadowing promoted fields, calling
  promoted methods through either embedding, the interface, a method value and a
  pointer to the outer value, copying the outer value with its embedded pointer
  shared, calling the variadic function with no argument, several and a slice
  spread, and comparing, switching on and measuring `string(b)`. No generated
  program had embedding, a variadic call or a method value. It draws from a source
  of its own, so the rest of each seed's program is what it was.

- **`ogo smith` calls into the strings, bytes and errors packages and a Builder**:
  one program in two imports them and hands strings and byte slices drawn from
  letters, white space of one byte and of two, runes of two and three bytes and
  invalid UTF-8 to every function of strings and of bytes, with runes that are none
  among the ones asked for; writes a Builder over a backing of 0 to 12 bytes past
  its end; and walks a chain of three wrapped errors with Is, As and Unwrap. The
  generator asks Go's own packages what each call comes to. No generated program had
  called a library function.

- **`ogo smith -o dir` writes a program with a package of its own**: three in four
  have a package `pkx` beside `main.ogo`, and main reaches into it by qualified
  names -- a struct of pkx's embedded in main's type with an unexported field behind
  its methods, pkx's variables read and written, method values and method
  expressions of its type, a struct of more than four words it returns, a defined
  type's constants and untyped and typed ones, a function of three results, a
  variadic one and a table of unexported ones, its initialization through a function
  and `init`, and main's type implementing pkx's interface. Every program generated
  before was one package. Without `-o` every seed's program is what it was.

### Fixed

- **A byte of a string is refused as a target in every form an assignment takes**,
  "cannot assign to s[0] (neither addressable nor a map index expression)": stored
  into from a call's several results, `part[0], line, more = next(line)`, and in an
  `if`, `switch` or `for` header and a `for` post statement, `for ...; s[0]++ {`.
  Each went to the C compiler, which refused what ogo wrote.

- **A call of nothing standing where a value is wanted is refused as Go refuses
  it**, "fns[1]() (no value) used as value", whatever reaches the function: an
  element, a field, a pointer, a call's result, `pick()()`, or another package's
  function, `take(lib.Void())`. Only a function and a function variable named
  alone were asked; every other callee went to the C compiler, which refused the
  void, or the emitter's "cannot infer a type".

- **Calls of a function value written in parentheses ran in C's order, not Go's**,
  in silence: `(f)(1) << uint((f)(2))` evaluated the count first on the board,
  and `println((fn)(), (fn)())` printed `2 1` on the host where Go prints `1 2`
  -- a name, an element, `(fs[1])(5)`, or a method value, `(r.get)()`, in a
  print, a call's arguments or an operator's operands. Such a call is known to be
  one now, and bound in order like every other.

- **`++` and `--` of an element of an array of two or more dimensions, an index of
  which before the last calls, stored nothing on the board**, in silence, the host
  right: `hist[r.ch][k]++` with `r.ch` read through a pointer (the nil check is a
  call), `m[f(i)][0]--`. The target's C compiler loses the compound form the
  increment is written in for 16- and 32-bit elements and refused it for 8- and
  64-bit ones, so a byte table's `++` did not build. The element's address is bound
  first now (doc/row-call-compound.c).

- **A method of the predeclared Builder called through a nil `*Builder` panics**,
  "nil pointer dereference", as Go's does. The methods are written by the compiler
  with no body for a checked build's dereference to check: the call was a crash on
  the host and, on the board, a write into the first longs of Hub RAM, where the
  program is, in silence.

- **A value of several words passed where its expression calls was evaluated once
  per word on the board**, in silence, the host right: `takeS(strs[idx()])` called
  idx twice, `sum(rows[next()])` three times, and so did `take64(a64[i()])`, a
  struct indexed by a call or read through `*getp()`, a value receiver
  `ps[idx()].sum()`, a call through a function value, a send and a string
  comparison. The target passes a string, a slice, an interface value, an int64 or
  a struct of two to four words in registers, and split such an expression into
  one read per word, each evaluating it again. Fixed in the backend
  (doc/multi-long-arg-evaluated-per-long.c).
- **`len(<-ch)` of a string channel, and `len` or `cap` of a slice received,
  printed garbage on the board**: 1569718284 for Go's 5, buffered or not, the host
  right. The receive is a call of a helper in the C, and the target's C compiler
  reads a field past the first word of a struct a call returns from a register
  nothing wrote; a field of any other call's result was read through a temporary
  already, and the receive is now too (doc/member-of-struct-result.c).
- **A product of a value known to be constant, computed twice, failed `ogo build`
  as a fault of ogo's**: `n := 1000; a := n * 1000; b := n * 1000`. The backend
  merges the two into one CORDIC multiply read twice, and its fold of the constant
  command warns that it found two reads; the fold is right, measured on a P2-EDGE,
  and the warning is passed over as harmless now. Found by the fuzzer's board sweep
  (seed 729 of 201-1000, none of which failed its checks).

## v0.55.0

### Language

- **Benchmarks**, `func BenchmarkSum(b *testing.B)`, which `ogo test -bench .`
  runs after the tests as go test does -- once with `b.N` 1, then with `b.N` grown
  until a run takes `-benchtime`, a second by default, or a count written `100x`
  -- and prints as `go test -v -bench` prints them: the labels, each name, what it
  logs, and its line of `b.N`, ns/op, MB/s, its metrics and its allocations, or
  `--- FAIL` or `--- SKIP`. The time is the P2's 64-bit system counter's, at the
  clock the `cpu:` label names, and ns/op is computed from it exactly. `ResetTimer`,
  `StopTimer`, `StartTimer`, `SetBytes`, `ReportAllocs` (no allocation is ever
  reported), `ReportMetric` and the methods a `B` shares with a `T` are Go's;
  `-benchmem` reports the allocations of every benchmark. So are `b.Loop`, the loop
  of Go 1.24's benchmarks, which times only its own body and grows its count within
  one call of the benchmark, its fast path inlined (88 clocks a pass, an empty loop
  to `b.N` 48), and sub-benchmarks, `b.Run`, named, run and printed as go test's
  are, the parent run once and printing no line of its own. Each was held to go
  test's own output, byte for byte, for the same programs run with one CPU.
  `-bench` selects sub-benchmarks as `-run` selects subtests, and a benchmark it
  matches only in part runs once for its sub-benchmarks alone, as go test runs
  one. Not provided yet: `RunParallel` and `b.Elapsed` (there is no `time`
  package). A file declaring a benchmark did not build before, there being no
  `testing.B`.
- **The `errors` package**: `New`, `Is`, `As`, `Unwrap` and `ErrUnsupported`, each
  meaning what Go's does, checked by running the same program under Go and on the
  board. `New` makes its error where the call stands, there being no heap: a
  sentinel, `var ErrTimeout = errors.New("timeout")`, is static, and an error made
  in a function may be used there and is refused where it would outlive the
  function, as the address of a composite literal is. `Is` and `As` walk a tree of
  wrapped errors depth first through `Unwrap() error` and `Unwrap() []error`, and
  honour an `Is` or `As` method of the program's own; `As` takes a pointer to an
  interface, to `error`, to `any` or to a type implementing `error`, and a target
  `go vet` would refuse is refused where it is written. `Join` and `fmt.Errorf` are
  not provided, and `Unwrap() []error` may nest eight deep (DIFFERENCES.md).
- **A type switch case may be an interface written out**, `case interface{ Unwrap()
  error }:`, which is how Go's own errors.Is asks for a wrapper: it was a syntax
  error, where the assertion `err.(interface{ Unwrap() error })` was taken. It
  matches by method set as a case of a declared interface does, and a clause naming
  it alone binds its name at that type. A conversion to an interface written out,
  `interface{ M() }(x)`, parses with it and is refused as not supported yet;
  `any(x)` is the empty one's spelling, and a variable of the type or a declared
  interface the others'.
- **A deferred call and a goroutine may be handed a call of several results
  whole**, `defer report(divmod(17, 5))` and `go worker(open(3))`, as Go allows:
  the inner call runs where the statement stands and its results fill the
  parameters -- an interface's widened, a variadic's packed -- for a function, a
  method, an interface's method, a function value and a literal. Both were refused
  whatever the types. So may print and println, `println(divmod(17, 5))`, each
  result printed as an argument, deferred too; printf is not, its format being the
  call's first result.
- **Subtests, `t.Run`**, named, printed and reported as go test -v does: the
  parent's name, a slash and the name given with its spaces as underscores and
  every rune that does not print escaped as Go quotes it, a byte of no UTF-8 as
  U+FFFD, and `#01` after a name used again -- counted as Go 1.27's go test counts,
  so a name written as one a count made, `b#01` after two `b`, is told apart again,
  and so is one a slash in a name makes the same as another level's; `=== NAME`
  where output turns back to another test; the results nested under the test's own
  when it ends. Which runes print is Go's table, which `ogo test` hands to a
  program that runs a subtest; one that runs none carries no part of the naming.
  FailNow and SkipNow in a subtest leave that subtest, and a subtest that fails
  fails its parent. A test runs 256
  subtests at most, eight deep; a subtest's name is a constant or lives as long;
  `t.Run` on another goroutine panics. `ogo test -run` selects them as go test
  does, `-run 'TestParse/^empty$'`: the pattern split at each slash and bar outside
  brackets and parentheses, each level after the test's own matched, unanchored,
  against that level of a subtest's name. The board matches it, by Go's regular
  expressions compiled into a table its matcher runs, and the selection was held
  to go test's own over 73 patterns; a program run with no such pattern carries
  none of it.
- **An alias may name a type written out**, `type Buf = []byte`, `type Pair =
  struct{ X, Y int }`, `type Fn = func(int) int`, an array, a pointer or a
  channel, in a package, in a function or from another package: it is that type,
  assignable to and from the literal, another alias of it and a type defined over
  it, written in a literal, a conversion or a make, and printed by `%T` as Go
  prints the literal. It was refused, "cannot alias a type literal yet". One that
  reaches itself, `type T = []T`, is Go's "invalid recursive type".

### Behaviour changes

- **A program whose main cog reaches a recursion was not asked whether its stack
  fits**: the need has no bound there, and a frame past Hub RAM on the way to it,
  a 512 KB array result beside a recursive function, built and printed nothing on
  the board. What main needs at the least, the deepest chain of direct calls, is
  asked instead, and such a program is refused.
- **A goroutine's panic let the rest of the program run on, and on the host could
  end it with status 0**: the other cogs were stopped only after the message's
  ten-millisecond drain, so main went on printing on the board, and on the host a
  main returning in that time ended the process cleanly, the panic in the middle
  of its output. The other cogs are stopped as soon as the message is written,
  and main's return waits for a panic under way on another cog, which ends the
  program itself.
- **A range over a bool constant**, `for i := range true` or over a `const c =
  false`, was taken where a range over a bool variable was refused; it is refused
  now.
- **A variable ranged out of a channel was typed by name only**: `for b := range
  blocks` read `b.n`, and nothing past a field, so `for _, s := range b.samples`
  declared s with no type and `s[0]` of an int16 was taken; s has the element's
  type now, and `s[0]` is refused as Go refuses it.
- **A named untyped constant of the rune class was an integer to the checker**:
  `const H = 'c'; x := H`, `x := W * H` and `x := H << 2` made x a rune, as Go
  has it and as the C had it, and the checker took x for an int, so `x = n` of an
  int and `var y int = x` were taken where Go refuses both. A rune literal named,
  or an operation one took part in, is of the rune class now (an integer beside a
  rune is a rune; a shift is its left operand's).
- **An address as an assignment target in a statement header**, `for ...; &x = i`,
  `for &x = 1; ...`, `if &x = 5; ...`, was taken or refused by the emitter in its
  own words; it is Go's "cannot assign to &x", as on a line of its own.
- **A call of several results passed whole as another call's arguments,
  `keepP(id2(&l))`, was asked nothing by the lifetime rules**: a callee keeping the
  parameter a result went in at kept the local's address where it outlives the
  function, in silence -- through a function, a method, an interface's method or a
  function value, packed into a variadic parameter, its contents kept, or stored
  through another of the results. Each is refused now, and so is a function doing
  it with its parameter, `func relay(p *E) { keep2(id2r(p)) }`, which the summaries
  had read as handing p to the first parameter alone.
- **A function handing its parameter to a callee inside an argument's contents --
  a literal's element, `keepC([]*E{p})`, or a value packed into a variadic
  parameter, `keepV(p)` -- was summarised as keeping nothing** where the callee
  kept those contents, and `relayV(&l)` left the local's address in a package
  variable in silence. The callee's contents are the caller's parameter there, and
  `relayV(&l)` is refused.
- **A call's result of a number, a string or a bool going into an interface target
  of a destructuring assignment** was asked nothing, `r.err, r.n = get()` with
  get's int first, and reached C; it is Go's refusal now, in every target shape.
- **A type switch's operand named bare was read by no rule but its name**, so a
  clause declaring that name, `err := x.Unwrap()` in `switch x := err.(type)`,
  had its unused variable taken for used; it is Go's "declared and not used"
  now.
- **A value going into an interface written out was asked nothing**, and neither
  was a value of one: `var v interface{ Code() uint32 } = &e` for a `Code() int`
  built for the target in silence, and so did `interface{ Code() }` for it, where Go
  refuses both, "wrong type for method Code". A missing method, a value where an
  interface holds a pointer, an `error` with no Code and a value of the interface
  into an `error` reached the emitter, refused there in C's names. Each is Go's
  refusal now, in a declaration, an assignment, an argument, a return, a field, an
  element, an append, a send and a comparison. A method called on a variable, a
  field, an element, a call's result or a comma-ok variable of one was asked
  nothing either -- `v.Name(1)`, `var n int = v.Name()`, `v.Nope()` -- and a type
  switch on one asked nothing of its cases, `case *B:` for a B whose Code is
  another.
- **What a call returns, with steps after it,** was asked nothing by the lifetime
  rules. `gbp = idH(&lh).c`, a pointer field read out of what a call hands back of
  a local, kept the address the local held where it outlives the function; so did a
  field or an element of a struct or array result, `mkS(&lb).p` and `mkArr(&lb)[0]`,
  an element of a slice result, `idPs(ps)[0]`, an address into what a call returns,
  `&idH(&lh).inner` and `&idSl(a[:])[0]`, and a slice of it, `idSl(a[:])[1:]` --
  stored, passed to a function keeping its parameter, or returned. So did a method
  handing back its receiver called on a call's result, `id(&lb).Self()`, and a call
  through what a call returns or an element holds, `pick()(&lb)` and
  `tab[0](&lb)`. Each is refused now where the local is declared, as the same value
  read through a variable is -- and inside a function handed the local, `gbp =
  idH(h).c`, `gbp = &idH(h).inner`, `gbp = id(b).Self()`, `keep(idH(h).c)`, `x :=
  idH(h).c; gbp = x` and `return h.Self().c` for a parameter h, which kept what the
  caller passed with nothing recorded.
- **A callee storing an argument through a pointer the call cannot name** kept a
  local's address where it outlives the function, in silence: `fill(&le, pp())`,
  for a `func fill(src *E, dst **E) { *dst = src }` and a `pp` returning `&gp`,
  built and left gp pointing at a dead frame -- read after another call had reused
  the stack, it held 1007 on the host for Go's 7. Only a bare name and an address
  were asked; a call's result, a field or an element read out, `fill(&le, h.p)` and
  `fill(&le, a[0])`, and a dereference, `fill(&le, *ppp)`, were let through, called
  directly, deferred, through an interface and through an `any` parameter alike.
  Such a pointer is refused now, as it is for a receiver stored through one. `fill(&le,
  &lq)` with both local is accepted, and so is a local pointer written once with a
  local's address; a field known to hold a local is not believed, the field being
  re-pointable.
- **A method called on what a call returns** was asked nothing about its receiver:
  `id(&lb).Save()`, `lb.Self().Save()` and `asSaver(&lb).Save()`, for a `Save`
  storing its receiver in a package variable, kept lb's address there, and
  `lb.Self().Reg(&gp)` stored it through gp; `gbAt().set(a[:])`, for a `set`
  storing its argument in the receiver, kept a slice of a local array in whatever
  gbAt returned. Deferred, each was the same. All are refused now. The receiver is
  what the call returns, and an argument reaching the function's storage is refused
  as stored into it even where the call returns a local, `idB(&lb).Set(a[:])`,
  nothing saying it does on every path.
- **A method storing its receiver through a parameter**, `func (m *M) Reg(p **M) {
  *p = m }`, kept a local's address where it outlives the function, in silence:
  `lm.Reg(&gp)` for a local `lm` and a package `gp` built and left gp pointing at a
  dead frame. Each way to reach the store was the same hole: a relay through a
  function, a method calling the method, a call through an interface, a method
  expression, a defer, a promoted method. So was a function storing a parameter
  through an assertion of an `any` one, `if d, ok := dst.(**E); ok { *d = src }`,
  which is the shape of `errors.As` and of every `As(any) bool` method; and a
  method handing its own receiver to a function that stores another parameter in
  it, `func (b *B) Set(v []int) { setInto(b, v) }`, which let `gb.Set(a[:])` keep a
  slice of a local array in `gb`. And a method passing its receiver through a call's
  result, `gp = id(m)`, `gp = m.Self()`, `keep(id(m))`, `return id(m)`, or through a
  local holding one, kept it with nothing recorded, where a parameter was followed
  through all of them. All are refused now. With the receiver and the target both
  local to the function, the call is accepted, and the target holds the receiver's
  address from then on.
- **A method called through an interface holding a local's address** was asked
  whether it keeps its receiver only as a plain statement on a variable. Deferred,
  `defer s.Save()`, or called on a field or an element, `h.s.Save()` and
  `ss[0].Save()`, a method storing its receiver in a package variable kept the
  local's address there; and `go s.Bump()` handed it to another cog, which may
  outlive the function. All refused now, in silence before.
- **What a pointer to a pointer reaches had no type**: `var s string = **pp` for a
  `pp **int` was accepted and reached the C compiler, in a declaration, an
  assignment, an argument and an operation; it is refused as Go refuses it.
- **A value of a type written out is refused where an interface with methods is
  wanted**: another package's array, slice, function, channel or struct variable,
  `errors.Is(err, dev.Codes)` for a `var Codes [4]error`, and in one package too a
  field or an element of such a type, `take(h.arr)`, were taken and reached C as the
  interface; a local variable of the type was refused already.

### Toolchain

- **The C backend is regenerated at spin2cpp's master of 2026-10-13**, which
  carries upstream's fix of `x << 32 >> 32` for a `uint64` (below) and the two
  changes of ours upstream merged: the conditional-flags fix the backend had
  carried since 2026-10-02 (spin2cpp#516), and `-Oinline-pushregs`
  (spin2cpp#517), an optimization `ogo build` does not ask for. The CORDIC fix of
  the last regeneration is still carried. Of 1419 programs -- the run cases, 400
  fuzzer programs and the reproducers -- five run cases build differently, each
  printing on a P2-EDGE what it printed before, and two that were refused build
  and pass. The five platforms' backends compile them exactly as a native build of
  the same backend does.
- **`ogo test -timeout d`**, as go test's: how long the board is given to finish, 0
  for no limit. The default stays what it was, two minutes and for each benchmark
  three times `-benchtime` and a minute; a benchmark's sub-benchmarks share its
  minute, there being no counting them before they run.

### Fixed

- **`x << 32 >> 32` of a `uint64` did not build**: the target's C compiler
  refused the pair of shifts, "Cannot handle expression yet", about the C written
  for it. Fixed upstream (flexprop#122) and taken with the backend's
  regeneration: it prints the low half, as Go does, on a P2-EDGE. `x & 0xFFFFFFFF`
  had been the spelling that built.
- **A 64-bit constant that passes 64 bits on the way, `var a uint64 = 1<<64 - 1`,
  did not build in a package variable or in a literal's element.** A local
  declared 64-bit took the one literal of its value; a package variable and an
  element were written as the expression, and the target refused it -- a call of
  the shift helper in a static initializer, `18446744073709551616 - 1`, or a
  negated long long in an aggregate. Each is the literal of its value now, as Go
  computes it. None built wrong: on a P2-EDGE, those the target took printed what
  Go prints.
- **A call returning `(T, bool)`, `(T, error)` or a struct the target does not
  return in registers allocated memory, on a heap OctoGo does not have.** The
  target's C compiler returns a struct of more than 16 bytes, or with a member
  that is not 32 bits -- a byte, a bool, an `int64`, a string, an interface -- in
  a copy it allocates from a garbage-collected heap of 1 KB, at every return, and
  when the heap fills the cog stops to scan Hub RAM. On a P2-EDGE at 160 MHz a
  call returning `(int, bool)` took 1689 clocks at least, and about one call in
  sixty paused for 5.5 ms -- 71 ms in a program the size of p2-11. Such results
  are written through an out parameter now, as a struct holding an array already
  was: the same call takes 141 clocks, every time, in either program. So are the
  `Builder`'s writes, the ok form of `append` and a channel's struct elements. A
  program that used the heap is about 8 KB smaller without the collector. Of the
  compiler's run cases, 87 had used it.
- **`ogo help test` said a test has no `Errorf`** and prints with `println`, which
  stopped being so when the testing package's formatting methods came.
- **`%q` and `%U` of a 64-bit expression printed garbage on the board**:
  `printf("%q %U", x-y+64, x-y+64)` of two uint64s printed `'�'
  U+F546C60800000042` where Go prints `'B' U+0042`, the host right. The value was
  cast to a 64-bit type on its way to the printer, and the target's C compiler
  writes a garbage high word for such a cast of a 64-bit expression; it is handed
  over uncast, as the integer verbs already hand one over.
- **The address of an element of a slice parameter of structs, `func find(items
  []Item, id int) *Item { ... return &items[i] }`, was refused** as the address of
  the parameter itself, and so was one of a parameter of a defined slice type
  whatever its element; the element is in the caller's backing, and a slice
  viewing a local array is refused as before.
- **`%T` of a struct written out printed its C name**, `ogo_anon0`, where Go
  prints `struct { X int; Y int }`.
- **A value of a defined pointer type received from a channel, `d := <-ch`, was
  no pointer** (`*d` refused), and one appended to a slice of such a type, or
  `make` of another package's channel type by its name, `make(lib.C, 1)`, was
  refused.
- **A call of several results beside other arguments**, `take(1, two())`, is
  refused by the checker in Go's words; the emitter refused it in its own, with no
  position, and the same where one value is wanted -- a literal's element, a send,
  an index -- says where now.
- **A call's results of several went into interfaces as the values they were**: `e,
  n = mk()` for an error e and a `*E` result, a field, an element or a pointee of an
  interface type, `take(mk())` for a take of an error parameter and `return mk()`
  from a function of an error result each reached C as a pointer stored in the
  interface's two words, which no C compiler takes, or was refused. A concrete
  pointer is given its table now and another interface's value rebound, a nil
  pointer making a non-nil interface, as in Go.
- **A function returning only numbers or bools was taken to hand back what it
  computed from**: `func valueAt(list *Node, v int) int { return find(list,
  v).val }` made `g = valueAt(&a, 2)` "cannot store the address of local variable a"
  in an int. Such a function hands nothing back. And a function returning a pointer
  read through a call's result, `return idH(h).c`, was taken to hand back h itself,
  refusing a caller whose local held package storage only; it hands back what h
  holds.
- **`go lm.Bump()` on a local of main's outermost block was refused**. That block
  outlives every cog, and `go bump(&lm)` was taken already.
- **`n := 5; take(&n)` for a `take(x any)` was refused**, "cannot use &n (value of
  type int)": the address of a variable with no written type was read as a value
  of its pointee's type. An interface with methods refuses it as Go does, "*int does
  not implement Shape".
- **A type switch case of a pointer to a pointer**, `case **E:`, what an interface
  holds for `any(&p)` and what the assertion `x.(**E)` asks, was refused as naming
  no type. It is taken, for another package's type too.
- **A type switch case or an assertion naming an interface asks each method's
  signature**, not only its name. The types such a case tests are every type of the
  program implementing both interfaces, and a type whose `Unwrap() []error` met a
  case of a `type wrapper interface{ Unwrap() error }` was taken for one: the case
  chosen and `v.(I)` true, silent on the host and the board, and a call through it
  reading a result of another type. And a method a type has through an embedded
  interface field counts, as it does when the value is stored: a `struct{ J }` was
  no `I` to a case or an assertion where `J`'s method was `I`'s, also in silence.
- **A pointer to a pointer goes into an interface**: `any(&p)` for a `p *T`, what
  `errors.As` is handed in Go, named its table after the C type and did not compile.
  It is held, asserted back with `a.(**T)` and printed by `%T` as Go does.
- **A struct literal holding an array of interfaces**, `W{[2]error{&e, nil}}`, was
  refused, "cannot use this value as error in a literal", in a function, a package
  initializer and a return alike.
- **A callee storing through the address of the caller's own pointer variable**,
  `fill(&le, &p)` with both `le` and `p` local, was refused as though the store went
  into whatever `p` pointed at; `errors.As(err, &p)` is that call. A `p` outliving
  `le`'s block is still refused.

## v0.54.0

### Language

- **Buffered channels, `make(chan T, n)`**, as Go's: a send waits only for a free
  slot, a receive takes the oldest value, `len` and `cap` say what the buffer holds
  and can hold, a `close` lets the receivers drain it before they get the zero
  value, and a `select` takes a buffered clause where it can proceed, in its turn as
  any clause. `n` must be a constant: the buffer's slots are declared beside the
  channel's cell where the `make` stands, static at package level and the frame's in
  a function, with no heap. `len` and `cap` of a channel work for every channel, 0
  for an unbuffered one and a nil one, as in Go; they were "not supported yet".
  The size is any constant Go takes, `3.0`, `uint64(2)`, `len(a)` or
  `unsafe.Sizeof(x)` among them, and a size Go refuses is refused in Go's words. An
  element of no bytes, `chan struct{}`, takes no buffer, so a capacity of
  2147483647 costs one slot.

### Fixed

- **A package channel nothing makes is reported however its name is shadowed**: a
  function declaring a local of its name with `:=` counted as a write of the
  package's, so `var done chan bool` with a `done := make(...)` elsewhere built,
  and its first receive waited for ever.
- **`ch <- [0]int{}` and `ch <- Z{}` of a struct whose first field has no
  elements build**: the first was written as a compound literal with an element
  the array does not have, which the target's compiler warned about and `ogo build`
  refused, and the second named that field's element, which both compilers
  refused.

- **A receive clause on a nil channel beside a select's lone send clause no longer
  reads address 0**: deciding whether to take its offer back, the select read each
  receive clause's cell without asking whether there was one, which crashed on the
  host and read garbage on the board.

## v0.53.0

### Fixed

- **A program's own lock is no channel's**: every `make(chan T)` site took a
  hardware lock of its own before the program started, and past the sixteenth the
  P2 hands out the last lock again, so in a program of many make sites
  `p2.NewLock()` returned a lock some channels used, and a cog holding it while it
  sent on one of them spun for ever. The make sites take eight locks at most and
  share them. In v0.52.0. The host's test shim handed out no lock past the
  sixteenth where the P2 hands out the last one again, and does as the P2 does now.
- **`go` and `defer` of a conversion to another package's type are refused**, as
  of this package's type: `go lib.T(1, 2)` was taken, and the C compiler refused
  the trampoline calling a type.
- **A select clause's `=` targets are writes**, as an assignment's are: they were
  counted as uses of every variable spelled like them, so a later clause's `case v,
  ok := <-ch:` whose `v` nothing read was never "declared and not used". And a
  predeclared type as its comma-ok target, `case v, int = <-ch:`, is refused, as
  in the statement form.
- **A composite literal of an array type larger than 1 GB is refused**, as a
  declared type of that size is: `[2147483647]int32{3, 5}` was taken.

### Toolchain

- **The host test shim ends a program where the board does**: as main returns,
  every goroutine with it. The process ended only after main returned, its other
  threads running on over main's stack, which goroutines may share since v0.52.0;
  a program returning while its goroutines waited on main's channels crashed there
  now and then. Nothing changes on the target.

## v0.52.0

### Language

- **A channel is made as Go makes one, with `make(chan T)`**, and a declared
  channel is nil: `var ch chan int` used to be a live channel, its cell made by the
  declaration, one per declaration site, which Go does not do. `make(chan T)`,
  `make(chan T, 0)` and `make(C)` of a defined channel type make one anywhere a
  value stands: in a package variable's initializer its cell is static, in a
  function it is the block's, and the lifetime rules hold it there as they hold a
  composite literal's address -- a channel a function makes is not returned, kept
  in a package variable, handed to a goroutine or sent on a channel, but for
  `main`'s outermost block, which outlives every cog. Every cell one `make` makes
  shares that make's hardware lock, taken before the program starts, so a `make`
  in a loop or in a function called often costs no lock of its own. A nil channel
  is Go's: a send or a receive on one blocks for ever, a select clause on one is
  never ready, and closing one panics.
- **Main's outermost block outlives every cog**, so what a variable declared
  directly in `main`'s body holds, and what a statement there makes, may go to a
  goroutine, be sent on a channel and be stored in a package variable: `var buf
  [64]byte; go fill(buf[:])`, `go work(&x)`, `ch <- &x`, `gp = &x`, `go sum(s)` for
  `s := make([]int, 4)`, in `main`. Each was refused as storage that does not
  outlive the function, which main's does: every return from `main` stops the other
  cogs first, and a panic stops them all. Not from a block inside `main`, a loop's
  body or a function literal, nor in a program that calls its own `main` or has a
  `goto` in it.

### Behaviour changes

- **A channel declared without a value is nil, as in Go, and every program that
  relied on the declaration making it has to make it**: `var ch chan int` becomes
  `var ch = make(chan int)` at package level and `ch := make(chan int)` in a
  function; a struct's channel field and an array of channels are made element by
  element, `W{in: make(chan int)}`, `[2]chan int{make(chan int), make(chan int)}`.
  A channel variable nothing makes or assigns that a send, a receive, a `close` or
  a `range` uses is refused, "channel ch is never made", with the line to write: on
  the board it would block for ever in silence. A channel field or element nothing
  makes is nil, and is not refused.
- **A channel a function other than `main` makes stays in that function**: handed
  to a goroutine, sent on a channel, returned or stored in a package variable, it is
  refused as the address of a local is, where the declared channel of before was a
  static cell shared by every run of the function. Make it at package level, or in
  `main` and pass it down.
- **A buffered channel is refused**, `make(chan T, n)` for an `n` other than 0:
  "buffered channels are not supported yet".

## v0.51.0

### Documentation

- **specs.go's "Memory shared between cogs" says what a call and a hardware lock
  order**: a call only what its body does, and a lock as a flag does both ways, so a
  record written and read under one lock is seen whole -- measured on a P2-EDGE, 0
  torn reads of 2000 with the lock and 53 without, and held by a listing test. A cog
  a Spin2 driver starts is one of the same eight a goroutine takes, and a program
  reserves its drivers' by starting them first. The `Builder`'s `String()` is named
  as the one exception to "strings are immutable", and two plans are recorded: a
  `float64` of 64 bits computed in software, and a channel made as Go makes one,
  with `make(chan T)`.
- **[DIFFERENCES.md](DIFFERENCES.md)** lists what builds both as OctoGo and as Go
  and runs differently: `float64` precision, 32-bit `int`, a channel made by its
  declaration, `append` past capacity, seven goroutines at most, a panic running no
  deferred call, the order a print and `printf` write in, `println` of a slice,
  memory shared between cogs, and how a `select` chooses. Each entry has a program
  and both outputs, and is a test: run on the host and a P2 board, and under Go.

### Language

- **A channel of receive-only channels is written as Go writes it**: `chan (<-chan
  T)`, `chan<- <-chan T` and `<-chan (<-chan T)` parse, an element of a channel may
  be parenthesised, and `ogo fmt` lays them out as gofmt does. A channel's element
  could not begin with an arrow, and a named element type had to stand in.
- **`testing.T` has Go's `Log`, `Logf`, `Error`, `Errorf`, `Fatal`, `Fatalf`,
  `Skip`, `Skipf`, `FailNow`, `SkipNow`, `Name` and `Helper`**, where it had
  `Fail`, `Failed`, `Skip` and `Skipped` and a test printed with `println`. The
  output reads as `go test -v`'s does, `    stack_test.ogo:12: got 3, want 4`, a
  message's later lines indented. A format is a constant string, as `printf`'s is.
  `FailNow` and its kin stop the test where they are called however deep, as Go's
  do, but run no deferred call on the way out, as a panic runs none here; on another
  goroutine they end that goroutine and the test runs on, which is Go's behaviour
  too. `Helper` does nothing: a message names the line it is written on. A deferred
  or started `t.Log` is not supported yet, said where it is written.

### Fixed

- **`%T` prints a channel's direction**: `chan<- int` and `<-chan int` printed as
  `chan int`, the C type carrying no direction, and a channel of receive-only
  channels prints `chan (<-chan int)`, as Go's does. In every release with
  directional channels.
- **A channel received from a channel of channels keeps its direction**: `c :=
  <-pipe; c <- 1` for a pipe of receive-only channels, `close(c)` of one, and `var
  d chan int = <-pipe` were taken, the received channel having no type for the
  direction rules to ask. A named element type, `chan Src` for a `type Src <-chan
  int`, was the same.
- **A printf of one argument evaluates it before writing anything**, as one of
  several did: `printf("got %d\n", <-ch)` wrote "got " and then waited on the
  receive mid-line, another cog's output running into it, and `printf(" %d", f())`
  for an f that prints wrote f's line into the middle of this one. In every
  release.
- **An untyped constant beside a typed one takes its type before the operation**,
  as Go has it: `One / 1e3` for a `const One Fx = 65536` of an integer type is the
  integer division, 65, where it was folded as 65.536 and refused as truncated --
  in a constant declaration, an array's length and a case alike.
- **A method of a defined type called on what an interface's method returns is
  taken**: `f.Eval(x).Put(b)`, for an Eval returning a `type Fx int32` with a
  method Put, was refused as "type int32 has no method Put", the result named by the
  Kind it is defined over.

### Behaviour changes

- **The `Builder`'s writes return Go's results**: `WriteString`, `Write` and
  `WriteRune` the bytes written and an `error`, `WriteByte` an `error`, as
  `strings.Builder` declares them. A write that does not fit the backing writes
  what does and returns a non-nil error, "short write", where it truncated in
  silence. A statement ignoring the results is unchanged; `x := sb.WriteString(s)`
  is now Go's assignment mismatch.
- **A `select` takes its ready clauses in turn**: each round starts after the
  clause chosen last, where clauses were tried in source order and the first won
  every time it was ready -- on a P2-EDGE, 1000 of 1000 values from the first of
  two busy channels, 500 of each now. Go chooses at random and promises no order;
  a program counting on the first clause winning has to ask for it.
- **A `select`'s send clause on a closed channel panics only where it is chosen**:
  it is a ready clause, as in Go, so a clause ready before it in the round is
  taken instead. The select panicked on entering whatever else was ready, where Go
  chooses among the ready clauses (beside a ready receive, 504 of 1000 Go runs
  panicked).
- **`t.Skip()` stops the test**, as Go's does; it only marked it skipped and let it
  run on. A test that failed before it skipped is reported failed, as before.
- **`ogo test` prints `=== RUN   TestName` before each test**, as `go test -v`
  does, so what a test prints stands between its RUN line and its result.
- **A typed constant times a float constant that is no integer is refused**, as Go
  refuses it: `const k = One * 2.5` for an integer One was taken, the product being
  whole; `2.5` is truncated converting to One's type first.
- **The arguments of a method called on what another package's method returns are
  checked** where the call is a statement, deferred or a typed declaration's value:
  `f.Eval(2).Put(nb[:0])` for an `f lib.F` took a `[]bool` for Put's `[]byte`, where
  the same call as an operand was refused.
- **A goroutine that recurses is refused unless `--gostack` sizes the stacks**:
  the build cannot read a recursion's depth off the listing, and such a goroutine
  ran in the default slot of 256 longs, the overrun found only if it ended, after it
  had written past the slot. The error names the function the recursion goes
  through. Recursion on `main`'s cog is unchanged.
- **A value a conversion, a call or a literal makes is refused where an interface
  is wanted, whatever its type**, where only one of this package's type over a Kind
  was: `sort(Strs(xs[:n]))` of a slice type, and `lib.Count(lib.N(5))`,
  `lib.Count(lib.MkN())`, `lib.L = lib.N(2)` and `lib.Count(lib.Strs{"x"})` of
  another package's, reached the C compiler, which refused them in its own words.
  An interface holds a pointer here: `ss := Strs(xs[:n]); sort(&ss)`.

## v0.50.0

### Language

- **`unsafe.Sizeof`, `unsafe.Alignof` and `unsafe.Offsetof`** are Go's: constants of
  type uintptr, usable in a constant declaration and an array's length, of the P2's
  layout -- a float64 four bytes, an int64 eight aligned on four, a field of four
  bytes or more aligned on four and a struct a multiple of four, an empty struct four
  bytes -- measured against the target's compiler's `sizeof` and `offsetof`. A build
  holds what `Sizeof` says of each type it is asked against that compiler, and fails
  where the two differ. They were "not supported yet".

- **`unsafe.Add` and `unsafe.Slice`** are Go's: `unsafe.Add(p, n)` is p moved on n
  bytes and `unsafe.Slice(p, n)` a slice of n elements over the storage p points
  at, refused where Go refuses them -- a length of no integer type, one not fitting
  an int, a negative constant length to Slice -- and panicking where Go's runtime
  does. The lifetime rules read through both, `unsafe.Slice(&a[0], n)` of a local
  array being refused wherever `a[:]` is. They were "not supported yet".
- **A type switch takes an init statement**: `switch s := pick(); v :=
  s.(type)`, and every other init form -- `switch err = f(); err.(type)`, a step,
  a call standing alone -- as Go has it. It was a syntax error. The guard's name
  may shadow a name the init declares.

### Fixed

- **A loop's body is checked for what it marks on its next run**: `for ... { gq =
  p; p = &x }` stored a local's address in a package variable in silence -- the
  lifetime rules mark a variable given a reference to the frame as the statements
  are emitted, and the statement before the marking one reads it again when the
  body runs again. So did a loop over a range, a three-clause loop's own variable
  given the address by its post statement, and a backward `goto`. A program whose
  loops mark a variable their head can see is emitted again with the marks given at
  each head, until nothing new is marked. In every release.
- **What a pointer at a local points at is followed through steps and into a
  callee**: `ps := &s; gq = (*ps)[0]` and `(*ph).s[0]` read a local's address out
  of what the pointer points at and stored it in a package variable in silence,
  where `ph.s[0]` was refused; and a function keeping `*ps` or `(*ps)[1:]` was handed
  `&s` of a slice over a local array. In every release.
- **The pop of a stack through a pointer to its slice is taken**: `func pop(ps
  *[]T) { *ps = (*ps)[1:] }` and `ph.s = ph.s[1:]` were refused for a caller's
  slice of pointers to locals, or a struct holding one, as though they kept what
  they only store back where it was; and `(*ps)[1:]` was refused for any pointer at a
  local slice, whatever the slice viewed.
- **A slice and the local array it views share their marks**: `s := a[:]; a[0] =
  &x; gq = s[0]` for an array a of pointers was taken, s holding the marks a had
  when it was bound, and so was the store the other way round, `s[0] = &x; gq =
  a[0]`; gq held x's address after the function returned. A read of a slice's
  elements asks what every statement may have made it view -- a copy, a reslice, a
  row, a field, `unsafe.Slice` -- and a store through a view marks the array. In
  every release.
- **A struct field of no elements whose element is aligned on more than a byte no
  longer overlaps what follows the struct**: `struct { b uint8; c [0]int32; d int16
  }` was six bytes alone and four as a field of another struct, the target's
  compiler laying a struct out twice and sizing its containers by the first pass,
  so the next field of the container overwrote `d` -- 3 for Go's 2 on the board, in
  silence (doc/zero-length-member-moved.c). Such a field, `[0]int32` or the idiom
  `_ [0]func()`, is declared over a byte where it would move, and a struct of no
  field but those gets the hidden byte an empty struct has.
- **One call's several results into a field, an element or a pointee are
  checked**: `v.pos, v.n, v.err = rs.Correct(c)` took any result into any field, in
  one package and across two, `b[0], y = pair()` an int into an int8 element and
  `p.n, p.m = pair()` the same through a pointer; only a bare name was asked. And a
  bare variable of a struct type took a result of a number.
- **A qualified call reached through a member is asked its arguments**:
  `lib.F(1).M()` for an F of two parameters was taken, the walk ending at M.
- **An array or a struct type larger than 1 GB is refused**: `var g [1 <<
  30]uint32` built without a word, the target's C compiler sizing it in 32-bit
  arithmetic to 0 bytes, and a local's frame past 2 GB came out negative, which the
  stack bound skipped; such a frame now reads as too large. A gigabyte behind a
  pointer, `(*[1 << 30]byte)(p)`, stays legal.
- **A refusal of a string concatenation or a string conversion names its
  position**: five of them said only "emit: ... needs allocation".
- **`uint64(x) >> 32` of a value of 32 bits or fewer is right on the target**: it
  printed 4052137992 on the board for Go's 0. The target's C compiler reads the
  result of `(uint64_t)x >> 32` from a register it never writes, for any source type
  (doc/uint64-widened-shift-32.c); every other count, an int64's shift and the high
  word of a computed 64-bit value are right. The emitter writes the value without
  the shift: zero, or the sign word of a signed x. Found by the fuzzer's new
  widening fold; in every release.
- **A 32-bit unsigned expression widened to 64 bits is right on the target**:
  `int64(0 - v)` for a uint32 v printed -166570509754957831 on the board for Go's
  4294967289, as did `uint64(z + v)` of a constant zero and `float64(0 + v)`, and a
  shift whose count folded to `0u + n` -- `x << ((28 &^ 28) + (55 >> g))` -- panicked
  "negative shift amount". The target's C compiler writes no high word when it
  widens such an expression with a zero constant on its left
  (doc/widen-zero-plus-unsigned.c); the operand is cast to uint32_t first. Found
  by OctoSmith seed 5849 on the board; right on the host, and in every release.
- **printf's other verbs print a struct as fmt does**: `%d`, `%x`, `%X`, `%o`,
  `%b`, `%c`, `%U`, `%s`, `%q`, `%t` and the float verbs apply to every field in
  turn, through nested structs, arrays and slices, with a flag, a width and a
  precision -- `%x` of Pt{5, -12} is "{5 -c}", `%+d` "{+5 -12}" -- and to a slice
  or an array of structs; a byte slice or a row of bytes under %s, %x, %X and %q is
  one text. Each was "%d wants an integer, not main.Pt". A field the verb does not
  print is refused at compile time, where fmt writes its complaint, as a top-level
  one is. And `%5v` of a struct with a field of a defined type over a number or a
  string was refused, "%v wants an integer, not R".
- **Another package's variable or constant called is checked**: `lib.Half(a, b)`
  of a constant, `lib.V(1)` of an int, an array, a struct or an interface was taken
  in every position, a value, a statement, `defer` and `go`, and a function
  variable's arguments, `lib.Hook("x")` for a `func(int) int`, were asked nothing;
  in one package both were refused. A variable of an interface type written out,
  `var i interface{}`, called was taken in one package too.
- **A constant divided by a constant zero is refused wherever it stands**: `_ = 64
  / 0`, `i < N/0`, `f(N % Z)`, `6.0 / 0` and `lib.N / 0` were taken outside a
  constant declaration and an array length, the folder's report standing only
  there.
- **A call returning an array may be appended, sent and stored through a
  pointer**: `append(rows, mk())`, `ch <- mk()`, `case ch <- mk():` and `*p = mk()`
  were refused, "must be bound to a variable first"; the call writes into a
  temporary ahead of the statement, the slice, the channel and the pointer
  evaluated before it as Go evaluates them.
- **An embedded field of a predeclared type, `struct{ int }`, is said to be not
  supported yet**, as the spec has it, where it was "undefined: int".
- **A header's step asks what a statement's does**: a shift assignment by what is
  no integer, `for ...; i <<= true` or an if's or a switch's `x >>= f` of a float,
  and a division by a constant zero, `for ...; i /= 0`, were taken in a for clause's
  post and an if's or a switch's init, where the statement refused them; and an
  element store into a numeric constant, `K[0] = 1`, `K[0] += 1`, `K[0]++`, was
  taken anywhere.
- **A struct literal holding an array element that is no literal may stand as a
  value**: `take(R{1, la})`, `takep(&R{2, mk()})` and `R{1, la}.s[1]` were refused,
  "bind the literal to a variable first", where the same literal bound to a
  variable built; it is a temporary declared ahead of the statement, with the
  copies C cannot put in an initializer after it. Beside it, two older faults: a
  literal standing in a call inside a declaration's initializer, `x := take(R{5,
  la})`, sent its copy to `x.s` of an int x, a C error on the host; and a call
  filling an array element ran after the elements written after it, `R{mk(), g}`
  reading g before mk changed it, where Go's compiler and every other position here
  read it after.
- **Three mistakes Go refuses are refused**: a call's result of no Kind -- an
  array, a struct, a pointer -- into a variable of another type of no Kind in a
  destructured assignment, `p, n = two()` for a `*U` p and a `U` result, also
  where `:=` assigns an existing p, and an array of another length or of another
  defined type; a constant of a FLOAT type as an array length or a make length,
  `[F]int` and `make([]int, 1, F)` for a `const F float32 = 4`; and anything asked
  of a range value over a SLICE literal, which had no type, so `n[0]` of an int and
  `var s string = n` were taken.
- **A call returning an array may stand in a multiple assignment**: `a, b :=
  mk(1), mk(2)`, `x, y = u256.From(0), u256.From(1)` and `n, a = 1, mk(3)` were
  refused, "cannot infer the type of a value in a multiple assignment" with no
  position, where each call on a line of its own built; and a list declared with
  an array type, `var p, q [2]int = mk(1), mk(2)`, was "not supported yet". Each
  call writes its array into a temporary in its turn, and a list declaration is
  the single declaration name by name. The refusal names its line now.
- **`switch v := v.(type)` builds for the host as for the target**: each clause
  declared v from the operand v, `Sq* v = (Sq*)v.data;`, which C reads as the
  new v; the target's compiler resolved the name outside it and printed what Go
  prints, the host's refused it. The operand is bound to a temporary first.
- **A goroutine's stack is what it needs**: every slot was 256 longs unless
  `--gostack` said otherwise, and a goroutine holding a table of 512 bytes in a
  local ran past it, writing over whatever lay beyond -- another goroutine's slot
  -- and said so, "goroutine stack overflow", only when it ended, if it ended. The
  build reads each goroutine's deepest stack off the backend's listing, its frames
  and calls, and compiles again with slots that hold it where the 256 do not, every
  slot the deepest goroutine's size. A goroutine recursing through its own calls is
  not measured; an explicit `--gostack` is taken as asked. A goroutine needing more
  than the largest slot, 8192 longs, is refused and named, where a slot capped at
  that size would have been overrun in silence.
- **A package array with its type written may hold what is no constant**: `var
  ga [2]int = [2]int{gx, 1}` and `var gb [2]P = [2]P{{1, gy}}` were refused by
  the target's C compiler, "global initializers ... must be constant", as a fault
  of ogo's; they are filled where the package is initialized, as the same lines
  with the type left out were.
- **An array of rows of rows given fewer rows than its length builds for the
  target**: `var cube = [255][2]Row{{{1, 2}, {3, 4}}}` was refused, "Internal
  compiler error, expected initializer list", the rows left out being written as
  one brace where the target needs one per rank.
- **A table of functions in a package variable is data**: `var handlers =
  [4]Handler{a, b}` with its type left out was copied in at package
  initialization from a local of the whole table, which at 65535 entries was 256
  KB of stack and a store instruction an entry, past what a call reaches -- a
  refusal the build called a fault of ogo's.

- **An increment of a target holding a 64-bit cast builds for the target**:
  `hist[v>>k]++` of a byte v and `h[int(ll&3)]++` were refused by the target's C
  compiler, "bad cast of expression", as a fault of ogo's -- a shift past a
  byte's width goes to a helper taking a 64-bit count, and the backend refuses
  `++` of a target with such a cast in it (doc/incdec-64-cast.c). An increment
  of any target but a plain name or field path is written as `+= 1`.

### Behaviour changes

- **A program ends as Go's does, every cog with it**: an unrecovered panic on any
  cog stops every cog -- the program's goroutines and any driver a Spin2 object
  started -- where it stopped the panicking cog alone and the others ran on,
  `main` included; and a return from `main` stops every cog too, where the
  target's startup code stopped main's own and left the goroutines running, which
  specs.go had promised otherwise and the host never did. A stopped cog releases
  its pins and holds its smart pins in reset, measured on a P2-EDGE, so a program
  that has ended leaves the pins as a reset does. `--release` still reboots. A
  program meant to run its cogs on after main is done blocks main, `select {}`.
  `ogo test` reports a panic at once, "a panic stopped the board", where a
  panic in a test's goroutine left the runner to wait out its timeout.
- **A range over an address of anything but an array is refused**, as Go
  refuses it: `for i := range &m.Len` of a uint8 was taken and ranged as the
  integer the address points at, the address's Kind being its pointee's to the
  rule that asked.
- **An array bound naming another package's unexported constant says so**:
  `[lib.n]int` was "non-constant array bound", where every other position said
  "cannot refer to unexported name lib.n".
- **`switch _ := x.(type)` is refused**, as Go refuses it: "no new variables on
  left side of :=".
- **A type switch on a variable that is no interface, and `.(type)` outside a
  type switch, are refused by the checker in Go's terms**: "v (variable of type
  int) is not an interface" and "use of .(type) outside type switch". The
  emitter refused both before, in its own words.
- **A program whose main stack does not fit in Hub RAM is refused**: `var big
  [140000]int` in `main` built, and ran its stack past the top of Hub RAM in
  silence. The build reads main's deepest stack off the listing as it does a
  goroutine's, and a program whose stack and image together exceed 512 KB is told
  it does not fit.

### Toolchain

- **The C backend is regenerated at spin2cpp's master of 2026-10-05**, which
  carries upstream's fixes of the mixed-sign typing (flexprop#114) and of an octal
  escape past three digits (#115), both worked around in the emitter before, and a
  second fix of ours, carried ahead of upstream: the CORDIC reordering pass took a
  conditional move for a definition of its register and moved a maximum's past
  the code computing a multiplication's operand, so a value computed before the
  multiplication read as one computed after it -- `d` printed 119 for 142 in
  doc/cordic-reorder-conditional-move.c, and fuzzer seed 6978 counted a call
  twice; silent, wherever inlined code met a QMUL or a QDIV. The five platforms'
  backends compile the reproducers, the run cases and 400 fuzzer programs exactly
  as a native build of the same backend does.
- **`ogo smith` converts a value between sized types**: a block's fold expression is
  converted to another of the sized kinds, half the time with an operation in that
  kind after it, and folded into the checksum -- a narrowing from 64 bits, a change
  of sign at one width and a widening other than to int64 had been in no generated
  program.
- **`ogo smith` widens a value to 64 bits**: a narrower block's fold expression is
  converted to int64 or uint64 and its high word folded into the checksum, a zero
  constant on its left three times in four -- in every uint32 block and one in two
  of the others. No generated program had widened an expression; the first board
  run of the new shape found the `uint64(x) >> 32` fault above, and a sweep had
  found the zero-left one only by a shift count's accident. It draws from a source
  of its own, so the rest of each seed's program is what it was.
- **A goroutine's stack bound follows its interface calls**: a call through an
  interface's table was taken to reach every function whose address the program
  takes, so a goroutine calling one was charged the deepest of all of them -- p2-11's
  disk cog the PDP-11 device methods it never calls, 809 longs a slot. It reaches
  the functions the tables hold in its slot now, read off the C, and the listing has
  to agree; every other call through a pointer keeps the wide bound. p2-11's slots
  are 579 longs, its binary 6 KB smaller.
- **A program whose code lies past what a call reaches is told it does not fit
  Hub RAM**, as one past 512 KB of data was: the assembler's "Operand for call is
  out of range" had been reported as a fault of ogo's.

## v0.49.1

### Fixed

- **A function value from a table in a package variable is not nil on the
  board**: `if h != nil { h(x) }` skipped the call and `h == nil` printed true for
  every function a static initializer named -- `var table [3]H = [3]H{inc, nil,
  dbl}`, a slice literal of functions, an array of structs with a function field
  -- and since v0.49.0 a call through such a value panicked with "nil pointer
  dereference". The target's C compiler compares a function pointer through a
  helper that reads the memory at it, and stores a function named statically as an
  index that, read as an address, is address 0 (doc/funcptr-compare-nil.c). Every
  nil test of a function value is a test of its word now. Right on the host in
  every release.

## v0.49.0

### Language

- **A literal of a defined array or slice type may be read through a suffix**:
  `Taps{1, 2, 3}[2]`, `Taps{1, 2, 3}.First()`, `IS{1, 2, 3}[1:].Sum()`, another
  package's `filt.Taps{...}.Sum()`, as an argument and in a printf. Each was "this
  form is not supported yet"; the bracketed `[3]int{...}[1]` and a struct
  literal's chain worked already. (A statement that BEGINS with such a literal is
  still a syntax error.)
- **A channel prints**: `println(ch)` writes its address, `0x0` for nil, and `%v`
  writes it or `<nil>`, as for a function value. Both were refused, "cannot print
  a value of type ogo_chan_int", where a channel field of a struct printed already.
- **A type assertion may stand in the middle of a chain on any operand**:
  `h.i.(*T).s`, `xs[i].(*T).n += 3`, `pick().(*T).bump()`, `&h.i.(*T).n`, and as
  a store's target or a deferred call's argument. Only an assertion on a name could
  be followed by more steps; every other was refused, "h.i has no field" or
  "unsupported call in expression". What comes before the assertion is evaluated
  once.
- **panic takes any value Go's runtime can write**, not only a string: `panic(err)`
  writes the error's `Error()`, and a Stringer its `String()`, asked of what an
  interface holds; a number or a bool is written as `print` writes it, inside its
  type's name for a defined type (`panic: main.Code(8)`, `main.Name("x")`); a
  pointer, a channel or a function as its type and address, `(*main.P) 0x1f8`; and
  an interface holding nothing as `runtime error: panic called with nil argument`.
  The value is evaluated before anything is written. Each was refused, "panic is
  supported only with a string argument yet" -- `panic(err)` above all. A struct,
  an array and a slice, of which Go writes only the address of a copy, are refused.
- **A conversion of a constant to a string or a bool type is a constant**:
  `const a = Name("ab")`, `string('é')`, `Flag(true)`, `len(Name("abc"))` as an
  array bound, and `Name("q") + "r"` folded. Each was "Name is not a constant", or
  refused as a run-time concatenation. And `&&` and `||` of boolean constants are
  constants too, folded with Go's precedences.
- **A method may be called on a parenthesised receive as a statement**:
  `(<-pc).set(7)` and `(<-in).show()` were "unsupported call target", where the
  same call as a value worked.
- **A method of several results may be called on a literal**: `_, ok =
  M{{1, 2}, {3, 4}}.Inv()`, `n, gt := P{3, 1}.Two()` and `a, b := L{7, 8,
  9}.Two()`, for an array, a struct and a slice literal. Each was "multiple assignment
  requires a single function call on the right-hand side".
- **A method on another package's call returning an array**: `t :=
  lib.IdentMx().T()` and a field given `lib.IdentMx().T().T()` were "cannot infer
  a type" and "an element of a [2][2]int literal must be a literal, an array value
  or a call returning one".
- **A method of several results on a literal forwards its results**:
  `take2(P{1, 2}.Two())`, `return M{{1, 2}, {3, 4}}.Two()` and `n, ok :=
  (&P{3, 4}).Two()` build, and so does `n, ok := lib.C(3).Two()` for another
  package's type. The first was refused as an argument short, the others by the
  emitter.
- **A method of an interface reached by a call is called in every position**:
  `get().Read()`, `x, ok := get().Read()`, `return get().Read()`,
  `take(get().Read())`, `a := get().Arr()`, `geth().r.Read()` and `go
  get().Run(done)`, for a `get() Reader`, were "cannot infer a type",
  "multiple-assignment target/result count mismatch", "unsupported call in
  expression" and "type Reader has no method Run". What the call returns is
  evaluated once.

### Fixed

- **A program calling its own `main` initializes its packages once**: `go main()`
  or a call of `main` ran every package variable's initializer again, in silence
  on the board, and did not build for the host.
- **A conversion of a constant to another package's type is a constant**: `const
  c = lib.Perm(1) << 3` was "lib.Perm is not a constant", and an overflow of one,
  `lib.Perm(0xFFFF) << 12`, was asked nothing.
- **A literal of an array larger than Hub RAM is refused in those terms**: `x :=
  [2147483647][2]int{{1, 2}}` ran the compiler out of memory.
- **Constant operands leading a level are computed as Go computes them**:
  `100000 * 100000 % v` for a uint64 v printed 38 for Go's 60, `1 << 40 % v` 0 for
  16, and `2000000000 + 2000000000 + i` overflowed for an int64 i: C computed the
  constant product, shift or sum in `int`. Silent on the board in every release,
  `1<<40 % big` 4776 for Go's 1099511627776.
- **A range key the body writes is the iteration's own**: `for i := range s { i
  *= 5 }` ended the loop early, and `for w, _ := range s { for w != 0 { w &= w - 1
  } }` never ended, the key being the loop's counter. Go's is a variable of each
  iteration. Silent in every release.
- **A `continue` in a select clause continues the loop around the select**: it
  continued the select's own polling, and the rest of the loop's body ran. Silent
  in every release.
- **A defer in a select clause runs only where its clause was chosen**, and one a
  `goto` jumps over not at all: each was called at the return regardless, with its
  arguments zero.
- **printf of an array of Stringers reads the arguments after it first**, as Go
  does: `printf("%v %d", arr, calls)` for a `[3]Temp` read calls after the three
  String() calls had changed it. A slice was right.
- **A call through a nil function value panics**, "nil pointer dereference", as
  Go's does -- through a variable, a field, an element, a call's result, deferred
  (at the return) and started on a cog (on the cog). It jumped to address zero.
- **An element of a table of 64-bit integers indexed by a variable is read and
  written right on the board.** `r[i][j] = v` and `x := r[i][j]` for an `[N][M]int64`
  or `uint64` of two dimensions or more lost the store and read garbage on the P2,
  in silence, wherever the row index was checked -- which a checked build does for
  every index that is not a constant: the target's compiler gets such an element
  wrong when its row index holds a call, and the bound check is one
  (doc/wide-row-call-index.c). A Kalman filter over 2x2 matrices of Q16.16 printed
  zeros on the board where the host and Go agreed. Such a row is indexed through
  its first element's address now. Every release had it.
- **A method of several results called through an interface as a statement
  builds**: `r.Read()` for a `Read() (byte, bool)` went out without the storage
  its results are written into -- "too few arguments" from the host's compiler and
  "Bad number of parameters" from the target's -- and `rs[i].Read()` and
  `h.r.Read()` were refused. `get().Arr()` as a statement called get twice.
- **A package slice literal whose elements call builds**: `var xs = []int{f(1),
  f(2), f(3)}` and `var curve = []Point{{FromInt(0), FromInt(10)}, ...}` named
  temporaries no C declared, where the calls were bound to keep their order.
- **A struct holding an array of no elements builds**: a struct leading with one,
  `type Outer struct{ Base; n int }` for a `type Base [0]struct{ id int }`, was
  zeroed as `{0}`, which the target refuses ("Cannot handle memref of size 0") and
  the host's compiler too, and a literal of a struct holding one wrote it `{0}`, an
  element it does not have. (An array of no SCALAR elements, `_ [0]func()`, still
  draws a warning from the target's compiler, which `ogo build` refuses.)
- **A struct parameter or receiver named like one of its own members builds for
  the target**: `func (n Named) String() string { return n.n }` over a string
  field n, or `func (t T) Get() In { return t.t }`, was refused by the target's
  compiler about the generated C, "Expecting identifier after '.'"
  (doc/param-named-like-member.c), wherever the member is a string, a slice, a
  struct or an interface. Such a parameter is received under another name and
  copied into one of its own name on entry.
- **A method value of a local is refused wherever it stands**, as its declaration
  was: as an argument, a print argument, a field, an element, a deferred call's
  argument or a typed declaration it reached the emitter, whose lifted function
  named the local where it is no name -- or, where a package variable of the name
  was in scope, bound THAT, `gm := M{}; var th thunk = gm.tick` calling tick on the
  package's gm in silence.
- **An array given fewer elements than its length builds for the target**: a local
  array of structs, strings or interfaces, `[3]S{{1, 2}}`, and any array of rows,
  `var font = [256][7]byte{...}` with fewer rows, were refused by the target's C
  compiler, "Expected multiple values" and "Internal compiler error, expected
  initializer list". The rest is written out as zeros.
- **A deferred call of another package's function taking an interface**, `defer
  lib.Show(&g, 1)`, captures the argument as the interface value; it was captured
  as the pointer and refused by every C compiler.
- **A division by a negative constant is no call**: `x / -129` took the guarded
  helper `x / (-129)` did not, and of an int64 it passed the constant as one word
  where two are wanted, "Bad number of parameters", which the build refuses. A
  constant divisor of -1 of a 64-bit type is spelled `-1LL`.
- **An index or a slice bound of 64 bits is checked whole**: `xs[u]` and `s[v:]`
  for an int64 or uint64 `u`, `v` went to the bound check as an int, so an index
  past 2^31 was cut to its low word and read the element there where Go panics,
  and on the target an index EXPRESSION of 64 bits, `digits[u % base]`, was passed
  to the check as two words -- "Bad number of parameters", which the build refuses
  since. Both panic as Go does now.
- **A `make` length is asked against its capacity**: `make([]int, n, 8)` for an n
  of 20 made a slice of 20 over a backing of 8, read and written past its end, and
  an n of -1 a length of -1, in silence. It panics as Go does, "makeslice: len out
  of range"; only a constant length had been asked.
- **A variable of another package whose type is a THIRD package's is that type**:
  `var ErrShort = &bits.Error{...}` in package lz was read from main as a
  `*lz.Error`, of no package, so `var e error = lz.ErrShort` and `err ==
  lz.ErrShort` were refused, "does not implement error" -- the sentinel idiom with
  the error type in a package of its own. Where main does not import bits, the
  type is resolved through lz's import of it.
- **A method called on a parenthesised call or receive evaluates its receiver
  before its arguments**: `(get()).add(<-in)`, `(<-in).add(<-in)` and
  `(markT(3)).add(mark(4))` ran the argument first, silently wrong on the host and
  the board alike; written without the parentheses, `get().add(<-in)`, the order
  was right.
- **A constant shifted by a TYPED count is of its left operand's type**: `const
  ClassErr = 15 << classShift` for a `const classShift int16` was typed int16, and
  `id == ClassErr` for an ID was refused, "mismatched types ID and int16".
- **A type named through what is no package no longer crashes the compiler**:
  `func show(r int32.Report)` and `var x string.T` panicked in the checker; it is
  "int32.Report is not a type", as Go says.
- **A float constant shifted by a constant count is an integer constant**, as Go
  has it: `const c = 2.0 << 2` and `x := 2.0 << 2` are the int 8, `var g uint64 =
  1.0 << 40` is 2^40, and `2.0 << 2 + 0.5` is a float again. The first two were
  refused, "operator << not defined on float" and "shifted operand 2.0 (type
  float64) must be integer"; a package variable from one did not build, and the
  wide one was a run-time shift of an int.
- **`len` and `cap` Go makes a constant build wherever they stand**: `n ==
  len([2]int{})`, `if n == len([3]int{})`, `n - cap([2][3]int{})` were "len is only
  supported for strings, arrays and slices yet" -- only the constant folder had
  recorded their value for the emitter.
- **A whole float constant is taken where an integer is wanted**, as Go takes it:
  `const K = 2.0` as an array's length, `[K]int`, as a literal's key, `[3]int{K:
  5}`, and in `len([K]int{})`, a constant. The length was "invalid array bound",
  the key was refused by the emitter, and len was no constant.
- **A typed integer constant written as a float builds**: `const Two int16 = 2.0`
  kept the float value, and an index by it, an array bound or a shift count
  crashed the compiler. Its value is the integer its type says.
- **A send to a channel field of an element of a slice from `make` builds**: `ws :=
  make([]W, 1); ws[0].done <- true` was refused, "cannot send to non-channel".
- **A method called on a typed constant's method result builds**:
  `Two.Add(One).Int()` for a `const Two Q` was "type int64 has no method Int".
- **`print` and `println` of several arguments print each as it prints alone.**
  Packed into one `printf`, every argument that was no string and no slice or
  array VARIABLE went out under `%d`: a nil pointer or function printed `0` for
  Go's `0x0`, an interface a word of itself for `(0x0,0x0)`, and an array FIELD,
  element, literal or a call's field its address -- `println(1, h.a, 2)` printed
  `1 26412 2` on a P2-EDGE for `1 [0 7] 2` -- in silence, deferred too. A struct
  among them, which Go refuses, printed a word of itself; it is refused, as it was
  alone.
- **A variable named like its type is the variable, and its type the type**, as Go
  has it: `func (level level) up() level`, `func take(reading reading, cb cb)`,
  `var buf buf`. The type was looked up by its name where the variable is used,
  which is the variable: the result type named like the receiver was "level is not
  a type", `level.up()` "type level has no method up", the call `cb(2)` a
  conversion to the type, and every rule asked of such a variable's struct or
  array type answered nothing -- `reading + 1`, `reading.v = "s"` and `var x int =
  reading` were taken.
- **`(*uint32)(blk.Addr(0))` builds**, where `Addr` is a method of another
  package's type returning `unsafe.Pointer`: the result was read as a type of the
  method's package, `hub.Pointer`, and the conversion refused. And `var n int =
  blk.Addr(0)` is refused, as the function form `hub.Addr(0)` was.
- **A function, a variable, a parameter or a type the program names like a
  builtin is the program's**, as Go has it: `func len(s string) int`, a parameter
  `max func(int, int) int`, `var min = func(a, b int) int {...}`, a local `make :=
  func(...)`. The emitter dispatched a call by the name alone, so `len("abc")` was
  folded to 3 for a `len` returning 99, a parameter `max` and a package variable
  `min` called the builtins, a package variable `append` panicked "out of
  capacity", and a program's own `println` printed its argument -- all in silence,
  on the host and on a P2-EDGE -- and others did not build: a program's own
  `make`, a parameter `print`, a function `panic` with a result, a `printf` of its
  own. The lifetime rules ask the same: a program's own `copy` or `print` keeping
  its pointer argument was taken for the builtin, keeping nothing.
- **A function, a parameter or a variable the program names like a predeclared
  type or constant is the program's too**: `func int8() int` called as `int8()`
  was a conversion of its result, 44 for 300, `func bool() int` a bool printed
  `true`, and a parameter or a variable named `true` or `false` was the constant,
  `f(14)` 3 for 42 -- in silence on a P2-EDGE. A function named `string`, `any` or
  `error` did not build.
- **A type the program names like a predeclared one is the program's**: `type
  Builder struct {...}` -- a frame builder's, say -- had every method refused,
  "type Builder has no method Put", in its own package and as `lib.Builder` from
  another; and `type uintptr int16` was written as C's `uintptr_t`, so `z <<= 3`
  was 131064 for Go's -8, in silence on a P2-EDGE.
- **A method may be declared on an alias of a type defined in the package**:
  `type A = B; func (a A) m()` is B's m, as Go has it. It was refused, "invalid
  receiver type A (A is an alias)". On an alias of a predeclared or another
  package's type it is refused in Go's words, "cannot define new methods on
  non-local type".
- **A package variable may name a method declared below it**: `var f =
  (*B).get`, a table of method expressions `[2]h{(*B).get, (*B).twice}`, a
  method value `o.get`, a method's result `gb.square()`, and an interface value
  whose methods come later were refused -- "(*B).get undefined", "type B has no
  method square" -- methods having been attached to their types in source order,
  with the initializers. Go takes declarations in any order.
- **A function literal capturing a variable is refused once, as it should be**:
  a later use of the captured name was reported "undefined", and an enclosing
  literal's own capture of it said "undefined: k" instead of what it is.
- **A package struct literal may take an array from a variable, a row or a
  call**: `var cfg = Cfg{id: 2, pins: defPins}`, `Cfg{pins: grid[1]}`,
  `Cfg{pins: mk()}` -- how a board's table is put together -- were refused, "a
  [3]int value cannot be an element of a literal written here"; and a package
  slice literal of such structs or of arrays computed at run time, `[]Cfg{{pins:
  defPins}, src}`, `[][3]int{late, grid[1]}`, was refused as "not constant".
- **A package array typed by a call's result may be declared below its users**:
  `var late = mk(4)` was no array to `var cfg = Cfg{pins: late}`, `var n =
  len(late)` or `var s = late[1:]` above it, each refused, where Go takes package
  declarations in any order.
- **A package struct holding an array, initialized at run time, builds for the
  target**: `var g = mkGrid(4)` for a struct with a `[2][3]int` field was written
  `static Grid g = {0};`, which the target's compiler refused, "Internal compiler
  error, expected initializer list"; such a variable is declared bare now, C
  zeroing it.
- **Several results from another package are the types it declares**: `n, err :=
  lib.Two()` gave `err` the type "lib.error", which no rule took for an
  interface -- passing it to a function taking an `error` was refused, "write
  &err". A single result had it right.
- **A call of several results through another package's variable builds**: `n,
  err := lib.Fn()` for a function variable, `lib.V.Get()` for a method of one,
  `lib.Fns[1]()` and `lib.V.F()`, in a multiple assignment, a header, a return
  forwarding them and an argument list they are, were refused, "target/result
  count mismatch", or rejected by the C compiler.
- **A value read off another package of a universe type is of that type**: a
  range value over another package's `[]error`, a receive from its `chan error`,
  and its variable of type `any` passed as one were of types "lib.error" and
  "lib.any", which no rule took for an interface.
- **A package slice initialized to nil builds**: `var V []int = nil` was refused,
  and `var V L = nil` for a defined slice type did not build.
- **A function element's several results are forwarded**: `return tab[i]()` and
  `take(tab[i]())` for a slice, an array, a field or a pointer to an array of
  functions of several results did not build; only `a, b := tab[i]()` did.
- **A message about a value of type `error` says `error`**, and one about an
  interface written out spells its methods' signatures: it said `interface{
  Error() }`.
- **A literal of another package's defined slice type is of that type**:
  `xs := lib.Ints{5, 2, 9}` was a plain `[]int`, so `xs.Len()` was "unknown
  package xs", `&xs` went into no interface, and `%T` printed `[]int`; with the
  type written, `var xs lib.Ints = lib.Ints{1, 2}`, the literal's elements were
  written into the slice header. An argument, a field, an assignment, a range, a
  `len` and a `%v` of one were refused. The one-package spelling was right.
- **`make` of another package's defined slice type builds**: `make(lib.Ints, n)`
  was refused, "dynamic allocation not supported", where `make(Ints, n)` and
  `make([]int, n)` were taken.
- **A keyed literal of a defined slice type builds with its type written**: `var l
  L = L{3: 1}` was "a composite literal key must be a field name".
- **NewBuilder works in a library package**: `sb := NewBuilder(buf[:])` anywhere
  but the main package was "cannot infer a type for the declaration of sb".
- **A failed type assertion panics in Go's words**: `interface conversion:
  interface {} is *main.U, not *main.T`, naming the dynamic type the value held (or
  nil), and for an interface target `*main.T is not main.Namer: missing method
  Name`. It said `interface{} is not *T`, naming neither what the value held nor a
  package.
- **A method called on a field of another package's struct builds, and is
  checked**: `f.ID.Node()` for an `f *lib.Frame` and a field `ID` of a `type ID
  uint16` with methods was "type uint16 has no method Node", through a parameter, a
  local or a pointer; once found, such a call's arguments and result were asked
  nothing, and `f.In.ID.Node(3)` was taken.
- **An address through a pointer a local struct holds is an address into what it
  points at**: `h := HP{&gt}; keepN = &h.p.n` was refused as the address of local
  h, by the checker and the emitter alike, wherever `h.p` pointed. What h holds
  decides now -- a package variable's address is taken, a local's refused at every
  sink -- and so it does through a slice field and a callee's parameter.
- **A string sliced out of a method receiver's field is a string**: `s :=
  p.src[i:j]; return s` was refused, "cannot use s as string value in return
  statement: it is a slice" -- a receiver's type was recorded without the scope to
  read it in, so no walk could type what it reached. With it, `!(*p)(x)` for a
  receiver of a defined function type had been read as `*p` without the call.
- **An int field read out of a struct holding a pointer argument no longer counts
  as keeping it**: `p := parser{doc: doc}` and then `fail(p.pos, msg)`, for a `fail`
  storing its int in a package variable, refused every caller passing `doc` a
  local's address -- a parser's error path. A field read holds a reference only
  where a field of that name can hold one.
- **`&&` and `||` of a defined bool type are of that type.** `x := p && q` for two
  `Flag`s was a plain bool: under `%v` it printed `false` where the Flag's
  `String()` is Go's answer, in silence, `%T` said `bool`, and `x.String()` was
  "unknown package x".
- **A boolean constant is written as its value.** `const d = "x" == "x"` was C's
  `ogo_string_eq(...)` in a static initializer, which no C compiler takes, and
  `const e = !d` at package level read another object there, which the target
  refuses.
- **A float constant negated to zero is zero, not C's negative zero.** Go's
  constants are exact and have no negative zero, so `x := -0.0` and `-zero` for a
  `const zero = 0.0` hold 0; written out they were IEEE -0, which division,
  `math.Signbit` and `math.Copysign` read: `1/x` was `-Inf` for Go's `+Inf`, in
  silence, on the host and the board -- in a declaration, an argument, a return, an
  operand (`x * -0.0`), an element, a field and a package variable alike.
- **A package variable initialized from a field of a call's result builds**:
  `var n = dev().n`, `var y [4]byte = dev().rx`, an element, a slice and an
  address of one through a pointer the call returns. Every one crashed the
  compiler, "assignment to entry in nil map", v0.48.1 too.
- **A malformed file is a diagnostic, never a crash of the compiler.** An
  unterminated literal between two declarations, a unary operator left without its
  operand (`println(1 + <-)`) and a dereferenced constant in a constant declaration
  (`const gain = step ** 3`) each crashed it with a Go panic. An unterminated
  literal is said as Go says it, "string literal not terminated" (and rune and raw
  string), and a dereferenced constant as "invalid operation: cannot indirect 3
  (untyped int constant)", which a variable's initializer had called a variable.
  Found by compiling 28,000 mutations of the test programs; `ogo fmt` crashed on
  none.
- **A store through a call's pointer written out builds**: `(*f())[i] = v`, the
  one spelling for a pointer to a slice, and `+=`, `++` and `--` the same, through
  a method's result too, `(*h.items())[0] *= 3`. They were "only assignment to a
  simple variable is supported yet". So does a pointer method on such a
  dereference as a value, `(*get()).items()`, which is `get().items()`: it was
  "cannot call pointer method".
- **A named untyped constant past 32 bits divided by a uint64 is divided
  unsigned on the target**: `big / u` and `big % u`, for a `const big =
  408166956050` and a `u` of 2^64-1, were written `408166956050LL / u`, and the
  target's C compiler types such an operation by its left operand, so it divided
  signed and printed 2^64 - big where Go prints 0, in silence and on the board
  only. A literal was right; a name, another package's, an iota and a
  parenthesised expression of them were not, nor a constant past the int64s, `1 <<
  63`, in any spelling. Found by the fuzzer on the board (seed 3298); v0.48.1 has
  it.
- **`ogo test --gostack` is taken**, as `ogo help test` said it was: it was
  "unknown flag".
- **A comparison or an `&&` chain discarded by a blank assignment builds**, `_ =
  f() == g()`: the cast bound to the left operand alone, so the target refused an
  integer comparison ("Expected integer type for parameter of comparison") and
  warned about a pointer one. So does a discarded value holding a composite
  literal, `_ = gs == S{1, 2}`, `_ = &S{1, 2}`, `_ = A{1, 2, 3}`, `_ = L(nil)`:
  the target refuses a compound literal under a cast to void, "Internal error, asm
  code cannot handle assignment" (doc/void-cast-compound-literal.c), and such a
  value is bound to a temporary first.
- **Two interface values of different types compare as Go compares them**, by
  dynamic type and value: `s == p` for a `Sensor` and a `Probe` holding the same
  pointer was false, the two being compared by tables of their own -- on a P2-EDGE
  with only a warning, "incompatible types in comparison", which `ogo build`
  passes on -- and it did not build for the host. Both orders, a switch's tag and
  its cases, the empty interface and `error`.
- **Another package's exported variable of an unexported type goes into an
  interface**: `var ErrBusy = &errBusy{}`, the sentinel idiom, compared with an
  `error` or stored in one -- a declaration, an assignment, an argument, a return,
  a literal, a field, a send -- was refused, "lib.errBusy does not implement error
  (missing method Error)".
- **An interface value is widened to another interface whatever else implements
  the first**: `var n Named = p` for a `Probe` p did not build where some type
  implementing `Probe` was never stored in one.
- **nil converts to a defined slice, function or channel type**, `L(nil)`, as Go
  converts it: it was "cannot convert to L". Measured on a P2-EDGE.
- **A deferred call through another package's variable is evaluated where the
  `defer` stands**, as Go evaluates it. A function held by a field of the variable,
  or a value-receiver method of the variable or of its element, was read at the
  return instead, so a store between the two changed what ran, in silence: `defer
  lib.B.Fr(2)`, for a field holding a function with a result, followed by
  `lib.B.Fr = other` called `other`, and `defer lib.B.Show()` followed by `lib.B.N
  = 7` showed 7. Measured on a P2-EDGE: 49 and 67 where Go prints 42 and 65. A
  field holding a function with no result, `defer lib.B.F(1)`, and an element of
  another package's array of functions, `defer lib.Arr[1](3)`, were refused, and
  work now.
- **A goroutine can be started on another package's variable**: its method, `go
  lib.C.Add(x)`, a function its field holds, `go lib.B.F(1)`, and an element of it,
  `go lib.Arr[0](3)` and `go lib.Bs[0].Tell()`, each read at the `go` statement.
  They were "unsupported receiver in a go statement".
- **A pointer method on a parenthesised element or field**, `(xs[0]).Inc(1)` and
  `(h.c).Inc(1)`, is called as Go calls it, on the element or the field: it was
  "cannot call pointer method", and as a statement, deferred or started on a cog,
  "unsupported call target". A method keeping its receiver is refused there as on
  the chain written without the parentheses.
- **A method value of a package variable of another package's type**, `inc :=
  mc.Add` for a `var mc lib.Counter`, is taken as the same form of a type of this
  package is: a pointer-receiver method of a package-level variable that is no
  pointer, its receiver bound at compile time. It was refused, "type lib.Counter
  has no field Add".

### Behaviour changes

- **A function literal with results must end in a terminating statement**, as a
  declared function must: `func(n int) int { if n > 0 { return 1 } }` and even
  `func() int { }` were taken, and their C fell off the end with whatever the
  result register held.
- **A compound division by a constant zero is refused**, as the binary one is:
  `y %= 0`, `y /= N - N`, `h.n %= (1 >> 33)`. Each divided by zero at run time.
- **A value of a defined type that an operation, a conversion or a call made goes
  into no interface**, as a variable does not: `var a any = y + 1`, `take(Y(3))`,
  `take(mk())` for a `type Y int`. An argument reached the C compiler as the
  value where the interface's two words were wanted. And a variable in
  parentheses, `take((v))`, is the variable to the rule.
- **A unary operator on what a pointer to a pointer points at is refused**: `-*pp`
  for a `pp **P` negated an address.
- **A value two steps or more from its variable has its type**: `var x Q2 =
  m[0][1]` for an element `Q` of a `type M [2][2]Q`, `take(h.k[0])`, `w.in.v` where
  another defined type of the same kind is wanted are refused, as one step away
  always was.
- **The arguments of a method of another package's type are counted and typed when
  it is called on an element of that package's array type or on a conversion**:
  `dk[1].Mul()`, `m[0][1].Mul(1, 2)` and `lib.Q(3).Mul()` were taken, and the
  element of a defined array of arrays through an operation, `(-m[0][1]).Mul()`,
  in one package too.
- **A method of several results called on a literal is counted**: `_ = P{1,
  2}.Two()`, `take(L{1, 2}.Two())` and a typed assignment from one are refused as
  Go refuses them. And a call of several results is no single value of a return,
  `return two()` from a function of one result: the checker says so, where the
  emitter did, or for a call on a literal nobody.
- **A call's result of no Kind goes into no variable or parameter of one**: `x, ok
  = inv()` for an int x and an array, struct, slice, pointer, function or channel
  result, and `take(inv())` for an int parameter, are refused; only the results of
  a Kind were compared.
- **A slice, an array, a function or a channel whose type is written out is
  refused where an interface is wanted**, as a struct and a number are: `show(xs)`
  for a `show(v any)`, `var a any = xs`, a field, an element, a send, a return.
  Go stores a copy, and an interface holds a pointer here: write `&xs`. Only the
  declaration was refused before, by the emitter; every other position reached the
  C compiler.
- **A call's result of a predeclared type into an interface is refused** as a
  variable of one is, an interface holding a pointer here: `takeAny(three())` and
  `return g.Len()` for an `any` were taken, and their C refused.
- **A call of several results is no operand of a comparison**, `h.Pop() > 1` and
  `lib.Pair() == 1`, as it was none of an arithmetic operator already; and **a
  shift count of a typed float is refused**, `0x80 >> float64(k)` and `x >>= f`,
  where only a constant count was asked; so is a compound shift by nil, a bool or
  a string, `crc <<= true`, which the binary form refused already. Each was taken.
- **An address is no operand of `&&` or `||`**: `&b && n > 0` and `gb = &b && gb`
  were taken, the address answered with its pointee's Kind; `!&b` and `if &b` were
  refused already.
- **A typed constant must fit its type after every operation**, as Go has it:
  `uint32(1)<<32 - 1` and `int8(100) + 50 - 60` overflow at a step whatever the
  whole comes to, and were taken; so was `(uint64(1)<<H - 1) << col` for a `const
  H = 1e3`, the constant under a shift by a variable. And **a method value is a
  function wherever it stands**: `var n int = p.can` and `return p.can` of a local
  or a value receiver were taken, the method value emitted as a function stored in
  an int.
- **A slice of a string is a string**: `s[1:]`, `K[:2]` of a constant and
  `"abc"[1:]` had no type where they stood, so `take(s[1:])` for a `[]byte`
  parameter and `var n int = s[1:]` were taken; only a variable declared from one
  was typed. And **an untyped constant in an expression a non-constant shift leaves
  to its context takes the context's type**, as Go converts it: `v & (1<<n - -1)`
  for a uint32 `v`, `var x uint8 = 1<<n + 300`, `(1<<n - 1) * -3` and a float
  spelling, `b8 + 1e3>>n`, are refused in Go's words. Only the shifted constant had
  been asked.
- **A value received from a channel reached through steps is typed**: the
  variable of a range over a channel field, an element or a call's result, `for r
  := range b.in`, `range reqs[0]`, `range getCh()`, and a receive in parentheses
  read through, `(<-b.in).ID`, `(<-<-cc).ID`, `(<-in).val()`, `(<-fs)(2)`. Each was
  asked nothing, so `var s string = r.ID` and `var x int = (<-in).S` built, and a
  range over a channel FIELD declared its variable an int index and took a second
  one. And slicing an array of a received value, `(<-in).Arr[1:]`, and calling a
  pointer method on one, `(<-in).bump()`, are refused in Go's words, a received
  value being no variable; both were taken.
- **Values going into another package's array type, variable or third-package
  type are checked**, found mutating a DSP program of three packages: the elements
  of `filt.Taps{1, true}` and a constant overflowing its element type, a pointer
  method called on such a literal, `filt.G = true` and `filt.G += true` for
  another package's variable, `t[0] = true` for a `t filt.Taps`, and a field,
  element or variable of a type from a THIRD package, `var G q15.Q` in filt, read
  or written from main -- `var x int16 = filt.G` among them, and through a field,
  an element, a literal, a method of q15's or a receive. Each was taken. A type of
  a third package is spelled as this file imports it, where it does, and as the
  package that wrote it spells it where it does not. And a value received from
  another package's channel, `var b bool = <-filt.Ci`, through its variable's
  field, an element or a call too, had no type and was put anywhere. And a chain on
  a named literal is typed, `var s
  int16 = Taps{1, 2}[0]` for a `[3]Q` refused, as is a switch on an address
  against a case of its pointee's type, `switch &k { case 3: }`; `case nil:` is
  taken there, where it was refused.
- **A float constant shifted that is no whole number is refused**, `var u uint8 =
  2.5 << 2` and `println(2.5 << 2)`, in Go's words. Both were taken. So is what a
  pointer points at where an interface is wanted, `return *P` and `take(*P)` for
  an `error` -- in Go's words where the method is on the pointer, and by design
  otherwise, an interface holding a pointer -- which built where the declaration
  was refused by the emitter; and the address of another package's pointer
  variable, `&lib.ErrX`, a pointer to a pointer, where an interface is wanted.
- **A compound assignment into a field or an element of a defined type is asked the
  type**, `r.P += n` for an `F` field and an int32 n, as a variable's was; a target
  headed by a type, a constant or a function, `R.P = 1`, `R.P++`, `K.P += 1`,
  `f.P = 1`, in Go's words; and a constant shifted by a bool or a string, `const
  One = 1 << true`. Each was taken.
- **A call with an argument missing is counted where the one argument is a slice
  of a call, `two(g()[:])`, another package's function, `two(lib.G())`, or a
  method of another package's variable**: each was taken for a call forwarding
  several results. And an element of a string literal, `"s"[0]`, is a byte where
  it stands, refused into an int32 as Go refuses it.
- **An address stored where its pointee's Kind is wanted is refused at every
  store**: `p.m = &p.n` for an int field, an element, a target reached through
  steps, a literal's field or element, a send. It was asked of a declaration, a
  variable, a return and an argument only. And a variable typed by its
  initializer's struct, array, slice, pointer or channel element called, `e :=
  r.buf[0]; e()`, is refused as one of a Kind was.
- **What a variable declared from a field's element is, is known by name**: `rt :=
  &r.routes[i]` and `b := d.blobs[n]` were typed by the walk and named by nothing,
  so `rt.h(f, f)` through a function field, `rt.nosuch()`, `rt.m(1)` of an int field
  and `return b` of a struct where an interface is wanted were taken.
- **Mistakes found mutating seventeen older domain programs are refused**: a
  conversion as the whole argument list, `child(int(j))`, with an argument
  missing; a call of several results under an operator or as a condition,
  `!strings.Cut(s, "/")` -- which built; one star too many, `**z = v`; a constant
  index past an array's length inside a `len` Go makes a constant; a method
  promoted from an embedded interface, whose result had no type; an element of
  another package's array variable, or of an array field of its struct, stored
  into, `bank.Holding[i] = uint64(x)`; a method of another package's type
  returning a slice, as a condition or a string; and the dereference of another
  package's pointer variable where an interface is wanted, `err ==
  *lib.ErrCRC`.
- **And in twelve more**: the predeclared `NewBuilder`'s argument is asked to be a
  `[]byte`, `NewBuilder(back[:])` of a `[2][80]byte` having built; an interface
  method of no result used as a value, `if data.Swap(i, j) {`; a typed constant
  declared of another type, `const Slots uint = len(names) * 2`; an append through
  a dereference, `*q = append(*q, *t)` of a struct into a `[]*Timer`; and an
  untyped constant operand its typed partner's type cannot hold, `3*MB + -129*KB`
  for a uint64 KB, folded exactly and taken where Go converts `-129` first.
- **A method value of a literal or a call's result is refused by the checker**:
  `Taps{1, 2}.Scale` of a pointer method in Go's words, and a value method,
  `P{1}.V`, `mk().V`, by design -- a method value binds the address of its
  receiver, and such a value has none. Both were the emitter's "this form is not
  supported yet".
- **A method value whose receiver is an interface value is refused in its own
  words**: `f := one.Area`, `tab[0].Area`, `use(h.s.Area)`. Go saves the interface
  value when the method value is taken, which a binding made at compile time
  cannot, as it cannot a pointer's; a function literal calling the method reads it
  at each call. It was "type Shape has no field Area", or the emitter's "cannot
  infer a type".
- **What is received from an element of an array of channels is typed**: `r :=
  <-reqs[w]`, in a select clause, a declaration and a comma-ok, and from a
  channel field, `<-h.in`, so `r.ID` into a field of another type is refused as Go
  refuses it. And a star over a channel in a send, `*ress <- v`, is refused.
- **Mutations of two domain programs, a bitmap library and a stack machine, are
  refused as Go refuses them**: a conversion to another package's defined type,
  `vm.Op(-1)`, `vm.Op(true)`, `vm.Op(nil)`, whose operand was asked nothing but
  its count; a struct field or element where an interface is wanted, `return m.f`
  for an `error` whose method is on the pointer -- refused, where Go would take
  it, by the rule that an interface holds a pointer -- which was written as a struct
  returned for the interface; a constant a switch's tag type cannot hold, `case
  2.5:` and `case 300:` on a uint8; a string's element as a target in a list,
  `b, s[0] = true, s[1:]`, and through a field, `h.name[1] = 1`, in Go's words now;
  and `nil` or a value of no Kind in a for post's compound assignment, `y += nil`.
- **A ninth sweep of mutated run cases refuses what Go refuses**: a value of a
  predeclared type where an interface is wanted, `return false` for an `error`,
  `use("")` or `use(n)` for an int n and a `Shape` -- a return of one compiled;
  a constant's address, `const K = &len("ab") + 1`, the `&` dropped; and the
  address of a function literal or of its call, `&func(k int) int {...}(9)`. The
  names declared from a method of several results reached through a chain, `v,
  err := bus.active.Read()`, are typed, and one name for such a call is refused.
  A constant where an empty interface is wanted, `var a any = 5`, is refused by the
  checker now, in the words the emitter had: an interface holds a pointer here.
- **An eighth sweep of mutated run cases refuses what Go refuses**: the
  arguments of a call leading a select clause's receive target, `case getp(1,
  2).x = <-ch:`, which were asked nothing; and the cases of a type switch on a
  value of the empty interface written out, `var e interface{}`, a field of it
  included, which were asked nothing either -- a duplicate case, and `case int:`,
  which an interface holding a pointer cannot match. And a switch on an untyped
  constant compares its cases with the constant's default type, as Go does:
  `switch 2 { case K: }` for a `const K int16` was taken.
- **A seventh sweep of mutated run cases refuses what Go refuses**: an index on a
  number as the target of `++` or of a compound assignment, `calls[0]++`, `acc[0]
  += 100`, `h.n[0]++`, which only the `=` form refused; an element of a string used
  as a string, `var s string = b[0]`, `b[0] + "y"`, `a >= b[0]`, a string case in
  a switch on `b[0]` -- it is a byte, and had no type where it stood; `range &p`
  for a slice or a struct; `append`'s result stored where a pointer or a number
  is wanted; a constant called or a number indexed in a constant declaration,
  `zero = big - big()`; and one name for a call of two results through a
  function value or a function field, `x := fv(1)`. The names declared from such a
  call, `c, ok := fv(3)`, `b, ok := pick2()(6)`, `a, b := h.f(2)`, are typed for
  every rule now.
- **A sixth sweep of mutated run cases refuses what Go refuses**: a literal of no
  Kind where one is wanted, `num([]int{1})`, `int([]int{1})`, `var s string =
  []int{1}`; a slice, an array or a function literal where an interface asking
  for methods is wanted, and a struct literal whose methods are on its pointer,
  `show(failure{})` for an `error`; a pointer conversion where a channel, a slice
  or a number is wanted, `var c chan Shape = (*Sq)(nil)`; a struct of other fields
  where an unnamed struct type is wanted; a function literal where a slice is; an
  element of the wrong type appended to a literal, `append([]int{1}, "s")`; a
  receiver of a slice, a channel or a pointer to a pointer, `func (t []T) m()`; a
  constant of a type that is no boolean, number or string, `const c *state =
  iota`; a dereference of an array, a slice or a struct, `*ni` for a `[2]*int`; one
  name for a call of two results in an `if` or `switch` header, `if ok :=
  t.get(3); ok`; a range clause storing into a field of another type, `for p.n,
  p.a = range xs`, and its index into a channel; a received array of another type,
  `case h.a = <-cha:`; nil and values of no Kind as the Builder's arguments; a
  typed constant's method result into a field of another type, `w: One.Int()`; a
  value received from a channel field of an element, `v := <-ws[0].cmd`, used as
  another type; a `continue` in a function literal called in a loop; and a
  variable only stored by a range clause, now "declared and not used". The names
  an `if` or `switch` header declares from one call, receive or assertion, `if v,
  ok := iv.(*P); ok`, and a field of a variable of an unnamed struct type are typed
  for every rule.
- **The fifth sweep's positional rows are refused, as Go refuses them**: the
  comma-ok flag of a receive stored into a struct, `r.val, r = <-ch`, in a
  statement and a select clause; a select clause receiving into a whole struct,
  `case s = <-ch:`; a number into a pointer from `&*p` or `&(*p)`; a method with no
  result used as a value at the end of a chain, `h.rows[1].Show()`; one variable for
  a PROMOTED method of two results, `x := o.Two()`; an element of the wrong type
  appended to a variable of a defined slice type, `append(xs, "a")` for a `type L
  []int`, sliced or not; a slice, an array, a function or a channel appended to a
  slice of an interface; the struct a range over a sliced literal yields used as a
  number, `range []P{...}[1:]`; the element of a variable of a defined array or
  slice type, `range b` for a `type A [4]uint16`, into an int; and a method a
  defined string or slice type lacks, called on a slice of a field of it, `u :=
  r.name[1:4]; u.Total()`.
- **A fifth sweep of mutated run cases refuses what Go refuses**: a method of a
  typed constant, `One.Add(Two, Two)`, `One.Nosuch()`; the arguments of a call
  whose method is chained, `pick(1, 1).Show()`, as a statement, deferred and
  started, and of every method past the first on a parenthesised value, `(x -
  y).Add(1).Add(2, 2)`; the Builder reached through a field, `l.sb.WriteByte(1,
  2)`, its methods' results (`sb.Reset() == "OK"`, `sb.String() == 1`) and a
  NewBuilder stored into another struct type; a call of several results among
  print's arguments, `println(1, it.Next())`; a slice where its element is wanted,
  `append(xs, xs, 1)`; `*h = 5` for a struct h; `dev().next += 3` for a pointer
  field; a case of another struct type, `case Line{}:` in a switch on a P; and a
  variable called in parentheses, `defer (q)(1)`.
- **A variable's type is asked wherever it can be known**, and what is done with
  the variable is checked: a variable from an untyped constant, from `len` or
  `cap`, or a range's index is an int, so `n := 1` then `var c C = n` for a `type C
  int` is refused as Go refuses it (a defined type was taken for anything of its
  Kind); a pointer from `&x` for an `x` of a Kind takes only a pointer, `px = "a"`
  was taken; a slice of a defined string type keeps the type, `t := gs[1:]`; and
  a variable from one call of several results is typed for the walks a chain is
  typed by, so `q, ok := decode()` then `q.h.String(b)` is the method's result. An
  embedded field filled in a literal, positionally or by name, is asked what its
  value is: `M{&e, ...}` for an embedded `E` was taken.
- **What the mutation sweeps left taken is refused, as Go refuses it** -- each was a
  C error about generated code: a builtin, a type or a function indexed (`len[0]`,
  `H[0]`, `main[0] = 255`); the address of a literal, `&1`, and an operator over an
  address, `-&a16`; `*nil`; a type or nil as a target (`int = 5`, `nil.x = 4`); a
  field of no function type called, `r.state()`; a constant as a `for` post's
  target, `"s"++`; a range over the address of what is no array, `range &gs`; the
  Builder by value where a `*Builder` is wanted, its methods' arguments
  (`sb.WriteByte("Hi")`) and an operator on it; a `[]rune` conversion where a
  `[]byte` is wanted; a `**T` into an interface asking for methods; a method's
  arguments on a literal receiver, `P{1, 2}.Scaled("s")`; a constant operation
  over two classes, `const x = 1 + "s"`, which was taken even where x was used; a
  blank package constant, `const _ = ...`, never evaluated; and `bool(1)`. And
  variables that had no type now have one, so what is done with them is asked: both
  variables of a comma-ok assertion to an interface (`ok == nil` was taken),
  package variables from one call of several results, a variable from a call of a
  call's result (`a := pick()(4)` was taken for a function), and a slice from
  `make` stored into a field.
- **A constant too big for where it stands is refused, as Go refuses it** (a third
  sweep of mutated run cases): a constant shift past Go's bound, `1 << 2000` and
  `1 << 0x80000000`, which the compiler computed exactly and ran out of memory on;
  a literal's index key no int holds, `[5]int{1 << 40: 1}`, which it laid out
  position by position, out of memory too; a key past an array's length,
  `[5]int{5: 1}`, `[5]int{4: 1, 2}`, a negative one, and one past what the target's
  512 KB of Hub RAM holds; an array length no int holds, `[1 << 40]byte`; a
  constant index no int holds, `s[0x80000000]`, and an integral float one past an
  array's length, `a[1e3]`; constant slice bounds out of order on a slice,
  `s[3:2]`, as on an array; a `make` length or capacity no int holds; a shift count
  no uint holds, `x >> 4294967296`; a constant switch tag no int holds; and a
  conversion as a `for` post's target, `int64(i)++`. And `-*p` and `^*p` have the
  pointee's Kind, so `var s string = -*xp` is refused.
- **A second sweep of run cases mutated by one token refuses what Go refuses**
  (a `*` added or dropped, a type name for another, a field for another): a
  star over a call standing as a statement, `*pf()` and `*println("x")`, and as
  a `go` or `defer` operand, `go *pf()`; `*n++` and `*n += 1` for an int n; a
  pointer conversion heading a store, `(*Row)(&c)[1] = 4` for a `*Celsius`, as
  `=`, `++` and `+=`; a range clause's `=` storing an array of another length or
  an element of another Kind, `for _, long = range [][2]int{...}` into a `[3]int`;
  an element of a literal in an operation, `[]int32{1, 2}[1] + []int{3}[0]`; a
  conversion written in parentheses, `n := (int)(f)` and `(Celsius)(t)`, which had
  no type, so what was declared from one was asked nothing; and an address as an
  index, `a[&i]`. All but the last built in silence.
- **A variable declared and not used is refused whatever another variable of its
  name does**, as Go refuses it: `calls := calls*10 + k` -- an `=` mistyped as
  `:=`, the new variable shadowing the one meant to be written -- `n := n*10 +
  len(r)` in a loop, an `x` of one block when a sibling block reads its own `x`,
  and a local of a function literal bound to a package variable. Usage was decided
  by name, so a read of any variable of the name counted for all of them, and the
  shadowing mistake Go's rule exists to catch built in silence. A read now counts
  for the variable it resolves to; `x++`, `x += 1`, `x.f = v` and `x[i] = v` count
  as uses, and a bare `x = v` does not, as in Go.
- **A store into a field reached through an embedded struct is checked**, a
  promoted one or one named by its type, in one package and across one:
  `o.n = true`, `o.Holder.n = true`, `o.q.v = true`, `pg.m = 1.5`, `w.N = true`
  for a `lib.Leaf` embedded in w's struct, `h.l.S = 1` for a field `l lib.Leaf`.
  Each was taken, and the target built `o.n = true` in silence. The walks typing a
  selector read a struct's own fields only; they follow Go's promotion now, the
  shallowest embedding that has the field.
- **A package variable's initializer is checked whatever order the variables are
  written in**: `var count = scale - "s"` above `var scale int` was taken, the
  variable below having no type yet when the one above was checked. It is
  resolved first now, as a constant always was.
- **One edit away from a valid program, each of these was taken and is refused as
  Go refuses it** (a sweep of the run cases mutated by a token, with Go as the
  oracle): nil as an index, a slice bound, a `print`/`println` argument, a `range`
  operand, a `min`/`max` operand, a switch tag and a constant; a wrong value in a
  literal elided inside another, `[2][2]int{{1, 2}, {"s", 4}}`; a store through a
  pointer conversion, `*(*int)(&x) = "s"` and `(*(*int)(&x)) = "s"`; the arguments
  of a call through a call's result or an element, `pick()(t)`, `hs[0](t)`, as a
  statement, deferred and started, and of a call whose result is read further,
  `mk(1.5).n`, `gt.bump(1.5).bump(2)`; a struct passed for a pointer to an unnamed
  struct type; `s[1].n = 2.5` for a slice from `make`; `*p += true`; a scalar into
  a slice of pointers, `h.ps[1] = m`; `%` and `^` of a float constant; `x == nil !=
  nil`; `&&` and `||` of non-bool constants; a declaration in a `for` post
  statement and a range key that is no name; and an array literal's bound that is
  no integer constant, `[true]int{1}` -- which the target built in silence.
- **A field and a method of one name are refused**, an embedded field's included,
  as Go refuses them: `type F struct{ m int }` with `func (f F) m()` was taken,
  the selector reading the field and the method unreachable.
- **A received value, and another package's variable, is asked what it is**: a
  struct, an array, a slice, a function, a channel or an interface received from
  a channel -- `if <-ch {`, `(<-fs) + 1`, `var n int = <-errs`, `!(<-as)` -- and
  another package's variable of one, `var n int = lib.G`, were taken by the
  checker where Go refuses them: 27 of 35 received cells and 19 of 35 qualified
  ones. Of nine received cells built for the target, six built a binary without
  a word -- a struct, an array, a channel and a function as a condition, a
  channel and a function as an operand.
- **A function ending in a call of the program's own `panic` is missing a
  return**, as in Go: a function, a parameter or a local named `panic` is no
  builtin, and its call terminates nothing. It was taken, and the function fell
  off its end.
- **A pointer handed back by a type assertion, or held by a variable an `if` or a
  `switch` header declares, is a pointer to what it points at**: `keepT =
  r.(*T)` for an `r` holding a local's address, a comma-ok's and a type switch's
  variable the same, and a callee keeping its parameter through `p := r.(*T)`,
  through `if p := r; ...` or through `switch p, n := r, 1; ...`, are refused as
  storing the local's address where it outlives the frame. Each was taken in
  silence, and read through after the function returned the pointer was garbage
  on the board -- 8664 for Go's 7.
- **A variable declared from a type assertion is of the asserted type whatever the
  operand is**: `v := pick().(*T)`, `v, ok := h.i.(*T)`, `xs[0].(*T)`,
  `h.get().(*T)`, `(i).(*T)`, and a field read straight off one, `i.(*T).s`. Only a
  name before the dot was read, so the variable had no type and every rule skipped
  it: `var k int = v.f` for a float field was taken, and built and ran, truncated.
- **A constant of a defined type is that type, and two defined types are two types
  in a constant expression as in any other**: `const c B = A(1)`, `const c2 = ka +
  B(2)`, `const c = A(1)` then `var x int = c`, and a predeclared conversion beside
  a defined type, `int(a) + b`, are refused as Go refuses them; so are `f && true`
  and `!f` of a defined bool type where a `bool` is wanted, and a constant `true &&
  false` stored into an int. Each was taken.
- **A function storing its parameter through a call's result keeps it**, as far as
  its callers are told: `func keep(v *int) { gethp().p = v }`, `fa()[0] = v`, the
  same in a list and in a for clause, and through a dereference of a call. Such a
  callee was taken to keep nothing, and `keep(&x)` for a local x left its address
  in package storage in silence; it is refused now, "its parameter 1 is stored
  where it outlives every frame". v0.48.1 builds the shorter forms. So are the
  rest of the ways a callee stores, each taken for none in v0.48.1: a star over a
  call, `*pq() = v`; a method on a call's result keeping its argument,
  `gethp().set(v)`; `copy` into a package slice, a call's slice or a slice
  parameter; and an element of a slice parameter, `d[0] = v`, which the call site
  decides by what it passed -- `put(gp, &x)` is refused and `put(loc[:], &x)` is
  not. A copy of bytes keeps nothing. Pointers copied into a local buffer through a
  callee, `copy(d, v)` of a `[]*int`, are refused conservatively, the summary
  having no place to say whose buffer it was.
- **An untyped constant shifted by a variable count must fit the type it takes**,
  as Go has it: `x := 408166956050 >> n` (an int), `var y uint8 = 300 >> n` and
  `var z uint8 = -1 << n` are refused, "300 (untyped int constant) overflows
  uint8". v0.48.1 built them in silence: on a P2-EDGE the first printed 18132866
  and the second 5, the constant cut to the type's width before the shift.
- **A slice expression is no assignment target**, as Go has it: `xs[1:] += 1` and
  `arr[1:]++` are refused, "cannot assign to xs[1:] (neither addressable nor a map
  index expression)". They were taken as stores into an element.
- **`ogo build`, `ogo run` and `ogo test` fail when the C backend warns about the
  C ogo wrote.** The C is meant to build without a word, and every kind of warning
  that reached a build so far was wrong code built in silence: "Redefining x",
  "Bad number of parameters", "incompatible pointer types in parameter passing",
  "incompatible types in comparison". No binary is written then; the C is kept
  beside where it would have been (`<pkg>.test.c` beside the package for `ogo
  test`), to be reported with the program, and `--allow-backend-warnings` builds as
  before. A warning about a package's own `.spin2` object is shown and passes, being
  the program's, and so does one examined and found harmless, an unused CORDIC
  operation deleted.
- **A value of another package's unexported type is checked like any other**:
  `var n int = lib.Room` for a `var Room celsius`, the same into a type of this
  package of that shape, and a struct of another type passed where the package's
  unexported one is wanted are refused, as Go refuses them. A type switch's `case
  *lib.point:` is refused as the assertion `x.(*lib.point)` was, "cannot refer to
  unexported name lib.point".
- **Two interface values compare only when one is assignable to the other**, as
  Go has it: `a == b` for an `A{M()}` and a `B{N()}`, and `case b` in a switch on
  `a`, are refused, "invalid operation: a == b (mismatched types A and B)".
  v0.48.1 built it with a warning from the target.
- **A conversion or a comparison between categories is refused**, as Go refuses
  it: a struct, an array, a slice, a function, a channel or a number converted to a
  defined array type or a defined pointer type -- `A(gs)`, `P(ga)` for a `type P
  *int` -- or to a pointer type written out, `(*int)(ch)`, of which v0.48.1 built
  19 of 30 in silence, as C casts; and a pointer compared with a struct, a channel
  or a pointer of another type, `gp == gs`, `gp == gps`, a struct literal with nil
  or with an interface, a channel with an interface asking for methods, and `nil ==
  nil`, 25 shapes the backend refused about generated C or built with a warning.
  A slice still converts to an array and to a pointer to one, and a string to a
  defined slice of bytes or runes. Refused beside them: a composite literal called,
  `S{1, 2}()`, which the backend refused about a temporary of the C, and a range over
  a struct or an interface, `for range gs`, which was taken, and with a value
  variable was "ranging an integer yields only the index".
- **A value of one category stored where another is wanted is refused**, as Go
  refuses it: a struct, an array, a slice, a channel or an interface where a
  function, a channel or a struct is wanted, a function or a channel where an array
  is -- `var f F = gs`, `x = ga` for a struct x -- in a declaration, an assignment,
  an argument, a return, a field, an element, a literal, a send and an append. Only
  a pointer or a slice wanted was asked. Of 62 such declarations and assignments, v0.48.1 built 17 with a warning and
  3 in silence, a function or a channel initializing an array. Refused as well: an
  array of another length or element where an array is wanted, `Frame{Vals: g3}` for
  a `[3]int16` g3 and a `[4]int16` field; nil stored into a field, an element or a
  literal field of a number, a string or a bool, or sent on a channel of one, `p.n =
  nil` -- built in silence; and a value of the wrong type in a literal of ANOTHER
  package's struct, whose fields were asked almost nothing: `seq.Step{Shape:
  report.CRC16}`, `a.T{V: true}`.
- **A function that keeps an element of an array behind its parameter is refused
  a local array**: `func f(p *[2]Counter) { p[1].Keep() }` called as `f(&cs)` for a
  local cs and a `Keep` storing its receiver in a package variable -- through a
  field, `p.arr[1]`, a defined array type, an array of arrays, `p[1][0]`, the
  function's own receiver, `&(*p)[1]`, and a deferred or started method alike. Only an element of a SLICE was followed,
  so the local's address was left in the package variable in silence: read after the
  caller returned, it held 8796 on a P2-EDGE where Go prints 7.
- **A deferred method that keeps its receiver is refused on an element or a field
  of a local**, as the same call is without `defer`: `defer arr[1].Save()` and
  `defer h.c.Save()` for a `Save` storing its receiver in a package variable. Only a
  receiver one step from its variable was asked, `defer lc.Save()`, so these left
  the address of the function's own storage in the package variable, in silence:
  read after the function returned, it held 8756 on a P2-EDGE where Go prints 7.
- **A method called with the wrong arguments is refused wherever it is called.**
  A method called on what a chain reaches -- an element, a field, an embedded field
  written out, a call's result -- had its arguments checked by nothing, in one
  package as across two: `xs[0].Inc()` for an `Inc(n int)`, `w.c.Inc("x")`. Every
  method of another package's type had none checked either, wherever it was called
  -- `c.Add(5)` for an `Add(t lib.T)`, `lib.C.Plus(1)` for a `Plus(n int, s
  string)`, an interface's, a promoted one -- and neither had a call through a
  function value bound to another package's method or function, `add := lib.C.Add`
  or `f := lib.Use`. A struct where a number was wanted stopped in the backend with
  a message about the generated C. A missing number built with only the backend's
  warning, "Bad number of parameters", and ran with whatever the missing argument's
  register held: on a P2-EDGE `xs[0].Inc()` added 1, and `c.Plus(1)` returned
  -137448951. Refused as well now: a method another package's type defined over a
  number does not have or does not export, `k.Nosuch()` for a `lib.Count`.

### Toolchain

- **A build the backend refuses keeps its C, and says whose fault it is.** The
  backend's error named a line of a C file in a directory the build removed, so
  "s359.c:580: error: Cannot handle expression yet" could be neither read nor
  reported. `ogo build` and `ogo test` keep the C beside the output, as they do for
  a backend warning, and say it is ogo's to fix; a refusal of the program's own
  .spin2 object is left as it was.
- **A program too big for Hub RAM is told so.** The backend only warns, "final
  output size of 528080 bytes exceeds maximum of 524288", and the build called that
  a fault of ogo's and asked for a report. It is the program's size: the build
  fails saying the program does not fit the 512 KB of Hub RAM, and leaves no binary.
- **`ogo smith` passes structs and arrays by value.** Two programs in three declare
  a struct of mixed widths -- a sub-word field, an array of small elements, a
  64-bit scalar -- with functions taking it by value, by pointer and in an array of
  three, returning it alone and beside an int, and a procedure calling them where a
  value is wanted, where a call stands (`agSum(agMod(agMk(k), d))`), through a
  value read off a call's result, a slice of an array of them, a method of each
  receiver and equality; half of those send it over a channel to a cog of its own
  and back. No generated program had passed or returned a struct or an array, the
  family the target's compiler has been silently wrong about most often. What the
  procedure returns is computed by the generator itself, with its own random
  source, so every other part of a seed's program draws what it drew before. Of
  seeds 1-2000 all pass on the host; of seeds 1-200 on a P2-EDGE, 141 with such a
  struct and 71 with the cog, 192 pass and 8 outgrow a cog.
- **`ogo smith` indexes, slices and makes through values of 64 bits**: the
  aggregate's array field read by a uint64 and an int64 index, sliced by 64-bit
  bounds and copied into a make of a 64-bit length, which no generated program had
  done. Seeds 1-2000 pass on the host, and of seeds 1-200 on a P2-EDGE, 78 with
  it, 192 pass and 8 outgrow a cog.
- **`ogo smith` passes the struct through function values and an interface**: a
  local, a package variable, a table of two, a literal, an interface's methods
  taking and returning it, and a method value. Seeds 1-2000 pass on the host; of
  seeds 1-200 on a P2-EDGE, 76 with it, 192 pass and 8 outgrow a cog.
- **`ogo smith` nests the struct, returns an array of it and defers calls taking
  it.** Of the programs declaring one, half each also declare a struct holding it
  and an array of two of it, built by a keyed literal and compared; a function
  returning an array of three, read where the call stands -- as an argument, an
  element's method, an element's field and a range; and a function deferring a
  call, a function literal and a value-receiver method each given the struct,
  which it changes afterwards. Seeds 1-2000 pass on the host, and of seeds 1-200 on
  a P2-EDGE, 72 nesting, 65 returning the array and 70 deferring, 192 pass and 8
  outgrow a cog, as before.

## v0.48.1

### Fixed

- **A constant computed from 64-bit constants was passed as two words, silently.**
  `const zero = big - big` for a `big` past 32 bits, then `f(1, zero-38, 3)` for an
  `f(a, b, c int)`: f got -1177923906 for -277 on the board, and `f(1, 2, zero-3)`
  and a `uint32` parameter were wrong too, with only a warning from the backend,
  "Bad number of parameters". An untyped constant took a 64-bit type from the
  constants it was computed from, whatever its value, and the backend passes a
  64-bit constant to a 32-bit parameter as two words. Such a constant is an `int`
  now where its value fits one, Go's default type for it. Found by OctoSmith
  seed 722, in a board sweep of v0.48.0.

### Toolchain

- **A program that outgrows a cog's registers is told which functions hold
  them.** The backend says `fit 480 failed: pc is 494` or "exceeded local register
  limit", which names assembly and no function. `ogo build` and `ogo test` now add
  the program's functions holding the most local registers, the largest first, read
  from the listing -- `main (140), handle (23), sineInit (14); split main into
  smaller ones` -- a function's locals taking a register each. Where the backend
  stopped before writing a listing, the advice is the general one. A function is named
  as the C names it: as written for one of the main package, `Type_method` for a
  method, `pkg_Function` for another package's.

## v0.48.0

### Language

- **Memory shared between cogs is defined** (specs.go, "Memory shared between
  cogs"), where Go calls it a data race. A loop makes its reads of Hub RAM on every
  pass, and none is kept across a wait, so a cog may spin on a flag another cog
  raises, `for ready == 0 {}`. A cog's writes reach Hub RAM in the order it makes
  them, so a value written before its flag is what a cog reads after testing the
  flag, and one writer and one reader need no lock. A value of 32 bits or fewer is
  read and written whole. This is what the compiler already did; it is a rule now,
  held by a test of the backend's listing and a run case on the board.
- **A conversion to a pointer to a type written out**, `(*[4]uint32)(x)` and
  `(*[]byte)(x)`, as Go has it: from nil, an `unsafe.Pointer`, the address of an
  array of the type or of a defined type over it, and a pointer of either -- so a
  block of Hub RAM is read as an array, `(*[16]uint32)(unsafe.Pointer(addr))`, and
  a word as its bytes, `(*[4]byte)(unsafe.Pointer(&w))`. A SLICE converts to a
  pointer to an array of its element, Go 1.17's `(*[4]byte)(s)`, the pointer being
  the slice's backing and the conversion panicking where the slice is shorter than
  the array. What the conversion makes is read through as any pointer to an array:
  an index, a range, `len`, a slice, a dereference and a store. A pointer to
  another type is refused in Go's words, `cannot convert &w (value of type *uint32)
  to type *[4]byte`, and so are an array of another length or element, a value that
  is no pointer and `[...]`; the lifetime rules read through the conversion as
  through the pointer it converts, a callee's summary included. It was "not
  supported yet". Measured on a P2-EDGE.
- **A type switch and an assertion on a pointer to a predeclared type, an array or
  a slice**: `case *int:`, `case *[4]uint32:`, `case *[]byte:`, and a defined array
  type's, `case *Row:`, each refused until now -- `i.(*int)` alone worked -- though
  an interface holds such a pointer as it holds any. The clause's name, and a
  variable declared from such an assertion, `p := i.(*[3]int)` or `p, ok :=
  i.(*[3]int)`, are that pointer, read and written through as one. The address of
  an ARRAY goes into an interface too, `var i any = &a`, which was refused as no
  address. Such a pointer has no methods, so a case, an assertion or a value of one
  where an interface asking for a method is wanted is refused in Go's words, `*[3]int
  does not implement I (missing method M)`. Measured on a P2-EDGE.
- **`p2.ReadLUT(addr)` and `p2.WriteLUT(addr, v)`**: a long of the LUT RAM of the
  cog the code runs on, at addresses 0 to 255 -- the half the backend leaves to the
  program. A cog reads its LUT in 3 clocks and writes it in 2, where a long of Hub
  RAM takes about 15 to read and 8 to 15 to write, so a value a hot loop keeps
  reading and writing, an emulated machine's registers, is faster kept there. Each is one instruction where
  it is called, with a range check before it in a checked build (`panic: LUT
  address out of range`); a constant address past 255 is refused where it is
  written. Every cog has a LUT of its own, so what one cog wrote is not what
  another reads. Measured on a P2-EDGE.

### Fixed

- **A `for` that assigns its variable ran as many times as its bound said when it
  began, silently.** In `var i int; for i = 0; i < n; i++ { ... }`, with `i` unused
  in the body, a body that lowered `n` -- a local, a package variable, or a package
  variable a called function lowered -- did not end the loop sooner: five passes
  on the board where Go makes three. The P2 backend counts such a loop down from
  the bound it reads once (`doc/loop-bound-read-once.c`). The assignment now
  stands ahead of the loop, which the backend leaves alone. `for i := 0; ...`
  was never affected.
- **A goroutine started on a function of the `p2` package, or on one of `math`'s**,
  `go p2.WriteByte(c)` or `go math.Floor(x)`, did not build: the cog was to call
  `p2_WriteByte`, a name nothing declares, and the backend refused the program. It
  calls what a call where it stands calls; on a P2-EDGE three cogs started on
  `p2.WriteByte` wrote their bytes. `defer` of such a function always worked.
- **Two silent faults of the P2 backend, met by a domain program, are worked
  around.** Both were right on the host.
  - A package variable of a struct with an array field of one- or two-byte
    elements, four bytes or more -- `struct { Ch uint8; Steps [4]int16 }` -- was
    read in other bytes than it was initialized in: `Steps[0]` read what `Steps[1]`
    was given, and a field after a `[6]byte` read 0. The backend lays such a struct
    out one way and writes its static initializer another
    (`doc/static-init-array-field.c`). Such a variable, an array of them and a
    slice's backing are filled at package initialization now; a type the two ways
    agree about keeps its static initializer.
  - A `go` statement's arguments were lost when the program had a package variable
    named like a member of the runtime's argument blocks -- `s0`, `a0`, `fn`: the
    backend drops a member named like a global declared before its type
    (`doc/member-named-like-global.c`), and `go feeder(3)` read 3 as an address and
    never ended. The runtime's members carry the compiler's prefix now.

- **Another package's defined type was read as the main package's type of the
  same name, or as no type at all.** The checker followed `lib.Count` by its bare
  name, in the package using it, so valid programs were refused: `var c lib.Count
  = 5` beside a `type Count string` of main's, a parameter, a field and arithmetic
  of it, a send on a `lib.Ch` checked against main's Ch, a field of type `lib.T`
  in main's own `T` taken for a recursive type, and `int(c.Double())` for lib's
  method answered with main's method of the name -- and a dereference of a
  variable of a `lib.P` pointer type was refused whatever main declared.

- **A pointer to an array was typed as nothing past the pointer itself.** Its
  element, `p[i]`, and its range value had no type the checker knew, and a local
  declared with a written `*[3]int` had no type at all, so a pointer to an array was
  compared with nothing where another was wanted.

- **Another package's result of a predeclared type was of that package's type of
  the name.** A function, a variable or a method of package a whose type is `any`,
  `error` or `int` gave what was declared from it the type `a.any`, `a.error` or
  `a.int`: `i := a.Box(); p := i.(*int)` was refused, "i (variable of type a.any)
  is not an interface", as was `var j any = i`, and `var l Local = a.Count()` for a
  `type Local int` of main's was taken.

- **A type switch on an operand that is no bare name had none of its cases
  checked**, `switch v := h.sh.(type)`, `xs[i].(type)`, `f().(type)`: a duplicate
  case, the bound name used as another type or not at all, a fallthrough and an
  operand that is no interface were taken or refused only in the C backend's terms.
  And two such switches Go takes were refused: a parenthesised operand with steps of
  its own, `switch v := (h.sh).(type)`, and a received value, `switch v :=
  (<-ch).(type)`.
- **A field of another package's struct had no type.** `var s string = q.N` for an
  int field N of a `q lib.T` was taken -- through a value, a pointer, an assertion,
  a type switch and a call's result, `lib.Get().N` -- or was typed as the field of
  main's own type of the name.

- **What the steps past a call reach had no type.** An element of a call's slice,
  array or pointer to an array -- `f()[0]`, `h.rows()[1][2]`, `fv()[0]`, another
  package's `a.Fa()[0]`, of a defined type or not -- was asked nothing, and neither
  was a field of a struct element, `fp()[0].s`, a range over a call's result, a
  variable declared from one, `xs := f()` and `ys := f()[1:]`, or a range value
  that is itself an array, `for _, r := range rows` over a `[][4]int`, over a
  variable as well. Nor were the arguments of a call through a function value an
  index or a call reaches, `handlers[0]("x")`, `pick()(1, 2)`, `a.Hs()[1]("x")`:
  only a call through a name, a variable's field or a method was checked. Of 292
  programs crossing seven result types with four ways of calling and eleven
  positions, 202 that Go refuses were taken, and 13 of 15 calls through a function
  value; each was handed to the C compiler. A type the walk reaches in another
  package is that package's, `a.A` beside a main `type A string`. From another
  package's call the walk asked nothing else either: `&a.Arr()[0]` and `&a.Mk().N`,
  the address of what has no storage, and `a.Fp()[0].y`, a field that package does
  not export, were taken.

- **A comparison the backend could decide, stored and then or-ed after another
  value, was false on the board.** `f := v < w` for a `w := v`, then `12 != g || f`,
  came out false whatever `g` held -- silently, on the board alone; the host was
  right. The C backend's optimizer folded the conditional compare of the stored
  value as though it always ran, and made the jump after it unconditional
  (`doc/conditional-compare-fold.c`). Fixed in the backend this release carries
  (under Toolchain). Found by the fuzzer, seed 1284.

### Toolchain

- **The C backend is regenerated with a fix of its own**, carried ahead of upstream
  for the miscompile under Fixed, and transpiled for the first time with the ccgo
  and libc `go.mod` names. The five platforms' backends compile the reproducers,
  the run cases and 700 fuzzer programs exactly as a native build of the same
  backend does.
- **Arithmetic on `uint8` and `uint16` is written with fewer conversions.** An
  operation whose value cannot leave its type -- a right shift, a division or a
  remainder of a value in range, an AND with one, an OR or an XOR of two -- is no
  longer cast back to its type, and a switch on an integer narrower than `int`
  compares an `int` copy of its value. The P2's C compiler turns each such cast,
  and each read of a narrow variable, into a zero extension: `op := ir >> 6 & 0o77`
  paid for two that could change no bit, and a switch of seven cases on `ir >> 12`
  for seven more. A sum, a difference, a product and a left shift keep the cast,
  which is where Go's wrap-around lives. Pointed out on the Parallax forum.
  p2-11's emulator at 160 MHz on a P2-EDGE: 130,044 instructions a second for
  124,898 checked, 143,808 for 138,865 `--unchecked`, its binaries 1% smaller.
  Checked against Go with 55 generated programs of narrow arithmetic, on the host
  and the board.
- **A checked build leaves out the checks the program proves cannot fail.** A
  pointer parameter or receiver the function never writes, declares again or takes
  the address of is nil-checked by the first statement of the function's body that
  dereferences it on every path, and not again by the statements after it -- a
  method reading its receiver a field at a time had called the check at every read.
  An index is no longer bounds-checked where it cannot leave a constant extent: `x &
  7` into eight elements, unsigned `x % k` and `x >> k`, a `uint8` into 256, a named
  constant. Nothing a program does changes but its speed and size: a nil receiver
  panics where it did, at the first dereference, and the checks left out are ones
  that could never fire. p2-11's emulator, checked at 160 MHz on a P2-EDGE, runs
  124,898 instructions a second for 120,478, every shape of instruction 1.5% to
  12% cheaper, and its binary is 364,340 bytes for 372,400; an `--unchecked` build is
  byte-identical. Of 1201 programs of the test corpus 353 lost checks, 663 nil and
  32 bound, and changed in nothing else.

- **`ogo smith` declares package tables of a struct holding a small array.** Two
  programs in three declare a struct type of a one- or two-byte head field, an
  array of one- or two-byte elements and now and then a tail, and a package
  variable of it from a constant literal -- half of them an array of two or three
  such values as well, and a third a slice of one -- and main folds every field and
  element into its checksum. It is the shape the backend initialized in other bytes
  than it read (under Fixed, above), and no generated program had one. Of seeds
  1-2000, 1315 declare a table and 909 a type the backend lays out both ways; all
  pass on the host, and of seeds 1-200 on a P2-EDGE, 91 of them with such a type,
  192 pass and 8 outgrow a cog. Every seed is a new program from this release on.

### Behaviour changes

- **Mistakes with a pointer to an array are refused** (under Fixed, above): `var s
  string = p[0]` for a `*[4]int` p -- through a field, two dimensions and `(*px)[0]`
  of a pointer to a slice as well -- a range value used so, `p[0]++` for a
  `*[4]string`, and a pointer to an array stored where a pointer to another is
  wanted, another length, element or defined type: `var q *[3]int = &g` for a
  `[4]int` g, `q = p`, an argument, a return and `append(ps, &g3)` into a
  `[]*[4]int`. Each was taken and handed to the C compiler.
- **Mistakes with another package's predeclared result are refused** (under Fixed,
  above): `var l Local = a.Count()` for a `type Local int` of main's and an `int`
  result, directly or through a variable, and an `any` or `error` result used as a
  number or a string. Also refused now, beside the type switch above: `case *byte,
  *uint8:`, a case named twice in Go's terms, a byte being a uint8.
- **Mistakes in a type switch on an expression, and with another package's struct
  fields, are refused** (under Fixed, above): a duplicate or impossible case, a
  fallthrough, the bound name unused or used as another type, a non-interface
  operand, and a field of another package's struct stored or read as another type.
- **Mistakes with what a call's result reaches are refused** (under Fixed, above):
  `var s string = f()[0]`, `if fp()[0] {` for a struct element, `var b B =
  fas()[0]` for a `[]A`, a range value or a variable from such a call used as
  another type, a field a struct element lacks, and a call through a function
  value reached by an index or a call with arguments its type does not take, in
  one package and across two; and past another package's call, the address of a
  value with no storage and a member it does not export.
- **A value of the wrong kind for another package's defined type is refused**
  (under Fixed, above): `var c lib.Count = "x"`, a string returned or passed as
  one, an int into a `lib.Name` string type or its field, `if c {` for an int one,
  `%` of a float one, a string sent on a `lib.Ch` of ints, and a lib method's
  `lib.Count` result into an `int` were taken, and handed to the C compiler.

## v0.47.1

### Fixed

- **A library's name was read as the main package's variable of the same name.**
  Inside a package a, a name of a's own that is no variable of a -- a function, a
  constant -- was answered by main's package variable of that name when main had
  one: a's function `n`, called or deferred or taken as a value in a, went through
  main's function value `n`, silently, `for i := range n` over a's constant 4
  ranged over main's 16-element array `n`, silently, and `i < n` and `println(n)`
  failed to build. Main's globals are named in C by their source names, and the
  lookup meant for another package's global, which arrives already mangled, found
  them by those names from any package. Found by p2-11, whose VGA package declared
  `var params [16]uint32` beside its terminal package's `const params = 16`.
  Measured on a P2-EDGE: each prints what Go prints.

## v0.47.0

### Language

- **`unsafe.Pointer`**, as Go has it: `import "unsafe"`, and a pointer of any type
  converts to an `unsafe.Pointer` and back, and an `unsafe.Pointer` to and from
  `uintptr` -- which is how a program writes an address as a number, into a
  parameter block a driver reads, and reads Hub RAM at a fixed address,
  `*(*uint32)(unsafe.Pointer(uintptr(0x14)))`. One is compared, assigned, passed,
  returned, held in a field, an element, a channel and an empty interface, asserted
  back out and switched on, and printed by `%v` and `%T`; it is neither dereferenced
  nor computed with, and converts to and from nothing else, each refused in Go's
  terms. An alias, `type P = unsafe.Pointer`, is the same type. The lifetime rules
  follow one as they follow the pointer it was converted from, and a uintptr made
  of the address of storage of a frame is refused wherever it is written -- a
  number carries an address where no rule can follow it -- as is handing a local's
  address to a function that makes one of its parameter. Measured on a P2-EDGE: an
  address written into a block as a `uint32` and read through by a Spin2 method and
  by the program, and the read at `0x14` equal to `p2.ClockFreq()`. A type defined
  over `unsafe.Pointer`, and `Sizeof` and the other functions of Go's unsafe, are
  not supported yet.
- **A store through a conversion to a pointer type**: `*(*T)(p) = v`, `(*T)(p).f =
  v`, `(*Block)(p)[i] = v` and the compound assignments, which are how a program
  writes through an `unsafe.Pointer`, were "only assignment to a simple variable
  is supported yet". The converted pointer is bound first, as `q := (*T)(p)` binds
  it, and the store goes through that.
- **A function may be implemented by a Spin2 object its package carries**, as a
  Go function without a body is by its package's assembly. A function declared
  without a body calls the PUB method of its name -- whatever the case, Spin2 not
  telling case apart -- of a .spin2 file beside the package's .ogo files. That is
  how the P2's drivers are written, PASM on a cog of its own which the method
  starts, and how its tightest code is, inline PASM run in the calling cog; a VGA
  text driver, to be used as it is, is what asked for it. The method takes as many
  parameters as the function, each an integer of 32 bits or fewer, a bool or a
  pointer, and returns one such value at most. The compiler cannot see what the
  method does with a pointer, so it is taken to keep every one, on another cog: a
  local's address handed to one, directly or through a function of its package
  passing it on, is refused. `ogo build` and `ogo test` read the object from the
  build's root, the module's or the package's directory, so what the object names
  in turn is found beside it; a program calling one runs on the board only, the
  host's C compiler having no import of Spin2. Measured on a P2-EDGE: a method
  starting a cog of PASM that increments a package variable the program hands it,
  and one counting bits with an inline `ONES`, alone and from a library package.

### Fixed

- **A byte of a string followed by a digit 0-7 was misread on the board**, where
  the byte is not printable ASCII: ESC and '7', a VT100's DECSC, was one byte,
  0337, and the string a byte short of its length, which read the terminating NUL
  -- silently, and on the board only. The emitter writes such a byte as a
  three-digit octal escape, which C ends after three digits and the target's C
  compiler does not (`doc/octal-escape-past-three-digits.c`); the literal is closed
  after one now, `"\033" "7"`, as a long one is split. Found by p2-11.
- **A constant written as a float beside AND NOT.** `x &^ 6e3`, or `x &^ big` for
  a `const big = 1e4`, is an operation of x's type in Go, the constant converted to
  it. The complement the emitter writes for `&^` took its type from the constant
  alone, which answered its class -- `(x & ((double)-1 ^ (6000)))` -- so the host's
  C compiler refused the program, for every integer type; the target's built it
  without a word and, in the program measured on a P2-EDGE, computed Go's values.
  `x &^= 6e3` was right. The complement is of the operation's type now, which also
  folds a constant complemented beside a 64-bit or an unsigned operand in that type:
  `z &^ 1` for an int64 z is `z & (-2LL)` where it was `z & ~(1)`, the same bits.
  Found by the fuzzer the day it first declared constants.

### Toolchain

- **`ogo smith` writes a function of several returns into every program.** Two
  or three tests over its parameters, each returning its own result, ahead of a
  last return -- in a row, as an else chain, as the cases of a switch, or one test
  inside another: the shapes v0.46.0 marks for the backend to inline and writes to
  leave through one return, a lowering no generated program had reached and only
  the board can check. It is called in twelve places at most, which keeps it within
  what the emitter marks; drawn like any other function, it was called in 24 to 38
  and marked in none. `TestOracle` fails when fewer than half of its seeds reach
  the rewrite, and all 100 do. Every seed is a new program from this release on.
  Of seeds 1-2000 on the host all pass, 1996 of them with the rewrite (the other
  four never call the function); of seeds 1-200 on a P2-EDGE 185 pass and 15
  outgrow a cog, where the generator before had 9 of 200, a program making up to
  twelve calls more. In the four listings looked at, the backend inlined every
  call.
- **`ogo smith` declares constants.** Every program has a group of untyped ones
  written every way a constant is read -- small and middling decimals, one past
  2^31 and one of 64 bits, a negative one, hex, a rune, a float spelling and an
  expression of the ones before it -- an iota group, and one to three typed ones,
  of a predeclared kind or of a defined type over one, written with the type or as
  a conversion. They are read beside each integer type: as an operand of the
  arithmetic, on the left of `/` and `%`, on either side of a comparison, as a
  declaration's initializer, and in int expressions; and a block declares its own
  now and then, one named like a package constant and read from it, `const k_3 =
  k_3 + 5`, the package's read again after the block. Until now no generated
  program had a constant, and a named constant beside an unsigned operand was
  compared as a signed number on the board, silently, until p2-11 met it
  (v0.44.0). The first sweep found the AND NOT above. Every seed is a new program
  from this release on; seeds 1-2000 pass on the host, and of seeds 1-200 on a
  P2-EDGE 196 pass and 4 outgrow a cog.

### Behaviour changes

- **A function declared without a body needs a .spin2 file to implement it**
  (under Language, above): with none it is refused where it is declared, "missing
  function body", as Go refuses one with no assembly behind it. v0.46.0 refused
  such a function only where it was called, and in the words of the P2's C compiler
  about the C written for it, "unknown identifier ... used in function call"; one
  nothing called was built without a word.
- **A function passing its parameter on to ANOTHER package's function keeps what
  that function keeps of it.** `func relay(p *int) { lib.Keep(p) }`, with lib's
  Keep storing p in a package variable, recorded nothing -- the callee was asked by
  the name it is called by, and a qualified one is no name of the package being read
  -- so `relay(&x)` left x's address in lib, silently, where the same relay inside
  lib was refused. A call of another package's function is followed as a statement,
  deferred, inside an expression and through its result (`g = lib.Pass(p)`,
  `keep(lib.Pass(p))`), and so is a Spin2 function of another package.
- **The address of an element of a slice viewing this frame's storage is a
  reference to the frame.** `keep(&s[0])` for `s := xs[:]` -- or s from make or a
  literal -- and `p := &s[0]; keep(p)`, `g = &s[0]` and `return &s[0]` were taken
  where `&xs[0]` was refused, and left a pointer into a dead frame, silently: the
  address walk stopped at the slice's index, and where the slice's backing came from
  was asked of the slice's value only. Refused now as `&xs[0]` is, and `*p` of such
  a pointer reaches what the slice's elements reach.
- **A function storing its parameter converted to a pointer type keeps it.** `func
  keep(p *int) { gp = (*int)(p) }` recorded nothing -- the conversion was a shape
  the summaries did not read -- so `keep(&x)` left x's address in a package
  variable, silently, where `gp = p` was refused; so did `return (*int)(p)`, a field
  read through the conversion and a call converted. Refused now as the plain
  spelling is.
- **A function storing its parameter into ANOTHER package's variable keeps it.**
  `func keep(p *int) { lib.G = p }` recorded nothing, the target's root being the
  qualifier, which is no variable of the package being read -- so `keep(&x)` left
  x's address in lib, silently, where `lib.G = &x` was refused. So were a list, a
  field and an element of lib's variable, a for clause's post, a pointer to one held
  in a local, and its address handed to a callee storing through it.

## v0.46.0

### Toolchain

- **A small function is inlined where it is called.** A call and its return cost
  what forty or fifty instructions do on this target, and the C backend inlines by
  itself only what is smaller than a method of one line with a runtime check in it:
  the checked build, which is the default, called what `--unchecked` inlined, and
  the call was most of what a check cost. Measured on a P2-EDGE at 160 MHz, a
  method testing a field of its receiver takes 51 clocks a call for 211, a setter
  of an array's element 67 for 229, two accessors of a word 102 for 395. Inlined is
  a function of six statements at most whose parameters and result are numbers,
  bools and pointers, and whose copies come to 96 statements at most, six in
  sixteen places or one in ninety-six. One with a `defer`, a `go`, a `select`, a
  label or a function literal in it is not, and the backend keeps the call of a
  recursive function. Found by p2-11.
- **A small function of several returns is inlined as well.** The backend inlines
  no function that leaves from more than two places, so a helper of two tests and
  three returns was called whatever it was told; the C of one is written to leave
  through one return. `nz(v, sign)`, of p2-11, takes 29 clocks a call for 83, and
  `clamp(v, lo, hi)` 27 for 68.
- **`--no-inline`**, of `ogo build` and `ogo run`, leaves inlining to the C
  backend, and builds the binary v0.45.0 built. A program that outgrows a cog's
  registers with its functions inlined is built without, and nothing is said: of
  the run cases none does, and of 400 programs of the fuzzer 11.

### Behaviour changes

- **What a call of a small function costs has changed**, for a program that counted
  on it for its timing, and so has the size of a binary: of 1156 programs 285 are
  smaller and 191 larger, by 0.35% in all. `--no-inline` is the program as it was.

## v0.45.0

### Language

- **A statement may stand alone in a header.** Go takes any simple statement
  ahead of a header's ";": beside the declaration and the assignment, an expression
  standing alone -- a call or a receive --, a send and a step. `if two(); ok {` was
  a syntax error, and so were a receive and a send there and in a `for`; `switch
  two(); x {` was refused as "a switch init statement must be a short variable
  declaration, an assignment, an increment or a decrement"; a step, `for n++; n <
  9; n++`, was a syntax error as a `for`'s init; and a `for`'s post took no call of
  several results and no send. Each is the statement it would be on a line of its
  own: a call's results are discarded, an else-if's init runs only when the tests
  before it failed, a post runs on every `continue`. An init may be left out with
  its ";" standing, `if ; ok {` and `switch ; x {`, as Go allows. Found by p2-11.
- **A call and a receive may be written in parentheses as statements**, `(f())`
  and `(<-ch)`, as Go allows. Both were "evaluated but not used".

### Fixed

- **A `for` with a call for its init kept its condition.** `for one(); n < 2; n++`
  read its second ";" as it reads its first, which made an init of the condition it
  followed and a loop with none of the loop: built for the target without a word,
  it never called `one` and never ended. The host's compiler refused the C, a
  statement with no effect, which is how no test had seen it; and whatever followed
  such a loop was refused as "unreachable code".
- **`ogo fmt` drops the ";" of an init that is none**, `if ; ok {` being `if ok {`,
  as gofmt does.

### Toolchain

- **`ogo smith` writes a call in a header**, one time in four: as the init of an
  `if`, of a `switch` and of a `for`, and as the `for`'s post, of a function of one
  result or of two. The call counter says that it ran once, and where. Every seed
  is a new program from this release on; seeds 1-2000 pass on the host, and of
  seeds 25-200 on a P2-EDGE 168 pass and 8 outgrow a cog.

### Behaviour changes

- **A `for`'s post that is a value nothing reads is refused**, `for ; n < 2; x + 1`,
  as Go refuses it, "x + 1 evaluated but not used". v0.44.0 built it without a
  word.

## v0.44.0

### Language

- **A list assigns through a written dereference.** `(*s)[i], (*s)[j] = (*s)[j],
  (*s)[i]` -- the Swap of a sort.Interface on a defined slice type, whose methods
  take a pointer here -- was refused as a form nothing lowered, and so was every
  list with a target written through a dereference, `(*p).x` or `(*p)`, first or
  later: in a statement, a for clause's list, an if or a switch init's list and a
  select's comma-ok flag. Each assigns as Go assigns: as Go's own shorthand where
  there is one -- `(*p).x` is `p.x`, `(*pa)[i]` is `pa[i]`, `(*p)` is `*p` -- and
  otherwise through what the pointer points at, read before the first store, as Go
  evaluates an index's operand: `*st, (*st)[0] = u, 40` writes 40 into the OLD
  backing array, as in Go.
- **`p2.ClockFreq()` is how many clocks a second has.** The frequency is chosen
  where a program is built, with `--clock`, and the p2 package had no name for it:
  what it counts in clocks -- `GetCt`, `WaitUntil`, `WaitCycles`, the period a smart
  pin is given -- was of use only to a program with the number written into it,
  `next += 160000000 / 60`, right at that frequency and at no other. It is the
  backend's `_clockfreq`, read where it is called. Measured on a P2-EDGE: 160000000
  as built, and 200000000, 180000000 and 100000000 built with `--clock`. Asked for
  by p2-11.
- **A parenthesised name is a target.** `(x) = 5`, `(x), s = 5, "b"`, `s, (x) =
  "q", 7` and `(x)++` were refused, and so was a dereference in nested
  parentheses, `((*px)), s = 9, "f"` -- and, as the first target of a for clause's
  list or of an if or a switch init's list, `for ...; (x), i = x+1, i+1` and `if
  (p).x, s = 3, "e"; ...`.

### Fixed

- **An untyped constant takes the type of the unsigned operand it meets.** `const
  patience = 10000` and two uint32 a and b: `b-a < patience`, for a difference past
  2^31, was true on the board where Go says false -- in a condition, a loop's and a
  case alike, and silently but for a warning while it built, "signed/unsigned
  comparison may not work properly". The constant was a C object with a type of its
  own, a `static const int`, and the P2 compiler compares an unsigned operand with
  a signed object as signed numbers; the host's compiler converts as C says, so
  nothing off the board saw it. A rune constant, an iota one and an expression of
  constants were the same. With the constant on the LEFT of a division or a
  remainder the host was wrong as well: `patience / u` was 4294967295 for Go's 0.
  Found by p2-11, whose tests waited on a time in milliseconds. The backend's part
  is `doc/mixed-sign-operands.c`, reported upstream as flexprop#114 with a change
  tested on the board.
- **A named constant costs what its value does.** An integer constant is its VALUE
  where it is read, as a string, a float and a 64-bit one already were, and declares
  nothing in the C. The P2 compiler reads a `static const` object from hub RAM at
  each use, and inlines by size. Measured on a P2-EDGE at 160 MHz with the checks
  off: a loop of a million passes bounded by a named constant ran 69.0 clocks a pass
  where the literal's ran 56.5, and a loop calling a method of one line, `return
  m.traps&aborts != 0`, ran 72 where `m.traps&3` ran 32, its method inlined. Both
  programs now build to the binary the literal builds, byte for byte. Found by
  p2-11.
- **A uint64 divides a constant unsigned, and so does a defined type over an
  unsigned one.** `10000 / w` for a uint64 w past 2^63 was 18446744073709551615 for
  Go's 0, on the host and the board: the divisor's zero check handed it back as a
  signed long long, and the constant beside it is an unsigned int. And `10000 / t`
  for a `type Tick uint32` was divided signed, the constant's spelling having asked
  the type's name and not what it is defined over.
- **A constant written as a float is an integer where one is wanted.** `3e9`, or a
  `const big = 1e4`, is an integer wherever Go converts it to one, and was written
  into the C as the float it looks like. Stored into a uint32 -- `var u uint32 =
  3e9`, `take(3e9)`, `return 3e9`, a literal's member, an assignment -- a value of
  2^31 or more was 2147483648 on the board, silently; `var t int64 = 1e9` did not
  build for the target, "Expected multiple values"; and in an expression `u + big`
  was 1333788678 on the board for Go's 3000, while `big % u` was no C at all.
- **A block constant ends with its block.** After `{ const f = 4.5 }` a package's
  `const f = 1.5` read 4.5, silently, in the rest of the program; after a
  function's `const n = 1 << 41` the package's `n = 7` was written as a long long
  under `%d`; after a `const h = 1 << 100` the package's `h = 3` was refused as
  overflowing every integer type; and a block's `const w = 5` under a package's
  `const w = 1 << 40` was a 64-bit constant still. And a block's constant is in
  scope after its spec, as Go has it: `const n = n + 1` in a function reads the n
  outside it, and was refused as "constant definition cycle for n".
- **A library's constants are its own, whatever main declares.** A library's `const
  Name = "lib"` beside main's `const Name = "main"` read "main" in the library's own
  code: the main package's constants are kept under their bare names, and every
  reader of a constant asked for the bare name first.
- **A call's results assigned to fields it reads build in a blink.** `l.rx,
  l.request = control(l.rx, 64, l.request)` took 25 seconds to build, and two such
  statements ran the compiler out of memory: each field holds the call's result, and
  the summaries' walk over what a call's arguments hold came back to the call itself
  at every level, branching per argument. A call already on the walk's path is not
  entered again. Found by p2-11, the first program of any size; the compiler of
  2026-09-23 was not affected.
- **An array literal of any length builds.** The emitted C put a literal on one line,
  about nine bytes an element, and the P2 compiler's preprocessor takes a line of
  65536 bytes at most: a table of 8000 uint16 values did not build, and what the user
  was told was `flexcc crashed: ... unsupported setjmp/longjmp usage`, the name of the
  preprocessor's fatal-error path. A long line is wrapped at element boundaries now,
  and a long string constant written as adjacent literal pieces, which C joins.
- **`ogo fmt` agrees with gofmt in three more places.** The names of a const block
  where only the first spec has a value are padded to the longest and their trailing
  comments aligned, an empty `for` condition is written `for i := 0; ; i++`, and the
  second line of a call's arguments stands one tab deeper than the call.
- **An error comes back from a call given a local buffer.** `if err :=
  fill(buf[:]); err != nil { return 0, err }` for a local `buf` was refused,
  "cannot return local err, which holds a pointer into local buf", for a fill that
  returns the address of a package variable or nil: the way a Go program reads into
  a buffer of its own and passes on what went wrong. A result DECLARED from a call
  was taken to hold whatever the call was given, whatever the callee does with it --
  in seven of the eleven forms a result is bound by, the ones that declare. Found
  by p2-11.
- **What is no slice is refused where a slice is wanted, in Go's words.** An array
  stored where a slice is wanted -- `var s []int = a`, `s = a`, `take(a)`, `return
  a`, a field, an element, a send, `sum(a...)` -- went to the C compiler, which
  refused it about types the program never wrote; so did a struct, a pointer, a
  channel and a function's name. And a spread is the slice itself: a slice of slices
  spread into a `...[]byte` was REFUSED where Go takes it, a slice of another
  element type and a scalar were taken where Go refuses them, and `sum(1, is...)`
  went to the C compiler as a call of two arguments.
- **`ogo fmt` indents what continues a line.** `return a < b &&` with `b < c` on
  the next line came back with `b < c` under the `return`, and so did every other
  continuation but a call's arguments and a literal's body: an operand on a line of
  its own, the second line of a condition, a return's values, a selector, a value
  after its `=`. Each is one level in, as gofmt has it, by Go's tree -- in `p ||`,
  `q &&`, `r` the `r` is two in. A literal and a call indented ALL their elements
  where gofmt indents from the first that begins a line, so `[]P{{` ... `}, {` ...
  `}}` stood a level too deep. And a comment ahead of a closing brace stands with
  what the braces hold: the comment that is all of an empty function was in column
  0. Found by p2-11.
- **`ogo fmt`'s columns are gofmt's.** Run through both, eleven of p2-11's
  thirty-six sources differed, all in what is aligned with what: a comment column
  ran on across a field or a spec without a comment and a const block's across a
  bare name; the comments of a table of values were one column though a line of
  several elements ends the run; the keys of a literal written one to a line were
  not aligned at all, nor the names of a grouped type declaration; a measured width
  was not always the written one, `x333 = []int{1, 2}[0] // c` putting the comments
  four columns out; and a run of comments went on past a case, a parameter and a
  statement of several lines. gofmt aligns through a tabwriter, and `ogo fmt` lays
  its text out by the same rule now. All thirty-six format as gofmt formats them.
- **`ogo fmt` breaks the lines gofmt breaks.** `if c { v = 1 }` stayed on its line,
  and so did a switch, a loop, a statement after a semicolon, a struct of several
  fields and a grouped declaration written on one line. Each is on lines of its own
  now, a label too, and the semicolons between them are gone. A function's body
  stays on its line where gofmt leaves it there -- five statements at most, none
  with a block of its own, a hundred columns -- and so does a struct or an interface
  of one short field, and `select {}`.
- **`ogo fmt` wrote a comment at the end of a file twice**, and a blank line for
  each one the file ended with. It writes the comment once and ends the file with
  its last line.
- **`ogo fmt` puts in the blank lines gofmt does, and drops the parentheses it
  drops.** One blank line between two top-level declarations of different kinds and
  ahead of a comment on a line of its own, and none after a declaration with a
  comment trailing it; `func() (int)` is `func() int`.
- **An integer range counts in the operand's type.** `for i := range n` copied the
  bound into an int and declared i an int whatever n was: a uint32 bound above the
  signed maximum was negative and the loop ran zero times, an int64 or uint64 one
  was truncated, `use(i)` for a uint8 bound was refused as an int handed to a uint8
  parameter, and a method of a named integer type called on i read as a package. The
  variable and the bound have the operand's type, as in Go -- a uint8 bound counts in
  a uint8, `Count(3)`'s in a Count -- and an untyped constant's is int, a rune
  constant's rune. Found by a code review.
- **A select evaluates its clause operands in source order.** The arguments of a call
  naming a later clause's channel, `case <-next(mark(2), mark(3))`, ran ahead of the
  `first()` of the clause above it, 2314 for Go's 1234, and so did an operand of a
  later send's value, 213 for 123: what rendering an operand hoisted went ahead of the
  whole statement. It goes right before its own clause's binding now. Found by a code
  review.
- **A range over a slice of an array compiles again.** `for _, b := range bs[:n]`
  over a byte array was refused as "range over integer permits only one iteration
  variable" for one day: the range's named-conversion fallback asked a helper that
  names the ELEMENT of a sliced aggregate. It asks a conversion only now. Found by a
  multi-package domain program before any release carried it.
- **A slice of a variable has the variable's type only when that is a defined slice
  or string type.** `x := arr[:2]` for a `[4]Count` carried Count, the element's
  type, so `x.twice()` passed the checker as a method of Count and reached the
  emitter; it is a `[]Count`, and `nm[1:]` for a `type Name string` is a Name.
- **A string range's rune is a rune.** `for _, r := range s` gave r no type in the
  checker and an int in the C, so `var q int = r` went through where Go refuses it
  and `%T` said `int`; it is `int32`, as Go types it, and `var q int = r` and `for
  _, n = range s` for an int n are refused as Go refuses them.
- **`%T` of a channel, a function type and a variadic.** `chan int` printed as the C
  name `ogo_chan_int`, a function type's named types went unqualified, `func(Count)
  Count` for Go's `func(main.Count) main.Count`, and a variadic parameter printed as
  the slice it travels as, `[]main.Count` for `...main.Count`. A value of a named type
  alone was always `main.Count`.
- **A program declaring an `error` and no string of its own compiles.** `var e
  error; println(e == nil)` emitted the error's method table, which names the string
  type, before the string typedef, which only a string's use brought in; both C
  compilers refused the file.
- **An else-if's init runs inside the else, after the earlier tests.** The
  arguments of `else if p := mk(mark(2), mark(3)); p.x > 0` ran ahead of the first
  test, and whether or not it passed: 231 for Go's 1. Every init form -- a
  declaration, an assignment, a compound step, a multi-result destructuring, an
  array result -- runs where Go runs it. Found sweeping the review's select lesson
  across the other statements that evaluate parts of themselves conditionally.
- **A receive clause's target is evaluated when the clause is chosen.** The
  arguments of an index's call in `case arr[idx(mark(2), mark(3))] = <-ch:`, a
  call in the target's chain and what a dereference reaches ran before the select
  chose, and when the default was taken: 23 for Go's 0. They run in the clause's
  arm, after the communication, as Go evaluates a receive's left-hand side. The same
  sweep found literal elements, nested arguments, binary operands, index stores,
  `copy`, `min` and `max`, switch cases, loop conditions and `&&`/`||` all in Go's
  order.
- **A spread append evaluates its destination before its source.** `append(dst(),
  src(mark(2), mark(3))...)` ran the marks, then dst() on the host and src() on the
  board, 2341 and 2314 for Go's 1234: the ordinary append bound its operands in order
  and the spread form did not. Found by a code review.
- **`ogo test` reports a test that fails and then skips as failed.** The generated
  runner asked Skipped() before Failed(); the two marks are independent, and Skip
  stops nothing here, so such a test was reported skipped, counted in no failure, and
  the package passed. Found by a code review.
- **`ogo fmt` fails when a path cannot be read.** `ogo fmt missing.ogo` printed
  "error accessing path" and exited 0, which a script cannot tell from success. A
  traversal error sets the exit status to 1; the other paths are still formatted.
  Found by a code review.
- **A method called on a method's struct result is handed the right value on the
  board.** `s.bump(1).show()` and `w.get().total()`, for a struct of more than
  four words, passed the first method's result straight into the second, and the
  P2's C compiler corrupts a large struct passed so: 112345 for Go's 123457, with
  a warning about C nobody wrote (doc/struct-call-arg.c). The result is bound to
  a temporary first, as a function's already was. The host was right throughout.
  The cause is in the P2 compiler's frontend -- the copy it makes of a call's
  struct result is sized as the pointer it comes back through, 4 bytes -- and is
  reported upstream with a tested fix as flexprop#113; doc/return-nonword-struct.c
  is the same fault.
- **A method or an index on a parenthesised call's array result.** `(mk(5)).Len()`
  and `(mk(3))[1]`, for a function returning an array, were "this form is not
  supported yet"; they are `mk(5).Len()` and `mk(3)[1]`, as in Go.
- **`ogo fmt` drops the parentheses gofmt drops around a header's expression.**
  `if (x > 0) {`, `for (i < n) {`, `switch (x) {` and `range (arr)` print as
  `if x > 0 {` and the rest, as gofmt prints them, and `((x)) = 5` as `(x) = 5`.
- **A range operand, a method value's receiver and a call's result may be written
  in parentheses.** `range (arr)` was "it has no storage to name", `f :=
  (&c).inc` "cannot infer a type", and `(pc()).inc()` as a statement
  "unsupported call target".
- **A select clause sends to a channel in parentheses.** `case (ch) <- v:` was
  refused as "a select clause needs a channel operand".
- **A conversion to a type named in parentheses is a conversion.** `(int)(f)`,
  `(Celsius)(t)` and `(Ints)(v).Sum()` -- the spelling a C cast suggests -- were
  refused as "cannot use type int as a value"; they are `int(f)` and the rest,
  as in Go.
- **A select clause's comma-ok flag may be stored through a call's result.** `case
  v, getr().ok = <-ch:` was refused as "cannot assign to getr".
- **A select clause receives into a target in parentheses, through a pointer and
  into an array's place.** `case (x) = <-ch:`, `case (*px) = <-ch:`, `case (h).v
  = <-ch:` and `case (*ph).v = <-ch:` built and left the target unwritten, in
  silence, and so did `case (*ps)[i] = <-ch:`. A received ARRAY was copied into
  the target's variable whatever the target was -- `case *pb = <-cha:` into the
  pointer pb, `case rows[i] = <-cha:` over the whole of rows. A clause stores
  what it receives as an assignment does, and `case geth().v = <-ch:`, refused
  before, calls geth once the clause is chosen, as Go does.
- **A range over an array copies it where a parenthesised call or slice writes
  it.** `s := (a)[:]` before the loop, or `(b).bump()`, `(&c).bump()` or
  `(bump)(pa)` in its body, wrote the array under the loop, and the loop handed
  out the write -- 55, 99 or 77 where Go hands out the 3 it copied when the loop
  began: the scans that decide whether the body may write the array read a slice,
  a receiver and a callee by name, and one in parentheses was none.
- **`ogo fmt` spaces an if or a switch header's list of values as gofmt does.** `if
  a, n = k(3), n+1; n > 0` and `switch a, n = n*2, n-1; n` came out as `n + 1` and
  `n * 2, n - 1`: a header's "=" form was spaced as one value, where gofmt spaces a
  list of several as it spaces a statement's. The ":=" form was right.
- **A list with a target in parentheses, or behind a star, pairs each value with
  its own target.** After such a target every value went to the target before its
  own: `(*px), s = 5, "b"` and `*px, s = 5, "b"` were refused as "cannot use 5 of
  type int as type string", and `(*px), s = "b", 5` was taken.
- **A reference read out of a holder is judged by the local it points into.**
  `q.p = xs[0]` in an if, `q.p = h.p` and `for _, q.p = range ls`, with q declared
  beside the local x the reference points into, were refused as x not outliving
  its block: the reference named no referent, which the block rule takes for
  storage of the block being emitted.

### Toolchain

- **The dependencies are upgraded: modernc.org/libc v1.77.1, ccgo v4.36.1, gc
  v3.1.5, cc v4.29.7, memory v1.12.1, and the go directive is 1.26.** The
  transpiled backend is untouched, and the upgrade was measured the way a
  regeneration is: over doc/ and a corpus dump, 1218 programs, every binary the
  in-process backend builds is byte-identical before and after, and the same 20
  programs are refused. The libc brings a longjmp model in which a jump may target
  any armed buffer; the backend arms none (mcpp's setjmp is removed by
  `internal/mcpp_main.c.diff`), so a preprocessor fatal error is still the
  `unsupported setjmp/longjmp usage` panic it was, and the next backend regeneration,
  from ccgo v4.36.1 with this libc, is where keeping the setjmp can be tried. Building
  the compiler requires Go 1.26.

### Behaviour changes

- **What is no slice is refused where a slice is wanted** (under Fixed, above).
  The backend refused these already, all but one: a struct literal given for a
  slice member of a literal, `H{s: P{1, 2}}`, built under v0.43.0 with the
  backend's warning, "mixing pointer and integer types in assignment". It is
  refused.
- **`ogo fmt -l` may list a source an earlier `ogo fmt` wrote.** The layout is
  gofmt's in more places (under Fixed, above: what continues a line, the columns,
  the line breaks, the blank lines), so a source in the earlier layout is
  reformatted once.
- **What a call hands back of its arguments is asked of every way a call is
  written.** A reference to the frame came out of three kinds of call the rules did
  not ask: a call through an INTERFACE handed back nothing, so `return
  p.id(buf[:])` returned a slice of the local buffer where the same method called
  on its own type was refused; the values a variadic call packs were asked as
  parameters of their own and not as what the variadic one holds, so `return
  lastv(buf[:])` for a `func lastv(ps ...[]byte) []byte { return ps[0] }` returned
  the buffer and a `keepv` storing `ps[0]` left it in a package variable; and a
  literal called where it stands, a method expression and a method on a conversion
  were asked which parameters they hand back and not what those hold. Each is
  refused as the plain call was. 54 of 357 programs of the row are refused newly,
  every one of them handing out a reference to a frame that ends.
- **Two defined types over one kind are two types in every position.** `type A
  int; type B int`: a variable inferred from a conversion, `a := A(1)`, and a value
  produced from one by an operation -- `a + 1`, `-a`, `a << 2`, `(a)`, `c * 2` for a
  Celsius -- passed where a B was wanted: in a declaration, an argument, a return, a
  comparison, a field store, an element store, a send and an append, and `d.twice()`
  for a method of B. Each is refused with Go's message, `cannot use d of type A as
  type B in variable declaration`, `mismatched types A and B`, `type A has no method
  twice`. `var a A = 1` was refused all along; the conversion had no kind and the
  operation no name, and the rule asks for both. A store through a pointer to a
  defined type asks it too: `*c = v` for a `c *Counter` and an int v is refused. And
  so does every other shape that produces a value of a defined type: a range value
  and an element of a slice or an array declared from a literal (`xs := []A{1, 2}`
  recorded the element's kind and not its name), a typed constant (`const ca A = 5`),
  a receive from a `chan A`, `min` and `max` of values of A, and a range clause
  assigning into a variable of another type, `for _, b = range as`. A defined struct,
  array or slice type held through every shape already; the one gap was `append`,
  whose result is its first argument's type: `takeM(append(l, 1))` for a `type L
  []int` l and an M passed where `takeM(l)` was refused. Across a package boundary
  the same shapes were all open: another package's call result, typed constant,
  element and range value, and operations on them, passed as a second type of that
  package or as a local one, `lib.TakeCount(lib.Readings[0] + 1)` for a `[]lib.Temp`
  among them. Each is refused with its qualified type named, `cannot use d of type
  lib.Temp as type lib.Count in argument to TakeCount`.
- **A method called on a variable of an unnamed type is refused**, as Go refuses it:
  `n.foo()` for `n := 5`, `xs.foo()` for a `[]int`, `a.foo()` for a `[2]int`,
  `s.foo()` for a string, `pn.foo()` for a `*int` and `x.twice()` for `x := arr[:2]`
  say "n.foo undefined (type int has no field or method foo)". Each had reached the
  C emitter, which said "unknown package n". Only where the type is certainly
  unnamed: a variable the checker knows only by a kind is left alone, since a value
  produced from one of a named type -- `d := a + b`, an append -- keeps the kind and
  may have lost the name.
- **A range over a float, or over a constant no int can hold, is refused**, as Go
  refuses both: `for i := range 1.5` is "cannot range over 1.5 (untyped float
  constant)", `range f * 2` for a float64 f "cannot range over f * 2 (value of type
  float64)" -- a float VARIABLE was refused already -- and `range 1 << 40` "cannot
  use 1 << 40 (untyped int constant 1099511627776) as int value in range clause
  (overflows)". The first compiled and ran once; the last was an int of 1 << 40 as
  far as the C compiler, which wrapped it to 0 on the board in silence.
- **A callee keeps what a call's result carries wherever it stands.** `gb =
  B{pass(v)}`, `gs = append(gs, pass(v)...)`, `gs = Ints(pass(v))`, `gs =
  pass(v)[1:]` and a method's or an interface method's result, `gs =
  gc.passM(v)`, for a pass returning its argument, were summarised as keeping
  nothing -- so a caller's local array left in package storage in silence. They
  are refused as `gs = pass(v)` is.
- **A send through a dereference or parentheses is asked what it sends.** `*pch
  <- "x"`, `(ch) <- "x"`, `(*pb).ch <- "x"` and `case (ch) <- "x":` sent a string
  into a chan int as far as the C compiler; they are refused as Go refuses them,
  and so is a send to a receive-only channel written in parentheses.
- **A target reached through a call's result, a pointer or parentheses is asked
  what it stores.** `geth().s = 5`, `gets()[1] = "x"`, `geth().s++`, `(*pa)[0] =
  5` and `pa[1] = 5` for `pa := &a`, and `(str)[0] = 'x'` were taken and reached
  the C compiler; they are refused as Go refuses them.
- **A callee handing a call's result to another call keeps what that call keeps
  of it.** `func f(v []int) { keep(pass(v)) }`, where pass returns its argument
  and keep stores its own, was summarised as keeping nothing, and so were `x :=
  pass(v); keep(x)`, a method's argument, `gc.set(pass(v))`, a nest of such
  calls and a call through a function value -- so `f(a[:])` left a local array
  in package storage in silence.
- **A callee keeping a call's result through a local keeps what the call hands
  back.** `func f(v []int) { x := pass(v); gs = x }`, where pass returns its
  argument, was summarised as keeping nothing, and so was the same local sent,
  started on a cog, stored through a pointer or returned -- so `f(a[:])` left a
  local array in package storage in silence, where `gs = pass(v)` was refused.
  They are refused as that is.
- **A received value has its element's type.** `h.s = <-ci`, `*ps = <-ci`,
  `as[0] = <-ci` and `(h).s = <-ci` for a string target and an int channel were
  taken, and so were the same targets in a select clause, `case h.s = <-ci:` and
  `case (s) = <-ci:`, a comma-ok receive's flag stored into anything but a bool,
  `n, s = <-ci`, and a received value in every other position -- `take(<-ci)` for
  a string parameter, `return <-c`, a literal's field, append, a send, `str ==
  <-ci`, `a[<-cs]`, `if <-ci {` and `var s string = <-ci`: a received value had
  a type only where it was stored into a bare name. They are refused as Go
  refuses them.
- **Every place a program stores asks every lifetime rule.** The rules a store
  asks -- into a package variable, past the block of what it reaches, into an
  element of a slice not provably this function's, through a pointer or a call's
  result -- were asked by each place on its own, and each asked a subset. Each rule
  a place missed left a local's address in a package variable, in silence: a
  list's element, `t[0], n = &x, 1` for `t := gs`; a for clause's store through a
  pointer or a slice, `for ...; p.p = &x`; a place a list fixes ahead, `p, p.p =
  &n, &x` for `p := &gq`; a range clause's value through a pointer; and a target
  written through a dereference, `(*p).p = &x`, `(*s)[0] = &x`, `(*pp) = &x`,
  which asked nothing at all where the shorthands were refused. A dereference is
  judged by the place its pointer is known to hold, `p := &n`, and refused when
  there is none.
- **A store through a pointer known to point at a local marks that local.** `p :=
  &n; p.p = &x; g = n.p` is refused, as `n.p = &x; g = n.p` always was: the mark
  went to p alone, and the reference was read out of n unmarked.
- **A callee storing through a written dereference, or into a parenthesised name,
  keeps what it stores.** `func put(q *Q, v *int) { (*q).p = v }` and `func keep(p
  *int) { (g) = p }`, and a read of `(*q).p`, were summarised as keeping nothing,
  so `put(&gq, &x)` left x's address in gq. They are refused as `q.p = v` and `g =
  p` are.
- **A callee storing through a pointer in a list or a clause keeps what it
  stores.** `n, w.xs = 1, v`, `for ...; w.xs = v` and `for _, w.xs = range vs` in a
  callee -- through a local holding a package variable's storage, a pointer
  parameter or the receiver -- and a clause's store into a package variable, `for
  ...; gb.xs = v`, were summarised as keeping nothing, so a caller passing a slice
  of its own array left it in package storage in silence. They are refused as the
  statement `w.xs = v` is.
- **A pointer written in parentheses, or in a switch's init, is not believed to
  keep its first value.** `p := &n; (p) = &gq; p.p = &x` put a local's address
  into gq in silence, and so did `a, (p) = 1, &gq`, a clause's `(p)`, an if init's
  `a, (p) = ...`, a select's `case (p) = <-ch:` and a switch's `switch p = &gq; x
  {`: the rule that believes a pointer written once to point at a local counted
  none of these writes. They are refused as `p = &gq` is. The same count takes a
  pointer written once in parentheses, `var p *Q; (p) = &n; p.p = &x`, which was
  refused.
- **A callee calling through a parenthesised function or receiver keeps what that
  call keeps.** `func f(v []int) { (keep)(v) }` was summarised as keeping nothing,
  and so were `(keepN)(v)` in a value, `defer (keep)(v)`, `(dev).onData(v)`,
  `(dev.onData)(v)` and `g = (id)(v)`, and a method keeping its receiver called
  as `(c).m()`, `(*c).m()`, `defer (c).m()` or `go (c).m()` -- so `f(a[:])` or
  `f(&lc)` left a local in package storage in silence. They are refused as the
  same calls without the parentheses are.
- **A target in parentheses is asked what it stores**, and so is a later one behind
  a star. `(*px) = "b"`, `s, (*px) = "q", "c"` and `s, *px = "q", "c"` put a string
  into an int as far as the C compiler; `(&x) = 3` is refused in Go's words. So
  are such targets in a for clause and a statement header, `for ...; *px, i = "a",
  i+1` and `if (*px), s = "a", "b"; ...`, which were taken there.

## v0.43.0

### Language

- **printf's %v prints a struct under a flag, a width or a precision.** fmt
  applies the spec to every field --
  `%6v` of `P{1, -22, "ab"}` is `{     1    -22     ab}` --
  through nested structs, arrays and slices, with the field names under `%+6v`,
  a pointer at the top as `&{...}` or a padded `<nil>`, and a slice or an array
  of structs each of them. It was refused. A
  struct reaching a pointer, an interface or an exported field with a String()
  method is refused under a spec still, and so is an interface.
- **An if or a switch init may step a variable.** `if n++; n > limit`, `if x *= 2;
  x > 9` and `switch g--; { ... }` -- an increment, a decrement or any operator
  assignment -- were syntax errors; Go admits them, and so does this now.
- **A received array prints where it stands.** `printf("%v", <-ch)` of a
  `chan [3]int16` was "cannot print a value of type [3]int16"; it is received in
  its turn among the arguments and printed, as fmt prints it.
- **printf's element-wise verbs print a multi-dimensional array.** `%d`, `%3d`,
  `%x` and the rest of a `[2][3]int` were "cannot tell the type of this argument",
  where `%v` printed it; they print it row by row as fmt does, and an array of
  bytes under %s, %x, %X and %q as a text a row, "[6869 dead]".
- **printf's float verbs take the '#' flag.** It keeps the decimal point, `%#.0f`
  of 2 being "2.", and %g's trailing zeros, `%#g` of 1.5 being "1.50000", as fmt
  writes them; it was refused.
- **printf's %U takes a width and a precision, and '#' is taken where fmt gives it
  no meaning.** `%8U` and `%.6U` were refused, and so were `%#s`, `%#c` and `%#t`,
  which fmt prints as it prints the verb without the flag. `%#U`, which writes the
  character where Unicode calls it printable, is still refused: this target has no
  room for the table that decides.
- **printf's %q takes flags, a width and a precision.** `%-12q`, `%+q`, `%#q` and
  `%.3q` were refused, "%q is printed by a helper here". They are fmt's now: a
  precision cuts the string to that many runes before it is quoted, '+' escapes
  every rune past ASCII as \u or \U, '#' backquotes a string that can be, and the
  width pads the quoted text; a rune takes '+' and the width.
- **printf takes %F and %O.** %F is %f by another name, and %O is octal with
  the "0o" prefix, `%O` of 8 being "0o10"; both were "unknown formatting verb".
- **A defined byte slice type converts from a constant string.** `Frame("PING")`
  for `type Frame []byte`, or a defined type over []rune, was refused in every
  position, "cannot convert to Frame", where `[]byte("PING")` worked. It is the
  same slice literal under the type's name, and the lifetime rules govern where
  its backing may go as they govern the unnamed one's.
- **printf's hex dump takes flags, a width and a precision.** `% x` of a byte
  slice or a string -- the usual way to print a frame -- was refused, "does not
  take a width or precision yet", the space being neither, and so were `%#x`,
  `%-12x` and `%.4x`. They print as fmt prints them: a space between the bytes, 0x
  ahead of the dump or of each byte, a precision counting bytes, the width padding
  the whole. A String() method's text dumps under the same rules, and `%-8s` of a
  byte slice, refused the same way, pads as a string does.
- **Complex numbers are specified, planned for release 1.1.** specs.go's new
  "Complex types (planned)" says what they are to be: Go's complex64 and
  complex128, a value two floats at this target's float precision, with Go's
  operators, built-ins, conversions and printing. Until they land, what names one
  says so where it is written, "complex numbers are not supported yet": an
  imaginary literal, `x := 2i`, was an identifier out of place ("expected ;"), and
  complex64 and complex128 were "undefined". A program declaring a name of its own
  called complex64 is unaffected.
- **A for clause's target may go through a call**, `getp().x, i = getp().x+1, i+1`
  in the post and the same in the init, as a statement's may since this release.
- **A select clause may be written on one line.** `select { case v = <-ch: a = 1 }`
  did not parse, "expected ;" at the closing brace: a select clause's statements
  each had to end in a semicolon, where a switch clause's and a block's last one
  need not, as in Go.
- **A target may be reached through a call's value, and a list's later target may
  hold a call.** A store through a pointer or a slice a call's value holds,
  `mkw().q.y = 2` and `mkw().s[1] = 3`, was "only simple and field assignment
  targets are supported yet"; a list headed by one, `getp().x, gp.y = 5, 6`, was
  "unsupported target in a multiple assignment"; and `gp.y, getp().x = 7, 8` did not
  parse. The call is bound ahead of the statement, where Go evaluates a target's
  operands: `bump(1).x, bump(2).y = val(3), val(4)` runs 1 2 3 4. A target that is
  only a call, `a, f() = 1, 2` or `f() = 5`, is refused in Go's words. A target
  through a call in a for clause's post is still refused.
- **A call's array result may be printed.** `println(mk(1))`, `printf("%v",
  p.Union(q))` and `printf("%d", three(2))` were "a call returning an array must be
  bound to a variable first", where a deferred print of the same took it: C returns
  no array, and only the defer had somewhere for the call to write. The print binds
  it now, with its other arguments and in their order, and prints it as it prints an
  array variable.
- **A method may be called on a call's array result.** `mk(5).Count()`,
  `p.Union(q).Union(r)` and `box.get().With(3).Count()` for a `type Set [4]uint32`,
  through an interface's slot as well, were refused in every position a value
  stands in -- a declaration, an assignment, an argument, a condition, a switch tag,
  a range, an index, a comparison, a deferred call's argument -- and as a statement:
  "unsupported call in expression", "cannot infer a type". C returns no array, so
  the call is a statement writing a temporary, and the compiler knew that of a
  call's array that is indexed and not of one that is a receiver. Each call runs
  once, in Go's order. Deferring one or starting one on a cog, `defer
  mk(5).Count()`, and a parenthesised receiver, `(mk(1)).Count()`, are still
  refused.
- **A conversion to a slice or an array type written out is spelt as Go spells
  it.** `[]int(xs)`, `[3]int(s)` and `[]int(get())[1]` were syntax errors -- the
  grammar gave a bracketed type a composite literal and no call -- and the
  parenthesised `([]int)(xs)` was required instead, the one place the parenthesis
  restriction in specs.go applied. The grammar takes a call after the type now, and
  a suffix after the call. That costs one LL(1) decision, which the generated parser
  settles as Go does: `[]func()(x)` is a type whose result is x, so a conversion to
  `[]func()` is written `([]func())(x)`, in both. What Go asks of such a conversion
  is asked, in Go's words: between slices and arrays the element type is kept and an
  array converts to nothing but its own type -- `[]string(xs)` for an []int and
  `[]int(a)` for an array are refused -- and of the basic values only a string
  converts, `[]byte(s)`, which is refused as the allocation it needs unless s is a
  constant (below). The parenthesised spelling is asked all of it too; the emitter
  had refused most of its mistakes as "cannot infer a type". `len` of a bracketed
  conversion and a reslice after one, `len([3]int(s))` and `t := []int(s)[1:]`, are
  refused, as the parenthesised forms were.
- **A slice of a defined type is of that type, and keeps its methods.** `c :=
  l[1:]` then `c.Sum()` for a method of a `type L []int`, `l[1:].Sum()`, `mk().Sum()`
  for an `mk` returning L, `defer l[1:].Show()`, `append(l, 4)`'s result, and `t :=
  s[1:]` of a `type S string` were each refused, where Go types all of them L or S.
  A field of a defined slice type could not be sliced at all, `h.xs[1:]`.
- **A call through a function value takes what a call of a declared function
  takes.** A concrete value handed to an interface parameter, `f(&d)` for a `f
  func(Reader)`; nil handed to a slice parameter; and a multi-result call forwarded
  as the arguments, `f(two())`. Each was refused about the generated C wherever the
  value was not one the compiler could bind to a declared function: a literal, a
  function-typed parameter, a package variable, a table's slot, a field set on two
  paths, a call's result.
- **A variadic call may be deferred or started on a cog.** `defer show("x", 1, 2)`
  and `go work(1, 2)` did not build -- a declared function, a function value, a
  method and a literal alike -- where only the spread form, `f(xs...)`, did. A
  deferred one packs the values its defer statement captured, as Go evaluates them
  there; a goroutine's are packed on its own stack for the length of the call, and
  a callee that keeps its variadic parameter beyond that is refused, as for any
  pack.
- **The address of an array literal has a type.** `pa := &[3]int{1, 2, 3}`,
  `&[...]int{...}`, `&Row{...}` for a defined array type and a package variable
  given one without a type written were refused as "cannot infer a type", and a
  range over one as "ranging an integer yields only the index". Each is a pointer to
  the array the literal spells, as a written `*[3]int` is.
- **A declaration may read through a parenthesised head.** `x := (&p).x`, `x :=
  (get()).y`, `x := (arr[1:])[1]` and `x := (&arr)[k]` were "cannot infer a type",
  while the same reads worked wherever else a value stands.
- **A package array may stand behind a parenthesised address.** `(&arr)[0] = 10`
  was "only assignment to a simple variable is supported yet" and `(&row).Set(1, 7)`
  "unsupported call target" for a package array, where a local array's worked.
- **A variadic parameter may be of an array type.** `func f(xs ...[3]int)` was
  refused as "unsupported type", with no position, and `func f(xs ...A)` for a
  defined array type compiled to C neither compiler took. Both work in a direct
  call, a spread, a method, a function value, a deferred call and a goroutine, each
  element a copy as Go has it.
- **A call through an interface may be deferred or started on a cog.** `defer
  s.Show(1)` and `go w.Run(ch)` for an interface value never compiled -- "unknown
  package s", "only <pkg>.<Func>(args) ... call statements are supported yet", or C
  calling a function nothing declares -- in every receiver shape. The value is
  evaluated where the statement stands, as in Go, and a nil one panics there.
- **A labeled select is a break target.** `sel: select { case <-ch: for { ... break
  sel } }` leaves the select, as in Go; it was refused as "invalid break label sel:
  not a for or switch".
- **A parenthesised address of a CHAIN may be a target or a receiver.** `(&h.v).x =
  9`, `(&h.a)[0] = 8`, `(&ga[k]).x = 6`, `(&h.v).m(3)` as a statement, deferred or
  started on a cog: Go reads each as the chain with the steps written after it, and
  only a bare name was peeled that way, so eleven such programs were refused ("only
  assignment to a simple variable is supported yet", "unsupported call target")
  while the same expressions read right.
- **A function type may name itself as its result: the state-function idiom.**
  `type stateFn func(*lexer) stateFn`, the way Go writes a lexer or a protocol as a
  state machine, was refused as `emit: unsupported type "stateFn"`, with no
  position, locally too. It works wherever a function value does: a declared
  function, a literal, a method value and a method expression as values of it, a
  call through one returning the next, in a field, a table, a channel and a package
  variable, on a cog, deferred and across packages, with parameters of any kind, a
  variadic one included. The type among several results, `func(int) (int, Step)`,
  or under a pointer or a slice, and a parameter of the type itself, `func(v V) V`,
  are still refused.
- **A value ranged out of a table of a named function type may be called.** `for _,
  h := range handlers` over a `[2]Handler` or a `[]Handler` whose type was written
  out gave h the element's type by name and no signature, so `h(x)` was "cannot call
  non-function h". A call through it is checked against the signature, as a call
  through any function value is.
- **Another package's function type may be called through a variable, a parameter
  or a field.** `var f lib.Fn = lib.Dbl; f(3)`, a parameter of type `lib.Fn`, and
  `b.F(4)` for a function field of a `lib.Box` were "cannot call non-function f" and
  "type lib.Box has no method F": the type was looked up by its bare name in the
  importing package. Where that package declared a type of the same name, the
  program was refused against the wrong one -- `var f lib.Fn = lib.Dbl` as not the
  main package's `func(string) string`.
- **A function received from a channel may be called.** `job := <-work`, `job, ok
  := <-work`, `case job := <-work:` and `for job := range work` gave job the
  element's type by name and no signature, so `job(x)` was "cannot call
  non-function job"; from a channel of an unnamed function type it carried nothing.
- **A parenthesised function value may be called.** `(pick())(2)`, `(fs[0])(3)`,
  `(h.f)(4)` and `(<-fc)(5)`, as a value, as a statement and deferred, were "this
  form is not supported yet" or "unsupported call target": only a bare name in
  parentheses could be called. Started on a cog, `go (h.f)(2)`, it is still refused.
- **A function element may be deferred or started on a cog.** `defer fs[i](x)`,
  `defer h.tbl[i](x)`, `go fs[i](x)` and `go arr[i](x)` -- a cleanup or a worker per
  slot of a table -- were refused; the element and its index are read at the
  statement, as Go reads them.
- **An if or a switch may carry an assignment as its init statement.** `if err =
  f(); err != nil` -- the idiom a declared err invites -- `if a, b = f(); a < b`,
  `if h.n, ok = x, y; ok` and `switch err = f(); { ... }` were syntax errors: the
  headers took only `:=`. The assignment stores into any target a statement's does,
  every value read before a target is written. A switch needs the `;` after one;
  a compound assignment, an increment or a send is still not provided there.
- **A channel's element may be a struct holding an array.** A message with a
  payload, `chan Msg` for a `type Msg struct{ kind int; data [3]int }`, was refused
  as holding an array the target's C compiler cannot pass or return by value. It is
  sent, received -- by a declaration, an assignment, the comma-ok form, where a
  value stands, `(<-ch).data[1]`, a range and a select -- and a closed channel
  yields its zero, each a copy as Go has it. A parameter, a result or a value
  receiver of such a struct is still refused.
- **A constant string converts to a byte or a rune slice.** `[]byte("AT+RST\r\n")`
  -- how a command buffer is written -- `[]rune("héllo")` and `[]byte(k)` of a named
  constant were refused as a conversion needing allocation. A constant's length is
  known, so the slice is a slice literal's by another spelling: a backing array of
  the block, fresh each time the conversion is evaluated, or a static one for a
  package variable, and the lifetime rules hold it to the block as they hold a
  literal's. `[]byte(s)` of a variable is still refused, being a copy of a length
  known only at run time.
- **A method returning an array may be called through an interface.** An
  interface declaring `Read(k int) [3]int` was refused as "cannot return an array
  beside another result" -- of its one result. The call works in every position an
  array result does: a declaration, an assignment, an argument, an index, a return,
  a range, a statement, a deferred call and a goroutine's, through an embedded
  interface and through a field.
- **A call returning an array may be a deferred or started call's argument.**
  `defer record(use(), mk())` was refused as "cannot infer the type of a deferred
  call argument", and `go record(use(), mk())` as "must be bound to a variable
  first". The call writes into the capture, or into the goroutine's slot, where the
  statement stands, in its turn among the arguments.
- **A for loop's init may take one call's several results.** `for a, b := two(); a
  < b; a++` and `for x, h.n = two(); ...` were refused as "assignment mismatch: 2
  variables but 1 value". The call runs once, before the first test, and a name it
  declares -- one shadowing an outer name of another type among them -- is what the
  condition reads.
- **A struct holding an array may be a parameter.** Every such parameter was
  refused, "holds an array, which the target's C compiler cannot pass or return by
  value; use a pointer". It is received by pointer and copied on entry, as an array
  parameter is: through a direct call, a method, an interface slot, a function
  value, a method value and a method expression, a literal, a variadic call, a
  deferred and a started one, and across packages -- the callee's copy its own.
- **A struct holding an array may be a value receiver.** `func (b Buf) Sum() int`
  was refused for the parameter's reason. The receiver is received by pointer and
  copied on entry as the parameter is: called on a variable, a package variable, a
  field, an element, a pointer and a literal, through an interface, promoted from an
  embedded struct, as the method expression `Buf.Sum`, deferred -- the receiver taken
  where the defer stands -- and started on a cog.
- **A struct holding an array may be a result.** A function or a method returning
  one was refused where it was declared. It is written through an out parameter, as
  an array result is: returned from a literal, a variable, a named result -- held
  until the defers have run, which may write it -- or another such call; called
  directly, as a method, through an interface, a function value, a method value and a
  method expression, deferred, on a cog and across packages; read where it stands,
  as an argument, a receiver, a field and an element, stored and thrown away. An
  array field of one is read where it stands too: `x := mk(1).data`, `len(mk(1).data)`,
  a range over it and a comparison, the call made once.
- **And beside another result.** `Pop() (Frame, bool)`, the shape a ring buffer
  writes, was the last by-value boundary refused. The result struct, which holds the
  array too, goes through the out parameter the same way, each value stored into its
  field -- after the values are taken and, with defers, as they leave the named
  results -- and every place a call of one is made hands it the storage: a
  declaration and an assignment, a return and arguments forwarding it (`return f()`,
  `use(f())`), a package variable's initializer, if, switch and for headers, function
  values, method values and expressions, interfaces, defer, go, and other packages.
- **An array may be a result beside another.** `Read() ([4]byte, error)`, a fixed
  buffer read with an error, was refused: "cannot return an array beside another
  result". It travels through an out parameter the way a struct holding an array
  does -- the result struct holds it -- and is copied in and out with memcpy; a named
  array result is the array it names, and a package variable given one a package
  array. A lone array result is as it was, and a function TYPE returning one is
  still refused.
- **A for loop's post may take one call's several results.** The iterator idiom `for
  v, ok := next(); ok; v, ok = next()` was refused, "a for-loop post statement
  assigns 1 values to 2 targets"; the init had taken one call's results since the day
  before. The post runs where a `continue` reaches it, as a post of several targets
  always has.
- **Printing a pointer to an array, a slice of arrays, and a struct holding an array
  that a call returns.** printf's `%v` of a pointer to an array prints "&[1 2 3]" or
  `<nil>` as fmt does, and its dereference `*pa` the elements; a slice of arrays prints
  row by row under `%v` and println. Each was refused as "not supported yet". A struct
  holding an array returned by a call or written as a literal, `printf("%v",
  mk(3))`, was refused as "printed from a variable; bind it to one first".
- **`(*p).data` is `p.data` for an array.** A range over an array reached through a
  parenthesised dereference was "ranging an integer yields only the index", and
  `len`, the copies, the comparisons and the prints of one were refused alike.

### Fixed

- **A float constant halfway between two floats is the one Go names, on the
  board.** A constant whose shortest decimal lies exactly halfway between two
  float32s -- `2.000872e+09` is between 2000871936 and 2000872064, and Go takes the
  even one -- went into the generated C as that decimal, which the target's C
  compiler rounds either way: `f == 2.000872e+09` was false on the board for an `f`
  holding 2000871936, and `var g float32 = 2.000872e+09` held 2000872064, in
  silence (`doc/float-literal-tie.c`). Such a constant is written in hex now, which
  that compiler reads exactly. Only large values have such a decimal: 1613 of 2.4
  million float32s sampled, all integers near 2e9 and 7e12. Found by the fuzzer's
  board sweep, seed 479; reported upstream as flexprop#112.
- **A literal of a defined slice type prints as one.** `printf("%v", IS{4, 5})`
  for a `type IS []int` printed an address in silence, where Go prints `[4 5]` --
  the literal had no type where it stood as a value, and a print takes what it
  cannot type for an integer -- and `len(IS{1, 2, 3})` was refused. An index or a
  method called on such a literal directly, `IS{4, 5}[1]` and `IS{6, 7}.Sum()`, is
  refused still; through a variable both work.
- **A variable may be named like a type the target's library defines.** A local
  called `FILE`, `DIR` or `div_t` built on the host, where C lets a local shadow a
  type name, and failed on the target, whose compiler cannot parse one: "syntax
  error, unexpected type name `FILE'". Every such name is renamed wherever it
  stands now. Found by the fuzzer's board sweep once it named things so.
- **A backend crash is reported as one.** Given a function too big for it, the
  backend says "exceeded local register limit" and then crashes
  (`doc/register-limit-crash.c`); `ogo build` printed a Go stack trace of the whole
  compiler after that. It ends with "flexcc crashed: ..." now, and exit status 1.
- **A local of any kind may be named what C reserves.** An array, a slice or a
  channel named like a C keyword or macro -- `long`, `EOF`, `unix` -- was declared
  in the generated C under the name as written while every read of it was
  renamed, and so were an array parameter, every named result and a range value
  holding an array or a struct: the program did not build, or a struct range value
  was "EOF has no field b". So were a constant declared in a function, `const long
  = 5`, an interface-typed local and a parameter the body never reads. A scalar, a
  struct, a string or a pointer always worked. Found by a COBS framing program's
  `var long [260]byte`, and the fuzzer names things so now and then.
- **A member a parenthesised value or a named literal lacks is reported.**
  `(&gp).in.nosuch`, `P{}.in.nosuch` and `(&gp).m().nosuch` were "this form is not
  supported yet" -- about a typo -- where the valid form of each works; each is
  "type Q has no field nosuch" at the field now.
- **A member a call's result lacks is reported where it is written.** A misspelt
  field on what a call returns, `getp().nosuch`, read, written or stepped through,
  reached the generated code, which said "unsupported call in expression" -- no
  position, no field -- or, as a target, "cannot assign to this target through a
  call's result", a form that works. It is "type P has no field nosuch" at the
  field now, at any depth past the call: `getp().in.nosuch`, `gp.m().nosuch`, and
  `mk().nosuch` through a function value.
- **A program may use a name the emitter joins from two.** C has no methods,
  packages or interface tables, so the generated C names them by joining two names
  with an underscore -- type `led`'s method `on` is `led_on`, interface `Shape`'s
  table `Shape_vt`, package `sensor`'s `read` is `sensor_read` -- and a program
  written C's way may give something of its own the same name. The two collided: a
  function `led_on` beside that method, or a `sensor_read` of the main package's
  beside that package's, failed to build in generated C, and a type `Shape_vt` was
  merged with the table in silence, `v.a+v.b` reading 0 on the board for 3. A
  local of such a name shadowed the join where it was used, `led_on := 3` before
  `l.on()` calling an int. The program's names keep theirs; the joined one moves.
- **A program may use any name the target's C library has taken.** A function
  called `read`, `write`, `open`, `close` or `creat`, a type called `FILE` or `DIR`,
  and a field, a local or a package variable called `EOF`, `BUFSIZ` or `SEEK_SET`
  reached the generated C under its own name, where the library had declared it
  first: `close` and `write` failed to build inside the library's own posixio.c,
  a field `EOF` was `_Bool (-1);`, and a function `clock`, `access` or `gets` built
  with a backend warning. The emitter renamed a hand-picked list of such names; it
  renames every one now -- each name the target's headers declare, its library
  sources define and its system modules provide, and each macro its headers and
  the host's define -- listed from the backend's own include tree (`cnames.go`,
  kept current by `TestCNames`). None of the programs that did build was seen to
  run wrongly on the board.
- **A for clause's post that steps a pointer, a slice or a function is refused.**
  `for i := 0; i < n; p++` for a pointer built pointer arithmetic in silence, the
  post's check asking only for a type it could name; it is "operator ++ not defined
  on p: it is a pointer", as the statement `p++` is.
- **A function with many string constants in its calls builds.** Every constant
  string was built afresh at each call taking it, into cog registers the target's
  compiler never gives back: a command dispatcher of 25 `strings.HasPrefix(line,
  "...")` cases and 25 prints failed to build, "fit 480 failed", and a function of
  200 such calls took five minutes to be refused with "exceeded local register
  limit". A constant string is one file-scope header now, named where it is used,
  and those programs build in a second.
- **%T pads as fmt does, and so does a nil interface under %v.** `%08T` printed
  "  main.P" on the host and "main.P" on the board for Go's "00main.P", `%.3T` of
  an interface holding nothing cut "<nil>" to "<ni", and a nil error under `%8v`
  or `%-8v` was not padded at all, which throws a log's columns out of line.
- **Many hex dumps in one function build.** printf handed every string and byte
  slice under %x, %X and %q, and a byte slice under %s, to its helper through a
  temporary, and each temporary is a cog register on the target for good:
  forty-five plain `%x` dumps in one function failed the build, "fit 480 failed".
  A variable's or a field's bytes are handed over as a pointer and a length now,
  which costs the call nothing -- those forty-five spend 19 registers where they
  spent 173.
- **A padded bool builds in a program with no string of its own.**
  `printf("%8t", ok)` pads the word through a helper that takes a string, and
  without a string elsewhere in the program the helper came without the type it
  names: `ogo build` failed with a syntax error in the generated C.
- **%q of an integer that is no rune prints '�', as Go does.** A negative value
  was taken for a control character and written as its unsigned bits, `%q` of -1
  being '\xffffffff' -- in silence, on the board as on the host.
- **A width or a precision counts an invalid byte as one rune.** `%-4s` of "\xad"
  padded by four where Go pads by three, and `%.1s` of "\xad\xbeZ" printed all
  three bytes where Go prints one: a rune was recognised by its lead byte, so a
  stray continuation byte counted as nothing and a sequence cut short as one
  rune. Silent, on the board as on the host; the bytes a device sends are what a
  protocol log prints.
- **A struct field whose type does not resolve is reported at the type.** `type T
  struct{ c foo }` said "undefined: c", the field taken for an EMBEDDED one, whose
  type is missing too; the error at `foo` came second on the line and was never
  shown. It says "undefined: foo".
- **A type switch case naming no type says so.** `case nope:` for a name nothing
  declared was "a type switch case names a pointer type, an interface type, or
  nil", `case *nope:` was "*nope does not implement I", and a variable in either
  place the same; they are "undefined: nope" and "v (local variable) is not a
  type".
- **A for clause's post binds what it needs inside the loop.** A post of several
  targets whose values needed binding -- an operand with an effect beside another,
  an index with one, a call returning an array -- bound it ahead of the whole loop,
  where it ran once: `for i, j := 0, 0; i < 3; i, j = i+1, f(7)+f(8)` called f(7)
  once for three iterations, silently, and `i, j = f(i), j+1` did not build. A post
  of one assignment was right.
- **A method called on a conversion is a call where a print orders its arguments.**
  `println(T(3).bump(), g)` for a bump writing g printed 3 0 on the host, the
  conversion counting as pure and the arguments left to C's order; it prints 3 1, as
  Go does. The target's compiler had taken them left to right already.
- **A print argument whose type is an array's typedef is copied, not assigned.** A
  print binds its arguments ahead of itself where one of them does something, and a
  conversion to a defined array type, `Buf(a)`, or a dereferenced pointer to one,
  `*p`, was bound by assignment, `Buf t = a;` -- which is no C: `printf("%v %d",
  Buf(a), tick())` was refused by the host's compiler, "invalid initializer", and
  built by the target's in silence. It is copied as any array is.
- **A variadic call through a function value read its arguments as the slice.**
  `f(1, 2, 3)` for a `f := func(xs ...int) int { return len(xs) }` printed 2 on the
  board, where Go prints 3: the three ints went where the slice header goes, which
  is three words. With another count the call was refused.
- **A function passed to a call through a function value arrived as garbage on the
  board.** The target's C compiler hands the callee garbage for a function NAME
  passed to a call made through a function pointer -- `apply(dbl)` for a literal
  `apply` printed 3160 for 6, or never returned -- where gcc is right, so only the
  board showed it. A callback taken by a literal, an interface's method or a value
  in a field or a table was each affected, with a declared function, a literal or a
  method value as the argument. The function is bound to a temporary first, which
  the target passes right; `doc/funcptr-arg-to-indirect-call.c` reproduces it in
  plain C.
- **Every element of a slice of functions was its first, on the board.**
  `table[i](x)` for a `[]func(int) int`, a range over one, a variadic parameter of
  funcs, a slice field, `pick(fs, i)`, a store `fs[i] = f` and an append of one each
  read or wrote element 0: the target's C compiler drops the index of a subscript
  through a pointer to function pointers, which is how a slice's element is
  reached, so a range over a three-entry table printed 60810 for Go's 60525. gcc is
  right, and an ARRAY of functions was not affected, so the host tests and the run
  cases, which used arrays, passed. `doc/funcptr-subscript.c` reproduces it in plain
  C and names the line in the backend.
- **A constant passed to a float parameter through a function value arrived as
  garbage on the board.** `h(3)` for an `h := half` taking a float64 printed 3e-45
  where Go prints 1.5, and so did a call through an interface's method, a package
  variable, a table's slot, a struct field, a defer statement's arguments and a
  goroutine's callback: the target's C compiler converts an argument to its
  parameter's type only when the function type names the parameter, and the ones
  written for function values and interfaces named none. They name their number and
  bool parameters now; `doc/unnamed-param-no-conversion.c` reproduces it in plain C.
- **A call of an element through a pointer to an array read past the array.**
  `pa[k](3)` and `(*pa)[k](3)` for a `pa := &table` of functions indexed the
  pointer rather than the array it points at: C that gcc refused and the target's
  compiler built with a warning. Reading the element into a variable first was
  right.
- **A call through a dereferenced slice was dropped.** `(*ps)[i](x)` as a statement
  emitted nothing -- the call vanished without a word -- and as a value C with an
  empty operand, which neither compiler takes; `x := (*ps)[i](x)` was refused as
  "cannot infer a type", and `(*ps)[i].M()` for a slice of structs went the same
  ways. Each is the call on the slice ps points at now, and a call the compiler
  cannot lower is refused where it used to be left empty.
- **The address of an array or a slice literal outlived its storage.** `return
  &[3]int{7, 8, 9}`, a package variable given one in a function, a store past the
  block it was written in, a send, and a call that keeps its argument each compiled
  to a pointer into a dead frame -- and `return &[]int{7, 8}` to one at a local
  header -- where `&T{...}` of a struct was refused in every one of them. They are
  refused now, in the same words.
- **A package variable given the address of an array literal pointed into a dead
  frame.** `var gq *[2]P = &[2]P{{1, 2}, {3, 4}}` was a compound literal of the
  function that initializes the package, and on the board a later call left `9552
  3928` where Go prints `3 2`; a store through it wrote into the stack. It is the
  package's own static object now, as a struct literal's has been.
- **A method called on an interface returned through a function value ran the
  call twice, and read garbage on the board.** `p(1).Area()` for a function value
  p, `h.p(2).Area()` through a field holding one and `hd.Get().Area()` through
  another interface read the table and the data off the call written out twice: the
  call ran twice, and on the target the result came back as -2063597568 for 6. It
  is read once now, as a direct call's always was.
- **A call through a nil interface reached through an element, a field or a call's
  result did not panic.** `arr[1].Area()` of a nil element, `h.s.Area()` of a nil
  field and `none().Area()` read the method table from address zero and printed
  garbage on the board, then carried on; they panic now, as a call on an interface
  variable already did.
- **A variadic method called through an interface did not pack its arguments.**
  `lg.Log("a", 1, 2, 3)` for a `Log(prefix string, xs ...int)` handed the ints over
  where the slice header goes, for every element type, and neither compiler took
  it. An implementation that keeps its variadic parameter is refused through the
  interface, as it is when called directly.
- **A deferred call with an array literal argument did not build for the target.**
  `defer show([3]int{1, 2, 3})` was copied with the target's `memcpy`, a macro,
  which read the commas inside the literal's braces as arguments of its own.
- **The compiler panicked on a variadic call that packs nothing.** `keep()` for a
  `keep(xs ...int)` that stores its parameter read a refusal's position off an empty
  argument list -- "index out of range" -- and `go keep()` was refused for a pack
  never built. Nothing packed is the nil slice, which hands no storage over.
- **nil did not reach every place a slice is wanted.** A DEFINED slice type took
  the null pointer instead of the zero header in a return, an assignment, a field
  store and an argument -- `return nil` for an `L`, `l = nil`, `h.ls = nil`,
  `takeL(nil)` -- and so did an element of a variadic of slices, `f(nil, nil)` for
  an `xs ...[]int`, a `ch <- nil` on a channel of slices and an `append(rows, nil)`
  onto a slice of them. Both compilers refused the C; a `[]T` written out was
  already right in the positions it had been taught one at a time.
- **A literal with a nil SLICE member did not build for the target.** `H{1, nil}`
  for a `vs []int` emitted `0` where the header is a struct, which the target's
  compiler refused outright ("Expected multiple values") -- in a package variable, a
  local, an argument and an assignment alike -- and gcc took only with a
  missing-braces warning. It is the zero header now, as an interface member's nil
  already was.
- **A labeled break out of a select, a switch or a nested loop was not seen to end
  its loop.** The statement after `loop: for { select { case v := <-ch: ... break
  loop } }` -- the usual way out of a select loop -- was refused as unreachable code;
  and a function ending in such a loop, which Go refuses as "missing return", was
  accepted and compiled with no return on the path the break takes: on the board the
  call returned 0 in silence. Both follow Go now.

- **`%T` of a slice of a defined type printed the type it is defined over.**
  `printf("%T", l[1:])` for a `type L []int` printed `[]int`, of `append(l, 4)` the
  same, and of `s[1:]` for a `type S string` printed `string`, where Go prints
  `main.L` and `main.S`.

- **A slice converted to an array is a copy of it, and a short one panics.** Go
  copies the slice's first elements (since 1.20); `a := A(s)` for a `type A [3]int`
  declared a slice ALIASING s instead -- a later store into s showed through a,
  `len(a)` was s's, and a shorter s read past its length in silence -- while `var a
  A = A(s)` and `take(A(s))` produced C that did not compile. It is a copy now,
  wherever a value stands, and a slice too short panics as in Go, "cannot convert
  slice to array or pointer to array with length 3". Indexing the conversion,
  `A(s)[1]`, and ranging over it are refused.
- **Another package's function of several results, taken as a value, printed
  garbage on the board.** `var two func(int) (int, int) = lib.Two`, `mk :=
  lib.Make` for a struct result, and the same as an argument, a literal's element,
  a field or a send: the value named the function itself rather than the wrapper
  one of this package's is taken through, so the call handed it an out parameter it
  does not take. The target built it with a warning and printed `6881376 522240`
  for `3 6`; the host's compiler refused it.
- **A deferred call through a function field of a chain read the field at the
  return.** Go reads a deferred call's function where the defer stands; a field
  holding one was captured only directly on a variable, `defer h.f(x)`. `defer
  gh.in.f(4)` on a package variable, followed by a store into `gh.in.f`, called the
  new function -- 89 for 84 on the board -- and the same through a local, `defer
  h.in.f(1)` or `defer hs[0].f(2)`, did not compile.
- **Another package's function variable, deferred or started on a cog, was read
  late.** `defer lib.Hook(1)` and `go lib.Launch(2)` took the member for a function
  of that package; a VARIABLE holding one was called through at the return, and on
  the cog when it ran, so a store into it after the statement changed which
  function ran -- 89 and 9 on the board where Go prints 81 and 2.
- **A goroutine started through a function field of a chain did not compile.** `go
  gh.in.f(4)`, `go hs[0].f(2)` and `go h.in.f(1)` took the field for a method of the
  struct holding it and called an `In_f` nothing declares.
- **A struct copied out of a variable holding a local's address was refused.**
  `lastErr = p.err`, where `err` is a struct of an int and a string and ANOTHER field
  of p points at a local, was refused as holding a pointer into that local -- every
  struct type counted as able to carry one. A struct carries what its fields can:
  a pointer, a slice, an interface, an array or a struct of those.
- **The address of a field or an element stored into an interface was its
  variable's.** `var n Named = &o.Base` for an embedded `Base` held the outer struct
  under the outer type's method table, so where `*Outer` implements the interface
  too, `n.Name()` called Outer's method where Go calls Base's, and `%T` printed
  `*main.Outer` -- built without a word, and measured on the board. Where the outer
  type does not implement it, `&h.a` and `&h.qs[1]` were refused as "H does not
  implement Named", and `&arr[1]` of an array variable as "an interface holds a
  pointer", or at package scope as needing "a variable to point at".
- **An array result took its value after the deferred calls ran.** `return ga`, in a
  function returning `[3]int` with a deferred call writing `ga[0] = 100`, returned
  100 where Go returns 1 -- from a variable, a field, a dereference, another call's
  result and a method alike -- and a deferred write to a NAMED array result, `defer
  setr(&r)`, was lost under the operand. Built without a word; the board printed
  what the host did.
- **A call returning an array whose value nobody reads.** `mk()` as a statement,
  `r.doubled()` for an array receiver, `_ = mk()`, `var _ = mk()` and `defer mk()`
  were refused as "must be bound to a variable first". A receiver reached through a
  chain, `h.in.mk(3)`, a deferred method and a call started on a cog, `go mk()`,
  went out without the out parameter the result is written through: the target's
  compiler warned "Bad number of parameters" and built a binary, and on the board
  `gh.in.mk(3)` printed -242832376 where Go prints 3.
- **A return with a defer stored its named results one after another.** `return b,
  a` for named results `(a, b)` returned 2, 2 where Go returns 2, 1 -- for ints,
  strings, slices, structs and interfaces alike, built without a word and measured
  on the board -- because the second value read `a` after the first store had
  overwritten it. A named result the body never names, with a defer, was stored
  into a variable the C never declared, which both compilers refused.
- **An array result bound ahead of a list ran ahead of the values before it.**
  `println(use(), mk()[1])`, `sum(use(), mk())` -- a direct call, a method, an
  interface slot, a function value -- `printf`, `print`, an array literal holding a
  call, `return use(), mk()[0]`, and a deferred or started call's arguments each
  called mk before use, where Go calls them left to right. Built without a word;
  the board printed what the host did.
- **A struct holding an array of 12 or 16 bytes did not build where it was copied
  by assignment.** The target's C compiler copy-initializes and assigns such a
  struct only at some sizes -- "Unable to multiply assign this target" at 12 and 16
  bytes, where 3, 8 and 20 build -- so a range over a slice or an array of them, a
  swap, `x, ok = y, true`, a variadic call's pack and append (whose helper also took
  the value by value, refused at every size) failed to build for the target. Each
  copies with memcpy now.
- **A blank target of a multiple assignment bound its value to a temporary nothing
  read.** `_, _ = a, b` did not build under -Werror, an unused variable to both
  compilers, and spent a cog register. A blank target binds nothing now; its value
  is evaluated only where it does something.
- **A range over an array reached through a pointer read the array live.** Go ranges
  over a copy of an array, taken when the loop begins, and the copy was made only
  where the body could write the operand's ROOT -- so `for i, v := range p.data {
  gb.data[2] = 99 }` for `p := &gb` handed out the write, and so did `range
  getp().data` and an array in a slice's element: 99, 99, 55 and 66 on a P2-EDGE for
  Go's 3, 3, 4 and 0, without a word. What a pointer, a slice or a call reaches is
  storage any name reaches, and is asked about as a dereference is.
- **printf read a local that a String() had written through a pointer.** fmt
  evaluates every argument before it formats any, and a print here binds the
  arguments after one whose formatting calls a method -- but it took a local to be
  out of the method's reach by its name, and a receiver may hold its address:
  `printf("%v %d", s, n)` for `s := S{&n}` whose String() writes `*s.p` printed 77
  on a P2-EDGE where Go prints the 1 it took first; a parameter, a struct value and
  an array alike. An array argument could not be bound at all, and asking gave up
  binding every other argument of the print; it is copied into a temporary now.
- **An array printed where it stands printed an address.** `printf("%v", ...)`,
  print and println of an array literal, a field, an element, a row of a grid or a
  field of a call's result printed the address of its storage where Go prints the
  elements -- 8248 for `[2]int{1, 2}`, 9300 for a field's [4 5 6] on a P2-EDGE --
  without a word from either compiler; only a variable and another package's array
  printed right. A multi-dimensional array printed its rows as elements, with a
  warning from the target's C compiler. Each prints its elements now, row by row,
  and one with an empty dimension its brackets, "[]" or "[[] []]".
- **A deferred print of an array printed addresses, or the array at the return.**
  `defer printf("%v %v", h.a, ga)` copied each array where the defer stands and
  then printed the copies with %d and a package array by its name at the return:
  8988 9000 9012 [11 2] on a P2-EDGE for [4 5 6] [1 2 3] [7 8] [1 2]. An
  element-wise verb of a local one, `defer printf("%d", r)`, was refused as "cannot
  tell the type of this argument". Both print what the defer took.
- **A variadic function returning an array did not build where it was called.**
  `frame(1, 0xDE, 0xAD)` for a `frame(kind byte, body ...byte) [12]byte` passed the
  values where the slice goes; the target refused the call. They are packed as any
  variadic call's are.
- **A method expression or a literal returning a struct holding an array did not
  build where it was called.** `Buf.Dbl(b)`, `(*Buf).Twice(&b)` and `func() Buf {
  ... }()` called the lifted function as though it returned the struct, which travels
  through its out parameter, and the target refused the C. And such a struct returned
  as a literal holding an array value, `return Buf{b.n * 2, b.arr}`, was refused
  outright: it is built in place, as a declaration builds it.
- **The address of a literal holding a struct with an array did not build.** `r :=
  &Rack{2, gb}` for a gb holding an array, and such a literal among a slice of
  pointers, copied the value into the literal through the pointer as though it were
  the struct -- `memcpy(&r.buf, ...)`, which neither compiler builds. The copy goes
  through the address.
- **A literal of a struct holding an array, nested in a compound literal, did not
  build for the target.** `p := &W{Buf{...}, k}`, the same as an argument, a receiver
  and an element of a slice of pointers, wrote the inner literal as a compound
  literal of its own -- a copy into the member, which the target refuses at 12 and 16
  bytes. It is braced wherever it stands, as a declaration always braced it.

### Behaviour changes

- **Two switch or select clauses on one line need a semicolon between them**, as in
  Go: `switch a { case 1: v = 2 default: v = 3 }` compiled, the clause running into
  the next; it is "syntax error: unexpected keyword default at end of statement".
- **A target of ":=" that is no name is refused wherever it is written.** `for i,
  getp().x := 0, 1` compiled; `a, getp().x := 1, 2` and `if a, h.x := 1, 2` were
  refused as "declared and not used: getp" (or h). Each is "non-name target on the
  left side of :=" now, as Go's "non-name h.x on left side of :=".
- **A reference to the frame handed to a callee that stores it through its receiver
  or a pointer argument is refused unless that storage is known to be the frame's.**
  `p := &lb; p = &gb; p.set(a[:])` and `fill(p, a[:])` stored a slice of a local array
  in gb, the pointer's mark still saying lb. A pointer is known to point at a local
  where it is written once with its address; one reached through a field, as a
  method promoted through an embedded pointer is, `pb := PBox{&lb}; pb.set(a[:])`,
  is not, and such a call is refused. The same holds for every store rule above: a
  pointer moved along a list, `cur.next = &nodes[i]; cur = cur.next`, is refused
  where `nodes[i-1].next = &nodes[i]` is not, and a pointer written once is not
  known either where the function declares another variable of its name.
- **A reference to the frame stored into a slice's element is refused unless the
  slice is known to view the frame.** `s := loc[:]; s = gs; s[0] = &x` -- a slice
  first bound to a view of a local array, then to package storage -- stored x's
  address in gs's array: the rule asked whether the slice had been MARKED as viewing
  the frame, and a slice re-pointed keeps its first mark -- a reference into a frame
  that is gone once the function returns. A slice is known to view the frame where
  it is written once, directly as a view of it -- a slice of a local array, a slice
  literal or a make -- and not through a step: a slice of slices, `ss[0][0] = &x`,
  or a slice field, `h.s[0] = &x`, is refused, the analysis marking a holder with
  what ANY of its elements views.
- **A reference to the frame stored through a pointer or a call's result is
  refused.** `p := &gq; p.p = &x`, `getq().p = &x`, `w.q.p = &x` through a pointer
  field, `*pp = &x` for a `pp := &gq.p`, and a slice of a local array stored the
  same ways, compiled: the store rules asked the target's ROOT variable, and a local
  root dies with the frame whatever it points at -- so the package variable held
  the local's address after the function returned, and read through afterwards on a
  P2-EDGE it was -179917308 where Go prints 42. A pointer known to point at a local
  of the frame -- a local written once, with the address of that local, `p := &n` --
  writes that local and is judged by its block; a pointer assigned again, in a
  slice, in a field or in a range value is not known to, and a store of a frame
  reference through it is refused, as the analysis cannot follow it.
- **A store into a call's value is refused in Go's words.** `mkp().x = 5`,
  `mka()[0].x = 8`, `mkp().x++`, `mkp().x += 2` and `Row(r)[0] = 7`: "cannot assign
  to mkp().x (neither addressable nor a map index expression)", where the emitter
  said "only simple and field assignment targets are supported yet" or "cannot assign
  to a conversion" -- and in an if or a switch init, `if a, mkp().x = 1, 2; a > 0`,
  "unsupported target in an init statement". A target reached through the pointer a
  call returns, `getp().x = 1`, is storage, and is taken.
- **A pointer method called on a value with no storage is refused, in Go's words.**
  A method with a pointer receiver takes its receiver's address, and a call's
  result has none -- nor has a field of one, an element of an array in one, or a
  conversion. `mka()[0].Set(1)` for an array of structs and `mkw().p.Set(1)` for a
  field of a call's value compiled, calling the method on a temporary the emitter
  had bound the value to, a write nobody read; `mkp().Set(1)` and `C(3).Inc()` were
  refused as "only <pkg>.<Func>(args) ... call statements are supported yet". Go
  refuses each, "cannot call pointer method Set on P". A method reached through a
  pointer, or through a slice's elements, is called on storage and is Go. And a call
  on another call's result, `&gb.self().self().n`, is asked what one call is: only
  the last call of a chain was typed.
- **A value that is no pointer, stored where a pointer is wanted, is refused in Go's
  words.** `hp = P{}` -- a struct, an array, a slice, a function or a channel where a
  pointer goes -- was taken in a variable, a field, an element, a chain, an
  argument, a return and a literal alike, and reached the C compiler as a struct
  stored into a pointer: "cannot use P{} (value of type P) as *P value in
  assignment". And a store into an ELEMENT of no predeclared type is asked what
  every other store is: `fs[0] = 3` for a slice of functions, `cs[0] = 5` for an
  array of channels, went through. A variable declared from a slice literal, `hs :=
  []H{...}`, is checked as one with its type written.
- **A method value whose receiver is a pointer is refused.** Go saves the receiver
  when a method value is taken, and where it is a pointer -- a variable of a pointer
  type, or an embedded pointer the method is promoted through -- that is the
  pointer's value then, which a method value bound at compile time cannot hold. For a
  pointer variable, `mv := gp.Get`, the lifted function bound the pointer's own
  address, which the target's C compiler only warned about, and the method read
  garbage: 7600 on a P2-EDGE for Go's 1. Through an embedded pointer it read the
  pointer at each call, answering for the one put there since. A function literal
  calling the method, `func() int { return gp.Get() }`, reads the pointer at each
  call as written, and is what the message suggests; another package's pointer
  variable is refused too.
- **The address of a field of a call's value, and a slice of an array in one, are
  refused in Go's words.** A call's result has no storage, and nor has a field of it
  or an element of an array in it, until a step goes through a pointer or into a
  slice. `&mkp().x`, `&mk(1).data[0]` and `mk(1).data[1:]` compiled -- the result
  bound to a temporary whose address could be taken -- where Go refuses each:
  "invalid operation: cannot take address of mkp().x", "cannot slice unaddressable
  value". The slice became writable with the struct results above; the address of a
  plain struct result's field never was refused. A method's result deeper in a chain,
  `o.in.get().data[1:]` and `&ws[0].get().n`, is asked the same.
- **A step after `(&v)` that the address does not take is refused, in Go's words.**
  `(&v).f` is `v.f` because a selector dereferences one pointer, and `(&v)[i]` is
  `v[i]` for an array alone. `(&pp).x = 3` and `(&pp).x++` for a pointer,
  `(&pp).m()`, `(&pa)[0] = 5` for a pointer to an array, `(&ps)[0] = 1` for a slice,
  `(&sh).Area()` for an interface and `(&f)(1)` for a function value -- a store, an
  increment, a call as a value, a statement, a defer or a go -- compiled as though
  the `&` were not there, and Go refuses each: "(&pp).x undefined (type **P has no
  field or method x)", "cannot index (&ps) (value of type *[]int)".
  The same is asked of a CHAIN inside the parentheses, `(&h.p).x` for a pointer
  field and `(&h.f)(2)` for a function one, which the peel above would otherwise
  take; reading one said "this form is not supported yet" and says Go's words now.
- **What has no Kind is asked what it is, by every operator and in every place a
  value is stored.** The checker's type model is a Kind -- a predeclared type -- and
  most of its rules asked for one and said nothing when an operand had none. A
  function, a channel, a slice, an array, a struct, an interface, a pointer and nil
  have none, and each had been given its checks one place at a time, as someone met
  it. Crossing fifteen operations with those categories -- 217 programs, each declared
  at package scope and in a function -- found 91 that Go rejects taken here, 22 more
  refused only by the emitter, and more beside them. Refused now, in Go's words where
  the checker has them:
  - an arithmetic or shift operator on any of them: `f + 1`, `xs << 1`, `v * v`,
    `nil + 1`;
  - an increment or a compound assignment of anything but a number -- `s++` for a
    string, `b &= false` for a bool, `x %= 2` and `x <<= 1` for a float -- and of any
    of them, `f++`, `*p++`, `w.f += 1`;
  - an index of a function, a channel, an interface or nil, read or stored into, and
    a store into an element of a struct, `v[0] = 1`;
  - a value of a Kind stored where a function, a channel, a struct or an array is
    wanted, and one of none where a number, a string or a bool is, in a declaration,
    an assignment, a field, an argument, a return and a literal: `f = 3`, `var v P =
    one()`, `W{f: 3}`; `n = f`, `take(gp)`, `return xs` from a function returning an
    int;
  - the comparisons Go does not define: `gp == 3`, `nil == 3`, any ordering of a
    function, a channel, a struct, an array or an interface, and `f == g` for two
    functions, which Go compares with nil alone;
  - a conversion of any of them to a basic type, `int(f)`, `bool(ch)`, `int(xs)`, and
    `string(one)` and `string(xs)` for a []int, which were refused only as a string
    conversion that needs allocation;
  - the result of a call through a function value used as a type it is not, `var s
    string = f()` for an f returning an int -- that result had no type at all;
  - `if *p {` for a pointer to a struct, and `ps[0] = nil` into an array of structs
    whose type its literal gave it.

  Measured with v0.42.0's compiler: of the 167 such programs it took, 60 built a
  binary without a word -- among them `f + 1`, `f[0]` and `int(f)` for a function,
  `p++` for a pointer, `b &= false` and `x %= 2` -- 20 built with a warning from the
  target's compiler about the C it was given, and the target's compiler refused the
  other 87, about generated code.
- **A method that keeps what its receiver holds, called on a copy, is followed.**
  There is no heap, so a reference to a function's frame must not outlive the
  frame, and the compiler follows every call a parameter is handed on through to
  see whether it is kept. Calls on a COPY were not followed: a value parameter
  (`func through(w W) { w.save() }` for a `save` storing `w.xs` in a package
  variable), a local built from a parameter (`w := W{v}; w.save()`), a value
  receiver passing its receiver on, a field, an element or a range value called a
  method on, and a method started on a cog, `go w.send()`. Nor was a call through a
  method's result, `return s.handler()(v)`. So `through(W{b[:]})` for a local array
  b compiled, and left a package variable pointing into a frame that was gone.
  Each is refused now, where the local is handed on. Measured with v0.42.0's
  compiler: all 24 programs of the probe built a binary without a word.
- **A case of an expression switch is checked as the value it is.** A case was
  folded to find a duplicate and asked for a Kind, and nothing else looked at it:
  `case get(1, 2):`, `case f[0]:` for a function, `case one() + "a":`, `case T:` for
  a type, and a case of no Kind against a tag of one -- `case one:` or `case nil:`
  in a switch on an int -- all went through. Of thirteen such programs, `ogo build`
  built three without a word, `case f[0]:`, `case nil:` and `case one:`, and two
  with a warning. Each case gets every check a value gets anywhere, and is compared
  with the tag as `tag == x` would be; a switch with an init statement and no tag,
  `switch v := f(); {`, is on true, as a bare `switch {` is.
- **A conversion takes one operand.** `T(1, 2)` and `T()`, `int(3, 4)` and
  `float64()`, and `geo.T(1, 2)` for another package's type reached the C compiler
  as a call of a function named after the type, which the target's compiler refused
  about the generated C. Refused in Go's words, at Go's positions.
- **A bracketed type is not a value.** `x := []int`, `take([3]int)`, `len([]int)`
  and `return []int` reached the emitter, which refused each as whatever it met
  first, "cannot infer a type" or "unsupported operand '['"; so did `[]func()(fs)`,
  which Go reads as a type whose result is fs. Refused as a type name always was:
  "cannot use type []int as a value".
- **A function of the wrong signature is refused wherever it is stored.** It was
  compared with the type it lands in by a variable declaration, an assignment to a
  variable and an argument, and by nothing else: `return two` from a function
  returning a `func(*M) int`, `S{f: two}`, `[]F{two}`, `ch <- two` (in a select
  too), `h.f = two`, `fs[0] = two`, `append(fs, two)` and a package variable's
  initializer each went through. Measured with v0.42.0's compiler: `ogo build` built
  such a program with a warning about the generated C, and on the board the calls
  through the values printed `-250407096` and `1862976`: a function of two ints,
  called as one of a pointer, read a pointer and an argument nobody passed.
- **A store through more than one step is asked what it stores.** A bare name, one
  field and one element of a variable, and the pointee of a Kind were checked;
  `h.s.n = "x"`, `ps[1].f = 5`, `h.fs[1] = two`, `grid[i][j] = "x"`, `h.ps.n = "x"`,
  `*pf = 5` for a pointer to a function or a struct, and any target but a bare
  name in a list, `h.s.n, k = "x", 1`, were not. Nor was a compound assignment's
  category through any of them: `h.n += "x"` for an int field was refused only as
  a string concatenation needing allocation, and `h.s.n *= 1.5` compiled -- with
  v0.42.0's compiler it built without a word and printed 10 on the board for a 7,
  where Go refuses the program. `h.s.f = 5` built with a warning, and the program
  called address 5 and printed nothing.
- **A range clause's `=` target is asked what it holds.** `for _, f = range ints`
  for a function f, `for _, n = range names` for an int n, `for s = range ints` for
  a string s and `for _, f = range wrong` for a function of another signature were
  resolved by name and nothing else; each is refused in Go's words.
- **A call through a function field is checked against the field's signature.**
  `h.f("x")`, `h.f(1, 2)` and `ph.f()` for a struct's function field -- this
  package's or another's -- were checked against nothing. Measured before this
  change: `h.f(2.5)` for a `func(k int)` field built without a word and printed 4
  on the board, the constant truncated where Go refuses it; `h.f(1, 2)` was refused
  by the target's compiler, about generated C.
- **A for clause's assignments are checked.** The `=` init, `for x = 0; ...`, and
  the post statement resolved their names and nothing else: `for x = "s"; ...` for
  an int, `...; i = "s"`, `...; h.n = "s"`, `...; i, x = i+1`, `...; s++` for a
  string and `...; f %= 2` for a float went through. Measured before this change:
  the first was refused by the target's compiler about generated C, and `f %= 2`
  built without a word and ran.

## v0.42.0

### Toolchain

- **The backend is regenerated at spin2cpp v7.7.3, and carries no fix of its own
  any more.** Upstream fixed the three optimizer faults v0.40.0 carried fixes for:
  flexprop#109, the carry of a 64-bit add or subtract of a constant; #110, the
  second of two conditional updates of a global starting from a stale register;
  and #111, a signed compare of two known values more than 2^31 apart. So
  `internal/optimize_ir.c.diff` is gone. The wrapper is still flexprop v7.7.0;
  spin2cpp is at its tag v7.7.3, the commit flexprop's master points at.
  Upstream's fixes are its own rather than the suggested ones -- #109's broader,
  #110's narrower and exact, #111's the same -- so they were measured before they
  were adopted, on native builds of the old pin with the diff and of v7.7.3
  without it. On a P2-EDGE the three reproducers, and the two older ones that
  turned out to be #109, print gcc's values. Every `doc/` reproducer that compiles
  does so to the same binary under both, and the four refusals refuse alike. Of
  1632 programs -- the 632 run cases and fuzzer seeds 1-1000 -- 1619 come out
  alike, 35 of them refused by both, out of cog registers; the other 13 each keep
  two immediate adds, which set a carry nothing reads and which the diff merged,
  costing 8 bytes, and all 13 pass on the board under both. spin2cpp's own `make
  test_offline` passes 588 of 588 under both. All five platforms `ogo` builds on
  -- linux/amd64, linux/arm64, windows/amd64, darwin/arm64, darwin/amd64 -- are
  regenerated at v7.7.3, and on each of them the backend builds the doc/
  reproducers, the run cases and the fuzzer seeds, 1670 programs, exactly as a
  native v7.7.3 does: the same binaries, byte for byte, and the same 39 refused.
  The host and on-board suites pass on linux/amd64.

### Verified

- **What nil for a struct did before v0.41.0, measured -- a correction.** That
  release's entry "nil is no struct and no array" says the target's compiler built
  every one of those programs and stored a zero word over the struct's first
  member. It had been tried with a struct of ONE word, which the target's compiler
  treats as the int it is made of, and the effect was inferred rather than run.
  Measured on a P2-EDGE with v0.40.0's compiler and a struct of three fields: the
  STORES -- an assignment, a declaration, a field, an element -- are refused by the
  target's compiler, loudly ("Expected multiple values"); `return nil` builds in
  silence and the caller receives GARBAGE, `{7, 8, 9}` overwritten with `0 0 2`;
  `take(nil)` and `gp == nil` build with a warning about the argument count, and
  the callee reads garbage, 1699042213 for a sum of three fields. So the refusal
  matters most where that entry was vaguest. A one-word struct does what the entry
  says in every one of those places, in silence.

## v0.41.0

### Language

- **nil is no struct and no array.** `var p P = nil`, `gp = nil`, `return nil`,
  `take(nil)`, `ch <- nil`, `W{v: nil}`, `w.v = nil`, `ps[0] = nil`, `append(ps,
  nil)`, `[]P{nil}` and `gp == nil` for a struct P were all taken -- fourteen places
  tried, every one. That nil is no int was always said; a struct and an array have
  no Kind, and the question was put to a Kind. gcc refuses each; the target's
  compiler BUILDS them, five of five tried, storing a zero word over the struct's
  first member, which is how `return nil` from a function returning a struct -- a
  newcomer's way to say "no result" -- would have run. Refused in Go's words, where
  the type wanted is written or the variable's declaration is conclusive; what nil
  IS a value of is untouched, a pointer reached through a pointer among it.

- **A condition is a bool, whatever else it might have been.** `if p {` for a
  pointer, `if f {` for a function, `for ch {`, `!p`, `p && ok` -- and a slice, an
  array, a struct, an interface and nil in the same places -- were all taken: every
  boolean context put its question to a Kind, and what has none was asked nothing.
  C has a truth value for most of them, so the program compiled and ran as C means
  it, which is a language Go is not; and the target's compiler builds a struct used
  as a condition without a word. Refused now for a name, an address, a literal, a
  field, an element and a call's result, in parentheses or not -- `if (p) {` being
  how a C programmer writes it. Twenty-eight shapes against Go: twenty-seven agree,
  and `if *p {` of a struct pointee is the one left.

- **A function LITERAL is a function value, and the variable it is bound to has its
  type.** `f := func(n int) int { ... }` is how nearly every literal is used, and f
  had no type at all to the checker: `f("x")`, `f(1, 2)`, `f()`, a second literal of
  another signature assigned to it, `x := g()` of a literal returning nothing and
  `for range f` all went through, for a local and for a package variable alike. The
  C compiler took the rest, and the target's says "warning" about a missing argument
  and builds. The literal's signature is read where the value is bound, as a
  declared function's is, and the checks that were there for `g := dbl` apply. Of
  the 212 programs of the Go-rejects sweep run again, this was one of the two still
  taken; nothing in the specs, the run cases or the fuzzer's corpus was refused.

- **A type that holds itself through an EMBEDDING, and a LOCAL type that holds
  itself at all, are invalid recursive types.** `type A struct{ A }` -- and `A{ B }`
  with `B{ A }`, or through an array, an alias or an unnamed struct -- was a type
  of finite size to the checker, an embedded field being a name with no type node
  for the walk to follow; and phase 5 walks the top-level declarations only, so
  `func main() { type A struct{ a A } }` was a type nobody measured. Neither was
  refused, and the emitter, which believes what the checker let through, followed
  the type without end at about 4 GB a second: the program took every byte of the
  machine that compiled it, and froze it for four hours the first time. Both are
  refused in Go's words now; what breaks a cycle is what always did, an embedded
  POINTER `*A` among them. Found by the Go-rejects sweep -- which logged it as a
  REFUSAL, any output on stderr being one to it, so a compiler that crashes agreed
  with Go. A local declaration is also asked what a top-level one is about its
  embedded names, so `type A struct{ B }` with no B says `undefined: B` where it
  stands instead of a sentence from the emitter with no position.

- **A switch with no condition takes boolean cases.** `switch { case n: }` for an
  int n became `if (n)` in C, which C takes and Go does not: a conditionless switch
  is a switch on true, and every case is a boolean expression. The check was keyed
  on the GUARD's Kind, and there is no guard.

- **Four programs Go refuses are refused here too**: `make([]int, 5, 2)`, whose
  header claimed five elements of a backing of two -- valid C that read past the
  array, the only one of these the C compiler would not have caught -- and a
  negative length or capacity with it; a write into a string, `t := s[1:]` then
  `t[0] = 'c'`, whose bytes are not addressable; `p[0]` for a struct p, which has
  no Kind for the scalar gate to refuse; and `ch == 5`, a channel compared with a
  number, which C does without a word.

- **A string INDEXED is a byte, and what cannot be RANGED is refused.** `b := s[0]`
  gave b no type at all, so `b = "c"` assigned a string header to a `uint8_t`; a
  slice of a string, `s[1:3]`, is a string and was right all along. And Go ranges an
  array, a pointer to one, a slice, a string, a map, a channel, an integer and an
  iterator function -- this language has neither maps nor those functions, so a func
  value, a bool and a float are what is left, and the emitter typed a range operand
  it could not resolve as a COUNT: `for range f` over a func value became `int t =
  f;`.

- **A composite literal whose type is ELIDED is checked against the type its
  position implies.** `[2]P{{1, 2, 3}}` went through with a value too many, and a
  keyed element could name a field that is not there -- the walk stopped at the
  element, where the written form `P{1, 2, 3}` was refused all along. Across
  packages the same hole let a literal fill another package's UNEXPORTED field,
  `[2]lib.Point{{4, 5, "u"}}`, which Go refuses and which the written
  `lib.Point{4, 5, "u"}` was refused for here as well. A struct FIELD's value is
  the same shape, `Outer{"t", {1, 2, 3}}`, and was let through the same way, as was
  a literal elided TWICE, `[2][2]P{{{1, 2, 3}}}`, whose own element type is an
  array or a slice. Found by a two-package probe, which the harness could not build
  until `dumpc` learnt to read `ogo.mod`.

- **A named string constant may be sliced and then read**, `hexdigits[1:][0]`. A
  constant never becomes a variable, so there is nothing for the chain walk to
  start from, and the single-step shapes take one step only: the second earned
  "hexdigits is not a value with fields or elements", of a constant that has bytes.
  The folded value stands where the literal's does, which is what the literal form
  has done since the grammar gave it a suffix.

- **A PARENTHESISED expression may be read through fields and indexes.** `(&p).x`,
  `(get()).x`, `(getq()).a`, `(arr[1:])[1]`, `("hello")[1:]` and `(&arr)[1]` were
  each "this form is not supported yet": the chain walk begins at a variable, and
  none of these heads has a name. The head is bound to a temporary of its own type
  and the steps read that -- the move a struct literal and a string literal read
  through a suffix already made. A struct head is a VALUE there, so a slice step on
  one is refused as Go refuses it ("cannot slice unaddressable value"). A
  parenthesised head is a TARGET too -- `(p).x = 5`, `(&p).x = 3`, through an index,
  an increment and a compound assignment -- but PEELED rather than bound, a copy not
  being where a store goes: Go reads `(&X).f` as `X.f`. A head with no step after it
  is left alone, `(&p) = q` having nothing addressable on its left. Still refused:
  a conversion as a target, `(*T)(p).x = 5`, and the send `(&bus.ports[1]).ch <- 5`,
  whose head is a chain rather than a name.

- **`fallthrough` is refused in a type switch, and a channel's unnamed element type
  is checked on a send.** Go refuses the keyword in a type switch outright -- the
  clauses bind a name of a different type each, so there is nothing to fall into --
  where this accepted it and then DROPPED it, the clause simply ending. And a
  channel whose element has no basic kind and no name, `chan func()` or `chan
  []int`, took a value that has one: `ch <- 5` was emitted as a send of 5 into a
  function pointer. Named element types were asked about all along.

- **A constant's declared type has to hold its value's CLASS, and a struct does not
  convert to a number.** `const K string = 5` typed an int constant as a string and
  the print helper then read the number as a string header -- only the RANGE of a
  typed constant was asked about, which says nothing about a number declared a
  string. And `int(p)` for a struct p reached the C compiler as `(int)(p)`: the
  conversion check asks a Kind question that a struct, an array or a slice operand
  answers nothing about. Asked of the type's own declaration, so a local or a
  parameter named after its type -- `func take(level level)` -- still converts.

- **The integer-only operators are refused on a float, and a call's result has no
  address.** `%`, `&`, `|`, `^`, `&^`, `<<` and `>>` are defined on integers in Go
  and were let through for a float here -- the gate ahead of them asks only whether
  the operand is NUMERIC -- so `f % 2` was reported by the C compiler, about the
  emitted line. A string and a bool were refused all along. And `p := &f()`
  compiled to `&f()` in C, an lvalue the C compiler wanted and did not have; only
  the LAST step of a chain is asked, since a call earlier in one may return a
  pointer, and `&mk().x` is Go. Found by the second batch of the Go-rejects sweep:
  of forty programs, these were the three this compiler took.

- **What an `append` writes is checked against the slice's element type.** It was
  for a slice whose type is written out and was not for one declared from its
  initializer: `xs := make([]int, 0, 2)` records its element as a KIND and had no
  type node to read, so `append(xs, "x")` reached the C compiler, which reported a
  string where the generated helper wanted an int. A slice of STRUCTS recorded no
  element at all, so `append(ps, 5)` went in unremarked. Both are refused now,
  where Go refuses them and in its words, and a value whose type is a NAME rather
  than a predeclared kind -- a struct, a defined type over one -- is asked about
  too. Found by a sweep of programs Go REJECTS: of twenty-four, this was the one
  this compiler took.

- **A defined type over an INTERFACE and over a POINTER.** `type Sh Shape` was
  refused wherever a value went into it -- "cannot use &r (an address) as Sh
  value", from the check that exists to leave interfaces alone, which asked the
  written type node instead of following the definition. It is another NAME for
  that interface now: the two words are the same and every table a value of it
  uses is the target's, so a type of its own would need a vtable struct and a
  table per concrete type, each the target's under a second spelling. `type PI
  *int` had the mirror of it in the other direction: `b := PI(&n)` gave b a type
  with no POINTERNESS, so `*b` was "cannot indirect b" of a pointer, where the
  written `var b PI = &n` and a parameter of the type always knew.

- **A DEFINED slice type is a slice everywhere one is declared.** `type L []int`
  worked as a local and was three different things at package scope: `var g L =
  make(L, 2, 5)` was refused ("make is only supported as a `var s []T = make(...)`
  initializer yet"), `var g = make([]int, 4)` with no type written was "cannot
  infer a type for the package variable", and **`var g L = L{1, 2, 3}` compiled to
  `static L g = {1, 2, 3}`** -- the literal's three elements written into the
  header's pointer, length and capacity, a slice pointing at address 1. A short
  declaration `b := make(L, 2)` kept the header's own type rather than the defined
  one, so the variable lost its methods and `b.sum()` was reported as "unknown
  package b". And `make` in a package variable's initializer CRASHED the compiler
  (a nil map in the checker's make-argument pass, which is minted per function
  body).

- **`copy` and `clear` of a DEFINED slice type.** `type L []int` with `copy(a, b)`
  of an `[]int` and an `L` was refused, "copy's arguments must both be slices":
  the check was made against the C type, where a defined type is its own name.
  Go asks only that the two ELEMENT types be identical, which is what is asked
  now; `clear` had the same hole. Found by the fuzzer, which declares half its
  slices with a defined type.

- **A print whose formatting calls a method reads its arguments first.** fmt
  evaluates EVERY argument before it formats any, so the `Error()` or `String()` it
  calls while formatting one cannot be seen by a later argument. This compiler
  formats as it goes and bound only the arguments whose own expression had an
  effect, so `printf("%v %d", err, calls)` printed the count `Error()` had just
  bumped where Go prints the one it read before -- silently, and in the natural
  shape of a probe or a log counting its calls. A print whose formatting may call a
  method now binds every argument first: the value itself, what an interface holds,
  a field of a struct, an element of a slice or an array.

- **`%v` of an interface value prints what it holds.** `printf("%v", s)` of a
  `Shape` was refused -- "%v of Shape is not supported yet; %T prints its type, and
  println prints its address" -- since what to print is decided by the type inside,
  not by the static one. It prints what fmt prints now: "&{3 4}" and "&{x:3 y:4}"
  for a pointer to a struct, "&[7 8]" for one to a slice or an array, the dynamic
  value's String() or Error() where it has one, the address for a pointer to
  anything else, and "<nil>" for an interface holding nothing or holding a nil
  pointer. The value's TABLE is what says which, so the print tests it against
  every table the program makes for that interface -- a set complete only after the
  last body is emitted, which is where the printer is minted. An interface that
  DECLARES Error() or String() is unchanged: fmt calls that, and so did this. Still
  refused: `%v` of an interface under a width.

- **An interface AT DEPTH prints what it holds too.** A struct FIELD of interface
  type, and an element of a slice or an array of them, under `%v`: fmt asks what
  the value holds for Error() and String() and prints the text, and prints its
  ADDRESS where it has neither -- at depth a pointer to a struct is its address,
  where the argument form writes "&{3 4}". An exported field was refused outright
  ("an exported interface declaring neither Error() nor String()"), and an element
  of a slice or an array with it. An UNEXPORTED field printed the address, as fmt
  does -- reflect hands out no value to ask -- but printed `0x0` for a table with
  no data, where Go prints `<nil>` like the value holding nothing.

- **A `switch` or `for` clause may declare an array.** `switch a := [2]int{1, 2};
  len(a) {` and `for b := [3]int{1, 2, 3}; b[0] < 3; b[0] += 2 {` were refused,
  "cannot infer the type of the switch guard variable" and "... of a for-loop init
  variable": an array has no C value type, where the statement form declares one
  with its extents and fills it. The `if` form always worked, which is what said
  the two were a gap rather than a rule. As in Go, a named array type takes
  parentheses in a header, `switch a := (grid{{1, 2}}); len(a) {`.
- **A named array result.** `func mk() (r [2]int) { r[0] = 1; return r }` was
  refused, "an array result must be returned as a variable or an array literal",
  which is exactly what r is: an array travels through the caller's storage rather
  than being returned, so the name the signature gave it had nothing declared for
  it and the body's `r[0] = 1` named nothing either. It is a variable of the frame
  now, copied out by a return that names it and by a bare `return` -- in a method,
  through a whole assignment, a recursive call and a defer, of one dimension or
  more.
- **A `bytes` package.** The allocation-free part of Go's, which is the `strings`
  package over a byte slice: Compare, Equal, Contains, ContainsAny, ContainsRune,
  Count, Cut, CutPrefix, CutSuffix, HasPrefix, HasSuffix, Index, IndexAny,
  IndexByte, IndexRune, LastIndex, LastIndexByte, TrimPrefix, TrimSuffix and
  TrimSpace. It is what a program reading a device wants: what arrives is bytes,
  and `string(b)` is a copy the target cannot make, so comparing them meant writing
  the loops by hand. Each function means exactly what Go's of the same name means,
  including for an empty argument, a nil one and invalid UTF-8 -- the test runs one
  program calling every one of them under this compiler and under Go and requires
  the same bytes, on the host and on the board.
- **A function literal uses the constants and the types of the function around
  it.** Neither is storage, so reading one captures nothing, and Go's literal
  reads them as it reads its own -- `const n = 4` and `type pair struct{...}` in a
  function, then `func(x, y pair) bool { return x.a*n < y.a*n }` -- but both were
  "undefined" in a literal. A literal's own declaration of such a name shadows it,
  before or after the literal has read it.
- **Conversions to pointer types.** `(*T)(x)` -- the typed nil `(*T)(nil)`, the
  compile-time assertion `var _ Shape = (*T)(nil)`, and a pointer taken as one to
  another type of the same underlying type, `(*Celsius)(&n)` -- was refused,
  "cannot use type T as a value". T may be predeclared, defined or another
  package's; a method may be called on the result where it stands, in a call, a
  `go` and a `defer`, which converts where it stands; and the lifetime rules see
  the address through the conversion. As in Go, what is converted must be nil or a
  pointer whose base type has T's underlying type: `(*int)(&i32)` is refused,
  where a C cast would have read an int32 as an int. A pointer to a type written
  out, `(*[]byte)(p)`, is not supported yet.
- **An alias may name another package's type.** `type LT = lib.T` was refused;
  it is lib.T now, its fields and methods with it, in a literal, a conversion, a
  declaration and an argument. And another package's own alias, `lib.A{...}` for a
  `type A = T` there, was no struct type in a literal and no type with methods in
  a conversion; it is what it names.
- **Method expressions.** `T.M` and `(*T).M` are the method as a function whose
  first parameter is the receiver -- `Point.Sum` is a `func(Point) int`,
  `(*Point).Scale` a `func(*Point, int)` -- called where they stand, bound to a
  variable, passed on, held in a table, launched with `go` and deferred. A method
  promoted through an embedded field is taken as a declared one is, and another
  package's type is written qualified, `geo.Vec.Len`. They were refused, "cannot
  use type T as a value". An interface's method expression is not supported yet.
- **An element of a `[]*T` literal may leave out `&T`.** `[]*P{{1, "a"}, {n: 2}}`
  is `[]*P{&P{1, "a"}, &P{n: 2}}`, as Go reads it -- the table of pointers a test
  or a driver registry is written as. Each element is what the written `&P{...}` is:
  a temporary of this frame, held by the lifetime rules to the frame, and in a
  package variable's initializer an object of the program.
- **A row may leave its type out, and a package may hold a slice of slices.**
  `[][]int{{1, 2}, {3}}`, `[2][]string{{"a"}, {"b"}}` and deeper nestings were
  "unsupported operand '{'": each elided row is now what `[]int{1, 2}` written out
  is, evaluated in the order written, and the lifetime rules take it for this
  frame's storage as they take the written form. In a package variable's
  initializer the rows are static objects of the program, which is also what lets
  a package slice of slices exist in either spelling -- `var table = [][]int{...}`
  was refused as "a package slice literal's elements must be constant".
- **printf prints a struct.** `%v` of a struct was refused, named or not; it
  prints field by field now, `{1 x}`, with the fields' names under `%+v`, `{a:1
  b:x}`, a pointer to one as `&{1 x}` and a slice or an array of them element by
  element. Inside one, fmt's own rules hold: a field's `Error()` or `String()` is
  called only when the field is exported, a pointer, a func value or a channel
  prints as its address or `<nil>`, and an unexported interface as its value's
  address. A struct holding an exported interface whose type declares neither
  method is refused, fmt asking the value behind it at run time.
- **A struct type may be written out in its literal.** `struct{ x, y int }{1, 2}`,
  `struct{}{}` -- the value a signal channel sends -- and `&struct{ v int }{9}` were
  syntax errors: the grammar took a struct type in a declaration and as a literal's
  element type, but not in front of a literal of its own. Its values are checked
  as a named struct's are, and every mention of one shape is one type, so the
  literal, the variable it initializes and a parameter written the same way agree.
- **Directional channel types.** `chan<- T` and `<-chan T` are in the language and
  mean what they mean in Go: a send on a receive-only channel, a receive, range or
  select from a send-only one and a close of a receive-only one are refused in Go's
  words, and a bidirectional channel narrows to either direction wherever a value
  is assigned, passed, returned, sent or put in a literal -- nothing widens it back
  or turns it around, by assignment or by conversion. `ogo fmt` writes both the way
  gofmt does. What cannot be written is a receive-only element after a `chan`,
  `chan<- <-chan T` and `chan (<-chan T)`, where a named element type stands in.
- **A channel's type is compared where it is assigned.** `var c chan string = bi`
  for a `chan int` bi built, with only flexcc's warning about C the program never
  wrote, into a binary reading a string out of an int's cell; two channels of
  different elements compared the same way. Both are refused now, as Go refuses
  them.
- **Structs that hold arrays are comparable.** `a == b` of a struct with an array
  field was refused -- "struct comparison with an array field is not supported: the
  backend cannot pass a struct with an array field by value" -- where Go compares
  it field by field and the array element by element. Its equality helper takes
  the operands by pointer now, in an expression, in a switch, nested, embedded and
  in an array of them.
- **printf's %v takes a flag, a width and a precision.** `%-10v %5v` -- the way a
  table's columns are aligned -- was refused: %v under a spec is now the type's
  default verb under it, as fmt lays it out, %d, %g, %s or %t, element by element
  for a slice or an array; '+' is no sign under %v, fmt reading it as the
  struct-field form. A slice of values with a String() method takes no width yet.
- **math.Inf, NaN, IsNaN, IsInf and Signbit, and Go's limit constants.** The
  functions are written in OctoGo, the target's floats being IEEE 754 in everything
  they answer (measured on a P2-EDGE); Signbit of a NaN is false, its sign not being
  read. MaxInt8 through MaxUint64, MaxInt, MinInt and MaxUint -- int and uint 32 bits
  wide -- MaxFloat32 and SmallestNonzeroFloat32 are declared as Go declares them.
  MaxFloat64 and SmallestNonzeroFloat64 stay out: a float64 is 32 bits here.
- **printf applies every verb to a slice or an array element by element.** `%d` of
  []int{1, 2} is "[1 2]", `%#x` of an array "[0xa 0xff]", `%8.2f` pads each float
  and `%3c` each rune, as in fmt; every verb but %v and %q refused a slice or an
  array ("%d wants an integer, not []int"). The byte forms print a []byte and now a
  byte array whole, "6869" under %x, as fmt does.
- **printf's '#' flag on the integer verbs, and every width on them.** `%#x` is
  "0xff", `%#X` "0XFF", `%#o` "010" and `%#b` "0b101", placed as fmt places them;
  refused until now because the target's printf ignores the flag, it is refused
  still on the other verbs. `%+d` of a uint64, and a width or a precision on %b and
  on %x and %o of a signed value, were refused too and are fmt's layout now.
- **A slice or an array of floats or of a defined type printed.** println, print
  and printf's %v refused both, "printing a slice or array of "Celsius" is not
  supported yet": a float slice prints in Go's shortest form, "[1 0.5 1e-07]", and
  a defined element as its underlying type does.
- **A struct literal read through a suffix.** `P{1, 2}.x`, `Q{}.tags[i]`,
  `Line{}.a == P{}`, `P{1, 2}.Sum()`, `P{1, 2}.Scaled(3).x`, `len(Q{}.tags)` and
  the parenthesised `(P{1, 2}).Sum()` an `if` header takes were syntax errors:
  the grammar gave a named literal no suffix, where a bracketed one has carried
  one since August. The literal is bound to a temporary of its type and the
  suffix applies to that. A pointer method on one and a slice of its array field
  are refused in Go's words, the literal not being addressable.
- **A select's comma-ok flag stored anywhere an assignment writes.** `case r.val,
  r.ok = <-ch:`, `case vals[i], flags[i] = <-ch:` and `case p.val, p.ok = <-ch:`
  were syntax errors: the grammar took a bare name for the flag's target where
  the value's could carry a suffix, and the statement form has always taken both.
  The `:=` form's targets must still be names, as a short declaration's are, and
  says so.
- **A string literal indexed and sliced.** `"0123456789abcdef"[n&15]` -- how a digit
  is looked up -- `"hello"[1:3]`, `for i, r := range "héllo"[1:]` and `switch
  "abc"[1] {` were syntax errors: the grammar gave a string literal no suffix, in a
  statement or a header, though a named constant has always indexed. The literal
  is emitted as a constant is, standing where a variable's bytes and length would,
  with Go's refusal of a constant bound outside it -- `"abc"[5]`, `"abc"[2:1]`.
  `ogo fmt` binds the index to the literal as gofmt does.
- **A slice literal sliced.** `for i, v := range []int{5, 6, 7}[1:] {`, `s :=
  []int{1, 2, 3}[1:]`, `len([]string{"a", "b"}[1:])` and a literal handed on in
  part, `sum([]int{1, 2, 3, 4}[2:])`, were refused ("a []int literal cannot be read
  through this suffix", "cannot infer a type"). The literal is bound to its
  temporary as an indexed one is and sliced there -- a row of it too,
  `[][2]int{{1, 2}, {3, 4}}[1][:]` -- with the elements evaluated before the
  bounds. It has the literal's lifetime: returned, stored, sent or launched it is
  refused as the unsliced literal is. Slicing an ARRAY literal is refused in Go's
  words, "cannot slice unaddressable value", since C would have sliced the
  temporary happily.
- **A suffix after a parenthesis, a literal or a function literal in a header.**
  In the header of an `if`, a `for` or a `switch` nothing could follow a
  parenthesised expression, a literal of a bracketed type or a function literal:
  `if (&p).M() == 7 {`, `switch (v).(type) {`, `for i := range (arr)[1:] {`, `if
  [3]int{1, 2, 3}[i] == 2 {` and `if func() bool { ... }() {` were each a syntax
  error. The header's grammar had fallen behind the expression's, which it is
  meant to be minus one production. A type switch and a two-value assertion now
  look through the parentheses of their operand as well, `p, ok := (v).(*P)`.
- **A function literal called as a statement.** `func(n int) { total += n }(5)` was
  a syntax error: no statement could begin with `func`, though the same literal
  could follow a `go` or a `defer`. It is lifted and called by name as those are.
  One with several results is refused for now; bound to a variable it works.
- **An `if` or `switch` init with a value for each name.** `if a, b := x, y; a < b {`
  and `switch a, b := x, y; a + b {` were syntax errors: the init took one value,
  the destructuring of a call. It is the statement `a, b := x, y` in the block that
  scopes the names -- every value read before any name is declared, so a swap
  swaps -- with the statement's checks: the counts must agree, a name nothing
  reads is reported. `ogo fmt` writes the values as gofmt does, operators tight.
- **A select's send clause takes any channel expression.** `case bus.port(i).ch <-
  v:` was a syntax error -- the clause's grammar took selectors and indexes and no
  call -- and `case qs[i] <- v:` was refused ("a select send clause takes a channel
  variable or a field of one"). The clause's channel is resolved as a receive
  clause's operand is: a call's result, a method's, an element, an element's field,
  a dereferenced pointer. Each operand is still evaluated once, in source order,
  where the select stands.
- **An array reached through a call's pointer result.** `len(dev().rx)`, `x :=
  dev().rx`, `buf = dev().rx`, `for _, b := range dev().rx`, `take(dev().rx)`,
  `dev().rx == other`, `len(dev().grid[1])` and `b := hold().b` for a defined
  array type -- the way a device behind an accessor is read -- were refused
  ("cannot infer a type", "len is only supported for...", or a C error for the
  index-only range), while every other field of the result read as Go reads it.
  The call runs once per occurrence.
- **A pointer to an array that is not a variable.** `pick()[1:]`, `s :=
  bank.pick(1)[1:3]`, `h.pa[:2]`, `ptrs[i][1:]` (a slice of what the pointer
  points at, as Go reads it), `for i, v := range pick()` and `range h.pa`, and the
  store through the dereference, `*pick() = [4]int{...}`, `*h.pa = row` -- for a
  call's result, a field and an element -- were refused ("len is only supported
  for ...", "cannot infer a type", "ranging an integer yields only the index",
  "the pointee is an array, which is not supported through a chain yet"), and the
  index-only range over a call's result emitted C that did not compile. Each
  reads through the pointer with its nil check; the call runs once.

- **A struct may embed a pointer.** `struct{ *Inner }` -- and `*lib.Leaf` --
  promotes the pointee's fields and methods through the pointer, as Go does: a
  promoted field read or written, a value receiver reading what the pointer
  points at (panicking on nil, as any read through one), a pointer receiver
  taking the pointer as it is, an interface satisfied by a promoted method, a
  method value, two levels of pointer embeds, a struct embedding one type by
  value and another by pointer. It was refused outright ("embed Inner by
  value"), the spec claiming Go refuses it too; Go refuses only a pointer to a
  pointer or to an interface.

### Fixed

- **A LOCAL struct may hold a slice of itself.** `type Node struct{ next *Node;
  kids []Node }` declared in a function did not compile: "unknown type name
  'Node_l1'" from the C compiler. A local struct's forward declaration rode in one
  typedef unit with its body -- a local type has no place in the header's forwards
  section -- and the slice header of `kids`, which is `Node* ptr` and is collected
  while the fields are lowered, came out ahead of it. The forward is a unit of its
  own and the first. A pointer alone worked, which is what hid it; no program in
  the corpus changed by a byte.

- **A struct may embed a pointer to ITSELF.** `type Chain struct{ *Chain; n int }`
  is legal -- the pointer is a reference of fixed size -- and the first field read
  of one, `p.Chain`, was a stack overflow of the compiler: the walk collecting the
  names a struct has and promotes followed the embedding depth-first with nothing
  to stop it. It remembers the declarations it has been through. The other walks
  over embeddings are breadth-first to a fixed depth and always ended.

- **A function literal in a PACKAGE variable's initializer no longer crashes the
  compiler.** `var f = func() int { x := 1; x = 2; return x }` was "panic:
  assignment to entry in nil map": the checker keeps a body's bookkeeping per
  function -- the targets a bare assignment writes, the fallthroughs a switch has
  accounted for -- and makes it when it enters a function body, which a package
  initializer is checked before. An assignment, an append and a fallthrough in
  such a literal each crashed, on a program with nothing wrong in it, and an unused
  local there was reported by nobody. Such a literal keeps its own bookkeeping and
  answers for its own locals. No spec and no run case had a literal at package
  level whose body assigned; found by the first probes run under the memory cap.

- **A function keeps its own names after a literal in it.** Lifting a literal
  replaced the function's local types, the labels its gotos name and its block
  constants with the literal's, and never put them back: after `f := func() {...}`
  the function's local struct had "no field", a forward `goto` had no target and
  the C did not compile, and a string constant the literal declared again was
  undeclared in the function. And a local constant nothing reads, which Go takes,
  failed the host build's unused-variable check.
- **Another package's member in a switch case is checked.** `case lib.Nope:` was
  refused only by the emitter, calling lib "not a value with fields or elements",
  and `case lib.Nope():` reached the C compiler as a call of nothing declared; an
  unexported member and a call with the wrong arguments passed alike. A case says
  "undefined: lib.Nope" and the rest as any other expression does.
- **A package name is not a variable to assign.** `lib = 3`, `lib++`, `lib += 2`
  and `n, lib = 1, 2` for an imported lib were accepted and reached the C compiler
  as a store to a name nothing declares; they are refused as Go refuses them, "use
  of package lib not in selector". A member, `lib.V = 3`, and a local named lib are
  what they were.
- **A function literal reads its own names, and is refused a local of the function
  around it however it is found.** Every name a literal's body wrote was taken for a
  capture when the function around it had a variable of the name, so a literal was
  refused for declaring its own `x`, for a `for i := ...` loop, a parameter, a
  field `p.x` or a key `P{x: 1}` -- where Go reads none of them as the function's.
  And a name the function around it declares where a package variable of the name
  exists, `x := 1; f := func() int { return x }`, compiled and read the package's
  x, where Go reads the local: a different program, silently. The literal is refused
  that, as it is any other capture. A capture is what a lookup leaving the literal
  finds now, which is what Go asks.
- **A value computed as a statement and not used is refused, as in Go.** A
  conversion, `int(x)`, `T(v)`, `pkg.T(v)`, and a call of a builtin whose only
  effect is its result -- `len`, `cap`, `append`, `make`, `min`, `max` -- compiled
  as statements, and `append(s, 1)` alone even ran, panicking on a slice with no
  room for a value nothing kept.
- **Declarations may use types declared below them.** A package variable's
  literal of a type declared further down, `var g = Pt{1, 2}` above `type Pt
  struct{...}`, was "Pt is not a struct type", and a type over one declared later
  -- `type Grid [2]Row` above `type Row`, `type C T` above `type T int`, an alias
  of a later alias -- was "unsupported type"; across the files of a package alike.
  Go takes a package's declarations in any order.
- **A package slice may be declared with its type from any slice value.** `var s
  []T = back[:2]`, from another package slice or from a call's result, was refused
  ("a package slice initializer must be make([]T, ...) or a []T literal") where the
  same declaration with its type inferred, `var s = back[:2]`, was accepted.
- **An interface made from a pointer points where the pointer does.** Made from a
  pointer parameter, `var s Saver = p`, it was taken to point at the parameter
  itself, so calling a method that keeps its receiver, or storing the interface in
  a package variable, was refused though the pointer is the caller's -- and made
  from a local pointer to a package variable it was refused likewise.
- **An element of a slice or an array of pointers is a pointer.** Read by index,
  `p := ps[i]`, or ranged over, `for _, p := range ps`, it was taken for what it
  points at, so `*p` was "cannot indirect p" -- in the loop a table of pointers is
  walked with, over a parameter or a package variable alike.
- **A slice's elements are not its backing array.** Ranging over a scratch slice
  of pointers to package variables, reading one out of a slice declared in a list,
  `s, u := []*int{&gx}, ...`, and spreading one into a package slice were refused
  as if each element pointed into the scratch slice.
- **A method called on a parenthesized value is checked, and compiles in every
  statement.** `(&v).Nope()` reached the C compiler, and `(&v).Set(1, 2)` for a
  Set of one parameter compiled for the target without a word, handing it two
  arguments where gcc refused. The method must be in the value's method set and
  the arguments must suit it, as for a variable. And `(v).m()` as a statement was
  "unsupported call target", while `go (&v).M(args)` and `go (*p).M(args)` were
  refused: all are the call on v or p now.
- **An interface is satisfied, or not, however its pointer is written.** `var _
  Shape = &T{}`, the compile-time assertion that T implements Shape, was asked by
  nothing: a blank package variable is emitted nowhere, so a T missing a method
  compiled. And `&T{...}` or a call returning `*T` where an interface was wanted
  was left to the emitter, which refused the first of them with no position. The
  checker asks about them all now -- a package variable once every method is
  known, a method declared below the assertion counting.
- **nil in a list assignment takes its target's type.** `p, k = nil, 1` was
  "cannot infer the type of a value in a multiple assignment", for a pointer, a
  slice, a function and an interface alike.
- **An interface value is widened from anything that has one.** A value of one
  interface type where another is wanted -- an element, a field, a call's result,
  not only a variable -- was refused ("an interface holds a pointer") in a
  declaration, an assignment and a conversion, and reached the C compiler
  unconverted as an argument, in a list, a literal and a return. And a pointer or
  an interface handed to an interface parameter of a call whose other arguments do
  something, or of a deferred call, was passed raw, which neither compiler took.
- **A value sent, selected or appended is evaluated once.** `ch <- len(name())`
  called name twice on a P2-EDGE, and so did a select send and an appended
  element of the same shape: a question about the element's type rendered the
  value, whatever it bound ahead of the statement ran, and the value was then
  rendered again. Silent -- only a call with an effect could tell.
- **A go statement through an embedded pointer hands the goroutine the pointer.**
  `w := W{&g}; go w.Save()` for a W embedding *Counter, and `go w.Counter.Save()`,
  were refused for handing the goroutine the address of the local w; it is handed
  what the pointer holds, as Go hands it, and refused only when that is this
  frame's. And `go pick()(x)`, starting the function a call returns, was "only `go
  f(args)` ... is supported yet": the call runs at the go statement and its value
  is started as a function variable's is.
- **An element is assigned only a value of its type.** `arr[0] = A{}` for a `[2]B`
  passed the checker and the C compiler refused two struct types; the same store
  into a variable was refused as Go refuses it. An element of another package's
  struct type is compared as well.
- **A scalar is refused where a slice is wanted, and a call's several results
  are checked against their targets.** `s = 1`, `s = n` for an int n, `take(n)`
  for a slice parameter, and `n, s = two(5)` passed the checker, and the C compiler
  refused an int stored in a slice header, about C; `n, f = two(5)` for a float32 f
  was not checked either. They are refused as Go refuses them.
- **Another package's struct type is compared as this package's are.** A `T` of
  this package passed where a `lib.T` was wanted, and the other way round -- an
  argument, a return, a declaration, an assignment, a field of a literal -- and
  reached the C compiler, which refused two struct types about names the program
  never wrote. Within one package the same mismatch was refused as Go refuses it.
- **A call through what a call returns works as a statement and deferred.**
  `pick()(x)` for a function of no results was refused as a call statement, and
  `defer pick()(x)` did not compile for any function: the callee's call is Go's to
  run at the defer, and the replay rendered it at the return instead. And a deferred
  call through a function value whose results are a struct or several, `f :=
  pickMk(); defer f(9)`, was called without the out parameter they travel through;
  neither compiler took it.
- **A function literal's signature may name another package's types.** `func(p
  *lib.T) { ... }` was refused, "lib (package name) is not a type": a literal is
  checked in a scope reaching the file's, where the import itself was taken for a
  name shadowing it.
- **Two function types C spells alike are two types.** `func() T` travels its
  result through an out parameter and is written `void (*)(T*)`, as `func(*T)` is:
  the two shared one typedef carrying the first one's results, and a call through a
  `func(*T)` in the same program was handed an out parameter it does not take --
  "too many arguments", from both compilers.
- **A function literal of a struct result, or of several, works as a value.** Bound
  to a variable, passed, held in a field or a table, `h := func() T { ... }` was
  taken as the literal itself where such a value must point at a wrapper writing
  the results through an out parameter, as a named function's does: the host's
  compiler refused the pointer and the target's only warned, and `h().N` printed 0
  on a P2-EDGE for a literal returning `T{N: 9}`. A literal of several results was
  lifted with no return type at all; called where it stands it was refused,
  destructured or as a statement, and bound to a variable it did not compile. And a
  literal called where it stands that hands back its argument, `g = func(q *int)
  *int { return q }(&x)`, handed nothing to the lifetime rules, which a helper
  bound to a variable first had been held to.
- **Another package's function used as a value is type-checked.** `var h
  func(int) string = lib.Add`, and a call through `add := lib.Add` with the wrong
  arguments, `add(1)`, passed the checker and reached the C compiler: nothing
  answered what type `lib.Add` has. Its signature does now, its types named as the
  importing file names them, and so does another package's variable of a function
  type. And a function type naming another package's type is compared as Go
  compares it: such a comparison had been skipped whenever either side named one.
- **A promoted method's receiver asks the lifetime rules.** A method promoted from
  an embedded field is handed that field, and nothing asked about it: `o.Save()`
  for an o embedding Counter left a package variable holding the address of a local
  where `o.Counter.Save()` was refused, `gob.set(a[:])` stored a slice of a local
  array in a package variable, and so did `gob.Box.set(a[:])` through a chain,
  where only the receiver-keeping rule was asked. Through an embedded POINTER the
  storage is what the pointer holds: `w.Save()` for a W embedding *Counter is
  refused when it holds a local's address and accepted when it holds a package
  variable's -- `w.Counter.Save()` was refused for keeping w, which it does not.
  `g = o.Self()` and `g = (&lc).Self()` hand back the receiver as `g = lc.Self()`
  does, and are refused as it is.
- **A promoted method's results are its own.** `return o.Two()` and `a, b :=
  o.Two()` for a method promoted from an embedded field were refused, "a return
  supplying every result needs a call whose results are exactly int, int".
- **A range clause storing into a package variable asks the lifetime rules.** `for
  _, g = range ps` over a ps holding the address of a local, or `range
  [][]int{a[:]}` into a package slice, left the package variable pointing into a
  dead frame; and a field target, `for _, lb.p = range ...`, marked nothing, so
  copying lb out afterwards carried the reference. Refused as the matching
  assignments are. The other way, ranging a slice literal of PACKAGE pointers,
  `for _, p := range []*int{&gx}`, made p a holder of the literal's storage and
  refused `g = p`; what an element carries is what the elements carry now.
- **A struct field of array type is a range clause's target.** `for i, r.rows =
  range grid` was refused, "a range target must be a variable or a struct field".
- **A reference to this frame stored in another package's variable is refused.**
  `geo.P = &x`, `geo.I = &q`, `geo.B = geo.Box{a[:]}`, a local holding one copied
  in, and the same in a `for` clause: the store to one of this package's variables
  was refused and this one compiled, leaving another package's variable pointing
  into a dead frame -- the lifetime rules read the target as the qualifier `geo`,
  no variable at all. A field, an element and a slice of another package's were
  already refused.
- **Another package's variables are the targets of a list assignment.** `geo.N,
  geo.M = geo.M, geo.N`, `geo.P, n = &gx, 1`, `geo.N, geo.B.N = geo.Two(5)` and the
  same in a `for` clause were refused as an unsupported target in a multiple
  assignment; they assign as Go assigns now, the lifetime rules asked of each.
- **An unnamed struct type and a declared one of the same fields mix.** Go
  assigns between `struct{ x int }` and a `type P struct{ x int }` either way; the
  target's compiler refused, "incompatible types in assignment", in a declaration,
  an assignment, an argument, a result, a send and `==`. The unnamed type's typedef
  names the declared struct now. Where several declared structs share the fields,
  the unnamed type mixes with the first of them by name only, and the rest stay
  refused by the C compiler.
- **A slice or a pointer of the wrong type is refused where it is written.** `var
  d []int = s` for a `[]string` s, `take(s)`, a field, a literal's element, a
  return: none had their types compared, a slice and a pointer having no Kind for
  the checks to ask about, and the C each became was left to decide -- refused as
  C, about types the program never wrote, or for a pointer built: `var p *int = q`
  for a `*string` q took only the target compiler's warning, and read a string's
  header as an int. They are compared as Go compares them now, the address of a
  variable whose initializer gave it its type among them: `x := 2.5; var p *int =
  &x` read a float's bits as an int.
- **`[]string{s1, s2}` and `[][]int{a, b}` build for the target.** A string or a
  slice value standing as an element of a slice or an array literal -- a variable,
  a call's result, an inner slice literal -- is a struct to C, and the target's
  compiler refuses a struct value in an array initializer, reading it as the first
  member of the first element (`doc/array-init-struct-value.c`). Such programs ran
  on the host and did not build for the board at all. The value is braced out
  member by member now, as a user struct's already was.
- **A nil pointer whose type has String() or Error() on a value receiver prints
  <nil>.** Calling such a method through a nil pointer panics in Go too, copying
  the receiver out, and fmt prints that panic as `<nil>`; here `%v` of one panicked
  with "nil pointer dereference", and so did an element of a slice of them. A
  pointer receiver's method is called with the nil, as Go calls it.
- **A deferred printf read its arguments one place off.** The arguments a `defer
  printf(...)` captures include the format, and the replay read argument i from
  slot i: `defer printf("alone %v|\n", s)` built without a word and printed its own
  format where s belonged, and a verb whose argument's type differed from its
  neighbour's was refused ("%d wants an integer, not string"). The replay counts
  past the format now. And a deferred print's call argument, `defer println(f(),
  x)`, was evaluated again at every return, silently, the replay hoisting it anew
  beside what the defer had captured.
- **printf asks a value for Error() before String().** `%v` of a `type Code int`
  with an `Error()` method printed the number it holds, silently, where fmt prints
  what `Error()` returns; a type with both methods printed its `String()`, and
  element by element so did a slice of either; `%s` of the first was refused. fmt
  asks for an error first, and a concrete type is now asked as an interface was.
- **A channel received from a channel of channels is a channel.** `r := <-reqs`,
  `for r := range reqs`, `case r := <-reqs:` and `r, ok := <-reqs` each bound r
  as something that was not one, so the reply sent on it -- the way a request
  carries where to answer it -- was "cannot send to non-channel". So was a
  conversion to a defined channel type, `p := Pipe(bi)`.
- **A call through a pointer to a function value called the pointer.** `(*p)(x)`
  was emitted as `p(x)`, which neither C compiler takes: in an expression, as a
  statement, with two results destructured and deferred. The function value p
  points at is bound and called as a variable of its type is; a deferred one is
  captured where the defer stands, as Go evaluates it there.
- **A method on a function type could not call its receiver.** `func (o Op)
  Twice(x int) int { return o(o(x)) }` for a `type Op func(int) int` -- the
  http.HandlerFunc pattern -- was "cannot call non-function o": the checker
  recorded every property of the receiver's type but its signature.
- **`_, ok := x.(Reader)` built the value it discards.** A comma-ok assertion to an
  interface type declared the asserted value and filled it even when its target was
  the blank identifier -- a variable set and never read, which the host's compiler
  refuses under the run tests' flags. Only ok is computed now.
- **A switch on an array compared where the arrays are.** `switch a { case [2]int{1,
  2}: }` compared the tag with each case by C's `==`, which for two arrays asks
  whether they are the same storage: never, so the default ran, silently, on the
  host and the board. A tag of struct or interface type did not compile at all.
  Each is compared as the expression form compares it now: element by element,
  field by field, and by an interface's two words.
- **An array or a slice literal of interface values did not build for the
  target.** `[2]Shape{sh, other}`, `[]Shape{sh, other, nil}`, `[3]Shape{pick(1),
  pick(2)}` and a package-level array of interface variables wrote each value into
  the C initializer as the struct it is, which the target's compiler refuses
  ("incompatible types in assignment") and the host's takes, so the host tests were
  green. Each element is braced as its two words now.
- **A composite literal in a switch case crashed the compiler.** `switch p { case
  P{1, 2}: }` and `const c = P{1, 2}` panicked the checker ("factor-range1 TODO
  ... CompositeLit"): the constant folder, which a case is put through to find
  duplicates, had no answer for a literal. A literal is a value compared at run
  time in a case, and "P{1, 2} is not constant" where a constant is required.
- **strings.TrimSpace panicked on a string ending in an invalid byte.** It found
  the end of the text from each rune's width, and an invalid byte ranges as U+FFFD,
  which is three bytes when valid: `TrimSpace("\xffa\xff")` sliced five bytes of a
  three-byte string, "slice bounds out of range", and so did "a\xff ". The end is
  the index the range hands the next rune now.
- **printf laid out a field by C's rules, and the target's, not by fmt's.** fmt
  puts '+' and ' ' in front of every integer verb and of an unsigned value, `%+x`
  of 255 being "+ff" and `% d` of a uint32 " 4000000000", where C applies them to
  signed decimal only; a precision turns an integer's '0' fill off, so `%06.3d` of
  7 is "   007" and printed "000007", and `%03.5d` lost its precision, "007"; '0'
  fills a string's, a bool's and a rune's field with zeros too, `%05s` of "ab"
  being "000ab" where it printed "   ab"; a precision on %t is ignored, and `%.2t`
  printed "tr"; and the space flag puts a space in +Inf's sign, " Inf". On the
  board alone the target's printf also filled `%-05d` of 7 with zeros on the left,
  "00007", and printed `%.0d` of 0 as "0" where C and fmt print nothing. All
  silent. An integer carrying any flag, width or precision is laid out by fmt's
  own algorithm now, ported (intPrintHelper), and the fills are fmt's. Two sweeps
  of every flag, width and precision over every integer and float verb, computed
  against fmt at test time, are run cases.
- **printf's %x, %X and %q of a value with a String() method printed the value.**
  fmt formats what String() -- or an error's Error() -- returns under %x, %X and
  %q, as under %v and %s: `%x` of a Celsius whose String() is "warm" is 7761726d
  and `%q` is "warm", where these printed 41 and 'A' for a Celsius of 65,
  silently, and refused an error. A nil error prints fmt's complaint for each
  verb, "%!x(<nil>)". And a slice or an array of such values prints each element
  through its String() under all five, "[warm cold]", as fmt does -- a nil
  interface element as "<nil>" -- where println prints the values themselves.
- **A program printing a rune through %c used int32_t undeclared.** The rune
  printers name a fixed-width type and did not ask for <stdint.h>, so `printf("%c",
  c)` of a `type Celsius int`, with nothing else of 32 bits in the program, failed
  on the host ("unknown type name"); the target's compiler has the types built in.
  The finished C now asks for the header whenever it names one of its types.
- **A run of unary operators was typed by its first operator alone.** `**pp ==
  arr[1]` compared two structs as C scalars, which the host's compiler and the
  target's both refused, and `println(!*bp)` printed a pointer, `0x1`: the type
  of a unary expression applied only the first operator to the operand's type,
  so `**pp` was a pointer and `!*bp` its operand's pointer type. Each operator of
  a run is applied now, innermost first.
- **An empty slice was nil.** `[]int{} == nil` and `make([]int, 0) == nil` were
  true, where Go's empty slice is not nil -- it points at a zero-size object --
  and `make([]int, 0)` declared a zero-length C backing array, which the host's
  compiler refused. An empty literal or make points at a backing array of one
  element nothing reads now, local or package-level, with length 0 and capacity
  0; `var s []int`, a nil argument and a nil slice re-sliced stay nil.
- **A constant beyond 64 bits was computed at run time, as 0.** `const huge = 1 <<
  100` was declared as a `static const int` initialized by a run-time shift of an
  int64 by 100, and `huge >> 98`, `(1 << 64) / 4`, `1 << 62 * 4 / 8` and `1<<64 -
  1` were shifts and divisions of that; the host's compiler refused the
  initializer and the target's computed 0. Go computes a constant expression in
  arbitrary precision and converts the result, as the spec here has always said.
  The emitter's exact fold now decides every integer constant: a value beyond 64
  bits declares no C symbol and is folded into the expressions reading it, a
  value only a uint64 holds is a uint64, and an intermediate past 64 bits is
  exact. Where a float is wanted -- a declaration, an assignment, a conversion, a
  field, a literal element, a package variable, a result, an argument -- such a
  constant is spelled as the float Go converts it to. A read nothing folded is
  refused with the constant's name rather than emitted. The literal `1<<64 - 1`
  and a hex literal above the signed range are spelled in decimal now, which is
  the one change in the corpus.
- **A multiple assignment stored at the place a target had AFTER an earlier store
  of the same statement.** Go assigns in two phases: every index operand and
  pointer indirection on the left is fixed before the first store. `i, arr[i] =
  2, 6` therefore stores 6 at the old i, `p, p.x = &q, 5` writes the field of
  what p pointed at, `s, s[0] = t, 9` the element of the old slice, `u.p, u.p.x =
  &r, 6` the old pointee's field; the C stored left to right through the lvalues
  as written and used the new ones, silently, in the statement, in a
  destructuring call, in the comma-ok receive and in a `for` loop's init and
  post clauses, which had a lowering of their own. A later target whose place a
  store before it can move is now bound to its address ahead of the stores;
  `a[i], a[j] = a[j], a[i]` and its slice and slice-field forms bind nothing, and
  no program of the run corpus or of the first four hundred fuzzer seeds changed.
  The loop clauses take the statement's lowering now.
- **`a | b ^ c` and `a & b << 2` associated as C does, not as Go does.** One Go
  level of binary operators associates to the left as one; C binds `|` below `^`
  below `+` and `-`, and `&` below the shifts below `*`, `/` and `%`. Written out
  in a row, `a | b ^ c` computed `a | (b ^ c)` -- 7 where Go says 5 -- and
  `a & b << 2` computed `a & (b << 2)`, 4 for 8; twelve of thirty-one such
  expressions swept were wrong, silently. A level that mixes such operators is
  written left-nested now. And `a &^ b << d` did not compile at all: the guarded
  shift chain wrote Go's `&^` verbatim.
- **A range over an array iterates a copy.** Go evaluates a range expression once,
  and an array's value is a copy, so the loop hands out the elements the array
  held when it began. The loop read the live array: `for i, v := range arr {
  arr[i+1] = 99 ... }` saw its own writes, and so did a loop assigning the whole
  array, one writing through a slice of it, one calling a method that writes it,
  and one over an array of structs, each silently. The copy is made where the
  body can write the array -- a store into it, a store through a pointer or a
  slice, a call that may -- and not otherwise, so a loop that reads a table costs
  what it did. A pointer operand is read live, as Go reads it. An index-only
  range over a literal holding a call no longer draws the host compiler's
  unused-variable refusal.
- **`math.Sqrt(2)` was 1 on the board.** An untyped constant argument to a math
  function went to C as the integer it defaults to, `sqrt(2)`; the host's libm
  converts it, and the target's `sqrt` is a macro over a compiler builtin that
  computes on the int -- the integer square root. Every argument of a math
  intrinsic is now converted to its declared parameter's type, `sqrt((double)(2))`,
  as Go converts it at the call. `doc/sqrt-of-an-int.c` measures the builtin, and
  `scripts/cboard.sh` is how such a reproducer is run on the board.
- **A name declared in a statement header keeps its type.** `if p := &x; *p > 0 {`
  was "cannot indirect p (variable of type int)", and the loop that walks a list by
  pointer, `for n := &nodes[0]; n != nil; n = n.next {`, lost the pointer the same
  way: the header of an `if`, a `for` and a `switch` each recorded the KIND of the
  value a name was declared from, and the kind of `&x` is x's. A struct, a function
  value or a channel declared there carried no type at all, so a call through it
  with the wrong arguments, a method it does not have and a constant too wide for
  it -- `for i := 1 << 40; ...` -- all passed the checker. The headers now ask what
  a statement's `x := e` asks.
- **The length of an expression nothing could type.** `len((&arr)[1:])` was 4 for a
  [4]int where Go says 3. The typing of a factor fell through to the operands it
  could find, and a suffix is not one, so `(&arr)[1:]` was typed as `&arr` is; len
  answers an array's length from the type alone, and said the array's. Every other
  use of the expression renders it and was refused, as this is now.
- **A function literal's call is checked.** `func(n int) { ... }("five")` and
  `func(n int) { ... }()` -- a literal called where it stands, behind a `go` or a
  `defer` or in an expression -- had their arguments checked by nothing: the wrong
  type reached the C compiler, and the wrong COUNT reached the target's as a
  warning, which builds a binary that reads garbage. They are checked against the
  literal's signature as any call's are, and an undefined name among the arguments
  of one called in an expression is reported, which it was not.
- **A bare `return` in a function literal written in `main`.** It was emitted as
  `return 0;`, main's own form, in a void C function -- the flag that says "this
  is main" was not cleared while the literal was lifted out of it. The host's C
  compiler refuses that.
- **An `else if` that carries an init statement.** `} else if b := f(); b > 0 {` was
  read as a plain else-if: the init was dropped and the declared NAME stood as the
  condition, `else if (b)`. That is C which does not compile where `b` is new, and
  was silently wrong where the name already meant something -- `else if a := a *
  2; a == 8` tested the outer `a`. Such an else-if is a whole `if` statement
  standing in the `else`, and is emitted as one.
- **A send to a channel in a field of an element, and the order of a send's two
  sides.** `bus.ports[i].ch <- v` -- a bus and its bank of ports -- was "cannot
  send to non-channel": the check flattened the chain to a run of fields, and an
  index between two of them has no place in that. A channel behind a pointer-typed
  field, `w.peer.cmd <- v`, was refused the same way. Once accepted the send
  parked its cog for ever, silently: the channels of an array of structs held in a
  struct FIELD were never allocated, where a variable's, a field's and an array's
  all were. And `qs[pick(i)] <- val(v)` called `val` before `pick` on the host: the
  channel and the value were two arguments of one C call, whose order is the C
  compiler's, right on the target by that compiler's choice alone. A channel that
  is more than a name is now bound first when the value does something too.
- **A declaration that gives a name another kind.** `buf := buf[2:5]` in a nested
  block -- a slice shadowing the array it views, the everyday way to take a window
  -- was still an array to `len`, `cap`, `range` and the bounds check: `len(buf)`
  was the array's, an index past the window read on in silence, and `if buf :=
  buf[2:]; len(buf) == 2` skipped its body. The same held for a package array under
  a local slice and for a parameter; an array shadowing a slice emitted C that did
  not compile; and a loop variable named as a block constant, `for k := 0; k < 2;
  k++` under `const k = 3`, was folded to the constant and the loop never ran. The
  emitter records what a name is in maps keyed by source name, one per kind, and a
  declaration wrote its own and left the outer name's entry in the others. All
  silent but the one C error.
- **A declaration whose value reads the name it shadows, as another kind.** `s :=
  len(s)`, `p := *p` and `v := v.n + 1` were refused ("len is only supported for
  ...", "cannot indirect p", "v has no field n"), the new name being recorded before
  its value was rendered; `var a, b = b, a` in a nested block gave both the old
  `b`, silently; and `var count [3]int = [3]int{count, 2, 3}` was refused by the
  host's C compiler and BUILT by the target's. The value is now bound to a
  temporary first, read as the outer name, through `:=` and every form of `var`.
  The name a type switch binds takes its name the same way: `switch v :=
  sh.(type)` under an array `v` was "v has no field s".
- **A multiple assignment of a constant wider than an `int` stored the wrong
  value.** `lo, hi = 0, 1<<40` left 0 in an int64 `hi`, `a, b = -9000000000000, 5`
  left -2043514880, a uint64 lost `1<<63` and a float64 lost `1<<40` -- in a
  variable, a field, an element and through a pointer, in the statement and in a
  loop's clauses. Every value is bound to a temporary before any target is written,
  and the temporary took its type from the value, which for an untyped constant is
  `int`; Go gives such a constant its target's type. Silent on the P2; the host's C
  compiler refused the ones it could see ("overflow in conversion"). A constant's
  temporary now takes the target's type.
- **A `for` loop's init clause was not lowered as the statement is either.** `for
  total = 1 << n; ...` for a uint64 shifted an `int` and stored 0. Several names
  were stored one after another, so `for a, b = b, a; ...` left both holding `b`
  and `for x, y = y, x+y; ...` added the new `x`. And a declared name shadowed what
  its neighbour read: `for c, d := 1, c; ...` gave `d` the new `c`, and `for e := e
  + 1; ...` read the `e` it was declaring. All silent. The clause now takes the
  statement's lowering, assigns its names at once, and captures a value before the
  name that would shadow it.
- **A `for` loop's post statement was not lowered as the statement is.** Three
  silent differences, all only in that clause. `reg.mask <<= n`, `table[i] <<= n`,
  `p.acc /= d` and `p.acc %= d` lost their guard -- the clause passed no target
  type, so the guard was decided from the type of the target's leading name, a
  struct's or an array's -- and went out as C's own operators: a shift past the
  width took the count modulo it (`1 << 40` was 256), a division by zero did not
  panic, the most negative value over -1 trapped. A plain variable was right, which
  is why `v /= base` never showed it. A plain `=` did not reach the statement's
  lowering at all, so `total = 1 << n` for a uint64 shifted an `int` and stored 0.
  The clause now builds the statement's own lowering.
- **A post statement at the end of the loop body read the body's variables, and a
  `continue` after an inner loop skipped it.** A multiple-assignment post, `i, j =
  i+1, j-1`, cannot be C's third clause and stands at the end of the body. There it
  resolved names in the BODY's scope: `for i, j := 0, 0; i < 6; i, j = i+s, j+1 { s
  := 10 ... }` stepped by ten, where Go's post clause never sees the body's `s`.
  The body now has a block of its own. And an inner loop cleared the label a
  `continue` jumps to without putting it back, so a `continue` AFTER an inner loop
  was a plain C `continue`, which skipped the post: the loop never ended. Both
  silent, both as old as the placement.
- **A post statement that needs a temporary.** `for ...; i = mk(i).y`, `for ...;
  sum -= w.ring[k]` through a pointer, `for ...; win().mask <<= s` were refused ("a
  for-loop post statement may not need a temporary; compute the value in the loop
  body instead"). Such a post now goes where a multiple assignment's does, the end
  of the body behind the label a `continue` jumps to, which is what the refusal
  asked the program to do by hand.
- **`ogo fmt` moved a comment that stands ahead of a label to column 0, and spaced
  a shift in a `for` header's init list.** gofmt steps a label out and leaves the
  comment above it with the statements; `ogo fmt` gave the comment the label's
  indent, as it rightly does for a comment above a `case`. And `for i, j := 0,
  n<<1; ...` was written `n << 1`: gofmt prints a binary operator tight inside an
  assignment of several values to several names, which the formatter knew for the
  statement and for the post clause and not for the init clause. Both were found by
  the corpus check against gofmt, in run cases written for other fixes.
- **A guarded compound assignment through a pointer, an element or an index in a
  chain.** `f.sum /= f.n` in a method on `*Filter`, `p.mask >>= n`, `r.arr[i] <<=
  s`, `rs[i].u8 <<= s`, `hist[bucket(v)] /= total` -- a shift by a variable count
  or a signed division by a variable, through anything but a plain variable or a
  field path of one -- were refused in the default, checked build ("needs a target
  that can be named twice; this one is evaluated"): the guarded form, `t =
  ogo_shl_T(t, n)`, names its target twice, and neither a pointer's nil check nor
  an index that calls something can be written twice. `--unchecked` compiled the
  pointer forms, which is how a program could build one way and not the other. The
  target's address is now named once and the helper reads and writes through it;
  each call in the target runs once, before the value's.
- **A guarded compound assignment through a call's result.** `reg().u8 <<= s`,
  `reg().i32 >>= s` and `reg().u8 /= d` -- the operators whose C and Go answers
  differ, written through a helper that names the target twice -- were refused
  ("needs a target that can be named twice; this one is evaluated") although the
  call's result is bound to a temporary first and the rest of the target repeats
  nothing.
- **A narrow shift chain wraps at every step, as Go computes it.** `var v int16 = 1
  << s << 7 >> 2` for an `s` of 9 printed 16384 where Go says 0, and the same
  chains into `uint8`, `int8` and `uint16` were wrong the same way: a level whose
  shift by a variable count takes the guarded helper wrapped only its total, so a
  constant-count shift after the helper ran in C's `int` and a right shift read
  the bits Go had already dropped. The arithmetic levels wrapped every step; the
  guarded-shift chain did not. Silent, and hidden whenever the chain ended in a
  left shift, which wraps the same either way.
- **A goroutine's receiver may be a call's result, a promoted method, or a local
  pointer.** `go bus.reg(i).run(ch)` was "only `go f(args)` on a package function
  or `go x.M(args)` on a method is supported yet"; written as the refusal suggests,
  `r := bus.reg(i); go r.run(ch)`, it was refused again as "the address of local
  variable r", for a pointer that holds package storage (`go f(r)` had always
  accepted it); and `go port.run(ch)` for a method promoted through the `*Regs`
  that `port` embeds emitted a call to `Port_run`, which nothing declares. A
  reference into the frame still cannot leave through any of them: `go
  hold(&local).run(ch)` and `r := &local; go r.run(ch)` are refused as before.
- **A deferred method call evaluates a receiver that is a call's result at the
  `defer`.** `defer getPort().Reset()` ran `getPort()` at the return, where Go runs
  it at the defer statement -- a silent difference for an accessor with an effect,
  and `defer pick(i).Show()` showed the register `i` picked at the return rather
  than at the defer; with an argument in that call the compiler stopped ("index
  out of range"). Every other receiver shape was already captured at the defer.
- **A multi-result method called on a call's result.** `v, ok := bus.reg(2).pop()`
  was "multiple assignment requires a single function call on the right-hand side",
  while the same method on an element or a field, `regs[2].pop()`, `bus.cur.pop()`,
  was fine; a method promoted through an embedded pointer of the result,
  `bus.ch(1).pop()`, likewise.
- **An array field promoted through an embedded struct or pointer.** `len(c.fifo)`,
  `c.fifo[i]` read and written, `c.fifo[1:3]`, `range c.fifo`, `x := c.fifo`,
  `c.fifo = row`, `take(c.fifo)` and `c.fifo == other`, for a `fifo [8]byte` of a
  `Regs` embedded by value or as `*Regs`, were refused ("has no field fifo",
  "cannot infer a type", "len is only supported for ...") -- a promoted scalar,
  slice or string field read as Go reads it, and the array resolver alone did not
  follow the promotion.
- **A chain of comparisons binds to the left, as in Go.** `f(1) < f(2) == (f(3) <
  f(4))` -- `(f(1) < f(2)) == (...)`, a bool beside a bool -- was refused
  ("mismatched types int and bool"): the checker paired each comparison with the
  operand written beside it rather than with the result of the comparison before
  it. What Go refuses is refused in Go's words (`a < b < 3` "mismatched types
  untyped bool and untyped int", `a == b >= c` "operator >= not defined on bool"),
  and the emitted C writes the fold out, `(a < b) == c`, which the host's C
  compiler otherwise reports as an error under -Werror.
- **A package variable may read a slice declared below it.** `var n = len(xs)`,
  `var first = xs[0]`, `var tail = xs[1:]` and `var m = len(names[1])` above `var
  xs = []int{1, 2, 3}` were refused ("len is only supported for ...", "cannot infer
  a type for the package variable") -- Go's package block has no order -- where the
  same reads above a slice of an array, `var xs = back[:2]`, or a `make`, were fine.
  A slice LITERAL was the one initializer shape the pre-pass that settles package
  variable types did not register.
- **`len`, `cap` and `copy` return an int the checker sees.** `len(xs) + b` for a
  byte `b`, `cap(xs) * b`, `len(xs) == b` and `len(xs) + i64` compiled where Go
  says "mismatched types int and byte"; the results of the three builtins had no
  type, so nothing they met was checked -- and `n := len(xs)` gave `n` no type
  either, so everything `n` met afterwards went unexamined too. The emitted C
  computed what C computes for those; Go has no answer for them.
- **A deferred promoted method captures its receiver at the `defer`.** `defer
  bv.Show()` for a value receiver promoted from an embedded field read the field
  at the return -- 31 where Go, which copies the receiver at the `defer`, shows
  3 -- and on a local variable the deferred call did not compile ("unknown
  package lv").

- **A promoted method called through a pointer to the outer checks it for
  nil.** `p.Get()` for a `p *Outer` embedding `Inner` took `&p->Inner` without
  reading through `p`, so a nil p reached the method with a wild receiver where
  Go panics at the selector.

### Behaviour changes

Each of these is the compiler refusing a program it used to accept, and each such
program handed out a reference to storage that was gone by the time it was read.

The OTHER programs this release refuses where the last one took them are programs
Go refuses, and they are listed under **Language** above, each with what it used to
become: a condition that is no bool (`if p {` for a pointer, `!f` for a function);
nil for a struct or an array (`return nil` from a function returning a struct); a
call through a variable bound to a function literal with the wrong arguments; a
struct that embeds itself and a local type that holds itself; a conditionless switch
with a non-boolean case; `make([]int, 5, 2)`; a write into a string; a struct
indexed; a channel compared with a number; a range over what has no elements; an
elided literal with a value too many; `fallthrough` in a type switch; a send to a
channel of an unnamed element type of the wrong value; a constant of a class its
declared type cannot hold; a struct converted to a number; an integer-only operator
on a float; the address of a call's result; and an append of the wrong element type.
Every one reached the C compiler before, and the target's compiler built a binary
for several of them without a word.

- **A callee is followed through a literal it holds and through its parameters'
  fields.** `f := func(d *Dev, w []int) { d.onData(w) }` called as `f(&gdev, v)`
  was summarised as keeping nothing of v: a name holding a literal resolved to no
  function, and a literal's parameters had no type to reach a field through, so a
  call handing such a callee a local's storage was accepted.
- **A callee is followed through the function values it calls, the literals it
  calls where they stand, and its defers.** `func relay(v []int) { handler(v) }`
  -- and the same through a field, an element, a local holding one, a call's
  result, another package's variable, or a callback parameter the body rebinds --
  was summarised as keeping nothing of v, and so was `defer keep(v)`, `defer
  k.keep(v)` and `func(w []int) { gs = w }(v)`, called or deferred: `relay(a[:])`
  left a slice of the local a wherever the function kept it. Each is a call now, of
  every function of the value's type where nothing names which, and a result such
  a call hands back is followed too.
- **A call through a function value the compiler cannot name is asked of every
  function of its type.** A function held in a package variable set elsewhere, in a
  field, in an element of a table, returned by a call, or in a variable written on
  more than one path consulted nothing: `handler(b[:])`, `gdev.onData(b[:])`,
  `table[i](b[:])` and `pick()(b[:])` -- called, deferred or handed on as a
  callback, in this package or another's -- each left a slice of the local b
  wherever the function kept it. Such a call is judged now by every function of
  that type the program uses as a value, declared, another package's, a literal, a
  method value or a method expression, and the refusal names one that keeps what
  it is handed; a program in which none does is unaffected. A literal whose
  signature names a local type, `func(m msg)`, counts among them as well, though
  its type is known only once the function around it is walked. A function remembered
  from an assignment is believed only where nothing can have changed it: rebound in
  a branch, a loop, a select or through its address, a field after a method call on
  its struct, and anything in a function with a goto, was read as holding what the
  first assignment gave it. A deferred call of a callback parameter, and a result a
  callback parameter hands back, are asked too.
- **A callback is asked what it does with the storage of the function calling
  it.** `func each(f func([]int)) { var b [4]int; f(b[:]) }` called as
  `each(keepGlobal)` left a slice of each's local b where keepGlobal keeps it, after
  each had returned: the call site has no body to read, and the body no way to know
  which function it calls. The function passed is asked once every body is known,
  through a copy of the callback and a function it is handed on to alike.
- **A callback is asked what it does with what it is handed.** A function calling
  a function it was given, `func each(v []int, f func([]int)) { f(v) }`, hands its
  v to whatever the caller passes, and `each(a[:], keepGlobal)` left a slice of the
  local a where keepGlobal keeps it. The call site asks the function it passes --
  declared, bound to a variable or written as a literal -- through a copy of the
  callback, one handed on to another function, and a function passing a known one
  itself.
- **A callee is followed through the interface methods and function values it
  calls.** A function handing its parameter on to `kk.Keep(v)`, through an
  interface held in a package variable, a parameter or a local, or to `f(v)` for a
  local `f := keep`, was summarised as keeping nothing of it, and the caller's
  local storage went wherever the method or the function put it. An interface call
  counts as a call of every implementation, and a function value is followed to the
  declared functions it may hold.
- **What a callee does with its parameter's contents is followed.** A function
  keeping an element or a field of its parameter -- `gp = v[0]` of a `v []*int`,
  `gs = b.xs` of a `b *B`, by value or through a pointer, directly, through a local,
  a range, a call it is handed to or returned from -- kept what the caller's slice
  or struct held, and `keep([]*int{&x})` left x's address in a package variable.
  The summaries record the contents apart from the parameter, and the call is
  refused where the argument's contents reach the frame; a method keeping what its
  receiver holds, `gs = c.d`, likewise. A callee keeping an int read out of its
  parameter keeps nothing, and is not refused.
- **A callee is followed through its own locals.** What a function does with a
  parameter was summarised where the parameter was NAMED, so any step between the
  two laundered it: a local copy, `w := v; gs = w`, a reslice, `gs = v[1:]`, a
  struct literal, `gb = B{v}`, a list assignment, `gs, n = v, 1`, an append, a
  field of a local struct later stored, a for clause, a send of any of them, and a
  method keeping its receiver through a copy -- each kept a view of the caller's
  frame in a package variable. The call handing such a function a local's storage
  is refused now, as it was for the named form.
- **A slice's elements are given what they reach, and keep it.** `s :=
  []*int{&x}` then `g = s[0]` stored x's address in a package variable, where the
  array `[1]*int{&x}` read out the same way was refused: a slice was never asked
  what its elements reach, and a copy, a reslice, a slice of a marked array, an
  append and a copy into one each lost what was known. An element read out of such
  a slice, or ranged over, is refused at every sink now. And a reference to the
  frame written into an element of storage the frame does not own -- through a
  local alias of a package slice, `t := gs; t[0] = &x`, a row of a slice of slices
  holding one, or `copy(gs, ...)` -- is refused where it is written, as appending
  it was.
- **What make allocates in a function is that function's storage, however it is
  bound.** Only a declaration from make recorded it: `s = make([]int, 2)` then `gs =
  s`, a field assigned one and then the struct stored, and `gs = make(...)` directly
  each put a view of a dead frame in a package variable. `main` is a function like
  any other here, as it is for a slice literal: a package slice's backing array is
  declared at package scope. And an append's result is its operand's backing while
  that has room, so `gs = append(ls, 1)` for a local ls is refused as `gs = ls` is.
- **A pointer method that keeps its receiver is not called on a local.** `func (c
  *Counter) Save() { g = c }` stores what it is called on, and `lc.Save()` on a
  local handed it the local's address -- which outlived the frame in silence, a
  later read of `g.n` finding 32765 on the host where Go says 5 -- while `keep(&lc)`
  with the same body was refused. The summaries asked what a method did with its
  parameters and never with its receiver. They ask now, through a helper the
  receiver is passed to, another method called on it and a result that is the
  receiver, and the call is refused on every storage of the frame it reaches: a
  local, a field or an element of one, a slice over a local array, a local pointer
  to one, and an interface holding one.
- **Parentheses hide nothing from the lifetime rules.** `return (a[:])` for a local
  array was accepted, and so were `g = (a[:])`, `keep((a[:]))`, `ch <- (a[:])`, `go
  work((a[:]))`, `return ([]int{1, 2, 3})`, `return (s)[1:]` and a declaration from
  any of them: every rule asks about the SHAPE of a value, and parentheses gave it
  none of the shapes asked about. The rules look through them now, as they look
  through `&(x)`; and so does the checker, for which `return (&x)` was "cannot use
  (&x) (a value) as *int value" -- a refusal, but of the wrong thing.
- **A reference inside a literal's elided element, or read out of a literal.** `gs =
  [1]Box{{a[:]}}` stored a slice of a local array in a package variable, where the
  same value with the element's type written out, `[1]Box{Box{a[:]}}`, was refused:
  a type-elided element is a literal with no expression around it, and only
  expressions were asked. A literal read through a suffix, `g = [1]Box{{a[:]}}[0]`
  or `return []Box{...}[i].d`, was asked nothing at all; and an array DECLARED from
  such a literal, `v := [1]Box{{a[:]}}`, held the reference unmarked, so `gs = v`
  and `g = v[0]` carried it out. All are refused at every sink: a return, a store,
  a send, a `go`, an argument the callee keeps.
- **Every form that binds a value obeys the lifetime rules.** They were written form
  by form, and the forms nobody had met recorded nothing: `var s []int = a[:]` --
  the plainest spelling there is -- then `return s`; a typed list, `var p, q *T =
  &x, &y`; every multiple assignment, `s, u := a[:], b[:]` declaring and `g, n =
  a[:], 1` storing straight into a package variable; a destructured call whose
  result derives from its argument; a swap; both clauses of a `for` header, `for s
  := a[:]; ...` and `for ...; ...; g = a[:]`; an array copied from a marked array or
  read out of one by row. A table test now crosses every such form with every kind
  of reference -- a slice, an address, a struct, an array and an interface holding
  one -- each beside a control over package storage that must still compile.

- **A callee that keeps a reference is refused it by every route.** Four routes
  handed one over unasked, each silently. A DEFERRED call, `defer keep(a[:])`, in
  every spelling -- a function, a method, a function value, a literal: it was
  checked at the replay, after the body's scope was gone and the local forgotten.
  A function LITERAL had no escape summary at all, so `func(xs []int) { g =
  xs }(a[:])`, the same through a variable and the same deferred, all compiled. A
  callee storing into a LOCAL receiver, `lb.set(a[:])`, or through a pointer to
  one, `fill(&lb, a[:])`, is safe -- the two die together -- but the local was not
  marked as holding the reference, so `gb = lb` carried it out. And a local POINTER
  as the receiver or the pointer argument was read as the storage itself: `p :=
  &gb; p.set(a[:])` stored into the package variable behind it, and `p := &lb;
  p.set(a[:]); gb = lb` marked the pointer and lost the local. What is read
  through such a pointer, `gb = *p` and `gp = &p.d[0]`, follows it too. Three
  more routes asked nothing: a METHOD VALUE, `f := gb.set; f(a[:])`, whose lifted
  wrapper carried none of the method's summary; an interface method reached
  through a chain, `bus.dev.Keep(a[:])`, `devs[i].Keep(a[:])`; and a function
  field bound by a list assignment, `bus.fn, n = keep, 1`, which the list did not
  bind. Each is refused now, called or deferred, in the words the direct call has.
- **A function that stores what a helper hands back of its parameter leaks it.**
  `func stash(v []int) { g = id(v) }`, for an id that returns its argument, was
  summarised as leaking nothing, so `stash(a[:])` for a local array compiled. The
  call site of `g = id(a[:])` has followed such a helper from the start; the
  summaries did not. A stored, sent or launched call result now carries whatever
  the callee returns of the parameters it was passed, through the same fixed
  point, for every kind of reference and every sink.
- **A pointer compares for equality and nothing else.** `p > 0`, `p == 3`, `0 != p`
  and `p == x` for an int x -- a pointer beside an integer -- and an ordering of two
  pointers, `p < q`, all compiled: a pointer has no kind for the comparison's check
  to read, C compares an address with anything, and the target's C compiler says
  nothing about it. Go has "mismatched types" for the first four and no ordering on
  pointers at all. Equality with another pointer, an address or nil is unchanged.
- **An index or a slice of a constant string is not a constant.** `const c =
  hexdigits[1]` and `const t = hexdigits[1:]` were accepted, where Go says "is not
  constant": the fold answered "unknown" for any operand carrying a suffix and left
  the saying to whoever had reported the operand, which for an operand that IS a
  constant was nobody. The values were right, so nothing computed differently; the
  program was one Go refuses. `len(hexdigits)` is a constant still.

### Verified

- The sweep of programs Go REJECTS is a script now, `scripts/rejects.sh`, and the
  compiler runs CAPPED in every probe script (`scripts/capped.sh`: an address-space
  limit and a SIGKILL timeout). The sweep had been a loop typed at a prompt that
  took any output on stderr for a refusal, so a compiler that CRASHED agreed with Go
  about a program Go rejects -- and the one that did, the self-embedding struct
  fixed above, ran bare and froze the machine for four hours first. The exit status
  is the verdict now: compiled, refused, or a compiler FAULT, which probe.sh and
  stmtprobe.sh report as one too. Run again over the seven batches, 212 programs,
  against the compiler as it was before them: 186 agreeing, 17 taken where Go
  refuses them, 8 refused where Go takes them (7 by design, and `s = append(s)`),
  one fault. The published count had 11 taken; it was judged by `go vet`. Run
  once more after those fixes, the script found two STILL taken, each beside a shape
  that had been fixed -- a range over a LOCAL func value, nil appended to a slice of
  structs -- which is where the three entries at the top of **Language** came from.
  Against the compiler as released: 204 agreeing, none taken, no fault, and the 8
  that differ are the 7 by design and the no-op append.

- The oracle fuzzer writes FUNCTION LITERALS: one called where it stands and one
  bound to a variable and called through it, each carrying its weight into the
  calls counter as a declared function does, so a call evaluated twice or not at
  all shows as a number. A literal is lifted to a function of its own, which is
  where the emitter's per-function state has gone wrong before. It writes METHOD
  EXPRESSIONS too, `(*S).set` and `S.shadow` bound to a value and called through
  it, with the field read back after the call: the receiver rule parts the two
  forms there as it does at a method call, in a lowering that is newer. Two hundred
  and fifty seeds compile and check out on the host, and the ones carrying each new
  shape on a P2-EDGE. And it takes a worker's value through a SELECT of two arms --
  the worker's channel and one nothing ever sends to -- so the arm that runs is
  decided by the senders rather than by timing, while the lowering still has to
  poll both and claim the ready one; that lowering is the target's locks, and
  nothing generated it before. And it takes a POINTER to a struct, writes a field
  through it and reads that field back through both names, then calls a method on
  the pointer: `p.f = e` lowers to `p->f` where the variable's lowers to `v.f`, and
  a copy anywhere between them would leave the variable unchanged. It writes a
  labeled CONTINUE and BREAK out of nested loops as well -- the jump that leaves
  more than one loop at once, whose target is placed where the outer loop's post
  step either still runs or does not. And every third generated struct now EMBEDS
  an earlier one, so its fields and methods are reached through a promotion path
  the emitter works out per member, and a copy of the outer struct carries the
  embedded one with it. It compares a struct and an array with `==` and `!=` as
  well -- a copy first, so the pair is equal for certain, then one member written,
  each pair compared both ways with the fold in whichever comparison is true --
  which is what reaches the per-type equality helpers the emitter mints, C having
  no such operator, and declares a TWO-dimensional array, whose element is reached
  through two indexes, whose row is an array in its own right (len of it, a range
  whose variable is a row), where every array it wrote before this was flat. And it
  writes the slice builtins nothing generated before --
  `copy` with its count, `clear`, and the three-index reslice `s[lo:hi:mx]` whose
  capacity the third bound sets -- on a fresh slice of its own, the reslice being
  read from only, since it shares a backing array the generation-time VM does not
  model. The first corpus run of those found the `copy` refusal fixed above. And
  the SPREAD append, `d = append(d, s...)`, which is one memmove in the emitter
  rather than a loop -- the self-append `append(s, s...)` included, the overlap the
  memmove exists for.
- Function semantics against Go on the host and a P2-EDGE: variadic calls with
  none, several and a spread slice the callee writes through, a two-result call
  forwarded as another's arguments, named results returned bare and swapped, a
  deferred call changing a named result through its address after the return set
  it, recursion and mutual recursion. One fault, above; the program is a run case.
- Interface semantics against Go on the host and a P2-EDGE: interfaces embedding
  interfaces, assignment between interface types, comma-ok assertions to interface
  and concrete types, type switches with interface cases and nil, methods promoted
  through embedded pointers and values, equality across dynamic types, the empty
  interface; and every comma-ok form with its value discarded. One fault, above;
  both programs are run cases.
- Goroutine semantics against Go on the host and a P2-EDGE, three runs: workers
  ranging over a job channel another cog feeds and closes, results gathered by id;
  a `go` statement's arguments evaluated where it is written; ping-pong between two
  cogs; a range over a closed channel and the comma-ok receive after; a polling
  select with a default. All matched; the program is a run case.
- The strings package against Go's on the host and a P2-EDGE: every function it
  has, over empty strings, multi-byte and invalid UTF-8, overlapping counts and
  Unicode's spaces. One fault (TrimSpace, above); both programs are run cases.
- printf against fmt.Printf on the host and a P2-EDGE: every integer width and
  sign under every integer verb, strings with rune-counted widths and precisions
  and Go's escapes, bools, a Stringer, %T of a defined type ("main.Celsius", as
  Go spells it -- the spec said otherwise and was stale), float32 values under
  every float verb with ties rounding to even. The faults it found are above; the
  battery is a run case. And one of the BACKEND, recorded in
  doc/conditional-64bit-arm.c: a 64-bit conditional expression whose arm does
  arithmetic, `v < 0 ? -v : v`, gets a garbage high word at every optimization
  level. Go has no conditional operator and the emitter writes no such one around
  a user's expression; it was met in the emitter's own first draft of the layout.
- Initialization order across packages against Go on the host and a P2-EDGE,
  traced digit by digit: in each package the variables in dependency order
  whatever order they are declared in, then its init functions in the order
  written, a package whole before its importer, main last. It matched; the trace
  is part of the multi-package program now.
- Composite literal semantics against Go on the host and a P2-EDGE: `[...]T`
  lengths, keyed and positional literals with the rest zeroed, nested literals
  with the inner types elided, a call as an element, pointers as elements, an
  indexed literal in a field, sparse indexes, zero literals compared, variables
  as elements. All matched; the program is a run case, as is the suffix battery
  above. An elided `&P{}` element of a `[]*P` literal was a loud refusal then, and
  is taken since (see Language).
- Pointer semantics against Go on the host and a P2-EDGE: pointers to elements,
  fields and pointees, through a pointer to a pointer, equality, a pointer to a
  literal, pointers through calls, a copy of a pointee, a chain walked to nil and
  written through, a package pointer, a nil pointer through a pointer to it. One
  fault (the unary run above); both programs are run cases. Storing a local's
  address in package storage and a loop variable's address outside its loop are
  refused, as designed, and a parenthesised `(**pp).y` is the recorded loud
  refusal.
- Embedding, function value and switch semantics against Go on the host and a
  P2-EDGE: shadowed and promoted fields at every depth, methods promoted through
  an embedded value and an embedded pointer, interfaces satisfied by promotion;
  nil function values, arrays and fields of them, a function returned and
  called where it stands, literals as arguments, a method value on a package
  variable; tagless switches, case lists, a default in the middle, cases
  evaluated in order until one matches, fallthrough past a default, type lists
  and a nil case in a type switch, labelled continue and break from a switch.
  All matched; the three programs are run cases.
- Slice semantics against Go on the host and a P2-EDGE: a view's length and
  capacity, growth up to the capacity, re-slicing and the three-index form,
  aliasing through every view, copy with a shorter destination, overlapping
  ranges and from a string, pointers into a slice of structs, a row of a
  two-dimensional array, a range evaluating its header once, a header copied
  before an append, and nil against empty. One fault (the empty slice above);
  the program is a run case. A chain after a slice step, `rows[0][1:][1]`, is a
  loud refusal, recorded with the others of its family.
- Constant, method and defer semantics against Go on the host and a P2-EDGE:
  constant division and truncation, iota idioms, typed and untyped constants
  (`x / 3.0` for an int x is 3), rune constants, wrapping of a sized variable,
  constant bounds and indexes; value and pointer receivers through a pointer, an
  element, a field and an embedded field, method values, interface dispatch,
  type switches and assertions; defer order, arguments and receivers evaluated at
  the defer, an early return. One fault (the constant beyond 64 bits above); all
  four programs are run cases.
- Value semantics against Go on the host and a P2-EDGE: an array, a struct and a
  struct holding both copy on assignment, through a pointer, into a parameter,
  out of a result, into and out of an element and a field, and to a range's value;
  a slice aliases; swaps of arrays, structs, elements and fields; equality of
  arrays, arrays of arrays and structs. One fault (the multiple assignment above);
  both programs are run cases. What Go leaves unspecified was left alone: whether
  `arr[g] = bump()` reads g before or after the call that changes it.
- Channel semantics against Go on a P2-EDGE, three runs: a range over a channel
  ends when the producer closes it; a receive from a closed channel yields the
  zero value at once with ok false, for an int, a struct and a string; a select
  with a default arm takes it when nobody is sending or receiving. All matched;
  the program is a run case.
- String semantics against Go on a P2-EDGE: length and indexing in bytes,
  comparison by content, slicing across a rune, a range over a multibyte string
  and over bytes that are not UTF-8, the conversions of a rune, a byte and an
  out-of-range value to a string, the copies a variable makes. All matched, and
  the program is a run case. What it found was in the harness: `scripts/board.sh`
  and `scripts/cboard.sh` filtered the serial stream through `grep`, which under a
  UTF-8 locale drops a line holding a byte that is not UTF-8, so a program
  printing half a rune looked wrong on the board where it was byte-identical to
  Go. They filter as text now.
- The control-flow statements whose C lowering is easy to get wrong, against Go on
  a P2-EDGE: `break` and `continue` inside a `switch` or a `select` inside a loop,
  `fallthrough`, labeled `break` and `continue` across a switch and an inner
  loop, `goto` both ways, several values per case evaluated in order, a switch
  init beside a loop's post. All matched; the program is a run case. A mixed
  chain of `&&` and `||` in an argument is grouped as a condition's now, which
  changes nothing but the host compiler's warning.
- The floating point edges, in float32 -- which every float is on this target --
  against Go on a P2-EDGE: rounding per operation, the special values and every
  comparison of them, conversions each way and the printing of each. One line was
  wrong, the `math.Sqrt` above; the rest matched, and the program is a run case.
- The integer edges Go defines and C leaves undefined, against Go on a P2-EDGE:
  signed overflow of every width in `+`, `-`, `*`, negation, `++` and `--`, and
  the comparisons that depend on it; the most negative value divided by `-1`, in
  both quotient and remainder; a shift by 31, 32, 33, 63, 64 and more, signed and
  unsigned, 8 to 64 bits wide; arithmetic in int8, uint8, int16 and uint16; and
  every narrowing and sign-changing conversion. Every line matched, with the
  operands read out of tables and, in a second program, received from another
  cog, and in the checked, unchecked and release builds. The host passes -fwrapv
  and cannot see this; the run case is what a backend regeneration is measured
  against, and the fuzzer never writes these, since C leaves them undefined.
- Three domain programs over the accessor shapes, each measured against Go with
  the calls counted and run on the board: a device driver over accessors (which
  found the promoted-array and multi-result fixes above), a frame parser over an
  embedded reader (which found the deferred receiver), and two cog workers taking
  register blocks from accessor calls (which found nothing).
- The fixes of 2026-09-15/16 -- the nil checks through pointers that are not
  variables, a package literal holding a slice literal, the evaluation order of
  literals, value lists and expressions -- with the code in a second package of
  two files: `lib.P.Id`, `lib.Get().Id`, `*lib.None()`, `lib.Pa[0][1]`,
  `lib.Cfg.Dev.Next.Val()` and their stores panic through a nil pointer as Go
  does, `lib.Cfg` with its `[]int` and `&Dev{}` elements reads as Go reads it,
  and `lib.Make(1, 2)`, `lib.F(1) + lib.MkA(2)[lib.F(3)%2]` and a value list of
  `lib` calls run left to right, on the host and a P2-EDGE. Pinned in the
  multi-package program every layer runs.

## v0.40.0

### Toolchain

- **The backend is regenerated at spin2cpp 3840014f, carrying three fixes of its
  own.** That is upstream's master of 2026-09-05, inside the same flexprop
  v7.7.0 wrapper, plus `internal/optimize_ir.c.diff` -- the changes suggested in
  flexprop#109, #110 and #111 for the three optimizer faults under **Fixed**, each
  carried until upstream ships a fix of its own. It also brings upstream's fixes
  for #107 (unary plus on a float) and #108 (round), neither of which reaches an
  OctoGo program: the emitter already dropped the plus, and `math.Round` stays
  built on Floor, since the target's `round` still clamps outside int range. The
  whole `doc/` battery was re-run on a P2-EDGE: five reproducers changed, four of
  them to the right answer and #108's in part, and nothing else did.

- **The fuzzer now generates untyped constants shifted by a variable count.**
  A quarter of the sized-integer blocks (half of the 64-bit ones, with counts
  past 31 more often than not) declare a count of their own type -- uint, int,
  uint8 or int64 -- and shift a small constant by it as the variable's
  initializer, in a store, and beside the variable in an unstored fold, so the
  context-typing machinery the untyped-shift fix added is under the oracle on
  every run. Verified by mutation: with the context typing disabled, seven of
  the 100 host seeds fail and two of the 24 board seeds do.

- **The fuzzer now generates `goto`.** `ogo smith` emits a forward goto that
  conditionally skips a checksum fold -- the shape that is always valid under
  Go's jump rules -- so the emitter's label codegen and the checker's jump
  rules, both shipped, are exercised by the oracle for the first time. The
  2000-seed oracle stays clean with it in the mix, and a goto-carrying program
  runs correctly on the board.

- **The host test shim now models the target's integer-overflow wrapping.**
  Signed integer overflow is two's-complement wrapping in Go and on the P2 (its
  soft 64-bit routines wrap, checked on the board), but undefined in C -- and the
  host gcc exploited it, folding an overflowing `x * K % 3` to a value that
  matched neither Go nor the hardware. The shim, which exists to model the
  target off-board, is now compiled `-fwrapv`, so it wraps as the target does.
  This affects the off-board test suites only; a program built for the P2 was
  always correct. Found by the smith fuzzer's oracle at a wide seed sweep and
  pinned as a run case that host and board both check against Go. A companion
  sweep confirmed the P2 wraps signed overflow exactly as Go does at every
  width -- int8 through int64 and their unsigned twins, across add, subtract,
  multiply, shift and negate -- with no target divergence, and pinned that too.

- **The fuzzer now generates initialization order.** `ogo smith` emits a
  cluster of package variables whose initializers depend on one another --
  directly, through a dedicated function's body, and through a two-result call
  -- written in a SHUFFLED order, with the generation-time VM computing each
  value in dependency order. A compiler that initializes in written order
  computes different values and fails the program's own checksum, which was
  verified by mutation: with the dependency walk disabled, the oracle corpus
  fails. The ordering machinery is fuzzed on every test run now, on the host
  and in the on-board seed sample.

### Language

- **A store through a call's pointer or slice result.** `dev().ctrl = v`,
  `bus.reg(1).count++`, `rows()[i] = v` and `frame()[5] = b` -- a register or a
  buffer behind an accessor -- were refused as "only simple and field assignment
  targets are supported yet".

- **`out := append(buf[:0], src...)`.** A short declaration from an append whose
  first argument is a slice expression rather than a variable was refused as
  "cannot infer a type".

- **An array literal's length may be written `...`.** `var table =
  [...]uint8{3, 1, 4, 1, 5}` is a `[5]uint8`, the length being what the literal
  supplies -- its highest index plus one, so `[...]int{1, 4: 9}` is a `[5]int` --
  which is how a lookup table is written without counting it. It works wherever an
  array literal does: at package scope and in a function, of several dimensions,
  of structs and defined types, as an argument, in a comparison, a range and a
  slice expression. As in Go, `[...]T` is refused anywhere but a literal's own
  type, "invalid use of [...] array (outside a composite literal)". A zero-length
  array literal, `[0]T{}` as much as `[...]T{}`, no longer draws a warning from
  the target's C compiler about an initializer with nothing to initialize.

- **A package slice literal may have non-constant elements.** `var xs = []int{a,
  b}` at package scope, where a and b are other package variables or any
  computed value, was refused ("declare the values as an array and slice it");
  Go accepts it. The backing array is now filled at package initialization the
  way a package array's is -- a temporary array holds the values and a memcpy
  moves them in -- and the fill is ordered against the variables it reads, so a
  slice whose elements depend on later-declared variables still initializes
  correctly. A scalar-element slice and a struct-element one (no array field)
  both work; a slice whose element is itself an array is still refused, C
  copying no array into an initializer. Verified against Go, on the board.

- **`goto` is in the language.** A jump to a label of the same function, under
  Go's two rules, each refused where written with Go's words: never into a
  block ("goto L jumps into a block") and never forward over a declaration
  that is in scope at the label ("jumps over declaration of x"). A goto
  terminates its statement list, a label some goto names is reachable however
  the flow above it ended, and the state-machine and error-exit shapes it
  exists for run on the board bit-identically to Go. This was the last of
  Go's statements missing for a reason of work rather than of hardware, and
  its keyword joins the reserved list.

- **A `type` declaration works inside a function.** Local structs with
  literals and equality, local defined scalars and arrays, a local alias of a
  package type with its methods reachable, shadowing a package type, the same
  name declaring different types in different functions, and a
  self-referential local struct linked through pointers -- each verified
  against Go on the board. Bounded honestly: a second local type of one name
  in one function and a local interface type are refused where written.

- **`type A = B` is an alias — another name for B, not a new type.** The form
  used to parse with the `=` silently discarded, so A was a distinct type: a
  method could be declared on it (Go refuses that) and a value of one spelling
  was refused where the other was wanted (Go accepts it). Now identity, method
  sets, literals, equality, signatures and chains of aliases all treat the two
  names as the one type they are, for struct, predeclared, defined-array and
  interface targets alike — and a method ON an alias is refused with Go's
  reason. The target must be a named type of this package or a predeclared
  one: a type literal, another package's name, and an alias cycle are each
  refused where they are written.

### Fixed

- **A value list evaluates its values in the order written.** `a, b := f(1),
  mkA(2)[0]` and `var a, b = f(1), mkA(2)[1]` called `mkA` first, an array a
  call returns being bound ahead of the statement.

- **A composite literal evaluates its values in the order written.** A value
  that needs a statement ahead of the literal -- a slice literal, a struct or an
  array a call returns, a field read through a pointer a call returns -- ran
  before every value written before it: `W{n: f(1), xs: []int{f(2)}}` called
  `f(2)` first, on the board too; and C leaves the order of the rest of an
  initializer open. Every value that does something but the last is evaluated
  into a temporary first, in order, nested literals included.

- **A package variable's literal may hold a slice literal.** `var cfg =
  Config{pins: []int{1, 2, 3}, dev: &d}` stopped the compiler ("assignment to
  entry in nil map"), and with only constants beside the slice the literal was
  refused ("a []int literal cannot stand here"); so was `var first =
  []int{f(), 9}[0]`. The slice's storage is a static object of the program now,
  filled where the variable is initialized.

- **A read through a nil pointer that is not a variable panics.** Only a
  pointer *variable*'s dereference was checked. A field read through a pointer
  element, a pointer field or a call's result (`ps[i].x`, `gt.q.x`, `get().x`),
  a written-out `*get()`, a value-receiver method called through a nil pointer
  (`p.Val()`, a variable too), an array reached through a pointer field, and
  every store through one of these wrote or read hub address zero on the board,
  where Go panics. `ptrs[i][j]` over an array of pointers to arrays did not
  compile at all.

- **A keyed struct literal evaluates its values in the order written.** It was
  emitted in field order, so `Hdr{kind: rd(), size: rd()}` over a struct that
  declares `size` first read the two bytes the wrong way round, on the board as
  well. And `append(s, rd(), rd())` appended them last first on the host.

- **A package variable holding the address of a literal points at live
  storage.** `var defaults = &Config{...}` -- and a literal's pointer field, an
  array or slice element or a struct field holding one -- pointed into the frame
  of the function package variables are initialized in, gone when it returned: the
  program read whatever the next call left there, 32764 for a 1 on the host, or
  crashed walking a linked list. `var s Shape = &Rect{...}` was refused. Each
  such literal is a static object of the program now, filled where the variable
  is initialized.

- **A multiple assignment's indexes and a method call's receiver run first.**
  `sl[f(1)], sl[f(2)] = f(3), f(4)` evaluated the values before the indexes, and
  `getQ(1).M(f(2), f(3))` the arguments before the receiver, on the board as well;
  slice bounds and `copy`'s arguments ran right to left on the host.

- **The calls of an expression run left to right.** Go evaluates them in source
  order and C leaves an operator's operands and a helper's arguments to the C
  compiler. On the board, `f(1) << uint(f(2))` called `f(2)` first, and an
  operand needing a statement ahead of itself -- a call's array, struct, slice or
  interface result, as in `f(1) + mk()[f(2)]` -- ran before every operand left of
  it; on the host, `/`, `%`, 64-bit arithmetic, string comparisons, `min`/`max`
  and a store `a[f(1)] = f(2)` ran right to left as well. Every call but the last
  of such an expression is bound to a temporary first, in order.

- **`len` and `cap` of an operand holding a call evaluate it.** Only a call-free
  operand makes `len` of an array a constant; `len(grid[idx()])` is not one, and
  Go runs `idx` and checks the index. The extent was emitted and `idx` never ran.
  And `len` and `cap` of a pointer to an array that is not a variable -- `len(h.p)`,
  `cap(pick())`, `len(*ptrs[i])` -- were refused, as was `cap(mk())` of a call's
  array.

- **An array read through a pointer that is not a variable is right.** `a :=
  *pick()`, `a = *h.p` and `a := *ptrs[i]` -- a pointer to an array that is a
  call's result, a field or an element -- were written into the C as a plain
  initialization or assignment, which is not C: the host compiler refused it, and
  the target's took it and read garbage, 251 for a 9 on the board. Returning one,
  comparing one, ranging over one and placing one in a composite literal were
  refused, and passing one or declaring `var a [4]int = *pick()` checked nothing
  for nil. Each is a copy through the pointer, evaluated once and checked for nil,
  now; a copy the compiler cannot read is refused rather than written as C.

- **A `fallthrough` into a body that indexes a call's array compiles.** The body
  a `fallthrough` reaches is emitted a second time, and the second copy named the
  temporary the first copy had bound `mk()` to, in another block: the C did not
  compile.

- **A package variable can be initialized from an element of a call's array.**
  `var v = mk()[1]` -- and `len(mk())`, a comparison, a composite literal's
  element or a multi-result call's argument using one -- stopped the compiler
  with "panic: assignment to entry in nil map".

- **A bool switch compares its tag with the whole case.** `switch done { case
  ok && ready: }` tested `(done == ok) && ready`, C binding `==` tighter than
  `&&` and as tight as another `==`, and so skipped a case Go takes. And `switch
  true { case n > 5: }` never matched on the board: the tag was written into the
  C as a bare `true`, which the target's C compiler does not take to be 1.

- **An operand Go evaluates only sometimes is evaluated only then.** The
  statements an expression needs ahead of itself -- a call's array or struct
  result bound to a temporary, a pointer's nil check -- ran before the whole
  statement, so they ran for the right side of `&&` and `||`, an `else if`'s
  test and a `case` expression whatever the tests before them said: `ok &&
  mk()[0] == 1` called `mk` with `ok` false, and the nil guard `p != nil && p[0]
  == v` over a pointer to an array panicked on the nil it guards against. Behind
  an init statement, `if p := row(); p[0] == 1`, they ran ahead of the init, and
  the program did not compile. They run where Go evaluates the operand now.

- **`printf`'s `%T` evaluates its argument.** The type is known where the
  argument is written, so its name was folded into the format and the argument
  went with it: `printf("%T\n", tick())` never called `tick`, and `%T` of a
  receive would not have received. Go evaluates every argument, and so does
  this now. A print of two or more arguments already did.

- **`%T` of an array prints its type.** Every array argument -- `[4]uint8`,
  `main.Buf`, `[2]main.Row`, a field, a conversion, a literal, through a pointer,
  a call's result, another package's -- was refused as "cannot tell the type of
  this argument".

- **A method can be called on an array declared from a conversion.** `b :=
  Buf(a)` for a defined array type `Buf` -- or the var form, a package variable,
  a conversion of a literal, of another array type, of a call, or of another
  package's `geo.Buf(a)` -- declared b without its type's name, so `b.Sum()` was
  refused as "unknown package b". Indexing b and `len(b)` always worked.

- **A comparison with a constant past an int is right.** A constant between
  2^31 and 2^32 in value -- `hz*16` for `const hz = 160000000`, or 3000000000 --
  was written into the C as an unsigned int, and C then compared unsigned: `hz*16
  > -1` was false under the host compiler, and `v < hz*16` for an int64 v holding
  -5 was false on the board, where the target's C compiler only warned
  "signed/unsigned comparison may not work properly". A comparison of two integer
  constants is folded to its answer now, and such a constant beside a 64-bit
  operand is spelled at that operand's width.

- **A signed comparison of two values far apart is right on the board.** `i <
  2147483647` for an int32 i holding -7 was false, and so were `m < 1` for the
  most negative int32 and a saturation check, `v < 2147483647`, called with a
  constant -- silently, wherever the target's C compiler could see both values:
  its optimizer decided the comparison from the sign of their 32-bit
  difference, which overflows. It is old; v0.33.0 got `m < 1` wrong too. The
  backend now carries the fix (see **Toolchain**; flexprop#111).

- **A constant expression computes right when a value on the way to its result
  is too wide for an int.** `hz * 16 / 1000000` for `const hz = 160000000`
  printed -1734 on the board where Go prints 2560: the result fits a C int, so
  the expression reached the target's C compiler as written, which computed
  2560000000 in int and wrapped. `one * one / 3` with `one = 1 << 16` printed 0
  for 1431655765, `1 << 32 / 1000` printed 0, and the same held as an argument,
  a return, a comparison, a switch tag and an index; a package variable
  initialized by a constant shift of that kind did not build at all, and `var q
  int64 = 3 << 62 >> 61` came out -2 for Go's 6. Such an expression is emitted
  as its exact value now. Silent since the constant folds were written; the
  whole run-case table re-ran on a P2-EDGE with the fix.

- **`len` and `cap` are constants where Go makes them ones.** Of a constant
  string, and of an array or a pointer to one reached with no call and no
  receive -- `len(table)`, `len(fr.body)`, `len(grid[0])`, `len(lut)` for a
  `[...]` table -- they were never constants here: `const n = len(table)`, `var
  shadow [len(table)]int32` and `var buf [len(header)]byte` were refused, and a
  shift by one was no constant shift, so `var u8 uint8 = 1 << len(msg) >> 10`
  took the untyped 1 as a uint8, as a shift by a variable count does, and
  printed 0 on the board where Go prints 4. And `len(*p)` of a nil pointer to an
  array panicked, where Go does not evaluate the operand of a constant length.

- **A type may be named like one of the runtime's own identifiers.** `type slot
  struct{...}` in the main package broke the build of any program that starts a
  goroutine, with a syntax error about generated C: the backend cannot parse a
  declarator named like a type, and the goroutine runtime declares an `int
  slot`. So did `width` and `prec` beside the float formatter, `len`, `cap` and
  `ptr` beside the string and slice helpers, `lock`, `val`, `out`, `left` and 17
  of the 26 one-letter names -- 32 of 80 names probed, in a program of a
  goroutine, a channel, a slice and a printf. Such a type is spelled otherwise in
  the C now, and `%T` and the diagnostics still use the name the program wrote.

- **Another package's defined array type can be used as a type.** With `type Buf
  [4]byte` in `geo`, only a conversion `geo.Buf(a)` and geo's own variables
  worked from another package: `var b geo.Buf`, a parameter or result of that
  type, a struct field, `[2]geo.Buf`, and a call of an imported function
  returning one stopped at `unsupported type "Buf"` or "cannot infer a type";
  the literal `geo.Buf{1, 2}` was refused as "not a struct type", and `p[1]` on a
  `*geo.Buf` as "cannot index p". A literal's values are checked against a
  predeclared element type now, as they are for a local array type.

- **A constant may name one declared in another file of its package.** A package
  of two files, `a.ogo` with `const A = B + 1` and `b.ogo` with `const B = 2 * 3`,
  crashed the compiler: the checker evaluated B through the tokens of the file
  that asked for it, which index a different expression. An array bound naming
  such a constant did the same -- in a variable, a type, a struct field or a
  signature -- a string constant was refused as a definition cycle, and where the
  misread tokens happened to parse the constant was checked with their value, so
  a uint8 initialized from `B * 100` was refused as overflowing. Only a file whose
  name sorts after the asker's did it; the other order compiled. A package
  constant is also evaluated in the package scope now, wherever it is asked for
  from: inside a function literal whose parameter was named like an operand of
  its initializer, `var buf [B]byte` was refused as a non-constant array bound.

- **A package constant may be used above its declaration.** Go's package block
  has no order, but a constant naming one declared below it had no value yet
  where it was needed: `var table [Deep]int` over `const Deep = Mid + 1` and
  `const Mid = Low * 2`, an array bound in a signature or a struct field, stopped
  at `unsupported type ""`, a float32 constant used above its declaration reached
  the target's C compiler as an unknown symbol, and a string concatenation of one
  as a syntax error. One level deep, in a variable's array bound, happened to
  work. The constants are taken in dependency order now.

- **A float result of a variadic call converts to a 64-bit or unsigned integer.**
  `int64(sum(1, 2))` for a variadic `sum` did not build -- the target's C compiler
  said "Expected multiple values" about generated code -- and neither did the
  same conversion of a call taking a struct literal. The operand is bound to a
  temporary there, and the conversion helper was written right beside the
  temporary's name, without the parentheses a call needs.

- **An integer constant too wide for a float32, standing where a float is wanted,
  keeps its value.** `[]float32{-3000000000}`, `var g float32 = -2147483648` at
  package level, `S{f: -3000000000}`, `id(4294967296)` for a float32 parameter, a
  value sent on a channel of floats or appended to a slice of them, and `defer
  show(-3000000000)` all came out wrong: the constant was spelled as the integer
  it was written as, and the target's C compiler read the negative ones in an
  initializer as POSITIVE, passed a long long constant to a float parameter as
  two words (warning "Bad number of parameters" and reading garbage, or refusing
  the call through a function value), and the deferred call captured the
  constant into an int. Such a constant is spelled as the float it converts to
  now. A declaration, an assignment, a return and an operand were right and are
  unchanged. Found by probing float conversions at float32 boundaries on the
  board.

- **A deferred call's constant argument keeps its value, whatever the parameter's
  type.** The argument was captured into a temporary of the type the constant
  defaults to, an int: `defer wide(-3000000000, 1<<63+5)` for int64 and uint64
  parameters showed 1294967296 and 5 at the return, `defer f(-(1 << 33))` showed
  0, and a float parameter lost its value the same way, with nothing from ogo
  build to say so. A bare integer literal is replayed as written and was right.
  The temporary takes the parameter's type now, as a goroutine's argument block
  already did.

- **`math.Round` is right on the board for odd integers past 2^23 and just below
  one half.** It was built as `Floor(Abs(x) + 0.5)`, and on the P2, where a float64
  is 32 bits, the `+ 0.5` is itself rounded: every odd integer between 2^23 and
  2^24 hit a tie that went to its even neighbour -- `math.Round(8388609)` was
  8388610, `math.Round(16777215)` was 16777216 -- and `math.Round(0.49999997)` was
  1. The host's 64-bit double kept both traps out of reach of every value tested,
  so only the board showed it. The fraction is compared on its own now, which is
  exact; the math exercise that runs against Go on the host and on the board
  carries both cases.

- **A zero passed to a 64-bit parameter after a 64-bit expression arrives
  whole.** `mix(-m, 0)` for int64 parameters computed garbage on the board
  (-1078972716209405735 for -217) with only a backend warning to say so, and the
  same call through a function value or an interface method did not build at
  all. The target's C compiler narrows every spelling of zero but a cast to one
  word in that position, so the `0LL` the compiler already wrote there for the
  earlier constant-argument fault was not enough; a zero is spelled as a cast
  now. Found by the fuzzer's board sweep, whose seed 140 built with the warning.

- **Two `if` statements in a row updating the same package variable compute
  right on the board.** `if a { g ^= K }` followed by `if b { g ^= M }` -- or
  `+=`, `|=`, `-=`, `++` and `*=`, on an int, a uint32, an array element or a
  struct field of a package variable -- started the second update from a stale
  register whenever the first condition was false, silently, while the host was
  right. The target compiler turns each body into conditional instructions, and
  its optimizer took the second body's read of the variable for a copy of the
  first body's write although a compare between them had re-set the flags. It is
  old: v0.33.0 got it wrong too. The backend now carries the fix (see
  **Toolchain**). Found by the fuzzer's board sweep widened to 1000 seeds, where
  three programs failed; pinned by a run case in which every line was wrong on
  the board before the fix.

- **A 64-bit addition or subtraction of a constant has its high word right on
  the board again.** In v0.34.0 through v0.39.0, an int64 or uint64
  `x + -1`, `x - 0xFFFFFFFF`, `acc -= 4294967295`, `a + b + 1000 + 2000` or
  `d += 10; d += 20` could come out off by 2^32 on the P2 while the host was
  right: two rewrites in the target compiler's optimizer disturbed the carry the
  high word is computed from, and the `-Ono-inline-small` that `ogo build`
  stopped passing in v0.34.0 had been hiding both. The backend now carries the
  fix (see **Toolchain**). Found by the fuzzer's board sample widened to 120
  seeds; pinned by a run case in which, before the fix, every line printed at
  least one wrong value on the board.

- **`min` and `max` compute in the type of all their arguments, not the
  first.** A constant written first typed the helper by its own default type
  and converted the rest to it: `min(7, big)` for an int64 big answered 3,
  `max(5, u)` for a uint32 u answered 5, `min(3, f)` for a float32 f answered 2,
  and a variable declared from one took the constant's type too -- while the
  same calls with the constant written second were right. A typed argument now
  decides wherever it stands, as it does for an operator's operands. A silent
  wrong answer; verified against Go on the board.

- **An untyped constant shifted by a variable takes the type of where the shift
  stands, as Go's does.** `var mask uint64 = 1 << bit`, `x & (1 << bit)` for a
  uint64 x, `take64(1 << n)`, `return 1 << n` from an int64 function, a store
  through a field, an element or a chain, a variadic or appended value, a
  conversion, a channel send -- every one shifted a 32-bit 1, so for a count of
  32 or more the bit fell off and 1099511627776 came out 0. And where nothing
  gave the constant a type, the COUNT's type was used: `v := 1 << c` for a uint
  c made v a uint (2147483648 where Go says -2147483648), and an int8 count
  shifted an int8 and yielded 0. The constant now takes Go's type in every
  position -- the context's, or that of a typed operand beside it, and int where
  there is neither -- a type declared in another package included. A silent
  wrong answer with a Go-identical spelling; verified against Go on the board.

- **`1 << s * x` compiles.** An operator's left operand is everything before it
  -- `(1 << s) * x` -- but each operator was checked against the single operand
  beside it, so the count and x were compared and the program was refused as
  "mismatched types uint and int64".

- **A multi-value initializer orders with the rest.** `var a, b = f()` carried
  no dependencies and provided no names to the ordering at all: f ran before a
  variable its body reads was initialized, a variable reading a or b floated
  above the group, and an all-blank `var _, _ = mark()` ran before the variable
  its callee writes. The group's call is a step of its own now, each name a step
  depending on it, so ordering and cycle refusal work exactly as for a
  single-variable initializer -- and a cycle through the call is traced with
  Go's words. Also fixed beside it: the names' result types are registered up
  front, so `var c = a * b` written above the group is typed instead of refused,
  and the assignments use the mangled names, so a destructure outside the main
  package compiles at all. Board-verified against Go.

- **Initialization order now runs through code, as Go's does.** A package
  variable initialized by a call -- `var a = f()` -- is ordered after everything
  f's body reads or writes, transitively through further functions and methods
  (a method resolved against its receiver's type, a call through an interface
  carrying no dependency). It used to count only the names written in the
  initializer itself, so `var a = f()` before `var b = 3` ran f against a zero
  b: a silent wrong answer with Go-identical spelling. Verified against Go on
  the board across functions, methods, writes inside callees, block-scoped
  shadows and receivers that are themselves initialized variables.

- **A package initializes whole before its importer, init functions included.**
  A dependency-free variable of the main package -- `var total = lib.A + lib.B`
  -- used to float above the imported package's own initialization and read two
  zeros; and every init() ran after ALL variables program-wide, so an
  importer's variable never saw what an imported init() had written. Package
  boundaries are barriers now and init() calls are ordered steps: imported
  variables, imported init(), then the importer's, which is Go's order.
  Board-verified, and pinned into the multi-package fixture that every layer of
  the pipeline runs.

- **`ogo fmt` spaces a slice's colons exactly as gofmt does, at every depth.**
  gofmt's rule is depth-gated like its operator spacing: a binary bound spaces
  the colons at statement level (`xs[i : i+1]`) and not nested deeper
  (`crc8(arena[i:i+total-1])` inside a comparison stays tight), and the base of
  a further subscript is back at the shallow rule wherever it stands
  (`g(xs[i+1 : j][0], ...)` keeps its blanks). The formatter now carries that
  gate; found by the zero-disagreement gofmt ratchet on a new corpus program.

### Behaviour changes

- **A conversion Go does not define is refused, as Go refuses it.** C casts any
  scalar to any other, so `bool(1)`, `int(t)` for a bool t, `float32(true)`,
  `int(a < b)`, `int(nil)` and `uintptr(&x)` all compiled -- true, 1, 1, 1, 0
  and an address -- and `string(1.5)` and `float32(s)` for a string s reached
  the C compiler. Each is "cannot convert ... to type T" now, in Go's words and
  at Go's column, for a defined type over a basic one as well. A conversion to
  an ARRAY type from an array of another shape is refused too: `Row(a)` for a
  `type Row [3]int` and a [4]int a compiled into a Row that len said held four.
  And a constant that rounds to an infinity where a float32 is wanted --
  `float32(1e40)`, `var f float32 = 1e40`, a float32 argument or result, a
  constant declaration -- is "constant 1e+40 overflows float32" rather than a
  silent +Inf.

- **A shift of an untyped constant into a float type is refused, as Go refuses
  it.** `var f float64 = 1 << s`, `float32(1 << s)`, `x := 1.0 << s`, `f + 1<<s`
  and `return 1 << s` from a float function compiled and shifted an integer; each
  is "invalid operation: shifted operand 1 (type float64) must be integer" now,
  in Go's words and at Go's column. So is `1.5 << s`, which no integer type
  holds. An untyped constant between two operands of different types no longer
  hides their mismatch either: `a + 1 - b` for an int32 a and an int64 b compiled,
  and is "mismatched types int32 and int64" now. And a constant packed into a
  variadic parameter, appended, or beside a typed argument of min or max is
  range-checked against its type as a fixed argument is: `append(xs, 300)` for a
  []uint8 truncated silently.

- **An initialization cycle through a function or method is refused.** `var a =
  f()` where f's body reads a used to compile and hand f whatever zero a still
  held; it is now refused where written, with Go's trace through the code:
  "initialization cycle for a: a refers to f: f refers to a". Function
  recursion is not a cycle, a local named like a package variable creates no
  false one, and a same-named method of another type does not blur in -- each
  pinned as an accepted case beside the refusals.

### Verified

- **A 1000-seed fuzzer sweep on the board, under the regenerated backend.** Every
  program of seeds 1 through 1000 that fits a cog -- 977 of them -- prints
  OctoSmith OK on a P2-EDGE, where the board sample the test suite runs is 24
  seeds. The wider sweep is what found both backend faults fixed above: seeds 111
  and 278 failed on the carry fault, and 391, 525 and 793 on the conditional
  load, each passing now.

- **Probe round twenty: bit-packed telemetry and Q32.32 fixed point.** The two
  domain axes no round had tried: telemetry fields of odd widths packed LSB-first
  into uint64 words by two writers that must agree, read back with sign
  extension and checksummed; and Q32.32 arithmetic over int64 -- a 128-bit
  product from 32-bit halves, a bit-at-a-time division, a digit-recurrence
  square root -- for a calibration whose 16 fraction bits are too few. Both
  match Go bit for bit on the board, and both computed wrong answers before the
  untyped-shift fix above (every bit past 31 set with `1 << i` was lost), which
  is what pinning them as run cases guards.

- **Multi-cog channel pipelines, on the board.** Two shapes a real
  sample-then-process firmware has, neither previously exercised: two producer
  cogs contending for one channel (the multi-producer rendezvous-lock path,
  where every other two-cog test used separate channels), and a three-cog
  pipeline whose middle stage is both a consumer and a producer. Both match Go
  and are stable across repeated board runs; pinned as run cases.

- **The C undefined-behaviour boundaries hold on the board.** After the
  overflow-wrapping work, the other C UB classes the emitter must define away
  were swept on hardware against Go: a shift count at or past the operand width
  (driven by a runtime variable, so it reaches the guarded helper rather than a
  constant fold) and `INT_MIN / -1`. Both already lowered correctly through
  `ogo_shl`/`ogo_shr`/`ogo_div`, and both are now pinned as a run case that host
  and board check -- exercising the helper branches an ordinary program rarely
  hits.

- **Probe round nineteen: a driver shape, init-order meets the cog runtime.**
  An `init()` that starts a worker cog, the package configuration it and main
  share written out of dependency order (`count` reads `scale` reads a function
  reads `offset`), and main consuming what the worker produces over a package
  channel -- the config has to be fully settled before the spawned cog reads it.
  Built for the P2 and matched against Go bit-for-bit; pinned as a run case.

- **Probe round eighteen: two more firmware-shaped programs, bit-for-bit.** An
  EEPROM-style record journal (CRC-8 over a byte arena, append with a `goto`
  error exit, scan recovery through pointer-passed records) and a
  median-of-five filter feeding a hysteresis trigger, each built for the P2
  and its output diffed against the same program under Go. Both matched
  exactly and both are pinned as run cases.

## v0.39.0

### Language

- **`%q` of a slice prints element-wise, as fmt prints it.** `['h' '\t' ...]`
  style rune quoting for integer elements, quoted strings for string elements,
  `[]` for an empty slice -- Go's escapes throughout, multi-byte runes
  included. This was the last entry on the recorded ordinary-Go gap list.

- **A call's results forward into a variadic callee.** `sum(two())` packs the
  results past the fixed parameters into the variadic slice, exactly as Go
  does -- all of them, some after fixed parameters take their share, or none
  when the results just cover the fixed ones. The count and each result's type
  are checked where the call is written, against the fixed parameters pairwise
  and the element type for the rest. This was the last "assign them first"
  refusal in the ordinary-Go set.

- **A locally declared channel's lock is actually allocated.** The synthesized
  package-init function that news every channel cell's hardware lock was
  emitted but, for a program whose only channels are locals, never CALLED: the
  decision was made before main's body was emitted, and emitting the body is
  what registers those cells. Every such lock was an un-newed zero that
  ALIASED whatever `_locknew` handed out first -- the cog pool's own lock, in
  any program that starts a goroutine -- and merely shared it; a program that
  started no goroutine hung at the first lock attempt on hardware, where the
  host shim forgave the un-newed id. The decision now follows the body. Found
  because the new select machinery was the first thing to take a channel's
  lock in a goroutine-free program.

- **A select's send clause works beside a `default`, and a select may have
  several send clauses.** Both were refused ("whether a receiver is ready
  cannot be known without offering the value") because the rendezvous cell
  carried no such signal. It does now: a parked receiver -- a blocking receive,
  a range over the channel, or a select's armed receive clause -- announces
  itself on the cell, and a gated non-blocking send offers only when a taker
  exists, taking the offer back if an armed select chose another clause in the
  window. So `select { case ch <- v: default: }` answers its default honestly,
  two send clauses never stand two offers at once, and two selects -- one
  sending with a default, one receiving -- pair with each other. The single
  send clause without a default keeps its standing offer, unchanged. Verified
  on hardware in five shapes, each against its Go twin.


- **Multiplexing a channel and a Smart Pin is a documented, hardware-verified
  idiom.** The spec's select section now shows it: the select's `default` arm
  polls the pin's IN flag and acknowledges each event, so a command is taken
  whenever one is ready and the pin is serviced the rest of the time. The new
  `pinselect` example runs it live -- a self-clocking ADC pin raising IN every
  2^13 clocks, ten channel commands landing between hundreds of pin events,
  every claim checked on a P2-EDGE. A pin CLAUSE of the select's own was
  considered and DECLINED: the idiom is the same semantics with no new syntax,
  and the spec says so -- the decision is revisited only if real programs show
  the idiom wearing badly.

### Toolchain

- **Domain-probe round seventeen (a deadline scheduler) is pinned as a run
  case.** Wrap-safe `uint32` clock arithmetic across the wrap point, comparator
  function values -- one chosen at run time, one a method value whose
  receiver's state flips between sorts -- struct swaps, wrap-safe binary
  search, nil-guarded function fields, and cross-package callbacks all match
  Go bit for bit on the board. The round found nothing to fix; the case is the
  program that says those pieces compose.

## v0.38.0

### Toolchain

- **`ogo fmt` formats the entire run corpus byte-identically to gofmt -- 418 of
  418 programs, from 387.** Three gaps closed, each measured against real gofmt
  rather than reasoned about. gofmt's precedence rule -- the higher-binding
  half of a mixed expression prints tight, by expression depth -- was
  approximated by per-context heuristics that missed most positions and
  over-tightened others; the real algorithm (go/printer's depth/cutoff walk)
  now decides every add- and mul-level operator: `i*10+j == 12`, `fib(n-1)`,
  `crc&0x8000 != 0` and `i, j = i+1, j-1` tighten; `f(a + b)`,
  `(c >> 1) ^ poly` and `return v * 2, true` keep their blanks; `v * -2`,
  `x / *p`, `x + +y` stay spaced so no operator pair can collide. Consecutive
  one-line function declarations now align their braces into a column, as
  gofmt's tabwriter does -- a run breaks at a blank line, a comment line, a
  multi-line function or any other declaration, and aligns straight through a
  trailing comment. Struct-field alignment breaks at an embedded field and at
  a field whose type spans lines, and a doubled parenthesis pair collapses to
  one (`((a))[1]` prints `(a)[1]`). The gofmt-comparison ratchet now stands at
  zero and holds it.

### Language

- **An interface embeds in a struct, and its method set promotes.**
  `struct{ writer }` -- and `struct{ error }`, the failure-wrapping idiom --
  declare a field named after the interface, holding an interface value; a
  promoted call dispatches through whatever the field holds, at any depth of
  struct embedding, multi-result methods and another package's interface
  included. The field stays readable and writable by its name, and a method
  unexported in the interface's own package does not cross the boundary. And a
  type SATISFIES an interface through such a method: the vtable slot loads the
  field and dispatches through its vtable, so whatever the field holds at call
  time answers -- which is what makes `struct{ error }` passable AS an error,
  a vtable may mix declared and dispatched slots, a multi-result method
  forwards its out parameter through the dispatching thunk, and a nil field
  panics there as any nil interface call does.

- **A call through a nil interface panics, as Go's does.** Address zero on
  this target is ordinary Hub RAM, so an unguarded call went through garbage
  and RETURNED it -- measured on the board: `256` and a normal continuation
  where Go panics. Every interface call now guards the vtable read; `ogo
  build --unchecked` removes the guard with the other checks.

- **A defined non-struct type embeds, as Go embeds it.** `type celsius int32`
  written bare inside a struct declares a field named after the type, and the
  type's method set promotes whatever its underlying type is -- value and
  pointer receivers, through any depth, satisfying interfaces, taken as method
  values, and for a defined ARRAY type with its elements and method reachable
  through the member. Another package's type embeds the same way, and a method
  unexported there does not cross the boundary however it is promoted, which Go
  also refuses. What stays refused, said at the declaration: an interface-typed
  field (its own feature, not built yet) and a pointer type, which Go refuses
  too.

- **A table element is callable in every position a call can stand.**
  `handlers[i](x)` as a statement -- the dispatch-table idiom -- was refused by
  the C emitter's catch-all ("only <pkg>.<Func>(args) or builtin(args) call
  statements are supported yet", with no position), though the same call in
  value position worked; and `a, b := tab[i]()` was "multiple assignment
  requires a single function call" -- of a call. Both compile now, for a table
  that is an array, a slice, a struct field or another package's variable, the
  element bound to a temporary first as every element call is on this target.
  Calling an element that is not a function is refused where it is written,
  naming the element type, instead of falling to that catch-all. Found by
  domain-probe round sixteen (protocol framing), whose COBS + CRC16 + dispatch
  pipeline now runs bit-identically to Go on the board.

### Behaviour changes

- **A value received from another package's channel obeys the export rule.** A
  receive was not a type source: `r := <-lib.Ch` recorded nothing about `r`, so
  `r.unexported` read another package's field in every receive form -- the plain
  receive, the comma-ok, `range ch`, and a select's `case v := <-ch`. Each now
  carries the channel's element type, resolved where the channel was declared,
  and is refused as Go refuses it. Found by domain-probe round fifteen
  (concurrency), whose fifteen pipeline/select/close/pointer-handoff programs
  otherwise matched Go bit for bit on the board, eight cogs up.

### Fixed

- **A nil channel behaves as Go's does.** Three divergences, two of them silent
  wrong answers measured on the board: a receive from a nil channel delivered
  garbage (`got 0` where Go blocks for ever), a nil channel's select clause was
  always ready with zeroes and starved every live clause (breaking Go's standard
  disable-an-arm idiom -- `0` where Go prints `85`), and `close(nil)` fell
  silent where Go panics. The runtime now checks: a send or receive on a nil
  channel parks that cog for ever, exactly Go's meaning on a chip with no global
  deadlock detector; a nil clause in a select is never ready; `close(nil)`
  panics "close of nil channel". Sends on closed channels and double close
  already panicked with Go's words, re-verified on hardware.

- **A received value's members are checked by the compiler, not the C backend.**
  Same-package uses of the forms above were backstopped by the emitter, so a bad
  member read surfaced as its message ("v has no field x") rather than Go's
  ("type T has no field x"), and checker-only rules were silently skipped. The
  channel's element type now travels with the received value -- name, package,
  pointer-ness and kind.

## v0.37.0

### Behaviour changes

- **An unexported field or method of another package is unreachable however the
  value is reached.** The export rule was applied where a NAME carried the type
  -- `v.f` for a variable of an imported type, and both composite-literal forms
  -- and nowhere a member is reached without one. Every one of these read, and
  the assignment wrote, what Go refuses to let another package see:

      pkg.Bank[i].f      pkg.Bank[i].m()      an element
      pkg.Make().f       pkg.Make().m()       a function's result
      v.M().f            v.M().m()            a method's result
      pkg.Sl[i].f                             a slice element
      pkg.Bank[i].f = x                       the same, as a target
      q := &pkg.Bank[i]; q.f                  through a local pointer
      for _, e := range pkg.Bank { e.f }      a range variable
      b.Embedded.f                            a chain of selectors

  Each is refused now, naming the reached value's type as its own package names
  it. Only unexported members are affected; the exported spellings compile as
  before.

  Two of them were the type being dropped rather than the rule being missing: a
  local taking the address of another package's element, and a range variable,
  carried no named type at all, so *nothing* keyed on one was checked for them
  -- an unknown field or method included, in this package as much as another.

- **A variable takes its type from its initializer in five more shapes.** An
  element (`v := Arr[i]`), a field (`v := b.P`), a method's result
  (`v := b.Get()`), a dereference (`v := *p`) and one result of a multi-value
  call (`v, n := two()`) recorded no type at all, so every check that keys on
  one was skipped for the variable: an unknown field, an unknown method, and
  across a package boundary the export rule. The unknown ones were caught by the
  C emitter and surfaced as its message rather than Go's; the export rule was
  not caught at all. Each now names its type -- resolved in the owning package
  when the value came from one -- and a named FUNCTION type reached that way
  keeps its signature, so `f := table[i]; f(1, 2)` still compiles.

### Fixed

- **A method of several results called on another package's array element.**
  `pkg.Meters[i].Read()` reported "multiple-assignment target/result count
  mismatch": the walk that types a call's receiver has no answer for a head
  that is an import qualifier, and the same call on a local, on a field, or on
  a method's result was fine. It is typed by the renderer now, as a chain
  headed by a constant already was. Found by re-running this release's features
  with the code in a second package.

## v0.36.0

### Toolchain

- **`ogo test -run <pattern>`** runs only the tests whose name matches the
  regular expression, unanchored, as `go test -run` matches. The selection is
  made where the runner is generated, so what is not selected is not compiled
  either -- which is what makes iterating on one failing test worth the board's
  ten seconds. A pattern that matches nothing says so and leaves the package
  passing, as Go does; one that does not compile is a usage error.

### Behaviour changes

- **An index and a slice bound must be an integer, and a constant one must not
  be negative.** `a[1.5]`, `a[f]` for a float `f`, `a[true]`, `a["x"]`, `a[-1]`
  and `xs[-2:]` all compiled and meant something the Go source does not -- the
  float truncated, the bool indexed with 1, the negative reaching the run-time
  bounds check, or reading out of bounds in an `--unchecked` build. Go refuses
  every one where it is written, and so does this now. An untyped float
  constant whose value is integral is an integer constant, as in Go: `a[2.0]`
  is `a[2]` and still compiles. Found by an acceptance-parity sweep -- programs
  Go rejects, run through the compiler -- over the paths this release added.
- **A constant index past a constant extent is refused.** `arr[9]` on a
  `[4]int` and `tag[9]` on a string constant compiled: in a checked build they
  panicked at run time, and under `--unchecked` they read out of bounds. Go
  refuses both where they are written, with the message this now prints. A
  slice's length is not a compile-time extent, so `xs[9]` on one still compiles
  and panics, as it does in Go.

### Language

- **The verbs a protocol logger prints with: `%q`, `%U`, and the byte forms of
  `%x`, `%X` and `%s`.** `%q` double-quotes a string or a `[]byte` with Go's
  escapes -- including `\xNN` for a byte that is not part of a valid UTF-8
  sequence, which is what makes a device's raw bytes readable -- or writes an
  integer as the character in single quotes; `%x` and `%X` dump the bytes of a
  string or a `[]byte` as hex digits; `%s` prints a `[]byte` as the text it
  holds; `%U` writes a rune as `U+04X`. All were refused before. They differ
  from Go only for a rune that is valid UTF-8 and not printable, which Go
  escapes `\uXXXX` from a Unicode table this target has no room for, and they
  take no width yet.

- **A local, a parameter, a receiver or an interface method may be named after a
  type.** `var reading reading`, `func take(reading reading)`, `func (reading
  *reading) get()`, `for reading := range ...`, and a method named `Sample()
  Sample` reached through an interface: all ordinary Go, and all refused by the
  backend, which resolves an identifier as a typedef name before reading the
  declarator ("syntax error, unexpected type name"). The names are renamed in
  the emitted C wherever they are written, as a struct field of such a name
  already was; gcc accepts every one of them, so nothing but this backend
  needed it (`doc/member-named-like-type.c`).

- **A call's result may be indexed and sliced where it stands.** `name()[0]`,
  `name()[1:3]`, `rows()[1:]`, and either bound to a variable. Indexing a
  string result emitted the index on the header struct, which the C compiler
  refused; slicing any result was "unsupported call in expression"; and binding
  one was "cannot infer a type for the declaration", the typing walks modelling
  a chain that starts from a NAME. Each is evaluated once, as Go evaluates it.

- **An array-returning method may be called on any receiver.** `pool[i].triple()`,
  `rack.slot.triple()`, `devs[i].triple()` -- declared, assigned, passed,
  indexed, measured with `len`, or returned. Only a plain variable's
  `d.triple()` worked; every other receiver could not be typed at all
  ("cannot infer a type for the declaration of ..."), and indexing the result
  of one was "unsupported call in expression".
- **A method of several results may be called through an interface wherever the
  receiver is.** `v, err := devs[i].Read()` -- the shape a device table is read
  in -- reported a "count mismatch", as did the same call on a package array's
  element and on a struct field holding an interface; `return s.Read()` made C
  out of a void call, the slot writing its results through a parameter rather
  than returning them, so it did not build at all; and `sum(s.Read())`, passing
  those results on as another call's arguments, reported "not enough
  arguments". Only a plain variable's `v, err := s.Read()` worked. Every
  position now resolves the slot through whatever reached the receiver -- a
  variable, a field, an index, or a chain of them.
- **A concrete value appended to a slice of interfaces is wrapped.** `devs =
  append(devs, &th)` sent the raw pointer where the two words of an interface
  value go, which neither compiler accepted -- so filling a device table the
  ordinary way did not build, while an assignment, a parameter and a literal
  element all wrapped it correctly.

### Fixed

- **append and min/max check what goes into them.** The builtins carry no
  signatures here, so `append(xs, "x")` for a `[]int`, a value that cannot be a
  `[]Shape`'s element, and `min(1, "a")` were all reported by the C compiler
  about the helper they were passed to. A slice records what it holds -- now
  including one made the way this language makes every slice, `xs := arr[:0]`,
  where only a written `var xs []int` recorded it before -- so append's values
  are checked against the element, an interface element by the same question an
  assignment asks; and min/max want one type, by the test a comparison makes,
  so an untyped constant beside a typed argument still passes.

- **A method call's results are counted and typed like a function call's.**
  `var v int; v = t.Two()` for a method of two results reached the C compiler,
  which reported it about generated code, and `v := t.Two()` said it could not
  infer a type -- where Go says "assignment mismatch". A method call's results
  were never counted at all, concrete or through an interface. And a call
  through an INTERFACE was untyped in expression position, so
  `f(s.Name())` with a wrong parameter type was not reported here at all: the
  method's Kind now comes from the same resolution the rest uses, which answers
  for a concrete type's method and an interface's alike. A method yielding no
  values keeps Go's own words, "(no value) used as value".
- **A call whose results are passed on is counted where it is resolved.**
  `three(devs[i].Read())` -- two results into three parameters, through an
  interface reached by an index, which the checker cannot see -- is reported by
  the emitter that resolves it rather than by the C compiler.

- **An array-returning call ran once per use, not once per path that asked
  about it.** Several paths bind such a call to a temporary -- the argument
  emission, an index of the result, `len` of it, the typing walk -- and each
  minted its own temporary and emitted the call, so `println(d.triple()[0])`
  ran the method THREE times where Go runs it once. The value printed was the
  last call's, so nothing looked wrong until the method had side effects: a
  counting method reached 9 on a P2-EDGE where Go reached 5. Each occurrence is
  now bound once.

## v0.35.0

### Language

- **`len` of an array-returning call.** `len(mk(0))` is the callee's declared
  extent, the call still running as Go runs it. It was refused, "len is only
  supported for strings, arrays and slices yet".

- **A call's results may be another call's arguments.** `sum(divmod(17, 5))`,
  Go's special case: a single call returning several values stands as the whole
  argument list, its results counted against the parameters and checked as
  written arguments are -- for a function or a method, nested, into 64-bit
  parameters, in a condition. It was "not enough arguments in call". A
  variadic callee is refused, Go's packing of the surplus not being built yet.
- **An array-returning call may be compared.** `mk(1) == [3]int{1, 2, 3}`,
  `mk(1) != mk(2)`: the result is bound to a temporary and compared by the
  per-type helper, as a variable's array is. It was refused as "a value of
  another type".

- **`%g`, `%G` and `%E` format a float, and the `0` flag pads one.** `%g` is Go's,
  not C's: with no precision the shortest form that reads back to the same
  float32 -- `0.33333334`, `1.5`, `100`, `1e+06` -- and with one that many
  significant digits; `%G` and `%E` are the capital forms. `%08.3f` zero-pads as
  fmt does; it was refused because the target's printf ignores the flag, and the
  emitter no longer uses that printf for a float at all (see Fixed).

- **A select clause may receive in the comma-ok form.** `case v, ok := <-ch:`
  and `case v, ok = <-ch:`, whose `ok` is false for the zero a closed channel
  yields and true for a value sent, as the statement form's is -- the way a
  select tells a closed producer from a sent zero. The clause did not parse
  before: the grammar's receive clause took one target.

- **A function literal started with `go` may take arguments.** `go func(c chan
  int, n int) { ... }(ch, 3)` is how a value reaches a goroutine written in
  place, a literal being unable to capture one; the lifted literal's parameters
  travel to the cog in the trampoline's block exactly as `go f(ch, 3)` sends
  them, and the lifetime rule guards them the same way (`go func(p *int)
  {...}(&local)` is refused as `go f(&local)` is). Only the parameterless form was
  accepted before.
- **A deferred function literal may take arguments.** `defer func(k int, name
  string) { ... }(n, "work")`, evaluated where the `defer` stands as Go
  evaluates them -- a struct argument holds what it held then, a pointer sees
  the later writes -- each captured into a temporary of its parameter's type
  and handed to the lifted literal at the return. A literal captures nothing of
  the scope around it, so its arguments are the one way a value reaches it,
  which is what made the parameterless form too little to be useful.
- **A deferred call may take an array argument.** `defer show(a)`, on a
  function, a method or a literal, captures the array where the `defer` stands
  -- the deferred call sees what `a` held then, whatever the body writes into
  it afterwards, as Go says -- into an array temporary copied with `memcpy`;
  a shape that is not the parameter's is refused at the `defer`. It was
  refused before, "cannot infer the type of a deferred call argument".

- **`%v` and `%s` print what a `String()` or `Error()` method returns**, which is
  fmt's rule: a value whose type declares `String() string` -- on itself or
  promoted from a struct it embeds, with a value receiver; on either receiver
  for a pointer -- and an interface declaring `Error()` or `String()`, dispatched
  through its table, `<nil>` for an empty one. A constant of such a type counts
  by its declared type. `%d` of the same value prints the number, as fmt does,
  and the built-in `println` does not call methods, as Go's does not.

- **`printf` has `%o`, `%b` and `%e`.** Octal and binary integers, a negative
  one as a sign and its magnitude as Go prints it (`-101` for `%b` of -5), and a
  float in exponent form, flags, width and precision passing through as for
  `%f`. `%b` takes no width yet, and says so.

### Fixed

- **A parameter or variable named like a package constant is the local.** The
  emitter's constant folders resolved a NAME to a constant without asking
  whether a local had spoken for it, and the main package's constants carry no
  package prefix, so a library function's parameter named like one of them
  folded to main's value: with `const prefix = "AT+"` in main,
  `strings.TrimPrefix(s, "AT+CFG=")` cut three bytes where seven were asked
  for, and a library's `prefix + "="` folded to a constant where Go
  concatenates at run time. A main function's own parameter did the same, as
  did a 64-bit argument named like an int constant. A name a parameter or a
  variable in scope has spoken for no longer folds; a block-scope constant of
  the name still does. Found by a text probe diffed against Go.
- **`len` of a constant string is folded.** It read the length off the compound
  literal the constant is spelled as, valid C the target's compiler refuses
  ("request for member len in something not an object", after which it
  crashes): `msg[len(msg)-2]` with a `const msg` did not build.

- **`min` and `max` of floats follow Go's rules.** NaN if any argument is one,
  and negative zero below positive zero: the helpers were `a < b ? a : b`,
  which answered the other argument for a NaN -- `min(nan, x)` printed `x` --
  and whichever zero came first for the zeros. Found by a float32 arithmetic
  probe diffed against Go, which the rest of float32 arithmetic passed bit for
  bit: sums, products, accumulation, denormals, conversions, the infinities.
- **`math.Round(-0)` is `-0`.** It was `+0`, the sign coming from a comparison
  that a negative zero fails; the sign is now copied from the argument, as
  Go's is. `Round(-0.2)` is `-0` the same way.
- **A function or variable named like a C library function builds.** The
  target's `<math.h>` defines the math functions as macros -- `sqrt`, `floor`,
  `ceil`, `round`, `trunc`, `pow`, `exp`, `log`, `sin`, `cos`, `fabs`, `fmod`,
  `copysign` and the rest, `strlen` and `strcpy`, the ctype tests, and the
  Propeller names `high`, `low`, `toggle` and `pause` among others -- so a
  program declaring one built on the host and was a syntax error on the
  target, "unexpected __builtin_sqrt". Every such name is now renamed in the
  emitted C wherever it stands, as a C keyword is.

- **A float printed the wrong digits.** `print`, `println` and `%v` of a float
  went through C's `%g` -- six significant digits, so a third printed
  `0.333333`, a different number from the `0.33333334` Go's shortest form
  prints and reads back exactly -- and on the target every float verb was wrong
  past the seventh digit besides, `%.7e` of a third printing `3.3333335e-01`:
  the target's printf carries the conversion in float arithmetic
  (`doc/printf-float-digits.c`). A float is now laid out from its exact decimal
  expansion by the emitted program itself -- Go's `strconv` decimal ported to C
  for float32, with Go's shortest-form search and its half-to-even rounding
  under a precision -- so `%e`, `%f`, `%g` and the println forms print what Go
  prints, on the board as on the host, for the float32 the value is. Found by
  probing float output against Go.

- **A constant argument after a 64-bit expression was passed wrong.** The
  target's C compiler stops converting a constant argument to its parameter's
  type after an argument that is an arithmetic expression of 64-bit type: the 3
  of `mix(-m, 3)` went out as one word of the two an `int64` parameter is, the
  build warned about it, and the callee read garbage -- -192 for
  -5260211717565488541 on a P2-EDGE -- while `mix(m, 3)`, `mix(3, -m)` and
  `mix(-m, k)` were right. A constant handed to a 64-bit parameter is now
  spelled at the parameter's width in every position: a function, a method, a
  function value, a deferred call, an interface's method. Through a function
  value or an interface -- a function pointer either way -- the same call was
  refused outright by the backend, `i.Mix(m, 3)` included, and now builds. Found
  by a hashing probe diffed against Go (`doc/call-arg-after-expr.c`).
- **`^uint32(0)` was refused, and the narrower complements were wrong.** Go
  takes the complement of a typed unsigned constant within the type's width, so
  `^uint32(0)` is 4294967295 -- the CRC idiom -- and `^uint8(1)` is 254. The
  checker folded them as the untyped `^0`, -1, and refused the first as
  overflowing the very type it was written in. The emitter's own fold did the
  same, so `const top uint16 = ^uint16(0) >> 4` was 65535 for 4095, and where
  it did not fold it left C's `~`, which promotes its operand to `int`:
  `println(^uint8(1))` printed 4294967294, and `int(^uint8(1))` would have been
  -2. All of it now folds within the width, a defined type over an unsigned one
  included.

- **`-x - 3` on an `int64` was wrong.** With its small-function inliner on, the
  target's C compiler miscompiles a 64-bit negation whose result meets an
  addition or subtraction in the same expression -- `-x - 3` for an x of 5 was
  4294967288, the high word never negated -- while `-x` alone, `-(x + 3)` and
  `0 - x - 3` are right, and binding the negation to a variable first does not
  help, the optimizer folding the copy away. A 64-bit unary minus is now emitted
  as a subtraction from zero, which is right in every context measured
  (`doc/negate64-then-add.c`). Found by a 64-bit arithmetic probe diffed against
  Go, as a division whose dividend was `-big - 3`. Latent under v7.7.0's flags
  since the optimizer pass that carries it was turned off then.

- **A `go` statement passed an array by reference.** `go f(arr, ch)` handed the
  cog a pointer to the caller's array where Go copies the array at the `go`
  statement: `arr[0] = 100` written after it reached the cog (109 for Go's 10),
  and a caller returning first left the cog a dangling frame. The slot now holds
  the array and the argument is copied into it, as an array receiver already
  was; an array literal as the argument, which did not compile at all, is built
  in an array of its own first.

- **A method called on a conversion's result could not be typed.** `s :=
  Color(7).String()` was `cannot infer a type for the declaration of "s"`, and
  the same call was refused as a printf argument and under `len`, while a
  `println` of it printed. The chain typer now knows a conversion at the head.

- **A function returning `int64(n)` returned garbage.** The target's C compiler
  returns a garbage high word for `return (int64_t)n;` -- a widening conversion
  as the whole return operand, signed or unsigned, however nested, at every
  optimization level -- while the same value bound to a variable of the result
  type first is right, and so is the same conversion inside a larger expression.
  The base case of every recursive function that widens its argument is written
  that way: `fib(20)` printed 282076272138861 for 6765 on the board, found by a
  driver probe diffed against Go. Every 64-bit result that is not a plain
  variable now returns through a temporary (`doc/return-widening-cast.c`). The
  compiler's own runtime helpers had kept that rule by hand since v0.29.0; user
  code had not, and no run case returned a bare conversion from a 64-bit
  function.

- **`%T` of a type declared by the main package prints `main.Temp`**, as Go's
  does, where it printed `Temp`; an interface's dynamic type reads `*main.Sq`.
  A type of another package was already `lib.Temp`. Diagnostics keep the bare
  spelling, as Go's own compiler does.

- **A float printed in exponent form had a capital `E`.** `println(1e10)` printed
  `1E+10` where Go prints `1e+10`: the target's printf writes the letter in
  capitals. `println`, `%v`, `%g` and `%e` now go through a helper that
  lowercases it. The digits are still the target's six significant ones under
  `%g` where Go prints the shortest exact form, which is the documented
  difference and remains.

- **A signature naming another package's type was compared by its spelling.**
  `type Mapper func(Vec) Vec` in `geom` is written `func(geom.Vec) geom.Vec`
  from `main`, and the two were compared as text: `geom.Apply(double, v)` was
  refused as `cannot use double (value of type func(v geom.Vec) geom.Vec) as
  func(Vec) Vec value`, and a type embedding `geom.Vec` did not satisfy an
  interface of `main` asking for the promoted `Add(geom.Vec) geom.Vec` -- `have
  Add(Vec) Vec`. Every type name in a signature is now resolved in the file that
  wrote it and compared by what it names; the diagnostic still spells both sides
  as their declarations do. The multi-package test program carries both shapes.

- **A method on what a call returns is checked against the result's type.**
  `named(3).Big()`, for a `named` of a defined function type `Maker` returning a
  `Frame`, was refused as `type Maker has no method Big`: the checker read the
  call as `named.Big(...)`. A call before the selector now means the method is
  the result's, and it is looked up there -- declared, promoted, a field of
  function type or an interface's -- for a function, a variable of function type
  and a defined function type alike. The other two spellings had gone entirely
  unchecked, a misspelt method reaching the emitter as `unsupported call in
  expression`; all three now say `type Frame has no method Nope` where it is
  written.

- **A method on what a function value returns was typed as an `int`.**
  `m(v).Dot(w)` for a `Dot` returning `int64` printed `22, 0`: the emitter
  computed the value correctly and handed a 64-bit result to a 32-bit print,
  the chain typer not walking a call through a variable of function type. It
  does now, as the emitting walk always has.

- **A method returning a struct, called through an interface from a goroutine,
  took the program down.** `Process(f Frame) Frame` reached through a `Stage`
  interface on a spawned cog -- a filter stage in a pipeline of cogs -- printed
  nothing at all: the target's C compiler miscompiles a struct with padding
  returned through a function POINTER on a cog, and `Frame{seq, val int; tag
  byte}` is such a struct. The emitter already routed a method of SEVERAL
  results around this by writing them through a trailing parameter; a single
  struct result took the raw path, on an interface slot and on a function value
  alike, and the build even said so -- `warning: incompatible pointer types ...
  returning unknown type` is the backend failing to match the two. Every struct
  result now travels the same way as several do: through an interface's slot,
  through a function value held in a variable or a struct field, through
  `pick()(3)`, and through a method value -- a variable of a DEFINED function
  type, `var shape Shaper`, included. A direct call is unchanged. Found by a
  three-cog pipeline probe diffed against Go on the board.

- **An intermediate of a sized-integer expression kept C's extra bits.** With
  `var k uint16 = 40000`, `k*3/2` printed 60000 where Go says 27232: Go wraps
  after EVERY operation in the operand's type, so `k*3` is 54464 before the
  division, while the emitted C wrapped only the level's final result, having
  computed the chain in `int`. Every `int8`, `uint8`, `int16` and `uint16`
  expression of more than one operator in a row was affected -- `b*b/b`, `s+s-t`,
  `-c*2/3` -- and only where the intermediate overflowed, which is exactly when
  byte arithmetic is written that way on purpose. A parenthesised intermediate or
  one stored in a variable was already right. Now each operation is narrowed as Go
  narrows it. Found by a fixed-point probe program diffed against Go on the board;
  the fuzzer had never produced a chain of two sized operations whose first one
  overflows.

### Testing

- **The fuzzer generates float32 arithmetic.** A block over a `float32`
  variable -- a literal, a run of sums, differences, products, quotients,
  negations and int conversions -- ending in an assertion that the variable
  equals the value the generator computed in Go's own float32 arithmetic,
  written in the shortest form that spells that float32 exactly, a comparison
  the generator knows the outcome of, and the truncation to int folded into
  the checksum. Fifteen of the twenty-four programs the on-board sample takes
  carry one; the target's software float agrees with Go on every one.

- **The fuzzer calls a function of `int64` parameters with a constant after an
  expression argument.** `fn((z * 3), 7)`, both words of its result folded into
  the checksum, for nearly every 64-bit variable a program draws -- the shape
  whose constant the target passed as one word. With the workaround for that
  taken out, the on-board sample fails on it; the generator's coverage test
  holds the construct, and its patterns now read the formatter's spacing, which
  is what `ogo smith` writes.

- **The fuzzer generates the two shapes that were miscompiled today.** A 64-bit
  negation beside an addition, `(-z - 5)`, and a function whose whole return
  operand is a widening conversion, `func f(p int) int64 { return int64(p) }`,
  whose calls initialize `int64` variables that every other sized construct then
  works on. Both are pinned by the generator-coverage test, so they keep
  appearing; on the board, the oracle checks them against the VM every run --
  and does catch the faults: with the return workaround removed, four of the two
  dozen sample programs fail their checksum on a P2-EDGE, and with the negation
  spelling removed, two. The second needed the fold to take the HIGH half of
  the folded expression as well as its low word, `int((-z - 3)>>32)`: the
  negation fault corrupts only the high word, which `int(...)` drops.

## v0.34.0

### Language

- **A `math` package.** The elementary functions on the terms `strings` is on: each
  means exactly what Go's of the same name means, checked by running the same
  program under Go and on a P2-EDGE. `Abs`, `Ceil`, `Floor`, `Trunc`, `Round`,
  `Sqrt`, `Pow`, `Exp`, `Log`, `Log2`, `Log10`, `Sin`, `Cos`, `Tan`, `Asin`, `Acos`,
  `Atan`, `Atan2`, `Mod`, `Copysign`, and Go's mathematical constants -- `Pi`, `E`,
  `Phi`, `Sqrt2`, `SqrtE`, `SqrtPi`, `SqrtPhi`, `Ln2`, `Log2E`, `Ln10`, `Log10E`.
  Import it as Go does, `import "math"`.

  A call costs the C library's call and nothing more: the function is substituted
  where it is written rather than wrapped. Taking one as a VALUE, `f := math.Sqrt`,
  works too -- a definition is emitted for it, since a substituted call leaves
  nothing for a function pointer to point at.

  Two are written in OctoGo over the others rather than mapped, because the target's
  own are unusable. `Round` because its `round()` is a compiler builtin yielding an
  INTEGER, so `Round(1e30)` would have come back 2147483647; `Trunc` because the
  target has no `trunc()` at all.

  A `float64` is 32 bits on this target, so a result carries about seven significant
  digits rather than sixteen. That is a property of `float64` here and not of this
  package, but it is what a program comparing a result against a literal has to
  allow for. What is missing is what needs more than a call: `Inf`, `NaN`, `IsNaN`,
  `IsInf`, `Signbit`, which read a bit pattern rather than computing a value, and the
  `MaxFloat` constants, which name values a 32-bit float cannot hold.

- **An unimplemented built-in is named wherever it is written.** `complex`,
  `delete`, `imag`, `real` and `recover` were refused only where a call reached the
  emitter -- as a statement. As a VALUE the call was typed first, so
  `r := recover()` came back `cannot infer a type for the declaration of "r"`,
  naming a missing inference where the program named a missing built-in; a receiving
  `var r any = recover()` was told an interface holds a pointer. That matters most
  for `recover`, since `if r := recover(); r != nil` inside a deferred literal is how
  Go's whole recovery idiom is written. The refusal is the checker's now, so every
  position gets `the recover builtin is not supported yet` at the call.

  `close` is off that list: it shipped in v0.33.0, and the spec had gone on saying it
  was refused.

- **A `switch` case may name another package's variable or function.**
  `case strings.HasPrefix(s, "get"):` -- ordinary Go, and the shape a command
  dispatcher is written in -- was refused with `undefined: strings`, naming an import
  written two lines up. A case expression is folded like a constant expression, and
  the folder resolves names on the body's scope chain, which the FILE scope holding
  the imports is not on. A qualified CONSTANT was folded by a path of its own, so
  only that one spelling worked.

  The same root cause gave three more wrong messages, all now what Go says:
  `const K = lib.Cur` is `lib.Cur is not a constant` rather than `undefined: lib`;
  `var a [lib.Cur]int` is `non-constant array bound`; and a qualifier standing alone,
  `x := lib` or `case lib:`, is `use of package lib not in selector`.

- **`error` is a predeclared type.** Go's `interface{ Error() string }` under the
  name the universe holds it by, so `func read() (int, error)` compiles, `err != nil`
  asks whether the interface carries a table, `err.Error()` calls through it, and a
  type switch or assertion reads the concrete type back out. It is ONE type across
  every package, belonging to none of them, so a package returns an error another
  package checks. An interface may EMBED it -- `interface { error; Retryable() bool }`
  -- which had no AST to read, the universe being no file.

  Every rule an interface obeys here it obeys: a POINTER goes in, never a value. With
  no heap there is no `errors.New` to make one with, so a package exports a variable
  of its own error type and hands out its address, and a caller recognises it by
  identity: `err == &dev.ErrTimeout`. That is the sentinel comparison the entry below
  makes work, and the two ship together for that reason.

  There is still no `errors` package -- no `New`, `Errorf`, `Is` or `As`.

- **An interface compares with a concrete value.** `s == &q` is how a SENTINEL is
  recognised -- the whole reason an exported error variable exists -- and it did not
  work: the concrete operand was compared as it stood, an interface's two words
  against one pointer. The target's C compiler only WARNED about that, so `ogo build`
  wrote a binary; the host compiler refuses it outright, which is why no test could
  hold the shape. Go converts the concrete side to the interface and compares the
  pair, and so does this now -- the table for that (type, interface) pair beside the
  pointer, the same identity a type assertion tests. Both operand orders, `!=`
  included, and through a field or an element.

  A concrete operand that does NOT implement the interface is a program Go rejects,
  and it is refused here now, in the words an assignment of the same value gets:
  `cannot use &t (variable of type *tri) as Shape value in comparison: tri does not
  implement Shape (missing method Area)`. A scalar one is `mismatched types Shape
  and int`. Both used to reach the C backend.

- **A written-out dereference applies to the whole target, not to its head.**
  `*h.p = v` is `*(h.p) = v` and `*a[i] = v` is `*(a[i]) = v`, C's precedence and
  Go's alike, and every assignment target that reached its pointer through a chain
  read the `*` as the HEAD's instead. A field target emitted `(*h) = v`, which is not
  C at all and the C compiler said so about C the program never wrote; an INDEXED one
  dropped the star and emitted `a[i] = v`, valid C that stores into the pointer
  rather than through it. The compound forms went the same way, `*h.p += 1` and
  `*h.p++` included. `**h.pp = v` was the shape that worked, and only by accident:
  the line that replaced the target with the head is the single-star nil check.

  All of them work now -- a field, an element, two selectors deep, an element of a
  slice field, a struct pointee -- and take the nil check the plain `*p = v` takes. A
  pointer to an ARRAY reached through a chain is refused instead, at the dereference
  and saying so, which is what its read side (`(*h.pa)[1]`) already did.

  The value is checked against the POINTEE's type now as well: `*h.p = true` for a
  `p *int` is `cannot use true of type bool as type int in assignment`, where before
  the mismatch was left to the C compiler. Only the field form asks -- an element's
  (`*a[i] = v`) is still unchecked.

- **A `select` knows a channel is closed.** A closed channel is always ready, and
  the poll's non-blocking receive did not say so: a `select` with no default polled
  it for ever, and one WITH a default took the default -- a silent wrong answer,
  where Go takes the receive and its zero value. The blocking receive, the comma-ok
  receive and `for range` all learned this when `close` shipped in v0.33.0; the
  select's own half was the one that did not, which is why the `done` channel that
  a select waits on had to be written as a send rather than a close.

  A send CLAUSE on a closed channel panics now, `panic: send on closed channel`, as
  the blocking send does. Go panics there whether or not another clause is ready, so
  the offer asks on the way in rather than only when the clause would be chosen;
  before, it offered a value nothing could take and polled until some other clause
  fired, or for ever.

- **A channel is an EXPRESSION, and it is evaluated once.** Where a channel is
  written -- a send, a receive, a bare receive statement, a `select` clause -- the
  operand may now be any expression of channel type: a call's result, a method's, a
  parenthesised operand, or a dereferenced pointer to a channel, beside the variable,
  field, element and package-exported spellings that already worked. With no heap
  that is the ORDINARY shape rather than an exotic one: `make` allocates and is
  refused, so a channel is declared once and an accessor over the declaration --
  `func qof(i int) chan req { return q[i] }` -- is how a package hands one out.

  Every such operand is evaluated exactly once, where the statement stands, as Go
  evaluates it. That was already true of a receive and a send and was NOT true of a
  `select`: its poll re-rendered the clause's channel on every round, so
  `case <-qs[pick()]` called `pick` once per round rather than once, and polled
  whatever channel that round's answer named. Go evaluates a select's operands in
  source order upon entering it, and so does this now.

  Two spellings were worse than refused. `*p <- v` for a `p *chan int` emitted a call
  to `ogo_chan_send_`, a helper of no element type at all, so what the program got
  was the C compiler's complaint about C it never wrote -- a pointer to a channel and
  a channel share a C type-name prefix, and the prefix was the whole test. And a
  receive from a call inside a `print` was DROPPED, leaving "cannot print a value of
  type ogo_chan_int" about a channel the program did not print.

  A dereference reaching the pointer through a chain, `*h.p <- v`, is a send now too.
  Its receive already worked, which is the shape worth naming: a receive renders the
  operand whole while a send resolved its channel from the head alone, so the two
  directions disagreed about the same expression. The `*` binds looser than the
  selector, here as in Go, so it applies to the field and not to the struct.

  A send whose channel comes from a call is checked like any other now -- the value
  against the element type, a constant for fit, a named element for identity -- where
  before it was checked by nothing and the mismatch was left to the C compiler. A
  call that yields no channel is refused in Go's words at the operand,
  `invalid operation: cannot send to non-channel`, in both directions and whether it
  yields the wrong type, several values or none.

  One position does not take a call: a select's SEND clause. Its grammar admits
  selectors and indexes only, so `case ws[i].cmd <- v` is a clause and
  `case qof(i) <- v` is a syntax error.

- **`for v := range ch` receives until the channel is closed.** It is the loop that
  pairs with the `close` v0.33.0 shipped, and it was refused -- "cannot range over a
  channel" -- for a reason the comment beside it stated and which no longer held: a
  channel had no close. The single variable holds the ELEMENT, since a channel has
  no index to put in a first one, so a second is refused as it is for a range over an
  integer.

  An assigning clause, `for last = range ch`, writes its variable only on a receive
  that SUCCEEDED. The comma-ok receive yields the element's zero once the channel is
  closed -- which is right for `v, ok := <-ch`, where Go yields it too, and wrong for
  a loop, which would have left `last` holding 0 rather than the last value it saw.
  Verified on the board against the same program in Go, across all seven shapes: a
  scalar element, a struct element, `break` and `continue` inside the body, an
  element of a bank of channels, the assigning form, and `for range ch` with no
  variable at all.
### Fixed

- **The C backend is regenerated at upstream's tip, and five backend defects go
  with it.** `ogo` embeds flexprop's C compiler transpiled to Go, and that copy had
  been pinned to the v7.7.0 release since 2026-07-20; it is now spin2cpp
  `2bd01c4c`, upstream's master of 2026-08-29, inside that same release (the
  wrapper and the compiler are pinned separately, since a fix lands in spin2cpp
  weeks before a flexprop release carries it). Adopted because
  [flexprop#105](https://github.com/totalspectrum/flexprop/issues/105) was fixed
  there on 2026-08-20 and no release had carried it nine days later.

  Each of these was measured on a P2-EDGE with the old backend and the new, using
  the reproducers in `doc/`:

  - An unwritten local array element multiplied by a constant came out as garbage
    (flexprop#105, `doc/array-multiply-miscompile.c`): 647359469 before, 0 now.
  - A division by a constant near a never-taken call was wrong
    (`doc/const-divide-miscompile.c`): 2035542505 before, 0 now.
  - A compound assignment reading an array field through a call-returned pointer
    -- what a nil-checked `m.sum -= m.ring[i]` emits -- was wrong
    ([flexprop#106](https://github.com/totalspectrum/flexprop/issues/106),
    `doc/compound-call-index.c`). The emitter had worked around it; the backend
    now computes it correctly on its own, and the workaround stays.
  - The two optimizer defects `ogo build` has been turning passes off for since
    v0.14.0 (flexprop#103 and #104) are fixed, so **`-Ono-inline-small` and
    `-Ono-peephole` are no longer passed.** That is the change a program can feel:
    the pair cost up to 87% of a hot loop's time where a small function was called
    every iteration, and nothing where none was.

  Nothing else moved. Eighteen of the twenty-four reproducers compile to
  byte-identical binaries under both backends, so every other fault the compiler
  routes around is still there and still routed around; the whole test corpus,
  the on-board suite and a 400-seed fuzzer sweep on a P2-EDGE -- the sweep that
  found #105 -- pass with the flags gone. One change is carried in
  knowingly: a unary plus on a float, which v7.7.0 refused, is a warning upstream
  now and miscompiles
  ([flexprop#107](https://github.com/totalspectrum/flexprop/issues/107)); the
  emitter never writes one.

  The backends of all five platforms `ogo` builds on -- linux/amd64, linux/arm64,
  windows/amd64, darwin/arm64, darwin/amd64 -- were regenerated from the same
  commit with the same ccgo, and the same program built on each of them is the
  same binary, byte for byte.

- **The most negative 64-bit value was wrong with the inliner on.** A `uint64`
  holding its top bit, `1 << 63`, printed 9223372041149743104 -- one too many in
  the high word -- the first time the suite ran without `-Ono-inline-small`. The
  emitter spelled the value as `(-9223372036854775807LL - 1)`, which C has to,
  there being no literal for it, and the target's compiler mis-folds that one
  spelling with its inliner on while getting `(-1 - 9223372036854775807LL)` right
  in every position (`doc/int64-min-spelling.c` has the measurements, under the
  old backend and the new). That is the spelling now, and a 64-bit variable
  initialized from a constant takes the one literal of its own width and sign
  besides, `9223372036854775808ULL`, rather than any expression. The flag had hidden
  this since v0.14.0; the run case that found it now also pins `-1 << 63` in a
  local, beside a variable, through a call and compared.
### Behaviour changes

- **A function at the edge of cog RAM may no longer fit, and the fix is the one it
  always was.** One function's locals live in the 480 longs of cog RAM, and with
  the backend's small-function inliner on again (above), an inlined call's
  arguments and locals join the caller's frame. The multi-package test program's
  `main` -- some three hundred lines calling everything -- needed 100 registers
  before and 127 after, which took the whole cog area from 454 longs to 481, one
  past the limit: `fit 480 failed: pc is 481`. Splitting it was the whole fix,
  and is what the README says to do. A program with a very large function that
  built before may meet the same message; one that meets it has a function to
  split. Nothing else in the corpus moved.

## v0.33.0

### Behaviour changes

- **`go` and `defer` take a CALL, and two shapes end in one without being one.**
  `defer int(x)` and `defer Q(x)` compiled and did nothing at all -- a conversion
  computes a value and throws it away, which is never what a defer meant -- while
  `go int(x)` reached the emitter, which said "only `go f(args)` on a package
  function or a variable holding one is supported yet", describing a missing feature
  rather than the mistake. Both are `requires function call, not conversion int(x)`
  now, in Go's words and at the operand. The built-ins whose whole purpose is the
  value they return -- `append`, `cap`, `len`, `make` -- are `defer discards result
  of len(xs)`, likewise Go's. `copy`, `println` and `panic` return nothing anyone
  wants at a defer and stay valid, as in Go.

- **A label's scope is the whole function, and an unused one is an error.** Two
  SIBLING labels of one name compiled: the duplicate check asked the stack of
  ENCLOSING labels, which a sibling has already been popped from, so it saw only the
  nested case. And nothing reported a label no break or continue names -- which Go
  makes an error, and which is worth having: a label is written to be jumped to, so
  one nothing reaches is either a typo in the break that meant to name it or a
  leftover of a loop since restructured, and both read as working code. A function
  LITERAL is a function of its own here, its labels neither colliding with the
  enclosing function's nor satisfying them.

- **A method's receiver type is checked.** Nothing asked what a method was declared
  ON, so `func (n int) g() int` compiled -- a method on a predeclared type, emitted
  as a function no selector could ever reach -- and so did `func (p P) g() int` for
  a `type P *T`, a receiver Go has no method set for at all: a pointer type's method
  set is empty, so nothing declared with one could implement anything. An INTERFACE
  receiver went the same way. The rule is Go's and so are its words: `invalid
  receiver type P (pointer or interface type)`, `cannot define new methods on
  non-local type int`, and the same for another package's, `geo.Pt`.

- **A struct's embedded field is checked where it is written.** Four different
  mistakes shared one emitter message with no position -- "an embedded field must be
  a struct type of this package, and an untyped field is not a field" -- and another
  package's UNEXPORTED struct did not even get that: `lib.leaf` was quietly
  embedded, the emitter keying structs by their C symbol and a C symbol carrying no
  case rule. They are `undefined: Nope`, `undefined: lib.leaf` and `cannot embed
  lib.Count: only a struct type may be embedded here` now, at the name. That last
  one also covers embedding an INTERFACE, which used to be accepted at the
  declaration and refused at the use, as "type M has no method Read".

- **An address may not be taken of a constant or a function.** `&K` and `&f`
  compiled, and `&pkg.K` did too; `&7` reached the C compiler, which called it
  "Cannot take address of e". A constant has no storage and a function's name is
  not a variable, so neither has an address -- Go says exactly that, and so does
  this now. A variable, a field, an element and a composite literal are unchanged.

- **A local that shadows an import is the local.** `lib := 1; lib.Take(2)`
  compiled and CALLED THE IMPORT: the emitter resolves a qualified name against
  the package, and nothing had asked whether the name was a variable here. It ran
  a program that says something else. A selection on such a variable is refused
  now, in Go's words.

- **An embedded name that is not an interface, or is nothing, is refused where it
  is written.** Both reached the emitter, which says so with no position and only
  for a program that gets that far -- and another package's UNEXPORTED interface
  reached it and was quietly embedded, the emitter keying interfaces by their C
  symbol and a C symbol carrying no case rule. The three are `undefined: Nope`,
  `undefined: lib.reader` and `cannot embed lib.S in an interface: it is not an
  interface type`, at the name.

### Language

- **`close(ch)` and the comma-ok receive.** A producer had no way to say it was
  finished. The only end-of-stream was a sentinel value the consumer had to agree
  on, and a consumer that waited for one value more than the producer sent simply
  hung -- with nothing in the program saying what it was waiting for. `close` was
  "the close builtin is not supported yet" and `v, ok := <-ch` was "multiple
  assignment requires a single function call on the right-hand side", a true
  statement about a shape Go does not require a call for.

  ```go
  for {
  	v, more := <-ch
  	if !more {
  		break
  	}
  	// ...
  }
  ```

  The cell carries a closed flag, set once under its lock. Every receive then yields
  the element's zero value at once instead of waiting, and a value already in the
  cell is taken even after the close, so nothing sent before it is lost. Sending on
  a closed channel and closing a closed channel both panic, as in Go. Verified on
  the board against the same programs in Go, for a scalar element, a struct element,
  the declaration and the assignment forms, and a channel closed before anything was
  sent.

- **A struct may hold an array of channels.** `type bank struct { q [4]chan req
  ... }` was "a channel field that is an array is not supported yet", which is how a
  bank of channels is packaged once it has a name or an output channel to carry
  alongside it. Each element owns a cell, as an array variable's elements now do,
  and `b.q[i] <- v` sends to it.

  The send needed the checker to tell WHERE an index sits. One flag said only that
  the target had one somewhere, and the send read it as an index on the HEAD --
  `ws[i].cmd <- v`, where what the field is does not depend on which element. An
  index AFTER the last selector is the field's own, and the field is then the array
  while the channel is its element. The two are told apart now.

- **An array of channels is a bank of channels.** `var q [7]chan req` -- one
  request channel per worker cog, indexed by worker number -- allocated NOTHING: the
  array was emitted as what it is in C, an array of pointers, and every element
  stayed null. The checker accepted `<-q[0]` through one path and refused `q[0] <-
  v` through another, so the half that compiled read rubbish off address zero. A
  local one did the same without even a refusal to warn about it.

  Each element owns a cell now, on the rule a channel variable and a struct's
  channel field already obey: the DECLARATION owns the cell. Sending, receiving,
  binding an element to a name and handing one to a cog all work, at package scope
  and in a function. Seven worker cogs driven through one -- the whole machine, one
  cog left for main -- match the same program in Go on the board.

- **A struct may embed another package's struct**, written qualified:

  ```go
  type Mid struct {
  	lib.Leaf
  	M int
  }
  ```

  The grammar already admitted it and nothing else did. The field list read the two
  identifiers as two NAMES, so the struct had two fields nothing could refer to --
  `Mid{a, b}` was "2 values but 3 fields" -- and no embedding at all: `V.Read()` was
  "type Mid has no method Read" and `V.L` "has no field L". The field is named after
  the type UNQUALIFIED, as in Go, so what is embedded is reached as `V.Leaf`, and
  every promotion the language has follows through it: a field, a value-receiver
  method, a pointer-receiver one, a method VALUE, two levels with the deeper one
  crossing the boundary from inside the other package, and an interface of that
  package satisfied by a method promoted from its own type. Verified on the board
  against the same program in Go, in eleven positions.

  The three walks behind promotion -- the field set, the selector-depth count that
  reports an ambiguous one, and the method-set search -- now carry the SCOPE a name
  resolves in rather than assuming the asking one. What an imported type embeds is a
  name of its own package, which this one need not have and may have differently.

- **A method value may be taken of another package's variable**, and of a PROMOTED
  method:

  ```go
  p := lib.Kit.Inc   // lib.Kit is that package's own variable
  s := lib.Deck.Step // Step is declared on a type lib.Deck embeds
  ```

  Both were "type lib.Counter has no field Bump" -- the walk asked the variable's
  type for a FIELD and never for a method, so the one receiver a method value can
  bind, a package-level variable, was unreachable across a package boundary. The
  promoted half was missing at home too: `V.Base2` for an embedded Base was a
  missing field in its own package.

  What is refused is unchanged and now says so where it is written rather than in
  the emitter: a value-receiver method (`cannot take lib.V.Get as a value: a method
  value copies its receiver`, naming the expression the program wrote rather than a
  type nobody can go and look at) and an unexported one.

- **A promoted method may be called on another package's variable.**
  `lib.Deck.Twice()` for a `Twice` declared on a type `lib.Deck` embeds was
  "unsupported call in expression". A qualified head has one path into the chain
  renderer and that path took any Selector-then-CallSuffix for a method the type
  itself declares, so a promoted one ended the chain. Reading a promoted FIELD the
  same way, `lib.Deck.N`, already worked, which is what made the gap look like a
  missing feature of calls rather than of promotion.

- **An interface may embed another package's interface**, written qualified:

  ```go
  type ReadCloser interface {
  	io.Reader
  	Close() int
  }
  ```

  The grammar admitted a bare name only, so the one thing embedding is for across a
  package boundary -- naming an interface someone else declared -- did not parse.
  MethodSpec takes the qualified form now, which egg accepts as LL(1): the token
  after the identifier tells the three cases apart. The name must be an EXPORTED
  interface of an imported package, as every other qualified name must be.

  A value of the embedding interface passed where the EMBEDDED one is wanted is
  re-tabled rather than handed over as it stands: the two lay their slots out
  differently as soon as the embedding one declares a method of its own first.

### Added

- **The fuzzer generates goroutines and channels.** A `go` statement starts a
  real core on this target, and nothing in the generated corpus had ever exercised
  the lowering behind it -- claiming a cog, marshalling the arguments into its
  slot, the rendezvous itself -- though every one of those has had a bug. They are
  generated now: a worker sends what it computes from the argument it was started
  with, main takes each value and folds it into the checksum. A channel is a
  synchronous rendezvous, so the values arrive in the order they were sent
  whatever the two cores do, which is what lets the oracle predict them at all. At
  most two workers per program, each started once at the top level of main: a cog
  is a physical core, and a spawn inside a loop asks for one per iteration.

- **The fuzzer generates calls through a function value.** A value is a C
  function pointer, and one of a function returning SEVERAL results points at a
  wrapper that writes them through a parameter -- a different lowering from the
  call by name, and the newest one in the compiler. Both forms are generated now,
  bound with a written type and called with generated arguments, so every seed
  exercises them. 300 programs on the board and 20,000 on the host agree with the
  oracle.

- **The fuzzer generates 64-bit arithmetic.** `ogo smith` exercised int8 through
  uint32 and stopped there, so int64 and uint64 -- where this compiler and the C
  backend have both been wrong most often -- were tested only by hand-written
  cases. They are generated now, with the values drawn full-width and the
  checksum taking BOTH halves of the result (`int(z)` is a 32-bit truncation on
  this target, so a value wrong only in its top half would have agreed with the
  oracle). It found two miscompiles in its first run on hardware, both fixed
  below.

### Fixed

- **A channel bound to a name could be received from but not sent to.** `ch := q;
  ch <- 1` was "invalid operation: cannot send to non-channel" of a channel, while
  `<-ch`, `f(ch)` and `go f(ch)` all worked on the same variable. The receive
  resolves channel-ness by walking the expression; the SEND asks the declaration,
  which recorded nothing about channels for a variable with no written type. So the
  direction the program happened to write decided whether the compiler knew what it
  had. `var ch chan T = q` worked throughout, which is what made this look like a
  quirk of `:=` rather than the missing half of an inference. The element's NAME is
  carried too, so a channel of a named type is still checked for identity through
  the binding.

- **A print wrote part of its line before it had evaluated the rest of it.**
  `println`, `print` and `printf` lower to ONE printf per argument whenever the
  arguments are not all plain scalars, and that lowering has an order in it:
  argument i was WRITTEN before argument i+1 was EVALUATED. Go evaluates every
  argument first and prints afterwards, so anything an argument printed for itself
  came out INSIDE the line -- `println("A", f(1))` for an f that prints gave
  `A  side 1` and then `2`, where Go gives `  side 1` and then `A 2`.

  On hardware the same shape reads as a HANG. `println("sum", <-ch)` wrote `sum`
  and then blocked on the receive, mid-line, with another cog's output interleaving
  into it character by character -- which is how this was found: a three-cog
  rheometer loop printed `wsourmk er starts`. Every argument is bound to a
  temporary ahead of the statement now, in source order, so nothing the print emits
  can change state. A print of plain values is unchanged, and so is one with a
  single argument -- there is nothing written before it.

- **A deferred `copy` or `clear` said something untrue.** `defer copy(xs, ys)` was
  "copy's arguments must both be slices" of two slices, and `defer clear(xs)` was
  "clear is only supported on a slice yet" of a slice. The arguments HAD been
  captured into temporaries at the defer statement, as Go evaluates them; what had
  not was the type -- the replay is emitted after the block scope the expressions
  were written in has been left, so inferCType answered nothing there and each
  builtin reported what it concluded from the silence. A false statement about the
  program reads as a bug in the program. Both read the captured temporary now, the
  way a deferred `print` already did, and the capture is verified on the board: a
  deferred copy uses the slice header its argument held at the defer, not at the
  return.

- **The address of an imported package variable could not be an interface value.**
  `lib.Use(&lib.V)` reached the C compiler as a raw pointer where the two words
  belong -- "expected _struct__lib_I but got pointer to _struct__lib_T" -- and
  `var i lib.I = &lib.V` was refused with advice to write the address of a
  variable, of a program that had written exactly that: the root of such an
  address is the package QUALIFIER, which is not a variable, so the recogniser
  answered no. A package variable outlives every frame, which makes it the safest
  thing an interface can be given. The mirror case is now the checker's too:
  passing `lib.V` itself, where its methods are on the pointer, is refused in one
  sentence instead of reaching the C compiler.

- **`ogo fmt` printed nothing for a file that needed no change.** With no flags
  the formatted source goes to standard output, as gofmt does and as the
  command's own help says -- but only a CHANGED file was printed, so
  `ogo fmt x.ogo > y.ogo` wrote an empty y.ogo whenever x was already formatted.
  `-l` and `-w` are unchanged: they have nothing to list or rewrite there.

- **`- -v` decremented v, and `ogo fmt` turned it into a program that would not
  build.** Two unary signs in a row were written out as they stand, in both
  places: the emitter sent `- -v` to the C compiler as `--v` -- a pre-decrement,
  which changed the variable and yielded one less than Go's double negation, with
  `+ +w` incrementing w the same way -- and the formatter rewrote the source
  itself as `--v`, which this language has no prefix decrement to parse. A sign
  whose operand begins with the same sign now takes parentheses when emitted and
  keeps its space when formatted.

- **`ogo fmt` spaced a unary sign off the operator before it.** `v%-1`, `v*-2`,
  `f(a&^-5)`, `a[v*-1+7]` came back as `v% -1` and so on, which gofmt does not
  write: where gofmt has bound the operator to what precedes it, it binds the sign
  too. Both sides of a `-` before a `-` stay spaced, as gofmt writes them.

- **`x % 1` gave x instead of zero.** A remainder is smaller than its divisor, so
  a division by one leaves nothing over -- and the target's C compiler answered
  the dividend, for every integer type up to 32 bits, signed and unsigned
  (`doc/modulo-by-one-returns-the-dividend.c`; the 64-bit case goes through a
  runtime call and was right). `x % -1` the same. The operation is written as the
  multiplication by zero it is, which is the same value, evaluates its operand
  exactly once as Go does, and leaves nothing for a compiler to fold wrongly;
  `x %= 1` becomes `x *= 0` for the same reason. Found by the oracle fuzzer, on
  the board.

- **`x &^= K` for a wide constant left x unchanged.** The target's C compiler
  computes `~` wrong in the HIGH word of a 64-bit value -- for a constant and for
  a variable alike, `doc/complement64-high-word.c` has the measurements -- and
  that was the one complement the emitter still spelled with `~`; every other
  took the long form already. The complement of a constant is a constant, so it
  is folded now and no operator is emitted at all. A compound assignment also
  tells its operand what type it is being complemented in, which an untyped
  constant could not say for itself.

## v0.32.0

### Behaviour changes

- **Four things another package could do that Go forbids.** An acceptance-parity
  probe across a package boundary -- programs Go REJECTS, run through this
  compiler -- found that it accepted all four: reading another package's
  UNEXPORTED field (`lib.V.hidden`) and calling its unexported method, assigning
  to another package's constant (`lib.K = 2`), and using a value of an imported
  DEFINED type where its underlying type is wanted (`var x int = lib.V` for a
  `V lib.T`). The first two are encapsulation: private state was readable and
  private behaviour callable, silently. Each is refused now, and the checker
  gained what it was missing to see them -- a qualified read has a Kind and a type
  NAME now, where before it had neither, so every check keyed on one was skipped
  for it.

- **A constant shift count must be a non-negative integer.** `x << -1` compiled
  and panicked when the program ran -- on a board, where a panic is a halted
  cog -- while Go refuses to build it at all: a count is converted to an unsigned
  integer type, so -1 does not fit and 1.5 is not one. It is refused where it
  stands now, in Go's own words, for `<<`, `>>` and `<<=`/`>>=` alike. A count
  that is NOT constant is unchanged: it is checked at run time, where a negative
  one panics, as it does in Go.

- **A package with no test files is compiled anyway.** `ogo test` reported
  "ok ... [no test files]" of a package it never compiled, so `ogo test ./...`
  over a tree could report every package green while the program did not build --
  and a package with no tests yet is exactly where that hides. Such a package is
  checked now and its errors reported; a package that does not build fails the run.
  The C stage is still left to a build, which is what compiles it for real.

- **A test function with the wrong signature is refused, and `Testfoo` is not a
  test.** `func TestNoArg()` in a `_test.ogo` was quietly never a test -- `ogo test`
  built the package and ran everything else -- where `go test` stops with vet's
  `wrong signature for TestNoArg, must be: func TestNoArg(t *testing.T)`. It says
  the same now, positioned at the name, for a missing, extra, wrongly typed or
  by-value parameter and for a result. A function named `Testfoo` -- "Test" followed
  by a lowercase letter -- was run as a test where Go would not run it, and is not
  one now; `Test` alone is, as in Go. Found by trying the runner's edges: a package
  with no tests, a type error in a test file, two test files, and a test of the
  `main` package all behaved.

- **A constant operand a typed operand's type cannot hold is refused, and so is an
  integer division by a constant zero.** `x + 4294967296`, `x & 0x1FFFFFFFF`,
  `x == (1 << 32)` and `x + 1.5` for an int32 `x` all compiled; Go refuses each, and
  now so does this compiler, in Go's words: `constant 4294967296 overflows int32`,
  `constant 1.5 truncated to int32`. `x / 0`, `x % (1 - 1)` and `x / Zero` compiled
  too, and panicked at run time; they are `invalid operation: division by zero` where
  they are written. A binary operand was the one position a constant met a type in
  without the representability rule being asked -- a declaration, an assignment, an
  argument, a return, a send and a conversion all asked it. A float divided by a
  constant zero is still an infinity, as in Go.

### Language

- **A compound assignment can be a `for` statement's post statement.** `for i :=
  0; i < n; i += 2 {` did not parse -- "expected '{'" at the `+=` -- the grammar's
  ForPost admitting `=`, `:=`, `++` and `--` and nothing else, so stepping by two
  was written as `i = i + 2`. Every compound operator is admitted now, `i /= 2`,
  `i <<= 1` and `i &^= 4` included, and lowered exactly as the statement form is,
  guards included. The grammar in `specs.go` says so.

### Added

- **A method with several results may be used as a value.** `m := g.Next` for a
  `Next() (int32, bool)` was "a method with more than one result cannot be used as
  a value yet", and the declaration could not even be typed. It takes the same
  void wrapper a plain function value of several results takes, with the receiver
  bound into it, so it is still one word: held in a package variable, a struct
  field or a local, passed as an argument, and taken again on another cog.

- **An interface method may have several results.** `Next() (int32, bool)` was
  "an interface method with more than one result is not supported yet" -- the one
  shape a reader, a scanner or a queue is written in. The values travel in the
  struct a direct call to such a method already returns; the vtable slot writes it
  through a trailing pointer rather than returning it, since a struct with padding
  comes back wrong from a call through a function pointer on a spawned cog and
  takes the program down with it (`doc/struct-return-through-pointer-on-cog.c`).
  A multi-result method reached through a longer chain is refused for now, and so
  is a multi-result FUNCTION VALUE on a cog, which is the same backend fault by
  another road.

- **`ogo test ./...` tests every package under a root.** A program of several
  packages had to be tested a directory at a time; a pattern ending in `...` now
  walks the tree and tests each package it finds, in path order, one board run
  each. A package that fails to build is reported and the rest still run, as
  under `go test`, and the run fails as a whole if any package did. A pattern
  matching no package is an error rather than a silent success -- a run that
  tested nothing must not read like one that passed.

### Fixed

- **Calling what a call returned was refused for its results.** `a := pick()(3)`
  was "cannot infer a type for the declaration of a", and `b, ok := pick2()(5)`
  was "assignment mismatch: 2 variables but pick2 returns 1 value" -- of a second
  call that returns exactly two. Both sides read the FIRST callee's results, where
  the values are the second call's: the function type the first call yields is
  what declares them. The forms that ask nothing -- `println(pick()(3))`, `var a
  int = pick()(4)`, an argument -- always worked, which is what made the gap look
  like a type error rather than a missing shape.

- **A function value with several results was miscompiled on a goroutine, and
  drew a backend diagnostic everywhere.** `fn := two; a, b := fn(3)` for a `two`
  returning `(int32, bool)`: every assignment of such a function to a value drew
  "expected function of 1 args returning ... but got ... unknown type" from the C
  backend -- which cannot match a struct-returning function against a function
  pointer, whatever the struct is called -- and calling one on a spawned cog took
  the whole program down, the fault documented in
  `doc/struct-return-through-pointer-on-cog.c`. Such a value now points at a void
  wrapper that writes the results through an out parameter and calls the function
  directly, so no struct is returned through a pointer. Held in a package
  variable, a struct field, a local, an argument or another function's result, and
  called on either cog.

- **`ogo fmt` wrote an interface method's result list tight.** `Next() (int32,
  bool)` came back as `Next()(int32, bool)`: a method spec is a signature written
  without the word `func`, and the rule that spaces a parameter list from a result
  list keyed on the `func` form alone, so every interface method with several
  results was reformatted into something gofmt does not write.

- **`%T` of a type from another package printed the compiler's symbol.**
  `printf("%T", t)` for a `lib.Temp` printed `lib_Temp`, the mangled C name, where
  Go prints `lib.Temp` -- and every diagnostic that names a type said the same.
  Each type records what a program calls it, so the spelling comes from the
  declaration rather than from guessing at the symbol.

- **A type of another package lost half its identity at the boundary.** Four
  ways: a method PROMOTED from an embedded field was "type lib.Box has no method
  Sum" and a promoted field "has no field X", so embedding worked inside a
  package and vanished outside it; passing `&s` to an imported function whose
  parameter is that package's interface was "cannot use &s (an address) as Shape
  value", of the one spelling an interface takes here, because the parameter's
  type was resolved in the CALLER's scope and so was not recognised as an
  interface at all; and `p := &s` dropped the qualifier from p's type, so `p` was
  "variable of type Sq" and passing it where its interface was wanted reported
  that Sq implements nothing -- of a type whose method is in the package it came
  from. The messages name the qualified type now, and the promotion walk runs in
  the owning package's scope.

- **Printing an imported package's array printed its address.** `println(lib.
  Names)` and `printf("%v", lib.Names)` reached the %d default and printed a
  number where Go prints `[aa bb]` -- the branch that views a bare array as a
  full-length slice asked for a sole identifier, and a qualified name is not one.
  A silent wrong answer, not a refusal.

- **A method's receiver and a function value named an unmangled symbol outside
  `main`.** Two more of the same kind as the package-variable fix below, found by
  re-running the sweep with the code in an imported package: `G.Sum()` on a
  package struct variable emitted `lib_P_Sum(G)` where the variable is `lib_G`,
  and `f := Double` emitted the bare `Double` where a CALL of it beside was
  correctly `lib_Double`. Both named a symbol that does not exist, so a package
  could not call a method on its own variable, nor take its own function as a
  value -- unless it was `main`, whose prefix is empty.

- **A refusal named the compiler's symbol for an imported variable.** A store
  the escape rule refuses reported "in package variable `geo_Sl`" of a program
  that says `geo.Sl` -- the name reaches those checks already mangled -- and so
  did the two chain refusals that name their base. They spell it as it was
  written now. The rule itself was right across the boundary: a package variable
  outlives every frame, whichever package declares it, and a test pins both.

- **An imported package's array or slice variable could not be used at all.**
  `geo.Table[1]` was "geo is not a value with fields or elements",
  `len(geo.Table)` was "len is only supported for strings, arrays and slices
  yet", `geo.Ints[0] = 5` was "only simple and field assignment targets are
  supported yet", `for i, v := range geo.Ints` was "ranging an integer yields
  only the index", `copy(dst, geo.Ints[:])` was "copy's arguments must both be
  slices", `p := &geo.Ints` could not be typed, and `xs := geo.Ints[:2]` could
  not either -- every shape, refused with a different sentence, because each one
  resolves the head of a chain as a NAME and a package qualifier is not one. The
  qualifier is folded into the member's C name where the chain is split, so all
  of them are the shapes the emitter already writes for a global of its own
  package. A lookup table declared in one package and read from another is the
  reason this matters, and it did not work.

- **A package could not use its own array, slice or string variable -- unless it
  was `main`.** Every name of a package variable that a program reaches INTO --
  `Ints[0]`, `Ints[i] = v`, `range Ints`, `Ints[:]`, `&Ints`, `copy(dst, Sl)`,
  `Sl[1:3]`, `Tag[1]`, `println(Ints)` -- was emitted as the source name rather
  than the package-mangled one, so it named a symbol that does not exist and the
  build failed with `Unknown symbol 'Ints'` or `Ints is not an array`. In `main`
  the two spellings are the same text (its prefix is empty), which is why the
  whole suite, the fuzzer and every example missed it: they are all one package.
  A package-level array is the one variable kind that is in no registry the
  name-rendering path consulted -- an array has no C value type -- so an array
  was wrong in every position, and a slice or a string in the positions that
  reach through the header.

- **A method could not be called on an element of an imported package's array
  variable.** `geo.Table[1].Int()` was "geo is not a value with fields or
  elements": the chain renderer's import-qualifier head knew that package's
  constants, functions and plain variables, and an array is none of those. It
  enters the chain as this package's own arrays do now, and so does the rest of
  that family (below).

- **`7 / 2.0` was 3, and `2 * 3.5` printed as an integer's bits.** A binary
  operation over two untyped constants took the kind of its FIRST operand, where
  Go takes the wider of the two in the order int, rune, float: `x := 7 / 2.0` was
  refused as "constant 3.5 truncated to int", `const Z = 7 / 2.0` reached C as an
  integer division, and `printf("%v", 2*3.5)` computed a double and printed it
  through an int -- 1306764736. Checker and emitter now both take the wider kind,
  whichever side it stands on; a shift's count contributes nothing, as before.

- **A constant expression is evaluated exactly, as Go's are.** `0.1 + 0.2` is
  three tenths, so `0.1+0.2 == 0.3` is true in Go, and `1/3.0*3 == 1`; both were
  handed to C as written, computed in doubles, and false. The emitter folds a
  constant expression with `go/constant` and spells the result once, rounded to
  the level's type -- the longest constant prefix of each level, since Go folds
  `0.1 + 0.2 + x` as `0.3 + x` and `x + 0.1 + 0.2` not at all. A float constant
  is now inlined at each use, as a string or 64-bit constant is, and declares
  nothing, which is also what a static initializer needed of it: the target's C
  compiler takes neither a `static const` name nor a unary minus there.

- **A constant beside a `float32` operand is a `float32`.** `f == 0.3` for a
  float32 f compares two float32s in Go, and compared f's promotion with the
  double 0.3 in C: false where Go says true, and `g + 0.2 == 0.3` the same. Such
  a constant is spelled as a float32 literal, `0.3f`, in a float32 level and in a
  comparison against one.

- **An integral float constant serves where an integer is wanted.** `1 << Two`,
  `x[Two]`, `x[Two:]` and `make([]int, Two)` for a `const Two = 2.0` are all Go;
  the make was "needs a constant capacity", and the shift handed its helper the
  double 2.0, which the target's C compiler converts to the helper's `int64_t` by
  the bits -- `1 << Two` was 0 on the board and 4 on the host. Each such position
  now spells the integer the constant is. The array LENGTH position, `[Two]int`,
  is still refused ("invalid array bound"), and `len(make([]int, 3))` is still
  unsupported.

- **`+x` on a float could not be built for the target.** The C backend refuses a
  unary plus on a double -- "Bad number of parameters in call to _float_add:
  expected 2 found 1" (`doc/unary-plus-float.c`) -- so `(+Neg).Abs()` failed to
  build. The operator is the identity in Go and is now dropped for a float
  operand.

- **A method could not be called on a string constant, nor a chain hung off one,
  and a local bound to an imported string constant lost its type.** For a `type Cmd
  string` with methods and `const Start Cmd = "start"`, `Start.Len()` reached the C
  backend naming a symbol that does not exist -- a string constant is inlined at
  each use -- and `Start.Twice().Len()` was "unsupported call in expression"; the
  same through an import qualifier, `geo.Unit.Len()`; and `x := geo.Unit` typed x
  a plain string, so `x.Len()` found no method and `string(geo.Unit.Upper())` was
  refused as needing allocation, its operand having no type to be a string by.
  Every position that renders a name -- a method's receiver, a chain's head, a
  switch tag -- now asks for an inlined constant's literal first, for string and
  64-bit constants alike, and a chain from an imported package's constant or
  function is typed by rendering it. Found by the sweep of every position a string
  constant can stand in, the sequel to the same sweep for a 64-bit one.

- **`append(b, s...)` refused a string of a defined type.** `append(b, Start...)`
  for a `Start` of `type Cmd string` was "cannot append Cmd... to []uint8", where Go
  spreads any string type's bytes onto a `[]byte`; a defined slice type spreads
  its elements likewise now.

- **A method could not be called on an imported package's constant, or on the
  result of its function.** `geo.Huge.Twice()`, `geo.Huge.Int()` and
  `geo.Sum(a, b).Int()` were each "unsupported call in expression" -- the chain
  lowering knew a variable, a same-package function and a conversion at its head,
  and not an import qualifier -- while `x := geo.Huge; x.Int()` worked. A chain may
  now start from an imported package's constant, function or variable.

- **An integer converted to a float rounded a tie away from zero.** `float32(16777217)`
  was 16777218 on the board where IEEE 754 and Go round to even, 16777216; half of
  the integers between 2²⁴ and 2²⁵ are such ties, so a counter past sixteen million
  converted to a float was one unit off half the time. The C backend's conversion is
  at fault; its float arithmetic rounds correctly. The compiler now converts an
  integer of 32 bits or more itself, rounding in integer arithmetic to the width of
  the float being made -- 24 bits for a float32, and for a float64 the width the
  target's double actually has, read at run time, so the same code is right on a host
  with 64-bit doubles. A constant converting to a float32 is folded outright.

- **A package-level slice literal refused a constant element that was not a bare
  literal.** `var s = []int64{-5}`, `{1 << 40}`, `{int64(7)}`, `{K}` and `{-1.5}` were
  all "a package slice literal's elements must be constant" while `{4294967295}` was
  accepted: the element test knew a bare literal and nothing else. It asks the
  constant fold now, and a folded string counts too. A named constant standing in a
  static initializer is written as its value, since to the C backend the constant's
  own symbol is an object rather than a constant expression -- "Bad constant
  expression" for a bare `K` in the backing array, "Illegal operation on relocatable
  value" for `K << 2` -- and a signed float literal is written as one literal there,
  a unary minus being refused in any aggregate initializer.

- **`-9223372036854775808` written out did not build inside an array literal.** The
  magnitude of the most negative int64 fits no int64, so the constant did not fold
  and was written as a minus in front of a `ULL` literal, which the C backend refuses
  in any aggregate initializer. The pair folds now, and takes the bit-pattern spelling
  there like every other negative constant too wide for an int.

- **A store through a nil pointer, and any use of a nil pointer to an array, said
  nothing.** The nil check that a read through a pointer and a field access have
  carried since v0.27 missed the assignment `*p = v` -- on the board a silent write
  into hub address 0, the boot area -- and every dereference of a `*[N]T`: `p[i]`,
  `p[i] = v`, `range p` with a value, `p[lo:hi]`, `*p` copied out. All of them now
  panic `nil pointer dereference`; `len(p)` and the index-only `for i := range p`
  still do not, as in Go, which dereferences nothing there.

  The pointer to an array had been left out on purpose: the C backend drops a store
  made through the guard's *call* into an element of one, so the guard cost the
  write it guarded. Measured again, the drop takes a struct-valued element, and the
  same read of one fails to assemble, while a word goes through either way -- so
  such a pointer is now checked by a statement of its own ahead of the one that
  dereferences it, and the dereference stays as it was.

  Two spellings came along: `(*p)++` and `(*p) += v` were refused as unsupported
  targets, and `*pa = [4]int{1, 2, 3, 4}` through a pointer to an array emitted a C
  assignment to an array, which is not C.

- **A 64-bit constant expression computed garbage on the board.** `int64(5) + 1`
  printed 4294967296000006, `int64(1000) * 1000` printed 4294967302,
  `uint64(5) + 1` 4294967302, `Ticks(3) * 4` 4294967308 and `int64(-3) * int64(7)`
  51539607531, silently. The C backend mis-folds nearly every 64-bit constant
  expression inside a function body -- `(int64_t)(5) + 1`, `5LL + 1`,
  `4294967296LL - 1` -- at every optimisation level, while the same expression with
  a variable operand is right, a lone literal is right, and gcc is right about all
  of it; `doc/int64-constant-fold.c` is the reproducer, and spin2cpp master has the
  fault too. The compiler left such an expression as written whenever its value
  fit an int, on the premise that C folds it the same way. It now folds every
  64-bit constant expression itself and emits one literal, and a 64-bit named
  constant is inlined at each use rather than declared -- where it stands as a
  method's receiver too, `One.Div(x)`, and as a switch tag, `switch One {`, both of
  which the first cut of this left naming a symbol that no longer existed; a pointer
  method on a constant is refused in Go's words. The fold computes a `uint64`
  level as unsigned: its first cut divided and shifted the bits as signed, and
  `uint32(U >> 40)` for a `const U uint64 = 1 << 63` was 4286578688 where Go gives
  8388608. A comparison of two such constants is folded to its answer, and a bare
  literal compared with a 64-bit expression is written at that width, `0LL`: the C
  backend folds the first through a helper of its own and does not widen the
  literal for either, "Bad number of parameters in call to _int64_cmps".

- **A negative constant wider than an int compared as unsigned.** It was spelled
  as its bit pattern, `0xFFFFFFFF00000001ULL`, which makes any expression it stands
  in unsigned: `v > -4294967295` was false for an int64 `v` of 5, on the host and
  on the board alike. In an expression it is now spelled signed, `(-4294967295LL)`;
  the bit pattern stays inside aggregate initializers, where the backend refuses a
  unary minus and the element's type does the converting.

- **`-2147483648` was the negation of an unsigned.** Its magnitude does not fit an
  int, so it was written `2147483648U`, and negating an unsigned gives it back:
  `var a int64 = -2147483648` was 2147483648 on the host, and
  `int64(-2147483648) + 1` was garbage on the board. The most negative int is now
  spelled `(-2147483647 - 1)`.

- **A float converted to a 64-bit integer gave the float's bits, and to a 32-bit
  unsigned one was clamped at 2147483647.** `int64(v)` for a `v` of 3.0 was
  1077936128 -- 0x40400000, the IEEE encoding of 3.0 -- and `uint32(v)` for a `v` of
  3000000000.0 was 2147483647, on the board, silently. Every narrower conversion was
  right, which is why it survived: `int(v)` is what most programs write.

  The fault is the C backend's, at every optimisation level, and it is joined by
  two more of its faults that the fix had to route around: a cast to a 64-bit type
  as the operand of a `return` leaves the high word uninitialised whenever the value
  is narrower, and `return v < 0 ? -r : r` over an int64 returns garbage. All three
  are eleven lines of C each in `doc/float-to-int64.c`, and gcc compiles every one
  of them correctly. The conversions now go through helpers built on the 32-bit
  signed conversion, which that compiler gets right, a value past 2^31 being taken
  apart at 2^32 and converted in halves.

  Found by the same lock-in probe: the check that a converted result matched Go's
  did, on the host, and did not on the board.

- **A division by a constant that is not a bare literal was guarded at run time, and
  the guard could be the wrong width.** `x / (1 << 32)` on an int64 -- the way a
  CORDIC angle in turn/2^32 units is scaled to degrees -- panicked
  `integer divide by zero` in a checked build, which is the default: only a bare
  literal was recognised as constant, so the divisor went through the zero guard,
  and the guard's int truncated 2^32 to its low word. `x / (1 << 31)` divided by the
  int's most negative value instead, silently. `n % N` for a constant N paid for a
  check on every pass of a loop, correctly.

  The guard's width was also read from the divisor's own type *name*, so a
  `type U uint64` -- spelled `U`, not `uint64_t` -- took the 32-bit guard: `a / b`
  over two of them panicked for a `b` whose low word is zero and silently divided by
  that word for any other, and a `type F float64` had its divisor truncated to an
  integer, `5 / 2.5` computing 2.5. A divisor that folds to a constant is now not
  guarded whatever its spelling, and one that does not is guarded at the width of
  the type the division computes in, resolved past its definition.

  Found by writing a lock-in detector -- a CORDIC sine table, int64 accumulators, an
  integer square root -- and running it on the board; the host C compiler warns
  about the truncation, and the sweep that found it treats a warning as a failure.

## v0.31.1

### Documentation

- **The v0.31.0 section was labelled "Unreleased" in the tag that shipped it.** The
  heading is renamed before tagging, and this once it was not, so
  `git show v0.31.0:CHANGELOG.md` shows the release's own entries under a heading
  that says they have not shipped. The tag itself is left alone: proxy.golang.org had
  already cached it, and a module proxy's cache is immutable, so moving a tag it
  serves would diverge from the repository permanently. The label is corrected here
  instead.

## v0.31.0

### Documentation

- **The import rule was documented backwards.** The README said an imported package
  must be a subdirectory of the package that imports it — which is the one layout
  that never worked. Import paths have always been read against a root, and a
  program's packages sit below it; see **`ogo.mod`** under Language for where that
  root now comes from.

  A package importing another package was also untested. `chain/` in the
  multi-package fixture pins it now, on the host and on the board.

### Fixed

- **A compound assignment reading an array field through a pointer computed the
  wrong answer.** `m.sum -= m.ring[m.at]` — a ring buffer's accumulator, through a
  pointer receiver — left `m.sum` holding garbage, or left it untouched, and said
  nothing. A moving average built on it returned a wrong average.

  The fault is the C backend's, and it needs all three of a **compound** operator,
  an **array** member, and a pointer returned by a **call**: `x = x - p.ring[1]` is
  right, and so is the same compound assignment through a pointer variable. Remove
  any one and the answer is correct, which is why it survived — nothing about the
  source looks unusual. `doc/compound-call-index.c` is the eleven lines of C that
  show it, and gcc compiles them correctly.

  It reached ordinary programs because the call is the compiler's own: a **checked
  build, which is the default**, wraps every pointer dereference in the nil guard,
  and that guard is the call. The compiler now binds such an operand to a temporary
  first, which is what the same expression already compiles to when a program writes
  it in two statements.

  **The same fault applies with the array field as the assignment's TARGET**, where
  it is a silent no-op: `h.bins[v%4] += v` added nothing at all, so any per-bin or
  per-channel total kept in an array field and updated through a pointer simply
  stayed at zero. `h.bins[i]++` was unaffected, and so was the same statement
  through a value, which is what kept it looking like something other than a
  compiler fault. A slice field was never affected — it is reached through its own
  backing pointer, so no call stands between the pointer and the index.

  **The host C compiler gets this right**, so no host test could have found it. It
  was found by writing a rheometer's control loop — fixed-point maths, a moving
  average, a PID loop, a framed protocol, six packages — and diffing what the board
  printed against what the same program printed under Go.

- **`ogo build` said little about a mistyped path.** Anything that is not a
  directory is taken for a source file, so `ogo build ./sensr` arrived as one and
  was reported by whoever failed to open it — `open sensr: no such file or
  directory`, naming the base and not the path that was typed. It now names the
  path, and a named file that is not a `.ogo` says that instead of being parsed as
  one.

- **`ogo build` on a package with no `func main` reported a C compiler's
  complaint.** It ran the whole pipeline and reached flexcc, which said
  `error: could not find function main` — about a C program the user never wrote.
  Such a package is a **library**: OctoGo has no package clause, so declaring a
  `main` or not is the whole of what tells a program from one. A library is now
  checked and emitted — the lifetime and escape refusals are made during emission,
  so checking one any less thoroughly than a program would be a different standard
  for the same code — and then stops, there being nothing to link:

      $ ogo build ./sensor
      ok      ./sensor        [no func main, checked only]

  `-o` on a library says it has nothing to write, and `ogo run` says there is no
  `func main` to run. Both used to reach the backend too.

- **`ogo build --gostack N` sets a goroutine's stack**, 64 to 8192 longs, 256 as
  before by default. It is the other half of the fence below: the panic names the
  limit, and this is how the limit moves. Measured on a P2-EDGE, a goroutine
  recursing 400 deep panics at the default and returns cleanly at 2048. Seven slots
  of it sit in hub RAM for the whole run, which is why the default did not simply
  grow.

- **A goroutine that overruns its stack says so.** Each pool slot's 256 longs are
  now fenced, and a goroutine that runs past them and still returns ends with
  `panic: goroutine stack overflow` — the one failure in this runtime that had no
  diagnostic, where cog exhaustion and a stalled stop both have one.

  Measuring it corrected the documentation as well: a goroutine recursing a *hundred*
  deep already overruns, where the README said two hundred was fine. It printed the
  right answer and quietly overwrote the neighbouring slot, which is why it read as
  fine. A goroutine that overruns by much more loses control before the fence can be
  read, and no check without memory protection can catch that one.

- **`printf` matched `fmt` in two fewer places than it should have.** `%+d` of an
  *unsigned* value dropped the sign — C's `+` flag applies to its signed
  conversions, so `%+u` writes none where fmt writes `+255`. The value is now
  printed through the signed conversion, which carries the same digits and honours
  the flag; a `uint64` has no signed type wide enough and is refused instead, which
  is the third such refusal and says so where it is written.

  And `%08d` of a *negative* value printed nine characters where Go prints eight:
  the backend pads the digits to the width and adds the sign on top. The field is
  now written by the compiler. The host C compiler is right about both, which is
  what kept them hidden — they were found by a generated cross of every verb
  against every type, run on the board, which is now three run cases.

### Language

- **A channel another package declares can be used.** `pkg.Ch <- v` and `<-pkg.Ch`
  were both refused outright — "a send statement needs a channel on the left" and
  "unsupported operand", from the emitter — so two packages had no way to share one:

      // work
      var Out chan int32
      func Square(id int32) { Out <- id * id }

      // main
      go work.Square(3)
      println(<-work.Out)

  With no heap this is not the exotic spelling it would be in Go. `make` allocates,
  so a constructor has nothing to return, and a package-level channel is simply how
  a channel gets shared. A qualified channel is spelled like a struct field and is
  not one, which is why it fell through: the field lookup refused a package
  qualifier and nothing else claimed it.

  The send is now **checked** as a send to the package's own channel is — the target
  must be a channel, a constant must fit the element type, and the value's type must
  be assignable to it. Making the path reachable made it checkable: before, a
  mismatch was reported by the C compiler, about C the user never wrote. A channel
  of a NAMED element type declared elsewhere is checked for kind but not identity;
  the name belongs to the callee's scope, and resolving it here would name a
  different type or none.

  Verified on a P2-EDGE: seven cogs — the whole chip beside `main` — each running an
  imported package's function and rendezvousing on that package's channels in both
  directions, matching the same program under Go.

- **`ogo.mod` says where a program's root is**, and with it a `cmd/` layout and a
  package shared by two programs both work. The file holds one line —
  `module example.com/proj` — and a build takes the nearest one at or above the
  package it is given. Import paths are then written as Go writes them, module path
  included, and name the same directory whoever writes them:

      proj/ogo.mod              module example.com/proj
      proj/sensor/
      proj/cmd/firmware/        import "example.com/proj/sensor"
      proj/cmd/calib/           import "example.com/proj/sensor"

  Both programs compile against the *one* copy of `sensor/`. That could not be
  written before: the root was whatever directory you happened to build, so a
  library had to sit below each program that used it, one copy each, kept in step by
  hand. Neither the importing package's own location nor the working directory takes
  any part in resolving a path now — the same package built from inside itself
  produces a byte-identical binary.

  **Without an `ogo.mod` nothing changes.** The directory being built is the root and
  paths are relative to it (`import "sensor"`), which is every program written so
  far. A bare path *inside* a module is refused with the path that would have
  worked, since it is the mistake anyone arriving from Go's rules will not make and
  everyone else will.

  There is no versioning and there are no external dependencies to resolve: every
  package of a program is a directory inside the module, so a directive `ogo.mod`
  does not implement — `require`, say — is refused rather than quietly ignored. It
  is deliberately not `go.mod`; an OctoGo project inside a Go repository would find
  the *surrounding* module and take the wrong root from it.

  Two things are newly refused, both only inside a module: an import path the module
  does not contain, and an import of the main package, which is a program and not a
  library. The second used to be unreachable and would otherwise have hung the
  compiler.

  Two more are refused everywhere, module or not.

  **The device names Windows reserves** — `con`, `prn`, `aux`, `nul`, `com0`–`com9`
  and `lpt0`–`lpt9` — as a package directory and as a source file's name, where the
  extension does not save it (`aux.ogo` is `aux`). Nothing on Windows may carry one,
  in any case, so a repository holding `con/` or `aux.ogo` cannot be checked out
  there at all. On a unix they are ordinary words, and `con`, `aux` and `prn` are
  plausible names for a package on a microcontroller — so the mistake is invisible
  until somebody else clones the project. `console/` and `com/` are unaffected; only
  the exact names are reserved.

  And **a capital in a package
  directory**. `foo/` and `Foo/` are one directory on macOS and Windows, so a
  program holding both cannot be checked out there, let alone built — and the
  developer who writes it on Linux, where both live happily, would learn that from
  whoever clones it. The module prefix keeps its capitals, being a repository name
  that never reaches a filesystem, so `example.com/BurntSushi/proj/sensor` is a
  path and `example.com/proj/Sensor` is not.

- **`string(r)` works for a rune the program COMPUTES**, not only a constant one —
  which is what `for _, r := range s { print(string(r)) }` needs, about as ordinary
  as Go gets and refused outright until now. A rune's UTF-8 is at most four bytes,
  so the storage is four bytes of the frame, hoisted beside the statement. That
  bound is the whole argument: `string(b)` for a byte *slice* needs as many bytes as
  the slice is long, and is still refused.

  The result is a **view** of those four bytes, so the lifetime rules govern it as
  they govern a slice over a local array. It may be printed, compared, switched on
  and passed to a function that does not keep it; it may not be returned, stored
  where it outlives its block, sent on a channel, or handed to a cog. The case worth
  naming is `out[i] = string(r)` inside a loop, which looks like it should work and
  is refused: every iteration would hand back the same four bytes.

### Behaviour changes

- **A package directory must be lower case, and may not carry a name Windows
  reserves.** Both refusals apply with or without an `ogo.mod`, so a program that
  built on v0.30.0 with a `Foo/` package — or with a source file called `aux.ogo` —
  does not build now:

      invalid import path "example.com/proj/Sensor": package directory "Sensor" must
      be lower case: a directory differing from another only in case is the SAME
      directory on macOS and Windows

  Rename the directory or the file. They are refused rather than merely discouraged
  because neither survives a checkout elsewhere: `foo/` and `Foo/` are one directory
  on macOS and Windows, and nothing there may be called `con`, `prn`, `aux`, `nul`,
  `com0`–`com9` or `lpt0`–`lpt9`, extension or not — `aux.ogo` is `aux`. Refusing
  reports it on the machine that writes the program rather than on the machine that
  clones it. The module prefix keeps its capitals, being a repository name, so
  `example.com/BurntSushi/proj/sensor` is a path and `example.com/proj/Sensor` is
  not.

- **Two failures became diagnostics.** Importing the main package used to hang the
  compiler and is now refused by name, and `ogo build -o … ./somelibrary` used to
  reach the C backend and report `could not find function main` — a C compiler's
  complaint about a C program you never wrote — where it now says the package
  declares no `func main` and there is nothing to write. Neither could have been in
  a working build, so this breaks nothing; it is listed because the message a script
  sees has changed.

## v0.30.0

Two silent wrong answers on the board, and the last hole in the lifetime rules.

A constant on the LEFT of an unsigned operand was typed *signed* by the C backend.
The value it produced was right, which is what hid it: nothing looked wrong until a
division, a shift or an ordering comparison read the type, and then each took the
signed branch and answered wrongly. The same expression with the operands the other
way round had been right all along. And a guarded division read the type of its own
left operand, so `3 / b` for a 64-bit `b` was typed `int`, chose a 32-bit zero-guard,
and aborted a program that divides by a perfectly good number.

Neither was visible on the host, whose C compiler is correct about both. Both are now
covered by generated crosses that run on the board: mixed-type arithmetic, every
sized type against every operator with the constant on each side, which found them;
and 1152 integer conversions, which found nothing and is kept as the cheap half of
re-checking the backend after a regeneration.

A reference could still outlive its frame through a method on a LOCAL receiver — the
last receiver shape the crossing summary could not name, because the declaration is
in the body and naming it takes a scan of the body. With it the escape matrix closes:
every reference kind, against every sink, through every receiver a call can be made
on.

Elsewhere: a `Builder` may live in a struct field, a package array literal may have
computed elements instead of failing to build at all, a method may be called on a
parenthesised expression — which is how fixed-point arithmetic reads — and
`p2.WaitUntil` makes the drift-free control loop expressible, the intrinsic having
been there all along.

### Language

- **A `Builder` may be held in a struct field** — the shape a line parser that owns
  its buffer is written with. Two things stood in the way, and neither was about the
  field. The Builder *typedef* was emitted after the struct typedefs, on the stated
  grounds that it embeds the string and byte-slice types — it embeds neither, its
  helpers do — so `struct Line { ogo_builder sb; }` named a type C had not seen and
  the program did not compile at all. And the Builder's method set is the
  compiler's rather than a declaration's, which the path resolving a method on a
  *variable* knew and the path resolving one on a *field* did not: `l.sb.Len()` was
  *type Builder has no method Len*, of a method it certainly has. A misspelled one
  is still refused.

- **A package ARRAY literal may have computed elements** — `var curve =
  [3]Point{{FromInt(0), FromInt(10)}, …}`, and `[2]int{seed(), 5}`. C evaluates a
  static initializer at compile time, so a call in one is not a program the backend
  will take — and it said so in words about generated C the program never wrote
  (*global initializers … must be constant*), which is worse than any refusal. The
  table is now zeroed and filled at package initialization, ordered against the
  variables it reads, exactly as the scalar and struct forms already were. An
  all-constant literal is still a static table.

  A package *slice* literal is refused instead, naming the shape that works
  (declare an array and slice it): its backing is a file-scope table with no fill
  yet. A local slice literal is unaffected — it has a frame backing and a statement
  to fill it in.

- **A method may be called on a PARENTHESISED expression** — `(raw - lo).Div(span)`,
  and a chain of them, `(a - b).Add(1).Scale(2)`. Every other receiver shape already
  worked (a variable, a parenthesised variable, a field, an element, a call's
  result), and so did binding the arithmetic to a variable first — so the workaround
  was accepted while the plain spelling drew *this form is not supported yet*. It is
  how fixed-point arithmetic reads, which is how this was found.

  The expression may itself be a POINTER, `(&P{5, 6}).Sum()`: a value method takes
  what it points at and a pointer method takes it as it stands, and the call is
  typed by the *method's* result rather than by the address it is called on. A
  pointer method on a non-pointer expression is refused, as Go refuses it — there
  is nothing to take the address of. Arguments are still evaluated left to right,
  which needed the effect analysis to learn this call shape.

- **An integer constant may be RETURNED as a float** — `return 0` from a `float64`
  function, which Go accepts as an untyped constant taking the result's type. Every
  other position already did: a variable declaration, an assignment, an argument, a
  struct or array literal element, a package variable and a comparison. Only the
  return refused it, having asked the predicate that drives the integer *range*
  checks, which floats have no place in.

- **`p2.WaitUntil` waits until the counter REACHES a value**, where `WaitCycles`
  waits a number of cycles. That is the difference between a loop that keeps time
  and one that drifts — the work a body does is inside the wait rather than after
  it — and the `p2` package had only the second, so the periodic sampler a control
  program is built around could not be written. flexcc had the intrinsic
  (`_waitcnt`) all along; it was simply unwrapped. A deadline already past returns
  at once rather than waiting a counter wrap, verified on the board.

  `p2.GetUs` comes with it, completing the `GetMs`/`GetSec` family.

### Fixed

- **`3 / b` for a 64-bit `b` panicked with *integer divide by zero*.** The guarded
  division helper was chosen from the type of the *left* operand, so a constant
  dividend typed the whole thing `int` — which picked the 32-bit zero-guard, and that
  truncated the divisor to its low word. For `0x1000000000000000` the low word is
  zero, so a program dividing by a perfectly good number aborted. The type is now read
  from the level, where an untyped constant takes the other operand's type; that is
  the rule the expression typer already stated, and only this reader of it took the
  first operand.

- **Unsigned arithmetic with a constant on the LEFT gave signed answers on the
  board.** `4 * u` for a `uint32` u was typed *signed* by the C backend — the
  product's value was right, so nothing looked wrong until something signedness-
  sensitive read it, and then `4 * u / 3` returned 3937053355 where Go returns
  1073741824, `4 * u >> 1` returned 3758096384 where Go returns 1610612736, and
  `v >= 4*u` answered true where Go answers false. Measured on a P2-EDGE; the host
  C compiler is correct, so the host tests said nothing.

  Writing the same expression the other way round, `u * 4`, was right all along —
  which is why it went unnoticed, and why an operand order is worth probing both
  ways whenever a type can be lost. A constant operand of an unsigned level is now
  spelled unsigned, `4u * u`, which settles the shapes reordering could not: `100 -
  u` was wrong the same way.

### Testing

- **Two generated crosses now run on the board.** Mixed-type integer arithmetic —
  every sized type against every operator, with the constant on each side — which
  found both defects above; and 1152 integer conversions, every sized type to every
  other, with nesting, defined types and a call's result, which found nothing and is
  kept as the cheap half of re-checking the backend after a regeneration. Float
  *printing* is deliberately outside both: `float64` is 32-bit on this target, so
  the digits past the seventh are the host's and not the board's.

### Behaviour changes

- **A reference to a local may no longer be laundered through a method on a LOCAL
  receiver.** `var scratch H; scratch.stash(d)` recorded no call edge at all, so a
  method that stores its parameter in a package variable — or hands it to a cog —
  said nothing to the callers of the function holding the scratch struct, and the
  reference outlived its frame silently. It was the last receiver shape the crossing
  summary could not name: the declaration is in the body, so naming it takes a scan
  of the body.

  What the method stores into the receiver ITSELF is still fine — the receiver is a
  local and dies with the frame — and a read-only method, or one handed storage that
  outlives the call, is unaffected. A local name declared twice with different types
  names neither: the scan has no scopes, and a wrong type would name a wrong method.

- **A float constant that is not whole is refused where an integer is wanted.**
  `var n int = 1.5` compiled and stored 1; so did `n = 1.5`, `return 1.5`,
  `take(1.5)`, `S{1.5}`, `[]int{1.5}`, `ch <- 1.5` and `int32(2.5)` — every position
  a constant meets a type except a constant declaration, which was the one that
  already refused it. Go accepts a constant only where it is *representable*, and
  1.5 is not an int. `2.0` is whole and still converts wherever an integer constant
  does, and truncating a float *variable*, `int(x)`, is a run-time conversion that
  is legal and unchanged.

  Found by writing an ordinary control program; the compiler's own test corpus
  contained `println(int(3.75))`, which Go rejects — the golden had been written
  from the implementation and agreed with it.

- **A constant SENT on a channel is range-checked.** `ch <- 200` on a `chan int8`
  stored −56 and `ch <- 1.5` on a `chan int` stored 1, both silently. The send was
  the one position that never asked whether the value fits the element type, though
  an assignment, an argument and a return all did.

## v0.29.0

Lifetime rules that hold at every spelling, and the array as a value.

A reference could still reach storage that had gone, by routes the rules did not
recognise: nested in a composite literal, carried out by an `append`, stored into a
method's receiver, stored through a pointer parameter, and — past all of them —
through an interface, where the call names no function and so nothing was asked at
all. Each was a build that succeeded and then read a dead frame. The rules
themselves were right; what was missing was the set of spellings they had to see.

Two of them change what compiles rather than only what is caught. A call through an
interface is judged against every implementation at once, so one that keeps its
argument constrains the calls even where the value assigned is one that does not —
refusing some correct programs, because proving which implementation runs is a pass
that does not exist yet. And a reference may no longer outlive the *block* of the
variable it points at, which is what makes Go's per-iteration loop variable mean here
what it means in Go rather than quietly meaning what it meant before Go 1.22: where
the reference does not outlive the iteration the two are indistinguishable, and where
it does, matching Go would need a heap.

The second arc is the array reached by a longer route than its own name. A method may
return one, be called on an element, yield several results from one, run on a cog and
survive a defer; a package array variable may be initialized by anything a local can
be; and a call's array result may fill a composite literal's element. A defined array,
slice or channel type is a type of its own, an argument of the wrong shape no longer
builds, and a literal's elements are type-checked.

Elsewhere: a constant rune converts to a string, as Go makes it a constant; a channel
declared from another names that channel rather than hanging; a send may name one two
fields deep; and another package's interface, string constants and conversions are
usable.

### Language

- **A constant rune converts to a string** — `string('A')`, `string(rune(66))`,
  `string(67)`, `string(c)` for a named constant, and `string('x'+1)`. Go makes such
  a conversion a *constant string*, and this refused every one of them as *a string
  conversion needs allocation, which the target does not have* — true of the run-time
  conversion, and of nothing here: the bytes are known at compile time and are folded
  into the literal, allocating and copying nothing. `println(string('A'))` was an
  error.

  The result stands wherever a string literal does — a local, an argument, a struct
  or array literal element, a comparison, a switch operand, a package variable — and
  takes part in constant concatenation, `"hi" + string('!')`.

  The encoding is Go's, one to four UTF-8 bytes, with `"\uFFFD"` for a value that is
  no code point: a surrogate half, a negative, or one past U+10FFFF. That last is a
  *conversion*, not an error, because the target type is string — `string(1 << 40)`
  is a legal program printing the replacement character, while `rune(1 << 40)` is
  refused at that conversion, as in Go. `string(rune(0))` is a string of length one
  holding a NUL.

  The run-time conversion — `string(r)` for a rune *variable*, and `string(b)` from
  a byte slice — is still refused; it needs storage the caller must choose.

- **A constant string element of a package array literal builds on the target
  again** — `var parts = [2]string{pre + "y", "a" + "b"}` was emitted with a compound
  literal per element, which the backend rejects in a file-scope initializer (*Bad
  constant expression*) though the host C compiler accepts it, so the program did not
  build at all — while the same array written with plain literals did. The brace form
  the element needs was chosen by asking whether it was *written* as a bare string
  literal rather than whether it **folds** to one, which a constant concatenation
  does not satisfy.

- **A package ARRAY variable may be initialized by anything a local can be** —
  `var d = mk()` for a call's result, `var d = src` for another array, `var d = h.f`
  for a field, a method's result, and `var d = *p`, each with or without the type
  written. Only a literal was taken: an array has no assignable C value type, so the
  inferred form was refused as *cannot infer a type for the package variable* and the
  typed form as *a package array initializer must be an array literal*. C admits
  neither a call nor an array copy in a static initializer, so the storage stays a
  file-scope table — zeroed, which is the right starting value — and only the fill
  moves, to a step of the package initializer ordered against the variables it reads.
  A table may therefore be declared above the rows it copies. A call's array result
  filling a composite literal's element at package scope works for the same reason.

- **A call's array result may fill a composite literal's element** — `[]Row{mkRow()}`,
  `[2][2]int{mk(3), {1, 2}}`, `B{mk(4), 9}` and a method's result beside them. It is
  not a copy like the other deferred elements: the result travels through an out
  parameter, so the element *is* the storage the callee fills and the call writes
  through it. Still refused at PACKAGE scope, for a reason that is not this one — no
  package variable can be initialized from an array-returning call at all, `var d =
  mk()` included.

- **A method returning an ARRAY works on an array receiver** — `d := g.doubled()` for
  a `type Row [2]int`, a type returning its own type. It was *cannot infer a type for
  the declaration*, and the assigned form emitted C the host compiler rejects: an
  array result travels through an out parameter, and the lookup deciding whether the
  call is one asked for a C type an array receiver has not got. The same method on a
  struct receiver, and a plain function with an array result, always worked. Still
  refused on an *element* receiver, `pool[1].doubled()`, whose suffix is one step
  longer than that path takes.

- **A multi-result method may be called on an element** — `a, b := ps[1].two()`. The
  call shape a destructuring assignment recognises was a run of *selectors*, which
  admits `m.st.pop()` but not one element in, so this was *multiple assignment
  requires a single function call on the right-hand side* — of a call. It had nothing
  to do with arrays: a plain struct element was refused the same way, through a slice
  of them, with a field on the way to the index, with a pointer receiver and with
  arguments.

- **An ARRAY receiver may be launched on a cog** — `go pool[1].run()`, `go g.run()`,
  `go h.r.run()`. `go ws[i].run()` for a *struct* element was enabled deliberately —
  one cog per element is the worker-pool shape — and every array spelling was
  *unsupported receiver in a go statement*, the array itself included. A value
  receiver crosses as a copy, which is what a goroutine's receiver is, and a pointer
  receiver crosses as the address and writes the array the spawner named.

- **A method may be called on an array ELEMENT** — `pool[1].sum()` over a
  `[2]Row`, through a slice of them, with a pointer receiver, on one two indexes
  in, and on a copy or a `range` value of one. An array of a defined array type is
  resolved to its extents when the declaration is read — a `[2]Row` is a `[2][2]int`
  by then — so the element's *name*, the only thing carrying its method set, was gone
  before any walk reached the element. The shape now carries the element's name and
  how many extents it accounts for, which is what tells `[2]Row` (one index reaches a
  Row) from `[2][2]Row` (two do).

  `t := pool[1].sum()` types too. Inferring a declaration from a method call on an
  array receiver asked for a C type the receiver has not got, so it was *cannot infer
  a type* — even for `t := g.sum()` on the array itself, where the call was fine.

- **A deferred method on an ARRAY receiver no longer reads it at the return.**
  `defer g.show()` for a `type Row [3]int` g printed what g held at the *end* of the
  function, and so did `defer h.r.show()` for an array field. Go evaluates a deferred
  call's receiver where the `defer` stands, and this one was not captured at all: an
  array variable has no C type, and the capture asked for one. The slot now holds a
  copy — a `memcpy`, C assigning no array — and a *pointer* receiver goes on capturing
  the address, so it still sees later writes.

- **A SEND may name a channel two fields deep** — `p.in.cmd <- v`. The send's model
  carried one field and looked its name up on the *head's* type, so this was read as
  `p.cmd`: refused as *cannot send to non-channel* where the outer struct had no such
  field, and checked against the wrong element type where it had one of another type.
  The helper that found the field already reported that there had not been exactly
  one; both callers dropped that answer. The whole run is walked now, so the channel
  checked is the channel sent on — in an ordinary send and in a `select` clause
  alike — and a wrong value on a nested channel is reported against the right element
  type.

- **A channel declared from another no longer HANGS.** `var c chan int = ch` wrote the
  alias and then gave the variable a private cell one line later, so the receive on it
  waited on a channel nothing could send to — a program that built, ran and said
  nothing. `c := ch` and `c = ch` always aliased; the typed declaration was the one
  spelling of three that did not. The same bug sat one level down in a channel FIELD a
  declaration's literal fills, `var w W = W{ch}`, and two levels down through a nested
  literal.

  What still creates a channel is a declaration that fills nothing — `var ch chan int`,
  `var w W`, `W{}`, `W{In{}}` — which is where this language's channel-is-storage rule
  lives. A struct copied from another value keeps minting as before.

- **A conversion to an ARRAY type is an array value.** `c = Col(r)` emitted `c = r;`,
  which is not C, and `return Col(r)`, `Col(r) == c` and `[1]Col{Col(r)}` each refused
  it for want of an array they were looking straight at. Such a conversion changes
  nothing about the value — the typedef stands for the same storage, and Go admits one
  between array types only where the underlying types are identical — so it is an
  array wherever one may stand. The declaration form, `d := Col(r)`, always worked,
  the chain walk having seen through it for as long as it has had `arrayConvChain`,
  which is why the spelling reached for first was the one that was fine. The unnamed
  spelling `([2]int)(r)`, which the grammar admits only parenthesised, is read the
  same way.

- **An aggregate VARIABLE may be a composite literal's element** — `[2][2]int{a, b}`
  and `[][2]int{a, b}` for a table built from named rows, `B{a}` and `B{n: 5, xs: a}`
  for an array-typed field, and `[]A{g}` for a struct that itself holds an array. None
  of it compiled: an array element was *an element of a [2]int literal must itself be
  a literal*, a slice literal's and a struct field's emitted an initializer C rejects,
  and a struct holding an array was refused as an ABI boundary it is not.

  C copies no array in an initializer, and the target's C compiler copies no
  array-holding struct by assignment at all, so each such element is zeroed at its
  position and copied in after the declaration — the same `memcpy` every other copy of
  one takes. At file scope there is no "afterwards" in C, so the copies become steps of
  the package initializer and are ordered against the variables they read, which means
  a table may be declared above its rows. A literal written where nothing names storage
  for it — a channel send, an append — is refused rather than emitted: there is nowhere
  to copy into.

- **A defined array type's literal is right where nothing declares a variable for
  it.** `ch <- Row{1: 5}` sent ZEROS and `append(xs, Row{2: 7})` appended them —
  silently, with a working binary — while `r := Row{1: 5}` was right all along. Such a
  literal reads exactly like a struct's, a name and a brace, and in the positions that
  hoist nothing to point at it went through the struct walk, which knows nothing about
  indexes or rows; the declaration form goes to the array walk. A defined
  *multi-dimensional* type was refused there outright, its rows reported as *a
  type-elided composite literal element*. Both now take the array walk.

- **A multiple assignment may move ARRAYS** — `table[i], table[j] = table[j], table[i]`,
  the swap every sort of a table of rows is written with, and `p, q := m[0], m[2]`,
  a field target, a literal value and a mixed list beside it. Every value of a
  multiple assignment is bound to a temporary first, which is what makes `a, b = b, a`
  a swap; an array has no C value type to declare a temporary of, so the whole
  statement was refused with *cannot infer the type of a value in a multiple
  assignment*. The temporary is now the copy `b := a` already is, and each target
  takes its own.

- **`range` takes an array reached through a chain** — `for _, v := range b.xs` over an
  array-typed field, a nested one, `range pool[1]` for a row, and `range xs[1].xs` for
  a chain that starts at a slice. The operand walk took a bare name, a pointer to an
  array and that dereference written out, so every longer route fell past it to the
  integer case and was reported as *ranging an integer yields only the index* — of an
  array whose type the program had written down. Iterating a struct's own buffer is
  ordinary Go. The chain is evaluated once, as Go evaluates a range expression, and
  the array case is now decided by the operand's own shape rather than by the C type
  of what the chain starts from.

- **`range` over an array of ARRAYS yields rows** — `for _, row := range table` over a
  `[3][2]int`. The loop declared its value with the array's innermost element type,
  `int row = table[i]`, which no C compiler accepts. The same loop over a *slice* of
  rows was always right: a slice's element type is the row's typedef, and that is what
  tells the loop it has an array to copy, where an array container handed it the
  innermost element. Rows are copied, as Go copies a range value, in the `:=` form and
  the `=` one alike.

- **An array may be RETURNED through a chain** — `return cal.rows[i]` for a row of a
  table, `return h.f` for an array-typed field, a nested one, and `return *p`. The
  return knew an array variable and an array literal and nothing else, so every
  longer route was refused with *an array result must be returned as a variable or an
  array literal*, of a value whose type the program had written down. Returning a row
  is how a table is read. A source in the returning frame — a field of a local struct
  — is sound for the reason a returned literal is: the copy into the caller's storage
  *is* the return.

- **Two arrays compare correctly when either is reached through a chain.**
  `table[0] == table[1]` answered **false** for two identical rows, and so did
  `a.f == b.f`, `a.rows[0] == b.rows[0]` and `*p == v`. The operand reader took a bare
  variable and a literal and nothing else, and an operand it declined was not
  refused — the comparison fell through to C's own `==`, which asks whether the two
  decayed pointers are equal, never true for two distinct arrays. Neither compiler
  warns: comparing two pointers is an ordinary thing to write. The reader now takes
  every shape the copy does.

- **A whole ARRAY may be written through an index** — `m[1] = r` for a row of an
  array of arrays, `xs[1] = r` for an element of a slice of them, `arr[1].f = r` for
  an array-typed field of an element, `h.rows[1] = r` for an element of an
  array-typed field. Filling a table a row at a time did not compile: `m[1] = r` was
  refused with *a multi-dimensional array must be indexed in every dimension*, the
  chain targets with *only simple and field assignment targets are supported yet*,
  and the slice element emitted an assignment to an array type, which is not C. All
  four are the `memcpy` a whole array's assignment already was, reached through a
  target the plain-variable and whole-field shapes cannot name. `m[1]++` and
  `m[1] += r` are refused, as Go refuses them: no operator applies to an array.

- **An array reached through a chain may be ASSIGNED, not only declared** — `d = h.f`,
  `d = pool[1]`, `d = h.rows[1]`, and the same sources written into a field. The
  assignment knew two array sources, a variable and a dereferenced pointer to one, and
  anything longer fell past both to the ordinary path, which emitted `d = h.f;`. That
  is not C — gcc says *assignment to expression with array type* — and it is precisely
  the output the plain `a = b` shape is a `memcpy` to avoid. flexcc accepts it as an
  extension and copies, so the board was right and silent while the emitted C was not
  C; only a host build could see it. The declaration form, `x := h.f`, already copied
  these; the assignment now reads from the same resolution.

- **A package variable's initializer may name one declared BELOW it**, or in another
  file of the same package. Go's package block has no order — the variables are
  initialized in *dependency* order, whatever the source order — and `var b = a + 1`
  above `var a = 5` was refused with `cannot infer a type for the package variable b`.

  The ordering was already right, and had been since it was written: the initializers
  are topologically sorted into the synthesized package init, and that code's own
  comment gives `var a = b + 1` above `b` as the example. Only the TYPES were bound to
  source order — the pass that emits the variables typed each one as it arrived — so
  the example did not compile. Every kind of dependency now resolves, each of which is
  typed by a different path: a scalar chain, a slice of a later array (whose extents
  live in an environment of their own), the address of a later variable, a call's
  result, a field of a later struct value, and `len` of a later array.

- **A struct VALUE may stand as an array or slice literal's element**, `[]B{b}` — a
  variable, a call's result, a conversion, anything that is not itself a literal. It
  reached the C compiler, which reports `expected int but got _struct__B` about
  generated code the program never wrote: the target refuses a non-braced aggregate
  inside an *array* initializer, which is the same limit that already makes a slice
  element and a string element brace there. Its members braced is the spelling it
  takes, recursively — a nested struct, a string, a slice and an interface are each
  aggregates too, and an interface would otherwise have been zeroed rather than
  copied. A struct holding an array is still refused, with the reason it always gave.

- **Two DISTINCT struct types convert between each other** when their underlying types
  are identical — the same fields, in the same order, with the same names and types,
  which is Go's rule and needs neither type defined over the other. `Vec(p)` was
  refused as `cannot convert to Vec`: the conversion emitter compares
  *representations*, and two struct types are two C types however alike their fields.
  C has no cast between them, so the value is copied. A mismatch in any field's name,
  type or position is now refused in Go's own words — `cannot convert p (variable of
  struct type Point) to type Other` — where all of them, the legal one included, said
  the same unhelpful thing before.

- **Another package's STRING constant is usable**, `geo.Tag`. Every other constant
  type crossed the boundary — int, float, bool, rune, a wide one, a typed one — and a
  string did not: it is inlined at each use, a Go constant having no address, so
  unlike an integer constant (which emits a C `static const`, a name the ordinary
  cross-package read finds) there was no symbol to resolve to. The read fell through
  to the chain walker, whose base is a variable, and reported `geo is not a value with
  fields or elements` — of a package, about a constant that is there.

  It now reads, declares, assigns, passes, compares, `len`s, ranges and initializes a
  package variable. Indexing and slicing one, `geo.Tag[0]` and `geo.Tag[1:3]`, bind
  the value to a temporary first, since every chain walker reads its base by name.
  Concatenation folds: `const banner = geo.Tag + ": " + geo.Prompt` was reported as
  needing an allocation, of an expression both Go and this compiler evaluate at
  compile time when the operands are one package's.

- **An indexed literal's INDEX may be any constant expression**, which is what the
  spec has always said. `[]int{N + 1: 9}`, `[]int{1 << 2: 7}` and a qualified
  `[]int{geo.K: 9}` were each refused as `an array or slice literal index must be a
  non-negative integer constant` about one that is: the index was read as a single
  token — a literal or a bare name — rather than folded. A non-constant index is
  still refused, which is the folder answering no.

- **Any expression of POINTER type may become an interface value**, not just the
  three shapes that could. `var s Shape = New()` — the ordinary way a constructor is
  used — was refused with `an interface holds a pointer: write the address of a
  variable`, advice that does not apply to a value already pointing at one; so were a
  pointer field, `var s Shape = b.p`, and an element of an array of pointers. Only
  `&x`, `&T{...}` and a bare name of pointer type were recognised.

  As an ARGUMENT it was worse than a refusal: `take(New())` reached the C compiler,
  which reported `expected _struct__Shape but got pointer to _struct__Quad` about
  generated code the program never wrote. That is the one shape of failure this
  compiler is meant not to have.

  The lifetime rules already saw through the new shapes — a pointer field of a struct
  holding a local's address is refused at every sink, as it was before — and the
  package-storage counterpart of each is pinned beside it. A bare name that is *not* a
  pointer is still refused: that is the value form, and there is nowhere to copy to.

- **An INTERFACE-typed argument may cross to a cog**, `go show(&q)` for a
  `show(Shape)`. It had never worked in any spelling: a `go` statement's argument
  block holds each value as its *parameter's* type, and the raw pointer was stored in
  a slot of interface type, which the target's C compiler refused — `expected
  _struct__Shape but got pointer to _struct__Quad`, about generated code the program
  never wrote. Every other position wrapped the two words; this one alone did not. All
  five ways a value gets there work now, including an interface widened from a wider
  one, which needs a temporary declared where the cog can still see it.

- **Another package's INTERFACE is usable**, which it was not: `var s geo.Shape = &pq`
  was refused as `cannot use &pq (an address) as geo.Shape value`, and so were the
  assignment, the argument and the return. Nor was there a way back out — an assertion
  or a type-switch case naming a qualified concrete type, `s.(*geo.Quad)` and
  `case *geo.Quad:`, was reported as `geo (package name) is not a type` or as naming
  no type at all. A case may also name an imported interface, `case geo.Sizer:`.

  One cause under all of it: every method-set question is asked BY NAME, and the name
  asked with was the bare `Shape`, which resolves in the asking package and finds
  nothing. So `geo.Shape` was not recognised as an interface anywhere, and the
  pointer-ness rule — which an interface is exempt from, since what satisfies it is a
  method set — spoke in its place. Four things had to carry the qualifier with the
  name: the type lookup, a package-level variable's record of its own type (a LOCAL
  of an imported type already carried it, which is what made the gap look like
  something else), the type a case or an assertion names, and the variable either of
  those binds — `q, ok := s.(*geo.Quad)` gives q geo's type, so what is read off q is
  checked rather than left to the C compiler.

  Diagnostics improve with it: a refusal now names the type as the program spelled it,
  `geo.Plain does not implement geo.Shape`, where it used to say `Plain`.

- **A QUALIFIED conversion compiles**, `geo.Celsius(20)` for a type of an imported
  package — and it was refused for *every* kind of target, not just an interface: a
  defined scalar, an array, a slice, a struct and an interface all reported `cannot
  infer a type for the declaration`. The resolver behind a conversion takes one
  identifier, so a qualified name reached the call machinery instead, which found the
  import qualifier and went looking for a function of that name. It is a conversion in
  every position now, including a method called on the result,
  `geo.Celsius(24).Double()`.

  Two mechanisms had to learn the spelling along with it, or accepting the program
  would have been worse than refusing it. A conversion to a defined ARRAY type is the
  operand itself, the two having one representation, and the recogniser that says so
  reads the unqualified shape — without it `geo.Row(a)` copies one element and leaves
  the rest garbage. And the lifetime rules: `geo.L(a[:])` and `geo.Shape(&q)` over a
  local reach that local exactly as the plain spellings do, so a conversion they did
  not follow would launder the reference past every sink.

- **A conversion to an INTERFACE type compiles**, in every position an expression
  stands in: `s := Shape(&q)`, a long declaration, an assignment, an argument, a
  return, a struct literal's field, a slice or array literal's element, a channel
  send, a `go` argument, the receiver of a method call, the operand of a type
  assertion and of a type switch. Every one was refused with `cannot convert to
  Shape` — the conversion emitter compares REPRESENTATIONS, and a `Quad*` operand is
  not the two-word interface struct, so a program had to bind a variable of the
  interface type and use that. It now builds the same pair the assignment builds.

  `any(x)` is the same conversion under the name the universe holds rather than a
  declaration, and is the ordinary way a program says "as an interface"; it was
  refused with a different diagnostic (`cannot infer a type`) for the same reason.
  Interface-to-interface works too, `Shape(n)` for an `n` whose method set covers
  Shape's.

  It gets past none of the rules the assignment obeys. `Shape(q)` for a value `q` is
  refused as `var s Shape = q` is, and says so in those words rather than reporting a
  failed conversion. A conversion of a LOCAL's address reaches that local exactly as
  the address does, so it may no more be stored, returned, sent, launched or passed
  to a function that keeps it — that route is closed at all five sinks, and would
  otherwise have opened one, the shape being what `L(a[:])` had for slices.

### Behaviour changes

- **A reference may no longer outlive the BLOCK of the variable it points at.** Go
  gives a `for` statement's variable a fresh instance per *iteration* (since 1.22),
  and a variable declared in a loop *body* has been a fresh one per iteration since
  Go 1.0. OctoGo gave each declaration one cell and reused it, so `ps[i] = &i` and
  `x := i * 10; ps[i] = &x` both printed the last value where Go prints one per
  iteration — silently, and the second of those diverged from *every* version of Go,
  not just from 1.22.

  Keeping such a reference past the iteration needs one instance per iteration, of a
  count not known until the loop runs. That is an allocation, so it is refused, as
  `new` and a map are refused. Where a reference does *not* outlive the iteration,
  one cell and a fresh one are indistinguishable — which is why Go's own compiler
  keeps one until it escapes — so every program that still compiles means what Go
  means. `f(&i)` for a callee that keeps nothing is unaffected, and so is any
  reference stored where it dies with, or before, what it points at.

  The rule covers the same doors the function-level one does: a store, a store
  through a pointer parameter, and a store into a method's receiver. Choosing to
  reject rather than document the divergence keeps the differential-against-Go tests
  meaningful, which is how much of this compiler's behaviour is verified.

- **A reference to a local may no longer be laundered through an INTERFACE.** Which
  function a call through an interface reaches is the vtable's answer at run time, so
  there is no callee to look an escape summary up by — and none was asked for, which
  made an interface the way around every lifetime rule a direct call obeys. All three
  leaks went through it silently: `s.take(a[:])` for an implementation that stores
  its parameter in a package variable, in its receiver, or hands it to a cog, each
  leaving a header over a dead frame where the same call written directly on the
  concrete type had been refused since those rules landed.

  The summaries of **every** implementation are unioned instead. That is
  conservative in a way worth stating: an implementation that keeps the argument
  constrains the calls through the interface even where the value assigned is one
  that does not, so a program that was correct — and compiled — may now be refused.
  Proving which implementation runs is devirtualization, which does not exist yet;
  until it does, the choice is between refusing some correct programs and accepting
  some dangling ones. An interface whose implementations keep nothing is unaffected,
  and storage that outlives the call may be passed to any of them.

  `leakRecv` becomes a global leak here for the same reason: a store into the
  receiver is a leak to whoever owns it, and an interface value is a pointer to
  storage the call site cannot name.

- **A reference to a local may no longer be stored through a POINTER PARAMETER.**
  `func fill(h *H, d []int) { h.d = d }` is the ordinary setter written as a plain
  function rather than a method, and `fill(&g, a[:])` for a package-level `g` left a
  header over a dead frame — accepted, where the same store through a *receiver* had
  been refused since the summary learned about receivers. The rule was never about
  methods: a receiver is just the parameter a method call writes to the left of the
  dot, and `leakRecv` could say "into the receiver" while nothing could say "into
  parameter 2".

  The summary now carries which parameters each parameter is stored through, so the
  call site asks after the lifetime of the argument at *that* position — which is
  what makes `fill(&local, a[:])` still compile, the struct and the backing dying
  together. Being per-parameter also keeps a callee that stores one argument and
  merely measures another from refusing the second: only the stored position is
  asked about. The requirement propagates through chains of plain functions, and a
  callee that names the package variable itself settles the question there rather
  than passing it on.

  A METHOD called on a `*T` parameter is followed too, which it was not: naming it
  needs the receiver's type, and reading the type *as written* asks nothing of the C
  type an array parameter has not got — the reason the case was skipped.

  A written-out dereference counts as a store through the parameter, `func set(p
  *[]int, d []int) { *p = d }`, which is the only shape a pointer to a slice has.

- **A reference to a local may no longer be laundered through a METHOD.** The
  crossing summary ties a caller's parameter to a callee's by recording a call edge,
  and it recorded none for a method — it resolves a callee by *name*, and a method has
  none until the receiver's type is known. So one method delegating to another carried
  no requirement at all: `func (t *H) set(d []int) { t.inner(d) }` where `inner`
  stores its parameter in the receiver was accepted for a package-level receiver, and
  left a header over a dead frame. A plain function calling a method on a package
  variable was the same.

  The edge carries *whose* receiver it is, because that is what says whether the
  callee's store is a leak here too: delegating to the caller's own receiver asks the
  question again one call further out, while a package-level receiver answers it
  outright. A local receiver stays accepted — the storage dies with the call — and so
  do a delegation that only reads, a scalar argument, and a recursive method.

  A method called on a LOCAL still records no edge — naming it means finding the
  declaration in the body. The direct store through such a receiver is checked at the
  call site regardless. (A method on a *parameter* is followed; see the entry above.)


- **A method may no longer store a frame reference into its RECEIVER.** `h.set(a[:])`
  for a package-level `h` and a `func (t *H) set(d []int) { t.d = d }` left a header
  over a dead frame in storage that outlives the call. The plain-function form of the
  same store, and a method storing into a *global*, were both caught already; only the
  receiver was not, its lifetime being something the callee cannot see.

  So the call site decides. A receiver declared in the calling function keeps
  compiling — the two die together, which is what a scratch struct is — while one
  reached through a *parameter* does not: its own storage is the frame's, but what it
  points at is the caller's, so the same store is the same leak one level up. A method
  that only reads its parameter, a scalar argument, and a value receiver are all
  untouched.

  Still not followed: a method that passes the parameter to a *second* method which
  stores it. The analysis records no call edge through a method at all, which it
  documents as erring towards accepting.


- **An APPEND may no longer put a frame reference into a longer-lived slice.**
  `gs = append(gs, a[:])` for a local `a` and a package-backed `gs` left a header over
  a dead frame in storage that survives it — through a door that writes no variable
  name, so the store check never saw it. The same for the address of a local, and for
  a struct holding either.

  Appending into a backing that is *itself* this frame's is unaffected: the two die
  together, which is what a scratch list built in a function is. So is a spread of
  scalars, `append(gs, a[:]...)` — it copies the source's elements, not the header
  naming them, so nothing of the local survives the call.


- **A frame reference nested in a composite LITERAL no longer escapes.** `Box{a[:]}`
  is a struct holding a slice of this frame, so handing the struct on hands the slice
  on — and every door let it through: stored in a package variable, returned, sent on
  a channel, launched on a cog, and passed to a function that keeps it. All five were
  silent, and binding the value to a variable first was refused all along, the
  declaration being the only path that looked inside the literal. The workaround was
  checked and the plain spelling was not.

  Only a literal is descended into: an expression may *mention* a frame reference
  without the value carrying it out — `P{len(a[:]), 2}` is two ints — and a literal
  over package-level or caller-supplied storage carries nothing that dies.


- **A Builder's `String()` view may no longer outlive its backing array.** A `Builder`
  is a pointer into a backing array the caller owns, and `String()` hands that storage
  out as a string — so one built over a *local* array was a view of a dead frame the
  moment the function returned. `g = sb.String()` stored it in a package variable and
  printed the frame's leftovers; returning it was the same. Both are now refused, with
  the message naming the local whose storage it is, exactly as a slice of a local is.

  What is counted is the *provenance*, not the type: a string that came out of a
  Builder built over frame storage. An ordinary string — a field, a constant, a
  method's result — carries no reference and is untouched, and a Builder over a
  package-level or caller-supplied backing hands its view out freely, which is the
  idiom the type exists for.

- **An array or slice literal's ELEMENTS are type-checked.** `[]int{1, "x"}` reached
  the C compiler, and `[]Col{r}` for another defined array type — or `[]B{a}` for
  another defined struct — was accepted outright. Such a literal's values were left
  to the emitter, which knows the bound and counts them and knows nothing about their
  types. The element type is written down in every one of these, so an element now
  answers the three questions a struct literal's field answers: does it satisfy an
  interface element, is it the same defined type, and does its value fit. A
  type-elided element (`[]P{{1, 2}}`) names no type and is not this check's.

- **A defined SLICE or CHANNEL type is a type of its own too.** `type L []int` and
  `type M []int` were interchangeable, and so were two defined channel types. It is
  the array rule one step further: the identity check is gated on a `Kind`, and a
  slice, a channel and a pointer have none any more than a struct or an array does —
  the note saying they were "left to the checks that own them" described checks that
  do not exist. Like is now compared against like, by name.

  An INTERFACE is deliberately excluded: Go assigns to one by *method set*, not by
  name, so two differently named interfaces stay assignable wherever their methods
  line up. Two defined POINTER types are still interchangeable, and a defined `func`
  type is unchecked — the type model carries no node for one.

- **A defined ARRAY type is a type of its own.** `type Row [2]int` and
  `type Col [2]int` were interchangeable — `c = r`, `var d Col = r`, `takeCol(r)`,
  `return r`, `cols <- r` and `r == c` all compiled, where Go wants a conversion. An
  array carries no `Kind`, and the identity check is gated on one, so it could never
  see an array at all: the same blind spot a defined type over a *struct* sat in
  until it was admitted for having no Kind either. `Col(r)` is how the two meet and
  is unaffected.

  A defined array type and the unnamed spelling of the same shape stay assignable
  both ways, as they are in Go — one of the two is not a defined type, so there is
  nothing to tell apart. The emitter's own array checks compare by shape and never by
  name, and keep doing so; identity is the checker's question.

- **An ARGUMENT of the wrong array shape no longer builds.** `use(s)` passed a
  `[3]int` to a `[2]int` parameter, and a `[2]uint8` to a `[2]int` one. Go rejects
  both, and an array parameter is a pointer the callee `memcpy`s the *parameter's* own
  size out of, so a shorter argument was read past the end of. It was the last
  position an array flows into that carried no check: the extents cannot be read off
  the parameter's C type — every `[N]int` parameter is the same `int*` — so they are
  now recorded beside it. A method's parameter is checked too.

- **A copy between arrays of different SHAPE no longer builds.** `var d [2]int; d = s`
  for a `[3]int` `s` compiled, printed the first two elements and said nothing; so did
  `b.g = a.f`, `pool[1] = [3]int{1, 2, 3}` and `var d [2]int = s`. Go rejects every one
  — *cannot use s (variable of type [3]int) as [2]int value in assignment* — and the
  copy here is sized by the DESTINATION, so what got through read past the end of a
  shorter source or dropped what did not fit. The element type counts as much as the
  extents: a `[2]uint8` into a `[2]int` was two bytes read as two ints.

  The comparison is by shape and never by name, so a defined array type and the
  unnamed spelling of it stay assignable in both directions, as they are in Go. What
  is checked is what the program wrote down: a source whose shape cannot be read off
  the expression is passed, not refused. Two *different* defined names of one shape
  are still accepted, where Go refuses them — that is the named-type distinctness
  question, and it is open.

- **A cycle among the package variables' initializers no longer builds.** `var a int =
  b` beside `var b int = a` compiled and left both zero, each having read the other
  before it was written; Go refuses such a program, there being no order in which
  every initializer sees the value it reads. The ordering pass had detected the cycle
  all along and said nothing — `specs.go` recorded that as a known gap. The diagnostic
  is Go's, naming the variables and the edges between them so that which pair closes
  the ring is not left to be worked out, and `var a int = a + 1` is reported as the
  same rule at its shortest.

  Two things that are *not* cycles came with it. What an initializer depends on is
  read off the identifiers it mentions, and a member name is not one of them: `var a =
  s.a` and `var mine = v.mine()` were each reported as referring to themselves the
  moment that list started deciding this rather than only ordering. A keyed literal's
  key is not a reference either. The dependency on the variable being *selected from*
  is unaffected, which is what keeps the ordering right.

- **A diagnostic raised while the C file is assembled is no longer dropped.** The
  error check ran before the function bodies and nothing re-checked afterwards, so
  anything the package initializer, the goroutine trampolines or the include
  computation reported was computed and discarded, and the program compiled as though
  nothing had been said. It is what made the cycle report above visible.

- **A program that let the address of a composite literal outlive its frame no longer
  builds.** `&T{...}` has no variable, so the literal is given a temporary of the
  enclosing function and the address is that temporary's — `Quad* p = &(Quad){7, 8};`,
  whose lifetime in C is the enclosing block. Binding it to a variable first was
  refused already; every *direct* form was accepted, and all five were wrong: stored
  in a package variable, returned, sent, launched on a cog, and passed to a function
  that keeps it. `specs.go` has said this was refused since interfaces shipped.

  It is not a rule about interfaces. `func mk() *Quad { return &Quad{1, 2} }` returns
  the same dead temporary and is refused with them. What `&T{...}` is *for* — a fresh
  value in an interface, used in the frame that made it, or handed to a function that
  returns first — is unaffected. The fix the diagnostic asks for is to assign the
  value to a package variable and use that.

### Diagnostics

- **Three lifetime refusals told the reader to move a backing array that was not
  there.** A struct's address refused at a send, a return or a `go` was answered with
  "declare the backing array at package scope", which is right for a slice and
  nothing else. Each sink phrased its own advice while the one that asked the value
  what it needed — the interprocedural argument check — got it right. All four ask
  now, so the refusal names the variable: "declare q at package scope".

## v0.28.0

References that outlive their frame, and arrays reached by a longer route.

Six ways a program could hand out a reference to storage that had already gone are
closed. Each was a build that succeeded and then read a dead frame: a slice literal of
a defined type, stored or returned or sent or launched; the same header laundered
through a conversion; a struct built by a long `var` declaration rather than the short
one; reading a reference back *out* of a struct that held one; slicing a local through
a chain instead of by its bare name; and a callback kept in a struct field, whose call
consulted no leak summaries at all. The lifetime rules were right — what was missing
was the set of spellings they had to recognise. The fix each diagnostic asks for is the
one it always was: declare the backing array at package scope.

The second arc is the array reached by a longer route than its own name. A method on a
defined array type did not compile at all, an array carrying no C type to hang one on;
a copy or an address through a field, a nested field or an element fell through to type
inference, which types no array operand and reported that it could not infer a type the
program had written down; a parameter of rank above one was refused as unsupported. The
shape's name travels with its extents now, so a defined array type is spelled by its
own name in the emitted C and carries its method set through a field.

A defined type over a struct is a type of its own, in the six positions where it was
interchangeable with the struct it was defined over. Nothing was miscompiled by that —
the two have one representation — but a program built here that Go refuses, which is
the contract backwards.

### Language

- **The address of an array reached through a chain can be bound to a variable** —
  `p := &h.f` for an array-typed struct field, a nested one, and `r := &pool[1]` for
  an element. `p := &a` over a bare array variable worked, and handing `&h.f` to a
  *parameter* worked, since the parameter's type says what it is; a declaration has
  only the type inference to go on and that read a bare name only. The pointer
  aliases, as Go's does — writing through it is seen in the field, and a
  pointer-receiver method through it writes there too. The lifetime rules are
  unaffected: the address of a field of a *local* struct still may not outlive it.

- **A method may be called on an array-typed struct field** — `h.f.sum()` and
  `h.f.set(0, 7)` for a `type Row [2]int` field, at any depth, through a pointer to
  the struct, and in the multiple-assignment form `a, b := h.f.pair()`. The same
  method on a *struct*-typed field has always worked in both positions, so this was
  the array case alone: the chain walk reaches an array with no C value type, and the
  dispatch keyed on that type being non-empty. The field's defined name travels with
  its extents now. A value receiver is still a copy, so a method writing to one
  leaves the field alone.

  An array **element** receiver, `pool[1].m()` over a `[2]Row`, is still refused: an
  array of a defined array type is resolved to its extents, so nothing of the element
  type's name survives to hang a method on.

- **An array reached through a chain can be copied** — `x := h.f` for an array-typed
  struct field, a nested one, `z := pool[1]` for an element of an array of arrays,
  and `w := h.rows[1]`. `b := a` over a whole array variable has always been the
  memcpy Go's copy is; every longer route fell through to the type inference instead,
  which types no array operand, and reported "cannot infer a type" of a field whose
  type the program had written down. A copy through a *field* keeps the type's name,
  so it carries its method set; one through an *index* cannot, an array of a defined
  array type being flattened to its extents.

- **A defined ARRAY type carries methods**, in both receiver forms. `type Row [2]int`
  with `func (r Row) sum() int` and `func (r *Row) set(i, v int)` did not compile at
  all: an array carries no C type — its extents live in a map of their own and
  nowhere else — so nothing said which type a variable of one was, and therefore
  which methods it had. `g.set(0, 3)` was read as a package qualification and
  reported as `unknown package "g"`. The shape's name now travels with its extents.

  A **value receiver is a copy**, as Go's is. It travels as a pointer, since a
  parameter of array type corrupts unrelated code on this target, and the method
  copies from it on entry — so writing to a value receiver leaves the caller's array
  alone. Verified on hardware, which is where that ABI defect shows.

  A defined array type is also spelled by its **own name** in the emitted C now
  rather than by a minted one, which is what let the method be found: it used to emit
  as `ogo_arr_2_int_set`, a name no call site would look for, beside a duplicate
  typedef of the same `int[2]`.

  The receiver may be a variable, a package-level one, a pointer to either, or the
  written-out `(&v).m()`. Reaching one through a struct **field** or an array
  **element** is not wired up yet.

- **A function parameter may be a multi-dimensional array**, `func f(m [3][2]int)`
  or `[3]R` over a `type R [2]int`, of any rank. The one-dimensional form has always
  worked — an array parameter travels as a pointer and the callee copies from it,
  since a parameter of array type miscompiles on this target — and the helper that
  recognised one returned false for any rank above 1, so the rest were refused as an
  unsupported type. It is still the value Go passes: the pointer is how it crosses,
  not what it means.

- **An element of an array of a DEFINED slice type can be indexed.** `named[0][0]`
  over a `[2]L` for `type L []int` was refused where the unnamed `[2][]int` spelling
  of the same thing indexed twice without trouble — the chain walker recognised a
  slice element by the header's own C name and not through a definition. Every other
  way of reaching it worked (`len`, a copy into a local, a range), which is what made
  the shape look supported.

- **A composite literal whose elements are SLICES compiles** — `[3][]int{r0[:],
  r1[:], r2[:]}`, a table of rows, which is how a program states one without a heap.
  Each element rendered as a compound literal, `(ogo_slice_int){r0, 3, 3}`, and the
  target's C compiler refuses one inside an *array* initializer while accepting it
  inside a *struct* initializer — so the shape did not compile at all, though the
  host compiler takes the identical C. The array path now braces the header, as it
  already did for a string element. A slice *literal* element is unaffected: it has
  to hoist a backing array first, which is the opposite spelling.

- **A select's SEND clause carries an interface or an array element.** The blocking
  `ch <- v` handled both and the clause handled neither: an interface element took
  the raw pointer where the two words go, and an array element was bound with
  `elem tmp = arr`, which is not C. Past that, the offer helper the clause uses took
  a parameter of array type — which miscompiles on this target — and stored it with
  an assignment C does not have, where the blocking send crosses by pointer and
  memcpys. It now takes its value exactly as the blocking send does.

- **A callback held in a struct field is checked like any other callee.** `b.run =
  keep; b.run(&x)` was accepted where `f := keep; f(&x)` was refused, and stored a
  dangling pointer in a package variable — measured, `4242` read back as `32767`. The
  binder that records which function a value holds tracked variables only, so a call
  through a field consulted *no* leak summaries at all. A struct of callbacks is an
  ordinary firmware shape, so this is not a corner. Both spellings that bind one are
  covered — `b.run = keep` and `b := B{run: keep}` — and the call is judged by the
  bound function's own summaries, so a callback that does not leak still takes a
  local's address freely.

- **A long `var` declaration records what the short one always did.** `var b B =
  B{a[:]}` marked nothing where `b := B{a[:]}` marked `b` as holding a reference into
  the frame, so storing that struct, or reading the field back out of it, escaped —
  the same declaration one spelling apart.

- **Slicing a local through a chain is refused, as slicing it directly always was.**
  Only the bare `a[:]` shape was recognised as viewing this frame, so `b.arr[:]` for
  a local struct with an array field — the ordinary way a program carries a buffer
  around — was a dangling slice at every sink, and so were `m[0][:]`, `bs[1].arr[:]`,
  `p[:]` and `(*p)[:]`.

  What is being sliced decides. An array's storage is wherever the array lives, so
  slicing one reached from a local root views this frame and one reached from a
  package root does not; a slice has a backing of its own and its mark says where;
  and through a pointer the chain reaches what the pointer points at, which only the
  holder mark knows — reading the pointer's own storage instead would refuse
  `p := &pkgArray`, which is fine. The package-scope counterpart of every refused
  shape is pinned beside it.

- **Reading a reference out of a struct that holds one is refused.** `b.d = a[:]`
  for a local array `a` marks `b` as holding a reference into this frame, and handing
  `b` on was already refused — but `g = b.d` is the same slice header by another
  spelling, and it was accepted at every sink. Measured: a package variable filled
  with `11 22 33 44` read back as garbage the moment the filling function returned,
  where Go prints the four values. A pointer field, `g = b.p` after `b.p = &x`, went
  the same way.

  The mark is per *variable* and there is no per-field provenance, so the field's own
  type is what tells a reference-carrying read from a harmless one: a slice, a
  pointer or a struct field of a marked holder is refused, and a scalar field is not.
  A struct given package-level storage is not marked at all, so reading its slice
  field out stays free.

  **Every other way of getting the value out went with it**, since they were all the
  same gap: an element of a marked array (`xs[0]`, `bs[1].d`), a copy into a local
  (`s := b.d`), and the value a `range` binds. And one that made all of them
  bypassable — **a mark applied inside a nested block did not survive the block**, so
  `if c { v = s }` followed by `g = v` was accepted. The marks are monotone, so a
  scope now merges them back rather than restoring wholesale; a name the block
  *declared* still takes its mark with it, so a later sibling block's same-named
  variable inherits nothing. Eight ways of obtaining the reference against all four
  sinks — thirty-two programs — are refused.

- **A DEFINED slice type no longer bypasses the lifetime rules.** This is the
  serious one. `type L []int` and then `g = L{1, 2}` into a package variable was
  accepted — where the identical `g = []int{1, 2}` was refused — and stored a slice
  header over the *calling function's dead frame*. The program built and read back
  whatever had since been written there: measured, `11 22 33` came back as
  `32765 3 2`. Go accepts that program and prints `11 22 33`, so this was the one
  thing the no-heap rules exist to prevent, happening silently.

  **Every sink had the hole** — returning, storing in a package variable, storing in
  a package variable's field, sending on a channel, and handing to a goroutine. The
  check read the literal's type with the predicate that matches the written `[]T`
  shape and not a name defined over one, so a single word of syntax turned the whole
  escape analysis off.

  A **conversion** laundered it the same way and is closed with it: `g = L(a[:])`
  for a local `a` passed where the plain `g = a[:]` was refused. A conversion to a
  slice type is not a call — it renames the same header over the same storage — so
  the operand is followed through it, and the diagnostic still names the origin
  (`local a`) rather than the conversion. Converting a slice over *package* storage
  is unaffected, as is a conversion to a scalar or an array, which yields a value
  that refers to nothing.

  So did **declaring a local of a defined slice type**: `var s L = a[:]` recorded
  nothing about where the backing lived, because the branch that records it takes
  the written `[]T` spelling and a defined type is a name. All three initializers
  that reach it — an existing header, a conversion of one, and a literal — are now
  recorded. Every combination of the four ways to make a frame-backed slice of a
  defined type against the four sinks is refused, and slices over package storage
  still pass freely.

- **A method call may be written out through an address**, `(&v).m(args)`, the
  mirror of the `(*p).x` form already supported. It means what `v.m(args)` means — a
  value receiver copies what the pointer points at, a pointer receiver is what
  `v.m()` already takes the address for — so the shorthand is the lowering. It is
  admitted around a CALL only: `(&v)[i]` is not `v[i]` (the first is illegal Go for a
  slice `v`), so that stays refused rather than quietly accepted.

- **A method on a struct FIELD or a call RESULT of a defined type is found.**
  `g.t.F()` and `mk().F()` for a `type Celsius int` with a method `F` were refused
  with `type int has no method F` — naming a type the program never wrote, of a
  method it had declared. Reaching the same value through a local (`v := g.t;
  v.F()`) always worked, and so did a method on an element, which is what made the
  shape look supported.

  The two checks involved had only the field's or the result's **Kind** to go on,
  and a Kind is precisely what a defined type resolves *through*: `typeKind` follows
  the definition down to `int` on purpose, since that is what makes every Kind-keyed
  check work for a defined type at all. The cost is that the name — which is what
  carries the method set — is gone by then. Both checks now look the method up by
  name before reporting, and name the written type when they do report, so a
  genuinely missing member reads `type Celsius has no method nope`.

- **An array literal stands in an `append` and a channel send.** `append(rows,
  [2]int{1, 2})` and `ch <- [3]int{1, 2, 3}` were refused, on the ground that C has
  no array value for the literal to become. It has one — the compound literal
  `(T){a, b}` — and a literal of a DEFINED array type had been emitting exactly that
  in both positions all along, so `ch <- Row{1, 2}` compiled where the identical
  value written `ch <- [2]int{1, 2}` did not. The unnamed spelling was refused for
  having no name to write, and the compiler already mints that name for every
  `[][2]int` element. A call RETURNING an array still has to be bound to a variable
  first, which is what its own diagnostic asks for.

- **An array whose element is an array can be sliced.** `m[:]` over a `[4][2]int` is
  a `[][2]int` over that storage, and so is `d[1][:]` one rank further in. `[][2]int`
  was already a type a literal could make, so what was missing was the language's own
  idiom for a slice with no heap — a package-scope backing array, sliced where it is
  used — for this one element type. Every base a slice expression takes now reaches
  it: a variable, a pointer to an array, a struct field, and a row through a chain.

  The refusal rested on a belief that had stopped being true — that a slice of arrays
  has no element type C can name. It has one: the same generated typedef a `[][2]int`
  literal has always been built over, `typedef int ogo_arr_2_int[2]`, so a slice made
  by slicing and one made by a literal are one C type and interchange.

  The struct-field base was the one that did not refuse, and was worse for it. It
  named the header after the INNERMOST type, building an `ogo_slice_int` over an
  `int(*)[2]`; flexcc only warned about the pointer, so `ogo build` succeeded and
  every later use of the result was refused for a reason that named C rather than the
  program.

- **A defined type over a STRUCT is a distinct type**, which it was not. `type Loc Pt`
  over a struct `Pt` now passes, assigns, returns, is sent and compares only where a
  `Loc` is wanted, and a conversion is what carries a value across in either
  direction — `Pt(l)`, `Loc(p)` — copying the fields as any struct value does. Two
  names over one shape are two types whether or not either was defined over the
  other, so a same-shaped `Other` is refused where a `Pt` is wanted for the same
  reason.

  The rule had held for an `int` and a `string` base since the day it shipped and
  reached structs nowhere, for a reason worth naming: the check was keyed on a Kind,
  and a struct HAS no Kind — the enum names the predeclared scalars and nothing else
  — so the scalar gate could never admit one, and the exclusion read as deliberate
  because it was written down as such. Identity is decided by NAME, which is in hand
  without a Kind, so the struct case is now answered ahead of that gate rather than
  behind it. Both sides must be structs, which leaves an interface target to the
  check that owns it and a mismatch of shape to the checks that own that.

- **A variadic of INTERFACES did not compile.** `total(&gq, &gr)` for
  `total(ss ...Shape)` reached the C backend, which refused it. A concrete value
  handed to an interface parameter is wrapped where it stands — the two words the
  parameter is, the value's address and the table for that pair — and the pack did
  not wrap, storing the raw pointer where the two words go. Each element carries its
  own table, so two concrete types in one call dispatch to their own methods; an
  interface variable passed in is already the two words and is copied as it stands.

- **A variadic argument that was a VARIABLE of an aggregate type did not compile** —
  a string, a struct or a slice alike. `count(s, "ccc")` for a `string` `s`,
  `firsts(p, P{8})` for a struct `p`, and `lens(xs, pool[:])` for a slice `xs` each
  reached the C backend and drew a diagnostic about C the program never wrote. The
  pack a call builds was written as an array INITIALIZER, and the target's compiler
  takes an aggregate there only when it is itself braced — which covers a composite
  literal and nothing else. The values are assigned into the array one at a time
  now, a form it accepts for every element type.

  The earlier fix in this area (v0.26.0) reached the literal spelling only, and its
  own note says why it was missed: the tests varied the variadic's SHAPE — pack,
  spread, empty, a fixed parameter before it, a method — and used a literal for
  every argument of every one of them. Varying the shape and not the spelling is
  what left the second half standing.

- **A variadic argument is checked as the fixed parameter it stands for.** The
  checks a Kind cannot express — a defined type against its base, a value where a
  pointer is wanted and the reverse, and whether a concrete type satisfies an
  interface element — run ahead of the known-Kind guard for a fixed parameter and
  ran behind it for a variadic one. So `sum(c)` for `sum(ns ...int)` with a
  `Celsius` `c` was accepted, and the whole class of element types with no Kind —
  a struct, an interface, a pointer — was left to the C compiler, which then
  complained about C the program never wrote.

### Documentation

- **The README named one of the two shapes a method value is refused in.** It said
  "a method value whose receiver is not a package-level variable", which is one rule;
  the other is that a **value receiver** is refused wherever the receiver lives, a
  package variable included — Go copies the receiver where the value is taken and
  there is nowhere to copy to. `specs.go` had both, with their reasons, all along.
  Found by testing each claim in the gap list rather than reading it: every other
  claim there still holds. The distinguishing case, a value-receiver method value on
  a package variable, is now pinned by a spec test — which is what was missing for
  the wording to drift in the first place.

- **The lifetime paragraph now says that reading a reference back OUT of a struct
  counts too** — `b.d` is the same slice header `b` carries. That became true this
  release, and a reader meeting the refusal would not have found it described.

### Behaviour changes

- **A program that handed a local's address to a callback held in a struct field no
  longer builds**, if that callback stores it somewhere outliving the frame. It built
  before and read a dead frame afterwards. The same applies to a struct built by a
  long `var` declaration from a local's storage.

- **A program that let a chained slice of a local escape no longer builds.**
  `b.arr[:]` for a local `b`, and the rest of the chained forms, built before and
  were wrong. Move the backing to package scope, which is what the diagnostic asks
  for. The same expressions over package storage are unaffected, and slicing a local
  buffer to work on it inside the function still compiles — that is what the rule is
  careful to keep legal.

- **A program that read a reference out of a frame-holding struct no longer builds.**
  `g = b.d` after `b.d = a[:]` built before and was wrong. If a program relied on it,
  it was reading whatever later occupied the frame. The fix the diagnostic asks for is
  the same one: declare the backing array at package scope. A field of a struct that
  was never given frame storage is unaffected, and so is a scalar field of one that
  was.

- **A program that stored, returned, sent or launched a slice literal of a DEFINED
  type no longer builds.** It built before and was wrong: the header pointed into a
  frame that had already returned. If a program relied on it, it was reading whatever
  later occupied that memory, and the fix is the one the diagnostic asks for —
  declare the backing array at package scope and slice it. The same applies to a
  conversion of a frame-backed slice, `L(a[:])`, which was the other way past the
  check.

- **A program that used a defined struct type and the struct it was defined over
  interchangeably no longer builds.** Six positions changed at once — argument,
  variable declaration, return, assignment, send and `==` — in both directions.
  Nothing was miscompiled by the old behaviour, the two having one representation;
  what it admitted was a program that built here and not under Go, which is the
  contract in reverse. Write the conversion Go wants: `takePt(Pt(l))`.

- **A type ALIAS over a struct is refused along with it.** `type A = B` still parses
  as a definition — the `=` is read and discarded — so an alias over a struct is now
  two types where Go has one, exactly as an alias over an `int` already was. That is
  a false alarm rather than a wrong answer, which is the safe direction of a gap the
  README already documents; the definition form is what to write until aliases are
  implemented.

- **A variadic call that passed the wrong element type no longer builds.** A defined
  type where its base is the element, a value where a pointer element is wanted or
  the reverse, and a concrete type that does not satisfy an interface element are
  each reported now instead of being passed on — the first two silently, the rest as
  a flexcc diagnostic naming C. Go refuses all of them.

### Testing

- **The ELEMENT axis of a variadic is swept in one program now.** Twice a defect
  there has been a spelling the table never varied: first every element was an
  `int`, which has nothing to brace, and then every argument was a literal, which is
  the one thing an array initializer's braces take. Both looked whole because the
  SHAPES — pack, spread, empty, a fixed parameter before it, a method — were covered
  thoroughly and the element was not. The new case runs each element type in the two
  spellings that differed, and its output is byte-identical to the same program
  under Go.

## v0.27.0

A nil pointer dereference stops the program.

### Language

- **A nil pointer dereference panics** — `panic: nil pointer dereference`, halting the
  cog, one of the runtime checks alongside an out-of-range index or slice, a division
  or remainder by zero, a shift by a negative count and appending past a capacity.
  `--unchecked` omits it with the rest.

  It has to be a check rather than a trap the hardware springs, because address zero
  on this target is ordinary Hub RAM. Measured before the fix: a read through a nil
  pointer yielded whatever lives at 0 and the program carried on, and a WRITE stored
  into Hub address 0 — the boot area — and carried on from there too. Both silent,
  where Go panics for each. It was the last place a program that compiles here could
  mean something other than what it means in Go while saying nothing about it.

  Two emission paths needed it, and they are not obviously the same thing: the `p.f`
  shorthand, and the written-out `*p` — where the star and the name are emitted as
  unrelated tokens, so the shape is only visible before the walk.

  **A pointer to an ARRAY is the exception, and it is the backend's fault rather than
  a choice.** flexcc drops an assignment made through a pointer-to-array that came
  out of a function -- `(*guard(po))[0] = x` writes nothing at all, silently, where
  the host compiler writes -- so wrapping that dereference costs the store it was
  meant to protect. The comma form fails identically, so there is no formulation that
  leaves the write intact. `doc/ptr-to-array-through-call.c` reduces it to a dozen
  lines and is the check for when it can be lifted. Nothing else reaches that shape:
  an assignment through a call's result is refused outright, so not adding the
  wrapper is what keeps the defect unreachable.

### Behaviour changes

- **A program that dereferenced a nil pointer used to keep running.** It now stops at
  the dereference. Anything relying on reading zero from address 0, or on a write
  there being harmless, changes behaviour — which is the point, but it is a change:
  a program that appeared to work may now panic, and what it was really doing was
  reading or writing the boot area. `--unchecked` restores the old behaviour if a
  measurement needs it.

### Documentation

- **`ogo help build` listed the runtime checks and named four of six.** Cog
  exhaustion had been missing since it shipped and the nil dereference since this
  release; a list introduced as what is "on by default" reads as complete, so being
  short is being wrong. The pointer-to-array exception is named there too, since a
  reader relying on the check needs to know the one place it does not apply.

- **A defined type over a STRUCT is not distinct from that struct, and now says so.**
  Found by testing the claim rather than reading it: `type A B` with `B` a struct
  lets an `A` pass, assign, return and compare where a `B` is wanted and the reverse,
  six positions Go refuses in both directions. Over an `int` or a `string` base the
  rule is enforced, so this is a gap in the struct path, not a policy — but `specs.go`
  had said flatly that a defined type "is not the same type as what it is defined
  over", which is true of every base except the one most people will use it on.
  Nothing is miscompiled, the two having one representation; the risk is the other
  way, a program that builds here and not under Go. Documented rather than pinned by
  a test, since a test written now would agree with the bug.

## v0.26.0

Things that did not compile, and the documentation that said they did.

Six programs Go accepts were refused here, all of them found by asking a construct to
stand in every position it can rather than in the one somebody happened to write: an
interface in a composite literal, `make` over a defined slice type, a method on a
defined slice type declared the short way, a variadic of strings or of structs, and
two more in named slice types. One of the named-slice defects was a wrong ANSWER
rather than a refusal, and a channel of pointers had a payload the compiler was free
to cache — the field two cogs poll being the one word that was not marked volatile.

The pattern behind most of them is worth stating: where a construct is parameterised
by a type, the tests varied its SHAPE and not its element. Every variadic test used
an `int` element, which has nothing to brace; every array-literal diagnostic used an
`int` element, whose C name is the same in both languages. Both hid a defect that a
`string` or a struct exposed at once.

The documentation was swept against the compiler afterwards, which is how the last
few entries below arrived: a spec sentence listing three of the six positions an
array literal may stand in, a diagnostic naming a rule that had stopped being true,
and a README note repeating two claims the help had already been corrected on.

### Testing

- **The fuzzer generates defined SLICE types too**, `type L_7 []int`, and makes
  variables with them -- `var s_9 L_7 = make(L_7, 2, 4)`. This is the class four
  defects were found in by hand this week, so it is the one worth having under the
  oracle rather than under a person remembering to try a spelling. Every operation
  the slice generator performs goes through one when a variable draws it: the element
  writes, the appends, `len` and `cap`, the index reads.

  It needed `make` over a defined slice type to exist first, which is above: a
  literal would have given `cap == len` and left the append generator nothing to
  grow into.

- **The fuzzer generates DEFINED types**, `type D_3 uint8`, and declares its sized
  integer variables with them. Every operation it already performs on a sized
  variable -- the arithmetic, the compound assignments, the shifts, the unary forms,
  and the fold of an unstored expression -- now runs through a defined type as well
  as a predeclared one, checked against the oracle's own answer.

  Sized kinds are where this is worth doing: a defined type has to be read two ways
  at once, as a distinct type for identity and as what it is defined over for
  arithmetic, and the sized kinds are also where Go and C disagree about the width a
  computation happens in. Get the resolution wrong there and it shows up as a wrong
  number rather than as a compile error. Four such defects were found by hand in a
  day; this is what looks for the rest.

- **Fixed a generator crash that had always been reachable.** `genInterfaceStmt`
  multiplied a struct field by its type-switch weight and discarded the error, so a
  field large enough to overflow an int32 left the value nil and panicked the next
  evaluation -- "interface conversion: interface is nil". The VM declines to model an
  overflow rather than guess, and what it cannot predict must not be generated, so
  the type switch is now dropped instead. Found at seed 486 once the change above
  shifted the random stream far enough to reach a large field; 3000 seeds are clean
  either way now, where before that seed aborted `ogo smith` outright.

### Documentation

- **Where an array literal may stand, said correctly.** `specs.go` had it as "an
  initializer, an element, and a `range` operand", which is three of the six: it also
  stands as an argument, as a result and as the operand of an index. The two it may
  NOT stand in are an `append` argument and a channel send, and the diagnostic said
  so as "only supported as a variable's initializer" — a rule a reader would find
  contradicted by the first argument they passed. It now names the fix instead: bind
  it to a variable and use that. The README's entry is narrowed to match.

- **`specs.go` claimed type ALIASES work. They do not.** "type A = B" parses and is
  then treated as a definition -- the `=` is read and discarded, there being no alias
  flag anywhere -- so `A` is a distinct type rather than another name for `B`, and
  `var i int = a` over `type A = int` is refused where Go accepts it. Recorded in the
  spec and the README rather than half-implemented: making an alias transparent means
  threading identity through the whole type system, which is a feature and not a fix.
- **A `type` declaration must stand at package scope**; one inside a function is
  refused, "statement TypeDecl is not supported yet", where Go admits it. Now said
  out loud in both places.

  Both came out of sweeping defined types over every kind one can be defined over --
  string, pointer, func, channel, integer, struct. Those all match Go exactly, so the
  blind spot behind this release's fixes really was slice-shaped; the two gaps above
  are in the DECLARATION rather than in any kind.

### Language

- **`make` takes a defined slice type**: `var d List = make(List, n, c)` over `type
  List []int`, which Go allows and this refused. It was refused three layers deep,
  each with a message about something else -- the checker read only the `[]T` shape
  and called a type name "dynamic allocation not supported"; having learned the name,
  the bare-type-name rule called the argument a value; and the emitter's make path
  wanted the declared type to be `[]T` too. A chain of definitions works, `type Alias
  List` over `type List []int`.

  The variable keeps its OWN name as its C type rather than the slice header's, so a
  method on the type still has something to hang off -- `d.total()` works on one
  declared this way. `append` had to learn to look through a defined type for the
  same reason: it read the written name and refused.

### Examples and tests

- **`_examples/protocol`**: a framed binary protocol over the serial line, host sends
  a frame and the board answers with one. It is the first example putting `go`, a
  ring, `p2.ReadByte` and `p2.WriteByte` together, and it exists because the two
  things that make it work are not guessable from the language:

  A whole cog does nothing but read — nothing is buffered behind `p2.ReadByte`, and
  at 230400 baud a byte is 43 microseconds, less than one `printf`. And the handover
  is a RING and not a channel: a channel here is a rendezvous, so the send parks the
  reader until the far side arrives, which is exactly the pause the line does not
  wait through.

  Both are measurements rather than advice, and the README records them. Verified on
  a P2-EDGE: three frames round-trip byte for byte, one of them carrying a payload
  byte that increments `0xFF` to `0x00` — a NUL on the wire, which no text path here
  can write.

### Fixed

- **A variadic whose element is a string or a struct did not compile.** A call packs
  its trailing arguments into an array of the calling frame, and an array
  initializer wants its aggregates BRACED rather than written as compound literals --
  `(ogo_string){"a", 1}` and `(P){9}` were both refused inside the braces, the
  target's compiler naming the compound literal's own anonymous type. `count("a",
  "bb")` and `firsts(P{9})` are ordinary Go and neither built.

  Every existing variadic test uses an `int` element, which has nothing to brace,
  which is why the feature looked whole: the shapes were all covered -- pack, spread,
  empty, a fixed parameter before it, a variadic method -- and the element type was
  the one axis nobody varied. The host compiler accepts a compound literal there as
  well, so only the board answered for it.

- **A channel of pointers had a payload the compiler could cache.** The cell's field
  was declared `volatile T* val`, which qualifies what the pointer POINTS AT rather
  than the field itself — so for `chan *P` the one word two cogs poll was the one
  word not marked volatile, the opposite of what a rendezvous needs. It is
  `T* volatile val` now, and reads the same for every other element type
  (`int volatile val` is `volatile int`).

  Whether the target's compiler actually cached it is unknown and beside the point:
  the intent was wrong. The host compiler said so — "initialization discards volatile
  qualifier" — where the target's said nothing, which is the second time this week
  the stricter compiler earned its place in the suite.

- **An interface in a composite literal.** A literal put whatever was written
  straight into an interface-typed slot, where the two words `{data, table}` belong,
  so `Box{&gr}` over `type Box struct{ in Shape }` was refused -- "expected
  _struct__Shape but got pointer to _struct__Rect" -- and `[2]Shape{&gq, &gr}`
  likewise. Both are accepted by Go. A brace initializer wants its members braced
  rather than a compound literal, which is why building the value the ordinary way
  did not fit and a brace-form sibling was needed.

  Found by sweeping an interface through every position one can stand in -- variable,
  argument, result, struct field, reassignment, comparison with nil and with another
  interface, both comma-ok assertions, and a type switch over an array of them. The
  other nine were already right, and the whole set now runs on the board as a case:
  the vtable is per (concrete, interface) pair, so which position built a value
  decides which table it carries.

- **A method on a defined slice type, reached through the short form.** `d := List{1,
  2, 3}` recorded the variable as the slice HEADER's type rather than as a `List`, so
  `d.total()` had nothing to hang off and came out as `unknown package "d"` -- a
  message naming neither the type nor the method, and sending the reader after an
  import that was never there. Every other way of making one always worked (`var d
  List = make(...)`, `var l List = back[:]`, `var v List = List{...}`, package
  scope), so the same program was accepted or refused depending on which spelling
  introduced the variable. Go accepts them all, and now so does this.

- **The README repeated two claims the help had already been corrected on**: that
  `ogo run` "sets a precise 200 MHz clock", and that `-f` is "the key part" of
  reading a board's output. Neither is true -- a compiled program sets its own clock,
  and the baud is the whole fix -- and the note is rewritten around what was
  measured. It was missed when the help was audited because the audit read the
  Status section rather than the whole file.

- **Four more defects in a named slice type**, all one cause: a defined type was read
  by the name written rather than by what it is defined over, so every table keyed on
  the slice header's own C name missed it. Over `type List []int`:
  - `var l List` with no initializer emitted `List l = 0;`, a scalar assigned to a
    struct, which the C backend refuses outright — **a variable of a named slice type
    could not be declared without an initializer at all**.
  - `Box{List{1, 2, 3}}` emitted `Box b = {{1, 2, 3}}`, filling the header's own
    pointer, length and capacity with 1, 2 and 3. **A silent wrong answer**, like the
    v0.25.0 one it is kin to.
  - `b.in[0]` was refused, "cannot index b.in", for a struct field Go indexes.
  - `l == nil` emitted `l == 0` against a three-word header, which the host compiler
    refuses and the target's miscounts.

  Found by sweeping six literal kinds against eight syntactic positions, after the
  v0.25.0 fix showed that a construct correct in one position can be broken in
  another. All 48 cells now agree with Go, bar one that is a lifetime refusal by
  design. `make(List, n)` remains refused and is listed in the README — it needs the
  checker to accept a type NAME where it looks for `[]T`, which is a change of a
  different size.

## v0.25.0

Talking to the hardware, and to whatever is on the other end of the wire.

A P2 program could drive an analog output and not read one, could stream text at a
host and could not be told anything by one, and ran at whatever clock the C backend
happened to pick. All three are closed: the ADC half of the smart-pin vocabulary and
the pin drive strengths that let an input be read at all, `p2.ReadByte` and
`p2.WriteByte` for the serial line in both directions and in binary, and `ogo build
--clock` for the frequency. A binary request/response protocol — a frame in, a frame
out, checksummed — now runs on a P2-EDGE, which is the thing none of these pieces
could do alone.

One miscompile, and it was found by testing a sentence in the README rather than by a
test: a literal of a named slice type, in the one spelling of five that names the type
twice, wrote its elements into the slice header instead of into storage. Auditing the
rest of what this project claims about itself — every line of `ogo help`, then the
README, then `specs.go` — turned up that bug, a second one in the diagnostics, a flag
that was documented and refused, and five sentences that were simply false. The
sections below say which.

### Language

- **The ADC half of the smart-pin vocabulary**, mirroring the DAC set that was
  already there: input ranges `p2.ADC1X` through `p2.ADC100X`, sampling modes
  `p2.ADCSample`, `p2.ADCSampleExt` and `p2.ADCScope`, and the internal references
  `p2.ADCGround`, `p2.ADCSupply` and `p2.ADCFloat`. Analog output could be written
  and analog input could not, which left half of a measuring instrument unreachable.
  The converter is ratiometric, so a raw count means nothing on its own -- read the
  two references and scale between them, which is what those are for, and neither
  needs a wire. Verified on a P2-EDGE: a floating pin read 1647 mV, mid-rail to three
  digits.

  `ADCSample`'s X argument is a sample period of 2^X clocks and **is usable to 13 and
  no further**. Up to there the doubling is exact; at 14 and 15 every reading is 0 and
  above that it is noise, whatever the Y register says. Nothing reports the overrun,
  so the number is in the docs. At X=13 the mode gives about 10640 counts between the
  references, a little over 13 bits, for 8192 clocks.

- **The pin DRIVE strengths**: `p2.DriveHigh15K` through `p2.DriveHighFloat`, the
  current-source variants, and the `DriveLow` mirrors. They are what a digital INPUT
  needs, which is not obvious from the name: the P2 has no pull-up bit and nothing
  called one, so **a pull-up is a weak HIGH drive together with a floating LOW one**
  and a pull-down is its mirror. Reading a switch was possible before only if
  something external held the pin, and a pin held by nothing does not read a stable
  anything -- which is a poor way to learn the state of a stop button.

	p2.PinFloat(pin)
	p2.WritePinMode(pin, p2.DriveHigh15K|p2.DriveLowFloat)
	p2.PinHigh(pin)   // a weak 1 a switch to ground can overpower

  Verified on a P2-EDGE at both 15K and 150K: the pulled-down pin read 0 where the
  same pin left floating read 1.

- **`p2.ReadByte(timeout)` reads from the serial line** -- the first way IN. Every
  one of the two dozen intrinsics was output or pins or time, and the three print
  built-ins only write, so a program could stream measurements at a host and could
  not be told anything by one. A command protocol, which is what a host talking to
  an instrument is, could not be written at all.

  It returns the byte as 0..255 or **-1** if the wait ran out, so a caller tests for
  a negative. A timeout of zero waits forever. They are BINARY milliseconds, 1/1024
  of a second rather than 1/1000, the toolchain dividing the clock by a shift -- a
  wait measures about 2.4% short of what its number says, which is fine for a
  protocol timeout and not fine for keeping time.

  **Nothing is buffered behind it**, and that is the governing fact rather than a
  caution. Measured on a P2-EDGE at 230400 baud: a loop reading into an array caught
  all eight bytes of `PING\rOK\r` in order, and the same loop with one `printf` per
  byte caught four of them -- silently, with nothing reported anywhere. A program
  that must not miss a byte gives a cog to reading and to nothing else.

  And it must not hand them over on a **channel**, which is the obvious thing to
  reach for: a channel here is a rendezvous, so the send parks the reader until the
  far side arrives, and the line does not wait. Measured, that loses every byte of
  the next two commands while the worker prints the answer to the first. The handover
  is a single-producer/single-consumer ring -- the reader only stores and bumps head,
  the worker only reads and bumps tail -- which took all of `PING\rSTATUS\rGO\r`
  where the channel version took one command and two fragments.

- **`p2.WriteByte(b)` puts a byte on the serial line exactly as given**, which no
  other path here will do. It is what a protocol carrying anything but text needs,
  and it pairs with `p2.ReadByte` below: without both, a packet could be received and
  not sent.

  The two near misses are why it exists, and both corrupt silently. `printf("%c", b)`
  writes a RUNE, so everything from 0x80 up goes out UTF-8 encoded as two bytes and a
  length field of 200 becomes 195 136. C's `putchar` looks right until a byte happens
  to be 10, which it TRANSLATES into 13 10. Measured on a P2-EDGE: this wrote 1..255
  as exactly those 255 bytes where `putchar` wrote 256. A frame of `AA 04 0A C8 AA 0D`
  plus checksum -- chosen to contain both traps -- arrived byte for byte.

- **`p2.SetBaud(n)`** sets the baud rate of the link `print`, `println` and `printf`
  go out on, mapping to the backend's `_setbaud`. The loader leaves it at 230400,
  and a host expecting another rate had no way to ask for one -- which ruled out
  talking to anything with a fixed protocol speed. The host must be reading at the
  new rate by the time anything is written.

- **`printf` takes flags, a width and a precision** -- `%6.2f`, `%-8s`, `%+05d`,
  `%.3s`. They were rejected outright before, so `%.2f` -- printing a number to two
  decimals -- could not be written at all, and the error said "unknown formatting
  verb %." as though the trouble were the verb. They mean what they mean in `fmt`,
  and for a string the width and precision count RUNES rather than bytes, so `%.1s`
  of `"héllo"` is `"h"` and never half a character.

  Two flags are refused, because the C backend ignores them and printing something
  narrower than asked for is worse than saying so: `#`, which would write a base
  prefix, and `0` on a float, which would zero-pad. `0` on the integer verbs works,
  so `%05d` is fine. Both are the backend's, not the language's --
  `doc/printf-flags-ignored.c` measures them, and the refusal goes when that comes
  back clean. The `%*d` forms, which take a width from an argument of their own,
  stay unaccepted: the count of verbs is what pairs each one with an argument to
  type-check it against.

### Fixed

- **Fixed a miscompile of a literal of a named slice type.** `var l List = List{10,
  20, 30}` over `type List []int` wrote the elements into the slice header's own
  fields, so `len(l)` answered 20, `cap(l)` 30, and `l[0]` read whatever lives at
  address 10. A brace initializer cannot fill a slice -- it is a header pointing at
  storage, and the literal has to put the elements somewhere first.

  Only that one spelling was wrong. `l := List{...}`, `var l = List{...}` with no
  type written, a literal passed as an argument and one at package scope all took
  other paths and were always right, which is how it lasted: the broken form names
  the type twice. Found by checking a README claim rather than by a test, and the
  regression case now covers all five positions.

### Diagnostics

- **Diagnostics naming an array type no longer spell it in C.** Five of them reported
  the element as the emitted C holds it -- `[2]uint8_t` for a `[2]byte`, `[2]int32_t`
  for a `[2]rune` -- naming a type that does not exist in this language, and one
  managed both spellings in a single message: `cannot use a [2]int literal as
  [2]uint8_t`. The helper that renders a type in OctoGo's spelling already existed;
  those messages simply did not call it. (`byte` and `rune` are aliases here as in
  Go, so the `uint8`/`int32` now printed name the same types; Go tracks which
  spelling you wrote and says `[2]byte`, and this does not.)

### Tooling

- **`ogo build --clock`** picks the system clock, which was not selectable at all.
  Programs ran at 160 MHz because that is what the C backend falls back to when a
  program asks for nothing -- a 20 MHz crystal times eight, a round multiplier rather
  than any limit of the part. Verified on a P2-EDGE: 160061416 Hz by default,
  180068584 with `--clock 180MHz`, 200075240 with `--clock 200MHz`.

  It takes plain Hz or a suffix (`--clock 200MHz`), and applies to `ogo run` and
  `ogo test` too -- a test binary should take the clock the program it tests ships
  with, since running tests at another speed is how a timing bug hides. `--xtal`
  states the crystal when it is not the usual 20 MHz; nothing can ask the board, so
  an unstated crystal is believed. A frequency the crystal cannot make **exactly** is
  refused rather than rounded to the nearest it can: every wait, baud rate and sample
  period is scaled by this number, and a board running one percent fast reports
  nothing at all. Above ~200 MHz is refused as well, that being the fastest confirmed
  here and above the part's rating -- a P2 will go faster, but a compiler should not
  overclock one because a number was typed.

  Doing it at BUILD time is what keeps the console readable: the backend derives the
  serial divisor from a clock it can see, where a run-time change would leave
  everything written before the baud was re-set as line noise.

- **Fixed: `ogo fmt -exclude` was documented but refused.** Only `--exclude` worked,
  so following `ogo help fmt` got `unexpected flag: -exclude`. Both spellings are
  accepted now, as `--release`/`-release` already were on `ogo build`.

### Documentation

- **Fixed: `ogo run --help` said it "sets a precise 200 MHz clock".** It does not and
  never did. The loader is passed a `-f` frequency, but a flexcc-compiled program
  sets its own clock as it starts, so `-f` does not decide what it runs at -- the
  same binary reports 160061416 Hz whether loaded with `-f 200000000` or with no `-f`
  at all. The frequency is the build's to choose, which is what `--clock` is for.

- **Corrected help.** Every command's help was read against what the tool does, after
  two claims in it turned out to be false. Three more were:
  - `ogo smith` said "generation is not yet reproducible from a seed". It is, and has
    been: the same `-seed` writes a byte-identical program. The note survived the fix
    that made it wrong, and it is the kind that costs real work -- it tells you not to
    bother re-running the seed that failed.
  - `ogo loadp2` said a passthrough load leaves the P2 "on its imprecise internal
    oscillator" so output is "garbled at every baud", and prescribed `-f 200000000 -b
    230400`. Only the baud matters: measured, the same binary prints cleanly with `-b
    230400` whatever `-f` says, and rubbish without it whatever `-f` says. loadp2
    reads at 115200 where an ogo program writes at 230400, and the program is on the
    crystal PLL either way because it sets its own clock.
  - `ogo fmt` said "the formatted result is compared and nothing is written", which
    reads as though it prints nothing. It prints the formatted source, as gofmt does.

  What the help gets right was checked too, not assumed: the binary naming, `-c`
  leaving `<pkg>.test.binary`, the 0/1 exit status, and each of the five documented
  runtime checks panicking on the board with the message it advertises.

## v0.24.0

Types this compiler could not tell apart, and a handful of wrong answers nobody was
looking for.

`int` and `int32` shared one kind, and so did a defined type and the type it is
defined over, so nothing here could tell a `Celsius` from an `int` or refuse `var y
int32 = x`. Both are types of their own now, and `var x = expr` — which carried no
type at all, where `x := expr` has always inferred one — is type-checked like its
twin. `specs.go` had required those conversions from the start, so this is the
checker catching up to the spec rather than a change of rule; it is also why this
release refuses more programs than any before it, all of them programs Go refuses
too.

Interfaces were wrong from the other end. Two of them compared equal when they held
different pointers, silently, because an interface is a struct with no fields here
and the struct-equality helper compared nothing at all. And nil was not an interface
value in any position except the one everybody writes, `var i I`, which is exactly
why the gap held for so long.

Most of the rest was found by running ordinary Go-shaped programs under Go and under
this compiler and diffing the bytes rather than the exit status: a defer inside a
branch that never ran, printing part of itself from arguments that were never
written; a value inferred from `1 + v` taking the type of the literal and truncating
an int64 to 1; and, on hardware, the two backend faults behind every 64-bit shift by
a variable count.

### Language

- **`int` and `uint` are types of their own**, distinct from `int32` and `uint32`
  even though all four are 32 bits wide here — Go's rule, and the one the checker
  was missing. `byte` and `rune` are the two exceptions and stay aliases, being the
  same type twice named in Go, so they mix with `uint8` and `int32` without a
  conversion. An untyped constant still goes anywhere it fits, so `var x int32 =
  42` needs nothing written.
- **A rune literal defaults to `rune`**, where an integer literal defaults to
  `int`: `x := 'a'` is a `rune` and `%T` says `int32`, as in Go. It used to be an
  `int`.
- **A constant written through a conversion is a TYPED constant**, and types what
  it is combined with. With `const one = int32(1) << 16`, `50 * one` is an `int32`
  and `scale := 50 * one` declares one. The conversion's type used to be dropped
  as soon as it was folded.

### Fixes

- **`var x = expr` gave the variable no type at all**, where `x := expr` -- the
  same declaration in Go -- infers one. Every check keyed on a type was therefore
  skipped for such a variable: a `bool` was accepted where an `int` was wanted, a
  `string` likewise, `if n {}` compiled for an integer `n`, and the same held for a
  package-level `var`. The two forms now share one inference, so a `var` without a
  written type carries exactly what a `:=` would give it -- a scalar type, a
  pointer, a named type with its methods, a composite literal's element type, or a
  function's signature.
- **A defined type is a type of its own**, distinct from the type it is defined
  over: with `type Celsius int`, an `int` goes into a `Celsius` only through a
  conversion, and the reverse likewise. The two shared a Kind here -- which is what
  makes every Kind-keyed check work for a defined type at all -- so nothing could
  tell them apart, and `var i int = c` compiled. Checked now in the eight positions
  a value meets a written type (declaration, assignment, argument, return, field
  assignment, struct literal, send, and both operands of an operator), and two
  defined types over one underlying type are two types.

  It answers only where the value's type is KNOWN. A range value and a method
  result carry no type name, so those go unchecked rather than misreported: `for _,
  w := range ws` over a `[]Word` yields a `Word` that the checker cannot name, and
  reading that silence as "int32" would refuse `t += w` for a `Word` t -- a value
  of exactly the right type. A field read is named, its type being written down in
  the struct. Still unchecked for the same reason: an element assignment and a
  switch case, whose destinations carry no name either.
- **A slice from `make` carries its element type.** It was the one container that
  did not: a composite literal writes its element type in its own brackets, which
  was read, and `make` writes it in an argument, which was not -- so `xs :=
  make([]int32, 3); xs[0] = n` for an `int` `n` compiled, whichever way `xs` was
  declared. Writing `var xs []int32 = make(...)` was always checked.
- **An interface case reached through embedding is answered rather than skipped.**
  `case N:` in a type switch and the assertion `r.(N)` ask which concrete types
  satisfy both interfaces, and asked it with a lookup a PROMOTED method is
  invisible to. A `sensor` embedding a `base` takes `v()` from the base, so it did
  not count as implementing `R`, no candidate was left to test, and the test became
  a constant false -- the case skipped and the assertion answering no, silently,
  for a value that satisfies both.
- **A type assertion accepts an expression operand** in both forms, `p, ok :=
  rs[i].(*A)` and `p := b.r.(*A)`, where only a name worked before. The operand is
  bound once, so one with a side effect is evaluated once; in the one-value form
  the binding goes to the statement prologue, which is carried into a loop body, so
  an operand that changes per iteration is bound per iteration.
- **A type switch may switch on any interface expression**, not only on a name:
  `switch t := shapes[i].(type)` is how a dispatch loop is written, and an index or
  a field operand used to be refused -- with a message that named neither the limit
  nor the workaround. The operand is bound to a temporary, which also makes it
  evaluated exactly once however many cases test it, as in Go.
- **Two interface values compared equal when they were not.** An interface is a
  struct here and was registered as one with no fields -- its words are the data
  pointer and the table, not anything the source declared -- so the struct-equality
  helper compared nothing and returned whatever was in the return register. Two
  interfaces holding different pointers came out equal, silently. They now compare
  by dynamic type and value, as Go does.
- **nil written into a FIELD works**, for the two types whose nil is a whole struct
  rather than a word: `h.s = nil` for a slice field and `h.i = nil` for an interface
  one each emitted `= 0`. Assigning nil to a plain *variable* was right, which is
  what hid it -- the branch that knew about nil asked only about a bare name.
- **nil works as an interface value.** `i == nil`, `i = nil` and `return nil` from
  a function returning an interface each failed to compile, in three different
  ways; only `var i I` with no initializer was right, which is why the gap held --
  the common spelling of the zero interface was the one that worked.
- **A constant that fits an unsigned int but not a signed one no longer widens to
  64 bits.** `0xFFFFFFFF` and anything else above 2^31 was written with an `LL`
  suffix, which made `m ^ 0xFFFFFFFF` for a `uint32` `m` a `long long` -- and the
  target's C compiler refuses the `printf` that feeds, so the build failed outright
  with "Bad number of parameters in call to `_basic_print_unsigned`". It was never a
  wrong answer, but it was a build that only failed on a board: gcc accepts the same
  C, so nothing off-target saw it. Such a constant now carries a `U` suffix and
  stays 32 bits wide.
- **A defer inside a branch that never ran still printed part of itself.** A defer
  written in an `if` is replayed under a runtime flag recording whether the branch
  executed, and the flag was written as a statement PREFIX -- `if (flag) f(...);`
  -- on the assumption that a call is one C statement. `println` of several
  arguments is one `printf` per argument, so the flag guarded the first and let the
  rest run: a branch that never executed printed the tail of its deferred `println`
  from capture temporaries that were never written, producing a bare ` 0` line out
  of nowhere. The flag now opens a block.
- **A value inferred from a mixed-type expression took the type of the FIRST
  operand**, so an untyped constant written on the left named a type the
  expression does not have and the value was truncated to fit it: `b := 1 + v` for
  an `int64` `v` was declared `int` and printed `1` instead of `1099511627777`,
  `d := 2 * f` dropped a `float64`'s fraction, and `w := 1 + u` wrapped a `uint32`
  past 2^31 to a negative. Written the other way round each was already correct,
  which is why no test had caught them.
- **A composite literal's values were checked against nothing.** Field names, the
  two forms not being mixed and the value count were all checked; the values
  themselves were not, so `S{f: true}` put a `bool` in an `int32` field and
  compiled. They are now checked against the field's type, and a constant is
  range-checked against it too.

- **A 64-bit shift by a variable count was miscompiled on the target**, and is
  fixed. `v << n` on an `int64` or `uint64` with a count that is not a compile-time
  constant came back wrong on a P2 for every count, and `(v << 62) >> n` could
  panic with "negative shift amount" for a count of 3. Two backend faults were
  behind it, neither about shifting: a cast to a 64-bit type applied to a 64-bit
  expression (the left-shift helper's `(int64_t)((uint64_t)v << n)`, which is why
  the right shift was right all along), and an argument narrower than an `int64_t`
  parameter not being widened when another argument at the call is a 64-bit
  expression, so the callee read the count's high word out of the frame. Both are
  routed around; `doc/shift64-by-variable.c` is the reproducer for each.

  It had been broken since 64-bit integers shipped. A run case did shift an `int64`
  by a variable, but only by a count past the width, so the guard returned before
  reaching the fault — the shape was covered and the path was not.

### Known issues

- **Two more backend optimizer defects**, found by widening the on-board fuzzer
  sample to 400 seeds: seeds 74 and 323 compute the wrong answer on a P2 and the
  right one on the host, so the emitted C is correct and the target's compiler is
  not. Both predate the release that found them, and `-O0` corrects both, so both
  are the optimizer. They are not the same fault, and only one is still open
  upstream:

  - Seed 74 is a **division by a constant** miscompiled next to a never-taken call,
    reduced to 25 lines in `doc/const-divide-miscompile.c`. spin2cpp master already
    computes it correctly, so what would clear it here is regenerating
    `internal/flexcc` once a release carries the fix.
  - Seed 323 is an **unwritten local array element meeting a general multiply**,
    reduced to eight lines in `doc/array-multiply-miscompile.c`. It is wrong on
    master too, so it is live upstream. It is close kin to flexprop issue 103 and
    strictly simpler than that one -- no call and no global -- and the #103 fix does
    not cover it: master corrects #103's reproducer and leaves this one wrong.
    Reported upstream as
    [flexprop#105](https://github.com/totalspectrum/flexprop/issues/105).

  No affordable flag covers either: `-Ono-regs` corrects seed 74 but costs 68% more
  code and does not correct 323, and eleven other passes turned off individually
  correct neither. See the `smithSeeds` comment in `internal/octogo/board_test.go`.

### Behaviour changes

- **Mixing `int` with `int32` (or `uint` with `uint32`) now needs a conversion**,
  in all eleven positions where a value meets a type: a declaration, an
  assignment, an argument, a return, a binary operation, a comparison, an element
  or field assignment, a send, a case, and a composite literal. Every such program
  was refused by Go already; none of them computed a wrong answer here, `int`
  being 32 bits, but a program that compiles here is meant to compile in Go.
  `specs.go` has required this from the start — "explicit conversions are required
  when different numeric types are mixed" — so this is the checker catching up to
  the spec rather than a change of rule.
- **A composite literal with a value of the wrong type is refused**, where it used
  to compile and write the value's bytes into the field.
- **A variable declared `var x = expr` is type-checked**, where it used to be
  checked nowhere. Programs that passed such a variable to a parameter of another
  type, or used an integer one as a condition, were accepted and are now refused --
  as Go refuses them, and as the `:=` form here already did.
- **An element of a slice from `make` is type-checked**, where it used to be
  checked only when the variable was written with its type.
- **Mixing a defined type with the type it is defined over now needs a
  conversion**, in the eight positions listed above. Every such program was refused
  by Go already; none computed a wrong answer here, the two having one
  representation.

## v0.23.0

A standard library, a formatted print, and an example that is also a test against Go.

`strings` is the first library code here that is neither a hardware wrapper nor a
test harness, and it is written in OctoGo. `printf` joins `print` and `println`, with
`%T` — the verb worth having — answered at compile time for everything but an
interface, whose vtable now carries the name of the type it was built for.
`_examples/life` imports nothing at all and is the same program in Go: the tests
perform the two substitutions that make it one, run the twin under `go run`, run this
one on a real P2-EDGE, and require the same bytes from all three.

Running the same program under Go is what most of this release was checked with, and
it is what found most of it. `append(s, xs...)` had been accepted with its ellipsis
ignored since the day `append` shipped. A string literal was passed through to C on
the belief that the two languages share their escapes, which they do until `\xff` is
followed by a `b`. `println` of a struct printed a garbage integer where Go refuses
the program. And a method promoted from an embedded field could be called but could
not satisfy the interface it was written for.

### Language

- **`printf` is a built-in**, beside `print` and `println`. It writes its arguments
  under the control of a format and formats as `fmt.Printf` does — `%d %x %X %s %t
  %f %c %v %T %%`, no flags or width yet. The format must be a CONSTANT string:
  there is no heap to build one in, and a format known at compile time is what lets
  every verb be checked against its argument where the call is written rather than
  going wrong on the board. A wrong verb, an unknown verb and a verb count that does
  not match the argument count are each refused there.
- **`%T` prints the type**, which is the verb this is really for. For everything but
  an interface it is a compile-time constant and costs nothing at all. For an
  interface it is the dynamic type, read from the value: each vtable now leads with
  the name of the type it was built for, so the answer is one pointer away and is
  exact. A type prints unqualified — `Celsius`, where Go prints `main.Celsius`,
  there being no package clause here — and an interface holding nothing prints
  `<nil>`, as in Go.
- `%v` prints what `println` prints, by calling the same code rather than restating
  it: `[1 2 3]` for a slice, `true` for a bool, the shortest form for a float. Not a
  pointer, a func value, an interface or a struct — `fmt` prints `<nil>` for a nil
  one where the built-in `println` prints `0x0`, and `&{1 2}` for a pointer to a
  struct. `printf` is `fmt`'s function, so rather than print a third thing that is
  neither, `%v` declines those and says that `%T` answers for the type.
- Each verb renders as `fmt` does rather than as C does, where the two differ.
  `%x` of a negative integer is a sign and a magnitude, `-ff`, not the two's
  complement `ffffff01` C prints for the same value, and `%c` writes the UTF-8
  encoding of the character an integer names rather than one byte of it.

- **`append(s, xs...)` works.** The spread form parsed and type-checked from the day
  `append` shipped, and its ellipsis was then IGNORED: the whole slice was emitted
  where one element belonged, so both C compilers refused the result. It was a build
  break rather than a wrong answer, but it was a build break in C the user never
  wrote. A slice of the same element type spreads, and — as in Go — a **string
  spreads onto a `[]byte`**, `bs = append(bs, "hi"...)`. The source and the
  destination may overlap, so `append(s, s...)` means what it means in Go.
  The two-result form spreads too, and is all-or-nothing: either the whole spread
  fits or none of it is appended, `ok` being one bool for the call.

### Standard library

- **A `strings` package**, the first library code here that is neither a hardware
  wrapper nor a test harness. It is the allocation-free part of Go's: `Compare`,
  `Contains`, `ContainsAny`, `ContainsRune`, `Count`, `Cut`, `CutPrefix`,
  `CutSuffix`, `HasPrefix`, `HasSuffix`, `Index`, `IndexAny`, `IndexByte`,
  `IndexRune`, `LastIndex`, `LastIndexByte`, `TrimPrefix`, `TrimSuffix` and
  `TrimSpace`. Each either answers a question about a string or returns a SUBSTRING
  of one, which costs nothing — a string is a pointer and a length, so a slice of it
  points into the same bytes. What is absent is what allocates: `Split`, `Join`,
  `Repeat`, `Replace`, `ToUpper` and the rest need somewhere to put a string that
  did not exist before. `Builder` is how a program makes one.
- It is **written in OctoGo**, compiled like any other package. Nothing in it is an
  intrinsic and nothing in it is C, which is as much the point as the functions are:
  a standard library a language cannot express is a standard library written in
  something else.
- **`EqualFold` is deliberately absent.** Go's folds Unicode, not ASCII, and an
  ASCII-only one would differ on the inputs nobody tests. A function that is nearly
  Go's is worse than one that is missing, because it compiles. `TrimSpace`, by
  contrast, trims what *Unicode* calls white space — a short, closed list — so it is
  exact rather than an approximation.
- Checked by running the same program under Go and comparing the bytes
  (`TestStringsMatchesGo`, `TestOnBoardStrings`), on the arguments where a plausible
  implementation and a correct one part company: an empty needle, a needle longer
  than the haystack, overlapping matches, a multi-byte rune, invalid UTF-8, and the
  white space that is white space only to Unicode.

### Examples and tests

- **The fuzzer generates interfaces.** It generated none at all before, which meant
  the newest and least-exercised part of the compiler was the one part `ogo smith`
  could not reach. Every generated struct now implements one fixed-name method, so a
  single interface type is satisfied by all of them — that is what makes the dispatch
  DYNAMIC to the compiler while staying static to the generator, which is what an
  oracle fuzzer needs to predict the answer. Each generated interface statement binds
  the interface to a struct variable and then reads the same field back three ways:
  a plain call through the vtable, a type assertion with the call on its result, and
  a type switch with one case per concrete type — so the cases that must NOT be taken
  are exercised as well as the one that must. All three have to agree, and the VM
  knows what they agree on.

- **`_examples/life`** — Conway's Game of Life, and the first example that imports
  nothing at all: no pin, no cog, no intrinsic, just arrays, structs, methods and
  loops. Give the source a package clause and spell `printf` `fmt.Printf` and it
  compiles as Go, which the tests do not take on trust — `TestExampleMatchesGo`
  performs exactly those two substitutions, runs the twin under `go run`, runs this
  one through the compiler, and requires the same bytes out of both.
  `TestOnBoardExample` makes the same comparison with a real P2-EDGE standing in for
  the host, and `TestExampleTwinIsGofmtClean` requires the twin to be gofmt-clean,
  so the example reads as Go rather than merely computing what Go computes.
- **Every example is now built by `go test ./...`**, with the real backend and to
  the standard every target build is held to: a successful build must also be
  silent. Nothing compiled them before — the run corpus is its own table, and the Go
  tool skips a directory named with a leading underscore — so an example that
  stopped building would have been found by a reader.

### Fixes

- **An embedded type's method satisfies an interface**, as it does in Go. It always
  satisfied a direct call — `b.get()` reached the embedded `A`'s `get` — while the
  interface check read the type's OWN methods only, so one method-set question was
  answered two different ways: a method you could call was not a method you could put
  behind the interface it was written for. Both the checker and the emitter had their
  own copy of the check and both now resolve through the embedding chain, breadth
  first as Go promotes. The vtable thunk is where it shows: a promoted method takes
  the EMBEDDED sub-object as its receiver, not the whole struct, so the thunk walks
  the field path in.

- **`ogo fmt` tightens a binary operand inside a multi-argument call**, as gofmt
  does: `f(a+b, c)` where `f(a + b)` keeps its spaces. That reads like an
  inconsistency and is the rule — gofmt raises its expression DEPTH for an argument
  list of more than one argument, and at depth the add- and mul-level operators
  render tight. A comparison and a logical operator stay spaced at any depth. It is
  the same rule `ogo fmt` already applied inside a subscript, now applied where it
  is met far more often; `_examples/life` had been written around it and is spelt
  naturally again.
- **A unary operator is no longer tightened by that rule.** `&` and `*` and `-` are
  mul- and add-level operators AND unary ones, so a purely symbolic test dropped the
  space after the comma in `f(&a, &b)`. Latent in the subscript rule since it
  shipped; a subscript rarely holds an address.
- **A float literal ends an operand.** `isOperandEnd` had no case for one, so the
  `/` in `10.0/4.0` was not recognised as a division.
- **A string literal is decoded and re-quoted for C** rather than passed through.
  Go and C share the common escapes and part company on the rest, and the
  passthrough was wrong wherever they do: C's `\x` has no length limit, so `"a\xffb"`
  read there as an `a` and ONE escape of value `0xffb` — a compiler warning, a
  two-byte string, and a program that could not then find its own `b`. Go's
  `"\u2028"` is three UTF-8 bytes here and a universal character name there.

### Behaviour changes

- **The `ok` of a two-result `append` is a `bool`.** It was emitted as an `int`, so
  `println(ok)` printed `1` where a type assertion's `ok` prints `true`. The checker
  had always typed append's `bool` (`var b bool = ok` was accepted); only the
  emitter disagreed. Code that stored it
  in a variable is unaffected; code that printed it sees `true`/`false` now.
- **`println` of a struct is refused.** It used to compile and print the struct's
  first word as an integer — a garbage number, with nothing said. Go rejects the
  same program (`illegal types for operand: print`), so this is one more place where
  a program that compiles here means what it means in Go.
- **A pointer, a func value and an interface print as an address**, as Go prints
  them, the interface as its two words `(0x0,0x0)`. They used to print as a signed
  decimal, or — for an interface — as only the first of the two.

## v0.22.0

Interfaces, taken as far as a program written in Go would expect them to go.

`any` is spelled `any`. An interface may be written where a type is wanted rather
than declared with a name. One may embed others. A type switch case may name an
interface, and so may an assertion — both matching on the METHOD SET, which the
whole-program view turns into a list of table comparisons the compiler writes out.
One interface value assigns to a variable of another when the methods allow it, and
an assertion is a value like any other, so a suffix applies to it where it stands.

Almost all of it came from one reader's test programs, written the way Go would be
written and then run here. That is a better generator of work than a backlog: each
failure was a place where the language stopped short of what someone reasonably
expected, and two of them were not the gaps they appeared to be. `println(v.foo())`
on a method with no results COMPILED, printing an extra line per call, because the
emitted C passes a void expression to printf — which gcc refuses, so no host test
could have seen it, and the target's compiler accepts. And
`switch x := v.(type); x {` compiled too, which Go rejects outright; it gave the
right answer, which is the worst way for that to be wrong.

The one to be careful about is interface WIDENING. An interface carries a pointer,
and on a target with no heap the lifetime rules are what keep that pointer honest —
so widening must not become the way to launder one into a package variable. It does
not, but making it so needed a second fix: a type switch binds a NEW NAME to what it
switched on, and storing that name is storing whatever the operand was, which the
leak summary did not follow.

### Language

- **A suffix may be applied to a type assertion's result where it stands**,
  `e.(*P).foo()`, `e.(*P).n`, `e.(*P).xs[i]`, and each of the writable ones as an
  assignment target, `e.(*P).n = 1`. Interface targets too, `e.(T).foo()`.

  All of them used to be `type any has no method foo` — the assertion's Selector
  carries a type rather than a field name, so it was not counted and the suffix was
  read against the OPERAND's type. It is checked against the asserted type now, and
  emitted by binding the assertion to a temporary so the rest has a base to apply
  to, which is what the interface form already did for its own value.

- **An interface value may be assigned to a variable of another interface type**,
  `var e any = z` — widening, which Go allows when the target's method set is a
  subset of the source's. It works wherever a value can stand: a variable, an
  argument, a result and a package variable. The other direction is what an
  assertion is for, and narrowing is still refused with Go's message.

  It is the same two words — the data pointer unchanged beside the table for the
  target — so it is the rebind the type switch's binding and the assertion already
  make.

  **The lifetime rules see through it.** An interface carries a pointer, and
  widening must not become the way to launder one into a package variable, so
  provenance travels with the value. That needed one more thing: a type switch BINDS
  a new name to what it switched on, and storing that name is storing whatever the
  operand was, which the leak summary did not follow. `switch x := p.(type)` then
  `global = x` was silently accepted; it now reports at the call site, exactly as
  storing the parameter itself does.

- **An interface may EMBED another**, `type Z interface { T; U }`, taking its
  methods as its own. Two embedded interfaces may declare the same method, which
  stays one method — a vtable has one slot per name — and the embedded name may be
  declared anywhere in the package, before or after.

  The grammar's `MethodSpec` gains the bare-name form,
  `identifier [ "(" … ] `, which left-factors: the parenthesis is what tells a
  method from a name standing alone, and the regenerated parser reports the same
  eight ambiguities as before, none new.

  Embedding a type that is NOT an interface is Go's type-constraint syntax, which
  belongs to generics and is refused. An interface that embeds itself, directly or
  through others, is `invalid recursive type` — the existing cycle pass stops at an
  interface on purpose, since one is a fixed size whatever it carries, but embedding
  is about the method set rather than the size.

- **A type switch case may name an INTERFACE**, `case T:`, matching on the method
  set: any dynamic type implementing `T` takes the clause, and the name binds at
  `T`. Written bare, where a concrete case is `case *X:` — the star is there because
  what an interface holds is a pointer, so a concrete case names one and an
  interface case names the interface.

  Matching a *set* is what makes clause order matter, and it is the property to
  watch: where a type satisfies two of them the first clause wins, so the same value
  through `case T:` then `case U:` and through `case U:` then `case T:` answers
  differently. Both are exercised on hardware.

  The program is closed, so "implements T" is a question this compiler answers by
  listing the types that do. There is no run-time method lookup — only the same
  table comparison a concrete case makes, once per type that qualifies, which is
  also why the empty interface needs no list at all: it asks only that the value
  hold something.

- **A type ASSERTION to an interface**, `s.(T)`, in both forms: `t := s.(T)` panics
  when it does not hold, `t, ok := s.(T)` reports it and leaves `t` the zero
  interface value. Written without a star for the same reason a case is — `*T` would
  be a pointer TO the interface — and it asks the same question, of one type.

  What comes back is another interface VALUE rather than the pointer that went in,
  so it is two words built from two: the data carries over unchanged, and the table
  becomes the one for the asserted interface paired with whatever concrete type the
  operand turned out to hold. That pairing is what the run case checks by asserting
  the same interface over two different dynamic types.

  A panic from one names the shape now — `interface conversion: interface{} is not
  U` — where an anonymous interface used to leak the generated name it was minted
  under.

- **An interface type may be written where a type is wanted**, rather than only
  declared with a name of its own: `func measure(s interface{ area() int })`, a
  variable, a struct field, and the empty `interface{}`. It used to be `unsupported
  type ""` -- a refusal naming nothing, because the tokens carry no identifier for
  the message to report.

  Everything the interface machinery does is keyed by a NAME -- the method table, the
  vtable struct, the one static table per (concrete type, interface) pair -- so
  giving the shape a name is the whole of what it needed. That is the move
  `anonStructType` already makes for `struct{ x, y int }`.

  Identity is by METHOD SET, so two anonymous interfaces with the same methods are
  one type and a value passes between them, whatever order the methods were written
  in.

- **`any`**, Go's name for the empty interface, and interchangeable with
  `interface{}` because it is the same type rather than a parallel one. It is
  registered in the universe as a type declaration over an interface with no
  methods, so everything that keys on a variable's type being an interface works for
  it with no case of its own. Being predeclared rather than a keyword, it can still
  be shadowed: existing code using `any` as an identifier is unaffected.

- **`len` and `cap` of an array reached through a chain**: a ROW of a
  multi-dimensional one, `len(m[0])`, a struct's array field indexed to its row,
  `len(g.rows[0])`, a row through a pointer to the array, and a field reached past an
  index, `len(gs[i].rows)`. Only the outermost extent of a variable or of a plain
  field answered before; everything else was `len is only supported for strings,
  arrays and slices yet`, about an operand that is an array.

  One walk answers all of them, which is why it is one change rather than six: what
  the chain walk reports having reached carries the extents still remaining — one
  index into a `[2][3]int` leaves a `[3]int` — so the answer is the outermost of
  those, exactly as it is for a variable. A slice reached the same way carries no
  extents and still reads its header, which is where a length that is not a constant
  lives.

### Behaviour changes

- **A type switch guard may not be followed by an expression**, `switch x :=
  v.(type); x {`. A type switch's guard is the whole statement, so there is nothing
  for a tag to be; Go rejects the text outright.

  It used to compile — the tag was read and ignored, so the statement ran as an
  ordinary type switch and gave the answer you would expect. Accepting a program Go
  has no meaning for is the problem, and giving the right answer while doing it is
  the worst version: the habit travels to Go, where it does not build. The message
  names the spelling that works.

- **A call that yields no values is refused where a value is wanted**,
  `println(v.m())` for a method declared without results. Go rejects it —
  `v.m() (no value) used as value` — and so does this now, in every position: an
  argument, an operand, a `return`, and the three assignment forms.

  It used to compile and RUN, printing an extra line per call. The emitted C passes
  a void expression where an `int` is wanted; gcc refuses that, so the host tests
  never saw it, and the target's compiler accepts it and prints whatever was in the
  register. Reported from a P2, where two `println(v.foo())` calls each printed a
  spurious `0` after their real output.

- **A conversion records the type it converts to**, so `v := X(0)` gives `v` the type
  `X`. It used to leave the variable with no recorded type at all, which silently
  skipped every check that keys on one — a method call on such a variable went
  unchecked to the C compiler, including the no-value call above. `v.nosuch()` on one
  is now `type X has no method nosuch`. The same silence `p := P{1, 2}` had before
  v0.9.0, in the one initializer shape that still had it.

### Fixed

- **A slice expression that is refused says "cannot slice", not "cannot index".**
  `n[0:1]` on an `int` was told it could not be *indexed* — an operation the program
  does not contain. The verb now follows what was written, as Go's does.

- **A refused index, slice or dereference names the operand's type**, `cannot index n
  (variable of type int)`, where it used to name only the operand. That is the part
  the reader does not already have: the operation is refused *because* of the type.
  It reaches the pointer cases too, `cannot index p (variable of type *int)`.

  A COMPOSITE operand still gets no type. The checker reduces a type to a
  predeclared `Kind` to name it, and a slice, an array or a struct reduces to none —
  so those say `cannot indirect xs` with no parenthetical, rather than inventing a
  name. Three messages in the family also still differ from Go's in shape; both are
  written down in `specs.go`.

- **A suffix that does not apply to its operand now names the operand.** `q.n[0]`,
  `q.n.f`, `q.n()` for an `int` field, and the assignment forms — all programs Go
  rejects — used to answer `unsupported expression node FactorSuffix`, naming an
  internal AST node in source that contains no such thing. One of them, `q.n.f = 1`,
  reached the C backend instead. They now say `cannot index q.n`, `type int has no
  field f`, `cannot call non-function q.n`, at the position Go reports.

  A field's type is read off the struct declaration, so the checker answers for a
  predeclared one — the same twin-of-`checkResultSuffix` treatment a call's result
  already had. A composite field type reduces to no `Kind` at all, so those reach
  the emitter, which walks the chain and reports the first step the value cannot
  take: `q.xs has no field f`, `cannot index q.xs[0]`. Every position was checked
  against Go and matches.

### Testing

- **The fuzzer generates pointers to arrays.** `ogo smith` had no pointer variables
  at all, so the whole dereference surface v0.21.0 added was covered by hand-written
  tests only. It now emits `p := &a` and, in one block, writes an element through the
  pointer, reads that element back through the ARRAY's own name, reads one through
  the pointer, takes `len(p)` and ranges it — so the checksum disagrees if a
  dereference is dropped, if the pointer copies instead of aliasing, or if the extent
  is wrong.

  The aliasing needed no modelling: the generation-time VM already represents an
  array by a pointer type, so binding the pointer to the same value is what makes a
  write through either name visible from the other. 5,600 seeds and 24 programs on a
  P2-EDGE found nothing, which is the expected result for code that shipped with
  tests — the point is that it is now covered on every run, and
  `TestGeneratorCoverage` asserts all four operations still appear.

## v0.21.0

Pointers — and the operations C will perform on one that this language does not.

The feature is a pointer to an ARRAY. `*[3]int` passes an array by reference without
a slice header, and it abbreviates the dereference exactly as Go does, so `p[i]`,
`len(p)`, `range p` and `p[lo:hi]` all mean the array it points at. The
representation was settled and measured in v0.20.0; what was owed was the
dereference surface, and that turned out to be the whole cost of the feature.

Adding it needed the other half done first. `p[i]` was accepted for **every** pointer
type and emitted C's index, and C indexes any pointer as the array it is not: off a
`*int` it read whatever storage followed the pointee and wrote there, silently, in a
program Go rejects outright. That had to be refused before the one indexable pointer
could be added, because the emitter cannot tell Go's abbreviation from C's pointer
arithmetic — in C they are the same operation. Dereferencing a non-pointer was the
same shape of hole one operator over, and is refused now too, wherever the operand is
written rather than only where it is a bare name.

The written-out dereference `(*p).x` also works, which is not a nicety: for a pointer
to a slice or a string it is the only spelling there is, so those two types had no
element access at all. It had never worked because the parentheses were being peeled
as redundant — and they are not, `(*p).x` peeled to `*p.x` being `*(p.x)`.

### Language

- **A pointer to an ARRAY**, `*[3]int` and `*Row`, which passes an array by
  reference without a slice header — what the array-by-value refusals used to point
  at second-best. It abbreviates the dereference exactly as Go does: `p[i]` is
  `(*p)[i]`, and so are `len(p)`, `cap(p)`, `range p` and `p[lo:hi]`. `*p` copies
  the array, as assigning one does, while copying the pointer aliases it. It works
  as a parameter, a result, a struct field and a package variable, at any rank, and
  the index is bounds-checked against the pointee's extent like any other.

  C spells the type `int (*p)[3]` — the name in the middle of the declarator — so
  the pointee takes the same generated typedef a slice's array element does. That
  representation was settled and measured in v0.20.0; what this release adds is the
  dereference surface, which is where the whole cost of the feature was. Landing the
  type alone would have been worse than the refusal it replaced, since `p[1]` then
  emits C's `p[1]` — the ARRAY at offset 1 — which compiles silently and prints
  nothing like what Go prints.

- **A dereference may be written out and carry a suffix**, `(*p).x`, `(*p)[i]`,
  `(*p).m()` — what Go's `p.x` and `p[i]` abbreviate. For a pointer to a SLICE or a
  STRING it is the only spelling there is, an index on the pointer itself being no
  operation in either language, so those two types had no element access at all
  before this. Reading, writing, `len`, `cap`, `range`, a slice expression, a method
  call and a nested `(*(p)).x` all work, for every kind of pointee.

  The family used to fail with `unsupported expression node FactorSuffix`, naming a
  node the source does not contain. The cause was a peel: the parentheses were
  dropped as redundant, and they are not — `(*p).x` peeled to `*p.x`, which Go reads
  as `*(p.x)`. They are kept now, and a leading unary operator is what marks them as
  load-bearing.

### Behaviour changes

- **Dereferencing something that is not a pointer is refused wherever the operand is
  written**, not only where it is a bare name: `*q.xs` for a field, `*q.xs[0]` for an
  element, `*mk()` for a call's result, and the assignment forms of each. Go rejects
  all of them.

  They used to reach the C backend, which answered `invalid type argument of unary
  *` — a diagnostic about the emitted C in a program that should never have got that
  far. The cause was that the check asked for the operand's *Kind*, and a Kind
  answers only for a predeclared type: a slice, an array or a struct operand read as
  "type unknown", and unknown is not the same as "not a pointer". It now asks about
  pointerness, which a field's written type answers even when it is composite. A
  bare name is also named in the message where it used to say the word `operand`.

- **Indexing a pointer that is not one to an array is refused**, `p[i]`, on both the
  read and the assignment side — the other half of the entry above, and the reason
  it had to be written first. Go admits an index on a pointer to an ARRAY and on no
  other pointer. What a pointer points at is still reached by `*p`, and a field of a
  pointed-to struct by `p.field`, neither of which changes.

  It was accepted before, and what it did was C's: the emitter rendered the index as
  C's, and C indexes any pointer as the array it is not. `p[1]` off a `*int` read
  whatever storage happened to follow the pointee, `p[1] = v` wrote there, and both
  compiled and ran without a word — the silent-wrong-program case the compiler exists
  to prevent. Off a `*string` it read the header's own bytes as a number, off a
  `*struct` it read past the struct, and off a `*[]int` it emitted C that does not
  compile, so an internal defect surfaced as a diagnostic from the C backend. Go
  rejects every one of them.

  The refusal is split across the two stages that can each see part of the answer:
  the checker names the variable for a pointee its type model resolves, and the
  emitter — which carries the complete model of array types — refuses what reaches
  it. A pointer to a SLICE was the case that needed both, since `ogo_slice_int*`
  shares a prefix with the header type and was being mistaken for one.

### Fixed

- **`ogo fmt` spaced a `[` off the `*` or `&` in front of it**, writing `* [3]int`
  for `*[3]int` and `& [2]int{1, 2}` for `&[2]int{1, 2}`. Its rule for `[` asks only
  whether the previous token could end an operand — which is what tells an index
  from a type, and a `*` or `&` cannot. The pointer form was unwritable until this
  release, so nothing had run into it. The binary spellings keep their spaces,
  `n * [3]int{1, 2, 3}[0]` being a multiplication; both were checked against gofmt.

- **`ogo fmt` spaced an index off a composite literal**, `[3]int{1, 2, 3} [0]`. The
  same rule, and the same kind of gap: a `}` was not among the tokens an index may
  follow.

### Documentation

- **Where each backend is generated, and what a release does not test.**
  `internal/generator.go` said how each of the five flexcc backends is made and never
  which machine makes it; it now carries a table of target, machine and command, plus
  the prerequisites per target. Nothing regenerates them automatically and there is no
  CI here — deliberately, since the backends are committed Go and `make release`
  cross-builds every target from one host.

  `scripts/release.sh` now says what a release does not verify: of the five zips it
  publishes, exactly one can be run on the machine that built it. All five compile and
  their test packages typecheck under `GOOS=... go vet`; nothing else about the other
  four is checked per release, so a defect that compiles everywhere and misbehaves on
  one platform would ship unnoticed.

## v0.20.0

Arrays as element types. A slice or a channel may have an array element of any rank
— `[][2]int`, `chan [3]int`, `chan [2][3]int` — with every operation over them:
`make`, indexing, `range`, `append`, `copy`, reslicing, literals, a struct field of
that type, and `select` on the channel forms.

The slice half shipped in v0.18.0 and was withdrawn in v0.19.0 as unsound. That
withdrawal was right about the code and **wrong about the reason**, which is the more
useful half of this release: a pointer to a typedef'd array is fine on this target,
and what actually corrupted the program was a generated helper taking the element by
value — a parameter whose *type* is a typedef'd array corrupts unrelated code
elsewhere in the same translation unit, silently and non-locally.
`doc/array-param-corrupts.c` reduces that to thirty lines, gcc against board. Every
such helper takes a pointer now, which is also what made the channel forms possible.

The rule the fix came from is written down in `internal/octogo/octogo.go`: readable
generated C is a debugging aid, not the objective, and when a generated identifier or
type unblocks a construct the language needs, it wins — at the known cost of one name
per shape, consistent substitution, and care at link time.

### Language

- **A channel may have an ARRAY element**, `chan [3]int`, `chan Row`, `chan [2][3]int`. The rendezvous
  cannot copy one by value — C has no array assignment, and a parameter of a
  typedef'd array type miscompiles here — so the cell holds the array and the helpers
  take a pointer both ways. A receive therefore has no expression: `v := <-ch`,
  `w = <-ch` and `s.v = <-ch` write into storage the receiver already owns, and a
  receive in expression position binds a temporary. A `select` clause receives one
  too — its temporary is declared with the element's extents and the try-receive
  fills it — in the declaring and assigning forms, with or without a `default`.

- **A slice may have an ARRAY element**, `[][2]int`, `[]Row`, `[][2][3]int`. `make`,
  reading, writing, `range`, `append`, `copy`, reslicing, passing to a function, a
  struct field of that type and a literal all work. C cannot spell an array inline
  where the slice header's pointer goes, so the element takes a typedef; the helpers
  that would take it *by value* take a pointer instead, since a parameter whose type
  is a *typedef'd* array corrupts unrelated code on this target — the spelled-out
  `int v[2]` is fine, which is why nothing else in the compiler was affected. This shipped in v0.18.0, was
  reverted in v0.19.0 on a wrong diagnosis, and is back with the actual cause fixed —
  the whole surface is checked against `go run` and on a P2-EDGE.

### Documentation

- **The slice-of-arrays revert was misdiagnosed**, and the record is corrected. A
  pointer to a typedef'd array is *fine* on this target — measured on a P2-EDGE. What
  broke the implementation was the generated `append` helper taking the element by
  value: **a parameter whose type is a *typedef'd* array corrupts unrelated code
  elsewhere in the same program**, silently, and the wrong value is not even stable
  across unrelated edits. The spelled-out `int v[2]` and `int v[]` are both fine,
  which is why nothing else in the compiler was affected. `doc/array-param-corrupts.c` isolates it in thirty lines, gcc
  against board. ogo has always avoided array parameters for user functions — a
  `func take(a [3]int)` is emitted as `int take(int* _ogo_a)` — so the only one it
  ever emitted was in that helper. The feature is implementable after all; the revert
  itself stands, since the code that shipped was genuinely wrong.

- **A pointer to an array is documented as unsupported**, `*[3]int`. It always was,
  but no bullet said so, and it is what the array-by-value refusals point at. The
  representation is settled and measured; what is missing is that Go's `p[i]` means
  `(*p)[i]`, so every path that indexes, assigns through, measures or ranges a base
  would have to render the dereference. Pass a slice of the array or a pointer to a
  struct holding it.

## v0.19.0

The release that went looking for miscompiles and found seven. A struct holding a
field narrower than a machine word — a `bool`, an `int8` — was mishandled in five
places on the target, silently: returned from a call, passed by value, through an
interface method, compared, and as a value receiver. Each gave the wrong answer for
the narrow field while the `int` beside it survived, so half of every value was
right. Two functions whose result lists spelled the same struct name shared one
struct, truncating an `int64` result. All are fixed, and
`doc/return-nonword-struct.c` tabulates which of the eight positions the backend
warned about and which were actually broken — five and three, so its diagnostic is a
signal rather than a verdict.

One feature was withdrawn. A slice whose element is an array shipped in v0.18.0 and
is gone: the emitted C is correct and gcc runs it, but the target's compiler
mismodels a pointer to an array and indexes by the wrong size — not uniformly, which
is what makes it unshippable. A small program answered correctly and a slightly
larger one silently did not.

What was added is mostly reach: an array result is now used like any other value, a
`go` statement starts a function held in a value, a `for` header declares and
assigns several names, and array literals stand where array variables do. With `go`
through a value, every function-valued form works.

All three documents were re-measured rather than remembered — the README, the
language spec and this file — and eight claims across them turned out to be stale or
never true.

### Language

- **A `range` clause may assign into a struct field**, `for s.i, s.v = range xs`.
  The emission already rendered its targets as lvalues; only the guard ahead of it
  required a bare name. An element target, `for a[0] = range xs`, is still refused —
  indexing renders a bounds-checked read, which is not a place to write.

- **A call returning an array may be used like any other value.** Read where it
  stands — `mk()[1]`, `x := mk()[0]`, `for i, v := range mk()`, `t.row()[0]` — and
  handed on whole: `b = mk()`, `g = mk()`, `s.v = mk()`, `take(mk())`, and
  `return mk(k)`. C cannot return an array, so the result travels through an out
  parameter the caller supplies; where the target *is* storage the call writes
  straight through it and nothing is copied, and where it is not the result binds to
  a temporary. The one form still refused is an array *beside* another result.

- **`go` may start a function held in a value**, `go g(21)` for a variable or a
  struct field holding one. A cog's entry point is generated per function, which is
  what left this out: a value has no name to generate one against. It is generated
  against the function *type* instead, and the pointer travels in the argument block
  with the arguments — read at the `go` statement, so reassigning the variable after
  it changes nothing, as in Go. Every function-valued shape is accepted now.

- **A three-clause `for` header may declare and assign several names**,
  `for i, j := 0, 9; i < j; i, j = i+1, j-1`, any number of them. A multiple assignment cannot be C's
  third clause — Go assigns simultaneously, which needs temporaries, and that clause
  is an expression — so the post statements go at the end of the body behind a label
  that `continue` jumps to. A multi-name init becomes a block around the loop, which
  is also where Go scopes those names.

- **A pointer to an array is refused by name**, `*[3]int` and `&a` for an array
  variable, where the messages used to be "cannot infer a type for the declaration
  of p" and "unsupported type" with an empty name. It is the same C shape the entry
  below is about — `int (*p)[3]` puts the name in the middle of the declarator — so
  it was never supported; only the diagnostic is new. The refusal names the two
  forms that do work: a slice of the array, `a[:]`, and a pointer to a struct
  holding it.

- **A slice or channel whose element is an ARRAY is refused by name**, `[][2]int`
  and `chan [3]int`, rather than reported as "unsupported type" with an empty type
  name. The slice form was implemented and then reverted: the emitted C is correct
  and gcc runs it, but the target's compiler models a pointer to a typedef'd array
  as a pointer to a *pointer* and indexes it by the wrong size — not uniformly,
  which is what makes it unshippable. On a P2-EDGE a small program gave the right
  answers and a slightly larger one silently gave `36` where Go gives `14`. The
  measurement and what a viable representation would have to avoid are in
  `doc/slice-of-arrays.c`; the workaround is a struct wrapping the array.

- **An array literal may be a comparison operand**, `a == [3]int{1, 0, 0}`, in
  either position and with `!=`. It binds to a temporary and the per-type helper
  compares the two, so an array literal now stands wherever an array variable does.

- **A literal read through more than one step types**, `[2]P{{1, 2}, {3, 4}}[1].y`
  as a declaration's initializer. The first index reaches the element and the rest is
  walked by the same chain typer a variable's suffix uses; only a single index was
  handled before.

- **A multi-result call may be forwarded as a return**, `return f()`, where the
  callee's results are exactly the caller's. Both functions return the same C struct
  — result structs are keyed by the result types — so the call is the return value.

### Documentation

- **The README's status list re-measured.** Every claim in it was built rather than
  read, and four were stale: a multi-result function as a value, `go` through a
  variable, the message a slice or channel of arrays gives, and a call returning an
  array. Two "works" bullets were understating. The claims that survived — `goto`, a
  select with a send and a default, an array beside another result — were measured
  too.

- **`specs.go` re-measured.** The language spec still said a function with more than
  one result could not be a value and that `go` needed a declared callee — both have
  worked for several commits — and that an **array of slices** is unsupported, which
  it never was: `var m [2][]int` works, each element being an ordinary slice header,
  and there is now a run case for it on real hardware. The slice-of-arrays sentence
  beside it gave the wrong reason as well; the measured one is in
  `doc/slice-of-arrays.c`.

### Fixed

- **A parenthesised expression may carry a suffix through any number of layers**,
  `((a))[1]`. v0.18.0 peeled one pair and refused the rest.

- **A parenthesised operand is checked like the bare one**, so `(s).nosuch` is
  reported as the field that does not exist. In v0.18.0 it reached the backend, which
  answered `unsupported expression node FactorSuffix`: the checker's field, method
  and call checks all key on a leading identifier, and a parenthesised operand has
  none.

- **Two functions whose result lists spell the same struct name shared one struct**,
  silently. The struct is named after the result types run together, and `(a_b, int)`
  and `(a, b_int)` both read as `a_b_int` once a type name contains an underscore —
  so the second function got the first one's layout, and an `int64` result came back
  truncated to 32 bits. A name already standing for a different list is numbered
  apart now, and the lookup is by the list rather than by the name so one list always
  answers with one struct. Present in v0.18.0, which is where result structs became
  shape-keyed.

- **A struct holding an array is refused at every by-value boundary**, not just at a
  parameter and a result. A **value receiver**, a **channel element** and a
  **literal's element** reached the backend instead, which answered `Internal error,
  couldn't find object variable with offset 4` or `incompatible types`. They are
  reported where they are written now, with the reason and the advice the other two
  already gave — use a pointer. Nothing that worked stops working: copying such a
  struct between variables is a `memcpy` the emitter writes itself, a pointer
  receiver copies nothing, and a literal written in place *is* the storage.

- **A struct with a field narrower than a machine word was mishandled in five
  places**, on the target only, and a sweep of every position it can reach found
  them all. Beside the direct return below: passing one **by value from a call**,
  `take(mk(3))`; returning one **through an interface method**; **comparing** two,
  `mk(3) == mk(3)`, which answered false for equal values; and using one as a
  **value receiver**, `mk(-5).flag()`. Each gave the wrong answer for the narrow
  field on a P2-EDGE while the `int` beside it survived, so half of every value was
  right. All five are fixed by binding the call to a temporary. Two run cases
  exercise the lot on real hardware, and `doc/return-nonword-struct.c` tabulates
  which of the eight positions warned and which were actually broken — eight, five
  — so the backend's diagnostic is a signal, not a verdict.

- **A struct returned straight from a call lost any field narrower than a machine
  word**, on the target only. `func fwd(n int) S { return mk(n) }` for an `S` with a
  `bool` field gave `false` for it on a P2-EDGE where Go and gcc give `true` — the
  `int` beside it survived, so half the value was right. The backend warned
  (`incompatible pointer types in return`) and the warning turned out to be a true
  signal. The call is bound to a temporary before the return now, which is correct
  and compiles silently; `doc/return-nonword-struct.c` has the measurement. Present
  in v0.18.0 and earlier.

## v0.18.0

A release about what a value may be and where it may stand. An array can be a
function result, an array literal stands wherever the position copies, a channel can
live in a struct field, a defined channel type can have methods, and a function with
more than one result is finally a value like any other.

Two of them came from reading a refusal's own comment and finding the obstacle had
been removed by an earlier commit — a defined channel type's methods, and the
"documented limits" note that turned out to describe two bugs already fixed.

The `p2` package is embedded OctoGo source now rather than a table the compiler took
on trust, so a misspelt intrinsic is a compiler error and a call into it is checked
against a real signature. Cross-package calls are checked the same way.

The parser gained a rule of its own: where an LL(1) grammar cannot describe a
spelling, the parenthesised form may be required. `([]int)(xs)` works, `[]int(xs)`
does not, and both are valid Go — so a program obeying the restriction compiles in
both places. See "Parentheses where the parser needs them" in `specs.go`.

Diagnostics got attention too. A file that does not parse is no longer type-checked,
so a syntax error stops being buried under the errors it caused, and an identifier
used as a type now says what it actually is.

### Language

- **A conversion to a defined array type may be indexed, measured and ranged where
  it stands.** `Row(r)[2]`, `len(Row(r))`, `cap(Row(r))` and `for i, v := range
  Row(r)` all work for `type Row [3]int`, including through more than one step --
  `Grid(g)[1][2]`, `Pts(ps)[1].y`. It previously had to be bound to a variable
  first. C has no cast to an array type, so the conversion is unwrapped rather than
  emitted: the typedef stands for the same storage, so the operand's own access
  chain is what the steps apply to.

  The three shapes Go rejects are refused with Go's reason rather than accepted: a
  conversion's result is a value, not a variable, so `Row(r)[0] = 7`, `&Row(r)[1]`
  and `Row(r)[0:2]` each say it is not addressable.

- **A deferred print may take arguments.** `defer println("x:", x)` was refused;
  Go evaluates a deferred call's arguments at the `defer` and runs the call at the
  return, which is the whole point of deferring a print, and it is now what happens.

  The refusal was hiding a real problem rather than a missing feature. The print
  path renders per-type `printf` calls of its own and never consulted the
  temporaries the defer machinery captures, so the arguments would have been
  re-evaluated at the return — and worse, a deferred call is emitted *after* the
  body's block scope has been left, where a local's name no longer types at all. A
  string would have printed as the first word of its header and a bool as `1`. The
  captured temporary carries its type, so that is now what chooses the format.
- **The `p2` package is real source now.** It was a table in the compiler that the
  checker took on trust: any exported `p2.X` was admitted, and a misspelt intrinsic
  reached the C compiler as an unknown symbol. It is now an embedded package like
  `testing`, declaring every function *bodyless* — the grammar's form for a function
  implemented elsewhere — and every constant.

  So the checker sees real signatures, `p2.Nope()` is *undefined: p2.Nope* from the
  compiler, an unused `import "p2"` is reported like any other, and the constants
  work in a `const` declaration, which is where a pin mode belongs. Nothing of the
  package is emitted: every declaration is substituted at the use, a function by its
  C intrinsic and a constant by its value.

- **A defined type over a channel may have methods.** `type Ch chan int` with
  `func (c Ch) Send(v int)` — which is what makes a channel a named thing with
  behaviour rather than a bare pipe.

  It was refused because such a type had no C name of its own: it was answered for
  by the channel cell's, so two defined types over the same element would have
  shared one method namespace. It has a typedef now, which it could not have while
  the channel's own typedef was emitted *after* the typedef section — moving that
  (for a channel held in a struct field) is what made this possible, and a
  dependency is what orders the two.
- **An array may be a function result.** `func mk() [3]int` was refused; it now
  works, for a function and for a method, in one dimension and in several.

  C cannot return an array, and the obvious workaround — wrapping it in a struct, as
  a multi-result function's results already are — is a shape this backend refuses to
  assign (*Unable to multiply assign this target*, measured again before designing
  around it). So the result travels through an **out parameter**: the caller owns the
  storage and the callee fills it, which is the answer C has always had. Binding one
  therefore costs a call and no copy — the declaration *is* the storage.

  What that leaves is that the call is a statement rather than a value. `a := mk()`
  and `var a [3]int = mk()` work; `take(mk())`, `b = mk()` and `mk()[1]` are refused
  with the way out. An array *beside another result* stays refused outright, since
  handing back a pointer would name the callee's dead frame.
- **A call into another package is checked against that package's signature.** The
  argument count always, and an argument's type where the parameter's resolves —
  which for a cross-package call means resolving the parameter types in the
  *callee's* scope, since `geo.Vec` is `Vec` there. Before this, `geo.Twice(1, 2)`
  reached the C compiler as *Bad number of parameters in call*.
- **A constant of an imported package may be used in a `const` declaration.**
  `const limit = geo.MaxPoints` reported *undefined: geo* — imports live in the file
  scope, which a constant expression's resolution never reached. A constant is a
  value and not a symbol, so there is nothing to link: it folds to its literal, which
  is what C needs at file scope anyway.

  `p2` is the exception and now says so instead of calling the package undefined: it
  has no source, so its constants are a table in the compiler with no scope to find
  them in. Written where they are used they are ordinary values, which is how
  `_examples/gopher` spells its pin mode.
- **A channel may be held in a struct field.** `p.tx <- v` and `<-p.rx` work, for a
  written `chan T` and for a defined type over one, on a package-level variable and
  on a local, nested structs included.

  There turned out to be no design question. A channel is already a *pointer* to its
  rendezvous cell — it has to be, or handing one to a goroutine would hand it a copy
  — so a field holding one needs no new representation, and **copying the struct
  shares the channel**, which is exactly what copying a channel does in Go. The one
  rule is where the cell comes from, and it is the rule a channel variable already
  obeys: the *declaration* owns it. A struct type allocates nothing; two variables of
  one type have a channel each.

  **A `select` takes one too** — a receive clause binding a value, a send clause and
  a bare receive alike — which is what a driver's ports want: several channels
  belonging to one thing, waited on together.

  **An array of such structs** works too — `ws[i].cmd <- v`, a constant index or a
  variable one — which is a worker per element, each with channels of its own. On a
  part with eight cores that is the shape the hardware suggests. The array's
  declaration owns a cell per element per field, the same rule applied once per
  element.
- **Two documented limits were gone and nobody had noticed.** A call *three deep*,
  `chooser()(0)(6)`, computed 0 on the board at every optimization level while the
  host was right — a silent wrong answer — and a call written directly on an array
  element of function type, `fns[0](8)`, was refused by the target's C compiler.
  Both were fixed by the temporary added for the dispatch-table defect in v0.17.0,
  which binds an intermediate rather than calling straight through it: the manual
  workaround both notes prescribed is now what the compiler emits.

  Re-measured on hardware and pinned as a run case, since the first was the silent
  kind. The other eleven claims in the README's "does not work yet" list were
  re-measured at the same time and all eleven still hold.
- **The `p2` package exports named pin-configuration constants** — `p2.DAC990R3V`,
  `p2.DACDitherPWM`, `p2.OutputEnable` and the rest of the DAC set, values from
  flexcc's `smartpins.h`.

  They exist because the hex they replace is unforgiving in a way that looks like
  working code. `_examples/gopher` was first written with the mode word `0x140006`
  — the DAC range and the smart-pin mode, and no output enable — which compiles,
  runs, drives nothing, and puts about twenty millivolts of dither ripple on the
  pin. On a scope that reads as a bug in the drawing rather than as a pin that was
  never switched on. `p2.DAC990R3V | p2.DACDitherPWM | p2.OutputEnable` cannot be
  written with a bit missing without the name of the missing bit being absent from
  the line.

  Usable wherever a value is, including `var` and `:=`. Not in a `const`
  declaration: the constant evaluator does not resolve an import qualifier, which is
  a general gap rather than a `p2` one.

- **A function with more than one result may be used as a value.** `f := divmod`,
  `var g func(int) (int, bool) = flags`, a struct field of that type and a parameter
  of it all work, and a call through one destructures as a direct call does. The
  result struct is keyed by the result *types* rather than by the function, so two
  functions of one signature return the same C type and the signature has a typedef
  to name — which is what the refusal was about. `go` through a function value is
  still refused: starting a cog needs the callee's name.

- **A parenthesised expression may carry a suffix**, `(a)[1]`, `(s).v`, `(dbl)(21)`.
  These are ordinary Go and were rejected as syntax errors: the grammar's
  parenthesised alternative had no suffix at all.

- **A literal of a bracketed type may be read where it stands**, `[]int{1, 2, 3}[1]`,
  `[3]int{4, 5, 6}[2]`, `[2]P{{1, 2}, {3, 4}}[1].y`. The literal binds to a temporary
  and the suffix reads that, which is the only way an array literal can be indexed --
  C has no array value for an index to apply to.

- **A conversion to an unnamed composite type works when parenthesised**,
  `([]int)(xs)` and `([3]int)(q)`. Both are valid Go. The bare `[]int(xs)` still does
  not parse, and now says so as a deliberate restriction rather than an accident: it
  is the one spelling that costs the LL(1) grammar conflicts, and specs.go's
  "Parentheses where the parser needs them" records when such a restriction is
  allowed at all. `f := divmod`,
  `var g func(int) (int, bool) = flags`, a struct field of that type and a parameter
  of it all work, and a call through one destructures as a direct call does. The
  result struct is keyed by the RESULT TYPES rather than by the function, so two
  functions of one signature return the same C type and the signature has a typedef
  to name -- which is what the refusal was about. `go` through a function value is
  still refused: starting a cog needs the callee's name.

- **An array literal stands as a value where the position copies.** `take([3]int{1,
  2, 3})`, `a = [3]int{1, 2, 3}`, `s.a = [3]int{1, 2, 3}` and `return [3]int{1, 2,
  3}` all work; each binds the literal to a temporary of the frame that the copy
  then reads. It is still refused as an operand of an expression, where there is no
  copy to bind it for and C has no array value for it to become.

### Behaviour changes

- **Assigning one array to another emits a copy**, `memcpy`, where it emitted C's
  `a = b`. That is not valid C -- gcc rejects it with "assignment to expression
  with array type" -- but flexcc accepts it as an extension and copies, so the
  board was right while no host test could cover the form at all. It applies to a
  struct field target too, `s.a = b`. Behaviour on the board is unchanged; the
  emitted C is now C.

- **A name C has reserved is renamed in the emitted C wherever it appears**, not
  only at file scope. A local, parameter, struct field or method named `static`,
  `char`, `long`, `do`, `printf`, `NULL` or any other C keyword or unshadowable
  macro used to reach the backend verbatim and fail there, with a C syntax error
  against generated code. They are ordinary OctoGo identifiers and now work in
  every position. Top-level names of C *type* keywords (`var char = 7`) were
  broken too, and are fixed by the same change.

  An ordinary library function -- `memcpy`, `atoi`, `strlen` -- is still left
  alone as a local or a field, since shadowing is all C needs there; only a
  file-scope symbol of that name moves, as before. The exception is `memcpy`,
  which the emitter itself calls inside a user function body to copy an array,
  so a local of that name would shadow the emitter's own call.

### Diagnostics

- **An identifier used as a type says what it is instead**, `int (local variable)
  is not a type` rather than `int is not a type`. A predeclared name is not
  reserved -- `int := 7` is legal, here as in Go -- but it costs the name its
  meaning for the rest of the block, and the error then lands on a later use that
  can be a long way from the declaration that took it. Each wording matches gc's
  for the same program: a parameter, a result variable, a local and a
  package-level variable are named as themselves, and a built-in function is
  distinguished from a declared one.

- **A package name used as a type is reported by the checker**, `p2 (package name)
  is not a type`. `var a [2]p2` reached the backend instead and was called an
  unsupported type: the checker recorded the qualifier and waited for a `.T` that
  never came, and nothing reported the wait.

- **A file that does not parse is no longer type-checked**, so a syntax error is
  reported alone instead of beneath the errors it caused. `a := [3]int(q)` reported
  `undefined: Row` against a declaration three lines *above* the syntax error --
  the broken parse had cost the whole file its type declarations, so the checker
  complained about the consequence and the reader had to find the cause. A file
  that parses is still checked: one bad file does not silence its siblings.

## v0.17.0

The release interfaces landed in, and with them everything that was waiting behind
them: type assertions and type switches, and then the four language features that
had been on the "not yet" list longest — variadic parameters, function literals,
struct embedding and anonymous struct types. `ogo test` runs a package's tests on
real hardware, which was the last CLI stub.

### Language

- **Interfaces work.** An interface value is a pointer to what it carries beside a
  pointer to a statically emitted vtable; a method call through it is an indirect
  call; a pointer meeting an interface parameter is wrapped where it stands; and one
  interface value assigned to another is the two words, copied. One vtable is emitted
  per (concrete type, interface) pair, with a thunk per method — that is where the
  receiver difference is spent, so the call site never has to know whether it reached
  a value or a pointer receiver.

  What goes into one is a pointer and only a pointer; see the entry below for why.
  The variable it points at must outlive it — recorded as the ordinary provenance
  mark, so every lifetime sink already asks about it.

  Go's method-set rule is kept: a value of `T` carries the methods declared on `T`
  and `*T` carries all of them. Since only `&x` is admitted and `*T` carries every
  method, the rule now rejects nothing — it is what makes the address correct rather
  than a source of diagnostics. Type switches, type assertions and devirtualization
  are not part of this.
- **Only a pointer goes into an interface.** `var s Shape = &q`, never `= q`. Go
  accepts both and copies the value in, allocating for it; there is no heap here to
  allocate into, so the value form would have had to be a *reference* to `q` — and
  then writing to `q` afterwards would show through the interface, where Go kept the
  old value:

  ```go
  var q sq
  q.n = 3
  var s Shape = q
  q.n = 5
  println(s.Area())   // Go: 9. This compiler printed 25.
  ```

  Matching Go would need a copy per *assignment*, and per assignment is what a heap
  is for — one temporary per assignment *site* is not the same thing, since a site
  that runs twice with both values live needs two. So there is no version of the
  value form that means what Go means, and a silently different answer on a board is
  the worst thing this compiler can produce. Refusing it costs a `&` that Go does not
  need and buys the property worth having: **a program that compiles here means
  exactly what it means in Go.** The diagnostic names the fix.
- **An interface value goes where a value goes**, not only into a variable of its
  own: returned from a function, held in a struct field, held in an array or slice
  element, and sent on a channel to another cog. Each is the same two-word copy —
  there is nothing to box — but each asked a different part of the emitter to know
  that the *target's* type is an interface, which is what says the concrete value
  reaching it has to be wrapped.

  A method call through a chain (`sc.first.Name()`, `shapes[1].Area()`) is typed by
  the slot the interface declares. Before this it went untyped and fell back to the
  base identifier's type, so a `string` result printed as the two integers of its
  header and a short declaration off one was refused outright.
- **`&T{...}` may meet an interface**, and is how a fresh value gets into one. Go
  allocates for it; here it is a temporary of the enclosing function, which is
  exactly what a local is, so the lifetime rules already cover it — an interface made
  from one may not outlive the function. A call's result has no address in Go either:
  bind it to a variable and take that.
- **A package variable of interface type is initialized.** `var g Shape = &gq` used
  to reach the C compiler as invalid C, in the backend's words. An address is not a
  C constant expression, so its two words are written at package initialization
  instead. `&T{...}` is refused there, a temporary at package scope being a local of
  the synthesized init function.
- **A type assertion**, `x.(*T)`, recovers the pointer an interface value carries,
  in both of Go's forms — `q, ok := s.(*sq)` reports whether it held and leaves `q`
  nil when it did not, and `q := s.(*sq)` panics when it does not, as Go's does.
  The asserted type is a pointer type, a pointer being what went in.

  One vtable is emitted per (concrete type, interface) pair, so the whole test is a
  pointer comparison of the value's second word: no type id to read, no name to
  compare, no registry to keep in step.

  Four things are refused with the reason: asserting a type that could not supply
  the interface's method set (Go's *impossible type assertion*, which says the
  program means something it cannot have meant), asserting on an operand that is not
  an interface, writing the value form `s.(sq)`, and binding more than two names.
  The asserted value carries its type, so a field read off it is checked too.
- **A type switch**, `switch v := s.(type)`, switches on an interface value's
  dynamic type. Each clause binds the name at the type that clause proved — the
  concrete pointer where one type was named, the interface value where several were
  or none — which is Go's rule and the reason a clause is a scope of its own. `case
  nil` takes the zero interface value. The name may be left out, `switch s.(type)`,
  when the clauses only need to select.

  It lowers to the chain of table comparisons it is, one per case, so it costs what
  the assertion costs times the number of clauses tried.

  Refused with the reason: a case naming a type that could not supply the
  interface's method set (Go's *impossible type switch case*), a case named twice, a
  switch on something that is not an interface, and a bound name no clause uses.

- **Function literals.** `f := func(a int) int { return a * 2 }`, and the literal
  handed to a parameter, returned, stored in a field or an element, or called where
  it stands: `func() int { return 7 }()`. C has no nested functions and this
  language has no closures to need them, so each literal is lifted to a function of
  file scope and the expression becomes its name — a function pointer and nothing
  else.

  A literal may not read a local or a parameter of the surrounding function. There
  is no heap to hold a captured frame and no frame that outlives the call, so the
  pointer would be the only honest part of a closure; the attempt is refused where
  it is written, naming what was captured. A package-level name is not a capture.

  A literal may also stand as the callee of `go` or `defer` — `go func() { ... }()`
  and `defer func() { ... }()`. Both take a declared function, and a lifted literal
  is one. Neither takes arguments yet; a cog usually wants none, since what it
  shares it shares through a channel.
- **Method values**, with the receiver bound. `f := gp.bump` takes a method as a
  value; the compiler lifts it to a function of its own naming the receiver, so the
  value stays an ordinary one-word function pointer — usable in a variable, an
  argument, a dispatch table — and costs nothing that any other function value pays.

  Two forms are refused, with the reason: a *value*-receiver method, because Go
  copies the receiver at the moment the value is made and there is no heap to copy
  into (binding the address would alias, and diverge the moment anything wrote to
  the variable); and a receiver that is not a package-level variable, whose address
  does not outlive the value.

  Go carries the receiver *in* the value, which handles any receiver. That
  representation was measured on a P2-EDGE first: it costs about a quarter of the
  time of **every** call through a function value, so it was declined and the bound
  form built instead. `doc/funcval-cost.c` has the numbers and how to revisit it.
- **Variadic parameters.** `func sum(xs ...int) int` takes the rest of a call's
  arguments, however many — none included — and inside the body the parameter *is* a
  `[]int`, so `len`, `cap`, `range` and indexing all ask a slice. A call may spread
  an existing one instead, `sum(xs...)`. Functions and methods both.

  Go allocates the pack a call builds. There is no heap here, so it is an array of
  the *calling* function, and the lifetime rules see it exactly as they see a slice
  literal's backing: a callee that lets its variadic parameter outlive the call is
  refused, and told to pass a slice of a package array instead. The spread form is
  judged by where its slice came from, as any slice argument is.

  Refused with the reason: a `...` that is not the final parameter, one shared by
  several names, one in a result list, a call missing the fixed arguments before it,
  and a trailing argument of the wrong element type.

  `ogo fmt` writes `xs ...int` and `sum(xs...)`, which is what gofmt writes — the
  same token spaced two ways, told apart by whether it sits in a parameter.
- **Struct embedding.** A field written as a bare type name puts its own fields and
  methods on the outer type, at any depth, and is still reachable by that name when
  you want to be explicit. In C it is an ordinary member named after the type; what
  promotion costs is the members the source did not write — `d.n` becomes
  `d.middle.base.n`, and `d.Get()` becomes `base_Get(&d.middle.base)`.

  Go's selector rule is kept whole: one search over fields *and* methods together,
  shallowest wins, so a field on the outer type shadows a promoted one — and two
  reachable at the same depth are an **ambiguous selector**, refused rather than
  resolved by picking one.

  Not yet: an embedded pointer (`*base`), an embedded predeclared type
  (`struct{ int }`), or one named through an import. Each is refused where it is
  written rather than quietly embedded by value.
- **Anonymous struct types.** `var p struct{ x, y int }`, written where a type is
  wanted rather than declared with a name of its own — as a variable, a field of
  another struct, a parameter, or an array's element. As in Go, two of them are the
  same type when their fields match, so one is assignable to the other; the typedef
  is minted once per *shape* rather than once per mention.

### Tooling

- **`ogo test` runs tests, on the board.** It builds a package together with its
  `*_test.ogo` files and a generated runner, loads the result on a connected P2, and
  reports what the tests printed — Go's `--- PASS` / `--- FAIL` lines, and an exit
  status of 1 if any failed. The last CLI stub is gone.

  A test is `func TestSomething(t *testing.T)`, and `testing` is imported by name
  with nothing on disk: the compiler carries its source and compiles it like any
  other package, so the day a real one ships the only change is where it is read
  from. There is no `Errorf` — formatting needs allocation this target does not have
  — so a test prints with the builtin `println` and calls `t.Fail()`.

  **Tests run on the board and nowhere else.** A host emulation would be faster and
  would sometimes be wrong: the two C compilers disagree about semantics and not
  only about warnings, and this compiler has already shipped a feature that passed
  on the host and failed on hardware. A test reporting "ok" from somewhere the
  program will never run is worse than a test that did not run. `ogo test -c` builds
  without running, which is what CI without a board can honestly claim.
- **`p2.PinStart(pin, mode, x, y)`**, the canonical way to bring a smart pin up:
  mode, X, Y and the direction bit in one call, where doing it by hand took four.
- **A new example, `_examples/gopher`**, which draws the Go gopher on an
  oscilloscope in X/Y mode — two smart pins as DACs, one X and one Y, and the beam
  walking an outline that persistence turns into a picture. Eight frames of a dance:
  the head leans, the ears wag and the eyes look about. There is no framebuffer;
  the figure *is* the two voltages. `doc/gopher-gen.go` generates the point table
  and draws the same picture to a PNG, so the geometry can be checked without a
  scope.

  Photographed working on an FNIRSI 2C53T handheld. Getting there took two fixes
  worth knowing if you drive a scope from anything: the pin mode needs `P_OE` or the
  DAC does not drive at all (~20 mV of dither ripple looks convincingly like a
  signal), and a *digital* scope in X/Y mode still captures a window of samples — so
  the figure only appears if a whole frame fits inside it, and each point must be
  held long enough that the scope cannot miss it. Drawing fewer points and holding
  each one longer gives a better picture than the reverse.

  Every `_examples` program is now built by the test suite, with the same
  no-output-from-a-successful-build rule the on-board suite uses.

### Fixed

- **Fixed, on the hardware: a dispatch table did not dispatch.** A call made
  directly through an array element of function-pointer type reached the *wrong
  function* on the P2 — every element called whatever the first one held, with a
  constant index and a variable one alike, whether the table was filled by
  assignment or at package initialization. Silently, and since function values
  shipped in v0.13.0.

  The host C compiler gets the direct form right, which is why the emit-and-run
  tests passed and only the board disagreed — the reason that second suite exists.
  A call through an element now binds it to a temporary first, which is correct on
  both. Reduced to a dozen lines of C in `doc/call-through-array-element.c`, and the
  shape is now a run case in its own right.

### Diagnostics

- **An interface's method set is checked.** The declaration was already accepted and
  its duplicate methods caught, but nothing read the set: a call through a variable
  of interface type was "type Shape has no method Area" — true of the methods
  declared *on* the name, of which there are none — and a concrete value assigned to
  such a variable was not checked at all. A call is now resolved against the set and
  checked against that method's signature, and an assignment reports a type that does
  not implement the interface, in Go's words and with Go's `have`/`want` pair for a
  method whose signature differs.

  The rule is asked wherever a value meets an interface type — an assignment, a
  variable declaration, an argument and a return, the four positions the pointer-ness
  rule already covers — and an interface satisfies another when its own method set
  contains it, and a struct field of interface type asks it as well — filled by a
  keyed literal, by a positional one, or assigned afterwards. A channel send does not
  ask it yet: `chan Shape` does not retain its element type by name.

  This is the checker half. The representation is settled (a data pointer beside a
  static vtable) and not emitted yet, so a program that passes these checks stops at
  `interface types are not emitted yet` — which is also what replaced the emitter's
  `unsupported type ""`, a message that named the empty string for a type that has a
  name.
- **A channel send checks the interface it sends to.** `ch <- t` where `t` does not
  implement `chan Shape`'s element type came back from the emitter, in the emitter's
  words, rather than from the checker in Go's. It is now the same diagnostic every
  other position gives — a send statement and a `select` send clause alike, and
  through a defined type over a channel. What that took was retaining the element
  type's *name* on the declaration: a predeclared kind was all it kept, and a named
  interface has none.
- **A field read off an interface value is checked.** `s.n` on a variable of
  interface type went unchecked and surfaced from the emitter as a puzzle about C.
  An interface has methods and no fields; what it carries is reached by an assertion
  or a type switch.

### Behaviour changes

Programs v0.16.0 accepted that this release refuses. All three are the lifetime
rules reaching where they always meant to: a reference that does not outlive what
holds it, found one call further away than before.

- **A reference to a local may no longer be laundered through a call.** The
  lifetime rules refused `g = &x` — storing a local's address where it outlives the
  frame — but `keep(&x)`, where `keep` does that store, was accepted, and so was the
  same thing two calls away, through a slice, into a field or an element of a package
  variable, or wrapped in a struct. Every one of those built and ran with a dangling
  reference.

  The per-parameter summary that already carried the *cog-crossing* requirement back
  to the call sites now carries this one too: a parameter is marked when the callee
  stores it where it outlives every frame, and the mark travels the same call edges to
  a fixed point. Passing package storage to the same callee stays legal, as does a
  callee that only reads its parameter — the requirement is on the leak, not on the
  pointer.
- **A reference may no longer be laundered through a call's result either.**
  `func id(p *int) *int { return p }` made `return id(&x)` compile, and the same
  single call carried a frame reference past every other sink — into a package
  variable, to a goroutine, onto a channel. A second summary records, per parameter,
  whether a result derives from it, closed over the same call graph; the shared
  provenance predicate consults it, so all five sinks see it at once rather than each
  growing a case.
- **A call through a function value is judged by the function it holds.**
  `f := keep; f(&x)` was accepted where `keep(&x)` was refused, because the call site
  resolves to a variable and there was no summary to consult — a package-level
  function variable and a slice argument the same. The variable is bound where it is
  given a function outright, and rebinding it rebinds which summary answers; anything
  else clears the binding rather than leaving a stale one. A method is now resolved
  for the result half too, so `return r.id(&x)` is refused as the plain-function shape
  is.

  Three shapes remain open, all of them the callee this cannot name: a function value
  in a struct field, one arriving as a parameter, and a method result reached through
  another call. They are listed in `octogo.go`.

## v0.16.0

### Language

- **The typedef section is emitted in dependency order.** It was fixed groups —
  struct forward declarations, function typedefs, scalar slice headers, the named
  and struct typedefs, struct slice headers — and real dependencies cut across them,
  so each of these named a type C had not seen: a function type naming a defined
  type by value (`type Scale func(Word) Word`) or a slice of one, a struct field
  whose struct is declared further down the file, a struct holding a slice of such a
  struct, and a multi-result function whose results are defined types. A further
  group could not have fixed it — a struct holding a function type needs that
  typedef *between* two entries of the group it is in.

  Each declaration now carries the names it must see first, and the section is
  sorted on that, moving a declaration later and never earlier: a program whose
  declarations already ordered themselves emits what it emitted before. A pointer to
  a struct is the one use that depends on nothing, since every struct's forward
  declaration leads the section; a pointer to anything else names a typedef, which C
  wants declared first. That rule replaces the hand-written scalar/struct split of
  the slice headers, and the inline emission a struct-element slice field needed.

- **A `select` clause may receive into anything an assignment can write to**,
  `case s.last = <-a:`. The clause read only the head identifier off its target, so
  the received value was assigned to the *struct*, and the C compiler is what caught
  it. The plain `s.last = <-a` outside a select always worked.

- **`min` and `max` order what Go orders**, not integers alone: a float and a
  string are ordered too, so a control loop can clamp with `min(max(v, lo), hi)` —
  which is the reason most programs reach for them at all. `specs.go` already said
  "ordered arguments"; the emitter took integers. A string is ordered by the same
  byte comparison `s < t` uses. Each argument is still evaluated exactly once.
- **A goroutine may be launched on a method whose receiver is reached through
  fields and indexes**, `go ws[i].run(ch)` and `go p.ws[i].run(ch)` — one cog per
  element, which is what a worker pool looks like here. Only a method on a plain
  variable could be launched, so a pool had to be copied out to a variable one
  worker at a time. The receiver is evaluated where the `go` stands, as Go says, and
  the lifetime rule reads it as before: a pointer receiver on a *local* array's
  element is still refused, the cog outliving the frame.
- **A deferred method may be called on a local receiver.** `defer b.show()` for a
  local `b` did not compile at all — `unknown package "b"` — while the same call on a
  package-level variable worked.
- **Package variables are initialized in dependency order**, as Go does and as
  `specs.go` already claimed. They ran in source order, so a variable whose
  initializer named one declared below it read a zero — `var top int = mid + 1` was
  1 rather than 11, silently. Written-out variables also kept a non-constant
  initializer where C evaluates one at compile time, so the backend refused the
  program with a message about generated C; such an initializer is assigned at
  package initialization now, which is where the inferred form already went. A
  variable whose *type* must be inferred from a variable declared below it is still
  refused, by name.

### Testing

- **Two realistic programs are run cases.** A binary heap over a caller's array —
  sift up, sift down, a struct payload, pushes refused at capacity — and an
  integrator built from value-receiver methods returning structs, chained. Between
  them they cover most of what this release changed: element swaps through a slice
  held in a struct field, a two-result method on that field, an `if r := l + 1;
  r < h.n && …` header declaration, and a struct copy that has to stay a copy.
  Neither found a bug, which is what makes them worth keeping: they say those paths
  compose.
- **The fuzzer generates an element swap**, `a[i], a[j] = a[j], a[i]` — the one
  statement shape whose targets are lvalues rather than names, and the path most of
  this release's assignment work rests on. The VM swaps the same two values, so a
  compiler that assigned the first target before evaluating the second right-hand
  operand would leave both elements equal: an ordinary-looking answer and a wrong
  checksum. It appears in about a quarter of seeds; 1000 seeds agree, and the corpus
  still builds with the real backend and runs on the board.
- **The fuzzer generates `min` and `max`**, over two to four arguments. The builtin
  is lowered as a two-argument helper applied left to right, so `min(a, b, c)` is
  `min(min(a, b), c)` — an argument evaluated twice, or folded in the wrong order,
  would still look like an ordinary number. The VM picks the smallest of the same
  values, so it does not.
- **The fuzzer generates a deferred call**, in two shapes — a plain call and a
  method on a value receiver — and pins the one thing about `defer` a reader cannot
  see: the argument, and the receiver, are evaluated where the `defer` stands, not
  where the deferred call runs. The generated procedure changes the variable afterwards and
  folds the new value in itself, so both values reach the checksum — a compiler that
  re-read the variable at the return would fold the same one twice. It lives in a
  procedure `main` calls, because a `defer` in `main` runs after the checksum
  assertion and could not be observed at all. Every generated struct type gained a
  fourth method for the receiver shape: a value receiver that folds its field into
  the checksum, the only one whose *running* is observable without reading a result.
- **The fuzzer generates a two-result function and destructures its call**,
  `a, b := fn(x)`. Every multiple-value form in the language lowers through that one
  path — the header declaration, a `select` clause's receive and the plain statement
  alike — and none of it was under the oracle. Both results are predicted, so a
  compiler that mixed them up or dropped one answers with a wrong checksum. About
  two seeds in five carry one.

### Tooling

- **`ogo fmt` writes `for ; i < n; i++`**, not `for; i < n; i++`. A three-clause
  loop with no init statement had its first `;` bound tight, as a separator after a
  statement would be — but there is no statement there.
- **`ogo fmt` writes `box{p: {13, 14}}`**, not `box{p:{13, 14}}`. A keyed element
  whose value is an elided composite literal lost the space after its `:`, every
  brace inside a literal having been bound tight to what precedes it.

### Documentation

- **`p2.NewLock` does not report exhaustion**, and the docs said it did. The
  toolchain's `_locknew` hands out locks 0..15 and then returns 15 for every further
  call rather than -1, measured on a P2-EDGE — so a caller cannot detect it, and two
  logically distinct locks alias. Harmless where sharing only costs contention, as in
  the channel rendezvous (twenty-four channels each completing one run correctly);
  a hang where a program nests two locks it believes are independent, `_locktry`
  not being reentrant. `doc/locknew-never-fails.c` is the reproducer, and the
  channel runtime's "out of hardware locks" panic is documented as unreachable.

### Diagnostics

- **A parse error is no longer hidden behind a checker error on the same line.**
  Only one error per line is reported, and the checker's came first — so `if v, ok
  := f(); ok`, which the grammar does not admit, was reported as `undefined: v`:
  true of the tree that got built, and no help at all. The parse error describes the
  cause and now outranks every other error on its line.
- **A comparison the language does not define is refused by the compiler**, not by
  the C compiler behind it. `p < q` on structs, `s == t` on slices, and equality on
  an array or struct with a slice inside it all reached the backend, which said
  `Expected integer type for parameter of comparison` about generated C the reader
  never wrote. Each is now reported where it stands, in Go's words: `operator < not
  defined on struct`, `slice can only be compared to nil`, `struct containing []int
  cannot be compared`, `[2][]int cannot be compared`. The array messages gained a
  position too, and name the type as OctoGo spells it rather than as the emitted C
  does.

### Behaviour changes

- **A non-name target on the left of `:=` in a `select` clause is refused**,
  `case p.x := <-ch:`, as it already is in an ordinary short declaration. Those
  targets are all legal with `=`.

### Fixed

- **`print` separated its arguments with a space; only `println` should.**
  `print(n, " ")` in a loop wrote three spaces between values instead of one, and
  `print("a", "b")` wrote `a b`. Go's `print` writes its arguments adjacently — which
  is the whole reason to reach for it rather than `println` — and `specs.go` said so
  already; only the emitter disagreed. `println` was and is space-separated and
  newline-terminated.
- **A zero-length array declared an element it does not have.** `var e [0]byte`
  emitted `= {0}`, which the target's C compiler accepts silently and a host compiler
  warns about. It is declared without an initializer now, having nothing to zero.
- **A deferred call evaluated its receiver, and its callee, at the wrong time.**
  Go evaluates both where the `defer` stands — they are arguments, and the arguments
  were already captured there — but they were read again at the return, so
  `defer ws[0].show()` reported what `ws[0]` held at the *end* of the function, and
  `defer f()` through a function variable ran whatever `f` held by then. Silent:
  ordinary values, printed at a plausible time. A value receiver captures a copy now
  and a pointer receiver the address, which is the distinction Go draws.
- **A conversion applied to a call taking a slice expression did not compile.**
  `int(total(xs[:]))` — a slice expression handed to a call becomes a compound
  literal in C, and the conversion becomes a cast around it, which the backend
  cannot do: it warns `Bad number of parameters` and generates a call that passes
  nothing, refuses the program outright once the call goes through a function value,
  and crashes on a field read straight off a literal. The cast alone is fine and the
  literal alone is fine. The operand is bound to a temporary now, which puts the
  literal outside the cast. `doc/complit-arg-in-cast.c` is the reproducer.

## v0.15.0

### Language

- **A multiple assignment may write to anything an assignment can.** `xs[i],
  xs[j] = xs[j], xs[i]` — the swap every sort is written with — did not compile, nor
  did a field, a pointee, or an element of a slice held in a struct: only a bare
  variable name was a target. Every shape the single-target paths already reached is
  reached here now.
- **A multi-result method may be called on a struct field**, `m.st.pop()`, which
  was "multiple assignment requires a single function call on the right-hand side"
  — of a call. Only a method on a plain variable was recognized, so a container
  held as a field could not hand back its `(value, ok)`.
- **A function type naming a struct did not compile.** `func(m *Machine) bool`
  emitted its typedef ahead of the struct's forward declaration, so C had not seen
  the name — which is every callback that takes a pointer to your own type. The
  forward declarations are emitted first now, which is all a pointer to a struct
  needs.
- **A call through a function-valued variable has a type.** `b := a(0)`, where `a`
  holds a function that returns a function, was "cannot infer a type for the
  declaration of b" — only a call of a *named* function had its result type read,
  in the checker and the emitter alike. This is also the workaround the three-deep
  call chain lacked: that chain miscompiles on the target and, until now, could not
  be broken into variables either.
- **Calling the result of a call now checks the right arguments.** `choose(0)(5)`
  was "too many arguments in call to choose": the call walk took the *last* argument
  list as the named callee's, so `choose` was checked against `(5)`. The first list
  is the named callee's; a later one belongs to the previous call's result. A
  genuine arity error is still reported, and the names in later lists are still
  resolved.
- **A defined pointer type is a pointer**, `type PP *Point` — `var q PP = &p` was
  refused as "cannot use &p (an address) as PP value", the check believing PP wanted
  a value. With this, a defined type behaves as what it is defined over for *every*
  kind: scalar, string, array, slice, struct, channel, function and now pointer.
- **A conversion to a defined array type works**, `row(a)` for `type row [3]int`.
  It was the one kind of defined type whose name did not name a conversion, so
  `r := row(a)` was "cannot infer a type" and `sum(row(a))` put the type name in the
  emitted C as though it were a function. Indexing the conversion where it stands,
  `row(g)[2]`, is still refused — C has no cast to an array type, so the value needs
  a name first.
- **An `if` or `switch` header may declare several names from one call**,
  `if v, ok := m.get(k); ok` — how a two-result call is usually asked, and it did not
  parse: the grammar admitted a single name before the `:=`, so the comma was a parse
  error and the idiom had to be written as two statements, which also leaked the
  names into the enclosing scope. They are scoped to the statement, so they shadow;
  the `else` branch sees them; a blank is allowed. The three-clause `for` init still
  takes one name.
- **A `range` clause may write to variables that already exist**, `for i, v = range
  xs`. The `=` form parsed and ran, and left the variables it named untouched — it is
  listed under Fixed below; what is new here is that it works at all, in every range
  form, and that a blank target is allowed in it.
- **A defined function type is a function**, `type Fn func(int) int` — a call
  through a variable, parameter, struct field or package variable of one was
  "cannot call non-function". A callback named once and used everywhere is the
  reason to write such a type. Four lookups now follow the definition to what it is
  defined over: the checker's signature, the emitter's is-it-a-function test, the
  result type behind a chain (keyed by the function typedef a defined name only
  stands for), and a `:=` copy, which took the type's name and left the signature
  behind.

### Behaviour changes

- **A non-name target on the left of `:=` is refused.** `xs[0], y := f()` was
  accepted and quietly assigned to the element instead of declaring anything. `:=`
  declares names; the element, field and pointee targets it used to swallow are all
  legal with `=`.

### Fixed

- **`*p++` incremented the pointer, not the pointee.** It emitted `*p++`, which C
  reads as `*(p++)`: the pointer moved and the load was thrown away, so everything
  after it wrote one past the variable. C's `++` binds tighter than its unary `*`
  where Go's does not; `*p = v` and `*p += v` were always right.
- **An assigning range clause did not assign.** `for i, v = range xs` — no `:=` —
  declared fresh variables that shadowed `i` and `v` for the loop's length, so the
  loop ran and the variables it named came out untouched. They are written at the
  top of each iteration now, which is where Go assigns them: after the loop they
  hold the last index and element, and a `break` leaves them at the iteration it
  broke on. A `:=` clause is unaffected.
- **`for _, v = range xs` was refused** with "cannot use _ as value or type". A blank
  in an assigning range clause is the same discard it is on the left of an `=`.
- **A struct field named after a type did not compile.** `type logger
  struct{...}` beside `type app struct{ logger logger }` is ordinary Go, and C keeps
  member names in a namespace of their own — but the backend refuses one, with
  `Unable to combine types` pointed at the line before and nothing in the OctoGo
  source to tie it to. Any field named after any type declared anywhere in the
  program hit it. Such a field is renamed in the emitted C now, and only when it
  does collide, so every other program emits exactly what it did before.
  `doc/field-named-like-a-type.c` is the reproducer.
- **A dereferenced target in a multiple assignment wrote the pointer, not the
  pointee.** `*p, *q = *q, *p` compiled and assigned to `p` and `q` themselves: the
  leading star was read off the target and then dropped. The target's C compiler
  warns about it, which is the only reason it was not silent.
- **A package variable initialized with a function did not compile.** `var tick Fn
  = onTick` emitted the variable before the function's prototype, so C reported
  `'onTick' undeclared here (not in a function)` — whichever order the source
  declared them in, and for a written `func(int) int` as much as a defined type.
  The prototypes precede the globals now; nothing in a prototype can name a global,
  a signature being types only, so the reverse cannot break.

## v0.14.0

### Language

- **A method or a field may be reached on the result of a conversion**,
  `Celsius(5).f()`, which was "unsupported call in expression": the chain walk took
  its base to be a variable or a function, and a conversion is neither — it looks
  like a call of the type's own name. A converted value had to be put in a variable
  first. Still not reachable: a conversion to a defined *array* type indexed where
  it stands, C having no cast to an array type.
- **A defined type over a struct now behaves as that struct.** `type Named Point`
  was not modelled at all: field access, literals, conversions and methods failed
  together, the first of them as "unsupported expression node FactorSuffix". One
  cause lay behind all four — each asks the emitter's struct table for the fields,
  keyed by C type name, and a defined type was not in it. Resolving the name once,
  after every type is collected, fixes the family and makes declaration order
  irrelevant, so a type may be defined over a struct declared below it. A conversion
  *back*, `Point(n)`, needed the struct's own name admitted as a conversion type as
  well.
- **A slice whose element is a defined type did not compile.** `[]Celsius` for
  `type Celsius int` emitted its header typedef ahead of the typedef declaring
  `Celsius`, so C refused the program with "unknown type name". Slice headers were
  already split into those that may precede the typedef section and those that must
  follow it, and a defined type belonged on the second side of that split. An
  *array* of the same element always worked, which is why nothing noticed.
- **A composite literal may name a defined array or slice type**, `Row{1, 2, 3}`
  for `type Row [3]int`, which was refused as "Row is not a struct type" — the
  literal's type had to be written out in full. A defined type behaves as what it
  is defined over everywhere else, and this was the hole in that. It works through
  a chain of definitions, at package scope, with index-keyed values, and passed
  straight to a call.

### Fixed

- **Two defects in the backend's optimizer are worked around**, and `ogo build`
  turns off the two passes behind them. One stored a value the program never
  computed into a package-level variable — silently, with the host compiler right
  and the build saying nothing — and the other emitted a branch to a label it did
  not define, so the assembler refused the program. Both are reduced to a dozen
  lines of C in `doc/`, and both were live at upstream's tip when this was written:
  flexprop's master *was* the pinned v7.7.0, and a flexcc built from spin2cpp's
  master reproduced each identically. (Both were fixed upstream on 2026-08-03, after
  this release; the flags stay until the transpiled backend is regenerated.)

  Each defect needs two passes cooperating, so turning either one off is enough;
  `-Ono-inline-small -Ono-peephole` covers both. The cost runs between nothing and
  about 15% more code depending on the program — 13360 → 13232 bytes on the
  framing-receiver test case, 10292 → 11792 on a fuzzer-generated one. Turning off
  the register allocator instead would have covered both too, at 68%.

  The whole corpus, the on-board suite and all forty seeds of the widened fuzzer
  sample now pass, including the two seeds that reproduce the defects and used to
  be skipped. The skip is gone with them: a recurrence has to fail loudly. A sweep
  to 160 seeds on a P2-EDGE — 320 builds and runs — turned up no failure and no
  skip at all, so the routine sample is doubled to 24.

### Diagnostics

- **A `go` or `defer` whose operand the parser cannot read was reported at line 1,
  column 1.** `defer func() {}()` — a function literal, which the grammar has no
  rule for — leaves a head holding no token of its own, and that head's position is
  the file's *first* token, so the reader was sent to the wrong end of the program.
  It is reported at the keyword now. The operand of such a statement always follows
  its keyword, which is what tells a real position from an inherited one.

### Tooling

- **`ogo fmt` aligns runs of trailing comments on statements**, which it did not
  align at all — each sat one space after its line:

  ```
  id := 1             // the id
  sequenceNumber := 2 // the sequence
  ```

  A run is a maximal group of consecutive lines carrying one, and three things end
  it, exactly as in gofmt: a line without a comment, a change of indentation (a
  nested block is a table of its own), and a line built from a different number of
  cells — a `/* … */` sharing the line adds one, which puts its trailing comment in
  a different column. A statement's comment cannot be placed by measuring the
  source the way a struct field's is, so these are aligned from where they actually
  landed, in a pass over the finished text.
- **`ogo fmt` aligns the specs of a grouped `const ( … )` or `var ( … )`**, in
  gofmt's three columns — names, type, `= value`:

  ```
  const (
  	frameEnd uint8 = 0xC0
  	frameEsc uint8 = 0xDB
  	maxFrame       = 16
  )
  ```

  There was no alignment of these at all, so every `=` in a const block wandered
  with the length of its name.
- **`ogo fmt` put a struct's trailing comments one column too far right**, and
  ignored blank lines when deciding what to align together. Both come from the same
  rule, which gofmt gets from its tabwriter: a cell that ends its line is not part
  of an aligned column, and the blank line that ends an alignment block arrives as
  *one* newline rather than two — a field or spec ends at an inserted semicolon,
  which carries its own line's newline away. The blank-line test looked for two and
  so never matched: a struct with a blank line in it was aligned as though it had
  none.

### Testing

- **The fuzzer generates methods, with both receiver kinds.** Every generated
  struct type gets three: a value-receiver getter, a pointer-receiver setter, and a
  value-receiver method with the setter's body. The third is the point — a value
  receiver writes to a *copy*, so the caller's field must be unchanged after it,
  while the pointer receiver's must not be. The field is read back after every call,
  so a wrong receiver adjustment is a wrong checksum either way round.
- **The fuzzer generates strings.** A string is immutable and has no arithmetic, so
  everything readable out of one is exactly predictable: its length, a byte at an
  index, the length of a slice of it, a comparison, and a `range` yielding a byte
  offset and a rune. The corpus it draws from is deliberately not random ASCII — it
  carries 2-, 3- and 4-byte characters, so the UTF-8 decode behind `range` and the
  byte-versus-rune distinction behind indexing are under the oracle, where an
  off-by-one shows as a wrong checksum rather than as mojibake nobody is reading.
- **A generated program that outgrows the cog's code window is skipped, not
  failed.** One very long `main` eventually will not fit ("fit 480 failed"), which
  is a property of the target rather than a defect — and generated programs sit
  close enough to that ceiling that anything added to the generator pushes some
  seed over it. Failing there would make the fuzzer's coverage hostage to program
  size. A hand-written case must still never hit it.
- **The fuzzer generates the sized integer types.** `int8`, `uint8`, `int16`,
  `uint16` and `uint32` are declared, put through every operator that can carry a
  value out of the type, and folded into the checksum — starting from the type's
  extremes, where the wrapping happens. That is the family v0.13.0 found wrong in
  every operator at once, and the generator had no way to reach it.

  The fold is over an expression rather than over the variable, `int(z * 7)` rather
  than `int(z)`, and that distinction is the whole point: storing a result back into
  a narrow variable truncates it, in C as in Go, so a generator that only ever read
  the variable would agree with a compiler that had lost the type. Checked by
  reverting the v0.13.0 fix, at which the oracle fails on its second seed; with the
  fold written the easy way it passes all 800.

## v0.13.0

### Language

- **A method's receiver now carries its type.** It was declared with none at all, so
  every check that keys on one was skipped for it — and the escape rule, which asks
  whether the root of `&p.nodes[i]` is an inline value whose address dies with the
  frame, read a *pointer* receiver as one. That refused `return &p.nodes[i]`, which
  is how a fixed node pool hands out a node, and with it the whole no-heap way of
  building a linked structure.

  The emitter's half of the rule learned the same distinction: through a pointer,
  `&p.f` and `&p[i]` reach what the pointer points at, which is the caller's storage.
  A bare `&p` still takes this frame's, and a value receiver or local is refused as
  before.
- **A string held in a struct field may be sliced**, `l.line[a:b]`. The slice paths
  had an answer for a slice field and an array field and none for a string one, so
  the whole of a tokenizer was `cannot infer a type`.
- **A top-level name that C has already spoken for moves out of its way.** A program
  is entitled to a function called `atoi` or `abs`, a variable called `index` or a
  type called `union` — every one of which is declared by a header the emitted C
  includes, or is a C keyword — and each used to be a C compile error naming a
  collision the program never made. Only the colliding names move, so everything
  else in the output reads as it did.

  A local, a parameter or a struct field needs no such help against a *library*
  name, shadowing being enough. One against a C *keyword* still emits invalid C; see
  the TODO list in `specs.go`.
- **A method or an imported package's function may yield several values into a
  destructuring assignment**, `b, ok := r.pop()` and `q, r := mathy.Divmod(17, 5)`.
  Only a plain function of the same package could before, so the `(value, ok)` shape
  a container wants — a ring buffer's `pop`, a lookup — had to be written as a
  function taking the receiver by hand.
- **A `const` declaration may bind a list**, `const a, b = 1, 2`, as Go's does. A
  spec that omits its expression list repeats the previous spec's positionally, and
  `iota` counts specs rather than names — so every name on one line sees the same
  value, which is what makes `h, i = iota, iota * 10` mean what it says.

  The two arity diagnostics now read as Go's do: `missing init expr for b` and
  `extra init expr 2`. The first replaces `missing constant value for b`, which said
  the same thing in different words and reached the same condition from the other
  side.
- **A float literal has a hexadecimal form**, `0x1p-2`, `0x1.8p1`, `0X2p+3`, whose
  exponent is a power of two and is required, as in Go. It is how an exact value is
  written on a target whose `float64` is 32 bits wide.
- **A defined type over a channel is a channel**, `type Ch chan int`: a send, a
  receive and a `select` clause all reach it, through a chain of definitions if there
  is one. It was the one kind left out when a defined type gained the behaviour of
  what it is defined over — the element lookup keyed on a written `chan T` and found
  a name instead, so every send on one was `cannot send to non-channel`.

  Such a type gives up one thing: a method of its own, refused where it is written.
  It is answered for by the channel cell's own name in the emitted C, so it has no C
  type there to hang a method namespace on.

### Behaviour changes

- **The address of a local array's element no longer escapes its frame.**
  `return &a[i]`, storing one in a package variable, and handing one to a goroutine
  were all accepted, leaving a reference to storage that is gone — the shape the
  lifetime rules exist to stop. The question "is this a variable of this frame" asked
  only one of the two environments a local can be in, and a local array is in the
  other. All three sinks refuse it now, and the address of *package* storage is
  handed out as freely as before.

### Fixed

- **The target's `printf` truncates `%.*s` at 62 characters**, so `print` of any
  longer string silently lost its tail — on the board only, the host being exact.
  A string is not null-terminated, so `%s` is not an option either; the bytes go
  out one at a time now, which is right at any length and costs nothing next to a
  serial line. Found by a console command loop whose output is 102 characters.
- **A field read off a struct-returning call needed a temporary and only got one
  after a reslice.** `len(b.String())` printed −251214335 on the board and 102 on
  the host: the backend reads a field at a nonzero offset off a return value as
  garbage, and the workaround was keyed on one specific helper rather than on
  there being a call at all.
- **A string constant could not be indexed or sliced.** `digits[9]` and `lit[1:3]`
  emitted C naming something no declaration had ever produced: a string constant is
  folded to its literal at every use — a Go constant has no address, so there is
  nothing to point at — while both paths read `.str` and `.len` off the name as
  though a variable stood there. A constant string is the natural place to keep a
  digit table or a prompt, and `len()` and `range` over one always worked, which is
  why nothing had noticed.
- **`for ; cond; post` was broken twice over.** A three-clause loop with an empty
  init clause was read as a conditionless one — a loop that never ends — so
  everything after it was reported as unreachable code; and once that no longer
  stopped the build, the emitter dropped the post clause and the loop ran forever.
  Such a header carries both semicolons and the post as its own children rather
  than in the tail node, which neither walk read.
- **A function value in a struct field could not be called through an index.**
  `table[i].run(arg)` — a dispatch table, which is what a command loop is built
  from — was refused with "unsupported call in expression". The chain walk took any
  selector-then-call for a method and gave up when the type had no method of that
  name, instead of falling through to the field, which the unindexed `x.run(arg)`
  had always done.
- **The Builder's method set was not checked, and `var b Builder` did not work.**
  A misspelled method (`b.WriteInt(5)`) reached the C compiler as a call to a
  function nothing declares, while a Builder held in a variable of written type had
  *every* method rejected — the compiler knows this one type's methods rather than
  reading them from a declaration, and neither path knew that. A zero Builder also
  emitted `= 0`, which is not C's zero for a struct, and named a type whose
  definition was only pulled in by a `NewBuilder` call.
- **A partly-hoisted argument list left a stray temporary.** When a call's
  arguments are evaluated into temporaries to pin Go's left-to-right order, an
  argument whose type the emitter cannot infer abandons the attempt — and the
  temporaries already emitted stayed, at best as a variable nothing reads and at
  worst as a second evaluation of an argument that changes something.
- **A conversion could not appear in a constant expression.** `const one = int32(1)
  << 16` — the ordinary way to write a fixed-point scale — was rejected with "int32
  is not a constant", package-level or local, for every target type. Such a
  conversion is now folded like any other constant expression and is usable
  wherever a constant is, an array bound included. The value must be representable
  in the target (`int8(200)` overflows) and a float converted to an integer type
  must be whole (`int32(2.5)` is refused), both worded as Go words them.
- **`len` and `cap` of a struct's array field were refused.** Both resolved an array
  only through a bare variable name, so `len(r.buf)` fell through to the
  string/slice header path and failed with "len is only supported for strings,
  arrays and slices yet" — about an array. A plain field, one reached through a
  pointer receiver, a nested one and a multi-dimensional one all work now, and the
  bound stays a compile-time constant, so nothing is read to produce it.
- **A struct field's array bound could not name a constant.** `buf [maxFrame]uint8`
  inside a struct did not compile, failing as `unsupported type ""`: struct typedefs
  are emitted before the constants they might mention, so the bound was out of
  reach. A local or package-level array of the same shape always worked, which is
  why nothing noticed — no test had put one in a struct. Constant *values* are now
  collected ahead of the typedefs; their types still are not, and an array bound has
  no use for one.
- **Arithmetic on `int8`, `uint8`, `int16` and `uint16` did not stay in the type.**
  Go computes in the operands' own type; C promotes anything narrower than `int` to
  `int` and keeps the extra bits, so with `var a uint8 = 200`, `a * 3` printed 600
  where Go says 88, and `-a` printed 4294967096 where Go says 56. Every operator
  that can carry a value out of a narrow type was affected — `+`, `-`, `*`, `<<`
  and unary `-` — on locals, array elements, struct fields, defined types and
  function results. Storing the result back into a narrow variable truncated it,
  which is why this only showed for a value that was used without being stored, and
  why the corpus missed it: it assigned before it printed.
- **`x = mask &^ x` gave 0 on the board.** Clearing bits in a variable from that
  same variable — the shape a driver writes — was miscompiled by the backend to a
  constant zero, whatever the operands were: it computes the left operand into the
  destination register and then reads that register back as the complemented
  operand, so what runs is `A &^ A`. A local, a parameter, a struct field and an
  array element indexed by a constant all reproduced it. Every host C compiler gets
  it right, so nothing on the host could have caught it; the fuzzer's oracle running
  on a real P2 did, on its tenth seed. Go's `^x` is now emitted as an explicit XOR
  with all ones rather than C's `~x`, which steps around it.
- **`^x` on a sized unsigned type had the wrong width.** `^uint8(200)` gave
  4294967095 instead of Go's 55, C's `~` having promoted the operand to `int` and
  kept it there. The all-ones constant carries the operand's own type now.

### Diagnostics

- **Pointer-ness is checked** wherever a value is assigned to something of a known
  type: an argument, a variable declaration, a return and an assignment. `f(p)` where
  `f` wants a `*P`, `var q *P = p`, `return p` from a `*P` result and `q = p` were all
  accepted and left to the C compiler — so the most common mistake in the language
  came back as a complaint about C the program never wrote. Reported now as Go
  reports it, naming what was passed and what was wanted.

  An assignment whose target carries a selector, an index or a leading `*` is left to
  the field, index and deref checks: the name in hand there is the target's *base*,
  and what is assigned belongs to the field, element or pointee.

- **Three messages now read as Go's do.** `break is not in a loop, switch or select`
  gains Go's comma; `undefined label nope` becomes `break label not defined: nope`
  (or `continue label not defined:`, as Go words each); and an assignment mismatch
  whose values come from a single call names it — `2 variables but f returns 1 value`
  — which is what says where the count came from.

  A message that says the same thing as Go's in different words is worse than it
  looks: what a reader knows from Go stops carrying over, and a search for the text
  finds nothing.

### Tooling

- **`ogo fmt` indented a comment one level too deep** when it stood before a `case`
  clause — and, once grouped declarations began indenting, before a `const ( … )`
  keyword. A separator's indent did not take the token's indent delta, so a comment
  went with the body rather than with the token it precedes.
- **`ogo fmt` outdented every spec of a grouped declaration.** A `const ( … )`,
  `var ( … )`, `type ( … )` or `import ( … )` written the gofmt way came back with
  its specs at the keyword's own level — the tool meant to produce that shape was
  the one destroying it. There was no indent rule for a grouped declaration at all.
  It went unseen because no `.ogo` source in the repo outside `testdata` has one, and
  the formatting check excludes `testdata`.

### Testing

- **A priority scheduler over a fixed node pool is a run case** — nodes in a
  package-level array, a free list threaded through them, and a ready queue kept in
  priority order. It reaches three things the fuzzer cannot generate: pointers into
  a package array threaded through struct fields, a labeled break leaving a nested
  search, and a deferred call that runs after the result is fixed and must not
  change it.
- **A console command loop is a run case** — a dispatch table of name/handler
  pairs, a tokenizer over a fixed line buffer, an integer parser, and replies
  formatted into a caller-owned Builder. It is what found six of the entries
  above.
- **A fixed-point PID controller is a run case** — Q16.16 throughout, with a scaled
  multiply through a 64-bit intermediate, saturation on both rails, integral
  anti-windup and a derivative over a signed difference. It is what found the
  constant conversion above, on its first line. The tail pins the arithmetic the
  loop rests on: `mul` over negatives and the extremes, an int32 product that
  overflows coming back down, and that a signed shift of a negative value rounds
  toward minus infinity where a division by the same power of two does not.
- **A work-queue scheduler over the whole cog pool is a run case**, and a
  goroutine that starts goroutines is another. Seven workers over three rounds is
  twenty-one cogs started and retired, with the dispatcher multiplexing "hand out
  the next job" against "take a result back" — sending them all first deadlocks, a
  worker holding a finished result cannot take another job. Between them they cover
  the pool full rather than partly used, every slot recycled twice, a struct
  crossing a channel with a 64-bit field in it, and two cogs claiming pool slots at
  once, which nothing had done: every other case spawns from main alone. Both agree
  with real Go and run correctly on a P2, repeatedly. No bug behind them — the
  concurrency layer took the load as built.
- **A byte-oriented framing receiver is a run case** — SLIP-style escaping around a
  payload with a CRC-8 trailer, driven by a state machine — and it is what found the
  array bound above. It is the first thing a P2 program that talks to anything
  needs, and its output matches real Go byte for byte.
- **The fuzzer's programs are compiled for the target and run on the board.** The
  oracle checked a running checksum the generator computed as it emitted the code,
  but only ever against the host C compiler — so it said nothing about the machine
  the language is for, and that is exactly where it found the `&^` miscompile above
  on its first run. A generated program prints that it finished, since a board has
  no exit status and a program that ran to the end is otherwise as silent as one
  that hung.
- **The fuzzer generates booleans, and with them `&&`, `||` and `!`.** Every
  generated condition used to be a single comparison, so short-circuit evaluation —
  where the operand on the right is not evaluated at all — was never fuzzed. Bool
  variables are declared, combined, negated and used as conditions of their own, and
  an unused one folds into the checksum through what it selects. Generating a
  short-circuit is safe because nothing inside a generated expression has an effect:
  a generated function is a pure expression over its parameters.
- **The fuzzer generates `switch` statements.** The oracle only checks that whatever
  was generated matches the VM's prediction, so a construct it never emits is a
  construct it never tests — and `switch` was one, despite being in the language from
  the start. Generated switches carry the clause shapes that make the statement more
  than an `if`: a case listing several values, an empty clause, and a `default` that
  is sometimes taken and sometimes skipped. Only one clause has a body, so the VM's
  prediction stays exact; the others exist to be stepped over. 800 seeds agree.
- **The clause shapes a `switch` is built from are a run case**, including a
  `default` written before a later `case` — Go allows it anywhere, so the if/else
  lowering cannot assume it is last. Output matches real Go.
- **Recursion has a test, and it runs on the board.** Nothing exercised it before,
  which matters most on the target: `main` runs on the cog's own stack and a
  goroutine on its pool slot's fixed 256 longs, so a recursive call chain is bounded
  by something the program cannot see. A quicksort and `fib(15)` stay well inside it.
  A bit-banged SPI driver joins them, for the pin intrinsics driving a protocol.
- **Two more realistic programs are run cases**: a CRC-16 over a byte slice with a
  256-entry table and Q8.8 fixed-point arithmetic, and formatting into a
  caller-owned buffer through a `*Builder` parameter. Both are the kind of thing the
  target is for, and the second is what found the missing pointer check above.
- **The `p2` package's locks and clocks are now exercised**, on the host and on real
  cogs: a hardware lock held while three cogs contend for one counter, and the
  millisecond clock a driver paces itself by. Neither had a test of any kind.
- **The host shim's waits and clocks are real.** `_waitms` and `_waitus` returned at
  once, and `_getms`/`_getsec`/`_cnt` read *CPU* time — which a waiting program does
  not consume. So "wait two milliseconds, then check the clock moved" was true on the
  board and false on the host: the shim disagreed with the hardware about the one
  thing a driver does most. They wait, and read a monotonic clock, now.

## v0.12.0

### Language

- **A declared function may be used as a value.** A variable, parameter, result,
  array element or struct field of a function type holds one, and a call through any
  of them is a call:

  ```go
  func add(a int, b int) int { return a + b }

  func run(f func(int, int) int, a int, b int) int { return f(a, b) }

  var chosen func(int, int) int // the zero value is nil

  func main() {
      chosen = add
      println(chosen != nil, chosen(1, 2), run(add, 3, 4))
  }
  ```

  It lowers to a C function pointer: nothing is allocated and nothing costs anything
  at run time, the function being already there and only its address travelling.
  That is also why one is always safe to send to another cog — it names code, not the
  frame it was made in. A function of another type is not assignable, and the check
  is by signature, so it holds however the two were written; parameter names are no
  part of a function type.

  Four forms are refused, each named where it is written: a function literal, a
  method value (`t.get`), a function with more than one result used as a value, and
  `go` through a variable holding a function. All four are wanted; see the TODO list
  at the top of `specs.go`.
- **A `select` may carry a send clause**, `case ch <- v:`, so one statement can
  multiplex receiving and sending — the shape a worker loop wants. The clause offers
  its value and waits for a receiver to take it, so its body runs because the value
  was *delivered*, not merely deposited; the offer stands between polling rounds and
  is taken back whenever another clause is ready to proceed.

  Two shapes are refused rather than approximated, both because the rendezvous has
  no scheduler behind it. **At most one send clause**: two offers cannot stand at
  once, since a receiver taking each would send twice where Go sends once. **No send
  alongside a `default`**: that asks whether a receiver is ready at this instant, and
  a receiver here reveals itself only by taking a value, so there is nothing to ask.
- **A goroutine may be launched on an imported package's function**, `go
  driver.Poll(ch)`. It resolves to the same mangled name an ordinary call into that
  package does, and the rule that refuses handing a reference to a local across to
  another cog applies to its arguments unchanged. With this and `go w.run(ch)`, every
  callee an ordinary call accepts may be launched.
- **A slice literal may stand as a value**, not only as a variable's initializer:
  passed to a function, measured by `len` and `cap`, assigned, and nested inside
  another literal's element. It is bound to a local declared before the statement,
  which is where its backing array comes from — the same two declarations `s :=
  []int{...}` has always emitted.

  Its lifetime is that local's, so the four rules that govern a reference leaving
  its frame apply to it by name: returning one, storing one in a package variable,
  handing one to another cog and sending one on a channel are each refused, since
  the backing array belongs to the function that wrote the literal.

  An *array* literal is unchanged. An array is not a C value — binding one would
  only move `assignment to expression with array type` into the emitted C — so it
  stays a variable's initializer, a slot in another literal, and a `range` operand.
- **A float literal may carry an exponent**, `1e3`, `1.5e-3`, `2E+10`. The scanner did
  not recognize the form at all, so it was a syntax error — and one syntax error made
  every name in the file read as undefined afterwards, which is how it first looked
  like something else. The forms with an empty side, `1.` and `.5`, come with it.
  Go's hexadecimal form, `0x1p-2`, is still not recognized.
Each of these changes what a program that already compiled does, or reports
something the last release let through to the C backend. Every one is the compiler
agreeing with Go where it had not.

- **Division of two integer constants produced a float.** `7 / 2` was 3.5 rather than
  3, as Go has it, so a perfectly ordinary `[MB / KB]int` was rejected with
  `invalid array bound` and any constant reached through a division carried the wrong
  type. Float constant division is unaffected: `7.0 / 2` is still 3.5.
- **A shift by a count at or past the operand's width gave C's answer, not Go's.**
  `x << 40` on an `int32` was `x << 8` — both compilers take the count modulo the
  width, where Go defines the result as 0 (or −1 for a right shift of a negative
  value). Silent wrong answers. A count that is not a constant already inside the
  width now goes through a guarded helper; one that is stays a plain C shift, so
  ordinary code costs nothing. A negative count is a run-time panic, as in Go.

  The compound form `x <<= n` is guarded the same way, on a plain variable and on an
  element whose index can be named twice. An element whose index is itself a call is
  refused rather than emitted wrong — the guarded form names its target twice.
- **A constant too wide for a 32-bit int was computed wrong.** `var x int64 = 1 << 40`
  gave **0**, and `2000000000 * 3` gave 1705032704. Go computes a constant expression
  in arbitrary precision and then converts; the emitter wrote the expression out as C
  source, where it is a shift or a multiply of an `int`. A constant whose value does
  not fit an int is now emitted as that value. `const big = 1 << 40` takes the width
  it needs too, instead of `static const int`.

  A negative one is written as its bit pattern rather than as a negation, because the
  target's C compiler folds no unary minus in a global initializer — and because the
  most negative value has no negation that is a literal in any C.
- **A value of a named type printed as a meaningless number.** `type Name string`
  printed `1428869128` — the first word of the string header read as `%d` — and
  `type Flag bool` printed `1` rather than `true`. Every decision about how a value
  is *represented* read the typedef's name instead of the type it stands for. This
  was the worst kind of bug: a silent wrong answer in a program that ran.

  Fixing it made the rest of a named type work as well. A value of `type Name string`
  now carries a length, indexes to a byte, slices, ranges over its runes, compares
  and switches as a string does; a value of `type List []int` indexes, ranges, and
  answers `len`/`cap` as a slice does. What stays keyed on the name is identity —
  which methods the type has, and what its C declaration is called — which is the
  distinction the language draws.
- **Deferred calls ran before a return's expressions were evaluated.** Go evaluates
  the expressions, assigns them to the results, and only then runs the defers — so a
  `return n + 1` alongside a deferred call that multiplies `n` by 10 gave 11 where Go
  gives 20. Binding the results first also gives a *named* result its point: a defer
  may still change it, and that change is what the caller receives.
- **A shadowing declaration outlived its scope.** The emitter keeps a variable's
  type, extents and provenance in maps keyed by source name and had no scopes of its
  own, so after `{ s := 5 }` shadowing a package-level string, `s` was still recorded
  as an int — and the next read of the real `s` printed the first word of its header
  as a number. The same held for a name declared in an `if`, `for`, `switch`,
  `range` or `select` header. Every one of those now ends where it should.
- **A defined type is now type-checked.** A variable of one — `type Celsius int` —
  carried no type category at all, so *every* check keyed on one was skipped for it:
  `var c Celsius = "a"`, `c = "a"`, `f("a")` for a `Celsius` parameter and
  `var s Small = 300` for a `type Small uint8` all went unreported and were left to
  the C backend. The type is now followed to the one it is defined over, through a
  chain of definitions if need be, and reads as itself in the message rather than as
  its underlying type.

  Known gap, unchanged: a defined type over a *channel* is not usable as a channel —
  a send or receive on one is refused. A defined type over a struct, slice, array or
  function is unaffected, having no type category to gain.
- **`var n int = "a"` was not reported.** A variable declaration's initializer was
  checked for nothing but constant overflow — an assignment was checked and a call
  argument was checked, so `n = "a"` and `f("a")` were caught while the declaration
  form was left to the C backend, which said `incompatible types when initializing`.
  Both the local and the package-level form now report it, in the same words the
  assignment does.

  Two container gaps in the same family closed with it: a **slice** variable never
  recorded its element type at all, so `xs[0] = "oops"` was unchecked however `xs`
  was declared; and a short declaration from an **array or slice literal**,
  `a := [2]int{1, 2}`, recorded none either. Both do now.

  A variable of a *named* type still carries no type category, so neither
  `var c Celsius = "a"` nor `c = "a"` is reported yet — that is the checker's
  predeclared-only type model, and is separate work.
- **`p := P{1, 2}` was not type-checked.** A short declaration recorded no named
  type, so every check that keys on one — the type of a field assignment, an unknown
  field, an unknown method — was silently skipped for the ordinary way of writing it,
  while `var p P = P{1, 2}` was checked. The errors were not lost, only misplaced:
  they surfaced from the C backend instead, as `incompatible types when assigning`
  or an implicit declaration of a method that does not exist. The type is now carried
  over from a composite literal, the address of one, a copy of a variable that has
  one, and a call whose single result has one.
### Fixed

- **The most negative value divided by −1 crashed.** Go defines it to be itself, with
  a remainder of 0 — the quotient is not representable, so the two's-complement
  overflow stands. C leaves it undefined, and the host traps on it with SIGFPE, which
  is a crash where Go prints a number. Signed `/` and `%` now go through a guard,
  alongside the divide-by-zero check the divisor already carried; unsigned division
  and a constant divisor that is neither 0 nor −1 are untouched.
- **A 64-bit `go` argument was silently truncated.** A goroutine's arguments travel
  through a per-site block whose fields took the type of each *argument expression*
  rather than of the parameter it is assigned to, so `go sender(1234567890123)`
  stored the literal as the `int` it defaults to and the cog received 1912276171.
  The block now holds each value as its parameter's type. `defer`, which marshals
  arguments too, was already correct.

  Two things found alongside it, both needed to make a `go` of a 64-bit struct work
  at all: a composite literal is built in a variable before it is stored into the
  block, the target's C compiler refusing one as an assignment's right-hand side;
  and a negated wide constant is folded in that literal too, which needed the fold to
  run over the whole unary expression rather than its operands.
- **A conversion to a 64-bit type of a 64-bit expression was miscompiled** by the
  target's C compiler, yielding a value that varied from run to run — `int64(a - b)`
  on `uint64` operands. The same cast applied to a *variable* is correct, so the
  operand is now bound to one first. Only the board shows this; the host compiler
  computes either form correctly.
- **A `for` loop's condition was compiled against the wrong `s`** when its own
  variable shadowed one of a different type: the condition was rendered before the
  loop variable's type was recorded, so `for s := 0; s < 2; s++` inside the scope of
  a string `s` compared two ints as strings.
- **`go` could panic `out of cogs` while a cog was in fact free.** A goroutine marks
  its slot free in its epilogue, after the body ends — but the code that started it
  can learn the body is over *before* that: a receive of the value the goroutine sent
  last returns first. `go` then found every slot busy and gave up on the spot. It now
  waits for a slot before declaring exhaustion, which is sound because a slot held by
  a goroutine that really is running stays held, so the wait only delays a diagnosis
  the program was going to get anyway. Measured on the host shim: a program that
  starts seven goroutines, drains them and repeats failed 6 times in 400 runs before,
  and 0 in 400 after.
- **Several `init` functions in one package did not compile.** A package may declare
  as many as it likes and Go runs each in turn, but two of them emitted two C
  functions both named `init`, which the backend rejected as a redefinition. Each now
  takes its own name and they run in the order they are written, each on the state
  the ones before it left. A `func init` with a parameter emitted broken C, and one
  with a result was accepted silently; both are now refused with Go's message,
  `func init must have no arguments and no return values`.
- **A `select` over more than one channel did not compile.** Multiplexing several
  channels is the whole point of the statement, and the emitted C put each clause's
  value declaration between the previous clause's closing brace and this clause's
  `else` — which is not C, so the backend rejected it outright. The declarations now
  stand ahead of the chain. Every `select` test had used a single clause, which is
  how a shipped feature's headline use went uncompiled.
- **A `string`, slice or struct named result, or defer argument, emitted invalid C.**
  Both were zeroed with `= 0`, which C accepts for a scalar and rejects for an
  aggregate, so `func f() (s string)` and `defer g("x")` did not compile at all.
- **A conversion between two types of the same representation now works.**
  `bool(f)` emitted a call to a function named `bool` — invalid C — and
  `string(n)` where `n` is a defined type over string was refused as needing an
  allocation it does not need. Such a conversion builds nothing: it is the operand
  itself, and now emits no C cast at all, which also removes a cast to a non-scalar
  type that C does not have and only gcc was accepting. A scalar conversion keeps
  its cast, so a narrowing one still truncates as Go says.

  The conversions that would have to *build* a string, `string(r)` from a rune and
  `string(b)` from a byte slice, are still refused — the checker reports the first
  (it now types a conversion, so `string(rune(r))` is judged by what it converts
  from) and the emitter the second, where the representation is known.
- **A digit separator in a float literal did not compile.** `1_0.5` reached the C
  backend as written, where it is not a float at all but an integer with an invalid
  suffix. The integer forms had been normalized all along; the float one had not.
- **`--unchecked` left a negative shift count undefined.** The guarded shift kept its
  Go panic in a checked build, but an unchecked one has no panic to raise and fell
  through to a C shift by a negative count. It now compares the count unsigned, so a
  negative one yields what an enormous one does — 0 — rather than anything undefined.
- **A panic printed nothing when its output was not a terminal.** `abort()` discards
  a buffered stream, so through a pipe the panic line — and everything the program
  had printed before it — was lost, leaving a bare `signal: aborted`. `ogo_panic`
  now flushes first. The test suite's panicking cases assert the message from now on,
  which is what would have caught this.
### Tooling

- **`ogo fmt` dropped the space after a comma before a nested composite literal**,
  writing `{{1, 2},{3, 4}}` where gofmt writes `{{1, 2}, {3, 4}}`. The rule that
  binds a literal's braces to what they enclose fired on the brace after the comma
  too.
- **`ogo fmt` indented a label** with the statements it labels. gofmt stands it one
  level out, as `case` already did here — including a label that opens a `case`
  clause's body.

  Two gofmt behaviours remain unimplemented and are noted rather than fixed: binary
  operators inside a call argument are rendered tight by gofmt (`println(a+b)`), and
  consecutive one-line declarations have their bodies aligned.
### Testing

- **Every runtime trap now has a run case.** Divide by zero, remainder by zero and
  appending past a slice's capacity were emitted by the compiler and exercised by
  nothing, so the messages and the conditions that raise them were unverified. Divide
  by zero is covered through each of its four lowerings — signed division and
  remainder, which carry the check inside their guarded helper, and the unsigned and
  64-bit forms, whose divisor goes through a separate one.
- **Channels are now tested under contention**, on the host and on real cogs: two
  consumers drawing from one producer through a shared channel, a `select` over two
  channels fed by two more cogs at once, and a `select` whose send and receive
  clauses have to make progress against another cog doing the mirror image. Every
  other channel case has one sender and one receiver, so nothing pinned what happens
  when several cogs reach the same rendezvous together — which on this target is a
  hardware lock and a spin, with no scheduler to arbitrate. All of it passes.
- **A multi-package program is now compiled for the target and run on hardware.** It
  was exercised only by the host C compiler, so the one program shape whose lowering
  is about nothing but names crossing a package boundary — every top-level symbol
  mangled into its package's namespace, the whole program emitted as one translation
  unit — had never been through flexcc or onto a board. The program, and what it
  prints, are now shared by all three.
- **`ogo fmt` is run over the whole run-case corpus** and its output re-formatted, so
  a rule that chokes on, or churns, a real program fails a test. That is how the two
  formatter bugs above were found.
- **The `--unchecked` and `--release` builds are now tested.** Every run test built
  with the checks on, so a whole configuration of `ogo build` was pinned by two
  emission goldens and nothing else — a lowering that is correct only because a check
  stands in front of it would not have been noticed. The run corpus is now executed
  unchecked as well, and compiled for the target under each flag. All of it passes as
  it stood; the coverage is the point.

## v0.11.0

### Language

- **`switch` with an init statement**, `switch v := f(); v`, as `if` gained last
  release. The name is scoped to the whole statement — the expression switched on,
  every case expression and every clause body — and not beyond, so it may shadow an
  outer one while its own initializer still reads that outer one. The expression
  switched on may be left out, `switch v := f(); { case v > 3: }`, which switches on
  true with the name in scope. Only the `:=` form; Go also admits an assignment or
  an increment there, and one is now rejected by name rather than as a parse error.

  This is the portable spelling of OctoGo's own `switch v := f()`, which Go rejects
  as a syntax error. That form still works and means the same thing.

- **A method may be launched as a goroutine**, `go w.run(ch)`. Only a plain function
  could be before, so a worker with a method had to be wrapped in one. The receiver
  is evaluated and copied where the `go` statement stands, as Go evaluates it, so a
  write to it afterwards is not what the goroutine sees.

  The lifetime rule reaches the receiver like any other value crossing to a cog: a
  *pointer* receiver hands out the address of the receiver itself, so a local one is
  refused exactly as `go f(&x)` is, while a value receiver is a copy and crosses
  nothing unless the value itself holds a reference to the frame.
- **A composite literal may be ranged over**, `for _, v := range []int{1, 2, 3}`,
  which is how the idiom is written in Go. A literal is kept out of an `if`, `for`
  or `switch` header because its `{` would be the block's — but only when its type
  is a bare name: a `[` cannot begin a block, so the bracketed form has no such
  trouble and is now allowed there. The operand is bound to a local first, which is
  where a slice literal's backing array comes from.
- **A composite literal's type may be qualified**, `geo.Point{1, 2}`, so a value of
  an imported package's struct type can be written directly instead of only through
  a constructor that package supplies. Positional, keyed and empty forms all work,
  including nested and at package scope, where the value is laid out statically. The
  export rules apply inside: the type must be exported, a key must name an exported
  field, and a positional literal is refused for a struct with an unexported field,
  which it would be assigning to.
- **A list may end with a trailing comma**, which is what lets it be written across
  lines — the form gofmt produces, and the only readable way to spell a table:

  ```go
  var table = []P{
  	{1, 2},
  	{3, 4},
  }
  ```

  Go takes one in a composite literal, a call's arguments, a parameter list and a
  result list, and so does this; the lists where Go does not — an assignment's
  right-hand side, a `return`, a list of names — are unchanged. `ogo fmt` keeps a
  trailing comma where it does that work and drops one whose list closes on the same
  line, as gofmt does.
- **An array literal may be a composite literal's element**, `P{1, [2]int{2, 3}}`,
  which is how a record holding a fixed array is written — and so how a lookup table
  of them is. It was refused with `a [2]int literal is only supported as a
  variable's initializer`, true of a bare one but not of a nested aggregate. A
  package-level one is laid out statically, costing no start-up work.
- **A slice reached through an index may be read and written**, `s[i].v[j]`, and
  sliced again, `s[i].v[1:]`. The index before it left the field's header with
  nothing to measure a bounds check against, so the whole shape was refused; it is
  bound to a temporary now. A header is a view, so a write through it lands in the
  storage the field names. Still out: the same over a row of a multi-dimensional
  array, `m[0][:][1]`, an array being the one value C cannot name.
- **A slice-typed field of an indexed element may be assigned**, `s[i].v = xs` and
  `a[i].v = xs`. Its other fields already could; a slice-valued one was refused with
  `only simple and field assignment targets are supported yet`. What is assigned is
  the header, so the field ends up viewing the same storage the right-hand side does.
- **A slice expression may be indexed or sliced again**, `a[1:6][2]` and
  `a[1:6][1:4]`, over an array, a slice, a struct field or a string. Both had to be
  written as two statements before. The index is checked against the length of the
  expression it applies to, not the operand's. One shape is still out: `m[0][:][1]`,
  where an index has already consumed the operand the slice would be built from.
- **A slice expression may set the result's capacity**, `a[low:high:max]`. Without a
  heap this is how a region of a package-level buffer is handed out: appending to the
  region stops at its own end instead of running on into the next one's storage.

  ```go
  var pool [256]byte

  head := pool[0:0:64]     // appending stops at 64, not at 256
  tail := pool[64:64:128]
  ```

  Only `low` may be left out of the three, so `a[l::m]` and `a[l:h:]` are rejected in
  Go's words, and a string has no capacity for a bound to set. The new bound is
  checked with the other two, `0 <= low <= high <= max <= cap`.

### Behaviour changes

- **A `switch` guard may no longer be the blank identifier.** `switch _ := f()`
  declared `_` and then switched on it — reading a name Go says cannot be read — and
  compiled to a comparison against a C variable named `_`. What a switch switches on
  is now resolved like any other expression, which reports it.
- **A slice bound that is a constant out of range is now refused.** `a[1:9]` over a
  `[4]int` compiled and trapped when it ran; it is wrong however the program runs, and
  Go rejects it. The four shapes it covers — a bound past the extent, a negative one,
  and a pair out of order in either direction — are reported in Go's words at Go's
  column. Only an array operand qualifies: a slice's length and capacity are run-time
  values, so a bound against one can still only be checked as the program runs, which
  it is.
- **A `:=` whose left side is all blanks is now refused.** `_ := f()` introduces no
  variable, which every short declaration must do at least one of, and Go says so:
  it is `_ = f()` written wrongly. The rule reaches every form — a statement of its
  own, an `if`, `switch` or `for` init, a range variable, and a select's `case _ :=
  <-ch` — all eight of which compiled before. A blank alongside a name that is new,
  `a, _ := f()`, is unaffected, as are the forms that write no `:=` at all.
- **A variable declared in a statement's header must be used.** The rule every
  short declaration follows did not reach the ones that declare inside a header, so
  `if v := f(); true {}`, `switch v := f(); {}`, `for i := 0; ; {}`, `for i := range
  3 {}` and `case v := <-ch:` all compiled with the name unused. Go reports each of
  them, in the same words and at the same column this now does, and the emitted C
  drew an unused-variable warning besides.

  The one form left out is OctoGo's own `switch v := f()` with no init statement,
  where the name declared is what the switch switches on: its declaration is its use.
- **A package array's element may no longer be given a reference to a local.**
  `table[1] = local[:]`, where `table` is a package-level array, left it pointing at
  storage the function was free to reuse — the rule that refuses this for every other
  package variable was asking one environment for the target and arrays live in
  another, so every array target went unchecked. Declare the buffer at package scope
  and slice that, which is what the diagnostic asks for.

### Fixed

- **A receiver or parameter the body never uses no longer warns.** `func (b box)
  tag() int { return 7 }` and `func pick(a int, b int) int { return a }` are both
  legal Go — an unused parameter is not an unused variable — and both emitted C the
  host compiler reports as `unused parameter`, which the run tests fail on. The
  emitter already wrote a `(void)` for a receiver the source left unnamed and for a
  parameter with no name; a named one that is simply ignored is the same situation.
- **A string byte is unsigned.** `s[i]` is a `byte` in Go, but it was read straight
  off the string's `const char*`, whose signedness C leaves to the implementation —
  so on one where `char` is signed, any byte over 127 came out negative: summing the
  bytes of `"hé"` gave −44 where Go gives 468. The target's C compiler happens to
  make `char` unsigned, so this was right on a board and wrong under the host test
  compiler; the read is now cast either way. The runtime helpers already did.
- **A loop condition is evaluated on every iteration again.** Some expressions need
  a line emitted ahead of the statement they appear in — a field read off a call's
  struct result, arguments put in Go's order, a bounds-checked slice — and ahead of
  the statement is the wrong place when the statement is a loop and the expression
  is its condition. `for i := 0; i < mk().y; i++` called `mk` once and then tested
  that one value for the rest of the loop, where Go calls it before every test. Both
  conditional forms now carry the test at the top of the loop body instead, so
  `continue` still reaches the post step and `break` still leaves the loop.

  The post statement has nowhere to move to — it runs after the body and on every
  `continue`, which is what C's third clause is for, and that clause can declare
  nothing — so `for i := 0; i < 3; i = mk().y` is now refused rather than computing
  its value once. Compute it in the loop body.
- **A slice expression's bounds are now checked.** Slicing was the one indexing
  form that trapped on nothing: over a `[4]int`, `a[1:9]` produced a length-8 view
  of storage the array does not own and `a[3:1]` a length of −2, and both compiled
  quietly. On a part with no memory protection, writing through either is a write
  into whatever sits next in Hub RAM. The rule is Go's, `0 <= low <= high <= cap`,
  and a bound outside it panics with `slice bounds out of range`. Bounds a
  compile-time extent already settles — `a[:]`, or constants within an array's
  length — carry no check, and `--unchecked` and `--release` omit them as they do
  for indexing.
- **A slice bound is now evaluated once.** The header names the low bound in all
  three of its fields, so `a[next():5]` called `next` three times and built a
  header whose pointer, length and capacity were each computed from a different
  value. Go evaluates each bound once. This one is fixed in unchecked builds too.
- **A package variable could not be initialized from a call's field.** `var corner
  = mk().y` needs the result bound to a temporary first, and at package scope the
  line declaring that temporary was dropped — the emitted C named a variable it
  never declared, and the build failed. Package initialization runs from a
  synthesized function rather than from a statement, which is where the temporary
  used to be placed.
- **A switch guard is now declared like the variable it is.** The emitter wrote its
  declaration out by hand instead, and three things went wrong. A `switch v := v + 1`
  whose initializer names the variable it shadows read the new, uninitialized one
  rather than the outer one, so the switch silently took the wrong branch — the same
  bug `var x = x + 5` had. A Unicode-named guard, `switch δ` or `switch ε := δ * 2`,
  was declared under its source spelling while every use of it was escaped, so the
  build failed with an undeclared identifier. And a guard that is neither a plain
  variable nor a `:=` binding, `switch greet()`, bound a temporary that was not
  recorded as a variable, so a string one was compared with C's `==` on the header
  struct — which the backend rejects — rather than by content.

## v0.10.0

### Language

- **A bare receive statement**, `<-ch`, discarding the value — how one goroutine
  waits for another. It previously had to be written `_ = <-ch`.
- **`if` with an init statement**, `if v := f(); v > 0`. The name is scoped to the
  whole statement — the condition, the `then` block and every `else if` branch — and
  not beyond, so it may shadow an outer one. Only the `:=` form, which is what
  nearly every use is.
- **Array equality**, `a == b` and `a != b`, comparing element by element. Works for
  any comparable element type — scalars, strings, structs — and at any rank.
- **A call's result may be indexed**, `mk()[1]`, including through a field,
  `mk().d[1]`.
- **A field may be read off a call's struct result**, `mk().y`. It was refused
  because the target's C compiler miscompiles that read directly; the result is now
  bound to a temporary first, which reads correctly.

### Behaviour changes

- **A reference to a local may no longer be handed to another cog.** `go f(&x)` and
  `ch <- &x`, and the slice forms `go f(a[:])` and `ch <- s` where the backing array
  is a local — all four compiled and produced a program reading storage its owner was
  free to reuse. The two earlier rules of this kind are about a reference that
  outlives its referent; this one is about a reference that leaves the frame's
  control, since a goroutine runs until it returns and a receiver keeps what it took.
  Declare the buffer at package scope and pass a slice of it:

  ```go
  var buf [64]byte

  func main() {
  	var done chan int
  	go fill(buf[:], done)   // buf outlives every frame
  	<-done
  }
  ```

  An ordinary call and a deferred one are unaffected: both read the argument while
  the frame is still alive.

  A parameter may still cross — whose storage it is, is the caller's business — but
  **the requirement now travels to the caller**. A function that lets a parameter
  reach another cog, itself or by passing it to a function that does, may only be
  called with storage that outlives the goroutine, and it is the *call* that is
  refused:

  ```go
  func spawn(p []int) { go work(p) }   // parameter p reaches another cog

  func setup() {
  	var local [4]int
  	spawn(local[:])             // refused here, where the storage was chosen
  }
  ```

  That holds however many calls separate the two, across package boundaries, and
  through mutual recursion.

  **A reference wrapped in a struct counts as one.** Assigning a local's address or a
  slice of a local array to a field — or filling the field in a composite literal —
  marks the variable, and a copy carries the mark, so all four sinks refuse it:

  ```go
  var a [4]int
  var b buf
  b.data = a[:]
  go work(b)          // refused: b holds a pointer into local a
  ```

  The mark is per variable and never cleared, which is what makes it sound without
  per-field tracking. It is also the one place the rule refuses more than it must: a
  variable whose only such field is later overwritten with package-level storage stays
  marked. Two smaller holes closed with it — `s = a[:]` by plain assignment (only the
  declaration form was checked before), and any check on a scalar or pointer field
  target, which used to leave through a path that ran neither.

### Fixed

- **A goroutine argument wider than one word corrupted the goroutine's stack.** The
  block a `go` statement marshals its arguments into was sized at one word per
  argument, so a slice (three), an `int64` or `float64` (two), or a struct overflowed
  it — and it sits directly above the stack the new cog is about to run on. `go
  fill(buf[:], done)` produced a program that printed nothing and hung, with no
  diagnostic from either compiler. The block is now a union of every `go` site's
  arguments, so its size and alignment come from the types themselves.
- **A program could only ever start seven goroutines.** The seven-cog limit is meant
  to bound how many run at one time, and a finished goroutine's slot to be reused,
  but a goroutine that has just handed its result to the receiver is a few
  instructions short of stopping — and the eighth `go` statement reported `panic: out
  of cogs` rather than waiting out those instructions. So `for i := 0; i < 20; i++ {
  go worker(ch, i); sum += <-ch }`, twenty goroutines one after another with never
  more than one alive, died on the eighth. Only on hardware: off-target the shim's
  thread wins the same race.
- **A locally declared channel's storage is now static.** Its cell used to be a
  local of the declaring function, so `var ch chan int; go worker(ch)` — the
  ordinary way to write this — handed another cog a pointer into a frame the spawner
  was free to leave. The same change fixes a lock leak: the cell's lock was acquired
  on every call and never released, so a function declaring a channel could be
  called about fifteen times before the P2 ran out of hardware locks. The cell now
  belongs to the declaration site, so two concurrent calls of one function share its
  channel rather than each having one.
- **A call's arguments are now evaluated left to right**, as Go specifies. C leaves
  the order unspecified and the two compilers disagreed: the P2 backend went left to
  right, the host's gcc right to left, so a program whose arguments had side effects
  answered differently depending on which built it.
- **A deferred call in `main` could not capture an argument.** `defer f(x)` there
  failed to build with `Unknown symbol '_ogo_defer0_a0'`: the capture was emitted
  and the temporary it assigned to never declared. `main` was the only function
  missing that step, so the same code in any other function already worked.
- **Array equality silently answered `false`.** `a == b` on two arrays emitted C's
  `a == b`, where both operands decay to pointers, so it asked whether they were the
  same array. It compiled cleanly and was always false. Array ordering (`a < b`),
  which Go does not define, is now refused rather than doing the same thing.
- **A mixed short declaration silently computed the wrong answer.** In `a, b :=
  f()` with `a` already declared, Go assigns to `a` and declares only `b`; the
  emitter declared both, so the C had two declarations of `a` in one block. The
  target's C compiler accepts that with a warning and then ignores the second, so
  the build *succeeded* and `a` kept its old value. Affected every form — a
  multi-result call, a value list, a receive, and `s, ok := append(s, x)`.

## v0.9.0

### Language

- **`fallthrough`** in an expression switch. It is legal only as the last statement
  of a clause that is not the switch's last. Note it is now a **reserved word**.
- **`&^`**, the bit-clear operator, is a real operator rather than two tokens that
  happened to compute the same answer. `ogo fmt` no longer rewrites `x &^ y` into
  `x & ^y`.
- **`break` leaves a `select`**, as it does in Go.
- **Multi-dimensional array literals**: `[2][3]int{{1, 2, 3}, {4, 5, 6}}`, at any
  rank, with rows written type-elided or with their type.
- **Package-level tables**. An array or slice literal may initialize a package
  variable, with the type written or inferred — `var sizes [4]int = [4]int{1, 2, 4,
  8}`, `var primes = []int{2, 3, 5, 7}`. Each is laid out statically, so it costs no
  start-up work.
- **Slicing a row** of a multi-dimensional array, `m[i][:]`. The result aliases the
  array, so a write through it is a write to the array.
- **Structs may refer to themselves**, to each other, and to a type declared later:
  linked lists, trees and graphs now build.
- **`nil`** as a slice value (`s = nil`, `var s []T = nil`, `return nil`), compared
  against a slice (`s == nil`), and passed as a slice argument (`f(nil)`).
- **`append(s, a, b, c)`** with several values, and **`b := a`** copying an array by
  value.
- **The `p2` package gained the hardware locks**: `NewLock`, `TryLock`, `Unlock`,
  `FreeLock` over the P2's 16 locks — enough to write a multi-producer structure in
  user code.

### Behaviour changes

- **A slice may no longer outlive the storage it views.** Returning one whose
  backing array is a local of the frame is refused, as is storing one in a
  package-level variable or a field of one. The header outlived the storage, and with
  no heap there is nowhere to promote that storage to, so the reader saw a dead frame
  — usually getting the right answer anyway, until something reused the memory. Use a
  slice over a package-level array, or over one the caller passed in.

- **A constant that does not fit its type is reported wherever it meets one.**
  Previously only a written target type was checked, so `var x int = 1 << 40` was
  rejected while `var x = 1 << 40`, `x := 1 << 40`, `return 1 << 40`,
  `println(1 << 40)` and a later assignment to an inferred variable all passed and
  silently truncated.
- **`nil` is only assignable to a pointer, slice or channel.** `var n int = nil` and
  `return nil` from a string function used to be accepted and emit a zero; the
  string forms used to fail in the C backend instead, naming C you never wrote.
- **A `break` makes a `switch` or `select` non-terminating**, so a function that can
  fall past one without returning is now "missing return" rather than a C function
  that runs off its end.
- **`fallthrough` is a reserved word**, so it can no longer be used as an identifier.

Each of these rejects a program the previous release accepted. All were verified
against real Go, which rejects them too.

### Fixed

- A package-level name matching a field of the goroutine runtime — `done`, `used`,
  `cog`, `args`, `stack`, `slot` — broke the build outright as soon as the program
  used `go`. `done` is about the commonest name in Go for a completion channel.
- `struct` equality miscompiled when a field was named `a` or `b`.

### Tooling

- The `ogo smith` oracle fuzzer, which compiles generated programs and checks a
  self-verifying checksum, now covers the full integer operator set, compound
  assignment, fixed arrays, slices (`make`/index/`append`/`len`/`cap`) and function
  calls.
- The language-feature policy is written down, in `specs.go` for language users and
  in `CLAUDE.md` for contributors: OctoGo aims to support what pre-generics Go
  supports wherever that is feasible on the target, and a construct that does not
  work is work not yet done rather than a decision taken. The deliberate exceptions
  are the hardware-rooted ones — no heap, a goroutine is a cog, a channel is a
  hardware lock — plus interfaces, whose dispatch model is unsettled, and generics,
  which are not supported, not planned, and not ruled out.
