#include "textflag.h"

#define STEP(lane, v0, v1, v2, v3) \
	VDUP  lane, V6.S4         \
	VFMLA V0.S4, V6.S4, v0    \
	VFMLA V1.S4, V6.S4, v1    \
	VFMLA V2.S4, V6.S4, v2    \
	VFMLA V3.S4, V6.S4, v3

// func kernelNEON(k int, a, b, c *float32, stride int)
// c += a*b for a block of 6 x 16; V8-V31 hold the block.
TEXT ·kernelNEON(SB), NOSPLIT, $0-40
	MOVD k+0(FP), R0
	MOVD a+8(FP), R1
	MOVD b+16(FP), R2
	MOVD c+24(FP), R3
	MOVD stride+32(FP), R4
	LSL  $2, R4
	ADD  R4, R3, R5
	ADD  R4, R5, R6
	ADD  R4, R6, R7
	ADD  R4, R7, R8
	ADD  R4, R8, R9
	VLD1 (R3), [V8.S4, V9.S4, V10.S4, V11.S4]
	VLD1 (R5), [V12.S4, V13.S4, V14.S4, V15.S4]
	VLD1 (R6), [V16.S4, V17.S4, V18.S4, V19.S4]
	VLD1 (R7), [V20.S4, V21.S4, V22.S4, V23.S4]
	VLD1 (R8), [V24.S4, V25.S4, V26.S4, V27.S4]
	VLD1 (R9), [V28.S4, V29.S4, V30.S4, V31.S4]

loop:
	VLD1.P 64(R2), [V0.S4, V1.S4, V2.S4, V3.S4]
	VLD1.P 16(R1), [V4.S4]
	VLD1.P 8(R1), [V5.S2]
	STEP(V4.S[0], V8.S4, V9.S4, V10.S4, V11.S4)
	STEP(V4.S[1], V12.S4, V13.S4, V14.S4, V15.S4)
	STEP(V4.S[2], V16.S4, V17.S4, V18.S4, V19.S4)
	STEP(V4.S[3], V20.S4, V21.S4, V22.S4, V23.S4)
	STEP(V5.S[0], V24.S4, V25.S4, V26.S4, V27.S4)
	STEP(V5.S[1], V28.S4, V29.S4, V30.S4, V31.S4)
	SUBS   $1, R0
	BNE    loop

	VST1 [V8.S4, V9.S4, V10.S4, V11.S4], (R3)
	VST1 [V12.S4, V13.S4, V14.S4, V15.S4], (R5)
	VST1 [V16.S4, V17.S4, V18.S4, V19.S4], (R6)
	VST1 [V20.S4, V21.S4, V22.S4, V23.S4], (R7)
	VST1 [V24.S4, V25.S4, V26.S4, V27.S4], (R8)
	VST1 [V28.S4, V29.S4, V30.S4, V31.S4], (R9)
	RET

// func addScaledNEON(out, in *float32, n int, factor float32)
// n must be a multiple of 4 and not 0.
TEXT ·addScaledNEON(SB), NOSPLIT, $0-28
	MOVD  out+0(FP), R0
	MOVD  in+8(FP), R1
	MOVD  n+16(FP), R2
	MOVWU factor+24(FP), R3
	VDUP  R3, V0.S4

loop:
	VLD1   (R0), [V1.S4]
	VLD1.P 16(R1), [V2.S4]
	VFMLA  V2.S4, V0.S4, V1.S4
	VST1.P [V1.S4], 16(R0)
	SUBS   $4, R2
	BNE    loop
	RET
