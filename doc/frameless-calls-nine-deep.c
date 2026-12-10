// Nine nested calls through functions without a frame lose the first return
// address, and the program prints nothing at all. Valid C; gcc prints
//
//	N=9 r=75
//	done
//
// and flexcc -2 prints gcc's lines with the chain eight deep, main calling
// f2(5 ^ 1) and printing "N=8 r=74". A call on the P2 keeps its return address
// in the cog's hardware stack, eight levels: a push past the eighth loses the
// oldest, and a pop past the last pushed reads the bottom level again. The backend gives a function a frame, which moves its return
// address into the hub (pushregs_), only where it saves a register across a call,
// holds a variable on the stack or calls itself by name (spin2cpp's
// NeedFramePointer, functions.c's IsCalledFrom, which follows direct calls only),
// and f1 to f8 below save nothing: each keeps its return in the hardware stack
// while it calls. f9's return is the ninth level, main's call of f1 is lost, and
// f1 returns where the bottom level says.
//
// Reported 2026-10-02 as flexprop#118's second item; not fixed upstream as of
// flexprop v7.8.1. OctoGo met it on 2026-12-10 (dom138): the thunk an interface's
// table holds for a method too big to be inlined into it, a call of the method and
// a return, has no frame, so a recursion through an interface held a level every
// round, and a chain of ten such methods ran past the eight without one.
// internal/build/hwstack.go reads the hardware stack off the listing and gives a
// frame to the program's functions that need one, a local whose address is taken
// (`int ogo_frame_; (void)&ogo_frame_;`), which the backend puts on the stack.
//
// Measured on a P2-EDGE at 160 MHz (scripts/cboard.sh, 2026-12-10): nothing
// printed, and gcc's two lines eight deep. Re-run after each backend
// regeneration: the day this prints gcc's lines, the backend keeps a frameless
// function's return where a deep chain does not lose it, and the frames the
// build gives may be asked what they still buy.

#include <stdio.h>
#include <propeller2.h>

volatile int sink;

__attribute__((noinline)) int f9(int x) { sink = x; return x * 3; }
__attribute__((noinline)) int f8(int x) { return f9(x ^ 8) + 8; }
__attribute__((noinline)) int f7(int x) { return f8(x ^ 7) + 7; }
__attribute__((noinline)) int f6(int x) { return f7(x ^ 6) + 6; }
__attribute__((noinline)) int f5(int x) { return f6(x ^ 5) + 5; }
__attribute__((noinline)) int f4(int x) { return f5(x ^ 4) + 4; }
__attribute__((noinline)) int f3(int x) { return f4(x ^ 3) + 3; }
__attribute__((noinline)) int f2(int x) { return f3(x ^ 2) + 2; }
__attribute__((noinline)) int f1(int x) { return f2(x ^ 1) + 1; }

int main() {
	int r = f1(5);
	printf("N=9 r=%d\n", r);
	printf("done\n");
	_waitms(100);
	return 0;
}
