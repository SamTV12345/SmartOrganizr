#include "textflag.h"

#define LOAD(at, lo, hi) \
	VMOVUPS (at), lo   \
	VMOVUPS 32(at), hi

#define STORE(at, lo, hi) \
	VMOVUPS lo, (at)   \
	VMOVUPS hi, 32(at)

#define STEP(offset, lo, hi) \
	VBROADCASTSS offset(SI), Y14 \
	VFMADD231PS  Y12, Y14, lo    \
	VFMADD231PS  Y13, Y14, hi

// func kernelAVX2(k int, a, b, c *float32, stride int)
// c += a*b for a block of 6 x 16; Y0-Y11 hold the block.
TEXT ·kernelAVX2(SB), NOSPLIT, $0-40
	MOVQ k+0(FP), CX
	MOVQ a+8(FP), SI
	MOVQ b+16(FP), DX
	MOVQ c+24(FP), DI
	MOVQ stride+32(FP), R8
	SHLQ $2, R8
	LEAQ (DI)(R8*1), R9
	LEAQ (R9)(R8*1), R10
	LEAQ (R10)(R8*1), R11
	LEAQ (R11)(R8*1), R12
	LEAQ (R12)(R8*1), R13
	LOAD(DI, Y0, Y1)
	LOAD(R9, Y2, Y3)
	LOAD(R10, Y4, Y5)
	LOAD(R11, Y6, Y7)
	LOAD(R12, Y8, Y9)
	LOAD(R13, Y10, Y11)

loop:
	VMOVUPS (DX), Y12
	VMOVUPS 32(DX), Y13
	STEP(0, Y0, Y1)
	STEP(4, Y2, Y3)
	STEP(8, Y4, Y5)
	STEP(12, Y6, Y7)
	STEP(16, Y8, Y9)
	STEP(20, Y10, Y11)
	ADDQ $24, SI
	ADDQ $64, DX
	DECQ CX
	JNZ  loop

	STORE(DI, Y0, Y1)
	STORE(R9, Y2, Y3)
	STORE(R10, Y4, Y5)
	STORE(R11, Y6, Y7)
	STORE(R12, Y8, Y9)
	STORE(R13, Y10, Y11)
	VZEROUPPER
	RET

// func addScaledAVX2(out, in *float32, n int, factor float32)
// n must be a multiple of 8 and not 0.
TEXT ·addScaledAVX2(SB), NOSPLIT, $0-28
	MOVQ         out+0(FP), DI
	MOVQ         in+8(FP), SI
	MOVQ         n+16(FP), CX
	VBROADCASTSS factor+24(FP), Y0

loop:
	VMOVUPS     (DI), Y1
	VFMADD231PS (SI), Y0, Y1
	VMOVUPS     Y1, (DI)
	ADDQ        $32, SI
	ADDQ        $32, DI
	SUBQ        $8, CX
	JNZ         loop
	VZEROUPPER
	RET
