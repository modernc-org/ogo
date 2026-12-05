// An ARRAY MEMBER of a local struct the backend holds in registers, past the
// struct's first long and indexed by a value the compiler does not know, is read
// and written at the struct's first register plus the index: the member's own
// offset is dropped.
//
//	cc -o t reg-struct-array-index.c && ./t
//	10 20 30
//	7 10 20 30
//	0 30          <- gcc, and what C says
//
//	flexcc -2 -o t.binary reg-struct-array-index.c
//	7 10 20
//	10 20 30 0
//	1 20          <- on a P2-EDGE
//
// The first line reads a.v[i], and reads a.w for a.v[0]; the second stores b.v[i]
// and writes b.w for b.v[0]; the third compares a float array with zero, q.w
// standing for q.v[0], and indexes by a call. Measured the same with flexprop
// 7.6.2's native flexspin and with upstream spin2cpp's master of 2026-12-02
// (29125040), so not a fault of this repository's transpile or of its carried
// diffs.
//
// The cause is in the backend, backends/asm/outasm.c: a local is held in
// registers where its address is never taken, it takes 16 bytes or fewer and its
// members are all longs (TypeGoesOnStack in frontends/common.c, and the class's
// longOnly: scalars of four bytes and arrays of four-byte elements), and a member
// of it is a subregister of its first register. ApplyArrayIndex and OffsetMemory
// fold a subregister's offset into offval, which only the constant index's path
// reads; with a variable index they load the address of the struct's first
// register, `#base`, and add the index to that. A member at offset 0 is right by
// luck, and so is everything that takes the struct's address, which puts it in
// memory: a byte or a short array member, an int64 member, a nested struct, five
// longs or more.
//
// The emitter routes around it (regHeldArrayField in internal/octogo/emit.go):
// such a field is selected off (*&s), the struct itself to C, whose address taken
// keeps it in memory. dom133 found it, go-gl/mathgl's TestQuatMulIdentity on the
// board.
//
// The variable index's path adds the subregister's offset since 2026-12-05
// (carried as internal/outasm.c.diff's third change; spin2cpp PR #527), and
// the reproducer prints gcc's lines with the backend regenerated then. The
// emitter's workaround stays.
#include <stdio.h>

typedef struct { int w; int v[3]; } S;
typedef struct { float w; float v[3]; } Q;

static int pick(int i) { return i; }

int main(void) {
	int i;
	S a = {7, {10, 20, 30}};
	for (i = 0; i < 3; i++) {
		printf("%d ", a.v[i]);
	}
	printf("\n");
	S b = {7, {0, 0, 0}};
	for (i = 0; i < 3; i++) {
		b.v[i] = 10 * (i + 1);
	}
	printf("%d %d %d %d\n", b.w, b.v[0], b.v[1], b.v[2]);
	Q q = {1, {0, 0, 0}};
	int bad = 0;
	for (i = 0; i < 3; i++) {
		if (q.v[i] != 0) {
			bad++;
		}
	}
	printf("%d %d\n", bad, a.v[pick(2)]);
	return 0;
}
