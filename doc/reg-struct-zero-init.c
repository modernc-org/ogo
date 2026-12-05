// A local struct the backend holds in registers is initialized member by member,
// and an ARRAY MEMBER whose initializer the braces leave off -- `{0}` for the
// whole struct, or a list that ends before the member -- has its first long
// written and the rest left as the registers held them.
//
//	cc -o t reg-struct-zero-init.c && ./t
//	a 1 0 0 0
//	b 0 0 0 1
//	c 5 0 0 0
//	d 1 0 0 0
//	e 0 0 0 1     <- gcc, and what C says
//
//	flexcc -2 -o t.binary reg-struct-zero-init.c
//	a 1 0 GARBAGE GARBAGE
//	b 0 GARBAGE GARBAGE 1
//	c 5 0 GARBAGE GARBAGE
//	d 1 0 0 0
//	e 0 0 0 1     <- on a P2-EDGE, GARBAGE what dirty() left in the registers
//
// a is `S s = {0}` of a struct whose array follows a long, b the same of one
// that leads with its array, c `S s = {5}`, a list ending before the array;
// d and e are written with the array's braces, `{0, {0}}` and `{{0}, 0}`, and
// are right. Measured the same at this repository's spin2cpp pin with its carried
// diffs, with and without dom133's fix of the array index (outasm.c.diff's
// third change), so the cause is another.
//
// The cause is in the backend, AddInitializers in functions.c. A local that
// TypeGoesOnStack keeps off the stack -- 16 bytes or fewer, its members all
// longs, scalars of four bytes or arrays of four-byte elements, its address never
// taken -- is initialized by an assignment a member, each member taking the next
// element of the list or, past its end, AstInteger(0). An array member given a
// list is initialized element by element and the rest zeroed; an array member
// given a scalar, the 0 of `{0}` or the default, is assigned it whole, which
// writes the member's first long.
//
// The emitter routes around it (zeroInFull in internal/octogo/emit.go): the zero
// of such a struct holding an array of two elements or more is written out in
// full, every array member braced, `{{0}, 0}` for `var s T` of a `struct { A
// [3]int; N int }`, which read s.A[1] and s.A[2] as garbage on the board. Found
// measuring the regeneration of dom133's fix: F3's row i_var_store_el, `var s I`,
// came out of the fixed backend still wrong in its last element.
//
// A single value for an array is a list of one since 2026-12-05, the first
// element's, the rest zeroed as C says (carried as internal/functions.c.diff's
// third hunk), and the reproducer prints gcc's lines with the backend
// regenerated then. Upstream's bytecode backend, -2nu, which OctoGo does not
// use, went wrong too: AddInitializers is shared. The emitter's workaround stays.
#include <stdio.h>

typedef struct { int n; int a[3]; } S;
typedef struct { int a[3]; int n; } F;

volatile int one = 1;
volatile int sink;

// dirty leaves values in the registers the next function's locals take.
__attribute__((noinline)) int dirty(void) {
	int a = one * 1001, b = one * 1002, c = one * 1003, d = one * 1004;
	int e = one * 1005, f = one * 1006, g = one * 1007, h = one * 1008;
	for (int i = 0; i < one; i++) {
		a += b; b += c; c += d; d += e; e += f; f += g; g += h; h += a;
	}
	return a ^ b ^ c ^ d ^ e ^ f ^ g ^ h;
}

__attribute__((noinline)) void ta(void) {
	S s = {0};
	s.n = one;
	printf("a %d %d %d %d\n", s.n, s.a[0], s.a[1], s.a[2]);
}

__attribute__((noinline)) void tb(void) {
	F s = {0};
	s.n = one;
	printf("b %d %d %d %d\n", s.a[0], s.a[1], s.a[2], s.n);
}

__attribute__((noinline)) void tc(void) {
	S s = {5};
	printf("c %d %d %d %d\n", s.n, s.a[0], s.a[1], s.a[2]);
}

__attribute__((noinline)) void td(void) {
	S s = {0, {0}};
	s.n = one;
	printf("d %d %d %d %d\n", s.n, s.a[0], s.a[1], s.a[2]);
}

__attribute__((noinline)) void te(void) {
	F s = {{0}, 0};
	s.n = one;
	printf("e %d %d %d %d\n", s.a[0], s.a[1], s.a[2], s.n);
}

int main(void) {
	sink = dirty();
	ta();
	sink = dirty();
	tb();
	sink = dirty();
	tc();
	sink = dirty();
	td();
	sink = dirty();
	te();
	return 0;
}
