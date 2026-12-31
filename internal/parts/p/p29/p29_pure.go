//go:build !arm64 && !amd64

package p29

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p28"
	"math"
	"unsafe"
)

func Fn1113(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var be, b, bf, bg, bh, K, bi, L, l, bj, N, O, bk, P, Q, bl int32
	var bm, R, S, T, bn, U, n, d, bo, bp, bq, V, o, e, br, bs int32
	var W, bt, X, bu, bv, bw, bx, s, by, bz, bA, bB, bC, Y, t, Z int32
	var bD, aa, u, bE, h, v, ab, bF, bG, bH, ac, ad, ae, w, af, bI int32
	var f, ag, ah, i, p, ai, aj, ak, al, am, bJ, g, bK, an, ao, ap int32
	var aq, x, ar, y, bL, j, as, at, au, z, av, aw, bM, bN, A, bO int32
	var B, C, bP, k, ax, ay, az, D, aA, aB, bQ, bR, bS, E, aC, aD int32
	var F, bT, aE, aF, q, aG, aH, aI, r, aJ, aK, aL, bU, bV, aM, aN int32
	var G, bW, c, aO, aP, bX, bY, bZ, aQ, aR, aS, H, aT, aU, I, aV int32
	var J, aW, aX, b0, b1, b2, aY, aZ int32
	var b3, b4, b5, a0, b6, a1, a2, b7, a3, b8, b9, ca, cb, cc, cd, ce int64
	var cf, cg, ch, ci, cj, ck, a4, a5, a6, a7, cl, cm, cn, co, cp, cq int64
	var cr, cs, ct, cu, cv, cw, cx, cy, a8, a9, cz, ba, bb, bc, bd, cA int64
	var cB, cC, cD int64
	be = m.G0
	b = be - 320
	m.G0 = b
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+87)))
	if bg&16 != 0 {
		goto n
	}
	bh = m.G6
	K = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < K {
		goto o
	}
	bi = m.G6
	*(*int32)(unsafe.Add(a, uint32(bi))) = K + 1
o:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < L {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = L + 1
p:
	l = m.Env.Malloc(m, int32(8))
	a = m.M
	if l == 0 {
		goto q
	}
	bj = m.G6
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(l))) = l1
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+292)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = l
	O = 1
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+264)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = O
	bk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bk + 526372
f:
	T = b + 264
	bn = m.G1
	Fn1145(m, b+192, T, bn+67235, 20)
	a = m.M
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a0
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	U = *(*int32)(unsafe.Add(a, uint32(b)+208))
	n = *(*int32)(unsafe.Add(a, uint32(b)+212))
	d = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn1146(m, b+16, l1)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bp != 0 {
		goto r
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a2
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0))) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a2
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b7
b:
	if U == 0 {
		goto a
	}
	if n == 0 {
		goto s
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if aX == 0 {
		goto t
	}
	m.T0[aX].(func(*base.Module, int32))(m, n)
	a = m.M
t:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if b0 == 0 {
		goto a
	}
	m.Env.Free(m, n)
	a = m.M
a:
	m.G0 = b + 320
	return
c:
	I = m.G1
	Fn1145(m, b+256, b+152, I+67281, 29)
	a = m.M
	ba = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	cA = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	aV = I + 518204
	J = 3
	aW = b + 16
	Fn1149(m, l0+8, I+67331, 15, aV, J, aV, J, aW, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn1150(m, aW)
	a = m.M
	goto a
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if 1 < uint32(aQ) {
		goto u
	}
	if aQ == 0 {
		goto c
	}
	Fn507(m, b+224|4)
	a = m.M
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l1
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bZ
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+260))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a9
	*(*int64)(unsafe.Add(a, uint32(l0))) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a9
	cz = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cz
	goto a
w:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn2746(m, bY, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cy
	G = m.G1
	bW = m.G0
	c = bW - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 475794
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G + 492608
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 224
	aO = m.G2
	a8 = 32
	aP = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(aO+28)<<(uint(a8)%64) | base.I64_extend_i32_u(c+aP)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(aO+aP)<<(uint(a8)%64) | base.I64_extend_i32_u(c)
	bX = m.G1
	Fn217(m, bX+3518, c+16, G+523668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < P {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = P + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	Q = m.Env.PyUnicode_AsUTF8AndSize(m, l1, b+128)
	a = m.M
	if Q != 0 {
		goto v
	}
	Fn239(m, b+24)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1
	bl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bl
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = b5
	bm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bm
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	goto f
r:
	bq = m.G1
	Fn1145(m, T, b+24, bq+67255, 26)
	a = m.M
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a3
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	V = *(*int32)(unsafe.Add(a, uint32(b)+280))
	o = *(*int32)(unsafe.Add(a, uint32(b)+284))
	e = *(*int32)(unsafe.Add(a, uint32(b)+288))
	br = *(*int32)(unsafe.Add(a, uint32(b)+292))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(bs)+84))
	if W&33554432 != 0 {
		goto B
	}
	bt = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < X {
		goto C
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = X + 1
C:
	bv = m.G5
	Fn274(m, b+152, l1, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 1
	goto c
B:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bw == 0 {
		goto D
	}
	if W&268435456 != 0 {
		goto E
	}
	bx = m.Env.PySequence_Check(m, l1)
	a = m.M
	if bx != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 15
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = s + 202308
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = s + 202323
	by = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b + 308
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b + 300
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 319
	if by != 2 {
		goto G
	}
	bz = m.G1
	Y = bz + 604720
H:
	t = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = Z + 1
I:
	Fn274(m, b+152, l1, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 1
	goto c
J:
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[1])))
	if 0 < bV {
		goto K
	}
	Fn224(m, e)
	a = m.M
	goto b
D:
	r = m.Env.Malloc(m, int32(8))
	a = m.M
	if r == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 45
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ + 49885
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+180)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = r
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aJ + 493408
	goto c
E:
	q = m.Env.Malloc(m, int32(8))
	a = m.M
	if q == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 33
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG + 62040
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+180)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = q
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aG + 493472
	goto c
F:
	Fn368(m, b+16, l1)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aa != 0 {
		goto L
	}
	u = bD
M:
	if aa == 0 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bE == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if v == 0 {
		goto N
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if ab == 0 {
		goto O
	}
	m.T0[ab].(func(*base.Module, int32))(m, v)
	a = m.M
O:
	bF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bF == 0 {
		goto d
	}
	m.Env.Free(m, v)
	a = m.M
d:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae
	if uint32(u) < 2 {
		goto i
	}
	Fn1147(m, b+8, b+16, u)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w == -1 {
		goto i
	}
	if w != 0 {
		goto y
	}
	af = m.G1
	Fn217(m, af+201954, 35, af+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bA = m.G1
	Fn446(m, b+16, bA+604716, b+224)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bB != 0 {
		goto z
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Y = bC
	goto H
L:
	u = 0
	goto M
N:
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[1])))
	if !(0 < bH) {
		Fn224(m, h)
		a = m.M
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto d
i:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cc
	Fn406(m, b+16, l1)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bI == 1 {
		cd = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = cd
		ce = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = ce
		cf = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = cf
		cg = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = cg
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = 1
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ag = 4
	ah = b + 224 | ag
	i = b + 256 | ag
	p = b + 192
g:
	Fn297(m, b+184, f)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if ai == 2 {
		goto P
	}
	if ai&1 == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 1
	ch = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ck
h:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto e
R:
	x = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if uint32(x) < 2 {
		goto S
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if ar != x {
		A = ar
		goto j
	}
	y = b + 224
	bL = m.G0
	j = bL - 16
	m.G0 = j
	as = *(*int32)(unsafe.Add(a, uint32(y)+28))
	if uint32(as) < 2 {
		au = as
		goto T
	}
	at = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if at < 0 {
		goto U
	}
	au = at
T:
	Fn1147(m, j+8, y, int32(1)<<(uint(32-base.I32_clz(au))%32))
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if z == -1 {
		goto V
	}
	if z != 0 {
		goto W
	}
	av = m.G1
	Fn296(m, av+201954, 17, av+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	g = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn1146(m, b+256, g)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bK != 1 {
		goto R
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 1
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto h
P:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = a7
	al = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = al
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a7
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a6
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = a5
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = a4
	if V == al {
		goto b
	}
	if o == 0 {
		goto J
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am == 0 {
		goto X
	}
	m.T0[am].(func(*base.Module, int32))(m, o)
	a = m.M
X:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bJ == 0 {
		goto b
	}
	m.Env.Free(m, o)
	a = m.M
	goto b
l:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto g
S:
	if x != 1 {
		E = b + 252
		aC = 0
		aD = ah
		goto m
	}
	C = b + 224
	bP = m.G0
	k = bP - 16
	m.G0 = k
	ax = *(*int32)(unsafe.Add(a, uint32(C)+28))
	if uint32(ax) < 2 {
		az = ax
		goto Y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if ay < 0 {
		goto Z
	}
	az = ay
Y:
	Fn1147(m, k+8, C, int32(1)<<(uint(32-base.I32_clz(az))%32))
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if D == -1 {
		goto aa
	}
	if D != 0 {
		goto ab
	}
	aA = m.G1
	Fn296(m, aA+201954, 17, aA+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+232))
	B = bO + A*24
	cp = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(B))) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = A + 1
	goto l
ac:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+228))
	A = bN
	goto j
W:
	bM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn194(m, z, bM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aw = m.G1
	Fn191(m, aw+201954, 17, aw+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.G0 = j + 16
	goto ac
m:
	F = aD + aC*24
	cs = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(F))) = cu
	bT = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bT + 1
	goto l
ad:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+228))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+232))
	E = ah
	aC = bR
	aD = bS
	goto m
ab:
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn194(m, D, bQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	aB = m.G1
	Fn191(m, aB+201954, 17, aB+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	m.G0 = k + 16
	goto ad
K:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
u:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+232))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if aS == 0 {
		goto ae
	}
	H = aR
	aT = aS
af:
	Fn507(m, H)
	a = m.M
	aU = aT + -1
	if aU != 0 {
		H = H + 24
		aT = aU
		goto af
	}
ae:
	m.Env.Free(m, aR)
	a = m.M
	goto c
s:
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[1])))
	if !(0 < b2) {
		Fn224(m, d)
		a = m.M
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn1294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b4, b, b5, af, aE, b6, b7, b8, b9, ca, c, aF, d, cb, cc, cd int32
	var aG, ce, aH, H, cf, ag, ah, I, J, K, cg, aI, aJ, aK, ch, aL int32
	var aM, aN, ci, p, cj, aO, aP, ck, L, N, O, aQ, aR, cl, cm, aS int32
	var aT, aU, cn, aV, ai, y, aW, co, aX, cp, cq, cr, aY, cs, P, Q int32
	var R, aZ, a0, ct, cu, a1, a2, cv, cw, a3, a4, cx, cy, k, aj, a5 int32
	var a6, a7, a8, ak, S, cz, cA, T, a9, cB, t, al, ba, am, bb, cC int32
	var bc, an, ao, cD, cE, cF, cG, cH, ap, u, bd, aq, be, bf, v, cI int32
	var cJ, bg, bh, w, U, V, cK, x, cL, bi, cM, cN, cO, cP, cQ, cR int32
	var cS, bj, cT, cU, cV, cW, cX, cY, bk, bl, cZ, l, bm, W, X, q int32
	var bn, ar, Y, o, bo, as, c0, c1, c2, at, bp, bq, c3, E, c4, br int32
	var au, r, n, av, c5, Z, bs, aa, c6, c7, c8, c9, da, bt, db, bu int32
	var g, dc, bv, bw, bx, ab, by, bz, dd, bA, bB, z, de, df, ac, dg int32
	var bC, bD, bE, aw, F, dh, h, ax, di, dj, dk, ay, dl, dm, dn, az int32
	var do, dp, dq, A, dr, bF, G, ad, ds, dt, du, dv, dw, ae, bG, dx int32
	var bH, i, dy, bI, bJ, dz, aA, dA, bK, aB, bL, bM, dB, s, dC, dD int32
	var bN, bO, aC, bP, bQ, bR, bS, bT, B, C, bU, bV, bW, bX, dE, dF int32
	var dG, j, f, e, bY, dH, D, dI, bZ, dJ, dK, dL, aD, b0, dM int32
	var b1, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1 int64
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh int64
	var ei, ej, b2, ek, el, em, b3, en, eo, ep, eq, er, es, et, eu, ev int64
	var ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL int64
	var eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1 int64
	var e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd int64
	b4 = m.G0
	b = b4 - 512
	m.G0 = b
	b5 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[1])))
	if af <= -1 {
		goto A
	}
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[1]))) = af + 1
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[2]))))
	if b6 == 0 {
		goto B
	}
	Fn186(m)
	a = m.M
B:
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b1
	b7 = m.G1
	Fn249(m, b+440, b7+496980, l1, l2, l3, b+8, 4)
	a = m.M
	dN = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if dN != 1 {
		goto C
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+472))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+468))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+464))
	j = ca
	f = b9
	e = b8
a:
	if j != 1 {
		goto D
	}
	if f != 0 {
		goto E
	}
	m.Env.PyErr_SetRaisedException(m, e)
	a = m.M
F:
	aD = 0
k:
	b0 = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[1]))) = dM + -1
	m.G0 = b + 512
	return aD
d:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+432))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+428))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+424))
	j = dG
	f = dF
	e = dE
	goto a
b:
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bW {
		goto d
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bX
	if bX != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto d
e:
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		goto l
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	if bV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	if B == 0 {
		aD = C
		goto k
	}
	goto d
m:
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	B = bR
	C = bS
	goto e
g:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto n
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	if bO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aC = base.B2i32(G == 0)
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bP {
		B = aC
		C = G
		goto e
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bQ
	if bQ != 0 {
		B = aC
		C = G
		goto e
	}
	bR = aC
	bS = G
	bT = l
	goto m
G:
	Fn193(m, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn193(m, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	dD = m.G1
	Fn167(m, dD+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bM = m.G1
	dB = m.G0
	s = dB - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bM + 202213
	dC = 1
	*(*uint16)(unsafe.Add(a, uint32(s)+28)) = uint16(dC)
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = bM + 523636
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = s + 12
	Fn2771(m, s+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	dz = m.G0
	aA = dz - 16
	m.G0 = aA
	if af != -1 {
		goto L
	}
	dA = m.G2
	bK = 8
	aB = m.G1
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = base.I64_extend_i32_u(dA+bK)<<32 | base.I64_extend_i32_u(aB+525684)
	Fn217(m, aB+3861, aA+bK, aB+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == 0 {
		goto K
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aF + 1
M:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d == 0 {
		goto N
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+87)))
	if cc&2 != 0 {
		goto O
	}
	cd = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < aG {
		goto P
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = aG + 1
P:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aH + 1
Q:
	H = m.Env.Malloc(m, int32(8))
	a = m.M
	if H == 0 {
		goto J
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(H))) = d
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+468)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+440)) = uint8(ag)
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ah + 526372
	Fn265(m, b+32, ah+53114, 11, b+440)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	K = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cg = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[1])))
	if ag < cg {
		goto R
	}
	Fn224(m, c)
	a = m.M
	j = K
	f = J
	e = I
	goto a
o:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aW == 0 {
		goto S
	}
	Fn310(m, b+440, aW)
	a = m.M
	co = int32(*(*uint8)(unsafe.Add(a, uint32(b)+440)))
	if co != 0 {
		goto T
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+441)))
	*(*uint8)(unsafe.Add(a, uint32(b)+105)) = uint8(aX)
	cp = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(cp)
	cq = m.G31
	cr = m.G19
	if aX != 0 {
		goto U
	}
	aY = cq
V:
	a3 = aY
W:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a4 + 1
X:
	cx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b + 264
	Fn1295(m, b+336, b+308)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if cy == -2 {
		goto Y
	}
	k = m.Env.Malloc(m, int32(224))
	a = m.M
	if k != 0 {
		goto Z
	}
	Fn194(m, 8, 224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	aU = 6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cn = m.G1
	aV = cn + 43019
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	ai = aU
	y = aV
	goto o
ab:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dR
	ck = m.G1
	Fn265(m, b+72, ck+53125, 10, b+336)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+96))
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto p
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[1])))
	if 0 < cm {
		goto ac
	}
	Fn224(m, c)
	a = m.M
	j = O
	f = N
	e = L
	goto a
R:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		j = K
		f = J
		e = I
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		j = K
		f = J
		e = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = K
	f = J
	e = I
	goto a
N:
	aN = m.G1
	ci = m.G0
	p = ci - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aN + 202213
	cj = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+28)) = uint16(cj)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = aN + 523636
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 12
	Fn2771(m, p+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aI + 1
ad:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	aK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aK == aJ {
		goto aa
	}
	Fn311(m, b+440, aK)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if ch != 0 {
		goto ab
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+448))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(b)+444))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ai = aL
	y = aM
	goto o
ac:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		j = O
		f = N
		e = L
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		j = O
		f = N
		e = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = O
	f = N
	e = L
	goto a
S:
	cv = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(cv)
	cw = m.G31
	a3 = cw
	goto W
T:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dV
	cs = m.G1
	Fn265(m, b+112, cs+53135, 10, b+336)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+132))
	R = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto q
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[1])))
	if 0 < cu {
		goto ae
	}
	Fn224(m, c)
	a = m.M
	j = R
	f = Q
	e = P
	goto a
U:
	aY = cr
	goto V
ae:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		j = R
		f = Q
		e = P
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		j = R
		f = Q
		e = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = R
	f = Q
	e = P
	goto a
c:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if ec != 1 {
		goto af
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = eg
	Fn978(m, b+324)
	a = m.M
	v = b + 148
	eh = *(*int64)(unsafe.Add(a, uint32(b)+212))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+204))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ej
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(v))) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b2
	ek = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = el
	em = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = em
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[1])))
	if cJ <= 0 {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
Z:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(k))) = d2
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 4
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+316))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+308))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d4
	a8 = k
	ak = 56
	S = a7
ag:
	Fn1295(m, b+440, b+392)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(b)+484))
	if cz == -2 {
		goto ah
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if S != cA {
		ap = a8
		goto s
	}
	T = b + 324
	a9 = 1
	cB = m.G0
	t = cB - 16
	m.G0 = t
	al = a9 + S
	if uint32(a9) <= uint32(al) {
		goto ai
	}
	ba = 0
	Fn257(m, ba, ba)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = 34359738368
	aj = *(*int32)(unsafe.Add(a, uint32(b)+308))
	a5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a5 {
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = a6
	if a6 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto c
ah:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+392))
	be = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < be {
		goto c
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bf
	if bf != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto c
s:
	u = ap + ak
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(u))) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = eb
	bd = S + 1
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bd
	a8 = ap
	ak = ak + 56
	S = bd
	goto ag
aj:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+328))
	ap = cH
	goto s
ai:
	am = 4
	bb = *(*int32)(unsafe.Add(a, uint32(T)))
	cC = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bc = bb << 1
	if uint32(al) < uint32(bc) {
		goto ak
	}
	an = al
al:
	if uint32(an) < uint32(am) {
		goto am
	}
	ao = an
an:
	Fn259(m, t+am, bb, cC, ao, 8, 56)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if cD != 1 {
		goto ao
	}
	cE = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn257(m, cE, cF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	an = bc
	goto al
am:
	ao = am
	goto an
ao:
	cG = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(T))) = ao
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = cG
	m.G0 = t + 16
	goto aj
ap:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+225)))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = w
	l = m.Env.PyList_New(m, w)
	a = m.M
	if l == 0 {
		goto I
	}
	bm = w * 56
	W = U + bm
	if w == 0 {
		au = U
		goto t
	}
	X = b + 344
	q = b + 448
	bn = 0
	ar = bn
	Y = bn
	o = U
	bo = bm
aq:
	er = *(*int64)(unsafe.Add(a, uint32(o)+48))
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = er
	es = *(*int64)(unsafe.Add(a, uint32(o)+40))
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = es
	et = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(q))) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = Y
	Fn1296(m, b+336, q)
	a = m.M
	as = o + 56
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if c0 != 1 {
		goto ar
	}
	ey = *(*int64)(unsafe.Add(a, uint32(X)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(X)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eB
	ab = as
as:
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < by {
		goto u
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bz
	if bz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	dd = base.I32_div_u_s(W-ab, int32(56))
	bA = 1
	if W == ab {
		aw = bA
		goto v
	}
	bB = dd
	z = ab + 44
at:
	Fn979(m, z+-44)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(z)))
	if de == -1 {
		goto au
	}
	Fn980(m, z)
	a = m.M
au:
	df = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(z+-4)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[1])))
	if 0 < dg {
		goto av
	}
	Fn224(m, ac)
	a = m.M
h:
	bE = bB + -1
	if bE != 0 {
		bB = bE
		z = z + 56
		goto at
	}
	aw = bA
v:
	if base.I32_wrap_i64(b3) == 0 {
		goto aw
	}
	m.Env.Free(m, U)
	a = m.M
aw:
	if aw == 0 {
		goto ax
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e2
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F <= 1073741823 {
		goto ay
	}
	B = 1
	C = F
	goto e
az:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
r:
	Fn224(m, c)
	a = m.M
	goto b
af:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+324))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b3
	w = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = w
	U = *(*int32)(unsafe.Add(a, uint32(b)+148))
	V = b + 224
	cK = m.G0
	x = cK - 16
	m.G0 = x
	switch ai + -4 {
	case 0:
		goto aA
	default:
	case 2:
		goto aB
	}
w:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	cS = m.G2
	bj = 8
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = base.I64_extend_i32_u(cS+bj)<<32 | base.I64_extend_i32_u(x)
	cT = m.G1
	Fn807(m, b+232, cT+3084, x+bj)
	a = m.M
	cU = 1
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(cU)
i:
	m.G0 = x + 16
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+224)))
	if cW != 1 {
		goto ap
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eq
	cX = m.G1
	Fn978(m, b+144)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[1])))
	if 0 < cY {
		goto az
	}
	goto r
aC:
	cV = 512
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(cV)
	goto i
aD:
	cQ = *(*int32)(unsafe.Add(a, uint32(y)))
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(bi))))
	if cQ^1769108595|(cR^26478) == 0 {
		goto aC
	}
	goto w
aA:
	cO = *(*int32)(unsafe.Add(a, uint32(y)))
	if cO != 1852797802 {
		goto w
	}
	cP = 256
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(cP)
	goto i
aB:
	cL = *(*int32)(unsafe.Add(a, uint32(y)))
	bi = y + 4
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(bi))))
	if cL^1752463728|(cM^28271) != 0 {
		goto aD
	}
	cN = 0
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(cN)
	goto i
x:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eY
	ab = bx
	goto as
aE:
	bx = n + 56
	goto x
j:
	aw = 0
	goto v
t:
	if au == W {
		goto j
	}
	r = b + 344
	n = au
aF:
	eC = *(*int64)(unsafe.Add(a, uint32(n)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(n)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eI
	av = n + 56
	Fn1296(m, b+336, b+440)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if c5 != 1 {
		goto aG
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eM
	bx = av
	goto x
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = at
	if w == at {
		goto j
	}
	bq = m.G1
	c3 = m.G0
	E = c3 - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = b + 392
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = b + 308
	c4 = m.G1
	br = c4 + 595048
	Fn781(m, 0, E+8, br, E+12, br, bq+201971, 205, bq+494320)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	c1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	*(*int32)(unsafe.Add(a, uint32(c1+ar))) = c2
	if w+-1 == Y {
		au = as
		goto t
	}
	at = Y + 1
	bp = bo + -56
	if bp != 0 {
		ar = ar + 4
		Y = at
		o = as
		bo = bp
		goto aq
	}
	goto aH
aG:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+340))
	bs = m.Env.PyList_Append(m, l, Z)
	a = m.M
	if -1 < bs {
		goto y
	}
	aa = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if aa == 0 {
		goto aI
	}
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[3])))
	if c8 == 2 {
		goto aJ
	}
	Fn187(m, b+511)
	a = m.M
aJ:
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[4])))
	if c7 == da {
		goto H
	}
	bt = 0
	db = m.G0
	bu = 48
	g = db - bu
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(bt)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(bt)
	dc = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(dc)
	Fn3039(m, g+36, g+47)
	a = m.M
	eN = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = eQ
	m.G0 = g + bu
	eR = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eU
y:
	bv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bv {
		goto z
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bw
	if bw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
z:
	if bs < 0 {
		goto aE
	}
	if av != W {
		n = av
		goto aF
	}
	goto j
aI:
	Fn189(m, b+264)
	a = m.M
	goto y
av:
	bC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bC {
		goto h
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bD
	if bD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto h
ay:
	bI = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
	bJ = 1
	if bI != 0 {
		B = bJ
		C = F
		goto e
	}
	bR = bJ
	bS = F
	bT = c
	goto m
ax:
	dh = m.G0
	h = dh - 16
	m.G0 = h
	switch cZ & 255 {
	default:
	case 1:
		goto aK
	case 2:
		goto aL
	}
	ax = m.G1
	e3 = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = e3
	di = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(h))) = h + 15
	if di != 2 {
		goto aM
	}
	A = ax + 506796
f:
	dr = *(*int32)(unsafe.Add(a, uint32(A)))
	m.G0 = h + 16
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = c
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bF
	G = m.Env.PyObject_Vectorcall(m, l0, b+340, int32(-2147483644), bF)
	a = m.M
	if G != 0 {
		goto g
	}
	ad = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if ad == 0 {
		goto aN
	}
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	du = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[3])))
	if du == 2 {
		goto aO
	}
	Fn187(m, b+511)
	a = m.M
aO:
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[4])))
	if dt == dw {
		goto G
	}
	ae = b + 448
	bG = 0
	dx = m.G0
	bH = 48
	i = dx - bH
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(bG)
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(bG)
	dy = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+47)) = uint8(dy)
	Fn3039(m, i+36, i+47)
	a = m.M
	e6 = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(ae))) = e9
	m.G0 = i + bH
	fa = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fd
	goto g
aL:
	az = m.G1
	e5 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = e5
	do = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(h))) = h + 15
	if do != 2 {
		goto aP
	}
	A = az + 506780
	goto f
aK:
	ay = m.G1
	e4 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = e4
	dl = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(h))) = h + 15
	if dl != 2 {
		goto aQ
	}
	A = ay + 506764
	goto f
aM:
	dj = m.G1
	dk = Fn272(m, dj+506792, h)
	a = m.M
	A = dk
	goto f
aQ:
	dm = m.G1
	dn = Fn272(m, dm+506760, h)
	a = m.M
	A = dn
	goto f
aP:
	dp = m.G1
	dq = Fn272(m, dp+506776, h)
	a = m.M
	A = dq
	goto f
aN:
	Fn189(m, b+408)
	a = m.M
	goto g
L:
	bL = m.G1
	Fn217(m, bL+205296, 125, bL+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if B != 0 {
		goto d
	}
	aD = C
	goto k
E:
	dK = *(*int32)(unsafe.Add(a, uint32(e+4)))
	dL = *(*int32)(unsafe.Add(a, uint32(e+12)))
	Fn190(m, f, dK, dL)
	a = m.M
	goto F
D:
	bY = m.G1
	dH = m.G0
	D = dH - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(D))) = bY + 205095
	dI = m.G2
	bZ = 8
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = base.I64_extend_i32_u(dI+bZ)<<32 | base.I64_extend_i32_u(D)
	dJ = m.G1
	Fn217(m, dJ+3861, D+bZ, bY+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1430(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var an, a, d, e, j, k, l, ao, ap, aq, ar, as, at, n, au, av int32
	var aw, o, ax, ay, az, p, aA, aB, aC, aD, aE, aF, q, aG, aH, aI int32
	var r, aJ, aK, aL, s, aM, aN, aO, t, aP, aQ, aR, u, aS, aT, aU int32
	var v, aV, aW, aX, w, aY, aZ, a0, x, a1, a2, a3, y, a4, a5, a6 int32
	var z, a7, a8, a9, ba, bb, bc, A, bd, be, bf, B, bg, bh, bi, C int32
	var bj, bk, bl, D, bm, bn, bo, E, bp, bq, br, F, bs, bt, bu, G int32
	var bv, bw, bx, H, by, bz, bA, I, bB, bC, bD, bE, bF, bG, J, bH int32
	var bI, bJ, K, bK, bL, bM, L, bN, bO, bP, f, bQ, bR, bS, g, bT int32
	var bU, bV, N, bW, bX, bY, O, bZ, b0, b1, b2, b3, b4, P, b5, b6 int32
	var b7, Q, b8, b9, ca, R, cb, cc, cd, S, ce, cf, cg, ch, ci, cj int32
	var T, ck, cl, cm, U, cn, co, cp, V, cq, cr, cs, W, ct, cu, cv int32
	var cw, cx, cy, X, cz, cA, cB, Y, cC, cD, cE, Z, cF, cG, cH, aa int32
	var cI, cJ, cK, cL, cM, cN, ab, cO, cP, cQ, ac, cR, cS, cT, ad, cU int32
	var cV, cW, ae, cX, cY, cZ, af, c0, c1, c2, ag, c3, c4, c5, c6, c7 int32
	var c8, ah, c9, da, db, ai, dc, dd, de, h, df, dg, dh, aj, di, dj int32
	var dk, ak, dl, dm, dn, i, do, dp, dq, al, dr, ds, dt, am, du, dv int32
	var dw, c int32
	an = m.G0
	a = an - 16
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = d + 8
	j = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if 2 < j {
		k = j + -3
	} else {
		k = 44
	}
	switch k {
	default:
		l = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + l
		ao = m.G2
		ap = m.G1
		aq = Fn949(m, l1, ap+67186, 9, a+l, ao+169)
		b = m.M
		c = aq
	case 1:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + 16
		ar = m.G2
		as = m.G1
		at = Fn949(m, l1, as+67131, 5, a+12, ar+170)
		b = m.M
		c = at
	case 2:
		n = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + n
		au = m.G2
		av = m.G1
		aw = Fn949(m, l1, av+67136, 11, a+n, au+171)
		b = m.M
		c = aw
	case 3:
		o = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + o
		ax = m.G2
		ay = m.G1
		az = Fn949(m, l1, ay+67035, 8, a+o, ax+172)
		b = m.M
		c = az
	case 4:
		p = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + p
		aA = m.G2
		aB = m.G1
		aC = Fn949(m, l1, aB+43237, 5, a+p, aA+173)
		b = m.M
		c = aC
	case 5:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + 16
		aD = m.G2
		aE = m.G1
		aF = Fn949(m, l1, aE+67862, 11, a+12, aD+174)
		b = m.M
		c = aF
	case 6:
		q = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + q
		aG = m.G2
		aH = m.G1
		aI = Fn949(m, l1, aH+67873, 13, a+q, aG+175)
		b = m.M
		c = aI
	case 7:
		r = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + r
		aJ = m.G2
		aK = m.G1
		aL = Fn949(m, l1, aK+67099, 9, a+r, aJ+176)
		b = m.M
		c = aL
	case 8:
		s = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + s
		aM = m.G2
		aN = m.G1
		aO = Fn949(m, l1, aN+42112, 10, a+s, aM+177)
		b = m.M
		c = aO
	case 9:
		t = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + t
		aP = m.G2
		aQ = m.G1
		aR = Fn949(m, l1, aQ+67051, 3, a+t, aP+178)
		b = m.M
		c = aR
	case 10:
		u = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + u
		aS = m.G2
		aT = m.G1
		aU = Fn949(m, l1, aT+67886, 14, a+u, aS+179)
		b = m.M
		c = aU
	case 11:
		v = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + v
		aV = m.G2
		aW = m.G1
		aX = Fn949(m, l1, aW+67043, 3, a+v, aV+180)
		b = m.M
		c = aX
	case 12:
		w = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + w
		aY = m.G2
		aZ = m.G1
		a0 = Fn949(m, l1, aZ+67900, 14, a+w, aY+181)
		b = m.M
		c = a0
	case 13:
		x = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + x
		a1 = m.G2
		a2 = m.G1
		a3 = Fn949(m, l1, a2+59390, 4, a+x, a1+182)
		b = m.M
		c = a3
	case 14:
		y = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + y
		a4 = m.G2
		a5 = m.G1
		a6 = Fn949(m, l1, a5+67046, 5, a+y, a4+183)
		b = m.M
		c = a6
	case 15:
		z = 16
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + z
		a7 = m.G2
		a8 = m.G1
		a9 = Fn949(m, l1, a8+67914, z, a+12, a7+184)
		b = m.M
		c = a9
	case 16:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + 16
		ba = m.G2
		bb = m.G1
		bc = Fn949(m, l1, bb+202851, 7, a+12, ba+185)
		b = m.M
		c = bc
	case 17:
		A = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + A
		bd = m.G2
		be = m.G1
		bf = Fn949(m, l1, be+43641, 8, a+A, bd+186)
		b = m.M
		c = bf
	case 18:
		B = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + B
		bg = m.G2
		bh = m.G1
		bi = Fn949(m, l1, bh+42336, 4, a+B, bg+187)
		b = m.M
		c = bi
	case 19:
		C = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + C
		bj = m.G2
		bk = m.G1
		bl = Fn949(m, l1, bk+42384, 5, a+C, bj+188)
		b = m.M
		c = bl
	case 20:
		D = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + D
		bm = m.G2
		bn = m.G1
		bo = Fn949(m, l1, bn+42023, 3, a+D, bm+189)
		b = m.M
		c = bo
	case 21:
		E = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + E
		bp = m.G2
		bq = m.G1
		br = Fn949(m, l1, bq+40151, 5, a+E, bp+190)
		b = m.M
		c = br
	case 22:
		F = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + F
		bs = m.G2
		bt = m.G1
		bu = Fn949(m, l1, bt+67085, 4, a+F, bs+191)
		b = m.M
		c = bu
	case 23:
		G = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + G
		bv = m.G2
		bw = m.G1
		bx = Fn949(m, l1, bw+67089, 10, a+G, bv+192)
		b = m.M
		c = bx
	case 24:
		H = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + H
		by = m.G2
		bz = m.G1
		bA = Fn949(m, l1, bz+42012, 11, a+H, by+193)
		b = m.M
		c = bA
	case 25:
		I = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + I
		bB = m.G2
		bC = m.G1
		bD = Fn949(m, l1, bC+42036, 7, a+I, bB+194)
		b = m.M
		c = bD
	case 26:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
		bE = m.G2
		bF = m.G1
		bG = Fn949(m, l1, bF+473916, 4, a+12, bE+195)
		b = m.M
		c = bG
	case 27:
		J = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + J
		bH = m.G2
		bI = m.G1
		bJ = Fn949(m, l1, bI+67930, 14, a+J, bH+196)
		b = m.M
		c = bJ
	case 28:
		K = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + K
		bK = m.G2
		bL = m.G1
		bM = Fn949(m, l1, bL+67944, 13, a+K, bK+197)
		b = m.M
		c = bM
	case 29:
		L = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + L
		bN = m.G2
		bO = m.G1
		bP = Fn949(m, l1, bO+67957, 13, a+L, bN+198)
		b = m.M
		c = bP
	case 30:
		f = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + f
		bQ = m.G2
		bR = m.G1
		bS = Fn949(m, l1, bR+67009, f, a+f, bQ+199)
		b = m.M
		c = bS
	case 31:
		g = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + g
		bT = m.G2
		bU = m.G1
		bV = Fn949(m, l1, bU+67970, g, a+g, bT+200)
		b = m.M
		c = bV
	case 32:
		N = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + N
		bW = m.G2
		bX = m.G1
		bY = Fn949(m, l1, bX+461837, 7, a+N, bW+201)
		b = m.M
		c = bY
	case 33:
		O = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + O
		bZ = m.G2
		b0 = m.G1
		b1 = Fn949(m, l1, b0+67147, 15, a+O, bZ+202)
		b = m.M
		c = b1
	case 34:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
		b2 = m.G2
		b3 = m.G1
		b4 = Fn949(m, l1, b3+67162, 8, a+12, b2+203)
		b = m.M
		c = b4
	case 35:
		P = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + P
		b5 = m.G2
		b6 = m.G1
		b7 = Fn949(m, l1, b6+67982, 7, a+P, b5+204)
		b = m.M
		c = b7
	case 36:
		Q = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + Q
		b8 = m.G2
		b9 = m.G1
		ca = Fn949(m, l1, b9+67989, 7, a+Q, b8+205)
		b = m.M
		c = ca
	case 37:
		R = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + R
		cb = m.G2
		cc = m.G1
		cd = Fn949(m, l1, cc+67996, 9, a+R, cb+206)
		b = m.M
		c = cd
	case 38:
		S = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + S
		ce = m.G2
		cf = m.G1
		cg = Fn949(m, l1, cf+68005, 9, a+S, ce+207)
		b = m.M
		c = cg
	case 39:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
		ch = m.G2
		ci = m.G1
		cj = Fn949(m, l1, ci+225416, 3, a+12, ch+208)
		b = m.M
		c = cj
	case 40:
		T = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + T
		ck = m.G2
		cl = m.G1
		cm = Fn949(m, l1, cl+67054, 5, a+T, ck+209)
		b = m.M
		c = cm
	case 41:
		U = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + U
		cn = m.G2
		co = m.G1
		cp = Fn949(m, l1, co+68014, 16, a+U, cn+210)
		b = m.M
		c = cp
	case 42:
		V = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + V
		cq = m.G2
		cr = m.G1
		cs = Fn949(m, l1, cr+63326, 4, a+V, cq+211)
		b = m.M
		c = cs
	case 43:
		W = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + W
		ct = m.G2
		cu = m.G1
		cv = Fn949(m, l1, cu+64341, 4, a+W, ct+212)
		b = m.M
		c = cv
	case 44:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
		cw = m.G2
		cx = m.G1
		cy = Fn949(m, l1, cx+67059, 8, a+12, cw+213)
		b = m.M
		c = cy
	case 45:
		X = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + X
		cz = m.G2
		cA = m.G1
		cB = Fn949(m, l1, cA+67076, 9, a+X, cz+214)
		b = m.M
		c = cB
	case 46:
		Y = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + Y
		cC = m.G2
		cD = m.G1
		cE = Fn949(m, l1, cD+68030, 9, a+Y, cC+215)
		b = m.M
		c = cE
	case 47:
		Z = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + Z
		cF = m.G2
		cG = m.G1
		cH = Fn949(m, l1, cG+68039, 10, a+Z, cF+216)
		b = m.M
		c = cH
	case 48:
		aa = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + aa
		cI = m.G2
		cJ = m.G1
		cK = Fn949(m, l1, cJ+68049, 10, a+aa, cI+217)
		b = m.M
		c = cK
	case 49:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
		cL = m.G2
		cM = m.G1
		cN = Fn949(m, l1, cM+68059, 8, a+12, cL+218)
		b = m.M
		c = cN
	case 50:
		ab = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + ab
		cO = m.G2
		cP = m.G1
		cQ = Fn949(m, l1, cP+68067, 9, a+ab, cO+219)
		b = m.M
		c = cQ
	case 51:
		ac = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + ac
		cR = m.G2
		cS = m.G1
		cT = Fn949(m, l1, cS+68076, 11, a+ac, cR+220)
		b = m.M
		c = cT
	case 52:
		ad = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + ad
		cU = m.G2
		cV = m.G1
		cW = Fn949(m, l1, cV+67120, 11, a+ad, cU+221)
		b = m.M
		c = cW
	case 53:
		ae = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + ae
		cX = m.G2
		cY = m.G1
		cZ = Fn949(m, l1, cY+68087, 5, a+ae, cX+222)
		b = m.M
		c = cZ
	case 54:
		af = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + af
		c0 = m.G2
		c1 = m.G1
		c2 = Fn949(m, l1, c1+68092, 11, a+af, c0+223)
		b = m.M
		c = c2
	case 55:
		ag = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + ag
		c3 = m.G2
		c4 = m.G1
		c5 = Fn949(m, l1, c4+53036, 9, a+ag, c3+224)
		b = m.M
		c = c5
	case 56:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + 16
		c6 = m.G2
		c7 = m.G1
		c8 = Fn949(m, l1, c7+51835, 11, a+12, c6+225)
		b = m.M
		c = c8
	case 57:
		ah = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + ah
		c9 = m.G2
		da = m.G1
		db = Fn949(m, l1, da+64783, 4, a+ah, c9+226)
		b = m.M
		c = db
	case 58:
		ai = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + ai
		dc = m.G2
		dd = m.G1
		de = Fn949(m, l1, dd+40646, 3, a+ai, dc+227)
		b = m.M
		c = de
	case 59:
		h = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + h
		df = m.G2
		dg = m.G1
		dh = Fn949(m, l1, dg+40634, h, a+h, df+228)
		b = m.M
		c = dh
	case 60:
		aj = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + aj
		di = m.G2
		dj = m.G1
		dk = Fn949(m, l1, dj+67108, 4, a+aj, di+229)
		b = m.M
		c = dk
	case 61:
		ak = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + ak
		dl = m.G2
		dm = m.G1
		dn = Fn949(m, l1, dm+68103, 13, a+ak, dl+230)
		b = m.M
		c = dn
	case 62:
		i = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + i
		do = m.G2
		dp = m.G1
		dq = Fn949(m, l1, dp+62277, i, a+i, do+231)
		b = m.M
		c = dq
	case 63:
		al = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + al
		dr = m.G2
		ds = m.G1
		dt = Fn949(m, l1, ds+67179, 7, a+al, dr+232)
		b = m.M
		c = dt
	case 64:
		am = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + am
		du = m.G2
		dv = m.G1
		dw = Fn949(m, l1, dv+67027, 8, a+am, du+233)
		b = m.M
		c = dw
	}
	m.G0 = a + 16
	return c
}
func Fn1782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var eh, b, ai, bW, aj, ei, bX, ej, bY, bZ, b0, ek, b1, el, b2, b3 int32
	var b4, b5, b6, em, b7, b8, b9, ca, cb, cc, cd, aV, ce, aW, cf, cg int32
	var en, eo, ch, ci, aX, cj, ck, d, e, f, ep, eq, er, es, aY, cl int32
	var cm, et, eu, cn, co, ev, aZ, ew, cp, a0, a1, o, ak, cq, cr, ex int32
	var a2, a3, cs, ct, cu, cv, cw, cx, cy, a4, a5, cz, cA, a6, cB, ey int32
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, cC, al, a7, eI, cD, cE, cF int32
	var cG, am, cH, cI, cJ, cK, cL, cM, a8, L, a9, eJ, cN, ba, eK, cO int32
	var c, N, w, an, cP, cQ, cR, O, ao, eL, cS, cT, cU, i, y, eM int32
	var P, cV, cW, ap, cX, cY, Q, aq, eN, cZ, c0, ar, c1, c2, j, z int32
	var R, p, as, bb, c3, bc, at, eO, A, au, av, eP, c4, c5, bd, c6 int32
	var c7, be, bf, bg, c8, c9, aw, S, ax, h, k, n, q, ay, r, da int32
	var db, dc, dd, de, az, bh, B, bi, bj, df, eQ, bk, dg, dh, di, bl int32
	var bm, bn, aA, eR, dj, s, dk, dl, dm, aB, C, D, bo, aC, eS, bp int32
	var dn, aD, bq, aE, eT, do, E, aF, T, br, dp, dq, dr, bs, eU, eV int32
	var aG, F, bt, bu, eW, aH, U, t, eX, ds, dt, eY, G, V, eZ, du int32
	var W, e0, bv, e1, H, bw, e2, bx, dv, e3, e4, I, u, e5, e6, e7 int32
	var e8, e9, fa, fb, v, fc, dw, dx, X, dy, dz, fd, aI, fe, dA, aJ int32
	var ff, dB, aK, fg, dC, dD, by, bz, fh, fi int32
	var fj, dE, dF, dG, dH, J, bA, fk, dI, dJ, dK, bB, dL, bC, dM, dN int64
	var dO, aL, bD, dP, aM, bE, dQ, bF, dR, dS, dT, aN, bG, dU, bH, Y int64
	var Z, aO, dV, aa, bI, bJ, bK, dW, dX, dY, ab, ac, ad, aP, dZ, d0 int64
	var bL, d1, d2, bM, d3, bN, d4, d5, K, bO, bP, aQ, aR, d6, bQ, d7 int64
	var d8, d9, ae, bR, ea, bS, af, ag, l, g, bT, fl, fm, eb, aS, fn int64
	var ec, ed, aT, fo, bU int64
	var ee, fp, fq, ef, x, ah, eg, aU, bV, fr float64
	_, _ = er, ex
	eh = m.G0
	b = eh - 112
	m.G0 = b
	ai = b + 40
	if 10 <= uint32(l2) {
		goto N
	}
	bW = 1
	d = bW
	e = 0
	f = bW
b:
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(ai+d))) = uint8(e)
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if ep != 1 {
		goto O
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	aZ = eq
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aZ)
	if 1 < uint32(l2) {
		goto v
	}
	if l2 == 0 {
		goto a
	}
P:
	a0 = l1
	a1 = 0
	o = l2 + -1
	ak = l1 + 1
w:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	cr = cq + -48
	if 9 < uint32(cr&255) {
		a6 = cq
		goto k
	}
	dE = base.I64_extend_i32_u(cr) & 255
	ex = base.B2i32(17 < uint32(o))
	if 17 < uint32(o) {
		goto Q
	}
	a2 = o
R:
	if a2 == 0 {
		dH = dE
		goto S
	}
	a3 = ak
	cs = a2
	dF = dE
T:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	cu = ct + -48
	if 9 < uint32(cu&255) {
		a6 = ct
		goto k
	}
	dG = dF*10 + base.I64_extend_i32_u(cu)&255
	cv = cs + -1
	if cv != 0 {
		a3 = a3 + 1
		cs = cv
		dF = dG
		goto T
	}
	dH = dG
S:
	if 17 < uint32(o) {
		goto U
	}
	cw = 1
V:
	cx = o + -18
	if uint32(o) < uint32(cx) {
		goto W
	}
	cy = cx
X:
	a4 = cy
	a5 = cw
	J = dH
Y:
	if a4 == 0 {
		goto Z
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	cA = cz + -48
	if 9 < uint32(cA&255) {
		a6 = cz
		goto k
	}
	bA = 0
	m.Env.X__multi3(m, b+16, J, bA, int64(10), bA)
	a = m.M
	fk = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if fk != bA {
		goto l
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	dJ = dI + base.I64_extend_i32_u(cA)&255
	if uint64(dI) <= uint64(dJ) {
		a4 = a4 + -1
		a5 = a5 + 1
		J = dJ
		goto Y
	}
l:
	if 7 < uint32(l2) {
		goto aa
	}
	if l2 == 0 {
		goto a
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if eB == 46 {
		goto c
	}
	if l2 == 1 {
		goto a
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if eC == 46 {
		goto c
	}
	if l2 == 2 {
		goto a
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if eD == 46 {
		goto c
	}
	if l2 == 3 {
		goto a
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if eE == 46 {
		goto c
	}
	if l2 == 4 {
		goto a
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if eF == 46 {
		goto c
	}
	if l2 == 5 {
		goto a
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if eG == 46 {
		goto c
	}
	if l2 == 6 {
		goto a
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if eH != 46 {
		goto a
	}
c:
	ba = 0
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch eK + -43 {
	case 0:
		goto ab
	default:
		c = ba
		N = ba
	case 2:
		goto ac
	}
m:
	if uint32(l2) <= uint32(c) {
		goto a
	}
	w = l2 - c
	if uint32(w) < 8 {
		O = c
		aL = 0
		goto x
	}
	an = c
	cP = w
	bB = 0
ad:
	dL = *(*int64)(unsafe.Add(a, uint32(l1+an)))
	bC = dL + -3472328296227680304
	if (dL+5063812098665367110|bC)&-9187201950435737472 != 0 {
		O = an
		aL = bB
		goto x
	}
	dM = bC*10 + int64(uint64(bC)>>8)
	dN = 1095216660735
	dO = int64(uint64(int64(uint64(dM)>>16)&dN*42949672960001+dM&dN*4294967296000100)>>32) + bB*100000000
	cQ = an + 8
	cR = cP + -8
	if 7 < uint32(cR) {
		an = cQ
		cP = cR
		bB = dO
		goto ad
	}
	O = cQ
	aL = dO
x:
	if uint32(l2) <= uint32(O) {
		i = O
		aM = aL
		goto y
	}
	ao = O
	bD = aL
ae:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ao))))
	cS = eL + -48
	if 9 < uint32(cS&255) {
		i = ao
		aM = bD
		goto y
	}
	dP = bD*10 + base.I64_extend_i32_u(cS)&255
	cT = ao + 1
	if l2 != cT {
		ao = cT
		bD = dP
		goto ae
	}
	cU = 0
	c6 = l2
	c7 = l2
	be = w
	bf = cU
	dW = dP
	bg = l1 + c
	dX = base.I64_extend_i32_u(w)
	c8 = cU
	dY = 0
af:
	c9 = be + bf
	if c9 == 0 {
		H = bg
		goto e
	}
	aw = c6
	S = c9
	ax = c7
	h = be
	k = bf
	ab = dW
	n = bg
	ac = dX
	q = c8
	ad = dY
	aP = 0
n:
	if 20 <= uint32(S) {
		goto ag
	}
	t = 0
	l = ab
	g = ad
z:
	if ax != l2 {
		H = n
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	if g <= -23 {
		G = t
		goto f
	}
	if 37 < g {
		G = t
		goto f
	}
	if 9007199254740992 < uint64(l) {
		G = t
		goto f
	}
	if t != 0 {
		G = t
		goto f
	}
	if g < 23 {
		goto ah
	}
	bT = 0
	eX = m.G1
	fl = *(*int64)(unsafe.Add(a, uint32(eX+463240+base.I32_wrap_i64(g)<<3+-176)))
	m.Env.X__multi3(m, b, l, bT, fl, bT)
	a = m.M
	ds = 0
	fm = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if fm != bT {
		G = ds
		goto f
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)))
	if 9007199254740992 < uint64(eb) {
		G = ds
		goto f
	}
	x = base.F64_mul(base.F64_convert_i64_u(eb), float64(1e+22))
g:
	if N != 0 {
		goto ai
	}
	ah = x
aj:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	if X != 2 {
		goto ak
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if base.F64_gt(base.F64_abs(x), float64(2e+10)) != 0 {
		goto al
	}
	if dy&1 != 0 {
		goto am
	}
A:
	bz = 0
	aU = base.F64_floor(ah)
	bV = float64(1e+06)
B:
	fr = m.Env.Round(m, base.F64_mul(base.F64_sub(ah, aU), bV))
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(l3)))
	fi = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Fn1779(m, l0, base.I64_trunc_sat_f64_s(aU), base.I32_trunc_sat_f64_u(fr), bz, fh, fi)
	a = m.M
a:
	m.G0 = b + 112
	return
N:
	aj = 5
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bX = (ei + -48) & 255
	if !(uint32(bX) <= 9) {
		d = 1
		e = aj
		f = 1
		goto b
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	bY = ej + -48
	if !(uint32(bY&255) <= 9) {
		d = 1
		e = aj
		f = 1
		goto b
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if !(uint32((bZ+-48)&255) <= 9) {
		d = 1
		e = aj
		f = 1
		goto b
	}
	b0 = 1
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	b1 = ek + -48
	if 9 < uint32(b1&255) {
		d = b0
		e = aj
		f = b0
		goto b
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if el != 45 {
		d = 1
		e = 3
		f = 1
		goto b
	}
	b2 = 6
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if !(uint32((b3+-48)&255) <= 9) {
		d = 1
		e = b2
		f = 1
		goto b
	}
	b4 = 1
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if 9 < uint32((b5+-48)&255) {
		d = b4
		e = b2
		f = b4
		goto b
	}
	b6 = 1
	em = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if em != 45 {
		d = b6
		e = 3
		f = b6
		goto b
	}
	b7 = 7
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if !(uint32((b8+-48)&255) <= 9) {
		d = 1
		e = b7
		f = 1
		goto b
	}
	b9 = 1
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if 9 < uint32((ca+-48)&255) {
		d = b9
		e = b7
		f = b9
		goto b
	}
	cb = 1
	cc = 20
	cd = b3*10 + b5 + -16
	aV = cd & 255
	if !(uint32(aV) <= 12) {
		d = cb
		e = cc
		f = 1
		goto b
	}
	ce = 255
	aW = bY&ce*100 + bX*1000 + (bZ*10+32)&254 + b1&ce
	cf = int32(1) << (uint(aV) % 32)
	if cf&5546 != 0 {
		aX = 31
		goto C
	}
	if cf&2640 != 0 {
		goto an
	}
	if aV != 2 {
		d = cb
		e = cc
		f = 1
		goto b
	}
	cg = aW & 65535
	en = base.I32_rem_u_s(cg, int32(100))
	if en == 0 {
		goto ao
	}
	ch = aW & 3
ap:
	if ch != 0 {
		goto aq
	}
	ci = 29
ar:
	aX = ci
C:
	cj = ca + b8*10
	if uint32((cj+-17)&255) < uint32(aX) {
		goto as
	}
	ck = 1
	d = ck
	e = 21
	f = ck
	goto b
ao:
	eo = base.I32_rem_u_s(cg, int32(400))
	ch = eo
	goto ap
an:
	aX = 30
	goto C
aq:
	ci = 28
	goto ar
as:
	*(*uint8)(unsafe.Add(a, uint32(ai)+4)) = uint8(cd)
	*(*uint16)(unsafe.Add(a, uint32(ai)+2)) = uint16(aW)
	d = 5
	e = cj + -16
	f = 0
	goto b
v:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch ew + -43 {
	case 0:
		goto at
	default:
		goto P
	case 2:
		goto au
	}
O:
	er = base.B2i32(uint32(l2) < 11)
	if uint32(l2) < 11 {
		aY = 0
		goto av
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	aY = es
av:
	cl = 2
	if uint32(l2) < 11 {
		aZ = cl
		goto u
	}
	cm = aY & 255
	if base.B2i32(cm == 95)|(base.B2i32(cm == 32)|base.B2i32(aY&223 == 84)) == 0 {
		aZ = cl
		goto u
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)+42))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	Fn1789(m, b+40, l1, l2, 11, eu)
	a = m.M
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	co = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if co == 2 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 2
		*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(cn)
		goto v
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ev
	fj = *(*int64)(unsafe.Add(a, uint32(b)+45))
	*(*int64)(unsafe.Add(a, uint32(l0)+5)) = fj
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = et
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(cn)
	*(*int32)(unsafe.Add(a, uint32(l0))) = co
	goto a
at:
	a0 = l1 + 1
	a1 = 0
	o = l2 + -2
	ak = l1 + 2
	goto w
au:
	cp = 1
	a0 = l1 + cp
	a1 = cp
	o = l2 + -2
	ak = l1 + 2
	goto w
D:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	ez = *(*int32)(unsafe.Add(a, uint32(l3)))
	eA = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Fn1779(m, l0, dK, 0, ey, ez, eA)
	a = m.M
	goto a
k:
	if a6&255 != 46 {
		goto a
	}
	if l2 != 0 {
		goto c
	}
	cB = 0
	c = cB
	N = cB
	goto m
Q:
	a2 = 18
	goto R
U:
	cw = ak + 18
	goto V
W:
	cy = 0
	goto X
Z:
	if a1 != 0 {
		goto aw
	}
	if J < 0 {
		goto l
	}
	dK = J
	goto D
aw:
	if 9223372036854775808 < uint64(J) {
		goto l
	}
	dK = 0 - J
	goto D
aa:
	cC = (l1 + 3) & -4
	if cC == l1 {
		goto ax
	}
	al = cC - l1
	a7 = 0
ay:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a7))))
	if eI == 46 {
		goto c
	}
	cD = a7 + 1
	if al != cD {
		a7 = cD
		goto ay
	}
	cE = l2 + -8
	if uint32(cE) < uint32(al) {
		L = al
		goto E
	}
	cF = al
	cG = cE
az:
	am = cF
aA:
	cH = 16843008
	cI = l1 + am
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = 774778414
	cL = *(*int32)(unsafe.Add(a, uint32(cI+4)))
	cM = -2139062144
	if (cH-(cJ^cK)|cJ)&(cH-(cL^cK)|cL)&cM != cM {
		L = am
		goto E
	}
	a8 = am + 8
	if uint32(a8) <= uint32(cG) {
		am = a8
		goto aA
	}
	L = a8
E:
	if l2 == L {
		goto a
	}
	a9 = 0
aB:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+L+a9))))
	if eJ == 46 {
		goto c
	}
	cN = a9 + 1
	if l2-L != cN {
		a9 = cN
		goto aB
	}
	goto a
ax:
	cF = 0
	cG = l2 + -8
	goto az
ab:
	c = 1
	N = ba
	goto m
ac:
	cO = 1
	c = cO
	N = cO
	goto m
e:
	if uint32(w) < 3 {
		goto a
	}
	bw = c + 3
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bx = e2 & 223
	if bx != 78 {
		goto o
	}
	dv = l1 + c
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(dv)+1)))
	if e3&223 != 65 {
		goto o
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(dv)+2)))
	if e4&223 != 78 {
		goto o
	}
	dx = bw
	ef = math.Float64frombits(uint64(0x7ff8000000000000))
aC:
	if dx != l2 {
		goto a
	}
	x = ef
	goto g
y:
	y = i - c
	if uint32(l2) <= uint32(i) {
		goto F
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(l1+i))))
	if eM != 46 {
		goto F
	}
	P = i + 1
	cV = l2 - P
	if 8 <= uint32(cV) {
		goto aD
	}
	Q = P
	aN = aM
G:
	if uint32(l2) <= uint32(Q) {
		ar = Q
		bH = aN
		goto H
	}
	aq = Q
	bG = aN
aE:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aq))))
	cZ = eN + -48
	if 9 < uint32(cZ&255) {
		ar = aq
		bH = bG
		goto H
	}
	dU = bG*10 + base.I64_extend_i32_u(cZ)&255
	c0 = aq + 1
	if l2 != c0 {
		aq = c0
		bG = dU
		goto aE
	}
	ar = l2
	bH = dU
H:
	c1 = ar - P
	j = ar
	z = c1
	Y = bH
	R = l1 + P
	Z = 0 - base.I64_extend_i32_u(c1)
aF:
	p = l1 + c
	aO = base.I64_extend_i32_u(y)
	if uint32(l2) <= uint32(j) {
		c6 = i
		c7 = j
		be = y
		bf = z
		dW = Y
		bg = p
		dX = aO
		c8 = R
		dY = Z
		goto af
	}
	if j == 0 {
		H = p
		goto e
	}
	as = z + y
	if as == 0 {
		H = p
		goto e
	}
	dV = 0
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1+j))))
	if uint32(bb) < 65 {
		aw = i
		S = as
		ax = j
		h = y
		k = z
		ab = Y
		n = p
		ac = aO
		q = R
		ad = Z
		aP = dV
		goto n
	}
	if uint32(bb) < 91 {
		goto aG
	}
	c3 = 0
aH:
	if c3|bb != 101 {
		aw = i
		S = as
		ax = j
		h = y
		k = z
		ab = Y
		n = p
		ac = aO
		q = R
		ad = Z
		aP = dV
		goto n
	}
	bc = 0
	at = j + 1
	if uint32(l2) <= uint32(at) {
		A = at
		au = bc
		goto p
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(l1+at))))
	switch eO + -43 {
	case 0:
		goto aI
	default:
		A = at
		au = bc
	case 2:
		goto aJ
	}
p:
	if uint32(l2) <= uint32(A) {
		H = p
		goto e
	}
	av = A
	aa = 0
aK:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(l1+av))))
	c4 = eP + -48
	if 9 < uint32(c4&255) {
		bd = av
		bJ = aa
		goto aL
	}
	if aa < 268435456 {
		goto aM
	}
	bI = aa
aN:
	c5 = av + 1
	if l2 != c5 {
		av = c5
		aa = bI
		goto aK
	}
	bd = l2
	bJ = bI
aL:
	if bd == A {
		H = p
		goto e
	}
	if au != 0 {
		goto aO
	}
	bK = bJ
aP:
	aw = i
	S = as
	ax = bd
	h = y
	k = z
	ab = Y
	n = p
	ac = aO
	q = R
	ad = bK + Z
	aP = bK
	goto n
F:
	c2 = 0
	j = i
	z = c2
	Y = aM
	R = c2
	Z = 0
	goto aF
aD:
	cW = cV
	ap = P
	bE = aM
aQ:
	dQ = *(*int64)(unsafe.Add(a, uint32(l1+ap)))
	bF = dQ + -3472328296227680304
	if (dQ+5063812098665367110|bF)&-9187201950435737472 != 0 {
		Q = ap
		aN = bE
		goto G
	}
	dR = bF*10 + int64(uint64(bF)>>8)
	dS = 1095216660735
	dT = int64(uint64(int64(uint64(dR)>>16)&dS*42949672960001+dR&dS*4294967296000100)>>32) + bE*100000000
	cX = ap + 8
	cY = cW + -8
	if 7 < uint32(cY) {
		cW = cY
		ap = cX
		bE = dT
		goto aQ
	}
	Q = cX
	aN = dT
	goto G
aG:
	c3 = 32
	goto aH
aI:
	A = j + 2
	au = bc
	goto p
aJ:
	A = j + 2
	au = 1
	goto p
aM:
	bI = aa*10 + base.I64_extend_i32_u(c4)&255
	goto aN
aO:
	bK = 0 - bJ
	goto aP
ag:
	ay = S + -19
	r = c
aR:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l1+r))))
	if da != 48 {
		goto aS
	}
	db = r + 1
	if 0-l2+db != 0 {
		r = db
		goto aR
	}
	dc = ay - w
	if uint32(ay) < uint32(dc) {
		goto aT
	}
	dd = dc
aU:
	dh = l2
	di = dd
aV:
	bl = l2
	bm = dh
	bn = di
I:
	if uint32(bl-bm) < uint32(bn) {
		goto aW
	}
	t = 0
	l = ab
	g = ad
	goto z
aS:
	de = ay + (c - r)
	if uint32(ay) < uint32(de) {
		goto aX
	}
	az = de
aY:
	bh = base.B2i32(uint32(r) < uint32(l2)) & base.B2i32(da == 46)
	B = r + bh
	if uint32(B) < uint32(l2) {
		goto aZ
	}
	bl = B
	bm = B
	bn = az
	goto I
aT:
	dd = 0
	goto aU
aX:
	az = 0
	goto aY
aZ:
	bi = B
	bj = l1 + bh + r
	df = bh - l2 + r
a0:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if eQ != 48 {
		bl = bi
		bm = B
		bn = az
		goto I
	}
	bk = 1
	dg = df + bk
	if dg != 0 {
		bi = bi + bk
		bj = bj + bk
		df = dg
		goto a0
	}
	dh = B
	di = az
	goto aV
aW:
	if aw == c {
		s = 0
		goto J
	}
	aA = 0
a1:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(n+aA))))
	if eR != 48 {
		s = aA
		goto J
	}
	dj = aA + 1
	if h != dj {
		aA = dj
		goto a1
	}
	s = h
J:
	dk = 19
	if uint32(h-s) <= 7 {
		C = dk
		D = s
		K = 0
		goto h
	}
	dZ = 0
	d0 = *(*int64)(unsafe.Add(a, uint32(n+s)))
	bL = d0 + -3472328296227680304
	if (d0+5063812098665367110|bL)&-9187201950435737472 != dZ {
		C = dk
		D = s
		K = dZ
		goto h
	}
	d1 = bL*10 + int64(uint64(bL)>>8)
	d2 = 1095216660735
	bM = int64(uint64(int64(uint64(d1)>>16)&d2*42949672960001+d1&d2*4294967296000100) >> 32)
	dl = 11
	dm = 8
	aB = s + dm
	if uint32(dm) <= uint32(h-aB) {
		goto a2
	}
	C = dl
	D = aB
	K = bM
h:
	if uint32(h) <= uint32(D) {
		aD = C
		aQ = K
		goto a3
	}
	bo = C
	aC = D
	bO = K
a4:
	if bo == 0 {
		U = aC
		af = bO
		ag = ac
		goto i
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(n+aC))))
	bP = bO*10 + base.I64_extend_i32_u(eS+-48)&255
	bp = bo + -1
	dn = aC + 1
	if h != dn {
		bo = bp
		aC = dn
		bO = bP
		goto a4
	}
	if bp == 0 {
		U = h
		af = bP
		ag = ac
		goto i
	}
	aD = bp
	aQ = bP
a3:
	if q == 0 {
		goto a5
	}
	bq = 0
	if k == bq {
		E = bq
		goto q
	}
	if aQ != 0 {
		E = bq
		goto q
	}
	aE = 0
a6:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(q+aE))))
	if eT != 48 {
		E = aE
		goto q
	}
	do = aE + 1
	if k != do {
		aE = do
		goto a6
	}
	E = k
q:
	if uint32(aD) < 9 {
		aG = aD
		F = E
		ae = aQ
		goto r
	}
	aF = aD
	T = E
	br = k - E
	aR = aQ
a7:
	if uint32(br) < 8 {
		aG = aF
		F = T
		ae = aR
		goto r
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(q+T)))
	bQ = d6 + -3472328296227680304
	if (d6+5063812098665367110|bQ)&-9187201950435737472 != 0 {
		aG = aF
		F = T
		ae = aR
		goto r
	}
	d7 = bQ*10 + int64(uint64(bQ)>>8)
	d8 = 1095216660735
	d9 = int64(uint64(int64(uint64(d7)>>16)&d8*42949672960001+d7&d8*4294967296000100)>>32) + aR*100000000
	dp = -8
	dq = 8
	dr = T + dq
	bs = aF + dp
	if uint32(dq) < uint32(bs) {
		aF = bs
		T = dr
		br = br + dp
		aR = d9
		goto a7
	}
	aG = bs
	F = dr
	ae = d9
r:
	bR = 0
	if uint32(k) <= uint32(F) {
		U = F
		af = ae
		ag = bR
		goto i
	}
	bt = F
	bu = aG + -1
	ea = ae
a8:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(q+bt))))
	bS = ea*10 + base.I64_extend_i32_u(eW+-48)&255
	aH = bt + 1
	if uint32(k) <= uint32(aH) {
		U = aH
		af = bS
		ag = bR
		goto i
	}
	if bu != 0 {
		bt = aH
		bu = bu + -1
		ea = bS
		goto a8
	}
	U = aH
	af = bS
	ag = bR
i:
	t = 1
	l = af
	g = aP - base.I64_extend_i32_u(U) + ag
	goto z
a2:
	d3 = *(*int64)(unsafe.Add(a, uint32(n+aB)))
	bN = d3 + -3472328296227680304
	if (d3+5063812098665367110|bN)&-9187201950435737472 != 0 {
		C = dl
		D = aB
		K = bM
		goto h
	}
	d4 = bN*10 + int64(uint64(bN)>>8)
	d5 = 1095216660735
	C = 3
	D = s + 16
	K = int64(uint64(int64(uint64(d4)>>16)&d5*42949672960001+d4&d5*4294967296000100)>>32) + bM*100000000
	goto h
a5:
	eU = m.G1
	eV = m.G1
	Fn296(m, eV+76155, 43, eU+594860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	e1 = m.G1
	fq = *(*float64)(unsafe.Add(a, uint32(e1+473928-dt<<3)))
	x = base.F64_div(ee, fq)
	goto g
f:
	Fn2884(m, b+80, g, l)
	a = m.M
	aS = *(*int64)(unsafe.Add(a, uint32(b)+80))
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		W = V
		aT = aS
		goto K
	}
	if V < 0 {
		W = V
		aT = aS
		goto K
	}
	Fn2884(m, b+96, g, l+1)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if V != eZ {
		goto ba
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if aS == fn {
		bv = V
		bU = aS
		goto L
	}
ba:
	ec = base.I64_clz(l)
	Fn2894(m, b+96, g, l<<(uint(ec)%64))
	a = m.M
	ed = *(*int64)(unsafe.Add(a, uint32(b)+104))
	du = base.I32_wrap_i64(int64(uint64(ed)>>63)) ^ 1
	W = base.I32_wrap_i64(g)*217706>>16 - (du + base.I32_wrap_i64(ec)) + -31692
	aT = ed << (uint(base.I64_extend_i32_u(du)) % 64)
K:
	if -1 < W {
		bv = W
		bU = aT
		goto L
	}
	Fn2885(m, b+96, b+40, aT, W+32768)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fo = *(*int64)(unsafe.Add(a, uint32(b)+96))
	bv = e0
	bU = fo
L:
	x = base.F64_reinterpret_i64(base.I64_extend_i32_u(bv)<<52 | bU)
	goto g
ah:
	dt = base.I32_wrap_i64(g)
	ee = base.F64_convert_i64_u(l)
	if g < 0 {
		goto a9
	}
	eY = m.G1
	fp = *(*float64)(unsafe.Add(a, uint32(eY+473928+dt<<3)))
	x = base.F64_mul(fp, ee)
	goto g
o:
	if uint32(w) < 8 {
		goto bb
	}
	if bx != 73 {
		goto a
	}
	I = l1 + c
	u = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if u&223 != 78 {
		v = u
		goto d
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	if e5&223 != 70 {
		v = u
		goto d
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bw))))
	if e6&223 != 73 {
		v = u
		goto d
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if e7&223 != 78 {
		v = u
		goto d
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+5)))
	if e8&223 != 73 {
		v = u
		goto d
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+6)))
	if e9&223 != 84 {
		v = u
		goto d
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(I)+7)))
	if fa&223 != 89 {
		v = u
		goto d
	}
	dw = c | 8
bc:
	dx = dw
	ef = math.Float64frombits(uint64(0x7ff0000000000000))
	goto aC
d:
	if v&223 != 78 {
		goto a
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(l1+c)+2)))
	if fc&223 != 70 {
		goto a
	}
	dw = bw
	goto bc
bb:
	if bx != 73 {
		goto a
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(l1+c)+1)))
	v = fb
	goto d
ai:
	ah = base.F64_neg(x)
	goto aj
s:
	bz = dz
	aU = base.F64_floor(ah)
	bV = float64(1000)
	goto B
j:
	if X == 1 {
		goto bd
	}
	eg = float64(1e+06)
be:
	bz = X
	aU = base.F64_floor(ah)
	bV = eg
	goto B
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(by)
	goto a
M:
	by = 25
	goto t
bf:
	aK = 0
bg:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aK))))
	if fg == 46 {
		goto bh
	}
	dC = aK + 1
	if l2 == dC {
		goto j
	}
	aK = dC
	goto bg
bi:
	aJ = 0
bj:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aJ))))
	if ff == 46 {
		goto bk
	}
	dB = aJ + 1
	if l2 == dB {
		goto s
	}
	aJ = dB
	goto bj
am:
	aI = 0
bl:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aI))))
	if fe == 46 {
		goto bm
	}
	dA = aI + 1
	if l2 == dA {
		goto A
	}
	aI = dA
	goto bl
ak:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if fd != 0 {
		goto bf
	}
	goto j
al:
	dz = 1
	if dy&dz != 0 {
		goto bi
	}
	goto s
bm:
	if 4294967289 <= uint32(aI-l2) {
		goto A
	}
	goto M
bk:
	if 4294967292 <= uint32(aJ-l2) {
		goto s
	}
	by = 27
	goto t
bh:
	dD = l2 + (aK ^ -1)
	if X != 1 {
		goto bn
	}
	if !(uint32(dD) <= 3) {
		by = 27
		goto t
	}
bn:
	if X != 0 {
		goto j
	}
	if uint32(dD) < 7 {
		goto j
	}
	goto M
bd:
	eg = float64(1000)
	goto be
}
func Fn1907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aE, b, aF, B, C, v, e, D, aG, E, l, f, n, aH, aI, aJ int32
	var aK, aL, o, F, aM, G, c, aN, p, aO, aP, aQ, H, I, q, aR int32
	var J, K, L, N, O, aS, aT, P, aU, aV, aW, aX, aY, Q, aZ, a0 int32
	var w, a1, g, R, S, a2, r, i, s, a3, a4, a5, a6, a7, t, T int32
	var a8, U, d, a9, u, V, W, ba, bb, bc, X, Y, bd, be, Z, bf int32
	var bg, bh, bi, bj, bk, bl, x, bm, h, aa, ab, bn, y, j, ac, ad int32
	var bo, bp, bq, br, bs, bt, bu, bv, z, k, ae, af, bw, bx, by, bz int32
	var bA, bB, bC, bD, A, bE, bF, bG, bH, bI, bJ, bK, bL, ag, ah int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int64
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, ai, aj, ak int64
	var al, cf, cg, ch, ci, cj, ck, am, cl, cm, cn, co, cp, cq, cr, cs int64
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, an, ao, ap, aq, cC, cD, cE int64
	var cF, cG, cH, ar, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int64
	var cU, cV, cW, cX, cY, as, at, au, av, cZ, c0, c1, c2, c3, c4, c5 int64
	var c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl int64
	var aw, ax, ay, az, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx int64
	var dy, dz, aA, aB, aC, aD, dA, dB, dC, dD, dE, dF int64
	aE = m.G0
	b = aE - 416
	m.G0 = b
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if B == 2 {
		goto n
	}
	C = B
o:
	Fn1804(m, b+368, l2, C&3)
	a = m.M
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+376)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+372))
	D = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if D == -1 {
		goto p
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+393))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+385))
	*(*int64)(unsafe.Add(a, uint32(l0)+17)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+377))
	*(*int64)(unsafe.Add(a, uint32(l0)+9)) = bP
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
b:
	m.G0 = b + 416
	return
n:
	C = aF
	goto o
p:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch aG {
	default:
	case 1:
		goto q
	case 2:
		E = v
		goto d
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l == 0 {
		goto c
	}
	f = m.Env.PyNumber_Remainder(m, e, l)
	a = m.M
	if f != 0 {
		goto r
	}
	n = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if n == 0 {
		goto s
	}
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[3])))
	if aJ == 2 {
		goto t
	}
	Fn187(m, b+415)
	a = m.M
t:
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[4])))
	if aI == aL {
		goto u
	}
	o = b + 256
	F = 0
	aM = m.G0
	G = 48
	c = aM - G
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(F)
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aN)
	Fn3039(m, c+36, c+47)
	a = m.M
	bQ = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = bT
	m.G0 = c + G
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	p = b + 256
	bU = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b1
	aO = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aO
a:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
d:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(E)
	goto e
q:
	if v&255 != 0 {
		goto e
	}
	E = 0
	goto d
c:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if r == 0 {
		goto f
	}
	i = m.Env.PyObject_RichCompare(m, e, r, int32(1))
	a = m.M
	if i != 0 {
		goto w
	}
	s = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if s == 0 {
		goto x
	}
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[3])))
	if a5 == 2 {
		goto y
	}
	Fn187(m, b+415)
	a = m.M
y:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[4])))
	if a4 == a7 {
		goto z
	}
	t = b + 336
	T = 0
	a8 = m.G0
	U = 48
	d = a8 - U
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(T)
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(a9)
	Fn3039(m, d+36, d+47)
	a = m.M
	cl = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(t))) = co
	m.G0 = d + U
A:
	u = b + 336
	cp = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cs
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ct = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cA
	bb = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bb
	goto a
C:
	w = m.G1
	a1 = m.G0
	g = a1 - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(g))) = w + 461777
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w + 495332
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 415
	R = m.G2
	am = 32
	S = 8
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(R+28)<<(uint(am)%64) | base.I64_extend_i32_u(g+S)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(R+S)<<(uint(am)%64) | base.I64_extend_i32_u(g)
	a2 = m.G1
	Fn217(m, a2+3518, g+16, w+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn193(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn2017(m, b+16, f)
	a = m.M
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aP != 1 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b9
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aQ
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
s:
	Fn189(m, b+256)
	a = m.M
	goto v
D:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if aR != 0 {
		goto E
	}
	if 1073741823 < q {
		goto g
	}
	J = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
	L = Fn439(m)
	a = m.M
	N = m.Env.PyObject_Str(m, l)
	a = m.M
	if N != 0 {
		goto F
	}
	Fn239(m, b+376)
	a = m.M
	ca = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cd
	O = 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = O
	aS = m.G1
	aT = Fn422(m, l, b+288, b, aS+517956)
	a = m.M
	if L == 2 {
		goto H
	}
	m.Env.PyGILState_Release(m, L)
	a = m.M
H:
	P = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[1]))) = aU + -1
	if aT != 0 {
		goto C
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aV
	ce = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 11
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aW + 42389
	Fn2010(m, b+368, b+288)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if aX != 0 {
		ai = *(*int64)(unsafe.Add(a, uint32(b)+400))
		*(*int64)(unsafe.Add(a, uint32(b)+312)) = ai
		aj = *(*int64)(unsafe.Add(a, uint32(b)+392))
		*(*int64)(unsafe.Add(a, uint32(b)+304)) = aj
		ak = *(*int64)(unsafe.Add(a, uint32(b)+384))
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = ak
		al = *(*int64)(unsafe.Add(a, uint32(b)+376))
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = al
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+372)) = al
		cf = *(*int64)(unsafe.Add(a, uint32(b)+368))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cf
		*(*int64)(unsafe.Add(a, uint32(b)+380)) = ak
		cg = *(*int64)(unsafe.Add(a, uint32(b)+376))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cg
		*(*int64)(unsafe.Add(a, uint32(b)+388)) = aj
		ch = *(*int64)(unsafe.Add(a, uint32(b)+384))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ch
		*(*int64)(unsafe.Add(a, uint32(b)+396)) = ai
		ci = *(*int64)(unsafe.Add(a, uint32(b)+392))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ci
		aY = *(*int32)(unsafe.Add(a, uint32(b)+400))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aY
		Fn982(m, b+216)
		a = m.M
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+372))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aZ
	cj = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = -2147483625
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1265(m, l0, b+288, a0)
	a = m.M
	goto a
E:
	if 1073741823 < q {
		goto c
	}
	Q = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = N
	O = K
	goto G
f:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y == 0 {
		goto h
	}
	j = m.Env.PyObject_RichCompare(m, e, y, int32(0))
	a = m.M
	if j != 0 {
		goto I
	}
	Fn286(m, b+368)
	a = m.M
	cI = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if cI != 1 {
		goto J
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cM
K:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cQ
L:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cR = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cY
	bp = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bp
	goto a
M:
	x = m.G1
	bm = m.G0
	h = bm - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(h))) = x + 461777
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x + 495332
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 415
	aa = m.G2
	ar = 32
	ab = 8
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(aa+28)<<(uint(ar)%64) | base.I64_extend_i32_u(h+ab)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(aa+ab)<<(uint(ar)%64) | base.I64_extend_i32_u(h)
	bn = m.G1
	Fn217(m, bn+3518, h+16, x+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn193(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if bc != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 4294967296
	X = Fn439(m)
	a = m.M
	Y = b + 368
	Fn341(m, Y, r)
	a = m.M
	bd = m.G1
	be = Fn422(m, r, Y, b+216, bd+517956)
	a = m.M
	if X == 2 {
		goto O
	}
	m.Env.PyGILState_Release(m, X)
	a = m.M
O:
	Z = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[1]))) = bf + -1
	if be != 0 {
		goto M
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bg
	cB = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l1 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 2
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bh + 330745
	Fn2010(m, b+368, b+216)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if bi != 1 {
		goto P
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = aq
	cC = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = ap
	cD = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = ao
	cE = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = an
	cF = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cF
	bj = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bj
	Fn982(m, b)
	a = m.M
	goto a
w:
	Fn602(m, b+56, i)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if ba == 0 {
		goto N
	}
	goto B
x:
	Fn189(m, b+336)
	a = m.M
	goto A
P:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+372))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bk
	cG = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = -2147483626
	bl = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1265(m, l0, b+288, bl)
	a = m.M
	goto a
h:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if z == 0 {
		goto j
	}
	k = m.Env.PyObject_RichCompare(m, e, z, int32(5))
	a = m.M
	if k != 0 {
		goto Q
	}
	Fn286(m, b+368)
	a = m.M
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if c5 != 1 {
		goto R
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c9
S:
	da = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dd
T:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	de = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dl
	bx = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bx
	goto a
U:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	if bq != 0 {
		goto h
	}
	Fn2013(m, b|4, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l1 + 8
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 2
	br = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = br + 326518
	Fn2010(m, b+368, b+216)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if bs != 1 {
		goto V
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = av
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = av
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = au
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = at
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = as
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c2
	bt = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bt
	Fn982(m, b)
	a = m.M
	goto a
I:
	Fn602(m, b+96, j)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if bo == 0 {
		goto U
	}
	goto L
J:
	Fn189(m, b+288)
	a = m.M
	goto K
V:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+372))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bu
	c3 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = -2147483627
	bv = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1265(m, l0, b+288, bv)
	a = m.M
	goto a
j:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if A == 0 {
		goto l
	}
	Fn2016(m, b+176, e, A)
	a = m.M
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if bE == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ds = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dz
	bF = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bF
	goto a
X:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+137)))
	if by != 0 {
		goto j
	}
	Fn2013(m, b|4, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 2
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bz + 42400
	Fn2010(m, b+368, b+216)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if bA != 1 {
		goto Y
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = az
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = az
	dm = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = ay
	dn = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = ax
	do = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = aw
	dp = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dp
	bB = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bB
	Fn982(m, b)
	a = m.M
	goto a
Q:
	Fn602(m, b+136, k)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if bw == 0 {
		goto X
	}
	goto T
R:
	Fn189(m, b+288)
	a = m.M
	goto S
Y:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+372))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bC
	dq = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = -2147483628
	bD = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1265(m, l0, b+288, bD)
	a = m.M
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto b
W:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+177)))
	if bG != 0 {
		goto l
	}
	Fn2013(m, b|4, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l1 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 2
	bH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bH + 42402
	Fn2010(m, b+368, b+216)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if bI == 1 {
		aA = *(*int64)(unsafe.Add(a, uint32(b)+400))
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = aA
		aB = *(*int64)(unsafe.Add(a, uint32(b)+392))
		*(*int64)(unsafe.Add(a, uint32(b)+232)) = aB
		aC = *(*int64)(unsafe.Add(a, uint32(b)+384))
		*(*int64)(unsafe.Add(a, uint32(b)+224)) = aC
		aD = *(*int64)(unsafe.Add(a, uint32(b)+376))
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = aD
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+372)) = aD
		dA = *(*int64)(unsafe.Add(a, uint32(b)+368))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dA
		*(*int64)(unsafe.Add(a, uint32(b)+380)) = aC
		dB = *(*int64)(unsafe.Add(a, uint32(b)+376))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dB
		*(*int64)(unsafe.Add(a, uint32(b)+388)) = aB
		dC = *(*int64)(unsafe.Add(a, uint32(b)+384))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dC
		*(*int64)(unsafe.Add(a, uint32(b)+396)) = aA
		dD = *(*int64)(unsafe.Add(a, uint32(b)+392))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dD
		bJ = *(*int32)(unsafe.Add(a, uint32(b)+400))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bJ
		Fn982(m, b)
		a = m.M
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+372))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bK
	dE = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = -2147483629
	bL = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1265(m, l0, b+288, bL)
	a = m.M
	goto a
}
func Fn1933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dK, b, dL, bu, ao, dM, dN, bv, ap, bw, dO, bx, dP, J, aq, ar int32
	var dQ, as, v, by, bz, dR, dS, dT, dU, dV, p, dW, K, L, N, bA int32
	var bB, dX, bC, bD, O, dY, bE, at, bF, o, au, av, dZ, bG, d0, bH int32
	var d1, bI, bJ, d2, B, C, D, E, d3, bK, bL, bM, bN, bO, d4, aw int32
	var bP, x, d5, bQ, bR, h, bS, bT, ax, ay, bU, bV, az, aA, bW, bX int32
	var P, d6, bY, d7, bZ, d8, aB, d9, ea, eb, aC, b0, b1, b2, Q, ec int32
	var i, e, b3, b4, aD, aE, b5, b6, aF, aG, b7, b8, R, ed, b9, ee int32
	var ca, ef, aH, eg, eh, ei, aI, cb, cc, cd, S, ej, j, f, ce, cf int32
	var aJ, aK, cg, ch, aL, aM, ci, cj, T, ek, ck, el, cl, em, aN, en int32
	var eo, ep, aO, cm, cn, co, U, eq, k, g, cp, cq, aP, aQ, cr, cs int32
	var aR, aS, ct, cu, V, er, cv, es, cw, et, aT, eu, ev, ew, aU, cx int32
	var cy, cz, W, cA, ex, ey, ez, eA, cB, eB, eC, aV, X, Y, eD, y int32
	var aW, cC, cD, eE, cE, cF, aX, aY, eF, eG, eH, eI, eJ, aZ, eK, eL int32
	var eM, cG, eN, eO, a0, q, cH, cI, eP, eQ, cJ, eR, eS, a1, Z, aa int32
	var eT, z, a2, cK, cL, eU, cM, cN, a3, a4, eV, eW, eX, eY, eZ, a5 int32
	var e0, e1, e2, cO, e3, e4, a6, r, cP, cQ, e5, cR, e6, c, e7, cS int32
	var e8, e9, a7, a8, fa, a9, fb, fc, fd, cT, fe, ba, ff, fg, cU, fh int32
	var d, fi, cV, fj, fk, bb, bc, fl, bd, fm, fn, fo, cW, fp, be, fq int32
	var fr, fs, ft, fu, fv, cX, A, bf, cY, fw, fx, fy, cZ, fz, fA, bg int32
	var l, n, c0, c1, bh, bi, c2, c3, bj, bk, c4, c5, ab, fB, c6, fC int32
	var c7, fD, bl, fE, fF, fG, bm, c8, c9, da, ac, F, db, fH, fI, fJ int32
	var bn, fK, s, dc, dd, fL, bo, fM, t, de, df, fN, G, fO, bp, dg int32
	var dh, H, di, dj, bq, w, dk, dl, fP, fQ, fR, fS, fT, fU, fV, fW int32
	var fX, u, dm, fY, fZ, dn, do, f0, dp, dq int32
	var f1, f2, f3, f4, f5, f6, dr, f7, f8, f9, ga, gb, br, ds, gc, gd int64
	var ad, ge, gf, gg, I, gh, gi, gj, gk, gl, gm, dt, gn, gp, gq, gr int64
	var gs, gt, gu, gv, gw, gx, gy, gz, ae, gA, gB, gC, gD, gE, gF, gG int64
	var gH, gI, af, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, ag, gS, gT, gU int64
	var gV, gW, gX, gY, gZ, g0, ah, g1, g2, g3, g4, g5, g6, g7, g8, g9 int64
	var ai, ha, hb, hc, hd, he, hf, hg, hh, hi, aj, hj, hk, hl, hm, hn int64
	var ho, hp, hq, hr, ak, hs, ht, hu, hv, hw, hx, hy, hz, hA, al, du int64
	var dv, dw, dx, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, bs, bt, dy int64
	var dz, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ int64
	var am, h0, h1, h2, h3, h4, h5, h6, h7, h8, an, h9, ia, ib, ic, id int64
	var ie, ig, ih, ii, ij, dA, dB, ik, il, im, in, io, dC, dD, dE, dF int64
	var ip, iq, ir, is, dG, dH, dI, dJ, it, iu, iv, iw int64
	dK = m.G0
	b = dK - 352
	m.G0 = b
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+100)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if bu == 2 {
		goto L
	}
	ao = bu
M:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+101)))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+102)))
	Fn1775(m, b+24, l2, ao&3, dM, dN)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bv == -1 {
		goto N
	}
	if bv != 0 {
		goto O
	}
	if ao&1 == 0 {
		goto P
	}
O:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f5
a:
	m.G0 = b + 352
	return
L:
	ao = dL
	goto M
Q:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	di = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if H != 2 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = di
	goto a
b:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dg {
		goto a
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = dh
	if dh != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	goto a
n:
	gq = *(*int64)(unsafe.Add(a, uint32(b)+244))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = gq
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d5
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR
	if bP == 2 {
		goto S
	}
	h = b + 68
	bS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(h)))
	if bS&bT != 0 {
		goto T
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	if ax == ay {
		goto U
	}
	P = base.B2i32(uint32(ay) < uint32(ax)) - base.B2i32(uint32(ax) < uint32(ay))
o:
	if P != 0 {
		b2 = P
		goto p
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+13)))
	bY = 60
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	bZ = 3600
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	aB = d6*bY + d7*bZ + d8
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	aC = d9*bY + ea*bZ + eb
	if aB == aC {
		goto V
	}
	Q = base.B2i32(uint32(aC) < uint32(aB)) - base.B2i32(uint32(aB) < uint32(aC))
f:
	if 0 < base.I32_extend8_s(Q) {
		goto W
	}
S:
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ec == 2 {
		goto X
	}
	i = b + 68
	e = l1 + 20
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	b4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b3&b4 != 0 {
		goto Y
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	if aD == aE {
		goto Z
	}
	R = base.B2i32(uint32(aE) < uint32(aD)) - base.B2i32(uint32(aD) < uint32(aE))
q:
	if R != 0 {
		cd = R
		goto r
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(i)+13)))
	b9 = 60
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	ca = 3600
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(i)+14)))
	aH = ed*b9 + ee*ca + ef
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	aI = eg*b9 + eh*ca + ei
	if aH == aI {
		goto aa
	}
	S = base.B2i32(uint32(aI) < uint32(aH)) - base.B2i32(uint32(aH) < uint32(aI))
g:
	if -1 < base.I32_extend8_s(S) {
		goto ab
	}
X:
	ej = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if ej == 2 {
		goto ac
	}
	j = b + 68
	f = l1 + 40
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	cf = *(*int32)(unsafe.Add(a, uint32(j)))
	if ce&cf != 0 {
		goto ad
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if aJ == aK {
		goto ae
	}
	T = base.B2i32(uint32(aK) < uint32(aJ)) - base.B2i32(uint32(aJ) < uint32(aK))
s:
	if T != 0 {
		co = T
		goto t
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(j)+13)))
	ck = 60
	el = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	cl = 3600
	em = int32(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	aN = ek*ck + el*cl + em
	en = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	aO = en*ck + eo*cl + ep
	if aN == aO {
		goto af
	}
	U = base.B2i32(uint32(aO) < uint32(aN)) - base.B2i32(uint32(aN) < uint32(aO))
h:
	if base.I32_extend8_s(U) < 0 {
		goto ag
	}
ac:
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if eq == 2 {
		goto ah
	}
	k = b + 68
	g = l1 + 60
	cp = *(*int32)(unsafe.Add(a, uint32(g)))
	cq = *(*int32)(unsafe.Add(a, uint32(k)))
	if cp&cq != 0 {
		goto ai
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if aP == aQ {
		goto aj
	}
	V = base.B2i32(uint32(aQ) < uint32(aP)) - base.B2i32(uint32(aP) < uint32(aQ))
u:
	if V != 0 {
		cz = V
		goto v
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(k)+13)))
	cv = 60
	es = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	cw = 3600
	et = int32(*(*uint8)(unsafe.Add(a, uint32(k)+14)))
	aT = er*cv + es*cw + et
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	aU = eu*cv + ev*cw + ew
	if aT == aU {
		goto ak
	}
	W = base.B2i32(uint32(aU) < uint32(aT)) - base.B2i32(uint32(aT) < uint32(aU))
i:
	if base.I32_extend8_s(W) < 1 {
		goto al
	}
ah:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if cA == 2 {
		goto j
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	Fn2052(m, b+232, cA, ex)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if ey == 0 {
		goto am
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dx
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = dx
	hB = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = dw
	hC = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = dv
	hD = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = du
	hE = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hE
	ez = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ez
	if x != 0 {
		goto b
	}
	goto a
w:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d4
	gn = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = gp
	aw = bM
	bP = bN
	x = bO
	goto n
e:
	Fn1259(m, b+24)
	a = m.M
	dt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dt
	*(*int64)(unsafe.Add(a, uint32(b))) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dX
	bK = 0
	bL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bL == -1 {
		H = bK
		goto d
	}
	bM = bK
	bN = bL
	bO = 0
	goto w
x:
	gj = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gm
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
y:
	Fn1266(m, b+192|4)
	a = m.M
	goto x
an:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 253 < uint32((dS+-1)&255) {
		goto ao
	}
	dT = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(dT)
ao:
	dU = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1790(m, b+192, dU, 0, 2)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(b)+192))
	switch dV + 1 {
	case 0:
		goto ap
	case 1:
		goto aq
	default:
	}
	Fn1259(m, b+192)
	a = m.M
	goto x
N:
	ap = b + 24 | 4
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch dO {
	default:
	case 1:
		goto ar
	case 2:
		bx = bw
		goto z
	}
A:
	dP = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dP
	f6 = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f6
	dr = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dr
	J = base.I32_wrap_i64(dr)
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aq == -1 {
		H = J
		goto d
	}
	ar = base.B2i32(J == 2)
	if ar == 0 {
		bM = J
		bN = aq
		bO = ar
		goto w
	}
	Fn469(m, b+232, b|4)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dQ == 0 {
		aw = J
		bP = aq
		x = ar
		goto n
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ga
	Fn2022(m, b+308, b+192)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = m.Env.Malloc(m, int32(72))
	a = m.M
	if v == 0 {
		goto an
	}
	by = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < by {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = by + 1
as:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = -2147483574
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = as
	bz = -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bz
	gb = *(*int64)(unsafe.Add(a, uint32(b)+308))
	*(*int64)(unsafe.Add(a, uint32(v)+20)) = gb
	dR = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = dR
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = bz
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
z:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(bx)
	goto A
ar:
	if bw&255 != 0 {
		goto A
	}
	bx = 0
	goto z
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	gh = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gi
	Fn1259(m, b+24)
	a = m.M
	goto a
aq:
	O = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if O == 0 {
		goto y
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+200))
	bE = 0
	at = bE
	bF = bE
at:
	o = dY + at*72
	au = at
au:
	av = o + 16
	dZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if dZ == -2147483583 {
		goto av
	}
	bG = au + 1
	if O != bG {
		o = o + 72
		au = bG
		goto au
	}
	if bF&1 != 0 {
		goto B
	}
	goto y
ap:
	br = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = br
	ds = br & 65535
	Fn1791(m, b+232, b+112)
	a = m.M
	p = base.I32_wrap_i64(int64(uint64(br) >> 32))
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+232)))
	if dW != 1 {
		goto aw
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gd
	K = 1
	L = *(*int32)(unsafe.Add(a, uint32(b)+252))
	N = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+240))
	if base.B2i32(ds == 0) == 0 {
		goto ax
	}
	B = K
	C = L
	D = p
	E = N
	I = ad
	goto c
aw:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+234))
	if ds == 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bD
	if bD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto e
ax:
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	if !(bA <= 1073741823) {
		B = K
		C = L
		D = p
		E = N
		I = ad
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bB
	if bB != 0 {
		B = K
		C = L
		D = p
		E = N
		I = ad
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	B = K
	C = L
	D = p
	E = N
	I = ad
	goto c
ay:
	gg = *(*int64)(unsafe.Add(a, uint32(b)+200))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	B = 0
	C = O
	D = d2
	E = av
	I = gg
	goto c
B:
	goto ay
av:
	d0 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = bH
	ge = *(*int64)(unsafe.Add(a, uint32(o)+20))
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ge
	Fn979(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = -2147483573
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = bH
	gf = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = gf
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = d1
	bI = 1
	bJ = au + bI
	if bJ != O {
		at = bJ
		bF = bI
		goto at
	}
	goto B
k:
	if x == 0 {
		goto a
	}
	goto b
C:
	fO = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1265(m, l0, b+136, fO)
	a = m.M
	goto k
D:
	G = m.G1
	ik = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = il
	im = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = im
	in = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = in
	io = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = io
	goto C
az:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bo = m.G1
	fM = m.G0
	t = fM - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(t))) = bo + 461777
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bo + 495332
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = b + 351
	de = m.G2
	dB = 32
	df = 8
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = base.I64_extend_i32_u(de+28)<<(uint(dB)%64) | base.I64_extend_i32_u(t+df)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = base.I64_extend_i32_u(de+df)<<(uint(dB)%64) | base.I64_extend_i32_u(t)
	fN = m.G1
	Fn217(m, fN+3518, t+16, bo+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bn = m.G1
	fK = m.G0
	s = fK - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(s))) = bn + 461777
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bn + 495332
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b + 351
	dc = m.G2
	dA = 32
	dd = 8
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = base.I64_extend_i32_u(dc+28)<<(uint(dA)%64) | base.I64_extend_i32_u(s+dd)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = base.I64_extend_i32_u(dc+dd)<<(uint(dA)%64) | base.I64_extend_i32_u(s)
	fL = m.G1
	Fn217(m, fL+3518, s+16, bn+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	db = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if db == -1 {
		H = aw
		goto d
	}
	fH = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	fI = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn2057(m, b+232, db, fH, bR, bQ, fI)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if fJ == -1 {
		H = aw
		goto d
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ij
	if x != 0 {
		goto b
	}
	goto a
am:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Fn2053(m, b+112, fs)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ft != 2 {
		goto aB
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+116)))
	fv = m.G0
	cX = 16
	A = fv - cX
	m.G0 = A
	bf = m.G1
	cY = fu & 255
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(bf+490924+cY))))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(bf+600720+cY<<2)))
	*(*int32)(unsafe.Add(a, uint32(A))) = fx
	fy = m.G2
	cZ = 8
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = base.I64_extend_i32_u(fy+cZ)<<32 | base.I64_extend_i32_u(A)
	Fn973(m, b+272, bf+2742, A+cZ)
	a = m.M
	m.G0 = A + cX
	bs = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = bt
	dy = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = bs
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = bt
	hL = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hL
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = dy
	hM = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = dz
	hN = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = bs
	hO = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hO
	fz = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fz
	goto k
al:
	cU = b + 244
	fh = m.G0
	d = fh - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 4294967296
	fi = m.G2
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(fi+48)<<32 | base.I64_extend_i32_u(l1+76)
	cV = m.G1
	fj = Fn421(m, d+4, cV+517956, cV+3861, d+16)
	a = m.M
	if fj != 0 {
		goto aC
	}
	fk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if fk != bb {
		bd = bb
		goto aD
	}
	bc = 1
	Fn255(m, d+4, bb, bc, bc, bc)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bd = fl
aD:
	fm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fn = 84
	*(*uint8)(unsafe.Add(a, uint32(fm+bd))) = uint8(fn)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bd + 1
	fo = m.G2
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(fo+49)<<32 | base.I64_extend_i32_u(g)
	cW = m.G1
	fp = Fn421(m, d+4, cW+517956, cW+3861, d+16)
	a = m.M
	if fp == 0 {
		goto aE
	}
aC:
	be = m.G1
	Fn223(m, be+461777, 55, d+31, be+495332, be+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	cR = b + 244
	e6 = m.G0
	c = e6 - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 4294967296
	e7 = m.G2
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(e7+48)<<32 | base.I64_extend_i32_u(l1+56)
	cS = m.G1
	e8 = Fn421(m, c+4, cS+517956, cS+3861, c+16)
	a = m.M
	if e8 != 0 {
		goto aF
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e9 != a7 {
		a9 = a7
		goto aG
	}
	a8 = 1
	Fn255(m, c+4, a7, a8, a8, a8)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a9 = fa
aG:
	fb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fc = 84
	*(*uint8)(unsafe.Add(a, uint32(fb+a9))) = uint8(fc)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a9 + 1
	fd = m.G2
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(fd+49)<<32 | base.I64_extend_i32_u(f)
	cT = m.G1
	fe = Fn421(m, c+4, cT+517956, cT+3861, c+16)
	a = m.M
	if fe == 0 {
		goto aH
	}
aF:
	ba = m.G1
	Fn223(m, ba+461777, 55, c+31, ba+495332, ba+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 4294967296
	eQ = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = base.I64_extend_i32_u(eQ+48)<<32 | base.I64_extend_i32_u(l1+36)
	cJ = m.G1
	eR = Fn421(m, b+232, cJ+517956, cJ+3861, b+192)
	a = m.M
	if eR != 0 {
		goto E
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+232))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if eS != a1 {
		a5 = a1
		goto G
	}
	Z = b + 232
	aa = 1
	eT = m.G0
	z = eT - 16
	m.G0 = z
	a2 = aa + a1
	if uint32(aa) <= uint32(a2) {
		goto aI
	}
	cK = 0
	Fn257(m, cK, cK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 4294967296
	eA = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = base.I64_extend_i32_u(eA+48)<<32 | base.I64_extend_i32_u(l1+16)
	cB = m.G1
	eB = Fn421(m, b+232, cB+517956, cB+3861, b+192)
	a = m.M
	if eB != 0 {
		goto F
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b)+232))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if eC != aV {
		aZ = aV
		goto H
	}
	X = b + 232
	Y = 1
	eD = m.G0
	y = eD - 16
	m.G0 = y
	aW = Y + aV
	if uint32(Y) <= uint32(aW) {
		goto aJ
	}
	cC = 0
	Fn257(m, cC, cC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Q = b2
	goto f
U:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	if az == aA {
		goto aK
	}
	P = base.B2i32(uint32(aA) < uint32(az)) - base.B2i32(uint32(az) < uint32(aA))
	goto o
T:
	if bT == 0 {
		goto aL
	}
	gr = Fn472(m, b+84)
	a = m.M
	gs = int64(*(*int32)(unsafe.Add(a, uint32(h)+4)))
	gt = int64(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	gu = int64(*(*uint8)(unsafe.Add(a, uint32(h)+13)))
	gv = int64(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	ae = gr - gs + gt*3600 + gu*60 + gv
aM:
	if bS == 0 {
		goto aN
	}
	gA = Fn472(m, l1+16)
	a = m.M
	gB = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
	gC = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	gD = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	gE = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	af = gA - gB + gC*3600 + gD*60 + gE
aO:
	if ae == af {
		goto aP
	}
	Q = base.B2i32(af < ae) - base.B2i32(ae < af)
	goto f
aL:
	gw = int64(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	gx = Fn472(m, b+84)
	a = m.M
	gy = int64(*(*uint8)(unsafe.Add(a, uint32(h)+13)))
	gz = int64(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	ae = gw*3600 + gx + gy*60 + gz
	goto aM
aN:
	gF = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	gG = Fn472(m, l1+16)
	a = m.M
	gH = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	gI = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	af = gF*3600 + gG + gH*60 + gI
	goto aO
aP:
	bU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b2 = base.B2i32(uint32(bV) < uint32(bU)) - base.B2i32(uint32(bU) < uint32(bV))
	goto p
aK:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+19)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	P = base.B2i32(uint32(bX) < uint32(bW)) - base.B2i32(uint32(bW) < uint32(bX))
	goto o
V:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = base.B2i32(uint32(b1) < uint32(b0)) - base.B2i32(uint32(b0) < uint32(b1))
	goto f
r:
	S = cd
	goto g
Z:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if aF == aG {
		goto aQ
	}
	R = base.B2i32(uint32(aG) < uint32(aF)) - base.B2i32(uint32(aF) < uint32(aG))
	goto q
Y:
	if b4 == 0 {
		goto aR
	}
	gJ = Fn472(m, b+84)
	a = m.M
	gK = int64(*(*int32)(unsafe.Add(a, uint32(i)+4)))
	gL = int64(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	gM = int64(*(*uint8)(unsafe.Add(a, uint32(i)+13)))
	gN = int64(*(*uint8)(unsafe.Add(a, uint32(i)+14)))
	ag = gJ - gK + gL*3600 + gM*60 + gN
aS:
	if b3 == 0 {
		goto aT
	}
	gS = Fn472(m, l1+36)
	a = m.M
	gT = int64(*(*int32)(unsafe.Add(a, uint32(e)+4)))
	gU = int64(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	gV = int64(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	gW = int64(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	ah = gS - gT + gU*3600 + gV*60 + gW
aU:
	if ag == ah {
		goto aV
	}
	S = base.B2i32(ah < ag) - base.B2i32(ag < ah)
	goto g
aR:
	gO = int64(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	gP = Fn472(m, b+84)
	a = m.M
	gQ = int64(*(*uint8)(unsafe.Add(a, uint32(i)+13)))
	gR = int64(*(*uint8)(unsafe.Add(a, uint32(i)+14)))
	ag = gO*3600 + gP + gQ*60 + gR
	goto aS
aT:
	gX = int64(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	gY = Fn472(m, l1+36)
	a = m.M
	gZ = int64(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	g0 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	ah = gX*3600 + gY + gZ*60 + g0
	goto aU
aV:
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cd = base.B2i32(uint32(b6) < uint32(b5)) - base.B2i32(uint32(b5) < uint32(b6))
	goto r
aQ:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+19)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	R = base.B2i32(uint32(b8) < uint32(b7)) - base.B2i32(uint32(b7) < uint32(b8))
	goto q
aa:
	cb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = base.B2i32(uint32(cc) < uint32(cb)) - base.B2i32(uint32(cb) < uint32(cc))
	goto g
t:
	U = co
	goto h
ae:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(j)+18)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if aL == aM {
		goto aW
	}
	T = base.B2i32(uint32(aM) < uint32(aL)) - base.B2i32(uint32(aL) < uint32(aM))
	goto s
ad:
	if cf == 0 {
		goto aX
	}
	g1 = Fn472(m, b+84)
	a = m.M
	g2 = int64(*(*int32)(unsafe.Add(a, uint32(j)+4)))
	g3 = int64(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	g4 = int64(*(*uint8)(unsafe.Add(a, uint32(j)+13)))
	g5 = int64(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	ai = g1 - g2 + g3*3600 + g4*60 + g5
aY:
	if ce == 0 {
		goto aZ
	}
	ha = Fn472(m, l1+56)
	a = m.M
	hb = int64(*(*int32)(unsafe.Add(a, uint32(f)+4)))
	hc = int64(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	hd = int64(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	he = int64(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	aj = ha - hb + hc*3600 + hd*60 + he
a0:
	if ai == aj {
		goto a1
	}
	U = base.B2i32(aj < ai) - base.B2i32(ai < aj)
	goto h
aX:
	g6 = int64(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	g7 = Fn472(m, b+84)
	a = m.M
	g8 = int64(*(*uint8)(unsafe.Add(a, uint32(j)+13)))
	g9 = int64(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	ai = g6*3600 + g7 + g8*60 + g9
	goto aY
aZ:
	hf = int64(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	hg = Fn472(m, l1+56)
	a = m.M
	hh = int64(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	hi = int64(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	aj = hf*3600 + hg + hh*60 + hi
	goto a0
a1:
	cg = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(f)+8))
	co = base.B2i32(uint32(ch) < uint32(cg)) - base.B2i32(uint32(cg) < uint32(ch))
	goto t
aW:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(j)+19)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	T = base.B2i32(uint32(cj) < uint32(ci)) - base.B2i32(uint32(ci) < uint32(cj))
	goto s
af:
	cm = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = base.B2i32(uint32(cn) < uint32(cm)) - base.B2i32(uint32(cm) < uint32(cn))
	goto h
v:
	W = cz
	goto i
aj:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	if aR == aS {
		goto a2
	}
	V = base.B2i32(uint32(aS) < uint32(aR)) - base.B2i32(uint32(aR) < uint32(aS))
	goto u
ai:
	if cq == 0 {
		goto a3
	}
	hj = Fn472(m, b+84)
	a = m.M
	hk = int64(*(*int32)(unsafe.Add(a, uint32(k)+4)))
	hl = int64(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	hm = int64(*(*uint8)(unsafe.Add(a, uint32(k)+13)))
	hn = int64(*(*uint8)(unsafe.Add(a, uint32(k)+14)))
	ak = hj - hk + hl*3600 + hm*60 + hn
a4:
	if cp == 0 {
		goto a5
	}
	hs = Fn472(m, l1+76)
	a = m.M
	ht = int64(*(*int32)(unsafe.Add(a, uint32(g)+4)))
	hu = int64(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	hv = int64(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	hw = int64(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	al = hs - ht + hu*3600 + hv*60 + hw
a6:
	if ak == al {
		goto a7
	}
	W = base.B2i32(al < ak) - base.B2i32(ak < al)
	goto i
a3:
	ho = int64(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	hp = Fn472(m, b+84)
	a = m.M
	hq = int64(*(*uint8)(unsafe.Add(a, uint32(k)+13)))
	hr = int64(*(*uint8)(unsafe.Add(a, uint32(k)+14)))
	ak = ho*3600 + hp + hq*60 + hr
	goto a4
a5:
	hx = int64(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	hy = Fn472(m, l1+76)
	a = m.M
	hz = int64(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	hA = int64(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	al = hx*3600 + hy + hz*60 + hA
	goto a6
a7:
	cr = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cz = base.B2i32(uint32(cs) < uint32(cr)) - base.B2i32(uint32(cr) < uint32(cs))
	goto v
a2:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(k)+19)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+19)))
	V = base.B2i32(uint32(cu) < uint32(ct)) - base.B2i32(uint32(ct) < uint32(cu))
	goto u
ak:
	cx = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(g)+8))
	W = base.B2i32(uint32(cy) < uint32(cx)) - base.B2i32(uint32(cx) < uint32(cy))
	goto i
H:
	eK = *(*int32)(unsafe.Add(a, uint32(b)+236))
	eL = 84
	*(*uint8)(unsafe.Add(a, uint32(eK+aZ))) = uint8(eL)
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aZ + 1
	eM = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = base.I64_extend_i32_u(eM+49)<<32 | base.I64_extend_i32_u(l1)
	cG = m.G1
	eN = Fn421(m, b+232, cG+517956, cG+3861, b+192)
	a = m.M
	if eN != 0 {
		goto F
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = eO
	hF = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hF
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = m.Env.Malloc(m, int32(72))
	a = m.M
	if q == 0 {
		goto aA
	}
	cH = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cH {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cH + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = -2147483626
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = a0
	cI = -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cI
	hG = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(q)+28)) = hG
	eP = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = eP
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = cI
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto k
a9:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	aZ = eJ
	goto H
aJ:
	cD = *(*int32)(unsafe.Add(a, uint32(X)))
	eE = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cE = 8
	cF = cD << 1
	if uint32(aW) < uint32(cF) {
		goto ba
	}
	aX = aW
bb:
	if uint32(aX) < uint32(cE) {
		goto bc
	}
	aY = aX
bd:
	Fn259(m, y+4, cD, eE, aY, Y, Y)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if eF != 1 {
		goto be
	}
	eG = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn257(m, eG, eH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	aX = cF
	goto bb
bc:
	aY = cE
	goto bd
be:
	eI = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(X))) = aY
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = eI
	m.G0 = y + 16
	goto a9
G:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	e1 = 84
	*(*uint8)(unsafe.Add(a, uint32(e0+a5))) = uint8(e1)
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a5 + 1
	e2 = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = base.I64_extend_i32_u(e2+49)<<32 | base.I64_extend_i32_u(e)
	cO = m.G1
	e3 = Fn421(m, b+232, cO+517956, cO+3861, b+192)
	a = m.M
	if e3 != 0 {
		goto E
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = e4
	hH = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hH
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = m.Env.Malloc(m, int32(72))
	a = m.M
	if r == 0 {
		goto az
	}
	cP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cP {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cP + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = -2147483627
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = a6
	cQ = -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cQ
	hI = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(r)+28)) = hI
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = e5
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = cQ
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if x != 0 {
		goto b
	}
	goto a
bg:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	a5 = eZ
	goto G
aI:
	cL = *(*int32)(unsafe.Add(a, uint32(Z)))
	eU = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cM = 8
	cN = cL << 1
	if uint32(a2) < uint32(cN) {
		goto bh
	}
	a3 = a2
bi:
	if uint32(a3) < uint32(cM) {
		goto bj
	}
	a4 = a3
bk:
	Fn259(m, z+4, cL, eU, a4, aa, aa)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if eV != 1 {
		goto bl
	}
	eW = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Fn257(m, eW, eX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	a3 = cN
	goto bi
bj:
	a4 = cM
	goto bk
bl:
	eY = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(Z))) = a4
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = eY
	m.G0 = z + 16
	goto bg
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = -2147483628
	fg = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1265(m, l0, b+232, fg)
	a = m.M
	if x != 0 {
		goto b
	}
	goto a
aH:
	ff = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cR)+8)) = ff
	hJ = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(cR))) = hJ
	m.G0 = c + 32
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = -2147483629
	fr = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1265(m, l0, b+232, fr)
	a = m.M
	if x != 0 {
		goto b
	}
	goto a
aE:
	fq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(cU)+8)) = fq
	hK = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(cU))) = hK
	m.G0 = d + 32
	goto bn
aB:
	hP = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hQ
	fA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fA
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+88)))
	l = b + 68
	n = b + 88
	c0 = *(*int32)(unsafe.Add(a, uint32(n)))
	c1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if c0&c1 != 0 {
		goto bo
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(l)+16)))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(n)+16)))
	if bh == bi {
		goto bp
	}
	ab = base.B2i32(uint32(bi) < uint32(bh)) - base.B2i32(uint32(bh) < uint32(bi))
I:
	if ab != 0 {
		da = ab
		goto J
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(l)+13)))
	c6 = 60
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	c7 = 3600
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(l)+14)))
	bl = fB*c6 + fC*c7 + fD
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(n)+13)))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(n)+14)))
	bm = fE*c6 + fF*c7 + fG
	if bl == bm {
		goto bq
	}
	ac = base.B2i32(uint32(bm) < uint32(bl)) - base.B2i32(uint32(bl) < uint32(bm))
l:
	switch ac & 255 {
	case 0:
		goto br
	case 1:
		goto bs
	default:
	}
	if bg&1 != 0 {
		goto D
	}
	goto j
K:
	F = m.G1
	h9 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = id
	goto C
bs:
	if bg&1 != 0 {
		goto j
	}
	goto K
br:
	if bg&1 == 0 {
		goto K
	}
	goto D
J:
	ac = da
	goto l
bp:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+18)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(n)+18)))
	if bj == bk {
		goto bt
	}
	ab = base.B2i32(uint32(bk) < uint32(bj)) - base.B2i32(uint32(bj) < uint32(bk))
	goto I
bo:
	if c1 == 0 {
		goto bu
	}
	hR = Fn472(m, b+84)
	a = m.M
	hS = int64(*(*int32)(unsafe.Add(a, uint32(l)+4)))
	hT = int64(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	hU = int64(*(*uint8)(unsafe.Add(a, uint32(l)+13)))
	hV = int64(*(*uint8)(unsafe.Add(a, uint32(l)+14)))
	am = hR - hS + hT*3600 + hU*60 + hV
bv:
	if c0 == 0 {
		goto bw
	}
	h0 = Fn472(m, b+104)
	a = m.M
	h1 = int64(*(*int32)(unsafe.Add(a, uint32(n)+4)))
	h2 = int64(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	h3 = int64(*(*uint8)(unsafe.Add(a, uint32(n)+13)))
	h4 = int64(*(*uint8)(unsafe.Add(a, uint32(n)+14)))
	an = h0 - h1 + h2*3600 + h3*60 + h4
bx:
	if am == an {
		goto by
	}
	ac = base.B2i32(an < am) - base.B2i32(am < an)
	goto l
bu:
	hW = int64(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	hX = Fn472(m, b+84)
	a = m.M
	hY = int64(*(*uint8)(unsafe.Add(a, uint32(l)+13)))
	hZ = int64(*(*uint8)(unsafe.Add(a, uint32(l)+14)))
	am = hW*3600 + hX + hY*60 + hZ
	goto bv
bw:
	h5 = int64(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	h6 = Fn472(m, b+104)
	a = m.M
	h7 = int64(*(*uint8)(unsafe.Add(a, uint32(n)+13)))
	h8 = int64(*(*uint8)(unsafe.Add(a, uint32(n)+14)))
	an = h5*3600 + h6 + h7*60 + h8
	goto bx
by:
	c2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	da = base.B2i32(uint32(c3) < uint32(c2)) - base.B2i32(uint32(c2) < uint32(c3))
	goto J
bt:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+19)))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+19)))
	ab = base.B2i32(uint32(c5) < uint32(c4)) - base.B2i32(uint32(c4) < uint32(c5))
	goto I
bq:
	c8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ac = base.B2i32(uint32(c9) < uint32(c8)) - base.B2i32(uint32(c8) < uint32(c9))
	goto l
R:
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if dj != 0 {
		goto bz
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = m.Env.Malloc(m, int32(72))
	a = m.M
	if w == 0 {
		goto Q
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dk {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dk + 1
bA:
	dl = -1
	*(*int32)(unsafe.Add(a, uint32(w)+56)) = dl
	*(*int64)(unsafe.Add(a, uint32(w)+28)) = 22
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = -2147483575
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(w))) = dl
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	fP = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = fP + 39000
	goto a
bz:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	fV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn2058(m, b+232, H, di)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if fW == 1 {
		dC = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = dC
		dD = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = dD
		dE = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = dE
		dF = *(*int64)(unsafe.Add(a, uint32(b)+240))
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = dF
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+236)) = dF
		ip = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ip
		*(*int64)(unsafe.Add(a, uint32(b)+244)) = dE
		iq = *(*int64)(unsafe.Add(a, uint32(b)+240))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = iq
		*(*int64)(unsafe.Add(a, uint32(b)+252)) = dD
		ir = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ir
		*(*int64)(unsafe.Add(a, uint32(b)+260)) = dC
		is = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = is
		fX = *(*int32)(unsafe.Add(a, uint32(b)+264))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fX
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	if u != 0 {
		goto bB
	}
	dm = 0
bC:
	Fn1784(m, b+192, dj, fR, fQ, fU, fT, fS, fV, dm)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if fY != 1 {
		goto bD
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = dJ
	it = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = it
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = dI
	iu = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = iu
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = dH
	iv = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = iv
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = dG
	iw = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = iw
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fZ
	if u == 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dn {
		goto a
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = do
	if do != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
bB:
	dm = b + 112
	goto bC
bD:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if u == 0 {
		goto m
	}
	dp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dp {
		goto m
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dq
	if dq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f0
	goto a
}
func Fn1949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cn, b, a1, aG, co, cp, cq, cr, cs, R, ct, am, cu, aH, a2, cv int32
	var a3, cw, a4, a5, cx, cy, H, an, cz, u, S, cA, cB, cC, a6, cD int32
	var cE, y, ao, cF, cG, cH, cI, cJ, aI, ap, a7, cK, f, cL, aq, cM int32
	var cN, cO, cP, a8, a9, ba, aJ, E, bb, bc, cQ, cR, bd, be, cS, T int32
	var ar, cT, cU, cV, cW, cX, as, bf, cY, bg, g, cZ, bh, bi, bj, c0 int32
	var bk, bl, bm, F, c1, l, bn, bo, U, c2, c3, c4, c5, n, V, c6 int32
	var c7, d, e, W, bp, aK, h, at, au, av, bq, c8, c9, aL, da, db int32
	var aM, br, bs, dc, aw, aN, bt, dd, aO, de, aP, df, aQ, X, ax, dg int32
	var bu, Y, dh, di, dj, dk, dl, dm, dn, do, dp, dq, ay, bv, bw, dr int32
	var I, aR, ds, A, z, bx, dt, du, dv, by, bz, dw, dx, dy, B, C int32
	var D, aS, v, bA, bB, dz, bC, dA, dB, bD, dC, dD, dE, dF, J, K int32
	var L, N, O, P, bE, bF, bG, dG, dH, dI, i, bH, bI, dJ, bJ, bK int32
	var bL, bM, bN, aT, dK, w, bO, bP, dL, aU, bQ, dM, bR, bS, bT, dN int32
	var dO, dP, aV, o, bU, bV, dQ, bW, bX, az, aA, aB, aC, aD, aE, aF int32
	var bY, bZ, Z, aa, ab, ac, ad, ae, b0, b1, j, p, k, q, r, s int32
	var b2, aW, G, b3, b4, dR, aX, dS, x, b5, b6, dT, af, aY, aZ, a0 int32
	var b7, b8, b9, ca, cb, ag, ah, ai, Q, aj, ak, al, dU, dV int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb int64
	var ec, ed, ee, ef, eg, eh, ei, cc, cd, ce, cf, cg, ej, ek, t, c int64
	var el, em, en, eo, ch, ci, cj, ck, ep, eq, er, es, et, eu, cl, ev int64
	var ew, ex, ey, cm, ez, eA int64
	cn = m.G0
	b = cn - 288
	m.G0 = b
	a1 = 4
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aG + 42969
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aG + 42108
	co = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 287
	if co != 2 {
		goto y
	}
	cp = m.G1
	R = cp + 604204
z:
	ct = *(*int32)(unsafe.Add(a, uint32(R)))
	am = Fn1981(m, l2, ct)
	a = m.M
	if am == 0 {
		goto A
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cu == 0 {
		goto l
	}
	aH = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dW = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = dW
	cv = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 287
	if cv != 2 {
		goto B
	}
	a6 = aH + 508580
C:
	cD = *(*int32)(unsafe.Add(a, uint32(am)))
	cE = *(*int32)(unsafe.Add(a, uint32(a6)))
	y = m.Env.PyObject_GetAttr(m, cD, cE)
	a = m.M
	if y != 0 {
		goto D
	}
	ao = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if ao == 0 {
		goto E
	}
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[3])))
	if cH == 2 {
		goto F
	}
	Fn187(m, b+287)
	a = m.M
F:
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[4])))
	if cG == cJ {
		goto G
	}
	aI = 48
	ap = b + aI
	a7 = 0
	cK = m.G0
	f = cK - aI
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ao
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(a7)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(a7)
	cL = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(cL)
	Fn3039(m, f+36, f+47)
	a = m.M
	dX = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(ap)+24)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(ap)+16)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(ap))) = d0
	m.G0 = f + aI
H:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aq = b + 48
	d1 = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(aq)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(aq)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = d8
	cM = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cM
b:
	m.G0 = b + 288
	return
e:
	dU = int32(uint32(Q) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(l0+15))) = uint8(dU)
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ak<<8 | al&255
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0))) = ai
	ez = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eA
	dV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dV
	goto b
m:
	ag = b7
	ah = b8
	ai = b9
	Q = 0
	aj = 1
	ak = ca
	al = cb
	goto e
i:
	b7 = aY
	b8 = aZ
	b9 = a0
	ca = an
	cb = H
	goto m
f:
	aY = af
	aZ = 1
	a0 = 0
	goto i
I:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aX = m.G1
	dS = m.G0
	x = dS - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(x))) = aX + 461777
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aX + 495332
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = b + 287
	b5 = m.G2
	cm = 32
	b6 = 8
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = base.I64_extend_i32_u(b5+28)<<(uint(cm)%64) | base.I64_extend_i32_u(x+b6)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = base.I64_extend_i32_u(b5+b6)<<(uint(cm)%64) | base.I64_extend_i32_u(x)
	dT = m.G1
	Fn217(m, dT+3518, x+16, aX+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if H == int32(uint32(j&240)>>4) {
		goto M
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = m.Env.Malloc(m, int32(72))
	a = m.M
	if G == 0 {
		goto I
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < b3 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = b3 + 1
N:
	b4 = -1
	*(*int32)(unsafe.Add(a, uint32(G)+56)) = b4
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = 2147483751
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(G))) = b4
	af = G
	goto f
O:
	b2 = 1
	if b2 <= S {
		goto P
	}
	aY = o
	aZ = b2
	a0 = 0
	goto i
c:
	if an&1 != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(j)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	Fn2098(m, l0, R, b)
	a = m.M
	goto b
Q:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+189))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+185))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+183)))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(b)+181)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+177))
	if S == -2 {
		goto R
	}
	if S < 1 {
		j = ac
		p = Z
		k = aa
		q = ab
		r = ad
		s = ae
		goto c
	}
	m.Env.Free(m, u)
	a = m.M
	j = ac
	p = Z
	k = aa
	q = ab
	r = ad
	s = ae
	goto c
n:
	bY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bY {
		ag = az
		ah = aA
		ai = aB
		Q = aC
		aj = aD
		ak = aE
		al = aF
		goto e
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bZ
	if bZ != 0 {
		ag = az
		ah = aA
		ai = aB
		Q = aC
		aj = aD
		ak = aE
		al = aF
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	ag = az
	ah = aA
	ai = aB
	Q = aC
	aj = aD
	ak = aE
	al = aF
	goto e
o:
	Fn2096(m, b+176, bT, bS)
	a = m.M
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if dN != 1 {
		goto Q
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+180))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = 4294967296
	dO = Fn2097(m, b+88, b+148)
	a = m.M
	if dO != 0 {
		goto K
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dP
	ex = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ex
	aV = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = m.Env.Malloc(m, int32(72))
	a = m.M
	if o == 0 {
		goto J
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bU {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bU + 1
S:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = -2147483546
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aV
	bV = -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bV
	ey = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = ey
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = dQ
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = bV
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = bW
	if S != -2 {
		goto O
	}
	bX = 1
	az = o
	aA = bX
	aB = bW
	aC = 0
	aD = bX
	aE = an
	aF = H
	goto n
l:
	aU = *(*int32)(unsafe.Add(a, uint32(am)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741824 <= bQ {
		bR = aU
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bQ + 1
	dM = *(*int32)(unsafe.Add(a, uint32(am)))
	bR = dM
T:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bR
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	bG = 1
	*(*int32)(unsafe.Add(a, uint32(b)+151)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	*(*uint8)(unsafe.Add(a, uint32(b)+184)) = uint8(dG)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 4294967296
	dH = Fn2097(m, b+176, b+88)
	a = m.M
	if dH != 0 {
		goto V
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dI
	et = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = et
	i = m.Env.Malloc(m, int32(72))
	a = m.M
	if i == 0 {
		goto W
	}
	bH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bH {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bH + 1
X:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -2147483546
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = F
	bI = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bI
	eu = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = eu
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = dJ
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = bI
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = bJ
	if V == -2 {
		goto Y
	}
	if uint32(V+-1) <= 4294967293 {
		goto Z
	}
	aY = i
	aZ = 1
	a0 = bJ
	goto i
p:
	if V == -2 {
		goto aa
	}
	if 4294967293 < uint32(V+-1) {
		j = J
		p = K
		k = L
		q = N
		r = O
		s = P
		goto c
	}
	m.Env.Free(m, n)
	a = m.M
	j = J
	p = K
	k = L
	q = N
	r = O
	s = P
	goto c
q:
	if e != 16 {
		goto U
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+7))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bC
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(dA)
	dB = *(*int32)(unsafe.Add(a, uint32(d)+3))
	*(*int32)(unsafe.Add(a, uint32(b)+151)) = dB
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bD
	dC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+81))
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+152)))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+154)))
	J = dF
	K = dC
	L = dD
	N = bC
	O = dE
	P = bD
	goto p
ab:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn194(m, 1, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn193(m, ar)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn193(m, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ck
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = ck
	ep = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = cj
	eq = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = ci
	er = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = ch
	es = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = es
	dz = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dz
	goto b
y:
	cq = m.G1
	Fn446(m, b+176, cq+604200, b+104)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cr != 0 {
		goto ag
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+180))
	R = cs
	goto z
d:
	aS = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = m.Env.Malloc(m, int32(72))
	a = m.M
	if v == 0 {
		goto ab
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bA + 1
ah:
	bB = -1
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = bB
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = -2147483564
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(v))) = bB
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
ai:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+188))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+184))
	dy = *(*int32)(unsafe.Add(a, uint32(b)+180))
	B = dy
	C = dx
	D = dw
	goto d
r:
	I = *(*int32)(unsafe.Add(a, uint32(b)+208))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+204))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+200))
	A = 4
	z = m.Env.Malloc(m, A)
	a = m.M
	if z == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 1145656661
	if ds != 0 {
		goto aj
	}
	B = A
	C = z
	D = 4
	goto d
ak:
	Fn431(m, b+176, T)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bv {
		goto s
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bw
	if bw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
s:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if dr != 1 {
		goto ai
	}
	goto r
t:
	ay = b + 248
	el = *(*int64)(unsafe.Add(a, uint32(ay)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = el
	em = *(*int64)(unsafe.Add(a, uint32(ay)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = em
	en = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eo
	goto r
al:
	Fn189(m, b+248)
	a = m.M
	goto t
am:
	Fn1259(m, b+176)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1258(m, b+104, F, 1, 0)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if c1 == -1 {
		goto an
	}
	l = m.Env.Malloc(m, int32(72))
	a = m.M
	if l == 0 {
		goto ad
	}
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bn {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bn + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = F
	bo = -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bo
	ei = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ei
	U = m.G1
	cc = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cc
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = bo
	Fn1259(m, b+104)
	a = m.M
	ej = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ek
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c2
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+121)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+123))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	b7 = l
	b8 = 1
	b9 = 0
	ca = c3 | c4<<16
	cb = c5
	goto m
ap:
	Fn1263(m, b+176, u)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+180))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bj == -1 {
		bS = bh
		bT = bi
		goto o
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+204))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eh
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c0
	bk = *(*int32)(unsafe.Add(a, uint32(b)+188))
	bl = 8
	bm = *(*int32)(unsafe.Add(a, uint32(b)+192))
	az = bh
	aA = bk
	aB = bj
	aC = int32(uint32(bk) >> (uint(bl) % 32))
	aD = bi
	aE = int32(uint32(bm) >> (uint(bl) % 32))
	aF = bm
	goto n
aq:
	cS = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyType_GetQualName(m, cS)
	a = m.M
	if T != 0 {
		goto ak
	}
	ar = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if ar == 0 {
		goto al
	}
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[3])))
	if cV == 2 {
		goto ar
	}
	Fn187(m, b+287)
	a = m.M
ar:
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[4])))
	if cU == cX {
		goto ae
	}
	as = b + 248
	bf = 0
	cY = m.G0
	bg = 48
	g = cY - bg
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ar
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(bf)
	cZ = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(cZ)
	Fn3039(m, g+36, g+47)
	a = m.M
	ec = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(as)+24)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(as)+16)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(as))) = ef
	m.G0 = g + bg
	goto t
B:
	cB = m.G1
	cC = Fn272(m, cB+508576, b+176)
	a = m.M
	a6 = cC
	goto C
A:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if a4 == 2 {
		goto as
	}
	a5 = a4
at:
	if a5&1 == 0 {
		goto au
	}
	if a3&255 == 0 {
		goto aq
	}
au:
	if a3&255 != 0 {
		goto u
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 254 <= uint32((cx+-1)&255) {
		goto u
	}
	cy = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(cy)
u:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1965(m, b+176, l2, 1, 0)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cz != -1 {
		goto am
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+184))
	S = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if S == -2 {
		goto ap
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+188))
	bS = cA
	bT = u
	goto o
as:
	a5 = cw
	goto at
D:
	cN = m.G15
	if y != cN {
		goto av
	}
	a8 = 0
aw:
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		goto v
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ba
	if ba != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	if a8 != 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = m.Env.Malloc(m, int32(72))
	a = m.M
	if E == 0 {
		goto af
	}
	bb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bb {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bb + 1
ax:
	bc = -1
	*(*int32)(unsafe.Add(a, uint32(E)+56)) = bc
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = a2
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = 2147483751
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(E))) = bc
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
E:
	Fn189(m, b+48)
	a = m.M
	goto H
ay:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+204))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eb
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cR
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = be
	if be != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
av:
	Fn481(m, b+176, y)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cO != 0 {
		goto ay
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+180))
	a8 = base.B2i32(cP == a2)
	goto aw
an:
	n = *(*int32)(unsafe.Add(a, uint32(b)+112))
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if V == -2 {
		goto az
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	d = n
	e = c6
aA:
	W = b + 88
	if e == 0 {
		goto w
	}
	bp = e + -7
	if uint32(e) < uint32(bp) {
		goto aB
	}
	aK = bp
aC:
	h = 0
aD:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d+h))))
	au = base.I32_extend8_s(at)
	if au < 0 {
		goto aE
	}
	if ((d+3)&-4-d-h)&3 != 0 {
		goto aF
	}
	if uint32(aK) <= uint32(h) {
		X = h
		goto x
	}
	av = h
aG:
	bq = d + av
	c8 = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if (c8|c9)&-2139062144 != 0 {
		X = av
		goto x
	}
	aL = av + 8
	if uint32(aL) < uint32(aK) {
		av = aL
		goto aG
	}
	X = aL
x:
	if uint32(e) <= uint32(X) {
		Y = X
		goto g
	}
	ax = X
aH:
	dg = int32(*(*int8)(unsafe.Add(a, uint32(d+ax))))
	if dg < 0 {
		Y = ax
		goto g
	}
	bu = ax + 1
	if e != bu {
		ax = bu
		goto aH
	}
w:
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
aI:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dh == 1 {
		goto q
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn2096(m, b+176, di, dj)
	a = m.M
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if dk == 1 {
		goto q
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+189))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+185))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(b)+183)))
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(b)+181)))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+177))
	J = do
	K = dl
	L = dm
	N = dn
	O = dp
	P = dq
	goto p
az:
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	d = n + 16
	e = c7
	goto aA
aB:
	aK = 0
	goto aC
g:
	if uint32(Y) < uint32(e) {
		h = Y
		goto aD
	}
	goto w
aF:
	Y = h + 1
	goto g
aE:
	t = 1103806595072
	da = m.G1
	db = int32(*(*uint8)(unsafe.Add(a, uint32(da+76202+at))))
	switch db + -2 {
	case 0:
		goto aJ
	case 1:
		goto aK
	case 2:
		goto aL
	default:
		c = t
	}
a:
	*(*int64)(unsafe.Add(a, uint32(W)+4)) = c | base.I64_extend_i32_u(h)
	*(*int32)(unsafe.Add(a, uint32(W))) = 1
	goto aI
j:
	Y = aQ + 1
	goto g
h:
	aP = h + 2
	if uint32(e) <= uint32(aP) {
		c = 0
		goto a
	}
	df = int32(*(*int8)(unsafe.Add(a, uint32(d+aP))))
	if df <= -65 {
		aQ = aP
		goto j
	}
	c = 2203318222848
	goto a
aM:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(d+bs))))
	switch at + -240 {
	case 0:
		goto aN
	default:
	case 4:
		goto aO
	}
	if 2 < uint32((au+15)&255) {
		c = t
		goto a
	}
	if aN < -64 {
		goto k
	}
	c = t
	goto a
aP:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(d+br))))
	switch at + -224 {
	case 0:
		goto aQ
	default:
	case 13:
		goto aR
	}
	if uint32((au+31)&255) < 12 {
		goto aS
	}
	if au&-2 != -18 {
		c = t
		goto a
	}
	if aw < -64 {
		goto h
	}
	c = t
	goto a
aT:
	dc = int32(*(*int8)(unsafe.Add(a, uint32(d+aM))))
	if -65 < dc {
		c = t
		goto a
	}
	aQ = aM
	goto j
aL:
	bs = h + 1
	if uint32(bs) < uint32(e) {
		goto aM
	}
	c = 0
	goto a
aK:
	br = h + 1
	if uint32(br) < uint32(e) {
		goto aP
	}
	c = 0
	goto a
aJ:
	aM = h + 1
	if uint32(aM) < uint32(e) {
		goto aT
	}
	c = 0
	goto a
aR:
	if -97 < aw {
		c = t
		goto a
	}
	goto h
aQ:
	if aw&-32 == -96 {
		goto h
	}
	c = t
	goto a
aS:
	if aw < -64 {
		goto h
	}
	c = t
	goto a
k:
	bt = h + 2
	if uint32(bt) < uint32(e) {
		goto aU
	}
	c = 0
	goto a
aO:
	if -113 < aN {
		c = t
		goto a
	}
	goto k
aN:
	if uint32((aN+112)&255) < 48 {
		goto k
	}
	c = t
	goto a
aU:
	dd = int32(*(*int8)(unsafe.Add(a, uint32(d+bt))))
	if !(dd <= -65) {
		c = 2203318222848
		goto a
	}
	aO = h + 3
	if uint32(e) <= uint32(aO) {
		c = 0
		goto a
	}
	de = int32(*(*int8)(unsafe.Add(a, uint32(d+aO))))
	if de < -64 {
		aQ = aO
		goto j
	}
	c = 3302829850624
	goto a
aj:
	if aR == 0 {
		goto aV
	}
	bx = *(*int32)(unsafe.Add(a, uint32(I)))
	if bx == 0 {
		goto aW
	}
	m.T0[bx].(func(*base.Module, int32))(m, aR)
	a = m.M
aW:
	dt = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if dt != 0 {
		goto aX
	}
	B = A
	C = z
	D = 4
	goto d
aV:
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[1])))
	if 0 < dv {
		goto aY
	}
	Fn224(m, I)
	a = m.M
	B = A
	C = z
	D = 4
	goto d
aX:
	m.Env.Free(m, aR)
	a = m.M
	B = A
	C = z
	D = 4
	goto d
aY:
	by = *(*int32)(unsafe.Add(a, uint32(I)))
	if !(by <= 1073741823) {
		B = A
		C = z
		D = 4
		goto d
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bz
	if bz != 0 {
		B = A
		C = z
		D = 4
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	B = A
	C = z
	D = 4
	goto d
aa:
	bE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bE {
		j = J
		p = K
		k = L
		q = N
		r = O
		s = P
		goto c
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bF
	if bF != 0 {
		j = J
		p = K
		k = L
		q = N
		r = O
		s = P
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = J
	p = K
	k = L
	q = N
	r = O
	s = P
	goto c
W:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	aT = m.G1
	dK = m.G0
	w = dK - 32
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(w))) = aT + 461777
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aT + 495332
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = b + 287
	bO = m.G2
	cl = 32
	bP = 8
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = base.I64_extend_i32_u(bO+28)<<(uint(cl)%64) | base.I64_extend_i32_u(w+bP)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = base.I64_extend_i32_u(bO+bP)<<(uint(cl)%64) | base.I64_extend_i32_u(w)
	dL = m.G1
	Fn217(m, dL+3518, w+16, aT+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bK {
		af = i
		goto f
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bL
	if bL != 0 {
		af = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bM = 0
	bN = 1
	ag = i
	ah = bN
	ai = bM
	Q = bM
	aj = bN
	ak = an
	al = H
	goto e
Z:
	m.Env.Free(m, n)
	a = m.M
	af = i
	goto f
R:
	b0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b0 {
		j = ac
		p = Z
		k = aa
		q = ab
		r = ad
		s = ae
		goto c
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b1
	if b1 != 0 {
		j = ac
		p = Z
		k = aa
		q = ab
		r = ad
		s = ae
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = ac
	p = Z
	k = aa
	q = ab
	r = ad
	s = ae
	goto c
P:
	m.Env.Free(m, u)
	a = m.M
	af = o
	goto f
M:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(j)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if k&192 == 128 {
		Fn2098(m, l0, R, b)
		a = m.M
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 2147483751
	dR = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1265(m, l0, b+176, dR)
	a = m.M
	goto b
}
func Fn2020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cM, b, W, a3, cN, X, cO, e, a4, a5, D, Y, a6, cP, Z, cQ int32
	var f, a7, a8, E, aa, a9, cR, k, ba, bb, cS, cT, cU, F, ab, ac int32
	var bc, bd, be, bf, v, ad, bg, bh, cV, cW, cX, cY, ae, G, bi, cZ int32
	var g, af, bj, ag, bk, c0, bl, ah, ai, c1, c2, c3, c4, c5, aj, bm int32
	var ak, bn, bo, c6, c7, l, n, w, bp, bq, br, bs, bt, al, c8, H int32
	var c9, bu, bv, bw, am, an, ao, da, db, o, bx, by, dc, dd, de, I int32
	var ap, aq, bz, bA, bB, bC, x, ar, bD, bE, df, dg, dh, di, as, J int32
	var bF, dj, h, at, bG, au, bH, dk, bI, av, aw, dl, dm, dn, do, dp int32
	var ax, bJ, ay, bK, bL, dq, dr, p, q, y, bM, bN, bO, bP, bQ, az int32
	var ds, K, dt, bR, bS, bT, aA, aB, aC, du, bU, L, dv, dw, dx, dy int32
	var dz, N, bV, dA, bW, c, dB, bX, O, dC, dD, dE, dF, dG, P, bY int32
	var dH, bZ, d, dI, aD, aE, b0, b1, b2, b3, z, aF, b4, b5, dJ, Q int32
	var b6, b7, dK, i, aG, b8, aH, b9, dL, ca, aI, aJ, dM, dN, dO, dP int32
	var dQ, aK, cb, aL, cc, cd, dR, dS, r, s, A, ce, cf, cg, ch, ci int32
	var aM, dT, R, dU, cj, ck, cl, aN, aO, aP, aQ, aR, cm, cn, co, cp int32
	var B, aS, cq, cr, dV, S, cs, ct, dW, j, aT, cu, aU, cv, dX, cw int32
	var aV, aW, dY, dZ, d0, d1, d2, aX, cx, aY, cy, cz, d3, d4, t, u int32
	var C, cA, cB, cC, cD, cE, aZ, d5, T, d6, cF, cG, cH, a0, a1, a2 int32
	var U, d7, V, d8, cI, cJ, cK, cL int32
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo int64
	var ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE int64
	var eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU int64
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa int64
	var fb, fc, fd, fe, ff, fg, fh, fi, fj, fk int64
	cM = m.G0
	b = cM - 256
	m.G0 = b
	switch l1 {
	default:
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto B
	case 5:
		goto C
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741824 <= a3 {
		X = W
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a3 + 1
	cN = *(*int32)(unsafe.Add(a, uint32(l2)))
	X = cN
D:
	cO = *(*int32)(unsafe.Add(a, uint32(X)+8))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a4
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 255
	a5 = Fn2392(m, b+88)
	a = m.M
	if a5 == e {
		goto E
	}
	D = m.Env.Malloc(m, int32(16))
	a = m.M
	if D != 0 {
		goto F
	}
	Fn194(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn193(m, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn193(m, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 256
	return
j:
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
	goto a
I:
	Fn2396(m, l0+8, l3, bX)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cK {
		goto a
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = cL
	if cL != 0 {
		goto a
	}
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	V = b + 216
	fd = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(V)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(V)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = fk
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d8
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	cI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cI {
		goto a
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = cJ
	if cJ == 0 {
		goto j
	}
	goto a
J:
	Fn189(m, b+216)
	a = m.M
	goto k
K:
	Fn2396(m, l0+8, l3, bU)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	U = b + 176
	e5 = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(U)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(U)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(U)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = fc
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto a
L:
	Fn189(m, b+176)
	a = m.M
	goto l
b:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cA != -1 {
		goto M
	}
	a0 = t
	a1 = u
	a2 = C
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cA
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = e4
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(E))) = a8
	co = 1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = E
	cp = 4
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cp
	eV = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eY
	B = co
	aS = cp
	cq = E
O:
	cr = Fn2393(m, b+120)
	a = m.M
	if cr == 0 {
		goto P
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if B != dV {
		aX = cq
		goto n
	}
	S = b + 156
	cs = 1
	ct = 4
	dW = m.G0
	j = dW - 16
	m.G0 = j
	aT = cs + B
	if uint32(cs) <= uint32(aT) {
		goto Q
	}
	cu = 0
	Fn257(m, cu, cu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	aQ = 4
	aR = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cm = *(*int32)(unsafe.Add(a, uint32(aR)))
	if cm <= 1073741823 {
		goto S
	}
	t = f
	u = aQ
	C = 0
	goto b
c:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ce != -1 {
		goto T
	}
	aN = r
	aO = s
	aP = A
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aN
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ce
	eS = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = eU
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(D))) = a5
	b2 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = D
	b3 = 4
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b3
	eL = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eO
	z = b2
	aF = b3
	b4 = D
U:
	b5 = Fn2392(m, b+120)
	a = m.M
	if b5 == 0 {
		goto V
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if z != dJ {
		aK = b4
		goto p
	}
	Q = b + 156
	b6 = 1
	b7 = 4
	dK = m.G0
	i = dK - 16
	m.G0 = i
	aG = b6 + z
	if uint32(b6) <= uint32(aG) {
		goto W
	}
	b8 = 0
	Fn257(m, b8, b8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aD = 4
	aE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	b0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if b0 <= 1073741823 {
		goto X
	}
	r = e
	s = aD
	A = 0
	goto c
C:
	bX = m.Env.PyObject_GetIter(m, l2)
	a = m.M
	if bX != 0 {
		goto I
	}
	O = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if O == 0 {
		goto J
	}
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[3])))
	if dE == 2 {
		goto Y
	}
	Fn187(m, b+255)
	a = m.M
Y:
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[4])))
	if dD == dG {
		goto G
	}
	P = b + 216
	bY = 0
	dH = m.G0
	bZ = 48
	d = dH - bZ
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(bY)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(bY)
	dI = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(dI)
	Fn3039(m, d+36, d+47)
	a = m.M
	eH = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(P))) = eK
	m.G0 = d + bZ
	goto k
B:
	du = *(*int32)(unsafe.Add(a, uint32(l2)))
	bU = m.Env.PyObject_GetIter(m, du)
	a = m.M
	if bU != 0 {
		goto K
	}
	L = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if L == 0 {
		goto L
	}
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[3])))
	if dx == 2 {
		goto Z
	}
	Fn187(m, b+255)
	a = m.M
Z:
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[4])))
	if dw == dz {
		goto H
	}
	N = b + 176
	bV = 0
	dA = m.G0
	bW = 48
	c = dA - bW
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(bV)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(bV)
	dB = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(dB)
	Fn3039(m, c+36, c+47)
	a = m.M
	eD = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(N))) = eG
	m.G0 = c + bW
	goto l
A:
	da = *(*int32)(unsafe.Add(a, uint32(l2)))
	db = Fn366(m, da)
	a = m.M
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = o
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bx
	er = *(*int64)(unsafe.Add(a, uint32(l3)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = et
	*(*int32)(unsafe.Add(a, uint32(b))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 255
	by = Fn2395(m, b+16)
	a = m.M
	if by == o {
		goto aa
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	if dd != -1 {
		goto ab
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn467(m, b+88, de)
	a = m.M
ab:
	I = m.Env.Malloc(m, int32(16))
	a = m.M
	if I != 0 {
		goto ac
	}
	Fn194(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a9 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a9 + 1
ad:
	cR = Fn361(m, aa)
	a = m.M
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = k
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ba
	ef = *(*int64)(unsafe.Add(a, uint32(l3)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eh
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 255
	bb = Fn2394(m, b+16)
	a = m.M
	if bb == k {
		goto ae
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if cT != -1 {
		goto af
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn467(m, b+88, cU)
	a = m.M
af:
	F = m.Env.Malloc(m, int32(16))
	a = m.M
	if F != 0 {
		goto ag
	}
	Fn194(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741824 <= a6 {
		Z = Y
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a6 + 1
	cP = *(*int32)(unsafe.Add(a, uint32(l2)))
	Z = cP
ah:
	cQ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a7
	ec = *(*int64)(unsafe.Add(a, uint32(l3)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 255
	a8 = Fn2393(m, b+88)
	a = m.M
	if a8 == f {
		goto R
	}
	E = m.Env.Malloc(m, int32(16))
	a = m.M
	if E != 0 {
		goto N
	}
	Fn194(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bp != -1 {
		goto ai
	}
	am = w
	an = n
	ao = l
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bp
	eo = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = eq
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
ag:
	*(*int32)(unsafe.Add(a, uint32(F))) = bb
	be = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	bf = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	ei = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ek
	v = be
	ad = bf
	bg = F
aj:
	bh = Fn2394(m, b+88)
	a = m.M
	if bh == 0 {
		goto ak
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v != cV {
		aj = bg
		goto r
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	if cX != -1 {
		goto al
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn467(m, b+156, cY)
	a = m.M
al:
	ae = 4
	G = b + ae
	bi = 1
	cZ = m.G0
	g = cZ - 16
	m.G0 = g
	af = bi + v
	if uint32(bi) <= uint32(af) {
		goto am
	}
	bj = 0
	Fn257(m, bj, bj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	ab = 4
	ac = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if !(bc <= 1073741823) {
		l = k
		n = ab
		w = 0
		goto d
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bd
	if bd != 0 {
		l = k
		n = ab
		w = 0
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	l = k
	n = ab
	w = 0
	goto d
ak:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bn {
		goto s
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bo
	if bo != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
s:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = v
	n = c7
	w = c6
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(aj+ad))) = bh
	bm = v + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bm
	v = bm
	ad = ad + 4
	bg = aj
	goto aj
an:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = c5
	goto r
am:
	ag = 4
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	c0 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bl = bk << 1
	if uint32(af) < uint32(bl) {
		goto ao
	}
	ah = af
ap:
	if uint32(ah) < uint32(ag) {
		goto aq
	}
	ai = ah
ar:
	Fn259(m, g+ag, bk, c0, ai, ae, ae)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if c1 != 1 {
		goto as
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, c2, c3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	ah = bl
	goto ap
aq:
	ai = ag
	goto ar
as:
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(G))) = ai
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = c4
	m.G0 = g + 16
	goto an
ai:
	el = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = en
	bq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	br = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if l == 0 {
		goto at
	}
	bt = l
	al = n
au:
	c8 = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(al)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[1])))
	if 0 < c9 {
		goto av
	}
	Fn224(m, H)
	a = m.M
f:
	bw = bt + -1
	if bw != 0 {
		bt = bw
		al = al + 4
		goto au
	}
at:
	if w == 0 {
		am = bs
		an = br
		ao = bq
		goto q
	}
	m.Env.Free(m, n)
	a = m.M
	am = bs
	an = br
	ao = bq
	goto q
av:
	bu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bu {
		goto f
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bv
	if bv != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto f
e:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bM != -1 {
		goto aw
	}
	aA = y
	aB = q
	aC = p
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bM
	eA = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = eC
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(I))) = by
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	bC = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bC
	eu = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ew
	x = bB
	ar = bC
	bD = I
ax:
	bE = Fn2395(m, b+88)
	a = m.M
	if bE == 0 {
		goto ay
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if x != df {
		ax = bD
		goto u
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	if dh != -1 {
		goto az
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn467(m, b+156, di)
	a = m.M
az:
	as = 4
	J = b + as
	bF = 1
	dj = m.G0
	h = dj - 16
	m.G0 = h
	at = bF + x
	if uint32(bF) <= uint32(at) {
		goto aA
	}
	bG = 0
	Fn257(m, bG, bG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	ap = 4
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(aq)))
	if !(bz <= 1073741823) {
		p = o
		q = ap
		y = 0
		goto e
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bA
	if bA != 0 {
		p = o
		q = ap
		y = 0
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	p = o
	q = ap
	y = 0
	goto e
ay:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bK {
		goto v
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bL
	if bL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
v:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = x
	q = dr
	y = dq
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(ax+ar))) = bE
	bJ = x + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bJ
	x = bJ
	ar = ar + 4
	bD = ax
	goto ax
aB:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ax = dp
	goto u
aA:
	au = 4
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	dk = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bI = bH << 1
	if uint32(at) < uint32(bI) {
		goto aC
	}
	av = at
aD:
	if uint32(av) < uint32(au) {
		goto aE
	}
	aw = av
aF:
	Fn259(m, h+au, bH, dk, aw, as, as)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if dl != 1 {
		goto aG
	}
	dm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn257(m, dm, dn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	av = bI
	goto aD
aE:
	aw = au
	goto aF
aG:
	do = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(J))) = aw
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = do
	m.G0 = h + 16
	goto aB
aw:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ez
	bN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if p == 0 {
		goto aH
	}
	bQ = p
	az = q
aI:
	ds = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(az)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[1])))
	if 0 < dt {
		goto aJ
	}
	Fn224(m, K)
	a = m.M
g:
	bT = bQ + -1
	if bT != 0 {
		bQ = bT
		az = az + 4
		goto aI
	}
aH:
	if y == 0 {
		aA = bP
		aB = bO
		aC = bN
		goto t
	}
	m.Env.Free(m, q)
	a = m.M
	aA = bP
	aB = bO
	aC = bN
	goto t
aJ:
	bR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bR {
		goto g
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bS
	if bS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto g
X:
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = b1
	if b1 != 0 {
		r = e
		s = aD
		A = 0
		goto c
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	r = e
	s = aD
	A = 0
	goto c
V:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cc = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cc {
		goto w
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cd
	if cd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
w:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+160))
	r = z
	s = dS
	A = dR
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(aK+aF))) = b5
	cb = z + 1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cb
	z = cb
	aF = aF + 4
	b4 = aK
	goto U
aK:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aK = dQ
	goto p
W:
	aH = 4
	b9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	dL = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ca = b9 << 1
	if uint32(aG) < uint32(ca) {
		goto aL
	}
	aI = aG
aM:
	if uint32(aI) < uint32(aH) {
		goto aN
	}
	aJ = aI
aO:
	Fn259(m, i+aH, b9, dL, aJ, b7, b7)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if dM != 1 {
		goto aP
	}
	dN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, dN, dO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	aI = ca
	goto aM
aN:
	aJ = aH
	goto aO
aP:
	dP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aJ
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = dP
	m.G0 = i + 16
	goto aK
T:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eR
	cf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if r == 0 {
		goto aQ
	}
	ci = r
	aM = s
aR:
	dT = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aM)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[1])))
	if 0 < dU {
		goto aS
	}
	Fn224(m, R)
	a = m.M
h:
	cl = ci + -1
	if cl != 0 {
		ci = cl
		aM = aM + 4
		goto aR
	}
aQ:
	if A == 0 {
		aN = cf
		aO = cg
		aP = ch
		goto o
	}
	m.Env.Free(m, s)
	a = m.M
	aN = cf
	aO = cg
	aP = ch
	goto o
aS:
	cj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cj {
		goto h
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ck
	if ck != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto h
S:
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cn
	if cn != 0 {
		t = f
		u = aQ
		C = 0
		goto b
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	t = f
	u = aQ
	C = 0
	goto b
P:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cy = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cy {
		goto x
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = cz
	if cz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
x:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	t = B
	u = d4
	C = d3
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(aX+aS))) = cr
	cx = B + 1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cx
	B = cx
	aS = aS + 4
	cq = aX
	goto O
aT:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aX = d2
	goto n
Q:
	aU = 4
	cv = *(*int32)(unsafe.Add(a, uint32(S)))
	dX = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cw = cv << 1
	if uint32(aT) < uint32(cw) {
		goto aU
	}
	aV = aT
aV:
	if uint32(aV) < uint32(aU) {
		goto aW
	}
	aW = aV
aX:
	Fn259(m, j+aU, cv, dX, aW, ct, ct)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if dY != 1 {
		goto aY
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn257(m, dZ, d0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	aV = cw
	goto aV
aW:
	aW = aU
	goto aX
aY:
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(S))) = aW
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = d1
	m.G0 = j + 16
	goto aT
M:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e1
	cB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		goto aZ
	}
	cE = t
	aZ = u
a0:
	d5 = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aZ)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[1])))
	if 0 < d6 {
		goto a1
	}
	Fn224(m, T)
	a = m.M
i:
	cH = cE + -1
	if cH != 0 {
		cE = cH
		aZ = aZ + 4
		goto a0
	}
aZ:
	if C == 0 {
		a0 = cB
		a1 = cC
		a2 = cD
		goto m
	}
	m.Env.Free(m, u)
	a = m.M
	a0 = cB
	a1 = cC
	a2 = cD
	goto m
a1:
	cF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cF {
		goto i
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cG
	if cG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto i
}
func Fn2141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, cQ, b, cR, bw, bx, cS, aN, by, bz, ac, cT, aO, bA, bB, ad int32
	var cU, cV, cW, cX, bC, aP, Y, cY, bD, cZ, bE, c0, k, bF, c1, c2 int32
	var bG, bH, bI, bJ, bK, aQ, aq, bL, aR, bM, aS, F, y, c, j, p int32
	var l, t, r, n, q, z, A, B, bN, c3, c4, C, D, f, g, h int32
	var aT, bO, bP, aU, c5, c6, c7, bQ, bR, ar, c8, bS, bT, bU, as, at int32
	var aV, aW, s, au, c9, ae, bV, da, db, aX, av, dc, N, aY, bW, dd int32
	var bX, aZ, de, df, dg, dh, di, a0, af, bY, aw, ax, bZ, a1, dj, O int32
	var a2, b0, dk, b1, a3, dl, dm, dn, do, dp, ay, Z, b2, dq, az, dr int32
	var P, a4, b3, ds, b4, a5, dt, du, dv, dw, b5, a6, aA, b6, ag, b7 int32
	var dx, dy, dz, dA, b8, dB, aB, aC, b9, dC, a7, ca, cb, aD, dD, dE int32
	var dF, dG, dH, aE, cc, dI, cd, o, dJ, dK, dL, dM, dN, dO, a8, a9 int32
	var ce, cf, ba, bb, bc, bd, be, d, bf, i, E, e, cg, ch, dP, dQ int32
	var ci, cj, G, H, bg, bh, ck, cl, cm, cn, Q, ah, dR, co, dS, dT int32
	var dU, dV, cp, cq, dW, aF, cr, dX, bi, dY, cs, aG, ct, cu, R, bj int32
	var cv, dZ, ai, d0, aH, d1, S, bk, cw, bl, cx, d2, cy, bm, bn, d3 int32
	var d4, d5, d6, d7, d8, bo, bp, cz, bq, cA, br, cB, aI, aJ, cC, bs int32
	var d9, T, bt, cD, ea, cE, bu, eb, ec, ed, ee, ef, aK, aa, cF, aL int32
	var cG, cH, cI, aM, bv, aj, ak, al, eg, eh, cJ, cK, U, V, W, X int32
	var ei, ej, cL, cM, am, an, ao, ap, ek, u, v, w, x, cN, cO, I int32
	var J, K, L, cP int32
	var el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA int64
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int64
	var eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0 int64
	ab = 0
	cQ = m.G0
	b = cQ - 368
	m.G0 = b
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if bw == 2 {
		goto A
	}
	bx = bw
B:
	if bx&1 != 0 {
		goto C
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cS == -2147483641 {
		goto h
	}
	aN = m.Env.Malloc(m, int32(72))
	a = m.M
	if aN == 0 {
		goto D
	}
	by = b + 216
	Fn2181(m, by, l2)
	a = m.M
	bz = b + 288
	Fn2182(m, bz, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = -1
	ac = m.G1
	el = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = el
	em = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = em
	en = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ep
	base.MemoryCopy(m, aN, bz, int32(72))
	cP = aN
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cP
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
F:
	m.G0 = b + 368
	return
i:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 34359738368
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	if aP != 0 {
		goto H
	}
	bG = -2
	bH = aP
	bI = Y
	bJ = ab
	bK = ab
I:
	aQ = b + 192
	aq = 8
	bL = cW + aq
	aR = Y + aP<<5
	bM = b + 164
	aS = 0
	F = b + 344
	y = bG
	c = bH
	j = aS
	p = aS
	l = bI
	t = bJ
	r = bK
	n = aq
	q = aq
	z = ab
	A = ab
	B = ab
a:
	bN = base.B2i32(l == aR)
	if bN == 0 {
		goto J
	}
	C = aR
	D = -2
	f = z
	g = A
	h = B
K:
	if y != -2 {
		goto L
	}
	if j != 0 {
		G = j
		H = n
		goto d
	}
	if c0 == 0 {
		bO = c
		goto M
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(aT) < uint32(bE) {
		goto N
	}
	bO = aT
M:
	bP = 11
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bP
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU + 43621
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU + 42012
	c5 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = b + 367
	if c5 != 2 {
		goto O
	}
	c6 = m.G1
	b8 = c6 + 604400
P:
	dB = *(*int32)(unsafe.Add(a, uint32(b8)))
	aB = m.Env.PyObject_CallOneArg(m, dB, k)
	a = m.M
	if aB == 0 {
		goto Q
	}
	a8 = j
	a9 = n
R:
	ce = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ce {
		goto j
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cf
	if cf != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if aB != 0 {
		goto S
	}
	eO = *(*int64)(unsafe.Add(a, uint32(aQ)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eQ
	Fn1266(m, b+36)
	a = m.M
	I = 1
	J = aB
	K = a8
	L = a9
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	eY = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e0
	goto F
T:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if cU != 2 {
		goto i
	}
	cV = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(cV)
	goto i
C:
	cT = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cT == -2147483641 {
		goto h
	}
	aO = m.Env.Malloc(m, int32(72))
	a = m.M
	if aO == 0 {
		goto T
	}
	bA = b + 216
	Fn2181(m, bA, l2)
	a = m.M
	bB = b + 288
	Fn2182(m, bB, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = -1
	ad = m.G1
	eq = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = er
	es = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = es
	et = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eu
	base.MemoryCopy(m, aO, bB, int32(72))
	cP = aO
	goto E
A:
	bx = cR
	goto B
b:
	Fn1266(m, b+36)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cN {
		I = u
		J = v
		K = w
		L = x
		goto c
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cO
	if cO != 0 {
		I = u
		J = v
		K = w
		L = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	I = u
	J = v
	K = w
	L = x
	goto c
G:
	ek = m.G1
	Fn167(m, ek+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	c1 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bG = -1
	bH = c2
	bI = Y + 32
	bJ = Y + 16
	bK = c1
	goto I
J:
	c3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	C = l + 32
	D = -1
	f = l + 16
	g = c3
	h = c4
	goto K
e:
	y = D
	c = h
	j = am
	p = an
	l = C
	t = f
	r = g
	n = ao
	q = ap
	z = f
	A = g
	B = h
	goto a
k:
	switch R {
	case 0:
		goto U
	default:
	case 2:
		goto V
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eX
	aj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+112))
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if e == 0 {
		u = R
		v = al
		w = aj
		x = ak
		goto b
	}
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[1])))
	if 0 < eh {
		goto W
	}
	Fn224(m, e)
	a = m.M
	u = R
	v = al
	w = aj
	x = ak
	goto b
X:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn194(m, 1, 11)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cu = 1
	u = 0
	v = cu
	w = cu
	x = ct
	goto b
Z:
	if cZ == 0 {
		y = D
		c = h
		j = d
		p = Q
		l = C
		t = f
		r = g
		n = i
		q = E
		z = f
		A = g
		B = h
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(dW) <= uint32(bD) {
		y = D
		c = h
		j = d
		p = Q
		l = C
		t = f
		r = g
		n = i
		q = E
		z = f
		A = g
		B = h
		goto a
	}
	aF = m.Env.Malloc(m, int32(11))
	a = m.M
	if aF == 0 {
		goto Y
	}
	cr = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(aF)+7)) = dX
	eU = *(*int64)(unsafe.Add(a, uint32(cr)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(aF))) = eU
	bi = m.Env.Malloc(m, int32(72))
	a = m.M
	if bi == 0 {
		goto X
	}
	dY = m.G0
	cs = 16
	aG = dY - cs
	m.G0 = aG
	Fn2181(m, aG, l2)
	a = m.M
	Fn2182(m, b+288, aG)
	a = m.M
	m.G0 = aG + cs
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = 11
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 11
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 2147483674
	base.MemoryCopy(m, bi, b+288, int32(72))
	ct = bi
	goto l
aa:
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[1])))
	if 0 < dV {
		goto ab
	}
	Fn224(m, ah)
	a = m.M
	am = d
	an = Q
	ao = i
	ap = E
	goto e
m:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+300))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+296))
	u = 1
	v = co
	w = dS
	x = dT
	goto b
n:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if e == 0 {
		goto aa
	}
	Fn544(m, b+288, k, e, ah)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if dR == 0 {
		goto Z
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eT
	co = c
	goto m
ac:
	Fn1871(m, b+104, bL, t, l3)
	a = m.M
	cm = 0
	cn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cn != -1 {
		R = cn
		bj = cm
		goto k
	}
	Q = cm
	goto n
d:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bh = 0
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ck {
		I = bh
		J = bg
		K = G
		L = H
		goto c
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cl
	if cl != 0 {
		I = bh
		J = bg
		K = G
		L = H
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	I = bh
	J = bg
	K = G
	L = H
	goto c
o:
	if l == aR {
		goto ad
	}
	cg = 0
ae:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(cg)
	if cY&1 != 0 {
		goto af
	}
	Fn1871(m, b+104, bL, t, l3)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ch == -1 {
		Q = bf
		goto n
	}
	R = ch
	bj = bf
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be
	Fn1885(m, b+88)
	a = m.M
	d = ba
	bf = bb
	i = bc
	E = bd
	e = 0
	goto o
ag:
	ba = bU
	bb = at
	bc = aV
	bd = aW
	be = s + 72
	goto f
ah:
	Fn193(m, aD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn194(m, 1, 11)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn194(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn1259(m, b+48)
	a = m.M
	am = j
	an = p
	ao = n
	ap = q
	goto e
ap:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eN
	dM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	u = bQ
	v = dO
	w = dM
	x = dN
	goto b
Q:
	aD = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if aD == 0 {
		goto aq
	}
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[3])))
	if dF == 2 {
		goto ar
	}
	Fn187(m, b+367)
	a = m.M
ar:
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[4])))
	if dE == dH {
		goto ah
	}
	aE = b + 184
	cc = 0
	dI = m.G0
	cd = 48
	o = dI - cd
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = aD
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+8)) = uint8(cc)
	*(*uint8)(unsafe.Add(a, uint32(o)+36)) = uint8(cc)
	dJ = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+47)) = uint8(dJ)
	Fn3039(m, o+36, o+47)
	a = m.M
	eH = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(aE)+24)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(aE)+16)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(aE))) = eK
	m.G0 = o + cd
as:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+188))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+184))
	a8 = dK
	a9 = dL
	goto R
at:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eG
	co = bO
	goto m
N:
	aC = m.Env.Malloc(m, int32(11))
	a = m.M
	if aC == 0 {
		goto aj
	}
	b9 = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(aC)+7)) = dC
	eD = *(*int64)(unsafe.Add(a, uint32(b9)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(aC))) = eD
	a7 = m.Env.Malloc(m, int32(72))
	a = m.M
	if a7 == 0 {
		goto ai
	}
	ca = b + 216
	Fn2181(m, ca, l2)
	a = m.M
	cb = b + 288
	Fn2182(m, cb, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+316)) = 11
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 49392123929
	base.MemoryCopy(m, a7, cb, int32(72))
	ct = a7
	goto l
O:
	dy = m.G1
	Fn446(m, b+288, dy+604396, b+216)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if dz != 0 {
		goto at
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+292))
	b8 = dA
	goto P
L:
	c7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(c7)
	Fn2214(m, b+48, cX+aq, r, c, l3)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	switch bQ + 1 {
	case 0:
	case 1:
		goto au
	default:
		goto ap
	case 3:
		goto ao
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = j
	bf = p
	i = n
	E = q
	e = dx
	goto o
au:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	bS = bR * 72
	bT = ar + bS
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bT
	if bR == 0 {
		ba = j
		bb = p
		bc = n
		bd = q
		be = ar
		goto f
	}
	bU = j
	as = 0
	at = p
	aV = n
	aW = q
av:
	s = ar + as
	au = *(*int32)(unsafe.Add(a, uint32(s+56)))
	if au == -2 {
		goto ag
	}
	ev = *(*int64)(unsafe.Add(a, uint32(s+60)))
	*(*int64)(unsafe.Add(a, uint32(bM))) = ev
	c9 = *(*int32)(unsafe.Add(a, uint32(s+68)))
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = au
	ew = *(*int64)(unsafe.Add(a, uint32(s)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(s)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(s)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eC
	ae = m.Env.Malloc(m, int32(5))
	a = m.M
	if ae == 0 {
		goto an
	}
	bV = m.G1
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[37]))))
	*(*uint8)(unsafe.Add(a, uint32(ae)+4)) = uint8(da)
	db = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(ae))) = db
	if au == -1 {
		goto aw
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aX != au {
		goto p
	}
	av = b + 160
	dc = m.G0
	N = dc - 16
	m.G0 = N
	aY = 4
	bW = *(*int32)(unsafe.Add(a, uint32(av)))
	dd = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bX = bW << 1
	if uint32(aY) < uint32(bX) {
		goto ax
	}
	aZ = aY
ay:
	Fn259(m, N+aY, bW, dd, aZ, 8, 16)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if de != 1 {
		goto az
	}
	df = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Fn257(m, df, dg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	ba = ag
	bb = ag
	bc = a6
	bd = aA
	be = bT
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bY
	base.MemoryCopy(m, b+288, b+104, int32(72))
	if c != 0 {
		goto aB
	}
	ax = 1
r:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if bZ == -1 {
		goto aC
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if a1 != bZ {
		goto s
	}
	dj = m.G0
	O = dj - 16
	m.G0 = O
	a2 = 4
	b0 = *(*int32)(unsafe.Add(a, uint32(F)))
	dk = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b1 = b0 << 1
	if uint32(a2) < uint32(b1) {
		goto aD
	}
	a3 = a2
aE:
	Fn259(m, O+a2, b0, dk, a3, 8, 16)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if dl != 1 {
		goto aF
	}
	dm = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Fn257(m, dm, dn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	af = m.Env.Malloc(m, int32(48))
	a = m.M
	if af == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(af))) = 21474836480
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 3
	bY = 1
	goto q
p:
	di = *(*int32)(unsafe.Add(a, uint32(b)+164))
	a0 = di + aX<<4
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(a0))) = 21474836480
	bY = aX + 1
	goto q
ax:
	aZ = bX
	goto ay
az:
	dh = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(av))) = aZ
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = dh
	m.G0 = N + 16
	goto p
aB:
	aw = m.Env.Malloc(m, c)
	a = m.M
	if aw == 0 {
		goto al
	}
	if c == 0 {
		ax = aw
		goto r
	}
	base.MemoryCopy(m, aw, r, c)
	ax = aw
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = b2
	base.MemoryCopy(m, b+216, b+288, int32(72))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if at != dq {
		a6 = aV
		aA = aW
		goto u
	}
	az = b + 36
	dr = m.G0
	P = dr - 16
	m.G0 = P
	a4 = 4
	b3 = *(*int32)(unsafe.Add(a, uint32(az)))
	ds = *(*int32)(unsafe.Add(a, uint32(az)+4))
	b4 = b3 << 1
	if uint32(a4) < uint32(b4) {
		goto aG
	}
	a5 = a4
aH:
	Fn259(m, P+a4, b3, ds, a5, 8, 72)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if dt != 1 {
		goto aI
	}
	du = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Fn257(m, du, dv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	Z = m.Env.Malloc(m, int32(48))
	a = m.M
	if Z == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 3
	b2 = 1
	goto t
s:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+348))
	ay = dp + a1<<4
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	b2 = a1 + 1
	goto t
aD:
	a3 = b1
	goto aE
aF:
	do = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(F))) = a3
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = do
	m.G0 = O + 16
	goto s
u:
	b6 = 72
	base.MemoryCopy(m, aA+p*72+as, b+216, b6)
	ag = at + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	b7 = as + b6
	if bS != b7 {
		bU = ag
		as = b7
		at = ag
		aV = a6
		aW = aA
		goto av
	}
	goto aA
aJ:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a6 = b5
	aA = b5
	goto u
aG:
	a5 = b4
	goto aH
aI:
	dw = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(az))) = a5
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = dw
	m.G0 = P + 16
	goto aJ
aq:
	Fn189(m, b+184)
	a = m.M
	goto as
S:
	Fn1266(m, b+36)
	a = m.M
	I = -1
	J = aB
	K = a8
	L = a9
	goto c
ad:
	cg = bF
	goto ae
af:
	if d == 0 {
		goto ac
	}
	if e == 0 {
		G = d
		H = i
		goto d
	}
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[1])))
	if !(0 < dQ) {
		Fn224(m, e)
		a = m.M
		G = d
		H = i
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		G = d
		H = i
		goto d
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cj
	if cj != 0 {
		G = d
		H = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	G = d
	H = i
	goto d
ab:
	cp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cp {
		y = D
		c = h
		j = d
		p = Q
		l = C
		t = f
		r = g
		n = i
		q = E
		z = f
		A = g
		B = h
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cq
	if cq != 0 {
		y = D
		c = h
		j = d
		p = Q
		l = C
		t = f
		r = g
		n = i
		q = E
		z = f
		A = g
		B = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	am = d
	an = Q
	ao = i
	ap = E
	goto e
g:
	if e == 0 {
		y = D
		c = h
		j = U
		p = V
		l = C
		t = f
		r = g
		n = W
		q = X
		z = f
		A = g
		B = h
		goto a
	}
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[1])))
	if 0 < ej {
		goto aK
	}
	Fn224(m, e)
	a = m.M
	am = U
	an = V
	ao = W
	ap = X
	goto e
aL:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn1259(m, b+104)
	a = m.M
	U = d
	V = bj
	W = i
	X = E
	goto g
U:
	if base.B2i32(bF&255 != aS)&bN != 0 {
		goto aN
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+116))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(ai) <= uint32(d0-d) {
		goto aO
	}
	aH = b + 36
	d1 = m.G0
	S = d1 - 16
	m.G0 = S
	bk = ai + d
	if uint32(ai) <= uint32(bk) {
		goto aP
	}
	cw = 0
	Fn257(m, cw, cw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Fn1266(m, b+104|4)
	a = m.M
	U = d
	V = bj
	W = i
	X = E
	goto g
v:
	if dZ == 0 {
		goto aQ
	}
	m.Env.Free(m, cv)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aM
	U = aM
	V = aM
	W = bv
	X = bv
	goto g
w:
	cz = 72
	bq = cv
	cA = bo
	br = bp + bo*cz
	cB = ai * cz
aR:
	base.MemoryCopy(m, b+288, bq, int32(72))
	if c != 0 {
		goto aS
	}
	aJ = 1
x:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if cC == -1 {
		goto aT
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if bs != cC {
		goto y
	}
	d9 = m.G0
	T = d9 - 16
	m.G0 = T
	bt = 4
	cD = *(*int32)(unsafe.Add(a, uint32(F)))
	ea = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cE = cD << 1
	if uint32(bt) < uint32(cE) {
		goto aU
	}
	bu = bt
aV:
	Fn259(m, T+bt, cD, ea, bu, 8, 16)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if eb != 1 {
		goto aW
	}
	ec = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(T)+12))
	Fn257(m, ec, ed)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	if ai == 0 {
		aM = d
		bv = i
		goto v
	}
	bo = d
	bp = i
	goto w
aX:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bo = d8
	bp = d7
	goto w
aP:
	bl = 4
	cx = *(*int32)(unsafe.Add(a, uint32(aH)))
	d2 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	cy = cx << 1
	if uint32(bk) < uint32(cy) {
		goto aY
	}
	bm = bk
aZ:
	if uint32(bm) < uint32(bl) {
		goto a0
	}
	bn = bm
a1:
	Fn259(m, S+bl, cx, d2, bn, 8, 72)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if d3 != 1 {
		goto a2
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	Fn257(m, d4, d5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	bm = cy
	goto aZ
a0:
	bn = bl
	goto a1
a2:
	d6 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bn
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = d6
	m.G0 = S + 16
	goto aX
a3:
	aM = cH
	bv = bp
	goto v
aS:
	aI = m.Env.Malloc(m, c)
	a = m.M
	if aI == 0 {
		goto aM
	}
	if c == 0 {
		aJ = aI
		goto x
	}
	base.MemoryCopy(m, aI, r, c)
	aJ = aI
	goto x
z:
	aL = 72
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cF
	cG = b + 216
	base.MemoryCopy(m, cG, b+288, aL)
	base.MemoryCopy(m, br, cG, aL)
	cH = cA + 1
	cI = cB + -72
	if cI != 0 {
		bq = bq + aL
		cA = cH
		br = br + aL
		cB = cI
		goto aR
	}
	goto a3
aT:
	aa = m.Env.Malloc(m, int32(48))
	a = m.M
	if aa == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 3
	cF = 1
	goto z
y:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+348))
	aK = ef + bs<<4
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	cF = bs + 1
	goto z
aU:
	bu = cE
	goto aV
aW:
	ee = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ee
	m.G0 = T + 16
	goto y
W:
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cJ {
		u = R
		v = al
		w = aj
		x = ak
		goto b
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cK
	if cK != 0 {
		u = R
		v = al
		w = aj
		x = ak
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	u = R
	v = al
	w = aj
	x = ak
	goto b
aK:
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cL {
		y = D
		c = h
		j = U
		p = V
		l = C
		t = f
		r = g
		n = W
		q = X
		z = f
		A = g
		B = h
		goto a
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cM
	if cM != 0 {
		y = D
		c = h
		j = U
		p = V
		l = C
		t = f
		r = g
		n = W
		q = X
		z = f
		A = g
		B = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	am = U
	an = V
	ao = W
	ap = X
	goto e
}
func Fn2142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, cP, b, cQ, bw, bx, cR, aN, by, bz, ac, cS, aO, bA, bB, ad int32
	var cT, cU, cV, cW, bC, aP, Y, cX, bD, cY, bE, cZ, k, bF, c0, c1 int32
	var bG, bH, bI, bJ, bK, aQ, aq, bL, aR, bM, aS, F, y, c, j, p int32
	var l, t, r, n, q, z, A, B, bN, c2, c3, C, D, f, g, h int32
	var aT, bO, aU, c4, c5, c6, bP, bQ, ar, c7, bR, bS, bT, as, at, aV int32
	var aW, s, au, c8, ae, bU, c9, da, aX, av, db, N, aY, bV, dc, bW int32
	var aZ, dd, de, df, dg, dh, a0, af, bX, aw, ax, bY, a1, di, O, a2 int32
	var bZ, dj, b0, a3, dk, dl, dm, dn, do, ay, Z, b1, dp, az, dq, P int32
	var a4, b2, dr, b3, a5, ds, dt, du, dv, b4, a6, aA, b5, ag, b6, dw int32
	var dx, dy, dz, b7, dA, aB, aC, b8, dB, dC, a7, b9, ca, aD, dD, dE int32
	var dF, dG, dH, aE, cb, dI, cc, o, dJ, dK, dL, dM, dN, dO, a8, a9 int32
	var cd, ce, ba, bb, bc, bd, be, d, bf, i, E, e, cf, cg, dP, dQ int32
	var ch, ci, G, H, bg, bh, cj, ck, cl, cm, Q, ah, dR, cn, dS, dT int32
	var dU, dV, co, cp, dW, aF, cq, dX, dY, bi, dZ, cr, aG, cs, ct, R int32
	var bj, cu, d0, ai, d1, aH, d2, S, bk, cv, bl, cw, d3, cx, bm, bn int32
	var d4, d5, d6, d7, d8, d9, bo, bp, cy, bq, cz, br, cA, aI, aJ, cB int32
	var bs, ea, T, bt, cC, eb, cD, bu, ec, ed, ee, ef, eg, aK, aa, cE int32
	var aL, cF, cG, cH, aM, bv, aj, ak, al, eh, ei, cI, cJ, U, V, W int32
	var X, ej, ek, cK, cL, am, an, ao, ap, el, u, v, w, x, cM, cN int32
	var I, J, K, L, cO int32
	var em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB int64
	var eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR int64
	var eS, eT, eU, eV, eW, eX, eY, eZ int64
	ab = 0
	cP = m.G0
	b = cP - 368
	m.G0 = b
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if bw == 2 {
		goto A
	}
	bx = bw
B:
	if bx&1 != 0 {
		goto C
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cR == -2147483641 {
		goto h
	}
	aN = m.Env.Malloc(m, int32(72))
	a = m.M
	if aN == 0 {
		goto D
	}
	by = b + 216
	Fn2181(m, by, l2)
	a = m.M
	bz = b + 288
	Fn2182(m, bz, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = -1
	ac = m.G1
	em = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = em
	en = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eq
	base.MemoryCopy(m, aN, bz, int32(72))
	cO = aN
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cO
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
F:
	m.G0 = b + 368
	return
i:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 34359738368
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	if aP != 0 {
		goto H
	}
	bG = -2
	bH = aP
	bI = Y
	bJ = ab
	bK = ab
I:
	aQ = b + 192
	aq = 8
	bL = cV + aq
	aR = Y + aP<<5
	bM = b + 164
	aS = 0
	F = b + 344
	y = bG
	c = bH
	j = aS
	p = aS
	l = bI
	t = bJ
	r = bK
	n = aq
	q = aq
	z = ab
	A = ab
	B = ab
a:
	bN = base.B2i32(l == aR)
	if bN == 0 {
		goto J
	}
	C = aR
	D = -2
	f = z
	g = A
	h = B
K:
	if y != -2 {
		goto L
	}
	if j != 0 {
		G = j
		H = n
		goto d
	}
	if cZ == 0 {
		bO = c
		goto M
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(aT) < uint32(bE) {
		goto N
	}
	bO = aT
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 11
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU + 43621
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU + 42036
	c4 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = b + 367
	if c4 != 2 {
		goto O
	}
	c5 = m.G1
	b7 = c5 + 604424
P:
	dA = *(*int32)(unsafe.Add(a, uint32(b7)))
	aB = m.Env.PyObject_CallOneArg(m, dA, k)
	a = m.M
	if aB == 0 {
		goto Q
	}
	a8 = j
	a9 = n
R:
	cd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cd {
		goto j
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ce
	if ce != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if aB != 0 {
		goto S
	}
	eO = *(*int64)(unsafe.Add(a, uint32(aQ)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eQ
	Fn1266(m, b+36)
	a = m.M
	I = 1
	J = aB
	K = a8
	L = a9
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	eX = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eZ
	goto F
T:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if cT != 2 {
		goto i
	}
	cU = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(cU)
	goto i
C:
	cS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cS == -2147483641 {
		goto h
	}
	aO = m.Env.Malloc(m, int32(72))
	a = m.M
	if aO == 0 {
		goto T
	}
	bA = b + 216
	Fn2181(m, bA, l2)
	a = m.M
	bB = b + 288
	Fn2182(m, bB, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = -1
	ad = m.G1
	er = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = er
	es = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = es
	et = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ev
	base.MemoryCopy(m, aO, bB, int32(72))
	cO = aO
	goto E
A:
	bx = cQ
	goto B
b:
	Fn1266(m, b+36)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cM {
		I = u
		J = v
		K = w
		L = x
		goto c
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cN
	if cN != 0 {
		I = u
		J = v
		K = w
		L = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	I = u
	J = v
	K = w
	L = x
	goto c
G:
	el = m.G1
	Fn167(m, el+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	c0 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bG = -1
	bH = c1
	bI = Y + 32
	bJ = Y + 16
	bK = c0
	goto I
J:
	c2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	C = l + 32
	D = -1
	f = l + 16
	g = c2
	h = c3
	goto K
e:
	y = D
	c = h
	j = am
	p = an
	l = C
	t = f
	r = g
	n = ao
	q = ap
	z = f
	A = g
	B = h
	goto a
k:
	switch R {
	case 0:
		goto U
	default:
	case 2:
		goto V
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eW
	aj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+112))
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if e == 0 {
		u = R
		v = al
		w = aj
		x = ak
		goto b
	}
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[1])))
	if 0 < ei {
		goto W
	}
	Fn224(m, e)
	a = m.M
	u = R
	v = al
	w = aj
	x = ak
	goto b
X:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn194(m, 1, 7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ct = 1
	u = 0
	v = ct
	w = ct
	x = cs
	goto b
Z:
	if cY == 0 {
		y = D
		c = h
		j = d
		p = Q
		l = C
		t = f
		r = g
		n = i
		q = E
		z = f
		A = g
		B = h
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(dW) <= uint32(bD) {
		y = D
		c = h
		j = d
		p = Q
		l = C
		t = f
		r = g
		n = i
		q = E
		z = f
		A = g
		B = h
		goto a
	}
	aF = m.Env.Malloc(m, int32(7))
	a = m.M
	if aF == 0 {
		goto Y
	}
	cq = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(aF)+3)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(aF))) = dY
	bi = m.Env.Malloc(m, int32(72))
	a = m.M
	if bi == 0 {
		goto X
	}
	dZ = m.G0
	cr = 16
	aG = dZ - cr
	m.G0 = aG
	Fn2181(m, aG, l2)
	a = m.M
	Fn2182(m, b+288, aG)
	a = m.M
	m.G0 = aG + cr
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 2147483674
	base.MemoryCopy(m, bi, b+288, int32(72))
	cs = bi
	goto l
aa:
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[1])))
	if 0 < dV {
		goto ab
	}
	Fn224(m, ah)
	a = m.M
	am = d
	an = Q
	ao = i
	ap = E
	goto e
m:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+300))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+296))
	u = 1
	v = cn
	w = dS
	x = dT
	goto b
n:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if e == 0 {
		goto aa
	}
	Fn544(m, b+288, k, e, ah)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if dR == 0 {
		goto Z
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eT
	cn = c
	goto m
ac:
	Fn1871(m, b+104, bL, t, l3)
	a = m.M
	cl = 0
	cm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cm != -1 {
		R = cm
		bj = cl
		goto k
	}
	Q = cl
	goto n
d:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bh = 0
	cj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cj {
		I = bh
		J = bg
		K = G
		L = H
		goto c
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ck
	if ck != 0 {
		I = bh
		J = bg
		K = G
		L = H
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	I = bh
	J = bg
	K = G
	L = H
	goto c
o:
	if l == aR {
		goto ad
	}
	cf = 0
ae:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(cf)
	if cX&1 != 0 {
		goto af
	}
	Fn1871(m, b+104, bL, t, l3)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cg == -1 {
		Q = bf
		goto n
	}
	R = cg
	bj = bf
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be
	Fn1885(m, b+88)
	a = m.M
	d = ba
	bf = bb
	i = bc
	E = bd
	e = 0
	goto o
ag:
	ba = bT
	bb = at
	bc = aV
	bd = aW
	be = s + 72
	goto f
ah:
	Fn193(m, aD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn194(m, 1, 7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn194(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn1259(m, b+48)
	a = m.M
	am = j
	an = p
	ao = n
	ap = q
	goto e
ap:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eN
	dM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	u = bP
	v = dO
	w = dM
	x = dN
	goto b
Q:
	aD = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if aD == 0 {
		goto aq
	}
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[3])))
	if dF == 2 {
		goto ar
	}
	Fn187(m, b+367)
	a = m.M
ar:
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[4])))
	if dE == dH {
		goto ah
	}
	aE = b + 184
	cb = 0
	dI = m.G0
	cc = 48
	o = dI - cc
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = aD
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+8)) = uint8(cb)
	*(*uint8)(unsafe.Add(a, uint32(o)+36)) = uint8(cb)
	dJ = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+47)) = uint8(dJ)
	Fn3039(m, o+36, o+47)
	a = m.M
	eH = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(aE)+24)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(aE)+16)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(aE))) = eK
	m.G0 = o + cc
as:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+188))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+184))
	a8 = dK
	a9 = dL
	goto R
at:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eG
	cn = bO
	goto m
N:
	aC = m.Env.Malloc(m, int32(7))
	a = m.M
	if aC == 0 {
		goto aj
	}
	b8 = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(aC)+3)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(aC))) = dC
	a7 = m.Env.Malloc(m, int32(72))
	a = m.M
	if a7 == 0 {
		goto ai
	}
	b9 = b + 216
	Fn2181(m, b9, l2)
	a = m.M
	ca = b + 288
	Fn2182(m, ca, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+316)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 32212254745
	base.MemoryCopy(m, a7, ca, int32(72))
	cs = a7
	goto l
O:
	dx = m.G1
	Fn446(m, b+288, dx+604420, b+216)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if dy != 0 {
		goto at
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b)+292))
	b7 = dz
	goto P
L:
	c6 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(c6)
	Fn2214(m, b+48, cW+aq, r, c, l3)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	switch bP + 1 {
	case 0:
	case 1:
		goto au
	default:
		goto ap
	case 3:
		goto ao
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = j
	bf = p
	i = n
	E = q
	e = dw
	goto o
au:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	bR = bQ * 72
	bS = ar + bR
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bS
	if bQ == 0 {
		ba = j
		bb = p
		bc = n
		bd = q
		be = ar
		goto f
	}
	bT = j
	as = 0
	at = p
	aV = n
	aW = q
av:
	s = ar + as
	au = *(*int32)(unsafe.Add(a, uint32(s+56)))
	if au == -2 {
		goto ag
	}
	ew = *(*int64)(unsafe.Add(a, uint32(s+60)))
	*(*int64)(unsafe.Add(a, uint32(bM))) = ew
	c8 = *(*int32)(unsafe.Add(a, uint32(s+68)))
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = au
	ex = *(*int64)(unsafe.Add(a, uint32(s)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(s)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(s)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eD
	ae = m.Env.Malloc(m, int32(5))
	a = m.M
	if ae == 0 {
		goto an
	}
	bU = m.G1
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+uint32(_consts[37]))))
	*(*uint8)(unsafe.Add(a, uint32(ae)+4)) = uint8(c9)
	da = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(ae))) = da
	if au == -1 {
		goto aw
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aX != au {
		goto p
	}
	av = b + 160
	db = m.G0
	N = db - 16
	m.G0 = N
	aY = 4
	bV = *(*int32)(unsafe.Add(a, uint32(av)))
	dc = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bW = bV << 1
	if uint32(aY) < uint32(bW) {
		goto ax
	}
	aZ = aY
ay:
	Fn259(m, N+aY, bV, dc, aZ, 8, 16)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if dd != 1 {
		goto az
	}
	de = *(*int32)(unsafe.Add(a, uint32(N)+8))
	df = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Fn257(m, de, df)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	ba = ag
	bb = ag
	bc = a6
	bd = aA
	be = bS
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bX
	base.MemoryCopy(m, b+288, b+104, int32(72))
	if c != 0 {
		goto aB
	}
	ax = 1
r:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if bY == -1 {
		goto aC
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if a1 != bY {
		goto s
	}
	di = m.G0
	O = di - 16
	m.G0 = O
	a2 = 4
	bZ = *(*int32)(unsafe.Add(a, uint32(F)))
	dj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b0 = bZ << 1
	if uint32(a2) < uint32(b0) {
		goto aD
	}
	a3 = a2
aE:
	Fn259(m, O+a2, bZ, dj, a3, 8, 16)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if dk != 1 {
		goto aF
	}
	dl = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Fn257(m, dl, dm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	af = m.Env.Malloc(m, int32(48))
	a = m.M
	if af == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(af))) = 21474836480
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 3
	bX = 1
	goto q
p:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+164))
	a0 = dh + aX<<4
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(a0))) = 21474836480
	bX = aX + 1
	goto q
ax:
	aZ = bW
	goto ay
az:
	dg = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(av))) = aZ
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = dg
	m.G0 = N + 16
	goto p
aB:
	aw = m.Env.Malloc(m, c)
	a = m.M
	if aw == 0 {
		goto al
	}
	if c == 0 {
		ax = aw
		goto r
	}
	base.MemoryCopy(m, aw, r, c)
	ax = aw
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = b1
	base.MemoryCopy(m, b+216, b+288, int32(72))
	dp = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if at != dp {
		a6 = aV
		aA = aW
		goto u
	}
	az = b + 36
	dq = m.G0
	P = dq - 16
	m.G0 = P
	a4 = 4
	b2 = *(*int32)(unsafe.Add(a, uint32(az)))
	dr = *(*int32)(unsafe.Add(a, uint32(az)+4))
	b3 = b2 << 1
	if uint32(a4) < uint32(b3) {
		goto aG
	}
	a5 = a4
aH:
	Fn259(m, P+a4, b2, dr, a5, 8, 72)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ds != 1 {
		goto aI
	}
	dt = *(*int32)(unsafe.Add(a, uint32(P)+8))
	du = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Fn257(m, dt, du)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	Z = m.Env.Malloc(m, int32(48))
	a = m.M
	if Z == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 3
	b1 = 1
	goto t
s:
	do = *(*int32)(unsafe.Add(a, uint32(b)+348))
	ay = do + a1<<4
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	b1 = a1 + 1
	goto t
aD:
	a3 = b0
	goto aE
aF:
	dn = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(F))) = a3
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = dn
	m.G0 = O + 16
	goto s
u:
	b5 = 72
	base.MemoryCopy(m, aA+p*72+as, b+216, b5)
	ag = at + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	b6 = as + b5
	if bR != b6 {
		bT = ag
		as = b6
		at = ag
		aV = a6
		aW = aA
		goto av
	}
	goto aA
aJ:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a6 = b4
	aA = b4
	goto u
aG:
	a5 = b3
	goto aH
aI:
	dv = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(az))) = a5
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = dv
	m.G0 = P + 16
	goto aJ
aq:
	Fn189(m, b+184)
	a = m.M
	goto as
S:
	Fn1266(m, b+36)
	a = m.M
	I = -1
	J = aB
	K = a8
	L = a9
	goto c
ad:
	cf = bF
	goto ae
af:
	if d == 0 {
		goto ac
	}
	if e == 0 {
		G = d
		H = i
		goto d
	}
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[1])))
	if !(0 < dQ) {
		Fn224(m, e)
		a = m.M
		G = d
		H = i
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ch {
		G = d
		H = i
		goto d
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ci
	if ci != 0 {
		G = d
		H = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	G = d
	H = i
	goto d
ab:
	co = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < co {
		y = D
		c = h
		j = d
		p = Q
		l = C
		t = f
		r = g
		n = i
		q = E
		z = f
		A = g
		B = h
		goto a
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cp
	if cp != 0 {
		y = D
		c = h
		j = d
		p = Q
		l = C
		t = f
		r = g
		n = i
		q = E
		z = f
		A = g
		B = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	am = d
	an = Q
	ao = i
	ap = E
	goto e
g:
	if e == 0 {
		y = D
		c = h
		j = U
		p = V
		l = C
		t = f
		r = g
		n = W
		q = X
		z = f
		A = g
		B = h
		goto a
	}
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[1])))
	if 0 < ek {
		goto aK
	}
	Fn224(m, e)
	a = m.M
	am = U
	an = V
	ao = W
	ap = X
	goto e
aL:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn1259(m, b+104)
	a = m.M
	U = d
	V = bj
	W = i
	X = E
	goto g
U:
	if base.B2i32(bF&255 != aS)&bN != 0 {
		goto aN
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+116))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(ai) <= uint32(d1-d) {
		goto aO
	}
	aH = b + 36
	d2 = m.G0
	S = d2 - 16
	m.G0 = S
	bk = ai + d
	if uint32(ai) <= uint32(bk) {
		goto aP
	}
	cv = 0
	Fn257(m, cv, cv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Fn1266(m, b+104|4)
	a = m.M
	U = d
	V = bj
	W = i
	X = E
	goto g
v:
	if d0 == 0 {
		goto aQ
	}
	m.Env.Free(m, cu)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aM
	U = aM
	V = aM
	W = bv
	X = bv
	goto g
w:
	cy = 72
	bq = cu
	cz = bo
	br = bp + bo*cy
	cA = ai * cy
aR:
	base.MemoryCopy(m, b+288, bq, int32(72))
	if c != 0 {
		goto aS
	}
	aJ = 1
x:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if cB == -1 {
		goto aT
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if bs != cB {
		goto y
	}
	ea = m.G0
	T = ea - 16
	m.G0 = T
	bt = 4
	cC = *(*int32)(unsafe.Add(a, uint32(F)))
	eb = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cD = cC << 1
	if uint32(bt) < uint32(cD) {
		goto aU
	}
	bu = bt
aV:
	Fn259(m, T+bt, cC, eb, bu, 8, 16)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if ec != 1 {
		goto aW
	}
	ed = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(T)+12))
	Fn257(m, ed, ee)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	if ai == 0 {
		aM = d
		bv = i
		goto v
	}
	bo = d
	bp = i
	goto w
aX:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bo = d9
	bp = d8
	goto w
aP:
	bl = 4
	cw = *(*int32)(unsafe.Add(a, uint32(aH)))
	d3 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	cx = cw << 1
	if uint32(bk) < uint32(cx) {
		goto aY
	}
	bm = bk
aZ:
	if uint32(bm) < uint32(bl) {
		goto a0
	}
	bn = bm
a1:
	Fn259(m, S+bl, cw, d3, bn, 8, 72)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if d4 != 1 {
		goto a2
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	Fn257(m, d5, d6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	bm = cx
	goto aZ
a0:
	bn = bl
	goto a1
a2:
	d7 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bn
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = d7
	m.G0 = S + 16
	goto aX
a3:
	aM = cG
	bv = bp
	goto v
aS:
	aI = m.Env.Malloc(m, c)
	a = m.M
	if aI == 0 {
		goto aM
	}
	if c == 0 {
		aJ = aI
		goto x
	}
	base.MemoryCopy(m, aI, r, c)
	aJ = aI
	goto x
z:
	aL = 72
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cE
	cF = b + 216
	base.MemoryCopy(m, cF, b+288, aL)
	base.MemoryCopy(m, br, cF, aL)
	cG = cz + 1
	cH = cA + -72
	if cH != 0 {
		bq = bq + aL
		cz = cG
		br = br + aL
		cA = cH
		goto aR
	}
	goto a3
aT:
	aa = m.Env.Malloc(m, int32(48))
	a = m.M
	if aa == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 3
	cE = 1
	goto z
y:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+348))
	aK = eg + bs<<4
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	cE = bs + 1
	goto z
aU:
	bu = cD
	goto aV
aW:
	ef = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ef
	m.G0 = T + 16
	goto y
W:
	cI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cI {
		u = R
		v = al
		w = aj
		x = ak
		goto b
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cJ
	if cJ != 0 {
		u = R
		v = al
		w = aj
		x = ak
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	u = R
	v = al
	w = aj
	x = ak
	goto b
aK:
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cK {
		y = D
		c = h
		j = U
		p = V
		l = C
		t = f
		r = g
		n = W
		q = X
		z = f
		A = g
		B = h
		goto a
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cL
	if cL != 0 {
		y = D
		c = h
		j = U
		p = V
		l = C
		t = f
		r = g
		n = W
		q = X
		z = f
		A = g
		B = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	am = U
	an = V
	ao = W
	ap = X
	goto e
}
func Fn2161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dG, b, dH, bp, aj, dI, dJ, bq, ak, br, dK, bs, dL, E, al, am int32
	var dM, an, bt, bu, dN, dO, dP, dQ, p, dR, F, G, H, bv, bw, dS int32
	var bx, by, I, dT, bz, ao, bA, o, ap, aq, dU, bB, dV, bC, dW, bD int32
	var bE, dX, w, x, y, z, dY, bF, bG, bH, bI, bJ, dZ, ar, bK, bL int32
	var d0, bM, bN, h, bO, bP, as, at, bQ, bR, au, av, bS, bT, J, d1 int32
	var bU, d2, bV, d3, aw, d4, d5, d6, ax, bW, bX, bY, K, d7, i, e int32
	var bZ, b0, ay, az, b1, b2, aA, aB, b3, b4, L, d8, b5, d9, b6, ea int32
	var aC, eb, ec, ed, aD, b7, b8, b9, N, ee, j, f, ca, cb, aE, aF int32
	var cc, cd, aG, aH, ce, cf, O, ef, cg, eg, ch, eh, aI, ei, ej, ek int32
	var aJ, ci, cj, ck, P, el, k, g, cl, cm, aK, aL, cn, co, aM, aN int32
	var cp, cq, Q, em, cr, en, cs, eo, aO, ep, eq, er, aP, ct, cu, cv int32
	var R, cw, es, et, eu, ev, cx, ew, ex, aQ, S, T, ey, t, aR, cy int32
	var cz, ez, cA, cB, aS, aT, eA, eB, eC, eD, eE, aU, eF, eG, eH, cC int32
	var eI, eJ, aV, cD, cE, eK, eL, cF, eM, eN, aW, U, V, eO, u, aX int32
	var cG, cH, eP, cI, cJ, aY, aZ, eQ, eR, eS, eT, eU, a0, eV, eW, eX int32
	var cK, eY, eZ, a1, cL, cM, e0, cN, e1, c, e2, cO, e3, e4, a2, a3 int32
	var e5, a4, e6, e7, e8, cP, e9, a5, fa, cQ, fb, d, fc, cR, fd, fe int32
	var a6, a7, ff, a8, fg, fh, fi, cS, fj, a9, fk, fl, fm, fn, fo, cT int32
	var v, ba, cU, fp, fq, fr, cV, fs, ft, bb, l, n, cW, cX, bc, bd int32
	var cY, cZ, be, bf, c0, c1, W, fu, c2, fv, c3, fw, bg, fx, fy, fz int32
	var bh, c4, c5, c6, X, A, c7, fA, fB, bi, fC, q, c8, c9, fD, bj int32
	var fE, r, da, db, fF, B, bk, dc, dd, C, de, df, bl, dg, dh, fG int32
	var fH, fI, fJ, fK, fL, fM, fN, fO, s, di, fP, fQ, dj, dk, fR, dl int32
	var dm int32
	var fS, fT, fU, fV, fW, fX, dn, fY, fZ, f0, f1, f2, bm, do, f3, f4 int64
	var Y, f5, f6, f7, D, f8, f9, ga, gb, gc, gd, dp, ge, gf, gg, gh int64
	var gi, gj, gk, gl, gm, gn, gp, gq, Z, gr, gs, gt, gu, gv, gw, gx int64
	var gy, gz, aa, gA, gB, gC, gD, gE, gF, gG, gH, gI, ab, gJ, gK, gL int64
	var gM, gN, gO, gP, gQ, gR, ac, gS, gT, gU, gV, gW, gX, gY, gZ, g0 int64
	var ad, g1, g2, g3, g4, g5, g6, g7, g8, g9, ae, ha, hb, hc, hd, he int64
	var hf, hg, hh, hi, af, hj, hk, hl, hm, hn, ho, hp, hq, hr, ag, dq int64
	var dr, ds, dt, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, bn, bo, du int64
	var dv, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ int64
	var ah, hR, hS, hT, hU, hV, hW, hX, hY, hZ, ai, h0, h1, h2, h3, h4 int64
	var h5, h6, h7, h8, h9, dw, dx, ia, ib, ic, id, ie, dy, dz, dA, dB int64
	var ig, ih, ii, ij, dC, dD, dE, dF, ik, il, im, in int64
	dG = m.G0
	b = dG - 352
	m.G0 = b
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+100)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if bp == 2 {
		goto L
	}
	aj = bp
M:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+101)))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+102)))
	Fn2222(m, b+32, l2, aj&3, dI, dJ)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bq == -1 {
		goto N
	}
	if bq != 0 {
		goto O
	}
	if aj&1 == 0 {
		goto P
	}
O:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fW
a:
	m.G0 = b + 352
	return
L:
	aj = dH
	goto M
d:
	de = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if C != 2 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = de
	goto a
m:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dc {
		goto a
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = dd
	if dd != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	goto a
n:
	gg = *(*int64)(unsafe.Add(a, uint32(b)+212))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = gg
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d0
	bM = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bN
	if bK == 2 {
		goto R
	}
	h = b + 76
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	if bO&bP != 0 {
		goto S
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	if as == at {
		goto T
	}
	J = base.B2i32(uint32(at) < uint32(as)) - base.B2i32(uint32(as) < uint32(at))
o:
	if J != 0 {
		bY = J
		goto p
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+13)))
	bU = 60
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	bV = 3600
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	aw = d1*bU + d2*bV + d3
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	ax = d4*bU + d5*bV + d6
	if aw == ax {
		goto U
	}
	K = base.B2i32(uint32(ax) < uint32(aw)) - base.B2i32(uint32(aw) < uint32(ax))
f:
	if 0 < base.I32_extend8_s(K) {
		goto V
	}
R:
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if d7 == 2 {
		goto W
	}
	i = b + 76
	e = l1 + 20
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if bZ&b0 != 0 {
		goto X
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	if ay == az {
		goto Y
	}
	L = base.B2i32(uint32(az) < uint32(ay)) - base.B2i32(uint32(ay) < uint32(az))
q:
	if L != 0 {
		b9 = L
		goto r
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+13)))
	b5 = 60
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	b6 = 3600
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(i)+14)))
	aC = d8*b5 + d9*b6 + ea
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	aD = eb*b5 + ec*b6 + ed
	if aC == aD {
		goto Z
	}
	N = base.B2i32(uint32(aD) < uint32(aC)) - base.B2i32(uint32(aC) < uint32(aD))
g:
	if -1 < base.I32_extend8_s(N) {
		goto aa
	}
W:
	ee = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if ee == 2 {
		goto ab
	}
	j = b + 76
	f = l1 + 40
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	if ca&cb != 0 {
		goto ac
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if aE == aF {
		goto ad
	}
	O = base.B2i32(uint32(aF) < uint32(aE)) - base.B2i32(uint32(aE) < uint32(aF))
s:
	if O != 0 {
		ck = O
		goto t
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(j)+13)))
	cg = 60
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	ch = 3600
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	aI = ef*cg + eg*ch + eh
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	aJ = ei*cg + ej*ch + ek
	if aI == aJ {
		goto ae
	}
	P = base.B2i32(uint32(aJ) < uint32(aI)) - base.B2i32(uint32(aI) < uint32(aJ))
h:
	if base.I32_extend8_s(P) < 0 {
		goto af
	}
ab:
	el = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if el == 2 {
		goto ag
	}
	k = b + 76
	g = l1 + 60
	cl = *(*int32)(unsafe.Add(a, uint32(g)))
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	if cl&cm != 0 {
		goto ah
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if aK == aL {
		goto ai
	}
	Q = base.B2i32(uint32(aL) < uint32(aK)) - base.B2i32(uint32(aK) < uint32(aL))
u:
	if Q != 0 {
		cv = Q
		goto v
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(k)+13)))
	cr = 60
	en = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	cs = 3600
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(k)+14)))
	aO = em*cr + en*cs + eo
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	aP = ep*cr + eq*cs + er
	if aO == aP {
		goto aj
	}
	R = base.B2i32(uint32(aP) < uint32(aO)) - base.B2i32(uint32(aO) < uint32(aP))
i:
	if base.I32_extend8_s(R) < 1 {
		goto ak
	}
ag:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if cw == 2 {
		goto j
	}
	es = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	Fn2052(m, b+272, cw, es)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if et == 0 {
		goto al
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dt
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = dt
	hs = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = ds
	ht = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = dr
	hu = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = dq
	hv = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hv
	eu = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eu
b:
	if bL == 0 {
		goto a
	}
	goto m
w:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dZ
	ge = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = gf
	ar = bH
	bK = bI
	bL = bJ
	goto n
e:
	Fn1259(m, b+32)
	a = m.M
	dp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dS
	bF = 0
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bG == -1 {
		C = bF
		goto d
	}
	bH = bF
	bI = bG
	bJ = 0
	goto w
x:
	ga = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gd
	dY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dY
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
y:
	Fn1266(m, b+200|4)
	a = m.M
	goto x
am:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 253 < uint32((dO+-1)&255) {
		goto an
	}
	dP = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(dP)
an:
	Fn2221(m, b+200, l2, 2)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	switch dQ + 1 {
	case 0:
		goto ao
	case 1:
		goto ap
	default:
	}
	Fn1259(m, b+200)
	a = m.M
	goto x
N:
	ak = b + 32 | 4
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch dK {
	default:
	case 1:
		goto aq
	case 2:
		bs = br
		goto z
	}
A:
	dL = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dL
	fX = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fX
	dn = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dn
	E = base.I32_wrap_i64(dn)
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	if al == -1 {
		C = E
		goto d
	}
	am = base.B2i32(E == 2)
	if am == 0 {
		bH = E
		bI = al
		bJ = am
		goto w
	}
	Fn469(m, b+200, b+8|4)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if dM == 0 {
		ar = E
		bK = al
		bL = am
		goto n
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f1
	Fn2022(m, b+96, b+240)
	a = m.M
	an = m.Env.Malloc(m, int32(72))
	a = m.M
	if an == 0 {
		goto am
	}
	bt = b + 120
	Fn2181(m, bt, l2)
	a = m.M
	bu = b + 272
	Fn2182(m, bu, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = -2147483574
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = f2
	dN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dN
	base.MemoryCopy(m, an, bu, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto m
z:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(bs)
	goto A
aq:
	if br&255 != 0 {
		goto A
	}
	bs = 0
	goto z
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f9
	Fn1259(m, b+32)
	a = m.M
	goto a
ap:
	I = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if I == 0 {
		goto y
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+208))
	bz = 0
	ao = bz
	bA = bz
ar:
	o = dT + ao*72
	ap = ao
as:
	aq = o + 16
	dU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if dU == -2147483583 {
		goto at
	}
	bB = ap + 1
	if I != bB {
		o = o + 72
		ap = bB
		goto as
	}
	if bA&1 != 0 {
		goto B
	}
	goto y
ao:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+204))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bm
	do = bm & 65535
	Fn1791(m, b+272, b+120)
	a = m.M
	p = base.I32_wrap_i64(int64(uint64(bm) >> 32))
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(b)+272)))
	if dR != 1 {
		goto au
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f4
	F = 1
	G = *(*int32)(unsafe.Add(a, uint32(b)+292))
	H = *(*int32)(unsafe.Add(a, uint32(b)+288))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if base.B2i32(do == 0) == 0 {
		goto av
	}
	w = F
	x = G
	y = p
	z = H
	D = Y
	goto c
au:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+274))
	if do == 0 {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bx {
		goto e
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = by
	if by != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto e
av:
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	if !(bv <= 1073741823) {
		w = F
		x = G
		y = p
		z = H
		D = Y
		goto c
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bw
	if bw != 0 {
		w = F
		x = G
		y = p
		z = H
		D = Y
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	w = F
	x = G
	y = p
	z = H
	D = Y
	goto c
aw:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+204))
	w = 0
	x = I
	y = dX
	z = aq
	D = f7
	goto c
B:
	goto aw
at:
	dV = *(*int32)(unsafe.Add(a, uint32(o)+28))
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = bC
	f5 = *(*int64)(unsafe.Add(a, uint32(o)+20))
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f5
	Fn979(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = -2147483573
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = bC
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = f6
	dW = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = dW
	bD = 1
	bE = ap + bD
	if bE != I {
		ao = bE
		bA = bD
		goto ar
	}
	goto B
C:
	Fn2202(m, l0, b+144, l2)
	a = m.M
	goto b
D:
	B = m.G1
	ia = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ie
	goto C
ax:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bj = m.G1
	fE = m.G0
	r = fE - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(r))) = bj + 461777
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bj + 495332
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b + 351
	da = m.G2
	dx = 32
	db = 8
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = base.I64_extend_i32_u(da+28)<<(uint(dx)%64) | base.I64_extend_i32_u(r+db)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = base.I64_extend_i32_u(da+db)<<(uint(dx)%64) | base.I64_extend_i32_u(r)
	fF = m.G1
	Fn217(m, fF+3518, r+16, bj+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bi = m.G1
	fC = m.G0
	q = fC - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(q))) = bi + 461777
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bi + 495332
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + 351
	c8 = m.G2
	dw = 32
	c9 = 8
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = base.I64_extend_i32_u(c8+28)<<(uint(dw)%64) | base.I64_extend_i32_u(q+c9)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = base.I64_extend_i32_u(c8+c9)<<(uint(dw)%64) | base.I64_extend_i32_u(q)
	fD = m.G1
	Fn217(m, fD+3518, q+16, bi+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if c7 == -1 {
		C = ar
		goto d
	}
	fA = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	Fn2225(m, b+272, c7, fA, bN, bM, l2)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if fB == -1 {
		C = ar
		goto d
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = h9
	goto b
al:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Fn2053(m, b+120, fl)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if fm != 2 {
		goto az
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	fo = m.G0
	cT = 16
	v = fo - cT
	m.G0 = v
	ba = m.G1
	cU = fn & 255
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(ba+490604+cU))))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(ba+599440+cU<<2)))
	*(*int32)(unsafe.Add(a, uint32(v))) = fq
	fr = m.G2
	cV = 8
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = base.I64_extend_i32_u(fr+cV)<<32 | base.I64_extend_i32_u(v)
	Fn973(m, b+240, ba+2742, v+cV)
	a = m.M
	m.G0 = v + cT
	bn = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = bo
	du = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = bn
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = bo
	hC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = du
	hD = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = dv
	hE = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = bn
	hF = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hF
	fs = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fs
	goto b
ak:
	cQ = b + 284
	fb = m.G0
	d = fb - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 4294967296
	fc = m.G2
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(fc+48)<<32 | base.I64_extend_i32_u(l1+76)
	cR = m.G1
	fd = Fn421(m, d+4, cR+517956, cR+3861, d+16)
	a = m.M
	if fd != 0 {
		goto aA
	}
	fe = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if fe != a6 {
		a8 = a6
		goto aB
	}
	a7 = 1
	Fn255(m, d+4, a6, a7, a7, a7)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a8 = ff
aB:
	fg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fh = 84
	*(*uint8)(unsafe.Add(a, uint32(fg+a8))) = uint8(fh)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a8 + 1
	fi = m.G2
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(fi+49)<<32 | base.I64_extend_i32_u(g)
	cS = m.G1
	fj = Fn421(m, d+4, cS+517956, cS+3861, d+16)
	a = m.M
	if fj == 0 {
		goto aC
	}
aA:
	a9 = m.G1
	Fn223(m, a9+461777, 55, d+31, a9+495332, a9+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	cN = b + 284
	e1 = m.G0
	c = e1 - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 4294967296
	e2 = m.G2
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(e2+48)<<32 | base.I64_extend_i32_u(l1+56)
	cO = m.G1
	e3 = Fn421(m, c+4, cO+517956, cO+3861, c+16)
	a = m.M
	if e3 != 0 {
		goto aD
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e4 != a2 {
		a4 = a2
		goto aE
	}
	a3 = 1
	Fn255(m, c+4, a2, a3, a3, a3)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = e5
aE:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e7 = 84
	*(*uint8)(unsafe.Add(a, uint32(e6+a4))) = uint8(e7)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a4 + 1
	e8 = m.G2
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(e8+49)<<32 | base.I64_extend_i32_u(f)
	cP = m.G1
	e9 = Fn421(m, c+4, cP+517956, cP+3861, c+16)
	a = m.M
	if e9 == 0 {
		goto aF
	}
aD:
	a5 = m.G1
	Fn223(m, a5+461777, 55, c+31, a5+495332, a5+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4294967296
	eL = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = base.I64_extend_i32_u(eL+48)<<32 | base.I64_extend_i32_u(l1+36)
	cF = m.G1
	eM = Fn421(m, b+272, cF+517956, cF+3861, b+200)
	a = m.M
	if eM != 0 {
		goto E
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b)+272))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if eN != aW {
		a0 = aW
		goto G
	}
	U = b + 272
	V = 1
	eO = m.G0
	u = eO - 16
	m.G0 = u
	aX = V + aW
	if uint32(V) <= uint32(aX) {
		goto aG
	}
	cG = 0
	Fn257(m, cG, cG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4294967296
	ev = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = base.I64_extend_i32_u(ev+48)<<32 | base.I64_extend_i32_u(l1+16)
	cx = m.G1
	ew = Fn421(m, b+272, cx+517956, cx+3861, b+200)
	a = m.M
	if ew != 0 {
		goto F
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b)+272))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if ex != aQ {
		aU = aQ
		goto H
	}
	S = b + 272
	T = 1
	ey = m.G0
	t = ey - 16
	m.G0 = t
	aR = T + aQ
	if uint32(T) <= uint32(aR) {
		goto aH
	}
	cy = 0
	Fn257(m, cy, cy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	K = bY
	goto f
T:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	if au == av {
		goto aI
	}
	J = base.B2i32(uint32(av) < uint32(au)) - base.B2i32(uint32(au) < uint32(av))
	goto o
S:
	if bP == 0 {
		goto aJ
	}
	gh = Fn472(m, b+92)
	a = m.M
	gi = int64(*(*int32)(unsafe.Add(a, uint32(h)+4)))
	gj = int64(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	gk = int64(*(*uint8)(unsafe.Add(a, uint32(h)+13)))
	gl = int64(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	Z = gh - gi + gj*3600 + gk*60 + gl
aK:
	if bO == 0 {
		goto aL
	}
	gr = Fn472(m, l1+16)
	a = m.M
	gs = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
	gt = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	gu = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	gv = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	aa = gr - gs + gt*3600 + gu*60 + gv
aM:
	if Z == aa {
		goto aN
	}
	K = base.B2i32(aa < Z) - base.B2i32(Z < aa)
	goto f
aJ:
	gm = int64(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	gn = Fn472(m, b+92)
	a = m.M
	gp = int64(*(*uint8)(unsafe.Add(a, uint32(h)+13)))
	gq = int64(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	Z = gm*3600 + gn + gp*60 + gq
	goto aK
aL:
	gw = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	gx = Fn472(m, l1+16)
	a = m.M
	gy = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	gz = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	aa = gw*3600 + gx + gy*60 + gz
	goto aM
aN:
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bY = base.B2i32(uint32(bR) < uint32(bQ)) - base.B2i32(uint32(bQ) < uint32(bR))
	goto p
aI:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+19)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	J = base.B2i32(uint32(bT) < uint32(bS)) - base.B2i32(uint32(bS) < uint32(bT))
	goto o
U:
	bW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = base.B2i32(uint32(bX) < uint32(bW)) - base.B2i32(uint32(bW) < uint32(bX))
	goto f
r:
	N = b9
	goto g
Y:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if aA == aB {
		goto aO
	}
	L = base.B2i32(uint32(aB) < uint32(aA)) - base.B2i32(uint32(aA) < uint32(aB))
	goto q
X:
	if b0 == 0 {
		goto aP
	}
	gA = Fn472(m, b+92)
	a = m.M
	gB = int64(*(*int32)(unsafe.Add(a, uint32(i)+4)))
	gC = int64(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	gD = int64(*(*uint8)(unsafe.Add(a, uint32(i)+13)))
	gE = int64(*(*uint8)(unsafe.Add(a, uint32(i)+14)))
	ab = gA - gB + gC*3600 + gD*60 + gE
aQ:
	if bZ == 0 {
		goto aR
	}
	gJ = Fn472(m, l1+36)
	a = m.M
	gK = int64(*(*int32)(unsafe.Add(a, uint32(e)+4)))
	gL = int64(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	gM = int64(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	gN = int64(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	ac = gJ - gK + gL*3600 + gM*60 + gN
aS:
	if ab == ac {
		goto aT
	}
	N = base.B2i32(ac < ab) - base.B2i32(ab < ac)
	goto g
aP:
	gF = int64(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	gG = Fn472(m, b+92)
	a = m.M
	gH = int64(*(*uint8)(unsafe.Add(a, uint32(i)+13)))
	gI = int64(*(*uint8)(unsafe.Add(a, uint32(i)+14)))
	ab = gF*3600 + gG + gH*60 + gI
	goto aQ
aR:
	gO = int64(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	gP = Fn472(m, l1+36)
	a = m.M
	gQ = int64(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	gR = int64(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	ac = gO*3600 + gP + gQ*60 + gR
	goto aS
aT:
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b9 = base.B2i32(uint32(b2) < uint32(b1)) - base.B2i32(uint32(b1) < uint32(b2))
	goto r
aO:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+19)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	L = base.B2i32(uint32(b4) < uint32(b3)) - base.B2i32(uint32(b3) < uint32(b4))
	goto q
Z:
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = base.B2i32(uint32(b8) < uint32(b7)) - base.B2i32(uint32(b7) < uint32(b8))
	goto g
t:
	P = ck
	goto h
ad:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(j)+18)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if aG == aH {
		goto aU
	}
	O = base.B2i32(uint32(aH) < uint32(aG)) - base.B2i32(uint32(aG) < uint32(aH))
	goto s
ac:
	if cb == 0 {
		goto aV
	}
	gS = Fn472(m, b+92)
	a = m.M
	gT = int64(*(*int32)(unsafe.Add(a, uint32(j)+4)))
	gU = int64(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	gV = int64(*(*uint8)(unsafe.Add(a, uint32(j)+13)))
	gW = int64(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	ad = gS - gT + gU*3600 + gV*60 + gW
aW:
	if ca == 0 {
		goto aX
	}
	g1 = Fn472(m, l1+56)
	a = m.M
	g2 = int64(*(*int32)(unsafe.Add(a, uint32(f)+4)))
	g3 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	g4 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	g5 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	ae = g1 - g2 + g3*3600 + g4*60 + g5
aY:
	if ad == ae {
		goto aZ
	}
	P = base.B2i32(ae < ad) - base.B2i32(ad < ae)
	goto h
aV:
	gX = int64(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	gY = Fn472(m, b+92)
	a = m.M
	gZ = int64(*(*uint8)(unsafe.Add(a, uint32(j)+13)))
	g0 = int64(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	ad = gX*3600 + gY + gZ*60 + g0
	goto aW
aX:
	g6 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	g7 = Fn472(m, l1+56)
	a = m.M
	g8 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	g9 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	ae = g6*3600 + g7 + g8*60 + g9
	goto aY
aZ:
	cc = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ck = base.B2i32(uint32(cd) < uint32(cc)) - base.B2i32(uint32(cc) < uint32(cd))
	goto t
aU:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(j)+19)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	O = base.B2i32(uint32(cf) < uint32(ce)) - base.B2i32(uint32(ce) < uint32(cf))
	goto s
ae:
	ci = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	P = base.B2i32(uint32(cj) < uint32(ci)) - base.B2i32(uint32(ci) < uint32(cj))
	goto h
v:
	R = cv
	goto i
ai:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	if aM == aN {
		goto a0
	}
	Q = base.B2i32(uint32(aN) < uint32(aM)) - base.B2i32(uint32(aM) < uint32(aN))
	goto u
ah:
	if cm == 0 {
		goto a1
	}
	ha = Fn472(m, b+92)
	a = m.M
	hb = int64(*(*int32)(unsafe.Add(a, uint32(k)+4)))
	hc = int64(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	hd = int64(*(*uint8)(unsafe.Add(a, uint32(k)+13)))
	he = int64(*(*uint8)(unsafe.Add(a, uint32(k)+14)))
	af = ha - hb + hc*3600 + hd*60 + he
a2:
	if cl == 0 {
		goto a3
	}
	hj = Fn472(m, l1+76)
	a = m.M
	hk = int64(*(*int32)(unsafe.Add(a, uint32(g)+4)))
	hl = int64(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	hm = int64(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	hn = int64(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	ag = hj - hk + hl*3600 + hm*60 + hn
a4:
	if af == ag {
		goto a5
	}
	R = base.B2i32(ag < af) - base.B2i32(af < ag)
	goto i
a1:
	hf = int64(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	hg = Fn472(m, b+92)
	a = m.M
	hh = int64(*(*uint8)(unsafe.Add(a, uint32(k)+13)))
	hi = int64(*(*uint8)(unsafe.Add(a, uint32(k)+14)))
	af = hf*3600 + hg + hh*60 + hi
	goto a2
a3:
	ho = int64(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	hp = Fn472(m, l1+76)
	a = m.M
	hq = int64(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	hr = int64(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	ag = ho*3600 + hp + hq*60 + hr
	goto a4
a5:
	cn = *(*int32)(unsafe.Add(a, uint32(k)+8))
	co = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cv = base.B2i32(uint32(co) < uint32(cn)) - base.B2i32(uint32(cn) < uint32(co))
	goto v
a0:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(k)+19)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+19)))
	Q = base.B2i32(uint32(cq) < uint32(cp)) - base.B2i32(uint32(cp) < uint32(cq))
	goto u
aj:
	ct = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(g)+8))
	R = base.B2i32(uint32(cu) < uint32(ct)) - base.B2i32(uint32(ct) < uint32(cu))
	goto i
H:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+276))
	eG = 84
	*(*uint8)(unsafe.Add(a, uint32(eF+aU))) = uint8(eG)
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aU + 1
	eH = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = base.I64_extend_i32_u(eH+49)<<32 | base.I64_extend_i32_u(l1)
	cC = m.G1
	eI = Fn421(m, b+272, cC+517956, cC+3861, b+200)
	a = m.M
	if eI != 0 {
		goto F
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eJ
	hw = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hw
	aV = m.Env.Malloc(m, int32(72))
	a = m.M
	if aV == 0 {
		goto ay
	}
	cD = b + 200
	Fn2181(m, cD, l2)
	a = m.M
	cE = b + 272
	Fn2182(m, cE, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = -2147483626
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	hx = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = hx
	eK = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eK
	base.MemoryCopy(m, aV, cE, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aV
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
a6:
	eE = *(*int32)(unsafe.Add(a, uint32(b)+280))
	aU = eE
	goto H
aH:
	cz = *(*int32)(unsafe.Add(a, uint32(S)))
	ez = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cA = 8
	cB = cz << 1
	if uint32(aR) < uint32(cB) {
		goto a7
	}
	aS = aR
a8:
	if uint32(aS) < uint32(cA) {
		goto a9
	}
	aT = aS
ba:
	Fn259(m, t+4, cz, ez, aT, T, T)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if eA != 1 {
		goto bb
	}
	eB = *(*int32)(unsafe.Add(a, uint32(t)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn257(m, eB, eC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	aS = cB
	goto a8
a9:
	aT = cA
	goto ba
bb:
	eD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(S))) = aT
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = eD
	m.G0 = t + 16
	goto a6
G:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+276))
	eW = 84
	*(*uint8)(unsafe.Add(a, uint32(eV+a0))) = uint8(eW)
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = a0 + 1
	eX = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = base.I64_extend_i32_u(eX+49)<<32 | base.I64_extend_i32_u(e)
	cK = m.G1
	eY = Fn421(m, b+272, cK+517956, cK+3861, b+200)
	a = m.M
	if eY != 0 {
		goto E
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eZ
	hy = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hy
	a1 = m.Env.Malloc(m, int32(72))
	a = m.M
	if a1 == 0 {
		goto ax
	}
	cL = b + 200
	Fn2181(m, cL, l2)
	a = m.M
	cM = b + 272
	Fn2182(m, cM, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = -2147483627
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	hz = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = hz
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = e0
	base.MemoryCopy(m, a1, cM, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
bc:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+280))
	a0 = eU
	goto G
aG:
	cH = *(*int32)(unsafe.Add(a, uint32(U)))
	eP = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cI = 8
	cJ = cH << 1
	if uint32(aX) < uint32(cJ) {
		goto bd
	}
	aY = aX
be:
	if uint32(aY) < uint32(cI) {
		goto bf
	}
	aZ = aY
bg:
	Fn259(m, u+4, cH, eP, aZ, V, V)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if eQ != 1 {
		goto bh
	}
	eR = *(*int32)(unsafe.Add(a, uint32(u)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn257(m, eR, eS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	aY = cJ
	goto be
bf:
	aZ = cI
	goto bg
bh:
	eT = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(U))) = aZ
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = eT
	m.G0 = u + 16
	goto bc
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = -2147483628
	Fn2202(m, l0, b+272, l2)
	a = m.M
	goto b
aF:
	fa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cN)+8)) = fa
	hA = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(cN))) = hA
	m.G0 = c + 32
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = -2147483629
	Fn2202(m, l0, b+272, l2)
	a = m.M
	goto b
aC:
	fk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(cQ)+8)) = fk
	hB = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(cQ))) = hB
	m.G0 = d + 32
	goto bj
az:
	hG = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hH
	ft = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ft
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+88)))
	l = b + 76
	n = b + 96
	cW = *(*int32)(unsafe.Add(a, uint32(n)))
	cX = *(*int32)(unsafe.Add(a, uint32(l)))
	if cW&cX != 0 {
		goto bk
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(l)+16)))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(n)+16)))
	if bc == bd {
		goto bl
	}
	W = base.B2i32(uint32(bd) < uint32(bc)) - base.B2i32(uint32(bc) < uint32(bd))
I:
	if W != 0 {
		c6 = W
		goto J
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(l)+13)))
	c2 = 60
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	c3 = 3600
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+14)))
	bg = fu*c2 + fv*c3 + fw
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(n)+13)))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(n)+14)))
	bh = fx*c2 + fy*c3 + fz
	if bg == bh {
		goto bm
	}
	X = base.B2i32(uint32(bh) < uint32(bg)) - base.B2i32(uint32(bg) < uint32(bh))
k:
	switch X & 255 {
	case 0:
		goto bn
	case 1:
		goto bo
	default:
	}
	if bb&1 != 0 {
		goto D
	}
	goto j
K:
	A = m.G1
	h0 = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h4
	goto C
bo:
	if bb&1 != 0 {
		goto j
	}
	goto K
bn:
	if bb&1 == 0 {
		goto K
	}
	goto D
J:
	X = c6
	goto k
bl:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l)+18)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(n)+18)))
	if be == bf {
		goto bp
	}
	W = base.B2i32(uint32(bf) < uint32(be)) - base.B2i32(uint32(be) < uint32(bf))
	goto I
bk:
	if cX == 0 {
		goto bq
	}
	hI = Fn472(m, b+92)
	a = m.M
	hJ = int64(*(*int32)(unsafe.Add(a, uint32(l)+4)))
	hK = int64(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	hL = int64(*(*uint8)(unsafe.Add(a, uint32(l)+13)))
	hM = int64(*(*uint8)(unsafe.Add(a, uint32(l)+14)))
	ah = hI - hJ + hK*3600 + hL*60 + hM
br:
	if cW == 0 {
		goto bs
	}
	hR = Fn472(m, b+112)
	a = m.M
	hS = int64(*(*int32)(unsafe.Add(a, uint32(n)+4)))
	hT = int64(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	hU = int64(*(*uint8)(unsafe.Add(a, uint32(n)+13)))
	hV = int64(*(*uint8)(unsafe.Add(a, uint32(n)+14)))
	ai = hR - hS + hT*3600 + hU*60 + hV
bt:
	if ah == ai {
		goto bu
	}
	X = base.B2i32(ai < ah) - base.B2i32(ah < ai)
	goto k
bq:
	hN = int64(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	hO = Fn472(m, b+92)
	a = m.M
	hP = int64(*(*uint8)(unsafe.Add(a, uint32(l)+13)))
	hQ = int64(*(*uint8)(unsafe.Add(a, uint32(l)+14)))
	ah = hN*3600 + hO + hP*60 + hQ
	goto br
bs:
	hW = int64(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	hX = Fn472(m, b+112)
	a = m.M
	hY = int64(*(*uint8)(unsafe.Add(a, uint32(n)+13)))
	hZ = int64(*(*uint8)(unsafe.Add(a, uint32(n)+14)))
	ai = hW*3600 + hX + hY*60 + hZ
	goto bt
bu:
	cY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c6 = base.B2i32(uint32(cZ) < uint32(cY)) - base.B2i32(uint32(cY) < uint32(cZ))
	goto J
bp:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+19)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+19)))
	W = base.B2i32(uint32(c1) < uint32(c0)) - base.B2i32(uint32(c0) < uint32(c1))
	goto I
bm:
	c4 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	X = base.B2i32(uint32(c5) < uint32(c4)) - base.B2i32(uint32(c4) < uint32(c5))
	goto k
Q:
	df = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	if df != 0 {
		goto bv
	}
	bl = m.Env.Malloc(m, int32(72))
	a = m.M
	if bl != 0 {
		dg = b + 200
		Fn2181(m, dg, l2)
		a = m.M
		dh = b + 272
		Fn2182(m, dh, dg)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+328)) = -1
		*(*int64)(unsafe.Add(a, uint32(b)+300)) = 22
		fG = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+296)) = fG + 39000
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = -2147483575
		base.MemoryCopy(m, bl, dh, int32(72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bl
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
		goto a
	}
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	fM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn2058(m, b+272, C, de)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if fN == 1 {
		dy = *(*int64)(unsafe.Add(a, uint32(b)+304))
		*(*int64)(unsafe.Add(a, uint32(b)+264)) = dy
		dz = *(*int64)(unsafe.Add(a, uint32(b)+296))
		*(*int64)(unsafe.Add(a, uint32(b)+256)) = dz
		dA = *(*int64)(unsafe.Add(a, uint32(b)+288))
		*(*int64)(unsafe.Add(a, uint32(b)+248)) = dA
		dB = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = dB
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+276)) = dB
		ig = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ig
		*(*int64)(unsafe.Add(a, uint32(b)+284)) = dA
		ih = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ih
		*(*int64)(unsafe.Add(a, uint32(b)+292)) = dz
		ii = *(*int64)(unsafe.Add(a, uint32(b)+288))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ii
		*(*int64)(unsafe.Add(a, uint32(b)+300)) = dy
		ij = *(*int64)(unsafe.Add(a, uint32(b)+296))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ij
		fO = *(*int32)(unsafe.Add(a, uint32(b)+304))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fO
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s
	if s != 0 {
		goto bw
	}
	di = 0
bx:
	Fn1784(m, b+200, df, fI, fH, fL, fK, fJ, fM, di)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if fP != 1 {
		goto by
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dF
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = dF
	ik = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ik
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = dE
	il = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = il
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = dD
	im = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = im
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = dC
	in = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = in
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fQ
	if s == 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dj {
		goto a
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dk
	if dk != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
bw:
	di = b + 120
	goto bx
by:
	fR = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if s == 0 {
		goto l
	}
	dl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dl {
		goto l
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dm
	if dm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fR
	goto a
}
func Fn2255(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var eO, b, eP, ae, cm, g, e, af, aW, cn, ag, aX, aY, N, n, co int32
	var cp, cq, cr, cs, ct, aZ, ah, a0, cu, a1, a2, a3, a4, a5, ai, a6 int32
	var eQ, cv, cw, cx, cy, a7, cz, A, cA, aj, ak, eR, cB, a8, cC, eS int32
	var cD, cE, cF, a9, ba, eT, cG, eU, cH, cI, al, am, O, bb, bc, cJ int32
	var bd, cK, cL, cM, cN, cO, an, ao, eV, cP, cQ, cR, ap, cS, cT, P int32
	var be, aq, eW, cU, cV, cW, eX, eY, r, eZ, e0, ar, as, cX, e1, e2 int32
	var e3, Q, e4, cY, bf, cZ, R, bg, at, bh, au, c0, bi, B, c1, bj int32
	var c2, c3, o, bk, c4, c5, c6, c7, c8, c9, da, bl, bm, C, db, dc int32
	var bn, av, dd, e5, de, df, bo, bp, bq, aw, p, ax, br, S, dg, dh int32
	var bs, D, e6, bt, e7, d, e8, e9, fa, fb, fc, bu, di, bv, bw, bx int32
	var by, bz, ay, bA, bB, fd, dj, T, az, bC, dk, dl, dm, fe, dn, do int32
	var dp, bD, dq, aA, aB, aC, U, dr, bE, V, E, aD, F, bF, aE, ff int32
	var bG, ds, bH, bI, bJ, dt, fg, bK, bL, aF, fh, aG, fi, c, fj, fk int32
	var fl, fm, fn, fo, fp, bM, aH, aI, du, fq, dv, dw, dx, dy, dz, dA int32
	var dB, G, bN, dC, bO, fr, dD, dE, fs, dF, bP, dG, aJ, dH, dI, bQ int32
	var dJ, bR, ft, W, bS, bT, dK, fu, fv, bU, aK, dL, dM, dN, dO, bV int32
	var bW, dP, dQ, dR, dS, fw, fx, aL, bX, dT, dU, bY, bZ, dV, dW, b0 int32
	var b1, H, I, k, w, dX, b2, dY, dZ, fy, fz, x, J, l, y, d0 int32
	var b3, d1, d2, fA, fB, d3, d4, f, h, i, X, Y, Z int32
	var b4, d5, b5, d6, d7, b6, b7, aa, d8, d9, ea, b8, eb, b9, ec, ed int64
	var ee, ca, ef, cb, eg, eh, ei, aM, aN, ej, ek, K, cc, el, em, cd int64
	var ce, cf, ab, ac, aO, cg, ad, ch, ci, cj, en, aP, z, q, ck, fC int64
	var fD, eo, fE, fF, fG, ep, fH, fI, eq, er, es, aQ, et, aR, eu, ev int64
	var s, ew, ex, fJ, ey, ez, fK, aS, eA, eB, fL, t, L, eC, eD, eE int64
	var fM, eF, eG, fN, aT, eH, eI, fO, u, v, cl, j int64
	var eJ, fP, aU, eK, fQ, aV, eL, eM, eN float64
	_, _ = eU, fs
	eO = m.G0
	b = eO - 1600
	m.G0 = b
	if l2 != 0 {
		goto P
	}
	eP = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(eP)
	X = l0
	Y = b
	Z = 1
d:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(Z)
	m.G0 = Y + 1600
	return
P:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch ae + -43 {
	case 0, 2:
		goto Q
	default:
		g = l1
		e = l2
	}
R:
	if uint32(e) < 8 {
		aX = g
		b7 = 0
		aY = e
		goto g
	}
	af = g
	b4 = 0
	aW = e
S:
	d5 = *(*int64)(unsafe.Add(a, uint32(af)))
	b5 = d5 + -3472328296227680304
	if base.B2i32((d5+5063812098665367110|b5)&-9187201950435737472 == 0) == 0 {
		aX = af
		b7 = b4
		aY = aW
		goto g
	}
	d6 = b5*10 + int64(uint64(b5)>>8)
	d7 = 1095216660735
	b6 = int64(uint64(int64(uint64(d6)>>16)&d7*42949672960001+d6&d7*4294967296000100)>>32) + b4*100000000
	cn = af + 8
	ag = aW + -8
	if 7 < uint32(ag) {
		af = cn
		b4 = b6
		aW = ag
		goto S
	}
	if ag != 0 {
		aX = cn
		b7 = b6
		aY = ag
		goto g
	}
	d9 = b6
	ea = 0
	cs = 1
T:
	ab = d9
	al = 0
	ac = 0
	aO = ea
	am = cs
	O = e
h:
	if 20 <= O {
		goto U
	}
	as = 0
	z = ab
	q = ac
t:
	if am == 0 {
		goto c
	}
	if base.B2i32(uint64(q+-38) < 18446744073709551556)|base.B2i32(9007199254740992 < uint64(z))|as != 0 {
		goto i
	}
	if 22 < q {
		goto V
	}
	cX = base.I32_wrap_i64(q)
	eJ = base.F64_convert_i64_u(z)
	if q < 0 {
		goto W
	}
	e1 = m.G1
	fP = *(*float64)(unsafe.Add(a, uint32(e1+473928+cX<<3)))
	aV = base.F64_mul(fP, eJ)
u:
	if ae == 45 {
		goto X
	}
	eL = aV
Y:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = eL
	X = l0
	Y = b
	Z = 0
	goto d
a:
	eM = base.F64_reinterpret_i64(base.I64_extend_i32_u(i)<<52 | j)
	if ae == 45 {
		goto Z
	}
	eN = eM
aa:
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = eN
	X = f
	Y = h
	Z = 0
	goto d
j:
	base.MemoryCopy(m, b+36, b+816, int32(780))
	s = 0
	bR = 0
	ft = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ft == bR {
		f = l0
		h = b
		j = s
		i = bR
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if W < -324 {
		f = l0
		h = b
		j = s
		i = bR
		goto a
	}
	bS = 2047
	if 309 < W {
		f = l0
		h = b
		j = s
		i = bS
		goto a
	}
	if 1 <= W {
		goto ab
	}
	dM = W
	dN = 0
ac:
	dO = b + 44
	bV = dM
	bW = dN
ad:
	if bV != 0 {
		goto ae
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if 4 < uint32(dP) {
		dU = bW
		goto v
	}
	dQ = 2
	if uint32(dP) < uint32(dQ) {
		goto af
	}
	dR = 1
ag:
	aL = dR
w:
	Fn2781(m, b+36, aL)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bX <= 2047 {
		goto ah
	}
	f = l0
	h = b
	j = s
	i = 2047
	goto a
x:
	dJ = 19 - bQ
	if dJ == 0 {
		goto j
	}
	base.MemoryFill(m, b+816+bQ+8, int32(0), dJ)
	goto j
y:
	if aI == 0 {
		goto z
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if fq|32 != 101 {
		goto z
	}
	dv = aI + -1
	if dv != 0 {
		goto ai
	}
	dI = 0
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = du + dI
z:
	if 18 < uint32(bM) {
		goto j
	}
	bQ = bM
	goto x
k:
	if V != 0 {
		goto ak
	}
	bK = 0
	bL = aD
A:
	bM = bK
	aH = bE
	aI = E
	du = bL
	goto y
e:
	dr = U - aB
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = dr
	bE = aA
	V = aC
	E = U
	aD = dr
	goto k
B:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	dj = fd + -48
	if 9 < uint32(dj&255) {
		dp = ay
		bD = bA
		dq = bB
		goto C
	}
	T = bA
	az = ay + 1
	bC = bB
	dk = dj
al:
	if 767 < uint32(T) {
		goto am
	}
	*(*uint8)(unsafe.Add(a, uint32(cZ+T))) = uint8(dk)
am:
	if bC == 1 {
		goto an
	}
	dl = bC + -1
	dm = 1
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	dn = fe + -48
	if 9 < uint32(dn&255) {
		do = dl
		goto D
	}
	T = T + dm
	az = az + dm
	bC = dl
	dk = dn
	goto al
E:
	if bz != 0 {
		ay = bx
		bA = by
		bB = bz
		goto B
	}
	aA = bx
	aB = bp
	aC = by
	U = 0
	goto e
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = p
	bx = dh
	by = p
	bz = bs
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = bw
	ay = ax
	bA = bw
	bB = br
	goto B
ap:
	bw = p + -8
	goto F
G:
	*(*uint8)(unsafe.Add(a, uint32(bu)+1)) = uint8(bv)
	X = bu
	Y = di
	Z = bv
	goto d
Q:
	cm = l2 + -1
	if cm == 0 {
		bu = l0
		di = b
		bv = 1
		goto G
	}
	g = l1 + 1
	e = cm
	goto R
l:
	bu = l0
	di = b
	bv = 1
	goto G
i:
	Fn2818(m, b+16, q, z)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if as&base.B2i32(-1 < Q) != 0 {
		goto aq
	}
	if Q < 0 {
		goto m
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+16))
	f = l0
	h = b
	j = fH
	i = Q
	goto a
W:
	e3 = m.G1
	fQ = *(*float64)(unsafe.Add(a, uint32(e3+473928-cX<<3)))
	aV = base.F64_div(eJ, fQ)
	goto u
c:
	switch e + -3 {
	case 0:
		goto ar
	default:
		goto l
	case 5:
		goto as
	}
at:
	if co&255 == 46 {
		goto au
	}
	A = N
	aM = aa
	aN = 0
	cA = 0
	aj = n
av:
	ak = cA + (e - n)
	if ak == 0 {
		goto c
	}
	ej = 0
	if aj != 0 {
		goto aw
	}
	ab = aM
	al = n
	ac = aN
	aO = ej
	am = 1
	O = ak
	goto h
g:
	N = aX
	aa = b7
	n = aY
ax:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	cp = co + -48
	if 9 < uint32(cp&255) {
		goto at
	}
	d8 = aa*10 + base.I64_extend_i32_u(cp)&255
	cq = 1
	cr = n + -1
	if cr != 0 {
		N = N + cq
		aa = d8
		n = cr
		goto ax
	}
	d9 = d8
	ea = 0
	cs = cq
	goto T
au:
	ct = N + 1
	aZ = n + -1
	if 9 <= n {
		goto ay
	}
	a2 = ct
	ca = aa
	a3 = aZ
az:
	if a3 == 0 {
		cx = a2
		eh = ca
		goto H
	}
	a4 = a2
	ef = ca
	a5 = a3
aA:
	cb = ef
	ai = a4
	a6 = a5
aB:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	cv = eQ + -48
	if uint32(cv&255) <= 9 {
		goto aC
	}
	cy = ai
	ei = cb
	a7 = a6
aD:
	cz = aZ - a7
	A = cy
	aM = ei
	aN = base.I64_extend_i32_s(0 - cz)
	cA = cz
	aj = a7
	goto av
H:
	cy = cx
	ei = eh
	a7 = 0
	goto aD
ay:
	ah = ct
	b8 = aa
	a0 = aZ
aE:
	eb = *(*int64)(unsafe.Add(a, uint32(ah)))
	b9 = eb + -3472328296227680304
	if base.B2i32((eb+5063812098665367110|b9)&-9187201950435737472 == 0) == 0 {
		a4 = ah
		ef = b8
		a5 = a0
		goto aA
	}
	ec = b9*10 + int64(uint64(b9)>>8)
	ed = 1095216660735
	ee = int64(uint64(int64(uint64(ec)>>16)&ed*42949672960001+ec&ed*4294967296000100)>>32) + b8*100000000
	cu = ah + 8
	a1 = a0 + -8
	if 7 < uint32(a1) {
		ah = cu
		b8 = ee
		a0 = a1
		goto aE
	}
	a2 = cu
	ca = ee
	a3 = a1
	goto az
aF:
	cx = a4 + a5
	eh = eg
	goto H
aC:
	eg = cb*10 + base.I64_extend_i32_u(cv)&255
	cw = a6 + -1
	if cw != 0 {
		cb = eg
		ai = ai + 1
		a6 = cw
		goto aB
	}
	goto aF
aw:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if eR|32 != 101 {
		ab = aM
		al = n
		ac = aN
		aO = ej
		am = 0
		O = ak
		goto h
	}
	cB = aj + -1
	if cB == 0 {
		goto c
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	switch a8 + -43 {
	case 0, 2:
		goto aG
	default:
		cD = cB
		cE = A + 1
		cF = a8
	}
aH:
	if 9 < uint32((cF+-48)&255) {
		goto c
	}
	ek = 0
	K = ek
	a9 = cD
	ba = cE
	cc = ek
aI:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	cG = eT + -48
	if 9 < uint32(cG&255) {
		cI = a9
		ce = cc
		goto aJ
	}
	el = K*10 + base.I64_extend_i32_u(cG)&255
	eU = base.B2i32(K < 65536)
	if K < 65536 {
		goto aK
	}
	em = K
aL:
	if K < 65536 {
		goto aM
	}
	cd = cc
aN:
	cH = a9 + -1
	if cH != 0 {
		K = em
		a9 = cH
		ba = ba + 1
		cc = cd
		goto aI
	}
	cI = 0
	ce = cd
aJ:
	if a8 == 45 {
		goto aO
	}
	cf = ce
aP:
	ab = aM
	al = n
	ac = cf + aN
	aO = cf
	am = base.B2i32(cI == 0)
	O = ak
	goto h
aG:
	cC = aj + -2
	if cC == 0 {
		goto c
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	cD = cC
	cE = A + 2
	cF = eS
	goto aH
aK:
	em = el
	goto aL
aM:
	cd = el
	goto aN
aO:
	cf = 0 - ce
	goto aP
U:
	bb = g
	bc = O + -19
	cJ = e
aQ:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	switch bd + -46 {
	case 0, 2:
		goto aR
	default:
		cO = bc
	}
aS:
	if 1 <= cO {
		goto aT
	}
	as = 0
	z = ab
	q = ac
	goto t
aU:
	cO = cM
	goto aS
aR:
	cK = bd + -47
	if uint32(bd) < uint32(cK) {
		goto aV
	}
	cL = cK
aW:
	cM = bc - cL
	cN = cJ + -1
	if cN != 0 {
		bb = bb + 1
		bc = cM
		cJ = cN
		goto aQ
	}
	goto aU
aV:
	cL = 0
	goto aW
aT:
	an = g
	cg = 0
	ao = 0 - e
aX:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	cP = eV + -48
	if 9 < uint32(cP&255) {
		goto aY
	}
	cQ = 1
	cR = an + cQ
	ap = ao + cQ
	ad = cg*10 + base.I64_extend_i32_u(cP)&255
	if 999999999999999999 < uint64(ad) {
		goto aZ
	}
	if ap != 0 {
		an = cR
		cg = ad
		ao = ap
		goto aX
	}
aZ:
	if 999999999999999999 < uint64(ad) {
		goto a0
	}
	if ao == -1 {
		goto a1
	}
	cS = cR
	ch = ad
	cT = 0 - ap
a2:
	P = cT + -1
	if P != 0 {
		goto a3
	}
	ar = 0 - P
	aP = ch
n:
	as = 1
	z = aP
	q = aO + base.I64_extend_i32_s(ar)
	goto t
a0:
	ar = 0 - (al + ap)
	aP = ad
	goto n
a1:
	eX = m.G1
	eY = m.G0
	r = eY - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	eZ = m.G2
	en = base.I64_extend_i32_u(eZ+32) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = en | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = en | base.I64_extend_i32_u(r+8)
	e0 = m.G1
	Fn217(m, e0+1824, r+16, eX+522208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	cS = an
	ch = cg
	cT = 0 - ao
	goto a2
a3:
	be = cS + 1
	ci = ch
	aq = P
a4:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	cU = eW + -48
	if uint32(cU&255) <= 9 {
		goto a5
	}
	ar = aq - P
	aP = ci
	goto n
a6:
	ar = cV - P
	aP = cj
	goto n
a5:
	cV = aq + -1
	cj = ci*10 + base.I64_extend_i32_u(cU)&255
	if 999999999999999999 < uint64(cj) {
		goto a7
	}
	cW = 1
	if aq != cW {
		be = be + cW
		ci = cj
		aq = cV
		goto a4
	}
a7:
	goto a6
V:
	ck = 0
	e2 = m.G1
	fC = *(*int64)(unsafe.Add(a, uint32(e2+74640+base.I32_wrap_i64(q)<<3+-176)))
	m.Env.X__multi3(m, b, z, ck, fC, ck)
	a = m.M
	fD = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if fD != ck {
		goto i
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)))
	if 9007199254740992 < uint64(eo) {
		goto i
	}
	aV = base.F64_mul(base.F64_convert_i64_u(eo), float64(1e+22))
	goto u
o:
	if ae == 45 {
		goto a8
	}
	eK = aU
a9:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = eK
	X = l0
	Y = b
	Z = 0
	goto d
ar:
	fF = int64(*(*uint16)(unsafe.Add(a, uint32(g))))
	fG = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	ep = (fF | fG<<16) & 14671839
	if ep != 4607561 {
		goto ba
	}
	aU = math.Float64frombits(uint64(0x7ff0000000000000))
	goto o
as:
	fE = *(*int64)(unsafe.Add(a, uint32(g)))
	if fE&-2314885530818453537 != 6436850368004902473 {
		goto l
	}
	aU = math.Float64frombits(uint64(0x7ff0000000000000))
	goto o
ba:
	if ep != 5128526 {
		goto l
	}
	aU = math.Float64frombits(uint64(0x7ff8000000000000))
	goto o
a8:
	eK = base.F64_neg(aU)
	goto a9
X:
	eL = base.F64_neg(aV)
	goto Y
m:
	cY = b + 816
	bf = 0
	base.MemoryFill(m, cY, bf, int32(777))
	cZ = b + 824
	R = bf
	bg = bf
bb:
	at = g + R
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bh == 48 {
		goto bc
	}
	au = e + bg
	c0 = bh + -48
	if 9 < uint32(c0&255) {
		goto bd
	}
	bi = g + R
	B = 0
	c1 = c0
	bj = au
be:
	if 767 < uint32(B) {
		goto bf
	}
	*(*uint8)(unsafe.Add(a, uint32(cZ+B))) = uint8(c1)
bf:
	c2 = 1
	c3 = bi + B + c2
	o = B + c2
	if R^-1+e == B {
		goto bg
	}
	bk = bj + -1
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	c5 = c4 + -48
	if 9 < uint32(c5&255) {
		goto bh
	}
	B = o
	c1 = c5
	bj = bk
	goto be
aq:
	Fn2818(m, b+816, q, z+1)
	a = m.M
	fI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	eq = *(*int64)(unsafe.Add(a, uint32(b)+816))
	if fI != eq {
		goto m
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if Q == e4 {
		f = l0
		h = b
		j = eq
		i = Q
		goto a
	}
	goto m
I:
	if uint32(aw) < 8 {
		bx = bo
		by = bq
		bz = aw
		goto E
	}
	p = bq + 8
	ax = bo
	br = aw
bi:
	if uint32(p) < 768 {
		goto bj
	}
	bw = p + -8
	goto F
J:
	if C != 0 {
		goto bk
	}
	bn = 0
	aA = bm
	aB = bn
	aC = bn
	U = bn
	goto e
bl:
	da = bi + o + 1
	bl = bj + -2
	if o != 0 {
		bo = da
		bp = bl
		bq = o
		aw = bl
		goto I
	}
	bm = da
	C = bl
	db = c8
	dc = bk
	goto J
bd:
	if bh == 46 {
		goto bm
	}
	c9 = 0
	bM = c9
	aH = at
	aI = au
	du = c9
	goto y
bh:
	c8 = bi + o
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = o
	if c4&255 == 46 {
		goto bl
	}
	bE = c8
	V = o
	E = bk
	aD = 0
	goto k
bn:
	bQ = 0
	goto x
bc:
	c7 = R + 1
	if e != c7 {
		R = c7
		bg = bg + -1
		goto bb
	}
	goto bn
bg:
	*(*int32)(unsafe.Add(a, uint32(cY))) = o
	c6 = 0
	bE = c3
	V = o
	E = c6
	aD = c6
	goto k
bm:
	bm = at + 1
	C = au + -1
	db = at
	dc = au
	goto J
bk:
	av = 0
bo:
	dd = bm + av
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	if e5 != 48 {
		goto bp
	}
	de = av + 1
	if C != de {
		av = de
		goto bo
	}
	df = 0
	aA = db + dc
	aB = C
	aC = df
	U = df
	goto e
bp:
	bo = dd
	bp = C
	bq = 0
	aw = C - av
	goto I
bq:
	D = 768
	e6 = m.G1
	bt = e6 + 522160
	e7 = m.G0
	d = e7 - 32
	m.G0 = d
	if uint32(D) < uint32(S) {
		goto br
	}
	e8 = m.G2
	aQ = base.I64_extend_i32_u(e8+32) << 32
	if uint32(S) <= uint32(D) {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aQ | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aQ | base.I64_extend_i32_u(d+8)
	e9 = m.G1
	Fn217(m, e9+1206, d+16, bt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	er = *(*int64)(unsafe.Add(a, uint32(ax)))
	es = er + -3472328296227680304
	if (er+5063812098665367110|es)&-9187201950435737472 != 0 {
		goto ap
	}
	S = p + -8
	if 768 < uint32(S) {
		goto bq
	}
	*(*int64)(unsafe.Add(a, uint32(b+816+p))) = es
	dg = 8
	dh = ax + dg
	bs = br + -8
	if uint32(bs) <= 7 {
		goto ao
	}
	p = p + dg
	ax = dh
	br = bs
	goto bi
bs:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aQ | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aQ | base.I64_extend_i32_u(d+8)
	fc = m.G1
	Fn217(m, fc+1881, d+16, bt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	fa = m.G2
	et = base.I64_extend_i32_u(fa+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = et | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = et | base.I64_extend_i32_u(d+8)
	fb = m.G1
	Fn217(m, fb+1824, d+16, bt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = bD
	aA = dp
	aB = bp
	aC = bD
	U = dq
	goto e
D:
	dp = az
	bD = T + 1
	dq = do
	goto C
an:
	do = 0
	goto D
bt:
	aF = 0
	fh = m.G1
	aG = fh + 522176
	fi = m.G0
	c = fi - 32
	m.G0 = c
	if uint32(e) < uint32(aF) {
		goto bu
	}
	if uint32(e) < uint32(F) {
		goto bv
	}
	fj = m.G2
	aR = base.I64_extend_i32_u(fj+32) << 32
	if uint32(aF) <= uint32(F) {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aR | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aR | base.I64_extend_i32_u(c+8)
	fk = m.G1
	Fn217(m, fk+1206, c+16, aG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	F = e - E
	if uint32(e) < uint32(E) {
		goto bt
	}
	if e == E {
		bH = 0
		goto K
	}
	bF = F
	aE = 0
bx:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(g+-1+bF))))
	switch ff + -46 {
	case 0:
		bG = aE
		goto L
	default:
		bH = aE
	case 2:
		goto by
	}
K:
	bI = aD + V
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = bI
	bJ = V - bH
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = bJ
	if uint32(bJ) < 769 {
		bK = bJ
		bL = bI
		goto A
	}
	dt = 768
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = dt
	fg = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1592)) = uint8(fg)
	bK = dt
	bL = bI
	goto A
bz:
	bH = bG
	goto K
L:
	ds = bF + -1
	if ds != 0 {
		bF = ds
		aE = bG
		goto bx
	}
	goto bz
by:
	bG = aE + 1
	goto L
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aR | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aR | base.I64_extend_i32_u(c+8)
	fp = m.G1
	Fn217(m, fp+1881, c+16, aG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	fn = m.G2
	ev = base.I64_extend_i32_u(fn+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ev | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ev | base.I64_extend_i32_u(c+8)
	fo = m.G1
	Fn217(m, fo+1881, c+16, aG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	fl = m.G2
	eu = base.I64_extend_i32_u(fl+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eu | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eu | base.I64_extend_i32_u(c+8)
	fm = m.G1
	Fn217(m, fm+1824, c+16, aG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	dw = aH + 1
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	switch dx + -43 {
	case 0, 2:
		goto bA
	default:
		dz = dw
		dA = dv
	}
bB:
	dB = 0
	G = dB
	bN = dz
	dC = dA
	bO = dB
bC:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	dD = (fr + -48) & 255
	if 9 < uint32(dD) {
		aJ = bO
		goto M
	}
	dE = G*10 + dD
	fs = base.B2i32(G < 65536)
	if G < 65536 {
		goto bD
	}
	dF = G
bE:
	if G < 65536 {
		goto bF
	}
	bP = bO
bG:
	dG = dC + -1
	if dG != 0 {
		G = dF
		bN = bN + 1
		dC = dG
		bO = bP
		goto bC
	}
	aJ = bP
M:
	if dx == 45 {
		goto bH
	}
	dH = aJ
bI:
	dI = dH
	goto aj
bJ:
	aJ = 0
	goto M
bA:
	dy = aI + -2
	if dy == 0 {
		goto bJ
	}
	dz = aH + 2
	dA = dy
	goto bB
bD:
	dF = dE
	goto bE
bF:
	bP = dE
	goto bG
bH:
	dH = 0 - aJ
	goto bI
ab:
	bT = W
	dK = 0
bK:
	if 19 <= uint32(bT) {
		bU = 60
		goto bL
	}
	fu = m.G1
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(fu+75074+bT))))
	bU = fv
bL:
	Fn2782(m, b+36, bU)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aK <= -2048 {
		goto bM
	}
	dL = bU + dK
	if aK < 1 {
		dM = aK
		dN = dL
		goto ac
	}
	bT = aK
	dK = dL
	goto bK
bM:
	f = l0
	h = b
	j = s
	i = 0
	goto a
v:
	bY = dU + -1
	if -1023 < bY {
		H = bY
		goto bN
	}
	bZ = bY
bO:
	dV = -1022 - bZ
	dW = 60
	if uint32(dV) < uint32(dW) {
		goto bP
	}
	b0 = dW
bQ:
	Fn2782(m, b+36, b0)
	a = m.M
	b1 = b0 + bZ
	if uint32(b1) < 4294966274 {
		bZ = b1
		goto bO
	}
	H = b1
bN:
	if 2046 < H+1023 {
		f = l0
		h = b
		j = s
		i = bS
		goto a
	}
	Fn2781(m, b+36, 53)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if I == 0 {
		goto N
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if k < 0 {
		goto N
	}
	if 18 < uint32(k) {
		goto bR
	}
	if k != 0 {
		goto bS
	}
	t = 0
p:
	if uint32(I) <= uint32(k) {
		L = t
		goto f
	}
	dY = dO + k
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	if k+1 != I {
		goto bT
	}
	if dZ&255 == 5 {
		goto bU
	}
bT:
	if 4 < uint32(dZ&255) {
		goto q
	}
	L = t
f:
	if uint64(L) < 9007199254740992 {
		d3 = H
		cl = L
		goto bV
	}
bR:
	x = b + 36
	Fn2782(m, x, 1)
	a = m.M
	eC = 0
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if J == 0 {
		v = eC
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if l < 0 {
		v = eC
		goto b
	}
	if 18 < uint32(l) {
		v = -1
		goto b
	}
	if l != 0 {
		goto bW
	}
	u = 0
r:
	if uint32(J) <= uint32(l) {
		v = u
		goto b
	}
	d1 = x + l
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d1)+8)))
	if l+1 != J {
		goto bX
	}
	if d2&255 == 5 {
		goto bY
	}
bX:
	if 4 < uint32(d2&255) {
		goto s
	}
	v = u
b:
	if 2046 < H+1024 {
		f = l0
		h = b
		j = s
		i = bS
		goto a
	}
	d3 = H + 1
	cl = v
bV:
	if uint64(cl) < 4503599627370496 {
		goto bZ
	}
	d4 = 1023
b0:
	f = l0
	h = b
	j = cl & 4503599627370495
	i = d4 + d3
	goto a
b1:
	dU = dT
	goto v
ae:
	dS = 0 - bV
	if 19 <= uint32(dS) {
		aL = 60
		goto w
	}
	fw = m.G1
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(fw+75074+dS))))
	aL = fx
	goto w
af:
	dR = dQ
	goto ag
ah:
	dT = bW - aL
	if bX < 1 {
		bV = bX
		bW = dT
		goto ad
	}
	goto b1
bP:
	b0 = dV
	goto bQ
O:
	eB = eA * 10
	if uint32(I) <= uint32(b2) {
		t = eB
		goto p
	}
	fL = int64(*(*uint8)(unsafe.Add(a, uint32(dO+b2))))
	t = eB + fL
	goto p
b2:
	if k&1 == 0 {
		t = aS
		goto p
	}
	b2 = w + 2
	eA = aS
	goto O
N:
	f = l0
	h = b
	j = s
	i = H + 1022
	goto a
bS:
	if k == 1 {
		b2 = 0
		eA = 0
		goto O
	}
	ew = 0
	w = 0
b3:
	ex = ew * 10
	if uint32(I) <= uint32(w) {
		ey = ex
		goto b4
	}
	fJ = int64(*(*uint8)(unsafe.Add(a, uint32(b+36+w+8))))
	ey = ex + fJ
b4:
	ez = ey * 10
	if uint32(I) <= uint32(w+1) {
		aS = ez
		goto b5
	}
	fK = int64(*(*uint8)(unsafe.Add(a, uint32(b+36+w+9))))
	aS = ez + fK
b5:
	dX = w + 2
	if dX == k&30 {
		goto b2
	}
	ew = aS
	w = dX
	goto b3
q:
	L = t + 1
	goto f
bU:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+812)))
	if fy != 0 {
		goto q
	}
	if k == 0 {
		L = t
		goto f
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(dY+-1))))
	if fz&1 == 0 {
		L = t
		goto f
	}
	goto q
bW:
	if l != 1 {
		goto b6
	}
	eH = 0
	b3 = 0
b7:
	eI = eH * 10
	if uint32(J) <= uint32(b3) {
		u = eI
		goto r
	}
	fO = int64(*(*uint8)(unsafe.Add(a, uint32(b+44+b3))))
	u = eI + fO
	goto r
b6:
	eD = 0
	y = 0
b8:
	eE = eD * 10
	if uint32(J) <= uint32(y) {
		eF = eE
		goto b9
	}
	fM = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+8))))
	eF = eE + fM
b9:
	eG = eF * 10
	if uint32(J) <= uint32(y+1) {
		aT = eG
		goto ca
	}
	fN = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+9))))
	aT = eG + fN
ca:
	d0 = y + 2
	if d0 != l&30 {
		eD = aT
		y = d0
		goto b8
	}
	if l&1 == 0 {
		u = aT
		goto r
	}
	eH = aT
	b3 = y + 2
	goto b7
s:
	v = u + 1
	goto b
bY:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(x)+776)))
	if fA != 0 {
		goto s
	}
	if l == 0 {
		v = u
		goto b
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(d1+7))))
	if fB&1 == 0 {
		v = u
		goto b
	}
	goto s
bZ:
	d4 = 1022
	goto b0
Z:
	eN = base.F64_neg(eM)
	goto aa
}
func Fn2498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var dG, b, bp, dH, dI, dJ, bq, br, ao, bs, dK, bt, dL, J, ap, aq int32
	var dM, v, bu, bv, dN, dO, dP, dQ, p, dR, K, L, N, bw, bx, dS int32
	var by, bz, O, dT, bA, ar, bB, o, as, at, dU, bC, dV, bD, dW, bE int32
	var bF, dX, B, C, D, E, dY, bG, bH, bI, bJ, bK, dZ, bL, au, x int32
	var d0, bM, bN, h, bO, bP, av, aw, bQ, bR, ax, ay, bS, bT, P, d1 int32
	var bU, d2, bV, d3, az, d4, d5, d6, aA, bW, bX, bY, Q, d7, i, e int32
	var bZ, b0, aB, aC, b1, b2, aD, aE, b3, b4, R, d8, b5, d9, b6, ea int32
	var aF, eb, ec, ed, aG, b7, b8, b9, S, ee, j, f, ca, cb, aH, aI int32
	var cc, cd, aJ, aK, ce, cf, T, ef, cg, eg, ch, eh, aL, ei, ej, ek int32
	var aM, ci, cj, ck, U, el, k, g, cl, cm, aN, aO, cn, co, aP, aQ int32
	var cp, cq, V, em, cr, en, cs, eo, aR, ep, eq, er, aS, ct, cu, cv int32
	var W, cw, es, et, eu, ev, cx, ew, ex, aT, X, Y, ey, y, aU, cy int32
	var cz, ez, cA, cB, aV, aW, eA, eB, eC, eD, eE, aX, eF, eG, eH, cC int32
	var eI, eJ, q, cD, cE, eK, eL, cF, eM, eN, aY, Z, aa, eO, z, aZ int32
	var cG, cH, eP, cI, cJ, a0, a1, eQ, eR, eS, eT, eU, a2, eV, eW, eX int32
	var cK, eY, eZ, r, cL, cM, e0, cN, e1, c, e2, cO, e3, e4, a3, a4 int32
	var e5, a5, e6, e7, e8, cP, e9, a6, fa, cQ, fb, d, fc, cR, fd, fe int32
	var a7, a8, ff, a9, fg, fh, fi, cS, fj, ba, fk, fl, fm, fn, fo, cT int32
	var A, bb, cU, fp, fq, fr, cV, fs, ft, bc, l, n, cW, cX, bd, be int32
	var cY, cZ, bf, bg, c0, c1, ab, fu, c2, fv, c3, fw, bh, fx, fy, fz int32
	var bi, c4, c5, c6, ac, F, c7, fA, fB, bj, fC, s, c8, c9, fD, bk int32
	var fE, t, da, db, fF, G, bl, dc, dd, H, de, df, w, dg, dh, fG int32
	var fH, fI, fJ, fK, fL, fM, fN, fO, u, di, fP, fQ, dj, dk, fR, dl int32
	var dm int32
	var fS, fT, fU, fV, fW, fX, dn, fY, fZ, f0, f1, f2, bm, do, f3, f4 int64
	var ad, f5, f6, f7, I, f8, f9, ga, gb, gc, gd, dp, ge, gf, gg, gh int64
	var gi, gj, gk, gl, gm, gn, gp, gq, ae, gr, gs, gt, gu, gv, gw, gx int64
	var gy, gz, af, gA, gB, gC, gD, gE, gF, gG, gH, gI, ag, gJ, gK, gL int64
	var gM, gN, gO, gP, gQ, gR, ah, gS, gT, gU, gV, gW, gX, gY, gZ, g0 int64
	var ai, g1, g2, g3, g4, g5, g6, g7, g8, g9, aj, ha, hb, hc, hd, he int64
	var hf, hg, hh, hi, ak, hj, hk, hl, hm, hn, ho, hp, hq, hr, al, dq int64
	var dr, ds, dt, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, bn, bo, du int64
	var dv, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ int64
	var am, hR, hS, hT, hU, hV, hW, hX, hY, hZ, an, h0, h1, h2, h3, h4 int64
	var h5, h6, h7, h8, h9, dw, dx, ia, ib, ic, id, ie, dy, dz, dA, dB int64
	var ig, ih, ii, ij, dC, dD, dE, dF, ik, il, im, in int64
	dG = m.G0
	b = dG - 352
	m.G0 = b
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+100)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+101)))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+102)))
	Fn2534(m, b+24, l2, l3, dI, dJ)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bq == -1 {
		goto L
	}
	if bq != 0 {
		goto M
	}
	if bp&255 == 2 {
		goto N
	}
	br = bp
O:
	if br&1 == 0 {
		goto P
	}
M:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fW
a:
	m.G0 = b + 352
	return
Q:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	de = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if H != 2 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = de
	goto a
b:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dc {
		goto a
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = dd
	if dd != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	goto a
n:
	gg = *(*int64)(unsafe.Add(a, uint32(b)+244))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = gg
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d0
	bM = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	if bL == 2 {
		goto S
	}
	h = b + 68
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	if bO&bP != 0 {
		goto T
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	if av == aw {
		goto U
	}
	P = base.B2i32(uint32(aw) < uint32(av)) - base.B2i32(uint32(av) < uint32(aw))
o:
	if P != 0 {
		bY = P
		goto p
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+13)))
	bU = 60
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	bV = 3600
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	az = d1*bU + d2*bV + d3
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	aA = d4*bU + d5*bV + d6
	if az == aA {
		goto V
	}
	Q = base.B2i32(uint32(aA) < uint32(az)) - base.B2i32(uint32(az) < uint32(aA))
f:
	if 0 < base.I32_extend8_s(Q) {
		goto W
	}
S:
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if d7 == 2 {
		goto X
	}
	i = b + 68
	e = l1 + 20
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if bZ&b0 != 0 {
		goto Y
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	if aB == aC {
		goto Z
	}
	R = base.B2i32(uint32(aC) < uint32(aB)) - base.B2i32(uint32(aB) < uint32(aC))
q:
	if R != 0 {
		b9 = R
		goto r
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+13)))
	b5 = 60
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	b6 = 3600
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(i)+14)))
	aF = d8*b5 + d9*b6 + ea
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	aG = eb*b5 + ec*b6 + ed
	if aF == aG {
		goto aa
	}
	S = base.B2i32(uint32(aG) < uint32(aF)) - base.B2i32(uint32(aF) < uint32(aG))
g:
	if -1 < base.I32_extend8_s(S) {
		goto ab
	}
X:
	ee = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if ee == 2 {
		goto ac
	}
	j = b + 68
	f = l1 + 40
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	if ca&cb != 0 {
		goto ad
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if aH == aI {
		goto ae
	}
	T = base.B2i32(uint32(aI) < uint32(aH)) - base.B2i32(uint32(aH) < uint32(aI))
s:
	if T != 0 {
		ck = T
		goto t
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(j)+13)))
	cg = 60
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	ch = 3600
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	aL = ef*cg + eg*ch + eh
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	aM = ei*cg + ej*ch + ek
	if aL == aM {
		goto af
	}
	U = base.B2i32(uint32(aM) < uint32(aL)) - base.B2i32(uint32(aL) < uint32(aM))
h:
	if base.I32_extend8_s(U) < 0 {
		goto ag
	}
ac:
	el = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if el == 2 {
		goto ah
	}
	k = b + 68
	g = l1 + 60
	cl = *(*int32)(unsafe.Add(a, uint32(g)))
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	if cl&cm != 0 {
		goto ai
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if aN == aO {
		goto aj
	}
	V = base.B2i32(uint32(aO) < uint32(aN)) - base.B2i32(uint32(aN) < uint32(aO))
u:
	if V != 0 {
		cv = V
		goto v
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(k)+13)))
	cr = 60
	en = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	cs = 3600
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(k)+14)))
	aR = em*cr + en*cs + eo
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	aS = ep*cr + eq*cs + er
	if aR == aS {
		goto ak
	}
	W = base.B2i32(uint32(aS) < uint32(aR)) - base.B2i32(uint32(aR) < uint32(aS))
i:
	if base.I32_extend8_s(W) < 1 {
		goto al
	}
ah:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if cw == 2 {
		goto j
	}
	es = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	Fn2052(m, b+232, cw, es)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if et == 0 {
		goto am
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dt
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = dt
	hs = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = ds
	ht = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = dr
	hu = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = dq
	hv = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hv
	eu = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eu
	if x != 0 {
		goto b
	}
	goto a
w:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dZ
	ge = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = gf
	bL = bI
	au = bJ
	x = bK
	goto n
e:
	Fn1259(m, b+24)
	a = m.M
	dp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dp
	*(*int64)(unsafe.Add(a, uint32(b))) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dS
	bG = 0
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bH == -1 {
		H = bG
		goto d
	}
	bI = bH
	bJ = bG
	bK = 0
	goto w
x:
	ga = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gd
	dY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dY
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
y:
	Fn1266(m, b+192|4)
	a = m.M
	goto x
an:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if 253 < uint32((dO+-1)&255) {
		goto ao
	}
	dP = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(dP)
ao:
	Fn2533(m, b+192, l2, l3, 2)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	switch dQ + 1 {
	case 0:
		goto ap
	case 1:
		goto aq
	default:
	}
	Fn1259(m, b+192)
	a = m.M
	goto x
L:
	ao = b + 24 | 4
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch dK {
	default:
	case 1:
		goto ar
	case 2:
		bt = bs
		goto z
	}
A:
	dL = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dL
	fX = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fX
	dn = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dn
	J = base.I32_wrap_i64(dn)
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ap == -1 {
		H = J
		goto d
	}
	aq = base.B2i32(J == 2)
	if aq == 0 {
		bI = ap
		bJ = J
		bK = aq
		goto w
	}
	Fn469(m, b+232, b|4)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dM == 0 {
		bL = ap
		au = J
		x = aq
		goto n
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f1
	Fn2022(m, b+308, b+192)
	a = m.M
	v = m.Env.Malloc(m, int32(72))
	a = m.M
	if v == 0 {
		goto an
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < bu {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = bu + 1
as:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = -2147483574
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l3
	bv = -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bv
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+308))
	*(*int64)(unsafe.Add(a, uint32(v)+20)) = f2
	dN = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = dN
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = bv
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
N:
	br = dH
	goto O
z:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(bt)
	goto A
ar:
	if bs&255 != 0 {
		goto A
	}
	bt = 0
	goto z
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f9
	Fn1259(m, b+24)
	a = m.M
	goto a
aq:
	O = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if O == 0 {
		goto y
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+200))
	bA = 0
	ar = bA
	bB = bA
at:
	o = dT + ar*72
	as = ar
au:
	at = o + 16
	dU = *(*int32)(unsafe.Add(a, uint32(at)))
	if dU == -2147483583 {
		goto av
	}
	bC = as + 1
	if O != bC {
		o = o + 72
		as = bC
		goto au
	}
	if bB&1 != 0 {
		goto B
	}
	goto y
ap:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bm
	do = bm & 65535
	Fn1791(m, b+232, b+112)
	a = m.M
	p = base.I32_wrap_i64(int64(uint64(bm) >> 32))
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(b)+232)))
	if dR != 1 {
		goto aw
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f4
	K = 1
	L = *(*int32)(unsafe.Add(a, uint32(b)+252))
	N = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+240))
	if base.B2i32(do == 0) == 0 {
		goto ax
	}
	B = K
	C = N
	D = L
	E = p
	I = ad
	goto c
aw:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+234))
	if do == 0 {
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < by {
		goto e
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	if bz != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto e
ax:
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if !(bw <= 1073741823) {
		B = K
		C = N
		D = L
		E = p
		I = ad
		goto c
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bx
	if bx != 0 {
		B = K
		C = N
		D = L
		E = p
		I = ad
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	B = K
	C = N
	D = L
	E = p
	I = ad
	goto c
ay:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+196))
	B = 0
	C = at
	D = O
	E = dX
	I = f7
	goto c
B:
	goto ay
av:
	dV = *(*int32)(unsafe.Add(a, uint32(o)+28))
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = bD
	f5 = *(*int64)(unsafe.Add(a, uint32(o)+20))
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f5
	Fn979(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = -2147483573
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = bD
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = f6
	dW = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = dW
	bE = 1
	bF = as + bE
	if bF != O {
		ar = bF
		bB = bE
		goto at
	}
	goto B
k:
	if x == 0 {
		goto a
	}
	goto b
C:
	Fn1265(m, l0, b+136, l3)
	a = m.M
	goto k
D:
	G = m.G1
	ia = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ie
	goto C
az:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bk = m.G1
	fE = m.G0
	t = fE - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(t))) = bk + 461777
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bk + 495332
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = b + 351
	da = m.G2
	dx = 32
	db = 8
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = base.I64_extend_i32_u(da+28)<<(uint(dx)%64) | base.I64_extend_i32_u(t+db)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = base.I64_extend_i32_u(da+db)<<(uint(dx)%64) | base.I64_extend_i32_u(t)
	fF = m.G1
	Fn217(m, fF+3518, t+16, bk+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bj = m.G1
	fC = m.G0
	s = fC - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(s))) = bj + 461777
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bj + 495332
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b + 351
	c8 = m.G2
	dw = 32
	c9 = 8
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = base.I64_extend_i32_u(c8+28)<<(uint(dw)%64) | base.I64_extend_i32_u(s+c9)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = base.I64_extend_i32_u(c8+c9)<<(uint(dw)%64) | base.I64_extend_i32_u(s)
	fD = m.G1
	Fn217(m, fD+3518, s+16, bj+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if c7 == -1 {
		H = au
		goto d
	}
	fA = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	Fn2057(m, b+232, c7, fA, bN, bM, l3)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if fB == -1 {
		H = au
		goto d
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = h9
	if x != 0 {
		goto b
	}
	goto a
am:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Fn2053(m, b+112, fl)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fm != 2 {
		goto aB
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+116)))
	fo = m.G0
	cT = 16
	A = fo - cT
	m.G0 = A
	bb = m.G1
	cU = fn & 255
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(bb+491164+cU))))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(bb+601680+cU<<2)))
	*(*int32)(unsafe.Add(a, uint32(A))) = fq
	fr = m.G2
	cV = 8
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = base.I64_extend_i32_u(fr+cV)<<32 | base.I64_extend_i32_u(A)
	Fn973(m, b+272, bb+2742, A+cV)
	a = m.M
	m.G0 = A + cT
	bn = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = bo
	du = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = bn
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = bo
	hC = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = du
	hD = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = dv
	hE = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = bn
	hF = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hF
	fs = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fs
	goto k
al:
	cQ = b + 244
	fb = m.G0
	d = fb - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 4294967296
	fc = m.G2
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(fc+48)<<32 | base.I64_extend_i32_u(l1+76)
	cR = m.G1
	fd = Fn421(m, d+4, cR+517956, cR+3861, d+16)
	a = m.M
	if fd != 0 {
		goto aC
	}
	fe = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if fe != a7 {
		a9 = a7
		goto aD
	}
	a8 = 1
	Fn255(m, d+4, a7, a8, a8, a8)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a9 = ff
aD:
	fg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fh = 84
	*(*uint8)(unsafe.Add(a, uint32(fg+a9))) = uint8(fh)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a9 + 1
	fi = m.G2
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(fi+49)<<32 | base.I64_extend_i32_u(g)
	cS = m.G1
	fj = Fn421(m, d+4, cS+517956, cS+3861, d+16)
	a = m.M
	if fj == 0 {
		goto aE
	}
aC:
	ba = m.G1
	Fn223(m, ba+461777, 55, d+31, ba+495332, ba+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	cN = b + 244
	e1 = m.G0
	c = e1 - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 4294967296
	e2 = m.G2
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(e2+48)<<32 | base.I64_extend_i32_u(l1+56)
	cO = m.G1
	e3 = Fn421(m, c+4, cO+517956, cO+3861, c+16)
	a = m.M
	if e3 != 0 {
		goto aF
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e4 != a3 {
		a5 = a3
		goto aG
	}
	a4 = 1
	Fn255(m, c+4, a3, a4, a4, a4)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a5 = e5
aG:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e7 = 84
	*(*uint8)(unsafe.Add(a, uint32(e6+a5))) = uint8(e7)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a5 + 1
	e8 = m.G2
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(e8+49)<<32 | base.I64_extend_i32_u(f)
	cP = m.G1
	e9 = Fn421(m, c+4, cP+517956, cP+3861, c+16)
	a = m.M
	if e9 == 0 {
		goto aH
	}
aF:
	a6 = m.G1
	Fn223(m, a6+461777, 55, c+31, a6+495332, a6+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 4294967296
	eL = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = base.I64_extend_i32_u(eL+48)<<32 | base.I64_extend_i32_u(l1+36)
	cF = m.G1
	eM = Fn421(m, b+232, cF+517956, cF+3861, b+192)
	a = m.M
	if eM != 0 {
		goto E
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b)+232))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if eN != aY {
		a2 = aY
		goto G
	}
	Z = b + 232
	aa = 1
	eO = m.G0
	z = eO - 16
	m.G0 = z
	aZ = aa + aY
	if uint32(aa) <= uint32(aZ) {
		goto aI
	}
	cG = 0
	Fn257(m, cG, cG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 4294967296
	ev = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = base.I64_extend_i32_u(ev+48)<<32 | base.I64_extend_i32_u(l1+16)
	cx = m.G1
	ew = Fn421(m, b+232, cx+517956, cx+3861, b+192)
	a = m.M
	if ew != 0 {
		goto F
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b)+232))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if ex != aT {
		aX = aT
		goto H
	}
	X = b + 232
	Y = 1
	ey = m.G0
	y = ey - 16
	m.G0 = y
	aU = Y + aT
	if uint32(Y) <= uint32(aU) {
		goto aJ
	}
	cy = 0
	Fn257(m, cy, cy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Q = bY
	goto f
U:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	if ax == ay {
		goto aK
	}
	P = base.B2i32(uint32(ay) < uint32(ax)) - base.B2i32(uint32(ax) < uint32(ay))
	goto o
T:
	if bP == 0 {
		goto aL
	}
	gh = Fn472(m, b+84)
	a = m.M
	gi = int64(*(*int32)(unsafe.Add(a, uint32(h)+4)))
	gj = int64(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	gk = int64(*(*uint8)(unsafe.Add(a, uint32(h)+13)))
	gl = int64(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	ae = gh - gi + gj*3600 + gk*60 + gl
aM:
	if bO == 0 {
		goto aN
	}
	gr = Fn472(m, l1+16)
	a = m.M
	gs = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
	gt = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	gu = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	gv = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	af = gr - gs + gt*3600 + gu*60 + gv
aO:
	if ae == af {
		goto aP
	}
	Q = base.B2i32(af < ae) - base.B2i32(ae < af)
	goto f
aL:
	gm = int64(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	gn = Fn472(m, b+84)
	a = m.M
	gp = int64(*(*uint8)(unsafe.Add(a, uint32(h)+13)))
	gq = int64(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	ae = gm*3600 + gn + gp*60 + gq
	goto aM
aN:
	gw = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	gx = Fn472(m, l1+16)
	a = m.M
	gy = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	gz = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	af = gw*3600 + gx + gy*60 + gz
	goto aO
aP:
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bY = base.B2i32(uint32(bR) < uint32(bQ)) - base.B2i32(uint32(bQ) < uint32(bR))
	goto p
aK:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+19)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	P = base.B2i32(uint32(bT) < uint32(bS)) - base.B2i32(uint32(bS) < uint32(bT))
	goto o
V:
	bW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = base.B2i32(uint32(bX) < uint32(bW)) - base.B2i32(uint32(bW) < uint32(bX))
	goto f
r:
	S = b9
	goto g
Z:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if aD == aE {
		goto aQ
	}
	R = base.B2i32(uint32(aE) < uint32(aD)) - base.B2i32(uint32(aD) < uint32(aE))
	goto q
Y:
	if b0 == 0 {
		goto aR
	}
	gA = Fn472(m, b+84)
	a = m.M
	gB = int64(*(*int32)(unsafe.Add(a, uint32(i)+4)))
	gC = int64(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	gD = int64(*(*uint8)(unsafe.Add(a, uint32(i)+13)))
	gE = int64(*(*uint8)(unsafe.Add(a, uint32(i)+14)))
	ag = gA - gB + gC*3600 + gD*60 + gE
aS:
	if bZ == 0 {
		goto aT
	}
	gJ = Fn472(m, l1+36)
	a = m.M
	gK = int64(*(*int32)(unsafe.Add(a, uint32(e)+4)))
	gL = int64(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	gM = int64(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	gN = int64(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	ah = gJ - gK + gL*3600 + gM*60 + gN
aU:
	if ag == ah {
		goto aV
	}
	S = base.B2i32(ah < ag) - base.B2i32(ag < ah)
	goto g
aR:
	gF = int64(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	gG = Fn472(m, b+84)
	a = m.M
	gH = int64(*(*uint8)(unsafe.Add(a, uint32(i)+13)))
	gI = int64(*(*uint8)(unsafe.Add(a, uint32(i)+14)))
	ag = gF*3600 + gG + gH*60 + gI
	goto aS
aT:
	gO = int64(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	gP = Fn472(m, l1+36)
	a = m.M
	gQ = int64(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	gR = int64(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	ah = gO*3600 + gP + gQ*60 + gR
	goto aU
aV:
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b9 = base.B2i32(uint32(b2) < uint32(b1)) - base.B2i32(uint32(b1) < uint32(b2))
	goto r
aQ:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+19)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	R = base.B2i32(uint32(b4) < uint32(b3)) - base.B2i32(uint32(b3) < uint32(b4))
	goto q
aa:
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = base.B2i32(uint32(b8) < uint32(b7)) - base.B2i32(uint32(b7) < uint32(b8))
	goto g
t:
	U = ck
	goto h
ae:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+18)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if aJ == aK {
		goto aW
	}
	T = base.B2i32(uint32(aK) < uint32(aJ)) - base.B2i32(uint32(aJ) < uint32(aK))
	goto s
ad:
	if cb == 0 {
		goto aX
	}
	gS = Fn472(m, b+84)
	a = m.M
	gT = int64(*(*int32)(unsafe.Add(a, uint32(j)+4)))
	gU = int64(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	gV = int64(*(*uint8)(unsafe.Add(a, uint32(j)+13)))
	gW = int64(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	ai = gS - gT + gU*3600 + gV*60 + gW
aY:
	if ca == 0 {
		goto aZ
	}
	g1 = Fn472(m, l1+56)
	a = m.M
	g2 = int64(*(*int32)(unsafe.Add(a, uint32(f)+4)))
	g3 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	g4 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	g5 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	aj = g1 - g2 + g3*3600 + g4*60 + g5
a0:
	if ai == aj {
		goto a1
	}
	U = base.B2i32(aj < ai) - base.B2i32(ai < aj)
	goto h
aX:
	gX = int64(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	gY = Fn472(m, b+84)
	a = m.M
	gZ = int64(*(*uint8)(unsafe.Add(a, uint32(j)+13)))
	g0 = int64(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	ai = gX*3600 + gY + gZ*60 + g0
	goto aY
aZ:
	g6 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	g7 = Fn472(m, l1+56)
	a = m.M
	g8 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	g9 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	aj = g6*3600 + g7 + g8*60 + g9
	goto a0
a1:
	cc = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ck = base.B2i32(uint32(cd) < uint32(cc)) - base.B2i32(uint32(cc) < uint32(cd))
	goto t
aW:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(j)+19)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	T = base.B2i32(uint32(cf) < uint32(ce)) - base.B2i32(uint32(ce) < uint32(cf))
	goto s
af:
	ci = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = base.B2i32(uint32(cj) < uint32(ci)) - base.B2i32(uint32(ci) < uint32(cj))
	goto h
v:
	W = cv
	goto i
aj:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	if aP == aQ {
		goto a2
	}
	V = base.B2i32(uint32(aQ) < uint32(aP)) - base.B2i32(uint32(aP) < uint32(aQ))
	goto u
ai:
	if cm == 0 {
		goto a3
	}
	ha = Fn472(m, b+84)
	a = m.M
	hb = int64(*(*int32)(unsafe.Add(a, uint32(k)+4)))
	hc = int64(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	hd = int64(*(*uint8)(unsafe.Add(a, uint32(k)+13)))
	he = int64(*(*uint8)(unsafe.Add(a, uint32(k)+14)))
	ak = ha - hb + hc*3600 + hd*60 + he
a4:
	if cl == 0 {
		goto a5
	}
	hj = Fn472(m, l1+76)
	a = m.M
	hk = int64(*(*int32)(unsafe.Add(a, uint32(g)+4)))
	hl = int64(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	hm = int64(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	hn = int64(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	al = hj - hk + hl*3600 + hm*60 + hn
a6:
	if ak == al {
		goto a7
	}
	W = base.B2i32(al < ak) - base.B2i32(ak < al)
	goto i
a3:
	hf = int64(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	hg = Fn472(m, b+84)
	a = m.M
	hh = int64(*(*uint8)(unsafe.Add(a, uint32(k)+13)))
	hi = int64(*(*uint8)(unsafe.Add(a, uint32(k)+14)))
	ak = hf*3600 + hg + hh*60 + hi
	goto a4
a5:
	ho = int64(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	hp = Fn472(m, l1+76)
	a = m.M
	hq = int64(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	hr = int64(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	al = ho*3600 + hp + hq*60 + hr
	goto a6
a7:
	cn = *(*int32)(unsafe.Add(a, uint32(k)+8))
	co = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cv = base.B2i32(uint32(co) < uint32(cn)) - base.B2i32(uint32(cn) < uint32(co))
	goto v
a2:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(k)+19)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+19)))
	V = base.B2i32(uint32(cq) < uint32(cp)) - base.B2i32(uint32(cp) < uint32(cq))
	goto u
ak:
	ct = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(g)+8))
	W = base.B2i32(uint32(cu) < uint32(ct)) - base.B2i32(uint32(ct) < uint32(cu))
	goto i
H:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+236))
	eG = 84
	*(*uint8)(unsafe.Add(a, uint32(eF+aX))) = uint8(eG)
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aX + 1
	eH = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = base.I64_extend_i32_u(eH+49)<<32 | base.I64_extend_i32_u(l1)
	cC = m.G1
	eI = Fn421(m, b+232, cC+517956, cC+3861, b+192)
	a = m.M
	if eI != 0 {
		goto F
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = eJ
	hw = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hw
	q = m.Env.Malloc(m, int32(72))
	a = m.M
	if q == 0 {
		goto aA
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < cD {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = cD + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = -2147483626
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l3
	cE = -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cE
	hx = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(q)+28)) = hx
	eK = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = eK
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = cE
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto k
a9:
	eE = *(*int32)(unsafe.Add(a, uint32(b)+240))
	aX = eE
	goto H
aJ:
	cz = *(*int32)(unsafe.Add(a, uint32(X)))
	ez = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cA = 8
	cB = cz << 1
	if uint32(aU) < uint32(cB) {
		goto ba
	}
	aV = aU
bb:
	if uint32(aV) < uint32(cA) {
		goto bc
	}
	aW = aV
bd:
	Fn259(m, y+4, cz, ez, aW, Y, Y)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if eA != 1 {
		goto be
	}
	eB = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn257(m, eB, eC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	aV = cB
	goto bb
bc:
	aW = cA
	goto bd
be:
	eD = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(X))) = aW
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = eD
	m.G0 = y + 16
	goto a9
G:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+236))
	eW = 84
	*(*uint8)(unsafe.Add(a, uint32(eV+a2))) = uint8(eW)
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a2 + 1
	eX = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = base.I64_extend_i32_u(eX+49)<<32 | base.I64_extend_i32_u(e)
	cK = m.G1
	eY = Fn421(m, b+232, cK+517956, cK+3861, b+192)
	a = m.M
	if eY != 0 {
		goto E
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = eZ
	hy = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hy
	r = m.Env.Malloc(m, int32(72))
	a = m.M
	if r == 0 {
		goto az
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < cL {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = cL + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = -2147483627
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l3
	cM = -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cM
	hz = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(r)+28)) = hz
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = e0
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = cM
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if x != 0 {
		goto b
	}
	goto a
bg:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+240))
	a2 = eU
	goto G
aI:
	cH = *(*int32)(unsafe.Add(a, uint32(Z)))
	eP = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cI = 8
	cJ = cH << 1
	if uint32(aZ) < uint32(cJ) {
		goto bh
	}
	a0 = aZ
bi:
	if uint32(a0) < uint32(cI) {
		goto bj
	}
	a1 = a0
bk:
	Fn259(m, z+4, cH, eP, a1, aa, aa)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if eQ != 1 {
		goto bl
	}
	eR = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Fn257(m, eR, eS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	a0 = cJ
	goto bi
bj:
	a1 = cI
	goto bk
bl:
	eT = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(Z))) = a1
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = eT
	m.G0 = z + 16
	goto bg
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = -2147483628
	Fn1265(m, l0, b+232, l3)
	a = m.M
	if x != 0 {
		goto b
	}
	goto a
aH:
	fa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cN)+8)) = fa
	hA = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(cN))) = hA
	m.G0 = c + 32
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = -2147483629
	Fn1265(m, l0, b+232, l3)
	a = m.M
	if x != 0 {
		goto b
	}
	goto a
aE:
	fk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(cQ)+8)) = fk
	hB = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(cQ))) = hB
	m.G0 = d + 32
	goto bn
aB:
	hG = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hH
	ft = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ft
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+88)))
	l = b + 68
	n = b + 88
	cW = *(*int32)(unsafe.Add(a, uint32(n)))
	cX = *(*int32)(unsafe.Add(a, uint32(l)))
	if cW&cX != 0 {
		goto bo
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(l)+16)))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(n)+16)))
	if bd == be {
		goto bp
	}
	ab = base.B2i32(uint32(be) < uint32(bd)) - base.B2i32(uint32(bd) < uint32(be))
I:
	if ab != 0 {
		c6 = ab
		goto J
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(l)+13)))
	c2 = 60
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	c3 = 3600
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+14)))
	bh = fu*c2 + fv*c3 + fw
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(n)+13)))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(n)+14)))
	bi = fx*c2 + fy*c3 + fz
	if bh == bi {
		goto bq
	}
	ac = base.B2i32(uint32(bi) < uint32(bh)) - base.B2i32(uint32(bh) < uint32(bi))
l:
	switch ac & 255 {
	case 0:
		goto br
	case 1:
		goto bs
	default:
	}
	if bc&1 != 0 {
		goto D
	}
	goto j
K:
	F = m.G1
	h0 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h4
	goto C
bs:
	if bc&1 != 0 {
		goto j
	}
	goto K
br:
	if bc&1 == 0 {
		goto K
	}
	goto D
J:
	ac = c6
	goto l
bp:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l)+18)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(n)+18)))
	if bf == bg {
		goto bt
	}
	ab = base.B2i32(uint32(bg) < uint32(bf)) - base.B2i32(uint32(bf) < uint32(bg))
	goto I
bo:
	if cX == 0 {
		goto bu
	}
	hI = Fn472(m, b+84)
	a = m.M
	hJ = int64(*(*int32)(unsafe.Add(a, uint32(l)+4)))
	hK = int64(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	hL = int64(*(*uint8)(unsafe.Add(a, uint32(l)+13)))
	hM = int64(*(*uint8)(unsafe.Add(a, uint32(l)+14)))
	am = hI - hJ + hK*3600 + hL*60 + hM
bv:
	if cW == 0 {
		goto bw
	}
	hR = Fn472(m, b+104)
	a = m.M
	hS = int64(*(*int32)(unsafe.Add(a, uint32(n)+4)))
	hT = int64(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	hU = int64(*(*uint8)(unsafe.Add(a, uint32(n)+13)))
	hV = int64(*(*uint8)(unsafe.Add(a, uint32(n)+14)))
	an = hR - hS + hT*3600 + hU*60 + hV
bx:
	if am == an {
		goto by
	}
	ac = base.B2i32(an < am) - base.B2i32(am < an)
	goto l
bu:
	hN = int64(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	hO = Fn472(m, b+84)
	a = m.M
	hP = int64(*(*uint8)(unsafe.Add(a, uint32(l)+13)))
	hQ = int64(*(*uint8)(unsafe.Add(a, uint32(l)+14)))
	am = hN*3600 + hO + hP*60 + hQ
	goto bv
bw:
	hW = int64(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	hX = Fn472(m, b+104)
	a = m.M
	hY = int64(*(*uint8)(unsafe.Add(a, uint32(n)+13)))
	hZ = int64(*(*uint8)(unsafe.Add(a, uint32(n)+14)))
	an = hW*3600 + hX + hY*60 + hZ
	goto bx
by:
	cY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c6 = base.B2i32(uint32(cZ) < uint32(cY)) - base.B2i32(uint32(cY) < uint32(cZ))
	goto J
bt:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+19)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+19)))
	ab = base.B2i32(uint32(c1) < uint32(c0)) - base.B2i32(uint32(c0) < uint32(c1))
	goto I
bq:
	c4 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ac = base.B2i32(uint32(c5) < uint32(c4)) - base.B2i32(uint32(c4) < uint32(c5))
	goto l
R:
	df = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if df != 0 {
		goto bz
	}
	w = m.Env.Malloc(m, int32(72))
	a = m.M
	if w == 0 {
		goto Q
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < dg {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = dg + 1
bA:
	dh = -1
	*(*int32)(unsafe.Add(a, uint32(w)+56)) = dh
	*(*int64)(unsafe.Add(a, uint32(w)+28)) = 22
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = -2147483575
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(w))) = dh
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	fG = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = fG + 39000
	goto a
bz:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	fM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn2058(m, b+232, H, de)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if fN == 1 {
		dy = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = dy
		dz = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = dz
		dA = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = dA
		dB = *(*int64)(unsafe.Add(a, uint32(b)+240))
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = dB
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+236)) = dB
		ig = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ig
		*(*int64)(unsafe.Add(a, uint32(b)+244)) = dA
		ih = *(*int64)(unsafe.Add(a, uint32(b)+240))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ih
		*(*int64)(unsafe.Add(a, uint32(b)+252)) = dz
		ii = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ii
		*(*int64)(unsafe.Add(a, uint32(b)+260)) = dy
		ij = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ij
		fO = *(*int32)(unsafe.Add(a, uint32(b)+264))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fO
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	if u != 0 {
		goto bB
	}
	di = 0
bC:
	Fn1784(m, b+192, df, fI, fH, fL, fK, fJ, fM, di)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if fP != 1 {
		goto bD
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dF
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = dF
	ik = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ik
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = dE
	il = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = il
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = dD
	im = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = im
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = dC
	in = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = in
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fQ
	if u == 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dj {
		goto a
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dk
	if dk != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
bB:
	di = b + 112
	goto bC
bD:
	fR = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if u == 0 {
		goto m
	}
	dl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dl {
		goto m
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dm
	if dm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fR
	goto a
}
func Fn2531(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b3, b, aw, b4, b5, b6, b7, b8, ah, ax, b9, ca, ay, w, cb, cc int32
	var ai, az, aA, cd, ce, cf, aB, x, cg, ch, aj, ci, R, cj, K, S int32
	var ck, aC, aD, aE, g, aF, aG, L, aH, cl, cm, ak, T, aI, aJ, al int32
	var aK, cn, aL, co, cp, aM, y, cq, cr, cs, f, ct, h, aN, aO, N int32
	var aP, aQ, aR, aS, aT, cu, aU, am, aV, cv, cw, aW, z, cx, cy, aX int32
	var aY, cz, aZ, a0, a1, A, a2, a3, a4, U, cA, an, a5, cB, a6, a7 int32
	var V, cC, cD, cE, cF, cG, W, a8, cH, a9, c, cI, cJ, cK, X, ba int32
	var I, bb, cL, Y, B, Z, bc, cM, O, aa, cN, cO, cP, cQ, cR, bd int32
	var cS, be, d, cT, bf, bg, cU, cV, ao, bh, cW, cX, cY, bi, C, cZ int32
	var c0, c1, J, ap, bj, c2, c3, c4, bk, bl, bm, c5, c6, bn, D, c7 int32
	var c8, aq, c9, i, bo, bp, da, ar, ab, bq, ac, br, as, E, bs, bt int32
	var ad, db, at, bu, dc, bv, bw, ae, dd, de, df, dg, dh, di, dj, bx int32
	var F, dk, dl, af, by, dm, bz, e, dn, ag, au, do, j, bA, bB, dp int32
	var P, bC, bD, t, bE, bF int32
	var bG, bH, dq, bI, bJ, bK, bL, bM, dr, ds, dt, du, dv, bN, dw, dx int64
	var dy, dz, dA, bO, u, k, l, n, o, p, q, r, G, s, v, H int64
	var bP, av, bQ, Q, dB, bR, dC, bS, bT, bU, bV, bW, dD, dE, dF, bX int64
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int64
	var dW, dX, dY, dZ, d0, d1, d2, d3, bY, bZ, d4, d5, d6, d7, b0, b1 int64
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, b2 int64
	b3 = m.G0
	b = b3 - 224
	m.G0 = b
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aw == 2 {
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2527(m, b+88, b4, b5)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b6 != -1 {
		goto r
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	if b7 != 0 {
		goto s
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b8 == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(ah) < uint32(ax) {
		aA = ah
		goto l
	}
	b9 = m.G1
	ca = m.G0
	ay = 32
	w = ca - ay
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ah
	cb = m.G2
	bG = base.I64_extend_i32_u(cb+ay) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = bG | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = bG | base.I64_extend_i32_u(w+12)
	cc = m.G1
	Fn217(m, cc+1375, w+16, b9+492528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 224
	return
e:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aj == 0 {
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l2)))
	R = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2526(m, b+48, ci, R)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cj != -1 {
		goto t
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if ck == 2 {
		goto u
	}
	if S < 0 {
		goto v
	}
	aC = 2
w:
	switch aC {
	case 0, 1:
		goto d
	case 2:
		goto x
	default:
	}
	aD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
d:
	g = m.Env.Malloc(m, int32(72))
	a = m.M
	if g == 0 {
		goto y
	}
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aF {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aF + 1
z:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = R
	aG = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	dq = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = dq
	L = m.G1
	bI = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bI
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
A:
	Fn1259(m, b+8)
	a = m.M
g:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if cs == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ct != 1 {
		goto B
	}
	h = m.Env.Malloc(m, int32(72))
	a = m.M
	if h == 0 {
		goto C
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aN + 1
D:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	aO = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	dC = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = dC
	N = m.G1
	bS = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bS
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967296
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(aP)
	Fn1259(m, b+48)
	a = m.M
f:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	if a1 == 0 {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a2 + 1
F:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a3
	a4 = m.Env.PyDict_GetItemRef(m, a1, A, b+140)
	a = m.M
	if a4 < a3 {
		goto G
	}
	if a4 == 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn481(m, b+88, U)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cA == 1 {
		goto H
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(a5) <= uint32(an) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cB + an<<2
	a6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a6 {
		t = A
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = a7
	if a7 != 0 {
		t = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	t = A
c:
	bE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bE {
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bF
	if bF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto a
J:
	ce = m.G1
	cf = m.G0
	aB = 32
	x = cf - aB
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ai
	cg = m.G2
	bH = base.I64_extend_i32_u(cg+aB) << 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = bH | base.I64_extend_i32_u(x+8)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = bH | base.I64_extend_i32_u(x+12)
	ch = m.G1
	Fn217(m, ch+1375, x+16, ce+492544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn1259(m, b+88)
	a = m.M
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cd + aA<<2
	goto a
s:
	if aw&1 == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(az) <= uint32(ai) {
		goto J
	}
	aA = ai
	goto l
n:
	Fn2218(m, b+88, b+16)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aH == -1 {
		goto K
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dy
	cl = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dz = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(l0))) = aH
	goto a
y:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dv
	bN = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bN
	if base.I32_wrap_i64(bN) == -1 {
		goto n
	}
	goto A
u:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	goto n
x:
	if S == 0 {
		goto d
	}
	m.Env.Free(m, K)
	a = m.M
	goto d
v:
	aC = S ^ -2147483648
	goto w
K:
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if cm == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dA = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	bO = *(*int64)(unsafe.Add(a, uint32(b)+96))
	u = dA ^ bO
	k = 56
	l = 65280
	n = 40
	o = 16711680
	p = 24
	q = 4278190080
	r = 8
	G = (u<<(uint(k)%64) | u&l<<(uint(n)%64) | (u&o<<(uint(p)%64) | u&q<<(uint(r)%64)) | (int64(uint64(u)>>(uint(r)%64))&q | int64(uint64(u)>>(uint(p)%64))&o | (int64(uint64(u)>>(uint(n)%64))&l | int64(uint64(u)>>(uint(k)%64))))) * -6364136223846793006
	s = G<<(uint(k)%64) | G&l<<(uint(n)%64) | (G&o<<(uint(p)%64) | G&q<<(uint(r)%64)) | (int64(uint64(G)>>(uint(r)%64))&q | int64(uint64(G)>>(uint(p)%64))&o | (int64(uint64(G)>>(uint(n)%64))&l | int64(uint64(G)>>(uint(k)%64)))) ^ u*3278503208170049880
	v = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	H = (s<<(uint(k)%64) | s&l<<(uint(n)%64) | (s&o<<(uint(p)%64) | s&q<<(uint(r)%64)) | (int64(uint64(s)>>(uint(r)%64))&q | int64(uint64(s)>>(uint(p)%64))&o | (int64(uint64(s)>>(uint(n)%64))&l | int64(uint64(s)>>(uint(k)%64))))) * (v ^ -1)
	bP = base.I64_rotl(H<<(uint(k)%64)|H&l<<(uint(n)%64)|(H&o<<(uint(p)%64)|H&q<<(uint(r)%64))|(int64(uint64(H)>>(uint(r)%64))&q|int64(uint64(H)>>(uint(p)%64))&o|(int64(uint64(H)>>(uint(n)%64))&l|int64(uint64(H)>>(uint(k)%64))))^s*(v<<(uint(k)%64)|v&l<<(uint(n)%64)|(v&o<<(uint(p)%64)|v&q<<(uint(r)%64))|(int64(uint64(v)>>(uint(r)%64))&q|int64(uint64(v)>>(uint(p)%64))&o|(int64(uint64(v)>>(uint(n)%64))&l|int64(uint64(v)>>(uint(k)%64))))), s)
	T = ak & base.I32_wrap_i64(bP)
	aI = 0
L:
	av = *(*int64)(unsafe.Add(a, uint32(aj+T)))
	bQ = av ^ int64(uint64(bP)>>25)&127*72340172838076673
	Q = (bQ ^ -1) & (bQ + -72340172838076673) & -9187201950435737472
M:
	if Q == 0 {
		goto N
	}
	aJ = aj - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(Q)))>>3)+T)&ak<<4
	dB = *(*int64)(unsafe.Add(a, uint32(aJ+-16)))
	if bO != dB {
		Q = (Q + -1) & Q
		goto M
	}
	al = *(*int32)(unsafe.Add(a, uint32(aJ+-8)))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(aK) <= uint32(al) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cn + al<<2
	goto a
P:
	co = m.G1
	cp = m.G0
	aM = 32
	y = cp - aM
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = al
	cq = m.G2
	bR = base.I64_extend_i32_u(cq+aM) << 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = bR | base.I64_extend_i32_u(y+8)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = bR | base.I64_extend_i32_u(y+12)
	cr = m.G1
	Fn217(m, cr+1375, y+16, co+492560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	goto P
N:
	if av&(av<<1)&-9187201950435737472 != 0 {
		goto g
	}
	aL = aI + 8
	T = (T + aL) & ak
	aI = aL
	goto L
C:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ + 1
Q:
	Fn1263(m, b+88, f)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aT == -1 {
		goto R
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dF
	cu = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cu
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(l0))) = aT
S:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
R:
	aU = Fn2219(m, l1+64, aS, aR)
	a = m.M
	if aU == 0 {
		goto T
	}
	am = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(am) < uint32(aV) {
		goto U
	}
	cv = m.G1
	cw = m.G0
	aW = 32
	z = cw - aW
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = am
	cx = m.G2
	bX = base.I64_extend_i32_u(cx+aW) << 32
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = bX | base.I64_extend_i32_u(z+8)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = bX | base.I64_extend_i32_u(z+12)
	cy = m.G1
	Fn217(m, cy+1375, z+16, cv+492576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cz + am<<2
	goto S
T:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto f
h:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	bC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bC {
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bD
	if bD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto a
i:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bs
	bt = m.Env.PyDict_GetItemRef(m, as, E, b+88)
	a = m.M
	if bt < bs {
		goto V
	}
	if bt == 0 {
		P = E
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn481(m, b+88, ad)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if db == 1 {
		goto W
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(bu) <= uint32(at) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dc + at<<2
	bv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bv {
		t = E
		goto c
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bw
	if bw != 0 {
		t = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	t = E
	goto c
j:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if br == 0 {
		P = ac
		goto h
	}
	as = br
	E = ac
	goto i
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if ar == 0 {
		goto Z
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bq {
		as = ar
		E = ab
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bq + 1
	as = ar
	E = ab
	goto i
H:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d7
	aq = m.G1
	c9 = m.G0
	i = c9 - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(i))) = aq + 475794
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aq + 492608
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 144
	bo = m.G2
	b0 = 32
	bp = 8
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(bo+28)<<(uint(b0)%64) | base.I64_extend_i32_u(i+bp)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(bo+bp)<<(uint(b0)%64) | base.I64_extend_i32_u(i)
	da = m.G1
	Fn217(m, da+3518, i+16, aq+492624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	c5 = m.G1
	c6 = m.G0
	bn = 32
	D = c6 - bn
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = an
	c7 = m.G2
	bZ = base.I64_extend_i32_u(c7+bn) << 32
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = bZ | base.I64_extend_i32_u(D+8)
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = bZ | base.I64_extend_i32_u(D+12)
	c8 = m.G1
	Fn217(m, c8+1375, D+16, c5+492592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if bb == 0 {
		ac = I
		goto j
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	Y = b + 56
	B = b + 96
	Z = cL
	bc = bb << 3
aa:
	cM = *(*int32)(unsafe.Add(a, uint32(Z)))
	O = m.Env.PyObject_RichCompare(m, cM, I, int32(2))
	a = m.M
	if O != 0 {
		goto ab
	}
	aa = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if aa == 0 {
		goto ac
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[3])))
	if cP == 2 {
		goto ad
	}
	Fn187(m, b+223)
	a = m.M
ad:
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[4])))
	if cO == cR {
		goto ae
	}
	bd = 0
	cS = m.G0
	be = 48
	d = cS - be
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(bd)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(bd)
	cT = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(cT)
	Fn3039(m, d+36, d+47)
	a = m.M
	dS = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(B))) = dV
	m.G0 = d + be
	dW = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dZ
af:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(Y))) = d3
ag:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if c1 == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap == 0 {
		goto ah
	}
	bj = *(*int32)(unsafe.Add(a, uint32(J)))
	if bj == 0 {
		goto ai
	}
	m.T0[bj].(func(*base.Module, int32))(m, ap)
	a = m.M
ai:
	c2 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if c2 == 0 {
		goto b
	}
	m.Env.Free(m, ap)
	a = m.M
b:
	bm = bc + -8
	if bm == 0 {
		ac = I
		goto j
	}
	Z = Z + 8
	bc = bm
	goto aa
E:
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	if cK == -1 {
		goto Y
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ba {
		I = X
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ba + 1
	I = X
	goto k
m:
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	if cJ != -1 {
		I = A
		goto k
	}
	ac = A
	goto j
G:
	V = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if V == 0 {
		goto aj
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[3])))
	if cE == 2 {
		goto ak
	}
	Fn187(m, b+223)
	a = m.M
ak:
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[4])))
	if cD != cG {
		goto al
	}
	Fn193(m, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	Fn609(m, b+48)
	a = m.M
	goto m
al:
	W = b + 96
	a8 = 0
	cH = m.G0
	a9 = 48
	c = cH - a9
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(a8)
	cI = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(cI)
	Fn3039(m, c+36, c+47)
	a = m.M
	dG = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(W))) = dJ
	m.G0 = c + a9
	dK = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dN
	goto o
aj:
	Fn189(m, b+144)
	a = m.M
	goto o
ae:
	Fn193(m, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn602(m, b+48, O)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bf {
		goto p
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bg
	if bg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if cU != 0 {
		goto ag
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if cV == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(bh) <= uint32(ao) {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cW + ao<<2
	t = I
	goto c
ac:
	Fn189(m, b+144)
	a = m.M
	goto af
am:
	cX = m.G1
	cY = m.G0
	bi = 32
	C = cY - bi
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ao
	cZ = m.G2
	bY = base.I64_extend_i32_u(cZ+bi) << 32
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = bY | base.I64_extend_i32_u(C+8)
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = bY | base.I64_extend_i32_u(C+12)
	c0 = m.G1
	Fn217(m, c0+1375, C+16, cX+492640)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[1])))
	if !(0 < c4) {
		Fn224(m, J)
		a = m.M
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bk {
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bl
	if bl != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto b
Z:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
W:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ej
	au = m.G1
	do = m.G0
	j = do - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(j))) = au + 475794
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = au + 492608
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 144
	bA = m.G2
	b2 = 32
	bB = 8
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(bA+28)<<(uint(b2)%64) | base.I64_extend_i32_u(j+bB)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(bA+bB)<<(uint(b2)%64) | base.I64_extend_i32_u(j)
	dp = m.G1
	Fn217(m, dp+3518, j+16, au+492672)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	ag = b + 184
	ec = *(*int64)(unsafe.Add(a, uint32(ag)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ef
	Fn609(m, b+48)
	a = m.M
	P = E
	goto h
an:
	af = b + 184
	by = 0
	dm = m.G0
	bz = 48
	e = dm - bz
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ae
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(by)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(by)
	dn = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(dn)
	Fn3039(m, e+36, e+47)
	a = m.M
	d8 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(af)+24)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(af))) = eb
	m.G0 = e + bz
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 1
	goto q
X:
	di = m.G1
	dj = m.G0
	bx = 32
	F = dj - bx
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = at
	dk = m.G2
	b1 = base.I64_extend_i32_u(dk+bx) << 32
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = b1 | base.I64_extend_i32_u(F+8)
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = b1 | base.I64_extend_i32_u(F+12)
	dl = m.G1
	Fn217(m, dl+1375, F+16, di+492656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ae = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if ae == 0 {
		goto ao
	}
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	df = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[3])))
	if df == 2 {
		goto ap
	}
	Fn187(m, b+223)
	a = m.M
ap:
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[4])))
	if de != dh {
		goto an
	}
	Fn193(m, ae)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	Fn189(m, b+184)
	a = m.M
	goto q
}
func Fn2646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bi, h, o, aj, ak, al, am, an, k, ao, ap, aq, p, b, q, ar int32
	var as, at, g, c, r, au, bj, av, aw, G, ax, H, ay, az, aA, I int32
	var aB, J, aC, aD, e, s, aE, K, l, t, L, bk, bl, aF, aG, bm int32
	var aH, bn, N, O, P, u, aI, aJ, bo, aK, bp, i, aL, aM, aN, Q int32
	var aO, aP, v, aQ, R, S, aR, n, T, w, bq, U, aS, d, f, x int32
	var j, aT, aU, V, br, aV, W, X, aW, y, Y, Z, aa, z, A, bs int32
	var aX, ab, B, aY, aZ, a0, ac, a1, a2, C, a3, D, a4, a5, ad, ae int32
	var af, E, ag, a6, a7, ah, a8, a9, ba, ai, F, bb, bc int32
	var bd, be, bf, bg, bh int64
	_ = br
	bi = m.G0
	h = bi - 336
	m.G0 = h
	bd = 4611686018427387904
	be = base.I64_extend_i32_u(l1)
	bf = base.I64_div_u_s(bd, be)
	if uint32(l1) < 4097 {
		goto j
	}
	o = 1
	aj = base.I32_clz(l1|o) ^ 31
	ak = aj - int32(uint32(aj)>>(uint(o)%32))
	k = int32(uint32(int32(int64(o<<(uint(ak)%32))+int64(int32(uint32(l1)>>(uint(ak)%32))))) >> (uint(o) % 32))
k:
	bg = bf + base.I64_extend_i32_u(base.B2i32(bf*be != bd))
	ao = l0 + -4
	ap = l0 + 8
	aq = 0
	p = 1
	b = aq
	q = aq
l:
	ar = 0
	as = base.B2i32(uint32(b) < uint32(l1))
	if as == ar {
		R = ar
		S = 1
		goto m
	}
	at = b << 2
	g = l0 + at
	c = l1 - b
	if uint32(c) < uint32(k) {
		goto c
	}
	if 2 <= uint32(c) {
		goto n
	}
	i = c
a:
	aL = 1
	v = i<<(uint(aL)%32) | aL
d:
	aQ = 1
	bh = base.I64_extend_i32_u(b)
	R = base.I32_wrap_i64(base.I64_clz((base.I64_extend_i32_u(int32(uint32(v)>>(uint(aQ)%32))+b)+bh)*bg ^ (base.I64_extend_i32_u(b-int32(uint32(p)>>(uint(aQ)%32)))+bh)*bg))
	S = v
m:
	if uint32(q) < 2 {
		a9 = p
		ba = q
		goto e
	}
	aR = b << 2
	n = p
	T = q
o:
	w = T + -1
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(h+270+w))))
	if uint32(bq) < uint32(R) {
		a9 = n
		ba = T
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(h+4+w<<2)))
	aS = 1
	d = int32(uint32(U) >> (uint(aS) % 32))
	f = int32(uint32(n) >> (uint(aS) % 32))
	x = d + f
	if uint32(l3) < uint32(x) {
		goto p
	}
	if (U|n)&1 == 0 {
		goto q
	}
p:
	j = l0 + (b-x)<<2
	if U&1 == 0 {
		goto r
	}
s:
	if n&1 != 0 {
		goto t
	}
	aU = 1
	Fn2647(m, j+d<<2, f, l2, l3, base.I32_clz(f|aU)<<(uint(aU)%32)^62, 0)
	a = m.M
t:
	if f == 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	if uint32(d) < uint32(f) {
		goto u
	}
	V = f
v:
	if uint32(l3) < uint32(V) {
		goto b
	}
	br = base.B2i32(uint32(f) < uint32(d))
	aV = 2
	W = j + d<<(uint(aV)%32)
	X = V << (uint(aV) % 32)
	if X == 0 {
		goto w
	}
	if uint32(f) < uint32(d) {
		goto x
	}
	aW = j
y:
	base.MemoryCopy(m, l2, aW, X)
w:
	y = l2 + X
	if uint32(f) < uint32(d) {
		goto z
	}
	Y = W
	Z = j
	aa = l2
A:
	z = *(*int32)(unsafe.Add(a, uint32(Y)))
	A = *(*int32)(unsafe.Add(a, uint32(aa)))
	bs = base.B2i32(uint32(z) < uint32(A))
	if uint32(z) < uint32(A) {
		goto B
	}
	aX = A
C:
	*(*int32)(unsafe.Add(a, uint32(Z))) = aX
	ab = Z + 4
	B = aa + base.B2i32(uint32(A) <= uint32(z))<<2
	if B == y {
		af = ab
		E = B
		ag = y
		goto f
	}
	aY = Y + bs<<2
	if aY != l0+aR {
		Y = aY
		Z = ab
		aa = B
		goto A
	}
	af = ab
	E = B
	ag = y
f:
	a6 = ag - E
	if a6 == 0 {
		goto b
	}
	base.MemoryCopy(m, af, E, a6)
b:
	a7 = 1
	ah = x<<(uint(a7)%32) | a7
D:
	a8 = 1
	if uint32(a8) < uint32(w) {
		n = ah
		T = w
		goto o
	}
	ai = ah
	F = a8
E:
	*(*uint8)(unsafe.Add(a, uint32(h+270+F))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(h+4+F<<2))) = ai
	if as == 0 {
		goto g
	}
	bb = 1
	p = S
	b = int32(uint32(S)>>(uint(bb)%32)) + b
	q = F + bb
	goto l
j:
	al = l1 - int32(uint32(l1)>>1)
	am = 64
	if uint32(al) < uint32(am) {
		goto F
	}
	an = am
G:
	k = an
	goto k
F:
	an = al
	goto G
g:
	if ai&1 != 0 {
		goto H
	}
	bc = 1
	Fn2647(m, l0, l1, l2, l3, base.I32_clz(l1|bc)<<(uint(bc)%32)^62, 0)
	a = m.M
H:
	m.G0 = h + 336
	return
c:
	if l4 != 0 {
		goto I
	}
	if uint32(k) < uint32(c) {
		goto J
	}
	aM = c
K:
	v = aM << 1
	goto d
n:
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	bj = base.B2i32(uint32(r) < uint32(au))
	if uint32(r) < uint32(au) {
		goto L
	}
	av = 2
	if c == av {
		i = av
		goto a
	}
	aw = 2
	G = aw
	ax = r
	H = ap + b<<(uint(aw)%32)
M:
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(ay) < uint32(ax) {
		e = G
		goto h
	}
	az = G + 1
	if c != az {
		G = az
		ax = ay
		H = H + 4
		goto M
	}
N:
	e = c
h:
	if uint32(e) < uint32(k) {
		goto c
	}
	if bj == 0 {
		i = e
		goto a
	}
	s = int32(uint32(e) >> 1)
	if s == 0 {
		i = e
		goto a
	}
	aE = e << 2
	K = g + aE
	if s == 1 {
		O = K
		P = e
		u = 0
		goto i
	}
	l = g
	t = ao + (aE + at)
	L = 0
O:
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bl
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	aF = 2
	aG = K + (L^1073741822)<<(uint(aF)%32)
	bm = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = l + 4
	bn = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bn
	*(*int32)(unsafe.Add(a, uint32(aH))) = bm
	N = L + aF
	if s&2147483646 != N {
		l = l + 8
		t = t + -8
		L = N
		goto O
	}
	if s&1 == 0 {
		i = e
		goto a
	}
	O = K
	P = e
	u = N
i:
	aI = 2
	aJ = g + u<<(uint(aI)%32)
	bo = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = O + (u^-1)<<(uint(aI)%32)
	bp = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bp
	*(*int32)(unsafe.Add(a, uint32(aK))) = bo
	i = P
	goto a
P:
	O = g + 8
	P = 2
	u = 0
	goto i
L:
	if c == 2 {
		goto P
	}
	aA = 2
	I = aA
	aB = r
	J = ap + b<<(uint(aA)%32)
Q:
	aC = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(aB) <= uint32(aC) {
		e = I
		goto h
	}
	aD = I + 1
	if c != aD {
		I = aD
		aB = aC
		J = J + 4
		goto Q
	}
	goto N
I:
	aN = 32
	if uint32(c) < uint32(aN) {
		goto R
	}
	Q = aN
S:
	aO = 0
	Fn2647(m, g, Q, l2, l3, aO, aO)
	a = m.M
	aP = 1
	v = Q<<(uint(aP)%32) | aP
	goto d
J:
	aM = k
	goto K
R:
	Q = c
	goto S
e:
	ai = a9
	F = ba
	goto E
r:
	aT = 1
	Fn2647(m, j, d, l2, l3, base.I32_clz(d|aT)<<(uint(aT)%32)^62, 0)
	a = m.M
	goto s
q:
	ah = x << 1
	goto D
u:
	V = d
	goto v
x:
	aW = W
	goto y
z:
	aZ = W
	a0 = y
	ac = ao + aR
T:
	a1 = -4
	a2 = a0 + a1
	C = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = aZ + a1
	D = *(*int32)(unsafe.Add(a, uint32(a3)))
	if uint32(D) < uint32(C) {
		goto U
	}
	a4 = D
V:
	*(*int32)(unsafe.Add(a, uint32(ac))) = a4
	a5 = 2
	ad = a2 + base.B2i32(uint32(C) < uint32(D))<<(uint(a5)%32)
	ae = a3 + base.B2i32(uint32(D) <= uint32(C))<<(uint(a5)%32)
	if ae == j {
		goto W
	}
	if ad != l2 {
		aZ = ae
		a0 = ad
		ac = ac + -4
		goto T
	}
W:
	af = ae
	E = l2
	ag = ad
	goto f
B:
	aX = z
	goto C
U:
	a4 = C
	goto V
	goto g
}
func Fn2647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var dM, Q, R, d, b, S, as, T, q, r, x, at, au, dN, dO, dP int32
	var av, aw, ax, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, y int32
	var ay, f, bP, dQ, az, U, aA, V, aB, z, bQ, bR, bS, aC, s, A int32
	var aD, dR, bT, aE, dS, bU, bV, aF, dT, bW, bX, aG, aH, dU, bY, bZ int32
	var b0, aI, aJ, W, aK, b1, aL, aM, b2, aN, aO, dV, b3, b4, aP, g int32
	var aQ, b5, b6, dW, B, aR, b7, t, C, aS, dX, b8, aT, dY, dZ, d0 int32
	var aU, b9, ca, aV, aW, cb, d1, cc, aX, X, Y, aY, aZ, D, cd, ce int32
	var cf, j, u, E, a0, a1, d2, cg, a2, d3, ch, ci, a3, d4, cj, ck int32
	var a4, a5, d5, cl, cm, cn, a6, Z, a7, a8, co, cp, a9, cq, ba, bb int32
	var bc, d6, cr, cs, bd, be, ct, h, d7, aa, F, cu, bf, v, G, bg int32
	var d8, cv, bh, d9, ea, eb, bi, cw, cx, bj, bk, cy, ec, cz, ed, ab int32
	var ee, c, ef, eg, eh, ei, ej, ek, el, cA, em, k, en, e, i, l int32
	var bl, bm, eo, cB, cC, H, cD, cE, bn, I, cF, cG, bo, J, cH, K int32
	var ep, cI, cJ, eq, cK, ac, cL, cM, ad, cN, cO, cP, ae, n, bp, bq int32
	var er, cQ, cR, L, cS, cT, br, N, cU, cV, bs, O, cW, P, es, cX int32
	var cY, et, cZ, af, c0, c1, ag, c2, c3, eu, c4, ev, c5, c6, c7, o int32
	var c8, bt, bu, c9, da, ah, db, ai, dc, dd, de, df, dg, dh, di, w int32
	var bv, bw, dj, dk, aj, dl, ak, dm, dn, do, dp, dq, dr, ds, dt, du int32
	var bx, by, bz, bA, bB, bC, al, am, ew, dv, an, ao, dw, dx, dy, dz int32
	var dA, dB, dC, dD, p, ap, dE, aq, ex, dF, ey, dG, dH, dI, dJ int32
	var ar, dK, dL int64
	_, _, _, _, _, _ = eo, ep, eq, er, es, et
	dM = m.G0
	Q = dM - 16
	m.G0 = Q
	if 33 <= uint32(l1) {
		goto h
	}
	e = l0
	i = l1
b:
	if uint32(i) < 2 {
		goto a
	}
	l = int32(uint32(i) >> 1)
	if 15 < uint32(i) {
		goto i
	}
	if uint32(i) <= 7 {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eo = base.B2i32(uint32(bl) < uint32(bm))
	if uint32(bl) < uint32(bm) {
		goto k
	}
	cB = 12
l:
	cC = e + cB
	H = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(e)))
	bn = e + base.B2i32(uint32(cE) <= uint32(cD))<<2
	I = *(*int32)(unsafe.Add(a, uint32(bn)))
	if uint32(I) < uint32(H) {
		goto m
	}
	cF = I
n:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = cF
	if uint32(bl) < uint32(bm) {
		goto o
	}
	cG = 8
p:
	bo = e + cG
	J = *(*int32)(unsafe.Add(a, uint32(bo)))
	cH = e + base.B2i32(uint32(cD) < uint32(cE))<<2
	K = *(*int32)(unsafe.Add(a, uint32(cH)))
	ep = base.B2i32(uint32(J) < uint32(K))
	if uint32(J) < uint32(K) {
		goto q
	}
	cI = K
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = cI
	if uint32(J) < uint32(K) {
		goto s
	}
	cJ = bo
t:
	eq = base.B2i32(uint32(H) < uint32(I))
	if uint32(H) < uint32(I) {
		goto u
	}
	cK = cJ
v:
	ac = *(*int32)(unsafe.Add(a, uint32(cK)))
	if uint32(H) < uint32(I) {
		goto w
	}
	cL = bn
x:
	if uint32(J) < uint32(K) {
		goto y
	}
	cM = cL
z:
	ad = *(*int32)(unsafe.Add(a, uint32(cM)))
	if uint32(ad) < uint32(ac) {
		goto A
	}
	cN = ad
B:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = cN
	if uint32(ac) < uint32(ad) {
		goto C
	}
	cO = ad
D:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = cO
	cP = l << 2
	ae = l2 + cP
	n = e + cP
	bp = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	er = base.B2i32(uint32(bp) < uint32(bq))
	if uint32(bp) < uint32(bq) {
		goto E
	}
	cQ = 12
F:
	cR = n + cQ
	L = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(n)))
	br = n + base.B2i32(uint32(cT) <= uint32(cS))<<2
	N = *(*int32)(unsafe.Add(a, uint32(br)))
	if uint32(N) < uint32(L) {
		goto G
	}
	cU = N
H:
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = cU
	if uint32(bp) < uint32(bq) {
		goto I
	}
	cV = 8
J:
	bs = n + cV
	O = *(*int32)(unsafe.Add(a, uint32(bs)))
	cW = n + base.B2i32(uint32(cS) < uint32(cT))<<2
	P = *(*int32)(unsafe.Add(a, uint32(cW)))
	es = base.B2i32(uint32(O) < uint32(P))
	if uint32(O) < uint32(P) {
		goto K
	}
	cX = P
L:
	*(*int32)(unsafe.Add(a, uint32(ae))) = cX
	if uint32(O) < uint32(P) {
		goto M
	}
	cY = bs
N:
	et = base.B2i32(uint32(L) < uint32(N))
	if uint32(L) < uint32(N) {
		goto O
	}
	cZ = cY
P:
	af = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if uint32(L) < uint32(N) {
		goto Q
	}
	c0 = br
R:
	if uint32(O) < uint32(P) {
		goto S
	}
	c1 = c0
T:
	ag = *(*int32)(unsafe.Add(a, uint32(c1)))
	if uint32(af) < uint32(ag) {
		goto U
	}
	c2 = ag
V:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = c2
	if uint32(ag) < uint32(af) {
		goto W
	}
	c3 = ag
X:
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = c3
	o = 4
c:
	c8 = i - l
	if uint32(l) <= uint32(o) {
		goto Y
	}
	bt = o
	bu = o << 2
Z:
	c9 = bt << 2
	da = l2 + c9
	ah = *(*int32)(unsafe.Add(a, uint32(e+c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = ah
	db = *(*int32)(unsafe.Add(a, uint32(da+-4)))
	if uint32(db) <= uint32(ah) {
		goto aa
	}
	ai = bu
	dc = db
ab:
	dd = l2 + ai
	*(*int32)(unsafe.Add(a, uint32(dd))) = dc
	if ai != 4 {
		goto ac
	}
	dg = l2
ad:
	*(*int32)(unsafe.Add(a, uint32(dg))) = ah
aa:
	dh = bt + 1
	if dh != l {
		bt = dh
		bu = bu + 4
		goto Z
	}
Y:
	di = l << 2
	w = l2 + di
	if uint32(c8) <= uint32(o) {
		goto ae
	}
	bv = o << 2
	bw = o
af:
	dj = bw << 2
	dk = w + dj
	aj = *(*int32)(unsafe.Add(a, uint32(e+di+dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = aj
	dl = *(*int32)(unsafe.Add(a, uint32(dk+-4)))
	if uint32(dl) <= uint32(aj) {
		goto ag
	}
	ak = bv
	dm = dl
ah:
	dn = w + ak
	*(*int32)(unsafe.Add(a, uint32(dn))) = dm
	if ak != 4 {
		goto ai
	}
	dq = w
aj:
	*(*int32)(unsafe.Add(a, uint32(dq))) = aj
ag:
	dr = bw + 1
	if dr != c8 {
		bv = bv + 4
		bw = dr
		goto af
	}
ae:
	ds = -4
	dt = i<<2 + ds
	du = l
	bx = l2
	by = e
	bz = w + ds
	bA = w
	bB = l2 + dt
	bC = e + dt
ak:
	al = *(*int32)(unsafe.Add(a, uint32(bA)))
	am = *(*int32)(unsafe.Add(a, uint32(bx)))
	ew = base.B2i32(uint32(al) < uint32(am))
	if uint32(al) < uint32(am) {
		goto al
	}
	dv = am
am:
	*(*int32)(unsafe.Add(a, uint32(by))) = dv
	an = *(*int32)(unsafe.Add(a, uint32(bB)))
	ao = *(*int32)(unsafe.Add(a, uint32(bz)))
	if uint32(ao) < uint32(an) {
		goto an
	}
	dw = ao
ao:
	*(*int32)(unsafe.Add(a, uint32(bC))) = dw
	dx = -4
	dy = by + 4
	if uint32(an) < uint32(ao) {
		goto ap
	}
	dz = 0
aq:
	dA = bz + dz
	if uint32(ao) <= uint32(an) {
		goto ar
	}
	dB = 0
as:
	dC = bB + dB
	dD = 2
	p = bx + base.B2i32(uint32(am) <= uint32(al))<<(uint(dD)%32)
	ap = bA + ew<<(uint(dD)%32)
	dE = du + -1
	if dE != 0 {
		du = dE
		bx = p
		by = dy
		bz = dA
		bA = ap
		bB = dC
		bC = bC + dx
		goto ak
	}
	aq = dA + 4
	if i&1 == 0 {
		dH = p
		dI = ap
		goto at
	}
	ex = base.B2i32(uint32(p) < uint32(aq))
	if uint32(p) < uint32(aq) {
		goto au
	}
	dF = ap
av:
	ey = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = ey
	dG = 2
	dH = p + ex<<(uint(dG)%32)
	dI = ap + base.B2i32(uint32(aq) <= uint32(p))<<(uint(dG)%32)
at:
	if dH != aq {
		goto aw
	}
	if dI == dC+4 {
		goto a
	}
aw:
	dJ = m.G1
	Fn217(m, dJ+83910, 153, dJ+522224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = Q + 16
	return
h:
	R = l2 + -4
	d = l0
	b = l1
	S = l4
	as = l5
d:
	if S != 0 {
		goto ax
	}
	Fn2646(m, d, b, l2, l3, 1)
	a = m.M
	goto a
e:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	cA = m.G1
	em = m.G0
	k = em - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cA + 210882
	en = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(en)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = cA + 534332
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn2771(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	ed = m.G1
	ab = ed + 534348
	ee = m.G0
	c = ee - 32
	m.G0 = c
	if uint32(b) < uint32(h) {
		goto aA
	}
	if uint32(b) < uint32(b) {
		goto aB
	}
	ef = m.G2
	ar = base.I64_extend_i32_u(ef+32) << 32
	if uint32(h) <= uint32(b) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ar | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ar | base.I64_extend_i32_u(c+8)
	eg = m.G1
	Fn217(m, eg+1206, c+16, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	T = int32(uint32(b) >> 3)
	q = d + T*28
	r = d + T<<4
	if uint32(b) < 64 {
		goto aD
	}
	if uint32(T) < 8 {
		av = d
		aw = r
		ax = q
		goto aE
	}
	x = int32(uint32(T) >> 3)
	at = x << 4
	au = x * 28
	dN = Fn2648(m, d, d+at, d+au, x)
	a = m.M
	dO = Fn2648(m, r, r+at, r+au, x)
	a = m.M
	dP = Fn2648(m, q, q+at, q+au, x)
	a = m.M
	av = dN
	aw = dO
	ax = dP
aE:
	bD = *(*int32)(unsafe.Add(a, uint32(av)))
	bE = *(*int32)(unsafe.Add(a, uint32(aw)))
	bF = base.B2i32(uint32(bD) < uint32(bE))
	bG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bF^base.B2i32(uint32(bE) < uint32(bG)) != 0 {
		goto aF
	}
	bH = aw
aG:
	if bF^base.B2i32(uint32(bD) < uint32(bG)) != 0 {
		goto aH
	}
	bI = bH
aI:
	y = bI
aJ:
	ay = S + -1
	f = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = f
	bP = int32(uint32(y-d) >> 2)
	if as == 0 {
		goto aK
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if uint32(f) <= uint32(dQ) {
		goto f
	}
aK:
	if uint32(l3) < uint32(b) {
		goto e
	}
	az = b << 2
	U = l2 + az
	aA = 0
	V = d
	aB = U
	z = bP
aL:
	bQ = z + -3
	if uint32(z) < uint32(bQ) {
		goto aM
	}
	bR = bQ
aN:
	bS = d + bR<<2
	if uint32(bS) <= uint32(V) {
		aJ = aA
		W = V
		aK = aB
		goto aO
	}
	aC = aA
	s = V
	A = aB
aP:
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	dR = base.B2i32(uint32(aD) < uint32(f))
	if uint32(aD) < uint32(f) {
		goto aQ
	}
	bT = A + -4
aR:
	*(*int32)(unsafe.Add(a, uint32(bT+aC<<2))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(s+4)))
	dS = base.B2i32(uint32(aE) < uint32(f))
	if uint32(aE) < uint32(f) {
		goto aS
	}
	bU = A + -8
aT:
	bV = aC + dR
	*(*int32)(unsafe.Add(a, uint32(bU+bV<<2))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(s+8)))
	dT = base.B2i32(uint32(aF) < uint32(f))
	if uint32(aF) < uint32(f) {
		goto aU
	}
	bW = A + -12
aV:
	bX = bV + dS
	*(*int32)(unsafe.Add(a, uint32(bW+bX<<2))) = aF
	aG = A + -16
	aH = *(*int32)(unsafe.Add(a, uint32(s+12)))
	dU = base.B2i32(uint32(aH) < uint32(f))
	if uint32(aH) < uint32(f) {
		goto aW
	}
	bY = aG
aX:
	bZ = bX + dT
	*(*int32)(unsafe.Add(a, uint32(bY+bZ<<2))) = aH
	b0 = bZ + dU
	aI = s + 16
	if uint32(aI) < uint32(bS) {
		aC = b0
		s = aI
		A = aG
		goto aP
	}
	aJ = b0
	W = aI
	aK = aG
aO:
	b1 = d + z<<2
	if uint32(b1) <= uint32(W) {
		g = aJ
		aQ = W
		b5 = aK
		goto aY
	}
	aL = aJ
	aM = W
	b2 = aK
aZ:
	aN = b2 + -4
	aO = *(*int32)(unsafe.Add(a, uint32(aM)))
	dV = base.B2i32(uint32(aO) < uint32(f))
	if uint32(aO) < uint32(f) {
		goto a0
	}
	b3 = aN
a1:
	*(*int32)(unsafe.Add(a, uint32(b3+aL<<2))) = aO
	b4 = aL + dV
	aP = aM + 4
	if uint32(aP) < uint32(b1) {
		aL = b4
		aM = aP
		b2 = aN
		goto aZ
	}
	g = b4
	aQ = aP
	b5 = aN
aY:
	if z == b {
		goto a2
	}
	b6 = b5 + -4
	dW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(b6+g<<2))) = dW
	aA = g
	V = aQ + 4
	aB = b6
	z = b
	goto aL
aD:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	bL = base.B2i32(uint32(bJ) < uint32(bK))
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	if bL^base.B2i32(uint32(bK) < uint32(bM)) != 0 {
		goto a3
	}
	bN = r
a4:
	if bL^base.B2i32(uint32(bJ) < uint32(bM)) != 0 {
		goto a5
	}
	bO = bN
a6:
	y = bO
	goto aJ
aF:
	bH = ax
	goto aG
aH:
	bI = av
	goto aI
a3:
	bN = q
	goto a4
a5:
	bO = d
	goto a6
f:
	if uint32(l3) < uint32(b) {
		goto e
	}
	aX = b << 2
	X = l2 + aX
	Y = d
	aY = X
	aZ = 0
	D = bP
a7:
	cd = D + -3
	if uint32(D) < uint32(cd) {
		goto a8
	}
	ce = cd
a9:
	cf = d + ce<<2
	if uint32(cf) <= uint32(Y) {
		Z = Y
		a7 = aY
		a8 = aZ
		goto ba
	}
	j = *(*int32)(unsafe.Add(a, uint32(y)))
	u = Y
	E = aY
	a0 = aZ
bb:
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	d2 = base.B2i32(uint32(a1) <= uint32(j))
	if uint32(a1) <= uint32(j) {
		goto bc
	}
	cg = E + -4
bd:
	*(*int32)(unsafe.Add(a, uint32(cg+a0<<2))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	d3 = base.B2i32(uint32(a2) <= uint32(j))
	if uint32(a2) <= uint32(j) {
		goto be
	}
	ch = E + -8
bf:
	ci = a0 + d2
	*(*int32)(unsafe.Add(a, uint32(ch+ci<<2))) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(u+8)))
	d4 = base.B2i32(uint32(a3) <= uint32(j))
	if uint32(a3) <= uint32(j) {
		goto bg
	}
	cj = E + -12
bh:
	ck = ci + d3
	*(*int32)(unsafe.Add(a, uint32(cj+ck<<2))) = a3
	a4 = E + -16
	a5 = *(*int32)(unsafe.Add(a, uint32(u+12)))
	d5 = base.B2i32(uint32(a5) <= uint32(j))
	if uint32(a5) <= uint32(j) {
		goto bi
	}
	cl = a4
bj:
	cm = ck + d4
	*(*int32)(unsafe.Add(a, uint32(cl+cm<<2))) = a5
	cn = cm + d5
	a6 = u + 16
	if uint32(a6) < uint32(cf) {
		u = a6
		E = a4
		a0 = cn
		goto bb
	}
	Z = a6
	a7 = a4
	a8 = cn
ba:
	co = d + D<<2
	if uint32(co) <= uint32(Z) {
		be = Z
		ct = a7
		h = a8
		goto bk
	}
	cp = *(*int32)(unsafe.Add(a, uint32(y)))
	a9 = Z
	cq = a7
	ba = a8
bl:
	bb = cq + -4
	bc = *(*int32)(unsafe.Add(a, uint32(a9)))
	d6 = base.B2i32(uint32(bc) <= uint32(cp))
	if uint32(bc) <= uint32(cp) {
		goto bm
	}
	cr = bb
bn:
	*(*int32)(unsafe.Add(a, uint32(cr+ba<<2))) = bc
	cs = ba + d6
	bd = a9 + 4
	if uint32(bd) < uint32(co) {
		a9 = bd
		cq = bb
		ba = cs
		goto bl
	}
	be = bd
	ct = bb
	h = cs
bk:
	if D == b {
		goto bo
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(l2+h<<2))) = d7
	Y = be + 4
	aY = ct + -4
	aZ = h + 1
	D = b
	goto a7
a2:
	B = g << 2
	if B == 0 {
		goto bp
	}
	base.MemoryCopy(m, d, l2, B)
bp:
	aR = b - g
	if b == g {
		goto g
	}
	b7 = aR & 3
	if 4294967292 < uint32(g-b) {
		b9 = 0
		goto bq
	}
	t = d + B
	C = 0
	aS = R + az
br:
	dX = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(t))) = dX
	b8 = 4
	aT = 2
	dY = *(*int32)(unsafe.Add(a, uint32(U+(C^1073741822)<<(uint(aT)%32))))
	*(*int32)(unsafe.Add(a, uint32(t+b8))) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(U+(C^1073741821)<<(uint(aT)%32))))
	*(*int32)(unsafe.Add(a, uint32(t+8))) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(U+(C^1073741820)<<(uint(aT)%32))))
	*(*int32)(unsafe.Add(a, uint32(t+12))) = d0
	aU = C + b8
	if aR&-4 != aU {
		t = t + 16
		C = aU
		aS = aS + -16
		goto br
	}
	if b7 == 0 {
		goto g
	}
	b9 = aU
bq:
	ca = b9 << 2
	aV = R + (az - ca)
	aW = d + ca + B
	cb = b7
bs:
	d1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = d1
	cc = cb + -1
	if cc != 0 {
		aV = aV + -4
		aW = aW + 4
		cb = cc
		goto bs
	}
g:
	if g == 0 {
		goto f
	}
	if uint32(b) < uint32(g) {
		goto ay
	}
	Fn2647(m, d+B, aR, l2, l3, ay, Q+12)
	a = m.M
	if 33 <= uint32(g) {
		b = g
		S = ay
		goto d
	}
	e = d
	i = g
	goto b
aM:
	bR = 0
	goto aN
aQ:
	bT = l2
	goto aR
aS:
	bU = l2
	goto aT
aU:
	bW = l2
	goto aV
aW:
	bY = l2
	goto aX
a0:
	b3 = l2
	goto a1
bo:
	aa = h << 2
	if aa == 0 {
		goto bt
	}
	base.MemoryCopy(m, d, l2, aa)
bt:
	if b == h {
		goto a
	}
	F = b - h
	cu = F & 3
	bf = d + aa
	if 4294967292 < uint32(h-b) {
		cw = 0
		goto bu
	}
	v = bf
	G = 0
	bg = R + aX
bv:
	d8 = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d8
	cv = 4
	bh = 2
	d9 = *(*int32)(unsafe.Add(a, uint32(X+(G^1073741822)<<(uint(bh)%32))))
	*(*int32)(unsafe.Add(a, uint32(v+cv))) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(X+(G^1073741821)<<(uint(bh)%32))))
	*(*int32)(unsafe.Add(a, uint32(v+8))) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(X+(G^1073741820)<<(uint(bh)%32))))
	*(*int32)(unsafe.Add(a, uint32(v+12))) = eb
	bi = G + cv
	if F&-4 != bi {
		v = v + 16
		G = bi
		bg = bg + -16
		goto bv
	}
	if cu == 0 {
		goto bw
	}
	cw = bi
bu:
	cx = cw << 2
	bj = R - cx + aX
	bk = d + cx + aa
	cy = cu
bx:
	ec = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ec
	cz = cy + -1
	if cz != 0 {
		bj = bj + -4
		bk = bk + 4
		cy = cz
		goto bx
	}
bw:
	if uint32(b) < uint32(h) {
		goto az
	}
	if uint32(F) < 33 {
		e = bf
		i = F
		goto b
	}
	d = bf
	b = F
	S = ay
	as = 0
	goto d
a8:
	ce = 0
	goto a9
bc:
	cg = l2
	goto bd
be:
	ch = l2
	goto bf
bg:
	cj = l2
	goto bh
bi:
	cl = l2
	goto bj
bm:
	cr = l2
	goto bn
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ar | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ar | base.I64_extend_i32_u(c+8)
	el = m.G1
	Fn217(m, el+1881, c+16, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	ej = m.G2
	dL = base.I64_extend_i32_u(ej+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dL | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dL | base.I64_extend_i32_u(c+8)
	ek = m.G1
	Fn217(m, ek+1881, c+16, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	eh = m.G2
	dK = base.I64_extend_i32_u(eh+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dK | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dK | base.I64_extend_i32_u(c+8)
	ei = m.G1
	Fn217(m, ei+1824, c+16, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c5 = 2
	c6 = l2 + i<<(uint(c5)%32)
	Fn2649(m, e, l2, c6)
	a = m.M
	c7 = l << (uint(c5) % 32)
	Fn2649(m, e+c7, l2+c7, c6+32)
	a = m.M
	o = 8
	goto c
j:
	eu = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = eu
	c4 = l << 2
	ev = *(*int32)(unsafe.Add(a, uint32(e+c4)))
	*(*int32)(unsafe.Add(a, uint32(l2+c4))) = ev
	o = 1
	goto c
k:
	cB = 8
	goto l
m:
	cF = H
	goto n
o:
	cG = 12
	goto p
q:
	cI = J
	goto r
s:
	cJ = bn
	goto t
u:
	cK = cC
	goto v
w:
	cL = bo
	goto x
y:
	cM = cH
	goto z
A:
	cN = ac
	goto B
C:
	cO = ac
	goto D
E:
	cQ = 8
	goto F
G:
	cU = L
	goto H
I:
	cV = 12
	goto J
K:
	cX = O
	goto L
M:
	cY = br
	goto N
O:
	cZ = cR
	goto P
Q:
	c0 = bs
	goto R
S:
	c1 = cW
	goto T
U:
	c2 = af
	goto V
W:
	c3 = af
	goto X
by:
	dg = l2 + de
	goto ad
ac:
	de = ai + -4
	df = *(*int32)(unsafe.Add(a, uint32(dd+-8)))
	if uint32(ah) < uint32(df) {
		ai = de
		dc = df
		goto ab
	}
	goto by
bz:
	dq = w + do
	goto aj
ai:
	do = ak + -4
	dp = *(*int32)(unsafe.Add(a, uint32(dn+-8)))
	if uint32(aj) < uint32(dp) {
		ak = do
		dm = dp
		goto ah
	}
	goto bz
al:
	dv = al
	goto am
an:
	dw = an
	goto ao
ap:
	dz = dx
	goto aq
ar:
	dB = -4
	goto as
au:
	dF = p
	goto av
}
func Fn2843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bg, g, o, an, ao, ap, aq, ar, k, as, at, p, d, q, au, av int32
	var l, h, b, r, aw, bh, ax, D, ay, E, az, aA, F, aB, G, aC int32
	var aD, e, s, aE, H, I, J, K, aF, L, aG, aH, N, O, t, P int32
	var aI, aJ, aK, i, aL, aM, aN, Q, aO, aP, u, aQ, R, S, aR, n int32
	var T, v, bi, U, aS, c, f, w, j, aT, aU, V, bj, aV, W, X int32
	var aW, x, y, Y, z, Z, aa, bk, aX, ab, A, aY, aZ, a0, ac, a1 int32
	var ad, ae, af, ag, bl, a2, a3, ah, ai, aj, ak, B, a4, a5, al, a6 int32
	var a7, a8, am, C, a9, ba int32
	var bb, bc, bd, be, bm, bn, bo, bp, bq, br, bf, bs, bt int64
	_ = bj
	bg = m.G0
	g = bg - 336
	m.G0 = g
	bb = 4611686018427387904
	bc = base.I64_extend_i32_u(l1)
	bd = base.I64_div_u_s(bb, bc)
	if uint32(l1) < 4097 {
		goto j
	}
	o = 1
	an = base.I32_clz(l1|o) ^ 31
	ao = an - int32(uint32(an)>>(uint(o)%32))
	k = int32(uint32(int32(int64(o<<(uint(ao)%32))+int64(int32(uint32(l1)>>(uint(ao)%32))))) >> (uint(o) % 32))
k:
	be = bd + base.I64_extend_i32_u(base.B2i32(bd*bc != bb))
	as = l0 + 16
	at = 0
	p = 1
	d = at
	q = at
l:
	au = 0
	av = base.B2i32(uint32(d) < uint32(l1))
	if av == au {
		R = au
		S = 1
		goto m
	}
	l = d << 3
	h = l0 + l
	b = l1 - d
	if uint32(b) < uint32(k) {
		goto c
	}
	if 2 <= uint32(b) {
		goto n
	}
	i = b
a:
	aL = 1
	u = i<<(uint(aL)%32) | aL
d:
	aQ = 1
	bf = base.I64_extend_i32_u(d)
	R = base.I32_wrap_i64(base.I64_clz((base.I64_extend_i32_u(int32(uint32(u)>>(uint(aQ)%32))+d)+bf)*be ^ (base.I64_extend_i32_u(d-int32(uint32(p)>>(uint(aQ)%32)))+bf)*be))
	S = u
m:
	if uint32(q) < 2 {
		a7 = p
		a8 = q
		goto e
	}
	aR = d << 3
	n = p
	T = q
o:
	v = T + -1
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(g+270+v))))
	if uint32(bi) < uint32(R) {
		a7 = n
		a8 = T
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(g+4+v<<2)))
	aS = 1
	c = int32(uint32(U) >> (uint(aS) % 32))
	f = int32(uint32(n) >> (uint(aS) % 32))
	w = c + f
	if uint32(l3) < uint32(w) {
		goto p
	}
	if (U|n)&1 == 0 {
		goto q
	}
p:
	j = l0 + (d-w)<<3
	if U&1 == 0 {
		goto r
	}
s:
	if n&1 != 0 {
		goto t
	}
	aU = 1
	Fn2844(m, j+c<<3, f, l2, l3, base.I32_clz(f|aU)<<(uint(aU)%32)^62, 0)
	a = m.M
t:
	if f == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	if uint32(c) < uint32(f) {
		goto u
	}
	V = f
v:
	if uint32(l3) < uint32(V) {
		goto b
	}
	bj = base.B2i32(uint32(f) < uint32(c))
	aV = 3
	W = j + c<<(uint(aV)%32)
	X = V << (uint(aV) % 32)
	if X == 0 {
		goto w
	}
	if uint32(f) < uint32(c) {
		goto x
	}
	aW = j
y:
	base.MemoryCopy(m, l2, aW, X)
w:
	x = l2 + X
	if uint32(f) < uint32(c) {
		goto z
	}
	y = W
	Y = j
	z = l2
A:
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	bk = base.B2i32(uint32(Z) < uint32(aa))
	if uint32(Z) < uint32(aa) {
		goto B
	}
	aX = z
C:
	bs = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = bs
	ab = Y + 8
	A = z + base.B2i32(uint32(aa) <= uint32(Z))<<3
	if A == x {
		aj = ab
		ak = x
		B = A
		goto f
	}
	aY = y + bk<<3
	if aY != l0+aR {
		y = aY
		Y = ab
		z = A
		goto A
	}
	aj = ab
	ak = x
	B = A
f:
	a4 = ak - B
	if a4 == 0 {
		goto b
	}
	base.MemoryCopy(m, aj, B, a4)
b:
	a5 = 1
	al = w<<(uint(a5)%32) | a5
D:
	a6 = 1
	if uint32(a6) < uint32(v) {
		n = al
		T = v
		goto o
	}
	am = al
	C = a6
E:
	*(*uint8)(unsafe.Add(a, uint32(g+270+C))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(g+4+C<<2))) = am
	if av == 0 {
		goto g
	}
	a9 = 1
	p = S
	d = int32(uint32(S)>>(uint(a9)%32)) + d
	q = C + a9
	goto l
j:
	ap = l1 - int32(uint32(l1)>>1)
	aq = 64
	if uint32(ap) < uint32(aq) {
		goto F
	}
	ar = aq
G:
	k = ar
	goto k
F:
	ar = ap
	goto G
g:
	if am&1 != 0 {
		goto H
	}
	ba = 1
	Fn2844(m, l0, l1, l2, l3, base.I32_clz(l1|ba)<<(uint(ba)%32)^62, 0)
	a = m.M
H:
	m.G0 = g + 336
	return
c:
	if l4 != 0 {
		goto I
	}
	if uint32(k) < uint32(b) {
		goto J
	}
	aM = b
K:
	u = aM << 1
	goto d
n:
	r = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	bh = base.B2i32(uint32(r) < uint32(aw))
	if uint32(r) < uint32(aw) {
		goto L
	}
	ax = 2
	if b == ax {
		i = ax
		goto a
	}
	D = 2
	ay = r
	E = as + l
M:
	az = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(az) < uint32(ay) {
		e = D
		goto h
	}
	aA = D + 1
	if b != aA {
		D = aA
		ay = az
		E = E + 8
		goto M
	}
N:
	e = b
h:
	if uint32(e) < uint32(k) {
		goto c
	}
	if bh == 0 {
		i = e
		goto a
	}
	s = int32(uint32(e) >> 1)
	if s == 0 {
		i = e
		goto a
	}
	aE = e << 3
	H = h + aE
	if s == 1 {
		O = H
		t = 0
		P = e
		goto i
	}
	I = 0
	J = l0 + aE
	K = l0
O:
	aF = J + l + -8
	bm = *(*int64)(unsafe.Add(a, uint32(aF)))
	L = K + l
	bn = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(aF))) = bn
	*(*int64)(unsafe.Add(a, uint32(L))) = bm
	aG = L + 8
	bo = *(*int64)(unsafe.Add(a, uint32(aG)))
	aH = H + (I^536870910)<<3
	bp = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(aG))) = bp
	*(*int64)(unsafe.Add(a, uint32(aH))) = bo
	N = I + 2
	if s&2147483646 != N {
		I = N
		J = J + -16
		K = K + 16
		goto O
	}
	if s&1 == 0 {
		i = e
		goto a
	}
	O = H
	t = N
	P = e
i:
	aI = 3
	aJ = h + t<<(uint(aI)%32)
	bq = *(*int64)(unsafe.Add(a, uint32(aJ)))
	aK = O + (t^-1)<<(uint(aI)%32)
	br = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(aJ))) = br
	*(*int64)(unsafe.Add(a, uint32(aK))) = bq
	i = P
	goto a
P:
	O = h + 16
	t = 0
	P = 2
	goto i
L:
	if b == 2 {
		goto P
	}
	F = 2
	aB = r
	G = as + l
Q:
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(aB) <= uint32(aC) {
		e = F
		goto h
	}
	aD = F + 1
	if b != aD {
		F = aD
		aB = aC
		G = G + 8
		goto Q
	}
	goto N
I:
	aN = 32
	if uint32(b) < uint32(aN) {
		goto R
	}
	Q = aN
S:
	aO = 0
	Fn2844(m, h, Q, l2, l3, aO, aO)
	a = m.M
	aP = 1
	u = Q<<(uint(aP)%32) | aP
	goto d
J:
	aM = k
	goto K
R:
	Q = b
	goto S
e:
	am = a7
	C = a8
	goto E
r:
	aT = 1
	Fn2844(m, j, c, l2, l3, base.I32_clz(c|aT)<<(uint(aT)%32)^62, 0)
	a = m.M
	goto s
q:
	al = w << 1
	goto D
u:
	V = c
	goto v
x:
	aW = W
	goto y
z:
	aZ = W
	a0 = x
	ac = l0 + -8 + aR
T:
	a1 = -8
	ad = aZ + a1
	ae = a0 + a1
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(ad)))
	bl = base.B2i32(uint32(af) < uint32(ag))
	if uint32(af) < uint32(ag) {
		goto U
	}
	a2 = ae
V:
	bt = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(ac))) = bt
	a3 = 3
	ah = ae + bl<<(uint(a3)%32)
	ai = ad + base.B2i32(uint32(ag) <= uint32(af))<<(uint(a3)%32)
	if ai == j {
		goto W
	}
	if ah != l2 {
		aZ = ai
		a0 = ah
		ac = ac + -8
		goto T
	}
W:
	aj = ai
	ak = ah
	B = l2
	goto f
B:
	aX = y
	goto C
U:
	a2 = ad
	goto V
	goto g
}
func Fn2844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var dP, x, I, d, b, J, ax, K, s, t, y, ay, az, dQ, dR, dS int32
	var aA, aB, aC, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, u int32
	var aD, dT, f, bS, dU, aE, L, aF, N, aG, z, bT, bU, bV, aH, p int32
	var A, bW, dV, bX, bY, bZ, dW, b0, b1, b2, b3, dX, b4, b5, aI, b6 int32
	var b7, dY, b8, b9, ca, aJ, aK, O, aL, cb, aM, P, cc, aN, cd, dZ int32
	var ce, cf, aO, g, aP, cg, ch, B, aQ, ci, v, C, aR, aS, aT, cj int32
	var ck, aU, aV, cl, cm, aW, Q, R, aX, aY, D, cn, co, cp, j, q int32
	var E, aZ, cq, d0, cr, cs, ct, d1, cu, cv, cw, cx, d2, cy, cz, a0 int32
	var cA, cB, d3, cC, cD, cE, a1, S, a2, a3, cF, cG, T, cH, a4, a5 int32
	var cI, d4, cJ, cK, a6, a7, cL, h, U, F, cM, a8, w, G, a9, ba int32
	var bb, cN, cO, bc, bd, cP, cQ, d5, V, d6, c, d7, d8, d9, ea, eb int32
	var ec, ed, cR, ee, k, ef, e, i, l, be, bf, eg, cS, W, cT, cU int32
	var bg, X, Y, eh, cV, Z, cW, bh, aa, ab, ei, cX, cY, ac, cZ, ad int32
	var bi, bj, ej, c0, c1, c2, ae, n, bk, bl, ek, c3, af, c4, c5, bm int32
	var ag, ah, el, c6, c7, bn, ai, c8, aj, ak, em, al, c9, am, bo, bp int32
	var en, da, db, dc, dd, de, df, dg, o, dh, bq, br, di, dj, eo, dk int32
	var an, bs, dl, ep, dm, dn, do, H, bt, bu, bv, bw, dp, dq, eq, dr int32
	var bx, by, bz, ds, er, dt, du, dv, dw, ao, bA, ap, aq, bB, ar, dx int32
	var bC, bD, es, dy, as, at, et, dz, dA, dB, dC, dD, dE, dF, dG, r int32
	var au, dH, av, eu, dI, dJ, dK, dL, dM int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int64
	var eL, eM, eN, eO, eP, eQ, aw, dN, dO, eR, eS, eT, eU, eV, eW, eX int64
	var eY, eZ, e0, bE, e1, bF, e2, e3, e4, e5 int64
	_, _, _, _, _, _, _, _, _ = eg, eh, ei, ej, ek, el, em, en, et
	dP = m.G0
	x = dP - 16
	m.G0 = x
	if 33 <= uint32(l1) {
		goto h
	}
	e = l0
	i = l1
b:
	if uint32(i) < 2 {
		goto a
	}
	l = int32(uint32(i) >> 1)
	if 15 < uint32(i) {
		goto i
	}
	if uint32(i) <= 7 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eg = base.B2i32(uint32(be) < uint32(bf))
	if uint32(be) < uint32(bf) {
		goto k
	}
	cS = 16
l:
	W = e + cS
	cT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	bg = e + base.B2i32(uint32(cT) < uint32(cU))<<3
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(bg)))
	eh = base.B2i32(uint32(X) < uint32(Y))
	if uint32(X) < uint32(Y) {
		goto m
	}
	cV = bg
n:
	eR = *(*int64)(unsafe.Add(a, uint32(cV)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = eR
	Z = e + base.B2i32(uint32(cU) <= uint32(cT))<<3
	if uint32(be) < uint32(bf) {
		goto o
	}
	cW = 24
p:
	bh = e + cW
	aa = *(*int32)(unsafe.Add(a, uint32(bh)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z)))
	ei = base.B2i32(uint32(aa) < uint32(ab))
	if uint32(aa) < uint32(ab) {
		goto q
	}
	cX = bh
r:
	eS = *(*int64)(unsafe.Add(a, uint32(cX)))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = eS
	if uint32(X) < uint32(Y) {
		goto s
	}
	cY = W
t:
	if uint32(aa) < uint32(ab) {
		goto u
	}
	ac = cY
v:
	if uint32(aa) < uint32(ab) {
		goto w
	}
	cZ = Z
x:
	if uint32(X) < uint32(Y) {
		goto y
	}
	ad = cZ
z:
	bi = *(*int32)(unsafe.Add(a, uint32(ac)))
	bj = *(*int32)(unsafe.Add(a, uint32(ad)))
	ej = base.B2i32(uint32(bi) < uint32(bj))
	if uint32(bi) < uint32(bj) {
		goto A
	}
	c0 = ad
B:
	eT = *(*int64)(unsafe.Add(a, uint32(c0)))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = eT
	if uint32(bi) < uint32(bj) {
		goto C
	}
	c1 = ac
D:
	eU = *(*int64)(unsafe.Add(a, uint32(c1)))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = eU
	c2 = l << 3
	ae = l2 + c2
	n = e + c2
	bk = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ek = base.B2i32(uint32(bk) < uint32(bl))
	if uint32(bk) < uint32(bl) {
		goto E
	}
	c3 = 16
F:
	af = n + c3
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(n)))
	bm = n + base.B2i32(uint32(c4) < uint32(c5))<<3
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(bm)))
	el = base.B2i32(uint32(ag) < uint32(ah))
	if uint32(ag) < uint32(ah) {
		goto G
	}
	c6 = bm
H:
	eV = *(*int64)(unsafe.Add(a, uint32(c6)))
	*(*int64)(unsafe.Add(a, uint32(ae))) = eV
	if uint32(bk) < uint32(bl) {
		goto I
	}
	c7 = 24
J:
	bn = n + c7
	ai = n + base.B2i32(uint32(c5) <= uint32(c4))<<3
	if uint32(ag) < uint32(ah) {
		goto K
	}
	c8 = af
L:
	aj = *(*int32)(unsafe.Add(a, uint32(bn)))
	ak = *(*int32)(unsafe.Add(a, uint32(ai)))
	em = base.B2i32(uint32(aj) < uint32(ak))
	if uint32(aj) < uint32(ak) {
		goto M
	}
	al = c8
N:
	if uint32(aj) < uint32(ak) {
		goto O
	}
	c9 = ai
P:
	if uint32(ag) < uint32(ah) {
		goto Q
	}
	am = c9
R:
	bo = *(*int32)(unsafe.Add(a, uint32(al)))
	bp = *(*int32)(unsafe.Add(a, uint32(am)))
	en = base.B2i32(uint32(bo) < uint32(bp))
	if uint32(bo) < uint32(bp) {
		goto S
	}
	da = am
T:
	eW = *(*int64)(unsafe.Add(a, uint32(da)))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = eW
	if uint32(bo) < uint32(bp) {
		goto U
	}
	db = al
V:
	eX = *(*int64)(unsafe.Add(a, uint32(db)))
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = eX
	if uint32(aj) < uint32(ak) {
		goto W
	}
	dc = bn
X:
	eY = *(*int64)(unsafe.Add(a, uint32(dc)))
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = eY
	o = 4
c:
	dh = i - l
	if uint32(l) <= uint32(o) {
		goto Y
	}
	bq = o
	br = o << 3
Z:
	di = bq << 3
	dj = l2 + di
	bE = *(*int64)(unsafe.Add(a, uint32(e+di)))
	*(*int64)(unsafe.Add(a, uint32(dj))) = bE
	eo = *(*int32)(unsafe.Add(a, uint32(dj+-8)))
	dk = base.I32_wrap_i64(bE)
	if uint32(eo) <= uint32(dk) {
		goto aa
	}
	an = br
ab:
	bs = l2 + an
	e1 = *(*int64)(unsafe.Add(a, uint32(bs+-8)))
	*(*int64)(unsafe.Add(a, uint32(bs))) = e1
	if an != 8 {
		goto ac
	}
	dm = l2
ad:
	*(*int64)(unsafe.Add(a, uint32(dm))) = bE
aa:
	dn = bq + 1
	if dn != l {
		bq = dn
		br = br + 8
		goto Z
	}
Y:
	do = l << 3
	H = l2 + do
	if uint32(dh) <= uint32(o) {
		goto ae
	}
	bt = o << 3
	bu = o
	bv = 8
	bw = H
af:
	dp = bu << 3
	dq = H + dp
	bF = *(*int64)(unsafe.Add(a, uint32(e+do+dp)))
	*(*int64)(unsafe.Add(a, uint32(dq))) = bF
	eq = *(*int32)(unsafe.Add(a, uint32(dq+-8)))
	dr = base.I32_wrap_i64(bF)
	if uint32(eq) <= uint32(dr) {
		goto ag
	}
	bx = bw
	by = bv
ah:
	bz = bx + bt
	e2 = *(*int64)(unsafe.Add(a, uint32(bz+-8)))
	*(*int64)(unsafe.Add(a, uint32(bz))) = e2
	if bt != by {
		goto ai
	}
	dt = H
aj:
	*(*int64)(unsafe.Add(a, uint32(dt))) = bF
ag:
	du = bu + 1
	if du != dh {
		bu = du
		bv = bv + -8
		bw = bw + 8
		goto af
	}
ae:
	dv = -8
	dw = i<<3 + dv
	ao = l2
	bA = e
	ap = H + dv
	aq = l2 + dw
	bB = e + dw
	ar = H
	dx = l
ak:
	bC = *(*int32)(unsafe.Add(a, uint32(ar)))
	bD = *(*int32)(unsafe.Add(a, uint32(ao)))
	es = base.B2i32(uint32(bC) < uint32(bD))
	if uint32(bC) < uint32(bD) {
		goto al
	}
	dy = ao
am:
	e3 = *(*int64)(unsafe.Add(a, uint32(dy)))
	*(*int64)(unsafe.Add(a, uint32(bA))) = e3
	as = *(*int32)(unsafe.Add(a, uint32(aq)))
	at = *(*int32)(unsafe.Add(a, uint32(ap)))
	et = base.B2i32(uint32(as) < uint32(at))
	if uint32(as) < uint32(at) {
		goto an
	}
	dz = aq
ao:
	e4 = *(*int64)(unsafe.Add(a, uint32(dz)))
	*(*int64)(unsafe.Add(a, uint32(bB))) = e4
	dA = -8
	dB = bA + 8
	if uint32(as) < uint32(at) {
		goto ap
	}
	dC = 0
aq:
	dD = ap + dC
	if uint32(at) <= uint32(as) {
		goto ar
	}
	dE = 0
as:
	dF = aq + dE
	dG = 3
	r = ao + base.B2i32(uint32(bD) <= uint32(bC))<<(uint(dG)%32)
	au = ar + es<<(uint(dG)%32)
	dH = dx + -1
	if dH != 0 {
		ao = r
		bA = dB
		ap = dD
		aq = dF
		bB = bB + dA
		ar = au
		dx = dH
		goto ak
	}
	av = dD + 8
	if i&1 == 0 {
		dK = r
		dL = au
		goto at
	}
	eu = base.B2i32(uint32(r) < uint32(av))
	if uint32(r) < uint32(av) {
		goto au
	}
	dI = au
av:
	e5 = *(*int64)(unsafe.Add(a, uint32(dI)))
	*(*int64)(unsafe.Add(a, uint32(dB))) = e5
	dJ = 3
	dK = r + eu<<(uint(dJ)%32)
	dL = au + base.B2i32(uint32(av) <= uint32(r))<<(uint(dJ)%32)
at:
	if dK != av {
		goto aw
	}
	if dL == dF+8 {
		goto a
	}
aw:
	dM = m.G1
	Fn217(m, dM+83910, 153, dM+522224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = x + 16
	return
h:
	I = l2 + -8
	d = l0
	b = l1
	J = l4
	ax = l5
d:
	if J != 0 {
		goto ax
	}
	Fn2843(m, d, b, l2, l3, 1)
	a = m.M
	goto a
e:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	cR = m.G1
	ee = m.G0
	k = ee - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cR + 210882
	ef = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(ef)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = cR + 534332
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn2771(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	d5 = m.G1
	V = d5 + 534348
	d6 = m.G0
	c = d6 - 32
	m.G0 = c
	if uint32(b) < uint32(h) {
		goto aA
	}
	if uint32(b) < uint32(b) {
		goto aB
	}
	d7 = m.G2
	aw = base.I64_extend_i32_u(d7+32) << 32
	if uint32(h) <= uint32(b) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aw | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aw | base.I64_extend_i32_u(c+8)
	d8 = m.G1
	Fn217(m, d8+1206, c+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	K = int32(uint32(b) >> 3)
	s = d + K*56
	t = d + K<<5
	if uint32(b) < 64 {
		goto aD
	}
	if uint32(K) < 8 {
		aA = d
		aB = t
		aC = s
		goto aE
	}
	y = int32(uint32(K) >> 3)
	ay = y << 5
	az = y * 56
	dQ = Fn2841(m, d, d+ay, d+az, y)
	a = m.M
	dR = Fn2841(m, t, t+ay, t+az, y)
	a = m.M
	dS = Fn2841(m, s, s+ay, s+az, y)
	a = m.M
	aA = dQ
	aB = dR
	aC = dS
aE:
	bG = *(*int32)(unsafe.Add(a, uint32(aA)))
	bH = *(*int32)(unsafe.Add(a, uint32(aB)))
	bI = base.B2i32(uint32(bG) < uint32(bH))
	bJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bI^base.B2i32(uint32(bH) < uint32(bJ)) != 0 {
		goto aF
	}
	bK = aB
aG:
	if bI^base.B2i32(uint32(bG) < uint32(bJ)) != 0 {
		goto aH
	}
	bL = bK
aI:
	u = bL
aJ:
	aD = J + -1
	dT = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = dT
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = f
	bS = int32(uint32(u-d) >> 3)
	if ax == 0 {
		goto aK
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(f) <= uint32(dU) {
		goto f
	}
aK:
	if uint32(l3) < uint32(b) {
		goto e
	}
	aE = b << 3
	L = l2 + aE
	aF = 0
	N = d
	aG = L
	z = bS
aL:
	bT = z + -3
	if uint32(z) < uint32(bT) {
		goto aM
	}
	bU = bT
aN:
	bV = d + bU<<3
	if uint32(bV) <= uint32(N) {
		aK = aF
		O = N
		aL = aG
		goto aO
	}
	aH = aF
	p = N
	A = aG
aP:
	bW = *(*int32)(unsafe.Add(a, uint32(p)))
	dV = base.B2i32(uint32(bW) < uint32(f))
	if uint32(bW) < uint32(f) {
		goto aQ
	}
	bX = A + -8
aR:
	ev = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(bX+aH<<3))) = ev
	bY = p + 8
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	dW = base.B2i32(uint32(bZ) < uint32(f))
	if uint32(bZ) < uint32(f) {
		goto aS
	}
	b0 = A + -16
aT:
	b1 = aH + dV
	ew = *(*int64)(unsafe.Add(a, uint32(bY)))
	*(*int64)(unsafe.Add(a, uint32(b0+b1<<3))) = ew
	b2 = p + 16
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	dX = base.B2i32(uint32(b3) < uint32(f))
	if uint32(b3) < uint32(f) {
		goto aU
	}
	b4 = A + -24
aV:
	b5 = b1 + dW
	ex = *(*int64)(unsafe.Add(a, uint32(b2)))
	*(*int64)(unsafe.Add(a, uint32(b4+b5<<3))) = ex
	aI = A + -32
	b6 = p + 24
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	dY = base.B2i32(uint32(b7) < uint32(f))
	if uint32(b7) < uint32(f) {
		goto aW
	}
	b8 = aI
aX:
	b9 = b5 + dX
	ey = *(*int64)(unsafe.Add(a, uint32(b6)))
	*(*int64)(unsafe.Add(a, uint32(b8+b9<<3))) = ey
	ca = b9 + dY
	aJ = p + 32
	if uint32(aJ) < uint32(bV) {
		aH = ca
		p = aJ
		A = aI
		goto aP
	}
	aK = ca
	O = aJ
	aL = aI
aO:
	cb = d + z<<3
	if uint32(cb) <= uint32(O) {
		g = aK
		aP = O
		cg = aL
		goto aY
	}
	aM = aK
	P = O
	cc = aL
aZ:
	aN = cc + -8
	cd = *(*int32)(unsafe.Add(a, uint32(P)))
	dZ = base.B2i32(uint32(cd) < uint32(f))
	if uint32(cd) < uint32(f) {
		goto a0
	}
	ce = aN
a1:
	ez = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(ce+aM<<3))) = ez
	cf = aM + dZ
	aO = P + 8
	if uint32(aO) < uint32(cb) {
		aM = cf
		P = aO
		cc = aN
		goto aZ
	}
	g = cf
	aP = aO
	cg = aN
aY:
	if z == b {
		goto a2
	}
	ch = cg + -8
	eA = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(ch+g<<3))) = eA
	aF = g
	N = aP + 8
	aG = ch
	z = b
	goto aL
aD:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	bN = *(*int32)(unsafe.Add(a, uint32(t)))
	bO = base.B2i32(uint32(bM) < uint32(bN))
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	if bO^base.B2i32(uint32(bN) < uint32(bP)) != 0 {
		goto a3
	}
	bQ = t
a4:
	if bO^base.B2i32(uint32(bM) < uint32(bP)) != 0 {
		goto a5
	}
	bR = bQ
a6:
	u = bR
	goto aJ
aF:
	bK = aC
	goto aG
aH:
	bL = aA
	goto aI
a3:
	bQ = s
	goto a4
a5:
	bR = d
	goto a6
f:
	if uint32(l3) < uint32(b) {
		goto e
	}
	aW = b << 3
	Q = l2 + aW
	R = d
	aX = Q
	aY = 0
	D = bS
a7:
	cn = D + -3
	if uint32(D) < uint32(cn) {
		goto a8
	}
	co = cn
a9:
	cp = d + co<<3
	if uint32(cp) <= uint32(R) {
		S = R
		a2 = aX
		a3 = aY
		goto ba
	}
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	q = R
	E = aX
	aZ = aY
bb:
	cq = *(*int32)(unsafe.Add(a, uint32(q)))
	d0 = base.B2i32(uint32(cq) <= uint32(j))
	if uint32(cq) <= uint32(j) {
		goto bc
	}
	cr = E + -8
bd:
	eG = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(cr+aZ<<3))) = eG
	cs = q + 8
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	d1 = base.B2i32(uint32(ct) <= uint32(j))
	if uint32(ct) <= uint32(j) {
		goto be
	}
	cu = E + -16
bf:
	cv = aZ + d0
	eH = *(*int64)(unsafe.Add(a, uint32(cs)))
	*(*int64)(unsafe.Add(a, uint32(cu+cv<<3))) = eH
	cw = q + 16
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	d2 = base.B2i32(uint32(cx) <= uint32(j))
	if uint32(cx) <= uint32(j) {
		goto bg
	}
	cy = E + -24
bh:
	cz = cv + d1
	eI = *(*int64)(unsafe.Add(a, uint32(cw)))
	*(*int64)(unsafe.Add(a, uint32(cy+cz<<3))) = eI
	a0 = E + -32
	cA = q + 24
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	d3 = base.B2i32(uint32(cB) <= uint32(j))
	if uint32(cB) <= uint32(j) {
		goto bi
	}
	cC = a0
bj:
	cD = cz + d2
	eJ = *(*int64)(unsafe.Add(a, uint32(cA)))
	*(*int64)(unsafe.Add(a, uint32(cC+cD<<3))) = eJ
	cE = cD + d3
	a1 = q + 32
	if uint32(a1) < uint32(cp) {
		q = a1
		E = a0
		aZ = cE
		goto bb
	}
	S = a1
	a2 = a0
	a3 = cE
ba:
	cF = d + D<<3
	if uint32(cF) <= uint32(S) {
		a7 = S
		cL = a2
		h = a3
		goto bk
	}
	cG = *(*int32)(unsafe.Add(a, uint32(u)))
	T = S
	cH = a2
	a4 = a3
bl:
	a5 = cH + -8
	cI = *(*int32)(unsafe.Add(a, uint32(T)))
	d4 = base.B2i32(uint32(cI) <= uint32(cG))
	if uint32(cI) <= uint32(cG) {
		goto bm
	}
	cJ = a5
bn:
	eK = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(cJ+a4<<3))) = eK
	cK = a4 + d4
	a6 = T + 8
	if uint32(a6) < uint32(cF) {
		T = a6
		cH = a5
		a4 = cK
		goto bl
	}
	a7 = a6
	cL = a5
	h = cK
bk:
	if D == b {
		goto bo
	}
	eL = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(l2+h<<3))) = eL
	R = a7 + 8
	aX = cL + -8
	aY = h + 1
	D = b
	goto a7
a2:
	B = g << 3
	if B == 0 {
		goto bp
	}
	base.MemoryCopy(m, d, l2, B)
bp:
	aQ = b - g
	if b == g {
		goto g
	}
	ci = aQ & 3
	if 4294967292 < uint32(g-b) {
		cj = 0
		goto bq
	}
	v = d + B
	C = 0
	aR = I + aE
br:
	eB = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(v))) = eB
	aS = 3
	eC = *(*int64)(unsafe.Add(a, uint32(L+(C^536870910)<<(uint(aS)%32))))
	*(*int64)(unsafe.Add(a, uint32(v+8))) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(L+(C^536870909)<<(uint(aS)%32))))
	*(*int64)(unsafe.Add(a, uint32(v+16))) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(L+(C^536870908)<<(uint(aS)%32))))
	*(*int64)(unsafe.Add(a, uint32(v+24))) = eE
	aT = C + 4
	if aQ&-4 != aT {
		v = v + 32
		C = aT
		aR = aR + -32
		goto br
	}
	if ci == 0 {
		goto g
	}
	cj = aT
bq:
	ck = cj << 3
	aU = I + (aE - ck)
	aV = d + ck + B
	cl = ci
bs:
	eF = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(aV))) = eF
	cm = cl + -1
	if cm != 0 {
		aU = aU + -8
		aV = aV + 8
		cl = cm
		goto bs
	}
g:
	if g == 0 {
		goto f
	}
	if uint32(b) < uint32(g) {
		goto ay
	}
	Fn2844(m, d+B, aQ, l2, l3, aD, x+8)
	a = m.M
	if 33 <= uint32(g) {
		b = g
		J = aD
		goto d
	}
	e = d
	i = g
	goto b
aM:
	bU = 0
	goto aN
aQ:
	bX = l2
	goto aR
aS:
	b0 = l2
	goto aT
aU:
	b4 = l2
	goto aV
aW:
	b8 = l2
	goto aX
a0:
	ce = l2
	goto a1
bo:
	U = h << 3
	if U == 0 {
		goto bt
	}
	base.MemoryCopy(m, d, l2, U)
bt:
	if b == h {
		goto a
	}
	F = b - h
	cM = F & 3
	a8 = d + U
	if 4294967292 < uint32(h-b) {
		cN = 0
		goto bu
	}
	w = a8
	G = 0
	a9 = I + aW
bv:
	eM = *(*int64)(unsafe.Add(a, uint32(a9)))
	*(*int64)(unsafe.Add(a, uint32(w))) = eM
	ba = 3
	eN = *(*int64)(unsafe.Add(a, uint32(Q+(G^536870910)<<(uint(ba)%32))))
	*(*int64)(unsafe.Add(a, uint32(w+8))) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(Q+(G^536870909)<<(uint(ba)%32))))
	*(*int64)(unsafe.Add(a, uint32(w+16))) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(Q+(G^536870908)<<(uint(ba)%32))))
	*(*int64)(unsafe.Add(a, uint32(w+24))) = eP
	bb = G + 4
	if F&-4 != bb {
		w = w + 32
		G = bb
		a9 = a9 + -32
		goto bv
	}
	if cM == 0 {
		goto bw
	}
	cN = bb
bu:
	cO = cN << 3
	bc = I - cO + aW
	bd = d + cO + U
	cP = cM
bx:
	eQ = *(*int64)(unsafe.Add(a, uint32(bc)))
	*(*int64)(unsafe.Add(a, uint32(bd))) = eQ
	cQ = cP + -1
	if cQ != 0 {
		bc = bc + -8
		bd = bd + 8
		cP = cQ
		goto bx
	}
bw:
	if uint32(b) < uint32(h) {
		goto az
	}
	if uint32(F) < 33 {
		e = a8
		i = F
		goto b
	}
	d = a8
	b = F
	J = aD
	ax = 0
	goto d
a8:
	co = 0
	goto a9
bc:
	cr = l2
	goto bd
be:
	cu = l2
	goto bf
bg:
	cy = l2
	goto bh
bi:
	cC = l2
	goto bj
bm:
	cJ = l2
	goto bn
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aw | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aw | base.I64_extend_i32_u(c+8)
	ed = m.G1
	Fn217(m, ed+1881, c+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	eb = m.G2
	dO = base.I64_extend_i32_u(eb+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dO | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dO | base.I64_extend_i32_u(c+8)
	ec = m.G1
	Fn217(m, ec+1881, c+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	d9 = m.G2
	dN = base.I64_extend_i32_u(d9+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dN | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dN | base.I64_extend_i32_u(c+8)
	ea = m.G1
	Fn217(m, ea+1824, c+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	de = 3
	df = l2 + i<<(uint(de)%32)
	Fn2842(m, e, l2, df)
	a = m.M
	dg = l << (uint(de) % 32)
	Fn2842(m, e+dg, l2+dg, df+64)
	a = m.M
	o = 8
	goto c
j:
	eZ = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = eZ
	dd = l << 3
	e0 = *(*int64)(unsafe.Add(a, uint32(e+dd)))
	*(*int64)(unsafe.Add(a, uint32(l2+dd))) = e0
	o = 1
	goto c
k:
	cS = 24
	goto l
m:
	cV = W
	goto n
o:
	cW = 16
	goto p
q:
	cX = Z
	goto r
s:
	cY = Z
	goto t
u:
	ac = bh
	goto v
w:
	cZ = W
	goto x
y:
	ad = bg
	goto z
A:
	c0 = ac
	goto B
C:
	c1 = ad
	goto D
E:
	c3 = 24
	goto F
G:
	c6 = af
	goto H
I:
	c7 = 16
	goto J
K:
	c8 = ai
	goto L
M:
	al = bn
	goto N
O:
	c9 = af
	goto P
Q:
	am = bm
	goto R
S:
	da = al
	goto T
U:
	db = am
	goto V
W:
	dc = ai
	goto X
by:
	dm = l2 + dl
	goto ad
ac:
	dl = an + -8
	ep = *(*int32)(unsafe.Add(a, uint32(bs+-16)))
	if uint32(dk) < uint32(ep) {
		an = dl
		goto ab
	}
	goto by
bz:
	dt = ds + bt
	goto aj
ai:
	ds = bx + -8
	er = *(*int32)(unsafe.Add(a, uint32(bz+-16)))
	if uint32(dr) < uint32(er) {
		bx = ds
		by = by + 8
		goto ah
	}
	goto bz
al:
	dy = ar
	goto am
an:
	dz = ap
	goto ao
ap:
	dC = dA
	goto aq
ar:
	dE = -8
	goto as
au:
	dI = r
	goto av
}
func Fn3907(m *base.Module) {
	base.Wasm_trap_unreachable()
	for {
	}
}
