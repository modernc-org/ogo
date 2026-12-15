# Observable differences from Go

OctoGo means what Go means wherever the Propeller 2 lets it. Where the hardware does
not, it refuses a program rather than give it another meaning, as a rule. This page is
about the exceptions: programs that build both as OctoGo and as Go and run
differently. A program that only builds as one of them is not here. The list of what
is refused is at the end.

Every example on this page is a test. Each program is run on the host and on a P2
board, and must print what is written under "OctoGo prints". Under Go each must print
what is written under "Go prints", unless the entry says Go's output varies.
`printf` is OctoGo's builtin; in Go it stands for `fmt.Printf`.

### `int` and `uint` have 32 bits

As on Go's 32-bit targets, `int`, `uint` and `uintptr` are 32 bits wide, and
arithmetic on them wraps there.

```go
func main() {
	x := 2147483647
	x++
	println(x)
}
```

OctoGo prints:

```
-2147483648
```

Go prints:

```
2147483648
```

### A float converted to an integer it does not fit is not gc's value

Go leaves the result to the implementation when a float is converted to an integer
type that cannot hold it: a NaN, an infinity, or a number out of the type's range.
gc's own ports differ. An `int32` of a NaN is -2147483648 on 386 and amd64 and 0 on
arm and arm64; of 3e10 it is -2147483648 on 386 and amd64 and 2147483647 on arm and
arm64.

OctoGo converts a `float64` to 64 bits as gc does on amd64, the most negative
`int64` for any value out of range, and to 32 bits, `int` and `uint` among them, by
taking the low word of that: a NaN or an infinity is 0, and a number out of the
32-bit range but inside the 64-bit one wraps. A `float32` out of range converts as
the C compiler converts it, and the host's and the board's differ. A value that
fits converts as in Go everywhere. What Go prints below is amd64's.

<!-- go-varies: gc's ports give different values -->

```go
import "math"

func main() {
	nan, big := math.NaN(), 3e10
	println(int32(nan), uint32(nan), int64(nan))
	println(int32(big), uint32(big))
}
```

OctoGo prints:

```
0 0 -9223372036854775808
-64771072 4230196224
```

Go prints:

```
-2147483648 0 -9223372036854775808
-2147483648 4230196224
```

### The sign of a NaN an operation makes is not gc's

Go leaves the sign of a NaN to the implementation where an operation makes one:
an infinity minus an infinity, zero times an infinity, zero over zero, or
arithmetic on a NaN. gc's own ports differ: `math.Inf(1) - math.Inf(1)` has the
sign bit set on 386 and amd64 and clear on arm and arm64. A NaN is a NaN all the
same: `x != x` and `math.IsNaN` answer as in Go, and so does every comparison.

OctoGo's `float64` is its own arithmetic in software, on the host and on the board
alike: an invalid operation makes a NaN with the sign bit set, an operation on a
NaN hands that NaN on, a NaN times -1 among them, where every port of gc flips the
sign, and a negation flips it, as Go's does. A `float32` NaN an operation makes
has the C compiler's bits: 0xffc00000 on the host, as on 386 and amd64, and
0x7ff00000 on the board, a quiet NaN no port of gc makes. Only a program reading
a NaN's bits, `math.Float64bits`, `math.Float32bits` or
`math.Signbit`, sees any of it. What Go prints below is amd64's.

<!-- go-varies: gc's ports give different signs -->

```go
import "math"

func main() {
	inf := math.Inf(1)
	nan := inf - inf
	println(nan != nan, math.IsNaN(nan))
	println(math.Float64bits(nan)>>63, math.Float64bits(-nan)>>63, math.Float64bits(nan*-1)>>63)
}
```

OctoGo prints:

```
true true
1 0 1
```

Go prints:

```
true true
1 0 0
```

### `unsafe.Sizeof`, `Alignof` and `Offsetof` are the target's layout

A struct is laid out as the target's C compiler lays it out: a field of four
bytes or more, an array of bytes among them, is aligned on four, and the struct's
size is a multiple of four. gc aligns an array as its element. So a size or an
offset gc gives is not the one here, and a program reading memory by `Offsetof`
reads the target's. The whole rule is in specs.go's section on `unsafe`.

```go
import "unsafe"

type Frame struct {
	ID       uint32
	Length   uint8
	Data     [8]byte
	IsRemote bool
}

func main() {
	var f Frame
	println(f.ID, unsafe.Sizeof(f), unsafe.Offsetof(f.Data), unsafe.Offsetof(f.IsRemote), unsafe.Alignof(f.Data))
}
```

OctoGo prints:

```
0 20 8 16 4
```

Go prints:

```
0 16 5 13 1
```

### `append` does not grow a slice past its capacity

A slice's backing is fixed when it is made. An `append` that does not fit panics, where
Go would move the slice to a larger backing. The two-result form, `s, ok = append(s,
x)`, reports a full slice instead of panicking.

```go
func main() {
	s := make([]int, 0, 2)
	s = append(s, 1, 2, 3)
	println(len(s))
}
```

OctoGo prints:

```
panic: append: out of capacity
```

Go prints:

```
3
```

### `errors.Is` and `errors.As` walk at most eight nested `Unwrap() []error`

Go's walk of an error tree recurses into each error that wraps a list, and a goroutine
whose calls recurse has no stack size the build can read off the program. So the walk
here keeps the lists it is part way through in a stack of its own, eight deep, and
panics past that. A chain of `Unwrap() error` is no deeper for any length.

```go
import "errors"

type Join struct{ errs [1]error }

func (j *Join) Error() string { return "join" }

func (j *Join) Unwrap() []error { return j.errs[:] }

var js [9]Join

var ErrX = errors.New("x")

func main() {
	js[8].errs[0] = ErrX
	for i := 0; i < 8; i++ {
		js[i].errs[0] = &js[i+1]
	}
	println(errors.Is(&js[0], ErrX))
}
```

OctoGo prints:

```
panic: errors: Unwrap() []error nested too deeply
```

Go prints:

```
true
```

### At most seven goroutines run at once

A goroutine is a cog, and the P2 has eight, `main` running on one of them. A `go`
statement finding none free panics.

```go
var block = make(chan int)

func wait() { <-block }

func main() {
	for i := 0; i < 8; i++ {
		go wait()
	}
	println("started 8")
}
```

OctoGo prints:

```
panic: out of cogs
```

Go prints:

```
started 8
```

### A deadlock is not reported

A goroutine is a cog and a channel a lock over a cell in Hub RAM, with no scheduler
behind them to see that every cog waits: a program whose goroutines all wait waits
for ever, where Go ends it with a fatal error. Below, main waits on a channel no
goroutine sends to, after printing what the one goroutine printed.

<!-- hangs: the program never ends -->

```go
var done = make(chan bool)

func work(n int) {
	println("worked", n)
}

func main() {
	go work(1)
	<-done
	println("done")
}
```

OctoGo prints:

```
worked 1
```

Go prints:

```
worked 1
fatal error: all goroutines are asleep - deadlock!
```

### A recursion stops at the end of its stack

A goroutine's stack is a slot of a fixed size, and `main`'s is the rest of Hub RAM. A
recursion that would run past the end panics as it reaches it, where Go grows a stack
to a gigabyte. Each function on the recursion checks, as it is entered, that the stack
has room for what the panic needs, about 600 bytes, and for the deepest the function
may go before the next check, by the build's reading of the compiled program: the
deepest of every method an interface's call may reach and of every function a
function value's may, whichever the run calls. So a recursion has less than the whole
stack, by that much.

<!-- board-only: the host's C stack is the host's, and has no check -->

```go
func depth(n int) int {
	if n == 0 {
		return 0
	}
	return 1 + depth(n-1)
}

func main() {
	println(depth(100))
	println(depth(100000))
}
```

OctoGo prints:

```
100
panic: goroutine stack overflow
```

Go prints:

```
100
100000
```

### A panic runs no deferred call

A panic prints its message and stops every cog without running the deferred calls on
its way out, and there is no `recover`; both are planned. Its message is shorter than
Go's, with no goroutine trace and none of Go's detail, such as the index and the
length of an index out of range.

```go
func main() {
	defer println("deferred")
	panic("boom")
}
```

OctoGo prints:

```
panic: boom
```

Go prints:

```
deferred
panic: boom
```

### An operand beside a call is read in its turn

Go runs the calls of an expression, an assignment or a return left to right, and
leaves to the implementation when a plain operand beside them is read: a variable,
a field, an element. gc reads it after the calls. OctoGo evaluates a call's
arguments and an assignment's values left to right, each in its turn, so an operand
written before a call that changes it is read before the change. A program that
depends on the order writes its steps as statements of their own.

```go
type Counter struct{ n int }

func (c *Counter) get() int { return c.n }

func (c *Counter) inc() int {
	c.n++
	return c.n
}

func main() {
	c := Counter{7}
	println(c.n, c.get(), c.inc())
	a, b := c.n, c.inc()
	println(a, b)
}
```

OctoGo prints:

```
7 7 8
8 9
```

Go prints:

```
8 7 8
9 9
```

### `printf` writes the line as it formats it

Go's `fmt.Printf` formats the whole line before it writes any of it. Here a `String`
method that prints writes into the middle of the line being formatted.

```go
type T int

func (t T) String() string {
	println("in String")
	return "t"
}

func main() {
	printf("x=%v\n", T(1))
}
```

OctoGo prints:

```
x=in String
t
```

Go prints:

```
in String
x=t
```

### Two cogs printing at once mix their output

A print writes its output as it goes, a piece at a time, and another cog's output
may land between any two of its characters, so two cogs printing at once mix their
lines. Go keeps each print's output together: `println` holds the runtime's print
lock, and `fmt.Printf` formats the line before it writes it in one call. A program
whose cogs print does it from one cog, or orders the prints by a channel or a lock.
A panic's message is such a print: the other cogs run on while it is written and
stop after it, so another cog may print into it, or panic as well and mix its own
message in, where Go ends the program at the first panic and writes its message
alone.
Below, the worker's `Error` method waits while main prints, which makes the mixing
certain; where two cogs' characters meet without it varies from run to run.

```go
type slow struct{ s string }

var asked = make(chan bool)
var printed = make(chan bool)
var done = make(chan bool)

func (e *slow) Error() string {
	asked <- true
	<-printed
	return e.s
}

var eof = slow{"EOF"}

func worker() {
	printf("worker: %v\n", &eof)
	done <- true
}

func main() {
	go worker()
	<-asked
	println("main")
	printed <- true
	<-done
}
```

OctoGo prints:

```
worker: main
EOF
```

Go prints:

```
main
worker: EOF
```

### A panic in a method `printf` calls ends the program

Go's `fmt` recovers a panic in the `String` or `Error` method it calls, writes
`%!v(PANIC=String method: ...)` where the value would have gone, and goes on. There is
no `recover` here, so the panic is the program's: the line stops where the method
was called, and the program ends.

```go
type Level int

var names = [2]string{"low", "high"}

func (l Level) String() string { return names[l] }

func main() {
	printf("level=%v|\n", Level(3))
	println("after")
}
```

OctoGo prints:

```
level=panic: index out of range
```

Go prints:

```
level=%!v(PANIC=String method: runtime error: index out of range [3] with length 2)|
after
```

### `println` of a slice prints its elements

Go's builtin `println` prints a slice's length, capacity and address. OctoGo's prints
the elements, as `fmt.Println` would.

<!-- go-varies: the address differs from run to run -->

```go
func main() {
	xs := []int{1, 2, 3}
	println(xs)
}
```

OctoGo prints:

```
[1 2 3]
```

Go prints:

```
[3/3]0xc000012120
```

### An interface written out as `error`'s is `error` under `%T`

An interface type written out with `error`'s one method, `interface{ Error()
string }`, is `error` itself here, and `%T` of a type holding it says so. Go keeps
the two apart as types, though either is assigned the other, and its `%T` spells
the one written out. Any other interface written out is spelled as Go spells it.

```go
func main() {
	var es []interface{ Error() string }
	var ee []error
	printf("%T %T\n", es, ee)
}
```

OctoGo prints:

```
[]error []error
```

Go prints:

```
[]interface { Error() string } []error
```

### Memory shared between cogs is defined

One cog may write a variable while another reads it, with no lock. A read in a loop is
made on every pass, and a cog's writes reach memory in program order, so a flag
published after its payload is seen after it. In Go the same program is a data race,
and the loop may never end. specs.go, "Memory shared between cogs", has the rules.

<!-- go-varies: a data race -->

```go
var ready bool
var payload int

func producer() {
	payload = 42
	ready = true
}

func main() {
	go producer()
	for !ready {
	}
	println(payload)
}
```

OctoGo prints:

```
42
```

Go prints:

```
42
```

### A `select` takes its ready clauses in turn

When several clauses are ready, a `select` takes the one after the clause it chose
last. Go chooses among them at random. Neither gives a priority by the clauses'
order.

<!-- go-varies: Go chooses at random -->

```go
var a = make(chan int)
var b = make(chan int)

func main() {
	close(a)
	close(b)
	for i := 0; i < 6; i++ {
		select {
		case <-a:
			print("a")
		case <-b:
			print("b")
		}
	}
	println()
}
```

OctoGo prints:

```
ababab
```

Go prints:

```
abbaab
```

## Refused here, though Go takes it

These are compile-time errors, so they cannot change what a program does. They are
listed so a Go programmer is not surprised by them. The README lists what is not yet
supported.

- **Allocation**: `new`, `make` of anything but a slice or a channel, maps, a
  function literal capturing its surrounding scope, runtime string concatenation,
  `string(b)` of a byte slice variable and `errors.Join` all need a heap. `Builder`
  assembles a string in storage the program owns.
- **A buffered channel of a size that is no constant**, `make(chan T, n)` for a
  variable `n`: the buffer's slots are made where the make stands, with no heap.
- **A value into an interface**: an interface holds a pointer, `var s Shape = &q`,
  never `= q`. Go would copy `q` and this target has nowhere to copy it.
- **A `*Builder` in an interface**: no interface holds one yet, `any` among them, so
  a Builder is not an `io.Writer`; its methods are written where they are called. A
  parameter of type `*Builder` takes it.
- **A `*testing.T` or a `*testing.B` in an interface**, `any` among them, and
  **`t.Log` and its kin as a value**, `f := t.Logf` or `(*testing.T).Log`: they are
  written where they are called, each message after the line that calls it. A
  helper takes a `*testing.T` parameter. `errors.New` is called where its error is
  wanted too, never taken as a value: it makes its error where the call stands.
- **A method value of a local or of a value receiver**: the receiver is bound at
  compile time, by address.
- **A reference that outlives its storage**: the address of a local, a slice of a
  local array, a channel made in a function or an error `errors.New` makes in one,
  stored where it outlives the function, returned, or handed to a goroutine. Go would move the local to the heap. `main`'s
  outermost block outlives every goroutine, so what is declared or made there may go
  anywhere.
- **A channel nothing makes**: one declared without a value and never assigned, used
  in a send, a receive, a `close` or a `range`. Go takes it, and every operation on it
  blocks for ever.
- **Unreachable code**, a statement after a terminating statement as Go's
  specification defines one (a `return`, a `goto`, a `panic`, a `for` with no
  condition and no `break`, ...), is an error, which `go vet` only reports. A
  statement after a `break` or a `continue`, which vet reports too, builds as in
  Go.
- **A `printf` verb that does not suit its argument**, `%s` of an `int32` or `%d`
  of a string, at the top or in a field: `fmt.Printf` prints its complaint,
  `%!s(int32=7)`, in the value's place, and `go vet` reports it.
- **`defer` in a loop**, a `for` loop or one a goto back makes, and **`go` of a
  builtin**, `go println(x)`.
- **`recover`** and **complex numbers** are planned. Generics are an open question.
