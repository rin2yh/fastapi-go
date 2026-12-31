//go:build !arm64 && !amd64

package p43

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p42"
	"unsafe"
)

func Fn167(m *base.Module, l0 int32) {
	a := m.M
	var o, d, f, p, q, r, s, t, g, i, u, j, b, v, w, h int32
	var k, l, x, e, y, n, z, A, B, C, D, c, E int32
	var F, G, H, I int64
	o = m.G0
	d = o - 48
	m.G0 = d
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto a
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[0])))
	if r == 2 {
		goto b
	}
	Fn187(m, d+47)
	a = m.M
b:
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[1])))
	if q == t {
		goto c
	}
	g = d + 8
	i = 0
	u = m.G0
	j = 48
	b = u - j
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(i)
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(v)
	Fn3039(m, b+36, b+47)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = I
	m.G0 = b + j
	w = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if w != 1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+32))
	k = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if k != 0 {
		goto e
	}
	m.Env.PyErr_SetRaisedException(m, h)
	a = m.M
f:
	m.Env.PyErr_WriteUnraisable(m, int32(0))
	a = m.M
a:
	C = m.G1
	D = m.G0
	c = D - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 49
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C + 205812
	E = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2771(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	A = *(*int32)(unsafe.Add(a, uint32(h+4)))
	B = *(*int32)(unsafe.Add(a, uint32(h+12)))
	Fn190(m, k, A, B)
	a = m.M
	goto f
d:
	l = m.G1
	x = m.G0
	e = x - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(e))) = l + 205095
	y = m.G2
	n = 8
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(y+n)<<32 | base.I64_extend_i32_u(e)
	z = m.G1
	Fn217(m, z+3861, e+n, l+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn193(m *base.Module, l0 int32) {
	a := m.M
	var D, b, k, l, E, F, G, H, I, n, s, J, t, c, K, j int32
	var q, L, f, e, o, u, N, O, P, v, w, x, y, z, Q, R int32
	var S, g, h, i, A, p, B, T, C, d, U, r int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	D = m.G0
	b = D - 64
	m.G0 = b
	k = m.Env.PyObject_Str(m, l0)
	a = m.M
	if k != 0 {
		goto c
	}
	l = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if l == 0 {
		goto d
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(l)+4))
	G = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[0])))
	if G == 2 {
		goto e
	}
	Fn187(m, b+63)
	a = m.M
e:
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[1])))
	if F == I {
		goto f
	}
	n = b + 24
	s = 0
	J = m.G0
	t = 48
	c = J - t
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(s)
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(K)
	Fn3039(m, c+36, c+47)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = Y
	m.G0 = c + t
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+48))
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	L = *(*int32)(unsafe.Add(a, uint32(b)+40))
	f = 32
	e = m.Env.Malloc(m, f)
	a = m.M
	if e == 0 {
		goto h
	}
	o = m.G1
	Z = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(e))) = ac
	if L != 0 {
		goto i
	}
	g = e
	h = 32
	i = f
a:
	A = m.G1
	Fn3035(m, A+205431, 157)
	a = m.M
	Fn3035(m, A+205509, 53)
	a = m.M
	p = b + 24
	B = 0
	T = m.G0
	C = 48
	d = T - C
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(B)
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(U)
	Fn3039(m, d+36, d+47)
	a = m.M
	ad = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = ag
	m.G0 = d + C
	Fn3036(m, b+24)
	a = m.M
	m.Env.PyErr_PrintEx(m, int32(0))
	a = m.M
	r = Fn3037(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	Fn3903(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn194(m, 1, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn193(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = b + 24
	Fn423(m, x, k)
	a = m.M
	Fn2763(m, b+12, x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
b:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = *(*int32)(unsafe.Add(a, uint32(b)+16))
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = R
	h = Q
	i = S
	goto a
d:
	Fn189(m, b+24)
	a = m.M
	goto g
i:
	if q == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if u == 0 {
		goto k
	}
	m.T0[u].(func(*base.Module, int32))(m, q)
	a = m.M
k:
	N = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if N != 0 {
		goto l
	}
	g = e
	h = 32
	i = f
	goto a
j:
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[6])))
	if 0 < P {
		goto m
	}
	Fn224(m, j)
	a = m.M
	g = e
	h = 32
	i = f
	goto a
l:
	m.Env.Free(m, q)
	a = m.M
	g = e
	h = 32
	i = f
	goto a
m:
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if !(v <= 1073741823) {
		g = e
		h = 32
		i = f
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		g = e
		h = 32
		i = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = e
	h = 32
	i = f
	goto a
}
func Fn253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aB, bU, bV, ad, aC, aD, t, H, u, v, ae, bW, aE, aF, aG, w int32
	var bX, aH, aI, aJ, bY, bZ, aK, f, b0, b1, I, J, K, l, aL, af int32
	var aM, aN, x, L, y, z, ag, b2, aO, aP, aQ, A, b3, aR, aS, b4 int32
	var b5, aT, g, b6, b7, aU, N, O, P, n, aV, b8, e, d, o, b9 int32
	var aW, aX, ah, Q, ai, aY, aZ, aj, a0, a1, a2, a3, a4, a5, a6, B int32
	var C, p, q, a7, ak, al, ca, a8, a9, ba, bb, D, cb, bc, bd, am int32
	var R, an, S, ao, be, bf, E, F, r, s, bg, ap, aq, cc, bh, bi int32
	var bj, bk, G, cd, bl, bm, ar, T, as, U, at, bn, bo, au, V, av int32
	var bp, bq, aw, br, ax, bs, bt, bu, bv, W, ce, X, cf, b, cg, ch int32
	var ci, cj, ck, cl, cm, cn, Y, co, c, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, bw, h, cy, cz, cA, cB, bx, i, cC, cD, cE, cF, by, j int32
	var cG, cH, cI, cJ, bz, k, cK, cL int32
	var bA, bB, bC, Z, cM, cN, cO, cP, ay, bD, bE, cQ, bF, bG, bH, aa int64
	var cR, cS, cT, cU, az, bI, bJ, cV, bK, aA, bL, ab, bM, bN, ac, bO int64
	var bP, bQ, bR, bS, bT int64
	_, _, _, _, _ = bX, b3, b8, cb, cd
	switch l4 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	ad = 1
	aC = 0
	aD = ad
	t = ad
	H = aC
	u = ad
	v = aC
i:
	ae = v + H
	if uint32(l4) <= uint32(ae) {
		goto j
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l3+aD))))
	aE = bW & 255
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l3+ae))))
	if uint32(aE) < uint32(aF) {
		goto k
	}
	if aE == aF {
		goto l
	}
	aG = 1
	I = t + aG
	J = 0
	K = aG
	l = t
a:
	aL = I + J
	if uint32(aL) < uint32(l4) {
		aD = aL
		t = I
		H = J
		u = K
		v = l
		goto i
	}
	af = 1
	aM = 0
	aN = af
	x = af
	L = aM
	y = af
	z = aM
m:
	ag = z + L
	if uint32(l4) <= uint32(ag) {
		goto n
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+aN))))
	aO = b2 & 255
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l3+ag))))
	if uint32(aP) < uint32(aO) {
		goto o
	}
	if aO == aP {
		goto p
	}
	aQ = 1
	N = x + aQ
	O = 0
	P = aQ
	n = x
b:
	aV = N + O
	if uint32(aV) < uint32(l4) {
		aN = aV
		x = N
		L = O
		y = P
		z = n
		goto m
	}
	b8 = base.B2i32(uint32(n) < uint32(l))
	if uint32(n) < uint32(l) {
		goto q
	}
	e = n
r:
	if uint32(l4) < uint32(e) {
		goto s
	}
	if uint32(n) < uint32(l) {
		goto t
	}
	d = P
u:
	o = d + e
	if uint32(o) < uint32(d) {
		goto c
	}
	if uint32(l4) < uint32(o) {
		goto c
	}
	b9 = m.Env.Memcmp(m, l3, l3+d, e)
	a = m.M
	if b9 == 0 {
		goto v
	}
	aW = 3
	aX = l4 & aW
	if uint32(aW) <= uint32(l4+-1) {
		goto w
	}
	aY = 0
	bD = 0
x:
	aZ = aX
	aj = l3 + aY
	bE = bD
y:
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bF = int64(1)<<(uint(cQ)%64) | bE
	a0 = aZ + -1
	if a0 != 0 {
		aZ = a0
		aj = aj + 1
		bE = bF
		goto y
	}
	bG = bF
z:
	a1 = l4 - e
	if uint32(a1) < uint32(e) {
		goto A
	}
	a2 = a1
B:
	a3 = -1
	bs = a3
	bt = a2 + 1
	bu = a3
	bv = e
	bL = bG
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bs
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bu
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bt
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bv
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bV)
	return
g:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l1
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(aB)
	bU = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(bU)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	return
j:
	bY = m.G1
	bZ = m.G0
	aK = 32
	f = bZ - aK
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ae
	b0 = m.G2
	bA = base.I64_extend_i32_u(b0+aK) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bA | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bA | base.I64_extend_i32_u(f+12)
	b1 = m.G1
	Fn217(m, b1+1375, f+16, bY+521860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aJ = t + H + 1
	I = aJ
	J = 0
	K = aJ - v
	l = v
	goto a
l:
	w = H + 1
	bX = base.B2i32(w == u)
	if w == u {
		goto D
	}
	aH = w
E:
	if w == u {
		goto F
	}
	aI = 0
G:
	I = aI + t
	J = aH
	K = u
	l = v
	goto a
D:
	aH = 0
	goto E
F:
	aI = w
	goto G
o:
	aU = x + L + 1
	N = aU
	O = 0
	P = aU - z
	n = z
	goto b
n:
	b4 = m.G1
	b5 = m.G0
	aT = 32
	g = b5 - aT
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ag
	b6 = m.G2
	bB = base.I64_extend_i32_u(b6+aT) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bB | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bB | base.I64_extend_i32_u(g+12)
	b7 = m.G1
	Fn217(m, b7+1375, g+16, b4+521860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	A = L + 1
	b3 = base.B2i32(A == y)
	if A == y {
		goto H
	}
	aR = A
I:
	if A == y {
		goto J
	}
	aS = 0
K:
	N = aS + x
	O = aR
	P = y
	n = z
	goto b
H:
	aR = 0
	goto I
J:
	aS = A
	goto K
L:
	cI = m.G1
	cJ = m.G0
	bz = 32
	k = cJ - bz
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ak
	cK = m.G2
	bT = base.I64_extend_i32_u(cK+bz) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bT | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bT | base.I64_extend_i32_u(k+12)
	cL = m.G1
	Fn217(m, cL+1375, k+16, cI+521876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cE = m.G1
	cF = m.G0
	by = 32
	j = cF - by
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = al
	cG = m.G2
	bS = base.I64_extend_i32_u(cG+by) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bS | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bS | base.I64_extend_i32_u(j+12)
	cH = m.G1
	Fn217(m, cH+1375, j+16, cE+521892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cA = m.G1
	cB = m.G0
	bx = 32
	i = cB - bx
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aq
	cC = m.G2
	bR = base.I64_extend_i32_u(cC+bx) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bR | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bR | base.I64_extend_i32_u(i+12)
	cD = m.G1
	Fn217(m, cD+1375, i+16, cA+521892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cw = m.G1
	cx = m.G0
	bw = 32
	h = cx - bw
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ap
	cy = m.G2
	bQ = base.I64_extend_i32_u(cy+bw) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bQ | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bQ | base.I64_extend_i32_u(h+12)
	cz = m.G1
	Fn217(m, cz+1375, h+16, cw+521876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cn = m.G1
	Y = cn + 521908
	co = m.G0
	c = co - 32
	m.G0 = c
	if uint32(l4) < uint32(d) {
		goto P
	}
	if uint32(l4) < uint32(o) {
		goto Q
	}
	cp = m.G2
	ac = base.I64_extend_i32_u(cp+32) << 32
	if uint32(d) <= uint32(o) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ac | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ac | base.I64_extend_i32_u(c+8)
	cq = m.G1
	Fn217(m, cq+1206, c+16, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	W = 0
	ce = m.G1
	X = ce + 521924
	cf = m.G0
	b = cf - 32
	m.G0 = b
	if uint32(l4) < uint32(W) {
		goto S
	}
	if uint32(l4) < uint32(e) {
		goto T
	}
	cg = m.G2
	ab = base.I64_extend_i32_u(cg+32) << 32
	if uint32(W) <= uint32(e) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab | base.I64_extend_i32_u(b+8)
	ch = m.G1
	Fn217(m, ch+1206, b+16, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	e = l
	goto r
t:
	d = K
	goto u
v:
	a4 = l4 + -1
	a5 = 1
	a6 = 0
	B = a6
	C = a5
	p = a5
	q = a6
V:
	a7 = p + B
	if uint32(l4) <= uint32(a7) {
		ao = q
		goto W
	}
	ak = l4 - B + (p ^ -1)
	if uint32(l4) <= uint32(ak) {
		goto L
	}
	al = a4 - (B + q)
	if uint32(l4) <= uint32(al) {
		goto M
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l3+ak))))
	a8 = ca & 255
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+al))))
	if uint32(a8) < uint32(a9) {
		goto X
	}
	if a8 == a9 {
		goto Y
	}
	ba = 1
	am = 0
	R = ba
	an = p + ba
	S = p
d:
	if R != d {
		B = am
		C = R
		p = an
		q = S
		goto V
	}
	ao = S
W:
	be = 1
	bf = 0
	E = bf
	F = be
	r = be
	s = bf
Z:
	bg = r + E
	if uint32(l4) <= uint32(bg) {
		at = s
		goto aa
	}
	ap = l4 - E + (r ^ -1)
	if uint32(l4) <= uint32(ap) {
		goto O
	}
	aq = a4 - (E + s)
	if uint32(l4) <= uint32(aq) {
		goto N
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l3+ap))))
	bh = cc & 255
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l3+aq))))
	if uint32(bi) < uint32(bh) {
		goto ab
	}
	if bh == bi {
		goto ac
	}
	bj = 1
	ar = 0
	T = bj
	as = r + bj
	U = r
e:
	if T != d {
		E = ar
		F = T
		r = as
		s = U
		goto Z
	}
	at = U
aa:
	if uint32(at) < uint32(ao) {
		goto ad
	}
	bn = at
ae:
	if d != 0 {
		goto af
	}
	ax = 0
	aA = 0
f:
	bs = l4
	bt = ax
	bu = 0
	bv = l4 - bn
	bL = aA
	goto C
w:
	ah = 0
	bC = 0
ag:
	Z = 1
	Q = l3 + ah
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(Q+3))))
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(Q+2))))
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(Q+1))))
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(Q))))
	ay = Z<<(uint(cM)%64) | (Z<<(uint(cN)%64) | (Z<<(uint(cO)%64) | (Z<<(uint(cP)%64) | bC)))
	ai = ah + 4
	if l4&-4 != ai {
		ah = ai
		bC = ay
		goto ag
	}
	if aX == 0 {
		bG = ay
		goto z
	}
	aY = ai
	bD = ay
	goto x
A:
	a2 = e
	goto B
Y:
	D = B + 1
	cb = base.B2i32(D == C)
	if D == C {
		goto ah
	}
	bc = D
ai:
	if D == C {
		goto aj
	}
	bd = 0
ak:
	am = bc
	R = C
	an = bd + p
	S = q
	goto d
X:
	bb = a7 + 1
	am = 0
	R = bb - q
	an = bb
	S = q
	goto d
ah:
	bc = 0
	goto ai
aj:
	bd = D
	goto ak
ac:
	G = E + 1
	cd = base.B2i32(G == F)
	if G == F {
		goto al
	}
	bl = G
am:
	if G == F {
		goto an
	}
	bm = 0
ao:
	ar = bl
	T = F
	as = bm + r
	U = s
	goto e
ab:
	bk = bg + 1
	ar = 0
	T = bk - s
	as = bk
	U = s
	goto e
al:
	bl = 0
	goto am
an:
	bm = G
	goto ao
ad:
	bn = ao
	goto ae
af:
	bo = d & 3
	if 4 <= uint32(d) {
		goto ap
	}
	bp = 0
	bI = 0
aq:
	bq = bo
	aw = l3 + bp
	bJ = bI
ar:
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(aw))))
	bK = int64(1)<<(uint(cV)%64) | bJ
	br = bq + -1
	if br != 0 {
		bq = br
		aw = aw + 1
		bJ = bK
		goto ar
	}
	ax = d
	aA = bK
	goto f
ap:
	au = 0
	bH = 0
as:
	aa = 1
	V = l3 + au
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(V+3))))
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(V+2))))
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(V+1))))
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(V))))
	az = aa<<(uint(cR)%64) | (aa<<(uint(cS)%64) | (aa<<(uint(cT)%64) | (aa<<(uint(cU)%64) | bH)))
	av = au + 4
	if d&-4 != av {
		au = av
		bH = az
		goto as
	}
	if bo == 0 {
		ax = d
		aA = az
		goto f
	}
	bp = av
	bI = az
	goto aq
U:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab | base.I64_extend_i32_u(b+8)
	cm = m.G1
	Fn217(m, cm+1881, b+16, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	ck = m.G2
	bN = base.I64_extend_i32_u(ck+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bN | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bN | base.I64_extend_i32_u(b+8)
	cl = m.G1
	Fn217(m, cl+1881, b+16, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	ci = m.G2
	bM = base.I64_extend_i32_u(ci+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bM | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bM | base.I64_extend_i32_u(b+8)
	cj = m.G1
	Fn217(m, cj+1824, b+16, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ac | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ac | base.I64_extend_i32_u(c+8)
	cv = m.G1
	Fn217(m, cv+1881, c+16, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	ct = m.G2
	bP = base.I64_extend_i32_u(ct+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bP | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bP | base.I64_extend_i32_u(c+8)
	cu = m.G1
	Fn217(m, cu+1881, c+16, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	cr = m.G2
	bO = base.I64_extend_i32_u(cr+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bO | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bO | base.I64_extend_i32_u(c+8)
	cs = m.G1
	Fn217(m, cs+1824, c+16, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn254(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aV, aW, c, s, t, d, aX, x, u, aY, aa, L, aZ, ab, a0, l int32
	var ac, ad, N, e, a1, a2, ae, a3, a4, O, y, a5, h, z, n, A int32
	var a6, af, ag, B, C, a7, ah, ai, b, aj, D, E, v, F, ak, al int32
	var am, G, an, ao, H, i, ap, I, aq, ar, o, j, as, a8, a9, at int32
	var ba, bb, bc, bd, au, f, be, bf, av, P, Q, aw, ax, ay, w, az int32
	var aA, bg, aB, k, aC, p, bh, bi, q, aD, bj, bk, bl, bm, aE, g int32
	var bn, bo, R, S, aF, T, aG, aH, aI, J, aJ, aK, bp, aL, bq, aM int32
	var aN, U, r, K, br, aO, V, aP, aQ, aR, W, X, bs, bt, Y, aS int32
	var bu, Z int32
	var bv, bw, aT, bx, by, aU int64
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch aV {
	default:
	case 1:
		goto s
	case 2:
		goto t
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	if aW != 0 {
		T = 0
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d == 0 {
		goto c
	}
	if uint32(d) < uint32(c) {
		goto u
	}
	if d == c {
		goto c
	}
	W = d
	X = t
j:
	bs = X ^ 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(bs)
	bt = m.G1
	Fn2784(m, s, c, W, c, bt+594604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
l:
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(bu)
	Z = aS
	goto k
d:
	aS = Y
	goto l
m:
	W = e
	X = 1
	goto j
e:
	aP = y + V
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aP
	aQ = 1
	aR = aP + aQ
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(l0))) = aQ
	return
v:
	V = K + r
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
g:
	if n == r {
		goto f
	}
	K = 0
w:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(h+r+K))))
	if br == z {
		goto v
	}
	aO = K + 1
	if n-r != aO {
		K = aO
		goto w
	}
	goto f
n:
	aI = z * 16843009
	J = aG
x:
	aJ = 16843008
	aK = h + J
	bp = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = bp ^ aI
	bq = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	aM = bq ^ aI
	aN = -2139062144
	if (aJ-aL|aL)&(aJ-aM|aM)&aN != aN {
		r = J
		goto g
	}
	U = J + 8
	if uint32(U) <= uint32(aH) {
		J = U
		goto x
	}
	r = U
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = v
	T = 0
	goto b
y:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ay = ax + D
	if uint32(v) <= uint32(ay) {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(b) < uint32(w) {
		goto z
	}
	az = b
A:
	aA = w + -1
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aB = ay
	k = ax
B:
	by = int64(*(*uint8)(unsafe.Add(a, uint32(F+aB))))
	if int64(uint64(bx)>>(uint(by)%64))&1 == 0 {
		goto C
	}
	aC = F + k
	p = w
D:
	if az == p {
		goto E
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(E+p))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aC+p))))
	if bh != bi {
		goto F
	}
	p = p + 1
	goto D
G:
	aG = 0
	aH = n + -8
	goto n
t:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	aj = -1
	D = b + aj
	E = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ak == aj {
		goto y
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	am = al + D
	if uint32(v) <= uint32(am) {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ao = am
	H = ak
	i = al
H:
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(F+ao))))
	if base.I32_wrap_i64(int64(uint64(bv)>>(uint(bw)%64)))&1 != 0 {
		goto I
	}
	ap = i + b
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = ap
	av = ap
J:
	P = 0
	Q = av
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = P
	aw = Q + D
	if uint32(aw) < uint32(v) {
		ao = aw
		H = P
		i = Q
		goto H
	}
	goto a
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(O) <= uint32(y) {
		T = 0
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	h = a5 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	n = O - y
	if 7 < uint32(n) {
		goto L
	}
	A = 0
M:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(h+A))))
	if a6 == z {
		V = A
		goto e
	}
	af = A + 1
	if n != af {
		A = af
		goto M
	}
	goto f
c:
	if d == c {
		goto N
	}
	x = s + d
	u = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if -1 < u {
		goto O
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	aa = aY & 63
	L = u & 31
	if 4294967264 <= uint32(u) {
		goto P
	}
	l = L<<6 | aa
h:
	ac = 1
	if t&ac != 0 {
		Y = d
		goto d
	}
	if uint32(l) < 128 {
		N = ac
		goto o
	}
	if uint32(l) < 2048 {
		N = 2
		goto o
	}
	if uint32(l) < 65536 {
		goto Q
	}
	ad = 4
R:
	N = ad
o:
	e = N + d
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e
	if e == 0 {
		goto i
	}
	if uint32(e) < uint32(c) {
		goto S
	}
	if e == c {
		goto i
	}
	goto m
u:
	aX = int32(*(*int8)(unsafe.Add(a, uint32(s+d))))
	if aX < -64 {
		W = d
		X = t
		goto j
	}
	goto c
N:
	ae = 1
	a3 = t ^ ae
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(a3)
	if t&ae != 0 {
		Z = c
		goto k
	}
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
O:
	l = u & 255
	goto h
P:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	ab = aa<<6 | aZ&63
	if !(4294967280 <= uint32(u)) {
		l = ab | L<<12
		goto h
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3)))
	l = ab<<6 | a0&63 | L<<18&1835008
	goto h
Q:
	ad = 3
	goto R
i:
	if e == c {
		aS = c
		goto l
	}
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(s+e))))
	if -1 < a2 {
		Y = e
		goto d
	}
	Y = e
	goto d
S:
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(s+e))))
	if a1 < -64 {
		goto m
	}
	goto i
L:
	ag = (h + 3) & -4
	if ag == h {
		goto G
	}
	B = ag - h
	C = 0
T:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(h+C))))
	if a7 == z {
		V = C
		goto e
	}
	ah = C + 1
	if B != ah {
		C = ah
		goto T
	}
	ai = n + -8
	if uint32(ai) < uint32(B) {
		r = B
		goto g
	}
	aG = B
	aH = ai
	goto n
I:
	if uint32(H) < uint32(G) {
		goto U
	}
	I = H
V:
	if uint32(b) < uint32(I) {
		goto W
	}
	aq = b
X:
	ar = F + i
	o = I
Y:
	if aq != o {
		goto Z
	}
	j = G + -1
aa:
	if uint32(H) < uint32(j+1) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	as = i + b
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
U:
	I = G
	goto V
W:
	aq = I
	goto X
ac:
	bc = m.G1
	bd = m.G0
	au = 32
	f = bd - au
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	be = m.G2
	aT = base.I64_extend_i32_u(be+au) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aT | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aT | base.I64_extend_i32_u(f+12)
	bf = m.G1
	Fn217(m, bf+1375, f+16, bc+534268)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	av = i + (1 - G) + o
	goto J
Z:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(E+o))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ar+o))))
	if ba == bb {
		o = o + 1
		goto Y
	}
	goto ad
ae:
	at = i + an
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = at
	P = b - an
	Q = at
	goto K
ab:
	if uint32(b) <= uint32(j) {
		goto ac
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(E+j))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ar+j))))
	if a8 == a9 {
		j = j + -1
		goto aa
	}
	goto ae
z:
	az = w
	goto A
p:
	aF = S + D
	if uint32(aF) < uint32(v) {
		aB = aF
		k = S
		goto B
	}
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = R
	S = R
	goto p
C:
	R = k + b
	goto q
af:
	bl = m.G1
	bm = m.G0
	aE = 32
	g = bm - aE
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	bn = m.G2
	aU = base.I64_extend_i32_u(bn+aE) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aU | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aU | base.I64_extend_i32_u(g+12)
	bo = m.G1
	Fn217(m, bo+1375, g+16, bl+534268)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	S = k + (1 - w) + p
	goto p
E:
	q = aA
ag:
	if q != -1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	aD = k + b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
r:
	R = k + bg
	goto q
ah:
	if uint32(b) <= uint32(aA) {
		goto af
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(E+q))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aC+q))))
	if bj == bk {
		q = q + -1
		goto ag
	}
	goto r
	goto r
}
func Fn315(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, d, t, e, u, g, v, w, h, x, y, z, A, f, B int32
	var i, C, D, E, j, k, F, G, H, l, n, I, J, K, o, p int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, q, r, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, c int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var aY, aZ int64
	s = m.G0
	b = s - 112
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if e&16777216 == 0 {
		goto k
	}
	c = 2
a:
	m.G0 = b + 112
	return c
k:
	if e&268435456 != 0 {
		c = 9
		goto a
	}
	if e&134217728 != 0 {
		c = 10
		goto a
	}
	if e&33554432 != 0 {
		c = 12
		goto a
	}
	if e&67108864 != 0 {
		c = 13
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = m.Env.PyObject_IsInstance(m, d, u)
	a = m.M
	if -1 < g {
		goto l
	}
	Fn286(m, b+72)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if aI != 1 {
		goto m
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM
n:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(v)
	Fn331(m, b)
	a = m.M
o:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = m.Env.PyObject_IsInstance(m, d, w)
	a = m.M
	if -1 < h {
		goto p
	}
	Fn286(m, b+72)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if aR != 1 {
		goto q
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
r:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(x)
	Fn331(m, b)
	a = m.M
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+87)))
	if z&32 == 0 {
		goto t
	}
	c = 17
	goto a
u:
	c = 19
	goto a
m:
	Fn189(m, b+40)
	a = m.M
	goto n
l:
	if g == 1 {
		goto u
	}
	goto o
q:
	Fn189(m, b+40)
	a = m.M
	goto r
p:
	if h != 1 {
		goto s
	}
	c = 20
	goto a
t:
	A = Fn332(m, l1)
	a = m.M
	if A != 0 {
		c = 18
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = m.G18
	if f == B {
		c = 3
		goto a
	}
	i = 5
	C = m.G20
	if f == C {
		c = i
		goto a
	}
	D = m.G20
	E = m.Env.PyType_IsSubtype(m, f, D)
	a = m.M
	if E != 0 {
		c = i
		goto a
	}
	j = 11
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = m.G21
	if k == F {
		c = j
		goto a
	}
	G = m.G21
	H = m.Env.PyType_IsSubtype(m, k, G)
	a = m.M
	if H != 0 {
		c = j
		goto a
	}
	l = 14
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = m.G22
	if n == I {
		c = l
		goto a
	}
	J = m.G22
	K = m.Env.PyType_IsSubtype(m, n, J)
	a = m.M
	if K != 0 {
		c = l
		goto a
	}
	o = 15
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = m.G23
	if p == L {
		c = o
		goto a
	}
	N = m.G23
	O = m.Env.PyType_IsSubtype(m, p, N)
	a = m.M
	if O != 0 {
		c = o
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn333(m, b+72, d, P)
	a = m.M
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if Q != 0 {
		goto v
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if R != 0 {
		c = 16
		goto a
	}
w:
	S = Fn334(m, d)
	a = m.M
	if S == 0 {
		goto x
	}
	c = 21
	goto a
v:
	Fn331(m, b+72)
	a = m.M
	goto w
x:
	T = Fn335(m, d)
	a = m.M
	if T != 0 {
		c = 22
		goto a
	}
	U = Fn336(m, d)
	a = m.M
	if U != 0 {
		c = 23
		goto a
	}
	V = Fn337(m, d)
	a = m.M
	if V != 0 {
		c = 24
		goto a
	}
	W = Fn338(m, d)
	a = m.M
	if W != 0 {
		c = 25
		goto a
	}
	X = Fn339(m, d)
	a = m.M
	if X != 0 {
		c = 26
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn333(m, b+72, d, Y)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if Z != 0 {
		goto y
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if aa != 0 {
		c = 6
		goto a
	}
z:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn333(m, b+72, d, ab)
	a = m.M
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if ac != 0 {
		goto A
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if ad == 0 {
		goto b
	}
	c = 7
	goto a
y:
	Fn331(m, b+72)
	a = m.M
	goto z
b:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn333(m, b+72, d, ae)
	a = m.M
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if af != 0 {
		goto B
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if ag == 0 {
		goto c
	}
	c = 33
	goto a
A:
	Fn331(m, b+72)
	a = m.M
	goto b
c:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn333(m, b+72, d, ah)
	a = m.M
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if ai != 0 {
		goto C
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if aj == 0 {
		goto d
	}
	c = 29
	goto a
B:
	Fn331(m, b+72)
	a = m.M
	goto c
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn333(m, b+72, d, ak)
	a = m.M
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if al != 0 {
		goto D
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if am == 0 {
		goto e
	}
	c = 30
	goto a
C:
	Fn331(m, b+72)
	a = m.M
	goto d
e:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn333(m, b+72, d, an)
	a = m.M
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if ao != 0 {
		goto E
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if ap == 0 {
		goto f
	}
	c = 31
	goto a
D:
	Fn331(m, b+72)
	a = m.M
	goto e
f:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn333(m, b+72, d, aq)
	a = m.M
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if ar != 0 {
		goto F
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if as == 0 {
		goto g
	}
	c = 32
	goto a
E:
	Fn331(m, b+72)
	a = m.M
	goto f
g:
	q = 34
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = m.G24
	if r == at {
		c = q
		goto a
	}
	au = m.G24
	av = m.Env.PyType_IsSubtype(m, r, au)
	a = m.M
	if av != 0 {
		c = q
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn333(m, b+72, d, aw)
	a = m.M
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if ax != 0 {
		goto G
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if ay == 0 {
		goto h
	}
	c = 35
	goto a
F:
	Fn331(m, b+72)
	a = m.M
	goto g
h:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn333(m, b+72, d, az)
	a = m.M
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if aA != 0 {
		goto H
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if aB == 0 {
		goto i
	}
	c = 36
	goto a
G:
	Fn331(m, b+72)
	a = m.M
	goto h
i:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn333(m, b+72, d, aC)
	a = m.M
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if aD != 0 {
		goto I
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if aE == 0 {
		goto j
	}
	c = 37
	goto a
H:
	Fn331(m, b+72)
	a = m.M
	goto i
j:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn333(m, b+72, d, aF)
	a = m.M
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if aG != 0 {
		goto J
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if aH != 0 {
		goto K
	}
	c = 39
	goto a
I:
	Fn331(m, b+72)
	a = m.M
	goto j
J:
	Fn331(m, b+72)
	a = m.M
	c = 39
	goto a
K:
	c = 38
	goto a
}
func Fn317(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var as, b, B, k, at, x, h, au, y, z, av, aw, ax, C, ay, D int32
	var E, F, az, aA, aB, l, aC, G, aD, aE, f, H, d, e, aF, I int32
	var n, o, aG, J, K, L, aH, N, aI, O, aJ, P, aK, Q, aL, R int32
	var aM, S, T, p, U, V, W, X, Y, A, i, q, aN, Z, aO, aP int32
	var g, aa, ab, ac, j, ad, aQ, ae, af, r, ag, aR, aS, ah, s, ai int32
	var aT, t, aU, aV, aW, aX, aY, u, aj, aZ, ak, c, a0, v, al, am int32
	var an, w, ao, a1, a2, ap int32
	var aq, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, ar int64
	as = m.G0
	b = as - 96
	m.G0 = b
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if B == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = k * 12
	h = m.Env.Malloc(m, x)
	a = m.M
	if h == 0 {
		goto k
	}
	au = m.G2
	aq = base.I64_extend_i32_u(au+33) << 32
	y = at
	z = 0
l:
	Fn415(m, b+48, y)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq | base.I64_extend_i32_u(b+48)
	av = m.G1
	Fn214(m, b+24, av+32677, b+40)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aw == 0 {
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+52))
	m.Env.Free(m, ax)
	a = m.M
m:
	C = h + z
	ay = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ay
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(C))) = a3
	D = z + 12
	if x != D {
		y = y + 36
		z = D
		goto l
	}
	E = b + 48
	F = m.G1
	Fn416(m, E, h, k, F+52997, 3)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq | base.I64_extend_i32_u(b+24)
	Fn214(m, b+12, F+3529, E)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aA == 0 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.Env.Free(m, aB)
	a = m.M
n:
	if B == 1 {
		goto o
	}
	l = m.Env.Malloc(m, int32(12))
	a = m.M
	if l == 0 {
		goto p
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aC
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l))) = a5
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(G)
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aD + 493232
c:
	w = h
	ao = k
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if a1 == 0 {
		goto r
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	m.Env.Free(m, a2)
	a = m.M
r:
	ap = ao + -1
	if ap != 0 {
		w = w + 12
		ao = ap
		goto q
	}
	m.Env.Free(m, h)
	a = m.M
d:
	m.G0 = b + 96
	return
f:
	aT = m.Env.PyErr_WarnEx(m, f, s, int32(0))
	a = m.M
	if -1 < aT {
		ar = 0
		goto s
	}
	t = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if t == 0 {
		goto t
	}
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[0])))
	if aW == 2 {
		goto u
	}
	Fn187(m, b+95)
	a = m.M
u:
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[1])))
	if aV == aY {
		goto v
	}
	u = b + 56
	aj = 0
	aZ = m.G0
	ak = 48
	c = aZ - ak
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(aj)
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(a0)
	Fn3039(m, c+36, c+47)
	a = m.M
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(u))) = ba
	m.G0 = c + ak
w:
	v = b + 56
	bb = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	ar = 1
s:
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(al)
	if ai == al {
		goto x
	}
	m.Env.Free(m, s)
	a = m.M
x:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto c
b:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ac == -1 {
		s = ab
		ai = aa
		goto f
	}
	j = m.Env.Malloc(m, int32(16))
	a = m.M
	if j == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ad)
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aQ + 526484
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	r = h
	ag = k
z:
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if aR == 0 {
		goto A
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r+4)))
	m.Env.Free(m, aS)
	a = m.M
A:
	ah = ag + -1
	if ah != 0 {
		r = r + 12
		ag = ah
		goto z
	}
	m.Env.Free(m, h)
	a = m.M
	goto d
B:
	g = q + i
	goto b
a:
	Fn417(m, b, b+48)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	s = aP
	ai = aO
	goto f
e:
	if d == i {
		goto a
	}
	q = 0
C:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e+i+q))))
	if aN == 0 {
		goto B
	}
	Z = q + 1
	if d-i != Z {
		q = Z
		goto C
	}
	goto a
h:
	p = S
D:
	U = 16843008
	V = e + p
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(V+4)))
	Y = -2139062144
	if (U-W|W)&(U-X|X)&Y != Y {
		i = p
		goto e
	}
	A = p + 8
	if uint32(A) <= uint32(T) {
		p = A
		goto D
	}
	i = A
	goto e
E:
	S = 0
	T = d + -8
	goto h
p:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
k:
	Fn194(m, 4, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
o:
	aE = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(aE)))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
F:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a6
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 7 < uint32(d) {
		goto G
	}
	if d == 0 {
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aF == 0 {
		g = 0
		goto b
	}
	L = 1
	if d == L {
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if aH == 0 {
		g = L
		goto b
	}
	N = 2
	if d == N {
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if aI == 0 {
		g = N
		goto b
	}
	O = 3
	if d == O {
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if aJ == 0 {
		g = O
		goto b
	}
	P = 4
	if d == P {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aK == 0 {
		g = P
		goto b
	}
	Q = 5
	if d == Q {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if aL == 0 {
		g = Q
		goto b
	}
	R = 6
	if d == R {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if aM == 0 {
		g = R
		goto b
	}
	goto a
G:
	I = (e + 3) & -4
	if I == e {
		goto E
	}
	n = I - e
	o = 0
H:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e+o))))
	if aG == 0 {
		g = o
		goto b
	}
	J = o + 1
	if n != J {
		o = J
		goto H
	}
	K = d + -8
	if uint32(K) < uint32(n) {
		i = n
		goto e
	}
	S = n
	T = K
	goto h
y:
	Fn2746(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn193(m, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn189(m, b+56)
	a = m.M
	goto w
}
func Fn423(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, o, g, B, C, D, E, F, h, p, G, q, c, H, I int32
	var e, i, r, J, K, L, s, t, u, f, N, d, v, w, O, x int32
	var j, k, l, n, y, z, P int32
	var Q, R, S, T int64
	A = m.G0
	b = A - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	o = m.Env.PyUnicode_AsUTF8AndSize(m, l1, b+4)
	a = m.M
	if o != 0 {
		goto d
	}
	g = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if g == 0 {
		goto e
	}
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	D = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[0])))
	if D == 2 {
		goto f
	}
	Fn187(m, b+47)
	a = m.M
f:
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[1])))
	if C == F {
		goto g
	}
	h = b + 8
	p = 0
	G = m.G0
	q = 48
	c = G - q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(p)
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(H)
	Fn3039(m, c+36, c+47)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = T
	m.G0 = c + q
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if I == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+32))
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if r == 0 {
		goto j
	}
	m.T0[r].(func(*base.Module, int32))(m, i)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if J == 0 {
		goto a
	}
	m.Env.Free(m, i)
	a = m.M
a:
	u = m.G1
	f = m.Env.PyUnicode_AsEncodedString(m, l1, u+30903, u+4297)
	a = m.M
	if f == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fn2749(m, b+8, f+16, N)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w == -1 {
		goto l
	}
	k = d
	l = w
	n = v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b:
	m.G0 = b + 48
	return
m:
	Fn194(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	P = m.G1
	Fn167(m, P+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn193(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if d != 0 {
		goto n
	}
	x = 0
	k = x
	l = x
	n = 1
	goto c
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
e:
	Fn189(m, b+8)
	a = m.M
	goto h
i:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[6])))
	if !(0 < L) {
		Fn224(m, e)
		a = m.M
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
n:
	j = Fn252(m, d, 1)
	a = m.M
	if j == 0 {
		goto m
	}
	if d == 0 {
		goto o
	}
	base.MemoryCopy(m, j, v, d)
o:
	k = d
	l = d
	n = j
	goto c
}
func Fn475(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ay, b, J, K, w, l, x, h, L, N, O, n, P, Q, R, y int32
	var z, az, aA, aB, S, aC, g, T, f, o, aD, aE, aF, aG, aH, p int32
	var U, aI, V, c, aJ, W, X, q, Y, Z, aa, ab, r, ac, s, ad int32
	var ae, af, A, aK, t, B, C, ag, ah, aL, aM, ai, aN, aO, u, aP int32
	var aj, aQ, ak, aR, al, D, aS, d, am, an, aT, E, i, F, G, ao int32
	var j, ap, aq, ar, as, H, aU, at, I, aV, e, au, av, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be, aw, ax int64
	var k, v, bf float64
	ay = m.G0
	b = ay - 112
	m.G0 = b
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if 1 < uint32(J) {
		goto k
	}
	K = 0
l:
	switch K {
	default:
	case 1:
		goto m
	case 2:
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aY
a:
	m.G0 = b + 112
	return
b:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(at)
	I = m.G1
	aV = m.G0
	e = aV - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(e))) = I + 475794
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I + 500496
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
	au = m.G2
	ax = 32
	av = 8
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(au+28)<<(uint(ax)%64) | base.I64_extend_i32_u(e+av)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(au+av)<<(uint(ax)%64) | base.I64_extend_i32_u(e)
	aW = m.G1
	Fn217(m, aW+3518, e+16, I+500512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if uint32(i) < 1000000 {
		j = E
		ap = i
		goto d
	}
	G = base.I32_div_u_s(i, int32(1000000))
	ao = G + E
	if uint32(G) <= uint32(ao) {
		goto o
	}
	at = 34
	goto b
n:
	z = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = aZ
	az = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 111
	if az != 2 {
		goto p
	}
	S = z + 504028
q:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = T + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	f = m.Env.PyObject_VectorcallMethod(m, g, b+96, int32(-2147483647), int32(0))
	a = m.M
	if f != 0 {
		goto e
	}
	o = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if o == 0 {
		goto s
	}
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[0])))
	if aF == 2 {
		goto t
	}
	Fn187(m, b+111)
	a = m.M
t:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[1])))
	if aE == aH {
		goto u
	}
	p = b + 64
	U = 0
	aI = m.G0
	V = 48
	c = aI - V
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(U)
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aJ)
	Fn3039(m, c+36, c+47)
	a = m.M
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = a3
	m.G0 = c + V
e:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	if f != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	q = b + 64
	a4 = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	goto a
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(w)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	h = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if h <= -1 {
		goto w
	}
	E = x
	i = l
	F = h
	goto c
k:
	K = J + -1
	goto l
w:
	if l != 0 {
		goto x
	}
	O = 0
	n = x
y:
	if n == 0 {
		R = 0
		y = h
		goto z
	}
	P = n + -86400
	if P < 0 {
		goto A
	}
	Q = P
B:
	R = Q
	y = h + 1
z:
	E = R
	i = O
	F = y >> 31 & (0 - y)
	goto c
x:
	L = l + -1000000
	if L < 0 {
		goto C
	}
	N = L
D:
	O = N
	n = x + 1
	goto y
C:
	N = 1000000 - l
	goto D
A:
	Q = 86400 - n
	goto B
p:
	aA = m.G1
	aB = Fn272(m, aA+504024, b+96)
	a = m.M
	S = aB
	goto q
u:
	Fn193(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn189(m, b+64)
	a = m.M
	goto e
v:
	Fn349(m, b, f)
	a = m.M
	k = *(*float64)(unsafe.Add(a, uint32(b)+8))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)))
	if a8 != 1 {
		goto E
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bb
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = k
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
E:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	if base.F64_ne(k, k) != 0 {
		goto F
	}
	v = base.F64_abs(k)
	r = base.I32_trunc_sat_f64_u(base.F64_div(v, float64(86400)))
	bc = base.I64_rem_u_s(base.I64_trunc_sat_f64_u(v), int64(86400))
	ac = base.I32_wrap_i64(bc)
	bf = m.Env.Round(m, base.F64_mul(base.F64_sub(v, base.F64_trunc(v)), float64(1e+06)))
	a = m.M
	s = base.I32_trunc_sat_f64_u(bf)
	if uint32(s) < 1000000 {
		t = r
		B = s
		C = ac
		goto h
	}
	ad = 1000000
	ae = base.I32_div_u_s(s, ad)
	af = s - ae*ad
	A = ae + ac
	if uint32(A) < 86400 {
		t = r
		B = af
		C = A
		goto h
	}
	if r == -1 {
		goto G
	}
	aK = base.I32_rem_u_s(A, int32(86400))
	t = r + 1
	B = af
	C = aK
h:
	if uint32(t) <= 999999999 {
		goto H
	}
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4294967296
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 96
	aL = Fn436(m, b, ah+473849, 23)
	a = m.M
	if aL == ag {
		goto i
	}
I:
	D = m.G1
	aS = m.G0
	d = aS - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 461777
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D + 495332
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 111
	am = m.G2
	aw = 32
	an = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(am+28)<<(uint(aw)%64) | base.I64_extend_i32_u(d+an)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(am+an)<<(uint(aw)%64) | base.I64_extend_i32_u(d)
	aT = m.G1
	Fn217(m, aT+3518, d+16, D+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = al
	goto a
H:
	aR = base.F64_ge(k, float64(0))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	al = 0
	goto j
i:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	bd = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bd
	u = m.Env.Malloc(m, int32(12))
	a = m.M
	if u == 0 {
		goto J
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aP
	be = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(u))) = be
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(aj)
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aQ + 493504
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = u
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aj)
	al = ak
	goto j
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4294967296
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 96
	aN = Fn436(m, b, ai+473825, 24)
	a = m.M
	if aN != 0 {
		goto I
	}
	goto i
F:
	aM = m.G1
	Fn807(m, l0+8, aM+41866, 49)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
d:
	if uint32(j) <= 86399 {
		as = j
		H = F
		goto K
	}
	aq = 86400
	ar = base.I32_div_u_s(j, aq)
	as = j - ar*aq
	H = ar + F
K:
	if uint32(H) <= 999999999 {
		goto L
	}
	at = 36
	goto b
o:
	j = ao
	ap = i - G*1000000
	goto d
L:
	aU = int32(uint32(h^-1) >> 31)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
}
func Fn550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Z, b, r, aa, ab, ac, v, ad, ae, af, ag, ah, w, H, ai, I int32
	var c, aj, ak, s, C, J, al, am, an, K, L, ao, D, N, x, O int32
	var P, Q, R, ap, aq, ar, as, t, at, au, av, E, aw, ax, S, ay int32
	var T, az, U, aA, y, aB, aC, aD, aE, aF, z, V, aG, W, d, aH int32
	var A int32
	var B, aI, aJ, aK, aL, aM, n, e, f, g, h, i, j, k, p, l int64
	var o, q, X, F, Y, u, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var aX, aY, G int64
	Z = m.G0
	b = Z - 96
	m.G0 = b
	if l3&255 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
c:
	G = 0
d:
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	m.G0 = b + 96
	return
h:
	Fn193(m, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aa == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ac = m.G18
	if ab == ac {
		goto a
	}
	B = m.Env.PyLong_AsLongLong(m, l2)
	a = m.M
	if B != -1 {
		goto e
	}
	v = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if v == 0 {
		goto e
	}
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(v)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[0])))
	if af == 2 {
		goto i
	}
	Fn187(m, b+95)
	a = m.M
i:
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[1])))
	if ae == ah {
		goto j
	}
	w = b + 56
	H = 0
	ai = m.G0
	I = 48
	c = ai - I
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(H)
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aj)
	Fn3039(m, c+36, c+47)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(w))) = aL
	m.G0 = c + I
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ak == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if J == 0 {
		goto l
	}
	m.T0[J].(func(*base.Module, int32))(m, C)
	a = m.M
l:
	al = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if al == 0 {
		goto a
	}
	m.Env.Free(m, C)
	a = m.M
a:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if ap == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+87)))
	if ar&16 != 0 {
		goto m
	}
	as = m.G6
	t = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741824 <= t {
		goto b
	}
	at = m.G6
	*(*int32)(unsafe.Add(a, uint32(at))) = t + 1
	if t == 1073741823 {
		goto b
	}
	au = m.G6
	*(*int32)(unsafe.Add(a, uint32(au))) = t
	if t != 0 {
		goto b
	}
	av = m.G6
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
b:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if U == 0 {
		goto f
	}
	aA = m.Env.PySequence_Contains(m, U, l2)
	a = m.M
	switch aA {
	case 0:
		goto f
	case 1:
		goto n
	default:
	}
	y = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if y == 0 {
		goto o
	}
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[0])))
	if aD == 2 {
		goto p
	}
	Fn187(m, b+95)
	a = m.M
p:
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[1])))
	if aC == aF {
		goto h
	}
	z = b + 16
	V = 0
	aG = m.G0
	W = 48
	d = aG - W
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(V)
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aH)
	Fn3039(m, d+36, d+47)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(z))) = aU
	m.G0 = d + W
q:
	A = b + 16
	aV = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	G = 1
	goto d
j:
	Fn193(m, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ao = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ao == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aM = *(*int64)(unsafe.Add(a, uint32(r)+24))
	n = aM ^ B
	e = 56
	f = 65280
	g = 40
	h = 16711680
	i = 24
	j = 4278190080
	k = 8
	p = (n<<(uint(e)%64) | n&f<<(uint(g)%64) | (n&h<<(uint(i)%64) | n&j<<(uint(k)%64)) | (int64(uint64(n)>>(uint(k)%64))&j | int64(uint64(n)>>(uint(i)%64))&h | (int64(uint64(n)>>(uint(g)%64))&f | int64(uint64(n)>>(uint(e)%64))))) * -6364136223846793006
	l = p<<(uint(e)%64) | p&f<<(uint(g)%64) | (p&h<<(uint(i)%64) | p&j<<(uint(k)%64)) | (int64(uint64(p)>>(uint(k)%64))&j | int64(uint64(p)>>(uint(i)%64))&h | (int64(uint64(p)>>(uint(g)%64))&f | int64(uint64(p)>>(uint(e)%64)))) ^ n*3278503208170049880
	o = *(*int64)(unsafe.Add(a, uint32(r)+16))
	q = (l<<(uint(e)%64) | l&f<<(uint(g)%64) | (l&h<<(uint(i)%64) | l&j<<(uint(k)%64)) | (int64(uint64(l)>>(uint(k)%64))&j | int64(uint64(l)>>(uint(i)%64))&h | (int64(uint64(l)>>(uint(g)%64))&f | int64(uint64(l)>>(uint(e)%64))))) * (o ^ -1)
	X = base.I64_rotl(q<<(uint(e)%64)|q&f<<(uint(g)%64)|(q&h<<(uint(i)%64)|q&j<<(uint(k)%64))|(int64(uint64(q)>>(uint(k)%64))&j|int64(uint64(q)>>(uint(i)%64))&h|(int64(uint64(q)>>(uint(g)%64))&f|int64(uint64(q)>>(uint(e)%64))))^l*(o<<(uint(e)%64)|o&f<<(uint(g)%64)|(o&h<<(uint(i)%64)|o&j<<(uint(k)%64))|(int64(uint64(o)>>(uint(k)%64))&j|int64(uint64(o)>>(uint(i)%64))&h|(int64(uint64(o)>>(uint(g)%64))&f|int64(uint64(o)>>(uint(e)%64))))), l)
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	x = D & base.I32_wrap_i64(X)
	O = 0
r:
	F = *(*int64)(unsafe.Add(a, uint32(N+x)))
	Y = F ^ int64(uint64(X)>>25)&127*72340172838076673
	u = (Y ^ -1) & (Y + -72340172838076673) & -9187201950435737472
s:
	if u == 0 {
		goto t
	}
	P = 3
	aN = *(*int64)(unsafe.Add(a, uint32(N-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(u)))>>(uint(P)%32))+x)&D<<(uint(P)%32)+-8)))
	if B != aN {
		u = (u + -1) & u
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto c
k:
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[6])))
	if !(0 < an) {
		Fn224(m, s)
		a = m.M
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
t:
	if F&(F<<1)&-9187201950435737472 != 0 {
		goto a
	}
	Q = O + 8
	x = (x + Q) & D
	O = Q
	goto r
m:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	E = m.Env.PyUnicode_AsUTF8AndSize(m, l2, b+88)
	a = m.M
	if E == 0 {
		Fn239(m, b+56)
		a = m.M
		aO = *(*int64)(unsafe.Add(a, uint32(b)+60))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aO
		aP = *(*int64)(unsafe.Add(a, uint32(b)+68))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aP
		aQ = *(*int64)(unsafe.Add(a, uint32(b)+76))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aQ
		aw = *(*int32)(unsafe.Add(a, uint32(b)+84))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aw
		ax = *(*int32)(unsafe.Add(a, uint32(b)+56))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ax
		G = 1
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ay = Fn606(m, R, E, S)
	a = m.M
	if ay == 0 {
		goto b
	}
	T = m.Env.PyUnicode_FromStringAndSize(m, E, S)
	a = m.M
	if T != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = T
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
		goto c
	}
	az = m.G1
	Fn167(m, az+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto c
o:
	Fn189(m, b+16)
	a = m.M
	goto q
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	goto c
}
func Fn607(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var at, ag, ah, ai, au, av, aw, ax, W, X, R, S, o, p, q, r int64
	var s, t, u, T, U, h, ay, az, aA, b, v, w, x, y, z, A int64
	var B, aB, aC, c, i, aD, aj, aE, d, C, D, E, F, G, H, I int64
	var ak, aF, e, j, al, am, aG, f, J, K, L, N, O, P, Q, aH int64
	var g, k, an, n, V, Y, Z, aa, ab, ac, ad, ae, l int64
	var ao, ap, af, aq, ar, as int32
	at = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ag = (at + base.I64_extend_i32_u(l2)) * 6364136223846793005
	if 8 < uint32(l2) {
		if 16 < uint32(l2) {
			aj = *(*int64)(unsafe.Add(a, uint32(l0)))
			ap = l1 + l2 + -16
			aE = *(*int64)(unsafe.Add(a, uint32(ap)))
			d = aj ^ aE
			C = 56
			D = 65280
			E = 40
			F = 16711680
			G = 24
			H = 4278190080
			I = 8
			ak = *(*int64)(unsafe.Add(a, uint32(l0)+8))
			aF = *(*int64)(unsafe.Add(a, uint32(ap)+8))
			e = ak ^ aF
			j = (d<<(uint(C)%64) | d&D<<(uint(E)%64) | (d&F<<(uint(G)%64) | d&H<<(uint(I)%64)) | (int64(uint64(d)>>(uint(I)%64))&H | int64(uint64(d)>>(uint(G)%64))&F | (int64(uint64(d)>>(uint(E)%64))&D | int64(uint64(d)>>(uint(C)%64))))) * (e ^ -1)
			al = *(*int64)(unsafe.Add(a, uint32(l0)+24))
			af = l1
			aq = l2
			am = base.I64_rotl(j<<(uint(C)%64)|j&D<<(uint(E)%64)|(j&F<<(uint(G)%64)|j&H<<(uint(I)%64))|(int64(uint64(j)>>(uint(I)%64))&H|int64(uint64(j)>>(uint(G)%64))&F|(int64(uint64(j)>>(uint(E)%64))&D|int64(uint64(j)>>(uint(C)%64))))^(al+ag)^(e<<(uint(C)%64)|e&D<<(uint(E)%64)|(e&F<<(uint(G)%64)|e&H<<(uint(I)%64))|(int64(uint64(e)>>(uint(I)%64))&H|int64(uint64(e)>>(uint(G)%64))&F|(int64(uint64(e)>>(uint(E)%64))&D|int64(uint64(e)>>(uint(C)%64)))))*d, int64(23))
			for {
				aG = *(*int64)(unsafe.Add(a, uint32(af)))
				f = aj ^ aG
				J = 56
				K = 65280
				L = 40
				N = 16711680
				O = 24
				P = 4278190080
				Q = 8
				aH = *(*int64)(unsafe.Add(a, uint32(af)+8))
				g = ak ^ aH
				k = (f<<(uint(J)%64) | f&K<<(uint(L)%64) | (f&N<<(uint(O)%64) | f&P<<(uint(Q)%64)) | (int64(uint64(f)>>(uint(Q)%64))&P | int64(uint64(f)>>(uint(O)%64))&N | (int64(uint64(f)>>(uint(L)%64))&K | int64(uint64(f)>>(uint(J)%64))))) * (g ^ -1)
				an = base.I64_rotl(k<<(uint(J)%64)|k&K<<(uint(L)%64)|(k&N<<(uint(O)%64)|k&P<<(uint(Q)%64))|(int64(uint64(k)>>(uint(Q)%64))&P|int64(uint64(k)>>(uint(O)%64))&N|(int64(uint64(k)>>(uint(L)%64))&K|int64(uint64(k)>>(uint(J)%64))))^(am+al)^(g<<(uint(J)%64)|g&K<<(uint(L)%64)|(g&N<<(uint(O)%64)|g&P<<(uint(Q)%64))|(int64(uint64(g)>>(uint(Q)%64))&P|int64(uint64(g)>>(uint(O)%64))&N|(int64(uint64(g)>>(uint(L)%64))&K|int64(uint64(g)>>(uint(J)%64)))))*f, int64(23))
				ar = 16
				as = aq + -16
				if uint32(ar) < uint32(as) {
					af = af + ar
					aq = as
					am = an
					continue
				}
				break
				break
			}
			n = an
		} else {
			az = *(*int64)(unsafe.Add(a, uint32(l0)))
			aA = *(*int64)(unsafe.Add(a, uint32(l1)))
			b = az ^ aA
			v = 56
			w = 65280
			x = 40
			y = 16711680
			z = 24
			A = 4278190080
			B = 8
			aB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
			aC = *(*int64)(unsafe.Add(a, uint32(l1+l2+-8)))
			c = aB ^ aC
			i = (b<<(uint(v)%64) | b&w<<(uint(x)%64) | (b&y<<(uint(z)%64) | b&A<<(uint(B)%64)) | (int64(uint64(b)>>(uint(B)%64))&A | int64(uint64(b)>>(uint(z)%64))&y | (int64(uint64(b)>>(uint(x)%64))&w | int64(uint64(b)>>(uint(v)%64))))) * (c ^ -1)
			aD = *(*int64)(unsafe.Add(a, uint32(l0)+24))
			n = base.I64_rotl(i<<(uint(v)%64)|i&w<<(uint(x)%64)|(i&y<<(uint(z)%64)|i&A<<(uint(B)%64))|(int64(uint64(i)>>(uint(B)%64))&A|int64(uint64(i)>>(uint(z)%64))&y|(int64(uint64(i)>>(uint(x)%64))&w|int64(uint64(i)>>(uint(v)%64))))^(aD+ag)^(c<<(uint(v)%64)|c&w<<(uint(x)%64)|(c&y<<(uint(z)%64)|c&A<<(uint(B)%64))|(int64(uint64(c)>>(uint(B)%64))&A|int64(uint64(c)>>(uint(z)%64))&y|(int64(uint64(c)>>(uint(x)%64))&w|int64(uint64(c)>>(uint(v)%64)))))*b, int64(23))
		}
	} else {
		if 1 < uint32(l2) {
			ao = l1 + l2
			if 3 < uint32(l2) {
				aw = int64(*(*uint32)(unsafe.Add(a, uint32(ao+-4))))
				ax = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
				W = ax
				X = aw
			} else {
				au = int64(*(*uint8)(unsafe.Add(a, uint32(ao+-1))))
				av = int64(*(*uint16)(unsafe.Add(a, uint32(l1))))
				W = av
				X = au
			}
		} else {
			ah = 0
			if l2 != 1 {
				W = ah
				X = ah
			} else {
				ai = int64(*(*uint8)(unsafe.Add(a, uint32(l1))))
				W = ai
				X = ai
			}
		}
		R = *(*int64)(unsafe.Add(a, uint32(l0)))
		S = R ^ W
		o = 56
		p = 65280
		q = 40
		r = 16711680
		s = 24
		t = 4278190080
		u = 8
		T = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		U = T ^ X
		h = (S<<(uint(o)%64) | S&p<<(uint(q)%64) | (S&r<<(uint(s)%64) | S&t<<(uint(u)%64)) | (int64(uint64(R)>>(uint(u)%64))&t | int64(uint64(R)>>(uint(s)%64))&r | (int64(uint64(R)>>(uint(q)%64))&p | int64(uint64(R)>>(uint(o)%64))))) * (U ^ -1)
		ay = *(*int64)(unsafe.Add(a, uint32(l0)+24))
		n = base.I64_rotl(h<<(uint(o)%64)|h&p<<(uint(q)%64)|(h&r<<(uint(s)%64)|h&t<<(uint(u)%64))|(int64(uint64(h)>>(uint(u)%64))&t|int64(uint64(h)>>(uint(s)%64))&r|(int64(uint64(h)>>(uint(q)%64))&p|int64(uint64(h)>>(uint(o)%64))))^(ay+ag)^(U<<(uint(o)%64)|U&p<<(uint(q)%64)|(U&r<<(uint(s)%64)|U&t<<(uint(u)%64))|(int64(uint64(T)>>(uint(u)%64))&t|int64(uint64(T)>>(uint(s)%64))&r|(int64(uint64(T)>>(uint(q)%64))&p|int64(uint64(T)>>(uint(o)%64)))))*S, int64(23))
	}
	V = n ^ 255
	Y = 56
	Z = 65280
	aa = 40
	ab = 16711680
	ac = 24
	ad = 4278190080
	ae = 8
	l = (V<<(uint(Y)%64) | V&Z<<(uint(aa)%64) | (V&ab<<(uint(ac)%64) | V&ad<<(uint(ae)%64)) | (int64(uint64(n)>>(uint(ae)%64))&ad | int64(uint64(n)>>(uint(ac)%64))&ab | (int64(uint64(n)>>(uint(aa)%64))&Z | int64(uint64(n)>>(uint(Y)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l<<(uint(Y)%64) | l&Z<<(uint(aa)%64) | (l&ab<<(uint(ac)%64) | l&ad<<(uint(ae)%64)) | (int64(uint64(l)>>(uint(ae)%64))&ad | int64(uint64(l)>>(uint(ac)%64))&ab | (int64(uint64(l)>>(uint(aa)%64))&Z | int64(uint64(l)>>(uint(Y)%64)))) ^ V*3278503208170049880
	return
}
func Fn819(m *base.Module, l0 int32) int32 {
	a := m.M
	var G, ai, b, i, H, I, aj, ak, J, al, am, an, j, g, n, ao int32
	var ap, aq, ar, as, o, K, at, L, d, au, av, N, O, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, k, f, p, aH, aI, aJ, aK, aL int32
	var q, P, aM, Q, e, aN, aO, R, S, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, T, a1, U, r, a2, a3, V, W, a4, X, Y int32
	var Z, a5, l, a6, a7, a8, E, s, t, u, v, w, aa, ab, x, y int32
	var z, A, B, c, a9, h, F, ac, ba, bb, bc, ad, ae, bd, be, bf int32
	var bg, af, ag, bh, ah int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int64
	var by, bz, C, D, bA int64
	G = 0
	ai = m.G0
	b = ai - 128
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	I = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.Env.PyEval_RestoreThread(m, ak)
	a = m.M
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[6]))) = aj
	al = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[9]))))
	if al == G {
		goto j
	}
	Fn186(m)
	a = m.M
j:
	am = *(*int32)(unsafe.Add(a, uint32(I)))
	an = *(*int32)(unsafe.Add(a, uint32(I)+4))
	j = m.Env.PyUnicode_FromStringAndSize(m, am, an)
	a = m.M
	if j == 0 {
		goto k
	}
	g = m.Env.PyImport_Import(m, j)
	a = m.M
	if g != 0 {
		goto d
	}
	n = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if n == 0 {
		goto l
	}
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[0])))
	if aq == 2 {
		goto m
	}
	Fn187(m, b+127)
	a = m.M
m:
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[1])))
	if ap == as {
		goto n
	}
	o = b + 88
	K = 0
	at = m.G0
	L = 48
	d = at - L
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(K)
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(au)
	Fn3039(m, d+36, d+47)
	a = m.M
	bi = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = bl
	m.G0 = d + L
	bm = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
d:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	if g != 0 {
		goto o
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+17))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+11)) = ax
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(b)+45)))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ay)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(az)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	x = aC
	y = aA
	z = aB
	A = aD
	D = bq
	B = aE
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bA = *(*int64)(unsafe.Add(a, uint32(c)))
	if bA == 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if a9 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+32))
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if F == 0 {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if ac == 0 {
		goto q
	}
	m.T0[ac].(func(*base.Module, int32))(m, F)
	a = m.M
q:
	ba = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ba == 0 {
		goto a
	}
	m.Env.Free(m, F)
	a = m.M
a:
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+9)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(b)+11))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = be
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = D
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	*(*uint16)(unsafe.Add(a, uint32(c)+37)) = uint16(bf)
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	*(*uint8)(unsafe.Add(a, uint32(c)+39)) = uint8(bg)
	ah = 0
r:
	m.G0 = b + 128
	return ah
n:
	Fn193(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn189(m, b+16)
	a = m.M
	goto d
k:
	av = m.G1
	Fn167(m, av+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bh = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = f
	ah = 1
	goto r
t:
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
o:
	aF = *(*int32)(unsafe.Add(a, uint32(H)))
	aG = *(*int32)(unsafe.Add(a, uint32(H)+4))
	k = m.Env.PyUnicode_FromStringAndSize(m, aF, aG)
	a = m.M
	if k == 0 {
		goto u
	}
	f = m.Env.PyObject_GetAttr(m, g, k)
	a = m.M
	if f != 0 {
		goto f
	}
	p = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if p == 0 {
		goto v
	}
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[0])))
	if aJ == 2 {
		goto w
	}
	Fn187(m, b+127)
	a = m.M
w:
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[1])))
	if aI == aL {
		goto x
	}
	q = b + 88
	P = 0
	aM = m.G0
	Q = 48
	e = aM - Q
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(P)
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(aN)
	Fn3039(m, e+36, e+47)
	a = m.M
	br = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = bu
	m.G0 = e + Q
	bv = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = by
f:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto g
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if f != 0 {
		goto y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+49))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+11)) = aQ
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(b)+77)))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aR)
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+79)))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(aS)
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bz = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	s = aV
	t = aT
	u = aU
	v = aW
	C = bz
	w = aX
z:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		x = s
		y = t
		z = u
		A = v
		D = C
		B = w
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		x = s
		y = t
		z = u
		A = v
		D = C
		B = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	x = s
	y = t
	z = u
	A = v
	D = C
	B = w
	goto c
x:
	Fn193(m, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn189(m, b+48)
	a = m.M
	goto f
u:
	aO = m.G1
	Fn167(m, aO+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+84))
	if aZ < 0 {
		goto A
	}
	a0 = m.G35
	T = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < T {
		goto B
	}
	a1 = m.G35
	*(*int32)(unsafe.Add(a, uint32(a1))) = T + 1
B:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = U + 1
C:
	r = m.Env.Malloc(m, int32(8))
	a = m.M
	if r == 0 {
		goto s
	}
	a2 = m.G35
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	a3 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if V <= 1073741823 {
		goto D
	}
	E = a3 + 526372
h:
	s = r
	t = 0
	u = E
	v = 1
	C = 0
	w = 0
	goto z
E:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	a8 = m.G1
	E = a8 + 526372
	goto h
A:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto i
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	l = *(*int32)(unsafe.Add(a, uint32(a5)))
	if l == 0 {
		goto b
	}
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[6])))
	if 0 < a7 {
		goto t
	}
	Fn224(m, l)
	a = m.M
	goto b
D:
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	a4 = m.G1
	if W == 0 {
		goto E
	}
	E = a4 + 526372
	goto h
p:
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[6])))
	if !(0 < bc) {
		Fn224(m, h)
		a = m.M
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
}
func Fn997(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aC, b, aD, k, F, G, u, H, v, h, w, aE, I, c, e, aF int32
	var aG, aH, aI, aJ, aK, aL, J, l, x, aM, K, L, N, d, f, aN int32
	var aO, aP, aQ, aR, aS, aT, O, n, y, aU, P, Q, R, aV, S, T int32
	var o, U, V, W, X, Y, Z, z, i, A, aW, aa, ab, aX, ac, aY int32
	var ad, ae, p, af, ag, ah, ai, aj, ak, B, j, C, aZ, al, am, a0 int32
	var an, a1, D, a2, g, ao, ap, a3, aq, ar, as, q, r, at, au, a4 int32
	var a5, a6, a7, av, a8, a9, s, aw, ba, bb, ax, E int32
	var ay, az, t, aA, aB, bc int64
	aC = m.G0
	b = aC - 48
	m.G0 = b
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aD != -1 {
		goto l
	}
	E = 0
i:
	m.G0 = b + 48
	return E
m:
	Fn194(m, 4, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k != 0 {
		goto n
	}
	q = 4
	r = 0
o:
	at = b + 24
	au = m.G1
	Fn416(m, at, q, r, au+76200, 1)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a4
	bc = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	a5 = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(a5+33)<<32 | base.I64_extend_i32_u(b+8)
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = Fn421(m, a6, a7, au+38900, at)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a8 == 0 {
		goto p
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.Env.Free(m, a9)
	a = m.M
p:
	if r == 0 {
		goto q
	}
	s = q
	aw = r
r:
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if ba == 0 {
		goto s
	}
	bb = *(*int32)(unsafe.Add(a, uint32(s+4)))
	m.Env.Free(m, bb)
	a = m.M
s:
	ax = aw + -1
	if ax != 0 {
		s = s + 12
		aw = ax
		goto r
	}
q:
	if k == 0 {
		E = av
		goto i
	}
	m.Env.Free(m, q)
	a = m.M
	E = av
	goto i
n:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = k * 12
	u = m.Env.Malloc(m, G)
	a = m.M
	if u == 0 {
		goto m
	}
	H = m.G2
	ay = 32
	az = base.I64_extend_i32_u(b + 40)
	t = base.I64_extend_i32_u(H+45)<<(uint(ay)%64) | az
	v = 0
	h = F + k<<4
t:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4294967296
	w = h + -16
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	switch aE {
	default:
	case 1:
		goto u
	case 2:
		goto v
	}
	I = h + -12
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	c = *(*int32)(unsafe.Add(a, uint32(h+-8)))
	e = *(*int32)(unsafe.Add(a, uint32(h+-4)))
	if 7 < uint32(e) {
		goto w
	}
	if e == 0 {
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aF == 46 {
		goto d
	}
	if e == 1 {
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aG == 46 {
		goto d
	}
	if e == 2 {
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if aH == 46 {
		goto d
	}
	if e == 3 {
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if aI == 46 {
		goto d
	}
	if e == 4 {
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aJ == 46 {
		goto d
	}
	if e == 5 {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if aK == 46 {
		goto d
	}
	if e == 6 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if aL != 46 {
		goto a
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	an = m.G1
	a1 = Fn421(m, b+24, an+517956, an+30039, b+8)
	a = m.M
	if a1 == 0 {
		goto e
	}
f:
	D = m.G1
	a2 = m.G0
	g = a2 - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(g))) = D + 461777
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D + 495332
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 47
	ao = m.G2
	aA = 32
	ap = 8
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(ao+28)<<(uint(aA)%64) | base.I64_extend_i32_u(g+ap)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(ao+ap)<<(uint(aA)%64) | base.I64_extend_i32_u(g)
	a3 = m.G1
	Fn217(m, a3+3518, g+16, D+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	q = u
	r = as
	goto o
e:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq
	aB = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	ar = u + v*12
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(ar))) = aB
	as = v + 1
	if F != w {
		v = as
		h = w
		goto t
	}
	goto x
a:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	am = m.G1
	a0 = Fn421(m, b+24, am+517956, am+3861, b+8)
	a = m.M
	if a0 != 0 {
		goto f
	}
	goto e
g:
	if e == j {
		goto a
	}
	C = 0
y:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+j+C))))
	if aZ == 46 {
		goto d
	}
	al = C + 1
	if e-j != al {
		C = al
		goto y
	}
	goto a
j:
	p = ad
z:
	af = 16843008
	ag = c + p
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = 774778414
	aj = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	ak = -2139062144
	if (af-(ah^ai)|ah)&(af-(aj^ai)|aj)&ak != ak {
		j = p
		goto g
	}
	B = p + 8
	if uint32(B) <= uint32(ae) {
		p = B
		goto z
	}
	j = B
	goto g
c:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	ac = m.G1
	aY = Fn421(m, b+24, ac+517956, ac+30039, b+8)
	a = m.M
	if aY != 0 {
		goto f
	}
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	ab = m.G1
	aX = Fn421(m, b+24, ab+517956, ab+3861, b+8)
	a = m.M
	if aX == 0 {
		goto e
	}
	goto f
h:
	if f == i {
		goto b
	}
	A = 0
A:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d+i+A))))
	if aW == 46 {
		goto c
	}
	aa = A + 1
	if f-i != aa {
		A = aa
		goto A
	}
	goto b
k:
	o = S
B:
	U = 16843008
	V = d + o
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = 774778414
	Y = *(*int32)(unsafe.Add(a, uint32(V+4)))
	Z = -2139062144
	if (U-(W^X)|W)&(U-(Y^X)|Y)&Z != Z {
		i = o
		goto h
	}
	z = o + 8
	if uint32(z) <= uint32(T) {
		o = z
		goto B
	}
	i = z
	goto h
C:
	S = 0
	T = f + -8
	goto k
D:
	ad = 0
	ae = e + -8
	goto j
v:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h + -8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(H+128)<<(uint(ay)%64) | az
	R = m.G1
	aV = Fn421(m, b+24, R+517956, R+3861, b+8)
	a = m.M
	if aV != 0 {
		goto f
	}
	goto e
u:
	N = h + -12
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	d = *(*int32)(unsafe.Add(a, uint32(h+-8)))
	f = *(*int32)(unsafe.Add(a, uint32(h+-4)))
	if 7 < uint32(f) {
		goto E
	}
	if f == 0 {
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aN == 46 {
		goto c
	}
	if f == 1 {
		goto b
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aO == 46 {
		goto c
	}
	if f == 2 {
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if aP == 46 {
		goto c
	}
	if f == 3 {
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if aQ == 46 {
		goto c
	}
	if f == 4 {
		goto b
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aR == 46 {
		goto c
	}
	if f == 5 {
		goto b
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if aS == 46 {
		goto c
	}
	if f == 6 {
		goto b
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if aT != 46 {
		goto b
	}
	goto c
w:
	J = (c + 3) & -4
	if J == c {
		goto D
	}
	l = J - c
	x = 0
F:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c+x))))
	if aM == 46 {
		goto d
	}
	K = x + 1
	if l != K {
		x = K
		goto F
	}
	L = e + -8
	if uint32(L) < uint32(l) {
		j = l
		goto g
	}
	ad = l
	ae = L
	goto j
E:
	O = (d + 3) & -4
	if O == d {
		goto C
	}
	n = O - d
	y = 0
G:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d+y))))
	if aU == 46 {
		goto c
	}
	P = y + 1
	if n != P {
		y = P
		goto G
	}
	Q = f + -8
	if uint32(Q) < uint32(n) {
		i = n
		goto h
	}
	S = n
	T = Q
	goto k
}
func Fn1255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b, aq, p, G, ar, as, at, au, av, H, I, aw, ax, q, J int32
	var ay, az, aA, r, K, aB, aC, aD, s, L, aE, j, N, d, t, aF int32
	var u, e, v, O, k, l, P, w, x, n, y, z, Q, R, S, T int32
	var aG, A, U, V, B, W, X, Y, Z, aH, g, aI, aJ, aK, aL, aM int32
	var aN, h, aO, aP, aQ, aa, ab, ac, ad, aR, f, aS, ae, aT, aU, C int32
	var aV, af, D, ag, ah, aW, c, aX, aY, E, F, ai, aj, aZ, i, o int32
	var a0, a1, ak, al, a2 int32
	var am, a3, a4, a5, a6, a7, a8, a9, ba, bb, an, bc, bd, be, bf, bg int64
	var ao, bh, bi, bj, bk, bl int64
	ap = m.G0
	b = ap - 288
	m.G0 = b
	aq = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[6])))
	if p <= -1 {
		goto h
	}
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[6]))) = p + 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[9]))))
	if ar == 0 {
		goto i
	}
	Fn186(m)
	a = m.M
i:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	as = m.G1
	Fn249(m, b+208, as+494716, l1, l2, l3, b+8, 4)
	a = m.M
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	if a3 != 1 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+240))
	au = *(*int32)(unsafe.Add(a, uint32(b)+236))
	av = *(*int32)(unsafe.Add(a, uint32(b)+232))
	aa = av
	ab = at
	ac = au
k:
	if aa == 1 {
		i = ab
		o = ac
		goto b
	}
	ad = m.G1
	aR = m.G0
	f = aR - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 205095
	aS = m.G2
	ae = 8
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(aS+ae)<<32 | base.I64_extend_i32_u(f)
	aT = m.G1
	Fn217(m, aT+3861, f+ae, ad+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	al = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[6]))) = a2 + -1
	m.G0 = b + 288
	return ak
b:
	if o != 0 {
		goto l
	}
	m.Env.PyErr_SetRaisedException(m, i)
	a = m.M
m:
	ak = 0
	goto e
c:
	if t == -2 {
		goto n
	}
	if 4294967293 < uint32(t+-1) {
		goto a
	}
	m.Env.Free(m, d)
	a = m.M
a:
	aZ = m.G1
	if O == -1 {
		ak = E
		goto e
	}
	i = aZ + 523700
	o = F
	goto b
f:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+152))
	m.Env.Free(m, aY)
	a = m.M
	E = B
	F = g
	goto c
o:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ah = m.G1
	aW = m.G0
	c = aW - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah + 202213
	aX = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(aX)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ah + 523636
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2771(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aU = m.G0
	C = aU - 16
	m.G0 = C
	if p != -1 {
		goto r
	}
	aV = m.G2
	af = 8
	D = m.G1
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = base.I64_extend_i32_u(aV+af)<<32 | base.I64_extend_i32_u(D+525684)
	Fn217(m, D+3861, C+af, D+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if H == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if I == 0 {
		goto s
	}
	Fn310(m, b+208, I)
	a = m.M
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+208)))
	if aw != 0 {
		goto t
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+209)))
	q = ax
u:
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(q)
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if J == 0 {
		goto v
	}
	Fn1256(m, b+208, J)
	a = m.M
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+208)))
	if ay != 0 {
		goto w
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+209)))
	r = az
x:
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(r)
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if K == 0 {
		goto y
	}
	Fn1257(m, b+208, K)
	a = m.M
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+208)))
	if aB != 0 {
		goto z
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+209)))
	s = aC
A:
	*(*uint8)(unsafe.Add(a, uint32(b)+105)) = uint8(s)
	L = 0
	Fn1258(m, b+208, H, L, L)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if aE == -1 {
		goto B
	}
	j = m.Env.Malloc(m, int32(8))
	a = m.M
	if j == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 32
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 43404
	Fn1259(m, b+208)
	a = m.M
	i = N + 493472
	o = j
	goto b
d:
	aO = *(*int32)(unsafe.Add(a, uint32(h)+32))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aa = aQ
	ab = aO
	ac = aP
	goto k
t:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bl
	aN = m.G1
	Fn265(m, b+32, aN+43365, 13, b+144)
	a = m.M
	h = b + 24
	goto d
s:
	q = 1
	goto u
v:
	r = 0
	goto x
w:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a7
	aA = m.G1
	Fn265(m, b+72, aA+43378, 13, b+144)
	a = m.M
	h = b + 64
	goto d
y:
	s = 0
	goto A
z:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bb
	aD = m.G1
	Fn265(m, b+112, aD+43391, 13, b+144)
	a = m.M
	h = b + 104
	goto d
B:
	an = int64(*(*uint32)(unsafe.Add(a, uint32(b)+217)))
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(b)+216)))
	d = base.I32_wrap_i64(an<<8 | bc)
	t = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if t == -2 {
		goto C
	}
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(b+223))))
	be = int64(*(*uint16)(unsafe.Add(a, uint32(b+221))))
	u = d
	e = base.I32_wrap_i64(int64(uint64(an|(bd<<48|be<<32)) >> 24))
D:
	*(*uint8)(unsafe.Add(a, uint32(b)+186)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+185)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+183)) = uint8(q)
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+187)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(b)+184)) = uint8(v)
	Fn1260(m, b+188, b+183, u, e)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if O == -1 {
		goto E
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = k
	bf = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bg
	if uint32(k) < uint32(e) {
		goto F
	}
	l = e
G:
	P = 1
	w = 0
	x = v
	n = u
	y = e
	z = P
H:
	if y != 0 {
		goto I
	}
	Q = l - w
	if uint32(l) < uint32(Q) {
		goto J
	}
	R = Q
K:
	B = n
	W = R
	X = z
L:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = X
	Y = m.G2
	Z = 144
	ao = 32
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = base.I64_extend_i32_u(Y+Z)<<(uint(ao)%64) | base.I64_extend_i32_u(b+264)
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = base.I64_extend_i32_u(Y+145)<<(uint(ao)%64) | base.I64_extend_i32_u(b+Z)
	aH = m.G1
	Fn214(m, b+252, aH+1321, b+272)
	a = m.M
	g = m.Env.Malloc(m, int32(12))
	a = m.M
	if g == 0 {
		goto o
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aI
	bh = *(*int64)(unsafe.Add(a, uint32(b)+252))
	*(*int64)(unsafe.Add(a, uint32(g))) = bh
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	switch aJ + -1 {
	case 0:
		goto M
	case 1:
		goto N
	default:
	}
g:
	E = B
	F = g
	goto c
C:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = d + 16
	e = aF
	goto D
E:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+192))
	E = aM
	F = e
	goto c
F:
	l = k
	goto G
O:
	B = U
	W = l + P - A
	X = V
	goto L
I:
	S = x + 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	aG = base.B2i32(T == 10)
	if T == 10 {
		goto P
	}
	A = w
Q:
	U = n + 1
	V = z + aG
	if x != k {
		w = A
		x = S
		n = U
		y = y + -1
		z = V
		goto H
	}
	goto O
J:
	R = 0
	goto K
P:
	A = S
	goto Q
N:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aL != 0 {
		goto f
	}
	goto g
M:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aK == 0 {
		goto g
	}
	goto f
r:
	ag = m.G1
	Fn217(m, ag+205296, 125, ag+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
l:
	a0 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	a1 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	Fn190(m, o, a0, a1)
	a = m.M
	goto m
}
func Fn1341(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var as, b, at, z, J, au, K, L, N, h, av, O, P, Q, A, aw int32
	var ax, ay, R, az, S, aA, aB, aC, e, r, T, aD, aE, aF, aG, s int32
	var U, aH, V, c, aI, aJ, B, aK, W, C, X, t, aL, D, aM, u int32
	var aN, v, aO, aP, aQ, aR, E, aS, aT, aU, Y, i, Z, f, w, aV int32
	var aW, aX, aY, aZ, x, aa, a0, ab, d, a1, a2, ac, a3, ad, ae, a4 int32
	var a5, a6, F, G, H, af, ag, ah, ai, j, k, a7, a8, l, aj, ak int32
	var al, n, o, p, am, an, a9, ba, ao, I, y, ap, bb, q, bc, aq int32
	var bd, be, bf, g, ar, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	var bx, by, bz int64
	var bA, bB float64
	as = m.G0
	b = as - 160
	m.G0 = b
	at = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[6])))
	if z <= -1 {
		goto j
	}
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[6]))) = z + 1
	au = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[9]))))
	if au == 0 {
		goto k
	}
	Fn186(m)
	a = m.M
k:
	if uint32(l2) < 6 {
		goto l
	}
	K = m.G38
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741824 <= L {
		g = K
		goto a
	}
	N = m.G38
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	g = N
a:
	ar = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[6]))) = bg + -1
	m.G0 = b + 160
	return g
d:
	aL = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < D {
		v = D
		goto e
	}
	aM = m.G15
	u = D + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = u
	if u != 0 {
		v = u
		goto e
	}
	aN = m.G15
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	v = u
e:
	if e != 0 {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ao = aQ
	I = aP
	y = aO
n:
	if ao != 1 {
		goto o
	}
	if I != 0 {
		goto p
	}
	m.Env.PyErr_SetRaisedException(m, y)
	a = m.M
q:
	g = 0
	goto a
r:
	Fn193(m, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn189(m, b+48)
	a = m.M
	t = l1
	goto d
j:
	aJ = m.G0
	B = aJ - 16
	m.G0 = B
	if z != -1 {
		goto t
	}
	aK = m.G2
	W = 8
	C = m.G1
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = base.I64_extend_i32_u(aK+W)<<32 | base.I64_extend_i32_u(C+525684)
	Fn217(m, C+3861, B+W, C+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	av = Fn1342(m, l1)
	a = m.M
	if av != 0 {
		goto u
	}
	O = m.G38
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741824 <= P {
		g = O
		goto a
	}
	Q = m.G38
	*(*int32)(unsafe.Add(a, uint32(Q))) = P + 1
	g = Q
	goto a
u:
	A = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bh
	aw = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 159
	if aw != 2 {
		goto v
	}
	R = A + 502188
w:
	az = m.G15
	S = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741824 <= S {
		goto x
	}
	aA = m.G15
	*(*int32)(unsafe.Add(a, uint32(aA))) = S + 1
x:
	aB = *(*int32)(unsafe.Add(a, uint32(R)))
	aC = m.G15
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l1
	e = m.Env.PyObject_VectorcallMethod(m, aB, b+112, int32(-2147483646), int32(0))
	a = m.M
	if e != 0 {
		t = l1
		goto d
	}
	r = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if r == 0 {
		goto s
	}
	T = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[0])))
	if aE == 2 {
		goto y
	}
	Fn187(m, b+159)
	a = m.M
y:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[1])))
	if aD == aG {
		goto r
	}
	s = b + 120
	U = 0
	aH = m.G0
	V = 48
	c = aH - V
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(U)
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aI)
	Fn3039(m, c+36, c+47)
	a = m.M
	bi = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = bl
	m.G0 = c + V
	bm = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bp
	t = T
	goto d
v:
	ax = m.G1
	ay = Fn272(m, ax+502184, b+112)
	a = m.M
	R = ay
	goto w
t:
	X = m.G1
	Fn217(m, X+205296, 125, X+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aR = m.G15
	if e == aR {
		goto z
	}
	E = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bq
	aS = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 159
	if aS != 2 {
		goto A
	}
	Y = E + 502204
B:
	i = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Z + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	f = m.Env.PyObject_VectorcallMethod(m, i, b+112, int32(-2147483647), int32(0))
	a = m.M
	if f != 0 {
		goto f
	}
	w = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if w == 0 {
		goto D
	}
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[0])))
	if aX == 2 {
		goto E
	}
	Fn187(m, b+159)
	a = m.M
E:
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[1])))
	if aW == aZ {
		goto F
	}
	x = b + 120
	aa = 0
	a0 = m.G0
	ab = 48
	d = a0 - ab
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aa)
	a1 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(a1)
	Fn3039(m, d+36, d+47)
	a = m.M
	br = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(x))) = bu
	m.G0 = d + ab
	bv = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = by
f:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto g
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	if f != 0 {
		goto G
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	n = a6
	o = a5
	p = a4
b:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	a9 = m.G15
	ba = m.G38
	if e == a9 {
		g = ba
		goto a
	}
	ao = n
	I = o
	y = p
	goto n
H:
	a3 = m.G38
	*(*int32)(unsafe.Add(a, uint32(a3))) = ac + 1
	n = h
	o = t
	p = v
	goto b
F:
	Fn193(m, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn189(m, b+80)
	a = m.M
	goto f
z:
	a2 = m.G38
	ac = *(*int32)(unsafe.Add(a, uint32(a2)))
	if ac < 1073741824 {
		goto H
	}
	n = h
	o = t
	p = v
	goto b
A:
	aT = m.G1
	aU = Fn272(m, aT+502200, b+112)
	a = m.M
	Y = aU
	goto B
G:
	Fn349(m, b+8, f)
	a = m.M
	bz = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if bz != 1 {
		goto I
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	G = *(*int32)(unsafe.Add(a, uint32(b)+36))
	H = *(*int32)(unsafe.Add(a, uint32(b)+32))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		n = H
		o = G
		p = F
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		n = H
		o = G
		p = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = H
	o = G
	p = F
	goto b
I:
	bA = *(*float64)(unsafe.Add(a, uint32(b)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	bB = m.Env.Round(m, bA)
	a = m.M
	j = base.I32_trunc_sat_f64_s(bB)
	switch l2 {
	default:
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	case 4:
		goto M
	case 5:
		goto N
	}
	k = base.B2i32(h < j)
c:
	a7 = m.G31
	a8 = m.G19
	if k != 0 {
		goto O
	}
	l = a7
P:
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aj + 1
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		g = l
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		g = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = l
	goto a
N:
	k = base.B2i32(j <= h)
	goto c
M:
	k = base.B2i32(j < h)
	goto c
L:
	k = base.B2i32(h != j)
	goto c
K:
	k = base.B2i32(h == j)
	goto c
J:
	k = base.B2i32(h <= j)
	goto c
O:
	l = a8
	goto P
p:
	be = *(*int32)(unsafe.Add(a, uint32(y+4)))
	bf = *(*int32)(unsafe.Add(a, uint32(y+12)))
	Fn190(m, I, be, bf)
	a = m.M
	goto q
o:
	ap = m.G1
	bb = m.G0
	q = bb - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 205095
	bc = m.G2
	aq = 8
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(bc+aq)<<32 | base.I64_extend_i32_u(q)
	bd = m.G1
	Fn217(m, bd+3861, q+aq, ap+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1596(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, b, L, N, s, f, t, i, O, u, P, j, Q, R, S, T int32
	var U, k, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, v int32
	var g, w, l, ai, x, aj, y, ak, al, z, am, an, ao, ap, aq, n int32
	var ar, as, A, B, at, au, o, C, D, av, aw, ax, ay, E, F, d int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var e, aP, aQ, aR, aS, aT, aU, aV, G, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, H, h, I, p, a6, J, a7, q, a8, a9, ba, bb, bc int32
	var r, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, c int32
	var bp, bq, br int64
	K = m.G0
	b = K - 48
	m.G0 = b
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch L {
	default:
	case 1:
		goto h
	case 2:
		goto i
	}
	N = m.G1
	s = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(t)+12))
	O = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, N+65048, 9)
	a = m.M
	if O != 0 {
		c = s
		goto a
	}
	u = l0 + 8
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if P&128 != 0 {
		goto j
	}
	j = 1
	Q = m.G1
	R = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, Q+75101, j)
	a = m.M
	if R != 0 {
		c = j
		goto a
	}
	S = Fn1597(m, u, l1)
	a = m.M
	if S == 0 {
		goto e
	}
	c = j
a:
	m.G0 = b + 48
	return c
b:
	c = 1
	goto a
i:
	a5 = m.G1
	H = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(I)+12))
	a6 = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, h, a5+65061, 6)
	a = m.M
	if a6 != 0 {
		c = H
		goto a
	}
	J = l0 + 4
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if a7&128 != 0 {
		goto k
	}
	q = 1
	a8 = m.G1
	a9 = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, h, a8+75101, q)
	a = m.M
	if a9 != 0 {
		c = q
		goto a
	}
	ba = Fn1599(m, J, l1)
	a = m.M
	if ba == 0 {
		goto d
	}
	c = q
	goto a
h:
	ah = m.G1
	v = 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ai = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, g, ah+65057, 4)
	a = m.M
	if ai != 0 {
		c = v
		goto a
	}
	x = l0 + 8
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if aj&128 != 0 {
		goto l
	}
	y = 1
	ak = m.G1
	al = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, g, ak+75101, y)
	a = m.M
	if al != 0 {
		c = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	z = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, am, z+65172, 10)
	a = m.M
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	n = 1
	ar = m.G2
	as = Fn302(m, b+20, z+65182, 5, b+8, ar+278)
	a = m.M
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if B != n {
		goto m
	}
	if A&1 == 0 {
		goto n
	}
m:
	if B != 0 {
		c = n
		goto a
	}
	if A&1 == 0 {
		goto c
	}
	c = n
	goto a
e:
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, ad, ac+209096, 1)
	a = m.M
	c = ag
	goto a
j:
	T = m.G1
	U = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, T+75102, 2)
	a = m.M
	if U != 0 {
		c = s
		goto a
	}
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V + 521756
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 8
	W = Fn1597(m, u, b+20)
	a = m.M
	if W != 0 {
		c = k
		goto a
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, Y, X+75099, 2)
	a = m.M
	if ab != 0 {
		c = k
		goto a
	}
	goto e
c:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	a4 = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, a1, a0+209096, 1)
	a = m.M
	c = a4
	goto a
n:
	e = *(*int32)(unsafe.Add(a, uint32(as)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if aP&128 != 0 {
		goto o
	}
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	aU = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, aR, aQ+75274, 2)
	a = m.M
	if aU == 0 {
		goto c
	}
	c = 1
	goto a
l:
	at = m.G1
	au = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, g, at+75102, 2)
	a = m.M
	if au != 0 {
		c = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	o = m.G1
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o + 521756
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 7
	D = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	av = Fn838(m, D, o+65172, 10)
	a = m.M
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(av)
	ax = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 20
	ay = Fn302(m, b+40, o+65182, 5, b+36, ax+278)
	a = m.M
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	if F != C {
		goto f
	}
	if E&1 != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if az&128 != 0 {
		goto p
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, aB, aA+75274, 2)
	a = m.M
	if aE != 0 {
		goto b
	}
g:
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, aL, aK+75099, 2)
	a = m.M
	if aO == 0 {
		goto c
	}
	c = 1
	goto a
p:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, aG, aF+208578, 1)
	a = m.M
	if aJ != 0 {
		goto b
	}
	goto g
f:
	if F != 0 {
		goto b
	}
	if E&1 == 0 {
		goto g
	}
	goto b
o:
	aV = m.G1
	G = 1
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aZ = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, aW, aV+208578, G)
	a = m.M
	if aZ != 0 {
		c = G
		goto a
	}
	goto c
d:
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	bo = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, bl, bk+209096, 1)
	a = m.M
	c = bo
	goto a
k:
	bb = m.G1
	bc = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, h, bb+75102, 2)
	a = m.M
	if bc != 0 {
		c = H
		goto a
	}
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bd + 521756
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 8
	be = Fn1599(m, J, b+20)
	a = m.M
	if be != 0 {
		c = r
		goto a
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	bj = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, bg, bf+75099, 2)
	a = m.M
	if bj != 0 {
		c = r
		goto a
	}
	goto d
	goto d
}
func Fn1615(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, j, B, C, k, D, E, F, l, n, o, g, d, h, e int32
	var f, G, p, H, I, J, K, L, q, r, s, N, t, O, P, Q int32
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, u, v, w int32
	var aK, aL, aM, aN, i, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, c, x, y, bn, bo, bp, bq, br int32
	var z int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA int64
	A = m.G0
	b = A - 80
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = 1
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	l = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, B+476292, k)
	a = m.M
	if j == 0 {
		y = l
		goto f
	}
	n = l
	o = j << 4
	g = 0
	d = C
g:
	h = 1
	if n&h != 0 {
		c = h
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if G&128 != 0 {
		goto h
	}
	if g&1 != 0 {
		goto i
	}
	u = e
	v = f
j:
	w = 0
	aK = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aL = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, v, 1, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d + 4
	if aL == w {
		goto k
	}
	c = 1
a:
	x = o + -16
	if x != 0 {
		n = c
		o = x
		g = h
		d = d + 16
		goto g
	}
	y = c
f:
	if y != 0 {
		z = k
		goto l
	}
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	br = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, bo, bn+476293, 1)
	a = m.M
	z = br
l:
	m.G0 = b + 80
	return z
m:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, aG, aF+75099, 2)
	a = m.M
	c = aJ
	goto a
b:
	c = 1
	goto a
c:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+38)))
	if ao&128 != 0 {
		goto n
	}
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+32))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, aq, ap+208540, 2)
	a = m.M
	if at != 0 {
		goto b
	}
	au = Fn1616(m, b+44, b+28)
	a = m.M
	if au == 0 {
		goto d
	}
	goto b
o:
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, ab+75102, 2)
	a = m.M
	if af != 0 {
		goto b
	}
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(ag)
	bt = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah + 521756
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 63
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 48
	ai = Fn1430(m, d, b+64)
	a = m.M
	if ai != 0 {
		goto b
	}
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(b)+64))
	al = *(*int32)(unsafe.Add(a, uint32(b)+68))
	am = *(*int32)(unsafe.Add(a, uint32(al)+12))
	an = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, ak, aj+75099, 2)
	a = m.M
	if an != 0 {
		goto b
	}
	goto c
i:
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, f, W+208540, 2)
	a = m.M
	if Y != 0 {
		c = 1
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = Z
	v = aa
	goto j
h:
	if g&1 != 0 {
		q = e
		r = f
		goto p
	}
	p = 1
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, f, H+208868, p)
	a = m.M
	if J != 0 {
		c = p
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = K
	r = L
p:
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 521756
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
	t = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	O = Fn838(m, t, s, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d + 4
	if O != 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+38)))
	if P&128 != 0 {
		goto o
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, Q+75101, 1)
	a = m.M
	if U != 0 {
		goto b
	}
	V = Fn1430(m, d, b+28)
	a = m.M
	if V == 0 {
		goto c
	}
	goto b
d:
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, aB, aA+209096, 1)
	a = m.M
	if aE == 0 {
		goto m
	}
	goto b
n:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+36))
	bw = *(*int64)(unsafe.Add(a, uint32(b)+28))
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw + 521756
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 63
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 48
	ax = Fn1616(m, b+44, b+64)
	a = m.M
	if ax != 0 {
		goto b
	}
	ay = m.G1
	az = Fn838(m, b+48, ay+75099, 2)
	a = m.M
	if az != 0 {
		goto b
	}
	goto d
k:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if aM&128 != 0 {
		goto q
	}
	aN = m.G1
	i = 1
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	aR = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, aO, aN+75101, i)
	a = m.M
	if aR != 0 {
		c = i
		goto a
	}
	aS = Fn1430(m, d, l1)
	a = m.M
	if aS != 0 {
		c = i
		goto a
	}
r:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if a6&128 != 0 {
		goto s
	}
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	bb = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, a8, a7+208540, 2)
	a = m.M
	if bb == 0 {
		goto t
	}
	c = 1
	goto a
q:
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aX = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, aU, aT+75102, 2)
	a = m.M
	if aX != 0 {
		c = 1
		goto a
	}
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aY)
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ + 521756
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 28
	a0 = Fn1430(m, d, b+64)
	a = m.M
	if a0 != 0 {
		c = 1
		goto a
	}
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a5 = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, a2, a1+75099, 2)
	a = m.M
	if a5 == 0 {
		goto r
	}
	c = 1
	goto a
u:
	c = 1
	goto a
e:
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	bm = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, bj, bi+209096, 1)
	a = m.M
	c = bm
	goto a
s:
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(bd)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bz
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be + 521756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 28
	bf = Fn1616(m, b+48, b+64)
	a = m.M
	if bf != 0 {
		goto u
	}
	bg = m.G1
	bh = Fn838(m, b+28, bg+75099, 2)
	a = m.M
	if bh != 0 {
		c = 1
		goto a
	}
	goto e
t:
	bc = Fn1616(m, b+48, l1)
	a = m.M
	if bc == 0 {
		goto e
	}
	c = 1
	goto a
}
func Fn1656(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, b, f, U, V, W, y, d, z, X, g, Y, Z, aa, e, h int32
	var ab, ac, ad, A, ae, i, B, C, af, j, ag, ah, ai, D, aj, k int32
	var E, F, G, l, ak, al, am, H, an, ao, ap, aq, ar, as, at, n int32
	var I, o, au, av, aw, J, ax, ay, az, aA, K, aB, aC, L, N, aD int32
	var aE, c, O, aF, aG, aH, aI, aJ, aK, aL, aM, p, q, r, s, t int32
	var u, v, w int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, P, aV, aW, aX, aY, aZ, a0, x int64
	var Q, R, S int64
	T = m.G0
	b = T - 208
	m.G0 = b
	f = m.G1
	aN = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = aN
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 207
	if U != 2 {
		goto f
	}
	y = f + 502348
g:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	Fn971(m, b+160, d, z)
	a = m.M
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+160)))
	if X != 1 {
		goto h
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aR
i:
	x = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	Q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+10)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+18)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+26)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+34)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
j:
	m.G0 = b + 208
	return
f:
	V = m.G1
	W = Fn272(m, V+502344, b+160)
	a = m.M
	y = W
	goto g
h:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+161)))
	if l2 == 0 {
		e = g
		goto d
	}
	if g&255 != 2 {
		e = g
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn971(m, b+120, Y, z)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if Z != 0 {
		goto i
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	e = aa
d:
	h = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = aS
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 207
	if ab != 2 {
		goto k
	}
	A = h + 501228
l:
	Fn1741(m, b+160, d, A)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ae == 1 {
		goto b
	}
	i = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(b)+176))
	C = *(*int32)(unsafe.Add(a, uint32(b)+172))
	af = *(*int32)(unsafe.Add(a, uint32(b)+168))
	j = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aT = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = aT
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 207
	if ag != 2 {
		goto m
	}
	D = i + 501276
n:
	Fn1741(m, b+160, d, D)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aj == 1 {
		goto b
	}
	k = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(b)+176))
	F = *(*int32)(unsafe.Add(a, uint32(b)+172))
	G = *(*int32)(unsafe.Add(a, uint32(b)+168))
	l = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aU = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = aU
	ak = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 207
	if ak != 2 {
		goto o
	}
	H = k + 501244
p:
	Fn1741(m, b+160, d, H)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if an != 1 {
		goto q
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+172))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+196))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+184))
	as = *(*int32)(unsafe.Add(a, uint32(b)+180))
	at = *(*int32)(unsafe.Add(a, uint32(b)+168))
	p = base.I32_wrap_i64(P)
	q = at
	r = base.I32_wrap_i64(int64(uint64(P) >> 32))
	s = aq
	t = ap
	u = ar
	v = as
	w = ao
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	goto c
k:
	ac = m.G1
	ad = Fn272(m, ac+501224, b+120)
	a = m.M
	A = ad
	goto l
b:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+196))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+188))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+184))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+176))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	p = aL
	q = aM
	r = aK
	s = aH
	t = aG
	u = aI
	v = aJ
	w = aF
	goto e
m:
	ah = m.G1
	ai = Fn272(m, ah+501272, b+120)
	a = m.M
	D = ai
	goto n
o:
	al = m.G1
	am = Fn272(m, al+501240, b+120)
	a = m.M
	H = am
	goto p
q:
	n = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(b)+172))
	I = *(*int32)(unsafe.Add(a, uint32(b)+168))
	o = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aW = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = aW
	au = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 207
	if au != 2 {
		goto r
	}
	J = n + 501260
s:
	Fn1741(m, b+160, d, J)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ax == 1 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+176))
	az = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+168))
	K = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn1742(m, b+160, l1)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aB == 1 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+168))
	L = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if j != 2 {
		goto a
	}
	if l != 2 {
		goto a
	}
	if o != 2 {
		goto a
	}
	if K != 2 {
		goto a
	}
	if L != -1 {
		goto a
	}
	N = -1
t:
	Fn1743(m, b+80, l1, l2)
	a = m.M
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if aD != 1 {
		goto u
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a0
	goto c
r:
	av = m.G1
	aw = Fn272(m, av+501256, b+120)
	a = m.M
	J = aw
	goto s
a:
	if j == -2 {
		p = B
		q = C
		r = l
		s = E
		t = o
		u = F
		v = G
		w = I
		goto e
	}
	N = j
	goto t
u:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	c = m.Env.Malloc(m, int32(112))
	a = m.M
	if c == 0 {
		goto v
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+85)) = uint8(aE)
	if e&255 == 2 {
		goto w
	}
	O = e
x:
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 46
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	goto j
v:
	Fn2746(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	O = 0
	goto x
}
func Fn1667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, b, k, O, P, Q, q, l, R, e, S, f, n, T, U, V int32
	var r, W, d, X, g, i, Y, h, s, t, Z, aa, ab, ac, u, v int32
	var ad, o, ae, af, ag, j, c, w, x, y, z, A, B, C, D, E int32
	var F, G, H int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, ay, az, aA, p, aB, aC, aD, aE, aF, I, J, K, L int64
	N = m.G0
	b = N - 208
	m.G0 = b
	k = m.G1
	ah = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = ah
	O = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 207
	if O != 2 {
		goto g
	}
	q = k + 505100
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1112(m, b+160, l, q)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if R != 1 {
		goto i
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 208
	return
g:
	P = m.G1
	Q = Fn272(m, P+505096, b+120)
	a = m.M
	q = Q
	goto h
i:
	e = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1426(m, b+160, b+24, l2, l3)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if S != 1 {
		goto j
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto a
	}
k:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
j:
	f = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	n = m.G1
	aq = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = aq
	T = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 207
	if T != 2 {
		goto l
	}
	r = n + 505116
m:
	Fn1112(m, b+160, l, r)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if W != 1 {
		goto n
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = F + -1
	if F != 1 {
		goto c
	}
	Fn1372(m, b+28)
	a = m.M
	goto c
l:
	U = m.G1
	V = Fn272(m, U+505112, b+120)
	a = m.M
	r = V
	goto m
n:
	d = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	Fn1426(m, b+160, b+32, l2, l3)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if X != 1 {
		goto o
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
d:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
o:
	g = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	i = 8
	Fn1427(m, b+16, f+i)
	a = m.M
	az = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	Fn1427(m, b+i, g+i)
	a = m.M
	aA = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	Y = m.G2
	p = base.I64_extend_i32_u(Y+i) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p | base.I64_extend_i32_u(b+80)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p | base.I64_extend_i32_u(b+40)
	h = m.G1
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p | base.I64_extend_i32_u(h+514892)
	Fn214(m, b+120, h+30438, b+160)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+120))
	t = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aB = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = aB
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 207
	if aa != 2 {
		goto p
	}
	u = h + 502348
q:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn971(m, b+160, l, v)
	a = m.M
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+160)))
	if ad != 1 {
		goto r
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aF
s:
	I = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+46)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+54)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+62)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+70)) = L
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if s == 0 {
		goto t
	}
	m.Env.Free(m, t)
	a = m.M
t:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C + -1
	if C != 1 {
		goto d
	}
	Fn1372(m, b+36)
	a = m.M
	goto d
p:
	ab = m.G1
	ac = Fn272(m, ab+502344, b+160)
	a = m.M
	u = ac
	goto q
r:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+161)))
	if l2 == 0 {
		j = o
		goto e
	}
	if o&255 != 2 {
		j = o
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn971(m, b+120, ae, v)
	a = m.M
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if af != 0 {
		goto s
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	j = ag
e:
	c = m.Env.Malloc(m, int32(112))
	a = m.M
	if c == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 57
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	if j&255 == 2 {
		goto v
	}
	x = j
w:
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(x)
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto f
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto a
	}
	goto k
u:
	Fn2746(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	x = w
	goto w
}
func Fn1820(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var af, b, s, ag, ah, ai, v, aj, h, w, c, l, ak, al, am, an int32
	var ao, n, x, ap, y, d, aq, z, A, ar, as, at, au, B, av, C int32
	var o, aw, D, ax, E, i, F, g, G, H, I, p, ay, az, aA, aB int32
	var aC, aD, q, aE, J, K, L, N, r, O, aF, P, e, aG, aH, j int32
	var t, Q, aI, aJ, aK, R, S, u, f, T, U, k, V, W, X, Y int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var a1, Z, a2, a3, a4, a5, a6, a7, a8, a9, aa, ab, ac, ad, ae int64
	af = m.G0
	b = af - 128
	m.G0 = b
	s = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = aL
	ag = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 127
	if ag != 2 {
		goto g
	}
	v = s + 503804
h:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	c = m.Env.PyObject_VectorcallMethod(m, h, b+72, int32(-2147483647), int32(0))
	a = m.M
	if c != 0 {
		goto c
	}
	l = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if l == 0 {
		goto j
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(l)+4))
	am = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[0])))
	if am == 2 {
		goto k
	}
	Fn187(m, b+127)
	a = m.M
k:
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[1])))
	if al == ao {
		goto l
	}
	n = b + 80
	x = 0
	ap = m.G0
	y = 48
	d = ap - y
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(x)
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aq)
	Fn3039(m, d+36, d+47)
	a = m.M
	aM = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = aP
	m.G0 = d + y
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
c:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto d
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if c != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aU = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = a1
	ar = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ar
a:
	m.G0 = b + 128
	return
g:
	ah = m.G1
	ai = Fn272(m, ah+503800, b+72)
	a = m.M
	v = ai
	goto h
l:
	Fn193(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn189(m, b+40)
	a = m.M
	goto c
n:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+87)))
	if at&4 != 0 {
		goto o
	}
	au = m.G16
	B = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < B {
		goto p
	}
	av = m.G16
	*(*int32)(unsafe.Add(a, uint32(av))) = B + 1
p:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 1
q:
	o = m.Env.Malloc(m, int32(8))
	a = m.M
	if o == 0 {
		goto r
	}
	aw = m.G16
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(D)
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax + 526372
s:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	q = b + 12
	a2 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = a4
	aE = *(*int32)(unsafe.Add(a, uint32(q)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aE
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = m.Env.Malloc(m, int32(72))
	a = m.M
	if f == 0 {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < T {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = T + 1
t:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	U = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = a9
	k = m.G1
	aa = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
r:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	r = b + 80
	O = 0
	aF = m.G0
	P = 48
	e = aF - P
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(O)
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(aG)
	Fn3039(m, e+36, e+47)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = a8
	m.G0 = e + P
	aH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aH == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+104))
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if Q == 0 {
		goto w
	}
	m.T0[Q].(func(*base.Module, int32))(m, t)
	a = m.M
w:
	aI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aI == 0 {
		goto b
	}
	m.Env.Free(m, t)
	a = m.M
	goto b
x:
	if Z != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
o:
	E = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if E != 2 {
		goto y
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = F + 1
z:
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = G + 1
A:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	Z = m.Env.PyLong_AsLongLong(m, g)
	a = m.M
	if Z != -1 {
		goto x
	}
	p = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if p == 0 {
		goto b
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[0])))
	if aA == 2 {
		goto B
	}
	Fn187(m, b+127)
	a = m.M
B:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[1])))
	if az != aC {
		goto u
	}
	Fn193(m, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn586(m, b+8, E, 2)
	a = m.M
	goto s
v:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[6])))
	if !(0 < aK) {
		Fn224(m, j)
		a = m.M
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
}
func Fn1826(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64 {
	a := m.M
	var ca, y, cb, cc, B, cd, C, ce, cf, k, D, E, F, G, H, I int64
	var cg, J, b, K, ch, L, N, d, O, P, Q, ci, R, S, cj, T int64
	var U, V, W, X, ck, Y, Z, cl, aa, ab, ac, ad, ae, cm, af, ag int64
	var cn, ah, ai, aj, ak, al, co, am, an, cp, ao, ap, aq, ar, as, cq int64
	var at, au, cr, av, aw, ax, ay, az, aA, aB, aC, aD, q, aE, aF, aG int64
	var aH, cs, aI, e, aJ, ct, aK, aL, i, aM, aN, aO, cu, aP, aQ, cv int64
	var aR, aS, aT, aU, aV, cw, aW, aX, cx, aY, aZ, a0, a1, a2, cy, a3 int64
	var a4, cz, a5, a6, a7, a8, a9, ba, bb, h, cA, bc, l, bd, cB, be int64
	var bf, s, bg, bh, bi, cC, bj, bk, cD, bl, bm, bn, bo, bp, cE, bq int64
	var n, br, cF, bs, bt, t, bu, bv, bw, cG, bx, by, cH, bz, bA, bB int64
	var bC, bD, cI, bE, o, bF, cJ, bG, bH, u, bI, bJ, bK, cK, bL, bM int64
	var cL, bN, bO, bP, bQ, bR, cM, bS, p, bT, cN, bU, bV, v, bW, bX int64
	var cO, bY, bZ, cP, b0, b1, b2, b3, w, x int64
	var c, b4, b5, z, b6, b7, f, b8, b9, A, g, r, j int32
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	y = ca + l2
	if 128 < uint32(l1) {
		cc = *(*int64)(unsafe.Add(a, uint32(l3)+24))
		B = cc + l2
		cd = *(*int64)(unsafe.Add(a, uint32(l3)+16))
		C = cd + l2
		if uint32(l1) <= 256 {
			b6 = l0
			b7 = l1
			aA = l2
			aB = y
			aC = B
			aD = C
		} else {
			ce = *(*int64)(unsafe.Add(a, uint32(l3)+40))
			cf = *(*int64)(unsafe.Add(a, uint32(l3)+32))
			k = *(*int64)(unsafe.Add(a, uint32(l3)))
			c = l0
			b4 = l1
			D = l2
			E = y
			F = B
			G = C
			H = ce + l2
			I = cf + l2
			for {
				cg = *(*int64)(unsafe.Add(a, uint32(c+88)))
				J = cg ^ k
				b = 32
				K = int64(uint64(J) >> (uint(b) % 64))
				ch = *(*int64)(unsafe.Add(a, uint32(c+40)))
				L = ch ^ H
				N = int64(uint64(L) >> (uint(b) % 64))
				d = 4294967295
				O = J & d
				P = L & d
				Q = K*N ^ O*P ^ base.I64_rotl(O*N^K*P, b)
				ci = *(*int64)(unsafe.Add(a, uint32(c+80)))
				R = ci ^ k
				S = int64(uint64(R) >> (uint(b) % 64))
				cj = *(*int64)(unsafe.Add(a, uint32(c+32)))
				T = cj ^ I
				U = int64(uint64(T) >> (uint(b) % 64))
				V = R & d
				W = T & d
				X = S*U ^ V*W ^ base.I64_rotl(V*U^S*W, b)
				ck = *(*int64)(unsafe.Add(a, uint32(c+72)))
				Y = ck ^ k
				Z = int64(uint64(Y) >> (uint(b) % 64))
				cl = *(*int64)(unsafe.Add(a, uint32(c+24)))
				aa = cl ^ F
				ab = int64(uint64(aa) >> (uint(b) % 64))
				ac = Y & d
				ad = aa & d
				ae = Z*ab ^ ac*ad ^ base.I64_rotl(ac*ab^Z*ad, b)
				cm = *(*int64)(unsafe.Add(a, uint32(c+64)))
				af = cm ^ k
				ag = int64(uint64(af) >> (uint(b) % 64))
				cn = *(*int64)(unsafe.Add(a, uint32(c+16)))
				ah = cn ^ G
				ai = int64(uint64(ah) >> (uint(b) % 64))
				aj = af & d
				ak = ah & d
				al = ag*ai ^ aj*ak ^ base.I64_rotl(aj*ai^ag*ak, b)
				co = *(*int64)(unsafe.Add(a, uint32(c+56)))
				am = co ^ k
				an = int64(uint64(am) >> (uint(b) % 64))
				cp = *(*int64)(unsafe.Add(a, uint32(c+8)))
				ao = cp ^ E
				ap = int64(uint64(ao) >> (uint(b) % 64))
				aq = am & d
				ar = ao & d
				as = an*ap ^ aq*ar ^ base.I64_rotl(aq*ap^an*ar, b)
				cq = *(*int64)(unsafe.Add(a, uint32(c+48)))
				at = k ^ cq
				au = int64(uint64(at) >> (uint(b) % 64))
				cr = *(*int64)(unsafe.Add(a, uint32(c)))
				av = cr ^ D
				aw = int64(uint64(av) >> (uint(b) % 64))
				ax = at & d
				ay = av & d
				az = au*aw ^ ax*ay ^ base.I64_rotl(ax*aw^au*ay, b)
				b5 = c + 96
				z = b4 + -96
				if 256 < uint32(z) {
					c = b5
					b4 = z
					D = az
					E = as
					F = ae
					G = al
					H = Q
					I = X
					continue
				}
				break
				break
			}
			b6 = b5
			b7 = z
			aA = X ^ az
			aB = Q ^ as
			aC = ae
			aD = al
		}
		q = *(*int64)(unsafe.Add(a, uint32(l3)))
		f = b6
		b8 = b7
		aE = aA
		aF = aB
		aG = aC
		aH = aD
		for {
			cs = *(*int64)(unsafe.Add(a, uint32(f+56)))
			aI = cs ^ q
			e = 32
			aJ = int64(uint64(aI) >> (uint(e) % 64))
			ct = *(*int64)(unsafe.Add(a, uint32(f+24)))
			aK = ct ^ aG
			aL = int64(uint64(aK) >> (uint(e) % 64))
			i = 4294967295
			aM = aI & i
			aN = aK & i
			aO = aJ*aL ^ aM*aN ^ base.I64_rotl(aM*aL^aJ*aN, e)
			cu = *(*int64)(unsafe.Add(a, uint32(f+48)))
			aP = cu ^ q
			aQ = int64(uint64(aP) >> (uint(e) % 64))
			cv = *(*int64)(unsafe.Add(a, uint32(f+16)))
			aR = cv ^ aH
			aS = int64(uint64(aR) >> (uint(e) % 64))
			aT = aP & i
			aU = aR & i
			aV = aQ*aS ^ aT*aU ^ base.I64_rotl(aT*aS^aQ*aU, e)
			cw = *(*int64)(unsafe.Add(a, uint32(f+40)))
			aW = cw ^ q
			aX = int64(uint64(aW) >> (uint(e) % 64))
			cx = *(*int64)(unsafe.Add(a, uint32(f+8)))
			aY = cx ^ aF
			aZ = int64(uint64(aY) >> (uint(e) % 64))
			a0 = aW & i
			a1 = aY & i
			a2 = aX*aZ ^ a0*a1 ^ base.I64_rotl(a0*aZ^aX*a1, e)
			cy = *(*int64)(unsafe.Add(a, uint32(f+32)))
			a3 = q ^ cy
			a4 = int64(uint64(a3) >> (uint(e) % 64))
			cz = *(*int64)(unsafe.Add(a, uint32(f)))
			a5 = cz ^ aE
			a6 = int64(uint64(a5) >> (uint(e) % 64))
			a7 = a3 & i
			a8 = a5 & i
			a9 = a4*a6 ^ a7*a8 ^ base.I64_rotl(a7*a6^a4*a8, e)
			b9 = f + 64
			A = b8 + -64
			if 128 < uint32(A) {
				f = b9
				b8 = A
				aE = a9
				aF = a2
				aG = aO
				aH = aV
				continue
			}
			break
			break
		}
		g = b9
		r = A
		ba = aV ^ a9
		bb = aO ^ a2
		h = q
	} else {
		cb = *(*int64)(unsafe.Add(a, uint32(l3)))
		g = l0
		r = l1
		ba = l2
		bb = y
		h = cb
	}
	j = g + r
	cA = *(*int64)(unsafe.Add(a, uint32(j+-8)))
	bc = cA ^ h
	l = 32
	bd = int64(uint64(bc) >> (uint(l) % 64))
	cB = *(*int64)(unsafe.Add(a, uint32(g)+8))
	be = cB ^ bb
	bf = int64(uint64(be) >> (uint(l) % 64))
	s = 4294967295
	bg = bc & s
	bh = be & s
	bi = bd*bf ^ bg*bh ^ base.I64_rotl(bg*bf^bd*bh, l)
	cC = *(*int64)(unsafe.Add(a, uint32(j+-16)))
	bj = h ^ cC
	bk = int64(uint64(bj) >> (uint(l) % 64))
	cD = *(*int64)(unsafe.Add(a, uint32(g)))
	bl = cD ^ ba
	bm = int64(uint64(bl) >> (uint(l) % 64))
	bn = bj & s
	bo = bl & s
	bp = bk*bm ^ bn*bo ^ base.I64_rotl(bn*bm^bk*bo, l)
	if uint32(r) <= 31 {
		w = bp
		x = bi
	} else {
		cE = *(*int64)(unsafe.Add(a, uint32(j+-24)))
		bq = cE ^ h
		n = 32
		br = int64(uint64(bq) >> (uint(n) % 64))
		cF = *(*int64)(unsafe.Add(a, uint32(g)+24))
		bs = cF ^ bi
		bt = int64(uint64(bs) >> (uint(n) % 64))
		t = 4294967295
		bu = bq & t
		bv = bs & t
		bw = br*bt ^ bu*bv ^ base.I64_rotl(bu*bt^br*bv, n)
		cG = *(*int64)(unsafe.Add(a, uint32(j+-32)))
		bx = cG ^ h
		by = int64(uint64(bx) >> (uint(n) % 64))
		cH = *(*int64)(unsafe.Add(a, uint32(g)+16))
		bz = cH ^ bp
		bA = int64(uint64(bz) >> (uint(n) % 64))
		bB = bx & t
		bC = bz & t
		bD = by*bA ^ bB*bC ^ base.I64_rotl(bB*bA^by*bC, n)
		if uint32(r) < 64 {
			w = bD
			x = bw
		} else {
			cI = *(*int64)(unsafe.Add(a, uint32(j+-40)))
			bE = cI ^ h
			o = 32
			bF = int64(uint64(bE) >> (uint(o) % 64))
			cJ = *(*int64)(unsafe.Add(a, uint32(g)+40))
			bG = cJ ^ bw
			bH = int64(uint64(bG) >> (uint(o) % 64))
			u = 4294967295
			bI = bE & u
			bJ = bG & u
			bK = bF*bH ^ bI*bJ ^ base.I64_rotl(bI*bH^bF*bJ, o)
			cK = *(*int64)(unsafe.Add(a, uint32(j+-48)))
			bL = cK ^ h
			bM = int64(uint64(bL) >> (uint(o) % 64))
			cL = *(*int64)(unsafe.Add(a, uint32(g)+32))
			bN = cL ^ bD
			bO = int64(uint64(bN) >> (uint(o) % 64))
			bP = bL & u
			bQ = bN & u
			bR = bM*bO ^ bP*bQ ^ base.I64_rotl(bP*bO^bM*bQ, o)
			if uint32(r) < 96 {
				w = bR
				x = bK
			} else {
				cM = *(*int64)(unsafe.Add(a, uint32(j+-56)))
				bS = cM ^ h
				p = 32
				bT = int64(uint64(bS) >> (uint(p) % 64))
				cN = *(*int64)(unsafe.Add(a, uint32(g)+56))
				bU = cN ^ bK
				bV = int64(uint64(bU) >> (uint(p) % 64))
				v = 4294967295
				bW = bS & v
				bX = bU & v
				cO = *(*int64)(unsafe.Add(a, uint32(j+-64)))
				bY = cO ^ h
				bZ = int64(uint64(bY) >> (uint(p) % 64))
				cP = *(*int64)(unsafe.Add(a, uint32(g)+48))
				b0 = cP ^ bR
				b1 = int64(uint64(b0) >> (uint(p) % 64))
				b2 = bY & v
				b3 = b0 & v
				w = bZ*b1 ^ b2*b3 ^ base.I64_rotl(b2*b1^bZ*b3, p)
				x = bT*bV ^ bW*bX ^ base.I64_rotl(bW*bV^bT*bX, p)
			}
		}
	}
	return w ^ x
}
func Fn1871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, e, O, p, b, q, r, P, Q, R, S, s, T, U, V, W int32
	var X, Y, Z, aa, ab, t, u, ac, d, ad, ae, af, ag, ah, v, ai int32
	var aj, j, ak, c, al, am, n, w, an, o, x, k, ao, h, ap, y int32
	var z, aq, A, ar, as, at, au, av, aw, ax, B, C, ay, g, az, aA int32
	var aB, aC, aD, D, E, f, aE, i, l, F, aF, aG, aH, aI, aJ, G int32
	var aK, aL, aM, aN, aO, aP int32
	var H, I, J, K, aQ, aR, aS, aT, aU, aV, aW, aX, L, aY, aZ, a0 int64
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int64
	N = m.G0
	e = N - 32
	m.G0 = e
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	if O != 0 {
		goto g
	}
	p = 20
h:
	b = l1
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 2 < q {
		goto i
	}
	r = 44
j:
	switch r {
	default:
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	case 16:
		goto z
	case 17:
		goto A
	case 18:
		goto B
	case 19:
		goto C
	case 20:
		goto D
	case 21:
		goto E
	case 22:
		goto F
	case 23:
		goto G
	case 24:
		goto H
	case 25:
		goto I
	case 26:
		goto J
	case 27:
		goto K
	case 28:
		goto L
	case 29:
		goto M
	case 30:
		goto N
	case 31:
		goto O
	case 32:
		goto P
	case 33:
		goto Q
	case 34:
		goto R
	case 35:
		goto S
	case 36:
		goto T
	case 37:
		goto U
	case 38:
		goto V
	case 39:
		goto W
	case 40:
		goto X
	case 41:
		goto Y
	case 42:
		goto Z
	case 43:
		goto aa
	case 44:
		goto ab
	case 45:
		goto ac
	case 46:
		goto ad
	case 47:
		goto ae
	case 48:
		goto af
	case 49:
		goto ag
	case 50:
		goto ah
	case 51:
		goto ai
	case 52:
		goto aj
	case 53:
		goto ak
	case 54:
		goto al
	case 55:
		goto am
	case 56:
		goto an
	case 57:
		goto ao
	case 58:
		goto ap
	case 59:
		goto aq
	case 60:
		goto ar
	case 61:
		goto as
	case 62:
		goto at
	case 63:
		goto au
	case 64:
		goto av
	}
	Fn2180(m, l0, b+4, l2, l3)
	a = m.M
a:
	m.G0 = e + 32
	return
g:
	p = 16
	goto h
av:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+60))
	b = aP + 8
	goto e
au:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	Fn2179(m, l0, aN, l2, l3)
	a = m.M
	goto a
at:
	aM = *(*int32)(unsafe.Add(a, uint32(b+p)))
	b = aM + 8
	goto e
as:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l2
	D = b + 4
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = e + 31
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e + 8
	E = e + 12
	f = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if f == -1 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	i = aE
aw:
	if i == 0 {
		goto c
	}
	if i <= -1 {
		goto ax
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == i {
		goto ay
	}
	F = l
az:
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if l != i {
		i = l
		goto aw
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if aF != 3 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(E)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Fn1871(m, l0, aG+8, aI, aJ)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = G + -1
	if G != 1 {
		goto aA
	}
	Fn1376(m, f)
	a = m.M
aA:
	goto a
ar:
	Fn2177(m, l0, b+4, l2, l3)
	a = m.M
	goto a
aq:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2176(m, l0, aC, l2, l3)
	a = m.M
	goto a
ap:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2175(m, l0, aB, l2, l3)
	a = m.M
	goto a
ao:
	Fn2174(m, l0, b+4, l2, l3)
	a = m.M
	goto a
an:
	B = 8
	C = b + B
	ay = m.G0
	g = ay - 48
	m.G0 = g
	az = *(*int32)(unsafe.Add(a, uint32(C)+40))
	Fn1871(m, l0, az+B, l2, l3)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aA == -1 {
		goto aB
	}
	Fn2229(m, g+8, C, l2)
	a = m.M
	Fn1259(m, l0)
	a = m.M
	bb = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bf
aB:
	m.G0 = g + 48
	goto a
am:
	Fn2172(m, l0, b+4, l2, l3)
	a = m.M
	goto a
al:
	k = b + 4
	ao = m.G0
	h = ao - 48
	m.G0 = h
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(k)+20)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if y == 2 {
		goto aC
	}
	z = y
aD:
	if z&1 != 0 {
		goto aE
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if aq == 255 {
		goto d
	}
	A = 8
	ar = *(*int32)(unsafe.Add(a, uint32(k)+16))
	Fn1871(m, h+A, ar+A, l2, l3)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if as != -1 {
		goto aF
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
f:
	m.G0 = h + 48
	goto a
ak:
	Fn2170(m, l0, b+4, l2, l3)
	a = m.M
	goto a
aj:
	j = b + 4
	ak = m.G0
	c = ak - 128
	m.G0 = c
	al = *(*int32)(unsafe.Add(a, uint32(j)+20))
	Fn1871(m, l0, al+8, l2, l3)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if am == -1 {
		goto b
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aX
	L = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = L
	if base.I32_wrap_i64(L) != 3 {
		goto aG
	}
	Fn2078(m, c+88, j, 0, l0, l3)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)+92))
	w = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if w == -1 {
		goto aH
	}
	aY = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	Fn1259(m, c+8)
	a = m.M
b:
	m.G0 = c + 128
	goto a
ai:
	Fn2168(m, l0, b+4, l2, l3)
	a = m.M
	goto a
ah:
	Fn2167(m, l0, b+4, l2, l3)
	a = m.M
	goto a
ag:
	Fn2166(m, l0, l2, l3)
	a = m.M
	goto a
af:
	Fn2165(m, l0, l2)
	a = m.M
	goto a
ae:
	Fn2164(m, l0, l2)
	a = m.M
	goto a
ad:
	Fn2163(m, l0, b+4, l2, l3)
	a = m.M
	goto a
ac:
	Fn2162(m, l0, b+4, l2, l3)
	a = m.M
	goto a
ab:
	Fn2161(m, l0, b, l2, l3)
	a = m.M
	goto a
aa:
	Fn2160(m, l0, b+4, l2, l3)
	a = m.M
	goto a
Z:
	Fn2159(m, l0, b+4, l2, l3)
	a = m.M
	goto a
Y:
	Fn2158(m, l0, b+4, l2, l3)
	a = m.M
	goto a
X:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	Fn2157(m, l0, ai, aj, l2, l3)
	a = m.M
	goto a
W:
	ac = m.G0
	d = ac - 80
	m.G0 = d
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if ad != 2 {
		goto aI
	}
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(ae)
aI:
	Fn2185(m, d+40, l2)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if af == 0 {
		goto aJ
	}
	H = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = K
	aQ = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aQ
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = J
	aR = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aR
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = I
	aS = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aS
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = H
	aT = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aT
	ag = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ag
	v = 1
aK:
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = d + 80
	goto a
V:
	Fn2155(m, l0, b+4, l2, l3)
	a = m.M
	goto a
U:
	Fn2154(m, l0, b+4, l2, l3)
	a = m.M
	goto a
T:
	Fn2153(m, l0, b+4, l2, l3)
	a = m.M
	goto a
S:
	Fn2152(m, l0, b+4, l2, l3)
	a = m.M
	goto a
R:
	Fn2151(m, l0, l2)
	a = m.M
	goto a
Q:
	Fn2150(m, l0, b+4, l2, l3)
	a = m.M
	goto a
P:
	Fn2149(m, l0, b+4, l2)
	a = m.M
	goto a
O:
	Fn2148(m, l0, b+4, l2, l3)
	a = m.M
	goto a
N:
	Fn2147(m, l0, b+4, l2, l3)
	a = m.M
	goto a
M:
	Fn2146(m, l0, b+4, l2, l3)
	a = m.M
	goto a
L:
	u = b + 4
	Fn2145(m, l0, u, u, l2, l3)
	a = m.M
	goto a
K:
	t = b + 4
	Fn2144(m, l0, t, t, l2, l3)
	a = m.M
	goto a
J:
	Fn2143(m, l0, l2)
	a = m.M
	goto a
I:
	Fn2142(m, l0, b+4, l2, l3)
	a = m.M
	goto a
H:
	Fn2141(m, l0, b+4, l2, l3)
	a = m.M
	goto a
G:
	Fn2140(m, l0, b+4, l2, l3)
	a = m.M
	goto a
F:
	Fn2139(m, l0, b+4, l2, l3)
	a = m.M
	goto a
E:
	Fn2138(m, l0, b+4, l2, l3)
	a = m.M
	goto a
D:
	Fn2137(m, l0, b+4, l2, l3)
	a = m.M
	goto a
C:
	Fn2136(m, l0, b+4, l2, l3)
	a = m.M
	goto a
B:
	Fn2135(m, l0, b+4, l2, l3)
	a = m.M
	goto a
A:
	Fn2134(m, l0, b+4, l2, l3)
	a = m.M
	goto a
z:
	Fn2133(m, l0, b+8, l2, l3)
	a = m.M
	goto a
y:
	Fn2132(m, l0, b+8, l2, l3)
	a = m.M
	goto a
x:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	Fn2131(m, l0, aa, ab, l2, l3)
	a = m.M
	goto a
w:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	Fn2130(m, l0, Z, l2, l3)
	a = m.M
	goto a
v:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2129(m, l0, Y, l2, l3)
	a = m.M
	goto a
u:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	Fn2128(m, l0, X, l2, l3)
	a = m.M
	goto a
t:
	Fn2127(m, l0, b+4, l2, l3)
	a = m.M
	goto a
s:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	Fn2126(m, l0, V, W, l2, l3)
	a = m.M
	goto a
r:
	Fn2125(m, l0, b+4, l2, l3)
	a = m.M
	goto a
q:
	Fn2124(m, l0, b+4, l2, l3)
	a = m.M
	goto a
p:
	Fn2123(m, l0, b+4, l2, l3)
	a = m.M
	goto a
o:
	Fn2122(m, l0, b+8, l2, l3)
	a = m.M
	goto a
n:
	Fn2121(m, l0, b+4, l2, l3)
	a = m.M
	goto a
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Q == -2147483648 {
		goto aL
	}
	R = *(*int32)(unsafe.Add(a, uint32(b+4)+12))
	Fn1871(m, l0, R+8, l2, l3)
	a = m.M
aM:
	goto a
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2119(m, l0, P, l2, l3)
	a = m.M
	goto a
k:
	Fn2118(m, l0, b+8, l2, l3)
	a = m.M
	goto a
i:
	r = q + -3
	goto j
aL:
	S = m.G15
	s = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741824 <= s {
		goto aN
	}
	T = m.G15
	*(*int32)(unsafe.Add(a, uint32(T))) = s + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	U = m.G15
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	goto aM
aJ:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ah
	v = -1
	goto aK
aG:
	a2 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = a6
	an = int32(*(*uint8)(unsafe.Add(a, uint32(j)+30)))
	switch an {
	default:
		goto b
	case 1:
		goto aO
	case 2:
		goto aP
	}
aH:
	if n == 0 {
		goto b
	}
	Fn1259(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	goto b
aO:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	Fn1259(m, c+48)
	a = m.M
	goto b
aP:
	Fn2078(m, c+88, j, 0, l0, l3)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)+92))
	x = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if x != -1 {
		a7 = *(*int64)(unsafe.Add(a, uint32(c)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a7
		a8 = *(*int64)(unsafe.Add(a, uint32(c)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a8
		a9 = *(*int64)(unsafe.Add(a, uint32(c)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a9
		ba = *(*int64)(unsafe.Add(a, uint32(c)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
		*(*int32)(unsafe.Add(a, uint32(l0))) = x
		Fn1259(m, c+48)
		a = m.M
		goto b
	}
	if o == 0 {
		goto b
	}
	Fn1259(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	goto b
d:
	ax = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn1871(m, l0, ax+8, l2, l3)
	a = m.M
	goto f
aE:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+16))
	Fn1871(m, l0, aw+8, l2, l3)
	a = m.M
	goto f
aC:
	z = ap
	goto aD
aF:
	Fn1259(m, h+8)
	a = m.M
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 253 < uint32((au+-1)&255) {
		goto d
	}
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(av)
	goto d
c:
	aL = m.G1
	Fn247(m, aL+494464)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	aK = m.G1
	Fn549(m, aK+501984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	F = i + 1
	goto az
}
func Fn1944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aa, ab, b, w, j, ac, ad, ae, af, ag, k, x, ah, y, c, ai int32
	var l, f, z, A, i, r, B, C, n, aj, ak, al, am, an, o, D int32
	var ao, E, d, ap, s, aq, g, F, G, ar, H, p, I, as, J, K int32
	var at, au, av, t, u, v, L, N, O, P, Q, aw, R, ax, ay, S int32
	var h, q, az, aA, aB, T, aC, aD, aE, aF, e, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, U, V, W, X, Y, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, Z, a0, a1, a2, a3, a4, a5, a6, a7 int64
	var a8, a9, ba, bb, bc, bd int64
	aa = 0
	ab = m.G0
	b = ab - 592
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(aa)
	w = m.Env.PyObject_GetIter(m, l2)
	a = m.M
	if w != 0 {
		goto c
	}
	j = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if j == 0 {
		goto d
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[0])))
	if ae == 2 {
		goto e
	}
	Fn187(m, b+591)
	a = m.M
e:
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[1])))
	if ad == ag {
		goto f
	}
	k = b + 280
	x = 0
	ah = m.G0
	y = 48
	c = ah - y
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(x)
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ai)
	Fn3039(m, c+36, c+47)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = aL
	m.G0 = c + y
g:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 1
	l = b + 280
	aM = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aP
	Fn437(m, b+504)
	a = m.M
	f = m.Env.Malloc(m, int32(72))
	a = m.M
	if f == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < z {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = z + 1
i:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	A = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aQ
	i = m.G1
	U = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	r = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	aR = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
a:
	m.G0 = b + 592
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aH = m.G1
	Fn225(m, b+512, aH+40707, 17)
	a = m.M
	goto b
k:
	Fn193(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn193(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = w
	Fn437(m, b+504)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < B {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = B + 1
l:
	C = m.Env.PyObject_GetIter(m, l2)
	a = m.M
	if C != 0 {
		goto m
	}
	n = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if n == 0 {
		goto n
	}
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(n)+4))
	al = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[0])))
	if al == 2 {
		goto o
	}
	Fn187(m, b+591)
	a = m.M
o:
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[1])))
	if ak == an {
		goto k
	}
	o = b + 552
	D = 0
	ao = m.G0
	E = 48
	d = ao - E
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(D)
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(ap)
	Fn3039(m, d+36, d+47)
	a = m.M
	aS = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = aV
	m.G0 = d + E
p:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aZ
	s = m.G1
	aq = m.G0
	g = aq - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 475794
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s + 492608
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 272
	F = m.G2
	Z = 32
	G = 8
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(F+28)<<(uint(Z)%64) | base.I64_extend_i32_u(g+G)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(F+G)<<(uint(Z)%64) | base.I64_extend_i32_u(g)
	ar = m.G1
	Fn217(m, ar+3518, g+16, s+517276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn189(m, b+280)
	a = m.M
	goto g
m:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	Fn2079(m, b+24, b+12)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if p == H {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = I + 1
	if I < 0 {
		goto b
	}
	as = m.G1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
	Fn2040(m, b+40, as+40707, 17, p, l3, J, K)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+40))
	t = at
	u = J
	v = K
r:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = L
	Q = b + 40 | 4
	base.MemoryCopy(m, b+292, Q, int32(196))
	*(*uint8)(unsafe.Add(a, uint32(b)+501)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(b)+500)) = uint8(u)
	aw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = aw
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a0
	R = m.G1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[35]))))
	if ax != 3 {
		goto s
	}
	T = R + 509904
t:
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	aD = m.G8
	Fn222(m, b+504, aD, aC)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if aE == 0 {
		goto u
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a4
	Fn2081(m, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bc
	aF = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aF
	goto a
n:
	Fn189(m, b+552)
	a = m.M
	goto p
q:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	t = 2
	u = av
	v = au
	goto r
s:
	ay = m.G0
	S = 16
	h = ay - S
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q + 511724
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q + 67804
	az = m.G2
	Fn196(m, b+504, q+509864, az+299, q+40707, 17, h+4)
	a = m.M
	m.G0 = h + S
	aA = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if aA != 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+508))
	T = aB
	goto t
u:
	e = *(*int32)(unsafe.Add(a, uint32(b)+508))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	base.MemoryCopy(m, e+28, Q, int32(196))
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+237)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(e)+236)) = uint8(u)
	aG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+232)) = aG
	bd = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+224)) = bd
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto a
}
func Fn2007(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aF, b, aG, aH, aI, s, aJ, aK, aL, t, z, p, J, aM, K, aN int32
	var L, B, h, l, u, aO, N, C, aP, O, aQ, c, d, o, P, aR int32
	var aS, aT, aU, Q, i, j, k, q, R, S, D, T, U, V, W, X int32
	var Y, Z, aV, aa, ab, ac, ad, E, n, ae, aW, aX, aY, aZ, A, v int32
	var a0, a1, a2, F, G, a3, a4, a5, a6, a7, a8, a9, ba, bb, e, af int32
	var ag, w, ah, bc, r, H, ai, bd, be, bf, aj, ak, f, al, am, x int32
	var g, an, ao, y int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, ap, aq, ar, as, at, bp, au int64
	var av, aw, ax, ay, bq, az, aA, aB, aC, aD int64
	var aE, br, I, bs float64
	aF = m.G0
	b = aF - 112
	m.G0 = b
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = m.G20
	if aG == aH {
		goto n
	}
	aI = m.G20
	s = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < s {
		goto g
	}
	aJ = m.G20
	*(*int32)(unsafe.Add(a, uint32(aJ))) = s + 1
	if s == 1073741823 {
		goto g
	}
	aK = m.G20
	*(*int32)(unsafe.Add(a, uint32(aK))) = s
	if s != 0 {
		goto g
	}
	aL = m.G20
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
g:
	if l2 != 0 {
		goto o
	}
	t = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	Fn1796(m, b+8, l1, b+64)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if J == -1 {
		goto p
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aM
	bl = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
c:
	m.G0 = b + 112
	return
h:
	g = m.Env.Malloc(m, int32(72))
	a = m.M
	if g == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < an {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = an + 1
r:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l1
	ao = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	bq = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bq
	y = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto c
l:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bc == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	H = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if H == 0 {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if ai == 0 {
		goto t
	}
	m.T0[ai].(func(*base.Module, int32))(m, H)
	a = m.M
t:
	bd = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bd == 0 {
		goto d
	}
	m.Env.Free(m, H)
	a = m.M
d:
	f = m.Env.Malloc(m, int32(72))
	a = m.M
	if f == 0 {
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < al {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = al + 1
v:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	am = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	bp = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bp
	x = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto c
m:
	bs = *(*float64)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = bs
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
w:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bb = m.G18
	if ba == bb {
		goto x
	}
	ah = 1
	goto m
y:
	Fn349(m, b+8, l1)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a7 != 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = m.G18
	ah = base.B2i32(a8 != a9)
	goto m
o:
	Fn349(m, b+8, l1)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a6 == 0 {
		goto w
	}
	goto l
p:
	if p == 0 {
		goto y
	}
	L = 0
	B = p + z
	if z != 0 {
		goto z
	}
	i = p
	j = L
	k = 0
a:
	if i == B {
		A = j
		v = k
		goto i
	}
	q = B
A:
	R = -1
	S = q + R
	D = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	if R < D {
		E = S
		n = D
		goto B
	}
	T = q + -2
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	V = base.I32_extend8_s(U)
	if V < -64 {
		goto C
	}
	ac = T
	ad = U & 31
D:
	E = ac
	n = ad<<6 | D&63
B:
	if uint32(n+-9) < 5 {
		goto e
	}
	if n == 32 {
		goto e
	}
	if uint32(n) < 133 {
		goto b
	}
	ae = int32(uint32(n) >> 8)
	switch ae + -22 {
	case 0:
		goto E
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto b
	case 10:
		goto F
	case 26:
		goto G
	default:
	}
	if ae != 0 {
		goto b
	}
	aY = m.G1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY+462138+n&255))))
	if aZ&1 == 0 {
		goto b
	}
e:
	if i != E {
		q = E
		goto A
	}
	A = j
	v = k
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A - v
	*(*int32)(unsafe.Add(a, uint32(b))) = p + v
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2255(m, b+8, a0, a1)
	a = m.M
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a2 != 1 {
		goto H
	}
	Fn1823(m, b+52, p, z)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if F == -1 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn2255(m, b+64, G, a3)
	a = m.M
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if a4 == 0 {
		goto I
	}
	if F == 0 {
		goto h
	}
	m.Env.Free(m, G)
	a = m.M
	goto h
n:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < K {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = K + 1
J:
	aN = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
z:
	h = p
	l = L
K:
	u = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if u <= -1 {
		goto L
	}
	c = h + 1
	d = u & 255
j:
	o = c - h + l
	if uint32(d+-9) < 5 {
		goto f
	}
	if d == 32 {
		goto f
	}
	if uint32(d) < 133 {
		i = c
		j = o
		k = l
		goto a
	}
	P = int32(uint32(d) >> 8)
	switch P + -22 {
	case 0:
		goto M
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		i = c
		j = o
		k = l
		goto a
	case 10:
		goto N
	case 26:
		goto O
	default:
	}
	if P != 0 {
		i = c
		j = o
		k = l
		goto a
	}
	aR = m.G1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR+462138+d&255))))
	if aS&1 == 0 {
		i = c
		j = o
		k = l
		goto a
	}
f:
	if c != B {
		h = c
		l = o
		goto K
	}
	Q = 0
	A = Q
	v = Q
	goto i
L:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	N = aO & 63
	C = u & 31
	if !(4294967263 < uint32(u)) {
		c = h + 2
		d = C<<6 | N
		goto j
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	O = N<<6 | aP&63
	if !(4294967280 <= uint32(u)) {
		c = h + 3
		d = O | C<<12
		goto j
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	c = h + 4
	d = O<<6 | aQ&63 | C<<18&1835008
	goto j
N:
	aT = m.G1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT+462138+d&255))))
	if aU&2 == 0 {
		i = c
		j = o
		k = l
		goto a
	}
	goto f
O:
	if d != 12288 {
		i = c
		j = o
		k = l
		goto a
	}
	goto f
M:
	if d != 5760 {
		i = c
		j = o
		k = l
		goto a
	}
	goto f
P:
	A = j - i + q
	v = k
	goto i
C:
	W = q + -3
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	Y = base.I32_extend8_s(X)
	if Y < -64 {
		goto Q
	}
	aa = W
	ab = X & 15
R:
	ac = aa
	ad = ab<<6 | V&63
	goto D
Q:
	Z = q + -4
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aa = Z
	ab = aV&7<<6 | Y&63
	goto R
b:
	goto P
F:
	aW = m.G1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW+462138+n&255))))
	if aX&2 != 0 {
		goto e
	}
	goto b
G:
	if n == 12288 {
		goto e
	}
	goto b
E:
	if n == 5760 {
		goto e
	}
	goto b
k:
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
H:
	br = *(*float64)(unsafe.Add(a, uint32(b)+16))
	I = br
	goto k
I:
	aE = *(*float64)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		I = aE
		goto k
	}
	m.Env.Free(m, G)
	a = m.M
	I = aE
	goto k
x:
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto S
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < af {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = af + 1
T:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	ag = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	bo = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bo
	w = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = as
	at = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto c
S:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[6])))
	if !(0 < bf) {
		Fn224(m, r)
		a = m.M
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto d
u:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2106(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, Z, b, v, aa, ab, y, ac, ad, j, f, o, ae, af, ag, ah int32
	var ai, p, z, aj, A, c, ak, al, B, C, am, k, h, q, an, ao int32
	var ap, aq, ar, r, D, as, E, d, at, au, F, G, H, I, av, l int32
	var s, t, aw, ax, ay, az, aA, u, J, aB, K, e, aC, aD, L, N int32
	var O, P, Q, R, g, aE, i, w, S, aF, aG, aH, T, U, V, aI int32
	var n, aJ, aK, W, X, aL, Y int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int64
	var bi, bj, bk, bl, bm, bn, bo, bp, bq int64
	x = 0
	Z = m.G0
	b = Z - 176
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x
	aa = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(v)+8))
	m.Env.PyEval_RestoreThread(m, ab)
	a = m.M
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6]))) = aa
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[9]))))
	if ac == x {
		goto l
	}
	Fn186(m)
	a = m.M
l:
	ad = m.G1
	j = m.Env.PyUnicode_FromStringAndSize(m, ad+42969, int32(4))
	a = m.M
	if j == 0 {
		goto m
	}
	f = m.Env.PyImport_Import(m, j)
	a = m.M
	if f != 0 {
		goto d
	}
	o = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if o == 0 {
		goto n
	}
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[0])))
	if ag == 2 {
		goto o
	}
	Fn187(m, b+175)
	a = m.M
o:
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[1])))
	if af == ai {
		goto p
	}
	p = b + 136
	z = 0
	aj = m.G0
	A = 48
	c = aj - A
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(z)
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ak)
	Fn3039(m, c+36, c+47)
	a = m.M
	aM = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = aP
	m.G0 = c + A
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
d:
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	if f != 0 {
		goto q
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bm = *(*int64)(unsafe.Add(a, uint32(g)))
	if bm == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if aE == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+32))
	w = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if w == 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if S == 0 {
		goto s
	}
	m.T0[S].(func(*base.Module, int32))(m, w)
	a = m.M
s:
	aF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aF == 0 {
		goto a
	}
	m.Env.Free(m, w)
	a = m.M
a:
	*(*int64)(unsafe.Add(a, uint32(g))) = 1
	bn = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bq
	Y = 0
t:
	m.G0 = b + 176
	return Y
p:
	Fn193(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn189(m, b+32)
	a = m.M
	goto d
m:
	al = m.G1
	Fn167(m, al+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(V)))
	n = *(*int32)(unsafe.Add(a, uint32(aI)))
	if n == 0 {
		goto c
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[6])))
	if 0 < aK {
		goto v
	}
	Fn224(m, n)
	a = m.M
c:
	aL = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = s
	Y = 1
	goto t
q:
	am = m.G1
	k = m.Env.PyUnicode_FromStringAndSize(m, am+42973, int32(8))
	a = m.M
	if k == 0 {
		goto w
	}
	h = m.Env.PyObject_GetAttr(m, f, k)
	a = m.M
	if h != 0 {
		goto f
	}
	q = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if q == 0 {
		goto x
	}
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[0])))
	if ap == 2 {
		goto y
	}
	Fn187(m, b+175)
	a = m.M
y:
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[1])))
	if ao == ar {
		goto z
	}
	r = b + 136
	D = 0
	as = m.G0
	E = 48
	d = as - E
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(D)
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(at)
	Fn3039(m, d+36, d+47)
	a = m.M
	aY = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = a1
	m.G0 = d + E
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
f:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto g
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if h != 0 {
		goto A
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = a9
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
z:
	Fn193(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn189(m, b+64)
	a = m.M
	goto f
w:
	au = m.G1
	Fn167(m, au+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	av = m.G1
	l = m.Env.PyUnicode_FromStringAndSize(m, av+330555, int32(7))
	a = m.M
	if l == 0 {
		goto B
	}
	s = m.Env.PyObject_GetItem(m, h, l)
	a = m.M
	if s != 0 {
		goto h
	}
	t = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if t == 0 {
		goto C
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[0])))
	if ay == 2 {
		goto D
	}
	Fn187(m, b+175)
	a = m.M
D:
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[1])))
	if ax == aA {
		goto E
	}
	u = b + 136
	J = 0
	aB = m.G0
	K = 48
	e = aB - K
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(J)
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(aC)
	Fn3039(m, e+36, e+47)
	a = m.M
	ba = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(u))) = bd
	m.G0 = e + K
	be = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bh
h:
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto i
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if s != 0 {
		goto F
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = bl
F:
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if s != 0 {
		goto u
	}
	goto b
E:
	Fn193(m, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn189(m, b+96)
	a = m.M
	goto h
B:
	aD = m.G1
	Fn167(m, aD+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[6])))
	if !(0 < aH) {
		Fn224(m, i)
		a = m.M
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
v:
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
}
func Fn2136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, b, U, j, s, t, d, u, V, W, k, f, v, c, e, X int32
	var Y, l, Z, aa, w, x, n, ab, ac, y, z, o, ad, ae, g, A int32
	var af, ag, ah, h, B, ai, aj, p, C, D, E, q, F, ak, i, al int32
	var G, H, I, am, an, J, ao, ap, aq, r, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	var aI, K, L, N, O, aJ, aK, aL, aM, P, Q, R, S, aN, aO, aP int64
	var aQ, aR, aS, aT, aU int64
	T = m.G0
	b = T - 256
	m.G0 = b
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	if U == -2147483642 {
		goto e
	}
	j = m.Env.Malloc(m, int32(72))
	a = m.M
	if j == 0 {
		goto f
	}
	s = b + 56
	Fn2181(m, s, l2)
	a = m.M
	t = b + 184
	Fn2182(m, t, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = -1
	d = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = as
	at = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = at
	au = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = au
	av = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aw
	base.MemoryCopy(m, j, t, int32(72))
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
a:
	m.G0 = b + 256
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(k+16)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if v != 0 {
		goto g
	}
	c = b + 32
	e = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = X + 42384
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	Y = *(*int32)(unsafe.Add(a, uint32(k+12)))
	Fn2208(m, b+8, Y, f, b+184)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if ay != 1 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Z
	az = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	goto a
i:
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(W)
	goto c
f:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if V == 2 {
		goto i
	}
	goto c
j:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn194(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	r = b + 160
	aR = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aU
	ar = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ar
	goto a
d:
	ad = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	aI = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ae == 0 {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(g) < uint32(A) {
		goto n
	}
m:
	af = m.G1
	Fn364(m, b+184, b+96, af+494256)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if ag == 0 {
		goto o
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = O
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = N
	aK = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = L
	aL = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = K
	aM = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aM
	ah = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ah
	goto a
g:
	w = b + 144
	x = 4
	n = w | x
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	*(*uint8)(unsafe.Add(a, uint32(b)+220)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = v + 8
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ac + 42384
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f
	y = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn2209(m, w, b+184, y, y+f<<(uint(x)%32))
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if z != -1 {
		goto l
	}
	o = n
	goto d
h:
	if l == -1 {
		o = e
		goto d
	}
	aD = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aG
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	goto a
o:
	an = *(*int32)(unsafe.Add(a, uint32(b)+188))
	J = 1
	Fn409(m, b+56, an, 0, J)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ao != J {
		goto p
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = S
	aN = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = R
	aO = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = Q
	aP = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = P
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aQ
	ap = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ap
	goto a
n:
	h = m.Env.Malloc(m, int32(5))
	a = m.M
	if h == 0 {
		goto k
	}
	B = m.G1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[56]))))
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	p = m.Env.Malloc(m, int32(72))
	a = m.M
	if p == 0 {
		goto j
	}
	C = b + 56
	Fn2181(m, C, l2)
	a = m.M
	D = b + 184
	Fn2182(m, D, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 23622320153
	base.MemoryCopy(m, p, D, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if g == 0 {
		goto q
	}
	q = E
	F = g
r:
	ak = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[6])))
	if 0 < al {
		goto s
	}
	Fn224(m, i)
	a = m.M
b:
	I = F + -1
	if I != 0 {
		q = q + 4
		F = I
		goto r
	}
q:
	am = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if am == 0 {
		goto a
	}
	m.Env.Free(m, E)
	a = m.M
	goto a
s:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
p:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aq
	goto a
}
func Fn2172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, aa, b, z, A, n, B, g, ab, C, o, h, p, D, d, E int32
	var ac, q, r, s, j, F, G, e, H, t, I, J, K, i, u, ad int32
	var ae, af, L, N, ag, k, ah, ai, O, aj, P, Q, ak, v, w, x int32
	var R, S, T, U, V, al, W, am, an, X, f, l, ao, ap, aq, Y int32
	var ar, as, at, au, c, av, aw int32
	var ax, ay, az, aA, aB, Z, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ int64
	y = 0
	aa = m.G0
	b = aa - 544
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(y)
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if z < y {
		goto e
	}
	A = 3
f:
	switch A + -5 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
	n = m.Env.Malloc(m, int32(72))
	a = m.M
	if n != 0 {
		goto j
	}
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aw = m.G1
	Fn225(m, b+512, aw+40707, 17)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 544
	return
b:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+516))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag
	aC = *(*int64)(unsafe.Add(a, uint32(b)+508))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	Fn2079(m, b+24, b+8)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if k != 0 {
		goto l
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	v = ah
	w = 2
	x = ai
m:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = R
	V = b + 40 | 4
	base.MemoryCopy(m, b+292, V, int32(196))
	*(*uint8)(unsafe.Add(a, uint32(b)+501)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(b)+500)) = uint8(x)
	al = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = al
	aD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aD
	W = m.G1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[35]))))
	if am != 3 {
		goto n
	}
	Y = W + 509904
o:
	ar = *(*int32)(unsafe.Add(a, uint32(Y)))
	as = m.G8
	Fn222(m, b+504, as, ar)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if at == 0 {
		goto p
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aH
	Fn2081(m, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aI = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aP
	au = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = au
	goto a
q:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = N
	Fn2079(m, b+504|4, b+272)
	a = m.M
	goto b
r:
	Fn2746(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn194(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn194(m, 8, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	af = Fn2228(m, ad, ae)
	a = m.M
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = L
	goto b
j:
	J = b + 240
	Fn2181(m, J, l2)
	a = m.M
	K = b + 272
	Fn2182(m, K, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = -1
	i = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aB
	base.MemoryCopy(m, n, K, int32(72))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = n
	u = 1
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	Z = *(*int64)(unsafe.Add(a, uint32(b)+508))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
h:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
	if 0 <= I {
		goto q
	}
	goto c
i:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if g != 0 {
		goto u
	}
	G = 8
v:
	e = m.Env.Malloc(m, int32(20))
	a = m.M
	if e == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = H
	Fn2079(m, b+504|4, b+272)
	a = m.M
	goto b
e:
	A = z ^ -2147483648
	goto f
u:
	ab = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = g << 4
	o = m.Env.Malloc(m, C)
	a = m.M
	if o == 0 {
		goto t
	}
	h = ab
	p = 0
	D = g
w:
	d = *(*int32)(unsafe.Add(a, uint32(h+8)))
	E = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if ac != -1 {
		goto x
	}
	r = E
	s = -1
d:
	j = o + p
	*(*int32)(unsafe.Add(a, uint32(j))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(j+12))) = d
	*(*int32)(unsafe.Add(a, uint32(j+8))) = r
	*(*int32)(unsafe.Add(a, uint32(j+4))) = s
	F = D + -1
	if F != 0 {
		h = h + 32
		p = p + 16
		D = F
		goto w
	}
	G = o
	goto v
x:
	if d == 0 {
		r = 1
		s = 0
		goto d
	}
	q = m.Env.Malloc(m, d)
	a = m.M
	if q == 0 {
		goto s
	}
	if d == 0 {
		goto y
	}
	base.MemoryCopy(m, q, E, d)
y:
	r = q
	s = d
	goto d
l:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = O + 1
	if O < 0 {
		goto c
	}
	aj = m.G1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
	Fn2040(m, b+40, aj+40707, 17, k, l3, P, Q)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+40))
	v = Q
	w = ak
	x = P
	goto m
n:
	an = m.G0
	X = 16
	f = an - X
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l + 511724
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l + 67804
	ao = m.G2
	Fn196(m, b+504, l+509864, ao+299, l+40707, 17, f+4)
	a = m.M
	m.G0 = f + X
	ap = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if ap != 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+508))
	Y = aq
	goto o
p:
	c = *(*int32)(unsafe.Add(a, uint32(b)+508))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	base.MemoryCopy(m, c+28, V, int32(196))
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+237)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(c)+236)) = uint8(x)
	av = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = av
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	goto a
}
func Fn2287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bM, b, bN, bO, at, au, av, Q, g, k, u, bP, aw, R, bQ, ax int32
	var bR, e, f, o, ay, bS, bT, bU, bV, az, h, i, j, s, aA, aB int32
	var S, aC, aD, aE, aF, aG, aH, aI, bW, aJ, aK, aL, aM, T, l, aN int32
	var bX, bY, bZ, b0, A, v, b1, b2, d, c, b3, b4, aO, U, V, W int32
	var b5, aP, b6, aQ, b7, aR, b8, aS, b9, p, B, X, aT, aU, aV, aW int32
	var C, Y, Z, aa, aX, aY, aZ, ab, D, ca, E, cb, cc, cd, a0, ac int32
	var a1, a2, a3, a4, ad, ce, a5, a6, a7, a8, ae, cf, a9, cg, ba, ch int32
	var F, w, af, x, bb, y, ag, bc, bd, t, be, bf, G, H, I, J int32
	var bg, bh, bi, bj, bk, ah, bl, bm, ai, bn, bo, bp, bq, br, K, bs int32
	var bt, bu, bv, bw, aj, L, ci, N, cj, ck, cl, ak, al, bx, by, bz int32
	var am, bA, cm, bB, bC, z, bD, bE, n, O, an, cn, co, cp, cq, cr int32
	var cs, r, ct, P, ao, cu, cv, bF, bG, cw, bH, ap, cx, bI, cy, cz int32
	var aq, cA, bJ, ar, cB, bK, cC, cD, as, cE, cF, bL, cG, cH, q int32
	var cI, cJ, cK, cL, cM, cN, cO, cP int64
	bM = m.G0
	b = bM - 96
	m.G0 = b
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if bN != 2 {
		goto u
	}
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(bO)
u:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+45)))
	if at == 0 {
		d = l3
		c = l2
		goto v
	}
	au = b + 8
	av = 0
	Q = l2 + l3
	if l3 != 0 {
		goto w
	}
	h = l2
	i = av
	j = 0
b:
	if h == Q {
		A = i
		v = j
		goto i
	}
	s = Q
x:
	aA = -1
	aB = s + aA
	S = int32(*(*int8)(unsafe.Add(a, uint32(aB))))
	if aA < S {
		T = aB
		l = S
		goto y
	}
	aC = s + -2
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	aE = base.I32_extend8_s(aD)
	if aE < -64 {
		goto z
	}
	aL = aC
	aM = aD & 31
A:
	T = aL
	l = aM<<6 | S&63
y:
	if uint32(l+-9) < 5 {
		goto f
	}
	if l == 32 {
		goto f
	}
	if uint32(l) < 133 {
		goto c
	}
	aN = int32(uint32(l) >> 8)
	switch aN + -22 {
	case 0:
		goto B
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto c
	case 10:
		goto C
	case 26:
		goto D
	default:
	}
	if aN != 0 {
		goto c
	}
	bZ = m.G1
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+462138+l&255))))
	if b0&1 == 0 {
		goto c
	}
f:
	if h != T {
		s = T
		goto x
	}
	A = i
	v = j
i:
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = A - v
	*(*int32)(unsafe.Add(a, uint32(au))) = l2 + v
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = b1
	c = b2
v:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+49)))
	if b3 == 0 {
		goto d
	}
	if uint32(d) < 4 {
		goto E
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b4&-2139062144 != 0 {
		goto e
	}
	aO = (c + 3) & -4
	if aO == c {
		goto F
	}
	U = aO - c
G:
	V = d + -4
	if uint32(V) <= uint32(U) {
		goto H
	}
	W = U
I:
	b5 = *(*int32)(unsafe.Add(a, uint32(c+W)))
	if b5&-2139062144 != 0 {
		goto e
	}
	aP = W + 4
	if uint32(aP) < uint32(V) {
		W = aP
		goto I
	}
H:
	b6 = *(*int32)(unsafe.Add(a, uint32(c+V)))
	if b6&-2139062144 == 0 {
		goto d
	}
e:
	p = m.Env.Malloc(m, int32(72))
	a = m.M
	if p == 0 {
		goto J
	}
	if l3 == 0 {
		X = 1
		goto n
	}
	B = m.Env.Malloc(m, l3)
	a = m.M
	if B == 0 {
		goto K
	}
	if l3 == 0 {
		X = B
		goto n
	}
	base.MemoryCopy(m, B, l2, l3)
	X = B
n:
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = -1
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 2147483682
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(p))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
g:
	m.G0 = b + 96
	return
w:
	g = l2
	k = av
L:
	u = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if u <= -1 {
		goto M
	}
	e = g + 1
	f = u & 255
j:
	o = e - g + k
	if uint32(f+-9) < 5 {
		goto h
	}
	if f == 32 {
		goto h
	}
	if uint32(f) < 133 {
		h = e
		i = o
		j = k
		goto b
	}
	ay = int32(uint32(f) >> 8)
	switch ay + -22 {
	case 0:
		goto N
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		h = e
		i = o
		j = k
		goto b
	case 10:
		goto O
	case 26:
		goto P
	default:
	}
	if ay != 0 {
		h = e
		i = o
		j = k
		goto b
	}
	bS = m.G1
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS+462138+f&255))))
	if bT&1 == 0 {
		h = e
		i = o
		j = k
		goto b
	}
h:
	if e != Q {
		g = e
		k = o
		goto L
	}
	az = 0
	A = az
	v = az
	goto i
M:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	aw = bP & 63
	R = u & 31
	if !(4294967263 < uint32(u)) {
		e = g + 2
		f = R<<6 | aw
		goto j
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	ax = aw<<6 | bQ&63
	if !(4294967280 <= uint32(u)) {
		e = g + 3
		f = ax | R<<12
		goto j
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	e = g + 4
	f = ax<<6 | bR&63 | R<<18&1835008
	goto j
O:
	bU = m.G1
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU+462138+f&255))))
	if bV&2 == 0 {
		h = e
		i = o
		j = k
		goto b
	}
	goto h
P:
	if f != 12288 {
		h = e
		i = o
		j = k
		goto b
	}
	goto h
N:
	if f != 5760 {
		h = e
		i = o
		j = k
		goto b
	}
	goto h
Q:
	A = i - h + s
	v = j
	goto i
z:
	aF = s + -3
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	aH = base.I32_extend8_s(aG)
	if aH < -64 {
		goto R
	}
	aJ = aF
	aK = aG & 15
S:
	aL = aJ
	aM = aK<<6 | aE&63
	goto A
R:
	aI = s + -4
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	aJ = aI
	aK = bW&7<<6 | aH&63
	goto S
c:
	goto Q
C:
	bX = m.G1
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX+462138+l&255))))
	if bY&2 != 0 {
		goto f
	}
	goto c
D:
	if l == 12288 {
		goto f
	}
	goto c
B:
	if l == 5760 {
		goto f
	}
	goto c
T:
	Fn194(m, 1, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aT|aU == 0 {
		goto k
	}
	if uint32(d) < 16 {
		goto U
	}
	aV = 0
	aW = 3
	C = (c + aW) & -4
	Y = c - C
	Z = d + Y
	aa = Z & aW
	if c == C {
		a8 = aV
		goto V
	}
	aX = 0
	if 4294967292 < uint32(Y) {
		a1 = aX
		a2 = aX
		goto W
	}
	aY = 0
	aZ = aY
	ab = aY
X:
	D = c + ab
	ca = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	E = -65
	cb = int32(*(*int8)(unsafe.Add(a, uint32(D+1))))
	cc = int32(*(*int8)(unsafe.Add(a, uint32(D+2))))
	cd = int32(*(*int8)(unsafe.Add(a, uint32(D+3))))
	a0 = aZ + base.B2i32(E < ca) + base.B2i32(E < cb) + base.B2i32(E < cc) + base.B2i32(E < cd)
	ac = ab + 4
	if ac != 0 {
		aZ = a0
		ab = ac
		goto X
	}
	a1 = a0
	a2 = ac
W:
	a3 = a1
	a4 = Y
	ad = c + a2
Y:
	ce = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	a5 = a3 + base.B2i32(-65 < ce)
	a6 = 1
	a7 = a4 + a6
	if a7 != 0 {
		a3 = a5
		a4 = a7
		ad = ad + a6
		goto Y
	}
	a8 = a5
V:
	if aa == 0 {
		F = aV
		goto l
	}
	ae = C + Z&2147483644
	cf = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	a9 = base.B2i32(-65 < cf)
	if aa == 1 {
		F = a9
		goto l
	}
	cg = int32(*(*int8)(unsafe.Add(a, uint32(ae)+1)))
	ba = a9 + base.B2i32(-65 < cg)
	if aa == 2 {
		F = ba
		goto l
	}
	ch = int32(*(*int8)(unsafe.Add(a, uint32(ae)+2)))
	F = ba + base.B2i32(-65 < ch)
l:
	w = C
	af = F + a8
	x = int32(uint32(Z) >> 2)
Z:
	if x == 0 {
		bs = af
		goto aa
	}
	bb = 192
	if uint32(x) < uint32(bb) {
		goto ab
	}
	y = bb
ac:
	ag = y & 3
	bc = y << 2
	bd = bc & 1008
	if bd != 0 {
		goto ad
	}
	ah = 0
ae:
	bl = 16711935
	bm = int32(uint32((int32(uint32(ah)>>8)&bl+ah&bl)*65537)>>16) + af
	if ag == 0 {
		w = w + bc
		af = bm
		x = x - y
		goto Z
	}
	ai = w + y&252<<2
	bn = *(*int32)(unsafe.Add(a, uint32(ai)))
	bo = (int32(uint32(bn^-1)>>7) | int32(uint32(bn)>>6)) & 16843009
	if ag == 1 {
		K = bo
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bq = (int32(uint32(bp^-1)>>7)|int32(uint32(bp)>>6))&16843009 + bo
	if ag == 2 {
		K = bq
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	K = (int32(uint32(br^-1)>>7)|int32(uint32(br)>>6))&16843009 + bq
o:
	bs = int32(uint32((int32(uint32(K)>>8)&459007+K&16711935)*65537)>>16) + bm
aa:
	z = bs
m:
	if aU == 0 {
		goto af
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(z) < uint32(bD) {
		goto ag
	}
af:
	if aT == 0 {
		goto k
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(z) <= uint32(bE) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 2147483680
	Fn2345(m, l0, b+16, l2, l3)
	a = m.M
	goto g
E:
	if d == 0 {
		goto d
	}
	aQ = d + -1
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(c+aQ))))
	if b7 < 0 {
		goto e
	}
	if aQ == 0 {
		goto d
	}
	aR = d + -2
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(c+aR))))
	if b8 < 0 {
		goto e
	}
	if aR == 0 {
		goto d
	}
	aS = d + -3
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(c+aS))))
	if b9 < 0 {
		goto e
	}
	if aS == 0 {
		goto d
	}
	goto e
F:
	U = 4
	goto G
K:
	Fn194(m, 1, l3)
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
k:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cn == -1 {
		goto p
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn2001(m, b+56, co, cp, c, d)
	a = m.M
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if cq == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cI = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cP
	cr = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cr
	goto g
U:
	if d != 0 {
		goto ai
	}
	z = 0
	goto m
ab:
	y = x
	goto ac
ad:
	t = w
	be = 0
aj:
	bf = *(*int32)(unsafe.Add(a, uint32(t+12)))
	G = -1
	H = 7
	I = 6
	J = 16843009
	bg = *(*int32)(unsafe.Add(a, uint32(t+8)))
	bh = *(*int32)(unsafe.Add(a, uint32(t+4)))
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	bj = (int32(uint32(bf^G)>>(uint(H)%32))|int32(uint32(bf)>>(uint(I)%32)))&J + ((int32(uint32(bg^G)>>(uint(H)%32))|int32(uint32(bg)>>(uint(I)%32)))&J + ((int32(uint32(bh^G)>>(uint(H)%32))|int32(uint32(bh)>>(uint(I)%32)))&J + ((int32(uint32(bi^G)>>(uint(H)%32))|int32(uint32(bi)>>(uint(I)%32)))&J + be)))
	bk = t + 16
	if bk != w+bd {
		t = bk
		be = bj
		goto aj
	}
	ah = bj
	goto ae
ai:
	bt = d & 3
	bu = 0
	if uint32(d) < 4 {
		bx = bu
		by = bu
		goto ak
	}
	bv = 0
	bw = bv
	aj = bv
al:
	L = c + aj
	ci = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	N = -65
	cj = int32(*(*int8)(unsafe.Add(a, uint32(L+1))))
	ck = int32(*(*int8)(unsafe.Add(a, uint32(L+2))))
	cl = int32(*(*int8)(unsafe.Add(a, uint32(L+3))))
	ak = bw + base.B2i32(N < ci) + base.B2i32(N < cj) + base.B2i32(N < ck) + base.B2i32(N < cl)
	al = aj + 4
	if d&12 != al {
		bw = ak
		aj = al
		goto al
	}
	if bt == 0 {
		z = ak
		goto m
	}
	bx = ak
	by = al
ak:
	bz = bx
	am = c + by
	bA = bt
am:
	cm = int32(*(*int8)(unsafe.Add(a, uint32(am))))
	bB = bz + base.B2i32(-65 < cm)
	bC = bA + -1
	if bC != 0 {
		bz = bB
		am = am + 1
		bA = bC
		goto am
	}
	z = bB
	goto m
ag:
	n = m.Env.Malloc(m, int32(72))
	a = m.M
	if n == 0 {
		goto an
	}
	if l3 == 0 {
		an = 1
		goto q
	}
	O = m.Env.Malloc(m, l3)
	a = m.M
	if O == 0 {
		goto ao
	}
	if l3 == 0 {
		an = O
		goto q
	}
	base.MemoryCopy(m, O, l2, l3)
	an = O
q:
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = bD
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 2147483679
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(n))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto g
ao:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+46)))
	if cu != 0 {
		goto ap
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+47)))
	if cv != 0 {
		goto aq
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
	if at != 0 {
		goto ar
	}
	if bF&255 == 0 {
		goto as
	}
	bG = m.Env.PyUnicode_FromStringAndSize(m, l2, l3)
	a = m.M
	if bG != 0 {
		q = bG
		goto a
	}
	cw = m.G1
	Fn167(m, cw+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if cs != 0 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if r != 0 {
		goto at
	}
	ao = 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -2147483615
	Fn2345(m, l0, b+16, l2, l3)
	a = m.M
	goto g
at:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	P = m.Env.Malloc(m, r)
	a = m.M
	if P == 0 {
		goto T
	}
	if r == 0 {
		ao = P
		goto r
	}
	base.MemoryCopy(m, P, ct, r)
	ao = P
	goto r
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	goto g
ar:
	if bF&255 == 0 {
		goto au
	}
	bL = m.Env.PyUnicode_FromStringAndSize(m, c, d)
	a = m.M
	if bL != 0 {
		q = bL
		goto a
	}
	cG = m.G1
	Fn167(m, cG+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	cF = Fn1968(m, l2, l3)
	a = m.M
	q = cF
	goto a
aq:
	Fn2002(m, b+16, c, d)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
	if cB == 0 {
		goto av
	}
	bK = m.Env.PyUnicode_FromStringAndSize(m, ar, bJ)
	a = m.M
	if bK != 0 {
		as = bK
		goto s
	}
	cC = m.G1
	Fn167(m, cC+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn1024(m, b+16, c, d)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
	if cx == 0 {
		goto aw
	}
	bI = m.Env.PyUnicode_FromStringAndSize(m, ap, bH)
	a = m.M
	if bI != 0 {
		aq = bI
		goto t
	}
	cy = m.G1
	Fn167(m, cy+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cA == 0 {
		q = aq
		goto a
	}
	m.Env.Free(m, ap)
	a = m.M
	q = aq
	goto a
aw:
	cz = Fn1968(m, ap, bH)
	a = m.M
	aq = cz
	goto t
s:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cE == 0 {
		q = as
		goto a
	}
	m.Env.Free(m, ar)
	a = m.M
	q = as
	goto a
av:
	cD = Fn1968(m, ar, bJ)
	a = m.M
	as = cD
	goto s
au:
	cH = Fn1968(m, c, d)
	a = m.M
	q = cH
	goto a
}
func Fn2306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ad, b, t, D, u, ae, af, ag, ah, E, f, i, ai, aj, ak, F int32
	var al, am, an, ao, j, G, ap, k, H, g, aq, I, v, l, ar, as int32
	var at, au, av, n, J, aw, K, c, ax, o, ay, az, L, w, N, p int32
	var x, O, y, z, P, aA, aB, aC, aD, aE, A, q, Q, aF, R, aG int32
	var aH, aI, S, T, r, aJ, d, aK, h, s, U, V, aL, aM, W, X int32
	var B, Y, Z, C, aN, e, aa, ab, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, ac int64
	ad = m.G0
	b = ad - 336
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
	if D < 0 {
		goto e
	}
	u = m.G1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	Fn2040(m, b+8, u+40663, 17, t, l4, ae, af)
	a = m.M
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[58]))))
	if ag != 3 {
		goto m
	}
	F = u + 513112
n:
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	am = m.G8
	Fn222(m, b+216, am, al)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if an == 0 {
		goto o
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aS
	Fn2042(m, b+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aT = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = a0
	ao = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ao
a:
	m.G0 = b + 336
	return
p:
	C = m.G1
	aN = m.G0
	e = aN - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 24
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 206318
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C + 495316
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 335
	aa = m.G2
	ac = 32
	ab = 8
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(aa+28)<<(uint(ac)%64) | base.I64_extend_i32_u(e+ab)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(aa+ab)<<(uint(ac)%64) | base.I64_extend_i32_u(e)
	aO = m.G1
	Fn217(m, aO+3518, e+16, C+494192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+212))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+208))
	h = aK
q:
	if h == -1 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+208))
	if s == h {
		goto r
	}
	U = s
s:
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = U
	if s != h {
		h = s
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
t:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+201)))
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(aL)
	bd = *(*int64)(unsafe.Add(a, uint32(d)+152))
	*(*int64)(unsafe.Add(a, uint32(l4))) = bd
	aM = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = aM + -1
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = Z
	if Z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto a
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto f
u:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = v
	goto h
i:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bc
	Fn2349(m, l0, b+256, l2, l3)
	a = m.M
	goto f
b:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto j
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if v != 0 {
		goto u
	}
	r = b + 296
	a5 = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a8
	goto i
c:
	q = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if q == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Q + 1
k:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	R = m.Env.PyUnicode_FromStringAndSize(m, l2, l3)
	a = m.M
	if R == 0 {
		goto v
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+280)) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b + 212
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn2216(m, b+216, aG, b+256)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if aH == 0 {
		goto h
	}
	goto i
w:
	Fn193(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	A = aE
	goto c
y:
	aC = m.G1
	aD = m.G1
	Fn217(m, aD+206009, 145, aC+494336)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn189(m, b+296)
	a = m.M
	goto b
A:
	aB = m.G1
	Fn167(m, aB+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aA = m.G1
	Fn225(m, b+224, aA+40663, 17)
	a = m.M
	goto e
m:
	ah = m.G0
	E = 16
	f = ah - E
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i + 513692
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i + 67804
	ai = m.G2
	Fn196(m, b+216, i+513072, ai+298, i+40663, 17, f+4)
	a = m.M
	m.G0 = f + E
	aj = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if aj != 0 {
		goto B
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+220))
	F = ak
	goto n
o:
	j = *(*int32)(unsafe.Add(a, uint32(b)+220))
	G = 8
	base.MemoryCopy(m, j+G, b+G, int32(200))
	*(*int32)(unsafe.Add(a, uint32(j)+208)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if ap != 1 {
		goto C
	}
	k = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if k == 0 {
		goto D
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if H < 1073741824 {
		w = k
		N = H
		goto l
	}
	p = k
d:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
E:
	y = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if y != 0 {
		goto F
	}
	A = 0
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
	p = w
	goto d
D:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if o != 0 {
		goto G
	}
	p = 0
	goto d
C:
	g = m.Env.PyUnicode_FromStringAndSize(m, l2, l3)
	a = m.M
	if g == 0 {
		goto A
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = I
	v = m.Env.PyObject_Vectorcall(m, aq, b+220, int32(-2147483646), I)
	a = m.M
	if v != 0 {
		goto b
	}
	l = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if l == 0 {
		goto z
	}
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(l)+4))
	at = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[0])))
	if at == 2 {
		goto H
	}
	Fn187(m, b+335)
	a = m.M
H:
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[1])))
	if as == av {
		goto w
	}
	n = b + 296
	J = 0
	aw = m.G0
	K = 48
	c = aw - K
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(J)
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ax)
	Fn3039(m, c+36, c+47)
	a = m.M
	a1 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = a4
	m.G0 = c + K
	goto b
G:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[6])))
	if az <= 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		p = o
		goto d
	}
	w = o
	N = L
	goto l
F:
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if P < 1073741824 {
		goto x
	}
	A = z
	goto c
v:
	aI = m.G1
	Fn167(m, aI+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	U = h + 1
	goto s
}
func Fn2336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var W, b, f, X, Y, Z, aa, e, r, ab, ac, ad, ae, af, s, y int32
	var ag, z, d, ah, ai, k, A, aj, ak, al, am, B, an, l, C, ao int32
	var D, E, F, G, ap, aq, c, g, t, w, o, u, ar, n, x, H int32
	var as, p, at, au, I, J, h, i, j, K, av, aw, ax, ay, L, az int32
	var aA, N, O, q, P, Q, aB, aC, aD, aE, aF, R, S, aG, aH, v int32
	var T, U, aI, aJ, aK, V int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var a1, a2, a3, a4, a5, a6, a7 int64
	var a8, a9 float64
	W = m.G0
	b = W - 160
	m.G0 = b
	f = m.Env.PyUnicode_FromStringAndSize(m, l2, l3)
	a = m.M
	if f == 0 {
		goto l
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[59])))
	if Y == 2 {
		goto m
	}
	Fn2099(m, b+159)
	a = m.M
m:
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[60])))
	e = m.Env.PyObject_CallOneArg(m, aa, f)
	a = m.M
	if e != 0 {
		goto n
	}
	r = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if r == 0 {
		goto o
	}
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[0])))
	if ad == 2 {
		goto p
	}
	Fn187(m, b+159)
	a = m.M
p:
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[1])))
	if ac == af {
		goto q
	}
	s = b + 120
	y = 0
	ag = m.G0
	z = 48
	d = ag - z
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(y)
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(ah)
	Fn3039(m, d+36, d+47)
	a = m.M
	aL = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = aO
	m.G0 = d + z
	aP = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
r:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aW
	ai = m.G9
	k = *(*int32)(unsafe.Add(a, uint32(ai)))
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < A {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = A + 1
s:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if aj == 3 {
		goto t
	}
	ak = Fn612(m, b+112)
	a = m.M
	B = ak
u:
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	l = *(*int32)(unsafe.Add(a, uint32(an)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < C {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = C + 1
v:
	ao = m.Env.PyErr_GivenExceptionMatches(m, l, k)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto e
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	if ao != 0 {
		goto w
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	ap = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	h = 1
	i = aq
	j = ap
a:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a7
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Q == -1 {
		v = P
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+49))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+11)) = aC
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+40))
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+32))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto g
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+11))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+33)) = aH
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(aD)
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = a8
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = a9
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
x:
	m.G0 = b + 160
	return
y:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	V = m.G1
	Fn217(m, V+211140, 81, V+525740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn193(m, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aK = m.G1
	Fn167(m, aK+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto i
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if aI != 2 {
		goto A
	}
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(aJ)
A:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	goto x
n:
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	av = m.G24
	if K == av {
		goto j
	}
	aw = m.G24
	ax = m.Env.PyType_IsSubtype(m, K, aw)
	a = m.M
	if ax != 0 {
		goto j
	}
	ay = m.G24
	L = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < L {
		goto B
	}
	az = m.G24
	*(*int32)(unsafe.Add(a, uint32(az))) = L + 1
B:
	aA = m.G24
	Fn1982(m, b+16, e, aA)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O == 0 {
		goto d
	}
	goto c
o:
	Fn189(m, b+80)
	a = m.M
	goto r
t:
	al = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if al != 1 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if am != 0 {
		goto h
	}
	B = b + 136
	goto u
w:
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto z
	}
	g = 1
	if l3 == 0 {
		w = g
		goto k
	}
	t = m.Env.Malloc(m, l3)
	a = m.M
	if t == 0 {
		goto y
	}
	if l3 == 0 {
		w = t
		goto k
	}
	base.MemoryCopy(m, t, l2, l3)
	w = t
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	o = m.G1
	a0 = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = a4
	u = 0
	ar = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ar == u {
		h = u
		i = c
		j = g
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+136))
	x = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if x == 0 {
		goto C
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if H == 0 {
		goto D
	}
	m.T0[H].(func(*base.Module, int32))(m, x)
	a = m.M
D:
	as = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if as == 0 {
		h = u
		i = c
		j = g
		goto a
	}
	m.Env.Free(m, x)
	a = m.M
	h = u
	i = c
	j = g
	goto a
C:
	p = 0
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[6])))
	if !(p < au) {
		Fn224(m, n)
		a = m.M
		h = p
		i = c
		j = g
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		h = p
		i = c
		j = g
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J != 0 {
		h = p
		i = c
		j = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	h = p
	i = c
	j = g
	goto a
d:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
j:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		v = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	if q == 1073741823 {
		v = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		v = e
		goto b
	}
	goto d
	goto d
}
func Fn2455(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, ae, b, af, q, h, ag, ah, ai, aj, ak, r, B, C, D, s int32
	var al, am, an, ao, ap, i, d, j, t, aq, E, ar, as, at, au, av int32
	var aw, ax, u, F, v, ay, G, k, H, az, aA, I, J, K, aB, aC int32
	var L, aD, aE, aF, aG, aH, N, O, aI, l, n, P, Q, R, S, aJ int32
	var T, aK, aL, o, aM, aN, aO, aP, aQ, w, g, p, U, aR, f, aS int32
	var V, aT, aU, aV, W, X, aW, aX, x, aY, Y, y, Z, aa, aZ, e int32
	var a0, a1, z, a2, c, ab, ac, a3 int32
	var a4, a5, a6, ad int64
	A = 0
	ae = m.G0
	b = ae - 176
	m.G0 = b
	af = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[6])))
	if q <= -1 {
		goto g
	}
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6]))) = q + 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[9]))))
	if ag == 0 {
		goto h
	}
	Fn186(m)
	a = m.M
h:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	ah = m.G1
	Fn232(m, b+128, ah+495868, l1, l2, b, 2)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if a4 != 1 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+152))
	w = ak
	g = ai
	p = aj
d:
	if w != 1 {
		goto j
	}
	if p != 0 {
		goto k
	}
	m.Env.PyErr_SetRaisedException(m, g)
	a = m.M
l:
	W = 0
m:
	X = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[6]))) = aW + -1
	m.G0 = b + 176
	return W
n:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	z = m.G1
	a2 = m.G0
	c = a2 - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 461777
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z + 526060
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 175
	ab = m.G2
	ad = 32
	ac = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(ab+28)<<(uint(ad)%64) | base.I64_extend_i32_u(c+ac)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(ab+ac)<<(uint(ad)%64) | base.I64_extend_i32_u(c)
	a3 = m.G1
	Fn217(m, a3+3518, c+16, z+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	a1 = m.G1
	Fn167(m, a1+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aa = m.G1
	aZ = m.G0
	e = aZ - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa + 202213
	a0 = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(a0)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aa + 523636
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2771(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aX = m.G0
	x = aX - 16
	m.G0 = x
	if q != -1 {
		goto r
	}
	aY = m.G2
	Y = 8
	y = m.G1
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = base.I64_extend_i32_u(aY+Y)<<32 | base.I64_extend_i32_u(y+525684)
	Fn217(m, y+3861, x+Y, y+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if r != 0 {
		goto s
	}
	B = -1
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = B
	if r != 0 {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if C == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = -1
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s != 0 {
		goto v
	}
	i = D
	d = l2
	j = h
	t = A
e:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if aq != 0 {
		goto w
	}
	E = 0
x:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+197)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+199)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+195)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+200)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+194)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+198)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0 + 8
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	*(*uint16)(unsafe.Add(a, uint32(b)+92)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+74)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(b)+71)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(b)+70)) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if ay != 0 {
		goto z
	}
	G = v
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	k = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if k == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+201)))
	*(*uint8)(unsafe.Add(a, uint32(b)+94)) = uint8(az)
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	Fn1876(m, b+128, aA+8, b+12, l0+208, l0+220, b+56)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if I == -1 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	J = l0 + 193
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	K = l0 + 192
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0 + 160
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 175
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	L = m.Env.PyUnicode_FromStringAndSize(m, aB, aC)
	a = m.M
	if L == 0 {
		goto p
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	Fn1865(m, b+24, L, 0, b+128, b+96, aD, aE)
	a = m.M
a:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+94)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+201)) = uint8(aI)
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
b:
	if l == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	if I != -1 {
		goto C
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 0
	W = aJ
	goto m
s:
	B = r
	goto t
C:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 0
	w = aQ
	g = aO
	p = aP
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 4294967296
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = T + 526436
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 56
	aK = Fn436(m, b+128, T+206342, 16)
	a = m.M
	if aK != 0 {
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	o = m.Env.Malloc(m, int32(12))
	a = m.M
	if o == 0 {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aM
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(o))) = a6
	aN = m.G1
	w = 1
	g = aN + 526028
	p = o
	goto d
v:
	al = m.G15
	if s == al {
		i = D
		d = l2
		j = h
		t = A
		goto e
	}
	Fn1312(m, b+128, s)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+140))
	an = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+128))
	i = ap
	d = ao
	j = an
	t = am
	goto e
w:
	E = l0 + 180
	goto x
z:
	G = l0 + 188
	goto A
B:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aF
	switch i {
	case 0:
		goto D
	case 1:
	default:
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[6])))
	if 0 < aH {
		goto E
	}
	Fn224(m, d)
	a = m.M
	goto a
D:
	if d == 0 {
		goto a
	}
	m.Env.Free(m, j)
	a = m.M
	goto a
E:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
k:
	aU = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(g+12)))
	Fn190(m, p, aU, aV)
	a = m.M
	goto l
j:
	U = m.G1
	aR = m.G0
	f = aR - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(f))) = U + 205095
	aS = m.G2
	V = 8
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(aS+V)<<32 | base.I64_extend_i32_u(f)
	aT = m.G1
	Fn217(m, aT+3861, f+V, U+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Z = m.G1
	Fn217(m, Z+205296, 125, Z+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ad, b, s, C, t, ae, af, ag, ah, D, f, h, ai, aj, ak, E int32
	var al, am, an, ao, i, F, ap, G, aq, H, u, j, ar, as, at, au int32
	var av, k, I, aw, J, c, ax, l, K, n, ay, az, L, v, N, o int32
	var w, O, x, y, P, aA, aB, aC, aD, z, p, Q, aE, R, aF, aG int32
	var S, T, q, aH, d, aI, g, r, U, V, aJ, aK, W, X, A, Y int32
	var Z, B, aL, e, aa, ab, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int64
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, ac int64
	ad = m.G0
	b = ad - 336
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
	if C < 0 {
		goto e
	}
	t = m.G1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	Fn2040(m, b+8, t+40663, 17, s, l3, ae, af)
	a = m.M
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[58]))))
	if ag != 3 {
		goto m
	}
	E = t + 513112
n:
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	am = m.G8
	Fn222(m, b+216, am, al)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if an == 0 {
		goto o
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aQ
	Fn2042(m, b+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aR = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aY
	ao = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ao
a:
	m.G0 = b + 336
	return
p:
	B = m.G1
	aL = m.G0
	e = aL - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 24
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 206318
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B + 495316
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 335
	aa = m.G2
	ac = 32
	ab = 8
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(aa+28)<<(uint(ac)%64) | base.I64_extend_i32_u(e+ab)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(aa+ab)<<(uint(ac)%64) | base.I64_extend_i32_u(e)
	aM = m.G1
	Fn217(m, aM+3518, e+16, B+494192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+212))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+208))
	g = aI
q:
	if g == -1 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+208))
	if r == g {
		goto r
	}
	U = r
s:
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = U
	if r != g {
		g = r
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
t:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+201)))
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(aJ)
	bb = *(*int64)(unsafe.Add(a, uint32(d)+152))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bb
	aK = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = aK + -1
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = Z
	if Z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto a
h:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto f
u:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = u
	goto h
i:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ba
	Fn2039(m, l0, b+256, l2)
	a = m.M
	goto f
b:
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < S {
		goto j
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = T
	if T != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
j:
	if u != 0 {
		goto u
	}
	q = b + 296
	a3 = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a6
	goto i
c:
	p = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if p == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Q + 1
k:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < R {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = R + 1
v:
	*(*uint8)(unsafe.Add(a, uint32(b)+280)) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b + 212
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn2216(m, b+216, aF, b+256)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if aG == 0 {
		goto h
	}
	goto i
w:
	Fn193(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	z = aD
	goto c
y:
	aB = m.G1
	aC = m.G1
	Fn217(m, aC+206009, 145, aB+494336)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn189(m, b+296)
	a = m.M
	goto b
e:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aA = m.G1
	Fn225(m, b+224, aA+40663, 17)
	a = m.M
	goto e
m:
	ah = m.G0
	D = 16
	f = ah - D
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h + 513692
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h + 67804
	ai = m.G2
	Fn196(m, b+216, h+513072, ai+298, h+40663, 17, f+4)
	a = m.M
	m.G0 = f + D
	aj = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if aj != 0 {
		goto A
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+220))
	E = ak
	goto n
o:
	i = *(*int32)(unsafe.Add(a, uint32(b)+220))
	F = 8
	base.MemoryCopy(m, i+F, b+F, int32(200))
	*(*int32)(unsafe.Add(a, uint32(i)+208)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if ap != 0 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = G + 1
C:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l2
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = H
	u = m.Env.PyObject_Vectorcall(m, aq, b+220, int32(-2147483646), H)
	a = m.M
	if u != 0 {
		goto b
	}
	j = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if j == 0 {
		goto z
	}
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(j)+4))
	at = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[0])))
	if at == 2 {
		goto D
	}
	Fn187(m, b+335)
	a = m.M
D:
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[1])))
	if as == av {
		goto w
	}
	k = b + 296
	I = 0
	aw = m.G0
	J = 48
	c = aw - J
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(I)
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ax)
	Fn3039(m, c+36, c+47)
	a = m.M
	aZ = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = a2
	m.G0 = c + J
	goto b
B:
	l = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if l == 0 {
		goto E
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if K < 1073741824 {
		v = l
		N = K
		goto l
	}
	o = l
d:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
F:
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x != 0 {
		goto G
	}
	z = 0
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
	o = v
	goto d
E:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if n == 0 {
		o = 0
		goto d
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[6])))
	if az <= 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		o = n
		goto d
	}
	v = n
	N = L
	goto l
G:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if P < 1073741824 {
		goto x
	}
	z = y
	goto c
r:
	U = g + 1
	goto s
}
func Fn2542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, b, F, k, p, G, H, q, I, J, K, L, N, r, s, l int32
	var d, O, P, Q, R, t, S, u, T, U, V, W, X, v, i, w int32
	var Y, Z, aa, ab, e, ac, ad, ae, af, n, ag, x, o, y, z, ah int32
	var c, ai, aj, ak, al, j, f, h, A, am, g, an, B, ao, ap, aq int32
	var C, D, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int64
	E = m.G0
	b = E - 176
	m.G0 = b
	F = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[6])))
	if k <= -1 {
		goto d
	}
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6]))) = k + 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[9]))))
	if G == 0 {
		goto e
	}
	Fn186(m)
	a = m.M
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	H = m.G1
	Fn232(m, b+136, H+495924, l1, l2, b+8, 2)
	a = m.M
	as = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if as == 1 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == 0 {
		goto f
	}
	Fn311(m, b+136, q)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if I == 0 {
		goto g
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	J = m.G1
	Fn265(m, b+64, J+49693, 10, b+16)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	j = N
	f = K
	h = L
a:
	if j != 1 {
		goto h
	}
	if h != 0 {
		goto i
	}
	m.Env.PyErr_SetRaisedException(m, f)
	a = m.M
j:
	C = 0
k:
	D = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[6]))) = ar + -1
	m.G0 = b + 176
	return C
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+164))
	al = *(*int32)(unsafe.Add(a, uint32(b)+160))
	j = al
	f = aj
	h = ak
	goto a
f:
	z = m.G1
	ah = m.G0
	c = ah - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z + 202213
	ai = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z + 523636
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2771(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	af = m.G0
	n = af - 16
	m.G0 = n
	if k != -1 {
		goto l
	}
	ag = m.G2
	x = 8
	o = m.G1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_u(ag+x)<<32 | base.I64_extend_i32_u(o+525684)
	Fn217(m, o+3861, n+x, o+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d == l {
		i = l
		goto b
	}
	O = m.G15
	if d == O {
		i = 0
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+87)))
	if Q&32 != 0 {
		goto m
	}
	R = m.G14
	t = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < t {
		goto n
	}
	S = m.G14
	*(*int32)(unsafe.Add(a, uint32(S))) = t + 1
n:
	u = b + 136
	T = m.G14
	Fn274(m, u, d, T)
	a = m.M
	U = m.G1
	Fn265(m, b+104, U+52415, 7, u)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+128))
	W = *(*int32)(unsafe.Add(a, uint32(b)+124))
	X = *(*int32)(unsafe.Add(a, uint32(b)+120))
	j = X
	f = V
	h = W
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	Fn1311(m, b+136, s, r, i)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if w == -1 {
		goto c
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+140))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+152))
	az = *(*int64)(unsafe.Add(a, uint32(b)+160))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	Z = m.G9
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	Fn222(m, b+136, aa, l0)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ab != 0 {
		goto o
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aF
	C = e
	goto k
m:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
p:
	i = d
	goto b
o:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn979(m, b+16)
	a = m.M
	j = ae
	f = ac
	h = ad
	goto a
l:
	y = m.G1
	Fn217(m, y+205296, 125, y+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ap = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(f+12)))
	Fn190(m, h, ap, aq)
	a = m.M
	goto j
h:
	A = m.G1
	am = m.G0
	g = am - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 205095
	an = m.G2
	B = 8
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(an+B)<<32 | base.I64_extend_i32_u(g)
	ao = m.G1
	Fn217(m, ao+3861, g+B, A+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2827(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, by, g, bz, i, bA, E, F, bB, ag, aE, ah, aF, aG, bC, aH int32
	var l, I, X, O, aI, aJ, bD, bE, bF, aK, aL, bG, bH, bI, av, n int32
	var o, bJ, bK, b, aM, ai, c, h, P, aj, ak, ar, Q, al, aN, bL int32
	var aw, aO, aP, aQ, B, j, aR, as, bM, at, au, aS, ax, bN, bO, aT int32
	var bP, aU, aV, aW, am, Y, aX, aY, k, G, aZ, R, bQ, bR, a0, a1 int32
	var a2, a3, S, Z, bS, a4, an, a5, bT, a6, p, J, aa, T, a7, a8 int32
	var bU, bV, bW, a9, ba, bX, bY, bZ, ay, q, r, b0, b1, ao, ap, bb int32
	var bc, bd, b2, b3, b4, be, s, K, ab, U, bf, bg, b5, b6, b7, bh int32
	var bi, b8, b9, ca, az, t, u, cb, cc, bj, H, C, ac, cd, ad, bk int32
	var bl, ce, bm, v, L, ae, V, bn, bo, cf, cg, ch, bp, bq, ci, cj int32
	var ck, aA, w, x, cl, cm, aB, D, aC, cn, br, y, bs, N, af, W int32
	var bt, bu, co, cp, cq, bv, bw, cr, cs, ct, aD, z, A, cu, cv, aq int32
	var bx, d, e int32
	f = 0
	by = m.G0
	g = by - 48
	m.G0 = g
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bz == 1 {
		goto s
	}
	d = f
	e = f
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = g + 48
	return
s:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bA != 1 {
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(E) <= uint32(i) {
		d = f
		e = f
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(F+i<<1))))
	if l2&65535 != bB {
		aq = f
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aE
	ah = i + aE
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ah
	if ag != 0 {
		goto u
	}
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aF
	if uint32(E) <= uint32(ah) {
		d = aF
		e = ag
		goto a
	}
	aG = 1
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(F+ah<<(uint(aG)%32)))))
	if uint32(bC) < 64 {
		d = aG
		e = ag
		goto a
	}
	aH = g + 8
	l = 0
	if uint32(ah) < uint32(E) {
		goto v
	}
	n = l
	o = l
b:
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(aH))) = n
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d = bK
	e = bJ
	goto a
g:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = bx
	d = bx
	e = aq
	goto a
q:
	d = 0
	e = G
	goto a
j:
	if uint32(b) <= uint32(D) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = D
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aC
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(c+D<<(uint(aC)%32)))))
	if uint32(cn) < 64 {
		d = aC
		e = G
		goto a
	}
	br = g + 16
	y = 0
	if uint32(D) < uint32(b) {
		goto w
	}
	z = y
	A = y
c:
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(br))) = z
	cu = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d = cv
	e = cu
	goto a
h:
	if uint32(b) <= uint32(C) {
		d = f
		e = H
		goto a
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(c+C<<1))))
	if l2&65535 != cd {
		aq = H
		goto g
	}
	ad = C + 1
	if ac&65535 != 48 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bk
	if uint32(b) <= uint32(ad) {
		d = bk
		e = H
		goto a
	}
	bl = 1
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(c+ad<<(uint(bl)%32)))))
	if uint32(ce) < 64 {
		d = bl
		e = H
		goto a
	}
	bm = g + 40
	v = 0
	if uint32(ad) < uint32(b) {
		goto y
	}
	w = v
	x = v
d:
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(bm))) = w
	cl = *(*int32)(unsafe.Add(a, uint32(g)+44))
	cm = *(*int32)(unsafe.Add(a, uint32(g)+40))
	d = cm
	e = cl
	goto a
z:
	H = ak
	C = i + 2
	ac = P
	goto h
u:
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ag + -1
	d = bj
	e = ag
	goto a
t:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(i) < uint32(b) {
		goto A
	}
	d = f
	e = f
	goto a
v:
	I = i + 2
	X = int32(*(*int16)(unsafe.Add(a, uint32(F+ah<<1))))
	if -1 < X {
		goto B
	}
	O = X & 32767
	if uint32(O) < 16384 {
		goto C
	}
	if O != 32767 {
		goto D
	}
	if uint32(I) < uint32(E) {
		goto E
	}
	n = l
	o = O
	goto b
k:
	n = 3
	o = av
	goto b
F:
	av = (int32(uint32(X&65472)>>6) + -1) & 65535
	goto k
C:
	n = 2
	o = O
	goto b
B:
	if uint32(X) < 16448 {
		goto F
	}
	if uint32(X) < 32704 {
		goto G
	}
	if uint32(I) < uint32(E) {
		goto H
	}
	n = l
	o = l
	goto b
D:
	if uint32(E) <= uint32(I) {
		n = l
		o = O
		goto b
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(F+I<<1))))
	n = 2
	o = O<<16 | bF + -1073741824
	goto b
E:
	aI = i + 3
	if uint32(E) <= uint32(aI) {
		n = l
		o = O
		goto b
	}
	aJ = 1
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(F+I<<(uint(aJ)%32)))))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(F+aI<<(uint(aJ)%32)))))
	n = 2
	o = bD<<16 | bE
	goto b
G:
	if uint32(E) <= uint32(I) {
		n = l
		o = l
		goto b
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(F+I<<1))))
	av = (X&32704+-16448)&65472<<10 | bI
	goto k
H:
	aK = i + 3
	if uint32(E) <= uint32(aK) {
		n = l
		o = l
		goto b
	}
	aL = 1
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(F+I<<(uint(aL)%32)))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(F+aK<<(uint(aL)%32)))))
	av = bG<<16 | bH
	goto k
A:
	aM = 1
	ai = i + aM
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c+i<<(uint(aM)%32)))))
	if 48 <= uint32(h) {
		goto I
	}
	ar = h
	Q = ai
	al = h
l:
	if al&65535 == 0 {
		goto J
	}
	aw = Q
	aO = al
K:
	aP = aO & 65535
	aQ = aP + 1
	if uint32(aP) < 5 {
		aX = aw
		aY = aQ
		goto r
	}
	B = aw
	j = aQ
L:
	if uint32(B) < uint32(b) {
		goto M
	}
	d = f
	e = j
	goto a
I:
	P = h & 63
	if 47 < uint32(P) {
		goto N
	}
	if 64 <= uint32(h&65535) {
		goto O
	}
	H = h
	C = ai
	ac = h
	goto h
P:
	ar = aj
	Q = i + 2
	al = P
	goto l
N:
	if 64 <= uint32(h&65535) {
		goto Q
	}
	H = h
	C = ai
	ac = h
	goto h
O:
	if base.I32_extend16_s(h) < 64 {
		aq = h
		goto g
	}
	aj = h & 65535
	if uint32(aj) < 16448 {
		ar = aj
		Q = ai
		al = P
		goto l
	}
	if uint32(aj) < 32704 {
		goto P
	}
	ar = aj
	Q = i + 3
	al = P
	goto l
Q:
	if base.I32_extend16_s(h) < 64 {
		aq = h
		goto g
	}
	ak = h & 65535
	if uint32(ak) < 16448 {
		H = ak
		C = ai
		ac = P
		goto h
	}
	if uint32(ak) < 32704 {
		goto z
	}
	H = ak
	C = i + 3
	ac = P
	goto h
J:
	if !(uint32(Q) < uint32(b)) {
		d = f
		e = ar
		goto a
	}
	aN = 1
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(c+Q<<(uint(aN)%32)))))
	aw = Q + aN
	aO = bL
	goto K
r:
	k = aX
	G = aY
R:
	if uint32(b) <= uint32(k) {
		goto S
	}
	aZ = 1
	R = k + aZ
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+k<<(uint(aZ)%32)))))
	if l2&65535 == bQ {
		goto T
	}
	if uint32(R) < uint32(b) {
		goto U
	}
	d = f
	e = G
	goto a
V:
	aX = am
	aY = Y
	goto r
M:
	aR = 1
	as = B + aR
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(c+B<<(uint(aR)%32)))))
	if uint32(l2&65535) < uint32(bM) {
		goto W
	}
	if uint32(as) < uint32(b) {
		goto X
	}
	d = f
	e = j
	goto a
i:
	if 5 < uint32(Y) {
		B = am
		j = Y
		goto L
	}
	goto V
Y:
	am = B + at + 2
	Y = int32(uint32(j) >> 1)
	goto i
X:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+as<<1))))
	if aU == 65535 {
		goto Z
	}
	aV = 3
aa:
	if uint32(aU) < 64512 {
		goto ab
	}
	aW = aV
ac:
	am = aW + B
	Y = j - int32(uint32(j)>>1)
	goto i
W:
	if !(uint32(as) < uint32(b)) {
		d = f
		e = j
		goto a
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+as<<1))))
	if uint32(at) < 64512 {
		goto Y
	}
	au = B + 2
	if at != 65535 {
		goto ad
	}
	if uint32(au) < uint32(b) {
		goto ae
	}
	d = f
	e = j
	goto a
af:
	aT = 1
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(c+au<<(uint(aT)%32)))))
	am = at<<16 + B + bP + 67108867
	Y = int32(uint32(j) >> (uint(aT) % 32))
	goto i
ae:
	aS = B + 3
	if uint32(aS) < uint32(b) {
		goto ag
	}
	d = f
	e = j
	goto a
ad:
	if uint32(au) < uint32(b) {
		goto af
	}
	d = f
	e = j
	goto a
ag:
	ax = 1
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(c+au<<(uint(ax)%32)))))
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(c+aS<<(uint(ax)%32)))))
	am = B + (bN<<16 | bO) + 4
	Y = int32(uint32(j) >> (uint(ax) % 32))
	goto i
Z:
	aV = 4
	goto aa
ab:
	aW = 2
	goto ac
ah:
	D = ap + ao&65535
	goto j
ai:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	be = g + 24
	s = 0
	if uint32(R) < uint32(b) {
		goto aj
	}
	t = s
	u = s
e:
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(be))) = t
	cb = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+24))
	d = cc
	e = cb
	goto a
S:
	d = f
	e = G
	goto a
T:
	if uint32(b) <= uint32(R) {
		d = f
		e = G
		goto a
	}
	ao = int32(*(*int16)(unsafe.Add(a, uint32(c+R<<1))))
	if ao < 0 {
		goto ai
	}
	ap = k + 2
	if uint32(ao) < 16384 {
		goto ah
	}
	if ao != 32767 {
		goto ak
	}
	bb = 0
	if uint32(ap) < uint32(b) {
		goto al
	}
	d = bb
	e = G
	goto a
am:
	if uint32(S) < uint32(b) {
		goto an
	}
	d = f
	e = Z
	goto a
U:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(c+R<<1))))
	a0 = 32767
	a1 = bR & a0
	if a1 == a0 {
		goto ao
	}
	a2 = 3
ap:
	if uint32(a1) < 16384 {
		goto aq
	}
	a3 = a2
ar:
	S = a3 + k
	Z = G + -1
	if 2 <= uint32(Z) {
		k = S
		G = Z
		goto R
	}
	goto am
ao:
	a2 = 4
	goto ap
aq:
	a3 = 2
	goto ar
an:
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(c+S<<1))))
	if l2&65535 != bS {
		aq = Z
		goto g
	}
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = a4
	an = S + a4
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = an
	if uint32(b) <= uint32(an) {
		d = f
		e = Z
		goto a
	}
	a5 = 1
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(c+an<<(uint(a5)%32)))))
	if uint32(bT) < 64 {
		d = a5
		e = Z
		goto a
	}
	a6 = g + 32
	p = 0
	if uint32(an) < uint32(b) {
		goto as
	}
	q = p
	r = p
f:
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(a6))) = q
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	d = b1
	e = b0
	goto a
as:
	J = S + 2
	aa = int32(*(*int16)(unsafe.Add(a, uint32(c+an<<1))))
	if -1 < aa {
		goto at
	}
	T = aa & 32767
	if uint32(T) < 16384 {
		goto au
	}
	if T != 32767 {
		goto av
	}
	if uint32(J) < uint32(b) {
		goto aw
	}
	q = p
	r = T
	goto f
m:
	q = 3
	r = ay
	goto f
ax:
	ay = (int32(uint32(aa&65472)>>6) + -1) & 65535
	goto m
au:
	q = 2
	r = T
	goto f
at:
	if uint32(aa) < 16448 {
		goto ax
	}
	if uint32(aa) < 32704 {
		goto ay
	}
	if uint32(J) < uint32(b) {
		goto az
	}
	q = p
	r = p
	goto f
av:
	if uint32(b) <= uint32(J) {
		q = p
		r = T
		goto f
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(c+J<<1))))
	q = 2
	r = T<<16 | bW + -1073741824
	goto f
aw:
	a7 = S + 3
	if uint32(b) <= uint32(a7) {
		q = p
		r = T
		goto f
	}
	a8 = 1
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(c+J<<(uint(a8)%32)))))
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c+a7<<(uint(a8)%32)))))
	q = 2
	r = bU<<16 | bV
	goto f
ay:
	if uint32(b) <= uint32(J) {
		q = p
		r = p
		goto f
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+J<<1))))
	ay = (aa&32704+-16448)&65472<<10 | bZ
	goto m
az:
	a9 = S + 3
	if uint32(b) <= uint32(a9) {
		q = p
		r = p
		goto f
	}
	ba = 1
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(c+J<<(uint(ba)%32)))))
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(c+a9<<(uint(ba)%32)))))
	ay = bX<<16 | bY
	goto m
aA:
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+ap<<1))))
	D = ao<<16 + k + b4 + -1073741821
	goto j
al:
	bc = k + 3
	if uint32(b) <= uint32(bc) {
		d = bb
		e = G
		goto a
	}
	bd = 1
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+ap<<(uint(bd)%32)))))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+bc<<(uint(bd)%32)))))
	D = k + (b2<<16 | b3) + 4
	goto j
ak:
	if uint32(ap) < uint32(b) {
		goto aA
	}
	goto q
aj:
	K = k + 2
	ab = int32(*(*int16)(unsafe.Add(a, uint32(c+R<<1))))
	if -1 < ab {
		goto aB
	}
	U = ab & 32767
	if uint32(U) < 16384 {
		goto aC
	}
	if U != 32767 {
		goto aD
	}
	if uint32(K) < uint32(b) {
		goto aE
	}
	t = s
	u = U
	goto e
n:
	t = 3
	u = az
	goto e
aF:
	az = (int32(uint32(ab&65472)>>6) + -1) & 65535
	goto n
aC:
	t = 2
	u = U
	goto e
aB:
	if uint32(ab) < 16448 {
		goto aF
	}
	if uint32(ab) < 32704 {
		goto aG
	}
	if uint32(K) < uint32(b) {
		goto aH
	}
	t = s
	u = s
	goto e
aD:
	if uint32(b) <= uint32(K) {
		t = s
		u = U
		goto e
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+K<<1))))
	t = 2
	u = U<<16 | b7 + -1073741824
	goto e
aE:
	bf = k + 3
	if uint32(b) <= uint32(bf) {
		t = s
		u = U
		goto e
	}
	bg = 1
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+K<<(uint(bg)%32)))))
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+bf<<(uint(bg)%32)))))
	t = 2
	u = b5<<16 | b6
	goto e
aG:
	if uint32(b) <= uint32(K) {
		t = s
		u = s
		goto e
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(c+K<<1))))
	az = (ab&32704+-16448)&65472<<10 | ca
	goto n
aH:
	bh = k + 3
	if uint32(b) <= uint32(bh) {
		t = s
		u = s
		goto e
	}
	bi = 1
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+K<<(uint(bi)%32)))))
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+bh<<(uint(bi)%32)))))
	az = b8<<16 | b9
	goto n
x:
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(l1))) = aB
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ac&65535 + -49
	d = aB
	e = H
	goto a
y:
	L = C + 2
	ae = int32(*(*int16)(unsafe.Add(a, uint32(c+ad<<1))))
	if -1 < ae {
		goto aI
	}
	V = ae & 32767
	if uint32(V) < 16384 {
		goto aJ
	}
	if V != 32767 {
		goto aK
	}
	if uint32(L) < uint32(b) {
		goto aL
	}
	w = v
	x = V
	goto d
o:
	w = 3
	x = aA
	goto d
aM:
	aA = (int32(uint32(ae&65472)>>6) + -1) & 65535
	goto o
aJ:
	w = 2
	x = V
	goto d
aI:
	if uint32(ae) < 16448 {
		goto aM
	}
	if uint32(ae) < 32704 {
		goto aN
	}
	if uint32(L) < uint32(b) {
		goto aO
	}
	w = v
	x = v
	goto d
aK:
	if uint32(b) <= uint32(L) {
		w = v
		x = V
		goto d
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(c+L<<1))))
	w = 2
	x = V<<16 | ch + -1073741824
	goto d
aL:
	bn = C + 3
	if uint32(b) <= uint32(bn) {
		w = v
		x = V
		goto d
	}
	bo = 1
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(c+L<<(uint(bo)%32)))))
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(c+bn<<(uint(bo)%32)))))
	w = 2
	x = cf<<16 | cg
	goto d
aN:
	if uint32(b) <= uint32(L) {
		w = v
		x = v
		goto d
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(c+L<<1))))
	aA = (ae&32704+-16448)&65472<<10 | ck
	goto o
aO:
	bp = C + 3
	if uint32(b) <= uint32(bp) {
		w = v
		x = v
		goto d
	}
	bq = 1
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(c+L<<(uint(bq)%32)))))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(c+bp<<(uint(bq)%32)))))
	aA = ci<<16 | cj
	goto o
w:
	bs = 1
	N = D + bs
	af = int32(*(*int16)(unsafe.Add(a, uint32(c+D<<(uint(bs)%32)))))
	if -1 < af {
		goto aP
	}
	W = af & 32767
	if uint32(W) < 16384 {
		goto aQ
	}
	if W != 32767 {
		goto aR
	}
	if uint32(N) < uint32(b) {
		goto aS
	}
	z = y
	A = W
	goto c
p:
	z = 3
	A = aD
	goto c
aT:
	aD = (int32(uint32(af&65472)>>6) + -1) & 65535
	goto p
aQ:
	z = 2
	A = W
	goto c
aP:
	if uint32(af) < 16448 {
		goto aT
	}
	if uint32(af) < 32704 {
		goto aU
	}
	if uint32(N) < uint32(b) {
		goto aV
	}
	z = y
	A = y
	goto c
aR:
	if uint32(b) <= uint32(N) {
		z = y
		A = W
		goto c
	}
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(c+N<<1))))
	z = 2
	A = W<<16 | cq + -1073741824
	goto c
aS:
	bt = D + 2
	if uint32(b) <= uint32(bt) {
		z = y
		A = W
		goto c
	}
	bu = 1
	co = int32(*(*uint16)(unsafe.Add(a, uint32(c+N<<(uint(bu)%32)))))
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(c+bt<<(uint(bu)%32)))))
	z = 2
	A = co<<16 | cp
	goto c
aU:
	if uint32(b) <= uint32(N) {
		z = y
		A = y
		goto c
	}
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(c+N<<1))))
	aD = (af&32704+-16448)&65472<<10 | ct
	goto p
aV:
	bv = D + 2
	if uint32(b) <= uint32(bv) {
		z = y
		A = y
		goto c
	}
	bw = 1
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(c+N<<(uint(bw)%32)))))
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(c+bv<<(uint(bw)%32)))))
	aD = cr<<16 | cs
	goto p
}
func Fn2903(m *base.Module, l0 int32) int32 {
	a := m.M
	var G, ai, b, i, H, I, aj, ak, J, al, am, an, j, g, n, ao int32
	var ap, aq, ar, as, o, K, at, L, d, au, av, N, O, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, k, f, p, aH, aI, aJ, aK, aL int32
	var q, P, aM, Q, e, aN, aO, R, S, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, T, a1, U, r, a2, a3, V, W, a4, X, Y int32
	var Z, a5, l, a6, a7, a8, E, s, t, u, v, w, aa, ab, x, y int32
	var z, A, B, c, a9, h, F, ac, ba, bb, bc, ad, ae, bd, be, bf int32
	var bg, af, ag, bh, ah int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int64
	var by, bz, C, D, bA int64
	G = 0
	ai = m.G0
	b = ai - 128
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	I = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.Env.PyEval_RestoreThread(m, ak)
	a = m.M
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[6]))) = aj
	al = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[9]))))
	if al == G {
		goto j
	}
	Fn186(m)
	a = m.M
j:
	am = *(*int32)(unsafe.Add(a, uint32(I)))
	an = *(*int32)(unsafe.Add(a, uint32(I)+4))
	j = m.Env.PyUnicode_FromStringAndSize(m, am, an)
	a = m.M
	if j == 0 {
		goto k
	}
	g = m.Env.PyImport_Import(m, j)
	a = m.M
	if g != 0 {
		goto d
	}
	n = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if n == 0 {
		goto l
	}
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[0])))
	if aq == 2 {
		goto m
	}
	Fn187(m, b+127)
	a = m.M
m:
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[1])))
	if ap == as {
		goto n
	}
	o = b + 88
	K = 0
	at = m.G0
	L = 48
	d = at - L
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(K)
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(au)
	Fn3039(m, d+36, d+47)
	a = m.M
	bi = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = bl
	m.G0 = d + L
	bm = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
d:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	if g != 0 {
		goto o
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+17))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+11)) = ax
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(b)+45)))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ay)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(az)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	x = aC
	y = aA
	z = aB
	A = aD
	D = bq
	B = aE
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bA = *(*int64)(unsafe.Add(a, uint32(c)))
	if bA == 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if a9 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+32))
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if F == 0 {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if ac == 0 {
		goto q
	}
	m.T0[ac].(func(*base.Module, int32))(m, F)
	a = m.M
q:
	ba = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ba == 0 {
		goto a
	}
	m.Env.Free(m, F)
	a = m.M
a:
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+9)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(b)+11))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = be
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = D
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	*(*uint16)(unsafe.Add(a, uint32(c)+37)) = uint16(bf)
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	*(*uint8)(unsafe.Add(a, uint32(c)+39)) = uint8(bg)
	ah = 0
r:
	m.G0 = b + 128
	return ah
n:
	Fn193(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn189(m, b+16)
	a = m.M
	goto d
k:
	av = m.G1
	Fn167(m, av+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bh = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = f
	ah = 1
	goto r
t:
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
o:
	aF = *(*int32)(unsafe.Add(a, uint32(H)))
	aG = *(*int32)(unsafe.Add(a, uint32(H)+4))
	k = m.Env.PyUnicode_FromStringAndSize(m, aF, aG)
	a = m.M
	if k == 0 {
		goto u
	}
	f = m.Env.PyObject_GetAttr(m, g, k)
	a = m.M
	if f != 0 {
		goto f
	}
	p = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if p == 0 {
		goto v
	}
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[0])))
	if aJ == 2 {
		goto w
	}
	Fn187(m, b+127)
	a = m.M
w:
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[1])))
	if aI == aL {
		goto x
	}
	q = b + 88
	P = 0
	aM = m.G0
	Q = 48
	e = aM - Q
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(P)
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(aN)
	Fn3039(m, e+36, e+47)
	a = m.M
	br = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = bu
	m.G0 = e + Q
	bv = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = by
f:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto g
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if f != 0 {
		goto y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+49))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+11)) = aQ
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(b)+77)))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aR)
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+79)))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(aS)
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bz = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	s = aV
	t = aT
	u = aU
	v = aW
	C = bz
	w = aX
z:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		x = s
		y = t
		z = u
		A = v
		D = C
		B = w
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		x = s
		y = t
		z = u
		A = v
		D = C
		B = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	x = s
	y = t
	z = u
	A = v
	D = C
	B = w
	goto c
x:
	Fn193(m, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn189(m, b+48)
	a = m.M
	goto f
u:
	aO = m.G1
	Fn167(m, aO+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+84))
	if aZ < 0 {
		goto A
	}
	a0 = m.G35
	T = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < T {
		goto B
	}
	a1 = m.G35
	*(*int32)(unsafe.Add(a, uint32(a1))) = T + 1
B:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = U + 1
C:
	r = m.Env.Malloc(m, int32(8))
	a = m.M
	if r == 0 {
		goto s
	}
	a2 = m.G35
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	a3 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if V <= 1073741823 {
		goto D
	}
	E = a3 + 526372
h:
	s = r
	t = 0
	u = E
	v = 1
	C = 0
	w = 0
	goto z
E:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	a8 = m.G1
	E = a8 + 526372
	goto h
A:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto i
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	l = *(*int32)(unsafe.Add(a, uint32(a5)))
	if l == 0 {
		goto b
	}
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[6])))
	if 0 < a7 {
		goto t
	}
	Fn224(m, l)
	a = m.M
	goto b
D:
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	a4 = m.G1
	if W == 0 {
		goto E
	}
	E = a4 + 526372
	goto h
p:
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[6])))
	if !(0 < bc) {
		Fn224(m, h)
		a = m.M
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
}
func Fn2941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, b, z, A, B, C, e, f, s, Z, aa, ab, D, t, g, E int32
	var F, ac, l, n, G, ad, ae, H, h, o, af, ag, ah, I, ai, aj int32
	var ak, al, am, an, ao, i, u, J, ap, aq, ar, K, L, k, v, p int32
	var N, as, at, au, O, av, aw, ax, ay, az, j, w, P, aA, aB, aC int32
	var Q, R, aD, aE, aF, aG, aH, x, aI, c, S, T, aJ, y, aK, d int32
	var U, V, aL, q int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, r, aV, aW, aX, aY, aZ, W int64
	var X, a0 int64
	_ = ac
	Y = m.G0
	b = Y - 128
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn2898(m, b+72, z, A, B, l2, l3)
	a = m.M
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == -1 {
		goto h
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(Z)
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(b)+85)))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if uint32((l2+-48)&255) < 10 {
		goto e
	}
	D = l2 & 255
	switch D + -73 {
	case 0, 5:
		goto e
	case 1, 2, 3, 4:
		goto i
	default:
	}
	if D == 45 {
		goto e
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = 11
	switch s + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
a:
	m.G0 = b + 128
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	goto a
l:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	goto a
m:
	y = m.G1
	aK = m.G0
	d = aK - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 461777
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y + 524308
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 127
	U = m.G2
	X = 32
	V = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(U+28)<<(uint(X)%64) | base.I64_extend_i32_u(d+V)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(U+V)<<(uint(X)%64) | base.I64_extend_i32_u(d)
	aL = m.G1
	Fn217(m, aL+3518, d+16, y+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	x = m.G1
	aI = m.G0
	c = aI - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 461777
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x + 524308
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 127
	S = m.G2
	W = 32
	T = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(S+28)<<(uint(W)%64) | base.I64_extend_i32_u(c+T)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(S+T)<<(uint(W)%64) | base.I64_extend_i32_u(c)
	aJ = m.G1
	Fn217(m, aJ+3518, c+16, x+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aH = m.G1
	Fn225(m, b+80, aH+202290, 13)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn194(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aF = m.G1
	aG = m.G1
	Fn296(m, aG+76155, 43, aF+524252)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(aD)
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ab
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	goto a
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	if uint32(e) < uint32(f) {
		goto f
	}
	if uint32(A) < uint32(e) {
		goto f
	}
	g = e - f
	E = z + f
	F = 1
	if C&F != 0 {
		goto q
	}
	ac = base.B2i32(e == f)
	if e == f {
		n = F
		goto g
	}
	l = m.Env.Malloc(m, g)
	a = m.M
	if l == 0 {
		goto p
	}
	if g == 0 {
		n = l
		goto g
	}
	base.MemoryCopy(m, l, E, g)
	n = l
g:
	G = m.G1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[66]))))
	if ad != 3 {
		goto r
	}
	I = G + 524076
s:
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	aj = m.G8
	Fn222(m, b+72, aj, ai)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ak != 1 {
		goto t
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	if e == f {
		goto u
	}
	m.Env.Free(m, n)
	a = m.M
u:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 4294967296
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 524284
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 112
	am = Fn435(m, b+72, b+8)
	a = m.M
	if am != 0 {
		goto n
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+116))
	an = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ao == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	u = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if u == 0 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if J == 0 {
		goto w
	}
	m.T0[J].(func(*base.Module, int32))(m, u)
	a = m.M
w:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ap == 0 {
		goto b
	}
	m.Env.Free(m, u)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto a
q:
	Fn2890(m, b+72, E, g, 0, l2, l3)
	a = m.M
	r = *(*int64)(unsafe.Add(a, uint32(b)+80))
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == -3 {
		goto l
	}
	switch p + 2 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	Fn456(m, b+72, b+8)
	a = m.M
	if p == 0 {
		goto z
	}
	m.Env.Free(m, v)
	a = m.M
z:
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if at != 0 {
		goto A
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	q = au
	goto d
r:
	ae = m.G0
	H = 16
	h = ae - H
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o + 524172
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o + 67804
	af = m.G2
	Fn196(m, b+72, o+524036, af+345, o+202290, 13, h+4)
	a = m.M
	m.G0 = h + H
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ag != 0 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	I = ah
	goto s
t:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = g
	q = k
	goto d
v:
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[6])))
	if !(0 < ar) {
		Fn224(m, i)
		a = m.M
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
A:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 4294967296
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw + 524284
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 112
	ax = Fn435(m, b+8, b+72)
	a = m.M
	if ax != 0 {
		goto m
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+116))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+112))
	az = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if az == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if w == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if P == 0 {
		goto C
	}
	m.T0[P].(func(*base.Module, int32))(m, w)
	a = m.M
C:
	aA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aA == 0 {
		goto c
	}
	m.Env.Free(m, w)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto a
y:
	O = m.Env.PyLong_FromLongLong(m, r)
	a = m.M
	if O != 0 {
		q = O
		goto d
	}
	av = m.G1
	Fn167(m, av+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	N = m.Env.PyFloat_FromDouble(m, base.F64_reinterpret_i64(r))
	a = m.M
	if N != 0 {
		q = N
		goto d
	}
	as = m.G1
	Fn167(m, as+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[6])))
	if !(0 < aC) {
		Fn224(m, j)
		a = m.M
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
k:
	if f == 0 {
		goto a
	}
	m.Env.Free(m, e)
	a = m.M
	goto a
j:
	if f == 0 {
		goto a
	}
	m.Env.Free(m, e)
	a = m.M
	goto a
}
func Fn2996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a4, b, w, x, a5, Y, y, Z, aq, ar, as, z, A, a6, B, aa int32
	var e, h, r, ab, at, a7, C, D, a8, au, s, E, a9, F, ba, p int32
	var ac, av, aw, bb, ax, ad, ay, ae, bc, bd, be, bf, bg, bh, G, az int32
	var aA, af, bi, aB, i, H, ag, t, I, u, aC, bj, J, K, bk, aD int32
	var v, bl, ah, bm, c, bn, bo, bp, bq, br, aE, aF, aG, ai, aH, aI int32
	var aJ, aj, aK, bs, L, bt, q, ak, aL, bu, aM, al, bv, bw, bx, by int32
	var bz, am, aN, aO, f, an, aP, aQ, N, O, aR, bA, j, bB, k, l int32
	var ao, P, aS, bC, Q, R, bD, aT, g, ap, aU, aV, aW, bE, n, bF int32
	var S, T, aX, d, aY, aZ, a0, bG, o, bH, a1, a2, U, V, W int32
	var bI, X, a3 int64
	a4 = m.G0
	b = a4 - 32
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 != 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w == -1 {
		goto p
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = a5
	h = x
	r = w
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	if l3&255 != 0 {
		aB = x
		i = e
		goto j
	}
	ab = 0
	if e == ab {
		d = ab
		goto c
	}
	at = e << 2
	a7 = *(*int32)(unsafe.Add(a, uint32(h+at+-4)))
	if a7 == 0 {
		goto r
	}
	d = e
c:
	if uint32(int32(uint32(r)>>2)) <= uint32(d) {
		U = h
		V = r
		W = d
		goto d
	}
	if uint32(r) < uint32(d) {
		goto s
	}
	if r != 0 {
		goto t
	}
	U = h
	V = 0
	W = d
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(l0))) = V
a:
	m.G0 = b + 32
	return
k:
	a2 = 0
	U = a1
	V = a2
	W = a2
	goto d
l:
	if 4294967293 < uint32(w+-1) {
		goto a
	}
	m.Env.Free(m, aX)
	a = m.M
	goto a
e:
	ao = 0
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == ao {
		g = ao
		goto f
	}
	aS = k << 2
	bC = *(*int32)(unsafe.Add(a, uint32(l+aS+-4)))
	if bC == 0 {
		goto u
	}
	g = k
f:
	if uint32(g) < uint32(int32(uint32(P)>>2)) {
		goto v
	}
	S = P
	T = l
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	if l2 == 0 {
		goto a
	}
	aX = aB
	goto l
b:
	if uint32(f) < uint32(int32(uint32(I)>>2)) {
		goto w
	}
	N = I
	O = t
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
	aX = Y
	goto l
x:
	Fn194(m, 4, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aO = m.G1
	Fn217(m, aO+201954, 35, aO+521316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 17179869184
	goto a
A:
	aE = 2
	aF = 31
	aG = 0
	ai = l2 << (uint(aE) % 32)
	aH = aG
B:
	aI = H + ai
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = int32(int64(aJ<<(uint(l3&aF)%32)) | int64(aH))
	aj = int32(uint32(aJ) >> (uint((aG-l3)&aF) % 32))
	aK = ai + 4
	if i<<(uint(aE)%32) != aK {
		ai = aK
		aH = aj
		goto B
	}
	if aj == 0 {
		k = i
		l = H
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i != bs {
		am = H
		goto m
	}
	L = b + 8
	bt = m.G0
	q = bt - 16
	m.G0 = q
	ak = 4
	aL = *(*int32)(unsafe.Add(a, uint32(L)))
	bu = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aM = aL << 1
	if uint32(ak) < uint32(aM) {
		goto C
	}
	al = ak
D:
	Fn2992(m, q+ak, aL, bu, al)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bv != 1 {
		goto E
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn257(m, bw, bx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	v = 0
	bl = m.G1
	ah = bl + 524940
	bm = m.G0
	c = bm - 32
	m.G0 = c
	if uint32(v) < uint32(l2) {
		goto G
	}
	bn = m.G2
	X = base.I64_extend_i32_u(bn+32) << 32
	if uint32(l2) <= uint32(v) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = X | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = X | base.I64_extend_i32_u(c+8)
	bo = m.G1
	Fn217(m, bo+1206, c+16, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	ag = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if u == ag {
		f = ag
		goto b
	}
	aC = u << 2
	bj = *(*int32)(unsafe.Add(a, uint32(t+aC+-4)))
	if bj == 0 {
		goto J
	}
	f = u
	goto b
j:
	if uint32(i) < uint32(l2) {
		goto F
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l2 != i {
		goto A
	}
	k = l2
	l = H
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar
	s = *(*int32)(unsafe.Add(a, uint32(y)+8))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	a9 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if uint32(s) <= uint32(Z+E) {
		goto L
	}
	F = b + 20
	ba = m.G0
	p = ba - 16
	m.G0 = p
	ac = s + 1
	if uint32(s) <= uint32(ac) {
		goto M
	}
	av = 0
	Fn257(m, av, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	C = at
	D = e & 1073741823
N:
	if C == 0 {
		d = ab
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h+-4+C)))
	if a8 == 0 {
		C = C + -4
		D = D + -1
		goto N
	}
	if uint32(D) < uint32(e) {
		goto O
	}
	au = e
P:
	d = au
	goto c
Q:
	if l3&255 != 0 {
		goto z
	}
	a1 = 4
	goto k
p:
	A = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if A == 0 {
		goto Q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(x+4)))
	B = A << 2
	aa = m.Env.Malloc(m, B)
	a = m.M
	if aa == 0 {
		goto x
	}
	if B == 0 {
		goto R
	}
	base.MemoryCopy(m, aa, a6, B)
R:
	e = A
	h = aa
	r = A
	goto q
o:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w == -1 {
		goto S
	}
	y = l1
T:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 536870910 <= uint32(Z) {
		goto y
	}
	aq = 2
	ar = Z + aq
	as = ar << (uint(aq) % 32)
	z = m.Env.Malloc(m, as)
	a = m.M
	if z != 0 {
		goto K
	}
	Fn194(m, 4, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	y = Y
	goto T
O:
	au = D
	goto P
i:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af + s
	if l3&255 == 0 {
		goto I
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aB = Y
	i = bi
	goto j
n:
	aA = s << 2
	if aA == 0 {
		af = G
		goto i
	}
	base.MemoryCopy(m, az+G<<2, a9, aA)
	af = G
	goto i
L:
	if s == 0 {
		af = E
		goto i
	}
	G = E
	az = z
	goto n
U:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	G = bh
	az = bg
	goto n
M:
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	bb = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ax = aw << 1
	if uint32(ac) < uint32(ax) {
		goto V
	}
	ad = ac
W:
	ay = 4
	if uint32(ay) < uint32(ad) {
		goto X
	}
	ae = ay
Y:
	Fn2992(m, p+4, aw, bb, ae)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bc != 1 {
		goto Z
	}
	bd = *(*int32)(unsafe.Add(a, uint32(p)+8))
	be = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn257(m, bd, be)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ad = ax
	goto W
X:
	ae = ad
	goto Y
Z:
	bf = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(F))) = ae
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bf
	m.G0 = p + 16
	goto U
J:
	J = aC
	K = u & 1073741823
aa:
	if J == 0 {
		f = ag
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(t+-4+J)))
	if bk == 0 {
		J = J + -4
		K = K + -1
		goto aa
	}
	if uint32(K) < uint32(u) {
		goto ab
	}
	aD = u
ac:
	f = aD
	goto b
ab:
	aD = K
	goto ac
H:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = X | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = X | base.I64_extend_i32_u(c+8)
	br = m.G1
	Fn217(m, br+1881, c+16, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	bp = m.G2
	a3 = base.I64_extend_i32_u(bp+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a3 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a3 | base.I64_extend_i32_u(c+8)
	bq = m.G1
	Fn217(m, bq+1824, c+16, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(am+i<<2))) = aj
	aN = i + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN
	k = aN
	l = am
	goto e
ad:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = bz
	goto m
C:
	al = aM
	goto D
E:
	by = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(L))) = al
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = by
	m.G0 = q + 16
	goto ad
ae:
	Fn194(m, 4, aP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	aR = m.G1
	bA = m.G0
	j = bA - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aR + 207800
	bB = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(bB)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aR + 530584
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn2771(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if uint32(I) < uint32(f) {
		goto af
	}
	an = 0
	if I == an {
		N = an
		O = t
		goto h
	}
	if f == 0 {
		m.Env.Free(m, t)
		a = m.M
		N = an
		O = 4
		goto h
	}
	aP = f << 2
	aQ = m.Env.Realloc(m, t, aP)
	a = m.M
	if aQ == 0 {
		goto ae
	}
	N = f
	O = aQ
	goto h
u:
	Q = aS
	R = k & 1073741823
ag:
	if Q == 0 {
		g = ao
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l+-4+Q)))
	if bD == 0 {
		Q = Q + -4
		R = R + -1
		goto ag
	}
	if uint32(R) < uint32(k) {
		goto ah
	}
	aT = k
ai:
	g = aT
	goto f
ah:
	aT = R
	goto ai
v:
	if uint32(P) < uint32(g) {
		goto aj
	}
	ap = 0
	if P == ap {
		S = ap
		T = l
		goto g
	}
	if g != 0 {
		goto ak
	}
	m.Env.Free(m, l)
	a = m.M
	S = ap
	T = 4
	goto g
aj:
	aW = m.G1
	bE = m.G0
	n = bE - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aW + 207800
	bF = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(bF)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = aW + 530584
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn2771(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	aU = g << 2
	aV = m.Env.Realloc(m, l, aU)
	a = m.M
	if aV != 0 {
		S = g
		T = aV
		goto g
	}
	Fn194(m, 4, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn194(m, 4, aY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	a0 = m.G1
	bG = m.G0
	o = bG - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = a0 + 207800
	bH = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+28)) = uint16(bH)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = a0 + 530584
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	Fn2771(m, o+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if d == 0 {
		m.Env.Free(m, h)
		a = m.M
		a1 = 4
		goto k
	}
	aY = d << 2
	aZ = m.Env.Realloc(m, h, aY)
	a = m.M
	if aZ == 0 {
		goto al
	}
	U = aZ
	V = d
	W = d
	goto d
}
func Fn3016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, ah, s, ai, d, N, bz, aj, ak, O, y, al, am, an, ao, bA int32
	var t, c, z, ap, bB, bC, aq, ar, as, bD, bE, at, g, bF, bG, au int32
	var A, av, o, e, aw, ax, P, u, B, ay, az, aA, aB, Q, aC, aD int32
	var aE, aF, bH, C, bI, b, bJ, bK, bL, bM, bN, bO, bP, aG, D, aH int32
	var R, aI, aJ, bQ, S, aK, aL, aM, aN, bR, T, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, bS, bT, U, E, aW, aX, bU, bV, aY, h, bW, bX, bY int32
	var bZ, aZ, i, b0, b1, F, V, f, G, b2, k, W, a0, b3, a1, X int32
	var b4, b5, b6, b7, a2, a3, H, v, w, b8, a4, I, a5, Y, b9, Z int32
	var l, aa, a6, a7, a8, ca, j, cb, a9, ab, cc, ac, J, ba, ad, cd int32
	var n, bb, bc, p, q, r, ce int32
	var cf, K, bd, cg, be, bf, bg, bh, ae, bi, bj, bk, bl, af, bm, bn int64
	var ch, ci, bo, bp, bq, cj, ck, br, ag, bs, cl, cm, bt, bu, L, bv int64
	var bw, bx, by, cn int64
	x = l3 + -1
	if l3 == 0 {
		goto i
	}
	ah = l3 + -2
	if l3 == 1 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = s - l3
	d = ai + 1
	if 1073741823 < uint32(d) {
		goto b
	}
	N = d << 2
	if 2147483645 <= uint32(N) {
		goto b
	}
	if d != 0 {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = bz
	V = 0
	f = 4
	G = s
l:
	if G != F {
		goto m
	}
	b2 = m.G0
	k = b2 - 16
	m.G0 = k
	W = 4
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = a0 << 1
	if uint32(W) < uint32(a1) {
		goto n
	}
	X = W
o:
	Fn2992(m, k+W, a0, b3, X)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if b4 != 1 {
		goto p
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn257(m, b5, b6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bY = m.G1
	bZ = m.G0
	aZ = 32
	i = bZ - aZ
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ah
	b0 = m.G2
	by = base.I64_extend_i32_u(b0+aZ) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = by | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = by | base.I64_extend_i32_u(i+12)
	b1 = m.G1
	Fn217(m, b1+1375, i+16, bY+525020)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bU = m.G1
	bV = m.G0
	aY = 32
	h = bV - aY
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = x
	bW = m.G2
	bx = base.I64_extend_i32_u(bW+aY) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bx | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bx | base.I64_extend_i32_u(h+12)
	bX = m.G1
	Fn217(m, bX+1375, h+16, bU+525004)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aX = m.G1
	Fn217(m, aX+201954, 35, aX+521316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aj = 2
	ak = *(*int32)(unsafe.Add(a, uint32(l2+x<<(uint(aj)%32))))
	cf = int64(*(*uint32)(unsafe.Add(a, uint32(l2+ah<<(uint(aj)%32)))))
	O = m.Env.Calloc(m, N, int32(1))
	a = m.M
	if O == 0 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = 2
	am = l3 << (uint(al) % 32)
	an = l3 & 1
	ao = l3 & 536870910
	K = base.I64_extend_i32_u(ak)
	bd = K << 32
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = 0
	c = s
	z = y + (s<<(uint(al)%32) - am)
	ap = d
r:
	if c != 0 {
		goto s
	}
	bB = m.G1
	bC = m.G1
	Fn296(m, bC+76155, 43, bB+525036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn194(m, 4, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if c == 1 {
		goto t
	}
	aq = y + c<<2
	ar = *(*int32)(unsafe.Add(a, uint32(aq+-4)))
	cg = int64(*(*uint32)(unsafe.Add(a, uint32(aq+-8))))
	if uint32(t) < uint32(ak) {
		goto u
	}
	as = -1
	be = base.I64_extend_i32_u(ar) + base.I64_extend_i32_u(t)
	if 4294967295 < uint64(be) {
		o = as
		goto c
	}
	au = as
	ae = be
v:
	bi = 0 - bd + ae<<32 + cg
	A = au
	bj = ae
w:
	bk = bi + bd
	if uint64(base.I64_extend_i32_u(A)*cf) <= uint64(bk) {
		o = A
		goto c
	}
	av = A + -1
	bl = bj + K
	if uint64(bl) < 4294967296 {
		bi = bk
		A = av
		bj = bl
		goto w
	}
	o = av
c:
	e = ap + -1
	if uint32(c) < uint32(e) {
		goto x
	}
	aw = e << 2
	if c == e {
		U = o
		goto d
	}
	ax = y + aw
	af = base.I64_extend_i32_u(o)
	P = 0
	bm = 4294967295
	if x == P {
		bs = bm
		aC = P
		goto y
	}
	u = z
	B = l2
	bn = bm
	ay = P
z:
	ch = int64(*(*uint32)(unsafe.Add(a, uint32(u))))
	ci = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
	bo = -8589934591
	bp = bn + ch - af*ci + bo
	*(*uint32)(unsafe.Add(a, uint32(u))) = uint32(bp)
	az = 4
	aA = u + az
	bq = 32
	cj = int64(*(*uint32)(unsafe.Add(a, uint32(aA))))
	ck = int64(*(*uint32)(unsafe.Add(a, uint32(B+az))))
	br = int64(uint64(bp)>>(uint(bq)%64)) + cj - af*ck + bo
	*(*uint32)(unsafe.Add(a, uint32(aA))) = uint32(br)
	ag = int64(uint64(br) >> (uint(bq) % 64))
	aB = 8
	Q = ay + 2
	if ao != Q {
		u = u + aB
		B = B + aB
		bn = ag
		ay = Q
		goto z
	}
	if an == 0 {
		bu = ag
		goto A
	}
	bs = ag
	aC = Q
y:
	aD = aC << 2
	aE = ax + aD
	cl = int64(*(*uint32)(unsafe.Add(a, uint32(aE))))
	cm = int64(*(*uint32)(unsafe.Add(a, uint32(l2+aD))))
	bt = bs + cl - af*cm + -8589934591
	*(*uint32)(unsafe.Add(a, uint32(aE))) = uint32(bt)
	bu = int64(uint64(bt) >> 32)
A:
	if uint32(base.I32_wrap_i64(bu)^-1) <= uint32(t) {
		U = o
		goto d
	}
	if x != 0 {
		goto B
	}
	aF = 0
	aS = aF
	aT = aF
C:
	aU = aS << 2
	aV = ax + aU
	bS = *(*int32)(unsafe.Add(a, uint32(l2+aU)))
	bT = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = bS + bT + aT
D:
	U = o + -1
d:
	*(*int32)(unsafe.Add(a, uint32(O+aw))) = U
	E = c + -1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	aW = *(*int32)(unsafe.Add(a, uint32(y+E<<2)))
	if e == 0 {
		F = bA
		V = aW
		f = O
		G = E
		goto l
	}
	t = aW
	c = E
	z = z + -4
	ap = e
	goto r
u:
	bg = base.I64_extend_i32_u(t)<<32 | base.I64_extend_i32_u(ar)
	bh = base.I64_div_u_s(bg, K)
	au = base.I32_wrap_i64(bh)
	ae = bg - bh*K
	goto v
t:
	bD = m.G1
	bE = m.G0
	at = 32
	g = bE - at
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = -1
	bF = m.G2
	bf = base.I64_extend_i32_u(bF+at) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bf | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bf | base.I64_extend_i32_u(g+12)
	bG = m.G1
	Fn217(m, bG+1375, g+16, bD+525052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aG = 0
	D = aG
	aH = aG
E:
	R = z + D
	aI = l2 + D
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	bQ = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aJ + bQ
	aK = S + aH
	*(*int32)(unsafe.Add(a, uint32(R))) = aK
	aL = 4
	aM = R + aL
	aN = *(*int32)(unsafe.Add(a, uint32(aI+aL)))
	bR = *(*int32)(unsafe.Add(a, uint32(aM)))
	T = aN + bR
	aO = 1
	aP = T + (base.B2i32(uint32(S) < uint32(aJ))|base.B2i32(uint32(aK) < uint32(S)))&aO
	*(*int32)(unsafe.Add(a, uint32(aM))) = aP
	aQ = (base.B2i32(uint32(T) < uint32(aN)) | base.B2i32(uint32(aP) < uint32(T))) & aO
	aR = D + 8
	if am&-8 != aR {
		D = aR
		aH = aQ
		goto E
	}
	if an == 0 {
		goto D
	}
	aS = ao
	aT = aQ
	goto C
x:
	bH = m.G1
	C = bH + 525068
	bI = m.G0
	b = bI - 32
	m.G0 = b
	if uint32(c) < uint32(e) {
		goto F
	}
	if uint32(c) < uint32(c) {
		goto G
	}
	bJ = m.G2
	L = base.I64_extend_i32_u(bJ+32) << 32
	if uint32(e) <= uint32(c) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L | base.I64_extend_i32_u(b+8)
	bK = m.G1
	Fn217(m, bK+1206, b+16, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L | base.I64_extend_i32_u(b+8)
	bP = m.G1
	Fn217(m, bP+1881, b+16, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	bN = m.G2
	bw = base.I64_extend_i32_u(bN+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bw | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bw | base.I64_extend_i32_u(b+8)
	bO = m.G1
	Fn217(m, bO+1881, b+16, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	bL = m.G2
	bv = base.I64_extend_i32_u(bL+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bv | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bv | base.I64_extend_i32_u(b+8)
	bM = m.G1
	Fn217(m, bM+1824, b+16, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	w = H + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	b8 = *(*int32)(unsafe.Add(a, uint32(v+w<<2+-4)))
	if b8 != 0 {
		l = w
		goto f
	}
	a4 = 2
	I = H << (uint(a4) % 32)
	a5 = H + a4
I:
	if I != -4 {
		goto J
	}
	Z = 0
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Z
	l = Z
f:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(int32(uint32(aa)>>2)) <= uint32(l) {
		goto g
	}
	if uint32(aa) < uint32(l) {
		goto L
	}
	if aa == 0 {
		goto g
	}
	if l != 0 {
		goto M
	}
	m.Env.Free(m, v)
	a = m.M
	a9 = 4
N:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a9
g:
	ab = 0
	if d != 0 {
		goto O
	}
	p = 0
	q = f
	r = ab
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ce
	cn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cn
	return
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(a3+G<<2))) = V
	H = G
	v = a3
	goto e
P:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(a2+F<<2))) = V
	H = F
	v = a2
	goto e
n:
	X = a1
	goto o
p:
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = b7
	m.G0 = k + 16
	goto P
Q:
	if uint32(w) < uint32(Y) {
		l = w
		goto f
	}
	Z = Y
	goto K
J:
	Y = a5 + -1
	b9 = *(*int32)(unsafe.Add(a, uint32(v+I)))
	if b9 == 0 {
		I = I + -4
		a5 = Y
		goto I
	}
	goto Q
L:
	a8 = m.G1
	ca = m.G0
	j = ca - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a8 + 207800
	cb = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(cb)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = a8 + 530584
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn2771(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	a6 = l << 2
	a7 = m.Env.Realloc(m, v, a6)
	a = m.M
	if a7 != 0 {
		a9 = a7
		goto N
	}
	Fn194(m, 4, a6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn194(m, 4, bb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cc = *(*int32)(unsafe.Add(a, uint32(f+d<<2+-4)))
	if cc != 0 {
		p = d
		q = f
		r = d
		goto a
	}
	ac = 2
	J = s<<(uint(ac)%32) - l3<<(uint(ac)%32)
	ba = ai + ac
S:
	if J == -4 {
		goto T
	}
	ad = ba + -1
	cd = *(*int32)(unsafe.Add(a, uint32(f+J)))
	if cd != 0 {
		goto U
	}
	J = J + -4
	ba = ad
	goto S
V:
	bb = n << 2
	bc = m.Env.Realloc(m, f, bb)
	a = m.M
	if bc == 0 {
		goto R
	}
	p = n
	q = bc
	r = n
	goto a
h:
	m.Env.Free(m, f)
	a = m.M
	p = 0
	q = 4
	r = ab
	goto a
U:
	if uint32(ad) < uint32(d) {
		goto W
	}
	n = d
X:
	if uint32(n) < uint32(int32(uint32(d)>>2)) {
		goto Y
	}
	p = d
	q = f
	r = n
	goto a
T:
	if int32(uint32(d)>>2) != 0 {
		goto h
	}
	p = d
	q = f
	r = ab
	goto a
Y:
	if n != 0 {
		goto V
	}
	goto h
W:
	n = ad
	goto X
}
func Fn3050(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ag, b, f, D, ah, ai, aj, i, ak, al, am, n, an, ao, ap, j int32
	var aq, ar, as, at, E, au, g, k, F, av, l, o, aw, ax, ay, az int32
	var aA, p, G, aB, H, c, aC, aD, h, q, I, aE, aF, aG, J, K int32
	var aH, L, aI, r, N, O, P, aJ, aK, aL, aM, Q, aN, e, s, aO int32
	var t, R, u, v, aP, aQ, w, S, T, aR, x, U, y, V, aS, aT int32
	var aU, aV, z, W, X, Y, A, Z, aa, B, ab, ac, C, ad, ae, aW int32
	var aX, aY, aZ, a0, d int32
	var a1, a2, a3, a4, a5, a6, a7, a8, af int64
	ag = m.G0
	b = ag - 96
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+84))
	if ai < 0 {
		goto m
	}
	aj = m.G35
	i = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < i {
		goto c
	}
	ak = m.G35
	*(*int32)(unsafe.Add(a, uint32(ak))) = i + 1
	if i == 1073741823 {
		goto c
	}
	al = m.G35
	*(*int32)(unsafe.Add(a, uint32(al))) = i
	if i != 0 {
		goto c
	}
	am = m.G35
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	an = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an)+87)))
	if ao&4 != 0 {
		goto n
	}
	ap = m.G16
	j = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741824 <= j {
		goto d
	}
	aq = m.G16
	*(*int32)(unsafe.Add(a, uint32(aq))) = j + 1
	if j == 1073741823 {
		goto d
	}
	ar = m.G16
	*(*int32)(unsafe.Add(a, uint32(ar))) = j
	if j != 0 {
		goto d
	}
	as = m.G16
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
d:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	E = m.Env.PyObject_Str(m, at)
	a = m.M
	if E != 0 {
		goto o
	}
	Fn239(m, b+56)
	a = m.M
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	P = 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = Fn422(m, aJ, b+8, aK, aL)
	a = m.M
	d = aM
a:
	m.G0 = b + 96
	return d
e:
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	a0 = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, aX, aW+473916, 4)
	a = m.M
	d = a0
	goto a
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	C = 1
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		d = C
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		d = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = C
	goto a
g:
	A = 0
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		d = A
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		d = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = A
	goto a
q:
	Fn193(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		e = n
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Q + 1
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	e = aN
r:
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if s == 0 {
		goto g
	}
	aO = m.G2
	af = base.I64_extend_i32_u(aO+72)<<32 | base.I64_extend_i32_u(b+8)
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < R {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = R + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 4
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	aP = m.G1
	aQ = Fn421(m, u, v, aP+3861, b+48)
	a = m.M
	if aQ != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	if s == 1 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = e + 20
	U = s + -1
t:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < V {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = V + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	aS = m.G1
	aT = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, u, aS+205856, 3)
	a = m.M
	if aT != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 4
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	aU = m.G1
	aV = Fn421(m, u, v, aU+3861, b+48)
	a = m.M
	if aV != 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	Y = U + -1
	if Y != 0 {
		x = x + 4
		U = Y
		goto t
	}
	goto g
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	P = 0
	goto p
m:
	au = m.G15
	g = *(*int32)(unsafe.Add(a, uint32(au)+4))
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k < 1073741824 {
		goto v
	}
	if D == g {
		goto e
	}
k:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	l = m.Env.PyType_GetQualName(m, av)
	a = m.M
	if l != 0 {
		goto w
	}
	o = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if o == 0 {
		goto x
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[0])))
	if ay == 2 {
		goto y
	}
	Fn187(m, b+95)
	a = m.M
y:
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[1])))
	if ax == aA {
		goto q
	}
	p = b + 56
	G = 0
	aB = m.G0
	H = 48
	c = aB - H
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(G)
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aC)
	Fn3039(m, c+36, c+47)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = a8
	m.G0 = c + H
z:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aD == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto A
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if I == 0 {
		goto B
	}
	m.T0[I].(func(*base.Module, int32))(m, q)
	a = m.M
B:
	aE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aE == 0 {
		goto b
	}
	m.Env.Free(m, q)
	a = m.M
	d = 1
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(g))) = k + 1
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if k == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	if k != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	if F == g {
		goto e
	}
	goto k
l:
	if F == g {
		goto e
	}
	goto k
w:
	Fn423(m, b+8, l)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = Fn436(m, l1, L, aI)
	a = m.M
	if aH < 1 {
		goto C
	}
	m.Env.Free(m, L)
	a = m.M
C:
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		d = r
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		d = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = r
	goto a
x:
	Fn189(m, b+56)
	a = m.M
	goto z
b:
	d = 1
	goto a
A:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[6])))
	if !(0 < aG) {
		Fn224(m, h)
		a = m.M
		d = 1
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
}
func Fn3127(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, e, b, c, f, j, k, g, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, h, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, d int32
	i = m.G0
	e = i - 16
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	switch j {
	default:
		k = m.G2
		g = m.G1
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(k+32)<<32 | base.I64_extend_i32_u(g+459824)
		l = Fn421(m, c, b, g+32871, e+8)
		a = m.M
		d = l
	case 1:
		n = m.G1
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, c, n+459828, 48)
		a = m.M
		d = p
	case 2:
		q = m.G1
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, c, q+459876, 59)
		a = m.M
		d = s
	case 3:
		t = m.G1
		u = *(*int32)(unsafe.Add(a, uint32(b)+12))
		v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, c, t+459935, 41)
		a = m.M
		d = v
	case 4:
		w = m.G1
		x = *(*int32)(unsafe.Add(a, uint32(b)+12))
		y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, c, w+459976, 24)
		a = m.M
		d = y
	case 5:
		z = m.G1
		A = *(*int32)(unsafe.Add(a, uint32(b)+12))
		B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, c, z+460000, 21)
		a = m.M
		d = B
	case 6:
		C = m.G1
		D = *(*int32)(unsafe.Add(a, uint32(b)+12))
		E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, c, C+460021, 23)
		a = m.M
		d = E
	case 7:
		F = m.G1
		G = *(*int32)(unsafe.Add(a, uint32(b)+12))
		H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, c, F+460044, 25)
		a = m.M
		d = H
	case 8:
		I = m.G1
		J = *(*int32)(unsafe.Add(a, uint32(b)+12))
		K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, c, I+460069, 49)
		a = m.M
		d = K
	case 9:
		L = m.G1
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, c, L+460118, 25)
		a = m.M
		d = O
	case 10:
		P = m.G1
		Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, c, P+460143, 62)
		a = m.M
		d = R
	case 11:
		S = m.G1
		T = *(*int32)(unsafe.Add(a, uint32(b)+12))
		U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, c, S+460205, 28)
		a = m.M
		d = U
	case 12:
		V = m.G1
		W = *(*int32)(unsafe.Add(a, uint32(b)+12))
		X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, V+460233, 31)
		a = m.M
		d = X
	case 13:
		Y = m.G1
		Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, c, Y+460264, 14)
		a = m.M
		d = aa
	case 14:
		ab = m.G1
		ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
		ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, c, ab+460278, 31)
		a = m.M
		d = ad
	case 15:
		ae = m.G1
		af = *(*int32)(unsafe.Add(a, uint32(b)+12))
		ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, c, ae+460309, 34)
		a = m.M
		d = ag
	case 16:
		ah = m.G1
		ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
		aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, c, ah+460343, 17)
		a = m.M
		d = aj
	case 17:
		ak = m.G1
		al = *(*int32)(unsafe.Add(a, uint32(b)+12))
		am = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, c, ak+460360, 28)
		a = m.M
		d = am
	case 18:
		an = m.G1
		ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
		ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, c, an+460388, 24)
		a = m.M
		d = ap
	case 19:
		aq = m.G1
		ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
		as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, c, aq+460412, 31)
		a = m.M
		d = as
	case 20:
		at = m.G1
		au = *(*int32)(unsafe.Add(a, uint32(b)+12))
		av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, c, at+460443, 27)
		a = m.M
		d = av
	case 21:
		aw = m.G1
		ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
		ay = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, c, aw+460470, 14)
		a = m.M
		d = ay
	case 22:
		az = m.G1
		aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
		aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, c, az+460484, 14)
		a = m.M
		d = aB
	case 23:
		h = 4
		aC = *(*int32)(unsafe.Add(a, uint32(f+h)))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = aC
		aD = m.G2
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(aD+32)<<32 | base.I64_extend_i32_u(e+h)
		aE = m.G1
		aF = Fn421(m, c, b, aE+32808, e+8)
		a = m.M
		d = aF
	case 24:
		aG = m.G1
		aH = *(*int32)(unsafe.Add(a, uint32(b)+12))
		aI = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, c, aG+460498, 60)
		a = m.M
		d = aI
	case 25:
		aJ = m.G1
		aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
		aL = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, c, aJ+460558, 45)
		a = m.M
		d = aL
	case 26:
		aM = m.G1
		aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
		aO = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, c, aM+460603, 27)
		a = m.M
		d = aO
	case 27:
		aP = m.G1
		aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
		aR = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, c, aP+460630, 38)
		a = m.M
		d = aR
	case 28:
		aS = m.G1
		aT = *(*int32)(unsafe.Add(a, uint32(b)+12))
		aU = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, c, aS+460668, 83)
		a = m.M
		d = aU
	case 29:
		aV = m.G1
		aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
		aX = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, c, aV+460751, 99)
		a = m.M
		d = aX
	case 30:
		aY = m.G1
		aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
		a0 = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, c, aY+460850, 129)
		a = m.M
		d = a0
	case 31:
		a1 = m.G1
		a2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
		a3 = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, c, a1+460979, 31)
		a = m.M
		d = a3
	case 32:
		a4 = m.G1
		a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
		a6 = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, c, a4+461010, 32)
		a = m.M
		d = a6
	case 33:
		a7 = m.G1
		a8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
		a9 = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, c, a7+461042, 67)
		a = m.M
		d = a9
	}
	m.G0 = e + 16
	return d
}
func Fn3248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a5, b, d, w, x, h, e, A, W, X, Y, Z, aa, a6, a7, o int32
	var B, ab, a8, ac, C, ad, a9, ba, bb, bc, bd, ae, be, bf, af, bg int32
	var t, bh, ag, ah, ai, D, g, u, aj, c, ak, bi, al, am, an, E int32
	var bj, ao, ap, bk, bl, bm, aq, i, bn, bo, F, G, ar, H, as, I int32
	var at, bp, J, K, au, L, av, N, O, aw, j, ax, ay, az, aA, bq int32
	var aB, y, P, aC, aD, br, Q, aE, bs, aF, aG, bt, bu, bv, p, R int32
	var aH, bw, aI, S, bx, by, bz, bA, bB, aJ, z, bC, bD, bE, aK, aL int32
	var bF, T, aM, aN, q, aO, bG, bH, aP, r, s, aQ, bI, bJ, U, aR int32
	var aS, bK, bL, bM, bN, bO, bP, bQ, aT, k, bR, bS, bT, bU, aU, l int32
	var bV, bW, bX, bY, aV, n, bZ, b0, V, b1, f, aW, aX, b2, aY, aZ int32
	var v int32
	var a0, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int64
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, a1, a2, a3, a4 int64
	a5 = m.G0
	b = a5 - 96
	m.G0 = b
	if l3 == 0 {
		aZ = b
		goto d
	}
	d = l1 + 436
	w = l1 + 484
	x = l2
	h = 0
l:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	e = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if 2147483646 < uint32(e) {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(x+4)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+764))
	if uint32(W) < uint32(e) {
		goto n
	}
	X = e
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+764)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+768))
	if uint32(e) < uint32(Y) {
		goto p
	}
	Z = e
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+768)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+492))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	if h != aa {
		goto r
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+484))
	if h != a6 {
		goto e
	}
	a7 = m.G0
	o = a7 - 16
	m.G0 = o
	B = 4
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	a8 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ac = ab << 1
	if uint32(B) < uint32(ac) {
		goto s
	}
	C = B
t:
	ad = 4
	Fn3157(m, o+B, ab, a8, C, ad, ad)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if a9 != 1 {
		goto u
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn257(m, ba, bb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = v + 96
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	v = aZ
	goto a
v:
	aZ = b
	goto d
f:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+780))
	if e == 0 {
		q = ah
		goto g
	}
	ai = 0
	D = A
	g = ah
	u = ai
	aj = ai
w:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aj&1 != 0 {
		goto x
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+444))
	if uint32(ak) <= uint32(g) {
		goto y
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	al = *(*int32)(unsafe.Add(a, uint32(bi+g*20)+8))
	am = 0
	an = base.B2i32(al != am)
	E = *(*int32)(unsafe.Add(a, uint32(l1)+432))
	if al == am {
		F = an
		G = E
		goto h
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if bj&255 == 1 {
		goto b
	}
	F = an
	G = E
h:
	if c == 0 {
		goto z
	}
	ar = c + -1
	m.Env.X__ashlti3(m, b+48, int64(1), int64(0), ar&127)
	a = m.M
	H = l1 + int32(uint32(ar&128)>>3)
	b3 = *(*int64)(unsafe.Add(a, uint32(H)))
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(H))) = b3 | b4
	as = H + 8
	b5 = *(*int64)(unsafe.Add(a, uint32(as)))
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(as))) = b5 | b6
z:
	m.Env.X__ashlti3(m, b+32, int64(1), int64(0), c&127)
	a = m.M
	I = l1 + int32(uint32(c)>>3)&16
	b7 = *(*int64)(unsafe.Add(a, uint32(I)))
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(I))) = b7 | b8
	at = I + 8
	b9 = *(*int64)(unsafe.Add(a, uint32(at)))
	ca = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(at))) = b9 | ca
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(G)+6)))
	if bp == 0 {
		goto A
	}
	if 25 < uint32((c+-65)&255) {
		goto B
	}
	K = c | 32
C:
	au = K + -1
	m.Env.X__ashlti3(m, b+16, int64(1), int64(0), au&127)
	a = m.M
	L = l1 + int32(uint32(au&128)>>3)
	cb = *(*int64)(unsafe.Add(a, uint32(b)+16))
	cc = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(L))) = cb | cc
	av = L + 8
	cd = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ce = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(av))) = cd | ce
	N = K
D:
	m.Env.X__ashlti3(m, b, int64(1), int64(0), N&127)
	a = m.M
	O = l1 + int32(uint32(N)>>3)&16
	cf = *(*int64)(unsafe.Add(a, uint32(b)))
	cg = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(O))) = cf | cg
	aw = O + 8
	ch = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ci = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(aw))) = ch | ci
A:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+444))
	if uint32(j) <= uint32(g) {
		goto E
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	ay = ax + g*20
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if az != 0 {
		goto F
	}
	aA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if aA == 0 {
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+452))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+456))
	y = aA
G:
	if uint32(aB) <= uint32(y) {
		goto H
	}
	P = bq + y*9
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if uint32(c) <= uint32(aC) {
		goto I
	}
	aD = *(*int32)(unsafe.Add(a, uint32(P)+5))
	if aD != 0 {
		y = aD
		goto G
	}
c:
	if 2147483646 < uint32(u) {
		goto J
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+780))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+436))
	if j != bu {
		aJ = ax
		goto i
	}
	bv = m.G0
	p = bv - 16
	m.G0 = p
	R = 4
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = aH << 1
	if uint32(R) < uint32(aI) {
		goto K
	}
	S = R
L:
	Fn2653(m, p+R, aH, bw, S, 4, 20)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bx != 1 {
		goto M
	}
	by = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn257(m, by, bz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn2656(m, l1+32, A, e)
	a = m.M
	goto f
r:
	af = m.G1
	bg = m.G0
	t = bg - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = b + 68
	bh = m.G1
	ag = bh + 521628
	Fn781(m, 0, t+8, ag, t+12, ag, af+206383, 95, af+527212)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	v = b
	goto a
n:
	X = W
	goto o
p:
	Z = Y
	goto q
e:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+488))
	*(*int32)(unsafe.Add(a, uint32(bd+h<<2))) = e
	ae = h + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+492)) = ae
	be = *(*int32)(unsafe.Add(a, uint32(l1)+432))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be)+5)))
	if bf != 0 {
		goto N
	}
	goto f
s:
	C = ac
	goto t
u:
	bc = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(w))) = C
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bc
	m.G0 = o + 16
	goto e
b:
	aY = x + 12
	if aY != l2+l3*12 {
		x = aY
		h = ae
		goto l
	}
	goto v
J:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(u)
	V = m.G1
	b1 = m.G0
	f = b1 - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 52
	*(*int32)(unsafe.Add(a, uint32(f))) = V + 68733
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = V + 520408
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 72
	aW = m.G2
	a4 = 32
	aX = 8
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(aW+28)<<(uint(a4)%64) | base.I64_extend_i32_u(f+aX)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(aW+aX)<<(uint(a4)%64) | base.I64_extend_i32_u(f)
	b2 = m.G1
	Fn217(m, b2+3518, f+16, V+520424)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bX = m.G1
	bY = m.G0
	aV = 32
	n = bY - aV
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Q
	bZ = m.G2
	a3 = base.I64_extend_i32_u(bZ+aV) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = a3 | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = a3 | base.I64_extend_i32_u(n+12)
	b0 = m.G1
	Fn217(m, b0+1375, n+16, bX+531384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bT = m.G1
	bU = m.G0
	aU = 32
	l = bU - aU
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = y
	bV = m.G2
	a2 = base.I64_extend_i32_u(bV+aU) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = a2 | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = a2 | base.I64_extend_i32_u(l+12)
	bW = m.G1
	Fn217(m, bW+1375, l+16, bT+531400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bP = m.G1
	bQ = m.G0
	aT = 32
	k = bQ - aT
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = g
	bR = m.G2
	a1 = base.I64_extend_i32_u(bR+aT) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = a1 | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = a1 | base.I64_extend_i32_u(k+12)
	bS = m.G1
	Fn217(m, bS+1375, k+16, bP+531368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aO) <= uint32(q) {
		goto P
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+q*20)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+40))
	r = *(*int32)(unsafe.Add(a, uint32(d)+44))
	s = bH
Q:
	if uint32(r) <= uint32(s) {
		goto R
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+s<<3)+4))
	if aQ != 0 {
		s = aQ
		goto Q
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if r != bI {
		U = aP
		goto S
	}
	Fn2667(m, d+36)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	U = bJ
S:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = r + 1
	aR = U + r<<3
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aR))) = h
	if s != 0 {
		goto T
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aS) <= uint32(q) {
		goto U
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bK+q*20)+8)) = r
V:
	*(*int32)(unsafe.Add(a, uint32(b+72))) = -1
	bO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bO == -1 {
		goto b
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cr
	v = b
	goto a
W:
	q = T
	goto g
y:
	bl = m.G1
	bm = m.G0
	aq = 32
	i = bm - aq
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	bn = m.G2
	a0 = base.I64_extend_i32_u(bn+aq) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = a0 | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = a0 | base.I64_extend_i32_u(i+12)
	bo = m.G1
	Fn217(m, bo+1375, i+16, bl+527228)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ao = 1
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+432))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+4)))
	if bk != ao {
		F = ao
		G = ap
		goto h
	}
	goto b
B:
	if uint32((c+-97)&255) < 26 {
		goto X
	}
	J = c
Y:
	if J != 0 {
		K = J
		goto C
	}
	N = 0
	goto D
X:
	J = c & 95
	goto Y
j:
	aM = 1
	aN = D + aM
	if aN != A+e {
		D = aN
		g = T
		u = u + aM
		aj = F
		goto w
	}
	goto W
k:
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aG != 1 {
		T = aG
		goto j
	}
	goto c
F:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l1+508+c))))
	Q = az + br
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+468))
	if uint32(aE) <= uint32(Q) {
		goto O
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+464))
	aF = bs + Q<<2
	goto k
I:
	if c != aC {
		goto c
	}
	aF = P + 1
	goto k
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+444)) = j + 1
	z = aJ + j*20
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	Fn2744(m, b+72, d, g, c, j)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bC == -1 {
		goto Z
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cl
	v = b
	goto a
aa:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	aJ = bB
	goto i
K:
	S = aI
	goto L
M:
	bA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bA
	m.G0 = p + 16
	goto aa
Z:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+432))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+6)))
	if bE != 1 {
		goto ab
	}
	if uint32((c+-65)&255) < 26 {
		goto ac
	}
	if uint32((c+-97)&255) < 26 {
		goto ad
	}
	aK = c
ae:
	aL = aK
af:
	Fn2744(m, b+72, d, g, aL, j)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bF != -1 {
		cm = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cm
		cn = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cn
		co = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(l0))) = co
		v = b
		goto a
	}
ab:
	T = j
	goto j
ac:
	aL = c | 32
	goto af
ad:
	aK = c & 95
	goto ae
R:
	bN = m.G1
	Fn234(m, s, r, bN+520744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bM = m.G1
	Fn234(m, q, aO, bM+520728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, uint32(U+s<<3)+4)) = r
	goto V
U:
	bL = m.G1
	Fn234(m, q, aS, bL+520760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3326(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2380)))
	return a
}
func Fn3337(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, b, ah, ai, aj, x, y, ak, al, z, A, s, B, C, am, o int32
	var an, ao, D, ap, e, aq, ar, as, E, at, F, au, G, p, c, d int32
	var k, H, av, aw, t, I, u, J, K, L, ax, N, O, v, l, ay int32
	var q, az, P, aA, r, aB, Q, aC, R, S, aD, aE, T, aF, f, aG int32
	var aH, aI, aJ, aK, aL, U, aM, aN, aO, aP, V, W, X, aQ, g, aR int32
	var Y, Z, aS, h, aT, aU, aV, n, w, aa, aW, i, aX, ab, ac, ad int32
	var aY, j, aZ int32
	var a0, a1, a2, a3, a4, a5, ae, af int64
	ag = m.G0
	b = ag - 96
	m.G0 = b
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ah == 0 {
		goto g
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1708)))
	if ai == 1 {
		goto h
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if a0^2|a1 == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+584))
	if aj == 2 {
		goto j
	}
	x = l1 + 216
	y = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(y)+354)))
	if ak != 1 {
		z = 0
		goto k
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(y)+355)))
	z = al
k:
	Fn3162(m, b+40, l0, x, l2)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if s == 2 {
		o = A
		goto l
	}
	if s&z&1 == 0 {
		E = s
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn3161(m, b+12, l2, A, B, B, l0, x)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if C != 2 {
		E = C
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = am
l:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	an = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32(an) < 2 {
		goto m
	}
	ao = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(ao+369)<<32 | base.I64_extend_i32_u(b+80)
	D = m.G1
	ap = m.G0
	e = ap - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D + 3000
	aq = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = D + 533916
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2771(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	ab = m.G2
	ac = 32
	af = 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(ab+ac)<<(uint(af)%64) | base.I64_extend_i32_u(b+68)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(ab+358)<<(uint(af)%64) | base.I64_extend_i32_u(b+80)
	ad = m.G1
	aY = m.G0
	j = aY - ac
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ad + 1606
	aZ = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ad + 526604
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn2771(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	if uint32(c) < uint32(w) {
		goto b
	}
	if uint32(w+1) < uint32(d) {
		goto b
	}
	aa = m.G1
	aW = m.G0
	i = aW - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 143
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aa + 208085
	aX = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(aX)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aa + 531032
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn2771(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 96
	return n
o:
	aU = m.G1
	aV = m.G1
	Fn296(m, aV+76155, 43, aU+531000)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Z = m.G1
	aS = m.G0
	h = aS - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 143
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Z + 208085
	aT = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = Z + 530984
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn2771(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Y = m.G1
	Fn217(m, Y+211140, 81, Y+531016)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	V = m.G2
	W = 32
	ae = 32
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(V+W)<<(uint(ae)%64) | base.I64_extend_i32_u(b+76)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(V+358)<<(uint(ae)%64) | base.I64_extend_i32_u(b+68)
	X = m.G1
	aQ = m.G0
	g = aQ - W
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = X + 1606
	aR = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(aR)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = X + 526604
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn2771(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aO = m.G1
	aP = m.G1
	Fn296(m, aP+76155, 43, aO+531048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aM = m.G1
	aN = m.G1
	Fn296(m, aN+76155, 43, aM+531096)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	U = m.G1
	Fn217(m, U+211140, 81, U+530600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+2368))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+2372))
	au = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = at + (au+-1)&-8 + 8
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	H = *(*int32)(unsafe.Add(a, uint32(F)+20))
	m.T0[H].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+40, G, p, c, d, k)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if av != 1 {
		goto c
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2388)))
	if aw&1 == 0 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	if uint32(c) < uint32(t) {
		goto b
	}
	if uint32(t+1) < uint32(d) {
		goto b
	}
	I = m.G1
	Fn217(m, I+211140, 81, I+531064)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = base.B2i32(E == 1)
	goto a
m:
	m.Env.Free(m, o)
	a = m.M
	as = Fn3338(m, l0, l1, l2)
	a = m.M
	n = as
	goto a
i:
	ar = Fn3338(m, l0, l1, l2)
	a = m.M
	n = ar
	goto a
d:
	aL = Fn3338(m, l0, l1, l2)
	a = m.M
	n = aL
	goto a
t:
	n = 1
	goto a
u:
	aJ = m.G1
	aK = m.G1
	Fn296(m, aK+76155, 43, aJ+530968)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	n = 0
	goto a
w:
	aH = m.G1
	aI = m.G1
	Fn296(m, aI+76155, 43, aH+530952)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if uint32(r) <= uint32(aE) {
		goto t
	}
	T = m.G1
	aF = m.G0
	f = aF - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = T + 206488
	aG = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(aG)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = T + 527360
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn2771(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = 0
	goto a
s:
	u = l0 + 1712
	a2 = *(*int64)(unsafe.Add(a, uint32(u)))
	a3 = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if a2^2|a3 == 0 {
		goto n
	}
	J = 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	L = 0
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1708)))
	a4 = *(*int64)(unsafe.Add(a, uint32(l0)))
	a5 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	N = L
	O = d
	v = L
y:
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(l) < uint32(v) {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	if uint32(c) < uint32(l) {
		goto b
	}
	q = l + 1
	if uint32(q) < uint32(d) {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	az = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	if az == 2 {
		goto r
	}
	Fn3330(m, b+40, u, l1+24, b+12, N)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if P == 2 {
		goto d
	}
	if P != 1 {
		R = O
		S = v
		goto z
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	r = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	if uint32(c) < uint32(k) {
		goto f
	}
	if uint32(k+J) < uint32(r) {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	if ax&J != 0 {
		goto q
	}
	if a4^2|a5 == 0 {
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+584))
	if aB == 2 {
		goto o
	}
	Fn3331(m, b+80, l0, l1+216, b+40)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Q == 2 {
		goto d
	}
	if Q != 1 {
		goto x
	}
	if l == -1 {
		goto w
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	R = q
	S = aC
z:
	if uint32(k) <= uint32(R) {
		goto v
	}
	if l == -1 {
		goto u
	}
	m.T0[H].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+40, G, p, c, q, k)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aD != 0 {
		N = ay
		O = q
		v = S
		goto y
	}
	goto c
	goto c
}
func Fn3540(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aR, b, ab, aS, t, B, ac, ad, ae, d, aT, C, j, c, e, k int32
	var aU, aV, f, D, af, aW, ag, E, aX, aY, aZ, a0, ah, ai, aj, ak int32
	var al, am, u, a1, a2, g, F, an, a3, ao, G, a4, a5, a6, a7, ap int32
	var aq, a8, ar, as, at, au, av, H, aw, v, a9, ba, h, I, ax, bb int32
	var ay, J, bc, bd, be, bf, az, aA, bg, bh, K, aB, bi, bj, i, L int32
	var aC, bk, aD, N, bl, bm, bn, bo, bp, O, aE, w, x, P, aF, aG int32
	var aH, l, n, o, y, q, Q, aI, aJ, aK, aL, z, p, R, A, r int32
	var aM, S, T, U, V, W, X, Y, Z, aa, bq, br, bs, bt, bu, bv int32
	var bw, bx, aN, aO, aP, by, bz, s, bA, aQ, bB, bC, bD int32
	aR = m.G0
	b = aR - 16
	m.G0 = b
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ab == 0 {
		goto p
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = ab
	B = aS
q:
	ac = t + -1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ac
	ad = 3
	ae = B + ac<<(uint(ad)%32)
	d = *(*int32)(unsafe.Add(a, uint32(ae)))
	aT = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	C = B
	j = t<<(uint(ad)%32) + -8
	c = aT
	e = t
r:
	k = e + -1
	if 57343 < uint32(d) {
		goto s
	}
	if 55295 < uint32(c) {
		goto t
	}
s:
	if uint32(d) <= uint32(c) {
		goto u
	}
	if k != 0 {
		t = k
		B = C
		goto q
	}
p:
	bD = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bD)
e:
	m.G0 = b + 16
	return
v:
	bB = m.G1
	bC = m.G1
	Fn296(m, bC+76155, 43, bB+571652)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Q = c&63 | -128
	aI = int32(uint32(c) >> 6)
	if 2047 < uint32(c) {
		goto w
	}
	aJ = 0
	z = 2
	p = aI | -64
	R = aJ
	A = aJ
	r = Q
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	if l != z {
		goto x
	}
	switch l + -2 {
	default:
		S = 1
		T = b + 12
		U = b + 6
		V = n
		W = p
		X = o
		Y = b + 8
		Z = r
		aa = b + 7
	case 1:
		goto y
	case 2:
		goto z
	}
g:
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(S)
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(bq)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(br)
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(bs)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bt)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(bu)
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(bv)
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(bw)
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bx)
	goto e
A:
	P = d&63 | -128
	aF = int32(uint32(d) >> 6)
	if 2047 < uint32(d) {
		goto B
	}
	l = 2
	n = P
	o = aF | -64
	y = H
	q = 0
	goto a
b:
	C = w
	j = j + 8
	c = x
	e = e + 1
	goto r
u:
	aj = 127
	if uint32(aj) < uint32(d) {
		goto C
	}
	if 127 < uint32(c) {
		u = aj
		goto c
	}
C:
	ak = 2047
	if uint32(ak) < uint32(d) {
		goto D
	}
	if 2047 < uint32(c) {
		u = ak
		goto c
	}
D:
	al = 65535
	if uint32(al) < uint32(d) {
		goto E
	}
	if 65535 < uint32(c) {
		u = al
		goto c
	}
E:
	if uint32(c) < 128 {
		goto F
	}
	am = c & -64
	if d&-64 == am {
		goto h
	}
	if d&63 == 0 {
		goto G
	}
	K = 63
i:
	aB = d | K
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k != bi {
		O = C
		goto j
	}
	bj = m.G0
	i = bj - 16
	m.G0 = i
	L = 4
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = aC << 1
	if uint32(L) < uint32(aD) {
		goto H
	}
	N = L
I:
	Fn3691(m, i+L, aC, bk, N, 4, 8)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bl != 1 {
		goto J
	}
	bm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, bm, bn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k != aU {
		goto k
	}
	aV = m.G0
	f = aV - 16
	m.G0 = f
	D = 4
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = af << 1
	if uint32(D) < uint32(ag) {
		goto K
	}
	E = D
L:
	Fn3691(m, f+D, af, aW, E, 4, 8)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aX != 1 {
		goto M
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, aY, aZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = ah + j
	*(*int32)(unsafe.Add(a, uint32(ai))) = 57344
	*(*int32)(unsafe.Add(a, uint32(ai+4))) = c
	w = ah
	x = 55295
	goto b
K:
	E = ag
	goto L
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a0
	m.G0 = f + 16
	goto k
N:
	bg = m.G1
	bh = m.G1
	Fn296(m, bh+76155, 43, bg+571636)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k != a9 {
		goto l
	}
	ba = m.G0
	h = ba - 16
	m.G0 = h
	I = 4
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = ax << 1
	if uint32(I) < uint32(ay) {
		goto O
	}
	J = I
P:
	Fn3691(m, h+I, ax, bb, J, 4, 8)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bc != 1 {
		goto Q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	be = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn257(m, bd, be)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	as = c & -4096
	if d&-4096 == as {
		goto m
	}
	if d&4095 == 0 {
		goto R
	}
	K = 4095
	goto i
G:
	ar = 63
	if c&ar != ar {
		v = am
		goto d
	}
	goto h
F:
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(d)
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(a8)
	goto e
c:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k != a1 {
		goto n
	}
	a2 = m.G0
	g = a2 - 16
	m.G0 = g
	F = 4
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = an << 1
	if uint32(F) < uint32(ao) {
		goto S
	}
	G = F
T:
	Fn3691(m, g+F, an, a3, G, 4, 8)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if a4 != 1 {
		goto U
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, a5, a6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = ap + j
	*(*int32)(unsafe.Add(a, uint32(aq))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(aq+4))) = c
	w = ap
	x = u
	goto b
S:
	G = ao
	goto T
U:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a7
	m.G0 = g + 16
	goto n
m:
	au = c & -262144
	if d&-262144 == au {
		goto o
	}
	if d&262143 == 0 {
		goto V
	}
	K = 262143
	goto i
R:
	at = 4095
	if c&at != at {
		v = as
		goto d
	}
	goto m
o:
	if uint32(d^55296+-1114112) < 4293855232 {
		goto v
	}
	if uint32(c^55296+-1114112) < 4293855232 {
		goto N
	}
	H = 0
	if 128 <= uint32(d) {
		goto A
	}
	aw = 0
	l = 1
	n = aw
	o = d
	y = H
	q = aw
	goto a
V:
	av = 262143
	if c&av != av {
		v = au
		goto d
	}
	goto o
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = az + j
	*(*int32)(unsafe.Add(a, uint32(aA))) = v
	*(*int32)(unsafe.Add(a, uint32(aA+4))) = c
	w = az
	x = v + -1
	goto b
O:
	J = ay
	goto P
Q:
	bf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bf
	m.G0 = h + 16
	goto l
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	aE = O + j
	*(*int32)(unsafe.Add(a, uint32(aE))) = aB + 1
	*(*int32)(unsafe.Add(a, uint32(aE+4))) = c
	w = O
	x = aB
	goto b
W:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = bp
	goto j
H:
	N = aD
	goto I
J:
	bo = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bo
	m.G0 = i + 16
	goto W
B:
	aG = int32(uint32(d) >> 12)
	aH = aF&63 | -128
	if !(uint32(d) <= 65535) {
		l = 4
		n = aG&63 | -128
		o = int32(uint32(d)>>18) | -16
		y = P
		q = aH
		goto a
	}
	l = 3
	n = aH
	o = aG | -32
	y = H
	q = P
	goto a
w:
	aK = int32(uint32(c) >> 12)
	aL = aI&63 | -128
	if !(uint32(c) <= 65535) {
		z = 4
		p = int32(uint32(c)>>18) | -16
		R = Q
		A = aL
		r = aK&63 | -128
		goto f
	}
	z = 3
	p = aK | -32
	R = 0
	A = Q
	r = aL
	goto f
x:
	aN = 0
	aO = 8
	aP = 12
	by = m.G1
	bz = m.G0
	s = bz - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b + aP
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b + aO
	bA = m.G1
	aQ = bA + 521628
	Fn781(m, aN, s+aO, aQ, s+aP, aQ, aN, p, by+571620)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(r)
	aM = 3
	S = aM
	T = b + 5
	U = b + 2
	V = y
	W = A
	X = q
	Y = b + 4
	Z = R
	aa = b + aM
	goto g
y:
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	S = 2
	T = b + 7
	U = b + 4
	V = q
	W = r
	X = n
	Y = b + 6
	Z = A
	aa = b + 5
	goto g
}
func Fn3675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a3, b, d, v, w, h, e, z, V, W, X, Y, Z, a4, a5, o int32
	var A, aa, a6, ab, B, ac, a7, a8, a9, ba, bb, ad, bc, bd, ae, be int32
	var t, bf, af, ag, ah, C, g, u, ai, c, aj, bg, ak, al, am, D int32
	var bh, an, ao, bi, bj, bk, ap, i, bl, bm, E, F, aq, G, ar, H int32
	var as, bn, I, J, at, K, au, L, N, av, j, aw, ax, ay, az, bo int32
	var aA, x, O, aB, aC, bp, P, aD, bq, aE, aF, br, bs, bt, p, Q int32
	var aG, bu, aH, R, bv, bw, bx, by, bz, aI, y, bA, bB, bC, aJ, aK int32
	var bD, S, aL, aM, q, aN, bE, bF, aO, r, s, aP, bG, bH, T, aQ int32
	var aR, bI, bJ, bK, bL, bM, bN, bO, aS, k, bP, bQ, bR, bS, aT, l int32
	var bT, bU, bV, bW, aU, n, bX, bY, U, bZ, f, aV, aW, b0, aX int32
	var aY, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int64
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, aZ, a0, a1, a2 int64
	a3 = m.G0
	b = a3 - 96
	m.G0 = b
	d = l1 + 436
	v = l1 + 484
	w = l2
	h = 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	e = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if 2147483646 < uint32(e) {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(w+4)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+764))
	if uint32(V) < uint32(e) {
		goto m
	}
	W = e
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+764)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+768))
	if uint32(e) < uint32(X) {
		goto o
	}
	Y = e
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+768)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+492))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	if h != Z {
		goto q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+484))
	if h != a4 {
		goto d
	}
	a5 = m.G0
	o = a5 - 16
	m.G0 = o
	A = 4
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	a6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ab = aa << 1
	if uint32(A) < uint32(ab) {
		goto r
	}
	B = A
s:
	ac = 4
	Fn3157(m, o+A, aa, a6, B, ac, ac)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if a7 != 1 {
		goto t
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn257(m, a8, a9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 96
	return
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
e:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+780))
	if e == 0 {
		q = ag
		goto f
	}
	ah = 0
	C = z
	g = ag
	u = ah
	ai = ah
v:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ai&1 != 0 {
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+444))
	if uint32(aj) <= uint32(g) {
		goto x
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	ak = *(*int32)(unsafe.Add(a, uint32(bg+g*20)+8))
	al = 0
	am = base.B2i32(ak != al)
	D = *(*int32)(unsafe.Add(a, uint32(l1)+432))
	if ak == al {
		E = am
		F = D
		goto g
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if bh&255 == 1 {
		goto b
	}
	E = am
	F = D
g:
	if c == 0 {
		goto y
	}
	aq = c + -1
	m.Env.X__ashlti3(m, b+48, int64(1), int64(0), aq&127)
	a = m.M
	G = l1 + int32(uint32(aq&128)>>3)
	b1 = *(*int64)(unsafe.Add(a, uint32(G)))
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(G))) = b1 | b2
	ar = G + 8
	b3 = *(*int64)(unsafe.Add(a, uint32(ar)))
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(ar))) = b3 | b4
y:
	m.Env.X__ashlti3(m, b+32, int64(1), int64(0), c&127)
	a = m.M
	H = l1 + int32(uint32(c)>>3)&16
	b5 = *(*int64)(unsafe.Add(a, uint32(H)))
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(H))) = b5 | b6
	as = H + 8
	b7 = *(*int64)(unsafe.Add(a, uint32(as)))
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(as))) = b7 | b8
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(F)+6)))
	if bn == 0 {
		goto z
	}
	if 25 < uint32((c+-65)&255) {
		goto A
	}
	J = c | 32
B:
	at = J + -1
	m.Env.X__ashlti3(m, b+16, int64(1), int64(0), at&127)
	a = m.M
	K = l1 + int32(uint32(at&128)>>3)
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ca = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(K))) = b9 | ca
	au = K + 8
	cb = *(*int64)(unsafe.Add(a, uint32(b)+24))
	cc = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(au))) = cb | cc
	L = J
C:
	m.Env.X__ashlti3(m, b, int64(1), int64(0), L&127)
	a = m.M
	N = l1 + int32(uint32(L)>>3)&16
	cd = *(*int64)(unsafe.Add(a, uint32(b)))
	ce = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(N))) = cd | ce
	av = N + 8
	cf = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cg = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(av))) = cf | cg
z:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+444))
	if uint32(j) <= uint32(g) {
		goto D
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	ax = aw + g*20
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if ay != 0 {
		goto E
	}
	az = *(*int32)(unsafe.Add(a, uint32(ax)))
	if az == 0 {
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+452))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+456))
	x = az
F:
	if uint32(aA) <= uint32(x) {
		goto G
	}
	O = bo + x*9
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if uint32(c) <= uint32(aB) {
		goto H
	}
	aC = *(*int32)(unsafe.Add(a, uint32(O)+5))
	if aC != 0 {
		x = aC
		goto F
	}
c:
	if 2147483646 < uint32(u) {
		goto I
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)+780))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+436))
	if j != bs {
		aI = aw
		goto h
	}
	bt = m.G0
	p = bt - 16
	m.G0 = p
	Q = 4
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = aG << 1
	if uint32(Q) < uint32(aH) {
		goto J
	}
	R = Q
K:
	Fn2653(m, p+Q, aG, bu, R, 4, 20)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bv != 1 {
		goto L
	}
	bw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn257(m, bw, bx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn2656(m, l1+32, z, e)
	a = m.M
	goto e
q:
	ae = m.G1
	be = m.G0
	t = be - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = b + 68
	bf = m.G1
	af = bf + 521628
	Fn781(m, 0, t+8, af, t+12, af, ae+206383, 95, ae+527212)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto a
m:
	W = V
	goto n
o:
	Y = X
	goto p
d:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+488))
	*(*int32)(unsafe.Add(a, uint32(bb+h<<2))) = e
	ad = h + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+492)) = ad
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+432))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+5)))
	if bd != 0 {
		goto M
	}
	goto e
r:
	B = ab
	goto s
t:
	ba = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(v))) = B
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ba
	m.G0 = o + 16
	goto d
b:
	aX = w + 16
	if aX != l2+l3<<4 {
		w = aX
		h = ad
		goto k
	}
	goto u
I:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(u)
	U = m.G1
	bZ = m.G0
	f = bZ - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 52
	*(*int32)(unsafe.Add(a, uint32(f))) = U + 68733
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = U + 520408
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 72
	aV = m.G2
	a2 = 32
	aW = 8
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(aV+28)<<(uint(a2)%64) | base.I64_extend_i32_u(f+aW)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(aV+aW)<<(uint(a2)%64) | base.I64_extend_i32_u(f)
	b0 = m.G1
	Fn217(m, b0+3518, f+16, U+520424)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bV = m.G1
	bW = m.G0
	aU = 32
	n = bW - aU
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = P
	bX = m.G2
	a1 = base.I64_extend_i32_u(bX+aU) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = a1 | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = a1 | base.I64_extend_i32_u(n+12)
	bY = m.G1
	Fn217(m, bY+1375, n+16, bV+531384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bR = m.G1
	bS = m.G0
	aT = 32
	l = bS - aT
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = x
	bT = m.G2
	a0 = base.I64_extend_i32_u(bT+aT) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = a0 | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = a0 | base.I64_extend_i32_u(l+12)
	bU = m.G1
	Fn217(m, bU+1375, l+16, bR+531400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bN = m.G1
	bO = m.G0
	aS = 32
	k = bO - aS
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = g
	bP = m.G2
	aZ = base.I64_extend_i32_u(bP+aS) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aZ | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = aZ | base.I64_extend_i32_u(k+12)
	bQ = m.G1
	Fn217(m, bQ+1375, k+16, bN+531368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aN) <= uint32(q) {
		goto O
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+q*20)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+40))
	r = *(*int32)(unsafe.Add(a, uint32(d)+44))
	s = bF
P:
	if uint32(r) <= uint32(s) {
		goto Q
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO+s<<3)+4))
	if aP != 0 {
		s = aP
		goto P
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if r != bG {
		T = aO
		goto R
	}
	Fn2667(m, d+36)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(d)+40))
	T = bH
R:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = r + 1
	aQ = T + r<<3
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aQ))) = h
	if s != 0 {
		goto S
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aR) <= uint32(q) {
		goto T
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bI+q*20)+8)) = r
U:
	*(*int32)(unsafe.Add(a, uint32(b+72))) = -1
	bM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bM == -1 {
		goto b
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cp
	goto a
V:
	q = S
	goto f
x:
	bj = m.G1
	bk = m.G0
	ap = 32
	i = bk - ap
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	bl = m.G2
	aY = base.I64_extend_i32_u(bl+ap) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aY | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aY | base.I64_extend_i32_u(i+12)
	bm = m.G1
	Fn217(m, bm+1375, i+16, bj+527228)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	an = 1
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+432))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+4)))
	if bi != an {
		E = an
		F = ao
		goto g
	}
	goto b
A:
	if uint32((c+-97)&255) < 26 {
		goto W
	}
	I = c
X:
	if I != 0 {
		J = I
		goto B
	}
	L = 0
	goto C
W:
	I = c & 95
	goto X
i:
	aL = 1
	aM = C + aL
	if aM != z+e {
		C = aM
		g = S
		u = u + aL
		ai = E
		goto v
	}
	goto V
j:
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF != 1 {
		S = aF
		goto i
	}
	goto c
E:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1+508+c))))
	P = ay + bp
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+468))
	if uint32(aD) <= uint32(P) {
		goto N
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+464))
	aE = bq + P<<2
	goto j
H:
	if c != aB {
		goto c
	}
	aE = O + 1
	goto j
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+444)) = j + 1
	y = aI + j*20
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
	Fn2744(m, b+72, d, g, c, j)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bA == -1 {
		goto Y
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cj
	goto a
Z:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	aI = bz
	goto h
J:
	R = aH
	goto K
L:
	by = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = by
	m.G0 = p + 16
	goto Z
Y:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+432))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+6)))
	if bC != 1 {
		goto aa
	}
	if uint32((c+-65)&255) < 26 {
		goto ab
	}
	if uint32((c+-97)&255) < 26 {
		goto ac
	}
	aJ = c
ad:
	aK = aJ
ae:
	Fn2744(m, b+72, d, g, aK, j)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bD != -1 {
		ck = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ck
		cl = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cl
		cm = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(l0))) = cm
		goto a
	}
aa:
	S = j
	goto i
ab:
	aK = c | 32
	goto ae
ac:
	aJ = c & 95
	goto ad
Q:
	bL = m.G1
	Fn234(m, s, r, bL+520744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bK = m.G1
	Fn234(m, q, aN, bK+520728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(T+s<<3)+4)) = r
	goto U
T:
	bJ = m.G1
	Fn234(m, q, aR, bJ+520760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3777(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bC, b, bD, v, I, aj, bE, h, bF, U, J, bG, aO, ak, bH, aP int32
	var bI, aQ, bJ, K, bK, c, bL, f, aR, w, aS, x, aT, al, bM, aU int32
	var bN, bO, aV, aW, am, aX, an, i, ao, bP, aY, bQ, V, bR, bS, aZ int32
	var a0, bT, y, bU, a1, a2, d, j, bV, bW, bX, W, ap, bY, bZ, z int32
	var L, aq, b0, k, b1, X, N, b2, a3, ar, b3, a4, b4, a5, b5, r int32
	var b6, b7, b8, b9, ca, cb, cc, Y, cd, ce, Z, cf, A, O, as, cg int32
	var l, ch, aa, P, ci, a6, at, cj, a7, ck, a8, cl, s, cm, cn, B int32
	var Q, au, co, n, cp, ab, R, cq, a9, av, cr, ba, cs, bb, ct, e int32
	var cu, cv, bc, C, cw, ac, bd, cx, t, aw, be, bf, cy, bg, bh, ax int32
	var ay, cz, cA, cB, cC, cD, g, az, bi, cE, bj, bk, cF, cG, cH, bl int32
	var D, bm, E, bn, aA, cI, bo, cJ, cK, bp, bq, aB, br, aC, o, aD int32
	var cL, bs, cM, ad, cN, cO, aE, cP, cQ, F, S, aF, cR, p, cS, ae int32
	var T, cT, bt, aG, cU, bu, cV, bv, cW, af, cX, cY, G, bw, H, bx int32
	var aH, cZ, by, c0, c1, bz, bA, aI, bB, aJ, q, aK, c2, c3, c4, u int32
	var c5, c6, c7, c8, c9, da, db, dc, ag, aL, ah, dd, aM, de, df, dg int32
	var ai, aN, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx int64
	var dy, dz, dA, dB, dC, dD int64
	bC = m.G0
	b = bC - 80
	m.G0 = b
	bD = m.G0
	v = bD - 16
	m.G0 = v
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(bE)+80))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = h
	if h == 0 {
		goto g
	}
	if uint32(h) < uint32(I) {
		goto J
	}
	if h == I {
		goto g
	}
K:
	bK = m.G1
	Fn258(m, aj, I, h, I, bK+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	if K != 123 {
		goto M
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	di = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = di
	bL = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bL
	f = c + 80
	aR = 0
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(w)+80))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aS == x {
		V = aR
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)+88))
	al = *(*int32)(unsafe.Add(a, uint32(w)+84))
	bM = Fn3196(m, l1)
	a = m.M
	if bM != 10 {
		goto N
	}
	if al == -1 {
		goto O
	}
	aU = 1
	aV = aU
	aW = al + aU
P:
	am = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(am) {
		goto Q
	}
	an = 1
y:
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = aV
	*(*int32)(unsafe.Add(a, uint32(w)+84)) = aW
	i = an + aS
	*(*int32)(unsafe.Add(a, uint32(w)+80)) = i
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto h
	}
	if uint32(i) < uint32(x) {
		goto R
	}
	if i == x {
		goto h
	}
S:
	bR = m.G1
	Fn258(m, ao, x, i, x, bR+535100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if h == I {
		goto T
	}
	U = aj + h
	J = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	if J <= -1 {
		goto U
	}
	K = J & 255
i:
	m.G0 = v + 16
	goto L
J:
	bF = int32(*(*int8)(unsafe.Add(a, uint32(aj+h))))
	if bF < -64 {
		goto K
	}
	goto g
V:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(U)+3)))
	K = aP<<6 | bJ&63 | ak<<18&1835008
	goto i
T:
	bI = m.G2
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = base.I64_extend_i32_u(bI+32)<<32 | base.I64_extend_i32_u(v+4)
	aQ = m.G1
	Fn217(m, aQ+1099, v+8, aQ+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	aO = bG & 63
	ak = J & 31
	if !(4294967263 < uint32(J)) {
		K = ak<<6 | aO
		goto i
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	aP = aO<<6 | bH&63
	if 4294967280 <= uint32(J) {
		goto V
	}
	K = aP | ak<<12
	goto i
W:
	Fn194(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 80
	return
j:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if b9 != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = -1
	ca = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if ca != d {
		goto Y
	}
	aM = l1 + 4
z:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dz
	de = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = de
	df = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = df
	dA = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = dA
	if d != 0 {
		goto Z
	}
	aN = 1
A:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = dD
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aN
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 28
aa:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dh + 1
	goto b
ab:
	Fn194(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	bY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bY
	do = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = do
	bZ = m.G0
	z = bZ - 16
	m.G0 = z
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(b0)+80))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = k
	if k == 0 {
		goto k
	}
	if uint32(k) < uint32(L) {
		goto ad
	}
	if k == L {
		goto k
	}
ae:
	b6 = m.G1
	Fn258(m, aq, L, k, L, b6+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bV
	dj = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dk
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bW
	if j != 0 {
		goto af
	}
	ap = 1
C:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = dn
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = 30
	goto b
ag:
	Fn3195(m, l1)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a2 != d {
		goto ac
	}
	j = a2
	goto B
M:
	aZ = m.G1
	a0 = 0
	bT = m.G0
	y = bT - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aZ + 212064
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = b + 56
	bU = m.G1
	a1 = bU + 534316
	Fn781(m, a0, y+8, a1, y+12, a1, a0, y, aZ+535996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	if V != 0 {
		goto ag
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = bS
	goto B
a:
	goto ah
O:
	bO = m.G1
	Fn247(m, bO+535084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if aT != -1 {
		aV = aT + 1
		aW = al
		goto P
	}
	bN = m.G1
	Fn247(m, bN+535116)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if !(2048 <= uint32(am)) {
		an = 2
		goto y
	}
	if uint32(am) < 65536 {
		goto ai
	}
	aX = 4
aj:
	an = aX
	goto y
ai:
	aX = 3
	goto aj
h:
	if i == x {
		V = aR
		goto a
	}
	aY = 1
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(ao+i))))
	if -1 < bQ {
		V = aY
		goto a
	}
	V = aY
	goto a
R:
	bP = int32(*(*int8)(unsafe.Add(a, uint32(ao+i))))
	if bP < -64 {
		goto S
	}
	goto h
af:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = m.Env.Malloc(m, j)
	a = m.M
	if W == 0 {
		goto ab
	}
	if j == 0 {
		ap = W
		goto C
	}
	base.MemoryCopy(m, W, bX, j)
	ap = W
	goto C
ak:
	if uint32(r+-65) < 26 {
		goto j
	}
	if 96 < uint32(r) {
		goto al
	}
	if r != 45 {
		goto D
	}
	goto j
k:
	if k == L {
		goto am
	}
	X = aq + k
	N = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	if N <= -1 {
		goto an
	}
	r = N & 255
l:
	m.G0 = z + 16
	goto ak
ad:
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(aq+k))))
	if b1 < -64 {
		goto ae
	}
	goto k
ao:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+3)))
	r = a4<<6 | b5&63 | ar<<18&1835008
	goto l
am:
	b4 = m.G2
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = base.I64_extend_i32_u(b4+32)<<32 | base.I64_extend_i32_u(z+4)
	a5 = m.G1
	Fn217(m, a5+1099, z+8, a5+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	a3 = b2 & 63
	ar = N & 31
	if !(4294967263 < uint32(N)) {
		r = ar<<6 | a3
		goto l
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+2)))
	a4 = a3<<6 | b3&63
	if 4294967280 <= uint32(N) {
		goto ao
	}
	r = a4 | ar<<12
	goto l
D:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b7
	dp = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = dp
	b8 = 255
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(b8)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
al:
	if uint32(r) < 123 {
		goto j
	}
	goto D
Y:
	Z = c + 68
ap:
	cf = m.G0
	A = cf - 16
	m.G0 = A
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(cg)+80))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = l
	if l == 0 {
		goto m
	}
	if uint32(l) < uint32(O) {
		goto aq
	}
	if l == O {
		goto m
	}
ar:
	cm = m.G1
	Fn258(m, as, O, l, O, cm+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	cb = m.G1
	cc = m.G0
	Y = cc - 16
	m.G0 = Y
	cd = m.G2
	*(*int64)(unsafe.Add(a, uint32(Y))) = base.I64_extend_i32_u(cd+68)<<32 | base.I64_extend_i32_u(Y+15)
	ce = m.G1
	Fn217(m, ce+3861, Y, cb+535980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aE = l1 + 4
	cP = *(*int32)(unsafe.Add(a, uint32(f)))
	if cP == d {
		aM = aE
		goto z
	}
	cQ = m.G0
	F = cQ - 16
	m.G0 = F
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(cR)+80))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = p
	if p == 0 {
		goto o
	}
	if uint32(p) < uint32(S) {
		goto as
	}
	if p == S {
		goto o
	}
at:
	cX = m.G1
	Fn258(m, aF, S, p, S, cX+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	goto n
p:
	cn = m.G0
	B = cn - 16
	m.G0 = B
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	co = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(co)+80))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = n
	if n == 0 {
		goto q
	}
	if uint32(n) < uint32(Q) {
		goto av
	}
	if n == Q {
		goto q
	}
aw:
	cu = m.G1
	Fn258(m, au, Q, n, Q, cu+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	if uint32(s+-65) < 26 {
		goto p
	}
	if 96 < uint32(s) {
		goto ay
	}
	if s == 45 {
		goto p
	}
	goto n
m:
	if l == O {
		goto az
	}
	aa = as + l
	P = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	if P <= -1 {
		goto aA
	}
	s = P & 255
r:
	m.G0 = A + 16
	goto ax
aq:
	ch = int32(*(*int8)(unsafe.Add(a, uint32(as+l))))
	if ch < -64 {
		goto ar
	}
	goto m
aB:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+3)))
	s = a7<<6 | cl&63 | at<<18&1835008
	goto r
az:
	ck = m.G2
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = base.I64_extend_i32_u(ck+32)<<32 | base.I64_extend_i32_u(A+4)
	a8 = m.G1
	Fn217(m, a8+1099, A+8, a8+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	a6 = ci & 63
	at = P & 31
	if !(4294967263 < uint32(P)) {
		s = at<<6 | a6
		goto r
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+2)))
	a7 = a6<<6 | cj&63
	if 4294967280 <= uint32(P) {
		goto aB
	}
	s = a7 | at<<12
	goto r
ay:
	if 122 < uint32(s) {
		goto n
	}
	goto p
s:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if uint32(C) <= uint32(cw-ac) {
		goto E
	}
	bd = 1
	cx = m.G0
	t = cx - 16
	m.G0 = t
	aw = C + ac
	if uint32(C) <= uint32(aw) {
		goto aC
	}
	be = 0
	Fn257(m, be, be)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	if 2048 <= uint32(e) {
		goto aE
	}
	C = 2
	goto s
aF:
	cv = base.B2i32(uint32(e) < 128)
	if cv == 0 {
		goto aD
	}
	C = 1
	goto s
q:
	if n == Q {
		goto aG
	}
	ab = au + n
	R = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	if R <= -1 {
		goto aH
	}
	e = R & 255
t:
	m.G0 = B + 16
	goto aF
av:
	cp = int32(*(*int8)(unsafe.Add(a, uint32(au+n))))
	if cp < -64 {
		goto aw
	}
	goto q
aI:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+3)))
	e = ba<<6 | ct&63 | av<<18&1835008
	goto t
aG:
	cs = m.G2
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = base.I64_extend_i32_u(cs+32)<<32 | base.I64_extend_i32_u(B+4)
	bb = m.G1
	Fn217(m, bb+1099, B+8, bb+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	a9 = cq & 63
	av = R & 31
	if !(4294967263 < uint32(R)) {
		e = av<<6 | a9
		goto t
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+2)))
	ba = a9<<6 | cr&63
	if 4294967280 <= uint32(R) {
		goto aI
	}
	e = ba | av<<12
	goto t
aE:
	if uint32(e) < 65536 {
		goto aJ
	}
	bc = 4
aK:
	C = bc
	goto s
aJ:
	bc = 3
	goto aK
E:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+72))
	g = cD + ac
	if uint32(e) < 128 {
		goto aL
	}
	az = e&63 | -128
	bi = int32(uint32(e) >> 6)
	if 2048 <= uint32(e) {
		goto aM
	}
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(az)
	cE = bi | 192
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(cE)
u:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = C + ac
	bl = 0
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(D)+80))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bm == E {
		ad = bl
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(D)+88))
	aA = *(*int32)(unsafe.Add(a, uint32(D)+84))
	cI = Fn3196(m, l1)
	a = m.M
	if cI != 10 {
		goto aN
	}
	if aA == -1 {
		goto aO
	}
	bo = 1
	bp = bo
	bq = aA + bo
aP:
	aB = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(aB) {
		goto aQ
	}
	aC = 1
F:
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = bp
	*(*int32)(unsafe.Add(a, uint32(D)+84)) = bq
	o = aC + bm
	*(*int32)(unsafe.Add(a, uint32(D)+80)) = o
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if o == 0 {
		goto v
	}
	if uint32(o) < uint32(E) {
		goto aR
	}
	if o == E {
		goto v
	}
aS:
	cN = m.G1
	Fn258(m, aD, E, o, E, cN+535100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	goto E
aC:
	bf = *(*int32)(unsafe.Add(a, uint32(Z)))
	cy = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bg = 8
	bh = bf << 1
	if uint32(aw) < uint32(bh) {
		goto aU
	}
	ax = aw
aV:
	if uint32(ax) < uint32(bg) {
		goto aW
	}
	ay = ax
aX:
	Fn3691(m, t+4, bf, cy, ay, bd, bd)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if cz != 1 {
		goto aY
	}
	cA = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn257(m, cA, cB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	ax = bh
	goto aV
aW:
	ay = bg
	goto aX
aY:
	cC = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ay
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = cC
	m.G0 = t + 16
	goto aT
aL:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(e)
	goto u
aM:
	bj = int32(uint32(e) >> 12)
	bk = bi&63 | -128
	if !(65535 < uint32(e)) {
		*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(az)
		*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(bk)
		cF = bj | 224
		*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(cF)
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(az)
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(bk)
	cG = bj&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(cG)
	cH = int32(uint32(e)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(cH)
	goto u
G:
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	if cO != d {
		goto ap
	}
	goto au
aZ:
	if ad == 0 {
		goto G
	}
	Fn3195(m, l1)
	a = m.M
	goto G
c:
	goto aZ
aO:
	cK = m.G1
	Fn247(m, cK+535084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	if bn != -1 {
		bp = bn + 1
		bq = aA
		goto aP
	}
	cJ = m.G1
	Fn247(m, cJ+535116)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	if !(2048 <= uint32(aB)) {
		aC = 2
		goto F
	}
	if uint32(aB) < 65536 {
		goto a0
	}
	br = 4
a1:
	aC = br
	goto F
a0:
	br = 3
	goto a1
v:
	if o == E {
		ad = bl
		goto c
	}
	bs = 1
	cM = int32(*(*int8)(unsafe.Add(a, uint32(aD+o))))
	if -1 < cM {
		ad = bs
		goto c
	}
	ad = bs
	goto c
aR:
	cL = int32(*(*int8)(unsafe.Add(a, uint32(aD+o))))
	if cL < -64 {
		goto aS
	}
	goto v
a2:
	if af != 125 {
		aM = aE
		goto z
	}
	cY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cY
	dq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dq
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(G)+80))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bw == H {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(G)+88))
	aH = *(*int32)(unsafe.Add(a, uint32(G)+84))
	cZ = Fn3196(m, l1)
	a = m.M
	if cZ != 10 {
		goto a3
	}
	if aH == -1 {
		goto a4
	}
	by = 1
	bz = by
	bA = aH + by
a5:
	aI = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(aI) {
		goto a6
	}
	aJ = 1
H:
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = bz
	*(*int32)(unsafe.Add(a, uint32(G)+84)) = bA
	q = aJ + bw
	*(*int32)(unsafe.Add(a, uint32(G)+80)) = q
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q == 0 {
		goto w
	}
	if uint32(q) < uint32(H) {
		goto a7
	}
	if q == H {
		goto w
	}
a8:
	c4 = m.G1
	Fn258(m, aK, H, q, H, c4+535100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if p == S {
		goto a9
	}
	ae = aF + p
	T = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	if T <= -1 {
		goto ba
	}
	af = T & 255
x:
	m.G0 = F + 16
	goto a2
as:
	cS = int32(*(*int8)(unsafe.Add(a, uint32(aF+p))))
	if cS < -64 {
		goto at
	}
	goto o
bb:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+3)))
	af = bu<<6 | cW&63 | aG<<18&1835008
	goto x
a9:
	cV = m.G2
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = base.I64_extend_i32_u(cV+32)<<32 | base.I64_extend_i32_u(F+4)
	bv = m.G1
	Fn217(m, bv+1099, F+8, bv+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	bt = cT & 63
	aG = T & 31
	if !(4294967263 < uint32(T)) {
		af = aG<<6 | bt
		goto x
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+2)))
	bu = bt<<6 | cU&63
	if 4294967280 <= uint32(T) {
		goto bb
	}
	af = bu | aG<<12
	goto x
bc:
	u = *(*int32)(unsafe.Add(a, uint32(c)+72))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	switch c5 + -3 {
	case 0:
		goto bd
	default:
	case 2:
		goto be
	case 5:
		goto bf
	case 7:
		goto bg
	}
e:
	da = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = da
	du = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = dv
	db = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = db
	if d != 0 {
		goto bh
	}
	aL = 1
I:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = dy
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aL
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 29
	goto aa
d:
	goto bc
a4:
	c1 = m.G1
	Fn247(m, c1+535084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	if bx != -1 {
		bz = bx + 1
		bA = aH
		goto a5
	}
	c0 = m.G1
	Fn247(m, c0+535116)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	if !(2048 <= uint32(aI)) {
		aJ = 2
		goto H
	}
	if uint32(aI) < 65536 {
		goto bi
	}
	bB = 4
bj:
	aJ = bB
	goto H
bi:
	bB = 3
	goto bj
w:
	if q == H {
		goto d
	}
	c3 = int32(*(*int8)(unsafe.Add(a, uint32(aK+q))))
	if -1 < c3 {
		goto d
	}
	goto d
a7:
	c2 = int32(*(*int8)(unsafe.Add(a, uint32(aK+q))))
	if c2 < -64 {
		goto a8
	}
	goto w
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(ah)
	dd = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dd + 1
	goto b
bf:
	dt = *(*int64)(unsafe.Add(a, uint32(u)))
	if dt != 7380380989419449957 {
		goto e
	}
	ah = 11
	goto f
bg:
	dr = *(*int64)(unsafe.Add(a, uint32(u)))
	ds = int64(*(*uint16)(unsafe.Add(a, uint32(u+8))))
	if base.B2i32(dr^7018909997415363699|(ds^26220) == 0) == 0 {
		goto e
	}
	ah = 10
	goto f
bd:
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(u+2))))
	if (c8^28261|(c9^100))&65535 != 0 {
		goto e
	}
	ah = 7
	goto f
be:
	c6 = *(*int32)(unsafe.Add(a, uint32(u)))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(u+4))))
	if c6^1918989427|(c7^116) != 0 {
		goto e
	}
	ah = 6
	goto f
bk:
	Fn194(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	dc = *(*int32)(unsafe.Add(a, uint32(aE)))
	ag = Fn252(m, d, 1)
	a = m.M
	if ag == 0 {
		goto bk
	}
	if d == 0 {
		aL = ag
		goto I
	}
	base.MemoryCopy(m, ag, dc, d)
	aL = ag
	goto I
Z:
	dg = *(*int32)(unsafe.Add(a, uint32(aM)))
	ai = m.Env.Malloc(m, d)
	a = m.M
	if ai == 0 {
		goto W
	}
	if d == 0 {
		aN = ai
		goto A
	}
	base.MemoryCopy(m, ai, dg, d)
	aN = ai
	goto A
}
