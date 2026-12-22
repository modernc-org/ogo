# Lessons

The journal CLAUDE.md carried until 2026-10-14: what each probe, sweep, mutation
batch, domain program and review found, how it was found, and the rule each finding
left. It is the record behind the rules, not the authority on the code: `specs.go`
is the language, `internal/octogo/octogo.go` the compiler's design, and CLAUDE.md the
current state, the working rules and the index of the rules this file explains. A
paragraph here describes the code as it was when it was written; where it disagrees
with the code or with CLAUDE.md, they are right and it is history. Its pointers
"above" and "below", and to sections such as "Code generation" or "the smith
notes", are to CLAUDE.md as it stood, now split between it, this file and
`doc/REGEN-HISTORY.md`.

Every rule CLAUDE.md's index lists is in bold here, word for word, so `grep -n` of
its first words finds the story behind it. A new finding goes into the section of
its row, or into a new section at the end of "The probe journal"; the rule it leaves
goes into CLAUDE.md's index as well.

The sections: The probe journal; Implementation status, as CLAUDE.md had it on
2026-10-13; The language feature policy's history.

## The probe journal

**A MUTATED PROGRAM IS A PROBE OF THE FRONT END** (2026-10-05). The run cases'
sources, each changed once -- a line deleted, duplicated or swapped with another, a
character dropped or inserted, a few deleted -- 28,000 of them through dumpc under
the cap: what an editor hands the compiler mid-keystroke. Three crashes, each a Go
panic: the scanner, finding no lexeme (an unterminated literal), recorded "invalid
token" and returned a token at an index no token had, which the next reader asked
of; a file whose parse FAILED was still walked by phases 2-5, its declarations not
declared and its tree not what was written (newFile discards it now -- its errors
were already dropped afterwards, BuildModule), which a unary operator left without
an operand met as a nil; and a constant declaration's evaluation had no case for a
dereference, `const g = step ** 3`. `ogo fmt` over 5,000 of them crashed on none.
**A front end is fed what is half written, not only what is right or wrong.**
A second round of 30,000, each changed up to three times, found one more crash,
and on a VALID program: a line swap moved `var y [4]byte = dev().rx` to package
level, and a package variable initialized from any field of a call's result --
`var n = dev().n` -- crashed the compiler in v0.48.1 as now, the temporary the call
is bound to recorded in a map of locals package scope had never made
(resolvePkgVarTypes, emitPackageVars make it). No sweep had written a package
initializer of that shape; a mutation moved a statement there by accident.

**A MUTATION WITH GO AS THE ORACLE IS A PROBE OF THE CHECKER** (2026-10-05). The
same run cases mutated by one TOKEN rather than a character -- a name swapped for
another in scope, an integer literal for a string, a float, a bool, nil or a rune,
a `&` added or dropped, `:=` for `=` and back, an operator for another, an argument
dropped -- each mutant through a Go twin (GOARCH=386) and dumpc. Of 3,000 mutants Go
refused 2,451 and this compiler took 89 of those; 39 are refused now. The rows they
opened, each a rule written and never asked in a position: nil as an index, a
bound, a print argument, a range, a min, a switch tag and a constant; an element of
a literal ELIDED inside another; a store through a pointer CONVERSION, bare and
parenthesised (checkConvTarget, convPlaceType); the arguments of a call through a
call's result or an element as a STATEMENT, where the same call as a value was
checked (checkValueCallSteps); a slice from `make` with no type for any walk
(madeSliceType); a package variable whose initializer names one declared BELOW it,
checked before that one had a type (demandVars resolves it first, as constants
are); a field PROMOTED through an embedded struct, or named by its type, which
every walk typing a selector skipped -- "not modelled here" -- so `o.n = true`
built in silence (fieldTypeVia, Go's shallowest-depth rule, across a package too);
and an array LITERAL's bound, evaluated where a type is declared and nowhere else,
`[true]int{1}` built in silence. **Go's verdict on a mutant is the cheapest oracle
there is: a program one token from a valid one is what a user writes by mistake.**
Of the 50 then still taken, 22 were Go's "declared and not used" -- `=` mistyped as
`:=`, the shadowing mistake Go's rule exists for, which built in silence. The rule
counted uses BY NAME ("at the cost of not distinguishing ... shadowing", its comment
said), so a read of the outer variable counted for the new one. A read counts for
the variable it RESOLVES to now (noteRef, from checkFactorNames and every
assignment head, noteHeadRefs, recorded in the scope the checker reads it in -- a
value is read before its own statement's names are declared); a name nothing
resolved -- a field, a key -- still counts by name, so the rule errs toward taking
a program. Two traps met: a type switch's clauses bind their own declaration of the
guard's name, which a read resolves to (clauseOf links it to the guard's, the one
recorded), and a lookup leaving a function literal records a CAPTURE, so resolving a
`:=` target's name there before the statement declares it refused six run cases as
captures (findQuiet looks up without the bookkeeping). The net was every probe
program of the scratchpad -- 356 flipped on the first version, all type switches,
and none on the last. Of the 89, 30 are taken now: the rest are loud at the backend
or rarer -- a builtin indexed, a non-function called, `&iota`, a type named as a
value, no `main`, a struct passed for a `*Builder`. The tools are throwaway
(gen.py, verdict.sh, tbuild.sh in the scratchpad); tbuild.sh builds each taken
mutant for the TARGET, which ranks them -- SILENT first.
A second batch, 3,000 more with three more edits -- a type name for another, a `*`
added or dropped, a field for another -- had 73 taken, 30 of them silent: a star
over a call as a statement (`*println(x)`, `*pf()`) and as `go`/`defer`'s operand,
the call run and the star dropped; `*n++` for an int n, the `=` form's question
never asked by `++` and `+=`; a pointer conversion heading a store, asked of its
operand as a value and not as a target; a range `=` of arrays of another length,
and of a literal's elements (rangeElemTypeAt typed no literal); an element of a
bracketed literal in an operation, which had no Kind (factorType); and a
conversion in PARENTHESES, `(int)(f)`, which had no Kind and no name, so a variable
declared from one was asked nothing. Following one false refusal the net showed
(the probe's own `unsafe/mp`, older than the batch): a method of another package's
type whose result that package spells qualified, `unsafe.Pointer`, was named as
the RECEIVER's package's, `hub.Pointer` (importedMethodResultType dropped the
result's qualifier and homeQual put the receiver's on it), and its Kind was read
nowhere, requalifiedSig failing on a qualified name (importedMethodKind reads it in
the method's own file). 37 are taken now, all loud at the backend but three:
`println` of an array or a struct field of one, which this compiler prints by
design, and a variable named `string` (a type name, which no read resolves, keeps
it "used").
A third batch -- two arguments swapped, a literal for a big one (300, 70000, 2^32,
`1 << 40`, `-129`, `1e3`, `0x80000000`), a value converted to another type, a result
dropped -- had 85 taken and FOUR COMPILER CRASHES, each out of memory: a constant
shift computed exactly at any count (`1 << 0x80000000`; go/types bounds it at 1074,
and so does the folder now, checkConstShiftBound asking it where a declaration's
folding drops the folder's report) and a literal laid out position by position up
to a key of `1 << 40` (litPositions; checkLitKeys bounds a key by int, by an
array's length and by the 512 KB of Hub RAM). **A constant's SIZE is a row**: the
sweeps had crossed a constant's spellings and types, never its magnitude, and every
position a constant sizes something -- a key, a length, a capacity, a shift, an
index -- took one past what the compiler or the target holds. Beside them: a
float-spelled index or bound, `a[1e3]`, which the emitter's bound check did not
read (foldIndexConst), constant slice bounds out of order on a slice, a switch tag,
a shift count past a uint, `int64(i)++` as a for post, and `-*p`, which had no
Kind. 15 of the 85 are taken now, eight of them the `println` extension. Over the
three batches, every one of the 1,838 mutants Go accepts and this compiler did is
accepted still.
What all four batches still left taken, 56 mutants once `println` of an array (the
extension) and a missing `main` (`ogo build`'s to refuse) are set apart, were loud
-- a C error about generated code each -- and two things about them are worth
keeping. Probed alone, a third of them were REFUSED: the mutant's line was taken
because of how a variable in it was DECLARED, not because of the rule -- a package
variable from one call of several results (varSpec typed only one value per name),
a variable from a call of a call's result, `a := pick()(4)`, recorded as a FUNCTION
(exprCallee answered for any number of calls and every caller read the callee's
results; exprCalleeCalls follows them now), both variables of a comma-ok assertion
to an interface (only a pointer's was typed), a `make` stored into a field.
**When a mutant is taken, probe its line alone before writing a rule: what is
missing may be the variable's type.** And a constant's operation over two classes,
`const x = 1 + "s"`, was folded by go/constant to an unknown value without a word,
so the constant was taken even where it was used, and a blank constant was never
evaluated at all (blankConsts). Of the 14 then left, six were the declaration row
again, and each opened one: an EMBEDDED field had no TypeNode, so a literal's value
for it was asked nothing (checkStructLit gives it the type it names); a variable
whose type is an int by its origin -- an untyped constant's `n := 1`, `len` or `cap`,
a range's index -- had no identity, and typeIdentity's silence let it into any
defined type over int (it answers for those three now, and for nothing else: a range
VALUE over a []Word is a Word, which is why the silence was there); a pointer from
`&x` of a Kind asked nothing of what was stored in it; a slice of a defined string
type lost the type, the string branch returning before the name was asked; and a
variable from a several-result call had a name and no type for varTypeAt
(typeFromResult records it). 8 are left, each loud or Go's own cascade -- an unnamed
struct type's field order, `&iota`, `**np` of an `*int`, `printf(...)` as a value. A
call of a call whose result is a slice, `var s string = mk()(1)`, has no type yet now
that exprCallee no longer misreads it.
A fifth batch -- a method name for another of the file's, an argument duplicated, a
literal's type for another, a field selector dropped, a return value duplicated --
had 111 taken, 66 of them `println` of a struct or an array (dropping `.x` leaves
one), and of the other 45, 28 are refused now. Rows: a TYPED CONSTANT as a receiver
was no receiver at all (checkMethodCall asked variables only); a call whose method is
chained, `pick(1, 1).Show()`, was asked as an expression and not as a statement,
deferred or started (leadingCall, which for a defer reads the statement's steps, its
first child being the keyword); a chain on a parenthesised value or a literal checked
its first call only (reportCallChainWalk -- with the pointer rule kept off, the walk
there beginning at no storage, which falsely refused `(c).Inc()` of a variable on the
first try); the predeclared Builder, with no declaration, stopped every walk that
reached it through a field (callChain.builderCalls) and had no result types
(methodSingleResultKind, zeroResultCall answer for it now). 17 are left, positional.
A spec file marked `// COMPILE` carried an `// ERROR` annotation nothing met until
`l.sb.Flush()` was checked (builder.ogo): **an ERROR line in a COMPILE file is an
expectation nobody checks** -- the marker was dropped.
The 17 closed in the next sitting (mutation_refusals6.ogo), each a value or a target
some rule had never been asked about: a comma-ok flag and a select clause's whole
target of no Kind (checkOkFlagTarget, checkRecvIntoTarget), `&*p` (addressOfInfo), a
method with no result at the end of a chain (zeroResultCall asks callChainWalk), a
PROMOTED method's results (callResults), a variable of a defined slice type appended
to (checkAppendValues reads the definition), a range over a sliced literal
(bracketLitStepsType) and over a variable of a defined array type (rangeElem). And the
66 `println` of a struct were NOT the extension this file had called them: specs.go
refuses a struct, and alone one was refused. Among other arguments one printf took
them all, and every argument but a string, a slice and a bare array VARIABLE went
under `%d` (isScalarPrint) -- a nil pointer `0`, an interface a word, an array
field's address, `1 26412 2` on the board for `1 [0 7] 2`. **A note calling a row
"by design" is checked against specs.go before it is believed.** The one left was a
parameter named like its type, `func take(reading reading)`, and it was a row: the
checker resolved a variable's recorded type NAME where the variable is used, which
the variable hides -- a result type named like the receiver was "not a type", a
method of a Kind type missing, and every rule asked of a struct type answered nothing.
A function's receiver and parameters are typed in the package scope now (Go's scope
for them is the body), a local hiding a type keeps the scope it was declared in
(declaredAt), and a lookup by a variable's type name passes a variable named like it
(typeDeclNamedIn, varTypeDecl) -- which a written head asking "is this a type" must
not, so the method-expression reader asks for the variable first. The emitter had
the same row: `cb(2)` for a parameter `cb cb` was a conversion (convType asks
localName). 75 programs of the row agree with Go; of the 10,347 mutants both refused
across the batches one was taken again, an older regression the list kept: a range
over a variable of a defined array type had no element. **A batch's REJ/REJ list is a
net too**: re-run it, and a mutant taken since is a row lost.
A sixth batch (gen6.py in the scratchpad: a struct field's type changed, a type
wrapped where a variable is declared, `T` to `[]T`, `*T`, `[2]T` or `chan T`, an
element added to a sized array literal, a name dropped from a several-name `:=`, a
control keyword swapped, an argument for nil or a literal of another kind) had 140
taken of 3,000, 54 of them `println` of a slice, the extension. The rest were twenty
rows, and the largest was the commonest literal there is: a SLICE literal had no
category for any rule -- nonBoolOperand typed an array literal through valueTypeAt
and a slice literal not at all -- so `num([]int{1})`, `int([]int{1})` and `var s
string = []int{1}` were taken (bracketLitCategory reads the brackets, as
sliceOrArrayOf reads a variable's initializer). Beside it, a function literal and a
pointer conversion `(*Sq)(nil)` had none either; a literal of a type written out, a
variable of one and a named struct literal were asked nothing where an interface is
wanted (`show(failure{})` was emitted as a struct passed for the interface, C no
compiler takes); a receiver was read by its NAME, so `func (t []T) m()` declared a
method of T; and an `if` or `switch` header declaring several names from one value
typed none of them, where the `for` header typed a call's (headerValueTypes). Two
false refusals came out of the nets and were older: `ws := make([]W, 1); ws[0].done
<- v` was "not a channel", the send rule refusing what it could not resolve, and
answering for a typed constant's method made `Two.Add(One).Int()` "type int64 has no
method Int" -- methodSingleResultName asked a variable's declaration only, which the
run corpus showed (accdiff). **A rule that refuses on failing to resolve is a false
refusal waiting for a shape it does not know**; the send keeps the refusal only
where the walk fails too.
A seventh batch (gen7.py: an index or a call added to a name, `defer` or `go` put
before a statement, a receive arrow added or dropped, a slice type made an array and
back, the range operand changed, a receiver toggled between value and pointer) had 22
taken of 3,000 and 177 refused that Go takes -- all of those by design (a value
receiver's method value, a local's address handed to a goroutine, a defer in a loop,
a printf verb checked at compile time) but one loud gap: `go` of a BUILTIN, `go
println(x)`, `go close(ch)`, "only `go f(args)` ... is supported yet", 142 of them,
which Go takes and no program seen needs. The taken rows: the element of a STRING,
`b[0]`, had no type where it stood -- factorType typed an index of an array or a
slice and of nothing else, so `var s string = b[0]` was written as a byte stored in a
string header; `++` and `op=` asked their index target nothing the `=` form asks
(checkIndexBase, shared now); names declared from a call of several results through a
function VALUE or a function FIELD were typed by nothing (callResults reads a
variable's funcSig, exprCallResults the callee's type through valueTypeAt); and the
constant folder took `big()` and `big[0]` of a number for an unknown value.
An eighth batch (gen8.py: a keyed literal made partly positional, an untyped constant
given a type, a case duplicated, a parameter dropped, var and const swapped, a key
duplicated, a receiver retyped) was nearly all refused alike -- 4 taken, 10 refused
that Go takes (string building from a var, by design; a duplicate `case true`, an
implementation restriction Go allows) -- and found one CRASH on a valid program:
`const Two int16 = 2.0` kept its float value, and `xs[Two]` asked Int64Val of a float
(checkConstOverflow stores the integer now). The four taken: a call leading a select
receive target asked nothing, and a type switch on the empty interface WRITTEN OUT,
`var e interface{}`, had no interface name for its cases to be asked against
(typeSwitchIface reads it as any). A non-empty interface written out as an
operand's type was asked nothing there until 2026-10-11 (AN INTERFACE WRITTEN OUT
IS A TYPE). Sweeping the crash's row -- a constant
whose value is of another class than its type, or an untyped whole float, in every
position wanting an integer (91 programs) -- found no more crashes and three rows:
a literal KEY and an array LENGTH from `const K = 2.0` were refused (the emitter's
litKeyIndex and the checker's arrayBound asked for an integer constant, where Go asks
for one representable by an int; constLengthValue, foldIndexConst), and a switch on
an untyped constant compared its cases with the untyped kind, where Go converts the
tag to its default type first. **A constant's CLASS against its TYPE is a row**:
`2.0` for an int16 and `2.0` where an int is wanted are each a spelling Go folds.
A ninth batch (gen9.py: a second result given, make's, len's and copy's arguments
changed, a field renamed, `&` on a call's result, nil for 0, "" or false) had 16 taken
of 3,000 and none refused that Go takes. The rows: a value of a predeclared Kind into
an interface was asked by no rule but a variable's declaration (checkImplements asked
names and pointers; `return false` for an error COMPILED), the constant folder dropped
a unary `&`, `&` of a function literal or its call was taken where `&f()` was refused,
and a method of several results reached through a chain typed none of its names
(exprCallResults asks callChainWalk's calls). The board sweep of fuzzer seeds
2001-2500 with 331f03a, the generator unchanged since 651a7f5: 470 passing (three on a
second load, the loader's "sendAddressSize: timeout" and "Error writing port"), 30
outgrowing a cog, none failing; and 2501-3000 with e28a36f: 463 passing (six on a
second load, the first printing nothing), 37 outgrowing, none failing; 3001-3500
with 244d414: 469 passing (seven on a second load), 31 outgrowing, none failing.
**The mutation sweep turned on a DOMAIN program** (2026-10-06): two programs written
for the round -- a bitmap library (a font table, a canvas of byte rows, Bresenham,
midpoint circles, flood fill on an explicit stack) and a stack machine (iota opcodes
with String(), a fault kept in the machine since a literal's address cannot be
returned, an assembler over the strings package), three packages each, matching Go on
the host and the board -- each mutated 1,500 times in ONE file with every edit above
(semdom/gendom.py, verdom.sh: the Go twin is a module). 34 taken, and the rows were
the boundary's and the shapes' the run cases lack: a conversion to ANOTHER package's
defined type asked only its operand count (checkConversionToKind), a struct FIELD or
ELEMENT into an interface asked nothing (storageOperand), a case constant its tag's
type cannot hold, a string's element as a list target, a for post's `+= nil`. And one
false refusal of a valid program: `len` of an array type Go makes a constant was
recorded for the emitter by the constant folder only, so `n == len([2]int{})` was
refused (checkFactorNames records it wherever the call stands). **A program's own
mutations are the run cases' mutations for the shapes it brings**: the single-file
batches had no second package to convert into.
A third, a worker pool on two cogs (jobs behind an interface in a package table,
embedded base types, requests over an array of channels selected beside a quit
channel), matched Go on the host and the board once one line was written another way:
`name := job.Table[2].Name`, a method value of an INTERFACE value, was "cannot infer a
type" -- refused by design, Go saving the interface value as it saves a pointer's
(methodValueSavesPtr), and said so now (reportIfaceMethodValue). Its 1,500 mutants had
8 taken: a value received from an ELEMENT of an array of channels or from a channel
field had no type in any declaring form (chanFactorElemInfo and recvElemType walk the
channel now), and a star over a channel in a send. A range over such an element
channel and a parenthesised receive's field, `(<-reqs[0]).ID`, were left untyped,
and were closed on 2026-10-06 with their row: 11 of 18 programs Go refuses were
taken -- a range over a channel FIELD declared its variable an int index -- and a
receive had no case in operandType, the walk every rule asks (recvElemType answers
it, `<-<-cc` an arrow at a time); a parenthesised receive is walked from its type as
a literal is, so `(<-in).Arr[1:]` and `(<-in).bump()` are refused as for a call's
result (checkParenChain, isRecvExpr). Probing the valid side found a SILENT fault
older than it: a method called on a parenthesised call or receive with an argument
of an effect ran the argument first, `(get()).add(<-in)` and `(<-in).add(<-in)`, on
the host and the board -- emitParenMethod left the head inline in the C while
argsCText bound the argument ahead of the statement; it binds an effectful head
first now -- and a method called on a parenthesised receive as a STATEMENT,
`(<-pc).set(7)`, was "unsupported call target" (emitCall writes it through
emitParenMethod). Still loud: a field selected on a channel, `in.n`, refused by the
emitter in its own words, and `defer`/`go` of a method on a parenthesised receive.
**A head the emitter writes as text is asked where its effects land against the
arguments'**: the unparenthesised chain had been right all along.

**A MUTANT GO ACCEPTS IS A PROBE OF THE EMITTER** (2026-10-06). The mutation
batches had judged each mutant by whether it COMPILES; the 5,366 run-case mutants Go
and this compiler both accept are valid programs of odd shapes, and none had been
run. Each was run against its Go twin (GOARCH=386, the batches' twin.go.txt for
printf and the Builder) on the host shim -- outcmp2.sh in the scratchpad, an
address normalized, a runtime panic named by its kind, a panic's trace and the exit
status after it dropped, the host's stdout unbuffered (stdbuf) so a panic lands
where Go's does, a package `var ch chan T` made in the twin, Go's println of a
slice set apart. 4,350 matched at once; of the rest most were Go's or by design: a
println of a slice (the extension), an append past capacity, out of cogs, a panic
halting its cog with the defers unrun and every cog printing its own, float64 being
32 bits, Go/386's own mis-rounding of int64 to float32, an order Go leaves
unspecified, goroutine timing and poll counts, and a print whose later argument
panics, which writes what came before it (Go evaluates first) -- that one left as
it is. Six were faults, five of them SILENT and in every release: a constant
prefix of a level computed in C's int (constPrefixLevel), a range key the body
writes being the loop's counter (bodyWrites, keyDecl), a `continue` in a select
clause taking the select's own C loop (loopContLabel), a defer in a select clause
or past a goto replayed unflagged (deferConditional), an array of Stringers under
printf not binding what follows it (formatCallsMethod asks arrayShapeOf), and a
call through a NIL function value calling address zero (fnValueChecked, and the go
trampoline's check). **A mutant that compiles is run**: the oracle that judged its
acceptance has an output too, and the shapes a mutation makes -- a key written, a
`continue` moved into a clause, a constant made wide -- are the ones no run case
writes. The domain programs' 6,053 mutants of that kind, run the same way the next
day with those fixes in, had 5,579 match and nothing silent among the rest: goroutine
races, endless loops on both sides, Go's stack overflow, the partial print, a panic
in the middle of a line (the harness's), the twins' Builder panicking where the
spec's truncates. Two loud gaps were left: `%q` of a rune Go's tables call
unprintable, U+202C, written raw where Go escapes it (the tables would cost the
target kilobytes), and a call of `main`, which C does not see declared.
The batches had been written to find what is REFUSED, and most of their mutants are:
a mutator meant to keep programs VALID (genv.py: a literal moved, an operator
swapped within its class, a statement duplicated, wrapped in an always-true if or
swapped, a continue or a break behind an always-true test, a defer inserted) made
6,000 of the run cases of which 5,114 both compilers accept. Run against Go, none
differed but by design or by a race -- most were the defers a panic leaves unrun, a
`defer println` inserted ahead of one -- and judging them found one compiler CRASH,
out of memory padding `[2147483647]Named{...}` to its length (refused now as larger
than Hub RAM), and three checker rows: a compound `/=` and `%=` by a constant zero,
`-*pp` of a pointer to a pointer, and a value of a defined type an operation, a
conversion or a call MADE into an interface (`take(y * 2)` reached C), a variable in
parentheses with it (isMadeValue). **A mutator that keeps programs valid is the
emitter's probe; one that breaks them is the checker's** -- and each finds a little
of the other's. The same mutator over the 34 domain programs (genvdom.py, 200 each,
5,862 both accept) found three more: a function LITERAL with results was never asked
for a missing return, `func() int { }` taken, its C falling off the end; a
conversion of a constant to ANOTHER package's type was no constant
(`lib.Perm(1) << 3` "is not a constant", its overflow unasked; constConversion reads
the qualified form); and a program calling its own `main`, `go main()`, re-ran every
package initializer at each call, silent on the board (mainReferenced guards it, and
declares main for the host). Its differences were otherwise races, timing, sizes the
host's stack cannot hold, and one known: a printf whose argument's String() prints
writes that output in the middle of the line, Go's fmt formatting the whole line
before it writes it.

**A MUTANT IS RUN ON THE BOARD, AND SO IS EVERY CHANGE TO A CHECK** (2026-10-07).
The valid mutants had matched Go on the host and had never run on the target; the
run-case mutants whose change is a constant or an operator -- value edges, the
target's typing rules -- were built and loaded one by one (bmut/ in the scratchpad:
prep.sh writes Go's normalized output and builds, brun loads under the board lock
and reads until the output equals Go's). The first board-only difference was not
the mutant's: its parent run case panicked, "nil pointer dereference". The check of
a call through a function value written the day before was `p == 0`, and the
target's compiler compares a FUNCTION pointer by calling its system module's
funcptr_cmp, which takes the ADDRESSES of two method pointers and is handed the
values, so it compares the memory at p with the memory at 0. A function named in a
static initializer is stored as its method-table index shifted up by 20, which is
address 0 again: every entry of a table of functions in a package variable compared
nil. The check panicked, and a program's own `if h != nil { h(x) }` had skipped the
call in every release (doc/funcptr-compare-nil.c). Every nil test of a function
value is a test of its word, `!f` (emitFuncNilTriple, nilHelperDef, the go
trampoline's); no listing of the corpus calls funcptr_cmp now. The run case stood in
the table the board runs, the host's compiler compared right, and `make board` was
not run after the check went in, so v0.49.0 was tagged with it. **A change to what
the emitter writes around every call or every dereference -- a check, a helper -- is
run through `make board` before it is committed.** Of the 2,031 run-case mutants
that built, 1,918 matched Go on the board at once and 87 more once rebuilt with the
fixes (most first lost to the loader, the port shared). What differs is known: a
print whose later argument panics writes its earlier ones first (Go evaluates them
all), two cogs' panics interleaved, a race the mutation made (two receivers on one
channel), and loops of 2^31 passes the 15 s the runner waits cannot see end.
The same run's refusals were the target's, each about a package table: a package
array with its type WRITTEN was a static initializer whatever its elements, `var ga
[2]int = [2]int{gx, 1}` naming a variable in one (the inferred form asked
staticLitElementsOKLevels; this one never did); an array of rows of ROWS padded
past its written rows took `{0}` for a row, which the target's static initializer
reads as a partial row and fails on (doc/partial-aggregate-init.c; braced to the
row's rank now); and a table of functions with its type left out was copied from a
local of the whole table, at 65535 entries a store instruction each, past what a
call reaches -- a function's name counts as a static initializer now (staticInitOK),
which moved every fuzzer seed's `var agFn = agMod` and 16 run cases into data. The
assembler's "Operand for call is out of range" is the program's size, as "exceeds
maximum of" is (callOutOfRange): a local array of 512 KB met it. gcc took every one
of these, so no run case had held them; TestTargetBuild does now.
The domain mutants' run added one more refusal: `hist[v>>12]++` of a byte v, the
count past the width going to a helper with an `(int64_t)` cast, and the target
refusing `++` of ANY target holding a cast to or from a 64-bit type -- an index, a
call's argument, under a dereference -- "bad cast of expression", where `+= 1` of the
same target builds (doc/incdec-64-cast.c). Every increment of a target that is no
plain name or field path is `+= 1` (incDecC), 261 corpus programs changed in that
alone, and the backend compiles the compound form no larger (137 of 152 the same
size, the rest smaller).

**A GOROUTINE'S STACK IS READ OFF THE LISTING** (2026-10-07). A domain program --
Conway's Life on a 64x64 torus of uint64 rows, one generation a 512-byte local --
matched Go on the host and on the board printed every line right and then
"goroutine stack overflow": its goroutine had run past the 256 longs of its slot,
and the fence the runtime keeps at the slot's end (ad90bef; specs.go's TODO had
said it was abandoned) was read only as the goroutine ENDED. p2-11's disk cog is
the same by its listing -- turn, find, fat.Volume.Find (a 708-byte frame), file,
next, hold come to 1488 bytes before the device call -- and never ends, so nothing
looked. The backend's listing has the whole story: a frame is `mov COUNT_, #n` and
`call #pushregs_` (n registers and three longs of its own) plus `add ptra, ##m`, a
function with no frame keeps its return in the cog's hardware stack, a call is
`call #name`. internal/build/stack.go reads it (readStackNeeds) and compileSized
compiles the same C again with slots that fit (octogo.WithGoStack), every slot the
deepest goroutine's size, unless --gostack asked for one. Three things a call graph
of a listing has to get right, each met: a call through a register is a call of
every taken function ON ITS SIDE -- the library's FILE functions reach the library's
handlers, the program's function values and tables the program's (the program's
side is what the C defines); taking one set for both joined everything into one
component through the I/O handlers. Recursion is a cycle of DIRECT calls, and
answers "unknown" (the slot stays 256); a cycle through an indirect call is the
library's -- flush calls a FILE function that calls flush -- and is taken as its
deepest simple path, a search over (function, visited set) for a component of 20 or
fewer and the sum of its frames past that. And a library function that reads ptra
into a register formats into the memory past it unreserved (the number printer):
256 bytes. Measured: dom29's goroutine reaches 272 longs on the board (prefilled
slot, high-water read as it ended) and the listing says 413; five run cases the
listing puts past 256 reach 23 to 120 -- the bound counts the panic's print chain and
every interface method an indirect call might reach, which is what a bound costs.
Of 478 run cases starting goroutines the median need is 158 longs and 5 exceed 256;
p2-11's is 809, 15 KB more Hub RAM for its seven slots. The same reading bounds the
MAIN cog, whose stack is the rest of Hub RAM: a program whose image and deepest main
stack exceed 512 KB is refused (the corpus's largest is 471 KB; main needs 5 KB at
most there). Where main reaches a recursion its need has no bound, and it was asked
nothing (2026-10-11, the board run of mutants: a 512 KB array result beside a
recursive function built and printed nothing); the deepest chain of DIRECT calls,
entering each component once, is a bound from below and is asked there
(mainAtLeast) -- **a bound with no answer still has a floor**. p2-11's 809 was 432
with each interface call resolved to its
implementations by hand (the startup path turn, find, fat.Volume.Find of 708 bytes,
file, next, hold and the card's read; Serve's transfers need 206), and the old
256-long slot was overrun on every boot that mounted a card, into an unclaimed
slot. **A listing is a probe of what the C costs**: cogHint reads registers off it,
this reads stacks.
The interface calls are resolved since (octogo.ScanCalls, narrowTargets): the
listing has no types and no C lines, and the C says exactly where an interface call
goes -- `((const X_vt*)...)->ogo_m_M(` reaches what the static tables of X_vt hold
in M. ScanCalls tokenizes the C and reads each function's calls by name, its
interface calls and its OTHER calls, those not proved by name (a variable, a
parameter or a local named like a function, an element, a member, a parenthesised
callee); a program function whose calls through a register are all interface calls
-- in its own C and in what was inlined into it, the functions its C calls and its
listing does not -- and whose listing makes exactly as many reaches their slots,
and any other keeps every taken function. Two nets: a misread call costs
precision unless it is taken for a call BY NAME, which TestScanCallsAgainstGCC
rules out over the run corpus -- gcc -O0 makes one indirect call instruction per
indirect call, and no function may count fewer than gcc's (327 functions, 326
exact); and the listing's count. p2-11 is 579 now, the rest the panic's print
chain through the library's FILE functions, which keeps the deepest-simple-path
bound; of 480 corpus programs starting goroutines, 6 came down, and on the board
none reached past its new bound (79 longs the most, for 244). **The decision a
precise bound rests on is made where it is verifiable**: the emitter's
bookkeeping would have been one more place to forget a site, the C text is the
one place every site is written, and gcc counts them.
The slot was CAPPED at its largest, 8192 longs, where the need passed it, and the
build said nothing: a board mutant's `var seen [65535]uint32` in a goroutine ran past
its slot, the pool and what followed, and printed nothing at all. Such a program is
refused now, the goroutine named (goroutineName: the trampoline's deepest direct
callee), `--gostack` the way past. **A bound that is capped is a bound that is not
kept**: where a size is clamped to a limit, the clamp is a refusal.
A SLOT OF ITS OWN (2026-10-17, the review's "separate worker classes"): every slot
had the deepest goroutine's size, 256 longs at least, seven of them whatever the
program started -- p2-11's four goroutines, started once each, kept seven slots of
512 longs, 14 KB. A go statement that runs at most once has a slot of its own now,
sized for its goroutine, where every one of the program's does (goslots.go), and
the shared pool's slots have no least size: p2-11 keeps 512 + 3 x 160 longs, its
binary 10,400 bytes smaller, and 486 of the 507 corpus programs starting goroutines
take slots of their own. Below 256 the bound had never been what a slot held, so
it was asked: the 191 goroutine run cases and seeds 1-200 on a P2-EDGE, each slot
followed by 512 painted longs checked as its goroutine ended and as main returned,
none touched -- and, asked to fail first, every slot at half its bound, the case
whose locals outgrow the default stack wrote into its moat. **A floor a measured
bound replaces is asked, with a moat past the bound, what it was hiding.** The
pool was first rewritten in the new slots' form, each stack an array behind a table
of pointers, and obeam's VM -- seven schedulers started in a loop, 1-2 KB short of
the 496 KB the P2 ROM boots from an SD card -- grew by 244 bytes: the slot's struct
shrank, and its guards were indexed apart from it. Kept in its old form for the
shared pool, the VM built to the same bytes. **A runtime made general for a new
shape keeps the old shape's C: a program at its limit pays for a generality it does
not use.** Two smaller finds: the target's compiler takes no `long *const` for a
cog's stack ("Expected pointer to stack as last parameter to coginit/cogid"); and a
function counted as named once by its SPELLING across the program was not, p2-11's
`drives()` beside rk11's constant `drives` -- a name is resolved where it is
written, bare in its own package and `q.drives` through an import of it.
The report the same review asked for, `ogo build --report`, reads what a binary
takes off the backend, and two of its first answers were the backend's. Its
listing of addresses (`--listing`) writes the C's lines into the assembly as
comments and the optimizer works around them -- an FCACHE load gone, registers
chosen otherwise -- so obeam's VM built with one is 4 bytes smaller than the VM
shipped, every address after the first change moved. The build's own assembly
assembled again with a listing is the shipped binary byte for byte, for obeam;
p2-11's the assembler refuses, "Changing hub value for symbol
_rk11_Controller_read", and its report reads the listed build and says by how many
bytes it differs. **A listing asked for to look at a program is a different build:
its binary is compared with the one shipped.** And the emitter's model of the
target's layout, written for unsafe.Sizeof, sized a channel's cell as a pointer
and knew nothing of the runtime's structs; a second compile carries a table of
`sizeof` of every object at file scope behind a mark, read out of its binary, and
all of p2-11's 269,260 bytes of data but 1,273 are attributed -- those the C
library's stdio state and the bytes of strings its tables point at. **A size the backend gives is asked of
the backend.**
ONE PASS THROUGH AN INTERFACE (2026-10-17, the same evening, reading the stack
reader again for the review's entry check): with the floor gone a slot is what the
listing says, and the listing's reading of a cycle had been written for the
library. Recursion was a cycle of DIRECT calls; any cycle through a call through a
register was "the library's", flush reaching a FILE function reaching flush, and
walked once -- and the program's interface calls had been resolved to their tables'
slots (narrowTargets) without the rule being asked of them. An expression tree
evaluated through an interface on a goroutine, `a.l.Eval() + a.r.Eval()`, was given
176 longs, one pass's need; 200 deep, the P2-EDGE printed nothing at all, 5 deep it
printed 6, and in the 256 longs v0.57.0 gave every slot 20 deep printed 21 and 60
deep nothing. The moat sweep that let the floor go had found nothing because no
program swept recursed through an interface on a goroutine. A cycle of direct and
interface calls is a recursion now, refused unless --gostack sizes the slots, the
error naming the method, not its table's thunk. A cycle a call through a FUNCTION
VALUE closes is not, and that is the open part: such a call is taken to reach every
function whose address the program takes, so it closes cycles no run makes --
obeam's interpreter calls its BIFs through `bifs[b].f` and its handlers through
`handlers[op]`, two tables of one signature each taken to reach the other's
functions, a cycle through `apply` that obeam's `bifJump` trampoline exists to
avoid; the corpus's two (a state machine's call reaching an interface's thunk,
testing's name table reaching the tests) are as spurious. Refusing them refused the
VM; telling a `bif` from a `handler` needs the function values' flow by their
defined types, which nothing records. A second hole came with it: a component
such a call joins that held a DIRECT recursion was walked as a cycle, the recursion
inside ignored, where the same recursion reached outside a cycle was "unknown" --
case 39's main, whose test runner calls a test calling the recursive `deeper`. A
recursion a function reaches by the calls it is known to make is one, cycle or not.
**A rule a call graph's bound rests on is asked of every kind of edge the graph
has: one written for direct calls is a row of the interface's and the function
value's.** **A moat sweep measures the programs it sweeps: each rule the bound
rests on is asked by a program written to break it.**
A RECURSION IS CHECKED WHERE IT RUNS (2026-10-18, the review's entry check): a
recursion's depth is the data's, so no listing bounds it, and a goroutine reaching
one was refused unless --gostack sized the slots -- and then ran over what followed
its slot -- while main's cog, the rest of Hub RAM its stack, ran on past the top:
`depth(1000000)` on main printed the line before it and nothing more. The C can read
the stack pointer, `_PTRA`, and `(unsigned)_PTRA > K` for a constant K is `cmp ptra,
##K` and a conditional call, no register taken. So the build finds the recursions in
the listing of a first compile, has the program emitted again with a check at the
entry of each function on one (octogo.StackChecks), and compiles it again until each
check's margin covers what its listing says: the function's frame and what its calls
take up to the next check, the graph read with every checked function calling
nothing. The panic is not in the margins but past them, as the reserve, since
whatever calls it does so within a margin of a check; counted in both, a frame of 16
bytes asked for 1152. On main's cog the end is Hub RAM's and the check one compare;
on a goroutine of a --gostack slot the trampoline records its slot's end, the slot's
high guard, for its cog, and a check reads its cog's -- ten instructions, and only
there. A reserve is what Go keeps too, a stack guard at the bottom of every
goroutine's stack for the runtime's own calls, and it costs what it costs: 30 levels
of a function of 24 bytes fitted a slot of 256 longs and do not now, 568 of its 1024
bytes held for the panic. An interface's thunk with the method inlined into it is
the one function on the recursion in the listing, the check written in the method,
so a function whose one call is to a checked function the backend inlined counts as
checked, by the method's margin. What went wrong first was elsewhere: the goroutine
test printed nothing because main printed what it received (A PRINT HOLDS A LOCK).
**A check the program pays at run time is written where the listing proves it
needed, and sized off the listing of the program it is in.**
WHAT A FUNCTION VALUE'S TYPE MAY HOLD (2026-10-18, the hole ONE PASS THROUGH AN
INTERFACE left): `main` recursing through a callback printed its first line on a
P2-EDGE and then nothing, the stack check never written, since a call through a
function value reached every function whose address the program takes and its
cycle was walked once. What tells obeam's `bif` from its `handler` is their defined
types, and the checker had never asked two defined function types to differ: the
signatures were compared, and a `handler` went wherever a `bif` was wanted, thirty
positions Go refuses; four positions -- a package `var` of a written type, an
element appended, results forwarded whole, a name a `:=` list assigns -- asked no
type's identity at all, a struct of another layout going in; `h, n := lookup()` of
a defined function type could not be called, a local `var a, b = f()` typed
neither name, and another package's function type was checked in this package's
scope, refusing `c(lib.Celsius(3))` against main's own Celsius. With those fixed
(7b9e8b5, 18210a1) a value of one defined type reaches another only by a
conversion or through the type written out, and a call through a value reaches
what its type may hold: the functions the checker saw made values of that type
(noteFuncValueType, by the value's first token), those used where it saw none, and
every function of the signature where the C declares anything of the type written
out or converts between two of them (funcclasses.go). The edges are read for a
recursion and nothing else: a stack is sized as before, so no slot shrinks on the
strength of them. The first version recorded each call's type beside the C as the
emitter wrote it, and a function making one call counted two: the type inference
renders a call to learn its type and throws the text away (callChainType). So the
type rides in the call's text, `OGO_FV(type, callee)(args)`, a macro that is its
callee, and a rendering thrown away takes its mark with it -- not a comment, which
the emitter's own readers of the callee text (valueResultC's isCIdent, cOperatorTop
taking a `/` for an operator) would have answered otherwise. Every program of the
corpus builds the binary it built without the macro and the table, and so do
p2-11, its ten test binaries and obeam's VM, checked and unchecked. Of the corpus
two programs read differently at first, both spurious: a struct literal's KEY named
like a function was that function used as a value (collectFuncValues, older than
this, widening the lifetime unions too), and a local bound to one literal, called
through the type written out, reached every function of its signature -- the
knowledge its nil check is left out on (boundFunc) now names the call's one
function. With both fixed none of 1380 does. **A fact
about the emitted code rides in its text: the emitter renders text it throws away,
and a record kept beside the text counts renderings that never reached the C.**
**A finer edge found for one question is read for that question: what a recursion
is told is no stack's size until the size can rest on it.**
dom53 (2026-10-18, the same evening, a domain program in the shape just changed: a
state machine of `type State func(*Machine, Event) State`, a message bus of
handler tables with method values, a console's command table, comparators, an
evaluator recursing through an operator table, a worker cog taking jobs as
functions over a channel) matched Go on the host and the P2-EDGE once four faults
were out of its way. The first was the day's own: the edges read for a recursion
were added beside the wide ones a stack is sized by, and need answered both
questions, so a goroutine calling through any value reached the evaluator's
recursion through its wide edge and was refused for one it never makes -- the rule
written that afternoon, kept in the size and broken in the walk. The size and the
recursion are two walks now (stackGraph.recurses), and the corpus reads as it did.
The second: a function inlined twice was visited once for its calls, so `evAdd`,
calling Eval in two places, was read as making one call through the table where
its listing makes two, the counts disagreed, and its recursion went unchecked --
long a precision loss for interface calls, a missed check for this. The third, a
call of `strings.ToUpper`, which the package does not have, went to the C compiler
from a literal in a table's initializer: a function literal's scope hangs off the
file's, where the imports are, and every rule that takes a name the scope does not
find for a qualifier found the import itself -- a call of any count, an unexported
function, a constant called and a store of the wrong type into another package's
variable were all taken in a literal (foundOrQualifier, and a sweep of 76
statements asked in a body and in two literals). The fourth was the lifetime
rules': for a type naming itself the union a call through a value of it is judged
by was asked under the key the type was minted by, `self:State`, which holds
nothing, so a state function storing the pointer it was handed took a local's
through a package variable, a table, a field or a state's result -- the same
program over a type that does not name itself was refused. **A gate that takes "not
found" for "a qualifier" is a row of every scope a name can be found in: a
function literal's finds the import itself.** **A question answered off a graph is
asked of the edges it is about: a size's edges answered a recursion.** **A copy is
counted as many times as it is made: a function inlined twice brings its calls
twice.** **Two keys for one type are two tables: the reader asks by the key the
writer wrote.**
Its 1,600 mutants then had nine holes, all one: the elements of a literal of a
struct type written out, `[...]struct{ name string; h H }{{"a", f}}`, the table a
loop ranges over, were asked nothing -- checkElidedStructLit answered only an
element type with a name, so a value of any type went into a field and a function
literal there was a body no rule read (**A rule asked by name is a row of every
type that has none**). The other 66 differences are the ones by design: unreachable
code, a method value of a value receiver, a panic's shorter message, a deadlock no
detector stops. On the P2-EDGE the 352 distinct binaries of the 724 both sides took
printed what Go printed, three ending in `panic: goroutine stack overflow` where
Go's ran out of its 250 MB -- one of them through a state function of the type
naming itself, a recursion only once its union held its functions.
The board run after the four commits were pushed found what the host had not: the
run case written for the classes, a recursion through `v` that main enters twice,
printed `100` and no panic. The backend had inlined walk into main twice and folded
away, in each copy, the call its constant argument does not make, so main's listing
made two calls through a register where its C, counted copy by copy, made four. The
count is narrowTargets' test that the calls it knows are all the calls, which a
stack's size may rest on, and failing it main's calls were taken to reach every
taken function -- an edge the recursion walk does not follow, so nothing reached
walk, and a goroutine entering walk the same way was given a slot sized for one
pass. The first fix followed such edges for a recursion, and TestStackNeeds said why
not: a call nothing narrowed reaches every taken function, most of them never
there, and a recursion reached only so is walked once by design (ONE PASS THROUGH
AN INTERFACE) -- walking it otherwise refused obeam's VM. The count decides only
whether the known targets may stand for the call in a size; whatever it says, they
are what the C calls, and they are read for a recursion now (narrowTargets' known
beside exact). None of the 1380 corpus programs reads differently for it, nor
p2-11, its ten test binaries or obeam's VM; but none of the 1380 is this run case:
the corpus was kept before the case was written, and the commits had been called
unchanged in their binaries off it and off dumpc's C, which carries no table.
**A test that a fact is exact answers whether it may stand for the whole, not
whether it is true: a copy that lost a call still makes the others.** **A claim that
a change leaves the binaries alone is measured by building them, the newest run
cases among them.**
dom55 (2026-10-20, a serial command console a firmware carries: a lexer unescaping
quoted strings in place, a table of parameters with ranges, a table of commands of a
defined `Handler` function type filled in an init, matched by unique prefix,
sentinel errors and two wrapping ones with Unwrap, classified with errors.Is, As and
a type switch, and the console on a cog of its own fed lines over channels) printed
Go's output on the host and the board, and of its 1,600 mutants none was a hole and
no output a fault: the differences were panics' wording, deadlocks Go reports and a
cog waits out, and `go b.WriteByte(...)` races. Two refusals a user meets were by
design and said so -- `strings.HasPrefix(s, string(b))`, where Go's compiler pays
for any string longer than its 32-byte buffer, and a concatenation -- and one C a
user never sees warned: a conjunction among a tagless case's conditions, `case k ==
2 && !fixed, k != 1:`, went out bare inside the ||, gcc's -Wparentheses failing the
host table. What it could not do was build without `--gostack`: a goroutine making a
call through a function value is sized as reaching every function the program takes
the address of, and Go's way of wrapping an error, an Error calling `e.Err.Error()`,
makes the Error methods recurse through the interface, so the console's stack had no
bound -- refused, in the name of a method it never calls. The classes a call through
a value may reach were asked at run time whether they hold what the calls reach:
`OGO_FV` redefined to look the callee up in its type's class, over the 119 run cases
and 1,286 domain programs and mutants that make such calls, missed nothing once a
value's WRAPPER counted as its member -- a method value's `ogo_mvN`, a result
adapter's `_ogo_fv`, which the table names by the function they call and a size
resting on it would have to count. Left to the user's call: the size is the
classes' only on that evidence. Its board pass, built with `--gostack 400`, found
one mutant printing nothing at all, a `var t [65535]byte` in the number printer the
console calls, and the build had known: `--gostack` took a slot as asked,
unmeasured, as a need off a listing whose register calls reach everything is a bound
from above that would refuse sound programs -- but what the chains of direct calls
need is a bound from below, the one main's stack has been held to since a mutant's
512 KB result, and a goroutine of 1160 longs built at `--gostack 400`, one needing
more than the largest slot at `--gostack 8192`. The floor is a slot's now too.
**A size taken as asked is still held to the floor the build knows: what the user
gave is no reason to run past it in silence.**

A VALUE'S TYPE IS A STACK'S SIZE (2026-10-21, the user's call on dom55's evidence):
a call through a function value is sized by what the value's type may hold, as an
interface call is by what its table's slot holds. Two things stood between the
classes and a size. The table named the function a value was made of, and the value
is not always that: a method value is a wrapper the emitter lifts with its receiver
bound, one by receiver, and a function of several results is taken through one
writing them out, and a call lands in the wrapper, whose frame is the call's. The
table names the wrappers now (fvHeld), a wrapper the C names only where it declares
and defines it being no value's -- a rendering thrown away lifts one too -- and the
run-time check asked again without counting a wrapper for its member missed 23
calls of the run cases on the old table and none of 119 run cases and 1,286
programs on the new. The other was the moat sweep's: eleven programs written to
break the rule, each a goroutine calling a Handler's deep function as an Op, found
that a pointer to one function type read as a pointer to another makes a value of
one type a value of the other -- through unsafe.Pointer, `*(*Op)(unsafe.Pointer(&h))`,
the value's bits copied as a uintptr, a struct's field, unsafe.Add, across a
package, or converted with no unsafe at all, `(*Op)(&h)`, which Go allows of two
types of one signature. Every one missed on the host, and built with the size
narrowed and the hole open every one printed nothing at all on a P2-EDGE, its slot
160 longs where it needs 460 -- a hole the recursion's reading had had since
2026-10-18. Such a conversion opens the signature of every function type either
pointer reaches (noteFuncValuePun), and the eleven print Go's output in the slots
the wide reading gave them. Of 717 programs starting goroutines -- the run cases
that do, the domain programs and a sample of their mutants -- none has a slot that
grew or is refused where it built: 80 have smaller slots, dom53's goroutine 160
longs where it had 304, 86 a smaller main stack, and the 192 of dom55's console and
its mutants, refused unless `--gostack` sized their slots, build. obeam's seven
scheduler slots are 704 longs where they were 800, and its demo prints on a P2-EDGE
what it printed in the larger ones but for the line that says which scheduler ran
which process, which differs from run to run of one binary; p2-11 and its ten test
binaries, calling through no function value, are the bytes they were. The
assumption the exactness test rests on was measured, not argued: over 158 of those
programs the listing of a program function never made more calls through a
register than its C accounts for -- 838 functions, 337 calling through values,
two making fewer and left wide -- so no call of the library's inlined into one
can stand in for a call of the program's the backend dropped. **A table read
for a size names what the value IS: a wrapper the emitter lifts for it is the value,
and its frame is the call's.** **A bound a value's type gives is asked of every way
memory is read as another type: a pointer converted, through unsafe.Pointer or not,
makes a value of one type a value of another.**

A POINTER TYPE IN PARENTHESES IS ANY TYPE (2026-10-21, found writing the moat's
programs): `(**Op)(unsafe.Pointer(&slot))` was "cannot use type Op as a value". Go
converts to a pointer type of any shape, and the checker and the emitter read four,
`*T`, `*lib.T`, `*int` and `*[N]T`; the parenthesised half of every other was walked
as an expression. Of sixteen probes Go took fifteen and the compiler refused eleven:
`**T` in five spellings ("cannot use type int as a value"), `*chan int` and
`*error` (a declaration the emitter could not type), `*interface{...}`,
`*unsafe.Pointer` (refused as converting an unsafe.Pointer), and the two that do not
parse, `*struct{...}` and `*func(...)`. The expression is rebuilt as a Type node over
its own tokens (pointerTypeAST), which the checker's typ and the emitter's cType
read as they read a declaration's type, the operand checked as Go checks it -- the
base types' underlying types identical, Go's words when they are not -- and a
local declared from one typed whole (typedVar). The sweep of where such a value
goes found a method called on what a pointer to an interface points at,
`(*p).Area()`, emitted as the shorthand a pointer to a struct takes, `p.Area()`: a
call of the interface's own `S_Area`, which no C defines -- through a name, a
call's result, a field, two pointers, deferred and started -- and `p.Area()`
itself, which Go refuses, went to the C compiler the same way. The value is bound
and called through its table now (derefShorthand, emitParenMethod), and the second
is refused in Go's words. Two regressions were caught by the nets before the
commit. The emitter's recogniser asked cType of the stars' name before asking that a
call followed, and in a deferred call's argument, where `p` is no variable the
replay knows, cType reported "unsupported type p": `defer show((*p).Area())`,
which built, was refused; it asks the call first and the type quietly. And the
refusal of a method on a pointer to an interface read the variable's isPtr, a mark
a type switch's clause binding of an interface carries too: the errors package's
`case wrapper: x.Unwrap()` was refused, and with it 191 of the fuzzer's first 400
seeds and seven run cases -- which corpusdiff did not report, a refused program
being a file the after-dump lacks: the listings' counts did. The rule asks the
variable's type (ptrToIface). Measured after: the corpus's 1,388 programs the C
they were, the 1,452 programs Go rejects the rows they were, and of 3,257 domain
programs and mutants none with another verdict or message. **A mark a refusal reads
is asked what else carries it: isPtr marks a type switch's binding of an interface
as well as a pointer.** Left, loud: a conversion to a pointer to a struct or a
function type written out, which the grammar does not parse in an expression (a
struct type there wants a literal after it, a func type a body), nor a conversion
to either; a store through two dereferences, `(**q).b = 7`, "only assignment to a
simple variable" (taken the same day, dom56 below); an assertion on a parenthesised value but a name, `(*p).(*R)` and
`(get()).(*R)`; a send whose channel is a conversion, `*(*chan int)(p) <- 5`; and a
method on a field pointing to an interface, `h.p.Area()`, refused by the emitter in
its own words where Go's are "pointer to interface, not interface".

dom56 (2026-10-21, a domain program in a shape none had taken: calendar time and a
report, module example.com/clog -- dates from day numbers and back by Hinnant's
algorithms, which divide negative numbers, leap years, ISO weeks, timestamps and
Go-style durations written into fixed buffers, a log of records sorted, searched
and summarised per channel, parse errors wrapped and asked by errors.Is and As, a
report in printf's widths, flags and %v of structs and String methods, and a clock
cog ticking through a select) matched Go on the host and on a P2-EDGE as written,
once its Error method built its text in a buffer rather than by `+`, which needs a
heap. Its 1,600 mutants found no compiler fault, on the host or on the board -- the
830 both compilers take built without `--gostack`, sized by the listing, and of
their 463 binaries 448 printed Go's output on a P2-EDGE and 15 a known difference
of the host's below: no program Go rejects
taken, 23 refused that Go takes, every one by design (unreachable code, the
compile-time printf and errors.As checks, the lifetime rule), and the 72 that ran
differently each a known difference -- a panic's wording, a hang or a deadlock Go
detects, a String method printing into the line printf writes -- but one, which was
not written down: fmt recovers a panic in the String or Error method it calls and
writes `%!v(PANIC=String method: ...)` in the value's place, and here the program
ends there. It is DIFFERENCES.md's now, recover being planned. Besides, writing its
run cases, a store through two dereferences, `(**q).b = 7`, and a read through one
where the struct holds an array, `(*get()).arr[1]` -- the head took one star, and a
struct holding an array is no value the target's compiler copies, where the pointer
read through is what is bound now (derefExprOperand). A star over such a chain,
`*(**q).p = 6`, was taken the next day (dom57).

dom57 (2026-10-21, a domain program in a shape none had taken: a codec, module
example.com/codec -- LZSS over hash chains with a multiplicative hash past
INT32_MAX, canonical Huffman codes limited to 12 bits by JPEG's adjustment and
decoded as zlib's puff decodes, base64 as RFC 4648 has it with an encoding copied
and repadded, naturals of 256 bits as `type Nat [8]uint32` to a Lucas-Lehmer test,
Adler-32 and a bitwise CRC-16, and a checksum cog fed blocks over channels) matched
Go on the host and on a P2-EDGE once written as the target allows: an error
declared in a package variable, a name from a table where `string(b)` was passed, a
copy where `[]byte(s)` of a variable was, and its error tests split in four where
one function held 167 of the cog's 480 registers -- each refused in words that say
what to write. Its 1,600 mutants found no compiler fault on the host or the board:
no program Go rejects taken, 26 refused that Go takes, all by design (unreachable
code, the printf checks, the lifetime rule, a defer in a loop); of the 557 distinct
binaries 552 printed Go's output on a P2-EDGE, four hung as Go hangs, one was slow
and printed it given two minutes, and three outgrew Hub RAM. What it found was in
the report and the messages: a method of a defined array type was
`(*mp.[8]uint32).Add` and a refused comparison of one named the shape, `[3][]int
cannot be compared`, where Go names the type, `a == b (Row cannot be compared)`
(goArrayTypeName). And, sweeping `*(**q).p = 6`'s row, a store through stars over a
parenthesised head, `*(*q).p = 6`, `*(t).p += 2`, `**(get()).in.pp = v`, was "only
assignment to a simple variable" where `*q.p = 6` worked (starParenTarget), and a
read through a parenthesised call's result whose struct holds an array,
`(getv()).n`, "this form is not supported yet" where getv().n worked
(peelCallChain); a callee storing through the new target was nobody's to the
summaries (starParenHead), and `ogo fmt` kept the doubled pair of `*((p)) = 5`.
Left: a list form with a starred chain, `*t.p, y = 1, 2`, with parentheses or
without ("a dereferenced target with a field or index is not supported yet").

**A TYPE SWITCH BEHIND AN INIT STATEMENT** (2026-10-07), `switch s := pick(); v :=
s.(type)`, the last header shape on the open list: the grammar's SwitchTag takes `[
HeaderExpression ":=" ] HeaderExpression` (egg's ambiguity count unchanged, 10),
switchGuardParts reads the guard's name into tagName (readSwitchTag),
tagIsTypeSwitch tells the form, the checker checks the init first in the
statement's scope and gives the guard a scope of its own, so `switch v := f(); v :=
v.(type)` shadows (checkSwitchInit, split out of checkSwitchGuard), and the emitter
writes the init in a block before it renders the operand, which may name it
(emitSwitchInit; typeSwitchNames reads the form for the summaries, or `keep(&x)`
through a callee's `switch q := p; v := q.(type)` was taken). Three older holes
next to it: `switch v := v.(type)`, Go's idiom, was `Sq* v = (Sq*)v.data;`, which C
reads as the new v -- gcc refused it and the target resolved the name outside by
luck, so no run case could hold it (the operand is bound first now); `switch _ :=
x.(type)` was taken, Go's "no new variables"; and a bare-name operand of a Kind and
`x := v.(type)` were refused by the emitter in its own words (the checker asks
both, "is not an interface" and "use of .(type) outside type switch"). A switch
binding its operand and naming no type in any clause wrote an unused temporary
(`(void)` now).
Two domain programs the same day, Conway's Life on uint64 rows (dom29) and a
message bus over cogs (dom30: static handler tables, state functions, a 64-bit
clock from a wrapping counter, CRC-32 over payload structs), matched Go on the
host and the board; their 6,000 mutants had one row taken, a range over an
ADDRESS, `range &m.Len` of a uint8 ranged as the integer -- the address's Kind
being its pointee's to the rule asking (checkRangeable asks what an address
points at: an array only) -- and one message wrong, `[lib.n]int` of an
unexported constant "non-constant array bound".

**A COMPILER RUN IN A SWEEP IS CAPPED, AND A CRASH IS NOT A REFUSAL** (2026-09-20).
A probe program is written to find a fault, and a fault is not always a wrong
answer: `type A struct{ A }` sent the emitter down an embedding at 4 GB a second, the
sweep ran the compiler bare, and the machine froze for four hours -- a plain
`timeout` does not help, the process being too deep in swap by then to die when
told. `ulimit -v 4000000` does (1.5 GB is too little for a Go program to start its
threads): the runaway dies in half a second with the looping stack on stderr, which
is the diagnosis. And dumpc's exit status is the verdict -- 0 compiled, 1 REFUSED,
anything else a COMPILER FAULT. The sweep had asked whether stderr was empty, so the
compiler that crashed AGREED with Go about a program Go rejects, and the row that
froze the machine was logged as one more agreement. The first probes written under
the cap found three more crashes on LEGAL programs the same afternoon.

Process rules learned the hard way (2026-09-16): gate a commit on the suite log's
`exit=0` line and the absence of `FAIL`, never on `cat log &&`; make no edits to
`internal/octogo/*.go` while a full suite runs, since `TestTargetGoStack` and
`TestTargetBuildExamples` build `ogo` from the working tree as they go; a new
goroutine run case is run with `-count=5` before it is committed; and the receiver
that is a CALL's result (`bus.reg(i).M()`) has been the hole in six sweeps in a row
-- every receiver-shape sweep includes it, in a `defer` and a `go` too. A statement
sweep includes the statement as a `for` INIT and POST clause as well (2026-09-17):
the clauses had thinner lowerings of their own, and seven silent faults lived in them
and in the end-of-body placement behind the post -- a lost guard, an untyped shift
typed `int` in either clause, the body's variables read by the post, a `continue`
after an inner loop that skipped the post and never ended, init names stored one
after another, and a declared init name shadowing what its neighbour read. A sweep's
accessors record ORDER, `calls = calls*10 + k`, not a count: a count matched Go for
operands C leaves unsequenced. And a wide constant belongs in every sweep of a store:
`a, b = 1<<40, 5` lost it on the board in silence, where the host's compiler refused.

**A DEFINED TYPE OVER U IS A ROW** (2026-09-20). `type D U` for every underlying
kind -- int, float, bool, string, slice, array, struct, pointer, func, chan,
interface -- crossed with the ways one is declared (package and local, written and
inferred, from a literal, a make, a conversion and a zero value) and used (a method
on it, an index, len, a field, a call). Thirteen programs; six faults in two of the
rows and one in a third. A defined SLICE type was three different things at package
scope -- refused from make, "cannot infer a type" with no type written, and
`var g L = L{1, 2, 3}` compiled to a HEADER of {1, 2, 3}, a slice pointing at
address 1 -- a short declaration from make lost the type and with it the methods,
and make in a package initializer crashed the compiler. A defined INTERFACE type
refused every value going into it, and a defined POINTER type lost its pointerness
through a short declaration. The local declared forms, which is what everything
written until then used, were right in every case. A conversion sweep beside it
(`T(x)` for each of those types, in a declaration, a call, a chain and under a
suffix) found only the recorded grammar gap: a conversion to a type WRITTEN OUT,
`[]int(x)`, `[]byte(x)` and `[3]int(x)`, was a syntax error, where a named type's
converts (the bare form parses since 2026-09-21). The row has a second column,
OPERATIONS (2026-09-21): a value of a defined type kept it where the type was
written and lost it through anything that produced one -- a reslice, append, a
call's result -- being typed as the header or the string underneath. So its methods
were gone (`c := l[1:]; c.Sum()` read as a package qualifier), and `%T` printed
`[]int` for a main.L in silence. The chain walk carries a defined slice type in
`accessCur.name`, the field a defined array already had for the same reason.

**A PACKAGE BOUNDARY IS A ROW** (2026-09-20). Everything that can cross one, each
declared in a library package and used from a program: an interface satisfied by a
LOCAL type, an embedded struct and its promoted method, an error, a method value and
a method expression, a channel, a constant as an array bound, a defined slice type,
a struct as an array element, and printf's `%v` and `%T` of each. All match Go, on
the host and on a P2-EDGE -- the one fault the sweep found was an ELIDED literal
filling another package's unexported field, which is a hole in the literal check
rather than in the boundary. The harness is `dumpc`, which reads an `ogo.mod` above
the directory; before that the dimension could not be probed on the host at all.
A NAME crosses it the other way (2026-10-01, found by p2-11): main's globals are
keyed by their source names, main's prefix being empty, and the registries'
bare-name fallback -- meant for another package's global, which arrives already
mangled (qualifiedChainBase) -- answered a library's own name that is no variable
of the library with main's variable of that name: a's function f, called or
deferred or taken as a value in a, went through main's function value f, and
`range n` over a's constant ranged over main's array n, both silent on the host and
the board. `bareGlobal` keeps main's names out of another package's bare lookups
(`mainGlobals`, TestEmitCMainNamesInPackages); scalar constants had been safe only
because they are folded before any variable is asked. **A new bare-name lookup into
a package-level registry asks bareGlobal**, and a probe of the boundary declares in
main what the library uses by the same name. The CHECKER had the mirror of it, the
next day: every helper following a chain of type definitions -- typeKind, chanElem,
isPointerType, isArrayType, the element-name helpers, the cycle walk -- looked a
QUALIFIED name, `lib.Count`, up bare in the package asking, so it was main's Count
where main had one and no type otherwise. Valid programs were refused (a dereference
of a `lib.P` variable always), and wrong values into such a type taken.
`typeIdentDecl` resolves a written type name where it is declared, through the file
that wrote the qualifier; a helper returning an element's NAME answers nothing for
another package's type, whose names are that package's (TestCheckQualifiedTypes). A
METHOD of such a type was the same row: callResults read the receiver's type by its
bare name and its results in this scope (it resolves and requalifies them now,
requalifiedSig), and importedMethodResultType named the result of a struct's method
only, so a `type Count int`'s went unchecked.
**A new helper following type definitions goes through typeIdentDecl.**
A FIELD of such a struct was the same row (2026-10-02): fieldTypeNodeOf looked the
owner up by its bare name, so `var s string = q.N` for an int N of a `q lib.T` was
taken -- through a value, a pointer, an assertion, a type switch and a call's result,
9 of 16 programs -- or read main's own T of the name. The owner is resolved where it
is declared and the field's type requalified for this file; an assertion's variable
keeps the qualifier, `x.(*lib.T)` (exprNamedType had dropped it); and a field of
another package's CALL, `lib.Get().S`, is walked from the result
(qualifiedCallChainKind, stepsType).
And a name of the UNIVERSE read off another package's declaration took that
package's qualifier (2026-10-02, found by the type-switch probes): a function,
variable or method of package a typed `any`, `error` or `int` gave what was declared
from it the type `a.any`, `a.error`, `a.int`, which no rule took for an interface or
for int -- `i := a.Box(); i.(*int)` was "not an interface", and `var l Local =
a.Count()` passed for main's `type Local int`, the names differing and the kinds not
asked. `homeQual` qualifies only a name the package declares, or one of no scope it
can tell; 1 of 8 programs of the row agreed with Go before, all 8 after
(TestCheckQualifiedTypes).
A CALL'S ARGUMENTS were the row from both sides (2026-10-04, found by a
four-package domain program): a method of another package's type was asked whether
it exists and is exported and its arguments not at all, wherever it was called --
28 of 30 programs Go refuses were taken, `c.Add(5)`, `lib.C.Plus(1)`, `xs[0].Add(5)`,
an interface's, a promoted one (checkImportedMethodArgs) -- and a type defined over
a Kind, `lib.Count`, was asked nothing, importedStruct answering for structs only
(importedTypeDecl). Two causes under it, each wider than the boundary. A signature
carried across, `lib.T` with the qualifier this file's token and the NAME the
library's, was resolved in the file of its name, where lib imports nothing: every
rule said nothing of a call through `add := c.Add` or `f := lib.Use` (identFile;
**a file is found from a qualified name's QUALIFIER**). And a method called on what a
chain REACHES -- `xs[0].Inc()`, `w.c.Inc("x")`, `mk().c.Inc()`, in one package too --
was checked by nothing: callChainWalk typed every step and handed no method it passed
to the argument check (`callChain.calls`, checked in reportCallChainWalk), and it
stopped at a type of another package, and at an embedded field written out,
`w.Counter`, which it follows now. On the board such a program built with a warning,
"Bad number of parameters", and read the missing argument from whatever its register
held. **A walk that passes a call hands the call to the argument check.**
An exported VARIABLE of an UNEXPORTED type, `var ErrBusy = &errBusy{}` -- the
sentinel idiom, found by a domain program the same day -- was refused wherever it met
an interface, "lib.errBusy does not implement error (missing method Error)", in all
nine positions of the row: `implements` resolved the type through typeDeclNamed,
which answers nothing for a qualified name this file may not WRITE, and a type with
no declaration has no methods. The name came from the variable's declaration, not
from this file's spelling (typeDeclNamedIn; TestCheckUnexportedImplements). **A name
the checker reads off another package's declaration is resolved there whether or
not it is exported; only a name this file wrote is held to the export rule.** Its
IDENTITY was the same row the same day -- `var n int = lib.Room` for a `var Room
celsius`, the value into a type of this package of that shape, a struct of another
type passed where lib's unexported one is wanted, all taken -- and definedName,
kindlessCategory and checkDefinedType resolve such a name too. Not typeDeclNamed for
everyone: tried, it stopped refusing `(*lib.point)(p)`, `lib.point.Sum` and an
embedded `lib.point`, whose refusals came from FINDING NOTHING. **A rule that refuses
by failing to resolve is found by widening the resolver and running the rejects
again** -- 17 positions written with an unexported name, `scripts/rejects.sh`-style,
showed the three, and a fourth older one, `case *lib.point:` (checked since).
A THIRD package is the row's next column (2026-10-06, found mutating a DSP program of
three packages, q15, filt and main): a type filt writes as `q15.Q` could not be
carried into main's spelling -- requalifiedType answered false for a name qualified
THERE -- so a value going into filt's field, element, literal or variable of a q15.Q
was asked nothing, and one read out of it, `var x int16 = filt.G`, was named
`filt.Q`, a type of no package. It is spelled with main's own import of q15 where
there is one (foreignQual, carriedQual; importQualTok finds a token of this file
spelling the name, an alias or a use, which an import must have), and where there is
none by the qualifier filt wrote, which resolves through filt's file (identFile) --
unless main has a name of that spelling, when a literal's elements are asked their
Kind only (checkForeignElemKinds). The walks carried it too: a field or an element
of filt's variable (namedAcross), a method of q15's type on one (the walk's method
step, which stopped at a third package), and chainNamed. A row of 70 programs, each
position with main importing q15 and not, went from 23 taken to 14, all of the 14
an int16 taken for a q15.Q, the same Kind, where main does not import q15: the
identity strings are SPELLINGS, `q15.Q`, which main cannot spell. And a value
RECEIVED from another package's channel had no Kind at all, `var b bool = <-filt.Ci`
built -- exprType's receive asked exprChan, which knows this package's channels
(chanFactorElemInfo answers now, and for a channel reached through another package's
field, element or call, `<-filt.V.In`, `<-filt.Get()`). Beside it,
in two packages: another package's VARIABLE as a target, `filt.G = true` and `filt.G
+= true` (targetTypeNode had no case for a qualifier, which no scope finds), an
element of another package's array type, `t[0] = true` (indexedTypeNode read no
qualified name), and that package's array literal, `filt.Taps{1, true}`, whose
elements were checked only where they were predeclared. **A boundary sweep crosses
two packages and three**: what one package writes qualified is the case two never
reach.
A fourth domain program the same day, a BMP280-style pressure sensor driver over a
fake bus (four packages: register constants with a Stringer mode, a bus interface
and its fake, the driver's 64-bit fixed-point compensation, main), matched Go on the
host and the board with the datasheet's worked example, 25.08 C and 1006.53 hPa.
Its 1,500 mutants had 5 taken: what a pointer points at into an interface, `return
*P` for an error (derefOperand; the declaration form was the emitter's refusal and
the return and argument built), `&lib.ErrX` of another package's pointer variable
(addrOfQualifiedPtr), and a float constant shifted, `2.5 << 2`. The last was a row
in both directions: Go makes a constant shift of an untyped float an INTEGER
constant, and the folder refused `2.0 << 2` while the walk took `2.5 << 2` -- the
folder's report dropped outside a declaration, as checkConstShiftBound's comment
says of the count. The checker types the level an int at the shift (operandsType),
the emitter likewise (inferNodes), and the float spellings on the left are recorded
as the integers they are (noteShiftedWholeConsts), which foldIntToken now reads --
for EVERY recorded whole constant, so four fuzzer seeds and one run case spell `7e1
% z` as `70 % z` since, each checked on the board.
A fifth, a stepper-motor trapezoidal planner in Q16.16 whose step generator runs on
another cog behind three channels of another package (three packages), matched Go
on the host and the board. Its 1,500 mutants found TWO COMPILER CRASHES, one row:
a type named through a name that is no package, `r int32.Report`, panicked the
type parser (it is Go's "int32.Report is not a type" now). And three taken: a
compound assignment's suffixed target was asked its Kind and not its DEFINED type,
`r.P += n` (the bare variable's was); a target headed by a type, a constant or a
function, `R.P = 1`, was asked nothing (checkNonValueTargetHead); and `const One = 1
<< true`, the folder leaving a bool count unmodelled without a word. **A name in a
type position is a row of every declaration that resolves to no package** -- a
predeclared type, a variable, a constant.
A sixth, a serial command shell (a line editor taking backspace and Ctrl-U, words
split as byte slices, a command table of functions in another package, typed errors
through a type switch), matched Go on the host and the board. Its mutants had 3
taken beside the extension: a call's argument count was skipped wherever the one
argument LOOKED like a call forwarding several results -- `two(g()[:])`, the slice
being one value whatever g returns (exprWholeCall asks that the call be the LAST
step), and `two(lib.G())` and `two(lib.V.Line())`, whose results nothing resolved
across the boundary (exprCallResults) -- and `"s"[0]`, a string literal's element,
had no type (factorType).
The OLDER domain programs of the scratchpad (dom1..dom28, up to 600 lines and five
packages, written in earlier rounds) had never been mutated; three of them, a
firmware of four packages, a controller's hooks and state machine, and a cache over
a hash table, 1,000 mutants each, had two rows between them, both in the
controller: an address stored where its pointee's Kind is wanted -- exprType
answers `&x` with x's Kind, and checkPointerValue, which knows better, was asked
at a declaration, a variable, a return and an argument only (checkPointerInto,
isAddrOperand: a field, an element, a walked target, a literal, a send) -- and a
variable typed only by its initializer, `e := r.buf[0]` of a struct, called.
**A rule asked at some store sites is a row of the others**, as A TARGET IS A
POSITION had it of the store rules.
Fourteen more of them, 500 mutants each, then had 33 taken between them and two
FALSE REFUSALS. The false refusals were one row: a constant shift took its type from
the COUNT where Go takes the left operand's, `15 << classShift` for a `const
classShift int16` an int16 (foldBinary). The taken were mostly one row too: a
variable declared from a FIELD's element, `rt := &r.routes[i]`, had a walked type
and no NAME, which the rules asking a method, a field function, a member or an
interface read -- inferVarFrom names it from the walk now (inferredTypeName), a
named function type with its signature, or `f := tab.fs[0]; f()` was "cannot call
non-function". The 26 batches and the nets showed no valid program lost. Beside
it: a conversion as the whole argument list was taken for a call of several
results (exprCallResults answers one); a call of several results under an
operator or as a condition built for strings.Cut (multiValueOperandErr); `**z` of
a single pointer; a constant index past an array's length that `len` folds before
the emitter sees it (checkConstIndexes); a method promoted from an embedded
INTERFACE had no results (callResults asks promotedIfaceMethod); and across the
boundary, an ARRAY type could not be requalified at all, its length an expression
of the other package -- carried across as the constant it evaluated to now, which
put `bank.Holding[i] = uint64(x)` and `range *bank.Holding` in reach of every rule
-- and a method of another package's type called on a variable was typed by
nothing (headStepsType asks callResults). **The older programs were the
cheapest probe left**: written for other rounds, matching Go, and never mutated.
The last twelve had five more rows: NewBuilder's argument asked nothing
(checkNewBuilderArg), an interface method of no result as a value (zeroResultCall
asks callResults, which knows interfaces and promotion), a TYPED constant declared
of another type (resolveConst), an append's destination that is no name
(checkAppendValues asks the walk), and an untyped operand beside a typed one in a
constant operation, which Go converts to the typed one's type before folding --
`3*MB + -129*KB` overflows at `-129` whatever the whole comes to (foldBinary).
Across all 38 batches, 22,000 mutants, only by-design rows remain taken -- `println`
of an array, a missing `main` (`ogo build`'s), Go's 64 kB channel-element limit --
and one contrived: a constant named `iota` in its own group, `iota` refers to itself.
A new domain program the same day, an LZ77 compressor over a bit writer and reader
with a CRC-32 table, a CRC worker on a second cog and typed errors (four packages:
bits, crc, lz, main), met a FALSE refusal on its first build: lz's `var ErrShort =
&bits.Error{...}` was a `*lz.Error` from main, no type of any package, so `err ==
lz.ErrShort` was "does not implement error". qualifiedValueType named another
package's variable by its home package alone, where its neighbour addrOfQualifiedPtr
asked the variable's own qualifier (carriedQual); the range element reader had the
same gap. And where main does not import bits, the spelling `b.Error` that
foreignQual hands out resolved nowhere, every lookup by a qualified name asking this
file's imports: foreignQual records the package it means (foreignPkgs, unambiguous
names only) and typeDeclNamedIn resolves through it -- which closed a cell the
2026-10-06 third-package row had left, `var c int = l.C` of a `b.Code` where main
imports no b. A row of 28 programs agrees with Go (TestCheckThirdPackageVars). It
matched Go on the host and the board, and its 1,500 mutants had 6 taken, two rows:
a SLICE of a string had no type where it stood -- `s[0]` was a byte to factorType
and `s[1:]` nothing, so `take(s[1:])` for a []byte and `var n int = s[1:]` built --
and an untyped constant BESIDE a non-constant shift, `r.acc & (1<<n - -1)`, which Go
converts to the context's type as it does the shifted one (untypedConstFits), and a
float spelling of the shifted one, `b8 + 1e3>>n`. **A constant in a shift's
expression is asked what the shifted one is.**
A Connect-Four solver the same day -- Pons's bitboards over uint64, negamax with
alpha-beta and a transposition table in a package struct of two arrays, the
20-byte position passed by value at every level of the recursion and through an
interface method -- matched Go on the host and the board, node counts included
(124,209 and 73,028). Its 1,500 mutants had 2 rows taken. A TYPED constant was
range-checked as a whole and never at a step, `uint32(1)<<32 - 1` fitting at the
end; Go checks every operation. The folder's own reports are dropped wherever a
value is folded only to be read, so the step's overflow is recorded rather than
reported (foldBinary under trackedFold) and the two checks that fold to ask --
checkConstFits where a constant meets a type, resolveConst for a declaration --
report the first. Returning an unknown from the folder instead, the first try,
silenced the end check for nine programs it had refused. And a METHOD VALUE the
compiler does not bind, of a local or a value receiver, had no category at all,
exprFuncSig answering only for one it binds: `var n int = p.can` was emitted as
`int n = ogo_mv0;` (nonBoolOperand answers "a function" for any).
A regular-expression and glob matcher (Pike's matcher, recursive over string
slices, and classes with ranges and negation, three packages) matched Go on the
host and the board; of its 1,500 mutants one row was taken: an ADDRESS as an
operand of `&&` or `||`, `&anchored && i > 0` -- the logical operators asked
exprType first, which answers `&x` with x's Kind (WHAT HAS NO KIND IS ASKED
NOTHING's trap, in the one rule a sweep of `&b` in every bool position had left).
A two-pass assembler with a VM to run what it assembles found nothing; a Huffman
coder (a binary heap in another package, the tree in a fixed array of nodes linked
by index, canonical codes, a bit buffer) matched Go on the host and the board, and
its mutants had two rows: a call of several results as a COMPARISON's operand,
`h.Pop() > 1` -- multiValueOperandErr was asked by the arithmetic operators,
the unary ones and a condition, and not by checkComparison -- and a shift count of
a TYPED float, `0x80 >> float64(k)`, checkShiftCount asking only a constant one,
in a binary operation and in a compound assignment alike.
An XMODEM-like transfer between two cogs (frames of 16 bytes with a CRC-16 over a
channel, acks back on another, damaged frames retransmitted) and a text-mode widget
tree (an interface, embedded bases, children as interface values, a table of
handlers, a method value of a promoted method) both matched Go on the host and the
board. Their mutants had one row taken, the compound shift by nil or a bool,
`crc <<= true`, and one gap: a PARENTHESISED TYPE is in no type position of the
grammar, `func f() (a, b (int))` among them, which Go reads as two results of type
int. Rare in Go programs -- `chan <-chan int` already means `chan (<-chan int)` --
and a "(" starting a type meets a result list's under LL(1); left as a gap.
A conversion library's (strconv-like parsing and formatting in bases 2-36 with
overflow, fixed-point decimals) mutants found nothing, and its BOARD build found two
faults no sweep had: an index of 64 bits, `digits[u % uint64(base)]`, went to
`ogo_bound(int, int)` as written, which the target's compiler passes as two words
("Bad number of parameters", refused by the build since backendFault) and which
cut an index past 2^31 to its low word on the host and the board alike, reading
the element there where Go panics -- an int64 variable too. ogo_bound64 and
ogo_bound64u ask it whole, and a slice bound of 64 bits is made an int through
ogo_sbound64(u), panicking where it is none. And probing make's length beside it:
a VARIABLE length was written into the header unasked, `make([]int, n, 8)` for an
n of 20 a slice of 20 over 8 elements, read and written past the backing in
silence; ogo_mklen asks 0 <= n <= cap (emitMakeLen). None of the 1,259 corpus
programs had a 64-bit index, bound or length, nor a variable make length.
**A domain program is run on the board even when the host matched**: the host's
compiler converts a 64-bit argument for its prototype, and the target's does not.
The lesson taken whole the same day: every mutant of every batch that Go accepts
and this compiler took, 5,891 programs of odd shapes, built for the TARGET with
`ogo build` (tbuild1.sh in the scratchpad). 5,860 built silently, 11 exceeded Hub
RAM (mutated sizes, now said as the program's), and 20 were faults of ours, five
rows, each loud now or right: a local array of AGGREGATES given fewer elements than
its length, which the target refuses where C zeroes the rest, and an array of ROWS
the same even static (padLocalAggregates pads with zero elements, measured in C
first); a division by a NEGATIVE constant, `x / -129`, guarded because foldConstInt
read a UnaryExpr's children as no constant, and the constant then passed to the
64-bit helper as one word -- "Bad number of parameters", the one warning; a
deferred call of ANOTHER package's function taking an interface, its argument
captured as the bare pointer; a call's result of a predeclared type into `any`,
exprNamedType naming it by its written type `int`; and a METHOD VALUE of a local
outside a declaration -- refused by design and asked only of `f := c.m`, so a print
argument, an argument, a field or a typed declaration lifted a function naming the
local where it is none, and where a PACKAGE variable of the name existed, bound
that one, in silence (a fuzzer mutant's `gm := M{}; var th thunk = gm.tick`).
**The target's build of every program the probes left behind is a probe of its
own**, and it is cheap: 40 minutes for six thousand programs.

The run cases' own mutants, 5,368 of the front-end batches, built the same way had
7 refused by the backend, and two were one fault of the target's parser: a STRUCT
parameter or receiver passed by value and named like a member of its own type that
holds an aggregate -- `func (n Named) String() string { return n.n }` over a string
field -- is "Expecting identifier after '.'" (doc/param-named-like-member.c); a
scalar member, a pointer parameter and a local of the name are right. Such a
parameter is received as `_ogo_<name>` and copied into a local of its name on entry
(memberShadowParam). The rest were rows, each closed the same day. A slice, an
array, a function or a channel of a type written out into `any`, refused by design
and asked by the checker of named types, Kinds and literals only (checkImplements
asks nonBoolOperand now); only the declaration had been refused, by the emitter. A
method of SEVERAL results through an interface as a STATEMENT, `r.Read()`, went out
without the storage its results are written through ("Bad number of parameters"),
and through a chain was refused; with it, an interface reached by a CALL,
`get().Read()`, was typed by nothing in any position -- statement, declaration,
return, argument, `go` -- ifaceChainMethod asking accessChainType, which knows no
call head (chainResultCur answers now), and `get().Arr()` called get twice, the
table and the data each reading the text (ifaceRecvText binds what is no lvalue).
A package slice literal whose elements call, `var xs = []int{f(1), f(2), f(3)}`:
emitArrayLitVar bound the values for their order where no package-init step
renders, and the step named temporaries nothing declared (bound inside the step's
render now, pkgInitRender). And a struct holding an array of no elements: `{0}` for
a struct LEADING with one is refused by both compilers, the target "Cannot handle
memref of size 0" (leadsZeroSized writes the zero out, the array's as `{}`). The
target still WARNS, "Extra initializers for array", about `{}` for an array of no
SCALAR elements, `_ [0]func()` -- measured harmless on the board in every position,
designated initializers warning alike -- so that shape is refused by `ogo build`,
loudly.

**A ROW OF 64-BIT ELEMENTS INDEXED BY A CALL IS LOST ON THE TARGET** (2026-10-06,
found by a domain program: a Kalman filter over 2x2 matrices of Q16.16 in int64,
zeros on the board where the host and Go agreed). flexcc reads and writes
`r[f(i)][j]` of an int64_t or uint64_t array of two dimensions or more wrong -- the
store lost, the read garbage -- where one dimension, int32_t elements, a call in the
column alone, a struct row and arithmetic in the row are right
(doc/wide-row-call-index.c). A checked build's bound check is a call, so every
element of such a table with a variable row index was wrong in silence, in every
release; no run case, fuzzer program or domain program before had a 64-bit table of
two dimensions indexed by a variable. The row is written through its first
element's address, `(&r[I][0])[J]` (wideRowC, from accessDeref), which the target
reads right. **A numeric domain program crosses the element WIDTHS with the
dimensions**; the sweeps had crossed the widths with the positions.
Its 1,500 mutants, judged once the board run had passed, had 31 taken, two rows.
Arguments of a method of ANOTHER package's type called on an element of its DEFINED
array type, `dk[1].Mul(q)`, or on a conversion, `lib.Q(3).Mul(q)`, were asked
nothing: callChainWalk returned at once for a variable of another package's type
whose first step was an index, and the index step carried no home package where the
field step did. Beside it, a value two steps or more from its variable with no call
between, `m[0][1]` of a `type M [2][2]Q`, `h.k[0]`, `w.in.v`, had no type NAME at
all -- localValueNamedType names a value one step away, plainChainNamed walks the
rest -- so `var x Q2 = m[0][1]` for a Q went through, 60 of 80 programs of each grid,
in one package and across two. And a method of several results called on a literal,
`_ = P{1, 2}.Two()`, `take(M{...}.Inv())`, a typed assignment, was asked no count
(exprCallResults answers a literal's and a parenthesised value's method now), where
the valid forwarding of one, `take2(P{1, 2}.Two())`, was refused as an argument
short; and a call of several results as one value of a return, `return two()` from
a function of one result, was the emitter's to refuse, and is the checker's. Making
the forwarding valid in the checker handed it to an emitter that could not take a
literal's call apart -- C passing the result struct for its fields: resultCallOf
binds the literal, once per statement (litMethodHead's memo), and only for a method
of several results (litMethodMulti), so a literal's method of one result costs no
temporary more. The last mutant taken was the result's row from the other side: a
result of NO Kind -- an array, a struct, a slice, a pointer -- assigned from a call
of several results into a variable of a Kind, or forwarded to a parameter of one,
was asked nothing, checkResultsAssign skipping every result without a Kind, for
every callee (kindlessResult, resolved in the file that wrote the type). **A false refusal fixed in the checker is a program the emitter is
handed next**: the valid twin of every shape a new count or type rule settles is run.

**A C NAME IS A ROW** (2026-09-25). The emitted C keeps a program's own names, so
every name a program may write is a row across everything else that names things in
that one translation unit: the target's headers (a function, a type, a MACRO, which
breaks a local or a field too), the library sources a program pulls in and the
backend's system modules (`_tx`, `bytefill`), the host's headers, and the names the
EMITTER mints by joining two with an underscore -- `Type_method`, `Iface_vt`,
`Iface_vt_Type`, the thunk `Iface_Type_method`, a global channel's `g_cell`, a local
type's `T_l1`, another package's `pkg_name`. The emitter renamed a hand-picked list
of library names and none of its own joins; a sweep of plausible names found `read`,
`write`, `open` and `close` failing inside the library's posixio.c, `FILE`,
`uint8_t` and a field `EOF` failing in generated C, `clock` and `gets` building with
a warning -- and ONE silent: a type `Shape_vt` merged with interface Shape's table,
`v.a+v.b` reading 0 on the board for Go's 3. The library's names come from
`cnames.go` (see Code generation), and a join that meets a program's name -- a
top-level symbol's, or any identifier it writes, since a local of the join's
spelling shadows it where it is called -- moves to `ogo_j_<join>` (`joinName`,
`collectUserSpellings`). Two corners are left, both contrived: a user name beginning
with `ogo_`, the compiler's prefix, which nothing enforces, and two joins meeting
each other, type `a_b`'s method `c` and type `a`'s `b_c`. A new place the emitter
joins names goes through `joinName`. A LOCAL is the same row by declaration: its C
spelling is `localIdent(name)` wherever the name is written into C, and the maps key
the name as written. An array, a slice, a channel, an array parameter, every named
result (`resultC`; curResultNames stays in source spelling for `returnValueStands`)
and a range value of an array or a struct had written the name raw, so a domain
program's `var long [260]byte` was a C error. A new declaration path writes
`localIdent`, and a sweep of one takes a keyword and a macro, `long` and `EOF`,
through each kind and each position. The fuzzer draws such names too (cNames in
internal/smith), which is what keeps the row covered where no sweep reaches.
A MEMBER the emitter names is the same row from the backend's side (2026-10-02,
found by a domain program): flexcc DROPS a struct or union member named like a
STATIC global declared before the type (doc/member-named-like-global.c, flexprop#117),
and the goroutine
runtime's argument blocks, written after the program's globals, had members `aN`,
`sN` and `fn` -- `var s0 = proto.Set{...}` made the union of blocks 0 bytes, a cog's
arguments sat on its stack, and `go feeder(3)` read 3 as an address, in silence; a
global `a0` was a build error, the trampoline naming that member. They are `ogo_aN`,
`ogo_sN`, `ogo_fn` (goDefs). The program's own struct types are written before its
globals and are not reached. **A type the emitter writes after the globals names its
members with the `ogo_` prefix** -- `TestEmitCInitSkew` holds the go blocks.

**A STATIC INITIALIZER IS LAID OUT BY ANOTHER RULE THAN ITS TYPE** (2026-10-02,
found by the same domain program, `ok 3 -3` on the board for Go's `-2`). flexcc's
layout aligns a member by PaddedTypeAlign -- four for anything of four bytes or more
-- and advances by its size (frontends/common.c, fixupVarOffset); its static
initializer aligns by TypeAlign, an array's ELEMENT alignment, and pads a member of
four bytes or more to a multiple of four (backends/dat/outdat.c, outputInitializer).
Every struct is a multiple of four with alignment four, so only an ARRAY field of
one- or two-byte elements of four bytes or more tells the two apart: `struct { uint8
ch; int16 s[4] }` initialized statically read s[0] as s[1]'s value, and a field
after a `uint8[6]` read 0, in silence; where the written total exceeds the type,
flexcc says "Bad initialization size" (doc/static-init-array-field.c, flexprop#116,
filed with a fix tested natively). Locals,
compound literals and stores are right in every shape, measured with a 40-element
local array. `flexccInitSkew` computes both models over a struct's fields,
recursively through struct fields and array elements (flexccStructSkew,
flexccShape: exact below four bytes, parity above), and a package variable of a type
they disagree about -- staticInitOK, the package array path, a slice literal's
backing and an elided row's (pkgSliceLitVar) -- is zeroed statically and filled at
package initialization from braces, which copy right. None of 1199 corpus programs
had such a static, and p2-11's binaries are byte-identical; the run case "package
variables of structs holding small arrays" holds it on the board. **A rule about the
target's layout is measured on the board in C first** (scripts/cboard.sh), across
member kinds, sizes and offsets, before the emitter is taught it.

**A PROGRAM GO REJECTS IS A ROW** (2026-09-20). The sweeps above ask what a correct
program does; this one asks what an incorrect one earns, which is the direction that
fails SILENTLY -- an accepted mistake reaches the C compiler, which reports it about
generated code, or does not report it at all. Seven batches of about thirty, 212
programs, each through Go and through this compiler (`scripts/rejects.sh`). The
count below is a RECOUNT against the compiler as it stood before the sweep
(4906d4f): the first one judged by `go vet` and by whether stderr was empty, and
was off in both directions. 186 agreeing; 8 refused where Go takes them -- 7 BY
DESIGN (new, map, len and cap of a channel, a VALUE stored in an interface, which
holds a pointer here, and unreachable code twice, an error here where `go vet`
reports it, as specs.go says) and one a gap, the no-op `s = append(s)`; one compiler
FAULT; and 17 programs of 13 shapes taken where Go refuses them -- an append of the
wrong element type, the integer-only operators on a float, the address of a call's
result, a constant declared a type that cannot hold its class, a struct converted to
a number, a fallthrough in a type switch, a send to an unnamed element type, a
string written into, a struct indexed, a channel compared with a number, a make
whose length exceeds its capacity, a range over what has no elements, and a
conditionless switch whose case is not a boolean. Every one
of them reached the C compiler, as a diagnostic about generated code or -- the make
-- as C that is valid and wrong. Keep the two-column shape (what Go says, what this
says) and add a row whenever a check is written. The fault did NOT reach the C
compiler, and is the row to remember: `type A struct{ A }`, a struct EMBEDDING
itself (and any LOCAL type holding itself), which the recursive-type walk did not
follow and the emitter followed without end -- 4 GB a second until the machine that
compiled it froze, for four hours. The sweep logged it as a refusal. Run over the
same 212 programs after the sweep's fixes, the script also found two of them STILL
taken, each a neighbour of a shape that was fixed: `append(ps, nil)` into a slice
of STRUCTS, and `for range f` over a LOCAL func value. Re-run a batch after its
fixes; a fix is for the program that was looked at. The second was the visible end
of something larger: a variable bound to a function LITERAL had no type at all to
the checker, so `f("x")`, `f(1, 2)` and `f = otherSignature` went through as well
(both fixed the same day, funcLitSig and checkNilValue; the 212 stand at 204 agreeing,
none taken, and 8 differing -- the 7 by design and `s = append(s)`). **What `ogo build` does with such a program is the
measure**, not what gcc does: of twelve accepted mistakes built for the target that
afternoon -- `gp = nil` for a struct, `return nil`, `take(nil)`, `if p {` for a
pointer, `f + 1` and `f[0]` for a func value -- flexcc refused ONE and warned about
one; ten built a binary in silence. **And measure with a struct of MORE THAN ONE
WORD, and RUN the binary**: those nil programs used `type P struct{ x int }`, which
flexcc treats as the int it is made of, and what they "did" was inferred, never run
-- and was published wrong, in the changelog, a comment and the release notes. With
three fields flexcc REFUSES the stores ("Expected multiple values"), builds `return
nil` in silence with the caller receiving garbage, and warns about `take(nil)`, the
callee reading garbage. A claim about what a binary does is a claim to measure on the
board before it is written down, however obvious it looks.

**WHAT HAS NO KIND IS ASKED NOTHING** (2026-09-20). The checker's type model is a
Kind -- a predeclared type -- and most of its rules are gated on one: `if k, ok :=
f.exprType(s, e); ok && ...`. A pointer, a function, a channel, a slice, an array, a
struct, an interface and nil have none, so the gate answers "unknown" and the rule
says nothing, which is the right answer to "I cannot tell" and the wrong one to "this
is a struct". Each Kind-less category got its checks one position at a time, as
someone met it -- checkPointerRelOp, compositeOperandMismatch, chanOperandMismatch,
checkFuncAssign, checkRangeable -- and a position nobody met is a hole. Sweeping a
RULE across the categories, rather than a category across positions, found three rows
in one afternoon, each taken in every cell: a CONDITION (`if p {`, `!f`, `ch && ok`:
28 shapes, nonBoolOperand), NIL into a struct or an array (14 places, checkNilValue),
and a function LITERAL, which had no type as a value (funcLitSig). So: **when a rule
is written against a Kind, ask what it says of each category that has none**, and run
the row through `scripts/rejects.sh`. Two traps met on the way. The helpers that name
an expression's type carry ONE level of pointer, so `*npp` for a pointer to a pointer
reads as the struct two steps away: a new refusal asks a bare variable's DECLARATION
(varIsValueComposite), and believes an inferred type only where the initializer does
not dereference. And the corpus guard -- `scripts/dumpcorpus.sh` before and after,
through the checker -- shows a newly refused program as a MISSING file, not as an
`.err`: compare the listings. The function-value column and `if *p {` of a struct
pointee, left open that day, closed the next with the sweep below.

**FIFTEEN RULES ACROSS THE CATEGORIES** (2026-09-21). The lesson above, taken whole:
every operation crossed with every Kind-less category -- a pointer, a function, a
channel, a slice, an array, a struct, an interface, each at package scope and in a
function, and nil -- 217 programs, 91 of them taken and 22 more refused only by the
emitter. Whole rows, not cells: `x++` for all seven categories, arithmetic and shifts
for six, a value of a Kind stored into a function, a channel or a struct, an ordering
of a function or a channel, `int(x)` of four. All refused now (90e872f..e47e705), and
so are the neighbours the rows led to -- a string's `s++`, a bool's `b &= false`, a
float's `x %= 2`, the other direction of every store (`n = f`, `take(gp)`, `return
xs`), and the result of a call through a function value, typed at last. One helper
answers "what is this operand" for every rule, `nonBoolOperand` (with `nonBoolVar`
for a declaration), so a shape taught to it -- a dereference, `*p`, was the last --
is taught to all of them at once; which also means a MISREADING there reaches every
rule at once: `v := []int{4, 5, 6}[1]` recorded the literal's element on v, v was an
"array or slice" to all of them, and only the run corpus showed it (exprLitElemKind).
Three traps in writing such a sweep. DISCARD the result, `_ = x + 1`: a printed one
was refused by the emitter ("cannot print a value of type P"), which made cells look
refused that the checker took. A local only STORED to is "declared and not used" in
both compilers, which agree for the wrong reason: add `_ = x`. And run the corpus
guard after EVERY rule: it caught two false refusals the 212 and the sweep could not,
a spread `sum(xs...)` checked as an element, and the literal element above. What v0.42.0
built of the 167 programs it took (measured with `ogo build`, the struct probes of ONE
word): 60 binaries without a word, 20 with a warning, 87 refused by the backend about
generated C. Still loud rather than checked: a string from a []byte or []rune (legal
Go, refused by design as the allocation it needs) and a value stored into an
interface (by design). An inferred `xs == ys` of two slices was a third until
2026-09-22: a variable with no written type was "an array or a slice", not one
category, until its initializer was asked which (sliceOrArrayOf). The cell the sweep
did not cross turned up on 2026-09-24: a Kind-less value into ANOTHER Kind-less
category -- a struct into a pointer, `hp = P{}` -- was taken in every position,
the rows having crossed a Kind into the categories and the categories into a Kind,
never the categories into one another (checkRefAssign asks it since). With it, an
element STORE asked only nil and a function's signature, where a variable asked all
of checkStoreInto; and a variable declared from a SLICE literal had no type for any
rule walking a variable's type (sliceLitType).
That fix was for a POINTER wanted, and a slice already was; the grid of every
category into every other, in a declaration and an assignment (2026-10-04, found by a
rejects batch over a domain program's libraries), had 62 of 154 cells taken -- a
struct, an array, a slice, a channel or an interface into a function, a channel or a
struct, and a function or a channel into an array, of which v0.48.1 refused 42 about
generated C, built 17 with a warning and 3 in silence (kindlessIntoOther, by
nonBoolOperand's answer and the written type where it has none). Beside it, an array
of another length (checkArrayIdentity; a deferred call's was the emitter's to refuse),
nil into a field, an element or a literal of a Kind and a send of one, which only an
argument and a return asked checkNilAssignable, and another package's struct literal,
whose fields were asked nothing but a channel, a slice and a pointer (checkLitValue
requalifies them). The rule's first version was a FALSE refusal twice, each the trap
WHAT HAS NO KIND IS ASKED NOTHING names: `pp := &p` for a `p := &arr[1]` recorded a
pointer to a P (addressOfInfo's literal fallback answered exprNamedType(&p); a pointer
to a pointer is left unmodelled there now, and valueTypeAt types an address), and
`put(&a)` for a `*uint16` read exprType of an address, its POINTEE's Kind -- p2-11's
prof showed it, the corpus did not until a run case did. **A new rule refusing on a
category asks it of each way the checker misreads one: a pointer to a pointer, an
address, the element of a slice expression.** The third was met
again the same day, by a domain program sorting through an interface: `SS(sa[:])`,
`for _, v := range sa[1:]` and `sa[:] != nil` for an array of structs were refused as
structs -- nonBoolOperand read `sa[:]` as the index `sa[1]` -- in the conversion,
range and comparison rules just written, never released. It answers "a slice" for a
slice expression since (sliceOfVar first), which every rule asking it hears at once;
the 21 rejects grids and batches of the scratchpad gave the same verdicts after, and
a batch of slice expressions went from 8 of 15 agreeing with Go to all of them. With
it, a slice expression as an assignment TARGET, `xs[1:] += 1`, `arr[1:]++`, taken as
a store into an element since long before, is refused (checkCallValueTarget).
The same grid over the two operations it did not cross, the same day: a CONVERSION
`T(v)` of each category to each, 120 to defined types and 72 to types written out,
had 30 taken -- a target of no Kind returned from checkConversion at once, and only
the emitter refused a defined struct's, slice's, function's or channel's; a defined
array's and pointer's it built, 19 of them in silence as C casts
(checkKindlessConversion, checkPtrConvOperand) -- and a COMPARISON of each pair,
196 programs, had 25 (a pointer against a struct, a channel or another pointer type,
a literal against nil or an interface, `nil == nil`: checkKindlessRelOp,
ifaceAgainstValue). Its first version refused `B("pkg")` for a `type B []byte`, a
run case's: **Go's exceptions are part of a category rule** -- a slice into an
array or a pointer to one, a string into bytes or runes, nil into what holds a
pointer, anything into an interface. nil to a defined slice, function or channel
type, `L(nil)`, was the emitter's loud gap (zeroInitC writes it now); a conversion
to a channel type, `(chan int)` and `(chan<- int)`, to `[3]int` of an array
literal, and to a function or struct type in parentheses, which does not parse,
are still refused, loudly. Grids of the
builtins and assertions (110), the unary operators and steps (156) and the
statements (110) over each category found three more: a literal called, `S{1, 2}()`,
and a range over a struct or an interface without a value variable, taken, and with
one refused in the emitter's words about an integer (checkRangeable asks
nonBoolOperand now). `len` and `cap` of a channel differ by design.

**A CALL'S RESULT HAD NO STEPS** (2026-10-02). The checker typed a call's result
where the call stands alone, `x := f()` for a result of a Kind, and nothing past it:
an element of a slice, an array or a pointer to an array a call returns, `f()[0]`,
named or not, through a function, a method, a function value and a call's own
result -- 202 of 292 programs Go refuses were taken, every position, every head --
and with it a range over one, a variable declared from one, a field of a struct
element, and the arguments of a call through a function value an index or a call
reaches, `handlers[0]("x")` and `pick()(1, 2)`, where only a name, a variable's
field and a method had theirs checked (checkValueCalls). The walk was there:
callChainWalk followed every step past a call to ask about storage and members, and
handed back no type (`callChain.t`). `valueTypeAt` is lenOperandType with calls --
one walk, `operandType`, the len fold keeping its own answer -- and factorType,
rangeElem, operandTypeAt and the category and name rules ask it. Three traps. A
variable's type from a call is resolved WHERE IT IS DECLARED and kept
(`inferredType`): varTypeAt is asked later, when the block may hold a name declared
after the initializer, and chasing the initializer then makes `b := a.get(); a :=
b.get()` answer each with the other. A slice step keeps a DEFINED slice type, `l[1:]`
of an L is an L -- the corpus guard caught the walk rebuilding it from the element,
and the run case's method on it refused. And a type reached in ANOTHER package is
spelled as that package spells it: right for a Kind and a category, wrong for a
NAME, so a walk from `a.F()` carries the qualifier it began with (`callChain.home`,
`qual`; chainNamed) and a name it ends on is requalified, or `var x a.A = a.Fa()[0]`
would compare a.A with main's A. The walk asks more than a type -- storage, pointer
methods, missing members -- and from another package's call it had asked none of
it: `&a.Arr()[0]` was taken, and a member that package does not export is asked
there now too (`unexpAt`). A range value that is itself an array, `for _, r := range
gg` over a variable, had no type either, which nobody had asked (rangeValueType).
**A walk that types a value hands its type back to every rule, and a rule asked of
a value asks the walk** -- the call result was a position no Kind rule was ever
asked in, as a case was (below).

**A CASE WAS A POSITION NOTHING WALKED** (2026-09-21). The rules above cross
operations with categories; they say nothing of a position no rule is ever asked in.
A case of an expression switch was one: folded to find a duplicate, asked for a
Kind, and walked by nothing else, so `case get(1, 2):`, `case f[0]:` and `case T:`
went through, and `case one:` in a switch on an int built a binary in silence. A case
is walked as a value now (checkCaseValues) and compared with its tag
(checkCasesAgainstTag). The trap met on the way: the checker takes a type switch
apart only when its operand is a bare NAME, so `switch v := xs[i].(type)` had been
read as an expression switch whose cases nobody looked at -- walked, its types were
refused as values, and only the run corpus showed it (typeSwitchShaped). It was
taken apart whole on 2026-10-02: typeSwitchParts keeps an operand that is no name as
the expression it is (`typeSwitchGuard.expr`, rebuilt by factorWithoutLastStep), its
interface asked of exprNamedType (typeSwitchIfaceName) and its names walked, so a
duplicate case, a bound name misused or unused, an impossible case, a fallthrough and
a non-interface operand -- `h.n.(type)`, `f().(type)` -- are refused in Go's terms
where 10 of 32 such programs were taken and the rest refused by the emitter in its
own; the emitter took two valid shapes it had refused, a parenthesised operand with
steps, `(h.sh).(type)`, and any other in parentheses, `(<-ch).(type)`
(parenTypeSwitchOperand). Following the row across a package found a field of
ANOTHER package's struct typed by nothing (fieldTypeNodeOf, A PACKAGE BOUNDARY IS A
ROW). So: **when
a rule is written, ask which positions its walk never reaches**, and find them by
writing mistakes INTO each position, not by reading the walk. Done afterwards for one
mistake the checker knows, too many arguments to a call, written into 57 positions a
value stands in -- select clauses, composite literal keys and elements, range
expressions, defer and go arguments, every for and if and switch clause, sends,
index stores, compound assignments, closures, return lists, package initializers --
it was the checker's in every one but a literal's KEY, which the emitter refuses as a
non-constant index, as Go does too. The case had been the only hole.

**A FUNCTION VALUE'S CALL IS A ROW** (2026-09-22). A call through a function value
asked its parameters of a DECLARED callee's tables, which a value names only where
the summaries bind it to one -- so an interface argument went unwrapped, nil to a
slice unconverted, a forwarded multi-result call was miscounted, and a VARIADIC
value's arguments went out unpacked: `f(1, 2, 3)` printed 2 on the board, three ints
read as a slice header. Every call through a value now hands its type's parameters
and its typedef to the arguments (`valueArgsCText`, `callFuncType`), and a variadic
function type is a typedef of its own. The same sweep found a BACKEND fault: a
function NAME passed to a call through a function pointer reaches the callee as
garbage on the P2 (`doc/funcptr-arg-to-indirect-call.c`), worked around by binding
it first (`indirectFuncArg`). Sweep a new call shape through every place a function
value lives -- a variable bound once and twice, a literal, a parameter, a package
variable, a table's slot, a field, a call's result, deferred and on a cog -- and RUN
it on the board: the host was right about every one of these. A DEFERRED variadic
call packs its captures at the replay, and a GOROUTINE's in its trampoline, on its
own stack (2026-09-22); a replay writes what it binds ahead of itself
(`emitReplayedCall`), which is where a pack's array had gone missing.
A board sweep of where function values LIVE, the same day, found two more backend
faults, each silent and each right on the host. A subscript through a POINTER to
function pointers drops its index -- every slice of functions read and wrote
element 0, `doc/funcptr-subscript.c`, whose cause is one line of spin2cpp's
outasm.c with a fix measured natively -- so a function element of a slice is
spelled `(*(s.ptr + (i)))` (`elemAtC`); arrays were fine, which is why the run
cases never saw it. And an argument through a function pointer whose type leaves
its parameters UNNAMED is not converted, so `h(3)` for a float64 parameter
arrived as the int's bits (`doc/unnamed-param-no-conversion.c`); every function
type the emitter writes names its number and bool parameters (`cFuncTypeParams`),
and not its structs, which named are passed wrong the other way. Two emitter holes
the same sweep led to, both in the HEAD of a call: an element called through a
pointer to an array, `pa[k](3)`, indexed the pointer (chainCText named the head
where accessBase had entered the array); and `(*p)` before steps was taken for `p`
whatever followed, which Go allows only before a selector or an index through a
pointer to an ARRAY (`derefShorthand`) -- `(*ps)[i](x)` for a slice came out as
`;`, the call gone, because the call paths' false was ignored at nine sites. They
refuse now (`callOrFail`): a false there is a shape nothing lowered.

**A LABELED BREAK REFERS FROM ANY DEPTH** (2026-09-22). Go's terminating-statement
rule for a for, a switch and a select is that no break REFERS to it, and a labeled
break refers to it from inside a nested select, switch or loop. The checker counted
only an unlabeled break at the statement's own level (`containsBreak`), which was
wrong in BOTH directions at once: the statement after `loop: for { select { ... break
loop } }` -- the usual way out of a select loop -- was refused as unreachable, and a
function ENDING in such a loop, which Go refuses as "missing return", compiled with no
return on the break's path and returned 0 on the board in silence. Found by a board
sweep of control flow, not by the rejects batches, which had no labeled break in a
select. A select was no break target at all (`labelSelect` since). A termination rule
is a rule a missing-return sweep and a reachability sweep BOTH exercise: write each
new shape into both.

A parenthesised ADDRESS is peeled by the paths that lower it, `(&v).f` as `v.f`, and
the peel asked nothing of v: `(&pp).x = 3` for a pointer, `(&ps)[0] = 1` for a slice,
`(&f)(1)` and 11 more shapes Go refuses compiled as though the & were not there
(`addrStepRefused`, `TestEmitCAddrStepRefused`). A head that is a CHAIN, `(&h.v).x
= 9`, `(&h.a)[0] = 8`, `(&ga[k]).x = 6` and `(&h.v).m()` as a statement, was refused
outright and is peeled the same way since (`addrChainSteps`): the steps that reach
the addressed value lead the ones written after it, and what the CHAIN reaches
decides whether the next step is Go's (`addrChainStepRefused`). `(**ppp).x = 5` is
the one left, refused as "only assignment to a simple variable is supported yet".

**NIL IS A ROW** (2026-09-22). nil alone is the null pointer and a slice is a
header struct, so every position has to say which nil it is -- and the positions
were fixed one at a time. Writing nil into every place a value stands (a
declaration, an assignment, a field store, a literal member, an argument, a
variadic element, a return, a comparison), for every nil-able type (a slice, a
DEFINED slice type, an interface, a function, a channel, a pointer), found four
places that took the null pointer for a header: a defined slice type's return,
assignment, field store and argument, plus a variadic element, and a literal member
of any slice type. The target's compiler refused each ("Expected multiple values",
"incompatible types in assignment"), so these were build failures rather than wrong
answers -- but nothing in the tests held one, since gcc refuses them too and no run
case can. A rule about a REPRESENTATION (a header, two words, a copied array) is a
rule to sweep across the positions, since each position writes the value itself.

**A VARIADIC CALL IS A ROW** (2026-09-23). The pack a variadic call builds is
written by every place a call can be made -- a direct call, a function value, an
interface slot, a deferred call's replay, a goroutine's trampoline -- and each
wrote it on its own. Sweeping one REPRESENTATION, an array, through them found all
five broken for `xs ...A` (the callee copied the parameter as though it were an A,
and every pack assigned arrays; `packStoreC` copies them), and the written `...[3]int`
refused outright (`variadicElemCType`). The interface slot never packed at all, for
any element (`ifaceMethod.vararg`, `callVararg`), and a deferred or started call
through an interface did not compile in any shape (`deferredCall.ifaceMethod`,
`goSite.ifaceMethod`). The keeper check that makes a pack safe has to follow each
new place a call is made -- it did not follow the interface slot until the pack
existed -- and an EMPTY pack is the nil slice, which the check read a position off
and crashed the compiler on (`keep()`).

**A TARGET IS A POSITION** (2026-09-23). A store is asked what it stores where the
checker knows the target's type -- a bare name, one field, one element, the pointee
of a Kind -- and a target reached through MORE steps was asked nothing at all: `h.s.n
= "x"` put a string into an int as far as the C compiler, `h.s.f = 5` built for the
target with a warning and called address 5, and `h.s.n *= 1.5` built without a word
and multiplied. So were the second target of a list, a pointee of no Kind (`*pf =
5`) and a range clause's `=` targets. A target is walked from its base variable's
type now (`targetTypeNode`) and asked what a literal's field is asked
(`checkStoreInto`); a range target by `checkRangeAssign`. A function's SIGNATURE was
the same hole along the other axis: asked by a declaration, an assignment to a
variable and an argument, and by no return, send, literal, field or element store,
append or package initializer -- a return and a literal's field, built with a warning
and run on the board, called a function of two ints as one of a pointer and printed
garbage (`checkFuncAssign` is asked at every one since). A
slice declared by `:=` from a literal of functions or structs recorded no element
type, only a Kind -- it records the written type now, and that exposed the value
ranged out of a table of a named function type as "cannot call non-function h",
which a DECLARED table had always been (`rangeValueFunc`). So: **a new store rule is
asked at every site its siblings are** -- `grep -n 'checkChanAssign(\|checkNilValue('
check.go` lists them -- and a new target shape is a row in the target batch.

**A DEFERRED OR STARTED CALL IS A ROW** (2026-09-23). Go evaluates a deferred
call's function and arguments where the defer stands, and a goroutine's at the go
statement; `deferReceiver` and `emitGo` capture what they RECOGNISE, and a callee
they do not is left to the replay -- read at the return, or on the cog when it runs
-- which is a wrong answer, not a refusal, whenever something between changes it.
Three such callees were found by storing into the callee after the statement: a
function field at the end of a CHAIN on a package variable (`defer gh.in.f(4)`, 89
for 84 on the board), and another package's function VARIABLE under both statements
(`defer lib.Hook(1)`, `go lib.Launch(2)`, 89 and 9 for 81 and 2), which were taken
for function names. And a NEW expression shape becomes deferrable through the replay
the moment it compiles: `(pick())(x)` did, and ran pick() at the return, until the
defer learned to capture it the same day. So **a new callee shape is swept under
plain, `defer` and `go`, with a store into the callee after the statement** -- a
variable, a package variable, another package's, a field, a field of a chain, an
element, a call's result, a parenthesised value, a received one.
The sweep had crossed "another package's" with a function variable only. Another
package's variable with a STEP after it (2026-10-04, found following the call
argument row) came to both functions with the qualifier as its head: deferReceiver
captured nothing, so `defer lib.B.f(2)` for a field returning a result, `defer
lib.B.Show()` and `defer lib.Bs[1].Show()` for a value receiver read the chain at the
return -- 49, 67 and 63 for Go's 42, 65 and 62, in silence on the host and the
board -- and a field
without a result and an element were refused; emitGo refused every one of them. Both
fold the variable's global into the head now (`qualifiedChainBase`), as the
statement paths did; the run cases are in multiPkgProgram, so the board holds them.

**A DOMAIN PROGRAM IS A PROBE** (2026-09-23). Three programs written as a user
would write them -- a tokenizer with a recursive-descent evaluator, a sensor
pipeline behind a filter interface, a worker pool of cogs selecting over jobs and a
quit channel -- found what a day of sweeps had not: a false lifetime refusal, the
error copied out of a parser whose OTHER field pointed at a local lexer (every
struct type counted as able to carry a reference, carriesReference; a struct carries
what its fields do now, an interface field included -- which the first version of
the fix forgot, opening a hole the escape tests caught), and a grammar gap specs.go
had recorded as "the form provided", `if s, keep = f.Apply(s); !keep` (an if or
switch init takes "=" now). Following the gap found the for clause's assignments
checked for nothing. The same afternoon's classic-semantics probes all matched Go on
the board: a range over an array iterating its copy, tuple assignment order,
overlapping copy and the append-removal idiom, struct equality over padding, a
deferred call changing a named result. The worker pool's first version sent a job
with a payload, `struct{ id int; data [4]int }`, refused as a channel's element
(works since), and a second round the same day -- CRC tables, vector math, an event
queue, a config parser, an embedding hierarchy -- found the CRC check string
`[]byte("123456789")` refused as an allocation (a constant's converts since), and one
SILENT fault: `&o.Base` into an interface held `&o` under the OUTER type's table,
calling the outer type's method where both implement it.
ifaceOperand had typed the address by `addrOfRoot`, which answers which variable's
STORAGE an address reaches -- the lifetime question, and right for every other
caller -- where the type is what the address ADDRESSES (`addrOperand`, a bare
name's; anything longer is a pointer expression). So: **write a program a user
would write, and when it hits something, sweep the row it belongs to.**
A third round (2026-09-25) -- a serial console, an event scheduler, checksums, a
SLIP decoder -- matched Go but for one line: the decoder's `% x`, Go's hex dump of
a frame, refused with every flag, width and precision. Its row (the byte forms
under each flag) found the pad helper under `%-8s` counting runes by their LEAD
bytes, where the decoder a range uses counts as Go does -- two answers to "what is
a rune" in one program, and a stray byte padded wrong in silence. **One question,
one helper**: where the emitter answers something twice, the two answers are a row.
The row taken whole the same day, a PRINTF SWEEP: every verb, flag, width and
precision over each kind of value, 29,480 statements, compiled in-process to drop
the 1,183 shapes refused (loud) -- a tool of a few lines around `octogo.Build` and
`EmitC` checks 7,744 shapes in three seconds, where a process each takes an hour --
and the other 22,388 run in batches of 400 against Go. Two faults, both old: `%q` of
a negative integer, '\xffffffff' for Go's '�', silent on the board as well; and a
padded bool in a program with no string, whose helper came without the typedef it
takes. And the sweep's run cases did not build for the target: see the cost of a
bound temporary below. A second sweep over COMPOSITE values -- structs, slices,
arrays, Stringers, errors, interfaces, each under every verb and a few specs, 1,817
statements of which 739 compile -- found %T laid out by the C library's printf
(`%08T` "  main.P" on the host and "main.P" on the board for Go's "00main.P") and a
nil interface under `%8v` not padded. `scripts/`-style tools for both sweeps are
throwaway; the method is the point: filter the refusals in-process, then batch.
Two BOARD sweeps the same day found nothing, which is worth knowing: integer edge
semantics for all ten integer types (min, max and their neighbours under every
binary operator, shifts at and past the width, every conversion, the compound
assignments, `MinInt / -1`), and a float32 sweep of the target's SOFT-FLOAT library
(subnormals, -0, NaN, the infinities, the rounding of 16777217, sqrt, floor, ceil,
trunc, int to float) -- both byte-identical to Go on a P2-EDGE, as were a PID
controller in Q16.16 over int64 and a config parser.
A fourth round (2026-10-04) -- a temperature controller of four packages: a
stateFn frame parser, a ring of events, sensors embedding a base behind an
interface, hooks in another package's function variables, a cog producing events --
found two faults of INTERFACE-TO-INTERFACE values, both older than it. Two values of
DIFFERENT interface types compared, `s == p` for a Sensor and a Probe, compared
their tables, one per (interface, type) pair, so the same *Thermo in both was
unequal: false on a P2-EDGE with only "incompatible types in comparison", which
`ogo build` passes on, and a gcc error on the host, so no run case had one. The
operand assignable to the other's type is widened first (emitIfaceCompareC,
ifaceWidens). And widening named the SOURCE's table for every type implementing
the source interface, which exists only for types stored in it (ifaceRebindC asks
needVTable of both). **A rule that dispatches on a table asks for the table it
compares with, not only the one it stores.**
The same day, every probe program a sweep had left behind -- 4,250 of them, the
grids, the rejects batches, the domain rounds, old fuzzer seeds -- was built for the
TARGET with `ogo build`, keeping the builds that succeeded with any output and the
refusals that came from the backend: the programs the compiler took and the C
compiler did not. Eleven warned and 168 were refused, and beyond the cog's register
pool and doc/uint64-shift-32-pair.c it was all one statement, a blank assignment.
`(void)gc == gc` cast the left operand only -- a void compared with a channel, a
warning for pointers and a refused build for ints -- and a compound literal anywhere
under the cast is refused by the target, `_ = gs == S{1, 2}` and `_ = &S{1, 2}`
(doc/void-cast-compound-literal.c; emitDiscard binds such a value first). No C
compiler had seen them: a grid asks the checker what it takes, and compiles nothing.
**A probe's program is a target-build test too, and the warnings are read.**
A sixth round (2026-10-05) -- a JSON subset parsed into a fixed arena of nodes
linked by index, recursive descent, errors carrying an offset, path queries --
matched Go on the host and the board once two FALSE refusals were gone, both in
v0.48.1. A receiver's type was recorded without its scope (declareReceiver), so
varTypeAt and every walk over it said nothing of `p.src[i:j]`, and a variable
declared from it was "a slice"; the slice of a string had no case in the walk
either (stepsType, indexedStringKind). And the summaries read every field of a
local holding a parameter as the parameter: `p := parser{doc: doc}; fail(p.pos,
msg)` refused `Parse(src, &d)` for a fail keeping its int (fieldNameMayCarry: by
the field's name, the one thing a shape has, and by every struct declaring it).
Typing the receiver showed a third, older, a misreading it had hidden: soleUnaryExpr
walked into the parentheses of `(*p)(x)` and dropped the call, so `!(*p)(x)` was
"it is a function". **A value nothing typed hides every misreading of it**: giving
the receiver its type put each rule asking about one back to work, and the spec
tests and the matrices showed the one that answered wrong.
The lesson taken across every way a variable is declared (29 forms, a struct's
string field stored into an int through each, and the refusal read for its reason):
all held but a TYPE ASSERTION whose operand is no name, `pick().(*T)`, `h.i.(*T)`,
`xs[0].(*T)`, single-valued or comma-ok, and a field read off one, `i.(*T).s` --
exprNamedType and the comma-ok declaration read the asserted type through
typeAssertion, which wants a name before the dot (assertionTypeNode reads it from
any operand), the walk had no step for an assertion (stepsTypeIn, given the scope it
is written in), and factorType returned fieldKind's "unknown" for any chain ending in
a field before the walk could answer. `var k int = v.f` for a float field built and
ran on the board, 2 for Go's refusal. **A variable is a row of every declaration
form**: one with no type is skipped by every rule, in silence.
A fifth round (2026-10-05) -- a string-keyed hash table of open addressing with
tombstones under an LRU over a fixed node pool, three packages, what a program here
writes for want of a map -- matched Go on the host and the board once its first line
of error handling built: `panic(err)`, refused, "panic is supported only with a
string argument yet". specs.go had it as "panic(s) abort with a string message",
STATUS and not design: printing a value needs no heap. A panic of any value is
written as Go's printpanicval writes it now (emitPanicValue; an interface through a
helper minted after the last body, as the %v printers are, mintPanicIfaces), Go's
first line the oracle for 32 kinds of value. And that sweep found a SILENT fault
older than it: `panic(-0.0)` printed `-0` for Go's `0`, Go's constants having no
negative zero -- `x := -0.0; 1/x` was -Inf on the board for Go's +Inf, through a
declaration, an argument, a return, an operand, an element, a field and a package
initializer (negatedFloatZero). **A constant's value is exact, and a C spelling of it
that is not -- a sign on a zero -- is the C compiler's arithmetic, not Go's.**
A seventh round (2026-10-05) -- fixed-point physical units in a library, each
formatting itself through the predeclared Builder over a buffer of its own, printed
by `%v`, `%s` and String() -- matched Go on the host and the board once its first
line built: `NewBuilder` in any package but main was "cannot infer a type", the
builtin having been registered as a function OF MAIN'S (funcRet["NewBuilder"]), which
a library's call, mangled into the library, never found. Its key is its helper's C
name now, ogo_builder_new, answered by funcCallC where the name is the builtin's. And
the row it opened was a NAME OF THE UNIVERSE THE PROGRAM DECLARES: the checker
resolves a builtin's name through its scopes, and the emitter dispatched a call by the
name alone, so a function, a parameter, a local, a package variable or a type of the
program's named len, cap, copy, min, max, append, println was taken for the builtin --
`len("abc")` folded to 3 for a `len` returning 99, a parameter max and a package
variable min calling the builtins, a program's own println printing its argument, all
silent on the board in v0.48.1 -- and its own make, new, panic or print refused as
one. 72 programs (18 names, each as a function, a local function value, a parameter
and a package variable) agree with Go now. `universe` asks the emitter's environments
what the checker asks its scopes, at every site that dispatches on a builtin's name;
the checker's two by-name readers were termination, where a program's own panic ended
a function (ownCallees, recorded by checkCallee where the scope is known), and a
deferred call's "discards result". The rest of the universe was the same row (104
programs, its types and constants as a function, a local, a parameter and a package
variable): `int8()` of a program's own int8 was a conversion of the call, a
parameter `true` was C's 1 (convType and every reader of true, false and iota ask
`universe` now). `nil` as a program's name is still refused by the checker, loudly,
where Go takes it. **A dispatch on a name asks what the name means where it is
written**; the universe is the last scope, not the only one. The fuzzer draws the
universe's names it never writes as the universe's since (universeNames in
internal/smith: new, print, close, Builder, uintptr, ...), in 249 of 300 seeds, as a
function, a type, a constant, a variable or a parameter; its first host sweep found
four seeds failing, every one a program's own `type uintptr` -- a struct, a slice,
a uint32 -- which a TYPE position read as C's uintptr_t (cType asks universeType,
the types alone: `func f(int int) int` reads its types outside the parameters'
scope). Following it, a program's own `type Builder` had every method refused by
the checker (isPredeclaredBuilder). Swept with that generator (651a7f5): seeds
1-2000 on the host shim, clean, and 1-200 on a P2-EDGE, 192 passing, 8 outgrowing a
cog, none failing (four loads that timed out passed on a second try); 201-500 with
510c8fb, 280 passing, 19 outgrowing, seed 359 refused by the backend
(doc/uint64-shift-32-pair.c), none failing (twelve loads timed out under a busy
host and passed on a second try). Seeds 501-1000 with 835694b: 469 passing, 30
outgrowing, seed 852 refused by the backend the same way, none failing. Seeds
1001-1500 with 508e289: 463 passing, 37 outgrowing, none failing or refused (thirteen
loads with no output passed on a second); 1501-2000 with 7c883cd: 459 passing, 41
outgrowing, none failing (twelve passed on a second load).
An eighth round the same day -- a sort library over an interface, a heap of timers
holding function values, three packages -- matched Go on the host once a literal of
ANOTHER package's defined slice type was one: `order.Ints{5, 2, 9}` was a plain
slice to the emitter in 11 of 13 positions (namedSliceLitType read a bare name, and
the expression path's isNamedLitType too, so `lib.Ints{...}` went the struct
literal's way, its elements into the header). A keyed one with its type written,
`var l L = L{3: 1}`, was asked for struct fields in one package too (bindLitFuncFields,
emitLocalChanFieldCells), and `make(lib.Ints, n)` was "dynamic allocation" to the
checker (namesSliceType) and no make to the emitter (makeTypeAST). **A row swept in one package is swept with the qualified
spelling** -- A PACKAGE BOUNDARY IS A ROW said it of the checker; the emitter's
matchers of a literal's type are the same row. Left, loud: `var b Builder =
NewBuilder(...)` for a program's own Builder is taken by the checker, the two types
having one name, and refused by the target's compiler.
A ninth round -- COBS framing with a CRC-16, typed errors examined by a type switch,
a fixed-point moving average over an embedded struct, two packages -- met the
qualified row again on its first line, `n, err := frame.Encode(...)`: a destructured
call's result type took the library's qualifier even for a name of the universe,
`lib.error` (typeFromResult asks homeQual, which a single result had asked since
2026-10-02). Its neighbours, swept as 8 heads by 8 binding forms: another package's
VARIABLE at a several-result call's head was the qualifier to the emitter
(resultCallOf folds it, qualifiedChainBase, for a multiple assignment, a return and
an argument list), and a function ELEMENT's several results were written through
its out parameter by the multiple assignment alone -- `return tab[i]()` and
`take(tab[i]())` failed in one package too (valueOutCallC has the case now).
**One question, one helper**: the three places taking a call of several results
apart had each its own list of shapes, and each list lacked some.
The same row taken across the other places a value of another package's declared
type is read -- a receive, a range value, a variable passed as an argument -- had
the qualifier given unasked in three more (chanFactorElemInfo, rangeElemNamed,
qualifiedValueType); and its rejects grid found the category rules asking nothing
of a RECEIVED value or of another package's VARIABLE: nonBoolOperand, which every
rule asks what an operand is, had no case for either (nonBoolRecv; a qualified
read is no field). 27 of 35 received cells and 19 of 35 qualified ones were taken
where Go refuses them; of nine received cells built for the target, six built in
silence. **A
value of no name is asked what it is in every shape it comes in -- a receive is one
of them** (A RECEIVE HAD NO TYPE gave it a Kind; the categories had none).
A PACKAGE TABLE BUILT FROM ARRAYS (2026-10-05, from the open loud items): a package
struct literal's array field from a variable, a row or a call was refused, the
fixup that zeroes such an element and copies it in afterwards (litFixup) needing a
NAME for the storage and a package initializer's assignment giving it none --
pkgInitAssign gives it the variable where the initializer IS the literal, and the
slice literal's package path renders its temporary with the fixups too. Sweeping
the row's ORDER found an older hole: a package array typed by a CALL's result,
`var late = mk(4)`, was registered only where it was emitted, so every declaration
ABOVE it read the name as no array (resolvePkgVarTypes asks pkgArrayInitShape,
inferCType having no answer for an array). And its first board run found a third,
older still and in the target alone: `static T x = {0};` for a struct holding a
two-dimensional array, or a struct holding one that holds an array, is refused or
mislaid by the target's static initializer (measured in C: "expected initializer
list", "Bad initialization size: expected 56 got 96"), so `var g = mkGrid(4)` never
built; a package variable of a type holding an array is declared bare, C zeroing
it (staticZeroC). gcc took `{0}` in every shape, which is why no run case had met
it. **The host's compiler is no witness for an initializer's layout** -- the
target's static initializer has its own rules (A STATIC INITIALIZER IS LAID OUT BY
ANOTHER RULE THAN ITS TYPE).
The same day a Modbus RTU slave -- a register bank of arrays, function codes
dispatched through a package table of METHOD EXPRESSIONS, exceptions as a typed
error -- met the order row in the checker: methods were attached to their types
(registerMethod) in the same source-order walk that checks package initializers, so
an initializer above a method found the type without it -- a method expression, a
method value, a promoted one, a method's result, an interface the methods satisfy;
8 of 10 shapes refused in v0.48.1. Methods get a pass of their own after the type
bodies (methodDecls), as the bodies did on 2026-09-19 (typeBodies). **Package
declarations are in no order, and every pass that resolves them in source order is
a row of it.**

A round of 2026-10-15, the first since the language took the errors package, Go's
make for channels, buffered channels and out parameters for the results the backend
returned on a heap -- a rheometer pipeline (a Q32.32 viscosity, a float32 IIR filter,
samples through a buffered channel from a cog, wrapped errors examined by errors.Is
and errors.As), a command interpreter (parse errors through errors.As, a struct
holding an array returned beside an error, embedded registers behind an interface,
variadic calls) and a motor controller (a type switch over events, a deferred note,
a ring from a cog, a biquad printed by %g, %e and %v) -- matched Go on the host and
the board but for the coefficients a float64 computes (a float32 today,
DIFFERENCES.md) and three loud refusals. The first was the interpreter's first line,
a command word dispatched by `switch string(word)`: "a string conversion needs
allocation", in every position, `string(w) == "SET"` and `len(string(w))` too, where
Go's compiler builds no string but reads the bytes where they are (order.go's
OBYTES2STRTMP for a comparison, walk/switch.go's for a switch whose cases are
constants, isByteCount for len). Those positions take a view now (byteStringView,
ogo_bytes_view), a comparison only where the other operand calls nothing, which
could change the bytes before they are compared; anywhere else the conversion is the
allocation it is, and the refusal says where it is not. Sweeping the spellings found
the checker refusing `string(nb)` of a `type Bytes []byte` as "cannot convert", a
conversion Go takes (byteOrRuneSlice). The view's first version failed the run case
built --unchecked, "fit 480 failed": the backend inlines a function as small as the
helper by itself, untold, and every inlined copy brought five registers of its own
to where it landed -- twenty comparisons took 120 registers where twenty of a string
took 27. Kept a call (noinline) they take 27 (TestBuildByteViewFrugal reads the
listing). **A refusal for what a construct costs asks
what Go's compiler pays for it where it stands: an allocation Go does not make is
not one.** The third: a goto anywhere in main, a forward one too, took from main's
outermost block the lifetime that lets a channel made there go to a goroutine, the
refusal advising to make the channel "in main", where it was made. Only a goto back
can run a declaration again, Go refusing a forward one that jumps over a
declaration into its scope, and only that one is asked now (backwardGoto, one
helper for the checker and the emitter); the advice says "main's outermost block".
And a method value of an element or a field, `regs[3].get` or `dev.Reg.get`, was
taken by the checker and refused by the emitter as "rs[2] has no field get" or
"cannot infer a type for the declaration" -- the checker asked a method value's
rules of `head.field` alone, at a declaration and, in any other position, only of a
suffix of one selector. It refuses the chain in every position now, naming a
function literal as the way round (reportChainMethodValue); binding a constant
element's or a field's address, which the rule's reason allows, is left for later.
Its 4,800 mutants (gendom and genvdom, 800 of each per program) found one hole: of
the three Go refused and ogo took, all were the checker of each statement form, the
arguments of a method called on a name and
followed by more steps, `p.Add("x").Show()` or `k.Mul(int64(k)).show()`, were
checked in a value (leadingMethodCall, added for `gt.bump(1.5).n`) and asked nothing
standing alone or under defer and go -- three copies of the same arms, and two
lacked the one the third had learned. **One question, one helper**, and the
statement forms ask it now (leadingMethodCallOf for a node that begins with its
keyword). The 110 Go took and ogo refused were the rules as written -- unreachable
code (62), printf's arguments, a defer in a loop, a local's address kept, a non-pointer
errors.As target, `go println(...)` -- but for one message naming a channel by its C
type, "%d wants an integer, not ogo_chan__Bool" (goTypeName). Of the 2,455 both took,
234 printed otherwise than Go and every one was the noise the method knows: a pointer
printed, the panic's wording, the motor's loop timed against its sampler cog, a loop
run away; none silent. The false-refusal nets (12,085 programs) refused nothing new.
A round of size followed the same day: a module of five packages written as firmware
is -- Q16.16 fixed point formatting itself through the predeclared Builder, sample
sources behind an interface, filters chained through an interface array with a
decimator embedding a moving average, a protocol parser of typed errors answered
through a Builder, and a main filtering what a cog produces through a buffered
channel -- with a test file in each package. It matched Go on the host and the board,
`ogo test` of every package against `go test -v` line for line (the times aside: the
runner prints none). Of its 1,600 mutants, one was silent where Go panics: a nil
*Builder handed to the formatter crashed the host and wrote into the first longs of
Hub RAM on the board. The Builder's methods are C helpers, and a checked build's nil
check lives where a body dereferences: they had none. **A method the compiler
writes in C asks of its receiver what a body's dereference would** -- the helpers
begin with the check now, in a checked build.
A round the same evening wrote what the others had not: a pipeline of three cogs
over channels -- `defer close(out)`, `for range` of the closed channel, an ARRAY of
channels a select drains, each set to nil when it closes, a labeled break out of
the loop around the select -- set up from a configuration a stateFn lexer reads,
and reports dispatched by a type switch. It matched Go on the host and the board
once its four channels were made in main's block (made in a loop, `outs[k] =
make(...)`, one make site is one cell, refused as such), and a probe of select's
evaluation (every case's channel and sent value once, in source order, a nil
channel never ready) matched too. Its 1,600 mutants found the checker's hole:
`c := l.src[l.pos]`, a byte of a string reached through a field, had no type --
indexedStringKind typed the SLICE of such a string and not the index -- so `c[0]`,
`c()`, `c - '=' || x` and `c = "x"` were taken, where the same of `s[0]` were
refused; and `l.src[i] + 1` was nothing where it stood (exprType). One helper,
indexesString, answers both now, through parentheses too. **A value nothing typed
hides every misreading of it**, again: the shape that typed was the variable, and
its field was the row.
A data logger the same night -- records packed into bytes with a CRC-32 table its
init computes, `1 << iota` flags with a String method, a log that is an array type
with methods, an insertion sort through a function value, a binary search,
fallthrough, a labeled continue, a goto -- matched Go on the host and not on the
board: its histogram, `hist[r.Ch][k]++`, printed zeros. The C was right; the target's
C compiler loses `m[f(i)][j] += 1` -- a compound assignment to an element of two or
more dimensions whose index before the last calls -- for 16- and 32-bit elements,
and refuses it for 8 and 64 (doc/row-call-compound.c). An increment is written that
way where its target is no plain name (incDecC), and `r.Ch` through a pointer is a
call, the nil check's. hoistCompoundTarget had bound such a target's address for a
`+= v` and left `++` alone, "the backend gets those right"; doc/wide-row-call-index.c
had measured the 32-bit element right -- for a PLAIN store. **A fault measured in one
statement form is measured in the others: a plain store right says nothing of its
compound form.** Binding the address for an increment whose index before the last
calls (rowIndexCalls) fixes it; a byte table's `++`, refused before, builds. Its
1,600 mutants found nothing more: the 828 both took, 427 distinct, matched Go on the
host and the board but for what the method knows -- a panic's wording, a line
printed in part before an argument panics, a String method printing into printf's
line, a race a mutant wrote (`go put32(b[16:], ...)` over main's buffer), and a
table grown past Hub RAM, refused as the program's size -- and the 12 Go took and
the compiler refused were unreachable code and printf's argument counts. Nine more
the host harness refused: `c&1 != 256` is a comparison gcc calls always true, an
error under -Werror and a warning TestEmitCRun fails on, while the target builds it
silently -- another valid program that cannot be a run case as it stands.
The rule's other direction was asked the same night: `[]byte(s)` and `[]rune(s)` of
a string variable were refused wherever they stood, and `go build -gcflags=-m` calls
the first a "zero-copy string->[]byte conversion" ranged over, measured, copied and
appended from -- and passed to a function whose parameter neither escapes nor is
written, a judgement across calls the summaries here do not make, so that one stays
refused -- while `len([]rune(s))` is countrunes (walk/builtin.go, isRuneCount). Those
read the string where it is now (stringSliceConvOf), and so does a range over
`[]rune(s)`, which Go copies past 32 runes and which needs no copy: its elements are
the string's runes, decoded in turn. **What Go's compiler copies is asked of it,
`-gcflags=-m`, not remembered.**
A rheometer's command interpreter on 2026-10-16 -- SCPI lines from a receiving cog,
a parser of views into the line in one package, fixed-point quantities with units in
another, a table of handlers holding function values and a method expression, a
queue of typed errors read back through errors.As and errors.Is, a heater cog on a
buffered channel -- met the method value left for later at its first build: a table
of switches over the instrument's parts, `[...]func(bool){inst.motor.Enable,
inst.heater.Enable}`. With a function literal in its place everything else matched
Go on the host and the board, `range []byte(s)` and a `switch string(buf[:n])` among
it. A receiver reached from a package-level variable through fields of struct values
and constant indexes into arrays is bound now as the variable is (methodValueRecv):
Go takes the same address when the value is taken, and nothing moves it. What Go
reads then -- a pointer on the way, a slice's header, an index -- the checker refuses
by name (chainRecvUnfixed). Sweeping the receivers found three the checker had
passed to the emitter, "cannot infer a type" with no position, each a type the
method value rule did not resolve because it asked by name: a variable of a
defined array type, `row.bump`, which varType does not answer for; a field of
another package's type, `s.q.Inc`; and a method promoted through an unnamed struct,
`x.get` of an `x struct{ *Reg }`, taken where its way passed a pointer. **A rule
asked by name is a row of every type that has none**, again. A method value in
another package's own initializer, `var Fns = [2]func(){V.In.Inc}`, was found by the
same sweep as the binding's first version refused it: a chain's base is asked
whether it is a package variable by the name it is registered under
(isPackageVar), not the one written.
The sweep's positions found a silent fault older than all of it: a print of two
calls of a parenthesised method value, `println((rs[2].get)(), (rs[2].get)())`,
printed `2 1` on the host. Any function value called in parentheses, `(fn)()`,
`(next)()`, `(fs[1])(5)`, was no call to the walk asking whether an operand calls
(nodeHasEffect), which knew a bare name's call, a method on a parenthesised receiver
and a call through a written-out dereference, so two of them in a print, in one
call's arguments or in one level were left to C's order: right to left in gcc's
arguments, and the count first in the target's shift, `(f)(1) << uint((f)(2))`, on
the board. A parenthesised value of a function type called right after the
parenthesis is a call now (parenValueCalled), a conversion's parenthesis holding a
type. It is the fifth shape of the one question that walk answers, each found by a
probe after the walk was believed whole -- `T.M(x)`, `T(3).bump()`, `(&v).Sum()`,
`(*pf)(x)`, and now this one. **A call is asked of every head a call can follow: a name, a
parenthesis, a dereference, a conversion, a call.**
Rewriting the probe's statements into another package found a third: a call
STATEMENT through another package's function table, field or call, `lib.Fns[0]()`,
`lib.V.F()`, `lib.Pick(1)()`, of no result or of several, was "only <pkg>.<Func>(args)
... call statements are supported yet" -- the in-package forms and the deferred and
started ones all worked. The statement's path types the callee by the chain typer,
which starts from no import qualifier, and fell back to rendering it only for a chain
that begins with a call; it falls back for a qualified one too now. **Every row swept
in one package is swept across the boundary too, with the qualified spelling in
every position**, again, and the statement is a position.
Its mirror was the checker's: a call of NO result where a value is wanted --
`var x int = fns[0]()`, `println(h.cb())`, `take(lib.Void())` -- was refused by Go
and passed by the checker for every callee but a function and a function variable
named alone, the C compiler refusing the void (zeroResultCall, which asked a
method's results by name and answered false for whatever else it met). The callee is
typed through whatever steps reach it now (calleeSig), and the sweep of thirteen
callees by eight positions is refused in every cell, in Go's words.
The program's 1,600 mutants (gendom and genvdom, 800 each) found one hole: of the
one Go refused and the compiler took, `part[0], line, more = scpi.Next(line)` stored
a call's results into a byte of a string, which the statement's rule asked of a list
of values and not of a call's results (checkWalkedTargets left those to
checkResultsAssign, which asks types); the rule asked of each target there now, and
the sweep of its row found every header and a for's post statement taking one too,
`if s[0] = 'x'; ...` and `for ...; s[0]++ {` -- separate checks again, none asking
it (stringElemTarget, one helper for all of them). **A STATEMENT IN A HEADER IS THE
STATEMENT**, again. The 56 Go took and the compiler refused were the rules as
written: unreachable code (53), a printf verb its argument does not fit, a value
receiver's field's address returned. Of the 782 both took, 83 printed otherwise
than Go: 78 a panic's wording, three a deadlock Go detects and the host waits out,
and two a deferred println -- in the receiving cog, racing main's line, and in the
String method printf calls, printing mid-line as DIFFERENCES.md says. On a P2-EDGE
the 505 distinct ones both took, but two deadlocks Go reports, printed what Go
prints: 489 at the first load and the ten the loader lost at the second, the other
four the same noise -- a deferred println in a cog and in a String method, and two
loops grown to 2^31 passes that the board had not finished when the capture ended.
A firmware over Spin2 drivers on 2026-10-16 -- the first domain program carrying
objects of its own: a package whose bodyless functions bind to PUB methods of inline
PASM driving the CORDIC (QMUL, QDIV after a SETQ, QSQRT), one of Spin2 byte routines
with a pointer result into its DAT, a generator whose PASM runs on a cog of its own
serving a mailbox the OctoGo side spins on, a child object beside it, and two
packages carrying the same counter object, each its own instance; a controller
computing the generator's increments through the CORDIC package, an interface over
the counters, a driver goroutine fed from a profile and read over a channel. Built,
it printed on the board what its Go twin prints, Go functions standing in for the
objects. Building it found a wall and a fault. The wall: a CRC over a function's
local buffer was refused, a function a Spin2 object implements being taken to keep
every pointer it is handed -- right for a driver, wrong for a routine that reads the
buffer and returns, and Go's own answer for a function without a body is
`//go:noescape`. The fault: `cordic.DivMod(uint64(rpm*Poles)<<32, d)` was refused
for a backend warning, "Unable to widen function result", and the warning, read in
the backend's source (FixupFunccallTypes), was the cause of doc/call-arg-after-expr.c
a month after its workaround: an argument the compiler computes as a pair of words
-- every 64-bit operation, a negative constant, a shift by 32 -- is matched word by
word against the parameters, and every argument after it is converted to the type of
the parameter after its own. Silent on the board, the host right: a float after `-m`
arrived converted to an int64, 0 for 2.5; an int32 as the bits of a float; an
integer constant to a float parameter unconverted -- through a method, an interface,
a function value and a variadic call, and a 64-bit value receiver is the first
argument too. The workaround of 2026-08-30 had been written from the symptom it was
found by, a constant to a 64-bit parameter losing its width, and its table measured
a float after the expression LAST in its call, where nothing follows to be misread:
it covered one row of the fault. An operation passed where an argument follows it is
bound to a variable now (pairArg), as the table's own `t = (0 - m); mix(t, 3)` row
measured right. **A workaround written from a symptom covers the symptom: the
backend's source is read for the cause before the workaround is called whole**, and
**a row measured last in its argument list says nothing of the same argument with
another after it**.
The program's first build had met something smaller: a method on a literal of an
empty struct, `Soft{}.High(a, b)`, a stateless implementation of an interface, was
"cannot infer a type" with no position. The literal's path asked whether its type was
a struct by the struct's field list, which for an empty struct is nil; four more
places asked the same way, and a struct holding an empty one, an array of them and an
array of such structs were compared with C's ==, which C refuses for a struct. Asked
by presence, they had a second answer to give: an interface is in the same table with
no fields, and its helper would have called any two equal -- a struct holding an
interface, and an array of interfaces, had been refused by C the same way, and compare
by table and data now, as two interface values do. **A table read by its value is
asked by its key, and asked what else it holds: an empty struct's fields are nil,
and so are an interface's.**
The wall became the directive the same day, Go's own, `//go:noescape`, on the
user's call: a function a Spin2 object implements keeps nothing under it, and the
CRC of the program's local buffer builds and matches Go on the board. Its placement
is held to gc's, measured case by case -- a blank line between it and the
declaration, other comments around it and an indented one apply; above another
declaration, in a body and after code on its line it is "misplaced compiler
directive"; above a body, "can only use //go:noescape with external func
implementations"; with a space it is a comment. And it was the formatter's next
probe: gofmt rewrites every doc comment (go/printer's formatDocComment, its text
through go/doc/comment and its directives moved last behind a `//` line), which no
program had shown, their doc comments being canonical prose already -- a golden had
pinned `//   This is a worker function` as written, where gofmt writes one space.
The port's condition was read off go/printer's source, and read wrong once: "not
after an import", where `lastTok` is set to the token ABOUT to be printed before it
is asked, so the comment left alone is the one above an import. **A variable the
oracle's source asks is read where it is set, not by its name.**
Running every source of the tree and of p2-11 through both formatters after the
port left one difference, p2-11's `[Rows + 1]string{...}`: the formatter gave an
array type's length a subscript's depth where go/printer prints it with `p.expr`,
at depth 1, a comment in the code calling it "a subscript position". The sources a
user keeps are the formatter's corpus as much as the run cases are.
The fault had a second member the fix did not reach, and the fuzzer found it on
its first board sweep: a part written for the shape (genPairs: functions of a
64-bit parameter and then others, handed an operation first, directly, through a
function value, an interface, a variadic call and a receiver) failed `pairs` on
seven of the first ninety-three seeds and was refused by the backend on seven
more, every one passing on the host. A checked build calls a function value
through its nil check, `ogo_nil_..(cb)(...)`, a pointer a CALL returns, and there
the target's C compiler passes the HIGH word of every 64-bit operation wrong -- in
the last place too, where the first fix left it, and with a single parameter,
`c1(m*3)` -- and refuses a 64-bit constant outright. In every release:
`cb(m, 30, m*3)` was 110104252 for 868 under v0.56.0. A call through a function
value binds every 64-bit operation and constant now (valueCallArgC). The reproducer
written for it first printed right, its callee reading only the low word of the
argument the fault garbles: **a callee in a reproducer reads every word of what it
is handed**. And the part had been asked to fail before it was believed -- built by
the compiler before the first fix it failed or was refused on every seed carrying
it -- which says it can see the fault it was written for and nothing of what else
it can see: **a fuzzer part written for one fault is run on the board before its
fix is called whole**.
The same evening the row was swept on its other side, and the fix was not whole
after all. Through a pointer a call returns, a 64-bit argument arrives wrong
unless it is READ from storage -- a widening conversion, `cv(int64(i32))`, and a
call's result, `cv(id(3))`, as well as an operation, measured on the board, where
v0.56.1, released that afternoon, had bound only operations and constants -- and a
64-bit RESULT of such a call is read as one word in an operation, `w(x) + 1`, a
refusal. Every 64-bit argument there that is no name is bound now
(valueCallArgC), and so is a result read in an operation (valueResultC). The fuzzer
part, extended to those shapes, failed on its first host run, and not for them: a
wide constant beside an argument that does something, `take(1<<40, side())`, was
bound at the type it defaults to, `int`, when the call bound its arguments in order
-- 1 for 1099511627777, in every release, on the host as on the board (hoistArgs).
The one path that binds every argument had never been handed a constant wider than
an int beside an effect. **A row is swept on both sides, what goes in and what
comes back, before its fix is released**; **a fuzzer part widened to the shapes
next to the fault finds the faults next to it**.
That night a domain program of fixed-point signal processing (dom51: a Q32.32
type, a biquad, a CIC decimator, Goertzel detectors, a PID loop over a plant, a
statistics accumulator, every intermediate an int64) met the fault's last member
on its first build for the target: `(int64(num) << 32) / int64(den)`, a Q32.32
division as Go programs write it, refused by `ogo build` over the backend's
"Unable to widen function result". pairArg binds a shift by 32 handed to a call of
the PROGRAM's; this one was handed to `ogo_div_int64_t`, the emitter's own, and a
sweep of the shift through the helpers found every one of them warning -- a
remainder, a guarded shift, min and max, a conversion to a float, a print, a send,
an append, a division assigned -- in any place, alone included. The code was
right (the program built past the warning printed Go's values on a P2-EDGE), so
the fault was loud; the cure was to stop writing the shape the backend misreads
at all, the shift spelled as the call of an inline helper that the backend
reduces to the same two moves (shl32C), rather than to bind it at a dozen sites.
**A backend fault in a call is a row of every call the C makes, the emitter's own
helpers among them**; **where the backend misreads a spelling everywhere it
stands, the spelling is changed where it is written, not bound where it is
used**. The program was otherwise right on the board the first time, its 64-bit
rows (operations before floats, through function values, interfaces, variadic,
deferred and started calls, sends, multi-results, `MinInt64 / -1`, shifts past 64)
matching Go, the fixes of the day holding. Printing `string(b)` of a byte slice is
refused as documented; `%s` of the slice itself is the spelling that needs no
copy, in Go as here.
The same night a switch on an integer whose every case is a constant became a C
switch (switchCaseLabels), asked for by another project that had seen the chain of
compares in the C and measured on p2-11's emulator, whose decoding is such switches.
The backend dispatches a dense one through a table, `fle` to bound the index and
`jmprel` into a row of jumps, and a sparse one through compares; its switch on a
64-bit value is unbounded and hangs the board (doc/switch-64-bit-tag.c), so those
stay chains. The emulator came out where it was: its benchmark 0.3% faster, the
mean of its 51 instruction shapes 0.2%, and the shapes spread from 18% faster
(`BCS` not taken, deep in its chain) to 5.5% slower (`SOB`, first in its own) --
the table's two taken jumps, each a refill of the FIFO in hub execution, against a
first case's one compare. The emulator's switches were ordered by a profile, "the
ones that come most often are asked for first", which is a measure of the chain and
not of the table; a hybrid testing the first clause before the table won the first
cases back and lost the rest, its mean -0.3%. The plain switch stayed for what Go's
own compiler does (cmd/compile/internal/walk/switch.go sorts constant cases and
dispatches through a table or a binary search), which makes order no cost, and for
the fallthrough it no longer copies. And the journal had it the other way round:
item (3) of A PROGRAM OF SIZE (2026-09-27) calls a switch's chain of compares the
backend's, a fact programs are written against -- it was the emitter's, and the
emulator had been written against it. **A speedup is measured shape by shape on the
program that asked for it: a mean hides who pays**; **a source ordered for one
lowering is a measure of that lowering, not of the one replacing it**; **a cost
written down as the backend's is checked against the C the emitter writes**.
The suite found a gain nobody measured for:
TestBuildInlineFallback's program, thirty-two marked helpers called from the arms
of one switch, outgrew a cog because the backend gives no register back between the
arms of a chain, and fits as a C switch, whose arms it does give them back between;
the test writes its arms as a switch with no tag now, a chain still. And the board
sweep of the changed seeds found the gain run the other way: seeds 26, 72 and 73
fitted a cog before and outgrew it with C switches, main holding fifteen locals more
than it had as chains. The fallback that keeps a program from failing to build for
having been made faster had one step, the marks; it is a list now (compileMarked,
plainerC), the switches as chains first and then without the marks, each tried only
where the one before outgrew and skipped where its C is the C tried, and the three
seeds build to the binaries they built to before. Seed 73 is the fallback's test:
it outgrew with its marks before, and the one step left it unmarked and still
switched, over the limit. **A change that saves registers in one function is asked
what it costs in another, and a fallback with one step is asked what a second
change needs of it.**
The fuzzer had been asked nothing the new lowering changed: genSwitchStmt's switch
is on an int, its cases the tag and the three values after it, one clause with a
body and none falling through -- the C switch's smallest table and none of its
labels, falls or placements. A part of its own was written the next morning
(genSwitches, swRand): tags of every integer width and both signs, a defined type's
constants, a tag shifted, masked, xored or calling, cases next to the tag, far from
it and at the ends of the type, a default first, between and last, fallthrough into
the clause written next and out of a default, a break inside a clause, a switch in
one, a switch in a loop continued and broken out of by its label. What it computes
was run as Go first -- the generated programs are Go but for a Builder, and all 50
of seeds 1-80 that Go builds and that carry the part print OctoSmith OK under Go --
and then asked to fail: a compiler that writes a break where a clause falls through
fails 24 of the 47 seeds of 1-60 carrying it, one that writes the default last 12,
and no seed without the part fails under either. **A generator's model of a
statement is held to Go before it is held to the compiler.** On the board the part found what
the host could not: of the 140 seeds of 1-200 carrying it, 127 passed, 10 outgrew a
cog as they had before, and three were killed by the sweep's cap of fifteen minutes,
where the compiler before the C switch built the same programs in one to five
seconds. Each came down to one switch of an int32 whose cases lay further apart
than MaxInt32 -- a cluster near 152696 with 2147483647 and -1585330326 among them --
and that to the backend's sort of the cases, `return a->val - b->val` in
frontends/case.c, a difference that overflows, so the order the sort is handed
contradicts itself and the transpiled qsort runs on without end
(doc/switch-case-span-overflow.c). Such a switch is a chain now. The table the
backend builds next reads the first case and the last as the least and the
greatest, so a native build, whose sort may return, could build a wrong table from
the same switch. **A build the sweep's cap killed is built by the compiler before
the change before it is called slow.**
The fuzzer's arithmetic had a rule nobody had written down as one: the VM's
operators refuse what C leaves undefined -- an int that overflows, the most negative
value over -1, a shift by a count outside the width, a negative value shifted left
-- and fall back to XOR, each with a comment that the emitter never emits such a
form. Emitting exactly those is the emitter's business, Go defining every one, and
so the guards it writes for them -- ogo_shl_T, ogo_div_T, ogo_nonzero -- had never
been reached by a generated program. A part of its own (genWraps, wrRand,
2026-10-17) writes them: overflow at every integer type and int among them, the
most negative value over -1 through variables, constants and calls, shifts by
counts of every integer type at the width and past it, truncating and extending
conversions, each assigned through a local, a package variable, an element at a
constant index and at a calling one and a pointer, and the comparisons that test
for an overflow. What it computes is Go's own arithmetic in Go, held to Go first:
the 150 seeds of 1-300 that carry it and that Go builds print OctoSmith OK under Go.
Asked to fail, it did: a compiler whose shift helpers ignore the width fails 33 of
the 64 seeds of 1-100 carrying the part, one whose division forgets the most
negative value over -1 traps in 33, and none of the 36 without the part fails under
either.
On the host oracle 11 of the 255 seeds of 1-400 carrying it failed, every one at a
shift assigned through a pointer, `*wp1 <<= wrKU16b_1`: the statement writing `*p
op= v` set the target's type only for a target without a star, and the guarded
form, given no type to name a helper by, fell back to C's own `<<=` -- on the board
a count of 32 or more taken modulo 32. Through a field of the pointee the type was
known, as it was in every other target form. Two probes of the same row, written by
hand beside the part, found two more: a uint64 count of 2^63 or more was handed to
the helper's int64_t and panicked as negative, and a division assigned to an
unsigned integer had no check of its divisor at all -- a signed one's lives in its
helper, an unsigned one has no helper, and `z /= d` went out as written: 255 on the
board for a uint8 divided by zero, where `z / d` panicked. **A fuzzer that keeps to
what C defines never reaches a guard the emitter writes for what C does not: the
oracle's arithmetic is the language's.**
On the board the part found what the host could not: of 201 seeds carrying it, 179
passed, 17 outgrew a cog, and five failed its checksum, each at a uint32 or a uint
divided by 4294967295 or 4294967294 -- `wrAUn_1[wrIdx_1(0)] /= WrMaxUn_1`, `(wrU32b_1
/ 4294967295)` -- found by printing the running value after each statement on the
board beside the generator's. In C alone the board printed 4294967291 for `5 /
0xffffffff` and 2 for `5 / 0xfffffffe`, and CompileDiv in outasm.c says why: its
fast path takes an immediate that is a power of two or the negative of one before
it asks whether the division is signed, and an immediate is an int32_t, so every
unsigned divisor 2^32 - 2^k is -2^k to it -- a NEG, a shift right by k, an AND with
2^k - 1 (doc/udiv-negative-power.c). It is the backend's second misreading of an
unsigned constant in a day: the case sort of switch-case-span-overflow.c holds a
case past MaxInt32 as the same int32_t. Such a division is written as the compare
it comes to, a quotient by a divisor of 2^31 or more being 0 or 1. **An unsigned
constant past INT32_MAX is a negative number to the backend: every place it reads a
constant's value is asked of one.**
Three days on, the next board sweep (seeds 9001-9500: 438 passed, 61 outgrew a cog)
found the same misreading one word wider, in the emitter's own fold. Seed 9051 failed
the part's checksum at `wrU64c_1 % WrMaxU64_1`, a uint64 by the largest uint64, and
so did the host, whose oracle corpus no seed carrying it is in. The emitter folds a
constant to an int64 and holds a uint64 past the int64 range by its bits, so 1<<64 -
1 is -1 there, and the remainder by 1 or -1, which is written as the multiplication
by zero it is (the target answers x), wrote `x * 0`: 0 where Go has x, through every
spelling of the value with a name in it, `math.MaxUint64` and an untyped `1<<64 - 1`
among them. A -1 in an unsigned type is that value, and the rewrite asks the
remainder's type now (remByOne). The row, the uint64 constants past MaxInt64 under
every operator, both ways round, compound and shifted, printed Go's 465 lines on
the board and led to the next shape: the checker held a count of a TYPED constant to
a uint's range, which Go asks only of an untyped one, so `x >> M` was refused where
Go has 0; let through, the guarded shift took its bits as an int64's -1 and panicked
"negative shift amount" (shiftCountU64 hands it to the helper of 64 unsigned bits).
The row's next column, the
same constants as sub-expressions in every position a value goes -- operands,
initializers, elements, fields, returns, cases, conversions, arguments -- found the
argument: a constant handed to a 64-bit parameter is spelled at its width
(wideConstArg) with the int64 fold's value, so `f(M / 3)` passed 0, `f(M % 7)` the
largest uint64; it is folded at the parameter's type now (constIntValueIn), as an
initializer always was. **An unsigned constant past INT64_MAX is a negative number to the emitter's fold: a
decision taken on a folded value's sign, or on its being -1, asks the type it is
of.** **A rule written for an untyped constant asks first whether the constant is
typed.**
**AN ARRAY RESULT IS A ROW** (2026-09-23). A call returning an array is a STATEMENT in
C -- the caller hands the callee storage to write -- so every position one stands in
has to supply that storage, and one probe after another the same afternoon found
positions that did not: a return copied its operand after the defers had run
(silent: `return ga` returned what a deferred write left); a call whose value nobody
reads was refused, or -- through a chain, deferred, on a cog -- sent without the out
parameter, which the target only warned about while writing the result through the
next argument; an interface's slot refused one outright; a deferred or started
call's argument refused one. And the deepest, the ORDER: the storage is bound ahead
of the statement, so the call ran ahead of every value the statement evaluated
before it -- in a call's arguments, a print's, a return list, a deferred call's and a
goroutine's -- because the TYPING walk bound it as it typed it, and the lists that
bind their values in order (hoistArgs, a defer's captures, a go statement's slots)
left it to a path that bound it first. **A walk that answers a question must not
change the program**: `arrayResultCallSteps` types without binding, and binding
happens once, where the value is emitted. The same sweep found a
return with a defer storing its named results one after another, `return b, a`
returning 2, 2 for every type: a list of stores is a simultaneous assignment, which
`emitSimultaneous` knew and the return did not (`returnValueStands`).
A RECEIVER is a position too (2026-09-24), found by two domain programs -- a bitset on
`type Set [4]uint32` and 3x3 matrices on `type Mat [3][3]float64`: `mk(5).Count()`
and `rot.Mul(rot).Mul(rot)` were refused in every position, the chain walks binding
a call's array result where steps INDEX it and not where a method is called on it
(`arrayOutCallC`, `chainResultCur`). Making that writable made `mkA().Put(1)`, a
POINTER method on the call's value, compile -- and the rule was nowhere:
`mka()[0].Set(1)` and `mkw().p.Set(1)` had compiled all along, calling the method on
the emitter's temporary (`callChainWalk`, which types every call of a chain now,
not only the last).
A MULTIPLE ASSIGNMENT was a position nobody wrote one into until 2026-10-07, when a
domain program -- SHA-256 with HMAC beside 2^256 arithmetic on eight limbs, three
packages, the published vectors as its oracle -- wrote `a, b := d.Sum(),
sha256.Of(p)` and `x, y = u256.From(0), u256.From(1)`: "cannot infer the type of a
value in a multiple assignment", with no position, for any call returning an array,
in one package as in two (emitValueList binds it into a temporary in its turn, as
emitDiscard does). The list declaration beside it, `var p, q [2]int = mk(1), mk(2)`,
was "not supported yet" where the two lines it stands for built (emitVarList is the
single declaration name by name for an array type). The program then matched Go on
the host and the board, a million 'a's hashed on another cog in 90 s. Its 1,500
mutants had three rows taken: a destructured call's result of no Kind into a
target of another category or another array, asked only against a target of a
Kind (kindlessTargetOf, otherKindless; a `:=` assigning an existing name asks
checkResultsAssign too, and two defined types are told apart by their declarations
past any alias, definedDeclOf); a TYPED float constant as an array or a make
length, the whole-float rule for an untyped one having taken it (arrayBound,
checkMakeBounds); and a SLICE literal, which litOrConvType typed as nothing -- an
array literal had a type and a slice literal none, so a range value over one was
asked nothing. One cell refuses where gc takes it: `1 << F` for a typed float
constant F of whole value, which go/types checks for an integer type only where
the count is not a constant -- the spec's words refuse it, and so does this.
Its valid mutants, run against Go, showed one order of ours: `result{j.id, d.Sum(),
d.Blocks}` with Sum a pointer method read d.Blocks before Sum ran. A call filling an
ARRAY element runs after the whole literal (its litFixup), so bindLitValues binds
it in its turn wherever a value after it reads anything, even as the last value
that does something. Probing the row found the literal itself refused as a value,
`take(R{1, la})`, `R{1, la}.s[1]`, "bind the literal to a variable first": the
expression path renders a struct literal with an owner for its copies once, and
where it collected some it is a temporary declared ahead with the copies after it
(hoistStructLit for the paths that hoisted a literal already). And the OWNER
leaked: a declaration captured the copies of any literal anywhere in its
initializer, `x := take(R{5, la})` writing `memcpy(x.s, ...)` for an int x, and so
did a literal's element rendering a call -- emitVarDeclInit captures only for the
literal itself or its address, as pkgInitAssign did, and notLitOwner clears the
owner for an element that is no literal. **An owner of deferred work is the
storage the literal fills, not whatever is being rendered when it is found.**
A DSP program the same day (dom32: a Q15 radix-2 FFT of 64 points, scaled at every
stage, windowed, its peaks found, a round trip through the inverse on another cog,
a Goertzel detector beside it; three packages) matched Go on the host and the board
once its Peaks took the caller's buffer -- a slice of a local returned is refused by
design. Its 1,500 mutants had two rows taken: a header's step, `for ...; i <<= true`,
`if x >>= f; ...`, asked nothing of a shift's count or a division's constant zero
divisor, the statement form's checks living in the statement path alone
(checkShiftAssignCount, asked by checkPostOp too); and an element store into a
numeric constant, `K[0] = 1`, asked nothing (checkNonValueTargetHead read a
selector only). Its 237 accepted mutants matched Go but for the panic's wording,
on the host and on the board. A CAN codec the same day (dom33: CRC-15, bit
stuffing, standard and extended identifiers, a flipped bit detected, arbitration,
the decoder on another cog) matched Go on the host and the board once its errors
were package sentinels -- `d.err = &Error{...}` keeps a literal's address past its
frame, refused by design -- and its 1,500 mutants had nothing taken. An audit of
specs.go and the README against the compiler the same evening found five stale
notes (ranging a channel and close are in the language; an array beside another
result, a select's send to a call's channel and `bytes`/`unsafe` work), and one
listed limitation worth closing: a call returning an array in an append, a send, a
select's send and a store through a pointer was refused -- arrayCallTemp writes it
into a temporary ahead of the statement, arraySourceC answering for a call through
it. **A limitation listed for users is checked against the compiler like any other
note**: three of the README's had been closed weeks before.
A second FFT (dom34: four packages, the transform a method of a pointer to a frame
array, the frames sent by value to a worker cog and the results back as a struct
holding an array of peaks) matched Go on the host and the board. Its 1,500 mutants
had one taken, `q15.Half(a, b)` of a constant, and its row was whole: another
package's variable or constant CALLED, `lib.V(1)`, was asked nothing in any
position, a function variable's arguments neither, where one package refused both
-- checkQualifiedRef handled a function, a type and a member of a variable, and
not the variable itself (varHoldsNoFunc is the local rule's, an interface written
out added to it). Its 1,200 valid-keeping mutants found the other: a constant
divided by a constant zero, `fft.N/0`, and with it `_ = 64 / 0` in one package, was
taken outside a constant declaration and an array length -- the binary rule had
left a constant dividend to the folder, whose reports stand only there
(constOverConstZero). Their 1,189 mutants both compilers accept matched Go but for
races the mutations made. Two of its refused mutants were a loud gap, `%d` of a
struct, which every verb but %v was: the spec printers of %v under a width
(needStructSpecPrint) keep a verb other than %v per field now, '+' a sign there,
a byte row as one text, String() asked only under fmt's verbs for it -- and a field
of a defined type had been handed to the scalar printer by that type, so `%5v` of
one was "%v wants an integer, not R" (emitValueSpec passes the type underneath). A
sweep of ten struct shapes under fourteen verbs and seven specs, 980 programs
against Go, had 407 match and none differ; the refusals are a field the verb does
not suit (fmt's `%!d(...)`, refused by design), '#' (Go-syntax %#v among them), a
float under %x or %b, and an exported String() field under the text verbs.
The board sweep of fuzzer seeds 5501-6000 the same day, with 6586c9d -- 456 passing
(five on a second load, the loader's), 43 outgrowing a cog -- found a SILENT backend
fault in seed 5849 ("negative shift amount" on the board, OK on the host): a
cast to a 64-bit type of a 32-bit UNSIGNED expression with a zero constant on its
left, `(int64_t)(0u + u)` and any operator, writes no high word -- the shift count
of `x << ((28 &^ 28) + (55 >> g))` was folded to `0u + ...` and widened for the
helper -- and `int64(0 - v)` of a uint32 printed garbage, in every release
(doc/widen-zero-plus-unsigned.c). Bounded on the board over 180 shapes first: a
zero on the right, an int, a narrower unsigned, a variable, a call and every
implicit conversion are right, and so is a cast to uint32_t first, which the emitter
writes now wherever it widens such an expression (widenU32: the conversion, the
int-to-float helper's operand, a shift's count). 422 corpus programs gained the
inner cast and all build to byte-identical binaries, so the price is nothing; none
of them had been hit. Recorded among the faults pending upstream. A conversion sweep
beside it, 11 integer types to 12 types over 17 expression shapes (396 lines),
matched Go on the board with the fix and had 27 lines wrong without it, all from
uint32, uint or uintptr to int64, uint64 or float32.
No generated program had WIDENED an expression, so the fuzzer found the row only
through a shift count's fold: genWideFold folds the high word of a narrower block's
fold expression converted to int64 or uint64, `int(uint64(0 + e) >> 32)`, a zero on
its left three times in four, drawing from its own source (wideRand) so the rest of
each seed's program is what it was. Its first board run, with the pre-fix compiler
to see it catch the zero-left fault, failed 4 of 20 seeds -- and failed the same 4
with the fix: a SECOND silent fault, `(uint64_t)x >> 32` of any value of 32 bits or
fewer, whose result the backend reads from a register nothing writes, `mov result1,
_var02` in the listing (doc/uint64-widened-shift-32.c). Every other count goes
through __system___int64_shr and is right, an int64's through __system___int64_sar,
and so is the high word of a computed value, `((uint64_t)a * (uint64_t)b) >> 32`;
`uint64(x) >> 32` of a uint32 printed 4052137992 for Go's 0. The emitter writes the
value without the shift (wideShift32C): zero, x evaluated, or the sign word of a
signed x. **A run that reads a register nothing wrote can look right by luck: the
listing is the measure, and a C harness passing a constant after a 64-bit argument
is a second fault of its own** -- the first reductions here judged by `chku(..., e,
0ULL)` and were misled. Seeds 1-2000 on the host shim with the new generator: clean;
on a P2-EDGE with c73d569, seeds 1-200 192 passing and 8 outgrowing a cog, and
6001-6500 450 passing and 50 outgrowing, none failing (six loads that timed out or
could not write the port passed on a second). The next day a CROSS-conversion fold
beside it (genCrossFold, convRand): the fold expression converted to another sized
kind, half the time with an operation in it, the high word too at 64 bits -- the
fuzzer had converted to int and to the 64-bit kinds only. Seeds 1-2000 on the host
shim: clean; 1-200 on a P2-EDGE with ee4168c, 192 passing (three on a second load)
and 8 outgrowing a cog, none failing; 6501-7000 the same way, 461 passing (seven on
a second load), 38 outgrowing and ONE failing, seed 6978, "Call Count Failure" on
the board alone and passing `--no-inline`: a SILENT backend fault. The CORDIC
reordering pass (OptimizeCORDIC, -O1) moves a block down past a QMUL taking a
CONDITIONAL move for a definition of its register, so a max's `if_be mov result1,
#69 ; mov t, result1` went below code that overwrote result1, and a value computed
before a multiplication read as one computed after it -- here the guard of an
inlined call, which then ran once more (doc/cordic-reorder-conditional-move.c, d
119 for 142; it needs inlined code on both sides, which the emitter's marks give).
A two-line fix in FindBlockForReorderingDownward -- only an unconditional write
meets a dependency, a conditional one adds its dst as one -- printed 142 on the
board natively and is carried since the same day (the regeneration of 2026-10-08,
under Code generation). Seeds 7001-7500 on a P2-EDGE with 15fa698 (2026-10-11, the
generator unchanged): 454 passing (eight on a second load), 46 outgrowing a cog,
none failing, warned about or refused by the backend. Seeds 7501-8000 with be2f790
the same way: 446 passing (four on a second load), 54 outgrowing, none failing. Seeds
8001-8500 with 67448ad: 457 passing (four on a second load), 43 outgrowing, none
failing.
A parenthesised head, `(uint64(x)) >> 32`, was the rewrite's first miss
(unparenExpr). And the family is bounded on the board: a value widened and then
compared, masked, added, multiplied, or shifted by any other count is right, and so
are `uint64(hi)<<32 | uint64(lo)` and a matrix of 64-bit expressions narrowed to
every type (192 lines against Go).
A Reed-Solomon codec the same day (dom35: GF(2^8) by log/exp tables, polynomials as
a struct of an array and a length passed by value, Berlekamp-Massey, Chien, Forney,
the decoder on another cog) matched Go on the host and the board once written as the
target wants -- no closure over a local, no runtime concatenation, `%s` of a byte
slice for `string(b)` -- and two of those refusals named no position, `emit: string
concatenation ... needs allocation` (five e.fail sites, failAt now). Its 1,500
mutants had 14 taken, two rows: one call's several results into a FIELD, an ELEMENT
or a POINTEE, `v.pos, v.n, v.err = rs.Correct(...)`, were asked nothing, a bare name
being the only target checkResultsAssign asked (walkedTargets, checkResultInto: Kind
into Kind with defined types told apart, Kind into category and back, an interface
into what is none), and a bare variable of a struct type took a number; and
`poly.Rem(x).Reverse()` with an argument dropped was taken, checkQualifiedRef
returning at the member it reached before asking the call. Its 1,200 valid-keeping
mutants found a TYPE no storage can hold: `[2147483647]uint8` beside an int, which
Go's own compiler cannot lay out, built here without a word, and so did `[1 <<
30]uint32` -- the backend sizes a type in 32-bit arithmetic, 4 GB is 0 bytes and a
frame past 2 GB is negative, `add ptra, ##-1073741808`, which the stack reader's
pattern skipped. A type of more than 1 GB is refused where it is written
(checkTypeSize, typeMinBytes: a lower bound, 0 for what is not resolved yet), and a
negative frame reads as larger than Hub RAM. **A probe that makes the backend lay
out a gigabyte of data costs the machine**: one such build wrote a 1 GB image, and
the user asked about the load the same hour: the dev machine also hosts the builder
VMs, so a batch runs at `xargs -P 4` at most, and not beside the full suite.
A fixed-point library (2026-10-08, dom36: Q16.16 with a software CORDIC for sin,
cos and atan2, a bit-by-bit sqrt over uint64, log2 and exp2, and a resolver's
angle-tracking loop on a second cog behind channels of structs; three packages)
matched Go on the host and the board, checked and unchecked. Its 1,500 mutants
had one false refusal and one row taken. `One / 1e3` for a typed integer One was
"constant 65.536 truncated": Go converts the untyped operand to the typed one's
type before the operation, and foldBinary asked only whether it overflowed; the
emitter's exact fold (foldValSeq, constNodeType) had the same rule missing, so an
array length `[One / 1e4]int` was "unsupported type" -- and `const k = One * 2.5`,
whole at the end, was taken. And a method of a defined type over a Kind called on
an INTERFACE method's result, `f.Eval(2).Put(b)`, was "type int32 has no method
Put" (methodSingleResultName asked the variable's type's own methods, which an
interface's are not; callResults knows them); across packages its arguments were
asked as an operand only, callChainWalk stopping at a method of another package's
type -- a statement, a defer and a typed declaration took a `[]bool` for a
`[]byte` (the walk goes on from the variable now, the first call left to
checkImportedMethodArgs). Its valid mutants found the printf ORDER: a printf of
ONE argument wrote the format's text before evaluating it, emitPrintf having
copied println's "a single argument has nothing written before it" --
`printf("got %d\n", <-ch)` wrote "got " and waited mid-line, the hang-shaped
interleaving the several-argument hoist exists for. A Czech text program beside it
(dom37: UTF-8 runes, word wrap and justification by rune count, a dictionary
collation with "ch" a letter of its own, two packages) matched Go on the host and
the board, and its first draft found a hole by being idiomatic Go:
`coll.Sort(coll.Strs(ws))`, sort.Sort's shape, reached C -- a value MADE by a
conversion, a call or a literal into an interface was refused only for a type of
this package over a Kind (madeDefinedValue: any defined type that is no pointer
and no interface, any chain ending in a call, another package's literal).
`ss := coll.Strs(ws); coll.Sort(&ss)` is the spelling here. Its 2,700 mutants had
nothing else taken. Nets for the false refusals: 6,719 probe programs of the
earlier rounds, HEAD's verdict against the tree's, none moved; 5,366 mutants both
compilers accepted, all still accepted; the corpus changed in four printf programs
only. **A domain program written as Go is written finds what one written for this
compiler does not**: the conversion into an interface was the commonest sort idiom
there is, and every domain program before had passed `&x`.
An outside review of the language design (2026-10-08, kept out of git) led to two
changes the user asked for. The Builder's writes return Go's strings.Builder
results, (int, error) and error, a write that does not fit answering "short write"
(builderHelpersC; the C types of `error` and the pair are minted in needBuilder,
so a program with no Builder carries neither; the checker's answer is
builderResults, read by callResults and zeroResultCall). And a select of two
clauses or more starts its tests after the clause it chose last (a try phase over
a per-site counter, ogo_selrotN, then the arm of the clause chosen, so a break in
a body still leaves the select): measured on a P2-EDGE, two busy channels gave
1000 of 1000 values to the first clause in source order, 500 of each since -- the
host's threads had shared them fairly all along, so only the board showed it.
Its implementation claims were checked first: three were stale notes, fixed
(c41a47b). **A review's claim about the compiler is probed before it is answered:
a note it read may be months behind the code.** Its smaller items came next. A
channel of receive-only channels is written as Go writes it, `chan (<-chan T)`,
`chan<- <-chan T` and `<-chan (<-chan T)`: an arrow after "chan" is always the
channel's own, so the element after it may begin with one (ArrowElemType), and an
element may be parenthesised after any channel's keyword or arrow (ChanElemType's
"(" Type ")"), egg's ambiguities still 10. The parentheses are the parser's alone:
`it` hands a semantic reader the Type inside them, and the formatter and the token
spans read `itRaw`. Factor's "chan" took Type, so `(chan<- int)(c)` was a syntax
error and is the emitter's loud "not supported yet" now, as `(chan int)(c)` was.
Writing the forms found an older row: a channel RECEIVED from a channel of channels
had no type node, so `c := <-pipe; c <- 1` for a receive-only element, `close(c)` and
`var d chan int = <-pipe` were taken, a named element too (exprChanTypeNode answers
a receive now; 34 programs agree with Go). A goroutine that recurses is refused
without --gostack (compileSized, goRecurse): its slot was the default 256 longs and
the fence spoke only at its end. The lock rule was measured before it was written
into specs.go: a record of three words under p2.TryLock and p2.Unlock, written by
one cog and read 2000 times by another, torn 0 times on the board and 53 times
without the lock, and the listing keeps every write between locktry and lockrel
(TestBuildLockedRecord). `%T` of a directional channel printed it both ways,
`chan int` for a `chan<- int`, the C type having no direction: the checker records
each level's for a format's argument (noteChanTDirs, chanTDirs) and the emitter
spells it (chanTypeNameForT). And a select's send clause on a closed channel
panicked on entering the select whatever else was ready, its offer asking on the
way in, where Go's is a ready clause, chosen among the others -- 504 of 1000 Go runs
panicked beside a ready receive: the standing offer's clause asks in its turn now
(ogo_chan_sendclosed), as the gated one's trysend already did.

**AN INTERFACE WRITTEN OUT IS A TYPE** (2026-10-11). `case interface{ Unwrap()
error }:`, Go's errors.Is spelling, was a syntax error: a case is an Expression and
Factor had no InterfaceType. Factor and HeaderFactor take `InterfaceType [
CallSuffix [ FactorSuffix ] ]` now (egg's ambiguities still 10); the checker reads
the case (caseIfaceLit, bound at the type written by typedVar) and the emitter
mints its anonymous type (caseIfaceC, anonInterfaceType), so the case was an
afternoon. The row behind it was not: every interface rule asks by NAME --
interfaceMethodsNamed, implements, checkImplements -- and a type written out has
none, so a value going into one was asked nothing in any position, a value OF one
was asked nothing either, nor were its methods' calls or a type switch's cases on
one. `var v interface{ Code() uint32 } = &e` for a `Code() int` built for the target
in silence, as did `interface{ Code() }`; a missing method and a value where a
pointer is held were the emitter's, in C's names. A written-out interface has a
name now, Go's spelling, `interface{Code() int; Error() string}` (ifaceLitName),
recorded with its type and scope where it is spelled (File.ifaceLits) and resolved
by interfaceMethodsNamed, so each rule asking by name asks it -- handed over at the
store sites only (ifaceTypeName, varIfaceLit: a declaration, an assignment, an
argument, a return, a field, an element, an append, a send, a comparison) and NOT by
typeNodeString, which every comparison of two types asks, so no other rule's verdict
moved. Method calls on one (checkMethodCall, callResults, the walk's method step,
checkCallResultMethod), a comma-ok variable of one (assertedLit) and a type switch
on one (typeSwitchIface, the default clause's binding). Three grids against Go, 238
programs, agree: 132 values into one (37 taken before), 66 type switches on one (12
taken and 12 valid refused), 40 method calls (12 taken). The conversion
`interface{ M() }(x)` parses with the case and is refused by the checker as not
supported yet (reportIfaceLitValue): every reader of a conversion finds one by its
callee's NAME (directCall, convChainHead, the lifetime readers), which this has
none of; it crashed the constant folder until the folder took InterfaceType.
**A rule asked by name is a row of every type that has none.**

**A CALL'S RESULTS FORWARDED WHOLE ARE A ROW** (2026-10-11, found by a domain
program -- a record store of CRC-checked pages with typed errors, a command parser
and the two on cogs behind buffered channels, classified by errors.Is, errors.As and
written-out interface cases, three packages, matching Go on the host and the board).
Its 1,500 mutants had two taken: a type switch's operand named bare was noted by no
read (checkTypeSwitchOperand asks noteRef now), so a clause declaring that name had
its unused variable counted used by NAME, the fallback for a token nothing resolved;
and a call's result of a Kind into an interface target of a destructuring
assignment was asked nothing in any target shape (checkResultIntoIface, from
checkResultInto and the bare-variable branch of checkResultsAssign). Its 985 valid
mutants matched Go but for prints of two cogs interleaving. Running the valid twin
of the second row found the emitter storing a pointer result into an interface's two
words, `e = _ogo_t0._0`, for every target, `take(mk())` and `return mk()` alike --
loud, and valid Go: widenValC builds the value, a concrete pointer beside its table
or another interface rebound, for emitStore (storeTargetCType), widenForwarded and
emitWidenedForward. And probing what the widening newly let compile showed a
SILENT hole older than all of it: the forwarded-argument path in emitCallArgs
returned before checkCrossArgs and checkIntoArgs, so `keepP(id2(&l))` kept the
local's address in a package variable with no word -- checkForwardedIn asks each
result that can carry a reference against the parameter it fills (which carries what
the call hands back is unknown, so each may). The summaries mapped the forwarded
call to parameter 0 (fwdArgs spreads it over the positions, owned by nothing
nameable). And beside it a model gap: a parameter held as a PART of an argument --
a literal's element, `keepC([]*E{p})`, a value packed into a variadic parameter,
`keepV(p)` -- went to the callee's parameter as the parameter itself, so a callee
keeping its parameter's CONTENTS kept nothing of the caller's; crossEdge.part maps
those contents onto the caller's parameter (partEdges; a spread, `keepV(xs...)`,
is told by the token after the last argument). Both in v0.54.0. **A shape that
newly compiles is asked every lifetime question**: the C compiler's refusal had
been hiding that none was asked. `defer f(g())` and `go f(g())` of a g of several
results came the same day: captureForwarded binds g where the defer stands and
captures each result as the parameter it fills (deferArg.text), the replay passing
them together (emitCallArgs), a literal's path too; the go statement gives it a slot
per result and stores them widened. checkCrossArgs routes a forwarded list to
checkForwardedIn, which checkDeferLeaks reaches. A deferred PRINT of one first
printed the first capture alone (the host's -Werror caught it as an unused one);
print and println of one came the next day, plain and deferred
(emitPrintForwarded: the call bound and its fields handed to the printers as the
hoisted arguments, hoistedArg, which every printer asks before the expression; the
replay printing the captures), printf of one refused -- its format would be the
call's first result. And a call of several results beside other arguments is the checker's
refusal now (checkCallArgs asks multiValueOperandErr), the emitter's own in a
literal's element, a send or an index carrying a position.
A maze program the next round (dom41: Kruskal's algorithm over a union-find of
int16 parents, walls as Dir bits of an iota group, A* over a binary heap of structs
in a fixed array with sentinel errors, BFS on another cog; three packages) matched
Go on the host and the board at the first try. Its 1,500 mutants had two taken,
each a row: a NAMED untyped rune constant was an integer to the checker -- constVal
carried no class, a constant.Int being UntypedInt -- so `const H = 'c'; x := H`,
`x := W * H` and `x := H << 2` were ints and took one (constVal.isRune: a rune
literal sets it and sameTypeAs carries it, Go's integer-beside-rune and the shift's
left operand); and an address as a header's assignment target, `for ...; &x = i`
and the for, if and switch inits (checkForPost, addrTargetErr). The C had typed the
constants right all along -- `%T` printed int32 -- so only the checker was wrong.
Its 1,065 valid mutants matched Go but for panics alike and races the mutations
made. Left: `*&x = v` is a syntax error, the target's grammar taking no `&` after a
star, where Go takes it.
A synthesizer the round after (dom42: phase-accumulator oscillators behind an
interface over an embedded base -- a quarter-wave sine table, a square, LFSR noise
-- ADSR envelopes as a state machine in Q15, saturating int16 mixing, the score
rendered on another cog into a buffered channel of 64-sample blocks; three
packages) matched Go on the host and the board once its own race was gone (main
read the envelopes' states while the cog wrote them; the block carries a snapshot
now). Its 1,500 mutants had two rows taken: a range over a bool CONSTANT
(checkRangeable asked a variable's Kind only), and a variable ranged out of a
channel typed by its element's name alone -- `b.n` read, `range b.samples` declaring
nothing (inferredType from the channel's written element now, for a channel named
here). Its 1,039 valid mutants matched Go but for prints of two cogs interleaving.
The valid mutants of dom40 and dom41, 2,042 that built, were run on the board the
same day (bmut in the scratchpad: prep.sh, brun-bin): 1,908 matched Go, the rest
differed on the host as well -- races and panics -- and the 99 the loader lost
matched on a second or third load, none differing on the board alone. What the run
did find was the panic's order (A program ends as Go's does, above): a doubled
`close(cmds)` printed its panic and ran on, on the board, and exited 0 on the host.
A second board run the same evening, the 2,031 run-case token mutants of the
earlier batches and dom42's 1,039 valid ones with the compiler of 59ceae6: 347
were the old channel rule's, 3 too large for Hub RAM, and of the 2,720 that built
2,648 matched Go (43 on a second or third load). The rest were dom42's cog races,
differing on the host too, and the known kinds -- a print whose later argument
panics writing the earlier ones first, loops of 2^31 passes past the runner's 15 s
-- but for one, a 512 KB array result beside a recursive function that built and
printed nothing: main's stack was asked nothing where a recursion left it unbounded
(b6f9e9d, A GOROUTINE'S STACK IS READ OFF THE LISTING).
A lock-in amplifier the round after (dom43: an NCO over a sine table built by
integer rotation, a CIC decimator in wrapping uint32 on an "ADC" cog, quadrature
demodulation, CORDIC atan2 and a bit-by-bit isqrt, sweeping a simulated resonator;
four packages) matched Go on the host and the board, checked and unchecked, at the
first build. Its 1,500 mutants had two disagreements, both by design (println of an
array, a printf argument count); its 184 and 1,069 accepted mutants matched Go but
for cogs' prints interleaving, races a `break` made and loops the host could not
finish. **A round that finds nothing ranks the next task**: the checker held for
this kind of program, so the next was a listed limitation.

**AN ALIAS OF A TYPE WRITTEN OUT IS THAT TYPE** (2026-10-11). `type Buf = []byte`,
`type Pair = struct{ X, Y int }`, `type Fn = func(int) int`, an array, a pointer, a
channel -- refused until then, "cannot alias a type literal yet", the README's
listed limitation. Lifting the refusal alone showed the split: the checker's SHAPE
rules already read the literal through the alias's declaration, as they read a
defined type's -- all 21 programs of a rejects batch were refused as Go refuses
them -- and only its IDENTITY rules were wrong, taking the alias for a defined type:
`var d D = b` for a `type D []byte` refused. definedName answers "no defined type"
for one (aliasesLiteral, namesAliasedLiteral; checkDefinedType and append's name
comparison ask it), and one reaching itself, `type T = []T`, is Go's "invalid
recursive type" (aliasReaches; a defined type between ends the walk). The emitter
gives the name the literal's C type: aliasOf for all but an array, which has none
and goes in namedArrays under no name, aliasLits marking every one, so
namedSliceType, convType, qualConvType, cType's qualified branch, a make of a
channel and a type switch case (aliasLitCType) answer the literal; a forward of a
struct tag is not written for one. Two grids measured it, 290 programs moving a
value between an alias, a second alias, the literal and a type defined over it in
ten positions, and 165 naming one in each way a type is named, in a package,
locally and across a boundary; a third, 18 programs of interface dispatch. The one
silent fault was in the making: `case *Row:` for a `type Row = [2]int` named the
alias's table where `&gr` was stored under [2]int's and never matched -- **a type
that names no defined type is stored under the literal's table, and every place
naming a table asks the same name**. Rows found older than it, each closed: the
address of an element of a slice PARAMETER of structs, `func find(items []Item, id
int) *Item { ... return &items[i] }`, refused as the parameter's own slot --
escapesFrame took a slice for a pointer only where its element had a Kind, and the
emitter's address rules read a defined slice type as no slice (underlyingCType); a
lifetime matrix of six slice spellings by eleven shapes holds both directions
(TestEmitCSliceElemAddr). %T of a struct written out printed its C name,
`ogo_anon0`, in silence (typeNameForT). A value of a defined pointer type received
from a channel was no pointer, and one appended to a slice of such a type was "of
type int" (the pointee's Kind, WHAT HAS NO KIND IS ASKED NOTHING). `make(lib.C, n)`
of another package's channel type by name, defined or alias, was "dynamic
allocation". Two pointers to a function compared, `p == q` of `*func(int) int`, was
refused, isFuncCType reading the pointer's prefix. And a pointer to an anonymous
struct took no typedef dependency, so a slice of one could precede its typedef once
aliasAnonStructs moved it after a declared struct. Left, loud: a type switch case
of a pointer to a struct or a function WRITTEN OUT, `case *struct{ X int }:` and
`case *func(int) int:`, is a syntax error, where the assertion parses.

**A STRUCT HOLDING AN ARRAY IS COPIED, NEVER ASSIGNED** (2026-09-23). The target's C
compiler copy-initializes and assigns one only at some SIZES -- "Unable to multiply
assign this target" at 12 and 16 bytes, where 3, 8 and 20 build -- so a test struct
of the wrong size says nothing: a variadic of 8-byte ones built and one of 12 did
not. A sweep of 26 positions at 12 bytes found five that assigned (a range value, a
list's temporaries, a variadic pack, append's helper, a blank target's temporary),
each copying with memcpy since (`holdsArray`), and passing and returning by value
fail at every size (`byRefParam`). Measure a struct rule at 3, 8, 12, 16 and 20 bytes.
The boundaries came down the same day, each the way an array's does: a parameter and
a value receiver received by pointer and copied on entry (`byRefParam`,
`recvByRef`), a result written through an out parameter (`funcStructRet`), a
channel's element crossing by pointer (`chanStructByPtr`) -- and a literal of one
NESTED in a compound literal is braced, since a compound literal of its own is a copy
into the member (`&W{Buf{...}, k}` did not build) -- and one BESIDE another result
came down the next day, the result struct holding the array too and taking the same
out parameter (`structOutOf`, `emitTupleOutReturn`): no by-value boundary is refused
now. A domain program's first draft, a ring buffer's `Pop() (Frame, bool)`, had hit
that refusal before anything else, which is what ranked it. Two lessons from the
result. A lowering makes new shapes WRITABLE, and each is a row for the rejects
sweep: `mk(1).data[1:]` and
`&mk(1).data` compiled where Go refuses both, and their neighbour `&mkp().x`, a plain
struct result's field, always had (`callValueAddressing`). And a chain is RENDERED by
every question asked about it -- `len(mk(1).data)` reads the extent and then
evaluates the operand -- so a call bound out of a chain is bound once per occurrence
(`structOutCallC`, the statement's memo), or it runs once per question.

**A RULE ASKED OF A ROOT MISSES WHAT A POINTER REACHES** (2026-09-23). A range over an
array iterates a copy, made where the body may write the array -- and "may write" was
asked of the operand's ROOT name: `for i, v := range p.data { gb.data[2] = 99 }` for
`p := &gb` read the write live, 99 on the board for Go's 3, and so did `range
getp().data` and an array in a slice's element. Storage reached through a pointer, a
slice or a call is any name's (`rangeThroughRef`). A rule that asks whether a name's
storage is written has to ask what else names it; found by reading the rule while
fixing its neighbour, not by a sweep, so the other rules asking a root are the place
to look next. The next one looked at had it too, the same day: a printf binds the
arguments after one whose String() may run, and took a LOCAL read by name to be out
of the method's reach -- whose receiver held its address, 77 on the board for Go's 1
(`printArgUnreachable` asks `aliasedLocals` since; its own comment had named the
receiver as the way in). Tuple assignment, a return against its defers, and `&&`/`||`
operands binding a call were probed the same way and held. A for clause's POST is
the one clause emitted inside another statement, and what it bound went into the
FOR's prologue, ahead of the loop, running once (2026-09-24: `i, j = i+1,
f(7)+f(8)`, an index with an effect and an array result beside another value, each
silent; emitOwnPrologue) -- a new lowering that binds is asked where its bindings
land. The STORE rules had it
as well (2026-09-24), the one place it cost memory safety: a reference to the frame
was refused in a package variable and judged by block in a local, both asked of the
target's ROOT -- so `p := &gq; p.p = &x`, `getq().p = &x`, `w.q.p = &x` and `*pp =
&x` put a local's address into a package variable in silence, and read through
after the function returned it was garbage. A store through a pointer or a call's
result writes what that reaches, which is refused unless the pointer is known to
point at a local of this frame, whose block then decides (`checkStoreThroughRef`,
`targetThroughRef`). Found while making targets through calls writable, which would
have widened it: the rule was asked on the way, not by a sweep.
**A STORE A SUMMARY RECORDS IS ASKED HOW FAR IT GOES** (2026-10-21, found writing the
summary rows of the star targets, `*(h).pp = v`). The store rules inside a function
have asked what a pointer reaches since 2026-09-24 (A RULE ASKED OF A ROOT MISSES
WHAT A POINTER REACHES); the summaries of what a callee keeps had not. A store
through a parameter's name was recorded as one through that parameter whatever the
chain after it, and the caller, passing `&lu` for a local lu, took the store to land
in lu -- where `h.q.p = v` lands in what lu.q points at, a package variable as
likely as not: `put(&lu, &x)` left x's address there, and read after run returned
it printed 32766 on the host for Go's 42. Twenty-two shapes did the same: a field of
the pointer a parameter points at, `(*hh).p` for a `**T`, a local loaded out of
one, `p := *hh` and `q := h.q`, a package variable's pointer `q := gu.q`, a field of
a parameter passed by value, the receiver's pointer, value and pointer receivers
both, a slice field's element and `copy` into one, a list and a for clause, a local
holding a call's result, `**hh = T{p: v}` -- and through a call, a method storing
into its receiver called on `p := *hh`, `fill(u.q, v)`, `fill(*hh, v)`, `fill(q, v)`
for `q := u.q`, `fill(get(), v)`. The summaries now type a store's target from its
root -- a parameter, the receiver, a package variable, a local declared with a
defined type, or one every binding of which types from those -- and count the
pointers it goes through (storesPast): one, from the value of a name the caller or
this frame chose, is the call site's question as before; any other lands where no
rule can name, and the value stored is kept where it outlives every frame, as Go's
compiler moves such a local to the heap. An argument is asked the same of where the
callee's store through it lands (argPast), and a local holding a pointer is a
receiver by what it holds (localRecv). Three things the first version got wrong,
each caught by the tests: what a name's value IS was asked of what it holds, which
counts what is stored INTO it -- `*ps = (*ps)[1:]` made ps hold its own contents,
and a stack's pop through a pointer to its slice was refused (valueKnown reads the
bindings); a Swap exchanging elements through `(*s)[i]` was refused for a store two
pointers deep of values holding no reference (a place that can hold none keeps
nothing); and typing a target minted the typedef of a `[2][2]int` row into two run
cases' C (unminted). The corpus's 1,393 programs emit the C they did and none is
refused; of 4,858 domain programs and mutants none has another verdict (one is refused either
way under another first message), and p2-11 and its tests build to the same bytes. Left: a local
the summaries cannot type -- bound by a range clause, by a call of several results,
by a type assertion -- keeps the old reading (closed the next day, A BINDING IS EVERY
FORM THAT GIVES A NAME A VALUE); and `(*hh).set(v)` for a `**T`, valid
Go, is "unknown package hh", `(**hh).set(v)` "cannot call pointer method set on T".
The rules: **one pointer from a value the caller or this frame chose is the call
site's question; any other lands where no rule can name**, and **what a name's value
is, is asked of its bindings, not of what is stored into it**.
**A BINDING IS EVERY FORM THAT GIVES A NAME A VALUE** (2026-10-22, closing what the
entry above left). The summaries typed a store's target from its root's bindings, and
read a binding where a statement wrote one: a range clause's element, a for clause's
init and post, one of a call's several results, a comma-ok form, a receive, a type
switch's name, a declaration's written type, a literal, a method's and a function
value's result were no binding at all, and a root bound only by them was not typed --
and an untyped root's store was read as before, as one into the local's own storage.
`for _, h := range hs { h.p = v }` left run's local address in what an element of hs
pointed at, a package variable; so did `for h := u.q; ...`, `h, n := u.two()`,
`h := x.(*U); h.q.p = v` and its comma-ok and type switch forms, `h := <-ch`, `for h
:= range ch`, `q := u.next()`, `q := pick(u)`, `var ps [2]*T; ps[0] = u.q; ps[0].p =
v`, `w := W{q: u.q}; w.q.p = v`, `ps := [2]*T{u.q, nil}` -- 27 shapes, each silent,
each refused by its row of TestEmitCStoreBindingForms since. Each form is a binding
now (ranged, results, declared, the type switch's name typed by its clause,
clauseAt), and what it binds is asked as valueKnown asks: an element read, a result
and a value received point where nothing here can name; an assertion on a name
points where the name's interface does; a literal is this frame's. That still leaves
names no walk types -- one name declared twice with two types, `{ h := W{} } { h :=
u.q; h.p = v }`, was the probe that showed it -- so a target the walk cannot type is
taken to go through a pointer it cannot see, where it lands no rule can name: KNOWN
MEANS MUST, and "not typed" had been a permission. What the first versions got
wrong: a literal written out, `ps := [2]*int{v, nil}; ps[1] = v`, was untyped and so
refused, and a slice literal's backing, the frame's own, counted as storage nothing
names (the controls caught both); and typing an assertion's type and a declaration's
through cType MINTED what they wrote out -- the interface of `x.(interface{ Unwrap()
error })`, a struct written out -- which emission then took for minted and never
wrote: six run cases' C lost a typedef they use, which only the corpus diff showed
(the summaries read a type off its tokens since, summaryCType; the rule is the old
one, never ask cType from a pass gathering facts). And two run cases were refused,
which the dump's listing showed and its diff did not (a refused program is a file
missing). One was right: `case ***M: **d = src` in a function also asked `case **M:`
stores two pointers deep, which the entry above refuses, and Go moves both locals
handed to it to the heap; the run case's two-deep store takes a package variable
since. The other was a summary that had no level: `func (p *pool) alloc() *node {
return &p.nodes[i] }` was recorded as handing back its receiver (retRecv), so
`n := p.alloc(v); n.next = p.head; p.head = n`, now typed, stored the receiver where
it outlives every frame, and a linked list over a pool was refused for main's local
pool -- where Go says "leaking param: p to result ~r0 level=1", one dereference
past p. A return past the receiver's pointee is its contents now (deepRecvReturn,
retRecvShallow), read so where the summaries follow a result -- a method on it, a
relay, a sink -- and the call-site rules keep the receiver reading, which refuses
more; `n := p.at(1); n.ptr = v` keeping a local's address in a package pool's
backing, silent before, is refused by the same change. Measured: the corpus's 1,393
programs emit the C they did but the changed run case's, none refused; of 4,858
domain programs and mutants none has another verdict; p2-11 builds to the same
bytes. Found beside it and left for its own change (closed the same day, AN EMBEDDED
POINTER IS A POINTER THE CHAIN DOES NOT SPELL): a field promoted through an embedded pointer, `type P struct{ *T }` and
`h.p = v`, is a store through that pointer which neither the summaries nor the
store rules inside a function count -- `pp := P{T: &g}; pp.p = &local` keeps the
address in g -- and a method promoted through any embedded field, `h.set(v)` for a
`type E struct{ T }`, is no call to the summaries at all (methodCallOf names the
method on E, which declares none), so `put(&ge, &local)` kept the address in ge. The
rules: **a binding is every form that gives a name a value -- a
statement, a clause, a header, a guard -- and a rule reading a name's bindings reads
every form**, **a target no walk types is asked as one through a pointer**, and
**what a call hands back of its receiver is asked how far past it the result is**.
**AN EMBEDDED POINTER IS A POINTER THE CHAIN DOES NOT SPELL** (2026-10-22, found probing
the binding forms beside it). A field promoted through an embedded pointer, `pp.p`
for a `type P struct{ *T }`, is `pp.T.p`: written, read and addressed through what
pp.T holds. Every rule asking whether a chain's step goes through a pointer asked
the type the step applies to, P, and P is no pointer -- the store rule inside a
function (targetThroughRef), the address test (addrCrossing) and the summaries'
walk -- so `pp := P{T: &g}; pp.p = &x` kept a local's address in g, and so did `func
put(h *P, v *int) { h.p = v }`, a value parameter's and a value receiver's, `w :=
h; w.p = v`, `fillp(&h.p, v)` and `fillp(&pp.p, &x)` in silence, in every release.
The method half was wider: a method promoted through ANY embedded field, `h.set(v)`
for a `type E struct{ T }`, was named on E, which declares none, so the summaries
took it for no call at all and `put(&ge, &x)` kept x in the package variable ge
(methodCallOf resolves it through its path since, promotedMethod, each embedded
pointer on the way storage it cannot name). Thirteen shapes, each refused since by
its row of TestEmitCEmbeddedPointerStores; a member embedded by value is the storage
of what it is part of, as before. What the change newly refuses, its explicit
spelling was refused already: `pp := P{T: &t}; pp.p = &x` for a local t is
`u.q.p = &x`, which the store rule trusts no more than any pointer loaded out of
storage, and Go moves x to the heap for it. The CHECKER had the other half, a false
refusal: its address test (addrThroughRef) read `&pp.n` as the address of local pp,
refusing `gn = &pp.n` and `return &pp.n` for a pp.T pointing into a package
variable, which Go takes; it asks fieldLookup's embedded-pointer answer since, and
the emitter decides by what pp holds, refusing it for a pp.T into a local. The rule: **a promoted field or method is asked as the
chain its promotion spells: every pointer step a rule asks of, it asks of the
members the promotion goes through**.
**A STAR IS GO'S SHORTHAND OVER ONE POINTER** (2026-10-22, the open item the entry
above left). Go reads `(*p).m()` as `p.m()` because a selector dereferences one
pointer; over a pointer to a POINTER, `(*hh).m()` for a `**T`, the dereference is
the point of the call: the method is called on the pointer hh points at. Two readers
dropped the star regardless. The emitter's (derefShorthand) wrote `hh.m()` and named
a package hh, "unknown package", read `(**hh)` as a value with no address, "cannot
call pointer method", and refused the `defer` and `go` forms -- loud refusals of
valid Go. Behind them, the summaries' readers (scanHead, parenFactorShape) hand a
head's name on without its stars and named no method of a `**T` at all. Making the
emitter right (bindDeref, as for a pointer to a slice or an interface) made seven
shapes compile that the summaries said nothing of: a callee calling `(*hh).keep()`,
`(**hh).keep()`, deferring or starting it, or storing through `(*hh).put(v)`, each
kept the caller's local in a package variable; and the temporary bindDeref binds,
carrying no mark, let `(*hh).keep()` keep it in the function itself. **A shape that
newly compiles is asked every lifetime question**: the refusal had stood in front of
all seven. The summaries read a head's stars since (methodCallThrough): over a
pointer to a pointer the receiver is a pointer loaded out of storage, a store into
it lands where no rule can name, and what the method keeps of it the caller keeps of
hh's contents (recvLoaded); the temporary carries what the pointee is marked to hold
(pointeeMarks, which frameRefOf's `*p` asks too). Sweeping the row found three older
holes, silent in every release. `gp = (*h).self()`, for a method handing back its
receiver, kept a local's address where `gp = h.self()` was refused: frameRefOf read
no dereference head, and neither did summarisedCall, which asks it the same question
for a declaration (one helper for the two since, derefCall). `(*q).Keep()` through a
pointer to an interface holding a local's address let the method keep it, in the
function and in a callee handed q (ifaceMethodCallsThrough). And `p := *hh;
p.keep()` in a callee: localRecv takes such a local for storage that outlives, a
store INTO which is a leak -- and keeping storage that outlives is none, so the
callee kept nothing of the caller's. KNOWN MEANS MUST once more: "outlives" was the
store rule's assumption, read by the keeping rule as a permission; what the method
keeps of such a receiver, the caller keeps of what the local holds (recvName). A
diagnostic names a bound dereference as written, `*hh`, never `_ogo_t0`
(tmpShown). TestEmitCDerefPointerToPointerCalls holds 26 rows, of which HEAD failed
24. Its run case found the checker's half the same day: `p := *hh` for an hh
declared `**Node` was typed a Node -- a declaration records THAT its type is a
pointer, not to how many, and exprNamedType took a dereference for a value -- so
the cursor walk `for p := *hh; p != nil; p = p.next` was refused, a pointer to a
pointer being the first of the ways the checker misreads a category (FIFTEEN RULES
ACROSS THE CATEGORIES); a dereference is asked what the walk types it as since
(derefIsPointer). And a method VALUE through one, `f := (*hh).get`, was the
emitter's "cannot infer a type": the checker asks the method-value rule of a
dereference written out since (reportDerefMethodValue), at a declaration and
wherever a value stands, `take((*gp).get)` -- Go saves what the dereference reads
when the value is taken. The rule: **a reader that drops a dereference asks whether Go's shorthand
drops it: one star over a pointer to a struct or an array is the shorthand, and
any other is what the call is made on**.
The address side of the same flag, a day later (2026-10-23, dom59, a timer wheel
and an LRU cache over static node pools, refused on its first build): `pp :=
&w.head` and `pp := &slots[i]`, the cursor of the list idiom `for pp := &l.head;
*pp != nil; pp = &(*pp).next`, were recorded as one pointer to a Node -- the
address and the field's own pointer folded into the flag -- and `*pp != nil` was
"nil is no value of struct". The first fix left such a variable unnamed, as `pp :=
&hd` for a pointer variable had been left since the flag was found wanting, and the
mistakes asked of the probe then showed what that costs: `(*pp).m(1)` of a method
nobody declared and `(*pp).get("a")` went to the C compiler, for `pp := &hd` in
every release. A declared `var pp **Node` was right everywhere, its type written
whole beside the flags and read first; the inferred one is recorded the same way
since, the walk's type taken whole where this package wrote it. **A type the
flags cannot say is recorded whole, as a declaration would write it: an unnamed
variable is one every rule asking a name skips.** Across the package boundary the
row was still open, `pp := &lib.L.Head`, the first version leaving another
package's type on the old path because its unnamed fallback read this file's
value through lib's tokens; it is written as this file names it, `**lib.Node`,
since (acrossPointerType), and 24 rows of three shapes agree with Go.
**A VIEW IS AN ADDRESS** (2026-10-22, found by dom58, a driver framework of
embedded Bases, Buses and Rings, in the first lifetime variant of its run). `gs =
view(&u)` for a `func view(u *UART) []byte { return u.buf[:] }` kept a slice of a
local's array in a package variable, in every release, while `gp = first(&r)` for
`return &r.buf[0]` was refused: the summaries read an address rooted at a parameter
as the parameter's value, and a slice step ending a chain as its CONTENTS -- right
for a slice field, `r.xs[1:]`, whose backing is what the field holds, and wrong for
an array field, which is in the storage the chain reaches. Handed back, stored by a
callee, sent to a cog, through a method, a promoted method, `(*r).buf[:]`, an
`append` into `r.buf[:0]` or a relay, each kept nothing of the caller's. The
summaries ask the pass's walk where a sliced array is since (arrayView over
walkTarget): in the root's own storage or what it points at, the root's value; past
another pointer, its contents; untyped, both. The rule inside a function had the
mirror fault, a false refusal: `gs = ue.buf[:]` for a `UE{ *R }`, `v.p.buf[:]` and a
value parameter's `u.buf[:]` read the array as the root's own storage where it is in
what a pointer on the way holds, the question addrCrossing answered for `&h.p.n` and
sliceBackingIsFrame never asked (one helper for the two since, chainCrosses). Go
takes all three, and where the pointer holds a local's address the refusal names
that local. TestEmitCArrayViews holds 21 rows, of which HEAD failed 18, 11 in
silence. The rule: **a slice of an array is the address of its first element:
every rule asking where an address points asks it of the view**.
The list forms the same evening, closing the open item of a starred chain: `*t.p,
y = 1, 2` was refused -- the single-target path claimed every star over a chain
before the list was recognised, and the list's stores refused one -- and, writing
its probes, `*pu, k = 1<<40, 2` for a `*uint64` turned out to store 0, on a P2-EDGE
as on the host, in every release: assignTargetCType gave a starred target no type
("neither has a pointee here"), so its constant was bound at int's width. A
starred target is typed by what its stars point at since (storeTargetCType), and a
star over a chain is stored through the pointer the chain reaches, fixed with the
other places before the first store (fixTargetAddrs). The sweep's last row was a
store through stars over parentheses with no step after them, `*(t.p) = v` and
`*(p) = v`, refused in both forms. **A type a rule does not know is asked which
rules read it as a default**: an unknown target type was a refusal for a nil and
a default width for a constant, and the default was the miscompile.
That last row shipped with a hole (2026-10-23, found making the same targets work
in a list). `*(t.pp) = v` compiled from that evening, and the store rules inside a
function asked it; the CALLEE's summary did not: assignThrough and summaryBinding
read the head under the stars as a name or as nothing, and `(t.pp)` is neither, so
`func put(t *T, v *int) { *(t.pp) = v }` stored nothing, and `put(&gt, &x)` kept a
local's address in a package variable -- in v0.58.0, released the morning after.
`*(t).pp = v` had been read, the step standing outside the parentheses. The scans
had read the inner chain by shape all along (scanHead, parenInnerShape); the two
summary readers do since (parenChainShape). The sweep that found it asked each
store three ways, alone, as a list's head and after another target, and a callee's
too: of 25 rows HEAD took 3 in silence and refused the 46 list forms, which agree
with the single form since. **A shape made to compile is asked of a callee's
summary as well as of the function it stands in: the summary reads the statement
by its own readers, and a head none of them knows stores nothing.** The same day
the parenthesised chain itself compiled, `(t.p) = v` and `(t.np).q = 7`, and the
same sweep caught its first version: a list's item, `k, (t.p) = 1, v`, was read
through lhsItemTarget, which asked the variable's type, and a callee's summary
reads its body before its locals have one -- the item was nobody's, and
`put(&gt, &x)` was taken. The summaries read it by shape since (parenChainShape),
as the rule written down for the fact-gathering passes says: never ask a type there.
**WHAT GOES NOWHERE MAY STAY BEHIND** (2026-10-23, found by dom59's lifetime
variants, written by hand, the mutators having gone with the scratchpads). `func
get() *Timer { var w Wheel; w.Init(); return w.alloc() }` built and handed out a
pointer into the dead frame's pool: Init threads the free list through the wheel's
own array, `w.free = &w.pool[i]`, and the summaries took a receiver stored into
its own storage for nothing -- "into its own receiver, the receiver goes nowhere",
the edge propagation said, which is true of outliving and says nothing of what the
storage now holds. Written in the function, `w.free = &w.pool[0]` marked w; through
a function, `initW(&w)`, the parameter stored through itself marked it too; as a
method, `w.Init()`, nothing did, and `return w.free`, `g = w.first()` and a copy
`lw := w; g = lw.free` handed the address out, in every release. The receiver has
the parameter's slot since (recvSelf): recorded where a store through the receiver
carries its value, carried to a method calling it on its own receiver, to a
function calling it on its parameter and to a method handing its receiver to one,
and read at the call as the same store's mark. Go moves w to the heap in each, and
in the four of the probes the mark newly refuses -- a local pool used through
methods storing its contents through a pointer, and `defer w.Init()` before a
return -- Go moves it too. **A store a summary
drops for keeping nothing is asked what it leaves behind: the receiver into itself
goes nowhere, and its storage holds a pointer into itself.**
**A RUN OF PREFIX OPERATORS IS ONE NODE** (2026-10-23, found asking those list
forms what a nil pointer under them does). `**pp, y = 1, 2` of a pp holding nil
crashed the host where Go panics, and so did `**pp = 1` and `y = **pp`, in every
form: the stores checked the outer pointer only (a comment said "a deeper `**pp`
guards nothing yet"), and the read checked neither. The read's cause was wider.
UnaryExpr is `{ UnaryOp } Factor`, so `**pp`, `-*p` and `!*pb` are one node of
three children, and every lowering in the unary case was written for an operator
and its operand, `len(kids) == 2`: the nil check, the narrow negation and
complement, the 64-bit negation, the unary plus on a float. A star after another
operator took no nil check -- `!*pb` of a nil pb read address zero on the target
-- and a narrow value through a pointer was C's int: on a P2-EDGE `-*p8` of an
int8 -128 printed 128, and `-*pu8` and `^*pu8` of a uint8 5 printed 4294967291 and
4294967290. The receive had met the run already, `<-*p`, and re-entered the rest as
a UnaryExpr of its own (afterFirstChild); the unary case does the same since, the
operand of the first operator the rest of the run, and each store's stars are
checked a level at a time (starsC). Twelve run cases changed C, each a read or a
store two or three stars deep; no fuzzer seed did, the generator writing no star
after another operator. **A rule written for an operator and its operand asks what
the grammar's repetition hands it: a run of prefix operators is one node, and the
operand of the first is the rest of the run.**
**A RUN HAS A TYPE AT EVERY OPERATOR** (2026-10-23, the open item the paragraph
above left: the checker's readers of a run). The emitter re-entered a run as its
first operator over the rest; the checker's three readers of a value's type did
not. valueTypeAt (operandType) knew an operator over a Factor, a run of stars and a
run of arrows, and nothing mixed, so `x := <-*pch`, `x, ok := <-*pch`, `x :=
-**pp8` and `x := *&t` declared a variable no rule asked anything of: 46 of 144
declaration-and-use pairs differed from Go -- `x = 300` into an int8 built and
printed 44 on a P2-EDGE, `x = "a"` into a struct and `x.nope()` reached C -- and
the emitter, typing no receive inside a run, refused `x := ^<-*pc8` as "cannot
infer a type". The Kind reader (exprType) and operandTypeAt had the same shapes.
And checkUnaryExpr asked the innermost operator of the factor and the next one of
nothing but a pointer, so what a dereference or a receive yields was asked nothing:
`-*pb` negated a bool, `!*p8` was C's logical not, and `-<-*pch`, `&<-*pch` and
`<-*pchs` of a send-only channel went to C -- 32 of 74 runs across the
categories, where `^f` of a float turned up beside them: checkUnaryOp let `^` take
any number, and on a P2-EDGE `println(^f, ^g)` of 2.5 and 1 printed `-3 -2`. Each
reader reduces a run to its first operator over the rest since, an arithmetic
operator keeping its operand's type, and checkUnaryRun asks each operator out from
the innermost of the type of what follows it. **A check asked of a run's innermost
operator is asked of each operator out: the operand of each is what the operators
inside it yield.**
**WHAT THE FLAGS SAY IS A TYPE** (2026-10-23, the prefix-run sweep's `!**ppf`). A
variable declared with no type written and none a walk could give it, `f := 7`, `f
:= 2.5`, `s := "x"`, `f := int8(7)`, `c := C(5)`, `fn := two`, carried flags -- a
Kind, a type's name, a signature -- and varTypeAt answered nothing for it, so a
pointer to it was a pointer to nothing and a pointer to that untyped: `f := 7; pf :=
&f; ppf := &pf; **ppf = 1.5` built and printed 1 on a P2-EDGE, and `var s string =
**ppf` reached C -- 93 of 221 pairs of seventeen declaration forms by thirteen uses.
varTypeAt answers what the flags say since: the predeclared type of the Kind, the
type the name declares where the variable is, the signature. The first version of
it answered nothing either: the universe's predeclared types are declared under
tokens scanned from a list of their names (preclaredNames) that had not been kept in
step with the declarations, and float32, float64, int64, uint64, string and Builder
had a zero token -- a type named by one was named "", which no scope declares.
**A walk that types by what was written answers for a variable that has only flags:
the flags say a type, and every pointer to the variable is untyped until the walk
reads them.** **A list of names kept beside the declarations it names is asked of
each declaration: six predeclared types had none.**
**A HEAD IS READ BY EVERY TARGET READER** (2026-10-23, the prefix-run sweep across
the package boundary). The store readers dispatch on a target's head -- a name, a
star over one, a name and a field -- and each read another package's variable as
one of its own: `*lib.PK` matched "a star over a field of a variable lib"
(derefFieldAssignTarget), which no variable lib answers; a sole `*lib.PK = v` was
handed on to checkDerefAssign, written for a local pointer; the compound path's
suffixedTargetKind ended at a head that was no name; and targetTypeNode's qualified
branch refused any type lib's package scope had not written -- the predeclared one
a Kind says, `var K = 7`, and one lib's file wrote, `var K = Two()`. So `lib.K =
"a"` for a `var K = 7` was taken and `lib.K = 1.5` stored 1 on a P2-EDGE, `*lib.P8
= 300` of an int8 printed 44, and a read through two stars, `var y int8 =
**lib.PPKc` of a lib.C, was taken: 94 of 192 stores and reads of twelve
declarations. The parenthesised chain beside it, made a target by d8f0c6f, stored
1 too, `(*h.p).F = 1.5`: the checker's target readers took a dereference behind
steps for nothing, and asked it nothing -- 45 of 110 targets by forms, `(**h.pp).F`
and the header form among them, and 21 of 66 stores into another package's
composites. Each reader asks the qualifier since, and a chain in parentheses is
typed by walking what is between them and then the steps after
(parenTargetType). **A target reader that dispatches on its head asks what a
qualifier is: `*lib.P` is a star over another package's variable, not over a field
of one named lib.** **A shape that newly compiles is asked every type question too:
a reader that reads it as nothing stores whatever it is handed.**
**A VALUE IS ASKED WHERE IT GOES, IN EVERY SHAPE IT COMES IN** (2026-10-23, the
prefix runs put into positions). ef10d27 typed a run where it declares a variable;
prefix-pos puts eighteen runs into the 45 positions a value goes into -- a typed
declaration, an argument, a return, a send, a literal's field, an operand, a
condition, an index -- and 129 of the 810 differed from Go at 9b7550d. Most were
one hole: typeIdentity walked runs of stars only, so `var y T = -*p16` of an int16
went into a `type T int16`, and so did `**pl` of a `var l int16`, the predeclared
type written where the pointee was declared being read as no name. A sweep of
bodies over runs -- ranges, pointer stores and conversions, a select's receive,
builtins -- found the readers beside it (33 of 82): isAddrOperand and
addressOperand knew `&x` as two children, so `(*int8)(&**pp16)` read an int16 as
an int8 and `for ...; &*p8 = 2 {` was taken; the emitter's derefKids the same, so
`range **ppa` and `range *<-ca` of a pointer to an array were "ranging an
integer"; a select's `case y := <-ca:` and a range over a channel that is no name
recorded what the flags could say and no type -- rangeElem took `*pch` of a chan
int16 for an integer range and its variable for an int, and `y = 70000` printed
4464 on a P2-EDGE in every release; and typeIdentity asked names, so an element of
a variable of a defined array type, `arr[0]` of a `type A [3]int16`, went into a T,
and so did a variable declared from one. The worst was no run's at all: a chain in
parentheses over an ARRAY a pointer points at, `(*h.p)[1]`, `(*get())[2]`,
`(**ppa)[0]`, was bound to a temporary of the array's type, `A t = (*p);`, which is
not C -- gcc refused it, and the target's compiler took it and read garbage,
`-2558 -25744 1` for `2 3 1` on a P2-EDGE -- and `(*h.p)[1:]` sliced the copy, so a
store through the slice never reached the array. v0.58.0 built every one; no run
case read an array through a dereference in parentheses of anything but a
variable, and the sweep reached one only because a run in parentheses is such a
dereference. The pointer is bound since and the steps walk through it
(emitParenChain), and a received array is walked from the temporary its receive
fills.
**A sweep that types a shape where it declares a variable asks it in every position
a value goes into.**
**A question answered by a name is asked of the walk where no name answers: an
element of a defined array has a type and no name.**
**A binding a clause makes is typed as the statement's: a select's receive and a
range's are declarations.**
**A head the emitter binds to a temporary is asked whether C copies it: an array a
pointer points at is reached through the pointer.**
**A VIEW THROUGH A POINTER IS OF WHAT IT POINTS AT** (2026-10-23, the paragraph
above's last fix made `(*h.p)[1:]` a view of the array). Asked whether such a view
dangles, the lifetime rules said no: sliceBackingIsFrame reads a slice by its root,
and a struct holding a local array's address is no array -- `h := H{p: &a}; return
h.p[1:]` built, and read `104 836` for `5 6` on a P2-EDGE, the dead frame reused by
the next call, in every release; and the parenthesised and run spellings,
`(*h.p)[1:]`, `(**ppa)[1:]`, `(*ps[0])[1:]`, read no root at all. ptr-view, twenty
ways to reach an array through a pointer by eleven sinks over a local and a package
array, found 164 dangling views of 528 at 93d40a6, 22 through a callee whose summary
read `return (*h.p)[1:]` as handing back nothing (summaryReach knew a dereference in
parentheses over a name only), and 11 false refusals the other way: `(*ppa)[1:]` of
a ppa pointing at a pa that holds a package array's address was a view of pa. A
slice whose operand is a pointer to an array, or a dereference of one, asks what the
pointer reaches since (arrayPtrViewRef), as every sink asks a pointer, and a
reslice asks what it reslices. What the per-variable holder mark costs stays: `hh :=
&H{p: &ga}` holds the frame's literal, and a view through any of its fields is
refused. **A view's storage is asked of what is sliced: a slice of a pointer to an
array views what the pointer reaches, which the pointer's root is not.**
An address is a view of one element, and ptr-addr (seventeen addresses by eight
sinks) found the same shapes unasked: `&(*pa)[1]`, `&(*h.p)[1]`, `&(**ppa)[1]`
stored into a field, an element or a declared variable kept a local's address --
`ghp.p = &(*pa)[1]` printed `-32768` for `5` on a P2-EDGE -- where the checker did
not refuse them first as "a value" (exprPointerness asked an address its root, and
had none, so it fell to the pointee's Kind): 58 false refusals and 22 dangling
addresses of 240 at e8db0ee. Fixing the false refusal handed the emitter a shape it
copied: `&(*h.ps).f` of a struct took a field of a temporary copy, so `*f = 40` left
the struct alone -- `4 0` for `40 7` on the board, in v0.58.0 behind a declaration
the checker asked nothing of -- the struct counterpart of the array copy above. A
dereference in parentheses is bound as its pointer since, a struct's as an array's,
and an address through one asks what the pointer reaches (parenDerefAddrPtr), the
callee's summary as well. **A false refusal fixed in the checker is a program the
emitter is handed next**, and this one was a copy where Go names storage:
**a dereference is storage, and a head the emitter binds asks whether Go could take
its address.** So is a chain in parentheses, `(h.s).n`: bound as the value it reads,
`&(h.s).n` was the address of a copy too, in every release, and the same fix of the
checker made `var f *int = &(h.s).n` compile into it; the parentheses group nothing,
and the emitter writes the chain without them since (spliceParenSteps), the lifetime
readers and the summaries splicing it alike. Sweeping its lifetimes found a hole
older than any of it: `gs = a[:][1:]` of a local array, a reslice typed as a slice
and asked for marks no variable holds. And the board found what the host could not:
the splice moved a run case onto the plain chain path, which wrote `*s[idx()].ps[2]
= 9` with the slice's text twice (idx() ran twice on the host as well) and read
`s[idx()].ps` by binding its header, three words, from text holding the call -- the
target's compiler copies such a value a word at a time and evaluated idx() for each,
333 for 3, in v0.58.0 too. The walks bind it in one word now (emitAccessChainAt,
chainCText, chainHoistPointAt), and a statement's target renders once whoever reads
it first (emitAssignTailOrCopy). Bound before a method call as well, the first
version changed the C of 239 corpus programs, most fuzzer seeds, a temporary each
for nothing -- a call takes its receiver once -- and bound only where a field or an
element is read after it, five.
**A call on the way to a value of several words is bound in the one word it yields:
a pointer, or a struct element's address.**
**A VALUE OF SEVERAL WORDS IS A ROW OF EVERY POSITION, ON THE BOARD** (2026-10-24,
the mw-effect sweep, build/probes/sweeps/mw-effect). The fuzzer's genMultiWord hands
a value of two to four words where a call stands to an ARGUMENT, and the fault
7560f41 fixed was a call in an index on the way to one in a declaration; the sweep
asks the rest: eight types -- a string, a slice, an int64, structs of two, three and
five words, an interface, an array -- read through 24 shapes that call on the way
(`ga[at(1)]`, `pt(1).v`, `gq[at(1)][at(2)]`, `ghs[at(1)].ps[at(2)]`, a receive, a
method), in 47 positions a value goes into, about 7,000 rows held to Go on the host
and on a P2-EDGE, and a second part with the shapes as a statement's TARGET, 1,680
rows. On the host 108 rows differed at first. An interface compared or called
through an index that calls, `ga[at(1)] == x`, `case ga[at(1)]:`, `ga[at(1)].m()`,
wrote the element once for each of its two words and called at(1) twice
(ifaceOperandOnceC, chainCText); an interface in a BUFFERED channel came out as the
last value sent from every receive, the compiler's struct table holding an
interface as a struct of no fields and goZeroSized reading that as no bytes, every
value going into one slot (in every release since buffered channels) -- **A table
read by its value is asked by its key, and asked what else it holds** once more; a
string or a slice reached through an index that calls and indexed on,
`gsl(1)[at(2)][1]`, wrote the header for its .str and its .len. The board found
more than the host: `gq[at(1)][at(2)]` of anything wider than a long read garbage
and called at(2) first, and so did a plain checked program, `c := grid[y][x]` of a
`[3][4]Cell` -- the backend fault doc/wide-row-call-index.c measured for an int64
on 2026-10-06 is a fault of every element of more than four bytes, a struct, a
string, an interface, a slice header, the store of a whole element lost besides,
and wideRowC had been written for the int64 alone. The address of such an element is
right, `&m.pages[space][a>>13]` in p2-11's MMU, and keeps its C: rewritten too, the
first version changed p2-11's binary by four instructions for nothing. **A backend fault measured for
one type is asked of every type of its size: the target's compiler lays out bytes,
not Go's types.** And C's order of evaluation is no order: the target's compiler
evaluated the later of two indexes first, gcc the right side of `ghp.ps[at(1)] =
ga[at(4)]` before its target, and a target's index after a call of several results,
`ghp.ps[at(1)], y = two()`, in every release; the earlier is bound first now
(indexOnceC, bindTargetOrder, emitMultiAssign, emitValueList), the order measured,
not assumed. **Two operands that do something in one C expression are bound in Go's
order, whichever compiler builds it.** The array rows found the last of it: an array
bound for an argument's order was initialized from another, which C has no
initializer for -- gcc refused it, the target's compiler built it and the callee read
garbage -- a row of an array of arrays was not bound at all, and a list's or a loop
header's declaration from a receive, `x, n := <-rc, at(3)`, printed garbage on the
board; arrayShapeOf, called to check an argument's shape, bound the call it read
through into the statement, so `dig2(at(3), pt(1).v)` called pt(1) first -- **A walk
that answers a question must not change the program**, and its doc comment said it
was pure. The compiler crashed on `mkh(1).v[1:]`, a pre-pass typing a call it had no
memo for, which 769f5e1 had brought (capturePrologue lends one). Open, all loud or
right on the board: an array reached through a call or a pointer, `(*pt(1)).v`,
`gsl(1)[at(2)]`, `pa(1)[at(2)]`, `(*ghp.pa)[at(1)]`, is typed as nothing, or as an
int in a range, so it is refused a dozen ways, and `*q = (*pt(1)).v` is a C array
assignment the target's compiler gets right and gcc refuses. **A sweep of a value's
shapes is run on the board before it is called clean: the host's compiler evaluates
in another order what C leaves to it, and reads right what the target's reads
wrong.**
**A FLOAT64 OF TWO WORDS** (2026-10-24, the `float64` branch, built for the user
to weigh before it is merged). float64 as IEEE binary64 in software: `ogo_f64`, a
struct of two words, its arithmetic in words after SoftFloat-2 (an earlier version
in 64-bit C met three of the backend's 64-bit faults on the board and was
rewritten), held to Go on 39.5 million vectors on the host and 5,002 on a P2-EDGE
before it was wired in; printing Go's strconv, ported; math Go's own pure Go
source. Being a struct, every operator the emitter missed was a C compile error,
not a silent wrong value, and the host suite went from 38 failing run cases to none
that way. Then the board: the multi-package program printed 2 for 100 where a
method converted its float64 receiver, a fuzzer seed's pairs part failed its
checksum, six run cases differed, math.Copysign(1, 0) was +Inf in one program and 1
in another. Each was a backend fault the emitter already routes around for a type
of the same width, which the new type had not been given. The runtime read the
second word of a pair a call returned straight off the call
(doc/member-of-struct-result.c): `int(t)` was t's high word. The conversion to an
int64 cast the helper's 64-bit result to a 64-bit type, and emitMathArgs cast
Float64frombits' argument, `(uint64_t)(a | b)` -- a cast to a 64-bit type of a
64-bit expression, which emitConversion's comment has named since August; with the
same C, Copysign was right or +Inf by what the registers held. A call through a
function value returning one was read as one word (valueResultC knew the int64s), a
float64 element of an array in a literal was refused, the target taking no
unbraced aggregate there (structBraceC knew the structs), and a compound literal
inside a conversion helper was what emitConversion had bound since its first
board run. **A new representation is asked every workaround its width already has:
grep the gates for the int64 and the struct, and add the type, before the board
finds them one at a time.** The fuzzer had no float64 a float32 could not hold --
the pairs part drew quarter-integers -- so genF64 draws across the range,
subnormals, 2^53 and its neighbours, long mantissas, hex constants, and computes
each step in Go with an explicit conversion, Go's spec allowing a multiply and an
add to fuse otherwise; asked to fail first, it caught ties rounded up instead of to
even in five seeds of a hundred. Go's math recursed in one place, `Pow(-Inf, y)` as
`Pow(-0, -y)`, which made a goroutine calling Pow unbounded: written out. The cost
is the user's to weigh: an addition 860 clocks to a float32's 660, a division 2,900
to 560, math.Sin 34,000 to 4,000 and Pow 108,000 to 5,900, the master's math being
the C library's float32 with the CORDIC behind it; 6 KB of code for the arithmetic
and printing; a goroutine printing one 1,536 longs of stack to 671; obeam 14 KB
larger, past the 507,904 bytes the ROM boots from an SD card. A program with no
float64 builds byte for byte as before, p2-11 included.
**A WALK ASKS WHAT ITS VALUE CAN HOLD** (2026-10-24, porting the rest of Go's math).
math.FMA's source, a dozen statements rebinding uint64s through calls, `pm2, c =
add64(pm2, zm2, 0)`, made every program importing math hang the compiler: the
lifetime summaries followed each argument of a call through every call its names
held, a branch per argument at each of eight levels, and with no answer kept for a
name already asked; eight statements of `p1, p2 = g(p1, z2)` took 3.8 GB, in every
release. A number or a bool can hold no reference, so the walk does not enter one,
by the callee's parameter type first, an argument becoming its type whatever the
expression, and by the pass's own typing otherwise; a uintptr is still walked. The
binaries of all 995 run cases are the bytes they were. **A walk for what reaches
the frame asks first whether the value can hold a reference: a number reaches
nothing, and walking it costs what the walk's branching costs.**
**A LIBRARY FUNCTION IS BUILT ALONE FOR THE TARGET** (2026-10-24, the same port).
The rest of Go's math, 33 functions, matched Go on the host on all 832 values of a
test, and Lgamma could not be used: a program calling it and printing the result
needed 522 of a cog's 480 registers, Lgamma alone 151, each float64 local and the
backend's temporaries of its nested polynomials two longs. Its three arms are
functions of their own now, the same operations in the same order, and it fits. A
minimal program of each of the 36 functions was built for the target; only Lgamma
had failed. The tables of the new functions cost a program that calls none of them
nothing, because of the pass that leaves out what main does not reach -- which,
measured on obeam, had given up on every program whose C defines a helper in both
branches of an `#ifdef`, and keeps it whole now. **A function ported into a
library is built alone for the target before it is called done: a function no
program can fit in a cog is no function.**
**A FLOAT64 IS ASKED WHAT A DOUBLE WAS** (2026-10-24, dom61's mutants against their
Go twins). Of 400, two differed: a deadlock Go reports and the host waits out, and
`2*math.Pi*230*t` turned into `2/math.Pi*230*t`, which printed 21.71249907149966
for Go's 21.712499071499664, a ULP. A level of float64s was written a step at a
time (emitF64Level), ahead of emitFloatPrefixFold, which has folded the constant
operands leading a double's level as Go does since September and was not reached
for the new type: `2/3*x` was 0.666... where Go divides the untyped integers to 0,
`1e300*1e300/1e300*x` +Inf, and `1<<3*x` was refused. The emitter's tests of
`"double"` held two more. roundConstTo rounded a typed constant to a double and
not to the ogo_f64, so `const B float64 = 0.1; B*3` was 0.3 where Go's is
0.30000000000000004, the tie rounded to even; and convFoldVal folded no conversion
to a float64, so `const X = float64(0.1) * 3` wrote helper calls into a static
initializer, which C refuses. Under them, the fold rounded a typed float at no
step, the float32 too, in releases: `const F float32 = 0.1`, `F*3*11` printed 3.3
on a P2-EDGE built by v0.58.0, where Go rounds F*3 first and prints 3.3000002.
foldValSeq rounds now after each operation of a typed float, and an untyped operand
meeting one is rounded as Go converts it. And `*p = 1 << 41` through `p :=
&a[1]` of a float64 element wrote the integer to C: the checker spells a constant
as the float64 it becomes where it checks the store, and checkDerefAssign read the
type NAME the walk gives an element's address (nameInferred) as a defined type's
and asked only checkDefinedType -- so `*p = 300` of an int8 element was taken too,
and printed 44 on a P2-EDGE built by v0.58.0. Five run cases build differently, a
constant conversion now folded, and print the same on the board; no fuzzer seed's C
changed, genF64 never putting two constants ahead of a variable. CLAUDE.md's rule
for a migration was asked of the workarounds (A FLOAT64 OF TWO WORDS) and not of
the folds. **A new spelling of a type is grepped for in every test of the old one:
each `"double"` the float64 was not added to was a question it had not been
asked.** **A name a walk records is a mark like the flags: a check reading a name
as a defined type's asks the type the walk gave first.**
**A COUNTER THAT COUNTS PASSES EVERY ORDER** (2026-10-24, the same evening). Probing
the positions the fold reaches, `k(1) + k(2)` of two float64 calls ran k(2) first
on the host: an operation of float64s is a helper's call, `ogo_f64_add(k(1),
k(2))`, C leaves the order of its arguments open, and bindOperandsInOrder bound no
operand of a type bindableCType did not know -- `"double"` was there, the ogo_f64
was not. gcc reversed a store's value, a compound's, a return's, a method's
argument, a condition, a switch, a literal and a for header; the board's compiler
evaluates left to right, but `k(3) > k(4)` is `ogo_f64_lt(k(4), k(3))`, so on a
P2-EDGE that one ran k(4) first. None of it shipped, the float64 being a day old,
and no run case or seed had seen it: genF64's fdId_1 counted its calls, and a count
is the same in every order. It folds its argument's bits into the counter now,
`fdCalls_1*31 + h`, each expression carrying its calls in Go's order to the
statement that writes it; built by the emitter before the fix, seed 29 fails its
checksum. Two more that evening. The checker rounded no typed float at all, so
`const K = int(B*3*10)` of a `const B float64 = 0.1` built and printed 3 on a
P2-EDGE built by v0.58.0, Go refusing 3.0000000000000004; typedAs rounds now, where
a constant is declared, converted and computed. And the fix of the evening before,
pushed, made the compiler PANIC on obeam: checkDerefAssign asked the store through
`t.f.checkStoreInto`, the FILE the pointer's type was written in, which read the
value's tokens by its own table -- index 3022 of 2014 in obeam's vm package, and
where an index happened to fit, another token, silently. The value's file asks
now, the type going by its scope, as checkHeaderAssign always had it, and
checkConvTarget had the same fault latent; TestCrossFileConsts puts the store in a file
longer than the type's. The suite had passed: no run case nor spec is one package
of several files of any size, and obeam was built only after the push. **A
fuzzer's counter records the order of its calls: one that counts them passes every
order the emitter writes.** **A check reading a value against a type reads each by
its own file: the value's file asks, and the type goes by its scope.** **A change to
the checker is built against obeam and p2-11 before it is pushed: they are the
packages of several files the suite does not have.**
**dom63, linear algebra over float64** (2026-10-25). A 4x4 matrix type with
methods, elimination with partial pivoting, an LU factorization behind an
interface beside a Jacobi iteration, an inverse, least squares, a power iteration,
norms from a table of function values, a product's rows from goroutines -- written
as Go. One find: the row swap through pointers, `*x, *y = *y, *x`, was "a
dereferenced array target is not supported yet" in a multiple assignment, where
`*x = *y` built (5b90c09). The no-heap refusals named their remedies -- an
errors.New in a function, a make of a non-constant length -- and main, as one
function, held 132 locals checked and did not fit a cog, the backend's printf
expansions holding every argument and the checks' panic paths; split into three
stages it matched Go on the host and the board. Of its 400 mutants one was a
deadlock (now DIFFERENCES.md's), and one Go's own compiler crashed on, go1.27.3 on
every GOARCH: a loop storing zero into the diagonal of a zeroed local 2-D array
(build/probes/_go-ice): golang/go#80534, fixed for Go 1.28, whose cause, #80519,
the rewrite of such a loop into a clear, also clears the wrong row in silence
where the index is declared outside the loop -- go1.25 to go1.27 are no oracle
for an index-dependent zeroing loop. **A program written as Go that fails the
cog's registers is split where its message says, and the split is the
program's: the backend keeps every printf argument live through the call.**
**dom64, field-oriented motor control in float32** (2026-10-25). Clarke and Park
transforms with the angle's sine and cosine from Go's math through float64, PI
current controllers, an inverse Park, space-vector modulation into timer compare
values, a sine table built in init, a rotor model, a PWM sink behind an
interface, the control loop on a goroutine answering each sample: matched Go on
the host and the board on its first build. A mutant, `theta += speed + dt`, sent
the angle round its wrap loop, `theta -= TwoPi`, and the host printed a ULP off
Go: a compound assignment to a float32 wrote its constant as a double,
`theta -= 6.283185307179586`, which gcc computes in doubles where Go subtracts
float32(2*Pi) in float32 -- right on the board, whose double is a float, and wrong
in every host run since. It is spelled as the float32 now, as a level's constants
are (float32CompoundLitC). The plain store of the same constant was right both
ways -- 25 constants stored, assigned and multiplied in, on both -- which is the
rule this broke: a plain store right says nothing of its compound form. Probing
it, math.Float32bits in a program with no float64 named a helper the C did not
define: the float32's two bits helpers were written with the float64 runtime,
whose gate is the float64. **A helper is written by the gate of what it serves:
two float32 helpers in the float64 runtime were missing from every program that
called them and had no float64.** dom64's mutants on the board: 319 of 325 print
Go's output; the six others convert a float out of int16's range or a NaN, whose
result Go leaves to the implementation, and diverge after it -- m0161 and m0356
at their one such conversion. The board's NaN compares as Go's does, every
operator, and converts to -1 as an int16 and to MaxInt32 as an int32, where
GOARCH=386 gives 0 and MinInt32 (build/probes/progs/nancmp).
**dom65, a firmware update path** (2026-10-25), integer and byte work after four
float rounds: Intel HEX parsed a line at a time over bytes.Cut, segment
addressing with its offset wrapping in the segment, bad lines reported through
errors.As on a pool of *LineError, a 64 KiB image with a bitmap of the bytes
written, a firmware image encoded to HEX by append over a fixed buffer and read
back, five checksums from a table of function values, a NOR flash behind an
interface with a stuck bit, the controller on a goroutine, the boot check. The
host matched Go on its first build; the board's build did not fit a cog, main
holding 117 registers, most of them the three words of slice values passed as
arguments: the backend never gives such a temporary's registers back
(build/probes/regs: a compound literal, a block's local, one variable assigned
again -- three registers a site every way, short of a real call), so a Go-shaped
main with many `f(buf[i:])` is what outgrows the cog. Split, it matched on the
board. Its mutants: no silent fault, the three DIFFs documented differences.
**dom66, text on a character display** (2026-10-25): UTF-8 decoded by hand against
Go's range over a string, invalid bytes among the messages, word wrap with
hyphenation, the HD44780 ROM's codes by binary search, custom characters, the
display RAM printed through %q. Host and board matched Go on the first build. A
mutant put the bytes C2 8D in a row, and %q wrote them as they stood where Go
writes \u008d: the quoting helpers wrote every valid UTF-8 sequence as it stood,
and specs.go said so, Go's table of printable runes being one "this target has
no room for". The table the testing package had been handed for subtest names
since September is 1750 bytes; ogo_isprint reads it now, under %q of a string, a
byte slice and a rune, and %#U, refused for the same reason, is written.
**A limit kept for its cost is measured at its cost: the table "this target has
no room for" was 1750 bytes.** The same batch showed the mutant harness, run.py,
building its Go twins for amd64 where its header said 386: an int of 64 bits on
one side, so a mutant only a 32-bit int makes invalid passed as Go. Rerun at 386,
the six batches of dom61-dom66 gave the verdicts they had but for a fault fixed
since (dom64's m0353), a 64-bit overflow and a loop of 2^31 passes that times out. **A harness's header is checked against what it runs.** dom66's mutants on the
board: 359 of 359 print Go's output, one of them only once the harness read a
carriage return as Go wrote it -- run.py had read it as a line end.
**A STRUCT'S REGISTERS ARE GIVEN BACK** (2026-10-25). The cost dom63 and dom65 met,
three cog registers for every slice a function passes to a call, to the end of the
function, was the backend's: spin2cpp keeps a register local of several longs in
consecutive registers and its optimizer gives no subregister back. The user chose a
backend fix over an ogo fallback; SplitLocalStructs, carried in outasm.c.diff, splits
such a local into one local a long wherever nothing reads the longs as a block (the
record is doc/REGEN-HISTORY.md's of the day). It made 1165 of 1503 programs build
differently and smaller, every one printing on the board what it printed, and it made
one larger: functions that lost their moves fell under the backend's threshold for
inlining a marked function, and obeam's unchecked VM, its arena sized to the room
its checks leave, outgrew Hub RAM by 3 KB. The build's ladder, which compiles a
program plainer when it outgrows the cog, asks the hub too since. **A change that
makes code smaller makes more of it small enough to inline: a build at its limit is
asked again without the marks.** The two tests whose programs had been chosen for
the old limit, a crash past it and a switch's fallback, needed programs of the new
one: a hundred register arrays indexed in place for the crash, which the split
leaves together, and the fuzzer's seed 114 for the switch.
**dom67, a vacuum system's PLC** (2026-10-25), after the Spin2 one Rayman posted on
the forum: the scan loop over pins and two modelled I2C expanders, interlocks, a
safe state when the panel stops answering, a Modbus RTU server on a goroutine
handing its writes to the scan loop over a channel the loop answers inside a
select, the gauge cog parsing the gauges' lines, the LCD's status screen. Written as
Go, it met two refusals. A method value through a parameter, `in := c.pins.Input`,
is refused by design, and the refusal advised a function literal, which would
capture c and is refused as well: it says to call the method now. And a FALSE one,
older than this: a slice declared in a loop's body, `next := rest[1:]`, or from a
call's result, `tok, after, _ := bytes.Cut(rest, sep)`, holding a view of the
function's array could not be given back to rest, declared outside -- "backed by
local after ... does not outlive the block". The block rule asked where the SLICE
was declared, the mark that a slice views this frame being a bool; it carries the
block depth of the storage now, the deepest the slice was given, unknown where a
site cannot say (which answers the slice's own block, the old reading, and the
right bound: a view of storage deeper than its slice is refused where it is given).
The corpus's C was unchanged, every sweep in build/probes gave its verdicts, and the
rows refused stayed refused -- a view the inner block's own array, one given it on a
branch, two hops of views, a call's result, a range value. **A slice holds no
storage: a rule asking where a view's storage lives asks what it views, not where
the slice is declared.** Its first run differed from Go by its call counter alone:
the gauge cog made its note going back for the next line, while the scan loop ran on
-- the program's race. Then Rayman's own drivers, jm_i2c.spin2 and the eight-port
serial driver, were bound unchanged as two packages and run on the board, the serial
one printing through the console's pins once its transmit pin had a pull-up
(PU_NONE floats the line's high level, the same from a plain Spin2 top object).
Its 400 mutants against Go on the host: 339 print what Go prints, 23 panic as Go
does, Go and the compiler refuse 34 alike, and the four that differ are three
deadlocks Go reports and OctoGo waits out (DIFFERENCES.md) and a float far past
int32's range converted, which Go leaves to the implementation. On the board 362 of
362 print Go's output. No fuzzer part changed since dom66: a clean round.
**dom68, a G-code interpreter and motion planner** (2026-10-26): the job read a line
at a time -- comments, line numbers and RepRap checksums, numbers parsed by hand,
inches and millimetres, absolute and relative positions, G92's offset -- arcs cut
into chords within a tolerance, a planner of eight blocks limiting each junction's
speed by the deviation it allows and planning the entry speeds back from a stop and
forward from the block leaving, and each block's trapezoid handed over a buffered
channel of a struct holding float64s to a stepper goroutine, a Bresenham line over
the axes with AVR446's integer ramp, every step hashed through an interface. Written
against Go first, its two faults were its own: a whole circle cut into one chord of
no length -- the start's Atan2 at -pi, -0 being its y, the end's at +pi -- fixed by
the radii's cross and dot products, as grbl has it; and a modal G3 that made `G90
G20` an arc. math.Hypot is not used: Go's 386 build has it in x87 assembly, which may
round otherwise than the pure Go one this compiler takes. Host and board matched Go
at the first build, no refusal, main unsplit, and 19 variants on its own structures
gave their verdicts. Its 400 mutants against Go on the host: 314 print what Go
prints, 8 panic as Go does, 65 are refused alike, each for Go's reason; of the 13
that differ, 11 convert a NaN, an infinity or a float far past int32's range to an
int32, which Go leaves to the implementation (-2147483648 under Go's 386, 0 on the
host), one deadlocks (DIFFERENCES.md) and one panics on the stepper's cog while main
prints on. On the board 320 of 320 print Go's output, the two that loop for ever on
both sides left out. No fuzzer part changed since its board sweep (the float64
part's, seeds 1-300 drawing it, the night of 2026-10-25): a clean round.
**dom69, a device's settings in NOR flash** (2026-10-26): a log-structured key-value
store over a flash interface whose model loses its power after a given number of
bytes -- records committed in two steps under a CRC-16 and a sequence, a sector's
rollover, the oldest sector collected, mounting that repairs what a loss left -- and
the power cut at every byte of an update, of an update that collects and of a
delete, the key read back old or new and every other key whole. Its first build was
REFUSED, a false refusal of the plainest way to read into a buffer of one's own: `k,
err := s.key(&r, buf[:]); if err != nil { return -1, err }` -- "cannot return local
err, which holds a pointer into local buf". The summaries kept one answer for a
function, which parameters it hands back and not where, and a call of several results
gave every result that could hold a reference all of it. Each result position of a
return is summarised on its own now (resultPos, retSummary), by the same walk and the
same fixed point under a name of its own, and a destructure gives a result whose
position reaches no parameter, no receiver and nothing a parameter points at none of
the call's provenance (resultsCarryNothing). **A summary of a call is asked by
result: one answer for the whole call gives every result every argument.** Sweeping
the row found the summaries' two holes under it, both in every release, both a
caller handed back a view of its own dead frame -- `70 0 0 0` printed where Go prints
`10 11 12 13`. A BARE return returned nothing to them: `func f(buf []byte) (k
[]byte) { k = buf; return }`, in seven forms (one result and two, a method's
receiver, a function literal, an interface's method, a list assignment, an error); a
bare return returns the named results now (namedResultToks). **A return is asked in
every form: a bare one returns the named results, and under a defer every return
does.** And what a callee stores through a local's ADDRESS was never the local's to
the summaries -- `set(&k, buf); return k`, a method storing into a local receiver, a
store through a local pointer, `errors.As` into a local that is returned, a struct a
callee fills -- the call site's check marking the local for the body
(checkIntoArgsIn) and argLocal saying nothing propagates. A call handing a callee a
local's address is recorded (intoCand); once the summaries are closed, what the
callee stores there is what the local holds, and the functions whose locals gain a
binding are summarised again and the summaries closed again until none does
(applyIntoCands). **A binding a callee makes is asked of the closed summaries: a
local whose address a call hands on holds what the callee stores there.** With the
refusal lifted the host's compiler refused dom69's C: a named result the body
declares again, `state, _, err := header(sec)` in a loop, every return listing its
values, was declared and never read; it is marked used where the body redeclares it
(bodyRedeclares). Its 400 mutants against Go on the host: 233 print what Go
prints, 79 panic as Go does, 88 are refused alike, each for Go's reason, and none
differ; on the board 292 of 292 print Go's output, the 20 that run for ever on both
sides left out -- 7 of them still printing when the fifteen seconds the capture gave
ran out, a cut loop run to its end, and matching read to the end. The round found
silent faults: the count goes back to 0.
**dom70, a CAN network** (2026-10-26): three controllers on cogs and a bus that is
main's, every bit time each node's driven bit taken over a channel and the wired AND
handed back -- `level &= <-tx[i]`, channels an array of a package variable's makes,
directional parameters -- framing as a controller does (stuffing, CRC-15,
arbitration bit by bit, the ACK slot, error flags and the counters), ISO-TP above
it (a first frame, consecutive frames under flow control, a single frame), the bus
flipped once and one node's view once. Its first build was a SILENT FAULT: each
node's Summary, a literal of ~500 bytes sent back over a channel, logged one frame
of 24. Its field `log [24]rxLog`, rxLog holding a Frame that holds an array, took
the struct branch of the literal's deferred copy (recordStructLitFixup) with the
element's C type, an array position's ctype being its element's, and was copied
as one element -- `S{7, g}` for an `es [3]E` printed `7 1 0 0` on a P2-EDGE for Go's
`7 1 3 6`, in every position a literal stands (a package variable, a nested literal,
an array's and a slice's element, a result, a send, an argument, an address), in
every release. The host's compiler had refused the C, a missing-braces warning, so
no run case could hold the shape: **A form the host's compiler refuses is a form
nothing tests**, again. An array position takes the array's copy now; the interface
branch above it already asked. **A check asked of a position's C type asks first
whether the position is an array: an array's ctype is its element's.** Its 400
mutants on the host: 345 print what Go prints, 11 panic as Go does, 39 are refused
alike for Go's reasons, and the 5 that differ deadlock (DIFFERENCES.md); on the
board 356 of 356 print Go's output. A round with a silent fault: the count stays 0.
**dom71, a sealed telemetry link** (2026-10-26): SHA-256, HMAC, HKDF, ChaCha20,
Poly1305 in limbs of 26 bits and the ChaCha20-Poly1305 AEAD, written as Go's crypto
packages write them -- a digest copied to finish, Sum appending to the caller's
slice, Seal and Open behind cipher.AEAD's interface forwarding to generic ones --
and checked first against their RFCs' vectors; above them a device cog pairing with
the gateway by nonces, records sealed under (direction, epoch, sequence) nonces and
rekeyed every sixteen, a radio cog that drops, duplicates, swaps, replays, flips and
cuts, and a replay window of 64. Its first build was refused three times, each a
false refusal of a plain way to write it. A parameter given a view of a local of the
function's block, `var zero [32]byte; if len(salt) == 0 { salt = zero[:] }`: the
block rule counted the parameters a block outside the body's, where Go declares them
with its outermost locals, and advised "declare it where salt is" (blockDepthOf); a
function literal's were counted inside the blocks around it. **A block is counted as
Go declares it: the parameters are of the body's outermost block.** Then the error of
a method on a field beside a view of a local buffer, `b, err := gw.auth.Open(opened[:0],
...)`, and the error of the AEAD's Open, through the interface and forwarding `return
c.openGeneric(...)`: the per-result summaries were asked of a plain call alone
(resultsCarryNothing), of no implementation of an interface, and not inside a callee's
own summary, where a binding from a call of several results took the whole call and a
return forwarding one listed nothing (heldCallPos, forwards, posSummary).
**A position a summary keeps is asked wherever a call's results are taken apart: at
a call site, in a callee's summary, through an interface, and where a return hands
them on.**
Sweeping those rows (sweeps/param-block, 29 rows; sweeps/fwd-defer, 14) found four
faults, each in every release. The block rule's miscount had refused, by accident, a
bare return of a named result holding a local's storage, which no rule asked
(checkNamedReturns): **A rule refused by accident is a rule nobody wrote**, again. A
goto back runs what follows its label again, every declaration a new variable, and
the block rule counted that as the declarations before the label: `p = a[:]` of a
`var a` after the label kept the first pass's array, which the next pass zeroed and
wrote over, 3 printed where Go prints 1; a label a goto goes back to opens a block to
the rules now (emitLabeledStatement). **A loop is every way a statement runs again: a
goto back is one.** A deferred call's change to a named result was lost after `return
two()`, `1 2` printed for Go's `11 2`, through the registers and the caller's
storage, a method, an interface, a function value and a widened result, and a
deferred call reading the results saw zeros (emitDeferredThroughNamed); and the
summaries did not count a named result a deferred call sets after such a return, so
`defer put(&k, buf); return split(buf)` handed a caller's buffer back unasked.
**A return is asked in every form, a forwarded call among them.** Loud beside them:
`*p = nil` and `*p = &x` through a pointer to an interface or a slice stored one
word where the value is two or three, C no compiler takes (pointeeCType). One false
refusal stays, listed: an if's local kept by a parameter past the if, which needs no
heap where the block runs once (param-block r01). Its 400 mutants against Go on
the host: 303 print what Go prints, 33 panic as Go does, 50 are refused alike, each
for Go's reason; of the 14 that differ one deadlocks, and the others are a print
writing what it evaluated before a later argument panics (7, DIFFERENCES.md) or a
panic on the device's cog racing main's lines, which Go orders no better (9; 3 are
both). On the board 335 of 335 print Go's output, a 336th running on past Go's
time limit. A round with silent faults: the count stays 0.
**dom72, an SD card's FAT16 file system** (2026-10-26): under a data logger, written
against Go's os and io surface -- a block device behind an interface, a RAM disk of
128 sectors that fails a write or loses every write after a power cut, a one-sector
write-back cache, two FAT copies, a root of 64 entries and subdirectories of
clusters, VFAT long names in UTF-16 with their checksums and numeric tails, Files
with Read, Write, Seek, Truncate, Sync and Close answering as os.File does (EOF, a
*PathError that Unwraps to the device's *DeviceError), a bufio-shaped writer over a
CRC-32 writer over the file, a sensor cog, rotation, a sorted listing, read-back by
CRC, a seek past the end, a full card, a full root, a failed write and an fsck
repairing a power cut. The first domain program to build its strings in Builders
(the twin's Builder aliases its backing through unsafe, as OctoGo's String does).
Its first build was refused twice, both false. A method filling a caller's struct
with a pointer to itself, `*f = File{fs: fs, name: name}`, was taken to store the
name into the receiver; and a buffered writer whose receiver held a package error,
`b.err = err` with `err = ErrShortWrite`, to store through b into the package
variable. A store into a name's storage makes the value a PART of the name, which
is what a copy of the name carries; the question where a store THROUGH the name
lands followed the part as the name's value (landsIn; sweeps/part-store, 26 rows, 11
of them refused in every release). **A store through a name is asked what the name
IS, not what it holds: a pointer stored into it is reached only by a target that
goes through it.** Sweeping the row past its refusals found a hole in every
release: a string a Builder over a local array hands out is a view of that frame,
and only `gs = sb.String()` written out was refused. `s := sb.String(); gs = s`
printed eight NUL bytes for Go's "sensor-1", and so did a reslice, a struct's field
or an array's element given it, a helper building it over the caller's bytes, a
callee keeping it or handing a field back, a range value, one of several results
and a send (sweeps/string-view, 47 rows, 20 of them silent). Every gate asking a TYPE
whether a value can carry a reference -- the declaration's mark, a holder's field
read, the summaries' field names, a range value, a list form's result -- left the
string out, by a choice made for the ordinary string field, and the provenance that
knew better was asked at one spelling. **A value that may be a reference is asked
at every gate that asks a type whether it can carry one: a string a Builder hands
out was followed only where `sb.String()` stood written.** The marks are per
variable, so a string field read out of a struct that holds a view of the frame in
another field would be refused with it, and is not where the holder was declared
from a literal whose references hold no string, until it is marked again, ahead
of the read in a loop too (frameHolderPlain, carried by the loop seeds); a callee
keeping such a field is refused with it (listed, string-view o09). The Builder
itself held in an aggregate was the next row: `w.sb = NewBuilder(back[:]); gw = w`
kept a Builder over a dead frame in a package variable, each later write through it
writing into that frame, and `w.sb.String()` and `bs[0].String()` kept its bytes --
only a Builder DECLARED over the array was followed, the declaration's walk the one
place that knew NewBuilder holds its argument. And `var bs [2]Builder`, the only
Builder a program named, was C no compiler took: the Builder's needs were first met
inside a question that forgets what it mints (unminted), which dropped the
typedefs of `error` and of the pair while the names they were minted under, and
the flag saying the Builder was provided for, stayed. **What a question forgets of
what it minted, it forgets whole: a name cached and a flag set are minting too.**
Of 3865 probe programs none changed verdict. Then the board refused dom72's C: "Expecting
identifier after '.'" for `it.d = d` in `func (d dir) create(..., it *dirIter)`.
The backend's fault recorded for a parameter named like a member of its OWN struct
is wider: a by-value struct the backend keeps whole -- a member narrower than a
long, or an aggregate one -- cannot be named like any member the function selects,
of whatever struct (doc/param-named-like-any-member.c, measured in twenty
variants). **A backend fault measured for one type is asked of every type of its
size**, again: the struct's layout, not the member's owner, was the row. Its 400
mutants on the host: 317 print what Go prints, 11 panic as Go does, 72 are refused
alike; none differs. On the board 325 of 325 print Go's output, three more running
on past Go's time limit. One, m0215, stopped reading at its tenth line: the FAT
count written a byte late leaves it 0 and the root directory over the FAT, whose
first entries, listed as a name, hold the bytes 0xFF 0x00 -- loadp2's exit
sequence, which ends its terminal under `-t` whatever the program goes on to
print, and so `ogo run`'s and `ogo test`'s readings (their help says so now). With
the names printed by `%q`, in Go and here alike, the board prints all 92 lines of
Go's output; board.sh names a mutant whose Go output holds the sequence now,
rather than calling it a difference. A round with silent faults: the count stays 0.
**dom73, the network side of a sensor node** (2026-10-27): three hosts on an
Ethernet hub whose cable is a cog that delivers, drops, doubles or corrupts each
frame by an LCG's draw, and one stack for all three, written as Go's net package
and a small embedded stack are -- ARP with a cache holding what waits for an
answer, IPv4 fragmenting at an MTU of 256 and reassembling, ICMP echo and port
unreachable, UDP sockets as slots of the stack, TCP with retransmission, backoff
and go-back-N over sequence numbers that wrap; a DHCP client probing its offer by
ARP and declining the address a display holds, a resolver through compression
pointers, CNAMEs, NXDOMAIN and a cache with TTLs, *OpError and *DNSError built in
the error's own bytes. Its first build was refused twice, both false. A DHCP
message's options, `w.add(code, ip[:]...)` into a method doing `w.b = append(w.b,
v...)`, were "a slice backed by local ip ... stored in the receiver w": the
summaries read every argument of append after the first as kept, which an element
is and a spread is not -- a spread is copied, as copy's source is, and what is kept
is what its elements reach (sweeps/append-spread, 162 rows, the 90 valid ones
refused in every release, none of the 72 that keep a local let through before or
after). **What a spread keeps is what its elements reach: append's last argument
under `...` is read as copy reads its source, never as the slice it spreads.** And
`copy(addrs, c.addrs[:c.na])` out of a cache entry's `addrs [4]IP` was two types:
an array of a defined array type is laid out by its extents, `uint8_t
addrs[4][4]`, and its element's name, kept since 2026-08-18 for a method on
`pool[1]`, was not asked by a slice step, which named the row by its extents --
an [][4]uint8, which `%T` printed where Go prints `[]main.IP`, in every release
(sweeps/defined-row, 111 rows: 17 printed a wrong type, 24 were C the host's
compiler refuses, 21 were refused). A row minted for a slice of a `[2][3]Row` is
minted over Row now, `typedef Row ogo_arr_3_Row[3]`, where one typedef of the
extents stood for two Go types. **A name a resolution keeps for one question is
asked by every question of the type: the element's name was kept for its methods
and not for its slices.** Then the program's own: `AppendTo(nil)` panicked, append
not growing a slice (DIFFERENCES.md), and the DNS server's Serve outgrew the cog's
registers on the board and was split. On the board it prints Go's 121 lines. Its
400 mutants on the host: 337 print what Go prints, 10 panic as Go does, 49 are
refused alike; of the four that differ, two are a print and an append past its
capacity that DIFFERENCES.md lists, and two never acknowledge a FIN, so every
segment after it bounces through the cable's cog to the end of the run -- Go's
twin takes 0.4 s, the host's shim, its channel a rendezvous between threads, 21 s,
past run.py's limit, and given the time both print Go's every byte. On the board
all 346 that Go ends print Go's output, those two among them. A round with a
silent fault: the count stays 0.
**dom74, a polyphonic synthesizer** (2026-10-27): a Standard MIDI File's track
built in a buffer and played through a byte-at-a-time MIDI parser into six voices
of two oscillators on wrapping phases, ADSR envelopes, a state-variable filter in
int64 products, voice stealing, a pedal, pitch bend and an arpeggiator on MIDI
clock, Q15 samples panned into a soft clip and sent in blocks over a buffered
channel to the DAC's cog. Its first build never ended. The track's builder, `t =
ev(t, ...)` some forty times over a package buffer, sent the lifetime summaries'
walk from each argument (viaEdges) through the calls t holds -- all forty, a
binding being a held call -- and from each of their arguments t again, eight
levels down: forty to the eighth paths, each skipping only the calls on itself.
In a function of a parameter t, eight such statements took more than a hundred
seconds, in every release; the walks that had blown up before (math.FMA's
chains, `control(l.rx, ...)`) were each cut at the shape that showed it, a
scalar argument, a call on the path. An edge's gates are a SET -- it holds where
each gate does, in any order and however often (gatesHold) -- so what a value
reaches below a call is a function of the value and the levels left, and is kept:
by the name, for a value that is one, the forty arguments `t` being one walk. Sixty
statements compile in a tenth of a second; of 3871 probe programs none changed
verdict but dom74, and no program's C changed. **A walk whose answer is a set is
kept by what it answers, not by the path it took: a path through the calls a
rebound name holds was walked in every order of them.** On the board it prints
Go's 73 lines. Its 400 mutants on the host: 347 print what Go prints, 15 panic as
Go does, 34 are refused alike; of the four that differ, three deadlock, which
OctoGo does not report (DIFFERENCES.md), each having printed Go's every line
before it, and one is a printf of a voice it steals writing its line up to an
index of -1, which DIFFERENCES.md lists too. On the board all 362 that Go ends
print Go's output. No fuzzer part changed since dom73. A clean round, the first
since dom68: the count is 1.
**dom75, compressed assets in a firmware's flash** (2026-10-27): compress/flate's
decoder ported over storage the caller hands it -- its goto-driven huffmanBlock,
its step functions as method expressions, `*f = decompressor{...}` reading the
fields it keeps, the overflow tables cut from a pool where Go makes them -- behind
zlib's reader with a preset dictionary and gzip's with an embedded Header, Latin-1
names, FEXTRA, FHCRC and members read one at a time; io's ReadFull and CopyBuffer
and a bufio reader over one that trickles bytes and now and then none; the
firmware's own encoder, LZ77 over hash chains with a lazy step, Huffman lengths
limited as JPEG's Annex K.3 does, each block stored, fixed or dynamic as it costs
least; a flash cog streaming a gzip archive page by page over a buffered channel,
once with a page its ECC check spoils, and a logger cog compressing its log while
the archive is read; streams Go's compress packages wrote, decoded, and the one it
writes, decoded by Go's; bit flips, cuts and eleven blocks built by hand to break
each rule the decoder checks. Its first build was refused twice. The compressor, a
package variable, keeps the Writer it is handed, so a local Sink would have
dangled: right. And `gw.Close()` of a local writer whose Extra viewed a local
array, the compressor keeping gw.w, a package Sink: false. The holder marks are per
variable, and a summary keeps what a receiver or a parameter holds whole, so a field
that can hold a reference, read out of a struct with a view of the frame in
another field and kept, is refused -- `g = z.w` for a z.w that is `&pkg` as much as
a method keeping it (sweeps/field-holder, 32 rows: the 8 that keep the view or the
struct are refused as they must be, and 23 of the 24 that keep only the other field
are refused too, in every release; the one taken is a constant string read out of
a literal's holder, frameHolderPlain). dom72's string-view o09 is one of its rows.
noteFrameHolder's comment had priced the per-variable mark at one rare program,
which overwrites the field it marked and then hands the struct on. **A cost a
comment calls rare is swept before it is believed: the per-variable mark was to
refuse one program, and it refuses every field kept out of the holder.** Listed;
the extra bytes are a package array. Host and board print Go's 106 lines, the
first build of each. Its 400 mutants on the host: 329 print what Go prints, 30
panic as Go does, 40 are refused alike, and the one that differs is a printf
argument dividing by zero after the arguments before it printed, which
DIFFERENCES.md lists. On the board all 357 that Go ends print Go's output -- seven
of them only when run again: they panic before their first line, and the harness,
waiting for as many lines as Go printed, stopped two seconds into a load that takes
longer at this size; it waits for the panic now. No fuzzer part changed since
dom74. A clean round: the count is 2.
**dom76, configuration and telemetry over JSON-RPC on a serial line** (2026-10-27):
encoding/json's scanner ported whole -- its step functions as values in a field, the
parse stack over the scanner's own array -- with Valid, Compact, Indent and
HTMLEscape over buffers the caller hands them, the encoder's appendString and its
safe-set tables, and the decoder's scanWhile, rescanLiteral, skip and unquoteBytes,
surrogate pairs and all; values bound by hand where Go reflects, through targets
behind two interfaces, with Go's type errors and the field's path; strconv's
ParseInt and ParseUint, and ParseFloat's exact paths and its multiprecision decimal
for float64 and float32, ported; unicode/utf8 ported; a server answering single
calls, batches and notifications through a table of method expressions and modules
behind an interface; COBS frames with a CRC-16 over buffered channels, a line that
spoils frames both ways, a client cog that retransmits, the server answering a frame
sent twice from what it kept. Its first build was not refused, and its host build
failed: decode.go's kindName ends in `panic(phasePanicMsg)`, a terminating statement,
and the host's compiler, not told that the runtime's panics do not return, warned
that control reached the end of a function of a result. The target's compiler took
it, and every program with such a function failed the host build in every release --
TestEmitCRun fails on a warning, so no run case had one. The host shim declares
ogo_panic and ogo_panic_end noreturn now, the emitted C as it was.
**What the target's runtime does, the host's compiler is told: a panic it took for a
call that returns made every function of a result ending in one a form nothing
tested.** The one Go spelling it could not keep, `ParseInt(string(item), 10, 64)`,
is refused as specs.go says -- Go copies the conversion too, onto the heap past 32
bytes -- and was written as a copy into storage the decoder owns. Host and board
print Go's 500 lines, the first build of each once the shim knew.
Its 400 mutants on the host: 315 print what Go prints, 22 panic as Go does, 47 are
refused alike; of the 16 that differ, 12 deadlock, which DIFFERENCES.md lists, each
having printed Go's lines before Go's report, 3 append past a slice's capacity
(DIFFERENCES.md) after Go's lines, and one converts 1e26 to int64, a value Go's spec
leaves to the implementation -- the twin built for amd64 prints what OctoGo prints,
the 386 one another. On the board all 332 that Go ends print Go's output, one only
when run again: it panics in the middle of a line, `utf8:` before the message, and
the harness, cutting at a panic that begins a line, held the board's message to
Go's trace; it cuts where the panic begins now, as the host's comparison does. No
fuzzer part changed since dom75. A clean round: the count is 3.
**dom77, a sensor node's messages in protobuf's wire format** (2026-10-27, the first
round against v1.0.0-rc.1): protowire ported as written -- the unrolled varints, tags,
fixed32 and fixed64, bytes, groups with consumeGroup and consumeFieldValueD recursing
under a depth limit, zigzag, ParseError's codes -- with math/bits' Len64; the messages
as protoc-gen-go would shape them, written by hand over views of the frame: sint32 by
zigzag, a packed field that takes unpacked elements, an embedded message merged field
by field, unknown fields kept whole and written back, repeated fields in storage the
caller owns; a protoscope-style dump; encoding/base64 ported, its four encodings,
Strict and the eight-byte path; a CRC-32; a producer cog framing twenty batches onto
base64 lines over a buffered channel, some spoiled on the way. Its first build was
refused four times. CorruptInputError returned as an error: an interface holds a
pointer here, and the error is package storage. A batch's readings as a run of the
caller's arena, decoded by `m.Readings[i].unmarshal(v, a)`: the arena's storage is
stored two pointers past the receiver, which the summaries take to outlive every
frame; listed, the batch holds its repeated fields' storage as nanopb lays a message
out. `bt2.Unmarshal(b, &a)` for a b that `bt.Marshal(frame[:0])` returned, "b, whose
contents hold a pointer into a slice literal's backing array": a []byte's contents
were held to the marks a call over a holder gave it -- fixed, the contents of a slice
of what holds no reference reach nothing -- and, reducing it, the summaries read
ConsumeBytes, `return b[n:][:m]`, as b's contents. That is a SILENT FAULT: a callee
keeping or handing back a view of a view of its parameter kept the caller's local
array past its frame, `2 0` printed where Go prints `2 2`, and a slice step after a
slice expression in parentheses, `g = (a[:])[1:]`, was no view of the frame to the
caller's own rule. **A rule read off one step is asked of a chain of them: a view of
a view is the view, at any length.** sweeps/reslice, 396 rows: 123 unsound before,
none after. Its controls met a loud fault: an append to a `[][]*int` wrote C naming a
typedef nobody declared, a slice's element read back off its C name with every
"_ptr" taken for a star; it is the element the name was made with now, and an
"_ptr" an element spells itself is "_ptrx" in a name, so that a `[][]*int` and a
`[]*[]int` in one program, or a `[]*Point` and a `[]Point_ptr`, are two names. And asking the contents
rule its row found a second silent fault: what a call hands back HOLDS was asked
nowhere a result is bound -- `b := get(s); gk = b[0]`, for a get handing back a slice
of pointers to the caller's locals, kept a local's address, `231` for Go's `7` -- and a
method handing back what its receiver holds, `return h.s`, by pointer or by value,
was summarised as handing back nothing. **What a call hands back is asked where it is
bound as where it is written, and a method is asked what its receiver holds as well
as what it is.** sweeps/result-contents, 190 rows: 69 unsound before, none after;
nine of its controls, a value holding a pointer to a local, are refused as the field
read written out is, the marks being one level. Both faults in every release checked,
v0.40.0, v0.50.0 and v0.59.0, the parenthesized reslice since v0.50.0. The fourth
refusal, `rm.unmarshal(e, &a)` in a range over an array of slice literals with rm
declared before the loop: a literal's backing read in an inner block is dated to that
block; listed, the reading is the loop's own. Its main then outgrew a cog
(testMessages, 162 registers) and was split. Host and board print Go's 250 lines. Its
400 mutants on the host: 341 print what Go prints, 27 panic as Go does, 31 are refused
alike, and the one that differs appends past a slice's capacity (DIFFERENCES.md)
after Go's lines. On the board all 366 that Go ends print Go's output. No fuzzer
part changed since dom76. A failed round: the count against the candidate is 0, and
its fixes are the next candidate's.
**dom78, a scheduler on a real-time clock** (2026-10-28, a round against the code
meant for v1.0.0-rc.2): Go 1.20's time package ported as written -- the
absolute-epoch date arithmetic, Date's normalization, AddDate, ISOWeek, Sub's
saturation, the named layouts, nextStdChunk, appendInt and the format loop, Parse
and its ParseError with time's quote, Duration's String, Round and ParseDuration --
over fixed zones from a pool; sort (Go 1.17's quickSort, heapSort, Stable's
symMerge, Search) and container/heap with its PriorityQueue example ported;
robfig/cron's six-field specs as bit sets, the descriptors and @every, and its Next
with `goto WRAP`; a clock cog sending 400 RTC readings over a buffered channel to a
main cog running the due jobs off a heap of entries, function values in their
fields. Go's own twin printed wrong Unix times first: absoluteToInternal was
misremembered, and Go 1.20's is `(absoluteZeroYear - internalYear) * 365.2425 *
secondsPerDay`. Then `Sort(&ds)` over a local array of records holding a Time and a
string was refused, "its parameter 1's contents are stored where they outlive every
frame": Swap's `s.r[i], s.r[j] = s.r[j], s.r[i]` stores two pointers past its
receiver, dom77's listed refusal, which refused sorting any local slice of pointers
or of structs holding a reference, in every release; the arrays moved to package
scope. Then the host build failed: `static const int64_t absoluteToInternal =
(0xFFFFFFBBF2EE9140ULL * 365.2425 * 86400);`. That is a SILENT FAULT: a typed integer
constant whose expression passes through a float, `const p int = 0.29 * 100`, was
written as its expression, which C computes in doubles -- 28 on the host for Go's 29
-- and on the board, whose double has 32 bits, `const k int64 = 9.2 * 1e18` printed
-2147483648 and a uint32 of 4.294967295e9 2147483648, the build saying nothing. The
integer fold does not read a float, and the exact fold's value, of a float kind, was
not taken for the integer it is. A variable's value, a local's, an argument, a
literal's element, a case and a conversion `int64(9.2 * 1e18)` were each right. **A
typed constant takes its value from the exact fold, whatever kind the fold answers:
a whole float is an integer to an integer type.** In every release checked, v0.50.0,
v0.59.0 and v1.0.0-rc.1. Its main then outgrew a cog, parse holding 183 registers,
and was split as the message says: its state into a struct, its switch into a
method. Host and board print Go's 477 lines.
The listed refusal was fixed, a value read from the elements it is stored among
moving within them (storesBack), and its controls found a SECOND SILENT FAULT: a
store through a method's result, `t.cur()[i] = t.cur()[i]`, and reduced, `t.q[0] =
t.getp()[0]` in a method for a getp handing back `t.p`, kept the caller's local
address in package storage, `32766` printed where Go prints `41`. dom77 had asked a
caller's statement what such a method hands back; a callee's summary asked only
whether it hands back the receiver itself, at a call's result read through (the
derived edges) and at an argument passed on (the gates). **A rule a caller's
statement asks of a call is asked by a callee's summary too: what a method hands
back of what its receiver holds was followed where a statement read it and nowhere a
summary did.** sweeps/callee-recv-contents, 456 rows (five getters, four ways to a
receiver, three uses, five sinks, each with a control over package storage): 202
unsound in v1.0.0-rc.1, none after, every control building. In every release
checked, v0.50.0 and v0.59.0 among them. Followed, the gate refused dom77 itself:
`bt2.Unmarshal(b, &a)` for a b its Marshal built by appending a field's bytes, the
bytes a summary one level deep takes for everything the receiver's struct holds.
**A summary kept one level deep is asked what the level holds: the contents of a
[]byte are bytes, and a callee keeping them keeps nothing of the struct they were
copied from** (paramContentsInert, the call site's contentsRef asked of a callee's
parameter). Every host probe and sweep answers as before; 943 refused mutants are
refused still; p2-11's and obeam's binaries are unchanged. Its 400 mutants on the
host: 325 print what Go prints, 35 panic as Go does, 37 are refused alike, and of
the 3 that differ two append past a slice's capacity, Go running out of memory
growing it, and one panics in a String method printf calls, which fmt recovers
from (both DIFFERENCES.md). On the board 342 of the 345 Go ends printed Go's output;
m0123, m0185 and m0351 stopped a few seconds in, each at the line it stopped at
before, and printed nothing in 30 minutes more, where Go and the host run each in
0.2 s. They were taken at first for slow, cut short by the run's limit. That is a
THIRD SILENT FAULT, the backend's: a function with no frame of its own that passes a
struct by value -- Time.Minute as Go writes it, `return int(t.abs()%3600) / 60` --
copies the struct onto the stack for the call, `add ptra, #16`, and nothing gives
the copy back. m0351, instrumented, followed Go's trail through cron's Next pass for
pass and died in a printf at pass 10835, a local's address climbing 32 bytes a pass
to 0x7d430 of Hub RAM's 0x80000. spin2cpp's AstFuncTempMemory makes the alloca
without setting uses_alloca, by which the asm backend gives a function a frame and
the inliner leaves it alone; upstream's own stest184 golden had pinned the leak. In
every release checked (v0.40.0, v0.50.0, v1.0.0-rc.1), under the backend before
2026-10-25's regeneration too, and in dom78 itself, whose searches are short enough
never to run out. **A run cut short on the board is run again past its time before
it is called slow: a program that stops printing where Go and the host finish in a
fraction of a second has died.** Fixed in the backend (internal/functions.c.diff's
second hunk, the user's call, the five backends regenerated;
doc/struct-argument-copy-frameless.c), and every target build's listing is read for
such a function now (stackGivenBack). **A copy the backend makes for a call is asked
where it is given back: a function with no frame gives back nothing, and every
listing is read for one.** sweeps/frameless-copy, 72 rows (eight types, nine ways to
hand a value on): 18 died on the board and 2 leaked less than the stack holds, among
them every call through an interface of a value method, whose thunk the emitter
writes frameless; none after. One row differed both ways, and that is a FOURTH
SILENT FAULT, the emitter's: a struct embedding a defined array type, `type D struct
{ T; z int }` for a `type T [3]int32`, has a member of the typedef's name, `T T_`,
with no extents of its own, and four questions asked a field's extents alone. `D{v,
4}` initialized the member with v's address, in silence on the target (the sweep's
row printed 225637752 for Go's 375000) and refused by the host's compiler; a D was
copied by assignment, which the target refuses; `d == e` compared the members'
addresses, false for equal values on both; and its zero was braced as a scalar's.
**A question whether a field is an array asks its type as well as its extents: an
embedded defined array carries them in its typedef's name** (fieldDim). In every
release checked (v0.40.0, v0.50.0, v1.0.0-rc.1). dom78's 345 mutants that Go ends
print Go's output on the board under both fixes. No fuzzer part changed since dom77.
A failed round: the count is 0, and its fixes are the candidate's.
**dom79, signed firmware updates** (2026-10-28, the first round against
v1.0.0-rc.2): Ed25519 as golang.org/x/crypto wrote it over ref10 in 2020,
edwards25519.go and const.go copied as they stand -- [10]int32 field elements with
int64 products, FeCombine of ten int64 parameters, feSquare of ten int64 results,
the signed carries, ScReduce and ScMulAdd over two dozen int64 limbs, the base point
tables, 30 KB of static initializer; SHA-512 as Go 1.27's
crypto/internal/fips140/sha512 writes it, all four sizes, Sum appending to the
caller's slice from a copy of the digest and the short sums through a
slice-to-array-pointer conversion; ed25519's key derivation, Sign and Verify in the
outlined form Go 1.15 gave them, over storage the caller gives; encoding/hex,
crypto/subtle's compare and hash/crc32's simple table ported. The program runs RFC
8032's tests 1-3 and signatures that must not verify, S+L among them, which only
ScMinimal refuses; sixteen images signed by a build server, a manifest of 108 bytes
and a payload whose first bytes are a self-test for a little stack machine; an
uploader cog streaming them stop-and-wait in CRC-32 frames over a buffered channel
of structs holding an array, spoiling, dropping, repeating and truncating frames and
tampering under a good CRC; the main cog checking each manifest's rules (a key known
and not revoked, a beta key only for a beta image, the security epoch, rollback),
verifying, hashing the payload as it arrives, installing into the A/B slot not
running and booting through the self-test, an image that never confirms itself
rolled back. Its first build was refused twice, each as specs.go says: hex's
`return i, InvalidByteError(p)`, an interface holding a pointer here, and `return
string(hexBuf[:n])`, a conversion Go's compiler allocates for where it is returned;
the error was kept in a package variable and the bytes printed with %s. The host's
compiler warned twice, at a local array only stored into, the dead tmp2 of FromBytes
as x/crypto wrote it, and at a package variable nothing reads, ed25519's A: a
program with either fails TestEmitCRun's host build, a warning failing it, though no
behaviour rests on a variable nothing reads and the target's build is silent; the
host binary was built without -Werror, as run.py builds a mutant's. Host and board
print Go's 95 lines, the first build of each; on the board the program runs 17.5 s,
a Verify about 0.5 s. Its 400 mutants, drawn outside the tables (whose 8000
literals would take most of them, each a table both sides compute alike): on the
host 356 print what Go prints, 16 panic as Go does, 27 are refused alike, and the
one that differs appends 64 bytes to a slice of length 1 and capacity 64
(DIFFERENCES.md). On the board all 372 that Go ends print Go's output, one only
when run again: its wait for the board lock ran out behind another session's job,
and the harness held the empty capture to Go's output; it waits again now and
names a mutant it never ran. No fuzzer part changed since dom78. A clean round:
the count against the candidate is 1.
**dom80, an oscillatory rheometer's measurement chain** (2026-10-28, the second
round against v1.0.0-rc.2): gonum v0.8.2 ported as written -- the last release whose
FFTPACK translation is real-valued -- dsp/fourier/internal/fftpack whole, rfft,
cfft, cost, cosq, sint and sinq over the two- and three-dimensional array views
their methods index, dsp/window, floats' Sum and MaxIdx, stat's means, variances,
covariance, Correlation, CircularMean, LinearRegression and RSquared; every
transform there and back at lengths of 60, 77 (the general radix, 7 x 11), 128, 61
and 59; a sampling cog rotating its drive phasor sample by sample over a material of
three Maxwell modes that softens at large strain and stiffens at rest, ranging and
quantizing strain and stress into blocks of counts over a buffered channel of
structs holding two arrays, through frequency, amplitude and time sweeps, drives
between bins, a channel left at its highest gain, a stalled drive and a lost block;
the main cog reading G', G'', tan delta, |eta*| and the odd harmonics off the real
FFT, the noise left once they are taken out, the energy a cycle dissipates, the
envelope of the analytic signal, the crossover, the linear viscoelastic limit and
the gel point; a thixotropic flow curve fitted to Bingham and to Herschel-Bulkley.
Its first build was refused, "non-constant array bound", at `var stepErrs
[len(plan)]StepError` above `var plan [nSteps]Step`. A FALSE REFUSAL: every type and
constant is resolved before any variable, and variables in source order, so len or
cap of a package array declared below a bound, or named from any type or constant,
met an array with no type recorded -- `const n = len(plan)` above plan was "len is
not a constant" -- in every release. The type is read off the declaration now
(specVarTypeAt), and a read that runs into a declaration still being resolved
answers nothing, as Go reports a cycle there: `const n = len(plan)` for a `var plan
[4]S` and a `type S struct{ v [n]int }`, through a pointer, a slice, a function's
parameter or a field the length does not read. Made to compile first, eight such
cycles Go rejects compiled -- HEAD had refused each only by accident -- so the read
asks every type the array's type reaches whether it is settled (specTypeSettled).
**A shape made to compile is asked what Go refuses near it: a refusal by accident
was refusing a cycle too.** And what the read reports is trimmed to the spec read,
the spec's own resolution reporting it again; what it reports of a declaration
resolved on the way, for good, is kept. Listed: a type naming such an array whose
element type is declared below the type, types being resolved in source order.
Asking the row found an older false refusal beside it: a value list of package
arrays or slices, `var p, q = [2]int{1, 2}, [5]int{3}`, "cannot infer a type for the
package variable" -- and with the type written "unsupported type" -- in every
release; such a list is written name by name now, as a local's is, and every list
that compiled keeps its C. NewValues, a make of n weights returned, is a heap's and
was left out. On the target the program needed more registers than a cog has:
FFTPACK's radfg and radbg and cfft's pass each exceed the backend's limit for one
function, which ogo's message does not name, and split once their parts exceeded the
pool the cog has left (radbgSums 150 registers, radfgTwiddle 144, of about 110),
each accessor's float64 result being a C local of two words. Split at their loops,
as the message says, the split being the program's (dom63); Go's output unchanged by
it. Host and board print Go's 120 lines, the first build of each. Its 400 mutants
were drawn after the split; a first 400, drawn before it, were clean on the host and
built for no cog, a batch for the board being drawn from the program the board runs.
On the host 326 print what Go prints, 41 panic as Go does, 33 are refused alike. On
the board all 367 that Go ends print Go's output, one only when run to its end:
m0285's trial factors {3, 4, 2, 6} leave 60's 5 unfactored, and the search counts j
through its wrap to Go's index panic, 2^31 passes in 4515 s from the load to the
panic. The harness had read two seconds past the last line Go prints before the
panic, its time limit never reached, and called it a BOARD DIFFER; where Go panics
it reads until the board's panic now. No fuzzer part changed since dom79. A clean
round: the count against the candidate is 2.
**dom81, an instrument panel's display** (2026-10-29, the third round against
v1.0.0-rc.2): golang.org/x/image v0.45.0's vector rasterizer, both paths, held to
each other, math/fixed, font's Drawer and basicfont's 7x13 face with its 7488 bytes
of mask, Go's image geometry and images, image/color's colours and Palette,
image/draw's DrawMask with its fast paths and FALLBACK1.17, and drawPaletted's
Floyd-Steinberg, ported as written, the colours put into interfaces by their
addresses and the buffers package arrays; a gauge swept through ten readings in
dirty rectangles, a bar graph, a trend stroked on both paths, an alarm dithered to
sixteen colours, sent to a display cog modelling an ST7789's CASET, RASET, RAMWR and
MADCTL over a buffered channel of SPI frames. Its first build was refused three
times and failed the cog once. `Point52_12{...}.Add(...).Sub(...)` was "cannot infer
a type": a struct literal took one method call and no more (a FALSE REFUSAL, fixed,
and with it the methods of an interface, a defined slice and a pointer one hands
back, and several results at the end). vector's own `if src, ok := src.(*Uniform);
ok` was C both compilers refused, the new name read in its own initializer, and
`Index(&c)` of a ColorRGBA64 parameter drew a backend warning, the target passing
such a struct by reference to a copy (two LOUD faults, fixed). `s :=
string(buf[:n])` was refused by design, and the labels went through DrawBytes, as
x/image writes them for that. The cog's registers were over by 41, and drawPaletted,
DrawMask and vectorChecks were split, the split the program's. Host MATCH, and on
the board the Floyd-Steinberg pass dithered to noise: `eg -= palette[bestIndex][1]`
subtracted a register no instruction wrote. A SILENT FAULT of the C backend, in
rc.2's own compiler and in every release checked since v0.40.0: its rewrite of `x
op= y` loads nothing for an element of a row whose index holds a call, and in a
checked build every index but a constant one is ogo_bound's
(doc/compound-row-element.c). The emitter had bound such an operand since
flexprop#106, for an array member reached through a call, and its gate asked the
operand for a selector, which a row has none of. **A workaround's gate is asked of
every shape its fault takes: the fault was an array-typed value reached through a
call, and the gate asked for the member that made one in the first shape.** The
listing was the witness, a register read and written nowhere, and every listing can
be read for it (build/probes/tools/unwritten.py). **A dropped load leaves a mark in
the listing: a register a function reads and no instruction of it writes.** Swept,
twelve element types by every operator by eight operands by three statement forms:
rc.2 dropped the load in 49 functions of 32 bits, `+=` `-=` `&=` `|=` `^=` and `*=`
of a constant column past the first, crashed the backend at 16 bits and was refused
at 8; bound, all of them print Go's output on the board. A second silent fault came
of the octoforth session's report, a parameter named like a package function taken
for that function used as a value -- stack checks no run needs, and a goroutine
refused its bound (a false refusal, fixed: a name the checker read as a variable is
no function value): its run case's goroutine printed its last line and main returned
as it received, and on the board the newline came out as 0xfe. Ending the program,
main stopped every other cog at once, and a stopped cog resets the smart pins it
drives, the serial line's where no other cog drives it, the byte in flight with it;
in every release since v0.50.0. The end takes the stdio lock and drains the line
first now. **A program's end is asked what the line still holds: the byte a stopped
cog was shifting out was the program's last.** Not fixed, listed: a comma-ok
assertion in a for clause's init, and a parenthesised element type in a composite
literal. Its 400 mutants: on the host 325 print what Go prints and 2 run past the
time on both sides, 28 panic as Go does, 44 are refused alike, and the one that
differs stores a command's byte after its frame is sent and deadlocks, Go saying so
and OctoGo waiting (DIFFERENCES.md), on the board too, Go's lines printed to there.
On the board 349 of the 353 that Go ends print Go's output; the four others convert
an infinity, a NaN or a float past int32's range to an integer, which Go leaves to
the implementation, and part from Go's output at the first such conversion, as their
twins, made to report each, show. No fuzzer part changed since dom80. A failed
round: the count is 0, and its fixes are the next candidate's.

**dom82, a temperature controller on a Modbus RTU line** (2026-10-29, the first
round against v1.0.0-rc.3): github.com/goburrow/modbus v0.1.0's client as the
master, its eleven functions, the RTU, ASCII and TCP packagers, the serial
transporters' reads over io.ReadAtLeast and io.ReadFull and the TCP one's header,
length and flush, its tests' vectors; github.com/tbrandon/mbserver's server on a
cog, its table of function handlers, its RTU and TCP frames and exceptions, the
handlers it lacks registered beside them and an ASCII frame it has not; behind it a
PID loop in float64 over a heater with dead time, alarms and a FIFO of events;
between the cogs a line of two channels that splits, loses, flips and cuts frames
by a generator of its own, and the master retries. Ported as written, but where the
language says otherwise: the frames in the packagers' and the server's buffers, the
register maps package arrays, fmt.Errorf in a package Builder. Its first build was
refused four times. `return []byte{}, &IllegalDataAddress`, every mbserver
handler's answer to a bad request, was "cannot return a slice literal, whose
backing array is this function's": with no elements its length and capacity are 0
and nothing is reached through it (a FALSE REFUSAL, fixed: an empty slice literal
reaches nothing). `str := string(aduResponse[0:1])` was "a string conversion needs
allocation", where Go's compiler says the conversion does not escape and makes it
on its stack -- by the rule that a refusal for what a construct costs asks what
Go's compiler pays for it where it stands, a false refusal (listed). mbserver's
`[256](func(*Server, Framer) ([]byte, *Exception))` did not parse, dom81's listed
parenthesised element type, here in an array type (listed). And the slave's
request, a local, was refused to NewRTUFrame, which keeps a view of it in the
package frame -- rightly: in Go it goes to the heap. Host and board printed Go's
152 lines the first run. Its 400 mutants, drawn outside the two CRC tables: on the
host 291 print what Go prints and 2 run past the time on both sides, 34 panic as Go
does, 72 are refused alike, and the one that differs sends the stop after waiting
for its answer and deadlocks, Go saying so and OctoGo waiting (DIFFERENCES.md). On
the board all 325 that Go ends print Go's output. No fuzzer part changed since
dom81. A clean round: 1 of 3 against rc.3.
**dom83, QR codes on an instrument's labels and display** (2026-10-29, the second
round against v1.0.0-rc.3): rsc.io/qr v0.2.0 ported as written, gf256's field,
generators and Reed-Solomon encoder, coding's versions, encodings, bits and plan of
every pixel's role and its masks, qr's Encode and png.go's PNG writer with its own
deflate of fixed Huffman codes, adler32 and crc32 behind hash.Hash32, and the
packages' tests; and beside it a scanner's side: the format bits read back to the
nearest codeword, the codewords by the plan, each block's syndromes, the segments
decoded to the text, modules flipped to see it caught, the mask Encode leaves as a
TODO chosen by ISO/IEC 18004's four penalty rules, the PNG read back through
dom75's inflate and zlib reader, every pixel held to the code's, and a label
printer cog burning three codes a dot line at a time off a buffered channel. Its
first build was refused at posBox's `p := pos` of a `pos := Position.Pixel()`,
"cannot use p of type uint32 as type Pixel": a method of a typed CONSTANT was a
call the checker's walk typed nothing for, and its variable had the flags' uint32
and no name. The other way round, `var u uint32 = pos`, a Pixel into another
defined type, into a uint32 parameter or into arithmetic with a uint32 -- programs
Go rejects -- built, in rc.3 and every release checked since v0.40.0: a SILENT
FAULT of the checker (callChainWalk asks callResults for a constant's method now,
by constTypeName, the constant's spec's type or the one its initializer names, one
helper for the walk, callResults and checkMethodCall; and `lib.K.M()` in the
walk's import case). `Position.Pixel().Next()` named the constant in the C (a LOUD
fault, fixed in chainCText). **A head a walk types is asked in every kind a name
has: a constant is a receiver too, and its method's result was typed by nothing.**
Swept, sweeps/const-method: 135 rows, nine shapes of the value by nine positions
and six Go rejects, and 56 across a package boundary; 89 and 21 wrong before, none
after. `png := c.PNG()` of a c pointing at a local QRCode, the bytes the package
writer's, was "a slice backed by local png": a slice a method hands back through a
pointer to a local is taken for the local's, whatever the method returns (a FALSE
REFUSAL, listed; the program uses a package code). Making it build opened a hole
(string-view b04), and the change went; the row's other side was the second silent
fault. `func deep(v *V) *int { return v.w.ptr() }`, `ptr` handing back `w.p`, made
no edge in deep's summary for a receiver in what a parameter holds, and `gp =
deep(&v)` kept the address of the local v.w.p pointed at: the package variable read
a dead frame, and so did a value method, the result bound to a local of the callee
first, a method of V, two pointers past the parameter and a slice handed back so.
And `return v.w.name()` of a method handing back `w.sb.String()` kept a view of a
local array the Builder was made over: a Builder was counted as holding no
reference where a summary asked a struct's fields -- the gate dom72's rule names,
asked by the summaries without the Builder. Both in every release checked since
v0.40.0; a receiver in a parameter's contents makes a contents edge now, and a
Builder carries a reference. **A receiver a summary follows is asked where the call
finds it: a method called on what a parameter holds hands back of the parameter's
contents.** Swept, sweeps/recv-in-param, 41 rows: 17 read a dead frame before, none
after; two pointers past the parameter is refused over package storage too, the
summaries being one level deep. Not fixed, beside the listed refusal: the test's
`var p Plan`, kept by NewPlan in views of its own grid, refused rightly (Go moves
it to the heap); the printer's channels made in a function and handed to its cog,
refused by design; and the cog's registers, lplan and testGaussJordan split, the
split the program's. Host and board print Go's 127 lines. Its 400 mutants: on the
host 302 print what Go prints and 3 run past the time on both sides, 56 panic as Go
does, 38 are refused alike, and the one that differs starts the printer cog after
main waits on it and deadlocks, Go saying so and OctoGo waiting (DIFFERENCES.md).
On the board all 358 that Go ends print Go's output. No fuzzer part changed since
dom82. A failed round: the count is 0, and its fixes are the next
candidate's.
**dom84, an environmental station's sensors** (2026-10-29, a round against master
on dom83's fixes, the rc.4 candidate): periph.io/x/conn v3.7.2's physic units --
eleven of them, each String and Set, the decimal parser and its overflow checks --
conn, i2c, mmr's Dev8 over encoding/binary's byte orders, onewire's Dev, CRC and
Search, and the Playbacks of conntest, i2ctest and onewiretest; periph.io/x/devices
v3.7.4's bmxx80, ina219, mcp9808 and ds18b20; with the packages' tests and their
recordings of real chips, physic's tables generated from units_test.go, and
bmx280_test.go's float64 and int32 compensations. Then a station: a bus cog serving
three clients over channels, modelling a BME280, a BMP180, an INA219, an MCP9808
and three DS18B20s answering a ROM search bit by bit, read 24 times through the
drivers with limits parsed by the units' Set, a sea-level pressure and a dew point
in float64, and the BME280 in normal mode read by a cog of its own. Its first build
was refused at bmxx80's wrap: `name := arena.String()[m:]`, "cannot use name as
string value in argument to cat: it is a slice". The walk past a call typed nothing
for a slice of a string -- its Index step gave up on anything but an array or a
slice, where the walk without calls, stepsTypeIn, took a string's slice for the
string's type -- and the flags called the variable a slice. The other way round,
`nm[0] = 120`, `nm[0]++`, `nm = nil`, `nm == nil` and `var b []byte = nm` for an
`nm := f()[m:]` built -- programs Go rejects -- in rc.3, rc.2 and v0.58.0: a SILENT
FAULT. **One question, one helper** was the rule broken: two walks answered what a
slice step yields, and the one past a call answered nothing. Probing it found the
next: the address of a string's byte, `&s[0]`, `&d.s[1]`, `&f()[0]`, `&(g[0])`,
built in every form, a pointer through which a store wrote the string, and
`&(f())`, a call in parentheses -- programs Go rejects, a second SILENT FAULT, in
the same releases. checkAddressable asked a constant, a function and a call, never
what an index reaches, and nothing inside parentheses. **A rule that refuses an
operand asks it through parentheses: the operand in them is the operand.** Swept,
sweeps/string-slice-call: 630 rows, six heads by five bindings by 21 uses, and 25
address forms, against Go's verdict; 222 and 12 parted from Go before, 150 of them
programs Go rejects that built, and none after. Then mmr's `d.Conn.Tx([]byte{reg,
v}, nil)` was C neither compiler took: a method called through an interface a chain
reached -- a field, an element, a call's result -- had its arguments converted to
nothing, nil for a slice written 0, a variadic's arguments unpacked (a LOUD fault,
fixed: the chain sets the method's parameter types as the call on a variable does).
**A call is asked of every head a call can follow** was the rule, and the head here
was what the arguments are converted by. Not fixed: dom77's listed refusal of a
slice literal written in an inner block (both literals made where they are read);
and the target refused the goroutines a stack bound, mmr's Dev8 being a Conn whose
Tx calls a Conn's, a recursion through the interface the call graph cannot rule out
-- built with --gostack, as the message says. Host and board print Go's 201 lines.
Its 400 mutants, drawn outside physic's tables: on the host 328 print what Go
prints, 18 panic as Go does, 51 are refused alike, and three differ as the language
says -- a printf verb that does not suit its argument refused where it is written,
a deadlock Go reports and OctoGo waits out (DIFFERENCES.md), a NaN converted to an
integer, which Go leaves to the implementation; on the board, built with --gostack,
all 346 that Go ends print Go's output. No fuzzer part changed since dom83. A
failed round: the count is 0, and its fixes go into the next candidate with dom83's.
**dom85, a telemetry logger compressing with Snappy** (2026-10-30, a round against
master on dom84's fixes): github.com/golang/snappy v1.0.0's block format
(encodeBlock with its hash table, its skip and its forward goto, the literal and
copy emitters, decode's overlapping copies) and framing format (Writer and
NewBufferedWriter, the masked CRC-32C chunks, Reader's fill, Read and ReadByte),
over io's ReadAtLeast and ReadFull, encoding/binary's varints and hash/crc32's
Castagnoli table with its slicing-by-8 update, ported as written, with the package's
29 tests -- TestDecode's hand-made inputs, the emitters' tables, the writer's golden
output, Isaac Newton's Opticks encoded to the C++ encoder's 9290 bytes, byte for
byte -- and a logger: a sampler cog's records of a pump's vibration over a buffered
channel, framed into a flash cog's NOR flash page by page and replayed through a
Reader, a flipped bit caught by its chunk's checksum, a write over an unerased flash
showing bits cleared. Its first build met the language's rules: a defer in
TestWriterReset's loop (a call of its own a pass), a package Writer keeping a local
sink and a sink declared in a loop a Writer outside it keeps (both refused rightly,
Go moving them to the heap), and on the target a function past the cog's registers
(snappy's Reader.fill, split by the program) and a 32 KB block past Hub RAM (17 KB,
still the golden input's one block). And a FALSE REFUSAL: `r := NewReader(&sr, nil,
...); r.Reset(&rd)` of a local sr and rd, "it is stored in the receiver r, which
outlives this function, or may" -- a store into storage a call hands back is refused
whatever it is (checkOpaqueRecv), the summaries saying only that NewReader MAY hand
back its first argument; the row probed (a method, a field store, a function, an
identity call, a conditional rebinding, the call itself), all six refused, in rc.2
and v0.58.0: one design, a pointer a call hands back is opaque to a store's permit
(LISTED, of dom83's listed family). Host and board print Go's 49 lines. Its 400
mutants, drawn outside the golden data and the tables: on the host 306 print what Go
prints and 2 run past the time on both sides, one more, m0209, prints Go's output
past the harness's time (its TestSlowForwardCopyOverrun runs o's doubling into an
int32 wrap and a countdown of 2^28 a case, 38 s in Go where gcc folds the loop), 32
panic as Go does, 59 are refused alike; on the board all 339 that Go ends print Go's
output, two only when loaded again (the loader's "timeout waiting for initial
checksum" and "Unknown version", the program never started) and m0209 only when read
past the harness's time, 2310 s from the load. No fuzzer part changed since dom84.
A clean round: the count is 1, and dom86, run beside it, puts it back to 0.
**dom86, an instrument's front panel with TinyGo's drivers** (2026-10-30, a round
against master on dom84's fixes): tinygo.org/x/drivers v0.37.0's ds3231 (BCD time,
the century, both alarms, the square wave, the temperature), mcp23017 (a defined
uint16 of pins with pointer methods), at24cx (page writes that wrap) and lis3dh
(typed and untyped constants in one block, ranges by shifts), internal/regmap and
internal/legacy, and the tester package the drivers' tests run on, ported as
written, with the packages' tests and a panel: a world cog's seconds, keys, tilts
and a power cycle applied to the fake chips, the panel run through the drivers,
settings kept in the EEPROM across the power cycle. Its first build met dom75's
listed per-variable marks (the tester's bus holding a slice of its own array made
the Failer field copied out of it a view; the bus counts its devices) and a FALSE
REFUSAL: `modes = modes[:PinCount]` in mcp23017's GetModes, its parameter named like
the panel's constant `modes`, "its parameter 1 is stored where it outlives every
frame" -- the summaries, collected before any local is declared, took a store to a
parameter, a named result or a receiver named like a package variable or constant
for a store into it (outlivesByName asked isPackageVar first), in every release
checked; fixed, the function's own names asked first, a local of an inner block
still read by name (listed). **A name a summary reads is asked what the function
declares before what the package does: a parameter is of the body's outermost block,
whatever the package names.** And the host printed "tilt ... Âµg" for Go's "µg":
printf copied its format's literal text a byte at a time as string(format[i]), the
rune of each byte's number -- a SILENT FAULT, on the host and the board, in rc.3,
rc.2 and v0.58.0. **A byte converted to a string is a rune of its number: text is
copied by slicing, never by converting its bytes.** Host and board print Go's 59
lines. Its 400 mutants: on the host 317 print what Go prints, 16 panic as Go does,
67 are refused alike; on the board, built on the fixes, all 333 that Go ends print
Go's output but m0009, whose `||` for `&&` sends every step into the world cog's
buffered channel at once and indexes past the last: the cog panicked after main
printed the power cycle and before its boot, an order Go allows -- nothing orders
main's prints before the world's index -- and Go's own runs show the race, two
outputs in 40. No fuzzer part changed since dom84. A failed round: the count is 0,
and its fixes go into the next candidate with dom83's and dom84's.
**dom87, a LoRaWAN sensor node with TinyGo's radio stack** (2026-10-30, a round
against master on dom86's fixes): tinygo.org/x/drivers v0.37.0's lora, lora/lorawan
(OTAA's join request and accept, the session keys, uplinks, its own AES-CMAC XORing
a block as four uintptrs through unsafe.Pointer and checking blockSize against
4*unsafe.Sizeof(uintptr(0)), which panics where a uintptr is 64 bits),
lora/lorawan/region (EU868, US915 and AU915, each region's channel type embedding
the channel struct, Settings handing back Channel values, US915's sweep) and sx127x
(its registers, RadioControl over pins with interrupts, an interrupt handler sending
on a buffered channel), ported as written, over Go's crypto/aes as
crypto/internal/fips140/aes writes it (const.go's tables copied, newOutlined's
storage, alias.InexactOverlap through uintptr), with Go's AES tests,
jacobsa/crypto's CMAC tests and brocaar/lorawan's frames held to what TinyGo's code
makes of them -- its join request byte for byte, its join accept refused for an
invalid MIC (TinyGo takes the CFList's sixteen bytes into the MIC whether the accept
has one or not), its uplink's keystream -- and a node: an SX1276 modelled under the
driver, the air to a network server on a cog over channels of a struct holding an
array, a US915 join no gateway answers where TinyGo listens (572 join requests of
one DevNonce), an EU868 join, a pump's readings with a frame lost, one spoiled and
one replayed, the counter past 16 bits, downlinks the node decrypts itself. A bug of
the driver's fixed in the port: SX127X_MAP_DIO2_LORA_NOP is 0xC0, DIO0's field, so
no TxDone or RxDone reaches the pin on the datasheet's chip. Its first build met the
language's rules (a hash's storage declared in a loop a Hash outside it keeps,
refused rightly) and two FALSE REFUSALS, both in every release checked. `b0 =
append(b0, dir)` of a uint8 into a []byte, "cannot use dir (variable of type uint8)
as byte value in append": append compared the value's type with the element's by
name, and byte and uint8 are two names of one type; the row swept
(sweeps/predeclared-alias, 105 rows) found every other position taking them, and an
alias of a predeclared type, `type B = byte`, refused in every position, in one
package and across two -- checkDefinedType named the alias by its target and a
predeclared type by nothing. Fixed, one helper asked by both (namesPredeclared). **A
rule comparing types by name asks what each name is: byte is uint8, rune is int32,
and an alias of a predeclared type is that type.** And `h.ciph.Encrypt(result, y)`
of a local result, "its parameter 1 is stored where it outlives every frame": AES's
Encrypt calls Go's own overlap check, which compares uintptr conversions of its
slices' addresses, and the summaries took any uintptr conversion to keep what it
reaches. One that is all of a comparison's operand keeps nothing now; one stored,
handed on or computed with still does (sweeps/uintptr-compare). **A conversion taken
to keep what it reaches is asked where its value goes: a uintptr compared makes a
bool, and keeps nothing.** The fixes' gate met the harness: all.sh runs every sweep
bare, and fifteen written since took an OUT and a DUMPC, so its status had said
nothing for a while, and one given no OUT wrote its 655 rows into build/probes,
where the host suite's ./... built their twins -- those of programs Go rejects among
them -- and failed; each takes defaults now, its rows under .work. **A probe script
runs bare as all.sh runs it: every argument has a default, and nothing it writes
lands where it is run.** Host and board print Go's 110 lines. The mutants' host run
met the host itself: 321 of them died at once, the program with them, built at the
harness's -O1 where probe.sh builds at -O0 -- the CMAC XORs a block as
`(*[4]uintptr)`, sixteen bytes on the target and in the 386 twin, where
unsafe.Sizeof says 4, and thirty-two in the host's C, whose uintptr is the 64-bit
integer a host pointer needs: the stray writes at -O0 landed in dead stack slots and
at -O1 broke a pointer. **The host's C is no model of the memory a uintptr takes: a
program reading storage as uintptrs is asked on the board.** The host phase was run
again at -O0 (run.py's HOST_OPT), and the board is the verdict. Its 400 mutants,
drawn outside AES's tables: on the host, at -O0, 299 print what Go prints, 26 panic
as Go does, 61 are refused alike and 14 differ; on the board all 325 the host
matched print Go's output, and of the 14 two do too (m0345 and m0351, a block's XOR
left a word short, which the host's wider words ran past) and twelve differ as
DIFFERENCES.md says OctoGo does: seven write the gateway's line up to the divide by
zero its last argument makes ("A print writes what it evaluated before a later
argument panics"), three append past a capacity Go grows (a DevAddr of five bytes,
an uplink's encryption buffer of another size twice: "`append` does not grow a slice
past its capacity"), and two wait after Go's 82 lines where Go reports a deadlock
("A deadlock is not reported"). No fuzzer part changed since dom86. A clean round:
the count is 1.
**dom88, a GNSS asset tracker with TinyGo's gps driver and paulmach/orb**
(2026-10-30, a round against master on dom87's fixes): tinygo.org/x/drivers
v0.37.0's gps (the Device over a UART and I2C, readNextSentence's buffer,
validSentence through encoding/hex, the Parser of GGA, GLL, RMC and GSV over strconv
and time, UBX-CFG-NAV5, CFG-MSG and CFG-GNSS, appendChecksum, SendCommand's ACK
wait) and github.com/paulmach/orb v0.13.0 (Point a [2]float64, LineString, Ring a
LineString, Polygon, the multis, Bound, Collection, the Geometry interface, Equal
and Round; geo's distances, bearings, bounds, lengths and spherical areas; planar's
containment by ray casting, distances, centroids and areas; simplify's
Douglas-Peucker, radial and Visvalingam, its min-heap of pointers into a linked
list; maptile's tiles, quadkeys and shared parents over the Web Mercator; project;
clip), ported as written, with their tests, over dom76's strconv and dom78's time --
and a tracker: a u-blox modelled on a cog, which answers UBX and sends NMEA at 9600
baud as a van drives through Brno (a cold start, a tunnel with no fix, a spoiled
byte, midnight), the line's time the tracker's clock; the main cog parsing the
fixes, telling four geofences, simplifying the track three ways, naming the tiles it
crosses and clipping it into each. Two bugs of TinyGo's met and kept, Go running
them the same: SendCommand compares the ACK with its command's class and id, and the
command of SetAutomotiveMode and its siblings is the receive buffer the wait
overwrites, so no ACK of them is seen; SetGNSSDisable sends all 100 bytes of the
buffer, its checksum over all of them, and the receiver drops it. Its first build
met a listed refusal (a function value of an array result, orb's Projection, which
hands back two floats here) and the language's rules (ToRing's and ToPolygon's slice
literals returned), and a FALSE REFUSAL: orb's Equal, `g2, ok := g2.(*Ring)` in one
case of a type switch and `g2, ok := g2.(*Polygon)` in the next, "multiple
assignment requires a single function call on the right-hand side" -- a switch's
clauses had one scope, the emitter's names and types made in one clause standing in
the next. The row probed: a clause reading a name an earlier clause had declared
read it by that declaration's type, the uint32 parameter printed -294967296 for
4000000000 and divided as an int8, a float32 printed as a uint64 -- a SILENT FAULT,
in a type switch and a switch on a value, on the host and the board -- and in a
switch lowered to a chain, the body a fallthrough leads to, emitted inside the
falling clause's C block, read the name that clause declared (SILENT). Each clause
is a scope of its own now (emitCaseBody), and a falling body a C block of its own.
**A clause is a block: what the emitter records of a name a clause declares ends
with the clause, in C and in the emitter alike.** Beside it, the frame marks' end of
a block: a declaration shadowing a variable dropped the variable's marks and the
block's end merged in the shadowing local's, by name -- `p = &x; p := 5` in a block,
then `gp = p`, stored a local's address in a package variable (SILENT, in every
release checked since v0.50.0), and `n := Cells{1, 2, n}` in a block marked the int
parameter n outside it, `return n` refused. A block keeps the marks of each outer
variable a declaration in it shadows and gives them back at its end (blockShadows).
**A mark is the variable's, not the name's: a declaration that shadows a name sets
the outer variable's marks aside for the block's end, and the block's own variable
takes its marks with it.** Then `p := Tile{...}.Center()`, "cannot infer a type for
the declaration of p", a literal's method of an array result (a FALSE REFUSAL, in
every release checked since v0.50.0, LISTED: the array result's out parameter names
its callee by a variable or a chain), and `Radial(...).Simplify(g)` of a `g = &vis`,
through an interface a pointer to a local taken to hold what the local views
(dom83's listed family). And `Round(&last, 1000)`, orb's Round of a Geometry and a
variadic factor: both C compilers refused the C, the fixed argument handed over as
the bare pointer -- a LOUD FAULT. The row probed: a nil and another interface's
value as a variadic call's fixed argument (loud), an array call refused, and the
ORDER: the pack was filled ahead of the call and the fixed arguments evaluated in
it, `f(t(1), t(2), t(3))` calling 2, 3 and 1 (SILENT, in every release checked since
v0.50.0). A variadic call's fixed arguments go through the one argument emitter a
call's do (emitCallArg), bound first, in order, where an argument can change state.
**A variadic call is a call: its fixed arguments are asked every question a call's
are, and evaluated before what it packs.** Four of the refusals named no position,
"emit: cannot infer a type for the declaration of p" in a program of 10000 lines.
Host and board print Go's 133 lines, 15.7 s on the P2. Its 400 mutants, drawn
outside strconv and time: on the host 335 print what Go prints, 18 panic as Go does,
43 are refused alike and three differ as DIFFERENCES.md says OctoGo does -- a stop
of the route moved a degree east, the track past its 512 points and append's "out of
capacity" where Go grows the slice ("`append` does not grow a slice past its
capacity"), the board printing the same, and one Go rejects built: m0007, a test's
`1<<30+1<<29` moved to `2<<30+1<<29` in a printf's argument, which overflows the int
Go's `...any` takes an untyped constant as -- print and println refused it, printf
printed -1610612736, and testing's Log and Logf and their kin took it too (SILENT,
in every release checked since v0.50.0); each argument asks it now
(checkInferredOverflow). **A builtin that prints is asked of its arguments what each
of its siblings asks: printf's took what println's refused.** On the board, built on
the fixes, all 351 that Go ends print Go's output. No fuzzer part changed since
dom87. A failed round: the count is 0, and the candidate is master on its fixes.
**dom89, a pump station's cellular modem over Go's regexp** (2026-10-31, a round
against master on dom88's fixes): Go 1.20's regexp and regexp/syntax ported as
written -- the parser with its limits, its four rounds of factoring and its classes
folded over unicode's tables, the simplifier, the compiler and its dump, the
backtracker, the one-pass machine and the NFA, the Find, Replace, Expand, Split and
Subexp families -- over unicode/utf8, the parts of strconv, unicode and sort regexp
asks, with the packages' tests and six of regexp's examples; and a station: a
SIM7000's AT commands modelled on a cog, the line two buffered channels of bytes, a
driver telling final result codes, information lines and unsolicited codes apart by
patterns, and a controller answering SMS commands by patterns of named groups,
trusting two numbers by a pattern of their quoted forms, its replies expanded from
templates. What Go allocates comes from arenas a caller rewinds, as the collector
reclaims; a function literal that captures is a function over a struct of its
captures; maps are tables, a sync.Pool a free list. Its first build ran the compiler
out of memory: parse.go's parseSteps rebinds `t` in a dozen statements, `t, err =
p.parseClass(t)` and its siblings, each call handed t, and the summaries' walk kept
what reached an argument by every SET of the calls on the way, so it found every
subset of them -- twelve calls took 740 MB, fourteen past the machine's memory
(LOUD, in every release checked since v0.50.0). An edge holds where all its gates
hold and carries contents where its flag or a gate says so, each gate by its
callee's summary: a set holding another's adds no edge but where a gate the other
lacks hands back contents, so the walk keeps the sets minimal among their kind, and
minimal among those holding each gate. **A walk kept by sets is asked how many sets
it can make: kept whole, a name rebound by n calls is its 2^n subsets, and only the
minimal ones say what the edge holds.** Then cleanupOnePass's `prog.Inst[ix].Next =
nil` was written `= 0`, which neither C compiler takes: a chain's cursor carries a
slice by its element and no C type, so the nil store asked for a slice and found
none (LOUD, since v0.50.0; sweeps/nil-slice-target, 15 of 19 shapes: an element's
field, an array's, a [][]int's element, a list's targets). **A cursor that carries a
type by its element is asked for the type where a value of it is written whole: nil
is the header's zero.** Then the tests'
`stringBytes(replFuncCurrent(bytesString(s)))`: a string a function value returns,
handed on as an argument, made the target's compiler count it as one parameter and
ogo refuse the build (LOUD, since v0.50.0); sweeps/fv-result-arg, 315 rows, found it
for a string or a slice through a function value held anywhere but a local, as a
first argument, and on the row's other side a string or a slice from a call of a
call handed TO such a value, `cb(pass(mk(7)))`, passed wrong on the board in
silence, a length of -83709610 (SILENT, in v0.58.0 and rc.3; the host right). Each
is bound first now, as a 64-bit value already was. **A workaround written for one
width is asked of every value of several words: the function value's call read a
string and a slice as wrong as an int64.** The program met the P2 as well: fit 480
in the package initializer, findTests' rows each a build(n, x...) call whose pack
took registers, written as the literals they make; and main's stack charged 35 KB
for a cycle of 70 functions summed whole, closed through inputReader's ReadRune, an
interface no type implemented once its implementer was left out, which the bound
took to reach every function whose address is taken (LISTED). **A call through an
interface no type implements reaches nothing: one taken to reach every taken
function closes cycles no run makes.** Host and board print Go's 134 lines, 9.8 s on
the P2. Its 400 mutants, drawn outside the arenas' boilerplate and the tables: on
the host 261 print what Go prints, 59 panic as Go does, 69 are refused alike, three
run past their time in both, two are refused where Go builds them, a statement moved
past a goto ("Unreachable code is an error"), and six differ as DIFFERENCES.md says
OctoGo does -- four append past the room a grow was asked for ("`append` does not
grow a slice past its capacity"), one waits after Go's 71 lines on channels a swap
left nil, where Go reports a deadlock ("A deadlock is not reported"), and one
recurses without end ("A recursion stops at the end of its stack": Go's 29 lines,
then the panic on the board, where the host's C stack has no check and its crash
lost the buffered lines), the board printing the same. On the board, built on the
fixes, all 320 that Go ends print Go's output. No fuzzer part changed since dom88. A
failed round: the count is 0, and the candidate is master on its fixes.
**dom90, a greenhouse's irrigation over MQTT** (2026-10-31, a round against master
on dom89's fixes): paho.mqtt.golang v1.5.1's packets package ported as written --
the fourteen control packets behind one interface, their fixed header and remaining
length, NewControlPacket's switch and ReadPacket -- with its tests; of the client
the topic validation, the router and the topic match it dispatches by, the message,
the tokens, the message identifiers, the store's rules for what is persisted, type
switches of several types a case over the packets, and the ordered memory store,
with their unit tests; under them Go 1.27's bytes.Buffer, io's ReadFull,
container/list with its tests and encoding/binary's BigEndian. And a greenhouse: a
broker over in-memory links keeping sessions, retained messages and wills and
cutting off a silent client; a sensor node publishing the soil every minute and
switching the valves it is told to; a controller watering below 30 % and dosing
fertilizer once through QoS 2 across a link that drops as its PUBREL leaves, its
PUBLISH sent again with DUP on the reconnect and taken once by the broker; a
dashboard refused its first password; and the soil, the valves and the dosing pump
on a cog, a second at a time. Maps are tables indexed by the code, a token's channel
a flag, the client's goroutines a loop that steps the links. Its first build was
refused by the host's compiler: `return newSubscribeToken(SubscribeToken{})` for a
tokenCompletor wrote `(I){newT((T){0}), &vt}`, and "{0}" of a struct whose first
member is an aggregate leaves that member's braces off, which gcc checks at the end
of the outermost brace initializer around the literal, a call's argument inside one
among them -- the target's compiler took the C and the board printed Go's output,
but no run case could hold a return, an argument, a send or a literal of one (LOUD,
host only, in every release checked; sweeps/zero-lit-nested, 56 of 132 rows: a
struct, a nested or embedded one, a string, a slice, an interface or a float64
first, in a return, an argument, a send, four literals and a package variable's;
written out in full now, as a nested literal's zero was). **A spelling a compiler
checks at the end of an initializer is asked of everything written inside its
braces: a call's argument in a compound literal is inside them.** The program met
the P2: TestEncoding's 139 locals past the cog's registers, split in four, and its
last part, 131 KB to encode a string past 2^16 bytes, left out. Host and board print
Go's 176 lines. Its 400 mutants, drawn outside the arenas: on the host 257 print
what Go prints, 31 panic as Go does, 108 are refused alike, three run past their
time in both, and one differs as DIFFERENCES.md says OctoGo does -- an append past
the room a grow was asked for, its check made `len(s)/n` ("`append` does not grow a
slice past its capacity"), the board printing the same. On the board, built on the
fix, all 288 that Go ends print Go's output. No fuzzer part changed since dom89. A
clean round: the count is 1, against master on its fix.
**dom91, a tunnel oven's recipes and batch log in CSV** (2026-10-31, a round against master on dom90's fix): Go 1.27's bufio and encoding/csv ported as written -- the Reader, the Writer and the Scanner with its split functions, the CSV reader's fields, quotes and positions and its writer -- with scan_test.go, 32 of bufio_test.go's tests over testing/iotest's readers, reader_test.go's table and writer_test.go, and both packages' examples; under them io's interfaces, ReadFull, Copy and ReadAll, strings.Reader and bytes.Reader, bytes.Buffer, strconv's ParseInt with its NumError. And a line: recipes in a CSV file with comments, a quoted name holding a comma and a note over two lines; a file a tablet spoiled, its bare quote reported by errors.As of a ParseError; the operator's console split on semicolons by a split function; a sensors cog answering a batch with a reading a minute as text over a channel of bytes, read through a bufio.Reader and a Scanner; and each reading logged as a CRLF record through a 64-byte bufio.Writer onto a logger cog. Its first build met scan_test's `s.Split(c.split)` of a `type countdown int`, refused, "type countdown has no field split": the field check took every selector of a variable of a type defined over a scalar for a field (a false refusal, in every release checked). sweeps/method-value-scalar, 165 rows -- eleven kinds a type is defined over, of a variable, a field and an element, in five positions -- found 15 more the emitter refused: a defined slice type the steps end at as the receiver, and a variable declared `var g C = [3]int{1, 2, 3}`, registered by its literal's type, which carries no methods, so `g.m(1)` was a call into a package named g. And a package array of a defined slice type given type-elided rows, `var ls = [2]list{{9}, {8, 7, 6, 5}}`, was written as a static initializer reading the rows' headers, which no C compiler takes (LOUD; sweeps/elided-named-slice, 12 of 21 rows): a named element type was no level of the literal. **A walk that reads a type's levels off its brackets asks what each name it stops at stands for: a defined slice type is a slice level.** A *Builder handed to an io.Writer was "missing method Write", a method it has: no interface holds a Builder yet, which the message and DIFFERENCES.md say now (listed). The program met the P2: csv's readRecord past the cog's registers, split in three, and four tests too large for 512 KB left out; the bytes arena grows its last block in place, as realloc does, so a doubling buffer is not left behind at each step. Host and board print Go's 134 lines, 21.5 s on the P2. Its 400 mutants, drawn outside the arenas: on the host 269 print what Go prints, 50 panic as Go does, 71 are refused alike, six run past their time in both, and four differ. Three are as DIFFERENCES.md says OctoGo does: two wait where Go reports a deadlock ("A deadlock is not reported"), and one writes a line up to the argument that panics ("A print writes what it evaluated before a later argument panics"). The fourth, m0064, made the console's split advance `i + 0`, and Go's scan ended after one command where OctoGo's never did: the split hands back `bytes.TrimSpace(data[:i])` of the empty field the separator left, which Go's TrimSpace makes nil -- "to preserve previous TrimLeftFunc behavior" -- and the Scanner takes for no token, while the embedded bytes package's was an empty slice, a token every time (SILENT, since v0.41.0; sweeps/bytes-nil asks the nil-ness of every slice the package hands back, TrimSpace alone differing). **What a library function hands back is asked as Go's is asked, `== nil` among the questions: an empty slice is no token to a Scanner, and nil is.** On the board, built on the fix, all 319 that Go ends print Go's output -- one, whose test's failures fill 40875 lines, as far as the line carries their 75 MB in its two minutes -- and m0064 prints Go's. No fuzzer part changed since dom90. A failed round: the count is 0, and the candidate is master on its fix.
**dom92, a concrete plant's batching scale** (2026-10-31, a round against master on dom91's fixes): Go 1.27's text/scanner and text/tabwriter ported as written, with scanner_test.go, tabwriter_test.go but its two tests of a panicking writer, which recover, and both packages' examples; under them unicode's IsLetter and IsDigit over Go's own L and Nd tables, and dom91's io, strings.Reader and bytes.Buffer. And a plant: recipes in a text file the office writes, a name in quotes, a note in back quotes over two lines, weights in kg and g; a second file whose mistakes are reported where they stand, the parser's and the scanner's own; an operator's console split on newlines and semicolons; an HX711 load cell on a cog answering each read with 24 bits of two's complement, filtered by a median and a mean, zeroed and spanned off a reference weight; each ingredient dosed through its feeder's valve, closed ahead of the target by what is still falling and learnt batch by batch, a short weight topped up, a feeder running dry; and each batch's ticket in right-aligned columns with tabwriter's Debug bars and a form feed before the totals, onto a printer cog answering with a CRC-16. Its first build took an import of "bytes" the port's header no longer used, which Go reports, "imported and not used": the check took any identifier of the import's name anywhere for a use, and the header's memState has a field named bytes (SILENT, a program Go rejects accepted, in every release). A local of the name was a use too, the check's own comment said so, and a package the main package imports was asked only when it was compiled directly, which a build of the program never does. sweeps/unused-import, 29 programs of two packages against go build -- the import's name as a field, a keyed field, a local, a parameter, a result, a receiver, a closure's parameter, a type switch's binding, a label and a method, each with a selector and without, and the positions a use stands in -- found 19 accepted. **A use is asked where the language reads one: a package's name is used heading a selector, and every package of the program is asked, not only the one built.** Host and board print Go's 165 lines. Its 400 mutants, drawn outside the arenas and unicode's tables (mutate.py takes several ranges now): on the host 313 print what Go prints, 18 panic as Go does, 64 are refused alike, one is refused for unreachable code, an error in specs.go that Go accepts, and four differ: three wait where Go reports a deadlock ("A deadlock is not reported"), and in one, tabwriter's write0 taking every full write for a short one, main prints the error while the printer cog prints the ticket's last line, an order the Go twin's own runs vary in. On the board, built on the fix, all 331 that Go ends print Go's output. No fuzzer part changed since dom91. A failed round: the count is 0, and the candidate is master on its fix.
**dom93, an electricity meters' data concentrator** (2026-10-31, a round against master on dom92's fix): Go 1.27's internal/strconv ported as written -- the unrounded scaling ParseFloat and FormatFloat rest on since Go 1.26, uscale.go and its table of powers of ten, the multiprecision decimal the slow path takes, ftoa's formats and atof's hex floats, Inf and NaN, atoi and itoa, and math/bits' Len64, Mul64 and TrailingZeros -- with atof_test.go, ftoa_test.go, decimal_test.go and math_test.go, and fp_test.go over its own data, Paxson's testfp.txt and testbase's two samples of a thousand lines, each parsed or formatted by the fast path and the slow and the two compared. And a substation: four meters on cogs answering IEC 62056-21 readouts, a sign-on, the identification, the acknowledgement and a data block closed by its block check character, their registers advanced a quarter-hour at a time and written by AppendFloat into each cog's own buffer, one firmware in exponent form; a concentrator on main reading all four at once by a select over their lines, every value parsed by ParseFloat and kept only when its block checks, a noisy line, a meter silent for a day, a garbled register reported through an error that unwraps to ErrSyntax; the day billed by tariff, and an export in the shortest form that parses back; and at the end each line closed and taken out of the select by making it nil. The generic bool2 and shortFloat were written once a type, the Error constants Go puts in an error each a package variable's address. Its first board build met `ogo build --report` saying of the data "not itemized": the check of the target's layout the build writes after main for unsafe.Sizeof was scanned as one of the program's objects, and the table of their sizes, written before main, named it undeclared (LOUD, since v0.58.0); and the plant's account past the cog's registers, split by meter. The full tests, every line of both samples, ran on the P2 and passed, in 240 s, 211 of them formatting a thousand floats at nineteen precisions both ways; the program runs the short tests, and host and board print Go's 68 lines in 27.7 s. Its 400 mutants, drawn outside the arenas and the table: on the host 330 print what Go prints, 30 panic as Go does, 32 are refused alike, and eight differ as DIFFERENCES.md says OctoGo does: six wait where Go reports a deadlock, and two recurse until the stack ends, which Go reports. On the board, built on dom92's fix, all 357 that Go ends print Go's output: fourteen whose tests' failures fill up to 2.6 MB, which the P2 formats and parses for longer than the pass's two minutes, given fifteen, and one whose failures print the bytes 0xFF 0x00 that end the loader's terminal, from a copy printing those strings by %q. No fuzzer part changed since dom92. A clean round: the count is 1, against master on dom92's fix.
**dom94, a cash register's fiscal module** (2026-11-01, a round against master on dom93's fix): Go 1.27's math/big ported as written but for big.Float -- the pure Go vector arithmetic, nat with its stack of temporaries, Karatsuba's multiplication and squaring, the recursive division, the conversions to and from text with base 10's cached divisors, Int, the Miller-Rabin and Lucas tests, and math/bits' Add, Sub, Mul, Div, Len, LeadingZeros and TrailingZeros as Go writes them -- with nat_test.go, natconv_test.go, int_test.go, intconv_test.go, prime_test.go and arith_test.go's table tests. And a register: EAN-13 codes off a scanner cog, one label misread and read again; a receipt a basket, its VAT by class in Ints rounded half away from zero, an item voided, a refund; each receipt's SHA-256, chained to the signature before it, signed by an RSA key of two 128-bit primes the module finds from fixed starts, checked, its first hex digits the receipt's code; a printer cog; and the Z report, every signature checked again. What Go allocates came from arenas a test or a case rewinds, the arena's last nat grown in place where make reuses one with the room; sync.Pool's stacks were fixed pools given back in order. Its first build met math/big's expNNWindowed, `p2, p := &powers[i/2], &powers[i]` and then `*p = p.sqr(stk, *p2)`, refused, "what it reaches is not known to be this function's storage": a list of values bound no name as a statement of one does (a false refusal, bindValues). Probed alone, the call `p.sqr(*p2)` was taken to hand back nothing of its receiver, and so was `keep = a[0].id()` of a `func (z nat) id() nat { return z }` with a[0] a slice over a local array, which built and read a dead frame: a VALUE receiver taken whole -- `return z`, `keep = z`, `y := z; return y`, `return z[1:]` -- was summarised as handing on nothing, its parts alone being what it holds, and a store through its view, `z[0] = p`, as landing nowhere; called on a marked variable itself, `x.id()`, a rule asking any method's result refused it, and on an element, a field, a pointer's target, a call's result or through a function the receiver is a parameter of, nothing did; nor was a slice's view of a local array, no holder mark, asked of any receiver, so `lx := nat(buf[:]); lx.store()` kept the view; a struct read out of an array, `fsaveS(hs[0])`, was asked for its contents by nothing; and a method called on a CONVERSION, `nat(buf[:]).store()`, `return nat(b).id()`, was no method call to the summaries and no receiver to the rules (SILENT, in rc.3, rc.2 and v0.58.0; v0.40.0 refused the store through the view). sweeps/value-recv, 122 rows -- what the method does with its receiver, where it is called, where the result goes, value and pointer methods, slices and structs -- found 83 wrong, and sweeps/conv-recv's 20 the conversion's rows. **A receiver is a parameter: a value method's copy is what the method is called on holds, taken whole as well as by its parts.** The fix's first form took an interface's method for a value method, and every function handing back an error a Writer's Write returned handed back the Writer: the probe programs' check found dom75 and dom85 refused before a commit; and its second took a value receiver's whole value and its contents for one, so a nat's Words, copied where a callee keeps its parameter's contents, refused every utoa on a view of a local. A value receiver whose elements hold no reference -- a slice of numbers, a string -- takes nothing on from them. On the way, two loud faults (a slice declared without a value under a name C's library has, `var abs []Word`, declared under it and read as ogo_kw_abs; a summary's question minting an anonymous struct's typedef and forgetting it but not its name) and a false refusal (a method of several results on a conversion) were fixed, and three listed: a field read through a pointer to a composite literal taken to hold the literal's address, now asked of a method's result too; a Word stored past a pointer, which the summaries, reading no types, take for what the pointer may hold; a field of what a method called on a literal's address hands back, "not supported yet". The port works around each, marked. Host and board print Go's 112 lines, in 27.2 s on the P2; the full tests, every case the short ones cut, pass on the P2 in 502 s. Its 400 mutants, drawn outside the arenas before the workarounds of the two refusals fixed were taken out: on the host 268 print what Go prints, two of them looping in both, 62 panic as Go does, 66 are refused alike, and four differ as DIFFERENCES.md says OctoGo does: three wait where Go reports a deadlock, a label read wrong for good and the register asking again, and in one an arena run out inside a String method printf calls ends the program, where Go's fmt prints %!s(PANIC=...) and goes on. run.py had written each twin's header itself, and math/big's //go:linkname comments, which Go takes only in a file importing unsafe, made every twin fail, 178 taken for programs Go rejects before the pass was stopped: it takes the program's twin.sed now, as probe.sh does (A harness's header is checked against what it runs). On the board, built on the fix, all 328 that Go ends print Go's output. No fuzzer part changed since dom93. A failed round: the count is 0, and the candidate is master on its fix.
**dom95, a door access controller** (2026-11-01, a round against master on dom94's fix): Go 1.27's crypto/sha1 and crypto/md5, crypto/internal/fips140's sha256, sha512, hmac and subtle with crypto/sha256's, crypto/sha512's, crypto/hmac's and crypto/subtle's own files, crypto/internal/constanttime and fips140/alias, encoding/base32 and encoding/hex, ported as written but for the generics (hmac.New's H, subtle's xorLoop[T]), with sha1_test.go, md5_test.go, sha256_test.go, sha512_test.go, hmac_test.go, base32_test.go, constant_time_test.go and xor_test.go; under them dom91's io, iotest's readers and bytes.Buffer. And a door: two Wiegand readers on cogs, the entry's and the exit's, sending each 26-bit card frame and 4-bit key bit by bit; a controller merging the two lines by the time each frame was read, a select where both owe one; cards by facility code and number and the days and hours each may pass; PINs as salted SHA-256 compared in constant time; TOTP secrets provisioned in base32, the otpauth URI written again from the bytes, and RFC 4226's and RFC 6238's vectors over SHA-1, SHA-256 and SHA-512; anti-passback; and an access log chained by HMAC-SHA256, checked, then a refusal rewritten into a grant and the chain broken where it was. Its first host build met md5's TestBlockGeneric, `gen, asm := New().(*digest), New().(*digest)`, declared `asm` in the C, which GNU C takes for a keyword, and gcc refused it; and a name of two leading underscores, or of one and a capital, which C leaves to the implementation, was a keyword to one compiler or the other, flexcc refusing `__asm__` and `__attribute__` and crashing on `__restrict` (LOUD, in every release checked; sweeps/impl-names, twelve names in five positions each, every row failing on the host and six on the target, the six that built printing Go's output on the board). cnames.go's lists are what the libraries declare, and a compiler's own keywords are declared nowhere. **A list read off what the headers declare misses what the compiler itself takes: a name C leaves to the implementation is asked by its form.** Each is renamed as C's own keywords are. A type switch's case naming a value type, `case base32CorruptInputError:` of an error, is refused, an interface holding only a pointer, and the refusal names no position (noted, with the emitter's other refusals that have none); the port's errors are pointers in the interface. An append whose first argument is a make, `append(make([]test, 0, 32), tests...)`, Go's way to give a literal room, was "cannot infer a type" (listed). The program met the P2: its arenas sized to their high-water marks to fit 512 KB, md5's and sha256's TestExtraLarge, a buffer of 100 KB, left to a full run, base32's TestDecode past the cog's registers, split, and the readers' channels made in main. Go's word-wise XOR stores through *uintptr, which is four bytes on the P2 and the 386 twin, and eight on the host, which takes the byte loop (The host's C is no model of the memory a uintptr takes). Host and board print Go's 84 lines, 46 s on the P2; with the XOR test's whole range, 132 s. Its 400 mutants, drawn outside the head and the arenas: on the host 290 print what Go prints, 31 panic as Go does, 76 are refused alike, and three differ as DIFFERENCES.md says OctoGo does ("A panic in a method `printf` calls ends the program"): each sends base32's tests down their error path until the strings' arena runs out inside an Error method printf calls, which ends the program where Go's fmt prints %!v(PANIC=Error method: ...) and goes on. On the board, built on the fix, all 321 that print Go's output on the host print it there too. No fuzzer part changed since dom94. A clean round: the count is 1, against master on dom94's fix.
**dom96, a warehouse tug localized by UWB ranges** (2026-11-02, a round against master on dom95's fix): Go 1.27's math/rand/v2 -- the Rand over a Source, ChaCha8, PCG, the ziggurat's exponential and normal tables, Zipf -- and internal/chacha8rand, ported as written but for the generics (N, the method and the function), with chacha8rand's rand_test.go and rand's chacha8_test.go, pcg_test.go, rand_test.go, regress_test.go and example_test.go, over dom95's crypto/sha256 and encoding/hex and dom94's math/bits. TestRegress calls each method of a *Rand through reflect against a []any of Go's values: each method is called by name in reflect's order, its golden a typed array read off the table (tools/golden.py). And a tug: six anchors on a floor of four racks, a plant on a cog slipping its wheels and a radio on a cog ranging every other step from the pose the plant hands it, its anchors polled in a shuffled order and a rack between making a range long; a particle filter of 24 guesses fusing the encoders and the ranges, drawn again systematically and roughened; the controller merging the two lines in a select; orders drawn by Zipf's law, toured by nearest neighbour and 2-opt, driven by pure pursuit; a forklift moving the tug, the filter losing it, a trilateration seeding every heading and a crawl until the guesses agree; and the filter's ChaCha8 marshalled at each pick and replayed at the end. Nothing was met while it was written: the one refusal, string(b) kept in a package variable, was right, and a range over an array the loop changes, the slice-to-array conversions and package variables taking a call's four results, arrays among them, probed beside it, all print Go's output. The program met the P2 in its time: the float64 square roots of the filter's update took most of a step, and the tug was cut to 24 guesses and ranging at half the wheels' rate; TestUniformFactorial counts a hundredth of Go's draws a sample, its χ² samples' mean the degrees of freedom whatever the count. Host and board print Go's 71 lines, 65.5 s on the P2. Its 400 mutants, drawn from chacha8rand, rand and the tug: on the host 293 print what Go prints, 19 panic as Go does, 87 are refused alike, and one differs where Go leaves the result to the implementation -- a division by the plant's turn rate, zero on a straight line, makes its pose infinite and the radio's ranges NaN, which each side converts to an int32 its own way, and the filter follows what it was told. On the board, built on dom95's fix, all 307 that Go ends print Go's output: eight whose tug, lost, crawls past the pass's three minutes, given fifteen, and one whose mutation makes a goroutine's hex encoder recurse, which the build declines to size, as it says, built with --gostack. No fuzzer part changed since dom95. A clean round: the count is 2, against master on dom95's fix.
**dom97, an industrial gateway's firewall** (2026-11-02, a round against master on dom95's fix): Go 1.27's net/netip ported as written, with netip_pkg_test.go, uint128_test.go, netip_test.go and slow_test.go, unique's Make and Handle a table of the values made, the zones copied in; json's round trips, package net's comparisons and the allocation tests left out, reflect.DeepEqual of two Addrs ==, and recover, which the language has not, TestAs4's panics asked by what As4 asks. And a gateway between a plant's OT network and its IT network: an access list parsed from text by ParsePrefix, its bad lines reported; routes in a binary trie of the addresses' bits for the longest prefix; connections tracked by the five-tuple, NAT of the OT side's IPv4 through the gateway's address and a pool of ports, the replies translated back; each network a cog, the gateway merging the two lines by the time each packet was seen, a select where both owe one, a nil channel's case for the line whose packet is held. The port met the initialization order: `netip_z4 = unique.Make(...)` became a call that wrote a Builder's String, which the ordering pass took for netipAddr.String, which reads netip_z4 -- "initialization cycle", where Go sees none. The pass resolved a method call against the receiver's type where it knew it, a local of `v := T{...}`, `var v T`, a parameter, and stood for every method of the name where it did not, a design that called this erring toward more ordering; but Go's order is the earliest variable that is ready, and a dependency it does not have moves an initializer after one Go runs later -- an A's Get reading y made `b.Get()` of a B wait for y (SILENT; sweeps/init-methods, 29 rows of a receiver's forms -- a constructor, a conversion, a copy, a range value, an element, a field, a method's and a function value's result, a header's, a function literal's, a Builder -- 28 printing Go's order reversed under 12e86b6). And sweeping its rows found the pass blind in a header: it told a node before a `:=` from one after it by its token, which a non-terminal has not, so every node after an if's, a for's or a switch's `:=` read nothing, and `if v := z; v > 0` in a function an initializer calls ran before z and read 0 (SILENT). In every release checked. **A node's place in a list is its index: a non-terminal's token is 0.** **A default a walk takes where it cannot tell is asked what it decides: a dependency Go does not have is a wrong order as much as one it misses.** The walk follows a value's type through every step now, a field's, an element's, what a method or a function value hands back, and reads an array's type off its syntax: the first draft asked the emitter's arrayDim, after the bodies, and refused `[5]subtest` of a function's own type with no position. Gating the fix, the C of dom91 and dom95 changed, a table moved, and the order was asked of the one who computes it: go/types' InitOrder of each twin (tools/goinitorder, initorder-cmp.py over the C), which found the order wrong in four more ways (SILENT, in every release checked; sweeps/init-schedule, 42 rows, 32 wrong under 582735c, rc.3 and v0.58.0). The steps were placed in passes, an item waiting on a later one running after every item declared after it that was ready, where Go takes the earliest ready variable at each step: `var a = f(1, b); var b = ...; var c = ...` ran b, c, a, where Go runs b, a, c. A package slice filled at initialization, a literal holding a call or an interface value, was a step named by its backing array, which no reader of the slice waited on: an initializer declared above it read zeros, and a cycle through it built, where Go reports one. A group's typed and interface variables, `n int = f()` and `e error = mk()` in a `var (...)`, were appended under a Go defer, after the rest of the group and in reverse. And a blank variable's initializer, `var _ = register()`, never ran; one that does nothing, `var _ I = (*T)(nil)`, is still left out, and so is one that can only panic, without a call (listed). And the fix's C, read against go/types over the fuzzer's seeds whose C it changed, found a fifth: a variable C initializes statically, `var v = 5`, or one with no value had no step, and an initializer reading it was ready from the start, where Go waits for its place -- `var d = v + y; var y int; var i = setY(); var v = 5` read y before setY set it, Go taking y, i, v and then d -- and a cycle through one, `var fv = g` with g calling fv, built, where Go reports it (SILENT; the st- rows). Each now has a place, a step that writes nothing (pkgVarPlaces). The comparison was asked to fail before it was believed: eleven seeds kept a pair out of order, the second name of `var a, b = f()` stored after a variable Go takes first, and go/types keeps a node for each name of such a declaration and runs the initializer at the first's -- Go's own output is that order (s-destructure-node, which 582735c printed wrong). **A variable C initializes statically is still a step of Go's order: what reads it waits for its place.** **An order is asked of what computes it: go/types' InitOrder of a twin is Go's order, and the C is read against it.** **A schedule is asked step by step: an item placed in passes is placed after what became ready after it.** **A Go defer in an emitter's loop runs when the function returns, last first: a step appended under one is out of its place.** All 38 domain programs since dom60 initialize in go/types' order now, four of them did not under 582735c. Next to those rows was a false refusal: `var d = v + y` above `var v, y = 5, 3` was "cannot infer a type for the package variable d", where a variable declared alone, or `var a, b = f()`, was read from above -- the pass that types a variable before the bodies gathered no value list's names, and a list is that many single declarations to it now (fixed, in every release checked; st-list-inferred and -agg, REFUSED before). MarshalText of the zero Addr met the empty slice: `buf := []byte{}` handed back through AppendText was refused, "a slice backed by local buf", where `return []byte{}` built since dom82 -- the declaration marked its variable backed by an array of no elements, and so did `make([]T, 0)`; it reaches nothing now (a false refusal, fixed). A view of a local `[0]T` is still refused (listed). Host and board print Go's 123 lines, 3.8 s on the P2. Its 400 mutants, drawn from netip, its tests and the gateway, on the fixes: on the host 275 print what Go prints, 26 panic as Go does, and 99 are refused alike -- and that list, read, was a net: one was refused by the emitter alone, `tt.a < tt.b` of two Addrs in a range over a table of test cases, which the checker had asked nothing. A variable whose type is a struct written out, given it by what it is declared from -- a range over a `[]struct{...}`, Go's own table of test cases, an element, a call's result, an address -- or declared a pointer to one, had its fields typed by nothing: the one-step question, fieldTypeNodeOf, read the written type alone, as a struct, where the walk a longer chain is typed by read the type the declaration gave (inferredType), so `tt.in.f` was asked and `tt.f` was not, and `tt.n = tt.f` of an int and a float32, `tt.a == tt.n`, `!tt.e` of an error and `tt.p < tt.p` of pointers built, where Go reports each (SILENT, in every release checked; sweeps/anon-fields, 97 rows, the binding forms and another package's struct, 60 wrong under 360fe67, rc.3, v0.58.0 and v0.50.0; testdata/anon_struct_inferred_fields.ogo). The valid ones print Go's output, the emitter typing its own. **A question a walk answers is answered by the walk wherever it is asked: a field asked one step away read only the written type, and a table of test cases has none.** A range variable a program reads only by `%T` is a C variable nothing uses, which the host's gcc refuses under the tests' flags (listed). On the board the 299 mutants Go ends print what Go prints, built by 97e; Go does not end the two others in its time. No fuzzer part changed since dom96. A failed round: the count is 0, and the candidate is master on its fixes.
**dom98, a refrigeration compressor watched by a thermal camera** (2026-11-03, a round against master on dom97's fixes): Go 1.27's compress/lzw and image/gif ported as written, with lzw's reader_test.go and writer_test.go and gif's reader_test.go and writer_test.go, over image, image/color, image/color/palette and image/draw's Floyd-Steinberg written again from Go's, dom91's bufio and Go's io.Pipe; TestWriter's pipe between two cogs, the lzw Writer compressing on one and the Reader decompressing on the other. And the camera: an AMG8833-style 8x8 thermopile array on a cog over a modelled I2C bus, its thermistor in 12-bit sign and magnitude and its pixels in 12-bit two's complement, watching a compressor's discharge line heat, its suction line freeze and a technician walk past; each frame upscaled bilinearly to 29x29 in fixed point, rounded half away from zero past Go's truncating division, its hot spot and its hot and cold regions found by a flood fill, an alarm with hysteresis, the frame mapped to an iron palette and written into an animated GIF that DecodeAll reads back, the last frame sent as an interlaced still, its rows reordered and its descriptor's flag set. gif's TestSubImage met the first fault, `m0 = m0.(*image.Paletted).SubImage(r)`, refused with no position, "an interface holds a pointer": a method called on a type assertion of a name had no type in the emitter, whose answer for the call was the chain typer's, which walks fields and an interface's slots and not a type's methods, where an assertion of a field, an element or a call's result was typed by the renderer. Untyped, `j := i.(*T).Sub(1)` could not infer a type for j, and printed, `println(i.(*T).Name())` wrote the string's pointer and length, an int64's and a float64's two words, a uint32 past 2^31 negative and a float32's bits, on the host and the board alike (SILENT, in every release checked; sweeps/assert-method, 148 rows, 12 printing wrong, 2 failing in gcc and 41 refused under 10f2cb5, rc.3 and v0.58.0). The type is the renderer's now, and with the declaration typed `n := i.(*T).Ptr(1).n` bound the assertion twice, the statement asking first whether its value was an array field of a call's result, which renders the chain, and the expression's lowering of the assertion asking no memo, which gcc refused for the temporary left unread; it asks chainCText's now. **A question answered for one head is answered for every head the language allows there: an assertion of an expression was typed by the renderer, of a name by a walk of fields.** **A value no walk types is printed as an int: println's default is the silent side of what printf refuses.** Then the program outgrew the Hub RAM, "main's stack needs at least 74044 bytes": `*w = Writer{}` of lzw's Reset made the 64 KB zero Writer in a temporary on the stack and copied it in, as a struct holding an array is copied, where Go zeroes in place (a refusal for what a construct costs, in every release checked); an empty literal is a memset of the destination now, and its row on arrays, `*p = [512]int{}` and `return [64]int{}`, the same at each store site. **What Go zeroes in place is zeroed in place: a temporary of the zero value costs its size where Go pays nothing.** The port fits in 515 KB of the 512 KB's, with what Go allocates in arenas sized to their measured peaks, rewound each pass of a test's loop as Go's collector takes back what a pass leaves, a Buffer grown in place where it ends the arena, the encoder, the decoder and the lzw Reader and Writer from rings of one, TestWriter's goroutine one cog started by main (a go statement in a loop keeps seven stacks), its stack --gostack's for a recursion through bufio's interfaces, which the checked build caught at 512 longs, "goroutine stack overflow", and main's at the end of the Hub RAM the same way. Host and board print Go's 48 lines, 38 s on the P2. Its 400 mutants, drawn outside the arenas: on the host 248 print what Go prints, 48 panic as Go does, 87 are refused alike, and 17 differ, each a print writing its line up to an argument that panics -- "got " of `printf("got %v\nwant %v\n", got.Pix, want.Pix)` for a nil got, gif's tests -- as DIFFERENCES.md said OctoGo does ("A print writes what it evaluated before a later argument panics"). Swept, sweeps/print-panic, 15 operations that panic under 8 print forms and 4 pairs, 113 rows: under 76861d1, rc.3, v0.58.0 and v0.50.0, 46 wrote a part of the line on the host and 3 the wrong panic, two arguments that panic in a println of integers, one C printf, whose arguments the host's compiler evaluated right to left (SILENT, on the host); on the board 54 wrote a part, eight more than the host, the same println: the target's compiler writes a printf of a constant format as print calls, evaluating each argument as it comes to it. The entry is gone (the user's call): an argument that may panic, its C calling a check, is bound ahead of the statement in Go's order, but the first where nothing is written before it and no other may panic, and all 113 print Go's on both. **What one C call does at once the target's compiler may do piece by piece: a printf of a constant format is print calls on the board, and a fold into one call is no order there.** The board's run cases had not seen it: a panicking case was read as far as "panic:" and asked nothing of what came before it, DIFFERENCES.md's own program passing on the board as it printed what Go does not; what a panic case prints before its panic is held to the case's now. **A board check that stops at a panic reads what came before it, or the board pins none of it.** On the board, built on master on those fixes, 291 of the 294 that Go ends print Go's output -- m0027 and m0252 on a second load, the first's handshake garbled -- and two outgrow the Hub RAM, m0057 by 5588 bytes and m0290 by its stack. The third, m0296, its Dy computed `r.Max.Y + r.Min.Y`, panicked as Go does, "image: NewPaletted Rectangle has huge or negative dimensions", and wrote after the message what the arena held past it, "EORTOBEORNOT" and bytes, on the host as on the board: the message was a string strcat made over the arena, and a panic's plain string went to the runtime's ogo_panic as its char*, which printf writes up to a NUL, where a string ends at its length. `panic(s[:5])` of "hello world" wrote "panic: hello world", a NUL ended a message early, and none of the four writers wrote Go's tab after each of a message's newlines (printindented) -- of a plain string, an Error's, a String's, a defined string type's between its quotes (SILENT, in every release checked: rc.3, v0.58.0 and v0.50.0; sweeps/panic-string, 22 rows, 12 written wrong). And next to them a deferred panic of a string evaluated it again at the return, where Go evaluates it at the defer: `defer panic(s)` and then `s = "later"` wrote "panic: later" on the board, where Go writes "first", the host's compiler refusing the copy the defer saved and nothing read, and of a local it was refused, "panic is supported only with a string argument yet", its type asked outside the local's scope (SILENT on the board; 4 rows failing in gcc, 3 refused). A panic's string is written by its length now, with Go's indent, and a deferred one is what its defer saved, typed by the capture. **A string handed to C as its char* is asked where C stops reading it: a Go string ends at its length, and a NUL is a byte of it.** The rounds before had shown it, and nothing had read it: run.py and mutate/board.sh held a panic to the text before it, and TestOnBoard read a panic case as far as "panic:". Held to Go's message, every line of it, 117 mutants of dom90 to dom98 panic with the program's own: under the fix 114 print Go's message, the three others running out of an arena where Go's heap does not, as before; and under master seven did not -- dom91's two of a ParseError's message, a Builder's over an arena, followed by what the arena held past it, dom94's four of math/big's "invalid number base 1", followed by digits, and m0296. **A harness that stops at a panic reads the panic's line to its end: the message is the program's output too.** run.py and mutate/board.sh ask it now, a runtime error's words aside (panicmsg.py), and TestOnBoard reads a panic case half a second past "panic:" and holds it to the case's want. No fuzzer part changed since dom97. A failed round: the count is 0, and the candidate is master on its fixes.
**dom99, a wildlife camera trap** (2026-11-04, a round against master on dom98's fixes): Go 1.27's image/jpeg ported as written -- the DCTs, the Huffman decoder, the baseline and progressive readers with their restart markers and flex subsampling, the writer's Huffman tables and its 4:2:0 -- with dct_test.go, reader_test.go and writer_test.go, over what they ask of image and image/color (YCbCr and its subsample ratios, Gray, CMYK, RGBA and the models), image/internal/imageutil's DrawYCbCr, math/rand's v1 generator for the seeded tests, encoding/base64 for TestPaddedRSTMarker, and dom98's io, hash and bufio; the tests' files image/testdata's, cut losslessly to their top-left 54x37 by jpegtran, the separate DC progression pair made again with the originals' own scan scripts. And a camera trap: a sensor cog rendering a meadow under a sky by day, a cloud passing and a deer crossing, and under an infrared lamp by night a fox, each frame encoded by the ported encoder into the sensor's buffer, colour 4:2:0 by day and gray by night; main decoding each frame's configuration and pixels, keeping a background of each 8x8 block's mean luma as a ratio to the frame's, so that neither the cloud nor the gain moves a block, started again when the lamp switches, and on a block moving two frames in a row capturing a thumbnail at half size, encoded again at quality 50, logged by its size, its FNV-1a hash and its PSNR; each frame answered with the exposure gain the sensor takes for the next. What the build refused was what Go's heap holds, each asked of Go's compiler: a local bytes.Buffer handed to Encode and the sensor's own writer, a local, both "moved to heap" under `-gcflags=-m`, Encode's bufio.Writer keeping what it is handed; a slice literal a bytes.Reader keeps, which escapes; and what + makes at run time, a test file's name and an error's text. The rest was the target's size: TestDecodeProgressive's pass and processSOS's block decoding and restart handling split for the cog's registers, the frames cut for the Hub RAM beside a progressive decoder's coefficients, and `--gostack 1024` for the sensor's goroutine, whose call graph reaches bufio's Write through an io.Writer, a recursion with no bound. TestDCT's slow transforms in software float64, over 240 blocks, were 197 s of the first board run's 222, and every mutant's: a pass of 400 would have held the board for more than a day, and the mutants already drawn were drawn again after the test was cut to the diagonal's impulses and 32 random blocks. **A domain program's time on the board is every mutant's: it is measured before the mutants are drawn.** The program prints Go's output on the host and on the board, 49 lines in 76 s, the trap capturing the deer at frame 8 and the fox at frame 20, 25580 bytes of the Hub RAM to spare. Of its 400 mutants, the first held to Go's panic messages (panicmsg.py), 282 print Go's output on the host and 81 panic as Go does with Go's message; the 37 both refuse are the parser's and the checker's, each for Go's reason, none the emitter's. On the board, built by 7b9418d, the 361 that Go ends print Go's output -- m0039 on a second load, the first's handshake misread by the loader, and m0283, `r.Int() / 64` for `r.Int() % 64`, whose TestDCT draws about 5e8 numbers for its random blocks, in 74 minutes, given 90 after two variants scaled down by 6400 and 64000 printed Go's output and timed a pass at 8.7 microseconds; Go does not end the two others in its time. No fuzzer part changed since dom98. A clean round: the count is 1 of 3, against master on dom98's fixes (7b9418d).
**dom100, a signal box's juridical recorder** (2026-11-04, a round against master on dom98's fixes): Go 1.27's index/suffixarray ported as written -- New's SA-IS construction over bytes and, for its recursion, over int32 and int64 texts, both index widths, Lookup, FindAllIndex, Read and Write over encoding/binary's varints -- with suffixarray_test.go and example_test.go's Lookup, over sort's Search and IsSorted, dom89's regexp and regexp/syntax carried whole, and dom99's io, bytes.Reader and bytes.Buffer carried declaration by declaration (tools/carry.py). And a recorder: a line of six track circuits, signals S12 to S16 at their entries and a point, four trains, the second following the first too closely and passing S14 at danger; the track circuits' controller and the signals' and point's on two cogs, each change timed in tenths of a second over a buffered channel; main merging the two lines by time, the track's first on a tie, raising an alarm for a train entering a section past a signal at danger, and writing each event as a line into a block of its log. A full block is sealed: indexed by its suffix array, a NUL sorting first; compressed by the Burrows-Wheeler transform the array gives, move-to-front and a run-length code of zeros, expanded again by the inverse transform and compared; an FM-index's backward search over the transform, sampled every 64 rows, counting what an investigator asks against the index's Lookup; the index written to flash by Write and read back. At the end the investigator asks each block, expanded and indexed again, for the alarm by FindAllIndex and the two lines before it, the signals at danger or caution, the point off normal, a pattern of no literal prefix, the control centre's lines by Lookup, and the longest repeated run by Kasai's common prefixes. sort.Search's function literals capture their search's state, so each became a type holding it, the literal's body an interface's method; slices.Sort, generic, an insertion sort; t.Run's literals blocks, a FailNow stopping the subtest it is in; testSA's deferred recover, which only logged and panicked again, left out. What the build refused was what Go's heap holds, each a local Go's compiler moves to the heap: the FM-index's transform, a slice of a local array a package variable kept; a local block handed to New, which the Index from the pool keeps; and the channels a function made and handed to the cogs, made in main now. And one gap: a slice make the program does not store into a variable, `sais_8_32(text, 256, sa, make([]int32, 2*256))` as sais.go hands one on, is refused -- as a call's argument, a literal's field or element and a range's operand "make is only supported as a `var s []T = make(...)` initializer yet", with no position, and under append, a slice expression, len, copy and a multiple assignment its type is asked of a variable there is none of -- where Go's compiler keeps each on the stack (listed; sweeps/make-positions, 16 rows, 9 refused; a fix is a new lowering of a value, asked every lifetime question). The rest was the target's size: Read's and Write's buffer 512 bytes, not 16 KB, the tests as `go test -short` runs them, TestNew's repetitive input 2048 bytes, forcealloc's 2000 bytes from 40 down, which still has recurse_32 and recurse_64 allocate their buffer (measured in Go). The compile is dom89's regexp's: 17 s and 0.7 GB at four threads, half of it collectFuncCross's deduplication of hits, and at 24 threads it filled capped.sh's 3.8 GB of address space; the harnesses run it at four (listed, a redesign: the walk deduplicating as it goes). The program prints Go's output on the host and on the board, 151 lines in 44 s, the six tests passing, three blocks of 675 to 710 bytes compressed to 55 to 58 percent, the alarm at 08:01:12.0 found again in its block, 41808 bytes of the Hub RAM to spare. Of its 400 mutants, drawn outside the parts carried from dom89 and dom99, 190 print Go's output on the host and 146 panic as Go does with Go's message; the 63 both refuse are the parser's and the checker's, each for Go's reason at Go's line; one recurses without end, `i%1` for `i+1` in testRec, Go's stack overflow, which the host's stack, unchecked, meets as a segmentation fault. On the board, built by 7b9418d, the 190 print Go's output and the 146 panic with Go's message, as on the host, and m0330 prints the two tests before it and panics "goroutine stack overflow", the stack check's answer to a recursion Go's runtime stops at its stack's limit (DIFFERENCES.md). No fuzzer part changed since dom98. A clean round: the count is 2 of 3, against master on dom98's fixes (7b9418d).
**dom101, a gas pressure-regulating station's RTU and its SCADA master** (2026-11-05, a round against master on dom98's fixes and its own): Go 1.27's crypto/internal/fips140/sha3 -- the sponge, SHAKE and cSHAKE, the generic Keccak-f[1600] over a `(*[25]uint64)(unsafe.Pointer(da))` -- and crypto/sha3 above it, crypto/internal/fips140/mlkem -- the NTT, the compressions, the sampling, ML-KEM-768 and ML-KEM-1024 -- and crypto/mlkem and mlkemtest above it, crypto/internal/fips140/subtle, alias and constanttime, encoding/hex's encoder and io's CopyN, ported as written, with sha3_test.go, internal/testhash and cryptotest's TestHash, field_test.go and mlkem_test.go. And a station: the RTU on a cog keeps an ML-KEM-768 key pair made at commissioning and reports every five minutes, inlet and outlet pressure, flow, the regulator's opening, the slam-shut valve, each frame tagged by KMAC256 over the ported cSHAKE256; the master on main pins the RTU's key by its SHA3-256 fingerprint, encapsulates a shared key to it at enrollment and every ten reports, both sides deriving the epoch's MAC keys by KMAC256, and commands the slam-shut when the regulator's pilot sticks and the outlet passes 2300 mbar. The radio flips a bit of one rekey's ciphertext, which the RTU's decapsulation answers with its implicit rejection's key, so it refuses the next poll and the master rekeys; an attacker replays a report, forges a command and enrolls a key of its own, each refused. The two take turns, the RTU answering every frame, so the cogs never allocate from the arenas at once. The port met two faults of its own. Go's subtle.xorBytes asks whether its slices are aligned, `(uintptr(unsafe.Pointer(dst))|uintptr(unsafe.Pointer(x))|uintptr(unsafe.Pointer(y)))&(wordSize-1) == 0`, and the summaries took a uintptr computed with to keep what it reaches, dom87's exception being a conversion that is all of a comparison's operand, so every SHAKE's Write refused a caller's local buffer, "its parameter 1 is stored where it outlives every frame" (a FALSE REFUSAL, fixed, eeee781: an operand of arithmetic all the way to a comparison is a number the comparison consumes; one stored or handed to a call still keeps what it reaches; in every release checked). And field_test.go's `for k, zeta := range zetas`, beside the package's constant k, was written with the constant for the key, `for (int 3 = 0; 3 < 128; 3++)`, which the C compiler refused, and so was every range's key, a channel's element and a string's rune, the clause rendering its variable's name as the name stands outside the loop; nested, the inner loop's body read the constant, "index 8 out of bounds" (LOUD, fixed, edf1ca1; in every release checked). **A name a clause declares is spelled as the new variable's, not rendered as what the name stands for where the clause is written: rendered, a range's key was a constant's value.** What the build refused beside was what Go's heap holds -- an errors.New in a function, a slice of a local array handed back, a ciphertext buffer, a make of a size known at run time, `[]byte(s)` of a table's string, the hashes and keys a function hands back, each from an arena or a pool -- and the listed gaps: a make handed to a call or two in one declaration (dom100's), a string conversion bound to a local compared in a switch (dom82's), and a method called through a pointer to a local, `g := &gv; G := g.Sum(b)`, its result taken for the local's (dom83's), a hash Go's compiler inlines into the frame being written as a value whose methods are called on it. Two things the port asks the host to model it does not: subtle's word loop reads storage as uintptrs, 8 bytes on the host's C where 386 and the P2 have 4 (dom87's lesson), so the port takes its byte loop and the host stays an oracle; and "make needs a constant capacity" names no position (the held fallback). The rest was the board's time, about 3 ms a Keccak permutation on the P2, the tests run as at first taking 510 s: OutOfBounds over 160 bytes, not 1000, TestUnalignedWrite over 4 KB, not 64 KB, TestCSHAKEAccumulated 8 by 8, not 200 by 200, TestAccumulated 16 vectors, not -short's 100, the field's exhaustive tests over every seventh value, each sum the cut tests expect computed by Go's own crypto/sha3 and crypto/mlkem, whose tools print the tests' own for Go's bounds. The program prints Go's output on the host and on the board, 68 lines in 56 s, the 22 tests passing, the station's alarm at 07:45, 66260 bytes of the Hub RAM to spare beside the RTU cog's 32 KB slot. Of its 400 mutants, drawn outside the carried parts and the arenas, 287 print Go's output on the host and 25 panic as Go does with Go's message; the 84 both refuse are the parser's and the checker's, each for Go's reason at Go's line; four append past a capacity Go grows (DIFFERENCES.md), three marshaled sizes and the encapsulation key's made smaller and one sliceForAppend taking a slice with room for one without. On the board, built by edf1ca1, 309 of the 310 mutants Go ends print Go's output; Go does not end the other two in its time. The 310th, m0287, `quotient += (imlkemQ/2 - remainder) >> 31 & 0` in compress, passed TestDecompressCompress, which Go and the host fail 19333 times, and its binary was the original's byte for byte: the C backend had dropped the AND. spin2cpp's FixupShrAndImm, a peephole in every flexprop release since v7.6.10, deletes `and x, #M` after `shr x, #N` where M covers every bit the shift can leave set, and counted them one short, `(1U<<(31 - N)) - 1` for `0xFFFFFFFFU >> N`: after a shift by 31 every mask went, `x >> 31 & m` keeping the top bit whatever m, and after a shorter one a mask covering the bits below the shift's top one and not the top one, `v >> 30 & 1`, `w >> 24 & 0x7f`, but where the backend writes the mask as another instruction first (SILENT, fixed in the backend, carried as internal/asm_peep.c.diff and regenerated on the five platforms, a258260; in every release; doc/shift-right-mask-dropped.c). Measured over every shift and twenty masks, it dropped 18 ANDs it needed, and with the fix none, the 34 that change nothing still going; of 1640 programs none builds differently, and m0287 built by it prints Go's output on the board. **A mutant built to the original's binary is asked why: a change the compiler drops is in the bytes before it is in any output** -- of dom101's mutants 15 are, the 14 others an equivalent mutation or a line in a function nothing calls, and mutate/prebuild.sh names them now. And the regeneration's own check found a second: dom93's C built to one binary by the backends the amd64 hosts run and to another by the arm64 ones, eight bytes apart, Go's strconv's `uint64pow10[19]`. The emitter wrote a whole float constant past the int64s given to a uint64, `1e19`, as the double it is written as, the int64 fold that spells such a constant as an integer failing it, and the target's C compiler converts a double to a 64-bit integer through 32 bits, an out-of-range conversion each host decides as its own hardware does: 18446744071562067968 by amd64's, 2147483647 by arm64's, where Go stores 10000000000000000000; in a package variable or a literal, silently, and in a function the build failed (SILENT, fixed, 9db1da6; in every release checked; dom93's tests never read the entry where it shows, and print what they printed). **A program a backend builds differently on two hosts is asked what its C leaves to the host: a double converted out of range is the host's arithmetic.** No fuzzer part changed since dom98. A failed round: the count is 0, and the next candidate is master on the two fixes.
**dom102, a card terminal's PIN pad and its acquirer host** (2026-11-05, the first round of the new count, against master on dom101's fixes): Go 1.27's crypto/des -- the Feistel rounds, the permutations, the key schedule, DES and TDES -- crypto/cipher's generic CBC, CFB, OFB and CTR modes, and crypto/internal/fips140/aes's generic block with crypto/aes above it, ported as written, with des_test.go and internal_test.go, the modes' tests and common_test.go, and crypto/internal/cryptotest's TestBlock, TestBlockMode and TestStream they run on. And a terminal: X9.24-1:2009's TDES DUKPT -- the IPEK, the non-reversible key generation process, the host's derivation of a transaction key from the counter's one bits, the PIN, MAC, response and data variants -- its published example checked; ISO 9564 format 0 PIN blocks; IBM 3624 PIN offsets; ISO 9797-1 MAC algorithm 3 over the ported CBC; track 2 data under the data key. The PIN pad on a cog keeps X9.24's 21 future key registers, reads each PIN off the keys pressed, MACs the request, makes the next counter's keys and erases its own before the host answers, and checks the response's MAC; the host on main checks the device, the MAC and the counter, decrypts the PIN block, checks the PIN by its offset, blocks a card after three wrong ones and answers by the funds. The line flips a byte of one request, refused for its MAC, and replays the last it passed whole, refused as a duplicate; and a second device runs its first 2100 counters, its key where the counter skips 0x7ff, eleven one bits, the host's derivation of it. The two cogs take turns, the pad saying READY after its load: the first version allocated its load from the pools while main took its first mark. The port ported as written but for what the language says otherwise (README), and one shape the build refused, a LOUD fault of the emitter's: the natural PIN's decimalization, `digits[nibble(v[:], i)]`, failed the build, "Bad number of parameters in call to nibble: expected 4 found 2". The target's C compiler cannot compile a compound literal inside a cast (doc/complit-arg-in-cast.c), and a slice of an array handed to a call is one; emitConversion binds a conversion's operand, and the casts the emitter writes for itself -- a string's byte, Go's arithmetic on a narrow type, its negation -- were not bound: of build/probes/sweeps/complit-cast's 26 rows, 20 failed the build in 3746f9e, rc.3 and v0.50.0 alike, a string's byte at a call's index or at `len(v[:])`, `byte(1) + nib(v[:], 1)`, `* 100`, `<< 6`, `-nib(v[:], 1)`, an int16's sum, in a condition and a loop's, each printing Go's output on the host (fixed, 0c9f7aa: castC binds such an operand to a temporary of the cast's type, byteReadC reads such a byte through a pointer to unsigned bytes, each only where the emitted text holds a literal; in every release checked). **A workaround's gate is asked of every cast the emitter writes, not only of the casts the program writes: a conversion was bound, and the narrowing and the byte the emitter adds itself were not.** A first version of the fix computed a chain's index before its dereference and moved another program's nil check after the index's call, which the corpus dump showed: **a refactor that reorders two calls that each bind what they read reorders the statement's prologue, and the corpus dump is what shows it.** The rest was the board's time: TestStream's buffers to 50 bytes in 1000, not to 5000 in 10000, the OFB and CTR tests having taken 15 s each. The program prints Go's output on the host and on the board, 75 lines in 32 s, the 27 tests passing, the four published values matching, the day's thirteen transactions answered as the host means them, and 2100 device keys the host's. Of its 400 mutants, drawn outside the carried parts, the arenas, the tables and the test vectors, 258 print Go's output on the host and 55 panic as Go does with Go's message, and one runs without end in Go and on the host, `bit >>= 0` in transactionKey; the 85 both refuse are the parser's and the checker's, each for Go's reason, 83 at Go's line, m0096's dangling `^` two lines before Go's, the parser stopping at the operator where Go reads on to the `return`, and m0265's the second of Go's two errors, a memMark moved below its use; one, m0376, waits for the pad's READY before it starts the pad's cog, a deadlock Go reports and OctoGo waits out (DIFFERENCES.md). On the board, built by 0c9f7aa, 312 of those 313 print Go's output, the 55 panics with Go's message. The 313th, m0320, `for ; c < 0; c &= c - 1` in the counter's bit count, a loop that never runs, did not build: the C backend crashed, "flexcc crashed: runtime error: invalid memory address or nil pointer dereference", and natively it segfaults, in flexprop v7.6.2, at the pin and on upstream master a487858e. The bit count is inlined into its caller, `if ones(c) < 10 { ...; return }`, which leaves the code after the return dead, a zeroed key register's block store, SETQ and WRLONG, and more after it; OptimizeReadWrite marks a SETQ before a memory operation kept and not the operation, and EliminateDeadCode, deleting the dead code up to the next label but what is kept, deleted the store and spared the SETQ, which was the function's last instruction once the rest was gone, and the pass read the instruction after it through a NULL (LOUD, fixed in the backend, the SETQ keeping the instruction it modifies, carried as internal/optimize_ir.c.diff's second hunk and regenerated on the five platforms, 6189c12; in every release; doc/dead-block-store-crash.c). A program reaches it as Go writes one, a build switch: `func tracing() bool { return false }`, `if !tracing() { return }` and `buf = [16]byte{}` before another store. **A crash a mutant finds is asked for the program a user writes that reaches it: a loop that never runs is a switch that is off.** No binary was ever wrong; with the fix, of 1641 programs none builds differently, and m0320 prints Go's output on the board. No fuzzer part changed since dom98. A clean round: the count is 1 of 3, against master on the round's fixes (6189c12).
**dom103, a volcano observatory's seismic station** (2026-11-06, the second round of the count, against master on dom102's fixes): Go 1.27's compress/bzip2 -- the bit reader, the move-to-front decoder, the Huffman trees, the inverse BWT and the run lengths -- hash/crc64 with its slicing-by-8 tables, hash/adler32, hash/fnv's six hashes, each a method set on a defined integer or array type, and encoding/ascii85's Encode, Decode and streaming encoder and decoder, ported as written, with their tests and internal/testhash's TestHash; and slices.SortFunc's pdqsort and cmp.Compare, which bzip2's Huffman trees sort with, stenciled for their two element types and three integer types as Go's compiler instantiates a generic function. And a station: the observatory's bundles, bzip2 -9 of a configuration and of an update, two streams concatenated, armoured by Go's ascii85 encoder in lines of 64, which a radio cog sends a line at a time with its adler32 in a select that takes a line asked again, spoiling a character of one the first time; the station decompresses them, bzip2 over ascii85, whose decoder is no ByteReader, through a bufio.Reader, checks the crc64 each bundle's end carries, and keeps its settings in an open-addressing table keyed by FNV-1a; a seismometer cog digitizes three channels for a minute, a microseism and three quakes under a coda math.Exp made at initialization; main runs a recursive STA/LTA, records each event from before its onset, its trace and FNV-64a over its samples, reports its duration magnitude by math.Log10 and its record down the link in ascii85, asks for the update after the first, a lower trigger and a 16-tap highpass the long-period event comes through, and the observatory reads the downlink back, a trace as a line of a helicorder. The port ported as written but for what the language says otherwise (README), and its first build was refused by the host's compiler, a LOUD fault of the emitter's: cmp.Compare instantiated for an integer type asks isNaN, `x != x`, which the emitter wrote as it stands and the host's compiler warns is always false (-Wtautological-compare, an error under the shim's flags) -- of a variable, a field, an element, arithmetic or a shift alike -- so no such program built under the host shim the tests run on; the target took it (LOUD, host only, in rc.3 and v0.50.0 alike; fixed, bbed3a5: selfCompareC folds it to its answer, the operand kept as a void expression, where its text calls nothing; 41 fuzzer seeds changed, by 44 folds and nothing else, all OK on the board). **An expression the emitter writes as Go wrote it is asked what the host's warnings make of it: isNaN's `x != x`, stenciled for an integer, is always false to gcc, and under -Werror no build.** The Hub RAM took the rest: bzip2's MiB of zeros and its sawtooth, blocks of 20 565 and 900 000 symbols, left out, and adler32's inputs of 100 000 bytes and more; the eight of 5549 made where a test reads them. The program prints Go's output on the host and on the board, 74 lines in 6.4 s from the load, the 34 tests passing, the two bundles' crc64s holding, the spoiled line asked again, three events and their records read back. Of its 400 mutants, drawn outside the carried parts, the arenas, the tables, the test vectors and the runner, 275 print Go's output on the host, six of them running without end in Go and on the host alike, the same output up to there (the shim built unbuffered), and 35 panic as Go does with Go's message; the 90 both refuse are the parser's and the checker's, each for Go's reason, 89 at Go's line, m0084's `-` between two string constants at the operator, two lines below Go's, which reports the expression at its start. On the board, built by bbed3a5, the 304 mutants Go ends print Go's output, the 35 panics with Go's message. Fifteen built to the original's binary: two a return in a NaN branch of a cmpCompare, `return -1` to `-0` and `+1` to `+0`, a branch the fold leaves dead as Go's compiler leaves it, and thirteen an equivalent mutation, two lines of a constant or a type block, of a keyed literal or of independent declarations swapped, or two equal lines. No fuzzer part changed since dom98. A clean round: the count is 2 of 3, against master on the round's fix (bbed3a5).
**dom104, an ocean buoy's data logger on a satellite link** (2026-11-06, the third round of the count, against master on dom103's fix): Go 1.27's compress/flate -- its new compressor, the fast encoders of levels 1 to 6 after klauspost/compress, the lazy matcher of levels 7 to 9, Huffman-only and stored blocks, the Huffman encoder and bit writer, the token store and the generic little-endian loaders -- and its decompressor, and compress/zlib's reader and writer, ported with their tests, and slices.SortFunc's pdqsort stenciled for the encoder's literalNode. The port is made from Go's files as prep.sh leaves them: the sizes scaled for the Hub RAM, by 32 and the hash tables by 64, a fresh encoder's offset kept past its match window as Go's 65535 is past 32768, the decoder's window by 8, past the 1 KB the encoder reaches back (Go takes 1.2 MB at level 9); the loaders, generic over their index type, stenciled by go/types as Go's compiler instantiates them; and the fast encoders' loops split for the cog's registers, each loop body two methods handing the loop's variables on in a state, Go's text between unchanged -- level 5's encode needed more than the backend's 256 registers a function, every other more than the 116 the cog has beside its runtime. The scaled flate is held to Go's own tests and to a round trip through Go's own decoder at every level, in pieces, flushed, with dictionaries, and the split to the unsplit encoders byte for byte, before the port takes either. And a buoy: a sensor cog reports every 15 minutes for a day, the sea, the wind and the air, a storm passing at noon; main writes each record as a line of CSV and every six hours compresses the batch at four levels and with the batch before as zlib's preset dictionary, each measured with its writer dropped, and sends the smallest in frames of 64 bytes with their adler32; the link loses a frame, which the shore finds missing and asks again; the shore decompresses each batch with the same dictionary, checks it and reads the day back. The port ported as written but for what the language says otherwise (README): zlib's TestWriter writes through a goroutine and io.Pipe, one writer cog here handed each pass's job, as dom98's lzw, and flate allocates as it writes, so the arenas take a lock, a channel of one that Go reads as a mutex too; the fast encoders and the lazy matcher's state, too large to hand in by value, share one pool of slots through unsafe.Pointer. Its first build was refused by the host's compiler, a LOUD fault of the emitter's: writer_test.go's `for l := range 10 { l := l }`, the idiom of every Go before 1.22 that `for i, v := range s { v := v }` is too, declared the variable twice in one C block: the clause's variables are declared at the top of the C loop's block, and the body's declaration was a second one there, "redefinition of 'l'" to the host's compiler and "Redefining l" to the target's, which ogo build fails on, over a slice, an array, an integer, a string or a row, with := or var (LOUD, fixed, 2c0de0f: such a body takes a block of its own, as a loop's body with post statements already did; in every release checked). **A block Go nests that the C folds into another is asked what both declare: a range clause's variables and its body's were one C block, and `v := v` declared v twice.** Probing the row met another, older and the host's only: an array ranged for its indices alone, `var a [3]int; for i := range a`, is read by nothing in the C, an unused variable to the host's compiler, an error under the run cases' flags; Go evaluates no such operand, so a fix may name it in the C only where it is a plain variable (listed). The Hub RAM took the rest: hash/crc32 and its tests, and of flate's those that hold two writers at once, each 40 KB, those of files or of millions of resets, and the bit writer's tests and their 50 KB of files (README); the library alone is 180 KB of code. The program prints Go's output on the host and on the board, 291 lines in 12.4 s, the 33 tests passing, the day's four batches 1314 bytes sent for 3377, the lost frame asked again, the storm found from 12:45 to 18:00, 21556 bytes of the Hub RAM to spare beside two goroutine slots of 8 KB. Of its 400 mutants, drawn outside the carried parts, the arenas, the test data and the runner, 308 print Go's output on the host, two of them running without end in Go and on the host alike, the same output up to there (the shim built unbuffered), and 38 panic as Go does with Go's message; the 53 both refuse are the parser's and the checker's, each for Go's reason, 52 at Go's line, m0268's dangling `+` a line before Go's, the parser stopping at the operator where Go reads on to the `return`; and one, m0219, `d.sync = true` moved below syncFlush's step, so a Flush writes none of the window it holds, leaves testSync's reader waiting for bytes no writer sends, a deadlock Go reports and OctoGo waits out (DIFFERENCES.md), the same output up to there. On the board, built by 2c0de0f, the 344 mutants Go ends print Go's output, the 38 panics with Go's message: m0191, `n > length` to `n == length` in the lazy matcher's findMatch, which then takes no longer match, ran past the pass's 60 s, 4.7 times the program's time on the host, and printed Go's output given 300; m0399's first load was lost to the loader, "timeout waiting for checksum", and it printed Go's output loaded again. Thirty-six built to the original's binary: twenty-one an equivalent mutation, two lines of a constant block, of a keyed literal or of independent declarations swapped, or `0 << 6` for `0 << 7`; eight a constant the split methods copy with their encode's block and do not read; four in a function nothing calls, flateSparseReader's Read, whose test was left out, and the bit writer's writeBlock, called by writeBlockSkip alone, which Go 1.27's own deflate.go never calls; and three in code a constant leaves dead, after testingShort's `return true` and under the decoder's `const sanity = false`, as Go's compiler leaves it. No fuzzer part changed since dom98. A clean round: the count is 3 of 3, against master on the round's fix (2c0de0f), and the next candidate is due.
**The listed gaps, measured before a release named them** (2026-11-07, rc.4's validation, against master on dom104's fix): three clean rounds in a row had made the next candidate due, and its notes list the false refusals the rounds left, each in its record's words; each was measured again against the candidate, twenty-three programs Go takes compiled one at a time, rather than copied from the records. Twenty-one stood as recorded. Two did not, and both were silent. dom91's "a *Builder in an interface" was a refusal asked by the variable's written type: `var sb Builder` was refused, "a Builder is held by no interface yet", and `sb := NewBuilder(back[:])`, which records a flag and no type name (builderVar), went by, checkImplements returning on a variable of no type name before it asked anything; so did `var sb = NewBuilder(...)`, a pointer bound to its address, `&h.sb` and `&bs[0]`, into an interface by an argument, a declaration, an assignment, a literal's field and a send. The emitter wrote the Builder a method table, and the Builder's methods having no body, a summary of a call through the interface had nothing of it to read: `keepS(&sb)` of a `func keepS(s Stringer) { gs = s.String() }` kept a view of the frame's array in a package string, which printed what the next call left there, in every release checked (SILENT, fixed: the refusal asks the value's type by every walk, builderOperand, before checkImplements' early returns; an interface asking for no method is left to the lifetime rules, which follow an assertion back to the Builder, and a user's type handing back a view of its array through an interface was refused already). And dom97's "a blank initializer that only panics" was no refusal: `var _ = xs[i]` with i past the end, `var _ = *p` of a nil p and `var _ = 7 / zero` were left out for calling nothing, and main ran where Go panics before it, a difference in what a program does filed among the refusals (SILENT, fixed: such an initializer is evaluated in its place when its C calls a check, asked as a print's argument is, exprMayPanic). **A gap listed for users is measured before a release lists it: a refusal keyed on one declaration form is a hole in the others.** **Only a refusal is a gap: a program that builds and does otherwise than Go is a fault, whatever list it was put on.** Of the twenty-one, one stands in another shape than its record's: a range variable read only by `%T` builds, and one whose field alone is read so, `printf("%T", tt.in)`, is an unused variable to the host's compiler. A silent fault found, the fix is the next candidate, and the count is 0.
**dom105, an EV charger's calibration-law meter** (2026-11-07, the first round of the new count, against master on the recheck's fixes): Go 1.27's crypto/internal/fips140 nistec -- P-256 in the generic code, its fiat field, the precomputed table read through unsafe.Pointer as Go reads it, P256OrdInverse -- bigmod, with _W 32 as on the 386 the twin is built for, and ecdsa -- Sign, Verify, SignDeterministic, HMAC_DRBG's k, the CASTs and the PCT, fips140 enabled as under GODEBUG=fips140=on -- ported with their tests and crypto/ecdsa's TestRFC6979, over dom95's SHA-256, SHA-512 and HMAC. And a meter: the cog the German calibration law asks of a public charger keeps the register, makes its key pair at commissioning and hands out each reading signed in the Open Charge Metering Format, a DER signature in hex, charging being a request too; main keeps the public key, decompressed by nistec's square root, verifies each record, checks that the paginations rise and that a begin and its end belong together, and bills; the second session crosses a spoiling gateway, a replayed begin verifying and refused by its pagination and a raised reading that does not verify, and the first session's end with S as N - S verifies, as Go's does. The port ported as written but for what the language says otherwise (README): what Go keeps on the stack a local, NewNat inlined as Go inlines it, the rest from arenas rewound after each test, subtest and session. Its build met four things. errors.New taken as a value, `f := errors.New`, wrote C naming an errors_New nothing defines, which the C compilers refused (LOUD, fixed, 5f74e4c: refused at its name, "errors.New is not a value yet"). A method on a call's result handed len of a local slice, bound and handed back, bigmod's NewModulusProduct, was refused (a false refusal, fixed, 6bbaf38: a call of len, cap or copy is an int and holds no reference). A method of several results on what a field holding a function returns, `q, err := c.newPoint().SetBytes(Q)`, was refused with no position, and forwarded whole wrote C both compilers refused (a false refusal and LOUD, fixed, 61233ad: the field is read and called as the value it holds). And a lifetime refusal in a branch a constant condition leaves dead, nistec's `if cpu.BigEndian { ... }` (listed). Sweeping errors.New's row, the functions the compiler writes where they are called, found two more. testing's Log and its kin have no body either: `f := tt.Logf`, `(*testing.T).Log`, called or not, a *testing.T in an interface asking for Log and, in a test package, an assertion to such an interface, a T in one or not -- the emitter tests every type implementing it, and wrote T's and B's tables -- each wrote C naming a testing_T_Log nothing defines (LOUD, in rc.3). And the Builder, whose methods fill no method table, was held by an interface asking for nothing, which the recheck had left to the lifetime rules: asserted out of it to one asking for its methods, `a.(interface{ Len() int })` answered false and a type switch's case was not taken, where Go's are true, in every release checked (SILENT). Both fixed, b465b51: what has no method table stands in no interface, one asking for nothing among them, and the assertions leave it out (reportTestingInIface, testingBodilessHeld, the Builder's gate asked of every interface); no table can stand for testing's Log, whose message Go decorates with the line that called it, and a Builder's would hand out a view no summary follows; nor is a method of testing's with no body a value. **A function the compiler writes where it is called is asked where it is named without a call: a value of it, a method value, a method expression and a method table each name a function nothing defines.** **A value no interface may hold is refused by every interface, one asking for nothing among them: what it holds is asserted to the others, and the assertions test only the types that have a table.** Refused since, Go taking them: a Builder or a *testing.T in `any` and back, a *testing.T in an interface asking for its Run or its Name alone, which the suite's TestRunsSubtests held built through a table, its case a refusal of the spec since (listed); and the sweep met, older, `*q` of an assertion to a pointer to a pointer of another package's type, `a.(**lib.P)`, read as the struct, "*q is a struct" (a false refusal, listed). The board's time took the rest: quick.Check's 100 values to 5, each a 1600-bit modulus whose R*R is computed, TestP256PrecomputedTable to the last of its 43 tables, TestScalarMult to three of -short's six scalars (a domain program's time on the board is every mutant's). The program prints Go's output on the host and on the board, 41 lines in 71 s from the load, 26 tests passing and bigmod's TestShiftIn skipped as on Go's 386, the meter commissioned, its sessions billed and the gateway's spoils refused; the binary is 488 408 bytes, built with --gostack 4096, io.MultiReader's Read recursing through an io.Reader on the meter's cog, where 2048 longs ran into the stack check's panic, as it should. Of its 400 mutants, drawn outside the carried parts, the arenas, the test vectors and the runner, 205 print Go's output on the host, m0281's `_W - n` for `_W * n` in bigmod's rr running without end in Go and on the host alike, the same three lines up to there (the shim built unbuffered), and 74 panic as Go does with Go's message; the 120 both refuse are the parser's and the checker's, 118 at Go's line, 98 in Go's words and 20 a syntax error at Go's token, m0266's constant index past the end Go's first error, which the emitter reports after the type errors the checker found, and m0286's parser stopping at the swapped line, two above Go's; and one, m0394, `go meterCog()` moved below main's first request, a deadlock Go reports and OctoGo waits out (DIFFERENCES.md), the same 33 lines up to there. On the board, built by 61233ad, the 278 mutants Go ends print Go's output, the 74 panics with Go's message. Twenty-two built to the original's binary: eighteen two zero-valued declarations of fiat's generated code swapped, two keyed fields of a literal, m0013 a length `T = T[:n*2]` replaces before anything reads it, m0234 a declaration moved into the block of its one reader, and m0268 in a method nothing calls, nistecP256OrdElement's Bytes, which Go's generic p256.go keeps beside its asm's. No fuzzer part changed since dom98. A silent fault found, the count stays 0, against master on the round's fixes (b465b51).
**dom106, an electronic shelf label system's labels and base station** (2026-11-08, the first round of the new count, against master on dom105's fixes): Go 1.27's image/png reader -- the chunks and their CRCs, the five filters, Adam7's passes, every colour type at every depth, a palette's transparency, DecodeConfig -- ported with reader_test.go and paeth_test.go, over what they ask of image and image/color -- the geometry, the nine image types with every method, the colours, their models and Palette -- and hash/crc32's generic code with its slicing-by-8 table, beside dom104's flate decompressor and zlib reader, carried. TestReader reads each of the PNG suite's 35 images and writes its sng on a cog of its own through an io.Pipe, held to the suite's .sng by the lines' count and hash. And the shelves: the shop's server renders each price tag in the panel's three inks, white, black and red, a promotion's price red, and encodes it with Go's own image/png at the level the update asks, default, BestSpeed, BestCompression or none, off the board; the base station relays each to its label in 32-byte frames with a CRC-16, through an air (a cog) that loses every 23rd frame and spoils every 17th; the labels (a cog) answer an image's end with a NAK of the pieces missing, or check its size with DecodeConfig, decode it, map its palette to the inks by the nearest colour and lay out the panel's two planes, reporting their hash; a tag for another model is refused by DecodeConfig, and one whose last 17 bytes the base's spooler lost by the decoder, "png: invalid format: unexpected EOF", and sent again whole. The port ported as written but for what the language says otherwise (README): a colour into an interface by its address, one a function hands back from a ring of its type, a Model and a Palette by their addresses, an image and its pixels from pools and an arena, == of two colours and the tests' reflect.DeepEqual helpers; and what Go's collector does, Decode and DecodeConfig rewinding as they return what the decoder made and left behind, its readers, flate's state and window, the rows, and keeping the image (arenas.py's transient arenas). Its first build on the host was refused by the host's compiler, a LOUD fault of the emitter's: an interface value handed where another interface is wanted, sng's io.WriteCloser to its printer's io.Writer five blocks deep, is a rebind of its table, the data word copied and an if for each type that may be in it; the text's first line was indented where it was written and the rest stood at column 0, and where the statement after it stood at the column an if's body began, gcc's -Wmisleading-indentation took it for a body the if does not guard and -Werror refused the build, in a test and in scripts/probe.sh; the target's builds were not affected (LOUD, host only, fixed, 8508af7: the rebind is written at the statement's depth, and widenValC, which hands each line on to be indented where it lands, trims it; in every release checked). **Text the emitter writes in several lines is indented line by line at the depth it lands at: the host's compiler reads the columns, and an if they mislead is no build under -Werror.** Sweeping its row met, older, a method of several results on an element of a head in parentheses, `(*pp)[1].two()` of a pointer to a slice or an array, `(ifs)[1].two()`, `(ifs[1]).two()`, `(get())[1].two()`, `(*ph).s[1].two()`, over interfaces, structs and pointers, refused by the emitter with no position in a declaration, an assignment, a return, an argument and a header, and an assertion on such an element, `(*pp)[1].(*K)`, "cannot infer a type"; a method of one result builds, and so do the heads without the parentheses, `pa[1].two()` of a pointer to an array and `ph.s[1].two()`; and `((cs)[1]).one()` of a []C is refused by the checker, "cs.one undefined" (a false refusal, listed: the fix is the head's, Go's shorthand spliced for a pointer to a struct or an array and the slice bound first for a pointer to one, in each position the call stands in; png's tests bind the palette first). The cog's registers took a split: "exceeded local register limit" names no function, and build/probes/tools/regstub.py, which stubs the bodies of the functions it is given and counts the errors left, named readImagePass and sng, each split where Go's text allows, a row's conversion and its filter, sng's IHDR, PLTE and rows, each a function of its own (README). **A limit the backend reports with no name is found by stubbing: the functions whose bodies, taken away, take the error with them are the ones to split.** The Hub RAM took the rest: with png's writer, its tests and flate's compressor the program was 674 KB, so the board decodes what Go's own encoder encoded; the suite's invalid images of 232x232, for which a decoder allocates 54 KB before it meets the fault, made again at 32x32 with each one's fault; flate's window 8 KB, Go's 32 KB, as far as any stream of the suite reaches back. The program prints Go's output on the host and on the board, 28 lines in 8.0 s from the load, 13 tests passing and TestDimensionOverflow's large decodes skipped as -short skips them, five of the seven tags shown and two refused as they should be; the binary is 396 396 bytes, 113 KB to spare, built with --gostack 4096, the labels' cog decoding through readers that call readers, a recursion through io.Reader no listing bounds, where 3072 longs ran into the stack check's panic, as it should. Of its 400 mutants, drawn from image and color (144), crc32 (18), png's reader (123) and its tests (67) and the shelves (48), outside the carried parts, the arenas, the test data, the server's PNGs and the runner, 284 print Go's output on the host and 50 panic as Go does with Go's message; the 63 both refuse are the parser's and the checker's, each at Go's line, 22 in Go's words, 29 a syntax error at Go's token and 12 in words of their own; and three differ as DIFFERENCES.md says they do: m0072, `f.dst >= 0` for `f.dst < 0`, every frame a label hears dropped, a deadlock Go reports and OctoGo waits out, the same 16 lines up to there, and m0127 and m0174, frNak given frFailed's number and frAck's, the colours' arena run out in a label's decode, OctoGo's panic, "out of memory: colors", after Go's lines up to there, where Go's runs the deferred rewind, which waits for the arenas' lock the panicking allocation holds, and Go reports a deadlock (a panic runs no deferred call). On the board, built by 8508af7, the 334 mutants Go ends print Go's output, the 50 panics with Go's message. Sixty-six built to the original's binary: fifty-three in functions nothing calls, the image types' Set, SetRGBA64, RGBA64At, Opaque and SubImage that png's decoder writes past and its tests do not ask, NewAlpha and NewAlpha16, Rectangle's Overlaps, Sub and In, and crc32's UnmarshalBinary and the table's sum that only it and AppendBinary ask, none in the listing; seven in the hex dump of TestMultipletRNSChunks' comment; four lines swapped whose order does not matter, two constants of a group, a constant and a declaration, an interface's embedded Image and its method; m0300's `i-0` for `i+0`; and m0378, crc32MarshaledSize, read only by those functions. No fuzzer part changed since dom98. A clean round: the count is 1 of 3, against master on the round's fix (8508af7).
**dom107, a bench oscilloscope's web interface** (2026-11-08, the second round of the count, against master on dom105's fixes and dom106's): Go 1.27's image/png writer -- the colour types and depths it chooses by the image and its model, the bit packing of a palette of 16 colours or fewer, the five filters by the sum of absolute differences, the IDAT chunks through bufio, the EncoderBufferPool -- ported with writer_test.go; net/http/internal's chunked coding, its reader and writer, with chunked_test.go, and its content sniffing (sniff.go, net/http's DetectContentType); net/http/internal/ascii with print_test.go; image/draw's Draw and DrawMask with their general paths; bufio's Writer and the Reader's Peek and ReadSlice; io's MultiReader and testing/iotest's ErrReader; over dom106's png reader, image, image/color and crc32 and dom104's flate compressor and decompressor and zlib, carried. And the scope: its MCU, a cog, samples two channels into records triggered on CH1 at a level and slope with hysteresis, measures them in integers (the RMS by an integer square root, the period, the rise time, the duty cycle), draws the screen with Draw and DrawMask (a Uniform's fill, translucent traces Over it, the trigger's marker through an Alpha mask), keeps a persistence in a Gray16, and serves the web UI over HTTP/1.1 on two USB bulk endpoints of 64-byte packets: the request read with ReadSlice, headers compared by ascii.EqualFold and refused by ascii.IsPrint, each body's Content-Type the sniffer's, sent through the chunked writer with a flush after each chunk, a PNG's ETag its CRC-32 answered 304 to If-None-Match, settings POSTed chunked; the browser, main, decodes each PNG with png's reader and holds it to the image the scope drew. The port ported as written but for what the language says otherwise (README): a pool's or an arena's what Go allocates, and Encode, Decode and DecodeConfig rewinding as they return what the coder made and left behind (arenas.py's transient arenas), a rewind made only where the other cog holds nothing past its mark; writeChunk's CRC digest on its frame, where Go's escape analysis keeps it; chunked.go's errors package variables, and what the tests' writers keep the pool's or the package's. What the build refused were listed gaps and rules: dom75's, Encode's error read out of the encoder that holds the Encoder's address, so pngEncode's Encoder, which Go moves to the heap, is the package's; dom82's, a string conversion bound to a local, three times; errors.New in a function kept past it; a literal's address kept by what it is handed to. The Hub RAM took the most work: the program as first assembled was 606 KB. Left out were DrawMask's fast paths and drawPaletted with Floyd-Steinberg (30 KB of code, dom81's port has them), flate's levels 2 to 5, 7 to 9 with png's BestCompression, and HuffmanOnly (32 KB), crc32's slicing-by-8 table, png's Adam7, image's Alpha16, and sniff_test.go's table (10 KB, most of it the code that builds the table in package initialization: the sniffer itself costs 2.2 KB); flate's history scaled to 2 blocks, parseChunk's 4 KB buffer to 512 bytes (Go's escape analysis puts it on the heap); the tests' files read in place, the ADC's work moved onto the server's cog, a goroutine's slot being --gostack's whole size; and what Go's compiler pays was asked of it where the port's cost looked large: flate's Reset builds its literal in a temporary of 4280 bytes in Go too. The cog's registers took two splits: the backend's "exceeded local register limit", which names no function, came back from writeImage, its row's conversion split off (build/probes/tools/regstub.py), and "fit 480 failed" from DrawMask, drawPaletted (since left out) and dom106's convertRow, as the program's constants took the cog's registers they live in, its cases in two methods. The program prints Go's output on the host and on the board, 60 lines in 8.6 s from the load, 17 tests passing and one skipped as -short skips it, the session's 18 requests answered, each PNG decoded to the image the scope drew; the binary is 510 KB, 1.2 KB to spare beside main's stack, built with --gostack 2048, where 1792 longs ran into the stack check's panic, as they should. Its first mutants found a race of the program's own: the link's writer counted a packet after the reader's take, and the browser printed the count when its last read returned, so the count's last packet was the writer's to add; Go's twin at run.py's GOMAXPROCS=1 printed 135 where the host, and Go at 4, printed 136 (the reader counts them now, and the twin printed one output in ten runs at 1 and at 4). **A domain program's twin is run as run.py runs it, at GOMAXPROCS=1, before the mutants are drawn: a race of the program's own shows there first.** Of its 400 mutants, drawn from png's writer (97) and its tests (37), the scope (64), the server (32) and the browser (19), chunked and sniff (31) and their tests (46), draw (32), bufio (24) and the rest (18), outside the carried parts, the arenas, the test data and the runner, 292 print Go's output on the host and 29 panic as Go does with Go's message; the 66 both refuse are the parser's and the checker's, 65 at Go's line and m0245, two continuation lines of a call swapped, a line before it, 17 in Go's words, 24 a syntax error at Go's token and 25 in words of their own; and thirteen differ as DIFFERENCES.md says they do: twelve a deadlock Go reports and OctoGo waits out, each printing Go's lines up to there (held with the shim's OGO_UNBUFFERED: killed by the timeout, a buffered run had printed nothing), ten the browser and the server each blocked writing to the other once a mutated parse lost its place in a request or a response (bufio's ReadSlice and fill, the chunk's line and its length, the request line, a HEAD's body), two TestChunkReadPartial's reader waiting on its pipe, and m0155, growBytes(chunk, 0), an append past the capacity Go grows. On the board, built by master at 2090893, the 318 mutants Go ends print Go's output, the 29 panics with Go's message; two of them were first cut short, m0008, whose parse of the settings takes decim's 2 for the level, which CH1 never falls to, every sample arming the trigger again before its own firing is asked, and m0069, whose ring is never counted full: each samples until `t*32` wraps past int's 32 bits and indexes CH2's sine at -10, Go in a fraction of a second and the board in four minutes from the load, past board.sh's two minutes, and run again past their time they panic as Go does. The three Go runs out of time on, as the host does, endless loops of DrawMask's and of the chunked reader's, are not loaded. Eighteen built to the original's binary: fifteen swap two lines whose order Go does not read, two keyed fields of a literal (ten), two constants (three) or a constant's declaration and a statement (two); m0248's `i-0` for `i+0`; and m0086 and m0235 mutate functions nothing calls, bufio's Writer's WriteByte and ascii's Is, neither in the listing. No fuzzer part changed since dom98. A clean round: the count is 2 of 3, against master on dom105's fixes and dom106's (8508af7).
**dom108, a building controller's rule engine** (2026-11-09, the third round of the count, against master on dom105's fixes, dom106's and its own): Go 1.27's go/token -- the tokens, Position, File and its line tables, a FileSet's AVL tree of files -- with position_test.go, tree_test.go and token_test.go, go/scanner with scanner_test.go, path with its tests and examples, and strconv's quoting, quote.go and isprint.go over internal/strconv's ParseUint, with quote_test.go, ported; utf8, sort's pdqsort over an Interface, math/rand's generator and math/rand/v2's PCG beside them, what the tests ask. And the building: six rooms' 36 points, a plant on a cog, and the rules the engineering tool writes from the building's sheets in Go's syntax, a //line directive before each declaration, //bms:every directives read off the comments of go/scanner's ScanComments mode, compiled by recursive descent, the operators by token.Precedence, into a stack machine's instructions on the controller's cog: ranges over the rooms a pattern matches, the points' names joined and cleaned by path and matched by path.Match, string literals unquoted by strconv.Unquote, every error into a scanner.ErrorList at the FileSet's position in the sheet's lines, sorted, one a line, and printed by PrintError; a lights file of nine errors sent again fixed and the old file removed from the FileSet, a rule stopped by a division by zero at its position. The port ported as written but for what the language says otherwise (README): what Go allocates the pools' and the arenas', and what a FileSet holds -- its Files, the tree's nodes, the line tables -- pools no rewind takes back but the runner's after each of go/token's tests and after the last of go/scanner's, whose tests share one package FileSet: rewound after each of its tests, the next test's nodes were the tree's, "bad node.balance" in Go as here; sync's Mutex and RWMutex channels of one, atomic.Pointer a word under a lock of its own; the keywords' map the token table searched, a test's map a slice of its entries; what a test's handlers and iterators read of it the package's, no literal capturing; the race tests' goroutines jobs of the controller's and the plant's cogs before the day begins (dom107's), a test's go statement reached through the runner's table costing seven slots; an ErrorList by its address in an interface, and internal/strconv's Error constants the addresses of package variables of their values; Go's generic functions stenciled. Its first build met a false refusal of the checker's: `pos, parent := t.locate(k)` of a `**node`, go/token's tree, and then `*pos == nil`, "nil is no value of struct", and so `*p == &n`, `*p != q` and a switch's `case nil:`, for a `**T` bound from a call's result, a method's or a field's; nonBoolOperand read the variable's type off the name of what it points at, two stars down, before the type its initializer gave it. Of the same cause, Go's rejects `*p == n` and `var x node = *p` passed the checker, and the target's compiler refused the C, "a fault of ogo's", no binary written, with a struct of one word as of two (LOUD); every other question of the row, a field, a call, `%T`, an interface, a store through it of a frame's address, was asked right (a false refusal and a loud fault, fixed, c34ba75: the inferred type is asked first; in every release checked). **A name a declaration records for what a pointer points at is asked how many stars down it is: the type the initializer gave answers first.** The program prints Go's output on the host and on the board, 224 lines in 10.8 s from the load, 52 tests and eight examples passing and one skipped as -short skips it, the second lights file and the hvac file loaded, the day's outputs written at the rules' positions; the binary is 442 KB, 72 KB to spare. Its twin prints one output at run.py's GOMAXPROCS=1, ten runs, and at 4 (dom107's rule); but the first draw of its mutants met a DIFF, m0276, the controller answering the tick before it runs the rules, and main rewinding the arenas under it, a race of the mutant's own, which Go's race detector named, with two of the port's own beside it that no output showed: TestFileSetRace's jobs reading what the test set again for the next one, and atomic.Pointer a word read with no lock. Both taken out, the twin ran clean under the race detector, three runs, and the mutants were drawn again. **A domain program's twin is run under Go's race detector before the mutants are drawn: a race no output shows is the first question a mutant's DIFF asks.** Of its 400 mutants, drawn from go/token (40) and its tests (43), go/scanner (35) and its tests (61), path (13) and its tests (15), strconv's quoting (29) and its tests (13), utf8 (40), sort (18), the generators (20) and the building (73), outside the carried parts, the arenas, unicode's and strconv's tables, math/rand's cooked table and the runner, 329 print Go's output on the host and 28 panic as Go does with Go's message; the 41 both refuse are the parser's and the checker's, 40 at Go's line, 7 in Go's words, 18 a syntax error at Go's token and 15 in words of their own, and m0375, a duplicate index in a keyed array literal, refused by the emitter with no position (in every release checked, listed); and two Go takes are refused as DIFFERENCES.md says they are, m0129's statement past a goto, unreachable code, and m0326's literal capturing t. On the board, built by master at c34ba75, the 324 mutants Go ends print Go's output, and 27 of the 28 panics with Go's message; m0132's and m0136's first loads were lost to the loader, "timeout waiting for initial checksum", and loaded again they printed Go's output. The 28th, m0045, moves TestFileSetRace's `tokenRaceR[i] = r` past the send that starts the job reading it, a race of the mutant's own: run.py's twin, at GOMAXPROCS=1, panics on the nil its job read before main's store, as the host does, and on the board the other cog read the store, the original's output byte for byte; the twin under Go's race detector, at 4, prints the board's output and names the two races, one for each job. The five Go runs out of time on, as the host does, are not loaded: m0061's strconv bsearch stepping to `h * 1`, its middle again, m0206's scanner taking every rune but a newline for white space, EOF's -1 among them, m0114's isHex true of the same -1, m0260's path.Match looping on an empty pattern, and m0052's math/rand source never seeded. Thirty-seven built to the original's binary: seventeen in functions nothing calls, utf8's Valid and the word reader only it asks (six), FullRuneInString (three), DecodeLastRune and DecodeLastRuneInString (three), and sort's Stable with the symMerge, rotate and swapRange under it (five), none in the listing; three in a branch a constant leaves dead, utf8's word of a string at eight bytes, utf8PtrSize being 4 (two), and fixOffset's panic under token's debug, false; two constants that are what they were on a 32-bit target, utf8PtrSize's `>> 62` and randv2's Is32bit of `^uint(1)`; and fifteen two lines whose order Go does not read swapped, of a constant block (seven), of the token table's keyed literal (seven), and FileSet.file's `defer s.mutex.RUnlock()` and its RLock. No fuzzer part changed since dom98. A clean round: the count is 3 of 3, against master on dom105's fixes, dom106's and its own (c34ba75).
**dom109, a pick-and-place arm's controller** (2026-11-09/10, the first round against v1.0.0-rc.4): gonum v0.16.0's num/quat -- the arithmetic, Parse, the exponential, the logarithm and the power, the trigonometric functions -- num/dual, num/hyperdual and num/dualquat, each with its elementary functions and Fike's, spatial/r3 -- vectors, boxes, triangles, rotations and its 3x3 Mat -- and floats/scalar, ported with their tests and examples; dom93's ParseFloat and dom96's math/rand/v2 Rand, PCG and NormFloat64 beside them, what the tests ask. And the cell: an arm of four joints, each joint's transform a unit dual quaternion and the pose their product, held at each move's end to the tip r3's rotations of the links give; the task's Jacobian four evaluations of it in dual numbers, inverse kinematics damped least squares over it, solved by Cholesky's factorization and clamped to the joints' limits; a move a straight line timed by the minimum-jerk profile in hyperdual numbers, whose first and second derivatives choose its duration, lifted up, over and down where it would put the tip or the elbow into one of r3's keep-out boxes; the drives and the wrist's IMU on a cog, its rate of turn 2 log(prev⁻¹ cur)/dt and its gravity conj(q) g q, NormFloat64's noise on both; a camera on another reporting the parts on a moving belt in pixels, found again through r3's Mat of its rotation; the recipe's bins quaternions quat's Parse reads, one of them no quaternion, another turning about z and a part naming it; the bins' table probed at three points, a Triangle's unit normal; and the elbow's gear slipping once, which the encoders do not see and the attitude does, estimated by quat's Exp of the IMU's rates and pulled toward its gravity: the move stopped, the arm homed and the part fetched again. The port ported as written but for what the language says otherwise (README): what Go allocates the pools' and the arenas', rewound after each test and each pass of r3's loops that allocate; quat's parseError an error by its address, and TestParse's comparison of two errors a helper's; gonum/mat's Matrix r3's own interface, a Mat and a Transpose implementing it; Format, which takes a fmt.State, left out with TestFormat; trig_test.go's wants from math/cmplx written as the values Go computes, complex numbers being 1.1's; the icosphere's map a table of edges searched; the channels the cogs are handed made in the package, not in the function starting them (by design), and handed as the package's, not read through the cell's pointer to a composite literal (dom94's, listed). Its first builds met two gaps. printf takes no explicit argument index, `%[1]v` refused as "unknown formatting verb %[" (listed; the argument is handed twice). And the target's backend refused the program, "exceeded local register limit", with no function named: the tests' tables of elements whose fields are calls, math.NaN(), math.Inf(1), quat's NaN() and Inf(), held every call's result in a temporary of the package's initialization, one C function, 1765 of them where a cog has 480 registers; dom106's stubbing found it, the initialization stubbed taking the error with it, where regfind built every function alone. A table of about seventy such elements outgrows a cog, at package scope or in a function, and ogo build's advice, to split the largest function, names the table's function in a function and main at package scope, where the function over the limit is the initialization the emitter writes (listed): the values are package variables of the tests', and the initialization holds 318. The Hub RAM took cuts: 664 KB as first assembled, half of it the tests' tables built at initialization element by element; left out, the costliest first, hyperdual's, dualquat's and dual's TestPowReal, quat's TestPow and its six hyperbolic functions' tests, scalar's TestEqualsRelative, TestRound and TestRoundEven, and r3's TestBoxUnion, TestBoxEmpty, TestTriangleDegenerate and its eight tests of the matrices' arithmetic against mat.Dense. The program prints Go's output on the host and on the board, 157 lines in 34.0 s from the load, 61 tests and examples passing, two parts placed in two bins and one slip; the binary is 501 KB, 23 KB to spare. Its twin prints that output at run.py's GOMAXPROCS=1 (dom107's rule), and Go's race detector names no race in three runs (dom108's). Of its 400 mutants, drawn from quat (17) and its tests (62), dual (16) and its tests (20), hyperdual (44) and its tests (23), dualquat (3) and its tests (11), r3 (61) and its tests (64), scalar's tests (8), the examples (20) and the cell (51), outside the carried parts, the arenas and the runner, 339 print Go's output on the host and 5 panic as Go does with Go's message, three of them r3's errors of a Mat; the 51 both refuse are the parser's and the checker's, 47 at Go's line, 7 in Go's words, 11 a syntax error at Go's token and 29 in words of their own, three at the token a mutation made, a line above Go's, which reads on to the next (m0170's and m0210's `- r3Mat {` of a literal's result, m0309's `&&` before a brace), and m0215, a duplicate index in Box.Vertices' keyed array literal, refused by the emitter with no position (dom108's, listed). Five differ from Go on the host. m0354 swaps a send to the camera's cog with the receive of its answer, a deadlock, which Go reports and OctoGo waits out, as DIFFERENCES.md says; run unbuffered, its 128 lines up to there are Go's. The other four put a NaN into a move's duration -- m0011's r3's Unit taking a vector whose x is zero for the zero vector, m0015's quaternion product dividing by a part that is zero, m0048's hyperdual difference a quotient, m0180's z axis of no length, the base turned about nothing -- and the planner's `n := int(m.duration*rate) + 1` decides whether a move is lifted: gc's int of a NaN on 386, the twin's, is -2147483648, so the loop over the samples never runs and the move goes straight, where OctoGo's is 0 and the move is lifted, "approach/up". The spec leaves the value to the implementation ("if the result type cannot represent the value the conversion succeeds but the result value is implementation-dependent"), and gc's ports differ: an int of a NaN is -2147483648 on 386, the most negative int64 on amd64, and 0 on arm and arm64, which saturate an int32 out of range where 386 and amd64 give the most negative one, and an int64 of a NaN is 0 on 386. OctoGo's float64 converted to 32 bits is the low word of its conversion to 64, which is amd64's, so a NaN or an infinity is 0 and a value out of range in the int64s wraps, int32(3e10) -64771072, which no port of gc's gives, on the host and on the board alike; a float32's is C's cast, -2147483648 on the host and 2147483647 on the board; and float64.go's comment, "the most negative int64 here, as gc's on 386", is amd64's: it says so now, and DIFFERENCES.md has the entry, on the user's call. **A value Go leaves to the implementation is asked of gc's other ports before its DIFF is called a fault: an int of a NaN is -2147483648 on 386 and 0 on arm64.** On the board, built by rc.4 at e03410d, 338 of the 339 mutants Go ends print Go's output, and the 5 panics with Go's message; m0033's and m0138's first loads were lost to the loader, "timeout waiting for initial checksum", and loaded again they printed Go's output. The 339th, m0243, makes r3's Triangle an array of four vectors, and its build says the program does not fit the P2's 512 KB of Hub RAM, main's stack needing 21644 bytes beside 503288 of code and data, 644 more than there are: the program's size, which ogo build measures against the binary and says, as it should. Fifty-six built to the original's binary: twenty-one in functions nothing calls, none in the listing, r3's Mat.Mul (seven), Add (five), Sub and Outer (two each), Scale, Eye and Line.vecOnLine, the left-out tests' (one each), and quat's sameApprox, the left-out hyperbolic tests' (two); and thirty-five two lines whose order Go does not read swapped, a keyed literal's fields in the packages (seventeen) and in the tests' tables (fifteen), Box.Vertices' keyed array (one) and a constant block (two), no two calls among them. No fuzzer part changed since dom98. A clean round: the count is 1 of 3, against rc.4.
**dom110, a cold store's alarm notifier** (2026-11-10, the second round against v1.0.0-rc.4): Go 1.27's net/textproto -- the header, the reader with its dot reader and MIME header, the writer with its dot writer, the Conn and its pipeline -- net/smtp's client and its PLAIN auth, net/mail -- messages, addresses and their parser, dates -- mime's encoded words and media types, and mime/quotedprintable, ported with their tests and mail's and quotedprintable's examples; strings', bytes' and unicode's functions OctoGo's packages lack, base64's encoder, strconv's Atoi and net's SplitHostPort and ParseIP ported beside them, dom91's bufio and io, dom78's time and dom97's netip carried, what they ask. And the cell: a cold store's alarms, each mailed by the notifier on main through smtp.SendMail with PLAIN auth to the plant's relay, a cog speaking SMTP over textproto across a link of two channels of bytes, its Subject Q-encoded words of German rooms' names, its body quoted-printable UTF-8, its Date RFC 1123 in the plant's zone, its Content-Type FormatMediaType's; the relay refusing an engineer who has left (550, sent again without him) and losing its line in the middle of the fourth session (421, tried again), and keeping what it delivers; the operator's client reading the mailbox back through ReadMessage, an AddressParser with a WordDecoder, Header.Date, DecodeHeader, ParseMediaType and quotedprintable's Reader. The port ported as written but for what the language says otherwise (README): what Go allocates the pools' and the arenas', rewound after each test, subtest, table pass and send; strings.Builder a strBuilder over the bytes arena, which an io.Writer can hold; each map a table behind a pointer, compared and printed as Go's are; textproto's ProtocolError and mail's charsetError errors by their address; PrintfLine's, Cmd's and cmd's arguments text, fmt's verbs over any being printf's alone; mail's two capturing literals named functions, decodeRFC2047Word's charset reader over package variables and consumeAddrSpec's deferred restore handed err by its address; the network the cell's links, there being no TLS, StartTLS left out. Its port met four refusals and host faults, fixed: an AND NOT of a constant passing through a value past 64 bits, `x &^ (mask&(1<<64-1))` of textproto's header bytes' 128-bit masks, refused, the complement asking a 64-bit fold that stopped at the mask's name (40f4fc5); a method of several results promoted from an embedded struct and called through a field, smtp's `c.Text.ReadResponse(250)`, a target/result count mismatch, the method named on the field's own type (40f4fc5); a named result beside a literal's own, net.SplitHostPort's addrErr, declared unused, and `"=?UTF-8?Q??="`, a trigraph in the C, no build on the host (0841799). Two it listed: a method of several results on a parenthesised literal's address, `(&addrParser{s: address}).parseSingleAddress()`, refused (listed; the literal's address bound to a local first); and a value read out of a local table, a field of a range copy of an element of a slice literal holding composite literals' addresses, taken to hold the frame (dom75's per-variable marks, listed; the tables package variables'). The Hub RAM took cuts, the costliest first: textproto's TestReadLineLongLine and TestLargeReadMIMEHeader, which held the arenas' high marks, mail's TestAddressParser and TestDateParsingCFWS, smtp's TestExtensions, TestHello and CRAM-MD5 with crypto/md5 and crypto/hmac, mime's TestParseMediaType, its 83 cases 9 KB of code building them at the start, and quotedprintable's TestRoundTrip and TestExhaustive, which asks regexp and the qprint program (README). And on the board, built by master on those fixes (0841799), the program printed mime's ten tests and nothing more, stopped in mail's TestParsing, where the host printed Go's output. strings' makeASCIISet hands back an asciiSet, a [256]bool, through the caller's storage, and the emitter copied it there as `memcpy(_ogo_ret->_0, as, sizeof(_Bool)*256)`; the target's C compiler answers 4 for sizeof(_Bool) and of a typedef of it, where a _Bool takes one byte in an array, a struct and a variable and every other type's sizeof is its stride (doc/bool-sizeof.c), so the copy was 1024 bytes into 256 and overwrote the caller's frame, through every TrimLeft of a cutset of two. The host was right; every release checked, v0.59.0, rc.3 and rc.4, wrote the copy so, and the build on 0841799, loaded again for this account, prints the same ten lines and then nothing in 40 s. The emitter spells a bool's size sizeof(uint8_t) now (cSizeof), and unsafe.Slice's length check sizes an element by the expression; a copy sized by an object, sizeof(dst), was always right (67e9d48). **A size the emitter asks of the target's compiler by a type's name is asked against the type's stride: sizeof(_Bool) is 4 on the board, and a bool takes one byte.** On the fix the program prints Go's output on the host and on the board, 112 lines in 4.2 s from the load, 54 tests and examples passing, five alarms mailed, one sent again without an engineer who has left and one tried again after the relay lost its line, and the five read back; the binary is 499 KB, 17.8 KB to spare beside main's stack. Its twin prints that output at run.py's GOMAXPROCS=1, and Go's race detector names no race in three runs. Of its 400 mutants, drawn from quotedprintable (22) and its tests (17), mime (58) and its tests (38), textproto (70) and its tests (40), smtp (18) and its tests (28), mail (39) and its tests (44), the examples (1) and the cell (25), outside the carried and ported-beside parts, the arenas and the runner, 251 print Go's output on the host and 26 panic as Go does with Go's message, eight of them an arena out of memory and three the relay's full mailbox, and m0241, its dot reader's loop reading nothing, `n == len(b)`, ends neither under Go nor on the host; the 117 both refuse are the parser's and the checker's, 108 at Go's line, 7 in Go's words, 36 a syntax error at Go's token and 74 in words of their own, three a line from Go's in an expression or a literal of several lines (m0193's `-` of a concatenation of strings, at the operand four lines below the expression's first, m0272's and m0343's two lines swapped, a condition's operands and a literal's fields, each reported at the other line of the two), and six a duplicate index in a test table's keyed slice literal, refused by the emitter with no position (dom108's, listed). Five differ from Go on the host, each by design. m0009's consumePhrase grows its words by none and m0263's date layouts are made fewer than it appends, and an append past the capacity panics, "append: out of capacity", where Go's allocates (DIFFERENCES.md). m0163's SendMail test server, m0203's dot reader, its state set after the line is read, and m0217's server, its greeting after the read it waits on, deadlock, which Go reports and OctoGo waits out, as DIFFERENCES.md says; run unbuffered, their 65, 70 and 66 lines up to there are Go's. On the board, built on 67e9d48, 276 of the 277 mutants loaded, all but m0241, print Go's output, the 26 panics with Go's message among them; m0089's first load was lost to the loader, "timeout waiting for initial checksum", and loaded again it printed Go's output. The 277th, m0159, makes a link's Read take every byte for the writer's Close, `c != 0`, and fails smtp's TestSendMail as Go does, the client on main and the test's server on a cog each printing the EOF it met, at once, and the board mixed the two lines' characters, `\tEO\tFRead error: E` and `OF`, where Go printed `\tEOF` and `\tRead error: EOF`. Every print form mixes so: a probe of two cogs printing 400 lines each, println, printf of an error and printf of two ints, kept about 160 of its 800 lines whole on the board, and on the host between 232 and 697 in three runs, mixed by characters there too. Go keeps each print's output together, println under the runtime's print lock and fmt.Printf formatting the line before it writes it in one call; OctoGo's print writes as it goes. The rounds of October saw the prints of two cogs mix in their mutants and read it as noise, and neither DIFFERENCES.md nor specs.go said so: both do now, on the user's call, the entry's example a cog's Error method waiting while main prints, which puts main's line in the middle of the worker's on every run, on the host and on the board. **A difference a mutant shows is stated in DIFFERENCES.md before it is called by design: the prints of two cogs mixing was noise to the rounds of October, and no page said so.** Twenty-six built to the original's binary: six in functions nothing calls, none in the listing, textproto's trimString (five) and ReadLineBytes (one); one in a comment, mail's package documentation; and nineteen two lines whose order Go does not read swapped, the terms of a constant mask ORed together in mime's isTokenChar and isTSpecial and textproto's validHeaderFieldByte (three each), a keyed literal's fields (five) and a keyed slice literal's elements (four) in the tests' tables, and a declaration and the call beside it in mail's consumeAddrSpec, no two calls among them. No fuzzer part changed since dom98. **A failed round: the count is 0, against master on 67e9d48.**
**dom111, a solar inverter's web API and its cloud uplink** (2026-11-10, the first round against master on dom110's fix): Go 1.27's net/url -- the escapes and their encoding table, URL and its parser, Userinfo, Values, ResolveReference, JoinPath, Redacted, Clone -- ported with its tests and examples; dom110's strings, strconv's quoting and Atoi, netip's ParseAddr and its MIMEHeader's table, here Values, carried, and dom108's path. text/template/parse was the round's first choice and was left: its parser reports an error by panicking and Parse recovers it, recover being planned for after v1, and its numbers parse complex constants, 1.1's. And the cell: a rooftop inverter's HTTP API on a cog, the installer's tablet on main sending it requests over a channel of request structs -- a target parsed by url.ParseRequestURI, its path cleaned by JoinPath, its query and its form read by url.ParseQuery; the status and the history of a model of its panels stepped a quarter of an hour at a time, the irradiance of the hour derated by the panels' temperature; bad escapes, a semicolon in a query, a control character, a relative target, IPv6 literals with a zone and with a bad escape, a path climbing out of /api and OPTIONS * among the requests; the uplink's endpoint configured through a form, refused over http and without credentials. Then the uplink posts the day's readings in batches to the cloud, a second cog: each batch's URL the endpoint's JoinPath and a query Values.Encode sorts; the cloud refuses a mistyped password (401), redirects the first upload by a reference relative to the request (307, ResolveReference), and moves the site to another host by an absolute URL (308), the uplink logging every URL Redacted. The port ported as written but for what the language says otherwise (README): what Go allocates the arenas' and the pools', rewound after each test, each pass of the tables' loops and each of the cell's exchanges, what outlives one kept in backings of its own; Values a table behind a pointer, reflect.DeepEqual of two hdrEqual's, of two URLs urlDeepEqual's; EscapeError and InvalidHostError, strings, errors by their address; GODEBUG's two settings package variables t.Setenv sets; badSetPath, a linkname'd declaration without a body, left out, and its //go:linkname with it; TestJSON and TestGob, which ask reflection, and TestParseQueryLimits' cases of 10000 parameters, 60 KB of text, left out. The first build of the Go twin found the //go:linkname of badSetPath still there: gc refuses it, "//go:linkname must refer to declared function or variable", and the compiler had taken it. The checker asked //go:noescape where it stands, in gc's words, and took every other //go: comment for a comment: a program gc refuses for a directive built -- //go:noinline in a body or above a variable, //go:build past the first declaration, //go:embed without the embed package, //go:linkname in a file not importing unsafe or naming nothing, the runtime's, the standard library's and cgo's directives (SILENT, a program Go rejects accepted, in every release). directives.go models cmd/compile's noder of Go 1.27 -- noder.go's pragma and checkEmbed, lex.go's pragmaFlag and pragcgo, writer.go's checkPragmas and collectDecls: a directive on a line of its own, attached to the declaration whose first token it precedes, a flag directive taken by a function's only, //go:build by none, a file here being its twin without the package clause, //go:embed by a variable's spec and then refused for the embed package this compiler does not have, //go:linkname in a file importing unsafe naming a function or a variable of the package, once (d7ba3b0). sweeps/directives, 606 programs, each directive gc knows, valid and not, at each of fourteen places, found 419 accepted; now every verdict is gc's, and every error the checker gives is one gc gives at its line and column. dom94's //go:linkname in a file not importing unsafe is refused now, as gc refuses its source as written. **A check written for one of gc's directives asks what gc asks of all of them: //go:noescape's place was refused in gc's words, and a stray //go:linkname built.** The sweep's twins are Go that gc refuses, and the first suite after them failed on six hundred: **A sweep of programs Go refuses keeps its rows under testdata: go test ./... builds every package the module's tree holds.** Three of the tests' local tables of composite literals' addresses -- TestURLRedacted's, TestJoinPath's, TestURLClone's -- were taken to hold the frame where a method keeps what its receiver holds or a field of a range copy goes where it outlives the frame, dom110's listed row (dom75's per-variable marks): the tables are package variables'. The program prints Go's output on the host and on the board, 141 lines in 3.0 s from the load, 27 tests and 28 examples passing, 7 batches uploaded, one refused; built --gostack 2048, the inverter's cog asking 1818 longs; the binary is 329 KB. Its twin prints that output at run.py's GOMAXPROCS=1, and Go's race detector names no race in three runs. Of its 400 mutants, drawn from net/url (115) and its tests (208), the examples (19) and the cell (58), outside the carried parts, the arenas and the runner, 287 print Go's output on the host and 23 panic as Go does with Go's message, two of them an example's log.Fatal, here panic(err); the 87 both refuse are the parser's and the checker's, all at Go's line, 17 in Go's words, 14 a syntax error and 56 in words of their own. Three differ from Go on the host, each by design: m0288 swaps the tablet's send of a request with its receive of the answer, a deadlock, which Go reports and OctoGo waits out, as DIFFERENCES.md says, its 104 lines up to there Go's when run unbuffered; m0312's escape writing a byte at j/2 and m0371's Encode joining its pairs by == 0 fail TestEncodeQuery as Go does, and its message prints the Values with %+v, a struct holding a pointer here where Go's is a map, the address the only difference. On the board, built on d7ba3b0, all 310 mutants Go ends print Go's output, the 23 panics with Go's message among them, each at its first load. Seventy-two built to the original's binary, every one two lines whose order Go does not read swapped: a keyed literal's fields in the tests' tables (fifty-four), the encoding table's keyed elements (fifteen), the cloud's two constants, two declarations without values in url's parse, and a pass's rewind and the brace opening the block after it, no two calls among them and none in a function nothing calls. No fuzzer part changed since dom98. **A failed round: the count is 0, against master on d7ba3b0.**
**dom112, a laboratory's instruments found on its network by multicast DNS** (2026-11-10, the first round against master on dom111's fix, d7ba3b0): x/net v0.61.0's dns/dnsmessage -- the Message, its Header and its sections, Name and its compression, the Parser and the Builder of every resource type, EDNS(0)'s OPT and RFC 9460's SVCB and HTTPS -- ported with its tests, its names kept as Go has them, the port being the program's one package, but Builder and NewBuilder, which this compiler's universe holds for its own Builder; dom111's strings, strings' EqualFold with unicode's SimpleFold and utf8's decoding carried. And the cell: a laboratory's segment of three instruments, each answering multicast DNS and DNS service discovery on a cog -- a balance holding balance.local. and two spectrometers that boot together and both probe for spectro.local. -- the switch on main relaying each packet from its sender to every other node, as a multicast group does, and the laboratory's browser there too, caching what every response says, the cache-flush bit's whole set and a goodbye's TTL of 0 kept a second, browsing _http._tcp with the answers it knows, resolving the instances from the additional records. The spectrometers' probes meet, the tie-break compares their proposed A records, the earlier defers a second, finds the name defended and takes spectro-2.local.; the balance's records are asked again at 80% of their TTL; a firmware's report whose name points at itself is dropped by every node; the balance leaves with a goodbye. A resolver on a fourth cog answers unicast DNS for the vendor's cloud: an HTTPS record whose SvcParams SetParam keeps sorted, a CNAME chain, a name the zone does not have with its SOA, a TXT too long for 512 bytes truncated and asked again with EDNS(0), BADVERS for an EDNS version 1. The port ported as written but for what the language says otherwise (README): every append given the arena's room where Go's would move the slice; a resource body unpacked and each nestedError from its type's pool; the maps of names tables of pairs, the compression map a table behind a pointer; slices.Insert and Delete stenciled; reflect.DeepEqual written out for what the tests compare, a nil slice and an empty one apart as reflect has them; the tests' tables of a Parser's method values and of literals reading it taking the Parser handed in; what largeTestMsg and its kin hand back made in the arenas, a literal's backing being the frame's; TestBuilder's switch a function of its own, the test's locals outgrowing a cog's registers; the AllocsPerRun tests, TestNoFmt, TestTooManyRecords' 17 MB of Questions, a 64 KB SVCB value and the example, which prints net.IPs, left out; FuzzUnpackPack its seed corpus's run, as go test runs it. The first host build of the port failed in gcc, "'Header' has no member named 'Name_'", in buildTestSVCBMsg's `return Message{Questions: questionsOf(), Answers: resourcesOf(Resource{ResourceHeader{Name: MustNewName(...), ...}, svcb}, ...), ...}`. A literal binds its values that do something to temporaries in the order written, every one but the last (bindLitValues, c034cb7 of 2026-09-16), and rendered them there with the literal still the owner of the copies C cannot put in an initializer, which a struct holding an array is -- so a literal inside a bound value, a call's argument, recorded its element's copy at the path the element has in it, and the outer literal's copies wrote it into the outer: `Outer{Pre: f(), Es: elemsOf(Elem{Hdr{Name: mk("abc")}, 1}), Post: f()}` gave o.Header.Name "abc" and the element a zero Name where Outer has such a field, and failed in both compilers where it has none (SILENT where the path exists). Swept, sweeps/litfill, ten shapes of the bound value -- variadic, an argument, a pointer's, a method's, nested a level, an array call's, a slice literal's, an interface's, a direct field, two calls -- against an outer with the inner's paths and without, in five positions, 100 rows: under rc.4 55 printed wrong and 25 failed in gcc, the same under v0.58.0 and v0.50.0 but for 10 refused there. And beside it the sweep found the order the binding exists for broken: a value of a struct holding an array bound nothing, a literal holding one binding nothing at all, so the value, evaluated ahead of the statement for the copy that fills its element, ran before every value written before it, `Outer{Pre: pre(), N: mk("x"), Post: pre()}` calling mk first (SILENT, since c034cb7, in every release checked; sweeps/litorder, thirteen kinds of value in seven positions, 91 rows, the 21 of the two kinds holding an array wrong under rc.4, v0.58.0 and v0.50.0 alike). The bound values are rendered with no owner for a literal's copies now, as notLitOwner renders a call written as an element, and a value of a struct holding an array is bound in its turn, the last too where a value after it reads anything, its copy reading the temporary back as an array call's does; a nested literal asks for its values again, and the one an enclosing literal bound is bound once. Two more were waiting behind them: a pointer bound so for an interface field was not read through its temporary, `Outer{Pre: f(), B: &T{x: f()}, Post: f()}` refused, "internal error: a literal's value bound to keep evaluation order was not read through its temporary" -- on master as before, its message now naming the value and its place -- the interface built again from the operand, which would have run its calls twice; and a call standing as an interface field, largeTestMsg's `newCNAMEResourceValue(CNAMEResource{MustNewName(...)})`, had its literal argument's copy written through the interface, `memcpy(&r.Body.CNAME, ...)`, the element walk handing an interface's value to ifaceBraceC with the literal's owner kept. **A value bound ahead of a statement for its order is rendered as what it is there, the argument of nothing around it: an owner a walk keeps for the literal it stands in is the literal's, not the value's.** **A value a binding leaves unbound still runs, and is asked where: a struct holding an array was bound nowhere and ran ahead of the statement, before what Go runs first.** Both sweeps print Go's on the host now, and on the board. The run cases, 1520 programs with 400 fuzzer seeds, have the C they had; of the domain programs dom59 to dom111 none builds otherwise but by its temporaries' numbers; p2-11's and obeam's fourteen binaries are byte-identical (0a4e7ee). And one of the mutants Go refuses built: m0037 swaps unpackResourceBody's `rb := newSRVResourceValue(...)` with the `*rb, err = unpackSRVResource(...)` after it, and Go says "undefined: rb". A target with a star reads no name off its head for the assignment's own checks, and of a call's several results checkResultsAssign asks only a target the walk could type: `*q, err = mk()` for a q nothing declares, or for one of type int, went to the C compiler, and built where a C name of q stood in its scope, here another case clause's rb (SILENT, a program Go rejects accepted, in every release checked). One value, `*q = v`, was asked by checkDerefAssign, a list of values by the walked targets, an if's header by its names; a call's results by nothing. checkResultTargetBase asks each target of them what those ask, the name declared and what the star reads through a pointer, in Go's words at the name, at the head and as a later target, through a field or an element (9c8b533, testdata/result_star_targets.ogo); `*h.q, err = mk()` of a field h does not have stays the emitter's refusal, which names no position. **A question asked of a target in one form of assignment is asked in every form: a star's name was asked of one value and of a list of them, and of a call's several results by nothing.** The program prints Go's output on the host and on the board, 130 lines in 3.8 s from the load, 43 tests and FuzzUnpackPack's seeds passing; built --gostack 2200, a node's goroutine recursing through nestedError's Error and asking 2186 longs; the binary is 452 KB. Its twin prints that output at run.py's GOMAXPROCS=1, and Go's race detector names no race in three runs. Of its 400 mutants, drawn from dns/dnsmessage (129) and its tests (175), the cell (77) and the port's comparisons and tables (19), outside the carried parts, the arenas and the runner, 223 print Go's output on the host and 17 panic as Go does with Go's message; the 142 both refuse are the parser's and the checker's, all at Go's line, 16 in Go's words, 41 a syntax error and 85 in words of their own, and m0037 is refused now at Go's line in Go's words. Seventeen differ from Go on the host, each by design: thirteen only by the addresses a failing test's message prints of a Resource's Body, a pointer, and m0088 by those up to the panic of the questions arena run out, the twin's; m0196 and m0312 hand back a nestedError of a nil error, whose Error panics in a failing test's printf, which Go's fmt recovers and which here ends the program, as DIFFERENCES.md says, the lines before it Go's; m0221 swaps a query's send with the receive of its answer, a deadlock, which Go reports and OctoGo waits out, its 115 lines up to there Go's when built unbuffered. On the board, built by 0a4e7ee's compiler, to whose binaries 9c8b533's build the program and m0076 byte for byte, 239 of the 240 print Go's output, the 16 panics with Go's message among them, each at its first load. m0076 starts the third node as node 3, whose first statement indexes instr[3] and panics: nothing orders that panic against main's first line of the cell, and on the board the cog's panic is written while main writes the line, the two mixed as DIFFERENCES.md says and main stopped in it, on two loads alike, where Go, at run.py's GOMAXPROCS=1 and in twenty runs at 4, prints main's line first: the mutant's own race, by design. Twenty-three built to the original's binary, every one two lines whose order Go does not read swapped: a keyed literal's fields (sixteen), a group's constants (three), two declarations (two), two stores (one) and two equal elements of a slice literal (one), no two calls among them. No fuzzer part changed since dom98. **A failed round: the count is 0, against master on 9c8b533.**
**dom113, a wind turbine's condition monitor reporting to its operator's server over HTTP/2** (2026-11-11/12, the first round against master on dom112's fixes, 9c8b533): x/net v0.61.0's http2 framer -- frame.go's Framer, its frames' writers and parsers, the frame order, the meta headers' decoding with its limits, and errors.go and what they read of http2.go -- with http2/hpack's encoder, decoder, dynamic table and Huffman coding, http/httpguts and internal/httpsfv's parsers ported with their tests, the four packages the program's one, their names kept as Go has them; dom111's strings and strconv's Quote, dom110's io and bytes.Buffer carried. And the cell: WT07's condition monitoring system on a cog speaking HTTP/2 to the wind park operator's server on main's, over two pipes of chunks -- the preface and both sides' settings, vibration spectra posted as DATA the streams' windows let through and the server gives back as it consumes them, the CRC in trailers, an alarm the monitor marks urgent (RFC 9218) and a PRIORITY_UPDATE for the stream after it, a ping, a spectrum's frames padded, a configuration's header block over CONTINUATION frames, a firmware the server refuses with RST_STREAM, a header list past its limit it answers 431, a maintenance window and the GOAWAY after it; each side logging what it did, main printing both. Ported as written but for what the language says otherwise (README): what Go allocates from arenas and pools, hpack's Huffman tree, which Go builds once, kept past every rewind; an error of a value type into an interface as a pointer to one, the protocol's ConnectionErrors a table's so two of one code are one address as Go finds the values equal; fmt's Sprintf and Errorf the text strcat makes; hpack's mutable maps tables of pairs behind a pointer, nil a nil map; a sync.Pool's buffer a local one or the decoder's own; the emit literals that capture, readMetaFrame's and DecodeFull's, sinks the decoder hands each field; the tests' capturing literals functions over package variables; math/rand a seed and a xorshift of the test's; TestStaticTable's regexp the RFC's lines cut at their bars; three tests' tables and a loop functions and package variables of their own, built in the tests they outgrew a cog's registers; hpack's node without its `_ incomparable`, below. Four found on the way. A bare return handing back a result that has no variable of its own -- a blank one, the framer's parsers' `(_ Frame, err error)`, or one the body never names -- wrote 0 for it: for an interface, a struct, a string, a slice or a float64 a C neither compiler takes, and for an ARRAY `memcpy(dst, 0, size)`, which on the host crashed and on the board handed the caller the Hub RAM's first bytes, silently; a blank array result alone was refused. Each is the zero of its type now (bareResultC; memset for an array and a struct-out result), in every release checked (rc.4, v0.58.0, v0.50.0); build/probes/sweeps/blankret's 64 rows print Go's, and the array's row on the board. **A result with no variable is the zero of its type where a return hands it back: 0 is a scalar's zero, and an array copied from it read the Hub RAM's first bytes.** Then the framer's WriteHeaders, handed a HeadersFrameParam whose BlockFragment views a test's literal, was refused: a callee appending a struct parameter's bytes into its receiver, `f.wbuf = append(f.wbuf, p.BlockFragment...)`, kept p's contents to the summaries -- an element store, copy and a range alike -- where a slice's contents are its elements and a struct's what its fields point at, a level up, which a copy of the elements does not hold. What an append adds, what copy copies and what a store writes keeps nothing now where its type, by the summaries' own walk (summaryCur), holds no reference and no string, and what the names hold is read again once the walk types (buildHolds): build/probes/sweeps/reffree's 360 rows accept 60 more, each printing Go's, and the 90 whose values point into the caller's frame are refused as before. **A struct's contents are a level above a slice's: a value copied out of a struct's slice holds what the slice's elements reach, and where they are bytes, nothing.** A loud one, printf's %v of a pointer to a pointer of a Stringer calling String through both, is refused now as %v of a pointer is. And one listed: a struct holding a field of no bytes, Go's `_ [0]func()`, cannot be initialized for the target in a package variable, nor in a local where the field leads or trails and is not of bytes -- the target's compiler counts the field a slot in a local's initializer and none in a static's, and warns, so `ogo build` stops; a static's without the field crashes it (FixupInitList), as a designated one does, which a local's refuses -- the composite literal of hpack's node among them; build/probes/domain/dom113/zerolen's 27 rows, 17 refused so and 10 printing Go's on the board. **A field of no bytes is asked of every initializer the target's compiler reads: it counts the field in a local's and not in a static's.** The program prints Go's 136 lines on the host and on the board, 4.6 s from the load (its twin at GOMAXPROCS=1 and three times under -race the same, no race), in 513,296 of the Hub RAM's 524,288 bytes with main's stack, built --gostack 2200 (the monitor's goroutine recurses through DecodingError's Error); the server runs on main's cog, a goroutine's stack being Hub RAM the program has little of. Its arenas line keeps the tests' peaks of the arenas of slices: two cogs allocating from one, a slice grows in place by their interleaving, and the cell's bytes peaked at 18,664 under Go's scheduler and 19,132 on the board. **An arena two cogs allocate from grows a slice in place by how their allocations interleave: its peak is the scheduler's, and no output.** Of its 400 mutants, drawn from the framer (54), hpack (43), httpguts and httpsfv (22), their tests (221), the cell (42) and the port's tables and comparisons (18), outside the carried parts, the arenas and the runner, 234 print Go's output on the host and 33 panic as Go does with Go's message; two Go never ends, nor the host, which the board is not asked: m0156's `m.win < over` sends, where a stream's window is the padding's exactly, DATA frames of no data that the server reads without end, and m0392's `||` has consumeKey take no letter, so ParseDictionary's loop, which steps past a comma only where one stands, never moves. The 103 both refuse are the parser's and the checker's, all at Go's line, 15 in Go's words, 28 a syntax error and 60 in words of their own. Twenty-eight differ from Go on the host, each by design: twenty-two only by the addresses a failing test's message prints, a *MetaHeadersFrame's under %v and an error's in a struct of unexported fields under %+v; three by those and a runtime error's words, which are the target's own (m0033 and m0124, readVarInt's `p[2:]`, and m0379); and m0133, m0142 and m0348 deadlock, which Go reports and OctoGo waits out, their 81 lines up to there Go's when built unbuffered. On the board, built by 1ad002e's compiler, 265 of the 267 print Go's output, the 33 panics with Go's message among them, each at its first load; the two Go never ends are not loaded. m0273, `len(p)%6 != 0` to `len(p)-6 != 0`, has both sides refuse the other's SETTINGS, and both cogs panic at once: the server's message on main's cog is Go's, and the monitor's is mixed into it a character at a time until the server's panic stops its cog. Go ends the program at the first panic and writes its message alone, the server's in 25 runs of the twin at GOMAXPROCS 1 and 4. By design: a panic's message is a print, the other cogs running on while it is written, which DIFFERENCES.md's entry on two cogs printing at once says now. And m0221, `fh.StreamID == 0` to `< 0` in parsePriorityFrame, of a uint32 never below 0, panics "goroutine stack overflow" on main's cog in TestWriteDataPadded, on two loads alike, where Go and the host print all 136 lines. The backend drops the branch, and with it one of parsePriorityFrame's two calls through countError, a function value; the C still makes both, so the listing no longer agrees with it, and the build takes parsePriorityFrame to call every function whose address is taken (narrowTargets' exact count, since 3525f5e, in every release since v0.58.0). ReadFrameForHeader, which calls the parsers through their table, was given a margin of 7936 bytes where it had 3896, and its check stopped the program with room to spare. A LOUD fault, the bound too large and never too small: build/probes/domain/dom113/deadcall's two programs, one recursion calling through a func(string) once under `u < 0` and once under `u == 0`, check 4631 and 639 bytes short of Hub RAM's end, a taken function's 4 KB frame between them. Fixed after the round, on the user's call (d153c3d): a call through a register in a function's listing is its own or that of a copy inlined into it, the copy's read with the C or, where the listing still calls the function, reached through that call, so a listing making fewer such calls than the C reaches what the C's do; one making more is still every taken function's. Of 1,589 programs built again -- the 1,112 run cases, the domain programs dom59 to dom113 and m0221, the examples, seeds 1 to 400, p2-11 and its ten test packages, obeam checked and not -- nine have a function read so newly, each dropped call in a branch the backend finds dead: %v of a nil error, its Error behind the nil test; a branch an inlined call's constant argument leaves dead, rand's Intn(256) never at Int63n; m0221's. Three build otherwise: m0221, ReadFrameForHeader's margin 3896 bytes again and main needing 9164 more, the 136 lines Go's on the board; and dom95 and dom99, where test functions taken to call everything closed recursions no run makes, four checks gone with them -- HMAC's Clone and three of bufio's methods -- each program printing Go's on the board. deadcall's dead recursion checks where live's does, 639 bytes short, and stops there on the board. **A bound read off the listing against the C asks what the backend dropped: a call in a dead branch is in the C and not in the listing, and an exact count of the two takes the function for one calling everything.** Thirty-eight built to the original's binary: two keyed fields of a literal swapped (twenty-eight), two keyed elements of an array literal (two), two constants of a group (four), two declarations whose initializers do nothing (one), two equal elements (one); m0042 changes the store of a count testingShort, true, always overwrites, and m0398 swaps two calls in a branch comparing two package arrays' lengths, a constant false. No fuzzer part changed since dom98. **A failed round: the count is 0, against master on 1ad002e.**
**dom114, a supermarket checkout's text from the till's UTF-8 to what each device on its lines reads** (2026-11-13/14, the first round against master on dom113's fixes and m0221's, d153c3d): golang.org/x/text v0.43.0's transform -- the Transformer and SpanningTransformer, the Reader and the Writer, Chain, RemoveFunc, String, Bytes and Append -- with encoding's Encoder and Decoder, its error handlers and UTF8Validator, encoding/internal and its identifier, encoding/charmap (14 of its 42 encodings), encoding/unicode's UTF-8 with and without a BOM, UTF-16 and BOMOverride, and of runes and internal/utf8internal what encoding/unicode reads, ported with their tests, the packages the program's one, their names kept as Go has them but where two declare one, the second's its package's and the name; Go 1.27's unicode/utf16 in part, dom111's utf8, strings and strconv's quoting carried. And the cell: lane 3's till on main, a customer display of Code Page 437, a receipt printer of Code Page 858, an old scale whose labels come in Windows-1250 and the back office's journal in UTF-16LE behind a BOM, each on a cog. Ported as written but for what the language says otherwise (README): what Go allocates from arenas and pools, transform's grow and the chains' 4 KB link buffers reclaimed as Go's collector reclaims them, the decoders and encoders a pointer in the interface, a pool's, RepertoireErrors a table's so two of one byte are one address; the tests' capturing literals functions over package variables, mkChain's interface{} arguments a struct, TestChain's added cases counted and not kept; the allocation tests' goroutines' work on a worker's cog main starts once, a go statement in a test the table calls through a value running any number of times to the build. Five found on the way. A rune literal of a \x or an octal escape past 0x7f, '\x80' to '\xff' and '\200' to '\377', was 65533, U+FFFD, wherever the emitter wrote it -- println, a rune or a byte local (253 in a byte), a store, a package variable, a struct literal's field, an argument, a result, arithmetic, a comparison with a variable, a switch case -- where Go's is the code point it spells: runeLitValue unquoted the literal with strconv.Unquote, which hands an escape of a byte back as the string's byte, and decoded the byte again as UTF-8. The checker's constants were right (constant.MakeFromLiteral), so a fold of two constants, string(L), an array's length and a constant printed Go's. Silent since 647019e (2026-07-23), in every release checked (rc.4, v0.58.0, v0.50.0); charmap_test's windows1255TestCases found it, {'\x80', true, '\u20ac'}, the host's gcc refusing the byte field's 65533 and the target's compiler taking it. runeLitValue decodes the literal as the checker does now (4152c2f): build/probes/sweeps/runelit's 20 escapes in 23 positions, six of them wrong in 18 positions before, print Go's in all. **A literal is decoded once, the checker's way: strconv.Unquote of a rune literal is a string's bytes, and '\x80' was U+FFFD to the emitter's second decoding.** Then a byte order mark, U+FEFF, anywhere but a file's beginning -- in a rune literal, a string, a raw string or a comment -- built, where gc's scanner refuses it, "invalid BOM in the middle of the file"; between tokens and in an identifier it was "invalid token", and a BOM beginning the file, which Go lets stand, was refused at 1:1. The cell's invisible() found it, its '\ufeff' written by the editor as the character. The scanner lets a leading BOM stand and reports every other in Go's words at Go's line and column (565f0f5): build/probes/sweeps/bom's 15 rows, 9 built and 6 refused in words of their own before, in every release checked, are refused as Go refuses them. **A character gc's scanner refuses wherever it stands is asked inside every token that holds text: a byte order mark in a string, a rune literal or a comment was text to the grammar, and built.** The fix's own consequence was found asking `ogo fmt` of the shape it made valid: the formatter's parseSep, reading the first token's separator, met the leading BOM, a byte none of its cases stepped past, and appended for ever -- run uncapped, it took the host's memory and swap for twelve minutes. It drops a leading BOM as gofmt does, and panics on a byte it cannot step past (TestFormatLeadingBOM). **A shape a fix makes valid is asked of every tool that reads the source, and capped: the formatter looped for ever on the BOM the scanner let stand.** And three listed, each a false refusal in every release checked: a view of an element of a slice of arrays, `b[i][:]` where b is a local [][8]byte viewing a package array, stored into a package variable, refused as a view of b's own storage, where the element is what b views -- transform.Chain's `c.link[i+1].b = b[i][:]`; `(&b[i])[:]` builds and prints Go's (found/slice-elem-view); the address of an element of a variable declared with no type, `t := mk()` of a [4]R, taken for a *uint8 where it goes into an interface with methods, `var e error = &t[1]` refused "*uint8 does not implement error" (found/elem-addr-iface); and a function literal of an array result, refused "cannot return an array beside another result" though it has one, dom88's listed refusal of a function value of an array result in another's words (found/funclit-array). The program prints Go's 106 lines on the host and on the board, 7.0 s from the load (its twin at GOMAXPROCS=1 and three times under -race the same, no race), in 505,844 of the Hub RAM's 524,288 bytes, main's stack needing 5,760 of the rest, built --gostack 1400: the printer's goroutine recurses, to the build, through the chains' interfaces, a chain's link a chain. Of its 400 mutants, drawn from transform (30), encoding (17), charmap (8), encoding/unicode with runes and utf8internal (53), utf16 (4), the tests (267) and the cell (21), outside the carried parts, the arenas, the port's and the runner, 302 print Go's output on the host and 24 panic as Go does with Go's message; fourteen Go never ends, nor the host, which the board is not asked. The 57 both refuse are the parser's and the checker's, 55 at Go's line -- 8 in Go's words, 15 a syntax error, 32 in words of their own -- and two, a duplicate index, with no position, dom108's listed refusal. Three differ from Go on the host, each by design: m0218 and m0344 swap a send to a cog past another, and Go reports the deadlock OctoGo waits out, their 36 lines up to it Go's when built unbuffered; and in m0312 a test's transformer has a String method panic inside a printf, which Go's fmt prints as %!s(PANIC=...) and goes on from and OctoGo's panic ends the program at, its 327 lines up to there Go's. On the board, built by 565f0f5's compiler, 326 of the 326 print Go's output, the 24 panics with Go's message among them, all but two at their first load: m0276's and m0301's first loads were lost to the loader's handshake while the host was loaded, a NUL for the chip's version and a checksum never received, each Go's at its second. 132 built to the original's binary: 123 swap two keyed fields of a literal, 3 two lines of a constant group, 2 two keyed elements, 2 two declarations, neither reading the other (m0383's a zero slice moved past a call), and m0213 and m0244 give `r, size := rune(0), 0` a rune(1) that r's first write replaces. No fuzzer part changed since dom98. **A failed round: the count is 0, against master on 565f0f5.**
**dom115, a building's e-paper door signs, their screens WebP files the room-booking server sends over a radio link that spoils frames** (2026-11-15, the first round against master on dom114's fixes, 565f0f5, records 6e167e1): golang.org/x/image v0.45.0's riff, vp8 -- the frame header, the partitions, the token decoding, the dequantization, the inverse DCTs, the intra predictors and the loop filters -- vp8l -- the Huffman groups, the color cache, LZ77 and the four transforms -- and webp's container, its VP8X chunk, its ALPH chunk under each filter and its EXIF, ported with their tests (riff's riff_test.go and example_test.go, webp's decode_test.go), the packages the program's one, their names kept as Go has them but where two declare one, the second's its package's and the name, riff's every name riff's; Go 1.27's image's and image/color's NYCbCrA and bufio's Peek; dom106's strings, math/bits, io, bufio's Reader at Go's 4 KB again, hash, crc32, image and image/color, dom99's YCbCr and dom105's MultiReader carried. And the cell: the server on main sends each sign its screen frame by frame through the air, a cog that spoils about one frame in seven, each frame's CRC-32 telling the sign's controller, on a cog, to ask for it again; the controller decodes the screen as it arrives, through a reader over the link, and renders it on a room's door sign, 128x64 at one bit by an ordered dither, or the lobby's, 120x80 at four grays by Floyd-Steinberg, composited on white by its alpha. Some screens the server makes as it sends them: a photo behind an alpha mask, raw under the horizontal or the vertical filter or compressed by VP8L under the gradient filter, a pictogram behind an odd-length EXIF chunk, two cropped to their middle half through a SubImage; some are spoiled as a server with a fault spoils them, a byte flipped, a file cut short, a mask after its photo. Ported as written but for what the language says otherwise (README): what Go allocates from arenas and pools, vp8's Decoder zeroed where it stands; an errors.New in a function a package variable's; a slice literal a reader keeps the arena's; TestDecodeVP8L's openFile a function, its t.Cleanup gone with the file; the reference PNGs the tests decode with image/png their rows' CRC-32s, Go's own image/png decoding them when the port is made (png's reader, flate and zlib were 605,636 bytes, 81 KB past the Hub RAM before the cell); the cases past the Hub RAM left out; split for the cog's registers, vp8l's inversePredictor, decodePix's loop and the test's comparison of the planes. Nothing found on the way. The program prints Go's 55 lines on the host and 54 on the board (the last, Go's exit status, is the harness's), 13.0 s from the load (its twin at GOMAXPROCS=1 and three times under -race the same, no race), in 495,708 of the Hub RAM's 524,288 bytes, built --gostack 2600: the controller decodes through readers that call readers, as main does. Of its 400 mutants, drawn from vp8 (217), vp8l (79), the cell (37), the tests (32), webp (15), riff (11) and NYCbCrA (9), outside the carried parts, the arenas, the references, the testdata, the runner and vp8's and vp8l's tables, 190 print Go's output on the host and 166 panic as Go does with Go's message. Two differ, and are the round's silent fault: m0244 and m0270 each swap two lines of vp8's prediction-function tables, so that predFunc8 (and predFunc4) hand out a nil element, and Go prints 16 lines and panics "invalid memory address or nil pointer dereference" at `predFunc8[p](d, y, x)`, where the host printed nothing, a SIGSEGV with its output buffered. A call STATEMENT through a nil function value of no result, reached through a chain -- an element of an array, at a constant index or not, of a slice, of a package slice, of a local array, through a pointer to an array with the star or without, a field of an element, an element of a struct's array, a 2-D table's, a call's result, in an if, a for or a case -- was written `_ogo_t(args)`, no nil check: on the board the call to address zero went on as if made, "before" and "after 0" where Go panics between them, and on the host a crash. A variable, a field of a variable or a pointer, a dereference, a parenthesised element, every call whose result is taken, of one result or several, and defer and go were checked: emit.go's statement path for a trailing call of no results wrote the callee as bound, `e.emit(bound + "(")`, where every other path writes it through recFuncCallee, the nil check and the OGO_FV spelling the stack tables read. Silent since 11b85e7 (2026-10-06), whose nil check of a call through a value missed the path 364d5dc had written a month before, in every release checked (rc.4, v0.58.0, v0.50.0): build/probes/sweeps/nilfv's 58 rows, callee shapes by statement forms, 14 of them wrong under each. The statement path writes the callee through recFuncCallee too (68fcfe2), and all 58 print Go's; dom115 needs 8,488 bytes of main's stack now, not 9,716, the stack tables seeing where the call goes, in 495,796 bytes. **A check a call through a value is given is asked of every path that writes one: the statement path of a call of no result wrote its callee bare, and a nil element called address zero.** Of the mutants under the fix, m0244 and m0270 panic as Go does, 168 in all. The 42 both refuse are the parser's and the checker's, but m0109's, the emitter's in Go's words, all 42 at Go's line -- 17 in Go's words, 14 in words of their own, 11 a syntax error. On the board, built by the fix's compiler, 358 of the 358 print Go's output, the 168 panics with Go's message among them, all but one at its first load: m0393's was lost to the loader's handshake, a checksum never received, Go's at its second. 9 built to the original's binary: m0003, m0115 and m0147 swap two constants of a block of values written out; m0127 changes exifMetadataBit, which nothing reads; m0132 swaps two identical lines; m0141 and m0256 change NewNYCbCrA, which nothing calls; m0369 swaps two independent declarations; and m0289 swaps SubImage's keyed Cb and Cr, no call in either, whose slicings over one offset and planes of one length panic alike. No fuzzer part changed since dom98. **A failed round: the count is 0, against master on 565f0f5 and the fix.**
**dom116, a ferry terminal's departure boards, the hall's board and the piers' signs rendered in TrueType by a controller on a cog** (2026-11-16, the first round against master on dom115's fix, 68fcfe2, records d8271e1): github.com/golang/freetype's raster -- the rasterizer's cells and spans, the painters, the stroker's caps and joins -- truetype -- the font's tables, the glyph loader's simple and compound glyphs, the hinter's bytecode interpreter -- and freetype's Context, and golang.org/x/image v0.45.0's math/fixed and font, ported with truetype's hint_test.go and truetype_test.go, the packages the program's one, truetype's Point and freetype's Pt renamed where they meet; dom115's strings, helpers, crc32, appendBytes, Mul64 and Closer, dom113's utf8 and dom107's image, image/color and image/draw carried; the font Luxi Sans, the tests' luxisr.ttf. And the cell: the timetable server on main keeps the afternoon's nine sailings and the harbour office's reports, a delay, a gate opening, a gate closing, a cancellation, and on each minute it steps to sends the boards' controller, on a cog, what each board shows: the hall's 160x48 board at four grays by freetype's Context, hinted, a frame stroked with a butt cap and round joins and a rule with a square cap and bevel joins, the text composited through a gamma-correcting painter; each pier's 96x16 amber sign at one bit by a face at 11 points and x/image's Drawer, a destination cut short with "…" where it does not fit; and an announcement scrolling across the pier signs, rendered once into a strip a SubImage windows, thresholded by a monochrome painter. Ported as written but for what the language says otherwise (README): what Go allocates from arenas and pools, an append given its room first; the hinter's map of functions a table in the order stored; FormatError and UnsupportedError by their addresses from rings; the errors.New of a function package variables'; Name's predicate a function reading a package variable; CapperFunc and JoinerFunc values by their addresses; the stroker's `panic("unreachable")` past a for with no break dropped (unreachable code is an error here, by design); the font a package array ReadFile hands out a view of; TestBytecode's table at package scope, since the hinter keeps views of the programs it runs; the reference files tables of each glyph's line and its points' CRC-32; TestName's two fonts past the Hub RAM left out; and split for the cog's registers, the hinter's run (225 C locals) into its steering cases, three group methods of the rest and the MDRP, MIRP and DELTA bodies, parse's table switch a method. Found on the way, the port's own faults, Go's twin's and the host's alike -- two appends without room, a rewind under slices the passes grew, a quadratic Sprint, a report string rewound with its mark -- and in the formatter, held to gofmt by scripts/fmtcmp.sh, three shapes of dom116's own: a composite literal's elements spaced at a call's depth, `R: uint16(x/drawM)+srgba.R` (dom107's carried draw); `(i&(i-1))` under `&&` spaced, the run of `||`, `&&` and the comparisons read as one level where go/printer reads a tree of them by precedence; and a signature continued past its first parameter unindented (32c2653). Run then over every program the rounds left, fmtcmp, which only dom115's README says it was run on, found 18 of the 58 domain programs and none of the 10 tracked .ogo files laid out otherwise than by gofmt, 10 of them by the three shapes; and of the seven shapes left, one was the formatter changing the tokens it was given: `a & ^b`, in a call of several arguments or beside a tighter operator, was written `a&^b`, AND NOT, and `a & &b` `a&&b`, a logical AND -- binFlags had go/printer's "/*", "++" and "--" problem pairs and not its "&&" and "&^" -- the same value wherever a program builds, and `a & &b` builds nowhere where `a&&b` may; in v0.57.0, v0.58.0 and rc.4's alike. **A probe a round takes up is run over the programs the rounds before left behind: fmtcmp ran on dom115 first, and 18 of the 58 domain programs were laid out otherwise than by gofmt, one of them by a formatter changing its tokens.** **The problem pairs of go/printer are read off its source, all of them: the formatter had three of five, and `a & ^b` came back `a&^b`, another operator.** Fixed on dom116-fmt2 (1203cd8), with five more shapes: a unary after `|`, `/`, `%`, a shift or `&^` spaced as the operator is; go/printer's exprList's first case, a list whose elements all stand on its opening bracket's line printed on that line, its terminating comma dropped (dom84); a blank after a `/* */` comment the line's next token follows (dom104); a return of composite literals across lines not indented as a whole (go.dev/issue/7195, dom88); a file's leading blank lines dropped (dom81). 4 of the 68 sources are left, by three shapes listed (a comment before a comma that ends its line, dom114; dom83's table's comment column, exprList's size ratios against gofmt's; a block comment in a const's columns, dom104 and dom107). The program prints Go's 53 lines on the host and 52 on the board (the last, Go's exit status, is the harness's), 19.6 s from the load (its twin at GOMAXPROCS=1 and three times under -race the same, no race), in 500,424 of the Hub RAM's 524,288 bytes, built --gostack 2600: the controller's painters recurse through the Painter interface. The first draw of its mutants had 16 DIFFs, every one DIFFERENCES.md's "A panic in a method printf calls ends the program": testScaling's failure messages ran the strings' arena out, never rewound in the loop, and the rest of each mutant's output went uncompared -- the port's weakness; the loop rewinds the strings at each pass, and the mutants were drawn again (dom108's precedent). Of the 400, drawn from truetype (163), raster (94), the tests (74), the cell (31), freetype (19), fixed (16) and font (3), outside the head, the arenas, the carried parts, the references, the font, the opcodes' table, the runner and main, 323 print Go's output on the host, 2 of them Go's and the host's TIMEOUT, and 37 panic as Go does with Go's message. The 39 both refuse are all at Go's line, in the same refusal: 5 a syntax error, 9 undefined, 16 an operator on a string, a float or nil, 8 a type mismatch, 1 a constant index past an array (m0259, the emitter's, in Go's words). 1 Go accepts and OctoGo refuses, by design: m0051 moves a statement past a goto, code nothing reaches. On the board, built by the round's compiler, 358 of the 358 loaded print Go's output, the 37 panics with Go's message among them, all but one at its first load: m0136's was lost to the loader's handshake, a checksum never received, Go's at its second. 38 built to the original's binary, each read against the original's C and listing: 30 in a function nothing calls (Rectangle26_6's Sub, Intersect and In, the Point and Rectangle In methods, Int52_12's Ceil, Floor and Round, Int26_6's Mul, muli64 under Int52_12's Mul alone, pRot135CW and pRot135CCW, RGBAPainter's Paint, Path's String, Rasterizer's AddPath, Drawer's BoundString), 3 a constant nothing reads, 5 two lines swapped that say the same either way. No fuzzer part changed since dom98. **A clean round: the count is 1, against master on 68fcfe2.**
**dom117, a theatre's lighting console, its cues' colours faded and matched in perceptual colour spaces, its effects drawn at random, its DMX512 universe handed to the fixtures by a cog** (2026-11-17, the first round against master on dom116's records, 33d7a18, the compiler as on 68fcfe2): github.com/lucasb-eyer/go-colorful v1.4.0 -- sRGB, linear RGB, XYZ, xyY, L*a*b*, L*u*v*, HCL, LuvLCh, Oklab, OkLch, HSLuv and HPLuv, the wide gamuts and Bradford's adaptation, CIE76, CIE94 and CIEDE2000, the blends, the random colours and the palettes' k-means, Sorted's spanning tree -- and Go 1.27's math/rand -- rngSource's additive lagged Fibonacci, Rand's methods, the ziggurats of normal.go and exp.go, Zipf -- and sort's pdqsort, ported with their tests (go-colorful's seven test files, math/rand's rand_test.go, regress_test.go and example_test.go), the packages the program's one, go-colorful's names as Go has them, math/rand's and sort's prefixed, image/color's Color interface ColorColor; dom116's strings and helpers, dom109's %q, dom93's internal ParseUint and dom107's image/color carried, strconv's ParseUint and NumError ported by hand. And the cell: the console plays eight cues, each fading the rig -- eight RGBW pars, two moving heads with a colour wheel, four RGB battens -- from where the last left it to the colours its desk wrote as hex, in the space it names, a head snapping to the wheel slot nearest by CIEDE2000, a par splitting its colour into red, green, blue and their white; a fire's flicker by NormFloat64, a storm's lightning at ExpFloat64's intervals, a carnival's chase over a happy palette Sorted and Perm'd, an accent par a Zipf draw picks; a mistyped hex refused, errors.As finding strconv's NumError under the %w; each frame's universe handed to the DMX cog, which reads the fixtures' channels back and reports the frame's Fletcher-16. Ported as written but for what the language says otherwise (README): what Go allocates from arenas and pools, an rngSource's 4.9 KB zeroed in place; a value an interface holds its address (MakeColor's, defaultGlobalRand's, Sort's IntSlice, HexColor's Scan of a *string); a literal capturing what it reads a function reading package variables (SoftPaletteEx's check, sort.go's walkFrom, the tests' swaps); sort.go's maps tables, their keys in order; the top-level generator a lockedSource seeded with 1, as GODEBUG=randautoseed=0 makes Go's, and Seed seeding it, TestSeedNop left out with it; TestRegress's reflect a call by name, its golden []any a static table; split for the cog's registers, SoftPaletteExWithRand's sampling, reassignment and update, TestIssue11 and TestRegress; and scaled for the board's time and the Hub RAM, a conversion out of L*a*b* 4 ms there: the palettes' grid of samples, numTestSamples 3000 (the fewest thousands whose checks pass in Go), TestUniformFactorial's 300 draws (250 fails Go's own check), TestFastLinearRgb's 216 colours of 16 million, TestColorCount's 4 palettes, TestConstraint's 4 colours, every 128th colour of TestHSLuv's snapshot. Found on the way, a silent fault, on the host: math/rand's Shuffle, `for ; i > 1<<31-1-1; i-- {`, the loop it keeps for counts past 2^31, was entered for n = 0 and called Int63n(0), which panics, where Go goes on. The emitter wrote the constant as computed, `(2147483648U - 1 - 1)`, and C computes that in unsigned int: beside a signed operand a comparison, a division and a remainder were unsigned, `i > 1<<31-1-1` true for -1, `k / (1<<31 - 2)` 1 for -2147483646, a case and a loop's condition alike, an int's or an int32's, and under a unary minus or a complement an int64's too. constLevelWrapsInC (a4b9bd0's) models the C type a level is computed in from its values and folds the level where a value or a result falls outside that type; every value of `1<<31-1-1` fits an unsigned int, so the level stood as written, of another sign than Go's int. The board was right in every shape measured, its compiler folding the level wider than C allows; gcc computes as C says, and under -Wextra a comparison drew -Wsign-compare, a division or a remainder nothing. In every release checked (v0.50.0, v0.58.0, rc.4): build/probes/sweeps/uconst, 15 shapes by 8 positions by int, int32 and int64, 360 rows, 46 wrong and 88 refused by gcc under -Werror on master, none under the fix: a level C computes in unsigned int whose type is not unsigned and whose value an int holds is its value's literal (294d151); of the corpus one program's C changed, the earlier fold's own run case, `3000000000-2000000000` now `1000000000`. **A model of the type C computes a constant in is asked its sign as well as its range: every value of `1<<31-1-1` fits an unsigned int, and the level stood as written, unsigned beside Go's int.** The program prints Go's 138 lines on the host and 137 on the board (the last, Go's exit status, is the harness's), 42.3 s from the load (its twin at GOMAXPROCS=1 and three times under -race the same, no race), in 487,296 of the Hub RAM's 524,288 bytes. Of the 400, drawn from go-colorful (174), its tests (111), math/rand's tests (55), math/rand (22), sort (22) and the cell (16), outside the head, the arenas, the carried parts and strconv's, rngCooked, the ziggurats' tables, the golden outputs, colors_test.go's table of colours and the runner, 290 print Go's output on the host, 3 of them Go's and the host's TIMEOUT, and 13 panic as Go does with Go's message. The 96 both refuse are all at Go's line or the token beside it, in the same refusal: 26 a syntax error, 14 undefined, 46 an operator on a string, a float or nil, 5 a type mismatch, 1 a constant overflowing an int32, 3 a constant index past an array (the emitter's, in Go's words), 1 a type switch's case naming no type (m0258, `case -Color:`, in other words than Go's); m0045 and m0394 a line before Go's, the grammar refusing an expression statement at its `+` where Go reads the list on to the `}`. 1 DIFF is Go's output, slow: m0390, delinearize's 1.055 made 2.055, 108 s on the host where Go takes 11 and run.py cuts at 20, the same run past it. On the board, built by the round's compiler with its fix, 300 of the 300 loaded print Go's output, the 13 panics with Go's message among them, 297 at the first load: m0266's was lost to the loader's handshake, a checksum never received, Go's at its second; m0288 and m0386 ran past board.sh's 120 s, Go's in 4.5 and 6 minutes (m0386's `&&` runs TestFloat32's full count). m0390, run on the board past its time, printed Go's first 486 lines and in an hour nothing more: TestColorValidity's generators, retrying for a valid colour, take 11.07 of Go's 11.08 s, and the board takes 2000 times Go's time on this program (42 s to 0.02); cut to one pass of the test's 100, the twin and the mutant alike, it prints Go's 519 lines on the board in 7.4 minutes. 7 built to the original's binary, each read against the original's C and listing: 5 in two methods nothing calls (Color's DistanceRiemersma and DistanceHSLuv), 2 two statements swapped that do not read each other. No fuzzer part changed since dom98. **A failed round: the count is 0, against master on 68fcfe2 and the fix.**
**dom118, an APRS weather station on a hill, its own digipeater and igate, its observations keyed up in Bell 202 by a TNC on a cog and gated to APRS-IS** (2026-11-18, the first round against master on dom117's records, b0a89ec, the compiler as on 294d151): Go 1.27's fmt -- format.go whole, print.go's printer with its Printf, Sprint and Println families, errors.go's Errorf and wrapErrors -- with the rows of fmt_test.go's fmtTests and reorderTests whose arguments are of the kinds the printer takes, 549 of 843, made from Go's own table at GOARCH=386 and each kept where Go's Sprintf prints its out; and github.com/ebarkie/aprs v1.0.8 -- addresses, paths and frames in TNC2 and AX.25, position reports and their extensions, weather, frequencies, KISS and APRS-IS by TCP, HTTP and UDP -- with all eight of its test files, the examples among them; dom100's head, io, strconv's integers and quoting, utf8, unicode and sort, dom93's FormatFloat, dom108's AppendQuote, dom110's bufio Reader and time and dom111's strings, Atoi and NumError carried. And the cell: the station's sensors on a cog -- an anemometer's pulses, a vane's resistor ladder, a tipping bucket, a thermistor by Steinhart-Hart, a humidity sensor compensated for the temperature, a barometer brought to the altimeter setting by NOAA's formula, a pyranometer; each minute main writes the observation as aprs.Wx writes it and sends it over RF through a TNC on a cog, KISS over a TCP connection, and to APRS-IS by TCP, by HTTP, by UDP and once with a wrong passcode; the TNC frames in HDLC under CRC-16/X.25, bit-stuffed and NRZI-coded, keys up in Bell 202 AFSK at 9600 samples a second and demodulates the air by its correlators' energies; the air a cog of its own, ten transmissions of the stations around, one a retry, one spoilt by a burst of noise, and W4DIG-3, a digipeater hearing the station through its own demodulator; main digipeats WIDE1-1 and WIDE2-n with no duplicate of the last thirty seconds and gates what it hears with its q construct; the APRS-IS server a cog too, the passcode checked as aprsc checks it. Ported as written but for what the language says otherwise (README): an interface holds a pointer, so the printer is handed each value's address and its type switch asks *int where Go's asks int; no reflection, so a value of another kind prints by its methods or as '?'; the printer the frame's where Go takes one from a sync.Pool; no recover, so no catchPanic; doPrintf's width and precision a method of their own for the cog's registers; aprs's concatenation strcat's, time.Now the station's clock, net.Dial and the HTTP client the station's connections; and Go's regexp, dom100's port, left out for the Hub RAM, 115 KB of code for aprs's one pattern, which a backtracking matcher in leftmost-first order matches as Go's does. Found on the way, two false refusals, fixed, and one listed. `b = append(b, p.buf...)`, p a local struct whose buf views a local array, was refused, "cannot return local b, which holds a pointer into local back", and so was the same through `t := p.buf`, where a plain local slice's spread built: the spread was asked what its slice views, never whether its elements hold anything, and bytes hold nothing. sliceElemOrigin answers nothing for an element that carries neither a reference nor a string (dom73's rule, what a spread keeps is what its elements reach); the fix's first form asked carriesReference alone and let a []string of a Builder's views of a local array through, a dead frame's bytes printed, and holdsString is asked beside it (dom72's rule, a string a Builder hands out is a reference to every gate). build/probes/sweeps/spread-holder, 13 shapes: 0 built before, 9 after, the 4 left refused rightly (a pointer to a local, a Builder's views, two of them) or conservatively (a string field) (d7c0627). And a type switch's `case error:` or `case any:`, which the checker takes, was refused by the emitter with no position, "a type switch case names a pointer type, an interface type, or nil": caseIfaceC looked the name up among the package's types and found nothing. It answers the universe's two interfaces where the package declares no such name (AN ALIAS OF A TYPE WRITTEN OUT IS THAT TYPE's rule, a name in a type position a row of every declaration that resolves to no package); build/probes/sweeps/typeswitch-universe 2 of 11 before, 11 after (5faaf4c). Listed: a method storing a string field of its receiver into a package array is refused on a receiver holding a composite literal's address in another field, "emit: cannot call String on r", with no position (dom108's listed class): dom75's per-variable holder mark, which the per-field-marks branch lifts (found/f3-field-holder; the station's frequency a package variable). The formatter: one difference, layout only, in fmt's generated rows: after a row of 64 digits gofmt starts the trailing comments' column anew and ogo fmt keeps one column -- dom116's listed shape 3 the other way round (found/fmt-ratio). The program prints Go's 100 lines on the host and on the board (Go's exit status the 101st, the harness's), 7.21 s from the load (its twin at GOMAXPROCS=1 and three times under -race the same, no race), in 455,872 of the Hub RAM's 524,288 bytes. Of the 400, drawn from the cell (179), fmt (90), aprs (67), its tests (40), fmt's tests outside the rows (12), main (7) and the runner (5) -- outside the head, the arenas, the carried parts and fmt's table of rows -- 300 print Go's output on the host and 17 panic as Go does with Go's message. The 72 both refuse are all at Go's line, in the same refusal: 25 a syntax error, 22 undefined, 13 an order or a remainder on nil, an interface, a channel, a pointer or a float, 4 a type mismatch, 1 a constant overflowing a uint32, 1 an assignment to what is not addressable, and 6 a type switch's case of a sign on a type, `case -uint16:`, in other words than Go's, as dom117's m0258 was. 11 DIFF, all by design and each in DIFFERENCES.md: 8 deadlocks Go reports, a write swapped past a reader's, a tick or a query left out, a reader stopping a line early, a printer's buffer begun a byte in, each built -DOGO_UNBUFFERED printing Go's lines to the deadlock and waiting; 2 appends past their capacity, aprsGrowPath's room computed wrong, the host's panic where Go grows; 1 NaN converted to an int32 (m0346, `math.Cos(1200/a)` at a = 0), -2147483648 on Go's 386 and 0 here, the demodulator's first reference otherwise, the mutant Go's with that one value pinned. On the board, built by master's compiler, 315 of the 315 loaded print Go's output, each at its first load, the 17 panics with Go's message among them (m0127 and m0315, which Go ran out of time on, endless loops, not loaded); the 11 DIFF, loaded too, print what the host prints, byte for byte, the deadlocks Go's lines up to its fatal error. 15 built to the original's binary, each read: 10 swap two lines whose order nothing reads (constants of a group, keyed fields of a literal, stores to two fields, a local's or a named result's store beside a call that does not read it), 5 change a function the program never calls, which the backend drops (fmtFormatString, fmtPrintf, fmtAppendf, fmtFprintln, fmtAppendln). No fuzzer part changed since dom98. **A clean round: the count is 1, against master on 294d151 and the fixes.**
**dom119, a Holter monitor's recorder, a three-lead ambulatory ECG: a front end on a cog digitizing a heart, main's QRS detector, the recording coded by huff0 and fse into a NOR flash on a cog and read back by the clinic** (2026-11-20, the first round against master on dom118's records, 12ef66c): github.com/klauspost/compress v1.19.1's fse and huff0 -- fse's normalized counts, its tables and its streams of states, huff0's Huffman tables limited in length and their reuse, Compress1X and Compress4X, the 1X and 4X decoders gc builds where no assembly is -- and internal/le, with fse_test.go and huff0's build_table_test.go, compress_test.go and decompress_test.go over klauspost's testdata; github.com/x448/float16 v0.8.4 with float16_test.go; dom118's head, arenas, pools, io, bits, quoting, strconv, utf8 and Go 1.27's fmt, dom93's FormatFloat, dom95's SHA-512 (TestAllToFloat32's hash) and dom117's math/rand (huff0's tests) carried. And the cell: an analog front end on a cog modelled on an ADS1298, three leads of 24 bits at 250 samples a second, framed with its status word over a buffered channel; the heart it digitizes a sum of ECGSYN's waves, McSharry's P, Q, R, S and T, the P and T moved by Bazett's square root of RR, its rhythm a script of sinus rhythm with a respiratory arrhythmia, a premature ventricular beat and its compensatory pause, a sinus pause, a run of supraventricular tachycardia and a second PVC, the baseline wandering with the breath, the mains' 50 Hz, the amplifier's noise, and V2's electrode off for 1.5 s; main finds the beats in lead II by Pan and Tompkins' detector, classifies a PVC by its width and prematurity, keeps the RR statistics (SDNN, RMSSD) and the events, and every two seconds records a block, each lead's residuals of a second-order predictor zigzagged and coded by huff0's Compress4X under ReusePolicyPrefer, the escaped values by fse, the summary five float16s; the blocks go to a NOR flash on a cog of its own, pages programmed after a write enable, sectors erased, a busy bit polled; and the clinic's reader reads the flash back, decodes every block, checks every sample against the recording's FNV-1a hash and finds the beats again. Ported as written but for what the language says otherwise (README): no heap, so what fse and huff0 make comes from arenas of their tables' kinds, a nil Scratch from a pool, an append past a slice's capacity grown in the bytes arena as Go grows it on the heap, huff0's sync.Pool of decoder buffers the Scratch's one; Compress's compressor a method expression where Go's is a method value of a pointer variable; compress4Xp's four goroutines of a capturing literal, and fse's deferred validateNorm, left out; errors.New in a function a pool's error; fmt.Errorf's operands package variables; x448's ErrInvalidNaNValue, a constant of a string type with methods, handed back as the address of a package variable holding it. Split for the cog's registers: huff0's decompress4X8bit and decompress4X8bitExactly and decompress1X8Bit's eight cases, the bit readers' methods inlined into them, found by stubbing (regstub.py; nothing alone exceeded). Cut for the Hub RAM, the first build 786 KB: the tests' files to 2 KB, fse's crash6 and something (a table of 32768 entries, 128 KB) and three of huff0's tests left out, the recording 10 s. Found on the way, a silent fault and a loud one, both fixed, and one listed; and by the mutants, a loud one, fixed. A function's var group whose later spec reads an earlier one through a value the emitter binds ahead of the statement, fse's normalizeCount2, `var ( vStepLog = 62 - uint64(tableLog); mid = uint64((1 << (vStepLog - 1)) - 1) )`: every spec of the group shared the statement's one prologue, so the bound value, the shift's 1 at the conversion's width, read vStepLog before the group declared it -- undeclared, the host's C refused it, and under a package variable of the name, or an outer block's local, the program built and computed from that one, 75 where Go's is 576460752303423547, on the host and on the board (found/f2-vargroup-hoist). Any value the emitter binds for its order or its width reached it: a shift through a conversion, an element of a call's array result, a field of a call's struct result, an element of a literal, an element of a call in parentheses. emitVarDecl gives each spec of a group of several its own prologue (emitOwnPrologue), each spec's bound values written before its own declaration and after the one before (faad282). In every release checked (v0.50.0, rc.4). build/probes/sweeps/vargroup-hoist, 8 shapes of the later value by 5 places (under a package variable of the name, an outer block's local, none, a loop's body, a case clause), 40 rows: 20 wrong and 5 refused by gcc on master, 40 Go's under the fix; of the run cases' and 400 seeds' C only the new run case's changed, and of the domain programs' only dom97's, netip's TestIPProperties group of 22 specs, each mustIP call now just ahead of its own declaration and in the same order, none reading another; dom97 built so prints Go's 123 lines on the board. **A statement that declares as it goes is given a prologue per declaration: a var group's later spec reads what the earlier ones declare, and a value bound ahead of the group read the name before it was there.** And a constant of a defined type with methods went into an interface, x448's `return SNAN, ErrInvalidNaNValue`: checkImplements asked whether a name is a pointer of the variable it found, and found none, so a return and an argument wrote the constant where the interface's two words go, which gcc and the target's compiler refused, and a declaration and a literal's field were the emitter's to refuse, with no position (found/f3-const-iface-return). A constant is asked as a variable is, "cannot use ErrX (constant of type E) as error value in return statement: an interface holds a pointer here", in a return, an argument, a declaration, an assignment and a literal's field (testdata/iface_const_value.ogo; 82589ce). In every release checked (v0.50.0, rc.4). **A check that finds a name's declaration asks each kind it may find: the interface's question was asked of a variable, and a constant of a defined type went in unasked.** `e == ErrX` of such a constant stays refused as a scalar against an interface, "mismatched types error and string", by the comparison rule's design, in other words than the rest. Listed: `err = br.close()` of `br := &br[i]`, a pointer to a local array's element, refused, "cannot return local err, which holds a pointer into local br", whatever close returns, nil alone included (dom83's listed class, a method's result through a pointer to a local taken for the local's; found/f1-method-ptr-local; `(*br).close()` builds). The program prints Go's 761 lines on the host and on the board (Go's exit status the 762nd, the harness's), 22.04 s from the load built with the three fixes, 8.2 s of it float16's TestAllToFloat32 (its twin at GOMAXPROCS=1 and three times under -race the same, no race), in 507,828 of the Hub RAM's 524,288 bytes, 5,712 to spare past what main's stack needs until its recursion is checked; scripts/fmtcmp.sh, no difference from gofmt. Of the 400, drawn from huff0 (142), fse (99), the cell (70), huff0's tests (29), float16's tests (29), float16 (10), fse's tests (7), the runner (7), le (5) and main (2) -- outside the head, the arenas, the carried parts, float16's table of inputs and the tests' data -- 251 print Go's output on the host and 78 panic as Go does with Go's message. The 62 both refuse are all at Go's line, in the same refusal: 29 a syntax error, 15 undefined, 9 an order on nil, an interface or a pointer, 5 a type mismatch, 2 a constant overflowing, 2 a duplicate case. The 9 others are each an append past its capacity, by design (DIFFERENCES.md), the host's panic where Go grows the slice, each backtraced: 6 fmt's buffer, where the twin grows it and panics in keepString on its next line, "out of memory: strBytes", after the same text; 3 the cell's buffers, where Go grows them and goes on. On the board, built by the branch's compiler before its third fix (master, F2 and F3), 327 of the 329 print Go's output, 76 of the 78 panics with Go's message among them, and the 9 appends past a capacity print the host's, each to its panic, "append: out of capacity". m0069 and m0260, two mutations of fse's coder and its bit reader (writeCount's `count >= threshold` to `==`, `b.bitsRead < 32` to `< 31`), print Go's lines up to block 0's decoding error and stop there, "goroutine stack overflow" on main's cog, where Go and the host print it, two lines more and Go's own panic, the bytes arena run out. fmt's handleMethods asks its operand for a Formatter, which nothing of dom119 implements, so the C has no table of one; the stack bound took a call through a table type no table is of for unknown (CallScan.Targets), the function for one calling every function whose address is taken, and handleMethods' check, on a recursion through the Stringers and the errors, was given the deepest test's 9,243 bytes for its own 80: an error printed 6.8 KB into main's 16,604 stopped the program with room to spare. dom89's listed gap, the same answer closing cycles no run makes, was the margin's too: a LOUD fault, the bound too large and never too small, the same since the bound read interface calls (v0.58.0 and rc.4 alike). Fixed in the round, on the user's call (a46a566): an interface holds a table of its own type, one for each type put into it, and a value viewed as another takes the other's, so where the C has no table of the type a value of it is nil and its call reaches nothing; handleMethods' margin is 2,799 bytes, and m0069 and m0260 print Go's lines and its panic on the board. **A gap listed for one consequence is asked what else reads its answer: an interface no type implements was listed for the cycles it closed, and a stack check's margin read the same unknown and stopped a program with room to spare.** Of the 1,598 programs whose C the round dumped -- the run cases, 400 seeds, the domain programs, the examples -- 197 have such a call, most of them errors.Is and As and their walk, through an iser, an aser and a multiWrapper nothing implements; built by both compilers (the run cases make board's), 5 of the other 194 build otherwise: dom76, two checks' margins 968 and 616 bytes smaller; dom118 and dom119, recursions through the Stringers and the errors that only a call taken to reach everything closed, unseen before and checked now, 22 checks where there were 12 and 11 where there were 8; and m0069 and m0260; each prints Go's output on the board. Nine seeds outgrow a cog's registers by either compiler, and p2-11's and obeam's 13 binaries are byte for byte what master builds. 16 built to the original's binary, each read: 7 swap two lines that say the same either way (two constants of a group, four; two of a function, two; two keyed fields, one), 4 are in a comment, 3 under klauspost's own `if false && br.bitsRead >= 32` in huff0's Decompress1X, 2 in a function nothing calls (huff0's validateTable, "used for debugging", and the carried binaryBEPutUint32). No fuzzer part changed since dom98. **A failed round: the count is 0, against master on 12ef66c and its three fixes.**
**dom120, a CubeSat's housekeeping downlink and its telecommands: a housekeeping board on a cog, the on-board computer keeping its channels in Gorilla series, the passes' dumps framed under BLAKE2s MACs and sent as Reed-Solomon shares over a link cog that spoils and loses them, the ground station correcting them by Berlekamp-Welch and commanding the computer back** (2026-11-21, the first round against master on dom119's records, 417c0b0; started at 10:05, not after midnight as asked: no wake-up had been set): github.com/vivint/infectious's Reed-Solomon code over GF(2^8) -- the tables and their init, the inverted Vandermonde matrix and the encoding matrix, Encode, EncodeSingle and Rebuild, the polynomials, the matrices' standardization and parity, the syndromes and Berlekamp-Welch's correction -- with fec_test.go, berlekamp_welch_test.go, gf_alg_test.go and its README's Example, which go test never runs (it takes a *testing.T); github.com/dgryski/go-tsz, the paper's delta-of-delta timestamps and XORed floats in a stream of bits, with tsz_test.go, bstream_test.go and testdata's two hours; golang.org/x/crypto v0.57.0's blake2s, BLAKE2s-256 and -128 and BLAKE2Xs, with blake2s_test.go's vectors; dom119's head, arenas, pools, io, strconv and Go 1.27's fmt, dom117's math/rand, dom118's sort, dom95's hash helpers, dom105's hex and dom104's bytes.Repeat carried. And the cell: four channels of a 1U CubeSat's housekeeping board on a cog -- the battery charging in the sun and run down in eclipse, the solar array's current, the computer's temperature, the gyro detumbled from a spin -- each at its own period, a sample now and then a second late, the gyro's sensor reset for five minutes; the computer pushing each into a series; at each pass the series finished into a dump, framed in 144 bytes under a BLAKE2s-128 MAC of the pass's session key, which BLAKE2Xs derives from the mission key, each frame encoded into 16 shares of 16 bytes any 10 of which rebuild it; a link cog spoiling bytes, losing shares and, once, the same two bytes of six shares, past what a column of 16 corrects; the ground correcting each frame, checking its MAC, asking for the frame it could not rebuild by telecommand; telecommands under a BLAKE2s-128 MAC of the uplink key and a counter, one the link spoils, one replayed and one forged refused, the ground sending again until the computer takes it; a reboot commanded across which the computer keeps its series by MarshalBinary and UnmarshalBinary; and every point read back checked against what the board sampled. Ported as written but for what the language says otherwise (README): what the three make the arenas' and the pools' (an XOF's pool a ring, the tests' byte-by-byte Read cloning it a byte at a time), Correct's arenas rewound past each byte's Berlekamp-Welch once its answer is copied, as Go's collector takes it back; Decode's function literal capturing dst and piece_len, and the tests' store and record, functions over package variables; sort.Sort, binary.Write and binary.Read handed addresses, an interface holding a pointer, binary.Write and binary.Read, reflection in Go, written over the kinds tsz hands them; sync.Mutex a flag, a Series pushed and read on one cog; blake2s's crypto.RegisterHash and infectious's amd64 CPU flags left out; the tests' math/rand of a fixed seed where Go's is the clock's; infectious's blocks 256 and 64 bytes where Go's are a megabyte and 4096, its 500 corruptions 10, blake2s's hashes2X 15 vectors of its 256, go-tsz's three concurrent round trips left out (a goroutine iterating a series in the arenas main grows it in). Found on the way, a loud fault and a false refusal, both fixed, one listed, and two that are not faults. A package variable given an empty literal of an array of rank 2 or more, or of structs leading with an aggregate, infectious's `gf_mul_table = [256][256]byte{}`, was written `static uint8_t gf_mul_table[256][256] = {0};`, C's universal zero, which gcc takes, so the host matched, and the target's compiler, reading a static's initializer by another rule, refused, "Internal compiler error, expected initializer list", once a row past the first (found/f1-empty-array-lit-static; [2][3][4]byte{}, a defined array type's m{}, [2]q{} of a struct leading with an array, a var list's alike; the declaration without a value, a literal with values, a local, a struct holding the array, a 1-D array of scalars, headers or structs leading with one built). Such a variable is written with no initializer now, as one declared without a value is (emitArrayLitVarNamed; 92d525c). In every release checked (v0.50.0, rc.4). **A zero a static has from the start is written as nothing: "{0}" stood for an empty literal at file scope as in a function, and the target's compiler reads a static's braces row by row.** And blake2s's rounds, `s := &(precomputed[k])`, were refused with no position, "cannot infer a type for the declaration of "s"": inferCType's & read an array operand off a name or a chain, and neither through the parentheses (found/n3-addr-paren-array). build/probes/sweeps/addr-paren, 17 operands by 7 positions, 108 rows: the 10 refused the := and var declarations of the five array operands -- a package array, an element of a package's or a local's array of arrays, the parenthesised head `&(pa)[k]`, a struct's array field -- but a slice's element; typed, assigned, handed, returned and in a literal's field they built, and so did every struct and number in parentheses; no row silent. The & case reads its operand through them now, and a parenthesised head through unparenKids (32ef165); 108 of 108 Go's. rc.4 refused it too. **A lookup that types an operand reads it through its parentheses: `&(precomputed[k])` was a name and a chain to no lookup, and a declaration had nothing else to go on.** Listed: go-tsz's MarshalBinary, `em := &errMarshal{w: buf}; ...; return nil, em.err`, refused, "cannot return em.err, which holds a pointer into a temporary of this function", whatever was stored there, nil included, and through a pointer to a local the same, "a pointer into local emv" -- dom94's listed field read through a pointer to a composite literal; the field of the value itself builds, and so does the star written out, `(*em).err`, two answers to one question (found/n2-field-through-ptr; the port's workaround). Not faults: infectious's invertMatrix, `make([]int, k)`, refused by the emitter with no position, "make needs a constant capacity", dom101's held fallback (found/n1-make-var-nopos); and gofmt gathers a `// +build` comment from anywhere in a file to its head under a `//go:build` line it writes (go/printer's fixGoBuildLines), which a file here, its twin without a package clause, may not carry -- the checker refuses //go:build anywhere, dom111's -- so `ogo fmt` leaves it standing, infectious's `// +build !amd64` the port's one, left out (N4). The program prints Go's 76 lines on the host and on the board, 18.62 s from the load, in 462,584 of the Hub RAM's 524,288 bytes, 53,188 to spare past main's stack need; its twin the same at GOMAXPROCS=1 and three times under -race, no race; scripts/fmtcmp.sh, no difference. Of the 400 mutants, drawn from infectious, go-tsz, blake2s, the port's binary and Mutex, the cell, the tests and the runner, outside the carried parts, the arenas, infectious's tables and the tests' data, 273 print Go's output on the host and 38 panic as Go does with Go's message. The 73 both refuse are all at Go's line, each for Go's reason: 21 a syntax error, 20 undefined, 19 an order on nil, an interface or a bool, 13 others. The 16 others are by design, each printing Go's output up to where it stops: 13 an append past its capacity (DIFFERENCES.md), backtraced on the host, 11 fmt's buffer writing a failing test's message (two of them PANICMSG, the twin's keepString out of strBytes a line on), 2 blake2s's MarshalBinary with marshaledSize made smaller; 3 a deadlock Go reports and OctoGo waits out, a telecommand spoiled or the sample loop's end missed, their 48, 48 and 56 lines Go's, built unbuffered. On the board, built by master's compiler (four drivers in jit/js's slot, 4186 s), all 311 Go ends print Go's output, the 38 panics with Go's message among them; seven -- a syndrome spoiled in Correct, standardize, parity or NewFEC's Vandermonde matrix, so Berlekamp-Welch runs at every byte -- stopped short of board.sh's 120 s and print Go's lines when given 600, about 3.5 minutes each to the original's 18.6 s, three times the original's time on the host and eleven on the board. The 16 that differ by design, built by hand and loaded too, print the host's output on the board, the 13 appends to their panic, "append: out of capacity", the 3 deadlocks their 48, 48 and 56 lines, and wait. 12 built to the original's binary, each read: 4 in blake2s's checkSum, which only Sum256 calls and nothing calls Sum256, 2 under infectious's `if debug` of a constant false, 6 two lines that say the same either way. The gates: the run cases' and 400 seeds' C unchanged but the two new run cases, the domain programs' unchanged, p2-11's and obeam's 13 binaries byte for byte master's, the suite and make board (1133 cases) green. No fuzzer part changed since dom98. **A clean round: the count is 1, against master on 417c0b0 and its two fixes.**
**dom121, a PRP redundancy box on a substation's process bus: two protection relays and a merging unit sending each frame on two LANs, the LANs a cog that loses, delays and duplicates frames, the box discarding duplicates by a BitSet window per source, its node table a Bloom filter, its deliveries held to the LANs' by xxhash** (2026-11-22, the first round against master on dom120's records, 29bd8be, started at 00:07 by a one-shot cron, as asked): github.com/bits-and-blooms/bitset v1.30.0 -- the words and their growth, Set, Clear, Flip and their ranges, the shifts, InsertAt and DeleteAt, NextSet, NextSetMany, PreviousSet and the clears, the counts and popcounts, Rank and Select, the set operations and their in-place forms, Shrink and Compact, the binary marshalling, WriteTo and ReadFrom -- with bitset_test.go, popcnt_test.go and example_test.go; github.com/bits-and-blooms/bloom/v3 v3.7.2 and its murmur, with bloom_test.go and murmur_test.go; github.com/cespare/xxhash/v2 v2.3.0's pure Go with xxhash_test.go; github.com/twmb/murmur3 v1.1.8's pure Go, bloom's tests' reference, with murmur_test.go's TestRef, TestUnaligned and TestIncremental; dom120's head, arenas, pools, io, strconv and Go 1.27's fmt and dom117's math/rand and ParseUint carried, encoding/binary's orders, math/bits and hash written for the port. And the cell: IEC 62439-3's Parallel Redundancy Protocol, each IED's frames sent on LAN A and on LAN B under the redundancy control trailer, LAN A losing the merging unit's frames 40 to 55, LAN B one frame in seventeen and three frames late, both the second relay's frame 64, a babbling switch on B repeating three of the first relay's, the second relay's sequence numbers wrapping past 65535; the box's drop window of 64 numbers per source sliding by ShiftRight, a number slid out unseen lost by both LANs; supervision frames entering the node table. Ported as written but for what the language says otherwise (README), and cut for the Hub RAM (Extract and Deposit with their 128 KB pext and pdep tables, bloom's estimates of 10000 and 100000 entries), the cog's registers (TestNextSetMany's table a package variable's, murmur3's TestRef in three) and the board's time (TestSetRange's sub-ranges of a 72-bit set, TestHashRandom one trial a length). Found on the way, two false refusals, both fixed. twmb/murmur3 defines `type digest64 digest128` over a digest128 embedding a digest, and digest64 was refused as lacking digest's methods, "digest64 does not implement Hash (missing method BlockSize)": embeddedFields and selectorDepth read a struct written out and nothing a definition stands for (found/n5-defined-promoted; build/probes/sweeps/defined-promoted, 48 rows, 32 refused; definedStruct; af9b8d5). **A struct's questions are asked of a type defined over it: `type D T` embeds what T embeds, and what its embedded fields promote was asked of nothing.** And the port's workaround, `return (*digest128)(d).Write(p)`, a method of several results called on a conversion to a pointer type, was refused with no position, "a return supplying every result needs a call whose results are exactly int, error", and as an argument list by the checker, the call counted one value (found/n6-ptrconv-multi; sweeps/conv-multi, 28 rows, 18 refused; ptrConvMethodHead, exprCallResults; eca89bb). Then two silent faults, one found writing the test of N6's neighbours and one by make board on the fixes. `twoInts((*T)(p).Two())`, an error result for an int parameter, built on the fix branch, and so did `twoInts(g())` of a plain `func g() (int, error)` on master, to C the C compiler refused: each place a call's several results go asked its own questions of Kinds and of defined types. build/probes/sweeps/fwd-types, 55 pairs of a result's type and a place's by 7 places, 385 rows: master accepted 113 that Go refuses, 72 of them to a binary -- []byte results for []int parameters, *int results into *uint variables, `return send()` of a `chan<- int` for a `chan int`, [3]int for [2]int, an interface for a pointer, and a typed var declaration from a call asked nothing at all, `var a, b int8 = readings()` of uint8 results declaring uint8s, "200 100" on the host and on the board (found/f1-forwarded-result-types); across a package boundary 5 of the 6 Go refuses. resultAssignable asks Go's assignability by typeNodeIdentity wherever a call's results are forwarded whole (5454ba6); none accepted after, and the 23 Go-accepted rows refused are 14 by design (a value into an interface) and 9 older false refusals of the emitter's, listed. **A question asked of a value where it goes is asked of each result a call forwards whole: a Kind was asked, and []byte went for []int, and a typed var declaration from a call was asked nothing at all.** The first suite run failed three spec files, each refused at its line in the new check's words where it expected the older checks', which say what the type is ("an array of type U", "int does not implement error"): **A check added beside older ones asks after them: asked first, its plain words took the place of theirs.** And make board printed N5's run case's `println(e.Size(), e.BlockSize(), (*digest128)(&d).Sum())` "3 19 107, 0": a method's result called on a conversion to a pointer type was typed by nothing, ptrConvCType answering nothing past a call, and println, print and printf's %v write a value no walk types by %d -- a uint64 past 32 bits truncated on the host and the line misread on the board, "1 -1589934543, 1 2" for Go's "1 7000000049 2", a string, a float64, a float32, an int64 and a bool alike, through `(*A)(h.p)` as through `(*A)(&b)`, and `x := (*A)(&b).Big()` refused with no position (found/f2-ptrconv-method-type; sweeps/ptrconv-type, 264 rows, 36 wrong and 54 refused on master; 54e324b). **A head a walk types is asked what a call on it returns: a conversion to a pointer type typed its fields and not its methods' results, and println wrote a uint64 by %d.** **A run case's values fill its type's width: 107 printed by %d read right on the host and wrong on the board, and 7000000049 would have failed both.** In every release checked (v0.50.0, rc.4), all four. Listed: a return forwarding a call whose results Go assigns but whose C types differ, and a typed var declaration of an aggregate from a call, the emitter's, with no position; N7, a field of a range copy stored from a call, dom75's class; dom101's make of a variable length and dom100's make in a literal. Not faults: gofmt's move of the ports' three `// +build` comments to a `//go:build` header, which ogo refuses anywhere (dom120's N4). The program prints Go's 398 lines on the host and on the board, 20.82 s from the load, in 496,452 of the Hub RAM's 524,288 bytes, 21,044 to spare past main's stack need; its twin the same at GOMAXPROCS=1, and under -race the amd64 run's, no race; scripts/fmtcmp.sh, no difference but the `// +build` lines. Of the 400 mutants, drawn from the four packages, the port's binary, the cell, the tests and the runner, 288 print Go's output on the host and 17 panic as Go does with Go's message; the 92 both refuse are all at Go's line, each for Go's reason: 34 an operator on a string constant, 28 a syntax error, 19 undefined, 11 others; the 3 others are by design, a subtest panicking whose PASS line Go's deferred done() prints on the way out, a panic here running no deferred call, each Go's output to the line before. On the board, built by master's compiler (four drivers in jit/js's slot, 5990 s), all 305 Go ends print Go's output, the 17 panics with Go's message; the 3 by design print the host's. 25 built to the original's binary, each read, and three of them were in tests the runner never ran: testlist.py's pattern took one space before a test's brace, and gofmt aligns bloom's one-line TestEstimated1000_* with more, so 128 of 131 ran, in the twin as in the program; a copy with all 131 is Go's on the host and the board. **A runner's list is counted against the tests it is listed from: a pattern blind to gofmt's alignment of one-line functions left three unrun, in the twin as in the program.** The gates of the four fixes, run twice, the second on the final branch: the run cases' and 400 seeds' C unchanged but the three new run cases, the domain programs' unchanged, p2-11's and obeam's 13 binaries byte for byte master's, the suite and make board (1136 cases) green. No fuzzer part changed since dom98. **A failed round: the count is 0, against master on 29bd8be; the next counts against master on its four fixes (54e324b).**
**dom122, an industrial controller's operator logins and credential vault: accounts the old firmware left as bcrypt hashes migrated to argon2id at a good login, its lanes on cogs, a lockout, a password policy and BLAKE2b session tokens, a configuration sealed by XSalsa20 under a key scrypt derives, an operator panel and a maintenance link on cogs** (2026-11-23, the first round against master on dom121's records, b9bc08a, started at 00:07 by a one-shot cron, as asked): golang.org/x/crypto v0.57.0's blowfish -- the key schedule, ExpandKey and its salted kin, the S-boxes of pi's digits -- with blowfish_test.go; bcrypt over it, its own base64 alphabet, the cost and the hash's parse, with bcrypt_test.go; salsa20/salsa's Core208, HSalsa20 and the generic stream, and salsa20 over it, XSalsa20 by a 24-byte nonce, with their tests; scrypt, its blockMix and smix, with scrypt_test.go; blake2b, its hashes, MACs and BLAKE2Xb, with blake2b_test.go; argon2, its blake2b and the generic blamka, argon2i, argon2d and argon2id, with argon2_test.go and the RFC's KAT of four lanes; Go 1.27's crypto/internal/fips140/pbkdf2 and crypto/pbkdf2 by hand -- Go's Key is generic over its hash, `Key[Hash hash.Hash](h func() Hash, ...)`, and h is a func() Hash of the interface here -- under x/crypto's pbkdf2 and its test; dom121's head, arenas, io, strconv and Go 1.27's fmt, dom95's SHA-1, SHA-256, HMAC and subtle, dom110's base64 and dom101's hex carried, Go 1.27's ParseInt and Atoi written as Go has them. And the cell: four accounts as bcrypt hashes of cost 4; a good login migrating one to argon2id of 32 KiB and two lanes, each lane's segment on a cog as Go's goroutine, the WaitGroup a channel; three failures locking an account for 30 ticks; a password change held to a policy; a session token, a BLAKE2b-256 MAC of the user and a counter under a key made at boot; the configuration sealed by XSalsa20 under a key scrypt derives and HMAC-SHA256, opened by the service account, a byte the storage spoils caught by the MAC; the operator panel and the remote maintenance link on cogs, the link a dictionary on admin, its true password the fourth word, refused at the lockout the first three made, each request answered in a fixed order whatever the cogs' timing. Ported as written but for what the language says otherwise (README): the arenas and pools made from one list, markAll and releaseAll over all of them (tools/tables.py); the errors of value types interned in their pools -- an interface holds a pointer, and bcrypt's tests compare `err != InvalidCostError(32)` -- **An error of a comparable value type is interned in its pool: an interface holds a pointer here, and == of two such errors compares as Go's only where each value has one address.**; argon2's processSegment, a literal over processBlocks' locals, a function of package variables; crypto/rand's Reader the head's deterministic one. Cut for the Hub RAM (scrypt's vectors past 200 KB, argon2's of 256 KiB and more, blake2b's to the lengths around the blocks, salsa20's set 6 made 4 KB at a time) and the board's time (269 s first, 49 s after: bcrypt's hashes of cost 10 but one, pbkdf2's 4096 iterations, TestMarshal's lengths). port.py named Go's helper testArgon2d argon2TestArgon2d, which the runner's pattern took for a test of its own, twice run where Go runs it once inside TestArgon2: **A runner's list is read off the Go file's own Test functions: port.py names a helper testArgon2d argon2TestArgon2d, which a pattern takes for a test.** Found on the way, a false refusal and a refusal by accident, both listed, and a formatter shape, fixed. A string conversion handed to a callee that keeps nothing, bcrypt's `strconv.Atoi(string(sbytes[0:2]))`, x/crypto pbkdf2's `string(password)`, the tests' `[]byte(v.salt)` into a call, is refused as an allocation where gc's escape analysis says "string(b[0:2]) does not escape", a copy in the caller's frame of 32 bytes at most, past which gc allocates; a view would differ from Go where the callee reaches the bytes another way, and a copy has no storage of a size known before the run, so N1 is listed (found/n1-string-conv-arg; the port's bytesString and stringBytes). And port.py renamed blowfish's Cipher's fields after the tables of their names, so `c.p[i] ^= d` named no field, which the checker asked nothing of -- fieldSelector answers a selection alone -- and the emitter refused, "c has no field p": build/probes/sweeps/undef-field, 4 heads by 20 places, 160 rows, every undefined row refused and none built, the checker 4 of them, the emitter 52 at Go's line and 28 with no position or in other words, "ranging an integer yields only the index" among them (L1, listed). **A check asked of a selection alone is asked of the chain it heads: `c.p[0]` was no field selection to the checker, and the emitter refused it by accident, a third of the rows with no position.** And fmtcmp: an empty composite literal whose braces stand on two lines, the runner's empty table of examples, kept its line break where go/printer writes `{}` (FMT1, formatSep; 64e8508; TestFormatEmptyLiteralLines, failing without it; of the 64 domain programs dom122's one line changes). **A list go/printer prints through exprList is written as exprList writes an empty one: no line break for no element, `[]int{}`.** The trailing comments' column of a cut table and a block comment after a comma are of listed classes. The program prints Go's 69 lines on the host and on the board, 56.65 s from the load, in 477,564 of the Hub RAM's 524,288 bytes, 38,064 to spare; three go statements share seven slots of 1344 longs; its twin the same at GOMAXPROCS=1 and three times under -race, no race. Of the 400 mutants, drawn from the ported packages, the cell, the tests and the runner, 316 print Go's output on the host and 33 panic as Go does with Go's message; the 48 both refuse are all refused for Go's reasons, 47 at Go's first line and m0329 at Go's third, the checker's error before the emitter's; 2 are races of the mutant's own (argon2's indexAlpha made to reference a block another lane writes in the same slice, two races each under Go's detector, the original none); and one Go refuses was built. m0345, scrypt's parameter check, `N > scryptMaxInt*128/r` in an if's condition, a typed constant past int: checkConstFits asks each step of a constant's fold where a value has a type to fit, an assignment, an argument, a return, and an if's and a for's condition, a switch's tag, a case and an index asked nothing (found/f1-const-overflow-cond: built for the board, `tooBig(1000, 1)` printed "true", the constant wrapped to -128; the host's gcc refused the C under -Werror=overflow). build/probes/sweeps/const-overflow-pos, five types at their maximum by three shapes by 15 places and a control each, 450 rows: 75 that Go refuses built, at the five places for every type and shape; checkFoldSteps asks there now (46c03e4), all 450 Go's, the 75 at Go's line in Go's words, testdata/const_overflow_positions.ogo pinning each place. In every release checked (v0.50.0, rc.4). **A step a constant's fold is asked at is asked wherever the expression stands: a condition, a switch's tag, a case and an index have no type to fit, and a typed constant past its type went to the C there.** On the board, built by master's compiler (four drivers in jit/js's slot, 5063 s), all 349 Go ends print Go's output, the 33 panics with Go's message; the 2 races print the host's lines but for the KAT's four-lane keys. 3 built to the original's binary, each read: two a keyed literal's fields swapped, one a /* */ comment. The gates of the two fixes: the corpus's (1536 programs) and the domain programs' C unchanged, none newly refused, the suite green, p2-11's and obeam's 13 binaries identical, fmtcmp changed in dom122's one line. No fuzzer part changed since dom98. **A failed round: the count is 0, against master on b9bc08a; the next counts against master on its two fixes (64e8508).**
**dom123, a process plant's alarm management: two field controllers on cogs, the boiler's and the turbine hall's, raising and clearing alarms past their limits and deadbands; each tag known by a name-based UUID and each event journaled under a time-ordered one; rules of glob patterns over the tags' names for the priority, the console, a shelving and a startup's suppression; the critical alarms paged to a pager on a cog; an operator acknowledging by typed UUIDs** (2026-11-24, the first round against master on dom122's records, 065bcf0, started at 00:07 by a one-shot cron, as asked): github.com/gobwas/glob v0.2.3 -- util/runes, util/strings, syntax/lexer, the parser of syntax/ast, match's eighteen matchers and its segments pool, compiler and glob -- with every test, and github.com/google/uuid v1.6.0 -- Parse and its kin, the v1, v3, v4, v5, v6 and v7 UUIDs, DCE, the node and the clock sequence -- with uuid_test.go; Go 1.27's time.go cut by script to what uuid asks of it (Time's wall and ext words, Unix, UnixNano, Add, Equal, Date over dateToAbsDays), unicode's SimpleFold and ToUpper over their tables, strings' Map, ToUpper and EqualFold and bytes' EqualFold, which the compiler's strings and bytes leave out; dom122's head, arenas, strconv and fmt, dom95's SHA-1 and MD5 and dom101's hex carried. Ported as written but for what the language says otherwise (README): a matcher the pools', each constructor handing back a pointer to its value where Go hands back the value, its methods' value receivers in the pointer's method set; the tree's values interned, so Node.Equal's != compares as Go's; sync.Pool a free list per class; sync.Mutex a channel of one per mutex; time.Now a clock of the program's, 1.137 us a reading, since uuid's NewV6 writes its version over bits 12-15 of the time and two readings more than 409.6 us apart read back reversed, which TestVersion6 asks; reflect.DeepEqual each type's deep equality, nil apart from empty. Met on the way: a function type among its own several results, glob's `type parseFn func(*Node, Lexer) (parseFn, *Node, error)`, refused with no position, a gap listed since 2026-09-23 (G1); and the struct a port would hold it in instead, `type state struct { fn func(int) (state, int) }`, C both compilers refused, "field '_0' has incomplete type": the results' struct held the struct by value ahead of its declaration, which needed the function type, which was taken to need its results -- a cycle the typedef section was written in as found (L1, found/l1-struct-of-self-result-func). Where such a cycle is, a function type writing its results through a pointer asks only for the pointer, and the results' struct takes a tag declared ahead (untieOutResults; 58c9799; in every release checked). **A dependency a declaration is given is asked how the declaration uses it: a function type writing its results through a pointer needs the pointer, and its results by value closed a cycle no C compiler builds.** The port's parser carries its next state as an index into a table of the parsers. A slice read out of a struct value holding a slice literal, a test's `test.nodes`, was taken to hold its contents in the literal's array, and a callee keeping the elements refused it, though they were pool nodes; copying them into a local array was refused too (N1, found/n1-struct-slice-contents): the holder's mark speaks for one level and the contents are a level below it, which no mark records, so the refusal is the sound answer to what is kept, and the per-field-marks branch refuses it too -- listed. Beside it dom75's per-field gap, a string beside a slice literal in a row. Both met in table-driven tests, whose tables the port makes package variables, as the advice says -- which put their temporaries in the package's initialization, one C function whose frame the backend lays every temporary of every table into: 19.6 KB of main's stack at init, Go paying nothing of it, and a table of calls written in a function about three temporaries a row of its frame (C1; the port keeps in their functions the tables that may be there, TestGlob's split in two). **A table of calls costs its temporaries where it is built: a package's initializers are one C function, and the backend lays every temporary of every table into its one frame, which main's stack pays.** And a 64-bit integer printed by printf is the C library's printf("%lld") on the target, its formatter linked, 7.6 KB alone (C2). gofmt moves a `// +build` line from anywhere in a file to its head as a build constraint, which ogo refuses: ogo fmt keeps it where it stands, rightly. The program prints Go's 200 lines on the host and on the board, 9.81 s from the load, in 504992 of the Hub RAM's 524288 bytes, 2900 to spare; its twin the same at GOMAXPROCS=1 and three times under -race, no race. Of the 400 mutants, 274 print Go's output on the host and 25 panic as Go does with Go's message; the 83 both refuse are refused at Go's line; 7 are a panic in a method printf calls, which Go's fmt recovers (DIFFERENCES.md), 2 an endless recursion that neither prints past; and 9 printed otherwise than Go: uuid's tests' failure messages, `t.Errorf("... %v", uuid)` of a UUID, a [16]byte with a String(), printed "[244 122 193 ...]" where Go printed its text. printf of a value of a defined array type with a String() or an Error() wrote the array -- its elements by %v, their bytes as text by %s, %x of the bytes -- where fmt prints what the method returns: an array has no C value type, printfArgType answered nothing, and its defined type, which has the method, was never asked (F1, found/f1-array-stringer-printf). The method of a struct or an integer type was called. build/probes/sweeps/array-stringer, an element by a method by a place by a verb, 748 rows: 148 printed otherwise than Go at master -- a variable, an exported field under %v, an element of a [2]U, a call's result, a field read, a width, the rows of a [2]U under %s -- 38 were C no compiler builds, a pointer to such an array naming "_", the stand-in a question asks the method with, the guard of a pointer to an array being a statement that question wrote (L2), and %s of one with an Error() was refused (N2). In every release checked (v0.50.0, rc.4). **A question asked of a value's C type is asked of an array by its defined type: an array has no C value type, and the String() of a uuid.UUID, a [16]byte, was never asked.** **A question asked with a stand-in for the value writes nothing: the guard of a pointer to an array is a statement, and stringerCallC's "_" was written into the program.** Fixed (8881189): the defined array type is asked at the top, at depth and for the rows, a pointer to one dereferenced bare where every caller prints a nil one as <nil>, a struct's field of one under %s, %q, %x or a width refused as any field with a String() is; the sweep 599 Go's and 149 refused, none silent. On the board, built by master's compiler (four drivers in jit/js's slot, 8224 s), 290 of 297 print Go's output; 7 stop at "goroutine stack overflow" where Go goes on, each a prefix of Go's output, six at a TestGlob failure printing the matcher tree through fmt's recursive String() and one in the parser, main's stack having 2900 bytes past its measured need (DIFFERENCES.md; m0278 built with the cell left out has 22836 to spare and prints Go's lines to the tests' end). 28 built to the original's binary, each read. The gates: the suite green, the corpus's C unchanged, of the domain programs only dom123's C changed (F1's shape), p2-11's and obeam's 13 binaries identical. **A failed round: the count is 0, against master on 065bcf0; the next counts against master on its two fixes (8881189).**
**dom124, a water treatment plant's process historian: three field controllers on cogs -- the intake's, the filter gallery's and the clearwell's -- stepping their signals through a storm, a backwash, a fouled turbidity probe and a dosing pump that trips, and answering main in turn; main keeping each sample in a B-tree by tag and tick, deleting what is past the retention, and handing a copy-on-write clone of the tree at each shift's end to a reporter on a cog of its own, which works the shift's report out of it by stats while main goes on ingesting** (2026-11-25, the first round against master on dom123's records, 37601ed, started at 00:07 by a one-shot cron, as asked): github.com/google/btree v1.0.1 -- the tree of Items, its copy-on-write clones and free lists -- with btree_test.go, and github.com/montanaflynn/stats v0.7.1 -- every file of the package, LoadRawData among them -- with every test file, its examples and the NIST data sets; dom123's head, arenas, pools, strconv and Go 1.27's fmt, dom117's sort and math/rand, dom109's ParseFloat and dom91's bufio.Scanner carried. Ported as written but for what the language says otherwise (README): a node from a pool of nodes each with its own backing for 16 items and 17 children, Go's new(node) with room to grow into, a node a full free list lets go the pool's again, as Go's collector takes it; an Item a pointer to its value's one Int, so == compares as Go's; stats' errors pointers to its package variables; LoadRawData's cases of pointers to what Go's hold, its tests' []interface{} literals boxing each value; sync.Mutex one channel for every free list and sync.WaitGroup a count under a lock; time.Now a clock of the program's, 1137 ns a reading; a sample deleted while a report reads the clone given back to the pool after the report, as Go's collector would keep it. Found by the port: LoadRawData's values' switch, moved into a function of its own for the cog's registers, bound t a second time after the first switch's `case io.Reader:` kept its binding in a pooled Scanner, and master took the store for one of the second switch's operand: typeSwitchAliases kept one operand a name, the later switch's, its comment saying that merging two switches' bindings "can only refuse more" over a map that overwrote, so a callee handed a local's address kept it past the frame unasked, Go printing 7 where the host read -1701770920 through the dead frame (F2, found/f2-tswitch-rebind; d55a4a4; sweeps/tswitch-rebind, 6 of its 240 rows to be refused built at master). **A map a summary keeps by a name is asked what a second binding of the name does to it: a type switch's operand was the name's one entry, and the later switch wrote over the earlier.** Asked of the other readers of a name's bindings, F2's row found a local two blocks declare with two types, `{ var scratch H; scratch.stash(r) }` beside `{ var scratch K; ... }`, named by neither in the summaries' map from a local's name to its type ("dropped rather than guessed at"), so the call was of no method and what H's stash kept of r was kept in silence (F3, found/f3-local-retype). Fixed by the type of the declaration whose scope holds the call (localTypeAt), its sweep's rows of a range value were silent still: a local receiver was typed by a written type, a literal or a copy of what the function types alone, and a copy of a package variable, of its element or field, a call's result, a range value over anything but a typed name, an element of a local slice, `ls[0].stash(r)`, each named no method (F4, found/f4-recv-bindings: Go prints 7, the host 32767) -- where collectFuncCross's rootCur typed a local by every binding of it and was asked of a local holding a pointer alone. Fixed: the type a local's bindings give it where the call stands (localValue, declAt), an element of a local slice or array of its element's, of the storage the local holds (localElem; 842aa6e; sweeps/local-retype, 68 of its 80 rows to be refused built at master, and sweeps/recv-bindings, 21 of its 25). **A walk that types a name by its bindings is asked wherever the name is typed: rootCur answered for a pointer, the receivers asked a written type, and a method on a copy of anything else was a call of no method.** **A fix's sweep is run after the fix as well as before it: the rows the fix leaves are the next find.** Beside them, LoadRawData's tests printing their arguments: %T of a type holding an interface written out was the diagnostics' spelling, `*[]interface{}` where Go's reflect spells `*[]interface {}`, an unexported method unqualified, a method's types unnamed (F1, found/f1-iface-typename; sweeps/iface-typename, 138 of 160 rows otherwise than Go at master); and a slice of such an interface whose methods take a slice, a function or a channel was C no compiler builds, its header written ahead of the interface's declarations (L1, found/l1-iface-slice-order; both 2f4e450); `interface{ Error() string }` written out is error itself here, and %T says error (DIFFERENCES.md, a new entry). **A spelling the diagnostics give a type is no spelling %T prints: Go's reflect writes `interface {}`, a method's package and its types' names, and an interface written out was left to the diagnostics'.** Two false refusals fixed: a type switch case of a pointer to a type holding an interface written out, `case *[]interface{}:`, left its name the operand's interface, "cannot indirect t: it is an interface" (N1; d07ebad; v0.50.0 built it, rc.4 refused it), and a method of several results on a call's result of a defined slice type was refused with no position, and in a call's arguments was C no compiler builds (N2; 043db0f); the same of a defined array type is refused, "cannot return an array beside another result", where no function returns an array (listed); and dom121's listed gap met in stats' legacy `return LinearRegression(s)`. Three costs listed: printf of a float64 by %v or %g takes about 5 KB of a cog's stack (C1), %e links the C library's formatter (C2), and a range over an array copies it into the frame, Go's semantics, the runner's 2240 bytes (C3). The program prints Go's 177 lines on the host and on the board, 8.61 s from the load, in 513228 of the Hub RAM's 524288 bytes, main's stack 9824 bytes, 1240 to spare, built --gostack 760 for btree's concurrent test, which recurses on cogs; its twin the same three times at GOMAXPROCS=1 and three times under -race, no race. Of the 400 mutants, 267 print Go's output on the host and 26 panic as Go does, with Go's message; the 101 both refuse are refused at Go's line; 6 differ, each read: two deadlocks, a race of the mutant's own, an endless recursion, two appends past a slice's capacity. On the board, built by master's compiler (eight drivers in jit/js's slot, 3:07:43), 291 of 292 print Go's output; m0136's concurrent test runs the node pool out on two cogs at once, and their panics' messages mix (DIFFERENCES.md); 10 built to the original's binary, each read. The gates found the last: a pass of every program the probes left behind, 11753 directories through master's dumpc and the branch's, met six domain programs' parts, their src/ compiled as one package of several files, and the checker panicked: a package variable one file declares with no written type, `var big = 1 << 3`, had its initializer read by the token table of the file asking its type -- `println(big + 1)` in another file was a crash, and so was `take(big)` where Go refuses it (L2; 1b97881; sweeps/xfile-var, 10 of 30 rows crashes at master, 4 of them programs Go builds). **A pass over every program the probes left behind asks what the corpus does not: a domain program's parts are a package of several files, and the checker read one file's declaration by another's tokens.** **A sweep's control that does not build is no control: a variable -Werror refuses as unused hid six of F2's silent rows as GCC FAIL.** Each find in every release checked (v0.50.0, rc.4) but N1. The gates: the suite green, the corpus's C changed in the round's run cases and two others (a conversion's receiver bound before its several results, an assertion's panic spelling an interface as Go's runtime does), of the domain programs dom124's and dom88's alone (the same two shapes), p2-11's and obeam's 13 binaries identical; on the board the new run cases, the two changed ones and the DIFFERENCES entries pass, and dom88 and dom124 built by the branch print Go's output. **A failed round: the count is 0, against master on 37601ed; the next counts against master on its six fixes (1b97881).**
**mquickjs through ccgo, between rounds** (2026-11-25, on the user's call: Bellard's mquickjs, a JavaScript engine that allocates only in the buffer it is handed, as a showcase for the gaps between rounds; build/probes/mquickjs, NOTES). Its C built by the tree's flexcc first, with nine portability patches, until the backend met the interpreter: JS_Call needs 180 of the cog's local registers where about 81 are free, at -O0, -O1 and -O2 alike, about 200 KB of code, C library and tables beside; FlexC's double is 32 bits, so the C built for the P2 is no JavaScript of Go's float64. Then ccgo/v4's Go of the same C (linux/amd64, 33,664 lines, Go printing what gcc's build prints) through OctoGo's dumpc, over a stub libc of the 68 names it calls, each idiom OctoGo refused rewritten by hand in turn (octogoize*.py), a draft of a ccgo --octogo mode (OCTOGO-MODE.md): a call through a C function pointer, `*func(...)` in an expression, which does not parse; a function value into an interface{} and varargs boxed into ...interface{}, an interface holding a pointer here; setjmp as a deferred closure that recovers; vet's unreachable code. With them written so, the checker, the lifetime pass and the emitter took the whole program, 2.65 MB of C, and four faults of OctoGo's own came out on the way, each in every release checked (v0.50.0, rc.4). A label on an empty statement, `L: ;` -- 1083 of ccgo's labels -- or before a "}", was "label L not defined" and "L: evaluated but not used": the parser makes no Statement of an empty one, and the checker and the emitter took a label only where a Statement followed its ":" (a false refusal; ceeecd8). A fallthrough into a clause of labeled gotos was C no compiler builds, the chain lowering repeating the clause's body and its labels with it (a loud fault; a07a1d5). A conversion through an alias of a predeclared type, `size_t(n)` for ccgo's `type size_t = uint64`, was no conversion to convType: "cannot infer a type" in a := declaration, with no position, and a call of a C function nothing declares in an assignment (a false refusal and a loud fault; c0e95b7). And `ogo fmt` dropped the ";" of `L: ;`, where gofmt keeps it on a line of its own, so the label stood on the statement after it and a `continue L` Go refuses built after formatting (33bde75), found asking the formatter of the shape the label fix makes valid, as dom114 asks. **A transpiler's output is a probe of the shapes no person writes: ccgo writes a label on ";" at every label, an alias for every C typedef and a fallthrough through a default written mid-list, and each was a fault here that no round had met.** The gates: the suite green; the corpus's C unchanged but for the three new run cases; the domain programs' C identical; p2-11's and obeam's 13 binaries identical; of the 11768 directories the probes left behind, the 8 that differ are the experiment's own label and alias probes; ogo fmt over the domain programs as master's; the new run cases pass on the board. The P2 build of the rewritten transpile did not end in 15 minutes, the time flexcc's; the interpreter's registers wait on a split of JS_Call, which an OctoGo port, a C build and an XBYTE core would each begin with.
**dom125, a solar tower's heliostat field: a clock cog working each tick's Julian day and ΔT on the day of the summer solstice, three rows of heliostats on cogs of their own working the sun's apparent place, the sidereal time, its azimuth and refracted altitude at the plant and their mirrors' normals at the tower's receiver, main printing the sun in sexagesimal beside the equation of time, checking each row's answer against its own working, and finding the day's solar noon** (2026-11-26, the first round against master on the ccgo experiment's records, 58dcad8, local and not pushed, started at 00:07 by a one-shot cron, as asked): github.com/soniakeys/meeus/v3 v3.0.1 -- base, interp, julian, deltat, sidereal, nutation, globe, coord, solar, refraction and eqtime -- with their tests, github.com/soniakeys/unit v1.0.0 and github.com/soniakeys/sexagesimal v1.0.0 -- the fmt.Formatter of unit's four types, every verb and flag -- with their tests and examples, Go 1.27's time cut from GOROOT; dom124's head, arenas, pools, strconv and Go 1.27's fmt with its State and Formatter carried. Ported as written but for what the language says otherwise (README): interp's iterator functions a struct of their captures, sexa's method values method expressions, fmt's arguments addresses or boxes (boxargs, new with this round, typing the twin by go/types), and with -strings each run-time concatenation and string conversion through the arenas. Found by the port: a method called through a local pointer holding a literal's address, its result of a type that can carry a reference, taken to hold the receiver's storage whatever the method returns (N1, listed); a method of several results on a parenthesised operand, `s, c := (a - b).Sincos()`, refused with no position, the checker taking it and one result building (N2; 0070644), and as a call's arguments C no compiler builds; and a pointer method storing its receiver where it outlives every frame, refused rightly with no position (N3, listed). N1's fix, read off the callee's summary, let two lifetime tests' programs by, the summary missing a path the result's type covers, and was reverted. **A permission read off a summary asks what the summary misses: what a method hands back of its receiver was read where the result's type answered, and two programs the type refused went by.** N2's sweep under N2's first fix (sweeps/paren-multi, 202 rows) left a run of operators' rows refused or unbuilt: a method called on a run of binary operators in parentheses, `(n - m).One()`, had its result typed by nothing, so `var y uint8 = (n - m).One()` built and printed what C made of it, operandType typing a unary operator's operand and no binary run (F1, found/f1-paren-run-type; b0b6703). **A walk that types an operand asks every shape the grammar's repetition makes: a unary operator's operand was typed and a run of binary operators was not, so a method's result on `(n - m)` was typed by nothing.** Swept with it (sweeps/typed-heads, 112 programs Go refuses, 96 built at master), a variable declared from a literal of a struct written out, `q := struct{ p int }{300}`, had every field typed by nothing, `var y uint8 = q.p` printing 44 (F4, found/f4-anon-struct-lit-type; 906bec9), litOrConvType reading every literal of the Factor but `StructType CompositeLit`. **A walk that types a literal's variable reads every alternative of the Factor that makes a literal: a struct written out is one, and its fields were typed by nothing.** And N2's first fix built its sweep's lifetime rows, which printed garbage where Go prints `11 22`: what a method of several results hands back of what its receiver holds was cleared where a call's results are taken apart, the question asking retParams, retContents and retRecv and not retRecvCont, and `t := S(arr[:]); x, _ := t.Two(); gs = x` kept a local array's view at master (F2, found/f2-multi-method-recv; cc275b1); and a method handing back a view of its receiver, called on a conversion or a call in parentheses, `gs = (S(arr[:])).One()`, was no chain to the lifetime rules, which spliced a variable and its steps out of parentheses and nothing else (F3, found/f3-paren-head-ref; 3df0feb). **A summary kept by position is asked by every map it keeps: a result's question asked three of the four, and what a method of several results hands back of its receiver's holdings was clean.** **A splice that reads a head through its parentheses is asked of every shape a head takes: a variable and its steps were spliced, and a call in parentheses was no chain.** A row of typed-heads, regenerated after a slip of its generator, kept its first verdict in the sweep's records, a syntax error both compilers refused and the count took for agreement. **A row of programs Go refuses is read for Go's reason: a generator's slip made a syntax error both refuse, and it counted as agreement until it was read.** Each find in every release checked (v0.50.0, rc.4, 58dcad8), v0.50.0 keeping F2's view in its one-result form too. The program prints Go's 594 lines on the host and on the board, 5.01 s from the load, in 378136 of the Hub RAM's 524288 bytes, main's stack 8000 bytes, 138156 to spare; its twin the same three times at GOMAXPROCS=1 and three times under -race, no race; every example prints its Output. Of the 400 mutants, 308 print Go's output on the host and 3 panic as Go does, with Go's message; the 85 both refuse are refused where Go refuses them but five, two a column apart and three syntax errors a token apart; 4 differ, each a deadlock of the cell's channels Go reports and the host waits out. On the board, prebuilt by master's compiler (1:29:58 in jit/js's slot, 4 jobs), 311 of 311 print Go's output; 14 built to the original's binary, each read: 10 in functions nothing calls, 4 swaps no order Go could tell. The gates found the fifth: dom110's listed row, a method of several results on a parenthesised literal's address, built with N2's fix, and the probes stage asked it its lifetime questions: a struct literal read or called on where it stands, its field viewing a local array, `return Q{b: arr[:]}.b`, `return Q{b: arr[:]}.vone()`, `b, _ := (&Q{b: arr[:]}).vtwo()`, handed the view on past the frame, and so did a method of several results through a local holding a literal's address, the holder rule asking one result's type (F5, found/f5-lit-head-view; b594d08; sweeps/lit-heads, 35 of its 185 rows wrong at master and 13 right by luck). **A listed gap a fix closes is a shape that newly compiles: N2's closed dom106's and dom110's rows unasked, and asked where it keeps a view, a literal's kept a local array's past the frame in every release.** **A literal is asked what it hands on wherever it stands with steps: its elements were asked where it is handed on whole, and a part read or a method called on it handed on what they reach.** Fixed by what the literal's elements reach, and through its address by its own storage; the holder rule asks each result's type, and no summary of a position clears it. The cost: the holder mark of a local holding a literal's address names the literal's storage and not what its elements reach, so a method of several results on it is refused for package storage too, as one result was (N1), and dom110's port with it, whose value spelling meets the summaries' one level. **A mark that names one origin answers one question: a local holding a literal's address is marked with the literal's storage, not with what its elements reach, and a refusal of whatever its methods return is the answer that keeps no hole.** And the commits: the split of the worktree into the round's six fixes found the diff of the tests aligned two ways, a row's closing brace in the part before it, so a commit between two fixes would have held a duplicated row. **A split of a change into commits is built commit by commit: two alignments of one diff put a row's closing brace in two parts.** The gates, run again after F5: the suite green; the corpus's C unchanged but for the new run case; of the domain programs eight changed in names alone, a temporary F2's and F5's questions mint, each built to the same binary by both compilers, and dom110 refused; p2-11's and obeam's 13 binaries identical; on the board the new run case passes. **A failed round: the count is 0, against master on the ccgo experiment's records (58dcad8); the next counts against master on its six fixes (b594d08).**
**dom126, a bat detector's recorder: an acoustic monitor on a woodland ride recording the night's bats at 384 kHz, a microphone's cog working out the ride's sound -- the calls of two species, frequency-modulated sweeps under a Hann envelope, over a noise floor -- into a ring of blocks, an encoder's cog compressing each block into a FLAC frame on a card, the prediction analysis choosing each subframe's predictor, main reading the card back, checking every sample and the stream's MD5 and finding the calls** (2026-11-27, the first round against master on dom125's records, babc57e, pushed, started at 11:46 at the user's word): github.com/mewkiz/flac v1.0.14 -- the flac package (the stream, its seeking, the encoder and its prediction analysis of fixed predictors), frame, meta and the internal bits, hashutil, crc8, crc16, utf8, ioutilx and bufseekio -- and github.com/icza/bitio v1.1.0, with flac's, frame's, meta's, crc8's and crc16's tests; dom125's head, arenas, pools, io, strconv, utf8 and Go 1.27's fmt, dom123's md5, hash and binary, dom118's and dom110's bufio and dom110's and dom104's io carried. Ported as written but for what the language says otherwise (README): what Go allocates from arenas and pools, what Go's collector takes back of a frame a loop reads and drops taken back after it (frameMark, markAll); no closures, t.Run's literal inline and TestDecode's map a table in its literal's order; the test files byte tables, 172960.flac a stand-in of the same stream as TestSeek asks it. Cut for the Hub RAM, the first build 914,712 bytes, 1.74 times it: bitio's, bufseekio's and the internal bits' tests (ported first, and matching Go on the host), love.flac and the two examples reading it, bufio's Reader buffering 1024 bytes; on the way, three of those tests split for the cog's registers where the backend named them. Found by the port: N1, a false refusal, a syntax error -- a statement opening with a composite literal, `P{3}.show()` or `[]int{1, 2}[0]++`, refused by the parser where Go takes both, and built in parentheses, as an operand or after `_ =`, in every release checked -- met in mighty's ExpEq; a grammar change, listed (found/n1-lit-stmt). The program prints Go's 118 lines on the host and on the board, 35.63 s from the load, built with --gostack 1700 (bitio's Writer recurses through an interface, so the listing gives no bound), in 511,284 of the Hub RAM's 524,288 bytes, main's stack 12,040 more, 968 to spare; its twin the same three times at GOMAXPROCS=1 and three times under -race, no race; scripts/fmtcmp.sh over the 48 files, no difference. Of the 400 mutants, drawn over the 6,891 lines of the ported packages, their tests and the cell, 277 print Go's output on the host and 16 panic as Go does. The 97 both refuse are all at Go's line, each for Go's reason: 39 a syntax error, 34 an order on nil or an interface, 9 an operator on a string constant, 7 undefined, 4 a duplicate case, 4 others. The 10 others are by design (DIFFERENCES.md, both): 6 a printf swapped after a goto, unreachable code, which OctoGo refuses and Go builds; 4 an append past its capacity, each printing Go's output up to its panic, "append: out of capacity", where Go's append moves the slice. On the board, prebuilt by master's compiler four at a time in jit/js's slot -- 5 h 29 min of building, 4.3 minutes a build where 70 s had been guessed, and 2.5 h paused for another session's run, which a watch of this session's never reported over, its `pgrep -f` matching its own command line -- all 292 print Go's output, the 16 panics with Go's message among them. 34 built to the original's binary, each read: 10 in a comment or in code nothing runs (bitio's package doc; its Reader, which nothing makes, flac reading through its internal bits; its Writer's TryWriteBool; TestParsePicture, left out), 23 swaps in no order Go could tell, 1 a swap of two identical rows. No fix, so no gates. No fuzzer part changed since dom98. **A clean round: the count is 1, against master on babc57e.**
**v1.0.0-rc.5's validation, the listed gaps measured again** (2026-11-28, on the user's call to tag rc.5 out of order after dom126, so that the fixes made since rc.4 are in a release, the count left where it stood; its validation rc.4's, build/probes/tools/release/val-rc5.sh): master 3728535 passed every check a candidate is held to -- the suite; `make board`, 1188 tests and the 1146 run cases among them, one case's load retried twice and the case then clean five times of five; p2-11's 73 tests on the board; p2-11's and obeam's 13 binaries byte for byte rc.4's; and the Windows build of two examples byte for byte the linux one's -- and then the 34 gaps the notes would list were measured again, by a subagent (build/probes/tools/release/gaps5, RESULTS.txt), a program Go takes for each and the shapes beside it, 1252 programs against their twins. Two were silent faults, in every release checked (v0.50.0, rc.4). Through a local pointer holding a composite literal's address, a value read through the dereference written out, `(*z).ex`, `*p`, `(*p)[0]` or `(*p).Buf()`, was asked nothing where the shorthand, `z.ex`, was refused: frameRefAny read a star through the marks of the local a pointer is marked to point at, and a literal's mark names no variable. dom120's notes had given `(*em).err` as the spelling that builds where `em.err` was refused, and so had the measurement's own n2-star row; one of its MATCH rows, a method storing the literal's own address in the field, matched only because the method called through it read nothing. And a pointer method keeping its receiver, or storing it through an argument, called on a literal's address, `(&Sym{...}).Reg()`, `p := &Sym{...}; p.Reg()` or `h.p.Reg()`, was asked nothing where the same call on a local was refused: storageBehind followed a mark naming a local alone, and the call on a pointer in parentheses asked no receiver rule. A third was found probing the first one's row: through two stars, `(**zz).ex`, nothing was asked of any pointer, a local's among them, derefOperand modelling one star. The user's call: fix first, tag rc.5 on the fixes, and the count back to 0, as at rc.4's measurement. Fixed in 1134d89 (litPointee, starPtr, factorStarChain) and 31c000d (recvHeldRef, checkParenPtrRecv, checkRecvRef), split and the first built and tested alone. The gates: the corpus's C unchanged; of the domain programs dom120 refused, its port built with `(*em).err`, and no other's C changed; of 13673 probe directories 42 newly refused, dom120 and the measurement's own; p2-11's and obeam's 13 binaries identical; the suite and `make board` green. The cost, a field read through the star of a pointer to a literal refused even where it holds nothing of the frame, is dom94's listed gap in its second spelling. **A spelling a record gives as the one that builds is a row of the rule it builds past: `(*em).err` was the hole beside `em.err`'s refusal, not the way round it.** The measurement found the records wrong twice besides: dom106's row, recorded as closed by 0070644, which closed dom110's, stands, 17 of its rows refused; and dom124's listed method of several results on a call's result of a defined array type is no gap of its own, its rows' function value refused as dom114's is. **A gap a commit is recorded as closing is measured closed: the commit that closed dom110's row was written down as closing dom106's.** **A silent fault a release's validation finds counts as a round's does: the count goes back to 0, and the candidate is tagged on the fix.**
**dom127, an autonomous yard truck's CAN network: a truck at a logistics hub driving itself up to a trailer's dock, its computer main, its motor controller, its sonar board and its IO board cogs on a bus run in cycles of 100 ms arbitrated by identifier, every frame decoded by the code can-go generates for its example database and by the database main compiles from the DBC file in flash, each signal held to the other** (2026-11-29, the first round against master as v1.0.0-rc.5 left it, bdb6529, started 00:07 by the cron the user asked for): go.einride.tech/can v0.17.0 -- the root package's frames and their data's bits, reinterpret, identifiers, dbc's definitions and parser, descriptor, generated, cantext, canjson, internal/generate's DBC compiler and the generated example -- with their tests, and Go 1.27.3's text/scanner, sort.Sort's pdqsort and encoding/json's string and number encoding; dom125's head, arenas, pools, io, strconv, utf8 and fmt, dom118's strings and unicode, dom110's Join and dom104's hex carried. Ported as written but for what the language says otherwise (README): no recover, so the DBC parser's panic is a kept first error each function returns on; no closures, the Scanner's Error a function finding its parser and sort.Slice a sort.Sort of the same pdqsort; no reflection, assert.Equal and DeepEqual comparisons and a written-out spew dump; the test data byte tables; unsafe.Sizeof(Frame{}) the target's 20 where gc's is 16. Cut for the Hub RAM, the first build 620,836 bytes: the parser test's golden file its length and digest, unicode's tables to Latin-1, two tests left out for main's stack. On the way: **A package's initializer is one frame on main's stack: a table moved to package scope to free a function's registers costs main's stack every temporary its literal takes. And a local struct of n words takes n of the cog's registers: a mark of every arena and pool, held in each subtest, took 65.** Found by the port and its sweeps (found/): F1, SILENT, a call heading a chain through an interface's method made twice, `len(m.D().xs)`, `m.D().xs[1]`, where Go makes it once, and a function value's call made once and bound twice, in every release checked (v0.50.0, rc.5) -- the readers taking a chain's base by name bind the call, and the chain rendered again read the binding by the call's position for a direct call and by nothing for the other two. **A binding a walk makes for an occurrence is read back by every path that renders the occurrence: the direct call's chain read it by the call's position, and an interface's method and a function value's read nothing, so the call ran twice.** F2, SILENT, `([]int)([]int{f(), 7})`, the spelling a code generator writes, made the literal and ran f twice at package scope and four times in a function, the typing walk asking the conversion's operand by rendering it; F3, LOUD on the host, `var _ I = &T{}` declared a static object nothing read, under -Werror no build, unminted forgetting the typedefs the asking minted and not the object. **A question asked by rendering forgets all the rendering minted, the file's static objects among them: unminted forgot the typedefs and kept the object, and a conversion's operand rendered to type it went into the program twice and four times.** All three fixed in b0be216 (sweeps/len-call-chain, conv-paren, blank-lit); F4, SILENT, found by F2's sweep, a conversion of a value reaching the frame to a slice or an interface type, `[]int([]int{1, 2})`, `([]int)(a[:])`, `(Nums)(...)`, returned, kept or handed to a goroutine, which kept the frame past it, only `Nums(x)`, a call of a name, read by the lifetime rules; the first fix read `[]byte("xy")` as its operand too, which copies into the frame, and the suite's TestEmitCConstBytesConv found it. **A conversion is its operand to every rule that follows a reference, in every spelling the grammar gives it, where it hands the operand on: the lifetime rules read `Nums(x)`, a call of a name, and a frame's literal went out through `[]int(x)`, `([]int)(x)` and `(Nums)(x)`; and `[]byte("xy")` copies into the frame, its own reference, which read as its operand went out unasked.** Fixed in b0be216 (sweeps/conv-sink, 50 rows, every sink refused and every use building); a difference not on the page, unsafe's layout the target's, stated in DIFFERENCES.md (2fccc92); and two false refusals listed, a conversion to a type in parentheses of a constant no constant, `const k = (float64)(0.1)`, and `unsafe.Offsetof(Frame{}.IsRemote)`. The program prints Go's 842 lines on the host, its 64 tests passing, and 798 on the board, 7.81 s from the load, in 496,128 of the Hub RAM's 524,288 bytes, main's stack 10,848 more; its twin the same three times at GOMAXPROCS=1 and three times under -race, no race; scripts/fmtcmp.sh over the 58 files, no difference. Of the 400 mutants, drawn outside the cell and the hand-written files, 319 print Go's output on the host and 7 panic as Go does; the 73 both refuse are each refused at Go's line (rejwhy.txt); and one is the fifth find, m0099, a swap of two fields of an anonymous struct in a test table, which Go refuses and the checker took, the C compilers refusing the C: F5, LOUD and SILENT, a slice or a pointer of a struct written out given one of another struct, fields in another order, of other names or types, `var b []struct{ i uint8; bit bool } = a`, the C no compiler builds, and where a defined struct's pointer or slice meets one of a struct written out with its fields, `var v *S = h` for an `h *struct{ x int }`, built on the host and the board, the struct written out given S's C type, in every release checked; checkRefAssign found the two identities different and returned for want of a name to say either by, and a local declared `*struct{...}` recorded no type. **A check that finds two types different and cannot spell them still refuses: the identities of two structs written out differed, typeNodeString had no name for either, and the check returned, the C compilers left to refuse it, or, where one struct had a defined twin's C type, to build it.** **A declaration form records its type in every shape a type is written: a local `*struct{...}` recorded none, and every rule asking a variable's type skipped it.** Fixed in d534341 (typeNodeSpelling, ptrLitType's struct; sweeps/anon-ref-identity, 16 shapes in 13 positions, 208 rows: 128 GCCFAIL->REFUSED, 15 DIFF->REFUSED, 65 MATCH->MATCH). On the board, prebuilt by the fixes' compiler four at a time in jit/js's slot, 7 h 06 min of building, all 326 that build print Go's output, the 7 panics with Go's message among them; 84 built to the original's binary, each read: 80 swaps Go's semantics leave alone, `'a' - 'A'` to `'a' % 'A'`, both 32, and three changes to a function nothing calls (the round had not copied the original into the mutants' directory, and the loop was run by hand against the final compiler's binary). The gates: the suite and `make board` green on d534341 (1150 run cases); p2-11's 73 tests on the board, three of them testing nothing for the disk image left off the card after another session's rehearsal, so the card, FAT and the disk cog went unasked on the board, and p2-11's and obeam's 13 binaries byte for byte before and after both commits; the corpus's C unchanged; of the domain programs, b0be216 changed dom88's and dom98's C by static objects no code read and dom95's by its temporaries' numbers, and d534341 none; of 14072 probe directories d534341 newly refused 143, all of F5's sweep. No fuzzer part changed since dom98. **A failed round: the count stays 0, against master on d534341.**
**dom128, a tram's passenger information displays: a tram on line 18 through eleven stops of a city whose visitors read Czech, German, English, Japanese and Korean, its on-board computer main, the vehicle bus reporting the tram's progress -- a stop approached, its doors open, the control centre's delays and notices -- on a cog, the front destination sign's two rows of 24 cells and the interior display's four rows of 40 and its ticker each on a cog of its own, laying out what main hands them by uniseg: a line broken where UAX #14 lets it, a cluster of East Asian width two cells, no grapheme cluster cut, text past the rows cut by an ellipsis, a page a sentence, the next stop's first word marked** (2026-11-30, the second round against rc.5's line, on master d021f8a, dom127's fixes and records, pushed, started 00:07 by the cron the user asked for): github.com/rivo/uniseg v0.4.7 -- Unicode 15.0.0's grapheme clusters, word and sentence boundaries (UAX #29), line breaking (UAX #14) and East Asian width, the Graphemes iterator, Step, StepString and the First* functions, the generated property tables as written -- with its tests and examples; dom127's head, strconv, quoting, utf8, Go 1.27's fmt and runner carried. Ported as written but for what the language says otherwise (README): what Go allocates from arenas and pools, rewound after each test and each case; propertySearch, generic over [3]int and [4]int, stenciled; transitionLineBreakState's deferred literal over its named results a function deferred with their addresses; the break tests' 10,581 cases, 632 KB written out as Go has them, byte tables, each case decoded where a test reads it and each checked by tdata.py to be its original's runes. Cut for the Hub RAM: LineBreakTest's even half, the first build 519,152 bytes with 136 to spare past main's stack. Split for the cog's registers: the first build failed, 14 "exceeded local register limit" in functions the backend names nothing about, and stubbing found uniseg's sbTransitions -- G1, LOUD, a gap, listed (found/f1-outparam-switch-registers): a switch of 73 cases on a uint64 returning (int, bool, int), a result the C writes through a pointer the caller hands in, takes about 3.4 cog registers a case, past a leaf function's 256, where lbTransitions' 156 cases of (int, int, int), returned in registers, build; in C, 40 cases storing through the pointer took 139 leaf registers, returned by value 3, through one exit 4: where a case's branch stores through the pointer the backend keeps the case's 64-bit comparison in four registers of its own, given back by nothing. **A result written through a pointer is asked what each branch storing it costs the cog: a switch returning (int, bool, int) kept four registers a case, where (int, int, int), returned in registers, kept none.** One exit for a function of out parameters changes the C of every such function, a change for after v1.0.0's freeze; the port's two such switches are functions of 8 cases, each's default calling the next. Then the cog's pool, 481 of 480: a message call builds its arguments' interface values in registers of its own, two a value, and the break tests' 68 Errorf calls of four argument lists go through typed helpers. And the harness: mutate/board.sh and the domain programs' boardrun.sh dropped every line beginning "( ", the loader's banner meant, and uniseg's examples print "( )"; the first board run was a DIFFER of the harness's, and every board mutant would have been. **A harness's filter of the loader's lines is asked of what the program prints: "( " began the banner's line and an example's.** The program prints Go's 392 lines on the host and on the board, its 34 tests passing and its 22 examples each printing its Output comment (tools/excheck.py, uniseg's own oracle), 16.62 s from the load, in 472,804 of the Hub RAM's 524,288 bytes, main's stack 5,004 more, 46,484 to spare; its twin the same three times at GOMAXPROCS=1 and three times under -race, no race; scripts/fmtcmp.sh over the 24 files, one difference, dom118's listed shape (a trailing comment's column after a long row). Of the 400 mutants, drawn over the 3,194 sites of the ported package and its tests, 338 print Go's output on the host and 3 panic as Go does; the 58 both refuse are each refused at Go's line, all but two for Go's reason, and those two the order of two refusals of one statement; one by design, m0376, a test's message past the carried fmt's 512-byte buffer, "append: out of capacity" where Go's append moves the slice (DIFFERENCES.md). On the board, prebuilt by master's compiler four at a time in jit/js's slot, 3 h 43 min of building, 2.6 minutes a build, at 2.4 GB, all 339 print Go's output, the 3 panics among them each where Go's panics -- m0074, lbTransitions' default `-1` made `+1`, cut at Go's 14,292nd line by the pass's 90 s, its failing tests' 2.05 MB being 89 s of the 230400-baud line alone, printed all 17,430 run again past its time; 10 built to the original's binary, each read: five swaps of two lines in a block comment, three of two specs of a var group, one of a declaration and a statement neither reads, one of two identical lines. No fix, so no gates. No fuzzer part changed since dom98. **A clean round: the count is 1, against master on d021f8a.**
**dom129, an office fax machine: a scanner cog scanning a page -- a letterhead bar in white letters, an invoice's lines in a 5x7 font, a stamp, a halftone ramp, a signature -- a row at a time into main, the machine's controller, which codes each row as it comes in Group 3's one-dimensional code (T.4's MH) and in Group 4's two-dimensional one (T.6's MMR) by an encoder of its own over ccitt's code tables and bit writer; a line cog carrying the Group 4 page in error-correction mode's frames of 64 bytes, each with a CRC-16, and spoiling some, the far machine asking again for each frame whose check fails; the page decoded by ccitt's DecodeIntoGray and its Reader, held to what was scanned, printed, and filed as a gray TIFF and two Class F fax TIFFs, read back by tiff and by image.Decode** (2026-12-01, the third round against rc.5's line, on master 3069c3b, dom128's records over d021f8a, started 00:07 by the cron the user asked for): golang.org/x/image v0.45.0's ccitt -- the Group 3 and Group 4 decoder, its generated tables, the writer's bit writer -- and tiff -- the reader, the writer, PackBits, its buffer -- with their tests, and internal/safemath; dom107's image, png reader, zlib reader, flate decompressor, io and bufio, dom117's sort and dom106's math/rand carried; encoding/binary's byte orders, image's format registry and io's SectionReader and LimitReader written by hand. Ported as written but for what the language says otherwise (README): what Go allocates from arenas and pools, rewound after each test, each file and each row; the tiff decoder's maps of features and IFD entries tables of the tags it stows, appendIFD's map[uint16]any a sorted slice of entries; each byte order into binary.ByteOrder by its address, each error of a constant text a package variable's; ccitt's compareImages comparing two colours by their types and values, where == of two interfaces holding pointers compares the pointers; testdata/ the port's constants, the tiled TIFFs kept decompressed, bzip2's block of 900 KB being past the Hub RAM. Cut for the Hub RAM, the first build that fit the cog's registers 641 KB: flate's compressor and zlib's writer, which tiff's Encode reaches for Deflate alone, and tiff/lzw, ported and left out, each an unsupported compression here; TestDecode, TestDecodeLZW and TestTileTooBig, over video-001's images of 60 to 124 KB. Split for the cog's registers: "fit 480 failed: pc is 541", tiffDecode holding 180 locals, Encode 134, decode 112, and the cell's stages each a function. Found by the port: G1, LOUD, the host's only, a gap, listed (found/g1-sizeof-unused-host): a variable read by nothing but unsafe.Sizeof, Alignof or Offsetof is used to Go, which folds the call to a constant without evaluating its operand, and the host's C declares it and reads it nowhere, so gcc's "unused variable" is an error under the run cases' -Werror; the target's build is clean, and so is run.py's host build, which has no -Werror. ccitt's TestMaxCodeLength met it, `br := bitReader{}; size := unsafe.Sizeof(br.bits)`. **An operand Go does not evaluate is still a use: a variable only unsafe.Sizeof asks of is one the host's C reads nowhere, the row of dom104's array ranged for its indices alone and rc.4's field read only by %T.** The program prints Go's 59 lines on the host and on the board, its 33 tests passing (ccitt's 10, tiff's 23), the page coded, carried through the spoiling line, decoded both ways and filed three ways, each as scanned, 12.01 s from the load, in 486,464 of the Hub RAM's 524,288 bytes, main's stack 6,376 more, 31,452 to spare; its twin the same three times at GOMAXPROCS=1; under -race the tests stop at TestDecodeOOMIFDOffset, whose offset 0xFFFFFFFF is past a 32-bit int's MaxInt and not past a 64-bit one's, so the port's arena is asked for 10 MB where Go's heap grows, an artifact of the amd64 race build (the P2 and run.py's 386 twin are 32-bit), and the cell alone three times under -race, no race; scripts/fmtcmp.sh's check over the 27 files, laid out alike. Of the 400 mutants, drawn over the 2,526 sites of the ported packages and their tests, 275 print Go's output on the host and 48 panic as Go does; the 76 both refuse are each refused at Go's line for Go's reason, though rejwhy.sh's comparison of the two lines' texts missed 21 of them: 17 printf lines, which the twin spells fmt.Printf, and 4 duplicate cases, whose "previous at" a greedy pattern read as ogo's line (the script fixed for the next round). **A comparison a harness makes by the text of two lines is asked what the twin rewrites: printf is fmt.Printf there, and Go's line read as another.** One by design, m0129, `1-code` made `1/code` in a growBytes, "append: out of capacity" where Go's append moves the slice (DIFFERENCES.md). On the board, prebuilt by master's compiler four at a time in jit/js's slot, 4 h 05 min of building, 3.0 minutes a build, at 1.9 GB, all 323 print Go's output, the 48 panics each where Go's twin panics, 17 in Go's words and 31 runtime errors in the target's; 17 built to the original's binary, each read: 11 swaps of what nothing orders, a swap in a branch the constants leave dead, a constant nothing reads changed twice, a method nothing calls, two checks the constants fold alike. No fix, so no gates. No fuzzer part changed since dom98. **A clean round: the count is 2, against master on d021f8a.**
**dom130, an apartment building's door intercom: the door station, a cog, plays the building's recorded greeting to a flat's handset -- reads its Ogg Opus file packet by packet, asks each packet's table of contents for a SILK-only mono frame of 20 ms, decodes it itself to measure its RFC 6464 level, and sends it as RTP, the packetizer over codecs' Opus payloader, the level and a transport-wide sequence number in one-byte header extensions; the line, a second cog, losing two packets, swapping two, duplicating one and cutting one short; the handset, main, unmarshalling each packet, holding three in a jitter buffer to play them in order, depacketizing, decoding the SILK frame, measuring what it hears against what was sent, and playing the samples as 16-bit PCM, a packet that never came as silence** (2026-12-02, the fourth round against rc.5's line, on master 4cb905a, dom128's and dom129's records over d021f8a, started 00:07 by the cron the user asked for): github.com/pion/opus v0.1.0's table of contents header, bitdepth, range decoder, SILK decoder with its codebooks and ICDF tables, and Ogg reader, and github.com/pion/rtp v1.10.6's packet, header extensions, packetizer, sequencer and codecs' Opus, G.711 and G.722 parts, with their tests, 167; CELT left out, its MDCT a naive DFT of float64 sines, minutes a frame on the P2. Ported as written but for what the language says otherwise (README): what Go allocates from arenas and pools, rewound after each test, an append grown in the arena as Go's moves a slice; slicetools' generic Resize stenciled for each element type; the packetizer's options, the Ogg reader's checksum update and a test's compareBuffer functions of the port's, a function literal capturing nothing here; rtp's fmt.Errorf of a %w a wrapped error of strcat's text; and testify's assertions rewritten by the types go/types gives their arguments, == of comparable values and a typed equality of the rest, nil and empty told apart as DeepEqual tells them. Found by the port, beside the listed gaps it met -- a string conversion bound to a local, a slice literal held in another and read in an inner block, the marks of a variable and not of each field: F1, SILENT (found/f1-blank-list-value): silk's `_, _ = d.decodeStereoPredictionWeights()` was a GCC FAIL on the host, an unused temporary (H1, below), and its row, probed, held worse: a blank target of a list assignment, a := or a header's statement keeps nothing and Go evaluates its value all the same, and the emitter evaluated a blank's value only where it does something, `_, _ = a[idx], 0` past the end, `_, _ = *p, 0` of a nil p and `y, _ := 1, 7 / z` running on where Go panics, on the host and the board; and a blank name of a package list declaration, `var _, _ = one(), 0`, declared nothing and ran nothing, a call included, where the single forms, `_ = a[idx]` and `var _ = one()`, asked pkgInitBlank. In every release checked (v0.50.0, rc.5). Fixed (280e47f): emitValueList asks exprMayPanic beside exprHasEffect, emitPackageVarList hands a blank's value to pkgInitBlank (sweeps/blank-list, 141 rows, 84 DIFF->MATCH, 57 MATCH->MATCH; on the board 12, 9 DIFF->MATCH). **A question one form asks of a blank's value is asked by every form: the single `_ = x` and a blank package variable asked whether the value may panic, and a list's blank asked only whether it calls.** G1, LOUD, a gap, listed: a method promoted from an embedded struct, or reached through a field, called on a composite literal's address in parentheses, `(&OpusPacket{}).IsPartitionHead(p)`, refused by the emitter with no position (found/g1-promoted-on-lit-addr, 8 rows, 6 refused). G2, LOUD, a gap, listed: a store of a view of a local array or a local's address through a local holding a composite literal's address, `d := &D{}; d.Init(buf[:])`, by a method or a field store, refused as outliving the function, where `var dv D; d := &dv` builds -- the store side of rc.5's listed field read through such a local (found/g2-store-into-lit-recv, 6 rows, 4 refused). H1, LOUD, the host's only, listed: a blank list whose values nothing reads, `_, _ = two()` or `_, _ = a, b` of locals, an unused variable in the host's C under -Werror, the target's build clean and Go's line on the board (found/h1-blank-multi-result-host). The program prints Go's 226 lines on the host and the board, its 167 tests passing, the greeting carried through the line, the frames played in order, the lost ones as silence, the levels heard against the levels sent, 9.81 s from the load, in 464,564 of the Hub RAM's 524,288 bytes, main's stack 10,280 more, 49,448 to spare; its twin the same three times at GOMAXPROCS=1 and three times under -race, no race; the arenas' peak the same once the handset's packet extensions had room of their own (the station grows its packets' lists in the arena, and the two cogs interleaving there made the peak 161 under Go and 160 on the host, dom113's rule); scripts/fmtcmp.sh's check over the 25 files, one laid out otherwise, three trailing comments of a call's arguments, dom116's listed shape 3. Of the 400 mutants, drawn over the 9,990 sites of the ported packages and their tests by the fix's compiler, 306 print Go's output on the host and 26 panic as Go does; the 65 both refuse are each refused at Go's line for Go's reason (rejwhy.sh, every row at the same line); three differ: two by design, the port's arena grow of one element made of none, "append: out of capacity" where Go's append moves the slice, and m0346, the station's cog panicking while main prints, how far main got first the scheduler's, as Go's own twin shows at GOMAXPROCS=4. **A mutant's DIFF where one cog panics while another prints is asked of Go's own twin at GOMAXPROCS above 1: where Go's output varies too, the order is the scheduler's.** On the board, prebuilt by the fix's ogo four at a time in jit/js's slot, 44 min, 32 s a build, at 1.7 GB, 329 of 331 print Go's output; m0015's load failed and, loaded again, printed Go's 235 lines; m0221 is m0346's race again; 305 whole and 25 the same up to a panic, each where Go's twin panics, in the target's words; 24 built to the original's binary, each read: comments, swaps of what nothing orders, two constants nothing reads. Gates, master 4cb905a against the fix: the corpus's C unchanged (1550 programs, 3 new, F1's run cases), the domain programs' alike, of the probes' 14,276 programs the sweep's and the finds' and one renumbered (blank-lit's `var _, _ = &T{}, &T{n: 4}`, the value rendered to ask it); p2-11's and obeam's 13 binaries byte for byte; the suite green; make board 1195 tests, none failed; p2-11's 73 on the board, TestCardRead among them testing. **A failed round: the count is 0, the candidate master on 280e47f.**
**dom131, a village church's bell tower: its clock set by DCF77, a transmitter cog sending each next minute's frame as Mainflingen does and a receiver cog decoding it, its parities and its zone bits, one frame hit by a burst and refused; its schedules RFC 5545 text read by rrule-go in Europe/Vienna -- the Angelus, the hours struck, Sunday Mass, Easter Monday's Mass and the Easter Vigil's Gloria by BYEASTER, the bells silent from Good Friday to the Gloria as EXDATEs of an HOURLY rule by BYEASTER=-2,-1 -- walked from the clock to Easter Monday night across the night of 2027-03-28, when Easter and the change from CET to CEST fall together and 02:00 is not struck; a ringer cog counting each bell's strokes** (2026-12-03, the first round after dom130's silent fault, on master 8bf7fb0, dom130's fix 280e47f and its records, started 00:07 by the cron the user asked for): github.com/teambition/rrule-go v1.8.2's rrule, rruleset, str and util with their tests and examples, over Go 1.27's own time -- time.go, zoneinfo.go, zoneinfo_read.go, format.go and format_rfc3339.go -- its zones read as LoadLocation reads them out of Go's lib/time/zoneinfo.zip cut to seven: the zip's directory, TZif v2, the POSIX rule of each zone's extend string; the first round with a zone of daylight saving time. 92 of rrule-go's 292 tests and 4 examples run, for the board's time and the Hub RAM (TestMaxYear's 8003 years were 36.4 s of the board's 43.4, dom99's rule; the frequency grid's rows but the Yearly one, TestUntil and TestAllWithDefaultUtil, whose slices Go's collector frees as they grow); all 292 matched on the host before the cut. Ported as written but for what the language says otherwise (README): arenas and pools for what Go allocates; rrule-go's Next, a function value an iterator is, an interface; its maps tables; format.go's generic helpers stenciled for string; fmt as strcat; the local zone made once under a lock; and, for the cog's registers, rrule's generate, rebuild and StrToROptionInLocation and time's parse and LoadLocationFromTZData split where the stubs said (dom106's rule), and the tests' 265 sites of "get %v, want %v" routed through one function for each type, printf's expansion at every site the Hub RAM's. Found by the port: F1, LOUD (found/f1-param-64bit-member): rrule-go's `func (set *Set) DTStart(dtstart time.Time)` storing `set.dtstart = dtstart` built on the host and was refused by the target's C compiler, "Expecting identifier after '.'": the backend keeps whole a struct passed by value with a member narrower than a long or an aggregate one, and a parameter of it cannot share its name with any member the function selects (dom72, doc/param-named-like-any-member.c); memberShadowParam receives such a parameter under another name, and its gate asked the narrow members and the aggregates, not a member wider than a long, and time.Time is {wall uint64; ext int64; loc *Location}. In every release checked (v0.50.0, rc.5). Fixed (bfd12c9): the gate asks uint64_t and int64_t; its row (found/.../sweep, a struct of each of 17 member types) refused uint64, int64 and a type defined over each on master and builds them on the fix, each printing Go's line on the board, the other thirteen built by both to one binary. **A gate asking what the backend keeps whole asks the widths on both sides of a long: a member narrower than one was asked, and time.Time's uint64 and int64, wider, were not.** The cell's own fault, the port's (README): each schedule was parsed between a mark and a release of the arenas, its TZID a Location made in them, and the events kept past the release were times in that Location, so the next schedule's parse wrote over their zones and 01:00 printed as CEST. **A release of an arena asks what outlives it of what the walk made: a time holds a pointer to its Location, which Go's collector keeps alive.** The program prints Go's 166 lines on the host and the board, its 92 tests and 4 examples passing, the clock set past the spoiled frame, the hours struck but 02:00 of Easter night, the bells silent until the Gloria, 7.01 s from the load, in 500,056 of the Hub RAM's 524,288 bytes, main's stack 16,908 more, 7,328 to spare; its twin the same three times at GOMAXPROCS=1 and three times under -race, no race; scripts/fmtcmp.sh's check over the 16 files, none laid out otherwise. Of the 400 mutants, drawn over the 7,419 sites of the ported time, rrule-go and its tests by the fix's compiler, 299 print Go's output on the host and 49 panic as Go does; the 49 both refuse are refused at Go's line (rejwhy.sh), but m0338, whose swapped argument line, ending in a comma, joins the next as the left side of its `:=`, refused by Go's checker after the call left above it and by the compiler's grammar as a syntax error; three differ, each by design: Format looping on a layout until Go's append runs the runtime out of memory and the host's is "out of capacity", the port's arena grow of one element made of none, and a String method's panic Go's fmt recovers. On the board, prebuilt by the fix's ogo four at a time in jit/js's slot, 104 min at 1.9 GB, 347 of the 348 (m0332 loops in Go's twin as on the host): 345 print Go's output at 40 s, 298 whole and 47 to the panic in Go's words; m0003, a month of 13 or 14, walks a rule with no UNTIL to rrule-go's year limit and printed Go's 311 lines to the panic loaded again alone, in 80 s (dom78's rule: 28 ms past the original's on the host); m0089, every day of a negative BYMONTHDAY excluded, every such rule walking to the year limit too, printed Go's output to the panic loaded alone with 40 minutes, in 15.5 (its twin 0.4 s on the host, the original's 7 ms); 20 built to the original's binary, each read: swaps of what nothing orders, and code nothing calls. Gates, master 8bf7fb0 against the fix: the corpus's C unchanged but the new run case; of the domain programs eleven whose C receives such a parameter under another name and copies it (80 parameters), nothing else changed, the eight whose binary changed each printing its round's lines on the board, dom116's and dom111's binaries the same; of the probes' 14,298 programs those and F1's; p2-11's and obeam's 13 binaries byte for byte; the suite green; make board 1196 tests, none failed (TestOnBoardSmith/6 skipped, as in dom130's); p2-11's 73 on the board, TestCardRead, TestDiskProgram and TestDiskReadModifyWrite among them testing. dom111 asks a --gostack of master since a46a566 (a goroutine recursing through strconv's NumError.Error, an error's Error calling another's), built with one. **A clean round: the count is 1, the candidate master on bfd12c9.**
**dom132, a sailing yacht's chartplotter on a regatta's leg off Istria: a GPS cog sailing the yacht on the WGS84 ellipsoid to the first mark and bearing away for the second, sending RMC and GGA; the instrument bus's cog, heading, depth, wind and water temperature, one sentence spoiled on the line; an ARPA cog tracking a ferry across the yacht's course, sending TLL; the route read from WPL and RTE text, the distance, bearing and cross-track error to the active mark and its arrival circle by geodesic's Inverse, the ferry's closest point of approach and its alarm, the RMB the autopilot is sent parsed back, the race area on the ellipsoid** (2026-12-04, the second round after dom130's silent fault, on master 1c31042, dom131's fix bfd12c9 and its records, started 00:07 by the cron the user asked for): github.com/tidwall/geodesic v1.52.4 -- Karney's algorithms for geodesics on the ellipsoid, translated from GeographicLib's C, and the spherical ones -- and github.com/adrianmo/go-nmea v1.11.0's parser, sentence, types, tag blocks and 31 of its 87 sentence types, each with its tests; dom93's Go 1.27 strconv carried for ParseFloat and FormatFloat. 52 tests run, geodesic's 3 and go-nmea's 49: the tests of the parser's hooks and of custom parsers left out (closures capturing the test's variables, sentences expected as values in an interface{}), geodesic's test.data cut to 40 of its 5000 inverse records and 4 of its 100 polygons and TestSpherical's million pairs to 20, for the board's time and the Hub RAM; both suites pass whole under Go. Ported as written but for what the language says otherwise (README): arenas, pools and a ring of each sentence type for what Go allocates, an interface holding a pointer; a ParserOption the struct of what its function literal set; the custom parsers a table; fmt as strcat, the time pattern's regexp matched by hand, unicode's IsNumber for Latin-1, a UTC time.Time of the port's; geodesic's `(real)(0.7071)`, Go's real builtin of an untyped constant, float64(...), complex numbers planned for 1.1; TestParser's closures handing back values in an interface{} checks by each value's type; tools/eqgen writing reflect.DeepEqual's equality for each type an assert.Equal compares; tools/fields.py putting back the fields port.py took for top-level names (Checksum, TagBlock, Time, Date, ParsePrefix, CheckCRC), and a variadic parameter's type after `...`. For the cog's registers (dom63's rule): geodesic's GenInverseInt, inverseStart and GenPosition had their locals and the parameters their blocks read moved into a struct and their largest blocks made functions of their own, InverseIterate's call of lambda12 and its tail too, and Parse's switch four functions of eleven cases (dom128's listed shape). For the Hub RAM (586 KB at the first build): 14 sentence types cut, dom93's strconv's float32 parts and NewDecimal's pool cut (every call asks 64 bits), go-nmea's package tables of test cases declared in their tests (a package's initializers are one C frame, 14 KB of main's stack, dom123's). Found by the port: F1, LOUD (found/f1-f64-multiassign-const): geodesic's `sig12, m12x, s12x = 0, 0, 0` of float64s, refused by both C compilers, "incompatible types in assignment": a multiple assignment binds each value to a temporary, and constTmpCType gives a constant's its target's type where the target is a number, asking the integer widths, "float" and "double"; a float64 is cF64 since c9eb76c, the binary64 merge, so an untyped integer constant's temporary was the int its default type is, initialized with the constant's two words. In every release since float64 is binary64 (rc.5 checked; v0.50.0, whose float64 was a float, builds it). Fixed (f0022f7): the gate asks cF64; its row (42 rows: a variable, a field, an element, a pointee and a defined type with seven pairs of values, a typed constant, a float64 beside an int, `:=`, a swap, and the forms beside it) GCC FAIL on master in the 39 of the shape and MATCH on the fix in all, each Go's output on the board; the other twelve places emit.go asks "double" without cF64, read and swept in six shapes (a float slice printed, a division by a float zero, unary signs, conversions to integers, a NaN's self-comparison through a field, compound assignments), each MATCH on the host and the board, their float64 written by the f64 paths before them. **A grep that moves a type to a new spelling is closed by a sweep of the shapes each hit gates, not by the hits it changed: a month after binary64, constTmpCType's "double" stood without cF64, and `a, b = 0, 1` of two float64s built nowhere.** G1, LOUD, listed (found/g1-param-words): a function whose parameters take more than 32 words of the target's -- a float64 two -- crashes the backend: spin2cpp passes a call's arguments in 32 registers (outasm.c's MAX_ARG_REGISTER), GetArgReg says "exceeded arg register limit" and hands back NULL, and the backend dereferences it; ogo calls it a fault of its own and names no function. In every release checked (rc.5). Met in geodesic's lambda12, 35 words: its nine results through pointers went through one struct's address. G2, a false refusal, listed (found/g2-field-funcvalue-keeps): a call through a function value held in a struct's field, handed a local's address, is taken to keep it in the error it returns, though no function the field may hold does; held in a package variable, the same call builds (go-nmea's `p.OnBaseSentence(&s)`). H1, a formatter shape, listed: a var declaration's names continued on the next line, two tabs to gofmt and one to ogo fmt (fmtcmp over the 18 files, e-geodesic.ogo). The cell's own fault, the port's: timeTime.String opened a Builder of the strings arena inside another one open, and the date printed as "2027000405000:05:00" in the twin and the program alike. The program prints Go's 151 lines on the host and the board, its 52 tests passing, the yacht arriving at the first mark and bearing away, the ferry's alarm, the spoiled sentence caught, 6.61 s from the load, in 501,184 of the Hub RAM's 524,288 bytes, main's stack 15,656 more, 7,452 to spare; its twin the same three times at GOMAXPROCS=1 and three times under -race, no race. Of the 400 mutants, drawn over the 6,522 sites of the ported geodesic, go-nmea and their tests by the fix's compiler, 328 print Go's output on the host and 1 panics as Go does; the 71 both refuse are refused at Go's line (rejwhy.sh); none differs. On the board, prebuilt by the fix's ogo four at a time in jit/js's slot, 58.5 min at 1.9 GB, 328 of the 329: 327 print Go's output at 40 s and m0251 to the panic in Go's words, none slow; m0259, the Newton loop's `tripb || !(...)` as `&&`, needs 506 of the cog's 480 registers (InverseIterate 122), ogo's refusal with its advice. 114 built to the original's binary, each read (round/same-binary.txt): 26 inside a `/* */` comment and 23 a comment line swapped with code -- mutate.py left // comments alone and not block ones, which geodesic, translated from C, writes -- 61 keyed fields swapped, 3 swaps of what nothing orders, 1 in code nothing calls. Reading them found the mutator's other half: an apostrophe in a block comment ("Karney's") opened a rune literal to the next apostrophe, and 943 lines of geodesic's code, 20,202 characters, were no mutant's site. mutate.py takes /* */ for a comment now, and a second batch of 100 was drawn from those lines alone (seed 1132, the first 100 of 203 among 1200; tools/round/draw132b.py): 72 print Go's output on the host and 4 panic as Go does; 23 both refuse, at Go's line; m1029, the ellipsoid's flattening 298 where it is 1/298, differs where a position not a number is converted to an int, DIFFERENCES.md's (gc's 386 port answers -2147483648, its arm64 port and OctoGo 0); on the board, prebuilt in 14 min at 2.0 GB, all 76 print Go's output at 40 s, 72 whole and 4 to the panic in Go's words; 5 built to the original's binary, four in code nothing calls (PolygonTestEdge, areareduceB, InverseLine) and one swap of what nothing orders. **A mutator's comment is the language's: a library translated from C writes /* */, and an apostrophe in one hid 943 lines of its code from every mutant while 49 of 400 changed nothing but a comment.** Gates, master 1c31042 against the fix: the corpus's C unchanged but the new run case; no domain program's C but dom132's; of the probes' 14,357 programs dom132's and F1's rows; p2-11's and obeam's 13 binaries byte for byte; the suite green; make board 1197 tests, none failed (TestOnBoardSmith/6 skipped, as in dom131's); p2-11's 73 on the board, TestCardRead, TestDiskProgram and TestDiskReadModifyWrite among them testing. **A clean round: the count is 2, the candidate master on f0022f7.**
**dom133, a quadcopter's flight controller: an X-frame of 620 g on a 250 Hz loop; a plant cog flying the airframe in float32 -- four motors lagging their commands, their thrust falling with the battery, the rigid body's rates by Euler's equations and its attitude in an mgl32 quaternion, drag, the ground -- and answering each motor command with what an MPU-6000, a barometer by the standard atmosphere and the battery read; a radio cog sending the pilot's sticks as SBUS frames, arm, climb, hold, roll, pitch, yaw, one frame spoiled on the line and the link lost with the receiver's failsafe flag; main decoding the frames, estimating the attitude by Mahony's filter and the altitude from the barometer, holding the angles by P and the rates by PID, mixing the motors into DShot throttles at the battery's voltage, and on the lost link levelling, descending at 0.8 m/s, landing and disarming** (2026-12-05, the third round after dom130's silent fault, on master 34675bf, dom132's fix f0022f7 and its records, started 00:07 by the cron the user asked for): github.com/chewxy/math32 v1.12.0 -- Go's math in float32, its portable files and the noasm ones beside its assembly -- with all_test.go, fma_test.go, pow_test.go and export_test.go, and github.com/go-gl/mathgl v1.2.0's mgl32 -- vectors, matrices of every shape to 4x4, quaternions, transforms, projections, shapes -- with its tests; dom93's Go 1.27 strconv, dom92's text/tabwriter, bytes.Buffer, io and utf8 carried, Go 1.27's math/bits functions math32 asks. 138 tests run, math32's 55 and mgl32's 83; both suites pass under Go. Left out: math32_test.go and arch_test.go (go vet's run, the assembly against the Go code); mgl32's MatMxN and VecN over a sync.Pool, with their tests; and, for the Hub RAM (525,264 bytes at the first build), math32's Bessel functions, float32 wrappers of Go's float64 ones whose binary64 code is most of their cost, with their six tests, and dom93's NewDecimal pool. Ported as written but for what the language says otherwise (README): arenas for shapes.go's slices of a run-time size, Rect's literal copied into one, UnProject's errors.New a package variable's, a backing array for TestQuatMatConversion's table; vec_test.go's closures functions of their own, FloatEqualFunc and ClampFunc left out; the matrices' String fmt.Fprintf's %f of a float32 as strconv's 'f' at 32 bits; math32's test tables named like its unexported functions renamed; t.Parallel where it stands; dom88's listed literal method bound first. Found by the port: F1, SILENT (found/f1-f32-untyped-const-level): mgl32's TestQuatNormalize, `mgl32Quat{4.0 / 5.477, ...}`, was written `(4.0 / ogo_nonzero(5.477))`: an untyped constant level dividing by a float constant, where a float32 takes it, not folded but left to C, its divisor under the guard of an integer divisor, which truncated it to 5. `var a float32 = 4.0 / 5.477` was 0.8 for Go's 0.73032683, `7 / 2.0` 3, `2.5 / 0.5` "integer divide by zero", on the host and on the board. Such a level infers its operands' default type, a float64's, cF64 since c9eb76c, where it was "double" before, and emitFloatPrefixFold folded only a "double" or "float" level, and the guard spared only those. F2, LOUD, the same cause: a negated untyped float constant in an initializer, `[]float32{-neg}` of a `const neg = -2.5`, written `--2.5`, a decrement both C compilers refuse; the initializer's spelling of a negated constant asked "double" and "float" too. In every release since float64 is binary64 (rc.5 checked; v0.50.0 right; c9eb76c's parent folds it, c9eb76c does not). Fixed (cbcdc62): such a level, its operands all constants, folds whole as before, the guard asks cF64 too, and so does the initializer's spelling; its row (474: 17 untyped levels by 26 positions, 4 integral levels by 8) 98 DIFFER and 5 GCC FAIL on master and MATCH on the fix but the one Go refuses, its 21 programs on the board Go's output by the fix's ogo, 11 wrong by master's. dom132 had read emit.go's twelve "double" sites without cF64 and swept them in six shapes, each a float64 value's, a division by a float zero and unary signs among them; an untyped float constant, which infers cF64 wherever a float32 takes it, was asked of none. **A sweep of the places a spelling gates asks each place of every value that reaches it under that spelling: dom132 asked emit.go's "double" sites of float64 values, and an untyped float constant meeting a float32, inferred cF64, went through two of them unasked.** F3, SILENT, on the board alone, the backend's (found/f3-reg-struct-array-index): mgl32's TestQuatMulIdentity failed on the board, `i1.V[i]` of `i1 := mgl32Quat{1.0, mgl32Vec3{0, 0, 0}}` read as i1.W. spin2cpp holds a local in registers where its address is never taken, it takes 16 bytes or fewer and its members are all longs or arrays of longs (frontends/common.c's TypeGoesOnStack, the class's longOnly), a member a subregister of its first register; backends/asm/outasm.c's ApplyArrayIndex and OffsetMemory fold the subregister's offset into offval, which only the constant index's path reads, and with a variable index they take the struct's first register and add the index: in C, `s.v[i]` of a local `struct { int w; int v[3]; }` read s.w for s.v[0], and a store wrote over s.w (doc/reg-struct-array-index.c). flexprop 7.6.2's native flexspin and upstream master 29125040 the same; v0.50.0's and rc.5's ogo wrong on the board. Routed around (8af0d86): such a field -- an array of four-byte elements past offset 0 in a struct the backend would hold in registers -- is selected off `(*&s)`, the struct's address taken keeping it in memory (regHeldArrayField); its row (33 rows: reads, stores, compound assignments, ++, swaps, ranges, an argument, a pointer through such an array, floats, ints, bools, pointers, nested, five longs) all Go's output on the host, gcc right, and on the board by the fix, 16 wrong before it. The backend's own fix, the subregister's offset added on the variable index's path, measured natively on upstream master and at ogo's pin with its carried diffs (every reproducer gcc's lines on the board, make test_offline 590 of 590 with and without it, runtests_p2.sh 36 of 36 with it and a new cexec15.c), drafted as a pull request in build/probes/s2c/reg-struct-array-index, carried and posted only on the user's call. **Where the target's compiler keeps a value is a row of every access to it: a local struct of four longs or fewer, its address never taken, lives in the cog's registers, and an array member indexed by a variable was read at the struct's first register.** The program prints Go's 256 lines on the host and the board, its 138 tests passing, the quadcopter climbing, holding, rolling, pitching and yawing, the spoiled frame rejected, the failsafe landing at 9.5 s, 14.22 s from the load, in 510,448 of the Hub RAM's 524,288 bytes, main's stack 9,112 more, 4,732 to spare, built --gostack 512 (the plant's barometer recurses through math32's Pow into Modf on a goroutine); its twin the same three times at GOMAXPROCS=1 and three times under -race, no race; fmtcmp over its 17 files, none laid out otherwise. Of the 400 mutants, drawn over 18,146 sites of math32, mgl32, their tests and the cell by the fix's compiler, 331 print Go's output on the host and 2 panic as Go does; the 59 both refuse are refused at Go's line, each for Go's reason (rejwhy.sh); the 8 that differ print a failing test's matrix, its String out of the tabwriter's pools: Go's fmt recovers the panic and deadlocks at the next String on the arena's lock it left held, OctoGo writes the line to the panic and stops (DIFFERENCES.md's "A panic in a method printf calls ends the program" and "printf writes the line as it formats it"), each Go's output before it. On the board, prebuilt by the fix's ogo four at a time in jit/js's slot, 6 h at 2.4 GB, and each load held 45 s: 326 print Go's output byte for byte and m0019 and m0080 Go's lines to the panic, in the target's words; 5 differ, each host MATCH, each a mutant sending the flight's numbers to NaN and past every range -- the plant's `torque[2] / gyro[2]` and `torque[1] / gyro[1]`, 0/0 at rest (m0101, m0343), math32's Sqrt, Asin and Pow answering NaN (m0114, m0373, m0385) -- where the cell converts a float32 to its sensors' and its motors' integers. Go leaves such a conversion to the implementation, and gc's ports were asked first (dom109's rule): the twins on gc's arm port, under qemu-arm, differ from 386 at the same lines, a NaN's int32 0 for -2147483648, and differ from the board too, in the attitude and the motors. The board's C compiler converts a float32 NaN, +Inf or 1e10 to 2147483647, saturating with a NaN taken for large, so an int16 of one is -1 -- m0101's gyro read -1 at rest and drifted the attitude -- and a uint16 65535. With the cell's four conversions made defined in a copy of each mutant, its twin's alike (a NaN 0, past the range the bound), the 386 and arm ports agree, and every copy prints their output on the host and on the board, whole. The five are DIFFERENCES.md's "A float converted to an integer it does not fit is not gc's value". **A DIFF where gc's ports differ too is asked again with the implementation's choice taken away: the board differed from both ports, and only the conversions made defined, ports and board agreeing, showed nothing else was wrong.** The prebuild was estimated at 75 minutes without a build timed: a build of this program takes four minutes, the largest yet, and --gostack sizes its checks off the listing in rounds of compiles. **A domain program's build time is every mutant's prebuild: one build is timed before the slot is asked for.** 125 built to the original's binary, each read (tools/round/samebin.py, the original's listing and the C's call graph from what it keeps): 108 in code nothing calls, mgl32's shapes beyond what its tests ask (Mat3.Inv and Det, Mat3x4.Mul4, Vec4.Normalize, ...), math32Round and the helper of the TestExp2 math32's own tests comment out; 14 equivalent (Inf of 0, 1 or 2 alike +Inf, Copysign(0, -2) -0, an exponent spelled otherwise, constants of a const block swapped); 1 an unused constant; and 2 the mutator's, a swap of two lines inside math32's /* */ doc comment and one of two alike lines, the program itself: mutate.py's swaps asked only `//` of a line, and a swap's lines are code now and differ. None a dropped change. Gates, master 34675bf against the fix: the corpus's C unchanged but the two new run cases and 19 programs of F3's shape, (*&s) alone (the gate takes package variables and constant indexes too, harmless); of 79 domain programs only dom133's; of the probes' 14,889 programs dom133's own 243 and 7 more of F3's shape, (*&s) alone; p2-11's and obeam's 13 binaries byte for byte; the suite green on its second run, the first failing TestEmitCNestedArrayLit, a golden of F3's shape updated with it; the split built and tested commit by commit; make board 1199 tests, none failed (TestOnBoardSmith/6 skipped, as in dom132's); p2-11's 73 on the board, TestCardRead, TestDiskProgram and TestDiskReadModifyWrite among them testing. #526, the SETQ crash, open and mergeable, no comment or review; F3's backend fix held for the user, its carried diff and the regeneration too. **A failed round: the count is 0, the candidate master on 8af0d86.**
**dom133's backend fix carried, and what measuring it found** (2026-12-05, the user's call after the round: master pushed, F3's fix carried and the five backends regenerated, the pull request opened as spin2cpp#527): the pin with its carried diffs and F3's hunk built 16 of 1740 programs differently, the 15 rows the emitter's workaround leaves untested and the reproducer, and on the board 14 rows printed the host's lines and the reproducer gcc's; one row, i_var_store_el, `var s I` and a loop storing two of its elements, printed `3 0 9 -83710123` where the host prints `3 0 9 0`. The element nothing stored kept what the registers held: a second fault, Z1, of the struct's initialization, in every build. spin2cpp's AddInitializers (functions.c) initializes a local the backend holds in registers member by member, and an array member given a single value -- the 0 of `{0}`, its braces elided, which is how the emitter writes every `var s T` of an aggregate, or the 0 a member past the list's end is given -- was assigned it whole, which writes its first element (doc/reg-struct-zero-init.c; upstream's bytecode backend the same, the cause shared). Its row (sweeps/reg-struct-zero: 12 types by 12 ways, 142 rows): on the board 5 types wrong on master, each a struct leading with an array of two or more four-byte elements, ints, float32s, pointers or one-long structs, declared alone, in a list or in a loop's body; a struct whose array is past offset 0 was right by F3's workaround, which takes its address. In every release (v0.50.0 and rc.5 on the board). Routed around (15ae156): the zero of such a struct is written out with every array member braced (zeroInFull), 23 run cases' C changing in that alone; carried in the backend on the user's call as functions.c.diff's third hunk, a single value for an array a list of one, and the regeneration made with both. **A backend fix is measured by every program it changes, and a program it leaves wrong is asked why: F3's row of a struct declared without a value came out of the fixed backend wrong in its last element, a second fault, the struct's initialization.**
**dom134, an ADS-B ground station: an air cog flying five aircraft for a minute and modulating their frames at 2 MHz among noise -- DF17 identification, airborne position and velocity and TC 28's emergency status, DF11 all-call replies, DF4 with one altitude in Gillham's code, DF5 -- a bit spoiled every 37th frame, two every 53rd, interference every 29th; a demodulator cog finding the preambles and slicing the bits; main checking each frame's parity with the library, fixing a squitter's single bit, decoding the positions by global and local CPR, keeping the traffic and alerting on squawks 7700 and 7600, TC 28's status and two aircraft within 5 NM and 1000 ft** (2026-12-06, the first round after dom133's silent fault, on master a03addf, dom133's records, Z1's emitter fix and the regeneration carrying F3 and Z1 in the backend, started 00:07 by the cron the user asked for): github.com/twuillemin/modes v0.7.0, Mode S and ADS-B decoding -- the downlink formats, the ADS-B messages of versions 0 to 2, the BDS registers they carry, CPR, Gillham altitudes, ACAS resolution advisories -- the closure the ADS-B path reads, 38 packages, with their tests; dom127's head, arenas and pools, Go 1.27's strconv and fmt carried, its cases for the port's 122 defined scalar types. 40 tests run; they pass under Go. Left out: Comm-B's registers and their decoder, which nothing the ADS-B path reads asks; for the Hub RAM (531,172 bytes at the first build), TC 31's operational status, bds65, bds65f and opstat, with their two tests. Ported as written but for what the language says otherwise (README): bds08's AircraftCategory, an interface of four byte types compared with typed constants, holding its pool's one entry of each value; ra's empty struct handed back as an interface one package variable; the threat identities a local's address Go moves to the heap the pools'; CheckCRC's map a slice; printArg's 122 cases split in four for the cog's registers. Found by the port: E2, a refusal with no position (found/e2-embed-predeclared): bitutils' TestGillhamToAltitude, a table of `[]struct{ string; int32 }`, was refused by the emitter with no position, "an embedded field must be a struct type of this package". The checker asks an embedded field what it names in checkStructEmbedNames, which reads a type declaration's struct alone; written out in a variable's declaration, a literal, a signature, an element type or a field, an embedded predeclared type, an undefined name or a qualifier that is no import was asked nothing. And `struct{ any }`, valid Go, was refused with no position declared or written out, in every release: the emitter knew `error` embedded and not `any`. Its row (sweeps/embed-anon: 8 embedded kinds by 12 positions, 96 rows): master 47 MATCH, 1 GCC FAIL, 48 refused, most with no position; fixed (c2417ec: structEmbedNamesResolve, asked in structType of every struct type wherever it is written, unsafe.Pointer in Go's words), 60 MATCH and 36 refused at their lines, the predeclared types specs.go lists. **A check asked of a type where it is declared is asked wherever the type is written: a struct written out in a variable's declaration, a literal, a signature or an element type asked nothing of its embedded fields, and the emitter refused it with no position.** E3, LOUD, found by E2's row (found/e3-anon-type-lit): `&struct{ e error }{}` was C naming an ogo_anonface0 nothing declared, which both C compilers refuse; and so for `any`, an interface written out, `&struct{ f func(int, int) int }{add}` an ogo_functype0. The literal's type is asked first by a pass that forgets what the asking minted (unminted), which truncated the typedef units and forgot the names dom94 taught it, the anonymous structs', and kept the interfaces' and the function types' (anonIfaceNames, funcTypeNames), so the use after it found the name and wrote no typedef. In every release since v0.58.0 (rc.4 and rc.5 checked; v0.57.0 builds it). Fixed (7497d0f): unminted forgets the interfaces, the function types and the result structs it minted, each counter its cache's length; 13 shapes MATCH. **A forgetting written for one cache is asked of every cache that mints: dom94 taught unminted the anonymous structs' and left the interfaces' and the function types', and `&struct{ e error }{}` named a typedef nothing declared.** P1, a false refusal with no position (found/p1-lit-promoted), found asking E2's fields where they are read: a field or a method promoted through an embedded field on a struct literal where it stands, `T{B{7}}.x`, `T{&B{7}}.inc()`, an embedded interface's method, was refused "T{B{7}}.x undefined (type T has no field or method x)" with no position, in every release (v0.50.0 and rc.5 checked). The literal chain's backstop asked the type's own fields and methods, and so did four more sites behind it: the chain's typing, which a declaration and printf read, litMethodMulti, which once the backstop let a method of several results by forwarded it as C no compiler builds, and litMethodHead. Its row (sweeps/lit-promoted: 16 shapes by 8 positions and 10 more, 138 rows): master 1 MATCH and 137 refused; fixed (3eca660: litMethod, the promotion's path and whether a pointer method's receiver goes through an embedded pointer, at the five sites), 133 MATCH, 4 refused at their lines for a view of the literal's storage handed back or kept, and the one Go rejects, a pointer method promoted through a value. On the board, by the fix's ogo, the two rows' 193 programs that compile print Go's output. **A member asked of a literal is asked as a selector finds it: what its embedded fields promote, an interface's methods among them, was no member of `T{B{7}}`, and five sites asked the type's own.** Its neighbours, the heads that are no variable: a call's result, a conversion, a field of a literal, a literal in parentheses, right, dom130's value form beside its listed row among them, `(P{n: 1, mixin: mixin{1}}).Head(b)`, refused in its round and Go's line on the board now; two listed, with no position, in every release: a method on an element of an array or slice literal, `[]B{{7}}[0].get()` (P2), and a promoted method on a literal's address in parentheses, `(&T{B{7}}).get()`, dom130's row (P3). The program prints Go's 161 lines on the host and the board, its 40 tests passing, 1072 bursts in the minute, the emergency, the lost link's 7600 and the proximity alert, 7.21 s from the load, in 509,804 of the Hub RAM's bytes, main's stack 9,176 more, 5,312 to spare; its twin the same three times at GOMAXPROCS=1 and three times under -race, no race; fmtcmp over its 70 sources, none laid out otherwise. Of the 400 mutants, drawn over the 6,184 sites of the port, the cell and the tests, 289 print Go's output on the host and 8 panic as Go does; the 103 both refuse are refused at Go's line (rejwhy134.sh) but m0385, `sq == p.squawk` of a [5]byte and a [4]byte, which the checker leaves to the emitter, refusing it at its line; none differs. On the board the 297 that compile print Go's output, m0318 run again past its time: its air writes a squitter's byte 10 for 11, every one spoiled, and the single-bit fix's 112 tries took the minute to 55 s, cut at 30. Of the 16 the backend built to the original's binary, 15 swap two lines that change nothing -- keyed fields of a literal whose values have no effect, conversions among them, and two statements alike but for their comments -- and m0065 changes a function nothing calls. The fixes' gates against master a03addf: of the corpus none changed but for the three new run cases; the 72 domain programs' C identical; of the 15,290 programs the probes hold, 180 changed, the two rows', dom134's finds and dom130's value form, all that compile printing Go's output on the board; the round's 400 mutants each as master had them, its C byte for byte or its refusal at its line; p2-11's and obeam's 13 binaries identical; the suite and make board (1161 run cases) green, p2-11's 73 tests on the board; each of the three commits built and its tests run on its own. No silent fault, on the host or the board: a clean round, the first after dom133's, and the count 1.
**dom135, a parcel hub's labelling line: main laying out each parcel's label -- Code 128 of the tracking number, a QR, a Data Matrix and an Aztec of the routing record, an EAN-13 where the parcel carries one, a PDF417 for customs -- scaled by barcode.Scale and handed a row at a time to a printer cog driving a 384-dot thermal head whose elements fail open at the ends of their lives; a verifier cog reading the paper back, Code 128 decoded with its check over three scan lines, EAN-13 with its parities and check digit, the QR's format information, the Data Matrix finder and clock, the Aztec bull's-eye and the PDF417 start pattern; a label that does not verify printed again after a head test, shifted clear of the dead elements, or the head replaced** (2026-12-07, the second round after dom133's silent fault, on master d336ea9, dom134's records and a DIFFERENCES.md entry, started 00:07 by the cron the user asked for): github.com/boombuler/barcode v1.1.1 -- its Aztec, Codabar, Code 128, Code 39, Code 93, Data Matrix, EAN, PDF417, QR and 2 of 5 encoders, utils' bit lists, Galois fields and Reed-Solomon coding, the root's color schemes and scaling -- with its tests, 5468 lines of library and 1618 of tests over 12 packages; dom127's head, arenas and pools, strconv's integer formatting, Go 1.27's fmt (its float64 cases left out) and dom129's image/color and geometry carried. 57 tests run; they pass under Go. Adapted first in Go, so that barcode's own tests judge the adaptation (tools/adapt.patch): the schemes' colours held by address; the maps tables, the closures structs with a call, the iterators on goroutines and channels structs with a next method; codabar's regexp a hand check of its language; pdf417's math/big a division of the decimal digits, 200,000 random chunks against big.Int, none differing. Found by the port: F3, SILENT (found/f3-paren-nil), met sweeping F1's row: nil in parentheses, `(nil)`, was no nil to the checker or the emitter, each asking for nil as a sole token (nilOperand and isNilOperand, isNilExpr). `return (nil)` of a slice, a defined slice, an interface or error, and a literal's `(nil)` slice field, were written the integer 0, which gcc refuses and the target's compiler takes: on the board a header's length read 1, an interface was not nil, a positional literal's next field read 0, 10 rows and every one wrong; and Go's rejects `var a [2]int = (nil)`, `var s S = (nil)`, `(nil) == (nil)`, `*(nil)` and `for range (nil)` built, `(nil)()` written `nil();`. In every release (v0.50.0 and rc.5 checked). Its row (sweeps/paren-nil: nil, (nil) and ((nil)) in 15 positions by 7 kinds, 249 rows, and 60 programs Go rejects): master 142 MATCH, 45 GCC FAIL, 62 refused, 54 of the rejects agreeing; fixed (83134bc: unparenOperand in the checker's tests of nil, unparenExpr in the emitter's; 1d86c59: `(nil)()` refused as `nil()` is), 230 MATCH and 19 refused as a bare nil is, the 60 rejects agreeing, the 10 rows Go's output on the board. **A spelling the emitter asks for by its token is asked through parentheses too: nil in parentheses was no nil, and `return (nil)` of a slice wrote an integer for a header, which the target's compiler takes.** F1, LOUD (found/f1-defined-slice-nil-init): `var r L = nil` of a defined slice type was `L r = 0;`, which both C compilers refuse, and so of an alias of []int, of a slice of slices and of a type defined over a defined one, alone, in a list, a group or a block and in a package list, and of a function's list `var x, y []int = nil, nil` written out; in every release. Its row (sweeps/nil-decl, 77 rows): master 49 MATCH, 26 GCC FAIL, each refused by the target's compiler too; fixed (fb3e8ec: nil's zero header where the declaration's type is a slice by its underlying type, in emitVarDeclInit and emitPackageVarList), 77 MATCH. **nil is written as the zero of the type it meets, asked by the type's underlying type: a defined slice type declared nil was `L r = 0;`, a pointer's nil, which no C compiler builds.** P1, a false refusal (found/p1-range-defined-ptr-slice): the value a range clause declares over a defined slice of pointers, `for _, s := range ss` of `type SS []*S`, was no pointer where it was handed on ("cannot use s (a value) as *S value in argument to f"): elemIsPointer read the element off the written type, which a variable of a defined type has none of, while its name was followed through the definition; in every release. Its row (sweeps/range-defined-elem, 160 rows): master 88 MATCH and 72 refused, every defined, aliased and defined-of-defined row; fixed (c73f346: the element read off the definition, varTypeAt and elemTypeOf), 160 MATCH. **An element asked of a variable with no type written is read off the type's definition: a range over a defined slice of pointers declared a value of the element's name, and no pointer.** P3, a false refusal (found/p3-range-conv-view), met by P1's workaround: the value a range clause declares over a conversion of a local slice, `range ([]*S)(states)`, was taken to hold a pointer into the slice's storage, so `r = s; return r.list()` was refused. sliceElemOrigin, what a slice's elements reach, read a name, a literal, an append and a call, and left a conversion undecided, and the range value took the conversion's whole answer, a view of the frame. NOT in a release: v0.50.0 and rc.5 build the reproducer, and git bisect named b0be216, dom127's fix of a local's address kept through a conversion, the first commit after rc.5, which taught the reference rules that a conversion is its operand and left this walk. Its row (sweeps/range-conv-elem, 56 rows): over package storage master 8 MATCH and 20 refused, rc.5 24 and 4; holding a local's address master 28 refused, rc.5 16 MATCH, the silent fault b0be216 fixed, reading right on the host by luck; fixed (76e8452: a conversion to a slice type, in each spelling, its operand's elements), 28 MATCH and 28 refused. **A walk taught a shape is asked of its sibling walks: dom127 taught the reference rules that a conversion is its operand, and sliceElemOrigin, the walk of what a slice's elements reach, took a conversion's whole answer for its elements', refusing what rc.5 built.** And the slip it showed: P3's commit said "in every release", written from the others' checks. **A false refusal is asked of the last release before it is called old: P3 was refused by master and built by rc.5, a regression of the fix of the silent fault beside it, and its row by rc.5's compiler showed both.** P2, a false refusal (found/p2-method-fv-call-multi): a call of the function value a method call returns, of several results, `a, b, c := e.get()(5)` (qr's encodeAuto), was "assignment mismatch: 3 variables but 1 value": exprMethodCall took `e.get()(5)` for the call `e.get()`, its second call unasked, and the method's one result was counted; past the checker the emitter took no such call apart. In every release. Its row (sweeps/method-fv-call, 55 rows, a counter printing the order of the calls): master 20 MATCH and 35 refused; fixed (81bf88e: one call, the last step, in exprMethodCall; the function value bound first in emitDestructure), 55 MATCH. **A method call is one call: a call of what a method's call hands back is a function value's call, and the method's result count was read for it.** F2, LOUD, listed (found/f2-pkg-slice-table-registers), dom109's row met with no call in it: a package array of slice literals, code128's `[107][]bool` and qr's tables, is copied into its variable in the package's initialization from a temporary a row, and from 50 rows the initialization outgrows a cog's registers, "exceeded local register limit" with no function named; the rows are static objects already, and a static table over their backings is a change of the file scope's layout, left for after v1.0.0. Worked around in the port. The program prints Go's 196 lines on the host and the board, its 57 tests passing, twelve parcels, three elements failing, two shifts and a new head, 31.83 s from the load, in 493,696 of the Hub RAM's bytes, main's stack 12,460 more, 18,136 to spare; its twin the same three times at GOMAXPROCS=1 and three times under -race, no race; fmtcmp over its 50 sources, none laid out otherwise. Of the 400 mutants, drawn over 13,416 sites of the port, the cell and the tests, 358 print Go's output on the host and 20 panic as Go does; the 21 both refuse are refused at Go's line (rejwhy135.sh) but m0279 and m0393, a duplicate index in a literal refused with no position, dom108's listed row; m0298 swaps the cell's send and receive, a deadlock Go reports and OctoGo hangs on, DIFFERENCES.md's. On the board the 377 that compile print Go's output, none cut short; m0093 hangs in Go as on the host, `[:n%growBy]` leaving utils' bit list empty and AddBit's loop endless, and was not loaded. Of the 4 the backend built to the original's binary each is equivalent: two constant specs, two keyed fields and two keyed rows swapped, and a deferred call of no arguments moved past a call. The fixes' gates against master d336ea9: of the corpus none changed but for the five new run cases; the 73 domain programs' C identical -- after a first run found six whose C differed by the numbers of temporaries and backings alone, P3's walk typing every value it was asked, which renders it (A walk that answers a question must not change the program): typed only once a conversion's shape is found, the six are master's; of the 15,963 programs the probes hold, 291 changed, every one the round's sweeps and finds, the 550 rows the fixes compile printing Go's output on the board; the round's 400 mutants each as master had them; p2-11's and obeam's 13 binaries identical; the suite green in a clean worktree, `make board`'s 1167 run cases and p2-11's 73 tests on the board; each of the six commits built and its tests run on its own. F3 is a silent fault: the round failed, and the count 0.
**dom136, a hardware wallet's signing core: main the device, its accounts' keys and its own derived from a seed by BLAKE-256; a host cog the wallet software, opening a session by ECDH whose shared secret salts the authenticator of every later request, asking for the accounts' keys and having transactions signed by ECDSA in DER, in the compact form a key is recovered from, and by EC-Schnorr-DCRv0, each signature verified against the key it was given and a transaction changed by one bit verified to fail; the device parsing each transaction and waiting for the user's answer from a button cog debouncing the confirm and reject contacts' bounces** (2026-12-08, the first round after dom135's failed one, on master 05ce9ad, started 00:07 by the cron the user asked for): github.com/decred/dcrd/dcrec/secp256k1/v4 v4.4.1 -- the field and scalar arithmetic modulo p and n, the Jacobian group law, the NAF and endomorphism scalar multiplication, the keys and their encodings, RFC 6979 nonces over HMAC-SHA256, ECDH, and its ecdsa and schnorr packages -- and its blake256 v1.1.0 with the compress package, ported with their tests, 8,367 lines of library and 9,372 of tests over five packages; dom127's head, arenas and pools, strconv, hex, utf8 and Go 1.27's fmt (its float cases left out) and dom122's sha256 carried. 103 tests run; they pass under Go. Adapted first in Go, so that the library's own tests judge the adaptation (tools/adapt.patch): the examples left out, 49 new(T) locals, the tests' loops of 100 and 1024 iterations and the signing tests' 18 vectors cut to what the board's time allows; reduce512's sixteen uint64 terms and reduce385's thirteen handed through an array -- 33 words of parameters crashed the backend, dom132's listed gap met in a real library, and 27 were one register past the cog at the first compile; ecdsa's table of 27 decoded signatures kept as their hex. secp256k1's own tests are some 170 KB of code and strings, and the whole was 590,952 bytes, 66,664 past the Hub RAM: the round's program is the cell and the tests of ecdsa, schnorr, blake256 and compress over the whole library, the mutants drawn from it, and secp256k1's 63 tests over the same library a second program, run as it stands, Go's 94 lines on the host and the board in 35 s. Found by the port: F1, SILENT (found/f1-pkg-lit-array-call-twice): a package variable's literal holding an array a call returns, an element of a slice or a field of a struct, `var blockVecs = []T{{msg: hexToBytes64(...)}, ...}` or `var v = T{"a", arr(1), num(1)}`, made each call twice: bindLitValues bound the calls to temporaries for Go's order, and the fixup copies that fill the elements were rendered by a second pkgInitRender from no bindings, so litFixupCopies made every call again, after the others -- `[]T{{"a", arr(1), 1}, {"b", [4]byte{...}, num(2)}}` called arr, num, arr. Nothing printed it but the bytes arena's high mark, 960 bytes over the twin's: compress's tests decode eleven hex blocks twice. In every release (v0.50.0 and rc.5 checked). Its row (sweep/, 36 rows of twelve literals as package, local and assigned variables, and twelve more): master 11 DIFFER; fixed (119babe: pkgInitRenderFrom hands the copies' render the values' bindings, in pkgInitAssign and emitSliceLitVar), every row Go's output on the host and the 45 it compiles on the board, three refused alike. **What one render binds is read by the next render of the same step: a package literal's values and the copies filling its arrays were two renders, the second from no binding, and every call was made again.** **An arena's high mark is an output: a call made twice that hands back the same value prints nothing else wrong, and the mark stood 960 bytes over Go's.** P2, a false refusal with no position, listed (found/p2-pkg-nested-slice-array-call), met sweeping F1: a slice literal of elements a call fills, nested in a package variable's literal, `var V = Z{[]U{{arr(1)}, {arr(2)}}}`, "a []U literal cannot stand here", the package initializer having no fixup copies for a nested slice's backing; rc.5 the same. P1, a false refusal, listed (found/p1-printf-ptr-array): printf of a pointer to an array or a slice under a verb but %v, `%x` of a *[32]byte (a test's failure message), is refused, where fmt prints '&' and the value under the verb, and a nil one 0 under %x, `%!s(*[4]uint8=<nil>)` under %s; and specs.go's note that %v prints no pointer but a struct's was stale, a pointer to an array printing as Go's (9a34e0c). FMT1, a formatter shape, listed: an import block out of order is left so by `ogo fmt`, which gofmt sorts. And met building the round's program: its build took 206 s, the first compile one register past the cog's 480 -- the three Random tests' bodies, 103 locals each, and reduce385's 27 arg registers -- and the build fell back to plainer C; the bodies made functions and reduce385 adapted, 73 s, and the prebuild of the mutants hours shorter. **A build's time is asked of its first compile: one register past the cog's 480, and the build fell back to plainer C, 206 s where 73 s once the first fitted.** The program prints Go's 98 lines on the host and, F1 fixed, the board, its 40 tests passing, 24 requests, 5 signed and verified, 13 refused, 72 s from the load in 434,724 of the Hub RAM's bytes, built --gostack 3000, the host cog reaching fmt's recursion through the library's error texts; its twin the same three times at GOMAXPROCS=1 and three times under -race, no race. Of the 400 mutants, drawn over 6,660 sites of the port, the cell and the tests (215 in secp256k1, 103 in the tests, 32 in the cell), run by master with F1's fix, 290 print Go's output on the host and 28 panic as Go does; the 81 both refuse are refused at Go's line, 57 in Go's words, 21 a syntax error, 3 in words of their own (a type switch case `+uint32`); m0010 swaps the host cog's receive and send, a deadlock Go reports and OctoGo waits out, DIFFERENCES.md's. On the board those 318 print Go's output, Go's panic included, none cut short, m0010 not loaded, the 23 the backend built to the original's binary among them, each equivalent: 18 keyed fields swapped, at most one a call, two constants of one value, two identical statements whose comments differ, and an index in IsOneBit, which nothing calls. The fix's gates against master 05ce9ad: of the corpus none changed but the new run case; of the domain programs' C, 72 the same and the 4 refused refused alike, dom136's and dom112's changed, F1's, dom112's zoneSOA having made MustNewName twice unseen; of the 16,023 programs the probes hold, 18 changed, each F1's, the rows the fix compiles printing Go's output on the board; the round's 400 mutants each as the round compiled them; p2-11's and obeam's 13 binaries identical; the suite green in a clean worktree, `make board`'s 1168 run cases and p2-11's 73 tests on the board. F1 is a silent fault: the round failed, and the count stays 0.
**dom137, a smart infusion pump's drug library and orders over JSON: a pharmacy cog the hospital's server on the pump's serial line, sending the drug library and then eight orders, each a document in frames of 48 bytes with a Fletcher-16 sum, a frame the line spoils NAKed and sent again; main reading the library as it streams in through a ReaderParser over the line, a drug at a time, its limits in any order, each order taken apart by EachKey, its dose held to the drug's hard and soft limits and the prescriber's override, the rate computed by the drug's unit, each order's status a document made by Set and Delete; and a motor cog stepping the syringe a minute at a time, the line's pressure modelled and one patient's occlusion** (2026-12-09, the first round after dom136's failed one, on master c416791, started 00:07 by the cron the user asked for): github.com/buger/jsonparser v1.6.1 -- Get and its typed getters, ArrayEach, ObjectEach, EachKey, EachKeyErr, ArrayEachErr, Set, Delete, Append, the lenient Config, the compiled paths, the wildcards, the escapes and the ReaderParser -- ported with its tests, 4,487 lines of library and 7,378 of tests in 21 files, and Go 1.27's encoding/json scanner as Valid, which its Set tests ask of what Set hands back; dom127's head, arenas, pools, strconv, utf8 and Go 1.27's fmt and dom130's strings.Reader carried. 132 tests run; they pass under Go. Adapted first in Go, so that the library's own tests judge the adaptation (tools/adapt.patch): the library's walk over an array hands each element to a visitor, a struct with a method of the callback's signature held by an interface, no literal capturing its scope; EachKey's set of the indexes a path asks for a slice, no map; the tables' interface{} values a struct of the kinds they held, an interface holding a pointer here; TestReaderParserLargeFile, 100 MiB through the reader, and the test of encoding/json's Unmarshal left out. Scaled for the Hub RAM: the ReaderParser's read buffer 4 KB, Go's 64 KB, and the 20,000 elements of TestReaderParserArrayEach 2,000, past the buffer still; its readMore grows the buffer where it stands when it is the arena's last allocation, as Go's collector takes back what each growth leaves. The first compile was 102 s and 67 registers past the cog's 480: EachKeyErr's 181, EachKey's 173, three tests' 141, 140 and 129; EachKey and EachKeyErr made a walk's state with a method for each case, the three tests split at a subtest's end, 99 s and 714,896 bytes, 190,608 past the Hub RAM. The harness's boxargs had written each `string(b)` as a copy into the strings' arena, a comparison's operand among them, where gc copies nothing: TestKeyCount's 128 keys against 128 paths took 40 KB of the arena; boxargs leaves a conversion compared with == or != as written where neither side calls, and the arena's mark fell from 43,339 bytes to 6,890. **A harness's rewrite is asked what Go's compiler pays where it rewrites: string(b) compared copies nothing in gc, and boxargs' copy of each took 40 KB of the Hub RAM a port had no room for.** The whole still past the Hub RAM, it is three programs, divided by the Go test file each declaration comes from (tools/split.py over a go/ast map of the test files): the round's, the cell and the 65 tests of fourteen small files, 441,648 bytes; the escapes', the path compiler's, ArrayEachErr's, the wildcards', the Config's and the length's 41 tests, 368,844; parser_test.go's 26, 380,948 -- each Go's output on the host and the board, 212, 149 and 230 lines, 4.2, 3.0 and 3.2 s from the load; the twins the same three times at GOMAXPROCS=1 and three times under -race, no race. Found by the port: F1, SILENT (found/f1-lit-param-scope): a function literal's body was checked in a block of its own below the block declaring its parameters and named results, where a declared function's is checked in that block, so `n, m := two(n)` at the literal's top declared a second n where Go assigns the parameter: the target's compiler took the new C variable over the parameter in silence, and a pointer taken to the parameter before it read the old value, 304 on the board where Go prints 3104; of a named result the C redefined it, which the target's compiler warns about and gcc refuses, or the checker said "declared and not used"; and of nine programs Go rejects, `n := 5`, `var n int`, `const n = 4`, `type n int` over a parameter among them, eight were accepted, five built for the target with no word and printed on the board. Met as the host's C refused jsonparser's tests, whose literals redeclare their err by :=. In every release since function literals (v0.50.0 and rc.5 checked). Its row (found/f1-lit-param-scope, sixteen programs Go builds -- a parameter, a result plain, bare and by values, a nested literal, a header's declaration, a declared function's, a literal capturing a result, a goto past a package function, values reading the parameter, the parameter read later, its address, and the literal a go statement starts, a deferred one, a package variable's and a method's -- and the nine rejects): master builds eight for the target, three wrong on the board, the parameter's address, the go statement's literal and the deferred one, 304, 334 and 445 for Go's 3104, 3034 and 4045, and five more the target's compiler warns about; fixed (b353db6: the body checked in the block of its parameters, checkFuncBody's), the fifteen that compile Go's output on the host and the board, the capture refused by design, the nine refused in Go's words. **A scope one form of function is checked in is asked of every form: a declared function's parameters were of its body's block and a literal's a block above it, so := at the literal's top declared a second variable over a parameter.** P1 and P2, false refusals of one root, listed (found/p1-iface-recv-store, p2-iface-union-contents): a method called through an interface is taken to keep its receiver and what any type implementing the interface keeps of its arguments, so a visitor storing what it is handed into itself, a local of the caller, refused a local buffer handed to the walk, and so did a counter keeping nothing beside a keeper elsewhere ("its parameter 1 is stored where it outlives every frame"); following what an interface holds asks every path an interface call takes, no local fix; in rc.5 and v0.50.0. P3: printf or println of a slice or an array of slices is not printed yet, and was refused with no position; the position fixed (a07cf91), the gap listed. Of the 400 mutants, drawn over the library (208), the tests and the scanner (156) and the cell (36), run by master, 291 print Go's output on the host and 19 panic as Go does; eleven of the 291 run out of time in Go and on the host alike, not loaded. The 88 both refuse are refused at Go's line, but m0097 and m0327, `var err error` moved into the block before, which Go reports first as declared and not used and OctoGo, leaving that unsaid beside other errors, by the uses below, undefined. m0353 moves a printf past a goto, unreachable code, an error here by design. m0083 swaps the pharmacy's last two sends, its totals to main ahead of the line's stop, which main's reader waits for, a deadlock Go reports and OctoGo waits out, DIFFERENCES.md's; its host C built again unbuffered prints Go's 190 lines before the deadlock byte for byte, the round's host output, buffered, lost at the timeout. **A mutant's hang is compared up to where it hangs: the host built unbuffered printed Go's 190 lines before the deadlock, which the shim's buffer had lost at the timeout.** On the board, the prebuild 99 minutes at four builds at a time and the loads beside it in 76 passes, 02:22 to 04:02, the 299 the host ran to the end print Go's output, none cut short. 81 built to the original's binary, each equivalent: 33 change a comment, 1 a constant nothing names, 46 a function nothing calls, program A's tests calling part of the library, and m0145 a method of a type nothing makes, in no method table. The fixes' gates against master c416791: of the corpus none changed but for F1's two new run cases; the 75 domain programs' C the same and the 4 refused refused alike; of the 16,061 programs the probes hold, 22 changed, each the round's own, F1's 21 rows and P3's refusal, the rows the fix compiles printing Go's output on the board; the round's 400 mutants each as master had them, its C byte for byte or its refusal at its line; p2-11's and obeam's 13 binaries identical; the suite green in a clean worktree, `make board`'s 1170 run cases and p2-11's 73 tests on the board; each of the two commits built and its tests run on its own. F1 is a silent fault: the round failed, and the count stays 0.
**dom138, a pharmaceutical QC laboratory's titrator and its GLP reports: a titrator cog the burette and the pH electrode, handed an order, measuring the electrode's drift and dosing the titrant dynamically, large steps where the pH barely moves and small ones near the endpoint, its chemistry a weak acid's in float64 and its titrant not quite the 0.1 M on the bottle; main finding each endpoint at the curve's steepest interval, the titer from three titrations of the reference standard and seven lots of potassium hydrogen phthalate assayed against it and judged, a titration whose electrode drifted invalid; the report written by templates the laboratory configures, parsed by text/template/parse and executed by main's own interpreter over the titrations, three of the users' templates failing to parse, defining a template again or calling a function nobody defined, each into the audit trail; and a printer cog printing the lines main hands it, a header on each page, keeping a CRC-16 of every byte** (2026-12-10, the first round after dom137's failed one, on master bd94747, started 10:26 on the user's word): Go 1.27.4's text/template/parse -- the lexer, the nodes with their String, Copy and writeTo, the parser with its Tree, IsEmptyTree, the comments and the skip of function checks -- ported with its tests, lex_test.go's 5 and parse_test.go's 12; dom127's head, arenas, pools, strconv, utf8 and Go 1.27's fmt, dom108's unicode and Unquote and dom110's TrimLeft and TrimRight carried. Adapted first in Go, so that the package's own tests judge the adaptation: no maps, the trees a parse defines a TreeSet of two slices, the functions a template may call a list of names, the lexer's keywords a switch; no recover, errorf keeping the first error in the Tree and every parsing function returning once one is kept, where Go's panics and recovers, the error's text Go's; no complex numbers, a NumberNode's complex128 two float64s. Two gaps met, each worked around and listed already: an embedded field of a predeclared type, and dom75's per-field marks. The whole is 514,436 bytes of code and data and main's stack of 19,460, 9,608 past the Hub RAM: two programs, divided by the Go file each test comes from, the round's the cell and parse_test.go's 12 tests, 15,750 lines, 463,104 bytes, built in 109 s, and lex_test.go's 5, 14,298 lines, 324,080 bytes -- each Go's output on the host, 251 and 85 lines, its twin the same three times at GOMAXPROCS=1 and three times under -race, no race. Found by the round's program on the board: F1, SILENT (found/f1-hwstack): a call on the P2 keeps its return address in the cog's hardware stack, eight levels, and the backend gives a function a frame, which moves the address to the hub, only where it saves a register across a call, holds a variable on the stack or calls itself by name; the thunk an interface's table holds for a method too big to be inlined into it, a call of the method and a return, has none, and holds a level while the method runs. A recursion through the interface holds one a round, and a chain of such methods behind interfaces of their own one a link: past eight, the oldest return is lost, and the outermost return takes what the bottom level holds -- parse's Copy and String through the Node interface, over pipelines nested in parentheses, returned TestParseCopy into the loop it had left. flexprop#118's nine nested calls, recorded on 2026-10-02 with no generated program known to reach it. In every release since interfaces (v0.50.0 and rc.5 checked on the board). Its row (found/f1-hwstack, ten programs: a recursion through an interface method whose function keeps nothing across the call, through a function value, one of no parameters, a method value, a thunk entered directly and through the interface, a chain of nine decorators behind one interface, of ten behind interfaces of their own, small and too big to inline, and on a goroutine): master wrong on the board in three, two lines of ten and nothing at all; fixed in the build (f1a047a: internal/build/hwstack.go reads the hardware stack off the listing and gives a frame to every frameless function of the program's own with calls on a recursion of the calls known, then to those nearest main or a goroutine's trampoline on each chain past eight levels, `int ogo_frame_; (void)&ogo_frame_;`, 28 bytes of stack while it runs; compiled again with the frames until the listing wants none, five compiles at most), all ten Go's output on the board; the reproducer doc/frameless-calls-nine-deep.c, nine deep printing nothing on the board and eight deep gcc's lines. **A return address the hardware keeps is a resource of the call graph: a thunk with no frame holds one of the cog's eight levels while its method runs, and a recursion through an interface ran past them where a direct one was given a frame.** Of the 84 domain programs 48 build differently, 208 frames in 50: wrapped errors' Error calling the inner Error through the interface, the ported fmt's printArg through handleMethods to String and Error and back to Sprintf, readers over readers, method values, visitors -- cycles of calls known, each a recursion the backend had not framed; 47 print Go's output on the board, and dom98 overflows its goroutine's stack at --gostack 512 by master and rc.5 as by the fix, Go's output at 640 by all three. F2, SILENT, Go's rejects built (found/f2-tswitch-case), met as the mutant m0008, `case +parseIdentifierNode:`, was refused by the emitter with no position: a type switch's binding is declared in each clause, below the operand, and the checker declares it once more in the statement's scope for the unused rule; checkTypeCaseClause looked the operand up from a clause's scope, so where the binding takes the operand's name, `switch n := n.(type)`, Go's idiom, it found the binding, typed by nothing, and asked the clause nothing: a duplicate case, `var t *T = x` or `x == 3` in a clause of several types or the default built, and an impossible case, an undefined type and a method the clause's type lacks reached the emitter, most refused with no position; the init form and a field's the same. In every release (v0.50.0 and rc.5 checked). Its row (six guard forms by 23 clause questions, 124 programs): master builds 21 Go rejects and refuses 24 in the emitter; fixed (f8441fe: the operand read where the statement reads it, typeSwitchGuard.opScope), each refused in Go's words at Go's line. **A name a statement binds for its clauses is asked where the statement reads its operand: a type switch binding the operand's name stood in the scope its clauses read the operand from, and every question of them was asked of a variable typed by nothing.** P1, a false refusal with no position (found/p1-tswitch-paren), met sweeping F2's row: a type switch case in parentheses, `case (*T):`, which the checker reads through them, refused by the emitter; fixed (59bd3f5), a row of dom135's rule; an interface, a type written out and `*(T)` in parentheses refused by the checker at their line, listed. Of the 400 mutants, drawn over 2,356 sites of the port, the cell and the tests (176 in the parser, 132 in the cell, 92 in the tests), run by master with F1's fix, 261 print Go's output on the host and 21 panic as Go does; the 115 both refuse are refused at Go's line but four: m0232, m0286 and m0356 swap two lines of a test table, and Go names a value's type or a missing type in a row where OctoGo names the row's count of values, a line or two above; m0008, F2's and P1's. m0186, m0263 and m0277 print one line more on the host than Go before the same panic: the cell's lines go to the printer cog over a channel, and Go's panic on main ends the program after the printer took the line and before it printed it; Go's own twin at GOMAXPROCS=4 prints the host's output whole in 16, 15 and 18 runs of 20, the scheduler's order. On the board, the prebuild 101 minutes at four builds at a time and the loads beside it, 14:14 to 15:55, of the 281 the host ran to the end, none cut short, 264 print Go's output and 17 differ where the cell races at its end: 13 mutants make the report template fail, and main, writing its AUDIT line to the printer and its arenas' high marks itself, ends without waiting for the printer, whose last two lines and main's four mix by character, Go's own twin dropping the printer's two in 5 runs of 20 at GOMAXPROCS=4; and 4 panic as Go does, the printer's line cut short where the panic stopped its cog, mixed with main's panic message. m0176 runs out of time in Go and on the host alike, not loaded. 11 built to the original's binary, each equivalent: six swap two constants of a group, four two keyed fields with a call at most, one a deferred literal and a call. The fixes' gates: F1's against master bd94747, its C unchanged by construction: TestTarget* frames the three new run cases alone; p2-11's and obeam's 13 binaries identical; the 48 changed domain programs on the board as above; the suite green in a clean worktree, `make board`'s 1173 run cases with no retry, the goroutine case 10 of 10 and p2-11's 73 tests on the board. F2's and P1's against master f1a047a: of the corpus none changed but P1's new run case; the 80 domain programs' C the same and the 4 refused refused alike; of the 16,334 programs the probes hold, 101 changed, each the round's own, F2's 75 rows and P1's 26; the round's 400 mutants each as master had them but m0008, refused at Go's line; p2-11's and obeam's 13 binaries identical; the suite green in a clean worktree, `make board`'s 1174 run cases, one retried and 5 of 5 alone, and p2-11's 73 tests on the board; each of the two commits built and its tests run on its own. F1 and F2 are silent faults: the round failed, and the count stays 0.
**dom139, a building network's tap: a wire cog playing the morning's traffic as Ethernet frames, every header built and checksummed -- the BACnet devices' Who-Is and I-Ams, the BMS polling a meter over Modbus TCP, ARP, DNS, an engineer's laptop scanning the meter's ports and writing its registers, a land attack, a truncated frame, IPv4 fragments and options, an LLDP runt; main running six filters written as BPF, each assembled, disassembled and printed beside its raw instructions, through x/net's virtual machine -- BACnet, Modbus writes found through the TCP header's length in the scratch memory, SYNs, DNS queries, a size check, a land check jumping over X -- five bad filters refused by the assembler or the VM, the size filter as first written by neg failing each frame; flows kept in a table keyed by SipHash, a streaming digest checking each key; alerts for a port scan, a Modbus write by anyone but the engineers and the land frame; and a capture cog keeping a pcap of every frame and its SipHash-128** (2026-12-11, the first round after dom138's failed one, on master 1a489c3, started 00:07 by the user's one-shot cron): golang.org/x/net v0.61.0's bpf -- the instructions with their Assemble, String and GoString, Disassemble, the setter, the virtual machine -- ported with its 65 tests, and github.com/dchest/siphash v1.2.3 -- the generic blocks, Hash, Hash128 and the digests of 64 and 128 bits -- with its 8; dom127's head, arenas, pools, strconv, utf8 and Go 1.27's fmt and dom136's encoding/hex carried. Adapted first in Go, so that the packages' own tests judge the adaptation: an instruction goes into its interface as a pointer, each case and assertion naming *T; %#v a GoString method of each type and the tests' DeepEqual a type switch, there being no reflection; the VM's copy of its filter the arena's; the tests' VM Go's alone, without the kernel's over a socket; siphash's generic files, its assembly left out. An instruction of no fields is the address of its type's one package variable, as Go's allocations of no size share one address. The program, the cell and the 73 tests, 15,360 lines, prints Go's 260 lines on the host and the board, 3.80 s from the load, in 432,120 bytes, built in 85 s; its twin the same three times at GOMAXPROCS=1 and three times under -race, no race. Its first board build was killed at its cap, 900 s: L2, LOUD (found/l2-iface-conv-chain): an interface value viewed as another interface tests which type it holds, once per type that may be in it, and ifaceRebindC wrote the tests as a chain of else if; the backend's dead-register pass, doIsDeadAfter under ReuseLocalRegisters, follows both ways of every conditional jump ahead, eight deep (98% of a profile's 436 s), and stubbing functions out of the C named bpf's TestAsmDisasm (211 s) and TestString (186 s), which view each of the twenty instruction types as an any and as a Stringer. Twenty types viewed ten times in one function were killed at 600 s, ten took 47 s; written as flat tests, a compare and a conditional move each, 0.31 s and 0.22 s, forty types 0.43 s (b10be2d). The same chains in plain C take the backend alone 13.85 s at ten by ten natively (7.6.2), and upstream master 2abc71f9 past 900 s at twenty by ten: listed, with a report drafted and not posted. The other chains the emitter writes, an assertion to an interface, a switch over strings or variables, a type switch's interface case, ten of twenty cases each, build in under a second; a type switch binding a name over pointer types, about 80 cases in one function, runs out of the backend's registers with ogo's advice to split, on master as under the fix, listed (L3). **A build's time is the backend's walk over the jumps the emitter writes: a chain of else-if is a tree to its dead-register pass, eight jumps deep each way, and twenty tests ten times in one function kept the build past ten minutes where flat tests took 0.3 s.** F1, SILENT (found/f1-widen-nil), found reading the rebind while tracing L2: the rebind writes the data word and sets the table only where the source's table names a type, which a nil source's names none of, so an interface stored from a nil interface of another interface type kept the target's old table beside a nil data word: `a = y` of an any holding a pointer and a nil I, or an any given an I a call returns nil, was not nil, on the host and on the board. A declaration was right, its variable declared zero a line above, and so were the rebind's other callers; ifaceStoreC's stores were not. In every release checked (v0.50.0, rc.5). Its row (55 programs, seven nil sources into eight targets): master 24 wrong, a local, a Named, a package variable and a pointee from every source but a conversion, which is already an any; the fix clears the table first, as the store of nil writes both words (ffdc52b), all 55 Go's on the host and the board. **A store writes every word of the value it stores: the rebind of one interface as another set the table only where the source held a type, and a target already holding one kept it beside a nil data word.** **A loud fault's path through the emitter is read for what else it writes: tracing L2's chain asked what a nil source sets, and it set nothing.** L1, LOUD (found/l1-neg-neg-const), met porting bpf's LoadExtension, `Extension(-extOffset + ri.K)` of a `const extOffset = -0x1000` in a literal: a constant there, and in a package variable's value, is written as its value, and emitUnaryKids asked whether a sign's operand begins with the same sign by its first token, a name, so the C said `--4096`, a decrement both C compilers refuse. Its row (twelve positions by six kinds of constant under -c, - -c, +c, -(c) and ^c): master refuses 30 of 72, the untyped, the int32 and the folded constant in every literal and a package variable's value; the operand rendered and asked its first character (a37b58e), all 72 Go's on the host and the board. In every release checked. **A question asked of an operand's first token is asked of the text it renders as: a constant in a literal is written as its value, and a minus before a negative one was a decrement.** P1, a false refusal (found/p1-reassign-spread), met in vm_load_test.go's testDHCPv4, `hb = appendBytes(nil, hb...); return hb`: a variable declared from a local literal keeps that literal's mark whatever is assigned to it, `hb = back[:len(hb)]` among nine shapes; specs.go's rule, the mark on the variable and never cleared, and KNOWN MEANS MUST's: a permission believes no mark, and clearing one is a permission on every path; listed. Of the 400 mutants, drawn over 4,914 sites of the ports, the cell and the tests (127 in siphash, 23 in bpf, 101 in the cell, 149 in the tests), run by master 1a489c3, 338 print Go's output on the host and 2 panic as Go does; the 59 both refuse are refused at Go's line; m0168 sends the cell's stop record past the receive waiting for its answer, and Go reports the deadlock where OctoGo waits, as DIFFERENCES.md says, the host built unbuffered printing Go's 180 lines before it. On the board, the prebuild 104 minutes at four builds at a time and the loads beside it, 02:01 to 03:45, all 340 the host ran to the end print Go's output. 24 built to the original's binary, each equivalent: two keyed fields or two constants given their values swapped. The fixes' gates, the three commits against master 1a489c3: of the corpus 9 run cases' C changed, each by F1's store of the table and L2's flat tests alone, and the 400 seeds' C the same; of the 85 domain programs 45 changed, by the two shapes alone, and the 4 refused refused alike; of the 16,523 programs the probes hold, 228 changed, each by the two shapes or one of the round's own rows, none refused or compiled newly; the 400 mutants unchanged but by the two shapes, the 59 refused at the same line; p2-11's and obeam's 13 binaries identical; the 42 domain programs built to other binaries, Go's output on the board, dom98 at --gostack 640 as dom138's gate found it, dom111 built only with a stack's size, by master as by the fix; the suite green in a clean worktree, `make board`'s 1177 run cases, one retried and 5 of 5 alone, and p2-11's 73 tests on the board; each of the three commits built and its run cases run on its own. F1 is a silent fault: the round failed, and the count stays 0.
**dom140, a data centre's power gateway: a rack cog modelling two PDUs, one on each feed, and a UPS in front of feed A over a morning of seven cycles -- the nightly build late, the backup job, the utility failing (the UPS on battery, PDU B1 dark and its connection reset), an outlet switched off for maintenance, a connection dropped two thirds through a page, a firmware notice whose inline logo runs past the gateway's buffer limit -- each device's status page rendered as its firmware writes it, PDU A1's modern markup with named references, PDU B1's old firmware in capitals with unquoted and repeated attributes, numeric references, a script writing "</TD>" and a textarea of tags, the UPS's definition list of data and meter elements, handed to main as an HTTP/1.0 response in chunks of 1 to 300 bytes; main reading the status line and the headers itself, then tokenizing PDU A1's page by the low-level calls, TagName, TagAttr and Text, each tag by its atom, and PDU B1's and the UPS's as Tokens, parsing the currents in fixed point, totalling each feed, checking each PDU against 80% of its 16 A breaker and the rack's redundancy, raising alarms, writing them as an HTML report with every device-given text escaped and tokenizing it again to check each came back as it went in, and reading B1's notes as a textarea fragment** (2026-12-12, the first round after dom139's failed one, on master 0f8edc3, started on the user's "Please start another round of tests."): golang.org/x/net v0.61.0's html tokenizer -- the Tokenizer with Next, Token, Raw, Text, TagName, TagAttr, Err, Buffered, SetMaxBuf, AllowCDATA, NextIsNotRawText and NewTokenizerFragment, EscapeString and UnescapeString over the 2,231 named character references -- and html/atom ported with their 16 tests (TestHTML5LibTests, which reads html5lib's files, left out); dom138's head, arenas, pools, strconv and utf8 and dom127's Go 1.27 fmt carried. Adapted first in Go, so that the packages' own tests judge the adaptation: the named references two tables sorted by name and searched, there being no maps, and the tokenizer's set of attribute names read so far a scan of the attributes kept; readScript's and readComment's deferred function literals, which capture the tokenizer, deferred methods. The program, the cell and the tests, 15,499 lines, prints Go's 351 lines on the host and the board, 6.81 s from the load, in 350,860 bytes, built in 57 s; its twin the same three times at GOMAXPROCS=1 and three times under -race, no race. F1, SILENT (found/f1-defer-goto), found probing the shape the adaptation left in readScript, a defer ahead of a state machine of gotos: a defer between a label and a goto back to it, `again: defer note(i + 1); i++; if i < n { goto again }`, built, and its call ran once with the last pass's arguments, where Go defers a call every pass: note(3) alone for Go's note(3), note(2) and note(1), on the host and on the board. A defer has one slot of its arguments; the checker refused one inside a for loop by loopDepth and asked nothing of the loop a goto back makes, though specs.go forbids defer in "any dynamically unbounded control flow". In every release (v0.50.0, rc.5). Its row (18 programs: a defer after the label, in an if, a block and a switch, of a method, a value method, a function value and println, between two labels, behind a goto first, in a function literal's own loop, a loop never taken, and the controls before the label, after the goto, past a forward goto and in a literal called by a defer): 12 printed otherwise than Go on master and in both releases; the fix refuses a defer standing between a backward goto's label and the goto in checkGotos, every way back to a statement passing such a goto since a goto may not jump into a block (357c29e), and the controls print Go's output. The neighbour rows were right already: what a goto pass declares again, a variable, a literal's address, a local array's view, a channel or an error kept past the pass, refused since dom71 as its for loop's twin is, a go statement in a goto loop starting four cogs, and a cog spinning on another's flag through a goto loop, on the host and the board. **A rule asked of a for loop is asked of the loop a goto back makes: a defer was refused in one and built in the other, its call run once with the last pass's arguments.** Of the 400 mutants, drawn over 2,334 sites of the ports, the cell and the tests past the generated tables (5 in atom, 4 in entity, 24 in escape, 71 in token, 146 in the cell, 150 in the tests), run by master 0f8edc3, 324 print Go's output on the host and 20 panic as Go does; the 54 both refuse are refused at one of Go's errors; m0061 and m0125 leave the rack cog sending to nobody, and Go reports the deadlock where OctoGo waits, as DIFFERENCES.md says, the host built unbuffered printing Go's 137 lines before it; m0159, m0190 and m0356 loop for ever in Go as on the host, Go's lines up to a stop. On the board, the prebuild 66 minutes at four builds at a time and the loads beside it, all 341 print Go's output. 1 built to the original's binary, equivalent: a defer and a declaration swapped. The fix's gates against master 0f8edc3: the corpus's C the same but the new run case; the 86 domain programs' C the same, the 4 refused refused alike; of the 16,559 programs the probes hold, 28 changed, F1's own rows and 14 of the per-field-marks sweep's rows of a defer in a goto loop, refused by both and now in the defer rule's words, no compiled C changed; the 400 mutants unchanged; p2-11's and obeam's 13 binaries identical; the suite green in a clean worktree, `make board`'s 1178 run cases with no retry, and p2-11's 73 tests on the board. F1 is a silent fault: the round failed, and the count stays 0. dom139's record counted its domains gate's files for programs, 89 and 85 compiled where it had 85 programs and 81 compiled: corrected above.
**dom141, an induction hardening line: two coils commissioned from the mutual inductances of their turns, Maxwell's formula for coaxial loops over the complete elliptic integrals, and the tank's resonance; a plant cog heating a C45 shaft's surface second by second under the inverter's power, the steel's resistivity and permeability through the Curie point, the skin depth, the load's reflected resistance and inductance and the resonance moving with them, MT19937 its noise, and on the quench the depth past Ac3 by erfc's profile inverted through the normal quantile; a tester cog measuring each section and inspecting it for cracks, xoshiro256** seeded by SplitMix64; the controller driving full power, holding near the setpoint, tracking the resonance by the tank's phase and raising alarms; a power dip stopping the plant cog and a new one carrying on from its generator's marshalled state; one shaft read through a pyrometer fogged by the quench's mist; and the shift's statistics -- each station's Cpk and its lower bound, sigma's interval by chi-square's quantiles, Welch's t-test and the F-test, the crack rate's Clopper-Pearson bound and its Beta predictive, the energy per shaft as a gamma fitted by maximum likelihood, the alarms' Poisson bound** (2026-12-13, the first round after dom140's failed one, on master 14cbe34, started 00:07 by the user's one-shot cron): gonum v0.16.0's mathext -- Beta, Lbeta, RegIncBeta, InvRegIncBeta, Digamma, EllipticF and EllipticE by Carlson's forms, CompleteK, CompleteE, CompleteB and CompleteD, NormalQuantile, GammaIncReg and its complement and inverses, MvLgamma, Zeta -- over its internal gonum and cephes packages (Igam, Igamc, IgamI, Incbet, Incbi of 14 gotos, Ndtri, Zeta, the Lanczos sums), mathext/prng's MT19937, MT19937_64, SplitMix64 and the three xoshiro256s with their binary marshalling, and floats/scalar ported with their 29 tests (the Airy function, AMOS over complex128, waiting for 1.1's complex numbers); dom138's head, arenas, pools, strconv and utf8, dom127's Go 1.27 fmt and dom109's math/rand/v2 carried. Adapted first in Go, so that the packages' own tests judge the adaptation: beta_test.go's closures functions of their case; printf's explicit argument indexes sequential arguments; prng's MarshalBinary a view of a local array handed back made a make, and its constructors' local addresses a pool's; the tests' sweeps of a function's domain scaled for the board's time; Incbi's three long expressions taken out into functions of what they read, its gotos as written, its C locals having taken 126 of the cog's registers. The program, the cell and the 29 tests, 13,030 lines, prints Go's 86 lines on the host and the board, 15.6 s from the load, in 384,604 bytes built --gostack 1024 (the plant's printf of an error reaches strconv's NumError, whose Error recurses), the build 21 s; its twin the same three times at GOMAXPROCS=1 and three times under -race, no race. L1, LOUD (found/l1-nil-arg), met writing the cell's `go plantRun(nil)` for a plant starting with no saved state: the go statement stores each argument into the goroutine's slot as it renders, and nil renders as the null pointer, `_ogo_t8->ogo_a0 = 0;` into a slice header, which neither C compiler builds; a deferred function literal's capture of a slice's nil was the same; and `defer f(nil)` of a function, a method, a function value or a variadic's pack for a slice, a pointer, a channel, a function or an unsafe.Pointer parameter was refused, "cannot infer the type of a deferred call argument", the capture asking nil its type. A plain call wrote nil as its parameter's zero all along (emitCallArgs). Its row (340 programs: ten kinds of parameter under go, defer and a plain call, to a function, a method, a literal, a function value, a variadic's pack and its fixed parameter, nil bare and in parentheses; and 45 across a package boundary): master refuses 112 and 21, by gcc or by the emitter, every row of the target's build refused there too, nothing built wrong; in rc.5 the same, and v0.50.0 refused the defers alike. The go statement's store binds a slice's nil as a compound literal of its zero, a deferred call's nil is an inline argument the replay writes as its parameter's nil, a variadic pack's element's as its zero, and emitValueAs writes a slice's nil as its zero (1e94af7): all 340 and 45 Go's lines, and the program as first written Go's 86 on the host and the board. Asked what else the go statement's store writes as it renders, constants of every width and kind to a goroutine's and a deferred call's parameters (60 programs: float64's 1e300 and a third, float32's -3e9 and 2^24+1, uint64's largest, int8's least, strings, defined types) print Go's lines on the host and the board. **An argument's shape is swept under plain, `defer` and `go` as a callee's is: nil at a slice was its parameter's zero in a plain call, 0 in a goroutine's slot, and no type at all to a deferred call's capture.** The port's shapes probed besides, each Go's lines on the host and the board by master: a goto out of a loop back above it or forward past it in every loop form (15 programs, Incbi's), == and != of a struct holding an array, MT19937's [624]uint32 beside its index, in every position (30), and keyed literals leaving fields out sent through channels after full ones (7). Of the 400 mutants, drawn over 6,898 sites of the ports, the cell and the tests past the carried code (149 in mathext, 93 in cephes, 25 in prng, 6 in scalar and floats, 40 in the cell, 87 in the tests), run by master 14cbe34, 319 print Go's output on the host and 18 panic as Go does; the 60 both refuse are refused at Go's line; m0241 and m0242 move a statement of Incbi behind a goto, which Go builds and OctoGo refuses as unreachable code, as DIFFERENCES.md says; m0371 has main wait on the tester before stopping it, and Go reports the deadlock where OctoGo waits, as DIFFERENCES.md says, the host built unbuffered printing Go's 57 lines before it. On the board, the prebuild 70 minutes at four builds at a time and the loads beside it, 00:52 to 02:47, all 337 the host ran to the end print Go's output. 8 built to the original's binary, each equivalent: two keyed fields swapped, or a change in a function nothing calls, which the backend leaves out. The fix's gates against master 14cbe34: the corpus's C the same but the new run case; the 87 domain programs, 83 compiled, their C the same, the 4 refused refused alike; of the 16,678 programs the probes hold, 16 newly built, L1's run case and 15 rows of dom135's sweeps/paren-nil, a deferred call handed nil in parentheses, refused by L1's words before and Go's lines now, no compiled C changed; the 400 mutants unchanged; p2-11's and obeam's 13 binaries identical; the suite green in a clean worktree, `make board`'s 1179 run cases, two loads retried and each case, master's C, 5 of 5 alone, p2-11's 73 tests on the board, and the 112 rows of L1's that master refused Go's lines on the board by the fix. L1 is loud: the round is clean, and the count is 1.
**dom142, a bottling line's servo network: four axes -- the filler's carousel, the capper's turret, the labeller and the infeed conveyor -- on a cyclic fieldbus at 1 ms; a bus master cog timestamping each drive's answer, its processing, the frame's way round the ring, its firmware's jitter by xorshift32 and now and then a retried frame, the capper's drive stalling five times a shift with no frame sent until the stalled one is back, the coordinated omission HdrHistogram corrects, and a welder's noise retrying the labeller's frames for three quarters of a second, the cycles handed to main in batches of 50 as a struct holding a [50][4]uint16; main recording each axis's latency corrected in a dense histogram and raw in a packed one, each cycle's slowest answer in a window of four quarter seconds rotated each quarter, and raising and clearing three alarms -- the window's p99.9 past the servo loop's 2 ms, a quarter's slowest past the drives' 6 ms watchdog, a quarter's median half again past the first full window's; and at the shift's end each axis's percentiles corrected and raw, the line merged, the packed records merged and set against the dense, the capper's buckets past the budget walked by ForEachBucket and a package variable's method value, the slow answers' distribution, the line's table as PercentilesPrint writes it through an io.Writer, and the capper's histogram exported to a SCADA cog with a frame of each axis's p99 in zig-zag varints, validated, imported and answered, two snapshots spoiled on the way refused** (2026-12-15, the second round after dom140's failed one, on master 36a272c, started 00:07 by the user's one-shot cron): github.com/HdrHistogram/hdrhistogram-go v1.4.0's dense Histogram -- recording, corrected recording, merging, the percentile queries singular, as a map and as a slice, the moments, the distributions, PercentilesPrint, Export and Import, Clone, Equals, Reset -- its packed PackedHistogram of counts 1, 2, 4 and 8 bytes wide, widened as they grow, its WindowedHistogram and its zig-zag varints ported with 82 of their tests (the V2 encodings and the log files, zlib, base64, regexp and time, left out with every test needing them); dom138's head, arenas, pools, strconv and utf8 and dom127's Go 1.27 fmt carried. Adapted first in Go, so that the package's own tests judge the adaptation: ValueAtPercentiles' map a PercentileMap over two slices; sort, cmp and slices insertion sorts of the same orders; packed's emit closure and the tests' Shuffle swap functions of what they read; NewWindowed's and the two Clones' local addresses a literal's and new's; unsafe.Sizeof of the two structs Go 386's sizes; the external test package's files the package's own, testify's asserts ifs. For the board's time and its Hub RAM, the tests' million values 10000 with Go's answers at that size written in, each test's histogram ranges the values it records, and 40 tests whose histograms are past the board's arena dropped, each measured; the packed block scans' sums of eight 64-bit counts taken out into functions of the block, ValueAtPercentilesSlice's C locals having taken 148 of the cog's registers. The program, the cell and the 82 tests (39 subtests), 14,414 lines, prints Go's 268 lines on the host and the board, 10.0 s from the load, in 514,412 bytes built --gostack 1800 (the SCADA cog's errors go through fmt.Errorf, whose printing recurses); its twin the same three times at GOMAXPROCS=1 and three times under -race, no race. Its build first took 375 s: the C marked for inlining was 533,832 bytes, past the Hub RAM's 524,288, so compileMarked fell back to the plainer C, and every compile round the stack checks and the goroutines' slots take compiled twice more; the tests' ranges cut to what they record, the cell's histograms to 10 ms, its raw line a packed merge of the four records where it was a fifth dense histogram, and each arena and pool at its measured high, the first compile fitted and the build took 103 s, 0.47 GB, 2 h 23 min of prebuild for the 300 mutants, which at 375 s a build would have taken more than three times as long. **A build's first compile is asked of the Hub RAM as well as of the cog's registers: the C marked for inlining was 533,832 bytes, past the 524,288, every compile round compiled twice more, and the build took 375 s where 103 s once it fitted.** The cell's shapes probed, each Go's lines on the host and the board by master: printf's verbs, widths and flags on values with a String or an Error method (14 lines; %-6v of a slice of Stringers refused, the gap specs.go states), a package variable's method value handed to a callee and the variable assigned again between, in an element, a field, through two calls, under defer and go (11), and a struct holding a two-dimensional array sent by a cog and refilled each time, and a keyed literal leaving it out (21). Of the 400 mutants, drawn over 4,347 sites past the carried code (60 in hdr.go, 63 in the packed histogram, 14 in the zig-zag varints, 7 in the sorts, 26 in the cell, 230 in the tests), run by master 36a272c, 273 print Go's output on the host and 28 panic as Go does, none differ; the 98 both refuse are refused at Go's line; m0399 swaps two argument lines of a printf, which Go builds and OctoGo refuses, `%s` of an int32, as specs.go says and as DIFFERENCES.md's list of what is refused though Go takes it did not (listed there now, 6983226); m0217 turns a binary search's halving into +2 and a test never ends, in Go and on the host, the twin, the host built unbuffered and the board printing the same 68 lines up to the hang. On the board, the prebuild 2 h 23 min at four builds at a time and the loads beside it, 01:22 to 03:45, all 300 the host ran to the end print Go's output, m0350's first load lost to the loader's "timeout waiting for initial checksum" and its second Go's. 13 built to the original's binary, each equivalent: 7 swaps whose order nothing reads, keyed fields of a literal among them, and 6 changes in functions nothing calls; samebin.py had called nine swaps comment changes, a swap removing a line and adding it back, and reads a swap as a REORDER now. m0385, one of the 13, left a statement after a `continue` and built, where specs.go said unreachable code is refused "exactly where go vet reports it". Its row (found/p-unreachable-vet, 28 programs of a statement after what ends the flow, each through go vet and the round's dumpc): OctoGo refuses where vet reports after each of Go's terminating statements -- a return, a goto forward and back, a panic, a for for ever, an empty select, an if-else, a switch with a default and a block that all return -- and nowhere vet does not; after a break or a continue, in a for, a range, a switch, a type switch, a select, labeled and in a bare block (11 programs), vet reports and OctoGo builds, the checker's rule being the specification's terminating statements, which neither is. The 11 print Go's output on the host and the board: no fault, the programs Go's and run as Go's are. specs.go and DIFFERENCES.md say now what is refused (6983226); refusing after a break or a continue too, vet's parity, would refuse programs Go builds, a change the candidate's freeze does not take, left to the user after v1.0. **A rule a note says stands where another tool reports is swept against that tool: vet reports a statement after a break or a continue, which is no terminating statement, and the refusal said to stand "exactly where go vet reports it" let both build.** gate142.sh's mutant check was widened before the round, as asked, to take an ACC/REJ mutant refused again at the same line, gate141 having flagged m0241 and m0242 for want of rc=0, and dry-run (the same refusal at the same line passes, a fix building it is CHANGED); no fix of the compiler, so no gate ran. No silent fault: the round is clean, and the count is 2.
**dom143, a regional train's passenger announcements: the store's clips in a flash of two banks, read by a reader counting its reads and seeks, bank A's with a worn cell in one page; an announcer cog decoding the chime once into a cache and the doors' warning once by ReadAll, mixed down and resampled from 11025 Hz to the DAC's 8000 in float32, opening the reel of the line's station names and playing what main asks for at a gain from the car's noise, 16-bit PCM in 20 ms blocks over a channel to a DAC cog metering each announcement -- its peak, the samples clipped, the RMS, the 50 ms windows past -6 dBFS and a CRC of the PCM -- main receiving the two reports by a select; a name whose page fails its CRC read again from bank B, the reel reopened and bank B used from then on; a request stop passed when nobody asked** (2026-12-15, the third round after dom140's failed one, on master 929c137, started on the user's word): github.com/jfreymuth/oggvorbis v1.0.5 -- the Ogg pages and their CRC, the Reader, ReadAll, GetFormat, GetCommentHeader, GetLength -- over github.com/jfreymuth/vorbis v1.0.2's Vorbis I decoder in float32 -- the three headers, the codebooks' Huffman trees and VQ lookups of types 1 and 2, floors 0 and 1, residues 0 to 2, the inverse coupling, stb_vorbis's IMDCT, the windows and the overlap -- ported with all 9 of their tests, over three clips ffmpeg's libvorbis writes bit-exactly in place of the library's seconds of 44.1 kHz stereo (v1.0.2, not the v1.0.5 oggvorbis asks for, whose codebook keeps a 1 KB table a book, past the Hub RAM for a stereo setup); dom138's head, arenas, pools, strconv and utf8 and dom127's fmt carried, its float32 case put back. Adapted first in Go, so that the packages' own tests judge the adaptation: no recover, readCommentHeader asking each length before it slices; no reflection, a page's header read field by field; lookup type 1's vectors computed where a book is read, its table 54 KB for a stereo setup; the floors' Decode handing back into the channel's floorData; the decoder's buffers made once where Go's makes one a packet. For the cog's registers, imdct split at its five steps and decodePacket's, residue.Decode's and readSetupHeader's parts taken out into functions, their C locals having taken 155, 144, 126 and 122 of the cog's registers. The program, the cell and the 9 tests, 13,961 lines, prints Go's 79 lines on the host and the board, 26.4 s from the load, in 502,528 bytes built --gostack 1800 (the announcer's goroutine recurses through the Ogg reader's Read, reading its source through an io.Reader), the build 58 s; its twin the same three times at GOMAXPROCS=1 and three times under -race, no race. P1, met as the cell's store check handed a local reader's address to GetLength, a false refusal: NextPacket stores an appended slice two pointers past its receiver, which lands where no rule can name, and the summaries keep a receiver's holdings whole, so the source in its other field was kept -- dom75's and dom77's listed row, which the per-field-marks branch refuses too; the cell declares the reader at package scope, as the message says. L1, LOUD (found/l1-header-call-target), met probing the DAC cog's `if inWin++; inWin == meterN` with a call's result where the name stands: a place a call leads to, `pm(1).n`, `*pi(1)`, `ps(1)[0]`, stepped, op-assigned or assigned in an if's, a switch's or a type switch's header, a for's init or post, a list, a receive clause, was refused by the emitter with no position, its target readers reading a chain from a name. Its row (399 programs, a call's result's field, element and dereference, a pointer to an array's element, a slice's element, a function value's and a method's result, in every statement form and header, beside the same shapes through a variable, each printing the calls' order; 105 across a package boundary; 24 storing a local's address through each): master refuses 224 with no position and, P2, a false refusal, 4 in the checker, `lib.PM(1).Wins[2] = 7` "cannot assign to lib.PM", in rc.5 too. The readers read a call where a chain begins now (618b116): 361 and 104 Go's lines on the host, and on the board the 264 programs of the 224 rows master refused, and the 58 controls of L2's and rej5's rows it newly builds, the 38 and 1 left the older gaps, listed -- `*(*p).f` outside a plain statement and a receive into a starred chain, "a dereferenced target with a field or index is not supported yet", with a call or without, and a range target an element or a call's chain -- and every one storing a local's address refused. F1, SILENT (rej, rej2), found asking what Go refuses beside L1's targets across a package boundary, each wrong in one way beside a valid twin: `lib.M.Me(1).wins[0] = 7` built. The export rule was asked one field past another package's name, and of a chain with a call by nothing; of 66 programs, a field, an element, a second field, a pointer, a call and a method's call past another package's variable or function, read, set, stepped and in a header, 31 Go rejects built for the target, and rc.5's and v0.50.0's checkers took them (98db24a, checkQualifiedChainExport, in Go's words). **A rule asked of a chain's first steps is asked of every step: the export rule was asked one field past another package's name, and every longer chain read and wrote another package's unexported fields.** F2, SILENT (rej3, rej4, rej5), what Go refuses where a call leads: `*pi(1) = 1.5`, `(*pm(1)).n = 1.5` and `lib.PM(1).N = 1.5` built for the target and stored 1, on the host and the board, `m.me(1).wins[2] = 1.5` built, `(*pm(1)).n = "x"` went to C, which refused it, and `for sv(1).n = 7; ...` and `for sa(1)[0] = 7; ...`, a call's value no place, built: a target a call leads to was typed by no walk the checks ask, and a for's, an if's and a switch's step asked nothing of the place. Of 389 programs, here and across, 73 Go rejects built or went to C on master and on rc.5, 12 of them for the target, and v0.50.0 took 36 of the 38 in the two sweeps asked of it; the walks type a call's target now, targetTypeNodeCalled beside the written walk, and the headers ask the place (c680f65), every twin built. **A walk that types a target asks every head a chain is read from: the walks typed a call's result where a value is read, and a value stored where a call leads went in unasked, a float truncated into an int.** L2, LOUD (found/l2-string-elem-step), asked beside F2's string rows: a string's byte stepped, incremented or op-assigned, through a field, an element, a pointer in parentheses, a call, in a statement and in a header (672 programs, each beside a []byte twin): master takes 181, each refused by both C compilers, v0.50.0's checker 269; a step asked no place, and `(*ps)[0]` read as the shorthand of a pointer to an array (35345e8). Two of the sweep's controls did not build at first, a string conversion printed and dom130's listed blank list, and were mended before a row was read. **A reject a sweep's compiler takes is asked of both C compilers before it is called silent: dumpc wrote C for 181 of L2's rows, and neither compiler built one.** The cell's float32 shapes probed besides, typed float32 constants of quotients exact and not, products and sums with untyped ones, past 2^24, negated, int16 of a float32 plus or minus a half at the boundaries, a negative int16's bytes through uint16: Go's 46 lines on the host and the board by master. Of the 400 mutants, drawn over 3,207 sites past the carried code (294 in vorbis, 37 in oggvorbis, 38 in the cell, 31 in the tests), run by master 929c137, 275 print Go's output on the host and 59 panic as Go does, and m0122, a capture pattern searched for three bytes, loops for ever in Go and on the host alike; of the 61 both refuse, 60 are refused at Go's line and m0051, two lines of a chain of `&&` swapped, a syntax error both report, Go where its parser meets the `}` and OctoGo at the line the statement goes wrong; m0181, m0271 and m0295 have the DAC cog wait for a block that never comes, and Go reports the deadlock where OctoGo waits, as DIFFERENCES.md says, the host built unbuffered printing Go's lines before it; m0001 made float32 NaNs and printed their bits, and on the host the sign of two of them was the other of Go's, ffc00000 for 7fc00000 and 7fc00000 for ffc00000, the bits of a NaN, which Go leaves to the implementation and gc's ports give differently themselves -- p-nan-sign and p-nan-bits: OctoGo's float64 sets the sign as 386's and amd64's gc do but keeps it under a multiplication by -1, where gc flips it, and a float32 NaN an operation makes is the C compiler's, 0xffc00000 on the host as on 386 and amd64, 0x7ff00000 on the board, a quiet NaN no port of gc makes -- stated in DIFFERENCES.md (2837eeb), and masked the same lines. **A difference stated for one part of a value is asked of the whole: the entry said a float32 NaN's sign was the C compiler's, and the board's NaN was 0x7ff00000, bits no port of gc makes.** On the board, the prebuild 66 minutes at four builds at a time and the loads beside it, 331 of the 334 printed Go's lines. m0018 (`err != nil` to `==` in the Reader's read) recursed for ever, each level allocating from an arena, and panicked of the goroutine's stack where Go's ran out of memory: the board's stack ends before the arena does, as DIFFERENCES.md says. m0074's first load printed a loader's line before Go's, "Warning: Unknown version , assuming CHIP", and its second Go's lines. m0168 turns an addition of the IMDCT into a division, and its samples are NaNs: the board printed a peak, an RMS and a CRC where Go's are 0, pcm's int16 of a NaN being the implementation's (DIFFERENCES.md); with pcm's two conversions made defined in the mutant and its twin alike (guard143.py, dom133's guard for this cell) and the NaNs' bits masked, gc's 386, amd64 and arm print the same lines, arm64 one test line of its fused multiply-add, and the board 386's; m0001 the same, guarded. On the board m0181 and m0295 print Go's lines before the deadlock, and m0271, main taking one of the two reports its select waits for, the announcer's where Go's the DAC's: nothing orders the two sends, Go's twin gave the DAC's first in 40 runs at GOMAXPROCS 1 and 4, its metering of the last block microseconds on the host, and with the DAC's metering slowed by a loop as the board's is, the twin printed the board's whole 26 lines before its deadlock. **A race Go's scheduler always wins one way is asked with the winner slowed: m0271's twin gave the DAC's report first in 40 runs, and with the DAC's metering as slow as the board's printed the board's lines.** 6 built to the original's binary, each equivalent: three swaps of declarations nothing reads between, a swap of two constants, a change in a function nothing calls, and floor0's `q = 1 / 4` to `1 / 3`, two untyped integer divisions, 0 alike, the library's own bug. The fixes' gates against master 929c137: the corpus's C the same but L1's run case and DIFFERENCES.md's NaN entry; the 89 domain programs, 85 compiled, their C the same, the 4 refused refused alike; of the 19,698 programs the probes hold, 838 differ, every one in dom143's sweeps, each as Go has it; the 400 mutants unchanged; p2-11's and obeam's 13 binaries identical; the suite green in a clean worktree at 145c819, which is 2837eeb before the amendment of DIFFERENCES.md's prose, and DIFFERENCES.md's tests at 2837eeb, `make board`'s 1181 run cases, two loads retried and each case, master's C, 5 of 5 alone, and p2-11's 73 tests on the board. F1 and F2 are silent: the round FAILED, and the count goes back to 0.
**dom144, a delivery truck's tachograph and its depot: the sensor cog driving the week's plan, the recorder cog keeping each day as a record and compressing it at midnight as an xz file, LZMA at lc=0 lp=2, into a mass memory of 5 KB; the depot configuring the unit by a raw .lzma file of key=value lines, downloading each day over a line that spoils Friday's first try, and checking the record against the EU's rules of driving and rest; a roadside control reading Friday to Sunday as one file of three streams** (2026-12-15, the first round after dom143's failed one, on master 486c1f6, started on the user's word): github.com/ulikunitz/xz v0.5.18 -- the xz container, its headers, blocks, index and records, the CRC-32, CRC-64 and SHA-256 checks, several streams and their padding, the Reader and the Writer -- lzma's LZMA and LZMA2 codecs -- the range coder, the literal, length and distance codecs, the dictionaries, the hash table and binary tree matchers, the raw header, LZMA2's chunks -- and internal/hash's rolling hashes, ported with their tests, 81 of them; dom143's base carried, and io's, bufio's, hash's, crc32's, crc64's, sha256's and hex's parts each from the round that ported it last, fmt's floats cut for the Hub RAM. Adapted first in Go: an LZMA operation a struct of a literal and a match, the binary tree's iterators one struct, no maps, the tests' files Go byte arrays and their data scaled for the Hub RAM; a local bytes.Buffer whose address a writer keeps a pool's, as gc moves it to the heap (heapbufs.py). The program, the cell and 15 tests, 20,872 lines (xzt, lzma1 and lzma2 the other 58 tests, big 8 on the host), prints Go's 142 lines on the host and the board, 10.2 s from the load; its twin the same three times at GOMAXPROCS=1 and three times under -race, no race. P1, met porting xz's tests, a false refusal, listed: a method called on a local holding a composite literal, `h := H{fs: []F{...}}; data := h.Bytes()`, has its result taken to hold the literal whatever it returns, dom125's holder rule through a struct value holding a slice literal. F1, SILENT (found/f1-gostack-iface), met building the program: at --gostack 1900 it built, and on the board a cog panicked "send on closed channel" where Go and the host printed the week. The build held a --gostack slot to its goroutine's chains of direct calls alone (goNeed.atLeast, dom55's), and the recorder's deep frames are behind calls through interfaces: a call through a register added nothing to the floor, where the size of a slot the build chooses read every call through a register. Of twelve rows -- an interface, a function value, a method value, a table of functions, a recursion through an interface, through a thunk, through a method promoted from an embedded interface, main recursing so -- master printed nothing in eight and main's "start" twice, rc.5 the same where asked, and v0.50.0 Go's lines. The floor reads each call through a register at the shallowest function it may reach now, and a slot is held to what its goroutine needs by the listing until a check of its recursion takes over, each call through a register at the deepest it may reach; a thunk dispatching through a table, on a recursion, is given a check of its own where the build asks (779933d). **A bound kept in two places is asked in both: a goroutine's slot was sized by every call through a register, and the floor a --gostack slot is held to read direct calls alone, so a goroutine whose deep frames were behind interfaces ran over the next slot.** And the fix's own build of the program, at the 2400 longs it took, panicked "goroutine stack overflow" on the board at the check of an interface's thunk deep in the recorder's chain: a check at a recursion's entry asks for its margin past its frame -- the deepest the function may go before the next check, a call through a register reaching the deepest function it may -- and the hold, main's since 2026-10-18 and the goroutine's, charged the function its frame alone. r13, a goroutine's recursion whose end may call a method of 400 longs and calls one of 1, and r14, main the same with its Hub RAM filled to the build's need, panicked by 779933d and by rc.5, a loud fault in every release since the checks; a checked function is charged its frame and its margin now, both rows refused, each at the size it asks Go's lines (39b48bd), and DIFFERENCES.md, the README and specs.go say what a check keeps free, so a recursion has less than the whole stack by the deepest a function may go before the next check. **A hold is charged what the check it hands over to asks: a recursion's check asks for its margin past its frame, and a stack held to the frame alone panicked at its first check where the build said it fit.** The recorder needs 2653 longs; the program is built at 2700, 510,128 bytes. Of the 400 mutants, drawn over 4,477 sites (251 in the library, 72 in the cell, 77 in the tests), run by master 486c1f6's dumpc, 249 print Go's output on the host and 25 panic as Go does, m0192 among them looping for ever in Go and on the host alike; the 123 both refuse are refused at Go's line; m0073 deadlocks, Go reporting it and OctoGo waiting, the host unbuffered and the board printing Go's 25 lines before it; m0355 makes the encoder's distances an array of no elements, `append: out of capacity` on the host after Go's 24 lines where Go grows the slice, and refused for the target by the backend's warning of a literal's trailing field of no bytes, dom113's listed row; m0388 puts a printf past a goto, the stated refusal of unreachable code. On the board, prebuilt by 39b48bd in 106 minutes and loaded beside it, 273 of 273 printed Go's lines; 27 built to the original's binary, 19 in functions nothing reached from main calls and 8 reorders of no effect. The fixes' gates, the build's and not dumpc's: make test green on each, p2-11's and obeam's 13 binaries identical by each, `make board`'s 1181 run cases and p2-11's 73 tests on the board by 779933d, xzt, lzma1 and lzma2 by 39b48bd 224 bytes larger, F1's thunk checks, each its go.out on the board. F1 is silent: the round FAILED, and the count stays 0.
**dom145, an orchard's harvest robots: a scout cog flying the orchard's 192 trees in a Hilbert curve's order, the trees sorted by their cell's place on a curve of order 4 against a sweep by rows, r3's box a geofence, and sending each tree's spectrum; main grading it by a vote of its three nearest of 24 reference spectra in a vantage point tree, and putting the ripe trees in a k-d tree of its own type; six robots, their motors a cog, each seeking its nearest free tree by the k-d tree's NearestSet, Barnes-Hut's plane each second repelling them from each other; stat's mean and variance of the shift** (2026-12-15/16, the first round after dom144's failed one, on master fb218de, started on the user's word): gonum v0.16.0's spatial packages -- r2's and r3's vectors, boxes and triangles, the k-d tree with its Points and Plane, its medians and its NKeeper and DistKeeper over a typed container/heap, the vantage point tree, Barnes-Hut's plane, the Hilbert curves of two to four dimensions -- and stat's Mean and Variance and floats/scalar, ported with their tests, 3,015 lines of library and 3,739 of tests, 69 tests and 3 examples; dom138's base, dom127's fmt, dom96's math/rand/v2, dom109's and dom96's bits and dom131's sort carried. Adapted first in Go: r3's Rotation and Mat and barneshut3 cut; the panics a recover caught returned as errors all the way up; a Point into a Comparable and a particle into a Particle2 by their addresses; container/heap typed; the tests' maps sorted lists, their closures functions of what they read, their sets scaled for the Hub RAM and the board's float64. dom126's listed N1, a statement opening with a composite literal, was met again in curve's `swap{0, 1}.do(n, v)`, and the literal put in parentheses. The board's first build of one program of every test was refused for the cog's registers with no function named: regfind.py found no function past the cog alone, the sum was. The largest tests split, the C was 658,144 bytes, 133,856 past the Hub RAM, and the tests went into three programs. main, the cell and vptree's and barneshut's tests, 17,233 lines, prints Go's 101 lines on the host and the board, 45.8 s from the load, in 464,312 bytes built --gostack 2000 (the scout's chain into fmt's recursion), 87 s a build; geom (r2, r3, curve) and kd (kdtree) print Go's 163 and 55 lines. The twin printed the same three times at GOMAXPROCS=1 and three times under -race, no race. Of the 400 mutants, drawn over 2,784 sites (203 in the library, 56 in the cell, 141 in barneshut's and vptree's tests), run by master fb218de's dumpc, 280 print Go's output on the host and 44 panic as Go does, none differ. Of the 76 both refuse, 71 are refused at Go's line, 4 at a duplicate index in a literal with no position, dom108's listed row, and m0101, a defined array type of three elements made two, at the tests' literals where Go names the library's `t[2]` first: asked alone, a constant index past a defined array's end is refused at Go's line by the emitter, which the checker's refusals of the literals kept from running (found/p-defarr-index). On the board, prebuilt by fb218de in 110 minutes at four at a time and loaded beside the prebuild, 00:30 to 04:40, 323 of 324 print Go's output. m0057 makes r2Add's `+` a `/`, so the robots' Y is NaN and Barnes-Hut's insert and passDown recurse into one quadrant, a tile each level. Go panics "out of memory" when the pool's 223 tiles are spent; the board panics "goroutine stack overflow" first, Go's 48 lines before it the same. 224 levels at 492 bytes a level are 110 KB, against the 51 KB of main's stack the build leaves spare: DIFFERENCES.md's "A recursion stops at the end of its stack", as dom143's m0018 was. **A depth read off Go's trace counts the frames it elides: m0057's showed 46 levels of a recursion and "...356 frames elided...", 224 levels in all, and read at the 46 shown, the board's overflow looked like a check firing with more than half main's stack free.** 72 built to the original's binary, each equivalent: 56 in functions nothing main runs calls, the cell's k-d tree being unbounded and asked NearestSet alone, and 16 reorders of no effect. No silent fault: the round is clean, and the count is 1.
**dom146, a brewery's fermentation cellar: three tanks on a controllers' cog speaking MessagePack-RPC over msgp's generated tuples -- a batch, a setpoint ramped, a tick, a status, and the requests a controller must refuse -- a logger's cog reading Fluentd forward messages by msgp's stream Reader, a chiller down for fourteen hours and a tank past its yeast's limit, the batches read back and compared byte for byte, the lab's record as JSON** (2026-12-16, the second round after dom144's failed one, on master 5fe3138, started on the user's word): github.com/tinylib/msgp v1.6.5's runtime package -- the Reader and the Writer, the appenders and the readers of byte slices, Number, Raw, the extensions and their registry, the errors, the JSON transcoder, the edit functions -- github.com/philhofer/fwd v1.2.1's buffered Reader and Writer, and the code msgp's own generator writes for the cell's types with the tests it writes, ported with their tests, 133 of them; dom138's base carried, dom127's fmt, dom125's cut of time with Truncate and Duration's JSON beside it. Adapted first in Go: msgp's pools gone, what needs reflect, maps of interfaces, complex numbers or encoding/json cut, every error type a pointer, the tests' times fixed and their random numbers one seeded source, the 32-bit lengths' payloads cut from 65,635 bytes to 6,000, still past the Reader's buffer. Five programs, main the cell and brew's tests (29,221 lines, 511,180 bytes on the board at --gostack 1600, the controllers' cog recursing through msgpSkipDepth), fwd, msgp, msgp2 and msgp3 (msgp's tests split by their files for the Hub RAM, brew's methods emptied and the cell's functions and buffers cut in all but main), print Go's lines on the host and the board; the twin the same three times at GOMAXPROCS=1 and three times under -race, no race. msgp first stopped "goroutine stack overflow" on the board at TestReadIntfRecursion, an honest end of main's stack (DIFFERENCES.md's "A recursion stops at the end of its stack"): 128 nested maps under msgp's recursionLimit of 64, rwMap's frame 680 bytes beside rwNext's 84 a level, about 49 KB, and main had 26 KB, then 40 KB once the cell's 7 KB of buffers, which the backend keeps in a program that never runs the cell, were cut; the two recursion tests are msgp3's. G1, met porting brew's types, a loud gap, listed: a struct field's tag, `msg:"tank"`, is no part of the grammar, a syntax error. N1, met porting msgp's tests, a false refusal (found/n1-append-addr): `append(all, &x)` of an int, an int64, a byte, a string, a float64 or a bool into a []any or any interface slice was refused "cannot use &x (int) as any value in append": checkAppendValues asked exprType, which answers an address with its pointee's Kind, where every other value going into an interface is asked isAddrOperand first; of 144 rows, 21 valid ones refused on master, none under the fix (fee022a). **An operand asked of append is asked as every other value going into an interface is: exprType answers an address with its pointee's Kind, and append alone took &x of an int for an int.** F1, SILENT (found/f1-empty-rebind), met running N1's sweep once its rows built: `var p P = &x` of a `type P interface{}` handed to a function of an any printed "other" where Go's type switch found *int, %T `<nil>`, an assertion false. ifaceRebindC chose the target's table among ifaceImplementors, the program's named types, which a *int, a **int, a *[2]int or a pointer to a slice has none of, and gave the any p's data word and no table; and `case any:` or `.(any)` of any interface, whose test is `.vt != 0`, listed no candidate, nil for a *S as well. 258 of 484 rows (11 kinds of pointee by six pairs of interfaces by eleven forms) printed otherwise than Go on master and in rc.5; a view between two empty interfaces is a helper minted after the last body now, mapping each table the program makes for the source to the target's (a4ea6f5). **A table chosen among the program's named types is asked of every type a value can hold: a *int has no name of the program's, and an empty interface viewed as another held nothing.** L1, a loud fault (found/l1-c-lines), met building the round's own program and fwd's: every program whose C runs past line 32,767 was refused as "a fault of ogo's", mcpp warning "Line number 32768 got beyond range" at C90's limit, which it counts to warn and to give #line and __LINE__, and ogo's C has neither; in every release since the backend's warnings failed a build, v0.49.0. The build drops that warning, its source line and an empty heading (dropLineLimit, 29f1d6c). **A limit of the C the backend reads is asked of a program of size: mcpp warns at its first line past C90's 32,767, and every program whose C ran past was refused as a fault of ogo's.** G2 and F2, met sweeping the row of `case *error:`, which F1's sweep left refused (found/g2-case-ptr): a case of a pointer to an interface, `case *I:`, was taken for the interface I: caseTypeC asked caseIfaceC first, and the table a *I is held under is I's own C name, which the switch read as a case naming I, so a *I went to the default and a *D implementing I to the *I clause; and `case *I:` or `v.(*I)` under an interface asking for a method, impossible in Go, built, the checker's "interface to interface, which the emitter reports for now". 45 rows (I, an empty E, an alias of an interface written out, error and any, by a case alone, unbound, in a list, before and after `case I:`, its pointee read, an assertion with its ok, and Go's rejects): on master and rc.5 12 printed otherwise than Go, 3 of Go's rejects built, 17 valid rows were refused, `case *error:` and `case *any:` with no position; all 35 valid rows print Go's output under the fix and the 10 rejects are refused, `*lib.I` across a package the same (25c9cb0). **A name a lowering gives one shape is asked of every shape it names: the table a *I is held under is named I, and a case of *I was read as a case of the interface.** G2's rest is listed: `case *chan int:` and a case of a pointer to an interface written out, refused with a position, the assertions building. Of 400 mutants on the host, by master's compiler (5fe3138): 251 print Go's output, 43 Go's panic, 102 are refused at the line Go refuses (53 an error compared by an order, 22 a signature's star made another operator, 16 a name used before a swapped declaration), and 4 differ, each a deadlock Go reports and OctoGo waits on (DIFFERENCES.md): a round trip's receive before its send, the controllers' return before their answer to the shutdown, the shutdown before the batches' report, and the shutdown test `==` made `<`; built with OGO_UNBUFFERED, each prints Go's lines before "all goroutines are asleep" (31, 109, 39 and 40), then waits. On the board, prebuilt by 5fe3138 in 178 minutes at four at a time and loaded beside the prebuild, 19:01 to 22:00, 293 of 294 print Go's output; the four deadlocks print Go's lines before it and wait. m0249 swaps `b, _ = nt.MarshalMsg(bcReqBuf[:0])` past the send of the tick request before it, so main writes a notification into the buffer the controllers' cog reads the request out of, a race of the mutant's own (the twin under -race: DATA RACE between bcControllers' read and MarshalMsg's write); the board printed Go's first 39 lines and "out of memory: msgpArrayError" where Go prints four more and "out of memory: bytes". Go wins the race one way, the controllers first, in six runs at GOMAXPROCS 1 and 4. Slowed each way, it printed two outputs more, neither the board's: main slowed, Go's; the controllers slowed, the notification read whole and the program run to its end. The board's was the interleaving between: main's header byte written first, 0x93, an array of three, and the rest after the controllers had read, so the request decoder asked four and was given three, an ArrayError the original never makes and its pool has none of; a twin written so prints the board's lines and panic. **A race slowed both ways is asked of the interleavings between: main's write and the controllers' read, each whole in its order, printed two outputs more, and the board's was the header written before the read and the rest after.** 24 built to the original's binary, each a swap of no effect. Two silent faults, F1 and F2, both in rc.5: the round failed, and the count stays 0.
**dom147, an airport's baggage handling system: the PLCs' software distributed through a checksum database as Go's modules are -- each release of the sorter's and the screening line's programs hashed by dirhash's Hash1, its go.sum lines appended to a transparency log, the log's tree heads signed in Ed25519 notes, and each PLC on its cog checking an offer's note, its record's inclusion proof, the tree's consistency with the last it saw and the files' hash, a spoiled file, a prerelease, a vendor's key, a rollback and a forked log refused** (2026-12-17, the first round after dom146's failed one, on master 55c69d2, started on the user's word): golang.org/x/mod v0.44.0's semver, module with pseudo.go, sumdb/tlog, sumdb/note and sumdb/dirhash ported with their tests, 46 of them; dom146's base carried, dom127's fmt, dom110's base64, dom144's SHA-256, dom108's sort and path.Match, Go 1.27's unicode and time cut, dom79's ref10 Ed25519 and SHA-512 under Go's API. Adapted first in Go: the generic sorts sort's, CheckPath's deferred literal a deferred function handed path and &err, pseudo.go's regexp matched by hand and its timestamp read field by field (checked against time.Parse over 2,000,000 strings), the maps lists, note's verifiers holding their keys; tileHashReader.ReadHashes, note.Open and the long tests split in Go for the cog's registers. Four programs, main the cell and dirhash's test (25,980 lines, 512,372 bytes on the board at --gostack 2160, the PLCs' cogs reaching fmt's recursion through the errors' Error methods), mod, tlog and note, print Go's lines on the host and the board; the twin the same three times at GOMAXPROCS=1 and three times under -race, no race once the PLCs' verifiers were made on main before the cogs start. The whole was 2.09 times the Hub RAM; split in four, and the arenas rewound where Go's collector takes back what a pass made. TestTree's first rewind freed 389 of its 1,778 hashes: tlogTreeTiles kept each tile's data in the map, made after the mark, above the hashes ReadTileData read, and pinned them; the map, its tiles' data, the storage and the trees given their room before the loop, its peak fell under TestTileHashReader's. **A rewind of an arena asks what the pass keeps past its mark: TestTree's tile map kept its tiles' data above what ReadTileData read, and the rewind freed 389 of 1,778 hashes until the map and its data had their room before the loop.** F1, SILENT (found/f1-hidden-result), met in the host's high marks against the twin's: the pool of module.InvalidPathError stood at 120 where Go's made 200, 80 errors module.CheckPath wraps handed back unwrapped. x/mod's tests passed on the host: they ask that CheckPath fails, not how. `if err := checkElem(...); err != nil { return err }` under `defer wrapPathErr(path, &err)` stored the result by its name, `err = err;`, which C reads as the inner variable both sides: the deferred call changed a result still nil, and the function handed back the inner one. **A pool's high mark is an output where the tests ask only that a call fails: x/mod's tests passed on the host, and the pool of InvalidPathError stood at 120 where Go's made 200, 80 errors a deferred call wraps handed back unwrapped.** 293 rows (nine kinds of result by ten forms that hide one, pairs, a forwarded call, a literal's result, controls, bare returns): master 135 printed otherwise than Go, 22 of Go's rejects built (F2), 21 refused, 40 no build on the host (L1); rc.5 the same row for row. The emitter records per block the names a declaration hides, and a hidden result is written through a pointer to it (b0926f9). **A store the C writes by a Go name is asked what C's scope makes of the name: a return under `defer wrap(&err)` was `err = err;`, and C read both sides as the variable an if's header declared.** F2, SILENT, read off the checker for F1's row: a bare return where a variable, a constant or a type hides a named result, which gc refuses ("result parameter err not in scope at return"), built, handing back the inner variable; refused as gc refuses it, the inner declaration named (b0926f9). L1, a loud host fault (found/l1-select-end), met in F1's rows: a function ending in a select every clause of which ends it, a terminating statement to Go, no build under gcc -Werror, "control reaches end of non-void function"; 15 of 22 rows on master and rc.5, none under the fix, the target's binaries the same (a270b17). Listed: L2, an element of an array type through a dereference in parentheses, `return (*t)[i]`, refused with no position, 78 of 240 rows; N1, `defer pc.wrap()` of a struct holding a result's address, dom75's row; P1, a named slice result once a view of a local refused hidden or not; L3, ref10's tmp2, an array only written by element, unused in the host's C, dom79's; and dom126's row met again, `defer pathCheck{path, &err}.wrap()` a syntax error. Of 400 mutants on the host, by a270b17's compiler: 252 print Go's output, 87 Go's panic, 56 are refused, 55 at the line Go refuses and m0047 a syntax error of the same two swapped lines at another token (15 an error compared by an order, 13 a signature's star made another operator, 11 a name used before a swapped declaration), and 5 differ: three recursions without end, tlog's proof bounds changed, which Go stops at "stack overflow", and two deadlocks Go reports and OctoGo waits on; built with OGO_UNBUFFERED, each prints Go's lines before Go's fatal error (8, 8, 19, 32, 10), the recursions then segfaulting, the host's C having no stack check. On the board, prebuilt by a270b17 in 167 minutes at four at a time and loaded beside the prebuild, 338 of 338 print Go's output; the five print Go's lines before its fatal error, the recursions then "goroutine stack overflow", main's check at the recursion's entry, and the deadlocks wait. 8 built to the original's binary, each a swap of no effect. Two silent faults, F1 and F2, both in rc.5: the round failed, and the count stays 0.
**dom148, a land border crossing's e-gates: a coach's travellers laying their passports on a gate's document reader, a cog reading the chip's DG1 and DG11; the gate's controller on main comparing the chip's name by a key -- ill-formed bytes replaced, NFKD, the nonspacing marks removed, the widths folded, upper case, NFC -- with the MRZ's as ICAO 9303 transliterates it, with the coach operator's manifest, typed fullwidth off a Japanese keyboard, decomposed, one byte spoiled, and with a watchlist; the officer's screen, another cog, showing the name in NFC, its Latin letters upper-cased by runes.If, padded by East Asian width; a referred traveller's kiosk line through width.Fold in a transform Reader, the gate's log written in NFC by a transform Writer** (2026-12-18, the first round after dom147's failed one, on master 9ef30c8, started on the user's word): golang.org/x/text v0.45.0's transform, unicode/norm, width and runes ported with their tests and examples, 4,145 lines of library beside norm's and width's tables of Unicode 17.0.0, 47 tests and examples; dom147's base carried, dom127's fmt with %U of a []rune added, Go 1.27's unicode cut and checked against Go's for every rune. Adapted first in Go: runes' Transformers of a function value structs holding it, norm's recomposition map a sorted table built at init, the tests' maps sorted slices; norm's long inputs scaled, each past the Reader's chunk still; runAppendTests' subtests and nextDecomposed split for the cog's registers, nextDecomposed three times -- its first compile outgrew the cog in each of the build's five rounds, two compiles of three thrown away, 217 s where 66 s once it fitted, dom136's rule met again. Four programs, each keeping only what main reaches (tools/reach.py: a var of several names on one line and a pool read only by len of its array, a constant no C reads, were two slips it made, each a static the host's compiler refuses as unused): main, the cell and width's tests, 478,716 bytes at --gostack 1800; runes; norm; normrw, norm's append family; each prints Go's lines on the host and the board, the twin the same three times at GOMAXPROCS=1 and three times under -race, no race. main ran 73 s on the board, 69 of them width's three SingleRunes tests over every rune below 0x1FFFF; stepped by 13 runes it ran 8.8 s, every mutant's time (dom99's rule). L1, met porting norm's tests (found/l1-iter-nopos), a false refusal with no position, listed: Next called on a local Iter whose members store a view of its own buffer in it and hand it on to the function a field of a field holds, "what its receiver holds is stored where it outlives every frame", unionSummary making a member's leakRecv a leakGlobal; in rc.5; the tests' Iters package variables. L3, met porting norm (found/l3-unused-pkgslice), host only, listed: a package variable nothing reads, or a variable read only by len or cap of an array, unused in the host's C, dom79's, dom104's and dom129's row. F1, SILENT (found/f1-for-header-names), met as a loud host fault: norm's readAppend, `for n, err := 0, error(nil); err == nil; {`, wrote `err == 0`, an interface compared with an int, which gcc refused. emitFor recorded a loop variable's type before the condition for one name and for a call's several results, and for a list of values only the first name, the rest declared after the condition was rendered, as what they meant outside the loop. Swept for the shapes where the same rendering compiles: `b := uint32(7); for a, b := 0, -7; b/2 == -3; {` was `(b / 2u) == -3`, unsigned, and ran no pass where Go runs one; a remainder the same; an int8's sum wrapped by the outer variable's width or not at all. **A loud fault the host's compiler refuses is swept where the same rendering compiles: `err == nil` written `err == 0` failed gcc, and the condition read by an outer variable's type was a wrong answer wherever C converted the types instead of refusing them.** 410 rows (the header's forms by the values' types; an outer variable of another type under a for, a for of three names, a post statement, an if, a switch and a statement; each value made once): master 10 printed otherwise than Go, every one built by the target's compiler and wrong on the board too, and 33 failed both compilers; rc.5 the same row for row. The names of a list are declared ahead of the condition now, as one name's and a call's several results' were (80f0812); every run case and seed compiles to the C it did, dom98's lzw loop the one domain program changed (`t != 0u`, its meaning the same). **A declaration form of several names is asked what the form of one asks: a for clause's one name was recorded before its condition since a shadowed string's fault, and a list's names after it, read as the variables outside.** Of 400 mutants on the host, by 80f0812's compiler: 317 print Go's output, 41 Go's panic, 40 are refused at the line Go refuses (18 a syntax error, 17 of them a signature's star made another operator; 11 an operator the operand's type has not, four an error compared by an order, five a string constant multiplied, divided or taken a remainder of, two a pointer negated or added to; 10 a name used before a swapped declaration; one a struct type's fields swapped), and 2 differ, deadlocks Go reports and OctoGo waits on (DIFFERENCES.md): the cell's send to the reader swapped past the receive after it, and the screen cog's stop `<-in < 0` made `>= 0`; built with OGO_UNBUFFERED, each prints Go's lines before "all goroutines are asleep" (24 and 31), then waits. Six more run past the time in Go as on the host, loops that never end. On the board, prebuilt by 80f0812 in 103 minutes at four at a time and loaded beside the prebuild, 352 of 352 print Go's output; the two deadlocks print Go's lines before it and wait. 68 built to the original's binary: 65 swaps of a literal's keyed fields, two of untyped constants, and a constant nothing in main reads changed. One silent fault, F1, in rc.5: the round failed, and the count stays 0.
**dom149, an ROV's video tether: the camera, a cog, encoding forty frames into RTP packets, a keyframe every eighth or on a PLI, with a retransmission history of 128, a SenderReport and an SDES CNAME every fourth frame and a Goodbye at the end of the dive; the tether's modem, another cog, carrying the wire through a Gilbert-Elliott channel and a buffer of 9,000 bytes at 900 kb/s; the pilot's console on main reading RFC 3550's extended sequence across the wrap, the loss, the fraction lost, the jitter, LSR and DLSR, and sending every second frame a compound of a receiver report, a NACK of what is missing, a PLI after two NACKs, a REMB every fourth frame and a transport-wide feedback of run-length and two-bit vector chunks; the camera type-switching each packet, its round trip off LSR and DLSR, the NACK's packets resent from its history, a report spoiled in its version bits refused** (2026-12-19, the first round after dom148's failed one, on master 28697f8, started on the user's word): github.com/pion/rtcp v1.2.21 ported with its tests, 5,217 lines of library and 6,176 of tests in 22 files, testify's assertions typed and written out and reflect.DeepEqual written out per type (held to DeepEqual over 282,610 comparisons); dom138's base carried, dom127's fmt given float32, strconv's FormatFloat given its float32 path back for REMB's bitrate. Adapted first in Go: packet_buffer.go's reflect serializer and packet_stringifier.go's reflect stringifier written out per type, held to pion's own package on random packets, whole, truncated and with a bit flipped, over 1,282,890 comparisons, none differing; numOfBitsOfSymbolSize's map a switch, PacketList's Range closure a loop, the struct tags gone (dom146's listed row). For the Hub RAM twelve of pion's tests of a packet at its 16-bit length's limit or past it (262 KB to 2.6 MB of arenas each) left out on both sides, and three of TransportLayerCC's fuzz seeds claiming 12,336 statuses cut: 69 tests of pion's 88 and its two fuzz targets' seeds. Three programs, each keeping only what main reaches: main, the cell and 43 tests, 452,056 bytes at --gostack 1800, the camera reaching rtcpMarshal's recursion through a compound; xr, transport_layer_cc's, rfc8888's and raw_packet's tests; pr, the stringifier's and the XR's tests of 76 KB and 51 KB of strings; each prints Go's lines on the host and the board, main in 3.6 s from the load, the twin the same three times at GOMAXPROCS=1 and three times under -race, no race. The whole was 638,140 bytes, and main with the cell and 65 tests 503,124 bytes built in 535 s, its first compile falling back to plainer C where --no-inline took 157 s, dom136's and dom142's rule met again: the split left main's build at 136 s, every mutant's prebuild. F1, SILENT (found/f1-shadowed-promoted), met porting the tests as a false refusal: `chunk.Unmarshal(test.Data)` of a local RunLengthChunk, which embeds the PacketStatusChunk interface and declares Unmarshal itself, was refused as passing a slice literal "to Unmarshal (through PacketStatusChunk)": the emitter had called the interface's method. Probed alone: `t.M(b)` and `p.M(b)` of a T embedding I with `func (t *T) M` of its own called I's, which panicked "nil pointer dereference" where I was nil and printed I's answer where it was set, no sign at the build. Go's selector rule is one breadth-first search over fields, the methods declared on the types it meets and the methods of the interfaces they embed, the shallowest winning and two at its depth ambiguous; the checker and the emitter asked it by three lookups each, a declared method's, an embedded interface's and a field's, each searching for its own kind alone, and the emitter's call path asked the interface's where the declared one was the type's own. Swept by eleven shapes of a name reached two ways (the type's own method by a pointer and a value receiver; a promoted one above and below the interface's; the two at one depth; two interfaces; a function field above and below the interface's and above and below a declared method; and a control) with results of one type and of two, in twelve positions, 288 rows: on master 28697f8, of the 192 rows of the first eight shapes, 71 of the 148 Go builds printed otherwise than Go or failed the host's compiler, and 25 of the 44 it refuses built; rc.5 the same. The type's own method lost to the interface's on a variable, a pointer and through an interface; a method two levels down was called where an interface one level down has the method, a function field likewise; a method one level down was typed as the interface's two levels down; a type whose field shadows the interface's method was taken to implement it; a tie was no ambiguity. Each lookup answers now only where its kind is alone at the shallowest depth of the one search (selectorHitsOf, selectorHitsC; fieldLookup counting the methods of each type it embeds), and selectorDepth counts an interface's methods (8c47e3b): every row Go refuses is refused (84), and every row it builds matches Go but the refusals the control shares. **A question Go answers by one search is asked by one search: a declared method, an embedded interface's method and a field were three lookups, each finding its own kind alone, and the interface's took the place of the method the type declares itself.** The corpus compiled to the C it did; dom121's murmur3 the one domain program changed, its digest128 called directly where its table dispatched through the embedded bmixer, which held the digest itself, so it had printed right by luck. G1, met by the sweep's control, a loud gap, listed: a method promoted from an embedded interface is called on a variable or a pointer only; taken as a method value, called on a field's chain or a call's result, deferred, or as a method expression, it is refused, two of the refusals with no position; in rc.5. Of 400 mutants on the host, by 8c47e3b's compiler: 280 print Go's output, 33 Go's panic, and 87 are refused where Go refuses them, 84 at Go's line (42 a star made another operator, 27 of them a syntax error and 15 a type switch's `case *T:` made `-T` or `+T`; 26 an ordering operator on a type with none, 15 of them an interface; 13 a name used before a swapped declaration; a positional literal's fields swapped; a case made another's, a duplicate; a byte's 255 made 256) and 3 a line before it, the last two lines of a return's && chain swapped, where Go refuses at the `}` the dangling && runs into and OctoGo at the comparison standing as a statement after the return, the same syntax error of the same statement. None differs and none runs past the time. On the board, prebuilt by 8c47e3b in 168 minutes at four at a time and loaded beside the prebuild, 312 of 313 print Go's output, one of them on a second load, its first the loader's "Unknown version" line; and m0047 differs, a stated difference: its REMB exponent read from the wrong byte makes a bitrate of 10.64e12, and the cell's int of that float32, past int's 32 bits, is the implementation's (DIFFERENCES.md): the host gave 386's -2147483648 and the board 2147483647, and its 77 lines, the later frames bigger and an out-of-memory panic of another pool, are byte for byte the twin's built by gc for GOARCH=arm. 26 built to the original's binary: 21 swaps of a literal's keyed fields, 3 of the blank `_ rtcpReportBlock = (*T)(nil)` checks, 2 of package constants; each of no effect. One silent fault, F1, in rc.5: the round failed, and the count stays 0.
**v1.0.0-rc.6's validation, the listed gaps measured again** (2026-12-19/20, on the user's call to tag rc.6 out of order after dom149, so that the fixes made since rc.5 are in a release; master b05281d, its compiler 8c47e3b's): the 54 gaps the notes would list, 31 of rc.5's and 23 the rounds listed since (build/probes/tools/release/gaps6, LIST.txt and RESULTS.txt), were measured again, a program Go takes for each and the shapes beside it, nearly 3,900 programs against their twins, every silent row run again by rc.5's compiler (provenance/). Eight were silent faults, each in rc.5. SF-A: a field's or an element's address, or a pointer method keeping its receiver, reached through a local pointer to a composite literal, `h := &H{y: 4}; gp = &h.y` or `h.y.Reg()`, kept the literal past the frame, where the same through a local is refused; and SF-G beside it, a literal's address held in a field or an element, `o := O{c: &Code{...}}; keep = o.c.Buf()`. SF-B: a pointer method keeping its receiver called through an interface holding a literal's address, `var i Reger = &Sym{...}; i.Reg()`, `x.(*Sym).Reg()`. SF-C: a chain of methods handing back their receiver on a literal's or a local's address, `(&Sym{...}).Self().Reg()`, asked past its first call by nothing. SF-E: a value read through a star over a chain, `(*o.in).ex`, `*o.in`, `&(*o.in)`, where rc.5's fix had taught the star over a name only. And three programs Go rejects built: SF-D, a conversion to a type in parentheses was no constant, `(byte)(255) + 1`, `case (int8)(200):`, the C wrapping the value; SF-F, a typed float constant's step past its type, `float32(1e38) * 10 / 10`; SF-H, an element of an array a call hands back typed by its Kind, `t := mk(); var b byte = t[1]` of a `[4]R`. One loud fault, L1, listed: a defined struct's value where a struct written out with its fields stands, `plain(g())` of a `func plain(a, b struct{ n int })`, in a program defining a second type over the same fields, written as the other type's C, which no compiler builds. The user's call: fix first, and tag rc.6 on the fixes; the count stays 0. Fixed in seven commits split from one diff and built and tested one at a time, the 144 lifetime rows through each commit's dumpc: 4933ee8 (SF-D: parenConvKids, unparenKids), 1c22f48 (SF-F: floatConstOverflows, arrayBound), 6f05915 (SF-H: inferElemsFrom), d0d9475 (SF-A and SF-G: derefMarks), 42d9d0f (SF-B: checkIfaceRecvRef, assertedMarks), 7831578 (SF-E: starChainOperand, addrOfStarChain, methodOnHeadRef) and 1c300bc (SF-C: opaqueRecvExpr, litHeadRef). The split first placed step 4's hunks where they did not belong, and it built nothing: git apply looks for a hunk from its new start, and a subset of a -U1 diff's hunks starts where the whole diff's does not; each subset's starts were computed again, and each commit's tree rebuilt from the base and its hunks at their old places and compared byte for byte (tools/split.py, verifyhunks.py). **A split of one diff into commits places each hunk where the base has it: git apply looks for a hunk from its new start, and a subset's new starts are not the whole diff's.** The gates found the star rule wrong twice. The domain programs': its first form took every star over a named local's address for a pointer into the local, and refused dom120's `func (a infectiousGfVals) unsafeBytes() []byte { return *(*[]byte)(unsafe.Pointer(&a)) }`, a receiver's slice header read as a []byte, which views the caller's storage: `*x` is read now as `p := x; *p` is, by the storage x reaches, a named local's value carrying what the local holds (pointeeMarks). **A rule reading through a star asks what the operand reaches, as a pointer's binding is read: `*(*[]byte)(unsafe.Pointer(&a))` is a's value, and read as a pointer into a, dom120's unsafeBytes was refused.** The probes': its methodOnHeadRef read a struct literal's address called on by the holder rule, and refused six rows of sweeps/lit-heads rc.5 built right, `return (&Q{b: garr[:]}).vone()` of package storage, which litHeadRef, reading what the literal's elements reach, answered already: the literal's address is left to it. **A new reader of a shape asks what the readers before it answer: methodOnHeadRef read a literal's address by the holder rule where litHeadRef reads its elements, and six rows rc.5 built right were refused.** And G09's N11-copy-value, `v := *second(&x)` of a y holding nothing, newly refused: swept (gaps6/fix/starcall, 20 rows, a star over a function's, a method's, a parenthesised and a pointer-to-pointer call's result, stored and returned), master built the 8 that keep a local array's view two pointers past x and printed otherwise than Go, rc.5 the same, a silent fault beside SF-E fixed with it; and refuses 6 that hold package storage, as master refuses `p := second(&x); v := *p`, the summary not knowing how far past x the result is (G09's row, listed). The fixes closed two listed gaps and part of a third: N01, a conversion to a type in parentheses of a constant, with SF-D; and with SF-H, G27's address of an element of a variable a call's result types going into an interface with methods, its 21 rows printing Go's output; N14, the backend's time on chains of else-if, measured closed since b10be2d. The gates, on 1c300bc: the corpus's 1,587 programs compiled to the C they did; of the domain programs the same refused, and dom127's and dom133's C changed, SF-D's constants spelled directly, their host output identical, dom127's binary on the board printing Go's 798 lines and dom133's byte for byte master's; of the probe directories 1,711 compiled otherwise, every one a row of the faults, of the gaps or of the fixes' own probes; p2-11's and obeam's 13 binaries identical; the suite; `make board`, 1,229 tests, the 1,187 run cases among them, none failing, no load retried; p2-11's 73 tests on the board.
**dom150, a container terminal's automated stacking cranes: three blocks of stacks, eight bays of six rows four high, each served by a crane on a cog; the terminal operating system on main keeping the inventory and sending each crane every cycle a job list in FlatBuffers -- containers arriving to be stored, one retrieved for a vessel, a stack housekept -- built through the object API in odd cycles and by the builder's calls in even ones, its moves sorted by key, a rush order raising a retrieval's priority in the finished buffer; a crane checking each container's ISO 6346 check digit, its safe working load, a reefer's power plugs and a vessel's verified gross mass, digging out what lies above a retrieval and reporting each move by its seq in a size-prefixed batch, a pose and a union of a completion or a fault; the TOS finding each report by its key, replaying it on its own model of the yard and, in the last cycle, unpacking the batches to check the object API against what it read in place** (2026-12-20, the first round against rc.6, on master 091770f, started on the user's word): github.com/google/flatbuffers v26.12.11's Go runtime (1,752 lines) and the Go flatc 26.12.11 writes for the test schemas (4,903 lines, MyGame's Example, Example2 and InParentNamespace, optional_scalars, order, Pizza, required_strings, with --gen-object-api, as GoTest.sh writes them) and for the cell's two (2,012 lines) ported with go_test.go (2,794 lines), flatc built from the module's C++. Adapted first in Go: flatc's EnumNames and EnumValues maps written as switches and the object API's json tags gone (tools/genadapt.py); the Builder's shared strings a slice of pairs, sort.Slice's closure a sort.Interface; the test with no flags, no files (monsterdata_test.mon a package variable), its fuzz test at 4 fields and 300 objects, five checks that a panic is raised cut, its 180 captures made package functions and variables, testing/quick a fixed set of strings, and reflect.DeepEqual written out per type (tools/eqgen150, 41 functions, held to DeepEqual over 2,870 comparisons); the library broken eight ways, each failing the tests. An optional scalar's accessor handing back the address of a local, Go's heap, was given a pool of boxes. For the cog's registers CheckReadBuffer's checks of a monster were split in five, MonsterT.Pack's twenty offsets each a method and ScalarStuffT.Pack's adds in three (tools/packsplit.py), checkFuzz's values made package variables and its loops and switch split; the build fitted, 481,168 bytes, in 294 s. Its first compile did not: MonsterT.Pack's 184 locals and Monster.UnPackTo's 173 in the C marked for inlining, where the plain C's largest is 95, and the build fell back to the plain C twice over, dom136's rule met again; with their parts in three methods each (tools/packsplit2.py) the registers fitted and the C was 559,528 bytes, 35,240 past the Hub RAM, dom142's; with four of TestAll's checks moved to a TestAll2 run by a second program, it fitted both. Two programs, each keeping only what main reaches: main, the cell and TestAll, 478,784 bytes built in 93 s, its 243 lines in 4.60 s from the load; xr, TestAll2, 284,368 bytes, 95 lines; each prints Go's lines on the host and the board, the twin the same three times at GOMAXPROCS=1 and three times under -race, no race. F1, SILENT (found/f1-copy-index), met by the cell's host build as an unused temporary under -Werror, in `copy(a.ids[to.Bay()-1][to.Row()-1][to.Tier()-1][:], c.Id())`: a slice of an array's row two index levels down or more called every index but the last two to five times, in every position a slice expression stands (copy's destination and source, a binding, an argument, len, range, a third bound), the host's compiler refusing it by the luck of an unused temporary and the target's building it; one level down, an element read or stored, right. inferNode asked sliceableChainRow for the row's C type, which renders the row, and each asking put the rendering's index bindings into the statement's prologue: the question is asked now under capturePrologue, as renderedChainType asks it, and l3[i][j][k:]'s row bound to a temporary where the slice step does something after it (ef91606). On the board rc.6 printed otherwise than Go in 20 of the 35 rows of p1, p2 and p4. **A question asked by rendering keeps nothing the rendering wrote: the C type of a row two indexes down was asked by rendering the row, and each asking bound its indexes into the statement again, an index called up to five times.** F2, SILENT (found/f2-eq-order), met by F1's neighbours: == and != of arrays and of structs, by value or through pointers, a literal on the right among them, wrote both operands into ogo_eq_*'s arguments, which C evaluates in no order: gcc ran the right operand first in every row where both call, and the target's compiler left to right but in the literal's row; strings, floats, integers and interfaces right. The left operand is rendered first and bound where both do something (emitStructCompareTriple, emitArrayCompareTriple, leftOperandBound; b2ba0fa), the code being July's. **A helper's arguments are operands C evaluates in no order: == of arrays and structs handed both of Go's operands to ogo_eq_*, and gcc ran the right one first.** F3, SILENT (found/f3-array-operand-order): an array value reached by an index that calls, beside a value that calls: a literal's element of an array type is copied in after the literal (recordLitFixup), so `P{g[f()][h()], k()}` ran k first, keyed, nested and array literals alike; and an append of array elements wrote them into the nested helpers' arguments, C's order, a call returning one ahead of the statement; call arguments right. Such a value is bound in its turn as its first element's address, read back by the fixup's copy (bindLitValues, litFixupCopies), and an append's slice and values are bound in Go's order (bindArrayAppendValues; 31d6908); on the board rc.6 printed otherwise in 9 of 36 rows. **A value copied in after a literal is run after the literal: an element of an array type, filled past the literal's end, ran after every call the literal holds beside it.** L1, loud (found/l1-append-2d-array): an append of a two-dimensional array value to a slice of them, its helper's parameter a pointer to the innermost element, which gcc refuses and the target's compiler warns about, and ogo build refused for the warning: a pointer to the row now (needAppendRow; 13a6477). The first corpus gate read two shapes more of the fixes' own, a call's temporary bound again by leftOperandBound and a row's typedef minted where nothing is bound, both fixed before the commits. The gates, on 31d6908: the corpus's 400 seeds and run cases compiled to the C they did but for the four new cases and two of the shapes, case866 (F2) and case1052 (F3); of the domain programs dom150's C alone changed, the cell's copy into a slot; of 29,117 probe directories 60 compiled otherwise, 41 only renumbered, 15 dom150's own, and .work/mw-a3's a3-2 and its three copies, a slice literal of array values read through calling indexes (F3), printing Go's 156 lines by both; p2-11's and obeam's 13 binaries identical; the suite; `make board`, 1,233 tests, the 1,191 run cases among them, none failing, one load retried; p2-11's 73 tests on the board. Of 400 mutants on the host (212 in the library, 91 in the cell, 97 in the tests), by 31d6908's compiler: 195 print Go's output, 105 Go's panic, 99 are refused where Go refuses them, every one at Go's line (55 a star made another operator, a syntax error; 16 a name used before a swapped declaration; 11 an ordering operator on a pointer or a slice; 7 a value where another type is wanted; 5 a duplicate case; 4 % of a float; one a division by a constant zero), and m0063 differs, a stated difference: main's receive from crane A moved ahead of crane A's stop, a deadlock Go reports ("all goroutines are asleep") and OctoGo waits out (DIFFERENCES.md), the host's C built unbuffered printing Go's 143 lines before it byte for byte. 13 first read as Go rejecting what OctoGo builds: run.py capped the twin's go build at 120 s, and four of dom150's 600 KB twins built at once ran past it; at 600 s, one at a time, all 13 print Go's output. **A harness's cap is asked of the program's size: run.py gave the twin's go build 120 s, and four twins of 600 KB built at once made 13 Go rejections no Go made.** On the board, prebuilt by 31d6908 in 101 minutes at four at a time and loaded beside the prebuild, the 13 after them, all 299 print Go's output; m0270, `newLen == 0` made `< 0`, a loop that ends neither in Go nor on the host, not loaded. 9 built to the original's binary: 3 swaps of constants given their values, 3 of two fields of the object API's optional_scalarsScalarStuffT, none of whose methods the binary keeps, 2 of `PrependByteSlot(0, 0, 0)`, a slot at its default the backend inlines to nothing, with its neighbour, and `j*1` made `j/1`; each of no effect. Three silent faults, F1, F2 and F3, in rc.6: the round failed, and the count stays 0.
**dom151, a city bus's mobile video recorder: the front camera's cog writing H.264 in Annex B bit by bit, its SPS 1280x720 at level 3.1 by day and from frame 120 960x540 cropped by night, Main profile, B-frames in a closed GOP of 12, VUI timing and restrictions; the rear camera's cog replaying H.265's reordered test GOP; the cabin unit's cog writing AV1 640x480 with a sequence header written bit by bit, ADTS frames of AAC-LC, the dispatcher's radio in G.711 mu-law and the vehicle bus at 100 Hz; main splitting the streams, parsing the parameter sets, extracting the decoding timestamps, keeping each camera's access units as AVCC in a ring, transcoding the radio to A-law and back, raising incidents (a harsh brake, a door opened in motion) and saving each clip from the last random access point 50 frames before, by FNV-1a** (2026-12-20/21, the second round against rc.6's line, on master 43abdfa, started on the user's word): github.com/bluenviron/mediacommon/v2 v2.10.1's pkg/bits and pkg/codecs (h264, h265, av1, vp8, vp9, mpeg4audio, mpeg1audio, mpeg4video, ac3, eac3, opus, g711, jpeg and flac, 7,300 lines of code and 7,000 of tests over testify's require) ported with their tests. Adapted first in Go: the tests made internal, the three maps written as switches, the 34 fuzz tests' seeds run as tests with an FNV digest of what each body computes, and reflect.DeepEqual written out by eqgen151 where == differs; go test at 386 passed after each step. The port met two listed rows again: a statement opening with a composite literal, mpeg4audio's `PayloadMux{...}.marshalToBits(...)`, dom126's, put in parentheses; and g711's tables, `var g711AlawDecodeTable = func() [256]uint16 {...}()`, a function literal of an array result refused with no position, dom114's, the literals named. Two false refusals, both listed. R1 (found/r1-recv-store): a parameter's contents stored through another pointer parameter, `func keep(d *X, au [][]byte) { d.sps = au[0] }`, or through the receiver one method call down (Extract calling extractInner, which stores `d.sps = nalu`), are refused as kept past every frame, where a store through the receiver itself builds. This is the price recorded in 2026-09, the summary having no slot for contents stored through a parameter; the receiver's slot added since is not composed through a call. R2 (found/r2-inner-store): `smc := &C{...}; var dec E; if !x { dec.c = smc }`, a local holding a literal's address, declared in the outer block, stored into an outer variable from an inner one, is refused, "a temporary of this function does not outlive the block it is declared in, and dec does", where a named local's address builds. rc.5, rc.6 and master all refuse it: the holder's depth is taken as the block of the store (refuseBlockOutlives), and the fix is not local. Both were routed in the port: the extractors keep a copy of the parameter set they compare, and the store is made in dec's block. Built for the target, h265's ShortTermRefPicSet.unmarshal took 166 registers and did not fit, so its two branches became methods of their own in Go. The program was then 720,344 bytes, the cell alone 383,708, and the tests went into three programs. main's build took 228 s where --no-inline took 80 s. A scratch ogo tracing compileMarked showed every compile's first attempt 44 registers past the cog: the cell's own cellCabinTU took 157 registers with its calls inlined, dom136's rule met in the round's own cell. In four functions every first compile fitted, 90 s. **A build slower than its --no-inline build is asked which function's inlined copy outgrows the cog: the build names none, and a trace of compileMarked named the cell's own cellCabinTU, 157 registers with its calls inlined, 228 s a build where 90 s once it was split.** Main's stack was then short by 1.5 KB: g711InvertTable handed back a [16384]uint8 by value into the package's initializer, a 16,932-byte frame main's stack pays, dom123's C1 met again; it fills its table in place, called from two init functions. The three programs: main (the cell and the tests of h264, bits and g711, 37) is 494,976 bytes, built in 90 s, and prints Go's 122 lines in 5.01 s from the load; xr (h265's and av1's, 20) prints 80; pr (the rest, 62) prints 135. Each prints Go's lines on the host and the board. Of the 400 mutants, drawn over 5,671 sites (171 in the library, 79 in the cell, 150 in the tests) and run by 43abdfa's dumpc, 323 print Go's output on the host and 29 panic as Go does. The 46 that both refuse are all refused at Go's line: 19 an ordering operator against nil, 13 a name used before a swapped declaration, 9 syntax errors (m0194's `+pos` among them, a type error to Go on the same line), 2 duplicate cases, 2 a value of another type and one 256 as a byte. m0038 and m0274 differ, a stated difference: a camera's cog returns early, and main's next send waits, a deadlock Go reports ("all goroutines are asleep") and OctoGo waits out (DIFFERENCES.md). The host's C built unbuffered and the board print Go's 51 and 52 lines before it byte for byte. On the board, prebuilt by 43abdfa in 117 minutes at four at a time and loaded beside the prebuild, all 352 print Go's output. 32 built to the original's binary, each of no effect, every one's Go output the original's: 20 swaps of a keyed literal's fields, 8 of constants given their values, two identical `w.flag(true)` swapped, two uint8 fields of mpeg4audio's ProgramConfigElement, whose unmarshal main's binary does not keep, and `2*v - 1` in the cell's se made `3*v` and `1*v`, a branch no call reaches: se is called with -4, 0 and 0 alone, and inlined away. The twins were run three times at GOMAXPROCS=1 and three times under -race, printing their output every time with no race. That was after the mutants, not before the draw as dom107's and dom108's rules ask; it was left out and found writing these records. No silent fault: the round is clean, and the count is 1.
**dom152, a dam's spillway gate controller: the control centre's signing module and the controller on main, taking turns, each command signed by ML-DSA-44 and verified before a hoist moves; on cogs the link (an attacker spoiling and replaying frames, an outage, the gateway) and the plant (the hoists and the reservoir); the controller pinning the centre's key by its fingerprint at commissioning, refusing a replay, a stale sequence number and a spoiled signature, and the rejection loop's reports printed** (2026-12-21, the third round against rc.6's line, on master c182c18, started on the user's word): Go 1.27.4's crypto/internal/fips140/mldsa (field.go, mldsa.go, semiexpanded.go, cast.go) and crypto/mldsa ported with field_test.go, both mldsa_test.go and example_test.go. The heap was routed as the rounds route it: the keys in pools zeroed in place, the byte slices in an arena, the tests' rewinds where Go's collector takes back. Four listed rows were met again: dom100's two makes in one declaration and a make handed to a call; dom122's []byte(context) handed to a callee; and dom101's held fallback, "make needs a constant capacity" with no position. A note was found stale: specs.go's make rules, where a variable length with a constant capacity builds. `sk.k == (PrivateKey{})` wrote a 90 KB zero literal on the frame where gc compares with a static zero, so it is compared field by field. The loops of the field tests step by 1021, and TestAccumulated runs over 3 keys where Go's runs 100. Both sums were computed by Go's own tests (go test -overlay), and the 100-key sums are Go's own constants. LOUD FAULT L1 (found/l1-param-member): the target's compiler refused the C, "Expecting identifier after '.'", at `k->p = p` of Go's own `newPublicKey(pub *PublicKey, pk []byte, p parameters)` storing `pub.p = p` over parameters{k, l, η, γ1, γ2, λ, τ, ω int}. That is a by-value struct of eight ints, 32 bytes, named like a member the function selects. memberShadowParam (dom72, dom131) asked whether the struct held an aggregate, a member narrower than a long, or one wider. A struct of longs alone was taken to stay whole, but past 16 bytes the backend receives it under its own name too. In every release since the gate (e773cf7, 2026-10-06), measured in v1.0.0-rc.6. The sweep has 13 rows: n ints from 1 to 8, the struct's own member, a value receiver, float32, pointers, and a uint8 control. 7 were refused before the fix, and all 13 build after it and print Go's lines on a P2-EDGE (19d2c92). Three rows of arrays named like a member, a value receiver of [3]int and of [3]struct and a parameter, built before and after, and print Go's lines too. **A gate asking what the backend keeps whole asks the struct's size as well as its members: eight ints were longs alone, and past 16 bytes the backend received them under the member's name.** The cog's registers: signInternal took 183, TestSign's literal 138, verifyInternal 124 and the rejection KATs 117. Each was split where the message said, signInternal into its mask, commitment, checks and hints. The cell was first written as the controller on a cog, and the target refused it: a goroutine slot holds 8,192 longs, and a verification's frame is 113 KB (A, 56 KB, a frame value in Go 1.27). That is the documented limit, so the controller and the signing module run on main. Main's first board run was 218 s from the load, three times dom148's. So the field tests moved to a program of their own, and the cell was compressed to 24 ticks with the same events: 70.67 s and 49 lines. The five programs (main, xf, xa, xb, xc; xa's rejection KATs 1,036 s) print Go's lines on the host and the board. The twins were run three times at GOMAXPROCS=1 and three times under -race before the draw, each printing its output with no race. Of the 400 mutants, drawn over 3,242 sites (345 in the library as main reaches it, 55 in the cell) and run by the fixed compiler, 333 print Go's output on the host and 39 panic as Go does. The 28 that both refuse are refused at Go's line. None differ. A HOLE IN THE HARNESS: 65 of the 372 MATCHes were "TIMEOUT" against "TIMEOUT". The twin and the host's C both ran past run.py's 20 s, and run.py kept nothing either had printed. Its BOTHTIMEOUT branch stood after the equality check and was never reached, and prebuild.sh and board.sh skip a mutant whose go.out is TIMEOUT. ML-DSA's signing is a rejection loop, and wrong arithmetic under it (the NTT's zetas table in 38 of the 65) never ends. dom137's rule compares a hang up to where it hangs. Built unbuffered and run 60 s, all 65 print Go's lines up to the hang on the host and on the board (64 print five lines, the fingerprint wrong alike). The hole is older than the round. dom137, dom143, dom148 and dom150 left 19 such mutants uncompared (dom119, counted with two at first, had none: the old hangs' paragraph below). dom130, dom140 and dom142 compared theirs by hand, and only dom142 on the board. run.py now keeps each side's whole lines at a timeout, builds the host's C again unbuffered where both time out, and gives MATCH(hang) or DIFF(hang) by the lines both printed. **A verdict a harness gives two timeouts is asked what it compared: run.py kept the word TIMEOUT of each side, two hangs matched whatever either printed, and the board skipped them; 65 of dom152's, and 19 of four rounds before it, were compared by nothing.** On the board, prebuilt in 565 s at four at a time and loaded from 12:55 to 18:31, all 307 print Go's lines, the 39 panics' messages compared, and the 65 hangs print Go's lines up to the hang. 30 built to the original's binary, each read: eleven swaps where order is nothing, fourteen changes to constants main never reads (the other parameter sets' sizes), two that keep the value, two of sha256's MarshaledSize, which nothing calls, and m0230 under a false condition. THE FIX'S GATES found its first version wrong. It asked the size of every value the function receives, and an array value receiver crosses as a pointer and is copied in by a branch of its own, asked after this one. Past 16 bytes the first version took one for a struct and wrote `r3Triangle t = _ogo_t;`, dom109's `func (t Triangle) Centroid()`. gcc refuses that as an invalid initializer, and the target's compiler builds it with only a warning (found/l1-param-member/c/arrinit.c, held for the user), which `ogo build` fails on: a loud fault, found by the domains' gate before a commit reached master. **A gate widened for one kind is asked of the kinds it does not mean: the size asked of a struct was asked of an array value too, which crosses as a pointer, and `T t = _ogo_t;` was C gcc refuses and the target's compiler only warns about.** Only a struct is asked now. And the run case the amend added for it was a [3]int, 12 bytes, under the size the first version asked, so it passed by the version it was written against; it is a [5]int now, which the first version's C fails. **A run case written for a regression is built by the commit that had it: the amend's array was a [3]int, 12 bytes, under the size the first fix asked, and passed by it.** The gates on 19d2c92: the corpus's C unchanged but the new case and case430; 18 of 94 domain programs changed, each hunk a renamed parameter or its copy; of the probes' 29,177 programs 291, the same; p2-11's and obeam's 13 binaries byte for byte; the suite; `make board`, 1,234 tests, none failing; p2-11's tests on the board, 70 of 73, the three reading the SD card failing alike by an ogo without the fix, the card in the slot replaced since the day before. dom147's C fails gcc's -Werror in every tree, the base's too (a variable set and never read), a pre-existing finding. No silent fault: the round is clean, and the count is 2.

**The old hangs, compared** (2026-12-22, on the user's word, by master 11c34cb; build/probes/oldhangs). dom152's records counted 21 hangs of five rounds compared by nothing, and five more compared by hand on the host and never on the board. Each mutant was written again from its round's list.txt (tools/remutate.py: the change applied where its line says, refused where the line holds two sites of its text) and checked against what the round kept: its listing drawn again, its diffs, its copies. dom119's "Go's TIMEOUTs not loaded" named none, and the 2 were read off "327 of the 329", whose 2 are the board's differences: its draw, repeated under the rules mutate.py had then (tools/redraw-old.py: 5227 sites, today's rules 5272), gave its list byte for byte, and all 329 of its MATCH twins end inside 20 s. So 19 hangs of four rounds and the five: by the fixed run.py all 24 are MATCH(hang) on the host, and on a P2-EDGE all 24 print Go's lines up to where the board stopped, up to 40,465 lines; three print nothing anywhere, a hang on all sides that nothing compares. The board's first verdict was nine differences, each in the board's last line: the comparison written that morning read board.out, which grep had ended with a newline where the loader was stopped inside a line. **A capture a stop cuts is compared by its raw bytes: grep ends the cut line with a newline, and nine hangs read as a difference in their last line, each a prefix of Go's.** The comparison is mutate/hangcmp.py since, asked first to fail: twelve controls, a real capture with its line 100 changed among them.
**A MARK IS MADE IN EMISSION ORDER, AND A LOOP RUNS ITS BODY AGAIN** (2026-10-08,
found probing unsafe.Slice's views). The holder marks are set as statements are
emitted, so a statement read a variable's mark as the statements BEFORE it had left
it -- and a loop runs the statements before again: `for ... { gq = p; p = &x }`, a
three-clause loop's own variable given the address by its post, a range loop, a
backward goto, all stored a local's address in a package variable in silence, in
every release. EmitC emits a program again while a loop's body marks a variable its
head can see (loopSeeds: emitFor and a goto target record their head's marks,
noteLoopSeeds at the body's end or at a goto back compares, applyLoopSeeds gives
the next pass's head the difference -- a for's own variable after its init), until
nothing new is marked; each pass a fresh emitter, so nothing of the first leaks into
the C. The corpus and p2-11 build byte-identically, p2-11 in the same time. Beside
it, the marks of a slice and the local it VIEWS were two: `s := a[:]; a[0] = &x; gq
= s[0]`, and the store the other way, `s[0] = &x; gq = a[0]`, were taken -- s held
a's marks as they stood when it was bound. A read of a slice's elements asks the
marks of whatever any statement may bind it to view (viewedHolder over bindViews,
the function's summaryHolds), through copies, reslices, rows, fields and
unsafe.Slice; a store through a view known to view a local marks it
(noteStoredThrough, viewedLocal). **A mark is a fact about a variable at a point;
a rule reading one asks what reaches that point -- a loop's back edge and an alias
both do.** TestEmitCLoopCarriedMarks, TestEmitCSliceViewMarks.
The pointer row the same day: `*p` was read through a pointer's mark and `(*ps)[0]`,
`(*ph).s[0]` -- the parenthesised dereference with steps -- by nothing (frameRefOf
reads factorDerefChain now); a reslice of it was asked whether the pointer pointed
at ANY local, refusing `(*ps)[1:]` of an `s := gs` (sliceBackingIsFrame asks the
slice it points at); and the CONTENTS of `&s`, a header viewing a local array, were
no reference to a callee keeping `*ps` (contentsRef answers the backing, `view`).
That last opened a false refusal of the commonest pointer idiom, `func pop(ps *[]T)
{ *ps = (*ps)[1:] }`: a parameter's contents stored through a pointer parameter
were "kept" (the summary has no slot for the storage the caller chose), and stored
back through the SAME parameter they keep nothing -- refused for a slice of pointers
to locals and a struct holding a view in every release, and for every view of a
local array once contents answered the backing. TestEmitCPointerToSliceMarks.

**KNOWN MEANS MUST** (2026-09-24). The first version of that rule believed the holder
marks, `frameHolder` and `frameBacked` -- and a mark says what a variable MAY reach:
a pointer or a slice assigned again keeps the mark of its first value, and a slice's
mark is the union of its elements'. `p := &n; p = &gq; p.p = &x`, `s := loc[:]; s =
gs; s[0] = &x` and a range value over `[]*Q{&n, &gq}` all passed, the last two in
the SLICE rule, which had believed the marks all along. A rule that PERMITS on what
it knows needs what is true on every path: a local written ONCE (`bindWrites`), its
own address never taken nor a method called on it (`bindSelfAddr` -- not
`bindAliased`, which counts an element's method too and refused a run case), whose
one value (`bindValue`) is directly the frame's -- `&n`, `loc[:]`, a literal, a make.
A rule that REFUSES on what it knows may believe a mark; one that permits may not.
Finding the second version's false refusal found an old bug: `emitMain` never
cleared `curParamOrder`, so main ran with the previous function's parameters. The
receiver rules were the third place the same mark permitted (`storageBehind`,
`checkRecvAt`, `checkIntoArgs`): they now carry `sure` beside `local`, the store INTO
a receiver or through an argument relying on sure, the question whether the receiver
is KEPT still on local. `grep -n 'frameHolder\[\|frameBacked\['` lists the readers
of the marks; each is a refusal or asks onceBound first. The price, measured on local
linked lists: `nodes[i-1].next = &nodes[i]` and `n := &nodes[i-1]; n.next =
&nodes[i]` pass, a CURSOR, `cur.next = &nodes[i]; cur = cur.next`, is refused -- and
so is `p := &nodes[2]; p.next = &nodes[3]` in a function that declares another `p`
anywhere, `bindWrites` counting by NAME across the function (the scan has no scopes
the emitter's can be matched to); renaming is the way round it. The run corpus and
400 fuzzer seeds had none of either.
**A STORE RULE IS ASKED AT EVERY STORE SITE** (2026-09-25). The four store rules --
a package variable, a block, a slice's element, a pointer or a call's result -- were
asked by each place a program stores on its own, and each asked a subset: a list
form none of the slice's, a for clause and a range clause neither a pointer's nor a
slice's, a place a list fixed ahead none of the pointer's, and a target written
through a dereference, `(*p).p = &x`, nothing at all -- every gap a local's address
in a package variable, in silence, found in one sitting by writing each rule into
each site. They are one function now, `refuseStore` over a `lifeTarget` (a base,
stars and steps, or the pointer of a dereference, `derefPlace` answering what it is
KNOWN to hold), and the marks one beside it, `noteStoredThrough`, which also marks
what a known pointer points at. **A new place that stores calls both**; a for
clause's and a range clause's target are read by `exprStoreTarget`. Two traps met
on the way: a reference READ out of a holder built by readHolderRef named no
referent, so the block rule judged it by the block being emitted and refused `q.p =
xs[0]` in an if -- every reference from a mark is built by `originRef` now -- and
fixing that opened a hole the range clause had been refused by accident, which is
why the rules went in first. A PARENTHESISED target was the same row one level up:
the checker keeps targets by name, and `(*px), s = ...` -- or `*px, s = ...` --
shifted every value one target along, both ways (`addTarget`, `checkParenTarget`);
a batch of 27 went from 18 disagreements with Go to none. The SUMMARIES had the row
too, closed the same day: a callee's store through a pointer was read where it was
a statement of one target, and in a list, `n, w.xs = 1, v`, a for clause, `for
...; w.xs = v`, or a range clause's value, `for _, w.xs = range vs`, it kept its
caller's local array in package storage in silence --
through a local, a parameter or the receiver, a for clause's store into a package
variable included (`throughStores`, `clauseStores`, `storesInto`). **A new way a
callee stores is read by those two and sunk by that one.**

**A PARENTHESISED HEAD IS A ROW OF EVERY SCAN** (2026-09-25). The emitter reads
`(x)`, `(&x).f` and `(*p).x` as Go does, and the passes that read a body BEFORE it is
emitted read a head by name alone, where a parenthesised one names nobody -- a pass
that counts writes, calls or receivers takes such a one for none. The binding scan
first (the rule believing a pointer written once, KNOWN MEANS MUST): `p := &n; (p) =
&gq; p.p = &x` stored a local's address into gq in silence, as did the same write in
a list, a clause, an if init and a select -- and a switch's `=` init was no write
even unparenthesised, its case having asked for ":=". The summaries next: a callee
calling `(keep)(v)`, `(dev).onData(v)` or `(c).m()` for a method keeping its
receiver was summarised as calling nothing -- a direct call, a value, a defer and a
go alike -- and `f(a[:])` left a local in package storage. And the range copy: `s :=
(a)[:]` or `(b).bump()` wrote an array under a range over it, which handed out the
write where Go hands out its copy (scanAliasedLocals, stmtMayWriteMemory). The
EMITTER had one such reader of its own, the select clause's receive target: `case (x)
= <-ch:` received into nothing, and an array element into the head's variable
whatever the target said (`headTarget` reads it as a list's target now); and so did
a select SEND, `case (ch) <- v:`, a range operand, `range (arr)`, a method value,
`(&c).inc`, and a statement on a call's result, `(pc()).inc()` -- each refused, each
read now as the form without the parentheses. The CHECKER's sends asked nothing of a
channel reached through `*pch` or `(ch)` (checkSendWalked walks it). And reading
`(mk(1)).Count()` as `mk(1).Count()` in the emitter made it build where Go refuses a
pointer method on a call's result: **a shape the emitter learns to read is a shape the
checker must refuse the same way** -- a parenthesised call chain is walked as the
chain it holds (callChainOf). A scan reads a head by SHAPE through `scanHead`, a Factor through `parenFactorShape` and a call value
through `shapeCall` (no local has a type yet, so `derefHead` and `parenHeadName`,
which ask one, answer nothing there). **A new scan reads heads through them, and a
new shape the emitter reads through parentheses is a row in each scan.**
A CHAIN in parentheses as a receiver, `(xs[0]).Inc(1)` and `(h.c).Inc(1)`, was the
next such shape (2026-10-04): refused as a value with no address, "cannot call
pointer method", and as a statement, deferred or started, "unsupported call target",
where Go reads it as the chain. The emitter reads it so now (parenChainSteps,
spliceParenChain) in each of those paths and in checkDeferLeaks; and frameRefOf,
which every sink asks, reads through it -- a row the receiver matrix caught missing,
`g = (arr[0]).Self()` having been refused only by accident until then.

**A CALL'S RESULT IN A LOCAL IS A ROW OF THE SUMMARIES** (2026-09-25). A callee's
summary followed a call where a sink stood over it, `gs = pass(v)` (derived), and
not once the result was in a local, `x := pass(v); gs = x`, which kept the caller's
array in a package variable in silence -- through every sink. summaryHolds binds
such a local to a "call@" name standing for the call, and each sink follows it
there (heldCalls). And a call's result handed on as another call's ARGUMENT,
`keep(pass(v))`, local between or not, nested or through a function value: an edge
from the caller's parameter to the outer callee's, gated by every call in between
handing that parameter back (`crossEdge.via`, `viaHolds`) -- the gates are asked in
the fixed point, since what a callee hands back is known only there. **A new way a
value passes through a call is a gate there, not a new edge kind.** And a call's
result anywhere in a value's SHAPE -- a literal's element, an appended value, a
conversion's operand, a sliced base -- and a METHOD's or an interface method's
result: `callExprsIn` finds the calls a value carries, `callsOfExpr` resolves each to
its callees, and every sink, hold and gate asks both; only a whole value that was a
function's call had been followed.

**A STRUCT OF MORE THAN FOUR WORDS PASSED WHERE A CALL STANDS** (2026-09-25) arrives
corrupted on the P2 -- shifted a word -- with only "incompatible pointer types in
parameter passing" from the target's compiler (doc/struct-call-arg.c: a call's result,
a nested call, a field of a call's result; a variable, a field, an element, a
dereference and a compound literal are right). The emitter binds a function's struct
result before passing it (hoistStructCallArg) and a method's before it becomes the
next receiver (chainReceiver); the second was missing until a calendar program's
`t.add(45).print()` panicked on the board and matched Go on the host. **A new place a
struct-valued call is handed on binds it first** -- and a domain probe is not verified
until it has run on the board.
The cause (2026-09-26, flexprop#113, a one-line fix tested natively: test_offline
588/588, every reproducer line right on a P2-EDGE, 1169 corpus programs unchanged but
the two reproducers): a struct that TypeGoesOnStack -- over 16 bytes, or any sub-word
member -- is returned as a COPYREFTYPE pointer to a copy, and CoerceAssignTypes
(frontends/types.c) sizes the by-value duplicate of such a CALL by TypeSize of the
reference, 4 bytes; a `return` of such a call takes the same branch, which is
doc/return-nonword-struct.c's fault, and the warning is the wrapped
reference-to-a-reference failing CompatibleTypes. The workarounds stay until a
regeneration carries the fix. A member selected off such a call, `f(g().in)`, is a
DIFFERENT fault (the call's result dropped: 0 on the board, and a failed assembly at
a non-zero offset), unfiled -- the emitter binds the call (hoistStructCallArg), so no
program reaches it.

**A RECEIVE HAD NO TYPE** (2026-09-25). `exprType` answered "unknown" for `<-ch`, so
every store rule said nothing of a received value but the one asked of a bare name
(checkRecvAssign): `h.s = <-ci` put an int into a string as far as the C compiler, a
comma-ok's flag took any target at all, and a select clause asked its target only
by name. Found sweeping select receive TARGETS -- the statement forms were the same
row, and nobody had crossed a receive with them. A receive is typed by its channel's
element where that is a Kind, and a clause's value is built as the `<-ch` its
grammar keeps in two pieces (commRecvValue), so a clause's target is asked what a
statement's sole target is (checkRecvIntoTarget). **A value with no type is a row
across the targets**: before trusting a store rule, ask what it says of each kind of
value, a receive, a conversion, a call's result, as well as of each kind of target.

**A REVIEW IS A PROBE FROM OUTSIDE THE SWEEPS** (2026-09-26). A code review of the
tree (REVIEW.md, handed over by the user) found three silent compiler faults and two
wrong verdicts in one pass, none in a row any sweep had drawn. An integer range's
variable and bound were int whatever the operand: a uint32 bound above the signed
maximum ran zero iterations and an int64 one was truncated, silent on the host and
the board alike, and `use(i)` for a uint8 bound was refused -- the range sweeps had
crossed the operand's SHAPES (a variable, a call, a constant) and never its TYPE, and
**a rule that declares a variable is asked which type Go gives it** (the operand's;
a conversion to a named type, `range Count(3)`, is untyped to exprType and is
resolved from its name). A select's clause operands ran out of order: what rendering
a later clause's channel or value hoisted went into the statement's prologue, ahead
of the clauses before it -- the placement fault the for clause's POST had
(emitOwnPrologue), in the other statement that renders clauses inside itself; **a
statement that renders parts of itself asks where each part's hoisted statements
land** (selectCase.pro). And a spread append left its two operands to C's argument
order where the ordinary append bound its in order (bindEffectOperands): **a lowering
with two branches asks the ordering discipline of both**. The two verdicts: `ogo
test`'s runner asked Skipped() before Failed(), so a test that failed and then
skipped passed its package, and `ogo fmt` of a path it could not read exited 0. Each
fix is a run case or a unit test, and the range one a spec test of the refusals Go
makes as well: a float operand, and an untyped constant no int holds, which the
target had wrapped to 0. The select lesson, swept the same day across every other
place a statement evaluates a part of itself conditionally or late, found two more
of the same fault and nothing else: an else-if's INIT (`else if p := mk(mark(2),
mark(3)); p.x > 0` ran the marks ahead of the first test, and whether or not it
passed -- the else-if's TEST had its place, ifElse, and the init did not; the nested
if is emitted with emitOwnPrologue), and a receive clause's TARGET (`case
arr[idx(mark(2), mark(3))] = <-ch:` ran the marks before the select chose, and with
the default taken; the arm binds and stores with its own prologue). Else-if tests,
switch cases, loop conditions, `&&`/`||`, literal elements, nested arguments, binary
operands, index stores, copy, min and max all hold. **Where a statement renders a
part of itself that Go evaluates conditionally, later, or repeatedly, that part is
rendered inside emitOwnPrologue**; `grep -n 'emitOwnPrologue(' emit.go` lists the
places that do. The range lesson, swept the same way -- every statement that
DECLARES a variable (the range's forms, the select's receive, the comma-ok forms, the
type switch, the header inits, a multi-result declaration) crossed with sized and
named types and the variable's `%T` printed against Go's -- found one more: a string
range's rune was an int in the checker and in the C (int32 since, both), and beside
it two faults of `%T` itself, a channel spelled by its C name and a function type's
named types unqualified (typeNameForT spells a channel, an unnamed array and a
function type around what they hold now), and a program declaring an `error` with no
string of its own, which did not compile (the table names ogo_string; a string
method brings the typedef in). **`%T` against Go is the cheap oracle for what type a
declaration gives**: one printf per variable, and the twin says which are wrong.
The same day's domain round -- a command parser, a fixed-point PID, a varint
protocol with a ring buffer, a cog scheduler, a stack machine, an embedding
hierarchy, a sort library and a formatter, all matching Go on the host and the board
-- and a THREE-PACKAGE program (sensor, proto, cmd/rig; the Go twin built by a
script that prepends package clauses, `mktwin.sh` in the scratchpad) found a
REGRESSION of one day: the range's named-conversion fallback had asked
exprNamedType, which names the ELEMENT of an indexed or sliced aggregate, so `range
bs[:n]` over a byte array was "an integer". No run case had ranged over a sliced
array; one does now. Following it: a slice of a variable, `x := arr[:2]`, carried the
element's type (a slice suffix is an Index node; indexIsSlice tells them apart, and a
slice of a variable of a defined slice or string type keeps THAT type), and a method
called on a variable of an UNNAMED type -- `n.foo()` for `n := 5` -- was asked
nothing, the emitter answering "unknown package n". The rule that refuses it now
(unnamedTypeString) was WRONG first: it took "a kind and no recorded name" for an
unnamed type, and the checker records a kind while losing the name for a value
produced from one of a named type (`d := a + b`, an append, a conversion in
parentheses), so it refused six run cases. **A rule that refuses on what the checker
knows must ask what the checker fails to record, not only what it records** -- and
the corpus guard SHOWED it: 1166 files after, 1172 before. **`corpusdiff.sh` reports
programs with no twin in the BEFORE listing only; a newly refused program is a file
MISSING from the AFTER listing, so compare the two COUNTS as well.** Fuzzer seeds
1301-1500 on a P2-EDGE with this compiler: 197 passing, 3 outgrowing a cog, none
failing.

**TWO DEFINED TYPES OVER ONE KIND ARE TWO TYPES** (2026-09-26). The name-losing
shapes the rule above met were a row of their own: `type A int; type B int`, a value
of A produced by a conversion (`a := A(1)`) or an operation (`a + 1`, `-a`, `a << 2`,
`(a)`) into every position wanting a B -- a declaration, an argument, a return, a
comparison, a field, an element, a send, an append, a method of B. Thirteen of
fourteen programs Go refuses were accepted (`scripts/rejects.sh` over rej_named),
where the WRITTEN `var a A = 1` was refused in each. Two causes, one rule:
checkDefinedType asks for a KIND on both sides and the value's NAME of exprNamedType,
and a conversion to a defined type had no kind (factorType typed a predeclared
conversion and a function call, not a defined type's) while an operation had no name
(exprNamedType named a literal, a variable, a call, a conversion, a field -- and
nothing built by an operator). A conversion has its type's kind and an operation its
operands' named type now (operationNamedType: the shared name of the typed operands,
an untyped constant taking it; a shift its left operand's; a comparison none). So:
**when a rule is gated on what the checker records, sweep the SHAPES that produce a
value of the type -- a conversion, each operator, parentheses -- as well as the
positions the value goes into**; the positions had been swept before (FIFTEEN RULES)
with WRITTEN variables, and the shapes never. And an `append` into a slice EXPRESSION,
`append(back[:0], a)`, asked nothing of its element, where `bs := back[:0];
append(bs, a)` was checked: **a builtin that reads a variable's declaration reads the
sliced variable's too** (sliceOfVar). The full suite then failed two EMITTER tests
whose programs were invalid Go all along -- `return c + 0` of a Counter where an int
was declared, and `*c = v` of an int through a `*Counter` -- written when the checker
was lax and never checked since; the second was a gap of its own (checkDerefAssign
asks the pointee's name now). **When a new refusal fails an old test, ask Go about
the test's program before doubting the refusal.** The shapes beyond the operators,
swept next (rej_named3): a range value and an element of a slice or an array
declared FROM A LITERAL had the element's kind and not its name (inferVarFrom
recorded `elemKind` for `xs := []A{1, 2}` and `elemTypeName` only for the kindless
elements), a typed CONSTANT named nothing (`const ca A = 5` is a ConstDeclaration,
and exprNamedType read variables), a RECEIVE named nothing as a value (`v := <-ch`
recorded the element's name on v; `var b B = <-ch` never asked), `min` and `max`
had no kind and so no gate, and the range clause's `=` compared kinds where both
names were in hand (checkRangeAssign, after its kind switch). Seven of fourteen were
accepted; all refuse now. **The value-producing shapes of a type are a list to walk
whole**: a literal, a variable, a conversion, each operator, parentheses, a call, a
method, a field, an element, a range value, a receive, a typed constant, a
dereference, a type assertion, min and max, append -- and each rule about a type is
asked of every one of them. The KINDLESS categories, swept the same way (rej_named5:
a struct, an array and a slice defined twice, through every shape and position), held
in 16 of 17 -- kindlessCategory has decided them by name since 2026-09-20 -- and the
one gap was `append`, whose result is its first argument's type. Across a PACKAGE
BOUNDARY the row was open again, whole: ten programs against a Go twin module (the
scratchpad's `mktwin.sh`, since rejects.sh builds single-file twins), and another
package's call result, typed constant, element and range value, and operations on
them, all passed as a second type of that package or as a local one. The rule was
the same and the names were in hand (qualifiedValueNamedType); what failed was the
KIND gate in front of it, three ways: qualifiedKind answered for a variable only (a
call, an element and a constant now), rangeElem asked local declarations only (an
imported slice, array or channel now), and the parameter of another package's
function is spelled `lib.Count` here, which nameKind's plain lookup does not find
(resolved where the type is declared now). **Every row swept in one package is
swept across the boundary too, with the qualified spelling in every position** -- the
2026-09-20 boundary sweep asked what a correct program does, not what an incorrect
one earns. The interface and member rules (rej_iface) and constants into defined
types (rej_const) hold through every shape.
A CONSTANT DECLARATION was the row's last position (2026-10-05, found by a domain
program's `panic(err)` sweep reaching `const c = S("q")`): a conversion of a constant
to a string or a bool type was no constant at all to the checker, "S is not a
constant" (constConversion folded numbers only; the emitter's string fold took
`string(x)` and no defined type, constRuneStringFactor), and with it open, what had
been refused by that accident came through -- and its integer twins had been taken
all along: a constant declaration's initializer was folded and walked by no rule
(resolveConst keeps the walk's "mismatched types" and asks checkDefinedType), a
constant declared without a type named nothing (exprNamedType reads its initializer,
where it is declared, once), a conversion to a PREDECLARED type named nothing where a
variable of it did (`int(a) + b`), and `&&`, `||` and `!` over a defined bool type
were no operation of it (operationNamedType, sharedNamedType). 8 of 8 int and float
programs of the row, 5 of 6 variable ones and all 4 of a third row were taken. That
third: `&&` and `||` were not FOLDED, "no constant meaning", so `const d = true &&
false` had no value and no type and `var x int = d` built; they fold with Go's
precedences now, comparisons first, then && and ||, which the grammar's one flat
level does not carry -- left to right, `true || false == false` is false. The
emitter folds a bool constant the same way (foldConstBool) and writes its value: it
had written the expression into a static initializer, `ogo_string_eq(...)` for a
string comparison, which no C compiler takes there. **A rule refused by accident
is a rule nobody wrote**: widening what is a constant showed four rejections that
had come from "not a constant", and the verdicts of 5,348 probe programs, HEAD's
against the tree's, showed nothing else moved.
The emitter had the operators' half SILENT: `x := p && q` of two Flags was typed a
plain bool (inferNodes answered every RelOp with bool), so `%v` printed `false` for
Go's String() of the Flag -- the value-producing shapes of a type are a list to walk
whole, and the logical operators were not on it (logicalNamedBool).

**A PROGRAM OF SIZE ASKS WHAT NO SWEEP ASKS** (2026-09-27). p2-11, a PDP-11 emulator
and the first OctoGo program of any size, handed over six findings
(`../p2-11/OCTOGO.md`, measured on a P2-EC at 160 MHz), and not one was a wrong
answer: the sweeps ask what a program computes, and a program of size asks what it
COSTS -- build time and memory, the length of a line of C, clocks an operation. Three
closed in one sitting. (1) `l.rx, l.request = control(l.rx, 64, l.request)`, a call's
results assigned to the fields it reads, took 22.8 s to build, and two such statements
ran the compiler out of memory in collectFuncCross: each target HOLDS the call's
result, and the walk over what a call's arguments hold (viaEdges) came back to the call
itself at every level, branching per argument -- exponential in their number, and
correct C at the end of it, which no corpus guard or run case can see. **A walk over
what names hold carries its path** (a call on the path is not entered again); the hold
graph has a cycle the moment a value is stored into what its call reads. And **a
build's TIME is a verdict**: the run case that holds the shape asserts the output, so
read the time of a domain program's build. (5) An array literal of 8000 uint16 was one
line of C of 72,000 bytes; mcpp's line buffer, NBUFF, is 65,536, and its fatal-error
path is `longjmp(error_exit)`, whose setjmp `internal/mcpp_main.c.diff` removed -- so
what the user saw was libc's "unsupported setjmp/longjmp usage" panic under `flexcc
crashed:`, the NAME of that path, not the preprocessor's message. A line over 4000
bytes is wrapped at `, ` outside literals and a string constant written as adjacent
pieces of 1000 (wrapLongLines, cQuote; TestEmitCLongLines): **a line's length is a
limit of the backend** like a cog register. Any other mcpp fatal error still ends in
that panic, until a regeneration keeps the setjmp (the ccgo pin note under Code
generation). (6) `ogo fmt` disagreed with gofmt in three places -- the comment column
of a const block where only the first spec has a value, `for i := 0; ; i++`, the
second line of a call's arguments -- on sources that ARE Go once given a package
clause. TestFormatMatchesGofmt runs the RUN CASES through gofmt, and no run case had
those shapes; **a domain program's source through both formatters is the formatter's
probe** (TestFormatGofmtColumns holds these; gofmt's tabwriter rule is that a trailing
comment is a CELL, so the cells before it align). The other three are the backend's
handling of the C, all in clocks. (2) A named constant was `static const int n =
1000000;`, so the backend read the constant from hub RAM (`rdlong`) where it was
used: 71 clocks an iteration for a loop bound against 60.5 for the literal -- and the
read decided INLINING, the backend inlining by size: `return m.traps&3 != 0` inlined,
`return m.traps&aborts != 0` for `const aborts = 3` called. CLOSED the next day, with
the finding below: a constant is its value where it is read, and the named program
builds to the literal's binary. (4) A runtime check is a call:
`ogo_nil_machine_ptr(m)` at a receiver's use and the index check each call a helper
with a branch in it, which by (3) is not inlined, and a function calling one grows
past the inline threshold itself -- a method testing a field of its receiver 215
clocks checked and 24 with `--unchecked`, `m.r[i&7] += uint16(i)` 79 against 36.
CLOSED 2026-09-29 for the small functions, which the backend is TOLD to inline (see
"A CALL IS DEAR" below). (3) A call and its return cost about fifty instructions, a
switch is a chain of compares in case order (one of sixteen cases 160 clocks on
average), and only a body without a branch is inlined by the backend on its own;
that is the backend's, and stays as a fact programs are written against (the
emulator, rewritten for it, runs 5.3x).

**A CALL IS DEAR, AND THE BACKEND INLINES WHAT IT IS TOLD TO** (2026-09-29). The
check was the least of what a runtime check cost: the backend inlines by itself a
function of about six IR instructions (`AnalyzeInlineEligibility`, spin2cpp's
backends/asm/optimize_ir.c), which a one-line method is until it has a check in it,
so the checked build CALLED what the unchecked one inlined, and a call and its return
are pushregs and popregs in hub execution, 100 clocks and more. flexcc reads the
keyword `inline` and ignores it; what it listens to is `__attribute__((inline))`,
written after the declarator of a DEFINITION and nowhere else (before the type it
breaks the type, on a prototype it does not parse), which raises the limit to a
hundred instructions. The emitter writes it as `OGO_INLINE`, a macro that is nothing
off `__FLEXC__`, on a function `inlineCandidate` takes: six statements at most at any
depth, parameters AND result scalars of the C, called by name somewhere, statements
times call sites 96 at most, and no defer, go, select, label, goto or function
literal. On a P2-EDGE at 160 MHz, checked: a method testing a field 51 clocks a call
for 211, a setter 67 for 229, two accessors 102 for 395.
Every number in that policy is a COST measured, and the costs are the backend's
registers and the program's size, not time: **every inlined copy brings the registers
of its locals to where it lands**, and nothing gives them back between the arms of a
switch. Marking every function failed four run cases and p2-11; a budget of eight
statements failed p2-11 (`fit 480 failed: pc is 486`) where six builds; a helper of
six statements called in four hundred places made 20 KB into 81; a result of two
ints is a struct of the C, four registers a copy (84 for 36 in a switch of twelve
cases); and an array or a struct holding one, lowered to a pointer and copied to a
local, is a function the backend inlines under no mark, so the mark would say
nothing. **A policy is measured by what it breaks**: the corpus dump read through a
classifier (the marks stripped, 1185 programs the C they were), both dumps through
`scripts/cccorpus.sh` (no run case and 11 of 400 fuzzer seeds outgrow the cog
marked, all "fit 480 failed"; of 1156 built both ways 285 are smaller and 191
larger, 0.35% in all), p2-11's build (38 marked, 371,924 bytes for 365,320,
4.7 s for 3.3), and the backend's inliner itself on bodies larger than it takes on
its own -- `make board` with every function of three statements marked, green --
before the policy was written.
And **no program fails to build for having been made faster**: `ogo build` and `ogo
test` compile the marked C, and where the backend answers "fit 480 failed" or
"exceeded local register limit" they emit again without the marks and compile that,
saying nothing of the first attempt (`compileMarked`, `outgrewCog`) -- a program
that fits neither way is told what the second said, which is what it was told
before, and since 2026-10-03 which of its own functions hold the most local
registers, read from the listing (`cogHint`; the backend names none); any other
failure is reported as it is. A domain program's `main` of six sections, 140
registers, built checked and outgrew the cog only `--unchecked`: the C is the same
and the backend's allocation is not. `--no-inline` asks for it outright and builds v0.45.0's
binary, for the benchmark and for p2-11 alike, which is how a regression is told
from the inlining. The fallback is whole -- a program near the limit loses every mark
at once -- and a stepped one is where to go if a program shows the cliff.
What the backend does with a mark is its own: a recursive function stays a call, and
so does one that leaves through more than one jump, a label needing a unique jump to
be removed -- ONE early return is inlined and two are not, so `nz(v, sign)` of two
tests and three returns was marked and called, 83 clocks. A single exit reached by a
label for EACH return is inlined (measured in C first, with the if-else chain, the
nested ifs and a flag, which are inlined as well), and `singleExit` writes a marked
function of three returns or more so: its value in `_ogo_rv`, `{ _ogo_rv = v; goto
_ogo_exitN; }` for each return, the labels and one return at the end -- 29 clocks
for nz, 27 for 68 for clamp. It rewrites the TEXT of the body, which emitFuncDecl
holds in a buffer, and nothing it is not sure of: a body where the word return stands
anywhere but on a line of its own is left alone. The rewriting is the same on the
host, which is what verifies its meaning; the mark is nothing there, so **that the
copies are right where they land is verified on the board and nowhere else**, and
what holds the inlining off the board is the LISTING: `TestBuildInlines` asks that
the checked program has no call of an accessor left, and that `--no-inline` has
five. The fuzzer writes a small function of several returns into every program
since 2026-09-30 (see the smith notes): the rewrite is in 1996 of seeds 1-2000, and
seeds 1-200 on a P2-EDGE pass with it inlined, 15 outgrowing a cog and none failing
-- until then the lowering was in 7 run cases and no seed. The marks before it:
seeds 25-200 on a P2-EDGE with this compiler, 168 passing, 8 outgrowing a cog as
they did before and none failing, 167 of the 176 programs with a function marked.
It is an OPTION of the emitter, `Inline()`, as `Checked()` is, and not its default:
thirteen tests pin the C of a small program verbatim, and bare `EmitC` stays the
plain C they pin. **Whatever emits what a build emits passes both** -- `ogo build`
and `ogo test`, the run tests, the fuzzer's oracle, `scripts/dumpc`, dumpcorpus.sh's
test -- and a new such place that passes only `Checked()` tests a program nobody
builds.

**A STRUCT THE BACKEND DOES NOT RETURN IN REGISTERS IT RETURNS ON A HEAP**
(2026-10-13, found sizing the testing package's subtest naming). spin2cpp's
functions.c gives a function whose result TypeGoesOnStack (frontends/common.c: over
16 bytes, an array of non-longs, or a struct not longOnly -- a member that is not one
long, a nested struct of more than one long included) a COPYREFTYPE result and
no_inline, and CoerceAssignTypes (frontends/types.c) makes EVERY `return` of one copy
the value into `_gc_alloc_managed(size)`, "to persist beyond this function": a block
of a garbage-collected heap of 1 KB a call, the collector (sys/gcalloc.spin) scanning
Hub RAM from 0 to the stack pointer when it fills, and a failed allocation answering
0, which the copy then writes over. Parameters are not so, a by-value struct argument
going to a stack temporary. Measured on a P2-EDGE at 160 MHz, a function of (int,
bool): 1689 clocks a call at least, one call in sixty-odd 883,401 (5.5 ms), and 11.3
million (71 ms) in a program padded to p2-11's 378 KB; written through an out
parameter, 141 every call in both, the small program 17848 bytes before and 9532
after. It was Go's commonest results -- (int, bool), (T, error),
(string, bool), (int64, bool), ([]T, bool) -- any struct with a byte or a bool, the
Builder's writes, append's ok form and a channel's struct element: 87 run cases,
none of the 321 fuzzer seeds counted (the generator's aggregates hold arrays, which
took the out parameter already), and p2-11 in 26 places (fat's (File, error), rk11's
report, dl11's control), each program carrying some 8 KB of collector besides. Every
such result is written through the out parameter a struct holding an array already
took (structOutOf asks heapReturned, which mirrors the rule over cLayout's layout,
longsOfFields), the runtime helpers write theirs through a pointer, and
chanStructByPtr takes such an element. The out path had been walked by structs
holding arrays alone, and widening it met four rows none had: `return f()`
forwarding a call it could not name (forwardedOutCallC assigns the value) or
widening the results into interfaces (widenForwardInto), a literal of several
results called as a statement, and a PROMOTED method -- declaredCalleeC named the
outer type's, and outCallC handed the outer receiver (outRecvC). And `make board`
found a fifth the host could not: a VALUE receiver read through a call,
`bus.ch(1).which()`, went to the out-parameter call as `*ogo_nil_Chan_ptr(ch(...))`,
and the target's compiler passes a struct of N longs by value from such an
expression evaluating it N times -- the call ran twice, once under gcc. outCallC
binds what a call answers first, as the by-value path did. The same backend fault
is OPEN in the emitter for a by-value ARGUMENT, `take(*getp())`, a call through a
function value and a send: N calls for N longs, 2 to 4, measured on a P2-EDGE; a
return, a literal's element, a field store and a struct with a sub-word member are
right (the held list of backend faults, 13). Held:
TestTargetBuild reads every run case's listing for the allocator (heapFree in
board_test.go, so every test building for the target does), and
TestBuildNoBackendHeap holds the rule both ways, no heap for the shapes the backend
puts there and no out parameter for those it returns in registers -- each failing
on its planted fault, the guard on HEAD's Builder. p2-11's binary 11 KB smaller, its
test binaries 8 KB where they had a site, its registers and build time unchanged.
**A promise the language makes about the hardware is checked in the listing**: "no
heap" was true of OctoGo's C and not of the binary.

**A CHECK THE PROGRAM PROVES IS NOT WRITTEN** (2026-10-02). p2-11's profile (its
OCTOGO.md, 3) put a checked build 14% behind an unchecked one, and two of the
reasons were checks that could not fail. A receiver read a field at a time was
nil-checked at every read: `ogo_nil_Machine_ptr(m)` six times in a method of six
statements, each a branch, and enough of them that the backend would not inline
the method. And `m.R[ir>>6&7]` over eight registers was bound-checked, the backend
seeing no more through `ogo_bound` than that it is a compare. A pointer parameter or
receiver the function never writes, declares again or takes the address of
(nilQualifies: bindWrites, bindSelfAddr) is checked by the first statement of the
body's own list that dereferences it on every path, and by none after it
(emitTopStatement, nilDerefStmt): what that list has run is run on every path to the
statements after it and to whatever is nested in them, a label clears it, a goto
reaching it past them, and a lifted literal starts its own. "On every path" is read
off the AST and confirmed by the check having been emitted; not counted: a
branch, a loop, the operands after the first && or ||, an address taken, a deferred
or a started call. The gate is in nilCheckedC, by the pointer's C text, since a dozen
sites call it with their own. An index is unchecked where its shape keeps it below a
constant extent (indexInRange, indexBound): a constant, `x & k`, unsigned `x % k`
and `x >> k`, an operand of an unsigned type. Measured statically on a method of the
emulator's shape: 131 instructions and 22 calls checked, 68 and 8 without the two,
and inlined. Of the corpus, 353 of 1201 programs lost 663 nil and 32 bound checks
and changed in nothing else but one lowering: a compound assignment through a
checked pointer had bound the target's address (`_ogo_t = &guard(f)->x`), and
through a plain one writes `f->x op= v` (scripts in the scratchpad: the classifier
unwraps every check in both dumps and asks that the rest be equal). **A check the
emitter writes is a cost the program pays at every run; one Go's own compiler
proves away is one this one should**, and the board, not the host, says what it
was worth.
The same day a reader of the Parallax forum thread pointed at the `getword`s in
p2-11's listing, and the same reasoning took two more: a cast narrowCType asks for
is not written where the level's value cannot leave its UNSIGNED narrow type
(levelFits, operandFits: an AND where either side is in range, a right shift, a
division, a remainder and an AND NOT where the left is, an OR and an XOR where both
are; a longer level's prefix is its own level, cast or proved, so it is in range),
and a switch on an integer narrower than int holds its tag in an `int` (the
switch-guard path of emitSwitchGuard), which the backend compares without extending
it again at every case. The backend zero-extends at each cast AND at each read of a
narrow variable, so the second matters as much as the first. On the host gcc
promotes every narrow operand to int, so a dropped cast changes no C type there; the
target's compiler types mixed operations its own way (flexprop#114), so **a change
to how narrow values are written is measured on the board**: 55 generated programs,
1,400 expressions over uint8 and uint16 with every operator, edge operands and
nesting, all equal to Go there. p2-11: +4.1% checked, +3.6% unchecked. Not done: a
narrow LOCAL held in an int, which would end the read-side extensions too and has to
narrow at every store.

**A READ IN A LOOP IS MADE ON EVERY PASS** (2026-10-03). p2-11's PASM core work asked
whether the backend may keep a package variable in a register across a loop, which a
cog spinning on a flag another cog writes, and its console's ring buffer, rely on not
happening. Go calls such a program a data race and lets the compiler hoist; OctoGo has
no `volatile` and no sync/atomic. The user chose to DEFINE it (specs.go, "Memory shared
between cogs"): a loop makes its reads on every pass, none kept across a wait; a cog's
writes reach Hub RAM in program order, so a value written before its flag is read
after a test of the flag; with no write, branch, loop or wait between them, reads may
be merged or reordered and two writes of one variable merged; a value of 32 bits or
fewer is accessed whole. What makes it true is the backend at its DEFAULT -O1, which
`ogo build` passes (no -O2): its read merging (FindNextRead, optimize_ir.c) stops at a
label, a branch, a write and a wait, its CORDIC reordering moves reads past reads only,
and -O1 has no CSE. **The rule is known at -O1 only**: -O2 adds CSE, which may reuse
inside a loop a value computed before it (loopCSE, cse.c), and aggressive-mem, which
lets FindNextRead cross conditional jumps -- one spin shape tried at -O2 kept its read,
which says nothing of the rest -- so a change of flags is measured against
TestBuildSharedVariables
(internal/build), which reads the listing: every loop of a ring-buffer program reads hub
RAM or calls what does, checked, unchecked and `--no-inline`. The run case "package
variables two cogs share" holds what it does on the host and the board. Measured first
on the board: five spin shapes (a global, fields through an inlined pointer method, a
bool with work in the body, an element through an inlined call, a loop writing another
global), checked and unchecked, each with its read inside the loop.
Checking the rule found a SILENT backend fault older than it: flexcc's simple loop
conversion (CheckSimpleIncrementLoop, loops.c, -O1) rewrites `for (i = 0; i < n; i++)`
whose body does not use i as a count down from n read ONCE, asking nothing of n but
that it is a constant or a name -- a local the body lowers, a global, a global a callee
lowers all ran their first count (doc/loop-bound-read-once.c: 5 5 5 for gcc's 3 3 3; flexprop#119, reported the same
day with a fix tested natively: test_offline unchanged, of 1261 programs only the
reproducer built differently).
OctoGo reached it through a for whose first clause ASSIGNS a variable declared before
it, `var i int; for i = 0; i < n; i++`; `for i := 0; ...` is a declaration, which the
conversion does not match. The emitter writes an assigned first clause ahead of the
loop since, `i = 0; for (; i < n; i++)` (one corpus program of 1210 changed); the run
case "a for loop whose body lowers its bound" printed 5 5 5 on the board before it.

**A CONSTANT IS A VALUE, OF THE TYPE IT MEETS** (2026-09-28). p2-11's next finding
was a silent one: `b-a < patience`, for a `const patience = 10000` and a uint32
difference past 2^31, was true on the board and false in Go and on the host. A named
constant of 32 bits or fewer was a C OBJECT, a `static const int`, and an object has
a type of its own where a Go constant takes the type of what it meets. flexcc
compares an unsigned operand with a signed one as SIGNED numbers unless the signed
one is a constant expression of no negative value (CompileComparison and
IsUnsignedConst, frontends/types.c), saying "signed/unsigned comparison may not work
properly"; and it types an operation of two operands of one size by its LEFT one
(MatchIntegerTypes), so `c / u` was a signed division for a signed c -- on the host
as well, where the divisor's zero check handed it back as an int
(`doc/mixed-sign-operands.c`, measured on a P2-EDGE; flexprop#114, reported the same
day with a change giving C its own rules, tested natively: test_offline 588/588, and
of 1222 programs 121 binaries differ, each printing on the board what it printed
before; fixed upstream 2026-10-05 by spin2cpp bf72f733, 7.8.0-beta, with that change,
its two comparison rules widened from C to every language -- measured against the
C-only form on the same tree, no binary of ours moved: 1302 C programs, the run
cases', the fuzzer's and doc/'s, and 492 Spin and BASIC sources, spin2cpp's tests
and p2-11's objects, for P1 and P2). The emitter's spellings stay whatever upstream
does, the C they write being right under either rule. A bare literal had
been taught this long before (a `u` suffix in an unsigned level); the row is the
SHAPES an untyped constant is written in -- a literal, a rune literal, a name,
another package's name, an iota name, a parenthesised expression of them, a constant
written as a float -- crossed with the operators whose answer depends on the sign
(`< <= > >=`, `/`, `%`) on either side, for each unsigned type and a defined type
over one. Swept with a generated program per type, every shape but the bare literal
was wrong for uint32, uint and a defined type, and for uint64 the literal was too,
whose guard handed the divisor back signed (ogoNonzero64u). **One question, one
helper**: untypedOperandC spells an untyped constant operand for the integer type it
meets, in a level and across a comparison, the type resolved past its definition
(levelUnderlying). And the constant is no object any more: an integer constant is
its VALUE where it is read (intConstRef), as the 64-bit ones, the floats and the
strings were, which closed the clocks of a named constant with it: on a P2-EDGE a
loop bounded by one ran 69.0 clocks a pass for the literal's 56.5, a loop calling a
method of one line reading one 72 for 32, and both build to the literal's binary
now. **Two programs that should cost the same are compared by their BINARIES**: the
same sha256 is the same clocks, and needs no board.
Every reader of the fold maps matters once a constant is read from them, and a
sweep of SCOPES found them wrong three ways, each older than the change. The maps
were asked for the bare name first, and the main package's constants ARE keyed by
their bare names, so a library's `const Name` was main's inside the library's own
code (constKey resolves a name as a name is resolved: a block's constant, then the
CURRENT package's). A block constant's value, width and class outlived its block
(enterScope restored constInt and not constVal, constWide or constHuge). And a
declaration recorded over an older one of its name kept the older one's flags, the
maps being set and never cleared. The checker had its part: a block's constant is in
scope AFTER its spec, `const n = n + 1` reading the n outside it, so its expression
is read before its name is declared (declareConst in check.go), and the emitter
reads a spec whole before it records any of its names (evalConst, then declareConst:
`const n, m = n + 2, n + 3`). **A map keyed by a source name is asked through the
one function that knows what the name means here.**
A constant written as a FLOAT is the same row from the other side: `var u uint32 =
3e9` stored 2147483648 on the board, flexcc clamping a double converted to a 32-bit
unsigned, `var t int64 = 1e9` did not build, and `u + big` for a `const big = 1e4`
was 1333788678 for Go's 3000. There the type wanted is known to
the checker alone, at the one funnel every constant meeting a type goes through
(checkValueOverflow), which records it for the emitter by the expression's place in
the AST, as shiftTypes is recorded (wholeConsts, wholeConstC). NOT at a conversion,
whose operand is the conversion's to lower: recorded there, `int64(float64(x))`
handed ogo_f2i64 a long long, which the host took and TestTargetBuild refused for
the backend's warning. Traps met. A change that touches every program using a
constant is past the corpus guard's reading, 140 of 1173 programs: it is read
through a CLASSIFIER -- each constant's value written for its name in the BEFORE
text, suffixes and temporaries normalised, then diffed -- which left 22 to read one
by one, and the 81 fuzzer seeds among them were run on the board. A sweep program
with a package variable nothing reads fails the host build on -Werror, which is the
fixture's. And dumpcorpus.sh numbers its files by POSITION across the tables, so
three cases added to the first table renumber the ones after: corpusdiff compares by
content and is right, a tool pairing files by name is not. And the fuzzer declared NO
constant, which is how the row lived through every sweep on the board, until
2026-09-30 (see the smith notes): its first sweep found `x &^ 6e3` complemented as a
double, the one operator of the row nobody had crossed with a float spelling.
An untyped constant's OWN type was the row's last cell (2026-10-03, OctoSmith seed
722 in a board sweep of v0.48.0): evalConst typed one by its operands, so `zero =
big - big` for a `big` past 32 bits was a 64-bit constant of value 0, spelled `0LL`
wherever it was read, and the target's compiler passes a 64-bit CONSTANT to a 32-bit
parameter as two words -- every argument from it on read wrong, `f(1, zero-38, 3)`
-1177923906 for -277, with only "Bad number of parameters" said, which `ogo build`
passes on and does not fail. An untyped constant whose value fits an int is an int
now, Go's default type for it; a 64-bit EXPRESSION argument is converted by the
prototype and was right. **A warning the backend gives a user's build is a fault
until shown harmless**: the sweep tool sets WARNED apart, and this was its one.
And a NAMED constant past 32 bits on the LEFT of an unsigned 64-bit `/` or `%`
(2026-10-04, OctoSmith seed 3298 in a board sweep of c81020d, 3001-3500: 469
passing, 30 outgrowing, this one failing): `big / u` was `408166956050LL / u`,
the row's literal having been taught and the name left to the fold, which spells
it signed -- 2^64 - big on the board for Go's 0, the host right. A constant past
the int64s, `1 << 63`, was the same in every spelling, untypedIntOperand reading
it as no int64. untypedOperandC spells both `ULL` beside a uint64
(untypedUint64Operand); only TestEmitCWideConstUnsigned holds it off the board.
**The fuzzer's board sweep finds what the host oracle cannot: a spelling only the
target's typing rule reads wrong.** The row was then generated whole, each unsigned
type and int64 and int32, plain and defined, with a constant as a literal, a name,
another package's, an iota, in parentheses, typed and as a float, on either side of
/, %, <, <=, > and >=, against a variable at its edges: some two thousand
expressions, all equal to Go on the board, four lines of the uint64 one wrong
before the fix. Its first draft found the neighbour Go REFUSES: an untyped
constant shifted by a variable count takes the type it would have alone and must
fit it, and `x := 408166956050 >> n`, `var y uint8 = 300 >> n` were taken --
18132866 and 5 on the board (typeShiftOperands asks intKindRange since).
A constant passing 64 bits on the way, `var a uint64 = 1<<64 - 1`, was the row's
POSITION cell (2026-10-13, found checking flexprop#122's fix): a local declared
64-bit took the one literal of its value (emitVarDeclInit), and a package variable
(emitGlobalInit) and a literal's element (emitLitElement) rendered the untyped
level, which has no type to fold at -- the shift helper in a static initializer, a
literal no C type holds, a negated long long in an aggregate, each a build the
target refused. Both fold at the declared type now (staticWideLit). **A step one
declaration form takes is asked of the others**: a local, a package variable and
an element are three writers of one initializer.

**WHAT A CALL HANDS BACK IS ASKED ONCE** (2026-09-28). p2-11 could not return an
error that came of a call given a local buffer, `if err := fill(buf[:]); err != nil
{ return 0, err }`: a declaration marks its variable with what its initializer
reaches of the frame, asking frameRefOf -- which asks the callee's summary -- and
then WALKED INTO the initializer as into a composite literal, a call's arguments
among its parts. So a result declared from a call held whatever the call was given,
in the seven of eleven binding forms that declare. The walk stops at a call whose
callee is summarised (summarisedCall); one nothing summarises is walked into still
(NewBuilder(back[:])). **Two answers to one question are a false refusal or a hole,
and the second answer hides what the first lacks**: the walk had stood in for what
frameRefOf did not ask, and the row -- every form a result is bound by, against a
callee handing its argument back or not, reached each way a callee is -- found 44 of
184 programs handing a reference to the frame out ACCEPTED, none through the walk: a
call through an INTERFACE handed back nothing (ifaceRetSummary); the values a
variadic call packs are what its variadic parameter HOLDS and the pack is an array
of the CALLER's frame, and they were asked as parameters of their own positions
(packAt, packedRef); a literal called where it stands, a method expression and a
method on a conversion were asked which parameters they hand back and not what those
hold. All ask callArgsRef. **A new way to call is a row there, and a new kind of
parameter -- packed, received, bound -- is asked what it HOLDS.** The checker's part
was found on the way: an array, a struct, a pointer, a channel and a function's name
were taken where a slice is wanted in every position, the mirror of a rule that was
there (checkRefAssign's "pointer wanted"), and a spread was held to the ELEMENT's
type. Its first version asked nonBoolOperand what the operand is, which names the
ELEMENT of `back[:]`, and refused sixteen run cases; the corpus guard's count showed
it. The destructured forms, `n, err := r.Read(buf[:])`, are the same row and held.
Known and not a fault: `return buf[0], fill(buf[:])` reads buf[0] before the call
here and after it in gc, an order Go leaves unspecified.

**A STATEMENT IN A HEADER IS THE STATEMENT** (2026-09-29). p2-11 wrote `if two();
ok {` and met a syntax error, which specs.go had on record: "Go also admits a send
or a call standing alone there; those are not provided". Status, not design. The
row is Go's SIMPLE STATEMENT -- an expression standing alone (a call, a receive), a
send, a step, nothing at all -- in every place a header takes one: an if's init and
an else-if's, a switch's, a for's init and its post. Probed before a line was
written, it held a SILENT fault older than the gap: the for TOOK a call for its
init and lost the loop. Its second ";" was read as its first is, in the checker and
in the emitter alike, which made an init of the condition it followed and a loop
with none of the loop: `for one(); n < 2; n++` was C's `for (n < 2; ; n++)`, built
for the target without a word, never calling one and never ending. The host's
compiler refused it, a statement with no effect, so no run case could hold the shape
and none had been tried on the board. **A form the host's compiler refuses is a form
nothing tests, and is run on the board by hand.**
The grammar reads a header as an expression first and decides by what follows, so
a statement standing there is not in the tree as the statement it is. Rather than a
rule for it in every pass, **the statement is put back once** (headerStmt,
headerstmt.go): an AssignHead and its Postfix made of the header's own tokens, built
once for a header and kept, since what the checker records of its parts by their
place in the tree is what the emitter looks up there. The checker hands it to
checkStatement and the emitter to emitStatement, in the block the header opens, and
a for's post that is more than one expression goes to the end of the body behind the
label a `continue` jumps to, as a post that needs a temporary does. So a call's
several results are discarded, a send is asked what a send is asked, and `x + 1` is
"evaluated but not used", with no rule written for any of it -- the for's post had
asked nothing of an expression but its names, and `for ; n < 2; x + 1` built.
The passes that read a body BEFORE it is emitted read shapes, and are the rows a new
shape has to be swept across: the statement in each header position against what it
does with a reference to the frame, direct and through a callee's summary
(TestEmitCHeaderStmtEscape). One hole, where it was looked for: a call is found in
the expression a header begins with, by every walker of expressions, and a SEND is
not an expression -- a callee sending its parameter from an if's init was
summarised as keeping nothing, and a local's slice went to another cog through it.
`eachStmt`, the walker the summaries share, hands out a header's statements and a
parenthesised one as the statements they are, and the binding scan reads them so.
The range copy, the init order, termination and scopes held. A statement in
PARENTHESES, `(f())` and `(<-ch)`, was the neighbour the rejects batch found:
refused on a line of its own as in a header, where Go allows both (parenStmt). 212
programs of the batch agree with Go. And the fuzzer writes a call in a header since,
which is what keeps the row where no probe reaches (see the smith notes above).

**THE FORMATTER'S ORACLE IS GOFMT ON A PROGRAM'S OWN SOURCES** (2026-09-28). p2-11
reported one shape, `b < c` on the line after `return a < b &&` coming back under
the `return`. It was a row -- every continuation line but a call's arguments and a
literal's body -- and go/printer's rule is per NODE of Go's tree: an indent at a
line break, taken back after what followed, so the levels add and follow Go's
precedences where the grammar has three flat levels (markIndents, indentBinary).
Then p2-11's sources went through both formatters (`scripts/fmtcmp.sh`), and eleven
of thirty-six differed where TestFormatMatchesGofmt agreed on all 777 run cases:
the sources were in `ogo fmt`'s layout, so `ogo fmt -l` said nothing, and the run
cases have no table of values with comments, no keyed literal of several lines, no
field without a comment between two with one. Every difference was a COLUMN. gofmt
aligns nothing itself: go/printer ends a cell with a tab, text/tabwriter makes a
column of a run of consecutive lines with a cell there, and a form feed begins a
new section. The formatter had four mechanisms, each measuring or remembering its
own way with its own idea of a run; it has one now, the tabwriter's
(format_table.go): cells and sections decided ahead of the walk (cellsBefore,
commentCells, sectionBefore), marks recorded where tokens LANDED, the text laid out
afterwards (alignCells, layoutTable). **A width is read off what was written, never
measured from the tree**: the measured one was four columns out for `[]int{1,
2}[0]`. **What begins a section is go/printer's and is copied, not derived**:
exprList's arithmetic over element sizes (a line of several elements, a size out of
proportion to the geometric mean of its neighbours'), a case, a parameter, the
operand continuing an expression, the statement after one of several lines, a
comment on a line of its own. A run is lines of ONE indentation, which is not the
tabwriter's rule and is safer than it: gofmt indents a selector chain after a line
with a trailing comment two levels, an accident of an indentation cell sharing a
column with text, left alone here with the blank line gofmt puts ahead of a comment
written in the column of a group's closing parenthesis. The line breaks came
last (format_break.go): what begins a line decides what is indented and what is
aligned, so it is decided first (markBreaks), and every test of "is this written
across lines" asks the OUTPUT's lines (spansLines), not the source's. Found on the
way, each
older than the change: a comment at the end of a file was written TWICE, the EOF
token being the tree's last and the flush after the walk writing its separator
again; a comment ahead of any closing brace stood with the brace; gofmt's blank line
between declarations of different kinds was never put in -- nor is it after a
declaration with a trailing comment, which is go/printer's doing and what gofmt
writes. **A formatter test holds its expectation against gofmt where there is one**
(gofmtCheck): an expectation written by hand is the formatter's own opinion.

**PRINTING A VALUE IS A ROW** (2026-09-23). `printf("%v", x)` of an ARRAY printed the
address of its storage wherever x was not a bare name -- a literal, a field, an
element, a row, a call's field, a deferred capture -- silently on the board, and
only a variable and another package's array printed its elements, which is all the
run cases printed. Found by a probe of something else: the fix for the binding above
printed an array argument, and the array read wrong for a reason of its own. So a
print is swept like a store, across every way a value is reached, for each kind of
value; and for arrays the multi-dimensional ones too (%v prints them row by row since,
and the element-wise verbs since 2026-09-25, emitElementwiseArrayND). A TYPING question asked of every printed
argument must be cheap and pure: `arrayShapeOf` renders a call it passes, which lifted
a function literal argument a second time -- the corpus guard showed it as one changed
program -- so it is asked only of what `inferCType` cannot type. A CALL's array
result was the cell nobody printed until 2026-09-24, `println(mk(1))` refused where a
deferred print took it: the print binds it with its other arguments now
(`hoistPrintArgs`, `arrayCallArg`).
A PRINT HOLDS A LOCK (2026-10-18, found writing the stack checks' goroutine test):
`go work(5); println(<-out)`, with work printing a number before it sends, printed
nothing at all on a P2-EDGE, and so did a goroutine's panic while main waited in such
a print -- the simplest program a goroutine can be in, and no run case had it: each
one printing from a goroutine while main received printed a string, which goes out
through putchar without the lock, or bound the receive first. The target's compiler
writes a printf of a constant format as its own print calls between `__lockio` and
the store that frees the lock, and evaluates the arguments in between, so main took
the lock and waited in the receive while the goroutine waited for the lock. A wait of
500 ms put into main's argument delayed the goroutine's panic by exactly that, and
plain C with a cog printing while main waited outside a print showed nothing of it. A
print's argument with an effect is evaluated before the print now, one argument as
several were (hoistPrintArgs): 175 of 1378 corpus programs changed, each by that
binding alone. **What the backend makes of a library call is read in the listing for
what it holds while the arguments run.** **A goroutine's output is asked with main
waiting in each way it can wait, a print of a receive among them.**

**A TEMPORARY IS A COG REGISTER** (2026-09-20). flexcc gives every C local one
(`local_N res 1` in COG_BSS) out of a pool the assembler checks with `fit 480`,
shared across functions so the deepest call chain is what spends it -- and overflow
is a build ERROR, not a warning: `error: fit 480 failed: pc is 483`. Binding one
more value per print, to get printf's argument order right, broke `TestTargetBuild`
on a run case whose C was correct; the fix was to bind only the arguments a method
called while formatting can REACH (`printArgUnreachable`). So an emitter change that
binds values asks which of them it has to, and `grep -c '\tres\t1' prog.p2asm`
measures what a program spends. It gives back a SCALAR temporary -- a hundred
blocks of `int t = f(k)` spend 21 -- and never a STRUCT-valued one or a compound
literal, so those are paid at every site: forty-five hex dumps in one function,
each binding a string header for the helper, spent 173 and failed (2026-09-25). And
flexcc INLINES a small static function with its locals, so a thin wrapper that
builds a struct for a helper puts the struct at every call. Measured on those 45
dumps: a converter call 127, a compound literal of pointer and length 61, a string
passed whole to a helper it is not inlined into about two a call, and a pointer and
a length read twice from a variable 19 in all -- so the byte helpers' bodies take
the pointer and the length (`_pl`) and the string forms are the wrappers
(`emitBytesVerb`). The costliest shape was the commonest: every constant string was
the compound literal `(ogo_string){"s", n}`, two registers at each call taking it,
so a command dispatcher of 25 `strings.HasPrefix(line, "...")` cases and 25 prints
spent 276 and failed, and a function of 200 such calls took FIVE MINUTES to be
refused, "exceeded local register limit" -- flexcc's time grows about as the cube of
such a function. A constant string is a file-scope header, named where it is used,
since (`stringLitName`); the same programs build in a second, at 35 whatever their
size. So a new lowering is asked what it hands a call BY VALUE. The rest of the row
is OPEN, measured the same day at 60 calls in one function: a slice of an array,
`sum(arr[:])`, 194 and failing; a struct literal, `area(P{k, 1})`, 250 and failing;
an interface conversion, `show(&gq)`, 131; and even a struct VARIABLE, `area(q)`,
133 -- in plain C that one is free, and the cost is flexcc INLINING the small callee
at each site with its struct parameter as a new local. A constant one could be a
static as the strings are; a general fix is the backend's allocator, which gives
back scalars and not structs.

A sweep of DECLARATIONS changes the KIND of the name it shadows -- a slice over an
array, an array over a slice, a scalar over a struct, a variable over a constant, a
local over a package variable, in a block, a clause and a parameter list -- and has
the value read the shadowed name: the emitter's maps are keyed by source name, one
per kind, and twelve of twenty-four such shapes were wrong until a declaration
learned to forget the other kinds (`shadow`) and to read its value first
(`declareCopy`). The checker had the same trap (2026-09-19): the literal-capture rule
tested a literal's identifiers BY NAME, so it refused a literal's own `i`, a field
`p.x` and a key `P{x: 1}`, and let a package variable of a captured name through --
the literal read the package's x where Go reads the local. It is asked of the lookup
now (`Scope.find2` records what leaves a literal's scope, `litOf`); a rule about what
a name MEANS belongs where names are resolved.

Known open items, all loud refusals or design walls (2026-09-17): a
local of an if's block whose view a parameter keeps past the if, `if len(key) > 64 {
s := Sum256(key); key = s[:] }` (the block rule asks blocks, not loops, and that
block runs once while the parameter lives; dom71, sweeps/param-block r01); a callee
keeping the constant string field of a struct that holds a view of the frame in
another field, `keep(&h)` for an `h := H{buf: a[:], name: "kept"}` (the summaries
give a string field no provenance of its own; dom72, sweeps/string-view o09), and
with it any field that can hold a reference, kept out of a struct that holds a view
of the frame in another -- `g = z.w`, `store(z.w)`, `z.keep()` for a z.w that is a
package variable's address (the holder marks are per variable, the summaries keep a
receiver's or a parameter's holdings whole; dom75, sweeps/field-holder, 23 rows); a
method storing what it is handed two pointers past its receiver,
`m.Readings[i].unmarshal(v, a)` for a batch whose Readings are a run of the caller's
arena (such a store lands where no rule can name; dom77); a slice literal's backing
read in an inner block, dated to that block, `rm.unmarshal(e, &a)` in a range over an
array of slice literals with rm declared before the loop, and `r.set(xs[i])` in a
loop (dom77); a field read of a value holding a pointer to a local, written out or
handed back by a method, for a `P{h: &h}` (the marks are one level; dom77,
sweeps/result-contents, 9 rows); a type whose bound is len of a package array
declared below it, the array's element type being declared below the type, `type B
[len(plan)]int` above `var plan [4]S` above `type S`, "non-constant array bound"
(types are resolved in source order, and S is not yet when B reads plan's type;
dom80); a function past the backend's limit for one function's locals, "exceeded
local register limit", named by no message (the backend stops before the listing
cogHint reads; dom80's were found by building parts alone); a comma-ok assertion in
a for clause's init, `for p, ok := x.(*T); ok; n++ {`, "assignment mismatch: 2
variables but 1 value" (the clause counts its values itself; a receive there
compiles; dom81); a parenthesised element type in a composite literal,
`[]([4]int32){...}`, a parse error (dom81), and in an array type,
`[256](func(*Server, Framer) ([]byte, *Exception))` (dom82, mbserver's); a string
conversion bound to a local, `str := string(b[0:1])`, "a string conversion needs
allocation", where Go's compiler makes a conversion that does not escape on its
stack up to 32 bytes (dom82, goburrow/modbus's ASCII Verify); a slice a method
hands back through a pointer to a local, kept, `gb = png` for a `png := c.PNG()`
of a `c := &qc` whose PNG returns package bytes, "cannot store a slice backed by
local png", taken for the local's storage whatever the method returns (the
summaries keep the receiver and the result as one; telling them apart opened
string-view b04; dom83, rsc.io/qr's PNG); two pointers past a parameter handed
back, `return u.pv.w.ptr()`, refused over package storage too (the summaries are
one level deep; dom83, sweeps/recv-in-param); a store into storage a call hands back,
`r := NewReader(&sr, nil); r.Reset(&rd)` of a local sr and rd, "it is stored in the
receiver r, which outlives this function, or may", whatever the call returns
(checkOpaqueRecv: a pointer a call hands back is opaque to a store's permit; dom85,
golang/snappy's Reader); a store to a local of an inner block named like a package
variable, taken for a store into the package's by the summaries, which are collected
before any local is declared (dom86's fix asks the parameters, the results and the
receiver first); a Builder passed by value, `count(sb)` for a `func count(b
Builder)`, "cannot use sb as Builder value in argument to count:
it is a struct" (a pointer is the spelling that works); an
array-returning call as a package literal element; a function returning an ARRAY
taken as a value, `mb := mkb`, "cannot infer a type" and, with the type written,
"cannot return an array beside another result" (a function value's type has no out
parameter for it -- an array BESIDE another result is one since 2026-09-24, held in
the result struct as its typedef and written through an out parameter,
resultCTypeIn); a function literal called and then read through, `func() P { ...
}().x` ("a function literal may only be called where it stands"), for any result
type, and one returning an ARRAY called at all, `func() Set { ... }()`; a method of
a call's array result deferred or started on a cog, `defer mk(5).Count()` and `go
mk(5).Count()` (as a value and a statement it works since 2026-09-24, and with the call
parenthesised, `(mk(1)).Len()`, since 2026-09-25, spliceParenArrayCall); a STATEMENT
beginning with a literal of a defined type, `Taps{}.Zero()`, a syntax error (as a value
an index or a method called directly on a literal of a DEFINED array or slice type,
`IS{4, 5}[1]`, `IS{6, 7}.Sum()`, works since 2026-10-06, namedArrayLitChain); a
field a BRACKETED literal lacks, `[]P{gp}[0].in.nosuch`,
"a []P literal cannot be read through this suffix" from the emitter, where the valid
form works (a call's result, a parenthesised value and a named literal are checked at
any depth since 2026-09-25, `getp().in.nosuch` and `(&gp).in.nosuch` being "type Q
has no field nosuch": walkSteps' missingAt); `[]byte(s)`
and `[]rune(s)` of a string VARIABLE where the copy is kept (a copy of a length
known at run time; a constant's converts since 2026-09-23, constBytesConv, and one
ranged over, measured by len or, the bytes, copied or appended from reads the
string where it is since 2026-10-15, stringSliceConvOf); a parenthesised function value started on a cog,
`go (h.f)(2)`, which works as a value, a statement and deferred; a deferred or
started call through a dereference with an index, `defer (*ps)[0](x)` and `go
(*pa)[0](x)` ("unsupported call target", and go's "only `go f(args)` ..."), where
the statement and the value work since 2026-09-22; the method expression of an INTERFACE type, `Shape.Area` (refused by name; a concrete
type's works since 2026-09-19); a method value on a local or a call's result (design: a method value binds its
receiver at compile time); an unnamed struct type mixed with the SECOND of two
declared structs of its fields (its typedef names the first, aliasAnonStructs), which
Go admits and the target's compiler refuses; printf's `%v` of an
interface under a width, and of a struct whose fields reach a pointer, an interface or
an exported String() (an interface value prints what it holds since 2026-09-20,
ifaceHeldPrintC, but the chain writing it cannot pad; a struct of numbers, strings,
bools and structs, arrays and slices of them prints under a spec since 2026-09-25,
a helper per type and spec, needStructSpecPrint -- written out at each print, a
function of thirteen overflowed the cog register pool); a PARENTHESISED HEAD as a TARGET where peeling does not reach it:
a conversion's `(*T)(p).x = 5` and `*(*T)(p) = 5` (`(p).x = 5`,
`(&p).x = 3` and the same through an index, an increment and a compound assignment
work since 2026-09-20, parenTargetBase, and a head that is a CHAIN, the send
`(&bus.ports[1]).ch <- 5` among them, since 2026-09-22, addrChainSteps). READING through one
works since 2026-09-20 (`emitParenChain` binds the head and walks the steps from
it), and a declaration from one since 2026-09-22 (`parenChainType`): `(&p).x`, `(get()).x`, `(*getp()).x`, `(getq()).a`, `(arr[1:])[1]`,
`("hello")[1:]` and `(&arr)[1]`, beside the `(*p).x`, `(a)[i]`, `(v).m()`,
`(&v).m()`, `(*T)(p).m()` and `(a - b).m()` that always did. A struct head is a
VALUE there, so a slice step on one is refused as Go refuses it; a dereference of
a conversion parenthesised as a TARGET, `(*(*[]int)(p))[0] = 4` ("only assignment to
a simple variable"; bound to a variable first, it works); `len` or `cap` of a BRACKETED conversion and a
reslice after one, `len([3]int(s))`, `len(([5]int)(a))`, `t := []int(s)[1:]`, and an
index of or a range over a slice-to-array one, `[3]int(s)[2]`, `A(s)[1]` (a named
type's `len(A(a))` works, and so does `[]int(s)[0]`); a method of a defined slice
type called where the value stands on append's result, `append(l, 9).Sum()`, or
started on a cog on a reslice, `go l[3:].Run(done)` (bound to a variable, both work);
an ELEMENT or another package's variable as a `range` clause's target, `for _,
q[0] = range ptrs`, `for _, geo.P = range ptrs` ("a range target must be a variable
or a struct field"); a chain after a slice step of an ARRAY OF ARRAYS,
`grid[1][1:][1]` ("this combination of indexes and fields is not supported yet"):
the walk would bind the row to a temporary, and C has no array value to bind (the
slice of slices' `rows[0][1:][1]` works, and a NAMED string constant's
`hexdigits[1:][0]` since 2026-09-20, which reads the folded value where the
literal's form reads its own); a LOCAL type that shadows a package type an EARLIER
local type named -- `type A struct{ n int }` at package level, then in a function
`type B struct{ A }` and after it `type A struct{ B }` -- which is legal, B's A being
the package's, and is refused ("type A has no field n"): the checker's scopes answer
a name with whatever the block holds when it is ASKED, not with what it held where
the name was written, so every later question about B's embedding finds the local A
(it was a stack overflow of the compiler until 2026-09-20; the emitter, lowering in
order, reads it right); a defined type that names ITSELF other than through a struct
-- `type Tree []Tree`, `type Step func(int) (int, Step)`, `type F func() *F`, `type
Pipe chan Pipe`, `type P *P` -- "emit: unsupported type", with no position: C names a
type inside itself through a struct's tag, and these have none (a struct holding its
own kind every legal way works, locally too, and so do an interface whose method
returns it and two structs through each other's pointers). The one such FUNCTION type
Go programs write, the state-function idiom `type stateFn func(*lexer) stateFn`, works
since 2026-09-23 (collectRecFuncType): its typedef returns a generic function
pointer, `ogo_anyfn`, a function named as a value is cast into it, and a call through
a value is made through `<typedef>_call`, the type of the functions it holds, whose
result is the type itself -- the callee cast, never the result, which is a cast of a
call the target refuses when an argument is a struct literal
(`doc/complit-arg-in-cast.c`). A PARAMETER of the type, `type V func(v V) V`, is
refused by name. The if and switch headers took only a ":=" init until 2026-09-23,
a gap specs.go RECORDED as the form provided, until a domain program wrote `if s,
keep = f.Apply(s); !keep`. No other grammar gap is
known: the ones recorded before all closed that day, and two nobody had recorded --
HeaderFactor had dropped the suffix from three of Factor's alternatives, and a string
literal took none at all, `"0123456789abcdef"[n&15]`. Two more surfaced the next day
from semantic batteries, not from the grammar: a select's comma-ok flag took a bare
name only, `case v, r.ok = <-ch:`, and a NAMED composite literal took no suffix, `P{1,
2}.x` (the bracketed one had). A battery that writes what Go programs write finds
these; reading the grammar did not. Two more on 2026-09-24, the same way: a later
target of a list took no call, `gp.y, getp().x = 7, 8` (LhsItem), and a select
clause required a semicolon before its closing brace, `select { case v = <-ch: a = 1
}`, which a switch clause and a block did not (CommClause) -- the three statement
lists are meant to read alike, and one did not. And one on 2026-09-29, from a
program of size: a header took no statement standing alone, `if two(); ok {`, which
specs.go had recorded as "not provided". **Check Factor and HeaderFactor
against each other when either changes**; they are meant to differ by one production
(HeaderFactor has no literal after a name, which is what keeps `if x == T {` a block).
(`ogo fmt` kept a statement's body on the line it was written on, `if c { v = 1 }`,
until 2026-09-28: gofmt decides every line break but an expression's, and
format_break.go decides them with it -- a function's body stays on its line where
go/printer's arithmetic says it is short, which is known once it is WRITTEN, so
FormatFile runs a pass more for each body found too long. The run cases were
gofmt's layout already; the fuzzer's programs were not, 21 of the first 150.) An
array a program only MEASURES, `var bound [n]int` read by `len(bound)` alone, is a C
local nothing reads, the length being folded: the target builds it and the host
harness's -Werror refuses it, so such a program cannot be a run case as it stands. (A
header's "=" list, `if a, n = k(3), n+1; ...`, was spaced as one value until
2026-09-25: the depth rule, headerInitTightOps, predated "=" in headers. A run case
met it first -- TestFormatMatchesGofmt runs the run cases through gofmt, which is how
formatter gaps surface.)
Latent ones, measured and not faults today: a store through a chain, `r.m[a()][b()]
= v()`, leaves its calls to C's operand order, which gcc 14 and flexcc both take left
to right (only the bare `name[i] = v` path binds them); and a value's call does not
run ahead of an index or nil panic in the target, `arr[bad()] = side()`, where Go
runs `side()` and then panics -- the comment in emitIndexAssign says otherwise and
describes one C compiler's choice. Only a program about to panic can tell. A method
called on a CONVERSION as a print argument, `println(T(3).bump(), g)`, was a fourth
until 2026-09-24: `pureCall` answered for the conversion and not for the call after
it, so the print was not bound and the host read g first (nodeHasEffect). A
variable read beside a call, `println(g, f(), g)`, is read in lexical order here,
1 4 2, where gc reads it after the call, 2 4 2: Go leaves that order unspecified.
A printf that FORMATTED as it goes was a third, and is fixed (2026-09-20): Go
evaluates every argument first and formats afterwards, so a String() with a side
effect was seen by a LATER argument reading what it wrote -- `printf("%v|%d",
stringer, calls)` printed the bumped count. A print whose formatting may call a
method binds every argument first now (`formatCallsMethod`), which is what the
hoist already did for an argument whose own expression had an effect. Found by a
domain probe over error values, not by the suite: the counter a probe bumps in
String() is exactly what makes it visible.

**The lifetime rules are asked of SHAPES, and a shape nobody asked about is a hole**
(2026-09-17, found while closing a grammar gap). `TestEmitCFrameRefForms` crosses
every form that binds a value with every kind of reference to the frame, each cell
beside a control over package storage; it found that parentheses hid a value from
every rule (`return (a[:])` compiled), that `var s []int = a[:]` recorded nothing,
and that no list form, destructured call, swap or `for` clause asked the rules at
all. **A new binding form, or a new way to write a value, is a new row or column
there** -- the same discipline `generatedConstructs` gives the fuzzer. The address
of an ARRAY or a SLICE literal, `&[3]int{...}` and `&[]int{...}`, was a value nobody
had written into it (2026-09-22): the addressed literal was recognised by a type
NAME, so every sink passed the bracketed spelling and `return &[3]int{7, 8, 9}`
returned a dead frame; it is two kinds there now (`addrOfArrayLit`). The SINKS
have the same property (`TestEmitCCalleeKeepsEscape`, 2026-09-18): a deferred call
was checked at its replay, when the local was already forgotten; a function literal
had no escape summary; a callee storing into a local receiver left the local
unmarked; and a local pointer was taken for the storage it points at. A new way to
CALL something is a new row there. `TestEmitCFrameRefSinks` is the forms matrix turned
around, five kinds through eight sinks with controls; it found the summaries following
no helper that returns its argument, `g = id(v)`. A new SINK is a new row there.
A method KEEPING ITS RECEIVER is the same hole from the other side
(`TestEmitCRecvKeptEscape`, 2026-09-19): the summaries asked what a method did with
its parameters and never with its receiver, so `lc.Save()` on a local, where `Save`
stores `c` in a package variable, left a dangling pointer in silence while `keep(&lc)`
was refused. `recvLeaks`/`recvEdges`/`retRecv` summarise it now; a new way to REACH a
receiver -- a field, an element, a slice, an interface, a pointer -- is a new row
there, and is crossed with `defer` and `go`: a deferred call asked the rule only of a
receiver one step from its variable (checkDeferLeaks), so `defer h.c.Save()` and
`defer arr[1].Save()` kept a local's address in silence until 2026-10-04 -- 8756 on
the board for Go's 7, read after the function returned.
A RECEIVER STORED THROUGH A PARAMETER was a row with no slot at all (2026-10-10,
found closing the errors package's open item): crossInto says which parameters a
parameter is stored through, and nothing said it of the receiver, so `func (m *M)
Reg(p **M) { *p = m }` was summarised as keeping nothing and `lm.Reg(&gp)` left a
dead frame's address in gp -- directly, through a relay `reg(m, p)`, a method
calling it, an interface, a method expression, a defer, a promotion: every shape of
the row was taken in v0.54.0. `recvInto` is the receiver's slot (storesInto sets
it, the recvEdges carry it with the arguments' owners, methodExprSummary shifts it
to parameter 0), and the call site asks it (checkRecvInto, from checkRecvAt and
checkIfaceRecvKept): a receiver of this frame stored through an argument that
outlives it, or that nothing here can name, is refused; through a local, the local
holds the receiver's address from there on. Beside it, an INTERFACE parameter is a
slot (pointerParamSlots), a store reaching it through an assertion or a type
switch's name -- errors.As's shape, `if d, ok := dst.(**E); ok { *d = src }` -- and
the caller's receiver handed on as an argument is an owner of its own, argRecv, so
`func (b *B) Set(v []int) { setInto(b, v) }` is a store INTO the receiver
(leakRecv), where it was a store through a local, which dies with the frame. The
call results were the same omission one level over: derivedEdges, retEdges and
viaEdges ran from a parameter to a parameter, so `gp = id(m)`, `gp = m.Self()`,
`keep(id(m))`, `return id(m)` and `x := id(m); gp = x` in a method kept m with
nothing recorded. An edge's end may be the receiver now, from < 0 for the caller's
and to < 0 for the callee's (handsBack, gatesHold; valueCallT.recv for a method's
receiver, recvEdge.via). **A slot a summary has for a parameter, it has for the
receiver**: the receiver is a parameter in all but name, and each summary written
for parameters alone left it out. TestEmitCRecvIntoEscape, TestEmitCRecvKeptEscape.

Asking it through an interface found the receiver rule for an interface value asked
at two statement sites alone: `defer s.Save()`, `h.s.Save()` and `ss[0].Save()`
kept a local's address for a Save keeping its receiver, and `go s.Bump()` handed it
to a cog, receiverFrameRef never asked of an interface (checkIfaceRecvKept at the
defer and chain sites, a chain judged by its root's mark; receiverFrameRef in
emitGo's interface branch) -- and receiverFrameRef had not heard of main's
outermost block, refusing `go lm.Bump()` there (outlivesCogs). Found writing the
probes, each older: `case **E:` was refused as naming no type where the assertion
`x.(**E)` was taken (casePtrToPtr, casePtrToPtrC); `**pp` of a `pp **int` had no
type, operandType taking one star and giving up at two, so `var s string = **pp`
reached C; and `n := 5; take(&n)` for an `any` was refused as "a value of type
int", the rule refusing a Kind's value going into an interface reading `&n` by its
pointee's Kind and only a variable with a written type having a name to say
otherwise.
The same day, the parameter's rule and the receiver's were found holding the same
leniency the other way round. checkIntoArgs let through a target it could not NAME
-- a call's result, a field or an element read out, a dereference -- as "left alone
rather than refused on suspicion", where only the callee's store is a finding and
the target's lifetime is the question: `fill(&le, pp())` for a pp returning &gp
read 1007 on the host for Go's 7. It refuses one now, as checkRecvInto did from the
start. And a receiver a CALL hands back, `id(&lb).Save()`, `gbAt().set(a[:])`,
`asSaver(&lb).Save()`, was `opaque` to checkRecvAt and asked nothing at all: what
the call returns is frameRefOf's answer now, a may (checkOpaqueRecv,
checkIfaceOpaqueRecv), the receiver rebuilt from the chain's own tokens
(opaqueRecvExpr: an import qualifier's member, which chainCText takes off the
steps, put back from the tokens before them -- compared as `e.f.ch(t) == PERIOD`,
a token's kind being a Symbol: `== '.'` compiles and never matches) and, for a
value the method takes the address of,
`mkHB(&lh).inner.Save()`, asked of the pointer it is addressed through
(opaqueRecvAsk); an argument stored into such a receiver is refused whatever it
returns. **"Nothing here can name it" is an answer for a refusal, never for a
permission**: a rule that lets an unknown through is the hole KNOWN MEANS MUST
names, from the other side. Next, frameRefOf answered nothing for a call's result
WITH STEPS, nor for a call through a call's result or an element, at any sink --
`gbp = idH(&lh).c`, `&idH(&lh).inner`, `mkS(&lb).p`, `idSl(a[:])[1:]`,
`id(&lb).Self()`, `pick()(&lb)`, `tab[0](&lb)`: 20 of 20 such programs built. It
answers now (callStepsRef: where the steps reach -- the result itself, what it
points at, or past a further pointer -- decides between what the call returns and
what that storage holds, callContentsRef; methodOnCallAt for a method on a call's
result, which directCall declines; valueCallSummary, the function type's union,
where callResultInfo types a value callee and names none). What a pointer result
points at is never the callee's frame, a return of that being refused, so its
contents are the handed-back arguments' contents and no part analysis is needed.
The callee's side of the same row came next, in the summaries, by shape: 15 of 18
programs a function writes with its parameter -- `gbp = idH(h).c`, `&idH(h).inner`,
`mkS(b).p`, `id(b).Self()`, `keep(idH(h).c)`, `x := idH(h).c; gbp = x` -- were
summarised as keeping nothing. A derivedEdge says how its sink reads the result now
(res: whole, contents, both -- resModeOf, by the callee's declared result type, no
local's type being needed: read through a pointer, a slice or a string it is what
the result points at holds, one step into a value a part of it, anything longer
either), and carries gates as the cross edges do (via), for a method called on
what a call returns (valueCallT.recvCall, recvCallOf; methodOfResult where
methodCallOf cannot walk the head, `pick()(b).Self()`). callExprsIn takes a method
on a call's result as the call it is, viaEdges walks a value with steps by its mode,
summaryHolds holds one by its whole value, and a return reads it by mode (modeRets),
the return's own calls no longer saying it of the whole result (precise). Writing
the controls found the return's over-approximation older than any of it: every call
in a return statement was taken to be handed back whole (stmtCalls), so
`func valueAt(list *Node, v int) int { return find(list, v).val }` refused `g =
valueAt(&a, 2)` as storing a's address in an int, in v0.54.0 -- a function whose
every result is a number or a bool hands nothing back now (returnsNoRef; a uintptr
is an address, and counts). **A summary is asked what the value it records can
hold**: the shape says which parameter a value came from, and only its type says
whether anything of it can arrive.

What `make` allocates in a function is a backing array of the frame wherever the
slice is bound (`makeRef`, 2026-09-19; `TestEmitCMakeEscape`): only the declaration
from make was modelled, so a package variable given one from a function -- `main`
included -- held a view of a dead frame, and `s = make(...)` then `gs = s` compiled.
A SLICE has two marks answering two questions (2026-09-19): `frameBacked` says its
BACKING is this frame's, its holder mark says what its ELEMENTS reach
(`noteSliceElemRefs`, `sliceElemOrigin`). Only the first was kept, so an element read
out -- `g = s[0]` for `s := []*int{&x}`, or ranged over -- passed after a literal, a
copy, a reslice, a slice of a marked array, an append or a copy into it, and was
refused for the backing where only package variables were pointed at.
`TestEmitCSliceElemEscape` crosses the binding forms with element kinds; a new way to
bind a slice is a new row there. Writing a reference INTO an element of storage the
frame does not own is the same rule from the other side (`checkStoreThroughSlice`,
`checkCopyElems`, `checkAppendBacking`; rows in `TestEmitCSliceStoreEscape`).
The SUMMARIES follow a parameter through the callee's own locals and through every
shape a value is written in (`summaryRoots`, `summaryHolds`, 2026-09-19): they read
the parameter where it was named, so `w := v; gs = w`, `gs = v[1:]`, `gb = B{v}` and
a list, an append, a for clause or a send of any of them kept a view of the caller's
frame in silence. The analysis is by SHAPE -- no local has a type when summaries are
collected -- so how a value reaches a name has a KIND (`heldKind`): as its value, as
a part of something larger, or as its CONTENTS, an element or a field read out of it.
Contents are summarised apart (`crossContents`, `retContents`, `recvContents`) and a
call site asks what the argument's contents reach (`contentsRef`): `gp = v[0]` of a
`v []*int` refuses `keep([]*int{&x})`, while `gn = v[0]` of a `[]int` refuses
nothing. The kinds cannot be one: a copy's contents are the original's contents, a
struct literal's contents are the original itself, and taking one for the other
either lets a reference through or refuses every caller passing a local slice. A new
way for a callee to hold or write a value is a row in `TestEmitCSummaryThroughLocals`,
and a new way to read contents out of one a row in `TestEmitCSummaryContents`.
A call the summary pass cannot name by the callee's own name is followed too
(`TestEmitCSummaryIndirect`): an interface method is a call of every implementation
(`ifaceMethodCallsOf`), and a function value is followed through the holds to the
declared functions it may hold (`valueCalls`). A callback received as a PARAMETER
and called, `func each(v []int, f func([]int)) { f(v) }`, is recorded as a
`paramCall` -- which parameter is called with what of the others -- and the call site,
which knows the function it passes, asks that function's summary
(`checkCallbackArgs`); a callback handed on pairs the two edges of one call by their
`site` (`TestEmitCSummaryCallbacks`). A function calling its callback with its OWN
frame, `func each(f func([]int)) { var b [4]int; f(b[:]) }`, is recorded while its
body is emitted -- where `frameRefOf` answers exactly, which a shape cannot -- as a
`frameCall`, and every function handed to it is asked after all bodies are emitted
(`checkPendingCallbacks`), since the call site may come first.
A call through a function VALUE nothing can name -- a package variable set somewhere,
a field, an element, a call's result, a variable written on more than one path -- is
judged by EVERY function of its type the program uses as a value (2026-09-19;
`typeSummary` over `funcValueMembers`, collected by `collectFuncValues`: declared,
another package's, literals, method values, method expressions). Whatever reaches a
function value was one of those once, so the union is sound; it is by TYPE, so a table
of harmless functions is refused when a keeper of that type is a value anywhere, and a
per-location may-hold analysis is how that price would come down. A binding
A literal whose signature names a LOCAL type is typed by nothing before the bodies
are walked, so it joins its type's members when it is LIFTED and the union is
computed afresh at each call site; a call written before that literal is the one
place it is missed. A binding
`bindFuncValue` records is believed only where `boundFunc` says nothing can have
changed it (`scanBindings`): written once, or only by plain assignments in one block
of a function without a goto, never address-taken or method-called, never a package
variable -- before, a rebinding in a branch, a loop, a select or through `&f` left the
first binding in force. `TestEmitCFuncValueUnion` (and `...Packages`) is the matrix: a
new place a function value can live, or a new way to write one, is a new row there.
The SUMMARIES follow such a call too (`TestEmitCSummaryFuncValues`): a "type:" callee
is an edge target like a function (`typeCallee`), its union refreshed on every pass of
the fixed point as its members' summaries grow (`unionSummary`). This pass has no
locals, so it types what it can -- a parameter (a declared function's from `funcParams`,
a literal's read from its signature, `funcInfo.paramCType`), the receiver, a package
variable -- and a local through what it holds, a literal it holds among them (its
summary key resolves as a name would); a value only a call's result type
names is held as `?<type>` (`summaryCallResult`). A deferred call and a literal called
where it stands are calls here as well; neither was, so `defer keep(v)` and
`func(w []int) { gs = w }(v)` laundered a parameter. A call through a METHOD's
result, `s.handler()(v)`, is a call of the union its result names (`chainUnions`,
2026-09-21), as `pick()(v)` always was; the other item once listed here, a chain
whose base is a literal's parameter, no longer reproduced in any shape tried that day.
Calling a method's result as a STATEMENT is still a call shape the emitter refuses.
A method that keeps what its receiver HOLDS, called on a COPY, keeps what the
original holds (`TestEmitCRecvContentsCopies`, 2026-09-21): none of the copies was
followed -- a value parameter matched no receiver case at all (its method's arguments
went unfollowed too), a local's edges named what was stored INTO it and never what it
held (`w := W{v}; w.save()`), a value receiver handed nothing on, a field's, an
element's and a range value's method was no method call, and a goroutine's receiver
was not sunk. `copyRecvEdge` carries the callee's `recvContents` to whatever the
copy's contents carry -- a parameter's VALUE where the copy holds it as a part, which
no `recvEdge` flavour could say -- and a receiver reached past a pointer or into a
slice's backing is `recvParam` one hop behind a parameter and `recvOutlives` beyond.
A new way to reach a receiver's contents through a copy is a new row there. The
summaries record ONE level of contents, so a field behind a pointer, `through(T2{&lw})`
for a `t.p.save()`, is refused even when lw holds package storage -- as the direct
`gs = t.p.xs` always was; a deeper model is how that price would come down.
An ARRAY's element was no receiver to the summaries (2026-10-04, found probing the
parenthesised chain): methodCallOf followed an index into a SLICE only, so a callee
calling a method that keeps its receiver on `p[1]` for a `p *[2]T`, on `p.arr[1]`, on
a defined array type's element or on its own receiver's, was summarised as keeping
nothing, and the caller's local array was left in a package variable -- 8796 on the
board for Go's 7. An array's element is its own storage, no hop; a pointer-to-array
parameter is a root as a slice parameter is (`TestEmitCSummaryArrayElems`). Beside it,
three readers that took a narrower shape than their neighbours: summaryReach read no
address through a parenthesised head, `&(*p)[1]`, and a deferred or started method
was a call to the summaries only one step from its variable, `defer p.m()`. An array
of arrays is followed a row at a time (`curArr`, arrDim.row), and a method ending on a
row is its defined type's, `p[1].KeepFirst()` for a `*[2]Row`. **A new way to reach a
receiver is a row in methodCallOf, under a plain call, `defer` and `go`.**
A TYPE ASSERTION and a HEADER'S DECLARATION were rows nobody had written into
the lifetime matrices (2026-10-05, found by a domain program's decoder, which hands
out pointers into a caller's local pool, and the escapes written beside it). An
assertion hands back the pointer its operand holds, and no reader looked through
it: `keepT = r.(*T)`, the comma-ok and the type switch's variable kept a local's
address in a package variable in silence, -60641451 on the board for Go's 7
(assertionOperand, read by frameRefOf, summaryReach and callExprsIn as
unsafeConvOperand is; typeSwitchNameMark gives each clause's name the operand's
mark, a bound operand's from its expression). And the summaries read no binding a
header makes: eachStmt handed out a header's expression and send statements
(headerStmtsIn), never `if p := r;` or `switch p, n := r, 1;`, so a callee keeping
its parameter through one was summarised as keeping nothing -- 8664 for 7, in
v0.48.1 too. headerBindingsIn builds the statement such a header binds by, the
values rewrapped in the ExpressionList a statement writes, for the six passes that
read statements by shape. **A new place a pointer can stand -- an operand, a
header, a clause's name -- is a row in TestEmitCAssertLifetime's matrix, and a
statement form a header can hold is a row of eachStmt.**
The same day the emitter learned an assertion in the MIDDLE of a chain on any
operand, `h.i.(*T).s`, `pick().(*T).bump()`: chainCText binds the value reached and
asserts on the binding (hoistAssert), once per occurrence by the step's token in the
statement's memo -- a compound assignment renders its target twice, and the first
version bound and checked twice -- and the field walkers hand a chain holding an
assertion to it (emitAccessChain, accessChainType through renderedChainType). On the
chain's own variable, `e.(*P).x`, the variable is the operand, no copy: the first
version copied it, one cog register more, and the corpus guard showed it. Enabling
the lowering let a program Go refuses through, `var k int = pick().(*T).s`, which
the emitter had refused in its own words: the checker's walk past a call had no
assertion step (walkSteps, given the scope the chain is written in, callChain.at).
**A lowering that makes a shape writable makes it a row of the checker's walks.**
And an address through what a local HOLDS, `&h.p.n` for a pointer field p, was
the address of h to both the checker (escapesFrame) and the emitter (addrOfRoot),
which asked the root -- A RULE ASKED OF A ROOT MISSES WHAT A POINTER REACHES, from
the permissive side: a false refusal of an address into a package variable. An
address whose steps reach a pointer or a slice before the last is the root's holder
mark's question now (addrCrossing, addrThroughRef). Asking accessChainType from
frameRefOf reached chainCText's assertion step in a pass with no locals, a nil map
written -- the unchecked run of a run case crashed; the step answers nothing there.
A FIELD of another package's struct with a method on it, `f.ID.Node()` for an `f
*lib.Frame` (2026-10-05, a frame router of two packages): fieldTypeName answered a
field's type name only where it was this package's, so the method was asked of the
Kind the type is defined over, "type uint16 has no method Node", in v0.48.1 too; and
callChainWalk gave up at any variable of another package's type, so once the method
was found its arguments and result were asked nothing. The walk goes on through
such a field and takes the package as its home there, as its method step does.
A store through a pointer no NAME holds was the summaries' next row (2026-10-04,
found making `(*f())[i] = v` writable, which the emitter had refused): a callee
storing its parameter through a call's result, `gethp().p = v`, `fa()[0] = v`, in a
list or a for clause, was summarised as storing nothing, and `keep(&x)` left a
local's address in package storage -- v0.48.1 builds it. Such a store is taken to
outlive every frame (storedThroughUnnamed, exprThroughUnnamed for a clause), the
pointer's end being out of sight; TestEmitCSummaryThroughUnnamed. **Making a shape
WRITABLE asks the summaries what they read of it** -- the callee form is a store
nothing had reached while it did not compile, and the shorter spelling beside it had
been open all along.
The row whole, the next day: a star over a call (`*pq() = v`, its call the last step),
a method on a call's result keeping its argument (`gethp().set(v)`: methodCallOf had
no case for a receiver that is a function's result, and fieldMethodSuffix took no
call ahead of the method), `copy` -- read as no store at all (copyStores: the
source's ELEMENTS into the destination, a package's or an unnamed one sunk, a name's
through it) -- and an element of a slice PARAMETER (pointerParamSlots takes one
whose elements can carry a reference, so the call site decides by what it passed).
Five holes, all in v0.48.1. The summaries read SHAPES, so the first version of the
slice slot refused an encoder, `dst[i] = p.payload[i]`, as keeping p's contents --
the corpus guard's one new .err file -- and the element type decides since
(carriesReference; copyMayCarry for a copy's destination, a package array's from
arrayVar). The price left: pointers copied into a LOCAL buffer through a callee are
refused, the summary having no slot for contents stored through a parameter. The
net for false refusals was every probe program of the scratchpad, 4,250 of them,
through HEAD's compiler and the tree's: identical verdicts, and p2-11's binary
byte-identical. **A new summary rule is run over every program the probes left
behind, not only the corpus.**

## Implementation status, as CLAUDE.md had it on 2026-10-13

The section in full, before it was condensed to the current state; CLAUDE.md's
version is the current one.

- `Build()` runs phases 1–3 fully, and phase 4 carries the full statement
  type-checker (`checkBlock` and everything under it). Phase 5 reports
  value-recursive (infinite-size) types; global initialization-order cycles are
  refused by the EMITTER's ordering pass (`internal/octogo/initorder.go`, since
  2026-09-04), which also gives Go's dependency ORDER through function and method
  bodies -- so neither is an open gap, they just live where names are resolved.
  The hardware-side refusals (escape across cogs, the ABI walls, frame lifetime)
  likewise live in emitter passes. WPO is design-only. C emission is **not** a
  stub -- `internal/octogo/emit.go` is the largest single piece of the compiler
  and is wired through `internal/build` to flexcc and loadp2.
- `TestOctoGoSpecs` (`internal/octogo/tests_test.go`) runs every `*.ogo` file in
  `internal/octogo/testdata` — there is no skip list (the historical one was
  retired as the checker caught up). Each file is annotated `// COMPILE` or
  `// ERROR <regexp>`; all currently pass, but the checker is still partial, so a
  green spec is not proof a whole feature is finished — the testdata covers only
  what has been wired up.
- `ogo test` runs a package's `*_test.ogo` tests **on the board** and nowhere else
  (`-run <regexp>` selects which, compiling only those):
  it builds them with a generated runner, loads the result, and reads the verdict
  back over the serial line (the P2 returns no exit status). `-c` builds without
  running, which is what CI with no board can honestly do. A host mode was
  considered and rejected -- see `internal/build/test.go`.
  The `testing` package is EMBEDDED SOURCE, not an intrinsic: `embeddedPkgs` in
  `internal/octogo/build.go` maps the import path to ordinary OctoGo that is
  compiled and mangled like any other package. The day it ships on disk, the only
  change is where it is read from. Since 2026-10-08 it has Go's Log, Logf, Error,
  Errorf, Fatal, Fatalf, Skip, Skipf, FailNow, SkipNow, Name and Helper. The
  formatting ones are declared without bodies and written at each call as printf is
  (emitTestingCall: go test's "    file:line: " decoration, %v per operand for the
  non-f forms, then Fail, FailNow or SkipNow), their arguments checked as printf's
  are where the call is checked (checkArgsDeclaredIn -> checkTestingFormatArgs), not
  against `args ...any`, which no value of a Kind goes into here; no prototype is
  written for them. FailNow and SkipNow leave a test by longjmp to `run`, the
  testing package's other bodiless function, whose C the emitter writes behind its
  own header (emitTestingIntrinsic) -- with the hardware-stack save (see recover
  above); on another cog they end the goroutine as its trampoline does
  (ogo_test_goexit, after the pool, testingRuntimeC). The runner calls each test
  through testing.RunTest, which prints go test -v's `=== RUN` line and its result.
  The host shim models `_cogid` and a cog stopping itself for it. SUBTESTS since
  2026-10-11: t.Run is ordinary source in the testing package (a T per subtest in
  Run's frame, its full name built in a buffer of its own, a table of 256 subtests a
  test, printed under the test's result in the order they began, as go test -v
  prints them, names rewritten and numbered `#01` as Go's), `=== NAME` written ahead
  of a message where output turns to another test (named, which emitTestingCall
  calls first), and run nesting -- a jump target and a hardware-stack save per depth,
  nine, exit taking the innermost, t.Run on another cog a panic. The subtest's name
  is kept in a package table, so the lifetime rules refuse one viewing a local
  buffer where it is passed. Measured against go test -v's own output, on the host
  and the board. **A library function a goroutine may call does not recurse**, met
  again: the full name printed recursively made every goroutine calling t.Log a
  recursion to the stack bound. And what EVERY test runs costs what it did: p2-11's
  tests outgrew the cog by three registers, the Builder's and the rune decoder's
  leaf temporaries (`_varNN`, ten of them) pulled in by the result lines -- so
  RunTest, the result and NAME lines reach a subtest's name only through a function
  the runner hands in (names, below), only t.Run's setup (begin) uses a Builder,
  which a program running no subtest leaves out, and
  nothing of the testing package is inlined (inlineCandidate), its functions
  standing on every test's call chain (TestBuildTestingFrugal reads the listing).
  **A runtime shared by every program of a kind is held to its old register count**:
  p2-11 builds near the cog's limit, and its tests are the measure. BENCHMARKS
  since 2026-10-12: a *testing.B of the same package source (its Log to Skipf
  written at each call as T's are, testingCallOf taking either base), BenchFuncs
  beside TestFuncs (testingFuncs, vet's message), `ogo test -bench`, `-benchtime`
  (a duration or `Nx`) and `-benchmem`, the runner calling StartBenchmarks (the
  labels: `pkg:` the import path, `cpu: Propeller 2 at 160 MHz` the clock built)
  and RunBenchmark per benchmark after the tests -- run1, then go test's predictN
  ramp, through runB, a second jump target user of run's -- and the capture's
  timeout grown with them. The time is clock(), the 64-bit counter (`_cnthl`, words
  joined in a variable), turned to nanoseconds only when printed, and ns/op is
  computed in integers (printNsPerOp), a float64 being 32 bits here; MB/s and a
  metric are printed by prettyPrint's own formats. The host shim's OGO_FAKE_CLOCK
  makes time move only where a program waits, by what it asked, which is what lets
  TestBenchmarkFakeClock expect the ramp and hold every result line to what Go's
  own testing.BenchmarkResult prints for the same N and time; on the board,
  TestOnBoardOgoTestBench times waits of known length, at 160 and 200 MHz. Measuring
  the counter in C first found the cast fault in two printf verbs (89b9dbe):
  **a workaround is a row of every site writing its shape** -- emitConversion and
  the integer verbs routed around a cast to a 64-bit type of a 64-bit expression,
  and %q and %U, written later, did not (emitWideArg;
  doc/cast-of-64bit-expression.c, the fault cut out of shift64-by-variable.c's).
  b.Loop and b.Run came the same day, each go test's algorithm transcribed --
  loopSlowPath's ramp inside one call, its poison bit in loopI while the timer is
  stopped, run1's "a benchmark with subs prints no line", the width's slack of 8,
  the subtest table reused for the names -- and held byte for byte to go test -v
  -cpu 1's output for the same programs (a run case; TestBenchmarkFakeClock for
  the timed ramps). Transcribing found go test's quirk, kept: a SkipNow in a run
  after the first prints `0  NaN ns/op`, the Goexit killing launch before it records
  a result. The testing package calls its own Fatal and Error now, the checker
  asking a print's arguments there too (checkMethodCallOn). Loop alone of the
  package is marked for inlining (inlineCandidate), its fields after N and its first
  statement a read, so the receiver is checked once: 88 clocks a pass on the board,
  144 called with four checks, a loop to b.N 48 -- moving N off offset 0 cost that
  one 8 (TestBuildBenchLoopInlined). The whole testing package's C is in every
  test program and the backend drops the functions nothing reaches, but not a
  constant string's file-scope header (stringLitName): the first version grew each
  of p2-11's test binaries by 240 bytes for strings only benchmarks print. A string
  only a benchmark's code prints is a printf FORMAT, a C literal inside the
  function, and goes with it -- p2-11's tests are the size they were. **What a
  library adds for one kind of program is measured in a program of the other kind,
  by its binary.** A table-driven benchmark or subtest cannot
  capture its case in a literal (no closures); it goes through a package variable.
  `ogo test -timeout` came with them, sub-benchmarks being uncountable ahead.
  -run and -bench SELECT SUBTESTS since 2026-10-13, as go test's match.go does: the
  pattern split at each slash and bar outside brackets and parentheses
  (splitTestPattern, octogo/testfilter.go), its levels rewritten, the test's own
  level matched where the runner is generated (TestFilter.Top, which also says a
  benchmark matches only in part, testing.OnlySubs), and the levels below on the
  board by a Pike machine in the testing package over a table regexp/syntax
  compiled (CompileTestFilter: a literal folding case spelled out as its orbit, so
  the board needs no Unicode tables). A subtest not selected takes its slot, counted
  toward a name used again (verdict notRun, skipped by finish). The runner HANDS
  the machine in, `testing.SetFilter(prog, state, alive, testing.MatchSub)`, its
  tables its own package arrays: flexcc keeps every function whose address is taken
  anywhere, even in a function nothing calls, and every global such a function
  touches, so a machine called from begin would be in every program running
  subtests, and one assigned inside the testing package in every test program.
  Measured: a test running no subtest grew 40 bytes (the four variables, finish's
  skip), one running subtests 252 (the checked indirect call in begin), cog
  registers unchanged (TestBuildTestingFrugal reads the listing for the machine).
  **What only some runs use is handed in by the code those runs generate.** Held to
  go test by TestFilterMatchesGoTest -- 73 patterns since, each through go test's
  own binary and through the runner on the host shim -- whose first list passed a
  planted fault in the in-part answer until a LEAF sub-benchmark matched in part
  was on it (**an oracle comparison is asked to fail before it is believed**), and
  on the board by TestOnBoardOgoTestFilter.
  A SUBTEST'S NAME is go test's since 2026-10-13, both halves its matcher's. Its
  count is Go 1.27's unique, which keeps a count per BASE -- the parent's full name,
  a slash, the name rewritten -- and skips a count a name was written with, `b#01`
  after two `b` being `b#01#01`, `b` after an explicit `b#01` `b#02`: the first
  version was the unique remembered from an older Go, a chain of counts, and
  TestD's oracle cases showed it (**the oracle's source is read, not remembered**:
  $(go env GOROOT)/src/testing/match.go). No table of counts is kept -- every array
  the testing package declares is in every test program -- so unique scans the
  slots before (baseTries: the latest of a base says its count; isBase compares two
  bases rendered past the full name both begin with, common, in windows of 128
  bytes, the candidate's first window cached). And its rewrite is exact: every rune
  strconv.IsPrint says does not print escaped as QuoteRune writes it, a byte of no
  UTF-8 U+FFFD (decodeRune, Go's validity rules: a range's own decoder spent 17 leaf
  temporaries where the whole old printer spent 9). Past Latin-1 which runes print
  is a table, octogo.NotPrintTable, made from the strconv of the Go that built ogo
  (1477 changes, 1750 bytes: blocks of 32 uvarint distances under a binary-searched
  index), which the RUNNER hands in with the function every test's result lines
  reach a name through, `testing.SetSubtests(ogoNotPrint[:], testing.FullName)`:
  finish, NAME and a benchmark's line call `names`, nil in a program running no
  subtest, so such a program carries none of the naming. The runner hands them in
  where the source names Run (MayRunSubtests, sound: every way to reach T.Run or
  B.Run spells it) and the emitted C reaches testing_T_Run or testing_B_Run
  (RunsSubtests); p2-11's emulator has a Run of its own, and emitting again without
  is cheaper than its pdp11 tests' second flexcc build, 10.8 s. Run cases calling
  RunTest themselves hand in no table, `testing.SetSubtests(nil, testing.FullName)`,
  and print a rune past U+00FF as itself. The old printer had brought the BACKEND'S
  HEAP into every test program: flexcc returns a 12-byte struct, Builder.WriteString's
  (int, error), in a copy it allocates from a garbage-collected heap
  (`_gc_alloc_managed` in the listing, `__system___gc_*` and `__heap_base` with
  it), and rewriteUnit reached it -- so the naming writes byte by byte. Measured by
  binaries: a test running no subtest 30832 bytes before and 19700 after, cog
  registers 38 and 23; one running a subtest 33864 and 28452 plus the table, 43 and
  41; each of p2-11's ten test binaries 3 KB smaller, 11 KB where nothing else
  needed the heap. **A function a program calls may bring the backend's heap: the
  listing says, `__system___gc_`.** (Not only the Builder's: every struct the
  backend does not return in registers, which an out parameter carries since the
  same day -- A STRUCT THE BACKEND DOES NOT RETURN IN REGISTERS, below.) Held to go
  test by TestSubtestNamesMatchGoTest
  (the runes on both sides of every change, the corners of Latin-1, invalid UTF-8,
  names past a window), TestD's counts and TestOnBoardOgoTestNames, each failing
  on its planted fault -- a block search off by one, a count's check skipped, a
  window compared alone (a loop, every count looking taken). Met on the way: a
  static cycle render -> writeBase -> render, never taken at run time, is a
  recursion to the stack reader, and a goroutine calling t.Log would have been
  refused for it; and the emitter joins a tagless switch's comma cases with `||`
  leaving an `&&` operand unparenthesized, which C reads right and gcc -Wall warns
  about, so no run case can hold the shape (open). Not yet: Cleanup, RunParallel,
  Elapsed,
  a deferred or started t.Log (refused with the literal that does it), the deferred
  calls FailNow skips, and Helper's attribution of a line to the caller.
- **Interfaces are done and devirtualization is not.** A method call through an
  interface is an indirect call through a static vtable, always; the WPO pass that
  would make it direct where the concrete type is provable is design-only. Nothing
  is rejected for failing to prove one -- rejection is spent on lifetime.
  A case or an assertion naming an INTERFACE tests every type of the program that
  implements both, and the emitter enumerates them (implementsIface): asked by
  method NAME only until 2026-10-09, a `Unwrap() []error` met a case of a named
  `interface{ Unwrap() error }` and was chosen, silent on the board, and a method
  through an embedded interface field did not count. It compares the C signature
  since (methodHasSig: a defined type is a typedef of its own, an array parameter
  compared by its extents). **A question the checker answers for an assignment is
  asked again wherever the emitter enumerates on its own** -- found writing Go's
  errors.Is by hand, as a probe of whether an errors package could be ordinary
  source.
- **Method values bind their receiver at compile time**, which is why they cost
  nothing that other function values pay. Go's representation (a value pointing at a
  struct whose first word is the code pointer) was measured on hardware and declined:
  `doc/funcval-cost.c` has the numbers, the attribution and how to revisit it. Do not
  re-open that without re-reading it. The binding is an ADDRESS, so a receiver Go
  would SAVE is refused: a value receiver (Go copies it), a local (its address dies),
  and since 2026-09-23 a POINTER -- a pointer variable or an embedded pointer the
  method is promoted through (`methodValueSavesPtr`, checker and emitter): a pointer
  variable's bound the pointer's own address and printed garbage on the board, and an
  embedded one was read at each call rather than when the value was taken. A function
  literal calling the method is the spelling that reads the pointer at each call.
- Composite literals cover positional and keyed structs (`P{1, 2}`, `P{x: 1}`),
  positional array/slice literals (`[3]int{1, 2, 3}`, `[]int{1, 2, 3}`), and
  indexed array/slice literals (`[]int{2: 5}`, `[5]int{0: 1, 4: 9}`, mixed
  `[]int{1, 4: 9}`) with constant indices -- expanded to positional C initializers
  (gaps zero-filled), a slice's length being the highest index plus one. A
  non-constant index is refused.
- Multi-package programs work, and **`ogo.mod` says where import paths are read
  from** (2026-08-20). A one-line `module example.com/proj` marks the root;
  `moduleContext` (`internal/build/module.go`) searches upward from the package
  being built for the nearest one and hands `octogo.BuildModule` the module path,
  the package's directory within the root, and `os.DirFS(<root>)`. An import is
  then written as Go writes it, prefix and all, and `BuildContext.importDir` strips
  the prefix to get the directory. So `cmd/firmware` and `cmd/calib` both
  `import "example.com/proj/sensor"` and share ONE copy of it, and neither the
  importing package's location nor the working directory takes any part in it.
  It is deliberately **not** go.mod: searching for one would find *this repo's*
  go.mod from `_examples/` and adopt `modernc.org/ogo` as the root.
  **With no ogo.mod nothing changed** -- the directory being BUILT is the root and
  paths are relative to it (`import "sensor"`), which is what every test, the
  fuzzer and every `_examples/` program still does; `Build` is `BuildModule` with
  an empty module path.
  Two traps found while building this: the package's identity inside the compiler
  is its **module-relative directory**, not the path written to import it (module
  paths carry dots, which `cIdent` would hex-escape into the C symbols), and
  `importGraph`/`importTasks` must be keyed by that identity -- keyed by the
  written path while `fromPath` arrives as the identity, cycle detection connects
  nothing and an import cycle **deadlocks** instead of being reported. Importing
  the main package is refused for the same reason (`mainDir`).
  The whole program -- the main package plus every package it
  imports, transitively -- is emitted into **one C translation unit** in dependency
  order, with top-level symbols mangled into their package's namespace. `import
  "p2"` remains the one dotless, directory-less import, mapping to the hardware
  intrinsics; `unsafe`, `testing`, `strings`, `bytes`, `math` and `errors` are
  likewise bare, module or not. There is no standard library beyond those.
- **The `errors` package** (2026-10-09, `errorsSrc` in build.go, the compiler's part
  in `internal/octogo/errorspkg.go`): Go's but for Join, held to Go by
  TestErrorsMatchesGo and TestOnBoardErrors. Two functions have no body. `New` is
  written at the call (errorsNewC) as the address of an errorString made where the
  call stands -- a static object and a static interface value in a package
  variable's initializer (the sentinel), two temporaries of the block in a function,
  never a compound literal -- and frameRefOf answers errorsNewRef for one in a
  function, so the lifetime rules treat it as `&T{}`; `defer`/`go errors.New` are the
  checker's refusal. `asTarget`, As's assignability test, is minted after the last
  body (mintErrorsAsTarget): target's table against every table of the empty
  interface (`ifaceConcretes(any)`), rewritten until minting it makes no new one, and
  its summary is seeded (seedErrorsAsTarget: param 0 stored through param 1), which
  is what refuses `errors.As(localErr, &gp)`. A target vet's errorsas refuses is the
  emitter's refusal (checkErrorsAsTarget). Is and As walk iteratively (`walk`, an
  explicit stack of 8 lists): written recursively as Go's, every goroutine calling
  errors.Is was refused for want of a stack bound, which only the board build showed
  -- **a library function a goroutine may call does not recurse**. Building it by
  hand first as an ordinary package found four faults older than it: the
  signature-blind interface case (above), a `**T` table named `..._vt_T*`, a struct
  literal holding an array of interfaces refused (emitLitElement read the array
  field's ELEMENT type as the field's), and `fill(&le, &p)` with both local refused
  (checkIntoArgsIn looked through `&p` as through a pointer `p`). Two were left
  open, each closed with its row: a callee storing through an ASSERTION of an `any`
  parameter (A RECEIVER STORED THROUGH A PARAMETER, below), and a type switch case
  of an interface WRITTEN OUT, `case interface{ Unwrap() error }:`, a syntax error
  where the assertion parsed (AN INTERFACE WRITTEN OUT IS A TYPE, below).
- **Functions implemented in Spin2** (2026-09-30, `internal/octogo/spin2.go`) are
  OctoGo's .s files, asked for by p2-11's VGA text console (Eric Smith's MIT
  `vga_tile_driver.spin2`, used as it is). A package may carry `.spin2` files; a
  function declared without a body binds to the PUB method of its name, whatever the
  case, of one of them (`bindSpin2`, from `checkFuncBody`; `scanSpin2` reads the PUB
  declarations past comments and strings), the parameter and result counts checked.
  The emitter declares one instance per object, `struct __using("<path from the build
  root>")` under `__FLEXC__` and an `#error` for the host (`emitSpin2Objects`), and a
  bound function is a C function forwarding to the method (`emitSpin2Func`), its C
  prototype asked what crosses (`spin2Crosses`: an integer of 32 bits or fewer, a
  bool, a pointer). Lifetime: `seedSpin2Cross` seeds `crossParams`/`crossContents`
  with `leakCog|leakGlobal` for every parameter before the fixed point -- the method
  is out of sight and taken to keep what it is handed, which is what a driver does.
  `ogo build` and `ogo test` pass the build's root (`buildRoot`) to the backend as
  `-I`, so `__using` resolves and what the object names resolves beside it; ogo
  test's `overlayFS` needed a merging `ReadDir`, listing through Open having shown
  the runner alone. Tests: `TestScanSpin2`, `TestSpin2Binding`, `TestSpin2Emit`,
  `TestSpin2Refusals` (host), `TestBuildSpin2` and `TestTestSpin2` (the backend, no
  board), `TestOnBoardSpin2` (in `make board`). Found on the way and fixed the same
  day, both older than it and true of every function keeping a parameter: a relay
  ACROSS packages, `func relay(p *T) { lib.Keep(p) }`, recorded no summary edge,
  the summaries naming a callee by the name it is called by, so `relay(&local)` was
  accepted -- `qualifiedFuncCall` resolves `lib.F(args)` for `valueCall` and
  `eachQualifiedCall` for `stmtCalls` (`TestEmitCRelayAcrossPackages`); and `&s[0]`
  of a slice whose backing is the frame's, `s := xs[:]`, was no frame reference,
  `addrOfRoot` stopping at a slice's index and `sliceBackingIsFrame` asking of a
  slice's value only -- `addrOfSliceElem` answers `sliceElemRef` for it, and a
  pointer so marked carries `elemOriginPrefix`, pointing INTO s's backing and not at
  s, so `*p` is an element and not the slice (`TestEmitCSliceElemAddr`). A new way a
  value reaches the frame is a row of the matrices below, and so is a new way to
  name a callee.
- **`unsafe.Pointer`** (2026-10-01; asked for by p2-11, whose VGA driver reads
  addresses out of a parameter block of longs). `unsafe` is an embedded, intrinsic
  package (`unsafeSrc`) whose one name, `Pointer`, is the Kind
  `PredeclaredUnsafePointer`, put into its scope by NewPackage (`unsafePointerDecl`)
  as the universe's names are put into the universe: a Kind, as go/types makes it a
  basic type, so every Kind-gated rule asks it, and `catUnsafePointer` keeps it from
  mixing with anything but itself and nil. The checker reaches it through a
  qualifier (`unsafeQualifier`, `isUnsafePointer`; `typeKind`, `nameKind` and
  `canonicalType` each answer it, the last so no name `Pointer` is recorded beside
  the Kind) and through an alias. Conversions: `checkUnsafeConversion` for
  `unsafe.Pointer(x)` (a pointer, a uintptr, an unsafe.Pointer or nil), `uintptr(p)`
  in checkConversion, `(*T)(p)` in checkPtrConvOperand. The emitter spells it
  `void*` (`cUnsafePtr`), so nil, comparison and a field are a pointer's, and names
  it back in `goTypeName`/`typeNameForT`; an interface holds it as its data word,
  under the table of its pointee `void`. Lifetime: `unsafeConvOperand` is what
  frameRefOf, summaryReach and callExprsIn read through, an alias's conversion
  included, and `uintptr(x)` is a sink twice over -- refused in emitConversion where
  x reaches the frame, and a summary keeping whatever x reaches
  (`uintptrConvOperands`), since a number goes where no rule follows it. A STORE
  through a conversion, `*(*T)(p) = v`, which every write through an unsafe.Pointer
  is, binds the converted pointer first (`convTargetHead`, `bindPtrConv`). Not yet:
  a type DEFINED over unsafe.Pointer (refused at the declaration; an alias is
  taken), `String`, `StringData` and `SliceData` ("not supported yet"), and
  printf verbs but `%v` and `%T`. `Add` and `Slice` came on 2026-10-08
  (checkUnsafeAddSlice; emitUnsafeAddSlice, a byte offset and a per-element helper,
  usliceHelperDef, panicking where Go's runtime.unsafeslice64 does): the checker
  types them through unsafeSliceChain wherever operandType walks, steps after the
  call included, and the lifetime readers read Add as its pointer and a Slice, a
  reslice of one and an element's address in one as the storage the pointer points
  at (unsafeConvOperand, unsafeSliceAddrOperand), the summaries an element of one as
  the pointer's contents. `Sizeof`, `Alignof` and `Offsetof` came on
  2026-10-08 (unsafelayout.go): constants of type uintptr the checker computes from
  the TARGET's layout (targetLayout) -- recorded by the call's parentheses in
  lenConsts as a constant len is, from the fold (constUnsafe) and wherever the call
  stands (checkUnsafeLayoutCall) -- and the emitter writes the value. The layout was
  measured on the board in C first and then read off spin2cpp's source: TypeAlign
  (a scalar's size, 8 giving 4; 4 for a pointer and a struct; an array's element's),
  PaddedTypeAlign for a member (4 for four bytes or more), and a struct laid out
  TWICE (frontends/common.c): the declaring pass aligns a member of 2 bytes on 2 and
  of 4 or more on 4, nothing else, and rounds to 4, which is the size; the placing
  pass (fixupVarOffset) aligns each on its PaddedTypeAlign, gives the offsets, and
  RAISES the size, unrounded, where it ends past the first. They part on a zero-sized
  member, which only the second aligns -- and a struct the second sized larger was
  laid out by its containers with the first pass's size, its last field overwritten
  by the next field of the container, in silence (doc/zero-length-member-moved.c).
  Such a member is declared over uint8_t where it would move (zeroSizedDecl,
  zeroMoves over cLayout, the emitter's copy of the rules), so the two passes agree
  and every struct is a multiple of four; a struct of zero-sized fields alone gets
  `_ogo_empty`. Each use of Sizeof whose operand has a C type the emitter names adds
  `sizeof(T) == v` to one `static char ogo_layout_check[...]` under `__FLEXC__`, a
  negative size failing the build where the model is wrong -- flexcc takes a
  negative array size in a typedef in silence and no offsetof in an array size, so
  the check is a sized global and covers sizes only; the offsets are pinned by two
  run cases measured against the target's offsetof. The check fired on its first
  use, which is how the second pass was found. Tests: `unsafe_pointer*.ogo`, `TestEmitCUnsafeLifetime`,
  three run cases, `TestOnBoardUnsafe` (a uint32 address read through by a Spin2
  method, and Hub RAM at 0x14 equal to `p2.ClockFreq()`). Building it found two
  lifetime holes older than it, both in the summaries: a callee storing `(*T)(p)`
  (ptrConvShape; frameRefOf saw through the conversion, the summaries did not), and
  one storing into ANOTHER package's variable, `lib.G = p` (outlivesByName). And two
  loud gaps: a type switch's `case *int:`, a pointer to a predeclared type -- closed
  2026-10-02, see below -- and a parenthesised qualified conversion, `(lib.T)(x)`,
  left: the emitter peels `(x)` only where x has no suffix of its own
  (unparenKidsOnce), and the checker's parenNameConv reads a bare name.
  A conversion to a POINTER to a type written out, `(*[16]uint32)(unsafe.Pointer(a))`
  and `(*[]T)(x)`, came the same day: the checker reads the bracketed type with typ
  (`ptrConvExpr.lit`, `litType`), asks the operand Go's rule (`checkLitPtrConvOperand`:
  a pointer to an identical type, nil, an unsafe.Pointer, and a slice of the element
  to a pointer to an array) and types the result for a variable through
  litOrConvType; the emitter names the typedef every `[N]T` shares (`starLitCAt`), and
  a slice's conversion is a per-type helper taking the slice whole and checking the
  length (`sliceArrayPtrC`, `arrPtrHelperDef`) -- never a `void*` a helper returns
  and the site casts, which the target's compiler loses for a pointer to an array
  (nilHelperDef), and never a cast at the site, which it refuses and then CRASHES on
  for a member of a compound literal, which `a[1:]` is (viaField of
  doc/complit-arg-in-cast.c; found by the `--unchecked` target build, the checked one
  having passed the member to a call uncast). The
  summaries' `ptrConvShape` read `(*Name)(x)` only, so every callee keeping what it
  converted to `*[N]T` was accepted until it read the bracketed form
  (`TestEmitCArrayPtrConvLifetime`). Found beside it and OLDER, and closed the same
  day: a pointer to an array had no type past the pointer. Its element and range
  value were unknown (a pointer's elemKind is its POINTEE's, so every rule guarded
  `!d.isPtr`; factorType, rangeElem and suffixedTargetKind now ask the written
  types, lenOperandType's walk, `stepsType`, reaching a parenthesised head too), a
  local declared `*[3]int` recorded no type (declareLocalVar resolved only listed
  shapes; `ptrLitType`), an array had no identity, so checkRefAssign compared no
  pointer to one (`arrayNodeLen` in typeNodeIdentity and typeNodeString), and append
  asked checkRefAssign nothing. 23 of 32 programs of the row were taken where Go
  refuses them; the one left, `f()[0]` of a call's result, which lenOperandType must
  not type -- `len(f())` is no constant in Go, and the len fold asks it -- was a
  row of its own, closed the next day (A CALL'S RESULT HAD NO STEPS).
  A TYPE SWITCH CASE or an ASSERTION naming a pointer to a predeclared type, to a
  type written out or to a defined array type, `case *int:`, `case *[3]int:`,
  `case *[]byte:`, `case *Row:` (2026-10-02): the assertion `i.(*int)` worked and
  the cases did not -- the emitter's caseTypeC read `*Name` of a struct or a
  registered defined type only, and the checker's caseTypeName a name after the
  star. caseTypeC names the concrete type as the interface's table does
  (starPredeclaredCAt, starLitCAt, isMethodBase); the checker reads a written-out
  case through starTypeLiteral and binds the clause's name at the whole pointer
  type (`typedVar`), as a variable declared from such an assertion is
  (`assertedPtrLit`, read by shape through assertionTypeNode, so `lib.B.(*int)` and
  `xs[i].(*int)` too; `takeType`). An array's ADDRESS could not go into an interface
  at all, varType knowing no array (ifaceOperand asks arrayVar). Such a pointer has
  no methods (`ptrToUnnamed`): a case, an assertion and checkImplements refuse one
  where a method is asked for, which reached the emitter before and was said in C's
  names. Duplicate keys and messages spell a predeclared type as Go prints it,
  `uint8` for a byte (typeAtMessage). On the board: the binding casts the
  interface's void* to a pointer to an array typedef, the cast nilHelperDef says the
  target's compiler lost, and it reads and writes right, int, string and struct
  elements alike. A type switch whose operand is no bare NAME, `switch
  f().(type)`, had no case of it checked at all -- closed the next day, see A CASE
  WAS A POSITION NOTHING WALKED.
- **Two test suites.** `TestEmitCRun` builds each program in the `emitRunCases`
  table with the host C compiler and runs it against a pthread shim
  (`testdata/hostp2`). `TestOnBoard` builds the *same* table with the real
  backend and runs it on a real P2, gated on `OGO_BOARD_PORT` (`make board`).
  The second exists because flexcc and gcc have been observed to disagree on
  semantics, not just warnings -- a host-green emit feature is not verified.
  `make board` builds checked; the table was first run on the board built
  `--unchecked` on 2026-10-04 (a scratchpad tool taking the board lock per case):
  all 754 cases that do not panic printed what they print checked.
- **A backend diagnostic fails the target-build tests, even when `ogo build`
  succeeds.** flexcc warns where it should refuse: given a duplicate declaration in
  one block it says `Redefining x`, ignores the second and produces a working binary
  holding the wrong value (that was `aa300e2`). So `boardBuild` treats any output
  from a *successful* build as a failure, which puts the check in `TestTargetBuild`
  -- no board needed, in the default `go test ./...`. A clean build is silent. A
  diagnostic examined and found harmless goes in the case's `backendWarning` field
  together with the reason; there are none since 2026-10-04, when the four recorded
  were found gone. And `ogo build` holds a USER's build to the same rule since that
  day (backendFault in internal/build): a backend warning about the emitted C fails
  the build, the C kept for a report, `--allow-backend-warnings` the way round it;
  a warning about the program's own `.spin2` object passes, and so does one in
  `harmlessWarnings`, examined and found to say nothing -- an unused CORDIC
  operation deleted, `go math.Sqrt(2)`'s. Each kind that had reached a build was a
  silent fault: Redefining, Bad number of parameters, incompatible pointer types in
  parameter passing, incompatible types in comparison. A build the backend REFUSES keeps
  its C too since 2026-10-06 (backendRefusal): the error named a line of a file in
  the build's removed directory, so a refusal such as doc/uint64-shift-32-pair.c's
  could be neither read nor reported; one about the program's own .spin2 object is
  left alone. And the backend's "final output size ... exceeds maximum of 524288"
  -- a warning, the binary written all the same -- is the PROGRAM's size, which the
  rule above had called a fault of ogo's (hubOverflow).
- `smith` is seed-reproducible and generates compilable, self-checking programs.
  `ogo smith -seed N` emits the same program every run (the last non-determinism,
  map-iteration order in `Scope.GetSymbolsOfType`, was sorted), and `TestOracle`
  (`internal/smith/oracle_test.go`) generates a fixed seed corpus, compiles each
  to C and runs it on the host shim, so a miscompile (the program panics on a
  checksum mismatch) or a generator regression fails the test.
  **`TestGeneratorCoverage` guards the fuzzer's own blind spot:** a generator that
  produces *less* still passes `TestOracle`, which only checks that whatever was
  generated matches the VM. It asserts every construct still appears across a seed
  corpus. **Adding a construct to the generator means adding it to
  `generatedConstructs`** -- that entry is what makes its coverage tested rather
  than assumed. It catches what `staticcheck` cannot: a generator still called from
  a dispatch case whose probability range can no longer be reached. The earlier
  out-of-scope-loop-variable, bare-block and `panic` gaps that kept generated
  programs from compiling are fixed, and the generator now mints unique variable
  names (a counter, not a random suffix) so it never accidentally shadows. Widen
  `oracleSeeds` to hunt for new bugs. What was swept is swept FOR A GENERATOR: a
  change to it makes every seed that draws the changed choice a new program from
  there on. On 2026-09-22, all clean: with cbcba6a's generator, seeds 1-2000 on the
  host shim; with the one before it, 1001-3000 on the host and 1001-1500 on a P2-EDGE
  (482 passing, 18 outgrowing a cog). On 2026-09-24, with cbcba6a's generator still,
  seeds 25-1000 on a P2-EDGE, all clean (940 passing, 36 outgrowing a cog; 1-24 are
  `make board`'s), by a loop of `ogo smith`, `ogo build` and `ogo loadp2 -t` -- one
  compiler, and nothing else on the serial port meanwhile: a second loader on it
  talks over the first, and `Prop_Ver G` in a capture is that. On 2026-09-25,
  with the same generator and the compiler that names every constant string's
  header at file scope (78cb75a), seeds 25-400 on a P2-EDGE: 365 passing, 11
  outgrowing a cog, none failing -- five that outgrew before fit now. A generated program
  writes self-comparisons and `2 ^ 3` on purpose, so it is built with the oracle
  test's gcc flags, not probe.sh's `-Wall -Werror`: under those, 273 of 2000 fail on
  the program's own warnings.
  **Calls are counted** (2026-09-19): every generated function adds its weight -- a
  4-bit field per function -- to `octosmith_calls`, and main asserts the sum before
  the checksum. The functions are pure otherwise, so a call evaluated twice or not
  at all changed nothing the checksum could see: nine corpus programs carried a
  doubled call (`ch <- len(name())`, 3e2d5a1) and the oracle passed them all. The
  VM counts a call where the program makes it -- once per call whichever results are
  read, never in an `&&`/`||` operand the left one decides, and not in package
  initialization, main resetting the counter first. **A new call site in the
  generator calls `noteCall`**, once for each time the program runs the call.
  **Names are drawn from what C has spoken for** (2026-09-25): `newVarName` gives one
  of `cNames` -- a C keyword, a macro, a library or system-module function, a type
  -- one time in six, each at most once a program, since the emitted C keeps a
  program's names and every generated name had been a counter's, `v_12`. Its first
  run found two positions no sweep had (an unused parameter's `(void)` marker, an
  interface-typed local); every seed is a new program from that commit on. Swept
  with that generator the same day: seeds 1-2000 on the host shim, clean once a
  local named like a C type the emitter writes (`uint8_t`) was renamed; and 1-200 on
  a P2-EDGE, where FILE, DIR and div_t failed to BUILD -- the target's compiler
  cannot parse a declarator named like a typedef, which gcc allows -- and then 192
  passed and 8 outgrew a cog. Seeds 201-600 on a P2-EDGE the same day (8ff6d08): 384 passing, 15
  outgrowing a cog, and ONE failing, seed 479, the host passing it -- a float
  constant whose shortest decimal is exactly halfway between two float32s, which
  the target's C compiler reads in double arithmetic and so rounds either way
  (`doc/float-literal-tie.c`); such a decimal is written in hex since
  (`nearFloat32Tie`). **A float literal the emitter writes is one the target reads
  exactly**: a hex one always, a decimal only away from a tie. So is a STRING
  literal (2026-09-30, found by p2-11): the target's lexer reads an octal escape past
  three digits, so `cQuote` closes the literal after one a digit 0-7 follows, `"\033"
  "7"` (`doc/octal-escape-past-three-digits.c`; flexprop#115, filed 2026-10-01 with a
  tested fix, fixed upstream 2026-10-05 by spin2cpp 639a8c8e with the same rule and
  measured right on the board; the pin carries it since 2026-10-08, and the
  workaround stays, costing nothing).
  **A call stands in a header** (2026-09-29): one time in four `genHeaderCall`
  writes one as the init of an if, of a switch and of a for, and as the for's post,
  its results unread, which the call counter accounts for; every seed is a new
  program from that commit on. Swept with that generator the same day: seeds
  1-2000 on the host shim, clean, 917 of them with such a call; and 25-200 on a
  P2-EDGE, 168 passing, 8 outgrowing a cog and none failing, 75 of them with one.
  **A function of several returns** (2026-09-30): every program declares one
  (`genGuardedFuncDecl`) -- two or three tests over its parameters, each returning,
  ahead of a last return, in a row, as an else chain, as a tagless switch's cases or
  nested (`guardShape`) -- which the emitter marks for the backend to inline and
  writes to leave through one return (`singleExit`): the lowering of v0.46.0 no seed
  had reached. The emitter marks a function only while its statements times its call
  sites stay within 96, and such a one has six, so it is drawn at `guardSites`,
  twelve, call sites at most: drawn like any other, it was called in 24 to 38 places
  and marked in none. A for's post may draw it past the cap, the post being written
  wherever its init is, both or neither -- which the cap broke first, four seeds of
  100 writing a for with an init and no post. **A new call site by name counts
  `fn.Sites`** beside `noteCall`. `TestOracle` fails when fewer than half its seeds
  reach the rewrite; all 100 do. Every seed is a new program from that commit on.
  Swept with that generator the same day: seeds 1-2000 on the host shim, clean, 1996
  with the rewrite (the other four never call the function); and 1-200 on a P2-EDGE,
  185 passing and 15 outgrowing a cog, none failing -- the generator before had 9 of
  200 outgrow, a program making up to twelve calls more now. The listings say the
  backend took the marks: in four seeds no call of the function is left, where
  `--no-inline` leaves all twelve.
  **Constants** (2026-09-30, `consts.go`): every program declares a group of untyped
  ones in each spelling a constant is read in (small, middling, past 2^31, 64-bit,
  negative, hex, rune, a float spelling, an expression of earlier ones), an iota
  group, and one to three typed ones, of a predeclared kind or a defined type over
  one, with the type or as a conversion (`genConstDecls`). They are read beside each
  integer type: an operand of a sized step or fold (`sizedOperand`), the left of `/`
  and `%`, either side of a comparison (`genSizedCompare`), a sized declaration's
  initializer, and an int expression's leaf (`constLeaf` -- integer spellings only,
  two constants in one expression being computed EXACTLY, and `2.5e3 / 3` is no
  integer). A sized block declares one of its own one time in three, half of them
  named like a package constant and read from it, `const k_3 = k_3 + 5` -- the
  block's name is in scope after its spec only -- the package's hidden from the
  block's expressions (`hiddenConsts`) and read again after it. An untyped constant
  meets a kind that holds it (`fitsKind`), a typed one its very type as written
  (`sizedType`). Its first sweep, seeds 1-2000 on the host, found two programs gcc
  refused: `x &^ 6e3` complemented as `(double)-1 ^ (6000)`, emitComplement having
  been typed by the operand alone (inferNode, by the level's inferNodes since), which
  the target built and, measured, computed right. Swept with the generator and the
  fix: seeds 1-2000 on the host shim, clean; and 1-200 on a P2-EDGE, 196 passing, 4
  outgrowing a cog, none failing.
  **Static tables** (2026-10-02, `tables.go`): two programs in three declare a
  package struct type of a one- or two-byte head, an ARRAY of one- or two-byte
  elements and now and then a tail field, and a variable of it from a constant
  literal -- half of them an array of two or three as well, a third a slice of one --
  every field and element folded into the checksum at the top of main
  (`genStaticTables`). It is the row flexprop#116 lives in, a static initializer laid
  out by another rule than its type, and no generated program had a package variable
  of a struct holding an array. The values are the generator's constants, so the
  fold's value is known without the VM modelling a struct. Of seeds 1-2000, 1315
  declare a table and 909 a type the backend lays out both ways, which the emitter
  fills at package initialization (declared bare and memcpy'd in the C); all 2000 pass on
  the host shim, and seeds 1-200 on a P2-EDGE, 91 of them with such a type, 192
  passing and 8 outgrowing a cog, none failing (six loads that timed out passed on a
  second try). The method expression went from 0.5% of
  statements to 2.5% with it: three seeds in a hundred had drawn one, and the shift
  of the draws left none in the coverage corpus.
  Swept on 2026-10-03 with the released v0.48.0, seeds 201-1000 on a P2-EDGE (a
  tool taking the board lock per seed, shared with the p2-11 session): 749 passing,
  48 outgrowing a cog, two refused by the backend, `x << 32 >> 32` of a uint64
  (doc/uint64-shift-32-pair.c, loud), and ONE built with a warning, "Bad number of
  parameters", which was a silent fault: an untyped constant typed 64-bit by its
  operands, passed to an int parameter as two words (A CONSTANT IS A VALUE, OF THE
  TYPE IT MEETS). The board passed that seed's checksum anyway, where a run case
  of the shape failed in every argument position, so **a sweep that runs only what
  built silently misses a fault the backend warned about**; the tool keeps WARNED
  apart. Seeds 1001-2000 with the released v0.48.1 on 2026-10-03/04, the same way:
  922 passing, 78 outgrowing a cog, none failing, refused or warned about; and seeds
  2001-3000 with 98b1306 on 2026-10-04: 934 passing, 66 outgrowing, none failing.
  Seeds 3001-3500 with c81020d the same day: 469 passing, 30 outgrowing, and seed
  3298 failing its checksum on the board alone -- a named wide constant divided by a
  uint64, spelled signed (d43ac82; A CONSTANT IS A VALUE). Seeds 3501-4000 with
  d43ac82: 475 passing, 25 outgrowing, none failing. Seeds 4001-4500 with 815f42a:
  461 passing, 39 outgrowing; 4501-5000 with eb4bedb: 468 passing, 32 outgrowing;
  none failing, warned about or refused by the backend. Seeds 201-500 with cf3bf5b
  on 2026-10-06, the aggregate generator with all five of its shapes: 280 passing
  (three on a second load), 19 outgrowing, seed 359 refused by the backend
  (doc/uint64-shift-32-pair.c), none failing. Seeds 5001-5500 with 40aa62b
  on 2026-10-05: 465 passing, 35 outgrowing, none failing; ten loads timed out
  ("timeout waiting for checksum", "sendAddressSize: timeout") and passed on a
  second, the loader's and not the program's. A seed that outgrows can take
  ten minutes to say so, the backend's allocator on one function of 200 lines, twice
  over when its functions were marked (seed 3146: 333 s and 244 s).
  **Aggregates** (2026-10-06, `aggregates.go`): no generated program had passed or
  returned a struct or an array, which is the family the target's compiler has been
  wrong about in silence most often (a struct over four words or of a sub-word
  member returned through a reference sized wrong, flexprop#113; a struct holding
  an array assigned at some sizes; a static initializer laid out otherwise). Two
  programs in three declare a struct of mixed widths -- a sub-word field, an array
  of 8- to 32-bit elements, a 64-bit scalar, three to seven fields -- with agMk
  (built from an int), agMod (a by-value parameter updated and returned), agSum,
  agPtr, agArr (an array of three by value), agPair (beside an int), a value and a
  pointer method, and agRun calling them where a call stands, through a field of a
  call's result, a slice of the array and equality; half of those send it to a cog
  over a channel and back (agCog, drawn last and written after agRun). What agRun
  returns is computed by the generator in Go with Go's integer semantics, int32
  arithmetic included, as the tables are, not by the VM. **It draws from its own
  source (`aggRand`, from the seed) and mints no name from VarSeq**: drawing from
  Rand shifted every later draw, and two rare constructs fell out of the coverage
  corpus; this way every other part of a seed's program is what it was, but for
  the expected values that depend on the checksum. Swept the same day: seeds
  1-2000 on the host shim, clean; 1-200 on a P2-EDGE, 141 with an aggregate and 71
  with the cog, 192 passing and 8 outgrowing a cog, none failing. Seeds 201-300
  the same way: 95 passing (four on a second load) and 5 outgrowing, none failing.
  Three more shapes the same day, each half the time and each drawn after the cog,
  in a function of its own so agRun's registers stay what they were: AN, a struct
  of a sub-word scalar, the aggregate, an array of two of it and another scalar,
  built by a keyed literal and compared, and an array of two of THAT (agNest);
  agTrio, returning `[3]AG` read where the call stands -- an argument, an element's
  method, an element's field, a range (agTrioRun); and agLate, deferring a function,
  a function literal and a value-receiver method each given the aggregate, which it
  changes afterwards (each copy made at its defer). A hand-written probe of all
  three matched Go on the host and the board before the generator wrote one. Seeds
  1-2000 on the host shim, clean; 1-200 on a P2-EDGE, 72 nesting, 65 returning the
  array and 70 deferring, 192 passing and 8 outgrowing, none failing. And a
  fifth, agVia: the aggregate by value through function values -- a local, a
  package variable, a table of two, a literal -- an interface's methods taking and
  returning it, and a method value, each a call through a pointer, where the
  backend has dropped and misconverted arguments before. Seeds 1-2000 on the host
  shim, clean; 1-200 on a P2-EDGE, 76 with it, 192 passing and 8 outgrowing. A
  sixth, agIdx: the array field read by a uint64 and an int64 index, sliced by
  64-bit bounds and copied into a make of a 64-bit length -- no generated program had
  an index of 64 bits, which is why the sweeps never met ogo_bound's. Seeds 1-2000
  on the host shim, clean; 1-200 on a P2-EDGE, 78 with it, 192 passing and 8
  outgrowing. A seventh, agWide: tables of int64 and uint64 of two dimensions
  written and read through a call in the row index (agRow) -- the shape of the
  silent row fault (A ROW OF 64-BIT ELEMENTS INDEXED BY A CALL), which no generated
  program had. Seeds 1-2000 on the host shim, clean; 1-200 on a P2-EDGE, 70 with
  it, 192 passing and 8 outgrowing. Seeds 3501-4000
  with aab09a0, the generator before it: 472 passing, 28 outgrowing, none failing.
  A domain program of the same family -- sample frames of mixed widths filled on
  one cog, passed by value through a channel and a single-producer ring to another
  -- matched Go on the host and the board, and its 1,000 mutants had one row
  taken, a predeclared type as a target's head, `int32.Count++`.
- **Fixed miscompile (found by the oracle):** a shadowing local whose initializer
  references the shadowed name — `var x = x + 5` with an outer `x` in scope — used
  to miscompile, because the emitter names locals verbatim so the C initializer read
  the new (uninitialized) variable instead of the outer one. `emitVarDeclInit` (and
  the array/slice copy paths) now capture the initializer into a fresh temporary
  before the same-named C variable shadows it (`initRefsName` + `newTmp`), covering
  scalar, struct, array (`var a [N]T = a`) and slice (`var xs []T = xs`) forms; see
  the two shadowing `emitRunCases`. This is a targeted capture-before-shadow, not
  the general scope-aware C-naming layer the emitter still lacks.

## The language feature policy's history

Two paragraphs of CLAUDE.md's policy section in full, as they stood on 2026-10-13;
CLAUDE.md keeps the decisions and the rules, condensed.

**A channel is made as Go makes one** (the user's call, 2026-10-08, the review's
first item; done 2026-10-09): `var ch chan T` is nil, `make(chan T)` makes one
(emitMakeChan), its cell static in a package variable's initializer and the
block's in a function, held there by the lifetime rules as a composite literal's
address is (chanMakeRef; a channel counts as a reference, carriesReference and
noteDeclFrameHolder), so a channel a function makes is not returned, kept,
sent or handed to a goroutine -- but for main's outermost block, below. Every
cell one make site makes shares the site's lock, taken first thing in package
initialization (chanSiteInit), so a make costs no lock at run time. A buffered
channel is refused (checkChanMake), and so is a channel variable declared
without a value that nothing writes or addresses and that a channel operation
uses (neverMade: chanUse/written marked where the checker meets each, the
package's reported once every body is checked), which is what every program of
the old rule meets. Gone: every cell a declaration made -- a variable's, an
array element's, a struct field's, nested -- and DIFFERENCES.md's
declaration-site entry. The migration: 184 run cases, 66 spec tests, an example,
the fuzzer's three channels and DIFFERENCES.md by a script (the scratchpad's
migrate.py), ten run cases by hand -- channels in struct fields and arrays,
which nothing refuses unmade and which hung. p2-11 has no channel. Migrating the
spec tests showed `var ch = make(chan T)` asked less than `var ch chan T`: five
files lost a diagnostic, `*ress` of a channel among them, the inferred variable
having no walked type until valueTypeAt answered a make. **A migration that moves
every program to a new spelling asks the new spelling every question the old one
was asked** -- the spec tests are that net when they are migrated rather than
rewritten. Probing the redesign afterwards (a position sweep of make, a sensor
pipeline of three packages written as Go writes channel code, matching Go on the
host and the board, and its 2,700 mutants) found: a lock per make SITE, eagerly,
let twenty sites hand p2.NewLock() a lock channels used -- self-deadlock for a cog
holding it while it sent; the sites take eight locks at most (chanSiteLocks) and the
host shim's _locknew hands out lock 15 again past sixteen, as the target does. The
host's program end was main returning, its threads running on over main's popped
frame, which goroutines may share now -- a crash under load; ogo_end_program _Exits
on the host. And three checker rows: `go lib.T(x)` across packages, a select
clause's `=` targets not counted as writes (so a later clause's unused `v :=` passed),
a type as its comma-ok target; and an array literal's size. The nets (6,719 probes,
5,366 mutants) flipped only programs of the old rule, to "never made", and the
main-frame rule's 54 acceptances, each a referent of main's outermost block.
**Buffered channels** (the user's call, 2026-10-09, undecided since 2026-07-25):
`make(chan T, n)` for a constant n declares n slots beside the cell
(emitMakeChan, chanInitBufCName) and the cell carries a ring -- cap, head, count,
buf -- only for an element some buffered make uses (chanBufElems), so a program
with none is the C it was. Each helper branches on ch->cap: ring put and get under
the lock (ogo_chan_bufput_/bufget_, memcpy whatever the element), a send waiting
for a slot, a receive for a value or a closed and drained ring; a select's lone
send clause stands no offer on a buffered channel and is tested in its turn
(ogo_chan_sendnow_), or a buffer with room would win every round; len and cap of
any channel (ogo_chan_len_/cap_). The standing offer's readiness check is a helper
(ogo_chan_ready_), which found the nil receive clause it read at address 0. The
fuzzer's worker channel is buffered one time in two (chanRand). Measured against Go
on the host and a P2-EDGE before the run cases were written. A sweep of the size's
SPELLINGS found the emitter folding it for itself (foldConstInt), which read `3.0`
and `uint64(2)` as no constant and made those channels unbuffered, the first send
waiting for ever: the checker records the size it computed (chanSizes, by make's
second argument) and the emitter reads that, refusing loudly where it finds none.
**A value the checker computes is handed to the emitter, not computed again** --
two folds are two answers. An element of no bytes in Go (goZeroSized: struct{},
[0]T, a struct of such) shares one slot, `make(chan struct{}, 2147483647)` having
been a buffer of 2 GB; and probing it found two older loud faults, `ch <- [0]int{}`
(a compound literal of an array of no elements, which the target takes in no
spelling, is bound to a temporary as an argument is) and `Z{}` of a struct leading
with such a field written `{0}` (emitCompositeLit asks zeroInitC). The never-made
rule had a hole of its own: a `:=` target was noted written before its declaration,
so it marked the OUTER variable of its name, and `var done chan bool` passed
wherever a function declared a local `done`. A log queue over three cogs (dom39)
matched Go on the host and the board; of its 2,100 mutants, only the 2 GB buffer
was ours.

**A program ends as Go's does, every cog with it** (the user's call, 2026-10-07): a
debug build's panic stops every other cog and then its own (panicHaltC), and a
return from main stops every other cog (ogo_end_program, written where main returns
in a program that starts a cog -- a goroutine or a Spin2 object, whose driver may --
and nowhere else, so no other program's C changed; a program calling its own main
ends only in the run of main it began with, ogo_main_top). Before, the panicking cog
stopped alone and main ran on, and the target's startup code stopped main's cog
alone after it returned, so goroutines printed and drove their pins on -- where
specs.go promised them stopped and the host's exit stopped them; mutants run on the
board showed it, a deferred println after main's return. A stopped cog releases its
pins and holds its smart pins in reset, measured on a P2-EDGE (a goroutine's 625
kHz smart pin, 6250 edges in 10 ms, none after its panic), so an ended program
leaves the pins as a reset does. TestOnBoardProgramEnd reads on past the expected
text and asks that nothing followed -- the table's board check stops at it, and
passed the old behaviour. `ogo test` stops reading at a panic's line (loadp2.Capture)
and says so, where a goroutine's panic left the runner waiting out two minutes.
The ORDER inside the panic was the next fault (2026-10-11, found running domain
mutants on the board): the message, then a ten-millisecond drain, then the others
stopped -- so they ran on for the drain, main printing three more lines on the board,
and on the host a main returning in that time `_Exit(0)`ed before the panicking
thread aborted: status 0, the panic in the middle of the output, which a test
reading the status takes for a clean run. The others are stopped right after the
message now, the drain kept before the cog stops ITSELF (a stopped cog resets its
smart pins, the line's among them) and dropped on the host; not before the message,
the target's stdio taking a lock (__lockio) a stopped cog could hold. And
ogo_panicking, set first thing in every panic (ogo_panic, ogo_panic_begin ahead of a
value's or an assertion's message), makes main's return wait for a panic under way
on another cog (ogo_end_program), which ends the program itself as Go's does once
begun. **A change to how a program ends is asked which cog wins a race between the
end and a panic.**
