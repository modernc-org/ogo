// Copyright 2026 The OctoGo Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Reconciled with the implementation 2026-10-08. What landed in each release,
// including the changes that reject a program an earlier one accepted, is in
// CHANGELOG.md; this list is only what is still owed.
//
// (goto's historical TODO is DONE: labels, labeled break and continue, and "goto"
// to a label of the same function under Go's rules -- never into a block, and never
// forward over a declaration that is in scope at the label.)
// (Select's historical TODO is DONE 2026-09-04: a send clause beside a default
// and several send clauses both work, gated on the cell's parked-receiver count;
// smart-pin clauses were decided out the same day -- the default-arm polling
// idiom is the supported form.)
// TODO 20260719 Go statements: per-goroutine stack size. Since 2026-10-07 the build
// sizes the stacks from the backend's listing, which has every function's frame and
// every call (`ogo build --gostack N` sets them outright), and since 2026-10-17 a go
// statement that runs at most once has a slot of its own, sized for its goroutine,
// where every go statement of the program does. What is left: a goroutine
// RECURSING through its own calls has no depth a listing bounds, and a program
// starting one is refused unless --gostack gives the size -- through direct calls,
// and since 2026-10-17 through interface calls too, and since 2026-10-18 through
// calls of function values, each reaching what the value's type may hold: the
// functions the program made values of that type, or every one of its signature
// where the program has a value of the type written out, `func(int) int`
// (internal/octogo/funcclasses.go) -- so obeam's BIF and handler tables, of one
// signature and two defined types, close no cycle. For a slot's size such a call
// is still taken to reach any function whose address the program takes, so a slot
// can be larger than it needs (a call through an interface reaches what its
// table's slot holds, since 2026-10-07); and a program with a go statement that may
// run more than once keeps the shared pool,
// seven slots of the deepest goroutine's size. The slot is fenced (since
// 2026-08-20): a goroutine that overruns it and still ends panics "goroutine stack
// overflow". And since 2026-10-18 a recursion is checked where it may run, on main's
// cog and on a goroutine whose slots --gostack sized: the build puts a check at the
// entry of each function on it (internal/octogo/stackcheck.go), which panics
// "goroutine stack overflow" before the recursion writes past its stack, keeping
// what the panic needs free. Since 2026-12-15 a slot --gostack sizes is held to
// what its goroutine needs by the listing until a check takes over, each call
// through an interface or a function value at the deepest function it may reach,
// and where the listing cannot say that, to its deepest chain of calls, each such
// call at the shallowest; until then only to its chains of direct calls, and a
// goroutine whose deep frame was an interface's method ran past a slot of 200
// longs in silence (dom144). A method promoted from an embedded interface, a
// thunk calling through the field's table, is checked in the thunk.
// (The array TODO of 20260806 is DONE 2026-09-24: an array result may stand beside
// another, `func f() ([3]int, int)`, held in the result struct and written through
// an out parameter, which is copied with memcpy.)
// TODO 20260725 Complex numbers: planned for release 1.1 and specified ahead of the
// work under Complex types (planned). They need no heap, so their absence is work
// owed, unlike that of maps.
// When measuring any grammar change, compare the SETS of egg's First/Follow warnings
// before and after, not their counts, and confirm make actually REGENERATED --
// `touch specs.go` can land in the same second as a preceding checkout and leave
// parser.go "up to date", which reports zero warnings and has twice produced a false
// baseline.
// TODO 20260808 Two diagnostics still read differently from Go's, in shape rather
// than in content: an "invalid operation:" prefix on "cannot index"/"cannot slice",
// which Go drops there and keeps on "cannot indirect"; and "type int has no field
// f", where Go writes "n.f undefined (type int has no field or method f)". (A third,
// "cannot call non-function q.n", reads as Go's now: "invalid operation: cannot call
// q.n (variable of type int): int is not a function".) A COMPOSITE operand gets no
// type in the parenthetical -- a Kind names only a predeclared type, and a wrong
// name is worse than none.

// The C backend and the board loader are embedded, so no separate flexprop
// installation is needed.
//
// Usage:
//
//	ogo <command> [arguments]
//
// The commands are:
//
//	build       compile packages and dependencies
//	fmt         reformat source files
//	help        show help for a command
//	loadp2      load a program onto a Propeller 2 board (loadp2 passthrough)
//	run         compile and run a program on a connected board
//	smith       output a random program for compiler testing
//	test        test packages
//	version     print the ogo version
//
// Run "ogo help <command>" for more information about a command.
//
// Installation is "go install modernc.org/ogo@latest", which needs Go 1.26 or
// newer. The rest of this document is the language specification.
//
// # OctoGo Language Specification
//
// Draft of Oct 8, 2026.
//
// # Relationship to Go
//
// The goal is to support what pre-generics Go supports, wherever that is feasible
// on the target. A construct missing here is therefore work not yet done rather
// than a decision taken, unless it is listed below or said to be one where it is
// described. This matters when reading the rest of this document: a note that
// OctoGo "does not support X" records the state of the implementation when it was
// written, and is retired as X lands -- it is not, by itself, evidence that X was
// ruled out.
//
// What builds both as OctoGo and as Go and runs differently is listed in
// DIFFERENCES.md, each entry with a program and what each compiler makes of it; the
// examples are tests, run on a P2 board and under Go.
//
// Complex numbers are the one kind of Go type still owed -- maps being excluded
// by the heap they need: they are planned for release 1.1, and what they are to be
// is written down under Complex types (planned), so that nothing before them
// forecloses it.
//
// Recovering from a panic is owed as well, and planned for after v1: recover, and
// the deferred calls a panic runs on its way out, need no heap -- a record of each
// frame with deferred calls, which a panic unwinds to -- but they touch every
// function that defers and must be measured on the target before they are relied
// on. Until then recover is refused, and a panic runs no deferred call.
//
// Generics are the one part of Go held at arm's length: not supported, not
// planned, and not ruled out either. They are a question for after v1, on three
// counts -- whether an LL(1) grammar can describe them at all, whether they earn
// their complexity in Propeller 2 programming, and how they would interact with
// the whole-program specialization the compiler already intends to do. Nothing
// here is designed to exclude them.
//
// The deliberate deviations are rooted in the Propeller 2 hardware, not in
// keeping the language small:
//
//   - No heap. Nothing allocates at run time, which is ordinary for a
//     microcontroller. This is what rules out "new", every "make" form but the
//     slice one, maps, run-time string concatenation, and a function literal that
//     captures its surrounding scope. It is also why a reference must not outlive
//     what it refers to: where Go moves a referent to the heap and says nothing,
//     there is nowhere to move it to, so the program is refused instead. One rule,
//     met wherever a reference could leave its referent behind -- returning a
//     local's address or a slice backed by a local, storing either in a package
//     variable, handing either to another cog, calling a function that hands the
//     argument on, and calling a pointer method that keeps its receiver on a local.
//     A struct holding such a reference counts as one. Main's outermost block is
//     the one frame that outlives every cog, since main's end stops them all, so
//     what is declared there may go to a goroutine or a package variable.
//   - A goroutine is a physical cog, of which the P2 has eight. There is no
//     scheduler and no preemption, so "go" starts a real core, not a task. What
//     Go calls a data race, a variable one cog writes while another reads it, is
//     defined here instead ("Memory shared between cogs"): a cog may spin on a
//     flag another cog raises, and one writer and one reader need no lock.
//   - A channel is a P2 hardware lock over a cell in Hub RAM, giving a
//     synchronous rendezvous with no scheduler behind it. It is made as Go makes
//     one, "make(chan T)", and a declared channel is nil. The cell is static at
//     package level and the frame's in a function, so a channel a function makes
//     is refused where it would outlive the call, as a slice of a local array is
//     -- returned, kept, or handed to a goroutine -- but for main's outermost
//     block, which outlives every cog. A buffered channel, "make(chan T, n)", has
//     its n slots beside the cell, so n is a constant. (Until 2026-10-09 a channel
//     was made by its declaration, a static cell per declaration site, which Go
//     does not do, and held one value in flight only.)
//   - An interface value holds a POINTER, so a pointer is what goes into one: "&x",
//     not "x". Go accepts either and copies the value in, allocating for it; there
//     is no heap here to allocate into, so the value form is refused rather than
//     quietly made a reference to the variable it was written from. What that buys
//     is that a program which compiles here means exactly what it means in Go --
//     "&x" puts a pointer in the interface in both languages, and mutations through
//     x are visible through the interface in both. "&T{...}" works too, its storage
//     being a temporary of the frame rather than an allocation, and so subject to
//     the lifetime rule above. A type assertion "x.(*T)" and a type switch both
//     recover the concrete pointer. See internal/octogo/octogo.go.
//
// One refusal is not rooted in the hardware but in the toolchain: unreachable
// code -- a statement after a terminating statement as Go's specification
// defines one: a "return", a "goto", a "panic", a "for" with no condition and
// no "break", an empty "select", or a "switch", "select" or "if" whose every
// branch ends that way -- is a compile error here, where "go vet" reports it.
// Go's compiler accepts it and leaves the report to vet; there is no vet here,
// and the compiler is the one gate a program passes. What makes code reachable
// is Go's own rule, so the spelling that keeps code past an early return while
// debugging is the same in both: "if true { return }" is not a terminating
// statement. A statement after a "break" or a "continue", which vet reports
// too, is not refused: neither is a terminating statement, and such a program
// builds and runs as Go's does.
//
// # Parentheses where the parser needs them
//
// The compiler's parser is LL(1), generated from the grammar below. A few Go
// spellings cannot be described in that class without making unrelated decisions
// ambiguous, and where a spelling has an equivalent that carries its own
// delimiters, THE PARENTHESISED FORM MAY BE REQUIRED.
//
// This is a restriction on the implementation, not a change to the language. The
// parenthesised form is valid Go as written, so a program using it compiles both
// here and there; a more powerful parser -- a different generator, or a hand-written
// one once the grammar has settled -- must accept BOTH forms, and this section is
// what it is allowed to relax, never something it has to keep. Go itself restricts
// the other way for a related reason, refusing a bare composite literal in an "if",
// "for" or "switch" header where the "{" would be read as the block; C requires
// parentheses around a type in a cast, and around far more besides.
//
// It applies nowhere today. The one place it did, from 2026-08-04, was a conversion
// whose target is an UNNAMED composite type, `([]int)(xs)` being required where Go
// takes `[]int(xs)` as well. Measured then as a suffix after the type, the bare form
// cost two decisions; as a call after the type, the suffix coming after the call, it
// costs one -- `Signature` on "(", a function type with no result meeting the call
// -- and the generated parser settles that one as Go does, reading "[]func()(x)" as
// a type whose result is x. So both spellings parse since 2026-09-21. A conversion
// whose target is a NAME, `Row(r)`, needs no parentheses and never did.
//
// The rule for adding one: it is allowed only when the parenthesised spelling
// means the same thing in Go, so that obeying the restriction never produces a
// program Go reads differently.
//
// # Introduction
//
// This is the reference manual for the OctoGo programming language. For more
// information and other documents, see octogo.dev. (Planned, not active yet)
//
// OctoGo is a special-purpose language designed for the Parallax Propeller 2.
// It is strongly typed with no heap allocations and has explicit support for
// concurrent programming. Programs are constructed from packages, whose
// properties allow efficient management of dependencies.
//
// The syntax is compact and simple to parse, allowing for easy analysis by
// automatic tools such as integrated development environments.
//
// # Notation
//
// The syntax is specified using a variant of Extended Backus-Naur Form (EBNF):
//
//	Syntax      = { Production } ․
//	Production  = production_name '=' [ Expression ] '.' ․
//	Expression  = Term { '|' Term } ․
//	Term        = Factor { Factor } ․
//	Factor      = production_name | token | Group | Option | Repetition ․
//	Group       = '(' Expression ')' ․
//	Option      = '[' Expression ']' ․
//	Repetition  = '{' Expression '}' ․
//
// Productions are expressions constructed from terms and the following
// operators, in increasing precedence:
//
//	|   alternation
//	()  grouping
//	[]  option (0 or 1 times)
//	{}  repetition (0 to n times)
//
// Lowercase production names are used to identify lexical (terminal) tokens.
// Non-terminals are in CamelCase.
//
// Interpreted strings literals, like "foo", are tokens and will match
// literally, in this example the rune sequence "foo".
//
// Raw string literals, like `[0-9]`, are tokens and are interpreted as
// regexps, in this example matching a character class '0'-'9'. Repetitions,
// like in `re{min,max}` are not supported.
//
// Rune literals, like 'a', are tokens and will match literally, in this
// example the rune 0x61.
//
// # Source code representation
//
// Source code is Unicode text encoded in UTF-8. The text is not canonicalized,
// so a single accented code point is distinct from the same character
// constructed from combining an accent and a letter; those are treated as two
// code points. Each code point is distinct; for instance, uppercase and
// lowercase letters are different characters.
//
// # Characters, Letters, and Digits
//
// The following terms denote specific Unicode character categories:
//
//	unicode_digit  = `\p{Nd}` .
//	unicode_letter = `\pL` .
//
// The underscore character _ (U+005F) is considered a lowercase letter.
//
//	letter        = unicode_letter | "_" .
//	decimal_digit = `[0-9]` .
//	binary_digit  = "0" | "1" .
//	octal_digit   = `[0-7]` .
//	hex_digit     = `[0-9A-Fa-f]` .
//
// # Lexical elements
//
// # Comments
//
// Comments serve as program documentation. There are two forms:
//
//   - Line comments start with the character sequence // and stop at the end
//     of the line.
//   - General comments start with the character sequence /* and stop with the
//     first subsequent character sequence */.
//
// Formally:
//
//	white_space            = `/\*([^*]|\*+[^*/])*\*+/|//.*| |\t|\n|\r` .
//
// # Tokens
//
// Tokens form the vocabulary of the OctoGo language. There are four classes:
// identifiers, keywords, operators and punctuation, and literals. White space
// is ignored except as it separates tokens that would otherwise combine into a
// single token.
//
// # Semicolons
//
// The formal syntax uses semicolons ";" as terminators in a number of
// productions. Like Go, OctoGo programs may omit most of these semicolons
// using the standard insertion rules: when the input is broken into tokens, a
// semicolon is automatically inserted into the token stream immediately after
// a line's final token if that token is an identifier, a literal, one of the
// control-flow keywords that can end a statement ("break", "continue",
// "fallthrough", "return"), an increment or decrement operator, or closing
// punctuation.
//
// # Identifiers
//
// Identifiers name program entities such as variables and types. An identifier
// is a sequence of one or more letters and digits, where the first character
// must be a letter.
//
//	identifier = letter { letter | unicode_digit } .
//
// # Keywords
//
// The following keywords are reserved and may not be used as identifiers.
// Two of Go's are absent: "package" because a source file carries no package
// clause (see Packages), and "map" because a map allocates and the target has
// no heap (see Relationship to Go).
//
//	break       chan        default     fallthrough goto        import      range       select      switch
//	case        const       defer       for         if          interface   return      struct      type
//	continue    else        func        go                                                           var
//
// # Operators and punctuation
//
// The following character sequences represent operators and punctuation.
//
//	&    +     ==    !=    (    )
//	-    |     <     <=    [    ]
//	*    ^     >     >=    {    }
//	/    <<    =     :=    ,    ;
//	%    >>    !     <-    .    :
//	~    ++    --
//
//	+=   -=    *=    /=    %=
//	&=   |=    ^=    &^=   <<=   >>=
//
// There is no "&^" operator, and none is needed: "x &^ y" parses as "x & ^y",
// applying the unary complement, which is the value Go's AND NOT produces. The
// compound form "&^=" is a single token, since no such decomposition applies to
// an assignment.
//
// # Integer literals
//
// An integer literal is a sequence of digits representing an integer constant.
// An optional prefix sets a non-decimal base: 0b or 0B for binary, 0o or 0O
// for octal, and 0x or 0X for hexadecimal.
//
// For readability, an underscore character _ may appear after a base prefix or
// between successive digits.
//
//	int_lit        = decimal_lit | binary_lit | octal_lit | hex_lit .
//	decimal_lit    = "0" | ( `[1-9]` ) [ [ "_" ] decimal_digits ] .
//	binary_lit     = "0" ( "b" | "B" ) [ "_" ] binary_digits .
//	octal_lit      = "0" [ "o" | "O" ] [ "_" ] octal_digits .
//	hex_lit        = "0" ( "x" | "X" ) [ "_" ] hex_digits .
//
//	decimal_digits = decimal_digit { [ "_" ] decimal_digit } .
//	binary_digits  = binary_digit { [ "_" ] binary_digit } .
//	octal_digits   = octal_digit { [ "_" ] octal_digit } .
//	hex_digits     = hex_digit { [ "_" ] hex_digit } .
//
// # Floating-point literals
//
// A floating-point literal is an untyped floating-point constant. It has a decimal
// form -- an integer part, a fraction and an exponent -- and a hexadecimal one,
// whose exponent is a power of two and is required, as in Go.
//
//	float_lit = decimal_digits "." [ decimal_digits ] [ exponent ]
//		| decimal_digits exponent
//		| "." decimal_digits [ exponent ]
//		| hex_float_lit .
//	exponent  = ( "e" | "E" ) [ "+" | "-" ] decimal_digits .
//
//	hex_float_lit = "0" ( "x" | "X" ) hex_mantissa hex_exponent .
//	hex_mantissa  = [ "_" ] hex_digits "." [ hex_digits ]
//		| [ "_" ] hex_digits
//		| "." hex_digits .
//	hex_exponent  = ( "p" | "P" ) [ "+" | "-" ] decimal_digits .
//
// # Rune literals
//
// A rune literal represents a rune constant, an integer value identifying a
// Unicode code point. It is expressed as one or more characters enclosed in
// single quotes, as in 'x' or '\n'.
//
//	rune_lit         = '\'' ( `[^'\\\n\r]` | unicode_value | byte_value ) '\'' .
//	unicode_value    = little_u_value | big_u_value | escaped_char .
//	byte_value       = octal_byte_value | hex_byte_value .
//	octal_byte_value = "\\" octal_digit octal_digit octal_digit .
//	hex_byte_value   = "\\" "x" hex_digit hex_digit .
//	little_u_value   = "\\" "u" hex_digit hex_digit hex_digit hex_digit .
//	big_u_value      = "\\" "U" hex_digit hex_digit hex_digit hex_digit hex_digit hex_digit hex_digit hex_digit .
//	escaped_char     = "\\" ( "a" | "b" | "f" | "n" | "r" | "t" | "v" | "\\" | "'" | "\"" ) .
//
// # String literals
//
// A string literal represents a string constant obtained from concatenating a
// sequence of characters. There are two forms:
//
// Raw string literals are character sequences between back quotes, as in
// `foo`.
//
// Interpreted string literals are character sequences between double quotes,
// as in "bar"
//
//	string_lit             = raw_string_lit | interpreted_string_lit .
//	raw_string_lit         = '`' { `[^\x60]` } '`' .
//	interpreted_string_lit = '"' { `[^"\\\n\r]` | unicode_value | byte_value } '"' .
//
// # Constants
//
// There are boolean constants, rune constants, integer constants, and string constants.
//
//   - Constant values are represented by rune, integer, or string literals, or
//     identifiers denoting a constant.
//   - The boolean truth values are represented by the predeclared constants
//     true and false.
//   - The predeclared identifier iota denotes an integer constant.
//   - Numeric constants represent exact values of arbitrary precision and do not
//     overflow.
//   - A conversion of a constant to a numeric type is itself a constant, so
//     "const one = int32(1) << 16" is a constant expression and may be used
//     wherever one is, an array bound included. The value must be representable in
//     the target type ("int8(200)" overflows) and a float converted to an integer
//     type must be whole ("int32(2.5)" is truncated, and refused, in every position
//     the conversion may be written).
//
// # Variables and Memory Scoping
//
// A variable is a storage location for holding a value.
//
// The set of permissible values is determined by the variable's type.
//
// The static type (or just type) of a variable is the type given in its
// declaration.
//
// A variable's value is retrieved by referring to the variable in an
// expression; it is the most recent value assigned to the variable.
//
// If a variable has not yet been assigned a value, its value is the zero value
// for its type.
//
// # Hardware Scoping (Hub RAM vs. Cog RAM)
//
// (OctoGo Specific)
//
// OctoGo utilizes a strict zero-allocation model without Garbage Collection.
// Memory is statically allocated at compile time.
//
// Global/Package-Level Variables: Variables declared at the top level reside
// in the Propeller 2's shared Hub RAM. They are accessible by all physical
// Cogs but are subject to Hub access bottlenecks.
//
// Local Variables: Variables declared within a function or goroutine are
// scoped to the local execution stack. Depending on optimizations, these
// reside either in the limited Cog RAM (registers) for single-cycle access or
// as a reserved block in Hub RAM for the specific Cog's stack.
//
// Heap Allocation: There is no dynamic heap allocation in OctoGo. The new
// built-in is rejected outright; the make built-in is admitted only for a slice
// with a constant capacity, "make([]T, len, cap)", which reserves a fixed,
// compile-time-sized backing array rather than allocating on a heap. All memory
// thus stays deterministically bounded at compile time.
//
// # Memory shared between cogs
//
// (OctoGo Specific)
//
// Cogs share Hub RAM, and a variable there -- a package variable, or what a
// pointer or a slice reaches -- may be written by one cog and read by another with
// no channel between them. Go calls that a data race and leaves what it does to
// the compiler, which may keep the value in a register and never read it again.
// OctoGo defines it:
//
//   - A loop makes its reads on every pass. No read of Hub RAM is moved out of a
//     loop, kept from one pass to the next, or kept across a wait (p2.WaitMs and
//     the rest).
//   - A write is made where the program makes it, and a cog's writes reach Hub RAM
//     in the order it makes them. So a cog that writes a value and then a flag --
//     a ring buffer's element and then its index -- publishes the value with the
//     flag: a cog that tests the flag, and reads the value only where the test
//     found it set, reads what was written before the flag.
//   - Where no write, branch, loop or wait stands between them, two reads of one
//     variable may be made as one, reads of different variables may be made in
//     either order, and two writes of one variable may be made as the last of
//     them. That is why the reading cog above tests the flag before it reads the
//     value: the test is what orders the two reads.
//   - A value of 32 bits or fewer is read and written in one access, so another
//     cog sees it whole. A wider one -- a 64-bit integer, a string, a slice, an
//     interface value, a struct, an array -- takes several, and a cog that reads
//     one while another writes it may see part of each.
//   - A call orders only what its body does: one whose body writes, branches,
//     loops or waits stands between two accesses as those do, and one whose body
//     does none of them may be inlined and order nothing. Putting an access in a
//     function of its own does not order it.
//   - A hardware lock orders as a flag does, both ways: what a cog writes before
//     p2.Unlock reaches Hub RAM before the lock is free, and what it reads after a
//     p2.TryLock that answered true -- a test, which orders as above -- is read
//     after the lock was taken. So a record of several words written and read
//     under one lock is seen whole, by every cog that takes the lock to read it.
//
// So a cog may wait for another by spinning on a variable the other sets,
//
//	for ready == 0 {
//	}
//
// and one writer and one reader need no lock: a flag one cog raises and another
// waits for, or a ring buffer whose producer moves only its head and whose
// consumer moves only its tail. Where two cogs write one variable, an update such
// as "n++" is a read and a write, and of two made at once one may be lost; that is
// what a channel, or a hardware lock (p2.TryLock), is for. Which a program needs is
// a question of who writes: one writer and one reader need a flag; two writers of
// one variable, a lock or a channel; a record of several words that is rewritten
// while other cogs read it, a lock around it. One published once, or handed over a
// slot at a time as a ring buffer hands its elements over, needs only the flag.
//
// # Types
//
// A type determines a set of values together with operations and methods
// specific to those values.
//
//	Type = [ identifier "." ] identifier
//		| "chan" ( "<-" ArrowElemType | ChanElemType )
//		| "<-" "chan" ArrowElemType
//		| "[" [ Expression ] "]" Type
//		| "*" Type
//		| InterfaceType
//		| StructType
//		| "func" Signature .
//	ChanElemType = [ identifier "." ] identifier
//		| "chan" ( "<-" ArrowElemType | ChanElemType )
//		| "(" Type ")"
//		| "[" [ Expression ] "]" Type
//		| "*" Type
//		| InterfaceType
//		| StructType
//		| "func" Signature .
//	ArrowElemType = [ identifier "." ] identifier
//		| "chan" ( "<-" ArrowElemType | ChanElemType )
//		| "<-" "chan" ArrowElemType
//		| "(" Type ")"
//		| "[" [ Expression ] "]" Type
//		| "*" Type
//		| InterfaceType
//		| StructType
//		| "func" Signature .
//
// # Boolean types
//
// A boolean type represents the set of Boolean truth values denoted by the
// predeclared constants true and false.
//
//   - The predeclared boolean type is bool.
//   - A bool is a distinct type, not an alias for an integer: it may not be used
//     in arithmetic, and it transpiles to C99 _Bool -- one byte, normalized to
//     0 or 1 -- so a bool packs tightly in a struct or array and prints as true
//     or false rather than as 1 or 0.
//
// # Numeric types
//
// An integer type represents the set of integer values.
//
//   - The value of an n-bit integer is n bits wide and represented using two's
//     complement arithmetic.
//   - Division of two integer constants is integer division, as in Go: "7 / 2" is 3.
//     A constant expression with a floating-point operand divides as a float.
//   - A constant expression is computed in arbitrary precision and then converted to
//     the type it is used at, as in Go, so "var x int64 = 1 << 40" is 1099511627776
//     and not what a 32-bit shift would give.
//   - A shift by a count at least as wide as the value's type yields 0, or -1 for a
//     right shift of a negative value, as in Go -- not C's count-modulo-the-width. A
//     CONSTANT count must be a non-negative integer, which is a compile-time error
//     where it is not, as in Go: a count is converted to an unsigned type, so -1
//     does not fit and 1.5 is not one. A negative count that is not constant is a
//     run-time panic. A count that is a constant already inside the width costs
//     nothing extra; any other goes through a guard.
//   - An untyped constant shifted by a count that is not constant takes the type of
//     where the shift stands, as in Go -- the type it would take were the shift
//     replaced by the constant alone -- and never the count's: for an s of 40, "var
//     a int64 = 1 << s" is 1099511627776, "x & (1 << s)" is computed in x's type,
//     and "v := 1 << s" is an int. A context of a float type is refused ("var f
//     float64 = 1 << s" is "shifted operand 1 (type float64) must be integer"), and
//     so is a constant that is not whole, "1.5 << s", which no integer type holds.
//   - The most negative value of a signed type divided by -1 is itself, with a
//     remainder of 0, as in Go: the quotient is not representable, so the two's-
//     complement overflow stands rather than being undefined as it is in C.
//   - Explicit conversions are required when different numeric types are mixed in
//     an expression or assignment.
//   - int and uint are the target's word, 32 bits wide, and are types of their own:
//     int is NOT int32 and uint is NOT uint32, so mixing them takes a conversion
//     even though the two have the same width and representation here. byte and
//     rune are the two exceptions, being aliases as they are in Go -- byte IS uint8
//     and rune IS int32 -- and mix with what they name without one.
//   - An untyped constant takes the type of the context it appears in, so no
//     conversion is wanted where one fits: "var x int32 = 42" and "var y int64 = 42"
//     are both legal. Written on its own it takes its default type -- int for an
//     integer literal, rune for a rune literal, float64, bool, string -- so "x := 42"
//     is an int and "x := 'a'" is a rune.
//   - A conversion in a constant expression makes the constant TYPED, and it types
//     what it is combined with: with "const one = int32(1) << 16", "50 * one" is an
//     int32 and "scale := 50 * one" declares one.
//   - An untyped constant is taken by a context only where it is REPRESENTABLE
//     there, so a value too large for the type is refused ("var x int8 = 200" is
//     "constant 200 overflows int8") and so is a float that is not whole ("var n int
//     = 1.5" is "constant 1.5 truncated to int"). 2.0 is whole and converts wherever
//     an integer constant does. The rule is asked in every position a constant meets
//     a type: a variable or constant declaration, an assignment, a return, an
//     argument, a composite literal's element, a channel send, an explicit
//     conversion, and the operand beside a typed one in a binary operation or a
//     comparison ("x + 4294967296" for an int32 x is "constant 4294967296 overflows
//     int32", and "x == (1 << 32)" is too). Truncating a float is a RUN-TIME
//     conversion of a variable, "int(x)", which is legal and truncates as Go does.
//   - An integer division or remainder by a CONSTANT zero is refused where it is
//     written, whatever the dividend -- "x / 0", "x % (1 - 1)", "x / Zero" -- as Go
//     refuses it. A float divided by a constant zero is an infinity, as in Go.
//
// A floating-point type represents the set of IEEE-754 values: float32 and
// float64. Float literals, arithmetic, comparison, and conversion to and from the
// integer types are supported; unlike integer division, float division by zero is
// not a runtime panic (it yields the IEEE infinity or NaN). Complex numeric types
// are planned, and not implemented yet: see Complex types (planned).
//
// (OctoGo Specific): the Propeller 2 has no floating-point hardware for either
// width, so both are computed in software. A float32 is IEEE single precision,
// computed by the C toolchain's own routines. A float64 is IEEE double precision,
// as Go's is -- 53 bits of significand, about 16 significant decimal digits, every
// operation rounded to nearest, ties to even -- computed by routines the compiler
// writes into a program that uses a float64, and into no other. It costs more than
// a float32. Measured on a P2-EDGE at 160 MHz: an addition takes about 860 clocks
// (a float32's 660), a multiplication 1,720 (580), a division 2,900 (560) and a
// square root 6,200; the arithmetic and its printing add about 6 KB to a program,
// and printing one takes about 3.5 KB more stack than a float32's, the decimal
// expansion being exact. A
// program that needs no more than a float32's ~7 digits and is short of time or
// memory can say float32, as it would in Go -- but for the math package, whose
// functions are of float64, as Go's are.
//
// Until the decision of 2026-10-08 was carried out, a float64 was a float32 under
// its Go name. Refusing float64 instead was considered and declined: an untyped
// float constant would have to default to float32, and `x := 0.5` would differ from
// Go in its type.
//
// # Complex types (planned)
//
// Complex numbers are planned for release 1.1 and not implemented yet. What follows
// is what they are to be, written down ahead of the work so that nothing before them
// forecloses any of it; it is Go's, but for the precision this target has. Until they
// land, what would name one is refused where it is written: an imaginary literal,
// and the type names complex64 and complex128 where no declaration of the program
// gives them a meaning, report "complex numbers are not supported yet", and the
// built-ins complex, real and imag are refused as Built-in functions says.
//
//   - The types complex64 and complex128, and untyped complex constants, whose
//     default type is complex128. An imaginary literal is an integer or a
//     floating-point literal directly followed by "i" -- `2i`, `1.5e3i`, `0x1p-2i`,
//     Go's `imaginary_lit = (decimal_digits | int_lit | float_lit) "i"` -- and is an
//     untyped complex constant whose real part is zero.
//   - A value is a pair of floats, its real part and then its imaginary part, of
//     float32 for complex64 and float64 for complex128, so complex128 is as precise
//     as float64 is: double precision (see Numeric types).
//   - Constant arithmetic is exact, as for every numeric constant, and an untyped
//     complex constant whose imaginary part is zero is taken by a float or an
//     integer context where its real part is representable there, as in Go.
//   - The operators are Go's: +, -, * and / on two operands of one complex type,
//     unary + and -, and == and !=; complex values are not ordered. Division is
//     Go's, including what it yields for an infinite or a NaN operand: dividing a
//     value by zero does not panic, and a constant division by zero is refused.
//   - complex(r, i) makes one from two floats of one type, and real(c) and imag(c)
//     take its parts; for constant operands all three are constants, as in Go.
//   - A complex type converts to the other complex type, and to no other type; a
//     constant converts as Go converts it.
//   - println writes one as Go's built-in does, "(2+3i)", and printf as fmt does:
//     a verb it takes for a float formats each part, and flags, width and
//     precision apply to both.
//   - A complex value may be stored, passed, returned, sent on a channel, held in
//     an array, a slice or a struct, pointed to, and compared, as any other
//     numeric value may.
//
// # String types
//
// A string type represents the set of string values.
//
//   - A string value is a (possibly empty) sequence of bytes.
//   - The number of bytes is called the length of the string and is never
//     negative.
//   - Strings are immutable: once created, it is impossible to change the
//     contents of a string. (OctoGo Specific): with one exception, the string a
//     Builder's String() returns, which is a view of the Builder's backing array,
//     so a Reset and the writes after it change what an earlier result reads (see
//     the Builder below). Apart from what package unsafe can reach, no other
//     string shares storage a program can write.
//   - A string's bytes can be accessed by integer indices 0 through len(s)-1.
//
// (OctoGo Specific): Concatenation with "+" is limited to compile-time constants,
// which fold to a single literal. A concatenation with a non-constant operand is
// rejected, since building a new string at run time needs allocation and the
// target has no heap. A conversion whose result is of UNBOUNDED length is rejected
// for the same reason: string(b) from a byte slice needs as many bytes as the slice
// is long, and there is nowhere to put them. Where nothing keeps the string it is
// not built, as Go's compiler does not build it either: compared with an operand
// that calls nothing, measured by len, or switched on with a constant in every
// case, string(b) reads the bytes where they are, so a command word is dispatched
// with `switch string(word) { case "SET": ... }` at no cost. A conversion that
// builds nothing is free and is allowed: string(s) of a string, and one to or from
// a defined type over string, are the same bytes.
//
// The other direction is the same rule: []byte(s) and []rune(s) copy a string into
// a new slice, as long as s is, so for a variable s they are rejected where the copy
// would be kept -- declared, passed, stored or resliced. Where nothing keeps it, Go's
// compiler makes no copy, and neither does this one: ranged over, measured by len,
// and for []byte(s) the source of a copy or an append, the conversion reads the
// string where it is. A range over []rune(s) decodes the runes in turn, its key
// counting them, and len([]rune(s)) counts them:
//
//	for _, c := range []byte(line) {    // fine: the line's own bytes
//		sum ^= c
//	}
//	n := len([]rune(name))              // fine: the runes counted
//	b := []byte(line)                   // rejected: the copy is kept
//
// Of a CONSTANT string the length is known, and the conversion is allowed -- its slice is a slice
// literal's by another spelling, a backing array of the block it is written in
// (fresh each time it is evaluated) or a static one in a package variable's
// initializer, and the lifetime rules govern it as they govern a literal's. So is a
// conversion to a defined type over []byte or []rune, B("..."), under that name:
//
//	var reset = []byte("AT+RST\r\n")    // fine: package storage
//	buf := []rune("héllo")              // fine: five runes of the frame
//	cmd := Frame("PING")                // fine: type Frame []byte, the frame's
//
// A conversion from a RUNE is bounded -- four bytes at most -- so it is allowed, and
// its bytes are a temporary of the block it is written in:
//
//	for _, r := range s {
//		print(string(r))    // fine: used where it is made
//	}
//
// The result is a VIEW of that temporary, so the lifetime rules govern it as they
// govern a slice over a local array. It may be printed, compared, switched on and
// passed to a function that does not keep it; it may not be returned, stored where
// it outlives the block, sent on a channel, or handed to a Cog. Storing one in an
// array indexed by the loop is the case worth naming, since it looks like it should
// work: each iteration would hand back the same four bytes.
//
// A CONSTANT operand builds nothing either: string('A') is a constant string, as it
// is in Go, and folds to the literal bytes at compile time. Every spelling of a
// constant works -- a rune literal, an integer, a named constant, a constant
// expression -- and the result stands wherever a string literal does, a constant
// concatenation included:
//
//	var greet = "hi" + string('!')   // folds to "hi!"
//
// The bytes are Go's: the UTF-8 encoding of the code point, and "\uFFFD" for a value
// that is not one. An integer constant beyond U+10FFFF converts to that replacement
// rather than failing, because the conversion is to string; writing rune(1 << 40) is
// what fails, and it fails at that conversion. string(rune(0)) is a string of length
// one holding a NUL, a string here carrying its length rather than ending at one.
//
// That holds of conversions generally: one between two types of the same
// representation costs nothing and is the operand itself, while one between scalar
// types is a conversion of the value and truncates as Go says.
//
// Two DISTINCT struct types convert between each other exactly when their underlying
// types are identical -- the same fields, in the same order, with the same names and
// types -- which is Go's rule. Neither need be defined over the other:
//
//	type Point struct{ X, Y int }
//	type Vec struct{ X, Y int }
//
//	v := Vec(p)   // one shape under two names
//
// The value is COPIED, the two being separate C types however alike; a difference in
// any field's name, type or position is refused in Go's own words, "cannot convert p
// (variable of struct type Point) to type Other".
//
// A target in ANOTHER
// package is named as it is anywhere else, "geo.Celsius(20)" -- a type spelled where
// a call looks like it stands, and a conversion rather than a call for every kind of
// target: a defined scalar, an array, a slice, a struct or an interface.
//
// To build a string at run time without allocation, use the predeclared Builder
// over a caller-owned backing array -- the allocation-free counterpart to Go's
// strings.Builder:
//
//	var back [64]byte
//	sb := NewBuilder(back[:])   // a write cursor over the backing
//	sb.WriteString("value=")
//	sb.WriteRune('4')
//	s := sb.String()           // "value=4"
//
// NewBuilder(back []byte) wraps a fixed byte slice. The methods append into the free
// tail, and answer as Go's strings.Builder's are declared to:
//
//	WriteString(s string) (int, error)   append a string's bytes
//	WriteByte(c byte) error               append one byte
//	WriteRune(r rune) (int, error)        append a rune, UTF-8 encoded (U+FFFD for an invalid one)
//	Write(p []byte) (int, error)          append a byte slice's bytes
//	Reset()                               rewind to empty, reusing the backing
//	Len() int                             the number of bytes written
//	String() string                       a view of the written prefix
//
// Go's never fails, its backing growing; this one's is the caller's, of the size
// the caller chose. A write that does not fit writes what does -- WriteRune nothing
// of a rune that does not fit whole -- and answers the bytes written and a non-nil
// error, "short write" (Go's io.ErrShortWrite), so a truncation is seen where it
// happens. A statement that ignores the results is the Go one that ignores them.
//
// String() returns an ordinary string aliasing the backing, so it makes no copy, and
// the lifetime rules hold it as they hold a slice of the backing: over a local array
// it may not outlive the array -- returned, stored where it outlives the function,
// sent, or handed to a goroutine -- however it travels there, through a variable, a
// field, a reslice or a helper's result. It stays valid across further writes,
// which land after it, but not across a Reset followed by a write, which overwrites
// the bytes it shows: take the String when the building is done. Go's
// strings.Builder starts a fresh buffer on Reset so its earlier results survive;
// there is no heap to do that with here. A *Builder may be passed to a function, so
// building can be factored into helpers. No interface holds one yet, one asking for
// nothing among them: its methods are written where they are called and fill no
// method table, and what an interface holds may be asserted to one asking for them.
//
// Intent: Builder is predeclared for now, and is meant to move into the strings
// package, which exists, as strings.Builder. Its methods already have Go's names and
// results (Write, not WriteBytes, so a later Builder can satisfy io.Writer). What
// the move has to settle is the constructor: Go's Builder starts from its zero value
// and grows, and this one needs the backing NewBuilder is given, which Go's package
// has no function for. A type alias, `type Builder = strings.Builder`, can keep the
// predeclared name working through the move.
//
// # Array types
//
// An array is a numbered sequence of elements of a single type, called the
// element type.
//
//   - The number of elements is called the length of the array and is never
//     negative.
//   - The length is part of the array's type; it must evaluate to a
//     non-negative constant representable by a value of type int.
//   - The elements can be addressed by integer indices 0 through len(a)-1.
//
// # Slice types
//
//   - A slice is a descriptor for a contiguous segment of an underlying array
//     and provides access to a numbered sequence of elements from that array.
//   - The value of an uninitialized slice is nil.
//   - A slice therefore shares storage with its array and with other slices of
//     the same array.
//
// (OctoGo Specific): In OctoGo, slices are strictly non-escaping views over a
// fixed array's storage in pre-allocated Hub or Cog RAM -- a { pointer, length,
// capacity } header. Because there is no GC or dynamic allocator, a slice never
// acquires new backing memory. It may still grow or be re-sliced up to its
// capacity (the length of the backing from its pointer to the end); a slice's
// upper index bound reaches cap, not just length. Growing past cap has nowhere to
// go and is a runtime error, not a reallocation.
//
// A slice's backing comes either from slicing an existing array ("var a [N]T"
// then "a[i:j]") or from "make([]T, len, cap)", which reserves a fixed, compile-
// time-sized backing array. An empty slice is not nil, as in Go: "[]T{}" and
// "make([]T, 0)" compare unequal to nil where "var s []T" and a nil slice re-sliced
// compare equal, and each has length 0 and capacity 0. "append(s, x)" grows the length in place: the form
// "s = append(s, x)" panics when the slice is already at capacity, while
// "s, ok = append(s, x)" instead reports a full slice through ok — a bool — and
// leaves s unchanged. len(s) and cap(s) report the header's length and capacity.
//
// A whole slice is appended with Go's spread, "s = append(s, xs...)", where xs is a
// slice of the same element type; and, as in Go, a STRING spreads onto a []byte,
// "bs = append(bs, \"hi\"...)". It takes no other value beside the spread. Either the
// whole of it fits or none of it is appended: the ok form has one bool to report
// with, so a partial append would leave the caller nothing to read the truth from.
// The source and the destination may overlap, so "append(s, s...)" means what it
// means in Go.
//
// # Struct types
//
// A struct is a sequence of named elements, called fields, each of which has a
// name and a type.
//
//	StructType = "struct" "{" { FieldDecl ";" } [ FieldDecl ] "}" .
//	FieldDecl = "*" [ identifier "." ] identifier
//		| identifier [ "." identifier | { "," identifier } Type ] .
//
// A struct type may be written where a type is wanted rather than declared with a
// name of its own -- an ANONYMOUS struct:
//
//	var p struct {
//		x, y int
//	}
//
// As in Go, two of them are the same type when their fields match, so a value of
// one may be assigned to a variable of the other.
//
// Within a struct, non-blank field names must be unique.
//
// A field written as a bare type name is EMBEDDED: its own fields and methods are
// reachable on the outer type without naming it, and it is still reachable by that
// name when you want to be explicit.
//
//	type base struct{ n int }
//
//	func (b base) Get() int { return b.n }
//
//	type derived struct {
//		base
//		d int
//	}
//
//	var x derived
//	x.n = 1        // the promoted field
//	x.base.n = 1   // the same storage, named explicitly
//	println(x.Get())
//
// Go's rule for a selector is one search over fields AND methods together: the
// shallowest wins, so a field declared on the outer type shadows a promoted one of
// the same name, and two reachable at the same depth make the selector ambiguous
// rather than one of them being picked. Both are as in Go.
//
// The embedded type may be ANOTHER PACKAGE'S, written qualified. The field is then
// named after the type UNQUALIFIED, as in Go: what "struct{ lib.Leaf }" embeds is
// reached as "v.Leaf".
//
// A DEFINED type of any underlying kind embeds the same way -- "struct{ Count }"
// for a "type Count int", or a defined array type -- and its method set promotes.
// An INTERFACE embeds too: the field holds an interface value, a promoted call
// dispatches through whatever the field holds, and the outer type SATISFIES an
// interface through such a method -- which is what makes
//
//	type failer struct {
//		error
//		code int
//	}
//
// passable as an error once its field is set. A method unexported in the embedded
// type's own package does not promote across the package boundary, exactly as it
// cannot be named.
//
// An embedded POINTER, "struct{ *base }" or "struct{ *lib.Leaf }", promotes
// through the pointer, as in Go: a promoted field is read or written through it,
// a value receiver reads what it points at, and a pointer receiver takes the
// pointer as it is, nil included. A promoted read through a nil one panics at the
// selector, as any read through a nil pointer does. What Go refuses, this
// refuses: a pointer to a pointer, and a pointer to an interface.
//
// (OctoGo Specific): a predeclared type, "struct{ int }", is not supported yet,
// wherever the struct type is written; the predeclared interfaces, error and any,
// embed as any interface does.
//
// # Pointer types
//
// A pointer type denotes the set of all pointers to variables of a given type,
// called the base type of the pointer.
//
//   - The value of an uninitialized pointer is nil.
//
// Dereferencing a nil pointer panics, "panic: nil pointer dereference", which ends
// the program — one of the runtime checks, alongside an out-of-range index or slice, a
// division or remainder by zero, a shift by a negative count and appending past a
// capacity. It has to be a check rather than a trap the hardware springs: address
// zero on this target is ordinary Hub RAM, so without one a read yields whatever
// lives there and a WRITE stores into the boot area, both silently. "--unchecked"
// omits it with the rest, and then those are again what happens.
//
// The check covers every way a pointer is read or written through: "*p" and "*p =
// v", "p.f" and "p.f = v", a method called on a nil receiver that touches it, and
// on a pointer to an array "p[i]", "p[i] = v", "range p" with a value, "p[lo:hi]"
// and "*p" copied out. "len(p)", "cap(p)" and the index-only "for i := range p"
// dereference nothing, in Go too, and a nil "*[N]T" counts to N in them without
// complaint.
//
// A pointer to an ARRAY, "*[3]int", is the one pointer an index applies to, and it
// abbreviates the dereference exactly as Go does: "p[i]" is "(*p)[i]", and so are
// "len(p)", "cap(p)", "range p" and "p[lo:hi]". It is how an array is passed by
// reference without a slice header:
//
//	func fill(p *[3]int) {
//		for i := range p {
//			p[i] = i
//		}
//	}
//
// The pointer is a value, so copying it aliases the same array, while dereferencing
// it -- "b := *p" -- copies the array, as assigning one does. A defined array type
// takes a pointer the same way, "*Row".
//
// A conversion to a pointer to an array is Go's, its type written out or named,
// "(*[4]int)(x)" or "(*Row)(x)": from nil, from a pointer whose base type has the
// array's underlying type, and from a slice of the array's element -- the pointer
// then being the slice's backing, the slice's first elements, and the conversion
// panicking where the slice holds fewer than the array:
//
//	s := buf[2:]
//	hdr := (*[4]byte)(s)   // buf[2] through buf[5]
//	hdr[0] = 1             // writes buf[2]
//
// No OTHER pointer is indexable, which C would not say for itself: it indexes any
// pointer as the array it is not, so "p[1]" off a "*int" would read past the
// pointee. What a pointer points at is reached by "*p", and a field of a pointed-to
// struct by "p.field".
//
// The DEREFERENCE may be written out and carry a suffix, "(*p).x" and "(*p)[i]",
// which is what Go's "p.x" and "p[i]" abbreviate. For a pointer to a slice or a
// string it is the only spelling there is, an index on the pointer itself not being
// an operation in either language:
//
//	xs := []int{1, 5, 9}
//	p := &xs
//	println((*p)[1], len(*p))   // "p[1]" is not an operation, here or in Go
//	(*p)[2] = 4
//
// The ADDRESS may be written out around a method call, "(&v).m(args)", which is the
// mirror of that and means what "v.m(args)" means: a value receiver copies what the
// pointer points at, and a pointer receiver is what "v.m()" already takes the address
// for. It is admitted around a CALL only -- "(&v)[i]" is not "v[i]", the first being
// illegal Go for a slice v while the second is not, so accepting it would let through
// a program Go refuses.
//
// A method call written that way, "(*p).m()", is the same call as "p.m()".
//
// A composite literal may be ADDRESSED, "p := &T{...}", which is how a value is made
// without naming a variable for it. Go allocates; there is no heap here, so the
// literal is given a temporary of the enclosing function and the pointer is that
// temporary's. The lifetime rule therefore applies to it as to any local -- returning
// such a pointer, storing it in a package variable, sending it, handing it to a cog,
// or passing it to a function that keeps it are each refused, and what to do instead
// is what the diagnostic says: assign the value to a package variable and use that.
// Using it in the frame that made it, or passing it to a function that returns first,
// is what the form is for and costs nothing.
//
// # Package unsafe
//
// The package "unsafe" provides Pointer, as Go's does: a pointer of no type, through
// which a program reads one type's storage as another's and writes an address as a
// number -- the address of a buffer a driver is handed in a parameter block, or a
// value read at a fixed address of Hub RAM.
//
//	import "unsafe"
//
//	var params [16]uint32
//	var screen [1920]uint32
//
//	params[1] = uint32(uintptr(unsafe.Pointer(&screen)))
//	clock := *(*uint32)(unsafe.Pointer(uintptr(0x14)))  // what p2.ClockFreq reads
//
// The conversions are Go's: a pointer of any type converts to a Pointer and a Pointer
// to a pointer of any type, and a Pointer converts to and from uintptr. Nothing else
// converts to or from one -- not another integer type, not a constant. A Pointer is
// compared with another or with nil, assigned, passed, returned, held in a field, an
// element, a channel and an empty interface, and printed by "%v" and "%T"; it is
// neither dereferenced nor indexed nor computed with, which is what the conversion
// to uintptr is for:
//
//	func elem(base unsafe.Pointer, i int) *uint32 {
//		return (*uint32)(unsafe.Pointer(uintptr(base) + uintptr(i)*4))
//	}
//
// A store through a converted pointer, "*(*uint32)(p) = v", works as it does through
// a pointer variable, and a block is read as an array through a pointer to one,
// "(*[16]uint32)(unsafe.Pointer(uintptr(params[1])))". An alias, "type P =
// unsafe.Pointer", is the same type; a type DEFINED over unsafe.Pointer is not
// supported yet.
//
// The lifetime rules follow a Pointer as they follow the pointer it was converted
// from: "unsafe.Pointer(&x)" for a local x is refused where "&x" is -- returned,
// stored in a package variable, handed to a cog or to a function keeping it. A
// uintptr is a number, and a number carries an address where no rule can follow it,
// into any variable and back into a pointer later, so the address of storage of a
// frame is refused as a uintptr, "uintptr(unsafe.Pointer(&x))", wherever it is
// written; a function that makes a uintptr of a pointer parameter is taken to keep
// what it is handed. What a program computes as a number and converts back is the
// program's to answer for, as in Go: nothing here can know which storage an
// arbitrary number addresses.
//
// Sizeof, Alignof and Offsetof are Go's: constants of type uintptr, of an operand
// that is not evaluated -- the size of a value of its type, its alignment, and for a
// selector x.f the offset of the field f in the struct x is or points to, through
// embedded structs but no embedded pointer. The values are the TARGET's layout, which
// is not Go's on a 32-bit host in every case:
//
//   - a bool, an int8 and a uint8 take a byte and an int16 and a uint16 two; an
//     int64, a uint64 and a float64 eight, aligned on four; every other scalar
//     four;
//   - a pointer, a channel, a function value and a Pointer four; a string eight, a
//     slice twelve, an interface eight;
//   - an array its elements, aligned as its element;
//   - a struct aligned on four and its size a multiple of four, a field aligned on
//     four where it takes four bytes or more and on its own alignment otherwise --
//     struct{ a uint8; b [3]uint16 } has b at 4 and takes twelve bytes, where Go
//     puts b at 2 and takes eight -- and an empty struct four, struct{} taking a
//     hidden byte here. A field of no bytes moves nothing, whatever its element.
//
// Alignof is the alignment a field of the type is given: four for any value of four
// bytes or more. A build checks what Sizeof says of each type it is asked against
// the target's own compiler and fails where the two differ.
//
//	const hdrSize = unsafe.Sizeof(Hdr{})
//	var frame [hdrSize + 64]byte
//	crc := (*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&h)) + unsafe.Offsetof(h.crc))) // a package h
//
// Add and Slice are Go's too. Add(ptr, len) is ptr moved on len bytes, an
// unsafe.Pointer; Slice(ptr, len) is a slice of len elements over the storage ptr
// points at, of type []T for a ptr of type *T, its capacity len. The length is of
// any integer type or an untyped constant, which must fit an int and, for Slice, not
// be negative; at run time Slice panics where Go's does, for a negative length or one
// past an int, and for a nil ptr with a length. The lifetime rules read Add as the
// pointer it moves and a slice from Slice -- or a slice of it, or an element's
// address in it -- as the storage its pointer points at: "unsafe.Slice(&a[0], n)" of
// a local array a is refused where "a[:]" is.
//
//	words := unsafe.Slice((*uint32)(unsafe.Pointer(uintptr(params[1]))), 16)
//	next := unsafe.Add(p, unsafe.Sizeof(Hdr{}))
//
// String, StringData and SliceData are not provided yet.
//
// # Interface types
//
// An interface type defines a type set.
//
//   - A variable of interface type can store a value of any type that is in the
//     type set of the interface.
//   - The value of an uninitialized variable of interface type is nil.
//
// (OctoGo Specific): An interface value is two words -- a pointer to the value it
// carries, beside a pointer to a statically emitted vtable, one table per (concrete
// type, interface) pair. Assigning one interface value to another copies both
// words, as in Go.
//
// A method call through a NIL interface panics ("nil pointer dereference"), as in
// Go. The check rides every interface call and is removed by "ogo build
// --unchecked" with the other checks.
//
// What goes INTO one is a pointer, and only a pointer:
//
//	var s Shape = &q      // this
//	var s Shape = q       // not this: "an interface holds a pointer here; write &q"
//
// Go accepts both, copying the value into storage it allocates. There is no heap
// here to allocate into, so the value form is refused rather than quietly made a
// reference to q -- which would differ from Go the moment anything assigned to q
// afterwards. Refusing it is what makes a program that compiles here mean exactly
// what it means in Go: "&q" puts a pointer in the interface in both languages, and
// what is written through q is visible through the interface in both.
//
// A composite literal may be addressed, "&T{...}", and is the way to put a fresh
// value in an interface. Its storage is a temporary of the enclosing function
// rather than an allocation, so the lifetime rule applies to it as to any local: an
// interface made from one may not outlive the function.
//
// ANY expression already of pointer type goes in as it stands -- there is nothing to
// address and nothing to copy:
//
//	var s Shape = New()   // a call's result
//	var t Shape = b.p     // a pointer field, an element, a chain reaching one
//
// What Go has no syntax for is taking the ADDRESS of a call's result, "&f()"; bind it
// to a variable and take that.
//
// An interface type may be written where a type is WANTED rather than declared with
// a name of its own -- as a parameter, a variable's type, a struct field -- and the
// empty one is spelled "any" as well:
//
//	func measure(s interface{ area() int }) int { return s.area() }
//
//	var e any = &q                  // the same type as interface{}
//	var f interface{} = e
//
// Identity is by METHOD SET, not by where the type was written or in what order its
// methods were listed: two anonymous interfaces with the same methods are one type,
// and a value passes between them. "any" is exactly the empty one, so it and
// "interface{}" are interchangeable.
//
// "error" is the universe's other interface, "interface{ Error() string }" under a
// name, and it obeys every rule above: a POINTER goes in, an interface may embed it,
// and it is one type across every package because it belongs to none of them.
//
//	var ErrTimeout = errors.New("timeout") // a SENTINEL, made where it is declared
//	func read() (int, error)              // what a failing operation returns
//	if err != nil { ... }                 // the zero interface carries no table
//	if errors.Is(err, ErrTimeout) { ... } // recognised by identity, through wrapping
//
// An error value has to live somewhere, and there is no heap: errors.New makes its
// error where the call stands, as make makes a channel, so the sentinel is declared
// in a package variable and a function returns one of those, or the address of a
// variable of its own error type. errors.As and a type switch read what an error
// carries. See the errors package under Packages.
//
// A comparison between an interface and a CONCRETE value is one of these: Go
// converts the concrete side to the interface and compares the same two words, so a
// type that does not implement the interface is refused exactly as it would be in an
// assignment.
//
// A CONVERSION names the interface where the position does not:
//
//	s := Shape(&q)        // the same two words "var s Shape = &q" builds
//	a := any(&q)          // and the empty one under the name for it
//	w := Shape(n)         // an interface whose method set covers Shape's
//
// It stands wherever an expression does -- a declaration, an assignment, an
// argument, a return, a literal's element, a send, the operand of a method call or
// a type switch. What it does not do is get past the rules the assignment obeys:
// "Shape(q)" is refused exactly as "var s Shape = q" is, and a conversion of a
// local's address reaches that local exactly as the address itself does, so it may
// no more outlive the frame.
//
// Go's method-set rule is kept, since it is what makes the address correct: a value
// of T carries the methods declared on T and *T carries all of them. Taking the
// address is therefore never the thing that makes a type fail to implement an
// interface, only the thing that makes it succeed.
//
// A type assertion recovers the pointer an interface value carries:
//
//	q, ok := s.(*sq)   // ok reports whether it held; q is nil when it did not
//	q := s.(*sq)       // panics when it does not hold, as Go's does
//
// The asserted type is a pointer type, since a pointer is what went in. It has to
// supply the interface's method set, or the assertion could never hold and the
// program says something it cannot have meant: that is Go's "impossible type
// assertion", reported here as one. One vtable is emitted per (concrete type,
// interface) pair, so the test is a pointer comparison of the second word -- there
// is no type id to read and no name to compare.
//
// A type switch asks that question several times, and each clause binds the name
// at the type that clause proved:
//
//	switch v := s.(type) {
//	case *sq:            // one type named, so v is that pointer
//		println(v.n)
//	case *rect, *circle: // several, so v keeps the interface type
//		println(v.Area())
//	case nil:            // the zero interface value, which carries no type
//		println(0)
//	default:
//		println(v.Area())
//	}
//
// That is Go's rule, and the reason a clause is a scope of its own. The name may be
// left out, "switch s.(type)", when the clauses only need to select. A case naming
// a type that could not supply the method set is Go's "impossible type switch
// case", reported here as one, as is a case named twice.
//
// The pointer may be to any type, as anything's address goes into an interface: a
// predeclared one, "case *int:", an array, "case *[4]uint32:" or a defined one, a
// slice, "case *[]byte:", and another pointer, "case **T:", which is what "any(&p)"
// holds for a p *T. Such a pointer has no methods, so only an interface asking for
// none holds one -- "any" above all:
//
//	func show(i any) {
//		switch v := i.(type) {
//		case *int:      // v is an *int
//			*v++
//		case *[4]byte:  // v is a *[4]byte, indexed as any pointer to an array is
//			v[0] = 1
//		}
//	}
//
// A case may name an INTERFACE instead, written bare -- "case T:" where a concrete
// case is "case *X:", the star being there because what an interface holds is a
// pointer. It matches on the METHOD SET: any dynamic type implementing T takes the
// clause, and the name binds at T.
//
// Matching a SET is what makes clause order matter. Where a type satisfies two of
// them, the first clause wins:
//
//	switch v.(type) {
//	case T:   // taken for a type implementing both
//	case U:
//	}
//
// The program is closed, so "implements T" is a question this compiler answers by
// listing the types that do -- there is no run-time method lookup, only the same
// table comparison a concrete case makes, once per type that qualifies.
//
// The interface may be written out, as Go's own errors.Is asks for a wrapper:
//
//	switch x := err.(type) {
//	case interface{ Unwrap() error }: // x is of that type
//		err = x.Unwrap()
//	}
//
// An interface written out is a type wherever one is, a variable's, a field's or a
// parameter's, and a value going into one is asked its method set as for a
// declared one. A conversion to one, "interface{ M() }(x)", is not supported yet:
// "any(x)" is the empty one's spelling, and a variable of the type, or the type
// declared and named, the others'.
//
// An assertion is a value, so a suffix may be applied to it where it stands --
// "e.(*P).foo()", "e.(*P).n", "e.(*P).xs[i]" -- and each is checked against the
// ASSERTED type. That includes an assignment target, "e.(*P).n = 1", the assertion
// yielding a pointer through which the field is addressable.
//
// An interface value may be assigned to a variable of ANOTHER interface type when
// the target's method set is a subset of the source's -- widening, since anything
// the source holds already has the target's methods. It is the same two words: the
// data pointer unchanged, beside the table for the target and whatever concrete
// type the value holds. The other direction is what an assertion is for.
//
// A type ASSERTION to an interface, "s.(T)", asks the same question of one type,
// in both forms -- "t := s.(T)" panics when it does not hold, "t, ok := s.(T)"
// reports it. Written without a star for the same reason a case is: "*T" would be a
// pointer TO the interface. What comes back is another interface VALUE, not the
// pointer that went in.
//
// Generic interface constraints, unions and the underlying-type
// "~" operator belong to generics, which is a separate question entirely; an
// interface here strictly defines a method set.
//
// An interface may EMBED another, written as its name standing alone, and takes
// that one's methods as its own:
//
//	type Z interface {
//		T
//		U
//		baz() int
//	}
//
// Two embedded interfaces may declare the same method, which is one method -- a
// table has one slot per name. The name embedded may be declared anywhere in the
// package, before or after, and it may be ANOTHER PACKAGE'S, written qualified:
//
//	type ReadCloser interface {
//		io.Reader
//		Close() int
//	}
//
// An interface that embeds itself, directly or through others, defines its method
// set in terms of itself and is refused; embedding a type that is not an interface
// is Go's type-constraint syntax, which belongs to generics and is refused as well.
// A qualified name must be an EXPORTED interface of an imported package, as every
// other qualified name must be.
//
//	InterfaceType = "interface" "{" { MethodSpec ";" } [ MethodSpec ] "}" .
//	MethodSpec = identifier [ "." identifier | "(" [ ParameterList ] ")" [ Type | "(" ResultList ")" ] ] .
//
// # Channel types
//
// A channel provides a mechanism for concurrently executing functions to
// communicate by sending and receiving values of a specified element type.
//
//   - The value of an uninitialized channel is nil.
//
// (OctoGo Specific): Channels map directly to Propeller 2 hardware locks and
// statically allocated Hub RAM buffers. They facilitate synchronous, lock-step
// communication without a software scheduler.
//
// A channel is made by "make(chan T)", or "make(chan T, n)" for a buffered one, as
// in Go, and a defined channel type by "make(C)"; a declared channel with no value
// is nil, and a
// send, a receive or a range on a nil channel blocks for ever and closing one
// panics, as in Go. A make in a package variable's initializer makes a static cell.
// A make in a function makes a cell in the block the make stands in, which the
// lifetime rules hold to that block as they hold a composite literal's address: a
// channel a function makes may not be returned, kept in a package variable, handed
// to a goroutine or sent on a channel, and a make in a loop's body makes the one
// cell for every pass, which may not be stored outside it. Main's outermost block
// outlives every cog (see the lifetime rules), so the ordinary
//
//	func main() {
//		ch := make(chan int)
//		go worker(ch)
//		println(<-ch)
//	}
//
// is what it is in Go. A channel a goroutine of another function uses is made at
// package level, "var ch = make(chan T)", or in main and passed down.
//
// Every cell one make makes shares that make's hardware lock, taken once before
// the program starts, so a make costs no lock of its own however often it runs;
// the lock serves only the atomicity of the cell, and sharing one costs contention
// and nothing else. The make sites of a program take eight locks at most, a ninth
// site sharing the first's and so on, so the cog pool and the program's own
// p2.NewLock() keep the other eight: past sixteen the hardware hands out the last
// lock again rather than fail, and a lock of the program's own shared with a
// channel's would deadlock a cog holding it while it sent on that channel. A channel variable declared without a value that nothing
// assigns, and whose address nothing takes, and that a send, a receive, a close or
// a range uses, is refused: it is nil, every operation on it blocks for ever, and
// on the board nothing says so. Go takes such a program. (Until 2026-10-09 a
// channel was made by its declaration -- "var ch chan T" a live channel, one cell
// per declaration site shared by every run of a function -- and that refusal is
// what an unchanged program of then meets.)
//
// A receive may stand alone as a statement, "<-ch", discarding the value. The
// receive still happens, so on a rendezvous channel that is how one goroutine
// waits for another.
//
// "close(ch)" says no more values will be sent. Every receive on a closed channel
// then yields the element's zero value at once instead of waiting, and the comma-ok
// form reports which of the two it got:
//
//	v, more := <-ch
//	if !more {
//		// the producer has finished
//	}
//
// A value already in the cell is taken even after the close, so nothing sent before
// it is lost. Sending on a closed channel and closing a closed channel both panic,
// as in Go: each is the producer and the closer disagreeing about who was finished.
// Closing a receive-only channel is refused, as Go refuses it: only a sender can
// know it has finished.
//
// A nil channel behaves as Go's does: a send or receive on one blocks forever --
// parking the cog it runs on while the rest of the chip continues -- a nil
// channel's clause in a "select" is never ready, which is how an arm is disabled,
// and "close" of one panics.
//
// A "for range" over a channel receives until it is closed, which is the loop that
// pairs with it:
//
//	for v := range ch {
//		// v is the element; the loop ends when the producer closes ch
//	}
//
// The single variable holds the ELEMENT -- a channel has no index to put in a first
// one -- so a second is refused, as it is for a range over an integer. An assigning
// clause, "for last = range ch", writes its variable only on a receive that
// succeeded, so after the loop it holds the last value rather than the zero the
// closed channel yields.
//
// # Blocks
//
// A block is a possibly empty sequence of declarations and statements within
// matching brace brackets.
//
//	Block = "{" { Statement ";" } [ Statement ] "}" .
//
// In addition to explicit blocks in the source code, there are implicit
// blocks:
//
//   - The universe block encompasses all OctoGo source text.
//   - The package block contains all OctoGo source text for all .ogo files
//     residing in the same directory.
//   - Each file has a file block containing all Go source text in that file.
//   - Each if, for, and switch statement is considered to be in its own
//     implicit block.
//   - Each clause in a switch or select statement acts as an implicit block.
//
// Blocks nest and influence scoping.
//
// # Declarations and Scope
//
//   - A declaration binds a non-blank identifier to a constant, type,
//     variable, function or package.
//   - Every identifier in a program must be declared.
//   - No identifier may be declared twice in the same block and and no
//     identifier may be declared in both the file and package block.
//
// The grammar:
//
//	TopLevelDecl = FuncDecl | VarDecl | ConstDecl | TypeDecl .
//
// # Scope Rules
//
// OctoGo is lexically scoped using blocks:
//
//   - The scope of a predeclared identifier is the universe block.
//   - The scope of an identifier denoting a constant, type, variable, or
//     function (but not method) declared at the top level is the package
//     block.
//   - The scope of an identifier denoting a method receiver, function
//     parameter, or result variable is the function body.
//   - The scope of a constant or variable identifier declared inside a function
//     begins at the end of its specification and ends at the end of the innermost
//     containing block.
//   - An identifier declared in a block may be redeclared in an inner block.
//     While the identifier of the inner declaration is in scope, it denotes the
//     entity declared by the inner declaration (shadowing).
//
// # Exported Identifiers
//
// An identifier is exported to permit access from another package (imported
// package) if the first character of the identifier's name is a Unicode
// uppercase letter and the identifier is declared in the directory block or is
// a field/method name.
//
// # Variable Declarations
//
// A variable declaration creates one or more variables, binds corresponding
// identifiers to them, and gives each a type and an initial value.
//
// If expressions are given there must be one per identifier, each variable
// taking its own ("var a, b = 1, 2"); alternatively a single call yielding one
// value per identifier may stand in for the whole list ("var q, r = divmod(17,
// 5)"). Otherwise each variable is initialized to its zero value.
//
// Grammar:
//
//	VarDecl = "var" ( VarSpec | "(" { VarSpec ";" } [ VarSpec ] ")" ) .
//	VarSpec = IdentifierList ( Type [ "=" ExpressionList ] | "=" ExpressionList ) .
//
// An initializer must have the declared type, exactly as an assignment's right-hand
// side must; an untyped constant takes the declared type, and is bounded by it. The
// element type of an array or a slice is part of this, so writing the wrong type
// into an element is reported wherever the container was declared.
//
// # Short Variable Declarations (:=)
//
// To satisfy the LL(1) constraints of the OctoGo parser, short variable
// declarations are syntactically parsed as a PostfixOp extending an
// AssignHead, but they act semantically as declarations.
//
//	Syntax mapping: { "," LhsItem } ":=" Expression
//
// It is shorthand for a regular variable declaration with initializer
// expressions but no types.
//
// The variable takes the type of its initializer, and a named one is carried over
// in full, so "p := P{1, 2}" is checked exactly as "var p P = P{1, 2}" is -- its
// fields, its methods and the types they take. The four forms that name a type are
// a composite literal, the address of one, a copy of a variable that has one, and
// a call whose single result has one:
//
//	p := P{1, 2}      // P
//	p := &P{1, 2}     // *P
//	q := p            // P
//	p := mk()         // whatever mk returns
//
// # Redeclaration Rules
//
// Unlike regular variable declarations, a short variable declaration may
// redeclare variables provided they meet all of the following conditions:
//
//   - They were originally declared earlier in the same block (or the parameter
//     lists if the block is the function body).
//   - They are declared with the same type.
//   - At least one of the non-blank variables in the identifier list is new. A left
//     side that is nothing but blanks therefore introduces nothing and is rejected,
//     wherever the declaration stands -- a statement of its own, an init statement,
//     a range variable, or a select's short receive.
//
// As a consequence, redeclaration can only appear in a multi-variable short
// declaration. Redeclaration does not introduce a new variable; it merely
// assigns a new value to the original variable. Short variable declarations
// may appear only inside functions.
//
// A declared variable must be used, as in Go, and it does not matter where the
// declaration stands: the ones inside a statement's header count too -- an "if",
// "switch" or "for" init statement, a range variable, and the one a select's
// "case v := <-ch" receives. A parameter and a result are not variables in this
// sense and may go unused, again as in Go. The one form outside the rule is the
// ":=" switch guard with no init statement, described under Switch Statements,
// where the name declared is what the switch switches on.
//
// # Constant Declarations
//
// A constant declaration binds an identifier to the value of a constant
// expression.
//
// A ConstSpec binds a list of identifiers to a list of expressions, which must be
// of equal length. Within a parenthesized group a ConstSpec may omit its expression
// list, in which case it repeats the previous spec's, positionally, together with
// its type. iota is a predeclared integer constant equal to the zero-based index of
// the ConstSpec in its group -- of the spec, not of the name, so every name on one
// line sees the same iota -- and a repeated expression therefore takes a new value
// at each spec.
//
//	ConstDecl = "const" ( ConstSpec | "(" { ConstSpec ";" } [ ConstSpec ] ")" ) .
//	ConstSpec = IdentifierList [ Type ] [ "=" ExpressionList ] .
//
// # Type Declarations
//
// A type declaration binds an identifier, the type name, to a type.
//
// A type may also be declared INSIDE a function, visible from its declaration to
// the end of the enclosing block, and may shadow a package type. Two local types
// of one NAME in one function are refused ("not supported yet" -- the emitter
// keeps one name per function), and a local INTERFACE type is refused; declare
// that one at package scope.
//
// The ALIAS form, "type A = B", declares another NAME for B, not a new type:
// values pass between the two spellings, B's methods are reachable through A,
// literals may be written with either name, and the two compare as one type. A
// method may not be declared ON an alias -- it would be a method on the target
// through the back door, which is Go's rule too. The target may be a NAMED type
// -- of this package, of another one ("type T = lib.X", which must be exported),
// or a predeclared one -- or a type WRITTEN OUT, "type Buf = []byte", "type Pair =
// struct{ X, Y int }", "type Fn = func(int) int": the alias is then that type,
// identical to every other spelling of it, assignable to and from a type defined
// over it as the literal is, and printed by %T as the literal. An alias cycle is
// refused where it is written, and so is an alias of a type written out that
// reaches itself, "type T = []T": no defined type stands between to break it.
//
//	TypeDecl = "type" ( TypeSpec | "(" { TypeSpec ";" } [ TypeSpec ] ")" ) .
//	TypeSpec = identifier [ "=" ] Type .
//
// A defined type is a distinct type that may carry methods, and it has the
// representation of the type it is defined over -- so a value of "type Name string"
// prints as a string, carries a length, indexes to a byte, slices, ranges over its
// runes and compares as one, and a value of "type List []int" is a slice in every
// one of those ways. Only its identity differs: which methods it has, and that it
// is not the same type as what it is defined over.
//
// A defined type over a struct is written and used as that struct is -- its fields
// are read and set, a literal fills it the same way, and it compares -- and it is a
// distinct type all the same, exactly as one over an int is. It passes, assigns,
// returns, is sent and compares only where its own name is wanted; a conversion is
// what carries a value across, in either direction, and copies the fields as any
// struct value does. Two names over one shape are two types whether or not either
// was defined over the other.
//
// It is also type-checked as the type it is defined over, following a chain of
// definitions to reach it: a value of one is bounded, converted, compared and passed
// as that type's values are. Its own name is what a diagnostic says and what carries
// its methods, so "var c Celsius = \"a\"" reads as Celsius, not as int.
//
// A defined type over an ARRAY carries methods too, in both receiver forms, and a
// value receiver is a COPY as Go's is. It travels as a pointer -- a parameter of
// array type corrupts unrelated code on this target -- and the method copies from it
// on entry, so writing to a value receiver leaves the caller's array alone. The
// receiver may be a variable, a package-level one, a pointer to either, a written out
// "(&v).m()", or a struct FIELD of the type -- "h.f.sum()", at any depth and through
// a pointer to the struct. An array ELEMENT is the one that is not wired up:
// "pool[1].m()" over a "[2]Row" is refused, an array of a defined array type being
// resolved to its extents, so nothing of the element type's name survives to hang a
// method on.
//
// A defined type over a channel is a channel too: a send, a receive and a select
// clause all reach it. The one thing such a type gives up is a method of its own,
// which is refused where it is written -- it is answered for by the channel cell's
// own name in the emitted C, and so has no type there to hang a method on.
//
// # Function and Method Declarations
//
// A function declaration binds an identifier to a function. If a Receiver is
// provided, it acts as a method declaration binding the function to the
// receiver's base type.
//
//	FuncDecl       = "func" [ Receiver ] identifier Signature [ Block ] .
//	Signature      = "(" [ ParameterList ] ")" [ Type | "(" ResultList ")" ] .
//	Receiver       = "(" ParamDecl ")" .
//	ParameterList  = ParamDecl { "," ParamDecl } [ "," ] .
//	ResultList     = ParamDecl { "," ParamDecl } [ "," ] .
//	ParamDecl      = "..." Type | Type [ "..." ] [ Type ] .
//	IdentifierList = identifier { "," identifier } .
//
// The final parameter may be written "...T", which makes the function variadic: it
// takes the rest of the call's arguments, however many, and inside the body the
// parameter IS a []T -- len, cap, range and indexing all ask a slice. A call may
// supply none of them. Only the final parameter may be one, only one name may share
// it ("a, b ...int" would make both variadic), and a result never is.
//
// A call passes an existing slice instead of values by writing "f(xs...)".
//
// (OctoGo Specific): Go allocates the pack a call builds. There is no heap here, so
// it is an array of the CALLING function, which the lifetime rules see exactly as
// they see a slice literal's backing: a callee that lets its variadic parameter
// outlive the call is refused, and told to take a slice of a package array instead.
// The spread form is judged by where its slice came from, as any slice argument is.
//
// A parameter or result list may name its entries or leave them unnamed, but not
// both: "(a, b int)" and "(int, int)" are the two-entry forms, while
// "(a int, string)" is illegal. Each ParamDecl is one type, optionally preceded
// by a name; the whole list is named when any ParamDecl carries a name, in which
// case a bare ParamDecl is a name sharing the next named entry's type
// ("(a, b int)"). Parameters and results share this grammar; an unnamed parameter
// is simply one the body does not refer to.
//
// A Receiver is a single ParamDecl, so it too may be named or unnamed: "(p Point)"
// binds the receiver to p, while "(Point)" and "(*Point)" declare a method whose
// body does not name its receiver -- the natural spelling for a method on an
// empty struct or any type used only to group behaviour. Reusing ParamDecl keeps
// the choice LL(1): the "(" Type" prefix is shared, and a second Type (the base
// type after the name) is what distinguishes the named form, exactly as for a
// parameter.
//
// If the function declaration omits the Block, it provides the signature for a
// function implemented externally (e.g., in the transpiled C runtime or PASM).
//
// # Expressions
//
// An expression specifies the computation of a value by applying operators and
// functions to operands.
//
//	ExpressionList = Expression { "," Expression } .
//	Expression     = SimpleExpr { RelOp SimpleExpr } .
//	SimpleExpr     = Term { AddOp Term } .
//	Term           = UnaryExpr { MulOp UnaryExpr } .
//
// # Operands
//
// Operands denote the elementary values in an expression. An operand may be a
// literal, a (possibly qualified) non-blank identifier denoting a constant,
// variable, or function, or a parenthesized expression.
//
//	UnaryExpr  = { UnaryOp } Factor .
//	Factor     = identifier [ FactorSuffix ] [ CompositeLit [ FactorSuffix ] ]
//		| int_lit
//		| float_lit
//		| string_lit [ FactorSuffix ]
//		| rune_lit
//		| "(" Expression ")" [ FactorSuffix ]
//		| "[" [ Expression | "..." ] "]" Type [ CompositeLit [ FactorSuffix ] | CallSuffix [ FactorSuffix ] ]
//		| "chan" ( "<-" ArrowElemType | ChanElemType )
//		| StructType CompositeLit [ FactorSuffix ]
//		| InterfaceType [ CallSuffix [ FactorSuffix ] ]
//		| FuncLiteral [ FactorSuffix ] .
//	CompositeLit = "{" [ ElementList ] "}" .
//	ElementList  = Element { "," Element } [ "," ] .
//	Element      = CompositeLit | Expression [ ":" ElementValue ] .
//	ElementValue = CompositeLit | Expression .
//
// A list may end with a trailing comma, which is what lets it be written across
// lines. The four that take one are the four Go allows it in -- a composite
// literal's elements, a call's arguments, a parameter list and a result list --
// and it is what the formatter writes for a list it spreads over lines, dropping
// one whose list closes on the same line. The lists Go does not allow it in are
// unchanged here: an assignment's right-hand side, a "return", a list of names.
//
// A composite literal's type may be qualified, "pkg.T{a, b}", naming an exported
// struct type of an imported package. The rules another package's names follow
// apply inside it: the type has to be exported to be named at all, a key has to
// name an exported field, and a positional literal, which fills every field in
// order, is refused outright for a struct that has an unexported one.
//
// A composite literal "T{a, b}" builds a value of the named struct type from its
// fields in declaration order. An Element may instead carry a key naming the field
// it fills, "T{b: 2}", in which case every Element must: the two forms may not be
// mixed, because once one Element names its field, position stops meaning anything.
// A keyed literal may name any subset of the fields in any order, and a field it
// does not name takes its zero value.
//
// An element value that is itself a composite literal may elide its type when that
// type is implied by position -- the element type of an array or slice literal, or
// a field's type in a struct literal -- so "[]P{{1}, {2}}" means "[]P{P{1}, P{2}}"
// and "Outer{{5}}" means "Outer{Inner{5}}". Because a "{" cannot begin an
// Expression, the elided form is distinguished from a keyed or ordinary element with
// one token of lookahead, keeping the grammar LL(1).
//
// (OctoGo Specific): Go admits the elision only inside an array, slice or map
// literal, and reports "missing type in composite literal" for a struct literal's
// field value. OctoGo takes it there too, for a struct-typed field and an
// array-typed one alike. The written form is what both languages accept, so a
// program that spells the type out is portable.
//
// A struct type may be written out in front of its literal instead of named, as in
// Go: "struct{ x, y int }{1, 2}", and "struct{}{}", the value a signal channel
// carries. Its values are checked as a named struct's are, and it is identical to
// every struct type with the same fields in the same order, wherever that one is
// written -- a variable's type, a parameter's, another literal's.
//
// A bracketed type may carry one too, giving an array literal "[N]T{a, b}" or a
// slice literal "[]T{a, b}". Elements may be positional, indexed ("[5]int{0: 1,
// 4: 9}", "[]int{2: 5}") or a mixture ("[]int{1, 4: 9}"); an index must be a
// constant, and the elements it skips are zeroed. An array literal may supply
// fewer values than its length, zeroing the rest, and no more; a slice literal's
// length and capacity are its highest index plus one.
//
// The length of an array literal may be written "...", "[...]T{a, b}", and is then
// the number the literal supplies: its highest index plus one, as for a slice
// literal, so "[...]int{1, 4: 9}" is a [5]int. That is how a table is written
// without counting it. As in Go, "..." stands for a length only in a literal's own
// type: "[...]int" anywhere else is refused, "invalid use of [...] array (outside a
// composite literal)".
//
// An array literal may stand as an element of a composite literal too, filling an
// array-typed field or an element of an array of arrays, since a nested aggregate
// is written where it stands, and either may be the operand of a "range", which
// binds it to a local of its own.
//
// A slice literal may stand anywhere a value may, since a slice is a header: it is
// bound to a local declared ahead of the statement, which is where its backing
// array comes from, and so has that local's lifetime -- returning one, storing one
// in a package variable, handing one to another cog or sending one on a channel is
// refused, exactly as it is for a slice of a local array.
//
// It may be SLICED where it stands as it may be indexed, "[]int{1, 2, 3}[1:]" -- in
// a declaration, as a "range" operand, as an argument -- and a row of it may,
// "[][2]int{{1, 2}, {3, 4}}[1][:]". The result views the literal's backing array
// and has its lifetime. An ARRAY literal may be indexed and not sliced, in Go as
// here: a slice expression needs an operand that is addressable, which a literal is
// not, and "[3]int{1, 2, 3}[1:]" is refused as "cannot slice unaddressable value".
// What a literal's element HOLDS is another matter -- a slice or a pointer among
// the elements is sliced wherever it points.
//
// A STRUCT literal may be read through a suffix as well, "P{1, 2}.x", "Q{}.tags[i]",
// "Line{}.a == P{}", and a method with a value receiver may be called on one,
// "P{1, 2}.Sum()": the literal is bound to a temporary of its type and the suffix
// applies to that. A pointer method is refused, as Go refuses it, the literal not
// being addressable ("cannot call pointer method Inc on P"), and so is a slice of
// an array field, "Q{}.tags[:]" ("cannot slice unaddressable value"). In an "if",
// "for" or "switch" header the literal is written in parentheses, "(P{1, 2}).x",
// as Go requires; a bare one there is a syntax error in both.
//
// An ARRAY literal stands in every one of those positions as well: as an
// initializer, as an element of another literal, as a "range" operand, as an
// argument, as a result, as the operand of an index, and -- since 2026-08-16 -- in
// an "append" argument and a channel send. The last two used to be refused, on the
// ground that C has no array value for the literal to become; it has one, the
// compound literal "(T){a, b}", which a literal of a DEFINED array type had been
// emitting there all along. The unnamed spelling was refused only for having no name
// to write, and the compiler mints that name.
//
// What may NOT stand in those two positions is a call RETURNING an array. Bind the
// result to a variable and use that, which is what the diagnostic asks for.
//
// That declaration may be at package scope as well as inside a function, with the
// type written or inferred, which is how a program states a lookup table:
//
//	var sizes [4]int = [4]int{1, 2, 4, 8}
//	var primes = []int{2, 3, 5, 7}
//
// A package-level table is laid out statically, so it costs no start-up work: an
// array is a static array, and a slice is a static backing array plus a header
// over it.
//
// An array literal of more than one dimension nests, each element being a literal
// of the row type. That row may be written with its type or with it elided, as Go
// allows, and the elision is the usual form:
//
//	var m = [2][3]int{{1, 2, 3}, {4, 5, 6}}
//
// A row shorter than its extent zeroes the rest, and an outer index that skips a
// row zeroes that row entirely, both following the one-dimensional rule. A slice
// of arrays IS supported, its element reached through a pointer to an array; the
// helpers that would take such an element by value take a pointer instead, a
// function parameter of array type corrupting unrelated code on this target (see
// doc/array-param-corrupts.c). An array of slices is supported too, each element
// being an ordinary slice header.
//
// A function PARAMETER of array type follows the same rule and is written as Go
// writes it, of any rank -- "func f(m [3][2]int)". It travels as a pointer and the
// callee copies from it into a local of its own, so it is the value Go passes; the
// pointer is how it crosses, not what it means.
//
// A row of such an array may be sliced -- "m[i][:]", or any sub-range of it --
// giving a slice over the row's own storage, so a write through it is a write to
// the array. The ARRAY ITSELF may be sliced the same way: "m[:]" over a [4][2]int
// is a [][2]int over that storage, the elements being its rows. Rank is no limit on
// either -- a row of a [2][3][4]int is a [3][4]int and slices to a [][4]int -- and
// the element of the result is named by the generated typedef above, so a slice
// made by slicing and one made by a literal are the same type and interchange.
//
// Every base a slice expression takes reaches this: a variable, a pointer to an
// array, a struct field, and a row reached through a chain. That is what makes the
// idiom for a slice with no heap -- a package-scope backing array, sliced where it
// is used -- available for an array element as for every other.
//
// A "chan" type may stand where a type-as-value may, so that "make(chan T)"
// parses, which is how a channel is made. Because the grammar is LL(1), a composite literal
// may not appear at the top level of an "if", "for" or "switch" header, where the
// "{" would be indistinguishable from the block that follows: those headers use
// HeaderExpression below, which is the ordinary expression grammar minus this one
// production. Parenthesizing restores it, exactly as in Go: "if p == (P{}) {".
//
//	HeaderExpression = HeaderSimpleExpr { RelOp HeaderSimpleExpr } .
//	HeaderSimpleExpr = HeaderTerm { AddOp HeaderTerm } .
//	HeaderTerm       = HeaderUnaryExpr { MulOp HeaderUnaryExpr } .
//	HeaderUnaryExpr  = { UnaryOp } HeaderFactor .
//	HeaderFactor     = identifier [ FactorSuffix ]
//		| int_lit
//		| float_lit
//		| string_lit [ FactorSuffix ]
//		| rune_lit
//		| "(" Expression ")" [ FactorSuffix ]
//		| "[" [ Expression | "..." ] "]" Type [ CompositeLit [ FactorSuffix ] | CallSuffix [ FactorSuffix ] ]
//		| "chan" ( "<-" ArrowElemType | ChanElemType )
//		| StructType CompositeLit [ FactorSuffix ]
//		| InterfaceType [ CallSuffix [ FactorSuffix ] ]
//		| FuncLiteral [ FactorSuffix ] .
//
// A slice or array type may appear as a Factor so that the type argument such as
// the "[]int" in "make([]int, 0, cap)" parses, and so that a conversion to one
// written out, "[]int(l)", "[4]byte(s)", parses as Go writes it. As in Go, an
// element type that is a function with no result takes the parentheses after it
// for its result: "[]func()(x)" is a type, and the conversion is written
// "([]func())(x)". A bare type used as a value is rejected by the semantic
// checker, as is new; make is accepted only for a slice with a constant capacity
// (see Slice types).
//
//	FactorSuffix = { Selector | Index | CallSuffix } .
//	Selector     = "." ( identifier | "(" ( "type" | Type ) ")" ) .
//	Index        = "[" ( Expression [ ":" [ Expression ] [ ":" [ Expression ] ] ]
//		| ":" [ Expression ] [ ":" [ Expression ] ] ) "]" .
//
// A single-expression Index "a[i]" indexes an element. The colon forms are slice
// expressions "a[low:high]", "a[low:]", "a[:high]" and "a[:]", which create a new
// { pointer, length, capacity } view over the operand's storage; an omitted low
// bound is 0 and an omitted high bound is the operand's length. For a slice operand
// the high bound may reach its capacity rather than only its length, and the
// result's capacity is the operand's capacity less low. Slicing a string yields a
// string (a string has no capacity).
//
// A third bound, "a[low:high:max]", sets the result's capacity to max less low
// instead, so that appending to it stops there rather than running on into storage
// the operand shares with someone else. That is the way to hand out a region of a
// package-level buffer, there being no heap to allocate one from:
//
//	var pool [256]byte
//
//	head := pool[0:0:64]    // appending stops at 64, not at 256
//	tail := pool[64:64:128]
//
// This form writes both of the bounds it follows: "a[l::m]" and "a[l:h:]" are not
// slice expressions. A string has no capacity to set, so it does not take one.
//
// The bounds must satisfy 0 <= low <= high <= max <= capacity. Constant bounds
// against an operand whose extent is known at compile time -- an array's -- are
// checked there and refused, as in Go; anything else is checked as the program runs
// and is a panic, the way an out-of-range index is. Bounds a compile-time extent
// settles as being in range carry no check at all. Each bound is evaluated once.
//
// A slice expression may itself be indexed or sliced again, "a[1:6][2]" and
// "a[1:6][1:4]", the index being checked against the length of the expression it
// applies to rather than the operand's. The same holds for a slice reached through
// an index, "s[i].v[j]", read or written.
//
// A string CONSTANT is indexed and sliced as a string variable is, and so is a
// string LITERAL where it stands -- "0123456789abcdef"[n&15] is how a digit is
// looked up. Its length is known, so a constant bound outside it is refused where
// it is written. What either yields is a byte or a string and NOT a constant, as in
// Go: "const c = digits[1]" is refused, while "len(digits)" is a constant still.
//
// The one operand that cannot be sliced this way is a row of a multi-dimensional
// array reached through an index, "m[0][:][1]": what the slice would view has to be
// named before the steps after it can be written, and an array is the one value
// with no C type to name it by. "m[0][:]" on its own is fine.
//
// # Functions implemented in Spin2
//
// (OctoGo Specific): A function declared without a body is implemented by a Spin2
// object its package carries, as a Go function without one is by its package's
// assembly: a .spin2 file in the package's directory, beside its .ogo files, whose
// PUB method of the function's name is what a call runs. Spin2 does not tell case
// apart, so Start is PUB start. It is the P2's own way of carrying code the
// compiler does not read -- a driver whose PASM runs on a cog of its own, which
// the method starts, or a method whose inline PASM runs in the cog calling it,
// where every clock counts.
//
//	// drv.spin2 declares PUB start(params) : ok and PUB stop()
//	func Start(params *[16]uint32) int
//	func Stop()
//
// The method takes as many parameters as the function and returns a value where
// the function declares one; a function returns one value at most, and takes no
// variadic parameter. A Spin2 method takes and returns 32-bit longs, so a parameter
// or a result is an integer of 32 bits or fewer, a bool or a pointer. Only a
// function may be implemented so, not a method; and a function without a body in a
// package carrying no .spin2 file, or none with such a PUB method, is refused.
//
// The compiler cannot see what the method does with a pointer it is handed, and a
// driver keeps what it is given -- the screen its cog reads for as long as the
// program runs -- so a function a Spin2 object implements is taken to keep every
// pointer argument, on another cog. The address of a local handed to one is
// refused, as it is by a function storing its parameter in a package variable; a
// package variable's address is not.
//
// A function whose method keeps nothing it is handed past the call -- a routine
// that reads a buffer and returns, a checksum, a copy -- says so as a Go function
// its assembly implements says it, with the directive //go:noescape on a line of
// its own among the comments above the declaration:
//
//	//go:noescape
//	func crc8(p *byte, n int32) uint8
//
// and a local's address may be handed to it, directly or through a function
// passing it on. The compiler takes the directive's word, as Go's does: a method
// that keeps the pointer after all -- a driver's cog reading it once the function
// has returned -- reads storage that is no longer the local's. What a goroutine is
// handed is asked as it always is, "go crc8(&buf[0], n)" refused for a local buf.
// The directive anywhere else is refused in gc's words: above a function with a
// body, "can only use //go:noescape with external func implementations", and above
// another declaration, inside a body or after code on its line, "misplaced compiler
// directive". `// go:noescape`, with a space, is a comment.
//
// gc's other directives mean nothing here, but what gc refuses of one is refused
// in gc's words, as gc refuses it in the file's Go twin, the file with a package
// clause in front: a directive after code on its line; a function's directive
// (//go:noinline, //go:nosplit and the rest) above anything but a function's or a
// method's declaration; //go:build anywhere, a file here having no package clause
// for it to stand above; //go:embed, which needs the embed package this compiler
// does not have; //go:linkname in a file not importing unsafe, or naming no
// function or variable of the package, or twice; the runtime's directives, the
// standard library's and cgo's. A directive gc takes is taken, and //go:generate,
// //go:fix and one gc does not know are comments.
//
// The object is compiled by the P2's C compiler, which imports it into the C of the
// program, one instance for the whole program. `ogo build` has it read the object,
// and whatever the object names in turn, from the directory the build reads its
// files from: the module's root, or the package's own directory where there is no
// ogo.mod. The host's C compiler has no such import, so a program calling a Spin2
// method runs on the board only.
//
// Two rules of Spin2 itself meet whoever writes such an object, and the backend's
// message names neither. A CON name, a method's name and a DAT label are one
// namespace, whatever their case: a label "bind" beside PUB bind is "Redefining
// symbol bind", and a label may not be a keyword ("reg" is one, met as a syntax
// error). And a cog register is an address below $200: a DAT label past it, in
// the LUT, is no register, and an instruction naming it as one fails where it is
// used, "operand does not appear to be a register".
//
// # Function types and function values
//
// A function type "func" Signature denotes the set of functions with that
// signature. Parameter and result names are no part of it, so "func(a int) int"
// and "func(b int) int" are one type.
//
// A declared function's name used as a value has the function's own type. It may be
// assigned to a variable, passed as an argument, returned as a result, or stored in
// an array element or a struct field, and a call through any of them is a call:
//
//	func add(a int, b int) int { return a + b }
//
//	type op struct {
//		fn   func(int, int) int
//		name string
//	}
//
//	func run(f func(int, int) int, a int, b int) int { return f(a, b) }
//
//	var chosen func(int, int) int   // the zero value is nil
//
//	func main() {
//		chosen = add
//		println(chosen != nil, chosen(1, 2), run(add, 3, 4))
//		o := op{add, "add"}
//		println(o.fn(5, 6))
//	}
//
// The zero value is nil and may be compared with nil. A function of another type is
// not assignable; the check is by signature, so it holds however the two were
// written. A function value transpiles to a C function pointer -- it costs nothing
// at run time and allocates nothing, the function being already there and only its
// address travelling -- which is also why it is always safe to send one to another
// cog: it names code, not the frame it was made in.
//
// A function with more than one result is a value like any other. What the value
// points at is a small wrapper that writes the results through a pointer the
// caller supplies rather than returning them: the target's C compiler cannot match
// a struct-returning function against a function pointer, and calling through one
// on another cog corrupts the program outright. The wrapper calls the function
// itself directly, which is correct, so an ordinary call of that function is
// unaffected. A "go" statement takes a value too, "go g(21)" -- a cog's entry
// point is generated per function TYPE in that case, and the pointer travels in
// the argument block.
//
// A method value, "gp.bump", is taken with its receiver BOUND: the compiler lifts
// it to a function of its own that names the receiver, so the value stays an
// ordinary one-word function pointer and costs nothing that any other function
// value pays. A method of several results is taken the same way, its lifted
// function writing them through the caller's pointer as above.
//
// The receiver may be reached through fields of struct values and constant
// indexes into arrays, "dev.Reg.get" and "rs[2].get", another package's variable's
// too, "lib.Bus.Ports[1].Send": its address is fixed when the program is built,
// and Go takes the same address when the value is made.
//
//	var switches = [...]func(bool){inst.motor.Enable, inst.heater.Enable}
//
// Three forms are refused by design:
//
//   - a VALUE-receiver method. Go copies the receiver at the moment the value is
//     made, and there is no heap to copy into; binding the address instead would
//     alias the variable, so the program would answer differently the moment
//     anything wrote to it.
//   - a receiver whose address is not fixed when the program is built: one not
//     reached from a package-level variable, a local's address not outliving the
//     value; an element of a slice, "sl[1].get", whose header Go reads when the
//     value is made; and an element indexed by a variable, "rs[i].get", whose
//     index Go evaluates then.
//   - a receiver that is a POINTER, or is reached through one: a variable of a
//     pointer type, a pointer field on the way, "dev.p.get", or an embedded
//     pointer the method is promoted through. Go saves the pointer's value when
//     the value is made; a binding made at compile time could only read it at each
//     call, and would answer differently once the pointer changed in between.
//
// A function literal calling the method, "func(k int) { gp.Set(k) }" or "func()
// int32 { return rs[i].get() }", reads the pointer and evaluates the index at each
// call, as it is written to, and is the way round all three.
//
// Go carries the receiver IN the value instead, which handles any receiver. The
// representation that would do that here -- a function value pointing at a struct
// whose first word is the code pointer -- costs about a quarter of the time of every
// call through a function value on this target, measured rather than guessed. See
// doc/funcval-cost.c, which also records how to revisit it.
//
// A method EXPRESSION, "T.M" or "(*T).M", binds nothing: it is the method as a
// function whose first parameter is the receiver, a T or a *T as written.
//
//	sum := Point.Sum          // func(Point) int
//	scale := (*Point).Scale   // func(*Point, int)
//	scale(&p, 2)              // p.Scale(2)
//	n := geo.Vec.Len(v)       // another package's type, qualified
//
// T.M exists for the methods declared with a value receiver and (*T).M for all of
// them, as Go's method sets have it; a method promoted through an embedded field is
// taken as a declared one is, and one with a pointer receiver promoted through an
// embedded POINTER is in T's set too. With no receiver to bind, every receiver is
// admitted: the compiler lifts the expression to a function of its own that calls
// the method on its first argument, and the expression is that function -- called,
// passed on, stored and launched as any function is. What the method keeps of its
// receiver it keeps of that argument, and the lifetime rules ask of it what they
// ask of any argument. The method expression of an INTERFACE type, "Shape.Area", is
// not supported yet.
//
// # Function Literals
//
// A function literal represents an anonymous function.
//
//	FuncLiteral = "func" Signature Block .
//
// (OctoGo Specific): Because OctoGo strictly enforces a zero-allocation memory
// model without a Garbage Collector, function literals cannot act as dynamic
// closures. A literal MAY NOT read a local variable or a parameter of the
// surrounding function -- there is no heap to hold a captured frame, and no frame
// that outlives the call, so the pointer would be the only honest part of a
// closure. Doing so is refused where it is written, and so it is where a package
// variable of the same name exists, which is not what Go's literal would read:
//
//	k := 5
//	f := func(a int) int { return a * k }   // a function literal may not capture k
//
// A package-level name is not a capture: it is there for every function, and a
// literal reads one as any function does. Nor is a CONSTANT or a TYPE the
// surrounding function declares, neither being storage; a literal uses them as
// Go's does:
//
//	const n = 4
//	type pair struct{ a, b int }
//	less := func(x, y pair) bool { return x.a*n < y.a*n }
//
// And a name the literal declares -- a local, a parameter or a result, a loop's
// variable -- is its own, whatever the surrounding function calls its variables.
//
// Each literal is lifted to a function of file scope with a name of the compiler's
// choosing, and the expression becomes that name -- so what a literal costs is a
// function pointer and nothing else. It may be bound to a variable, handed to a
// parameter, returned, stored in a field or an element, and called where it stands:
//
//	println(func() int { return 7 }())
//
// A literal may stand as the callee of "go" or "defer" -- both take a declared
// function, and a lifted literal is one -- and may take arguments there, evaluated
// where the statement stands as any call's are:
//
//	defer func(k int, name string) { ... }(n, "work")
//	go func(c chan int, n int) { ... }(ch, 3)
//
// The arguments are the one way a value reaches the literal, which captures
// nothing of the scope around it. A cog usually wants few: what it shares, it
// shares through a channel.
//
// A literal called where it stands may also be a statement of its own, its result
// thrown away as a call statement's is:
//
//	func(n int) { total += n }(5)
//
// Wherever a literal is called, its arguments are checked against its signature as
// any call's are.
//
// # Operators
//
// Operators combine operands into expressions. OctoGo enforces a strict LL(1)
// evaluation precedence through its grammar productions:
//
//   - Factor: The highest precedence, encompassing identifiers, literals, and
//     parenthesized expressions (int_lit | string_lit | rune_lit | "(" Expression
//     ")").
//   - UnaryExpr: Unary operators (+, -, !, ^, *, &, <-, ~) applied to a Factor.
//   - Term (MulOp): Multiplication, division, remainder, and bitwise operators
//     (*, /, %, <<, >>, &, &^).
//   - SimpleExpr (AddOp): Addition, subtraction, and bitwise operators (+, -,
//     |, ^).
//   - Expression (RelOp): Comparison operators (==, !=, <, <=, >, >=).
//
// Equality is defined on more than the scalars. Two strings compare by content,
// two structs field by field, and two arrays element by element, each through a
// helper the compiler emits for that type; ordering ("<") is defined on the
// numeric types and on strings, which compare lexicographically, but not on
// structs or arrays. An array's element type must itself be comparable, and a
// slice may only be compared with nil, never with another slice. A struct holding
// an array compares like any other, its helper taking the operands by pointer where
// the target's C compiler passes no such struct by value; and a switch compares its
// tag with each case the same way, a struct, an array or an interface as the
// expression form compares it.
//
// The bit-clear operator "a &^ b" is Go's AND NOT: the bits of a that b does not
// have set. Until it was made an operator of its own it still computed the right
// answer, because "&^" lexes as "&" followed by the unary complement "^" and "a &
// ^b" is the same value -- but the two tokens were what the formatter then wrote
// back, rewriting a program's "&^" into "& ^". C has no such operator, so it
// lowers to "a & ~(b)".
//
// (Note: the logical operators && and || sit at the RelOp level in the grammar,
// alongside the comparisons rather than below them. The grammar is therefore
// looser than the language: precedence is imposed by the checker and the emitter,
// which read the flat operand/operator chain as Go groups it, so "x > 0 && x < 10"
// joins two comparisons rather than comparing 0 with x. Both short-circuit, as
// their C counterparts do).
//
//	UnaryOp    = "+" | "-" | "!" | "^" | "*" | "&" | "<-" | "~" .
//	RelOp = "==" | "!=" | "<" | "<=" | ">" | ">=" | "&&" | "||" .
//	AddOp = "+" | "-" | "|" | "^" .
//	MulOp = "*" | "/" | "%" | "<<" | ">>" | "&" | "&^" .
//
// A slice must not outlive the storage it views. Returning one whose backing array
// is a local of the frame is refused, as is storing one in a package-level variable
// or a field of one, which outlives every call: the header would point at the
// frame's storage long after it is gone, and there is no heap to promote that
// storage to. These are the slice counterparts of the same two refusals for a local
// variable's address. A slice over a package-level array or slice, or one reached
// through a parameter -- the caller's -- travels freely. A store THROUGH a pointer
// or a call's result, `p.xs = a[:]` or `get().xs = a[:]`, writes what the pointer
// reaches, whatever the pointer itself is, and is refused unless the pointer is
// known to point at a local of the frame (`p := &n`), whose block then decides as
// below; the same holds for a local's address.
//
// Handing one to another Cog is refused too: a slice backed by a local may not be
// an argument of a go statement, nor be sent on a channel. The first two refusals
// are about a reference that outlives its referent; this one is about a reference
// that leaves the frame's control. A goroutine runs until it returns and the go
// statement says nothing about when that is, and a receiver keeps what it took long
// after the rendezvous that delivered it -- so either may read the backing array
// once the frame that owned it has returned. The same applies to a local's address:
// "go f(&x)" and "ch <- &x" are refused where "f(&x)" and "defer f(&x)" are not,
// because an ordinary call returns before the frame does and a deferred one runs on
// the way out of it.
//
// What that leaves is the shape to write: give the buffer a lifetime at least as long
// as the goroutine's by declaring it at package scope, and hand the Cog a slice of
// it.
//
//	var buf [64]byte
//
//	func start(done chan int) {
//		go fill(buf[:], done)   // buf outlives every frame
//	}
//
// MAIN'S OUTERMOST BLOCK is the one frame that need not: it outlives every cog. Every
// return from main stops the other cogs before main's frame is gone (see Program
// execution), and a panic stops them all, or reboots the chip in a --release build.
// So what a variable declared directly in main's body holds, and what a statement
// there makes -- a slice of a local array, a local's address, a slice from make or a
// slice literal, a composite literal's address -- may go to a goroutine, be sent on a
// channel and be stored in a package variable:
//
//	func main() {
//		var buf [64]byte
//		done := make(chan int)
//		go fill(buf[:], done)   // main's outermost block outlives every cog
//		<-done
//	}
//
// Not from a block inside main, a loop's body or a function literal written in main,
// whose storage is reused or gone while main runs on; not in a program that calls its
// own main, whose other runs return as any function's do; and not where main has a
// goto back, to a label above it, which may run a declaration again over storage a
// goroutine still holds -- a forward goto runs nothing twice.
// (Until 2026-10-09 main's frame was a frame like any other, and the buffer above had
// to be declared at package scope.)
//
// A parameter may cross: whose storage it is, is the caller's business. The
// requirement travels there instead. A function that lets one of its parameters reach
// another Cog -- itself, or by passing it to a function that does -- may only be
// called with storage that outlives the goroutine, and it is the call that is
// refused:
//
//	func spawn(p []int) { go work(p) }   // parameter p reaches another Cog
//
//	func setup() {
//		var local [4]int
//		spawn(local[:])             // refused here, where the storage was chosen
//	}
//
// That holds however many calls separate the two, across package boundaries, and
// through mutual recursion.
//
// The same summary answers a second question: whether a function KEEPS what it is
// given. A store through a pointer parameter -- "h.d = d" in a function taking an
// "h *H" -- or the same store through a method's receiver puts the reference in
// storage the callee did not choose and cannot see the lifetime of. Whether that
// outlives the caller's frame is the CALL's business, so it is the call that is
// judged, and one function is both fine and refused depending on what it is handed:
//
//	func fill(h *H, d []int) { h.d = d }
//
//	func setup() {
//		var a [4]int
//		var local H
//		fill(&local, a[:])   // fine: the struct and the backing die together
//		fill(&g, a[:])       // refused: g outlives the frame a lives in
//	}
//
// The question is asked per parameter, so a function that stores one argument and
// merely measures another constrains only the one it stores. As with the Cog
// crossing, it holds however many calls separate the two.
//
// A call through an INTERFACE is judged the same way, against every implementation
// at once. Which one it reaches is not known until it runs, so the requirements of
// all of them apply: if any implementation of the method keeps what it is given, a
// frame-backed argument is refused at the call, whichever value the interface
// happens to hold. That refuses some programs a reader can see are safe, and it is
// the conservative half of a choice whose other half is a dangling reference. An
// interface whose implementations keep nothing constrains nothing.
//
// A reference must not outlive the BLOCK of the variable it points at, which is a
// finer question than outliving the function and matters for the same reason. Go
// gives a for statement's variable a fresh instance per ITERATION, and a variable
// declared in a loop body has been a fresh one per iteration since Go 1.0; keeping
// a reference to either past the iteration would need one instance per iteration, of
// a count not known until the loop runs. That is an allocation, and this target has
// no heap, so it is refused -- exactly as new and a map are refused:
//
//	for i := 0; i < 3; i++ {
//		ps[i] = &i          // refused: ps outlives the iteration i belongs to
//		x := i * 10
//		ps[i] = &x          // refused for the same reason
//		bump(&i)            // fine: the address does not outlive the call
//	}
//
// The rule is what makes the loop variable mean here what it means in Go rather than
// quietly meaning what it meant before Go 1.22. Where a reference does not outlive
// the iteration, one instance and a fresh one are indistinguishable, so every
// program that compiles has Go's meaning; the programs that would tell them apart
// are the ones that need the heap. It applies to the same doors the function-level
// rule does: a store, a store through a pointer parameter, and a store into a
// method's receiver.
//
// The blocks are Go's. A parameter, a result and the receiver are of the function's
// outermost block, with the body's own declarations, and live as long, so one may
// hold a view or an address of a local declared there -- `var zero [32]byte; if
// len(salt) == 0 { salt = zero[:] }`. A goto back to a label runs the declarations
// after the label again, each a new variable as a loop body's is, so a reference
// to one kept past the next pass by a variable declared before the label is
// refused. One refusal is stricter than the heap requires: a variable of an `if`
// or another block that runs at most once while the reference lives, kept past the
// block, is refused as a loop body's is; declare it in the enclosing block.
//
// A reference wrapped in a struct counts as one. Assigning a local's address or a
// slice of a local array to a field -- or filling the field in a composite literal --
// marks the variable, and a copy of it carries the mark, so returning it, storing it
// in a package variable or handing it to another Cog is refused just as the bare
// reference would be:
//
//	var a [4]int
//	var b buf
//	b.data = a[:]
//	go work(b)                          // refused: b holds a pointer into local a
//
// The rule follows the value, not the way it is written. Parentheses around it
// change nothing, "return (a[:])"; neither does the form that binds it -- a short
// declaration, a "var" with its type written or inferred, a list of either, a
// multiple assignment, a swap, a call's several results, the init statement of an
// "if", a "switch" or a "for", a loop's post statement -- nor the literal it stands
// in, with its element's type written or elided, "[1]Box{{a[:]}}", whole or read
// back out of it, "[1]Box{{a[:]}}[0]".
//
// The mark is on the variable, not on the field, and it is never cleared. That is
// what makes it safe without tracking each field separately -- a struct with one
// field holding a frame reference and one not must stay marked -- and it is the one
// place the rule refuses more than it strictly must: a variable whose only such field
// is later overwritten with package-level storage stays marked. Using the
// package-level storage from the start is the answer, and it is what the program
// wanted anyway.
//
// A call that returns a struct may have a field selected from its result,
// "mk().y", a method called on it, "mk().sum()", and its result indexed,
// "mk()[1]" or "mk().d[1]".
//
// A call's arguments are evaluated left to right, before the call. Where an
// argument can change state -- it calls something, or receives from a channel --
// each argument is evaluated into a temporary in that order, because C leaves the
// order unspecified and the compilers this passes through do not agree on it.
//
// # Function Calls
//
// Given an expression f of function type, f(a1, a2, … an) calls f with
// arguments a1, a2, … an. Arguments must be single-valued expressions
// assignable to the parameter types of the function and are evaluated before
// the function is called.
//
//	CallSuffix = "(" [ ArgumentList ] ")" .
//	ArgumentList = Expression { "," Expression } [ "..." ] [ "," ] .
//
// The trailing "..." spreads a slice into a variadic parameter, "sum(xs...)",
// instead of packing the arguments written. It is legal only in a call to a
// variadic function, and the slice's element type is the parameter's.
//
// As a special case, if the argument list is a single call returning several
// values, those values are the arguments -- "sum(divmod(17, 5))" -- counted
// against the parameters and checked as written arguments are, the surplus packed
// into a variadic callee's slice as Go packs it. A deferred call and a goroutine
// may be handed one too, "defer report(divmod(17, 5))": the inner call runs where
// the statement stands, as any argument is evaluated there. Beside other arguments
// such a call is a value in a single-value context, and refused. The builtins
// print and println take one too, "println(divmod(17, 5))", each result printed as
// an argument; printf does not, its format being the call's first result.
//
// # Built-in functions
//
// A few functions are predeclared: they are called like ordinary functions but
// belong to no package and need no import. Constrained to fit a zero-allocation,
// no-GC target, the set OctoGo implements today is:
//
//	len(s)              length of a string, array or slice
//	cap(s)              capacity of a slice (the length of its backing array)
//	make([]T, n[, m])   a length-n, capacity-m slice over a fresh backing array
//	append(s, x…)       append one or more elements to a slice
//	copy(dst, src)      copy elements between two slices, returning the count
//	clear(s)            set every element of a slice to its zero value
//	min(x, y, …)        the smallest of its ordered arguments
//	max(x, y, …)        the largest of its ordered arguments (ordered: an
//	                    integer, a float or a string)
//	panic(v)            abort, writing v as Go's runtime writes a panic's value
//	print(args…)        write the arguments to the serial console
//	println(args…)      like print, but space-separated and newline-terminated
//	printf(f, args…)    write the arguments under the control of a format
//
// The names are predeclared in the universe block, so a local or package-level
// declaration of the same name shadows the built-in — min, max and clear are the
// likely collisions.
//
// make and append are where the fixed-memory model shows through. make performs
// no heap allocation: it reserves a backing array whose size is fixed at compile
// time, so n and m must be constants, and it is admitted only as the initializer
// of a slice variable, "var s []T = make([]T, n, m)"; the two-argument form
// "make([]T, n)" sets the capacity equal to the length. The type may be written as
// a DEFINED slice type rather than as the "[]T" shape — "var d List = make(List, n,
// m)" over "type List []int", following a chain of definitions — and the variable
// then has that type, methods and all. append takes one or more
// elements, appending each in turn — or a whole slice with Go's spread,
// "append(s, xs...)", a string spreading onto a []byte — and cannot grow a slice
// past its capacity, so it has two forms: the one-result form "s = append(s, x)"
// traps at run time if an element does not fit, while the two-result form
// "s, ok = append(s, x)" never traps and reports through ok whether the element was
// appended. copy copies
// min(len(dst), len(src)) elements between two slices of the same element type —
// which may overlap — and yields that count. clear zeroes a slice's elements in
// place. panic writes "panic: " and its argument to the serial console and stops
// every cog, ending the program (see Program execution); with --release it reboots
// the board instead. The argument is written as
// Go's runtime writes one: a string as it is; an error's Error() or a Stringer's
// String(), asked of the dynamic type of an interface; a number or a bool as print
// writes it, inside its type's name for a defined type, "main.Code(8)", a string's
// quoted, `main.Name("x")`; a pointer, a channel or a function as its type and
// address, "(*main.P) 0x1f8"; and an interface holding nothing as "runtime error:
// panic called with nil argument". A struct, an array and a slice, of which Go
// writes only the address of a copy, are refused.
//
// print, println and printf are the only I/O built-ins; they write to the board's
// serial output. print and println each take any number of arguments, either
// scalar values or a whole slice or array of a scalar element type. println
// separates its arguments with a space and ends with a newline; print writes them
// adjacently with no terminator. A value that does not print as itself — a struct
// — is refused, as Go refuses it; a pointer, a func value and an interface print
// as an address, the interface as its two words, as in Go.
//
// A print writes its output as it goes, a piece at a time, and another cog's
// output may land between any two of its characters: two cogs printing at once
// mix their lines, where Go keeps each print's output together. A program whose
// cogs print does it from one cog, or orders the prints by a channel or a lock.
//
// printf writes its arguments under the control of a format, which must be a
// CONSTANT string: there is no heap to build one in, and a format known here is
// what lets every verb be checked against its argument at compile time rather than
// going wrong on the board. It is the built-in fmt.Printf would be if there were a
// fmt package, and it formats as fmt does:
//
//	%d %x %X    an integer, in decimal or hexadecimal
//	%o %b       an integer, in octal or binary
//	%s          a string, or the bytes of a []byte
//	%x %X       the bytes of a string or a []byte, as hex digits -- the dump a
//	            protocol log wants, two digits a byte and nothing between them,
//	            or a space under the ' ' flag: `% x` is "de ad be ef"
//	%q          a string or a []byte double-quoted with Go's escapes, or an
//	            integer as the character in single quotes. A byte that is not
//	            part of a valid UTF-8 sequence is written \xNN, as Go writes it;
//	            a valid sequence is written as it stands where strconv.IsPrint
//	            says its rune prints, and \uXXXX or \UXXXXXXXX where it does
//	            not -- a C1 control, a no-break space, an unassigned rune -- by
//	            the Unicode tables of the Go that built ogo, which a program
//	            quoting carries (1750 bytes)
//	%U          a rune as U+04X
//	%t          a bool, as the word true or false
//	%f          a float, fixed-point
//	%e %E       a float, in exponent form
//	%g %G       a float, in the shortest form that reads back to the same
//	            float32 -- 0.33333334, 1.5, 100, 1e+06 -- or, with a
//	            precision, in that many significant digits; the form println
//	            and %v print a float in
//	%c          the character an integer names, encoded as UTF-8
//	%v          the value in its default form — what println would print, down to
//	            "[1 2 3]" for a slice; a struct field by field, "{1 x}", and under
//	            %+v with its fields' names, "{a:1 b:x}"; a pointer to a struct or
//	            an array as "&{1 x}" or "&[1 2]", or "<nil>". Not a pointer to
//	            anything else, a func value or an interface: fmt renders those
//	            differently from the built-in println, and this does not render
//	            them yet. Except, as in fmt, a value whose type has an Error()
//	            string or a String() string method, which prints what that
//	            returns, Error() first; %s, %x, %X and %q do the same,
//	            formatting that text as they format a string -- `%x` of a
//	            Celsius whose String() is "warm" is 7761726d -- and a slice or
//	            an array of such values prints each element so, "[warm cold]",
//	            where println prints the values themselves
//	%T          the value's type, spelled as Go spells it: "main.Celsius" for a
//	            type this package declares, "lib.Temp" for an imported one
//	%%          a literal percent
//
// Every verb applies to a slice or an array ELEMENT by element, as in fmt, the
// flags, width and precision to each: `%d` of []int{1, 2} is "[1 2]", `%#x` of
// [2]int{10, 255} is "[0xa 0xff]", `%5.1f` pads every float. The byte forms are the
// exception fmt makes: %s, %x, %X and %q of a []byte or a byte array print its bytes
// as one text, "hi", "6869", "\"hi\"" -- and %d of one is its numbers, "[104 105]".
// A multi-dimensional array is printed so row by row, "[[1 2] [3 4]]", and one of
// bytes as a text a row, `%x` of [2][2]byte{{1, 2}, {3, 4}} being "[0102 0304]".
//
// Every verb applies to a struct FIELD by field too, through the structs, arrays
// and slices it holds, the flags, width and precision to each: `%x` of P{5, -12} is
// "{5 -c}", `%+d` "{+5 -12}", `%5d` "{    5   -12}"; '+' is a sign here, naming
// the fields under %v alone. A byte slice or a row of bytes among the fields prints
// as one text under %s, %x, %X and %q, as above. A field the verb does not suit --
// a string under %d -- is refused where the call is written, where fmt writes its
// complaint, `{1 %!d(string=a)}`, as a verb not suiting its argument is refused at
// the top; and a pointer to a struct or an array is printed under %v only.
//
// The hex dump takes fmt's flags, width and precision, as fmt lays them out: ' '
// puts a space between the bytes, '#' writes 0x ahead of them -- ahead of each
// under ' ', `%# x` being "0xde 0xad" -- a precision is the number of BYTES
// written, and the width pads the whole dump. %s of a []byte pads and cuts as a
// string does. %q takes fmt's too: a precision cuts the string to that many runes
// before it is quoted, '+' writes every rune past ASCII as \u or \U, '#' backquotes
// a string strconv.CanBackquote would, and the width pads the quoted text; a rune
// takes '+' and the width. %U takes a width and a precision, the least number of
// hex digits, and pads with spaces as fmt does whatever '0' says.
//
// A verb may carry fmt's flags, width and precision — "%6.2f", "%-8s", "%+05d",
// "%.3s" — which mean what they mean in fmt. For a string that is a count of RUNES,
// not of bytes: "%.1s" of "héllo" is "h" and never half of a character, and a byte
// that begins no valid UTF-8 sequence is one rune, as Go counts it. The "%*d"
// forms, which take the width from an argument of their own, are not accepted: the
// verb count is what pairs each verb with an argument to check it against.
//
// The flags are fmt's, and fmt's rules for them are not C's, so a field is laid out
// by the compiler rather than by the backend's printf. "+" and " " put a sign in
// front of EVERY integer verb and of an unsigned value, "%+x" of 255 being "+ff".
// "0" pads every field fmt pads on the left, a string's, a bool's and a
// character's included -- "%05s" of "ab" is "000ab" -- except beside "-", and on
// an integer carrying a precision, whose field is padded with spaces: "%06.3d" of 7
// is "   007". A zero under a precision of zero is no digits at all, "%5.0d" of 0
// being five spaces. A precision on %t is ignored, as fmt ignores it.
//
// "#" writes fmt's prefix on the integer verbs, "0x", "0X", "0b" and the leading
// zero of an octal number, after any zeros "0" pads with, as fmt places it:
// "%#08x" of 255 is "0x000000ff"; and on the hex dump and %q, as above. On the
// float verbs it keeps the decimal point, "%#.0f" of 2 being "2.", and %g's
// trailing zeros, "%#g" of 1.5 being "1.50000". On %U it writes the character
// after the number where strconv.IsPrint says it prints, "%#U" of 'é' being
// "U+00E9 'é'", as %q decides it. Under %s, %c and %t it means nothing, as in fmt.
// It is refused on the other verbs, whose alternate forms are not written yet --
// %#v, Go's syntax for a value, among them: the backend's printf ignores the
// flag, and a program that compiles here is meant to mean what it means in Go
// rather than approximately that.
//
// %v takes a flag, a width and a precision as fmt does, laid out as the type's
// default verb -- %d, %g, %s or %t, element by element for a slice or an array --
// so `%-8v` of "ab" is "ab      "; and '+' is no sign under it, fmt reading it as
// the struct-field form. A slice of values with a String() method takes none yet,
// and says so where it is written.
//
// Inside a struct, a slice or an array, %v follows fmt's rules for a value it
// reaches rather than one it was given. A field's Error() or String() is called
// only when the field is EXPORTED -- fmt reads the rest through reflection, which
// hands out no method of an unexported field -- so a `Temp Celsius` field prints
// "warm" where a `temp Celsius` one prints 21. A pointer, a func value and a
// channel print as an address, or "<nil>"; an unexported interface as its value's
// address; and a struct holding an exported interface whose type declares neither
// Error() nor String() is refused, fmt asking the value behind it for either at run
// time.
//
// A nil pointer whose type has Error() or String() on a VALUE receiver prints
// "<nil>", which is what fmt prints for the panic calling the method would raise; a
// method on a pointer receiver is called with the nil, as Go calls it.
//
// A verb that does not suit its argument, an unknown verb, and a count of verbs
// that does not match the count of arguments are each refused where the call is
// written.
//
// Each verb renders as fmt does rather than as C does, where the two differ: %x of
// a negative integer is a sign and a magnitude, "-ff", not the two's complement C
// would print; %c writes the UTF-8 encoding of the character an integer names, not
// one byte of it; a float, under every verb and under println, is laid out from
// its exact decimal expansion with fmt's rounding -- half to even on an exact tie
// -- rather than by the backend's printf, whose digits are wrong past the seventh.
//
// %T is answered at compile time for everything but an interface, whose dynamic
// type is read from the value at run time and costs one pointer. A type prints as
// Go spells it, "main.Celsius" for one the main package declares and "lib.Temp"
// for one it imports. An interface holding nothing prints "<nil>".
//
// Five Go built-ins are recognized and refused, wherever they are written and
// whether the call stands as a statement or as a value: complex, delete, imag,
// real and recover each report "the X builtin is not supported yet". complex, real
// and imag come with complex numbers (see Complex types (planned)); delete wants a
// map, which this target does not have; and recover is planned for after v1 (see
// Relationship to Go), a panic here running no deferred call yet.
//
// new is the exception, and so is every make form other than the slice one above:
// those are rejected as "dynamic allocation not supported", a heap having no place
// on the target, which says more about them than "not supported yet" would.
//
// # Statements
//
// Statements control execution.
//
//	Statement = VarDecl
//		| ConstDecl
//		| TypeDecl
//		| IfStmt
//		| "for" [ ForHeader ] Block
//		| "break" [ identifier ]
//		| "continue" [ identifier ]
//		| "fallthrough"
//		| "goto" identifier
//		| "return" [ ExpressionList ]
//		| "go" ( AssignHead | FuncLiteral ) { Selector | Index | CallSuffix }
//		| SwitchStmt
//		| SelectStmt
//		| "<-" Expression
//		| AssignHead Postfix
//		| "defer" ( AssignHead | FuncLiteral ) { Selector | Index | CallSuffix }
//		| FuncLiteral { Selector | Index | CallSuffix }
//		| Block
//		| EmptyStatement .
//
// # For Statements
//
// A "for" statement specifies repeated execution. Three forms are provided: a
// conditionless loop, a loop repeating while a condition holds, and one with an
// init statement, a condition and a post statement.
//
//	for { ... }                    // until a break or return
//	for i < n { ... }              // while the condition holds
//	for i := 0; i < n; i++ { ... } // init, condition, post
//
// The post statement is an assignment, a compound assignment ("i += 2"), or an
// increment or decrement; it runs after each execution of the body.
//
// The init and the post may be any simple statement but a declaration in the
// post: beside the forms above, an expression standing alone -- a call, "for
// open(); more(); next()", or a receive -- and a send, "for ch <- 0; n < 3; ch <-
// n". A call's results are discarded, as a statement's are, and a value nothing
// reads is refused as one is: "for x + 1; ...".
//
// A variable introduced by the init statement is scoped to the whole "for" --
// its condition, its post statement and its body -- and not to the block
// containing it.
//
// A fourth form ranges over an integer, a slice or an array:
//
//	for i := range n { ... }       // i = 0, 1, ... n-1  (n an integer)
//	for i := range xs { ... }      // i indexes the slice or array
//	for i, v := range xs { ... }   // i is the index, v a copy of each element
//	for i, v = range xs { ... }    // the same, into variables that already exist
//	for range n { ... }            // repeat n times, no variable
//
// Ranging an integer yields only the index; the two-variable form is available
// for a slice, an array or a string, where the second variable is a copy of the
// element -- for a string, the rune (see the range clause below). Ranging a
// channel yields each value received, one variable, until the channel is closed.
//
// A clause written with "=" rather than ":=" assigns variables that already
// exist instead of declaring new ones. They are written at the top of each
// iteration, so after the loop they hold the last index and element, and a
// "break" leaves them at the iteration it broke on. Each such target must be a name
// or a struct FIELD; an element target is not supported, indexing rendering a
// bounds-checked read rather than a place to write.
//
// (OctoGo Specific): To stay LL(1), a header is parsed as an expression first
// and what follows it decides how to read it: a "{" makes it the condition, and
// a ";" or an assignment operator makes it the init statement of the three-clause
// form. This is the same left-factoring SwitchGuard uses, and it is why the
// grammar spells the header out rather than naming the three parts directly.
//
// # Break and Continue Statements
//
// A "break" statement terminates execution of the innermost enclosing "for",
// "switch" or "select" statement. A "continue" statement begins the next
// iteration of the innermost enclosing "for" statement -- only a loop, so a
// switch or a select is not something it can name. Both appear in the Statement
// production above.
//
// Either statement may name an enclosing labeled statement, and then acts on that
// one instead of the innermost: "break Label" leaves the labeled "for", "switch" or
// "select", and "continue Label" begins the next iteration of the labeled "for". A
// label is an identifier prefixing a statement, "Label:", as in Go -- syntactically
// it is a ":" continuation of the leading identifier, so the grammar stays LL(1).
// The labeled statement a "break" names must be an enclosing "for", "switch" or
// "select", and the one a "continue" names must be an enclosing "for"; a label that
// names neither, or one that is not in scope, is rejected.
//
// # Defer Statements
//
// A "defer" statement invokes a function whose execution is deferred to the
// moment the surrounding function returns, either because it executed a return
// statement or reached the end of its function body.
//
//	"defer" AssignHead { Selector | Index | CallSuffix }
//
// Deferred functions are executed in LIFO (last-in, first-out) order
// immediately before the surrounding function returns.
//
// A return evaluates its expressions and assigns them to the results first, and the
// deferred calls run after that -- so a deferred call cannot change what a return
// expression computed, and it can still change a NAMED result, which is what the
// caller then receives.
//
// (OctoGo Specific): To maintain deterministic memory usage and comply with
// the language's zero-allocation model, defer statements are resolved
// statically at compile time and transpiled into direct C "goto" cleanup
// blocks.
//
// Strict Restriction: "defer" statements are forbidden inside "for" loops or
// any dynamically unbounded control flow blocks, the loop a goto makes back to
// a label before the defer among them. In a zero-allocation
// environment, accumulating an unknown number of deferred calls would require
// dynamic heap allocation or an infinitely growing Hub RAM stack. Bounding
// "defer" to the static block scope guarantees safe, predictable execution on
// the Propeller 2 hardware.
//
// # Empty Statements
//
// The empty statement does nothing.
//
//	EmptyStatement = .
//
// # Assignment Statements
//
// An assignment replaces the current value stored in a variable with a new
// value specified by an expression. Due to LL(1) constraints, assignments in
// OctoGo are parsed via the AssignHead Postfix production, which natively
// handles both single assignments (=) and short variable declarations (:=).
//
//	AssignHead = { "*" } ( identifier | "(" Expression ")" ) .
//	Postfix    = { Selector | Index | CallSuffix } [ PostfixOp ] .
//	PostfixOp  = "<-" Expression
//		| "++"
//		| "--"
//		| AssignOp Expression
//		| { "," LhsItem } ( "=" | ":=" ) ExpressionList
//		| ":" Statement .
//	AssignOp   = "+=" | "-=" | "*=" | "/=" | "%="
//		| "&=" | "|=" | "^=" | "&^="
//		| "<<=" | ">>=" .
//	LhsItem    = AssignHead { Selector | Index | CallSuffix } .
//	ForHeader  = ";" [ HeaderExpression ] ";" [ ForPost ]
//		| "range" HeaderExpression
//		| HeaderExpression [ ForRest ] .
//	ForRest    = ";" [ HeaderExpression ] ";" [ ForPost ]
//		| ( "++" | "--" | AssignOp HeaderExpression | "<-" HeaderExpression )
//			";" [ HeaderExpression ] ";" [ ForPost ]
//		| ( "=" | ":=" ) ForAssignRest
//		| "," HeaderExpression { "," HeaderExpression } ( "=" | ":=" ) ( "range" HeaderExpression
//			| HeaderExpression { "," HeaderExpression } ";" [ HeaderExpression ] ";" [ ForPost ] ) .
//	ForAssignRest = "range" HeaderExpression
//		| HeaderExpression ";" [ HeaderExpression ] ";" [ ForPost ] .
//	ForPost    = HeaderExpression { "," HeaderExpression }
//		[ ( "=" | ":=" ) HeaderExpression { "," HeaderExpression } | "++" | "--"
//		| AssignOp HeaderExpression | "<-" HeaderExpression ] .
//
// The "++" and "--" forms are the increment and decrement statements "x++" and
// "x--"; they take no operand of their own (the target is the AssignHead) and,
// unlike Go's, are statements only -- never expressions.
//
// An assignment may have several targets and several values: "a, b = c, d"
// assigns each value to the corresponding target. It proceeds in Go's two phases:
// first the index operands and the pointer indirections of the targets and the
// values are all evaluated, in the usual order; then the assignments are made,
// left to right. So "a, b = b, a" swaps, and "i, xs[i] = 2, 6" stores 6 at the
// index i held before the statement, as "p, p.x = &q, 5" writes the field of what
// p pointed at before it. As a special case, the right-hand side may be a single
// call returning as many values as there are targets, which distributes its
// results: "a, b = f()".
//
// A target may be anything a single assignment can write to -- a variable, a
// struct field, an element, a dereferenced pointer -- so "xs[i], xs[j] = xs[j],
// xs[i]" swaps two elements. A ":=" is the exception: it declares names, so every
// target of one must be a name.
//
// The AssignOp forms are the compound assignments. "x op= y" is equivalent to
// "x = x op y", except that the target is evaluated only once -- which is
// observable when the target contains an index expression, as in "a[i()] += 1".
// The operators mirror the binary ones and carry their operand rules: the
// arithmetic forms ("+=", "-=", "*=", "/=", "%=") require numeric operands of
// the same type, "+=" additionally concatenating strings; the bitwise forms
// ("&=", "|=", "^=", "&^=") require integers of the same type; and the shifts
// ("<<=", ">>=") take an unsigned or untyped-constant shift count that need not
// match the target's type. "&^=" is the AND NOT form, clearing in the target
// every bit set in the operand.
//
// Unlike "=", a compound assignment takes exactly one target: "a, b += 1" is
// not a valid statement.
//
// # If Statements
//
// "If" statements specify the conditional execution of two branches according
// to the value of a boolean expression. If the expression evaluates to true,
// the "if" branch is executed, otherwise, if present, the "else" branch is
// executed. An "else" may be followed by another "if" statement, forming an
// "else if" chain, or by a block.
//
//	IfStmt = "if" ( ";" HeaderExpression | HeaderExpression [ IfInit ] )
//		Block [ "else" ( IfStmt | Block ) ] .
//	IfInit = [ { "," LhsItem } ( ":=" | "=" ) HeaderExpression { "," HeaderExpression }
//		| "++" | "--" | AssignOp HeaderExpression | "<-" HeaderExpression ]
//		";" HeaderExpression .
//
// An "if" may carry an init statement, "if v := f(); v > 0". The name it declares
// is scoped to the whole statement -- the condition, the "then" block and every
// branch of an "else if" chain -- and not beyond it, so it may shadow a name from
// outside without disturbing it. It may declare several names, from the results of
// one call, "if v, ok := f(); ok", or from a value each, "if a, b := x, y; a < b":
// every value is read before any name is declared, as the statement "a, b := x, y"
// reads them. The init may instead be an assignment, "if err = f(); err != nil",
// which declares nothing and stores into targets of any shape a statement's
// assignment takes -- "if h.n, ok = f(); ok" -- by the same rules; or a step of a
// variable, an increment, a decrement or an operator assignment, "if n++; n >
// limit", "if x *= 2; x > 9", which declares nothing either; or an expression
// standing alone -- a call, "if flush(); ok", or a receive, "if <-ready; ok" -- or
// a send, "if ch <- v; ok", each the statement it would be on a line of its own: a
// call's results are discarded, and a value nothing reads, "if x + 1; ok", is
// refused. The init may be left out with its ";" standing, "if ; ok", as Go
// allows. An "else if" may carry an init of its own, which runs only when the
// tests before it have failed and whose names reach the rest of the chain.
//
// The grammar reaches the form by left-factoring, as the "for" header does: what
// follows "if" is parsed as an expression, and the next token decides what it was
// -- "{" makes it the condition, ":=" makes it the target of an init statement,
// and ";" makes it a statement of its own.
//
// # For Statements
//
// A "for" statement specifies repeated execution of a block. Iteration is
// controlled by a single boolean condition, by an init/condition/post clause
// triple, or by a range clause.
//
// If the condition is absent, it is equivalent to the boolean value true.
//
// A variable introduced by the init clause ("for i := 0; i < n; i++") is scoped
// to the loop, so two loops may each declare their own.
//
// A range clause iterates over an integer, an array or a slice, and over a
// string by rune: "for range n", "for i := range x", and "for i, v := range x",
// where for a string i is each rune's start byte index and v the rune itself.
// The operand is evaluated once, and for an ARRAY that value is a copy, as in Go:
// the elements the loop hands out are the ones the array held when the loop
// began, whatever the body writes into it. A pointer to an array is evaluated once
// and the array it points at is read live, and so is a slice, with its length
// taken once. (OctoGo Specific): the copy is made only where the body can write
// the array -- a store into it, a store through a pointer or a slice, or a call
// that may -- so a loop that only reads costs no copy. Ranging over a channel
// receives until the channel is closed (see Channel types); ranging over a map is
// not provided, a map needing a heap.
//
// # Switch Statements
//
// "Switch" statements provide multi-way execution. An expression is compared
// to the "cases" inside the "switch" to determine which branch to execute.
//
//	SwitchStmt = "switch" [ SwitchGuard ] "{" { CaseClause } "}" .
//	SwitchGuard = HeaderExpression [ { "," LhsItem } ( ":=" | "=" ) HeaderExpression { "," HeaderExpression }
//		| "++" | "--" | AssignOp HeaderExpression | "<-" HeaderExpression ] [ SwitchTag ]
//		| SwitchTag .
//	SwitchTag  = ";" [ HeaderExpression [ ":=" HeaderExpression ] ] .
//	CaseClause = CaseHead ":" { Statement ";" } [ Statement ] .
//	CaseHead   = "case" ExpressionList | "default" .
//
// In an expression switch, the switch expression is evaluated and the case
// expressions are evaluated left-to-right and top-to-bottom. The first one
// that equals the switch expression triggers execution of the statements of
// the associated case.
//
// A switch may carry an init statement, "switch v := f(); v", as an "if" may --
// a step among them, "switch n++; n".
// Either may declare SEVERAL names from one call, "if v, ok := m.get(k); ok" and
// "switch q, r := split(n); q", which is how a two-result call is usually asked,
// or from a value each, "switch a, b := x, y; a + b". That last takes the ";":
// OctoGo's own guard form, "switch v := e", switches on the one name it declares,
// and with two there is no one name to switch on.
// The name it declares is scoped to the whole statement -- the expression
// switched on, every case expression and every clause body -- and not beyond it,
// so it may shadow a name from outside without disturbing it. The expression may
// be left out, "switch v := f(); { case v > 3: }", which switches on true with v
// in scope. The init may be an assignment instead, "switch err = f(); { ... }",
// as an "if"'s may; being no value, it needs the ";" -- as does a step. And it may
// be an expression standing alone or a send, "switch flush(); n" and "switch ch <-
// v; n", as an "if"'s may, or be left out with its ";" standing, "switch ; n".
//
// (OctoGo Specific): the ":=" guard without an init statement, "switch v := f()",
// declares v and switches on it. Go rejects that text, so the portable spelling
// of the same thing is "switch v := f(); v".
//
// A TYPE switch takes no expression after its guard: "switch x := v.(type); x {"
// is refused, as Go refuses it -- there is no expression for a type switch to also
// switch on. It takes an init statement ahead of the guard, of any of the forms
// above, as Go has it: "switch s := pick(); v := s.(type)". The guard's name is
// each clause's, so it may shadow a name the init declares, and "switch v :=
// v.(type)" reads the operand v and binds a new v.
//
// As in Go, a case body does not fall through to the next, and "break" leaves the
// switch rather than any enclosing loop.
//
// A "fallthrough" statement transfers control to the first statement of the next
// case clause. It is legal only as the last statement of a clause that is not the
// switch's last: anywhere else -- before another statement, inside a nested block,
// loop or if, in a select's communication clause, or outside a switch entirely --
// is "fallthrough statement out of place", and one in the final clause, which has
// nothing to fall into, is "cannot fallthrough final case in switch". The clause
// it continues into is the one written next, which for a default clause need not
// be the one tested next. A clause ending in a fallthrough counts as terminating
// for the switch's own termination, since control continues into the next clause
// rather than out of the bottom of the switch.
//
// A type switch, "switch v := s.(type)", switches on an interface value's dynamic
// type rather than on a value. Its rule is the type assertion's, asked once per
// clause; see Interface types.
//
// # Select Statements & Smart Pin Hardware Polling
//
// A "select" statement chooses which of a set of possible send or receive
// operations will proceed.
//
//	SelectStmt  = "select" "{" { CommClause } "}" .
//	CommClause  = CommHead ":" { Statement ";" } [ Statement ] .
//	CommHead    = "case" CommOp | "default" .
//	CommOp      = "<-" Expression
//		| AssignHead PostfixComm .
//	PostfixComm = { Selector | Index | CallSuffix } ( [ "," LhsItem ] ( "=" | ":=" ) "<-" Expression | "<-" Expression ) .
//
// (OctoGo Specific): A select polls its clauses, retrying the non-blocking form of
// each communication. A select of two clauses or more starts each round's tests
// after the clause it chose last, so a clause that is always ready cannot starve
// the others: Go chooses among the ready ones at random, and polled in source order
// the first was chosen every round it was ready -- on a P2-EDGE, 1000 of 1000 values
// came from the first of two busy channels. Priority by order is not a select's to
// give; a program wanting it tests the channels it prefers first, each select with
// a default. A default clause makes the select non-blocking: the clauses are tried
// once and the default runs if none was ready. Without a default the poll repeats, yielding via _waitx between rounds
// to prevent Hub RAM bus starvation. Because OctoGo reaches Propeller 2 Smart
// Pins through the standard library, the same loop can multiplex channels and
// Smart Pin state checks: the select's DEFAULT arm polls the pin, so a command
// is taken whenever one is ready and the pin is serviced the rest of the time,
// neither starving the other.
//
//	for running {
//		select {
//		case v := <-cmds:
//			handle(v)
//		default:
//			if p2.PinIn(pin) != 0 {
//				p2.AckPin(pin)
//				sample()
//			}
//		}
//	}
//
// This is THE supported form (verified on hardware against a self-clocking ADC
// pin; see the pinselect example). A pin CLAUSE of the select's own -- a case that
// waits on the pin as a case waits on a channel -- was considered and DECLINED
// (2026-09-04): the idiom above is the same semantics with no new syntax, and the
// decision is revisited only if real programs show it wearing badly.
//
// A send clause offers its value to the channel and waits for a receiver to take
// it, so its body runs because the value was delivered and not merely deposited.
// With one send clause and no default the offer stands between rounds and is taken
// back whenever another clause is ready to proceed, since proceeding there would
// otherwise communicate twice. A send clause beside a DEFAULT, and every send
// clause of a select that has several, is GATED instead: a parked receiver
// announces itself on the channel's cell, the send offers only when a taker
// exists, and so the default is answerable and no two offers ever stand at once.
// Two selects pair the same way -- a select's receive clauses announce themselves
// for the life of the statement.
//
// A CLOSED channel is always ready: a receive clause on one proceeds at once with
// the element's zero value, so it wins over a default rather than leaving it to run.
// A receive clause may take the comma-ok form, "case v, ok := <-ch:" or "case v, ok
// = <-ch:", whose second value is false for that zero and true for a value sent, as
// the statement form's is -- which is how a select tells a closed producer from a
// sent zero. The "=" form's targets may be anything an assignment writes to,
// "case r.val, r.ok = <-ch:"; the ":=" form's must be names, as a short
// declaration's are. A send clause on one is READY too, as in Go, and chosen it
// panics, as a plain send does -- so a clause ready before it in the round is
// taken instead, where Go chooses among them (beside a ready receive, 504 of 1000
// Go runs panicked). Until 2026-10-09 the select panicked on entering, whatever
// else was ready.
//
// What makes several send clauses, and a send clause beside a default, possible is
// that gating: offering two values at once would let a receiver taking each send
// twice, and offering them by turns would let a receiver polling one miss it while
// the other is up -- so no offer stands until a receiver has announced itself, and
// a default asks whether one has. (Until 2026-09-04 both were refused for those
// reasons, and this section said so after they worked.)
//
// # Go Statements (Concurrency)
//
// A "go" statement starts the execution of a function call as an independent
// concurrent thread of control, or goroutine, within the same address space.
//
// (OctoGo Specific): The go statement transpiles to a block that claims a
// pooled slot holding a fixed-size stack and the call's arguments, then invokes
// _cogstart_C. There is a strict 1:1 hardware mapping to the Propeller 2's
// physical Cogs. Exceeding the 8-cog limit is a runtime panic.
//
// A goroutine's slot comes free in its epilogue, after its body ends, so a "go"
// that finds every slot busy waits for one before it panics: a caller can learn a
// goroutine's body is over -- by receiving the value it sent last -- before the
// epilogue has run. A slot held by a goroutine that really is running stays held,
// so the wait ends in the same panic, only later.
//
// # Return Statements
//
// A "return" statement in a function F terminates the execution of F, and
// optionally provides one or more result values.
//
// The number of result operands must equal the number of the function's
// results, each assignable to its result type. A "return" with no operands is
// allowed in two cases: a function with no results, and a function whose results
// are all named -- there the bare "return" (a "naked" return) supplies the
// current values of the named results, which are ordinary variables the body may
// have assigned. A named result is zero-initialized, so a naked return before
// any assignment yields the zero value.
//
// # Concurrency
//
// OctoGo provides explicit support for concurrent programming through
// goroutines and channels. Unlike standard Go, which relies on a complex
// software scheduler to multiplex thousands of goroutines over fewer OS
// threads, OctoGo maps concurrency primitives directly to the Parallax
// Propeller 2 (P2) hardware.
//
// # Goroutines (Hardware Cogs)
//
// A "go" statement starts the execution of a function call as an independent
// concurrent thread of control, or goroutine, within the same address space.
//
// (OctoGo Specific): Every goroutine in OctoGo maps strictly 1:1 to a physical
// P2 Cog. There is no software-level thread scheduler or VM.
//
//   - Execution: A go statement claims a slot from a statically allocated pool,
//     marshals the call's arguments into it, and invokes _cogstart_C. The slot
//     holds the goroutine's stack as well as its arguments, because the launched
//     Cog reads both after the go statement has returned, so neither can live in
//     the launching function's frame. The pool holds one slot per available Cog,
//     which makes running out of slots and running out of Cogs one condition --
//     or, where every go statement of the program runs at most once, a slot for
//     each of them and no more: one in no loop and no function literal, in main,
//     an init or a function the program calls once from such a place, its slot
//     its own.
//   - Stack: a slot's stack is what the goroutines that may run on it need, read
//     by the build off the compiled program's frames and calls: a go statement's
//     own slot what its goroutine needs, and each of the pool's seven what the
//     deepest goroutine does. A program whose goroutine needs more than a slot's
//     largest, 8192 longs, is refused by the build; "ogo build --gostack N" sets
//     every slot's size outright. A
//     goroutine recursing through its own calls -- direct calls, calls through
//     an interface, or calls of a function value, each reaching what the value's
//     type may hold -- has no depth the build can read, and a program starting
//     one is refused unless --gostack gives the size. A recursion the build sees
//     is checked as it runs: the entry of each function on it compares the stack
//     with the end of the cog's, and the recursion panics "goroutine stack
//     overflow" before it writes past it, what the panic needs -- about 600
//     bytes -- kept free, and the deepest the function may go before the next
//     check, a call through an interface or a function value reaching the
//     deepest function it may. A slot --gostack sizes that is smaller than what
//     its goroutine needs until a check takes over, the first a run reaches to
//     pass, is refused, and where the
//     listing cannot say that, one smaller than the goroutine's deepest chain of
//     calls, each call through an interface or a function value reaching the
//     shallowest function it may. Any other goroutine that overruns its slot and
//     then ends panics "goroutine stack overflow" too; one still running has
//     written past it by then, which is why the build refuses rather than
//     guesses.
//     The main function's stack is the rest of Hub RAM, a recursion there checked
//     against its end, and a program whose main stack does not fit there beside
//     its code and data -- its deepest, or what it needs up to a recursion's
//     checks -- is refused by the build.
//   - Hardware Limit: The P2 hardware is strictly limited to 8 physical Cogs.
//     The main function consumes the first Cog. Attempting to spawn more
//     concurrent goroutines than there are available Cogs is a runtime panic.
//     A go statement inside a loop is therefore legal, unlike a defer inside
//     one: the hardware bounds it, and exhaustion is reported rather than
//     silently exceeding anything.
//   - Drivers' Cogs: a cog a Spin2 object starts for its driver (see
//     "Functions implemented in Spin2") is one of the same eight, taken from the
//     hardware as a goroutine's is. The pool keeps a slot for each cog but main's,
//     and a go statement that finds a slot free and no cog panics "out of cogs"
//     as one that finds no slot does; a driver starting after the goroutines have
//     taken every cog fails as its own start method reports. The compiler does
//     not read a driver's code and does not count its cogs, so a program reserves
//     them by starting its drivers first, before its goroutines. The hardware
//     locks are shared the same way: a channel's lock and a driver's come from
//     one pool of sixteen.
//   - Termination: When the invoked function terminates, its associated Cog is
//     freed and returned to the hardware pool. If the function has any return
//     values, they are discarded when the function completes.
//   - Deadlock: with no scheduler behind the cogs, nothing sees that every one
//     of them waits; a program whose goroutines all wait waits for ever, where Go
//     ends it with "all goroutines are asleep" (DIFFERENCES.md).
//   - The bound is on goroutines running at one time, not on how many a program
//     may start: a finished goroutine's slot is reused, so a loop may spawn any
//     number of them in turn. A go statement whose predecessor is still in the
//     act of stopping waits for it rather than reporting exhaustion; only seven
//     goroutines that have all genuinely started and none finished panic.
//
// # Channel Types
//
// A channel provides a thread-safe conduit for concurrently executing Cogs to
// communicate by sending and receiving values of a specified type.
//
// A channel type may allow one direction only, as in Go: "chan<- T" is only sent
// to and "<-chan T" only received from. The arrow binds to the leftmost "chan" it
// can, so "chan<- chan int" is a send-only channel of channels. A bidirectional
// channel is assignable to either direction of the same element type -- which is
// how a function says what it does with the channel it is given -- and nothing
// makes a directional channel bidirectional again, by assignment or conversion.
// The direction is the compiler's to enforce and costs nothing at run time: the
// three are the same cell.
//
//	func producer(out chan<- int) {
//		out <- 1
//		close(out)
//	}
//
//	func consumer(in <-chan int) {
//		for v := range in {
//			println(v)
//		}
//	}
//
// An arrow belongs to the leftmost "chan" it can, as in Go: "chan<- chan T" is a
// send-only channel of "chan T", "chan<- <-chan T" a send-only channel of
// receive-only ones, "<-chan <-chan T" a receive-only channel of them, and a
// channel of receive-only channels that is itself both ways is written with its
// element in parentheses, "chan (<-chan T)". A channel's element may be written in
// parentheses after any channel's keyword or arrow, "<-chan (<-chan T)" meaning
// "<-chan <-chan T". (Until 2026-10-08 an element could not begin with an arrow, the
// grammar's way of staying LL(1), and a named element type stood in for one; the
// arrow after "chan" now always being the channel's own is what keeps it LL(1).)
// A type in parentheses is taken nowhere else yet -- Go's "[](int)" and "*(T)",
// which programs rarely write -- and a conversion to a channel type, "(chan<-
// T)(ch)", is not supported yet.
//
//   - Hardware Representation: A channel is a reference to a rendezvous cell in
//     Hub RAM, synchronized by one of the P2's native hardware locks (0-15).
//     Because a channel is a reference, passing one to a goroutine shares the
//     cell rather than copying it. Past the sixteenth channel the locks are
//     shared rather than exhausted -- the toolchain's _locknew hands out lock 15
//     repeatedly instead of reporting failure (see doc/locknew-never-fails.c) --
//     which costs contention and nothing else, a lock being needed only for
//     atomicity around the cell. Twenty-four channels each completing a
//     rendezvous have been run on a P2-EDGE and are correct.
//   - Zero-Allocation: OctoGo has no dynamic memory allocator. "make(chan T)"
//     allocates nothing at run time: its cell is static at package level and the
//     frame's in a function, and its lock is its make's, taken before the
//     program starts.
//   - Unbuffered and buffered: "make(chan T)" holds one value in flight. A send
//     completes only once a receiver has taken that value, so the two meet in lock
//     step. "make(chan T, n)" has n slots in a ring beside the cell, made where the
//     make stands -- so n is a constant, as a slice make's capacity is, of any
//     spelling Go takes for an int (3.0, uint64(2), len(a)), and an element of no
//     bytes, struct{}, takes one slot whatever n is -- and is
//     Go's buffered channel: a send waits only for a free slot, a receive takes
//     the oldest value, len and cap say what the ring holds and can, and a close
//     lets the receivers drain it before they get the zero. A select takes a
//     buffered clause where it can proceed, in its turn as any clause. Measured
//     against Go on a P2-EDGE (2026-10-09).
//
// # Channel Operations (Send and Receive)
//
// Channels facilitate synchronous, lock-step data transfer between Hub RAM and
// Cog RAM.
//
//   - Send Operations: A send statement sends a value on a channel.
//
//     (Note: Bound contextually via CommOp and Statement left-factoring).
//
//     Both the channel and the value expression are evaluated
//     before communication begins. A send blocks the current Cog until a
//     receiver has taken the value, using the channel's hardware lock to keep
//     each hand-off atomic.
//
//   - Receive Operations: For an operand ch of channel type, the receive
//     operation receives a value from the channel.
//
//     (Note: Simplified assignment syntax).  The expression blocks
//     the current Cog until a sender has deposited a value.
//
//   - The channel is an EXPRESSION, in either direction and in a select clause:
//     a variable, a struct field, an element of a bank, a package's exported
//     channel, a parenthesised operand, a dereferenced pointer to one, or the
//     result of a call -- a function returning a package's channel being how a
//     package hands one out, a channel a function makes in its frame being one it
//     may not return. Each such operand is evaluated exactly once, where the statement
//     stands, as Go evaluates it -- including every clause of a select, whose
//     operands are evaluated in source order upon entering it.
//
//     A select's SEND clause is written as the send statement is, a head and a
//     chain of selectors, indexes and calls (PostfixComm), so that the clause stays
//     LL(1) beside "case v := <-ch"; what the chain spells is the same expression.
//     "case ws[i].cmd <- v", "case qof(i) <- v" and "case bus.port(i).ch <- v" are
//     all clauses.
//
// # Synchronization via Hardware Locks
//
// Because there is no software thread scheduler, blocked Cogs do not "sleep"
// in the traditional OS sense. When a Cog blocks on a channel send, channel
// receive, or a select statement, it polls: it retries the non-blocking form of
// the operation, which reports whether it succeeded rather than waiting.
//
// To prevent Hub RAM bus starvation while a Cog is spinning on a lock, the
// compiler automatically inserts hardware yield instructions (e.g.,
// _waitx(1)). This guarantees that waiting Cogs do not bottleneck the
// performance of active Cogs.
//
// # Packages
//
// # Source file organization
//
// (Divergence from Go)
//
// OctoGo intentionally omits the package clause. A source file begins directly
// with a possibly empty set of import declarations, followed by a possibly
// empty set of top-level declarations. A package's namespace is implicitly
// inferred from the base name of its directory or import path.
//
//	SourceFile = { ImportDecl ";" } { TopLevelDecl ";" } .
//	ImportDecl = "import" ( ImportSpec | "(" { ImportSpec ";" } [ ImportSpec ] ")" ) .
//	ImportSpec = [ "." | identifier ] string_lit .
//
// # The zero value
//
// When storage is allocated for a variable, either through a declaration or
// as a struct field, and no explicit initialization is provided, the variable
// or value is given a default value. Each element of such a variable or value
// is set to the zero value for its type: false for booleans, 0 for numeric
// types, "" for strings, and nil for pointers, functions, interfaces, slices,
// and channels.
//
// (OctoGo Specific): Because OctoGo maps memory directly to Hub RAM or Cog
// RAM, the mechanism for zero-initialization depends on scope:
//   - Package-level variables (Hub RAM) are statically allocated into the
//     BSS segment and automatically zero-initialized by the runtime prior
//     to program execution.
//   - Local variables allocated on the Cog stack are explicitly
//     zero-initialized by the compiler via emitted assignment statements
//     if no initializer expression is provided in the source.
//
// # Program initialization and execution
//
// # Package initialization
//
// Within a package (which in OctoGo maps strictly to a single directory),
// package-level variables are initialized as Go initializes them: step by step,
// the variable earliest in declaration order that is ready -- not yet
// initialized, and its initializer reading no variable that is not. A variable
// whose initializer reads another is initialized after it, wherever the two are
// written, and as soon as it can be.
//
// A dependency is any reference the initializer makes -- directly, or through the
// body of any function or method it reaches, transitively. "var a = f()" is
// initialized after everything f's body reads or writes, and a method call counts
// the same way, resolved against the receiver's type. A call through an interface
// carries no dependency (there is no body to read until run time), and recursion
// among functions is not a cycle -- only a ring that passes through a variable is.
//
// An initializer that is a constant expression is folded into the variable's own
// definition; anything else -- a reference to another variable, arithmetic over
// one, a call -- is assigned by the synthesized initializer that runs before main.
// A variable folded so, or declared with no value, still has its place in the
// order, and an initializer reading it waits for that place.
//
// A CYCLE among the initializers is refused, as Go refuses one: there is no order
// in which every initializer sees the value it reads. The diagnostic names the
// variables and the edges between them, so which pair closes the ring is not left to
// be worked out:
//
//	initialization cycle for a
//		a refers to b
//		b refers to a
//
// A variable whose initializer reads itself, "var a int = a + 1", is the same rule at
// its shortest and says so.
//
// Variables may also be initialized using functions named init declared in
// the package block, with no arguments and no result parameters:
//
//	func init() { … }
//
// A signature that takes or returns anything is an error: an init function is
// called by the program's startup, which has nothing to pass it and nowhere to
// put what it returns.
//
// Multiple such functions may be defined per package, even within a single
// source file. In the package block, the init identifier can be used only to
// declare init functions, yet the identifier itself is not declared. Thus
// init functions cannot be referred to from anywhere in a program, and a second
// one is no redeclaration of the first.
//
// All init functions across all files in the directory are gathered and
// executed sequentially, in the order they are written, by the transpiled
// runtime before the package is considered fully initialized. Each therefore
// runs on the state the ones before it left.
//
// Packages initialize whole, in dependency order, as Go's do: everything of an
// imported package -- its variables and then its init functions -- runs before
// anything of the package importing it, and main's own variables and init
// functions run last, before main itself. An importer's variable reading an
// imported one therefore sees the value that package's init functions left.
//
// # Program initialization
//
// A complete OctoGo program is created by compiling an unimported main package
// along with all the packages it imports, transitively. The ogo tool is given the
// main package as an ordinary OS path: ogo build ./cmd/firmware.
//
// # Import paths and the module root
//
// Every import path names a DIRECTORY of the program, and every file importing that
// directory writes the same path for it. Which directory a path names depends on
// where the program's root is, and there are two ways to say.
//
// A program that declares no module is one directory tree: the directory BEING
// BUILT is the root, and an import path a/b/c is the directory a/b/c below it. That
// is enough for a program whose packages sit beside its main package, and no more.
// A directory outside the one being built cannot be named at all, so two programs
// cannot share a package, and the same directory has a different path depending on
// which package the build was started from.
//
// A program declares a module by placing an ogo.mod file at its root:
//
//	module example.com/proj
//
// That is the whole file. It carries one directive and a directive this compiler
// does not implement is refused rather than ignored -- there are no external
// dependencies to resolve, every package of a program being a directory inside the
// module, and a silently accepted `require` would say otherwise. The file is looked
// for in the package being built and then in each directory above it; the first one
// found is the root. It is deliberately not go.mod, which an OctoGo project sitting
// inside a Go repository would find by accident and adopt the wrong root from.
//
// Within a module an import path is written as Go writes one, module path and all,
// and the module path is stripped to give the directory:
//
//	import "example.com/proj/sensor"   // the directory sensor at the module root
//	import "example.com/proj"          // the module root itself, imported as proj
//
// So the main package need not be the root: cmd/firmware and cmd/calib may both
// import example.com/proj/sensor and share the one copy of it. A package is named
// identically wherever it is imported from, and by which directory the build was
// started in -- neither the importing package's location nor the working directory
// takes any part in resolving a path.
//
// An import path the module does not contain is an error. So is importing the main
// package, which is a program and not a library.
//
// Import paths are slash-separated, and their two halves obey different rules,
// because only one of them is ever a filesystem path.
//
// The module prefix is a repository name and is written as one: ASCII letters,
// digits and the characters '_', '-', '.' and '~', capitals included, so
// example.com/BurntSushi/proj is spellable.
//
// What follows the prefix is the package's DIRECTORY -- and is the whole path when
// there is no module -- and must be made of lower-case ASCII letters, digits, '_'
// and '-'. Lower case is required rather than merely conventional: a program
// holding both foo/ and Foo/ cannot be checked out on macOS or Windows, where the
// two are one directory, so a path naming a capital is refused on the machine that
// writes it rather than on the machine that clones it.
//
// The last element of a path is the package's name and must therefore also be an
// identifier: my-libs/sensor is a path, my-libs on its own is not.
//
// No element may be empty, "." or "..", which is what makes a relative or absolute
// path unspellable as an import.
//
// Implementation restriction: a compiler may reject an import path, or the name of
// a source file, that cannot name a directory or a file on every platform it
// targets. This compiler rejects the MS-DOS device names Windows still reserves --
// con, prn, aux, nul, com0 through com9, and lpt0 through lpt9 -- both as a package
// directory and as a source file's name, where the extension does not save it:
// aux.ogo is aux. Nothing on Windows may carry one of these names, in any case, so
// a program holding con/ or aux.ogo cannot be checked out there at all, let alone
// built. On a unix they are ordinary words, and con, aux and prn are plausible
// names for a package on a microcontroller, so writing one gives nothing away. The
// restriction reports the mistake on the machine that writes the program rather
// than on the machine that clones it.
//
// The module prefix is exempt, as it is from the case rule and for the same reason:
// it is a repository name, and no part of it becomes a directory.
//
// What is NOT checked is the directory the compiler is pointed at. The main
// package's own directory is chosen on the command line and named nowhere in the
// program, so the program does not carry it anywhere.
//
// The intrinsic packages p2 and unsafe and the packages the compiler carries as
// source (testing, strings, bytes, math, errors) are imported by their bare names
// whether or not there is a module, as Go imports its standard library.
//
// strings and bytes are the allocation-free part of Go's packages of those names:
// every function either answers a question about what it was given -- a bool, an
// int -- or returns a SUBSTRING or a SUBSLICE of it, which costs nothing, a string
// and a slice each being a pointer and a length. What they leave out is what
// allocates: Split and Fields want a slice of slices, Join, Repeat, Replace and
// ToUpper want bytes that did not exist before, and there is no heap here for
// either; Builder is how a program builds a string, over memory it owns. bytes is
// what a program reading a device reaches for, what arrives being bytes and
// string(b) a copy the target cannot make -- but compared, measured by len or
// switched on, where it reads the bytes in place. Each function means exactly what Go's of
// the same name means, including for an empty argument, a nil one and invalid
// UTF-8; what says so is a program calling every one of them, run under this
// compiler and under Go, and required to print the same bytes.
//
// math is the elementary functions, each meaning exactly what Go's of the same name
// means and computed as Go's are: its body is Go's own pure Go source, a float64
// being IEEE double precision here (see Numeric types) and the target's C library's
// double having 32 bits. Sqrt is the arithmetic's own correctly rounded square
// root; Float64bits, Float64frombits, Float32bits and Float32frombits read and write
// the representation; the rest of Go's package -- Abs, Copysign, Signbit, Inf, NaN,
// IsNaN, IsInf, Floor, Ceil, Trunc, Round, RoundToEven, Modf, Frexp, Ldexp, Exp,
// Exp2, Expm1, Log, Log2, Log10, Log1p, Logb, Ilogb, Pow, Pow10, Sin, Cos, Tan,
// Sincos, Asin, Acos, Atan, Atan2, Sinh, Cosh, Tanh, Asinh, Acosh, Atanh, Cbrt,
// Hypot, Mod, Remainder, Dim, Max, Min, Nextafter, Nextafter32, FMA, Erf, Erfc,
// Erfinv, Erfcinv, Gamma, Lgamma, J0, J1, Jn, Y0, Y1 and Yn -- are OctoGo compiled
// as any package is, so a program pays for the functions it calls and no other,
// their tables included. Lgamma is three functions here, the same operations: Go's
// one took more of a cog's registers than a program has. The
// package declares Go's constants: Pi, E and the rest, the limits of the integer
// types -- int and uint being 32 bits -- and MaxFloat32, MaxFloat64,
// SmallestNonzeroFloat32 and SmallestNonzeroFloat64.
//
// errors is Go's but for Join: New, Is, As, Unwrap and ErrUnsupported, each meaning
// what Go's of the same name means, held to it as strings is. New makes its error
// where the call stands, there being no heap to make it on: in a package variable's
// initializer it is static, which is the sentinel idiom, and in a function it is the
// block's, so the lifetime rules refuse it where it would outlive the block, as they
// refuse a composite literal's address -- a function returns a sentinel declared at
// package level, or the address of a variable of its own error type. Each New is a
// distinct error whatever its text. As finds what an error's concrete value is
// assignable to by testing the target's table against every table the program makes
// for the empty interface, and a target whose type says Go's As would panic -- no
// pointer, or a pointer to neither an interface nor a type implementing error -- is
// refused where it is written, as go vet refuses it; one handed through an any panics
// as Go's does. Is and As walk an error tree depth first as Go's do, with the lists
// of Unwrap() []error they are part way through kept in a stack of their own, eight
// deep: Go's recurses, and a goroutine whose calls recurse has no stack size the
// build can read. Join is left out, the error it returns holding a copy of its
// arguments, and so is fmt.Errorf, there being no fmt.
//
// The main package must declare a function main that takes no arguments and
// returns no value:
//
//	func main() { … }
//
// A package that declares no such function is a LIBRARY. Because OctoGo omits the
// package clause, this is the whole of what distinguishes the two, and there is no
// declared intent for it to contradict: a directory either declares a main or it
// does not. A library is checked exactly as any package is and yields no program.
//
// A METHOD called main is not one. It belongs to its receiver and is reached
// through it, as any other method is.
//
// Program initialization begins by initializing the imported packages. If
// multiple packages import the same package, the imported package will be
// initialized only once.
//
// After all imported packages are initialized, the package-level variables of
// the main package are initialized, followed by the execution of all init
// functions within the main package.
//
// # Program execution
//
// Execution begins by invoking the function main on the first available
// physical Propeller 2 Cog (the Boot Cog).
//
// When main returns, or execution falls through the end of the main block,
// the program terminates.
//
// As in Go, when main returns every other goroutine stops: the cogs the program
// started -- its goroutines, and any a Spin2 object's driver started -- are
// stopped before main's own. An unrecovered panic on any cog ends the program the
// same way, after its message is written (a "--release" build reboots instead). A
// stopped cog releases its pins and holds its smart pins in reset, so a program
// that has ended leaves the pins as a reset does, and nothing it started goes on
// driving them.
//
// If an OctoGo program is intended to run indefinitely (e.g., as a daemon
// handling hardware interrupts or channels on worker Cogs), the main function
// must intentionally block before terminating, typically via an empty select
// statement:
//
//	select {}
package main
