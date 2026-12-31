//go:build !arm64 && !amd64

package p35

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p34"
	"unsafe"
)

func Fn184(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, bY, b, bZ, L, b0, b1, b2, b3, b4, N, aM, b5, aN, d, b6 int32
	var b7, b8, aO, b9, ca, cb, cc, cd, aP, ce, O, aQ, aR, ao, cf, cg int32
	var ch, ci, ap, l, aq, aS, e, o, B, f, aT, ar, g, P, Q, R int32
	var aU, cj, ck, as, cl, cm, at, aV, aW, cn, S, au, aX, co, av, cp int32
	var aw, cq, ax, C, T, cr, aY, D, cs, aZ, a0, ct, cu, cv, E, cw int32
	var cx, ay, a1, a2, U, V, cy, a3, cz, cA, cB, W, a4, cC, a5, h int32
	var cD, a6, X, cE, cF, az, a7, aA, Y, aB, aC, Z, a8, F, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, a9, cP, cQ, cR, cS, cT, cU, cV, ba int32
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, aa, G, ab, ac, ad, ae int32
	var aD, bb, bc, c6, bd, c7, c8, c9, da, af, aE, aF, db, be, dc, dd int32
	var bf, de, df, dg, dh, di, bg, bh, bi, bj, bk, bl, bm, bn, p, aG int32
	var bo, bp, bq, br, q, r, s, t, u, v, w, dj, dk, x, ag, dl int32
	var dm, dn, do, dp, ah, bs, dq, bt, i, dr, ai, n, aH, bu, bv, aj int32
	var j, aI, bw, bx, ak, by, aJ, aK, bz, bA, ds, bB, y, bC, bD, bE int32
	var dt, bF, du, bG, bH, H, bI, dv, dw, dx, bJ, bK, bL, dy, al, dz int32
	var bM, I, bN, bO, J, bP, bQ, bR, bS, bT, dA, dB, bU, bV, dC, dD int32
	var am, dE, dF, dG, dH, dI, K, bW, k, c, aL, dJ, dK, dL, dM, dN int64
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, an, dX, bX, z, dY, dZ, d0 int64
	var d1, d2, d3, d4, d5, d6, d7, d8, d9 int64
	_ = ce
	A = 0
	bY = m.G0
	b = bY - 160
	m.G0 = b
	bZ = m.Env.PyInterpreterState_Get(m)
	a = m.M
	am = m.Env.PyInterpreterState_GetID(m, bZ)
	a = m.M
	if -1 < am {
		goto w
	}
	L = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if L == 0 {
		goto x
	}
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[0])))
	if b2 == 2 {
		goto y
	}
	Fn187(m, b+159)
	a = m.M
y:
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[1])))
	if b1 == b4 {
		goto z
	}
	N = b + 80
	aM = 0
	b5 = m.G0
	aN = 48
	d = b5 - aN
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aM)
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(b6)
	Fn3039(m, d+36, d+47)
	a = m.M
	dE = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(N))) = dH
	m.G0 = d + aN
A:
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+109)))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(b7)
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+111)))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(b8)
	aO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dI = *(*int64)(unsafe.Add(a, uint32(b)+88))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	z = dI
	q = cb
	r = aO
	s = int32(uint32(aO) >> 8)
	t = b9
	u = ca
	v = cc
	w = cd
b:
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+37)) = uint16(dj)
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+39)) = uint8(dk)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s<<8 | r&255
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
e:
	m.G0 = b + 160
	return
B:
	dD = m.G1
	Fn167(m, dD+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	dC = m.G1
	Fn167(m, dC+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn193(m, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	x = m.Env.PyModule_GetNameObject(m, p)
	a = m.M
	if x != 0 {
		goto F
	}
	ag = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if ag == 0 {
		goto G
	}
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[0])))
	if dn == 2 {
		goto H
	}
	Fn187(m, b+159)
	a = m.M
H:
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[1])))
	if dm == dp {
		goto D
	}
	ah = b + 80
	bs = 0
	dq = m.G0
	bt = 48
	i = dq - bt
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = ag
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(bs)
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(bs)
	dr = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+47)) = uint8(dr)
	Fn3039(m, i+36, i+47)
	a = m.M
	dY = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(ah))) = d1
	m.G0 = i + bt
I:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	ai = b + 80
	d2 = *(*int64)(unsafe.Add(a, uint32(ai)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(ai)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d5
c:
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[2])))
	if 0 < dB {
		goto J
	}
	Fn224(m, p)
	a = m.M
	goto e
K:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c6
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bd + 500352
	c7 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 159
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 20
	if c7 != 2 {
		goto L
	}
	c8 = m.G1
	af = c8 + 500372
M:
	aE = *(*int32)(unsafe.Add(a, uint32(af)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		be = aE
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF + 1
	db = *(*int32)(unsafe.Add(a, uint32(af)))
	be = db
N:
	bX = am
	bg = af
	bh = aF
	bi = ba
	bj = ap
	bk = U
	bl = aB
	bm = a7
	bn = 0
	p = be
O:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bo {
		goto k
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = bp
	if bp != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
k:
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bq {
		goto l
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = br
	if br != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if bn == 0 {
		goto E
	}
	z = bX
	q = bg
	r = bh
	s = bi
	t = bj
	u = bk
	v = bl
	w = bm
	goto b
m:
	aD = int32(uint32(G) >> 8)
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		z = an
		q = aa
		r = G
		s = aD
		t = ab
		u = ac
		v = ad
		w = ae
		goto b
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bc
	if bc != 0 {
		z = an
		q = aa
		r = G
		s = aD
		t = ab
		u = ac
		v = ad
		w = ae
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	z = an
	q = aa
	r = G
	s = aD
	t = ab
	u = ac
	v = ad
	w = ae
	goto b
n:
	cW = *(*int32)(unsafe.Add(a, uint32(ap)))
	Fn754(m, b+112, cW, l)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cX != 1 {
		goto K
	}
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(b)+149)))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(cY)
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+151)))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(cZ)
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+148)))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	dW = *(*int64)(unsafe.Add(a, uint32(b)+128))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	an = dW
	aa = c2
	G = c5
	ab = c0
	ac = c1
	ad = c3
	ae = c4
	goto m
P:
	Fn193(m, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	cV = m.G1
	Fn167(m, cV+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cU = m.G1
	Fn167(m, cU+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+149)))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(cN)
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+151)))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(cO)
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+148)))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	dV = *(*int64)(unsafe.Add(a, uint32(b)+128))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+124))
	z = dV
	q = cR
	r = a9
	s = int32(uint32(a9) >> 8)
	t = cP
	u = cQ
	v = cS
	w = cT
	goto b
T:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn193(m, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aP = m.G1
	K = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[4])))
	ce = base.B2i32(K == -1)
	if K == -1 {
		goto U
	}
	bW = K
V:
	*(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[4]))) = bW
	if K == -1 {
		goto o
	}
	if K == am {
		goto o
	}
	O = m.Env.Malloc(m, int32(8))
	a = m.M
	if O == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 92
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(O))) = aQ + 205535
	aR = 0
	z = 0
	q = O
	r = aR
	s = A
	t = aR
	u = aQ + 525980
	v = 1
	w = A
	goto b
x:
	Fn189(m, b+80)
	a = m.M
	goto A
U:
	bW = am
	goto V
o:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 5
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao + 205627
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ao + 205632
	cf = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 159
	if cf != 2 {
		goto W
	}
	cg = m.G1
	ap = cg + 604704
X:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		goto R
	}
	aq = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[6])))
	e = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[7])))
	o = m.Env.PyUnicode_FromStringAndSize(m, aq+479830, int32(4))
	a = m.M
	if o == 0 {
		goto Q
	}
	B = b + 28
	f = aS + -1
	if f == 0 {
		goto p
	}
	aT = aS + -8
	if uint32(f) < uint32(aT) {
		goto Y
	}
	ar = aT
Z:
	g = 0
aa:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e+g))))
	Q = base.I32_extend8_s(P)
	if Q < 0 {
		goto ab
	}
	if ((e+3)&-4-e-g)&3 != 0 {
		goto ac
	}
	if uint32(ar) <= uint32(g) {
		C = g
		goto q
	}
	R = g
ad:
	aU = e + R
	cj = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	ck = *(*int32)(unsafe.Add(a, uint32(aU)))
	if (cj|ck)&-2139062144 != 0 {
		C = R
		goto q
	}
	as = R + 8
	if uint32(as) < uint32(ar) {
		R = as
		goto ad
	}
	C = as
q:
	if uint32(f) <= uint32(C) {
		D = C
		goto f
	}
	T = C
ae:
	cr = int32(*(*int8)(unsafe.Add(a, uint32(e+T))))
	if cr < 0 {
		D = T
		goto f
	}
	aY = T + 1
	if f != aY {
		T = aY
		goto ae
	}
p:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
af:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cs != 1 {
		goto ag
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+32))
	aZ = base.I32_wrap_i64(aL)
	if aL&4294967296 == 0 {
		goto ah
	}
	a0 = aZ + base.I32_wrap_i64(int64(uint64(aL)>>40))&255
ai:
	Fn460(m, b+112, e, f, aZ, a0)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ct != 1 {
		goto aj
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dM
ak:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		F = ay
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	if a2 != 0 {
		F = ay
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	F = ay
g:
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(b)+69)))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(cG)
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+71)))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(cH)
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dU = *(*int64)(unsafe.Add(a, uint32(b)+48))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	an = dU
	aa = cK
	G = F
	ab = cI
	ac = cJ
	ad = cL
	ae = cM
	goto m
W:
	Fn3085(m, b+112, b+28)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ch != 0 {
		goto S
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ap = ci
	goto X
Y:
	ar = 0
	goto Z
f:
	if uint32(D) < uint32(f) {
		g = D
		goto aa
	}
	goto p
ac:
	D = g + 1
	goto f
ab:
	k = 1103806595072
	cl = m.G1
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl+76202+P))))
	switch cm + -2 {
	case 0:
		goto al
	case 1:
		goto am
	case 2:
		goto an
	default:
		c = k
	}
a:
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = c | base.I64_extend_i32_u(g)
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	goto af
i:
	D = ax + 1
	goto f
h:
	aw = g + 2
	if uint32(f) <= uint32(aw) {
		c = 0
		goto a
	}
	cq = int32(*(*int8)(unsafe.Add(a, uint32(e+aw))))
	if cq <= -65 {
		ax = aw
		goto i
	}
	c = 2203318222848
	goto a
ao:
	au = int32(*(*int8)(unsafe.Add(a, uint32(e+aW))))
	switch P + -240 {
	case 0:
		goto ap
	default:
	case 4:
		goto aq
	}
	if 2 < uint32((Q+15)&255) {
		c = k
		goto a
	}
	if au < -64 {
		goto j
	}
	c = k
	goto a
ar:
	S = int32(*(*int8)(unsafe.Add(a, uint32(e+aV))))
	switch P + -224 {
	case 0:
		goto as
	default:
	case 13:
		goto at
	}
	if uint32((Q+31)&255) < 12 {
		goto au
	}
	if Q&-2 != -18 {
		c = k
		goto a
	}
	if S < -64 {
		goto h
	}
	c = k
	goto a
av:
	cn = int32(*(*int8)(unsafe.Add(a, uint32(e+at))))
	if -65 < cn {
		c = k
		goto a
	}
	ax = at
	goto i
an:
	aW = g + 1
	if uint32(aW) < uint32(f) {
		goto ao
	}
	c = 0
	goto a
am:
	aV = g + 1
	if uint32(aV) < uint32(f) {
		goto ar
	}
	c = 0
	goto a
al:
	at = g + 1
	if uint32(at) < uint32(f) {
		goto av
	}
	c = 0
	goto a
at:
	if -97 < S {
		c = k
		goto a
	}
	goto h
as:
	if S&-32 == -96 {
		goto h
	}
	c = k
	goto a
au:
	if S < -64 {
		goto h
	}
	c = k
	goto a
j:
	aX = g + 2
	if uint32(aX) < uint32(f) {
		goto aw
	}
	c = 0
	goto a
aq:
	if -113 < au {
		c = k
		goto a
	}
	goto j
ap:
	if uint32((au+112)&255) < 48 {
		goto j
	}
	c = k
	goto a
aw:
	co = int32(*(*int8)(unsafe.Add(a, uint32(e+aX))))
	if !(co <= -65) {
		c = 2203318222848
		goto a
	}
	av = g + 3
	if uint32(f) <= uint32(av) {
		c = 0
		goto a
	}
	cp = int32(*(*int8)(unsafe.Add(a, uint32(e+av))))
	if cp < -64 {
		ax = av
		goto i
	}
	c = 3302829850624
	goto a
ax:
	U = m.Env.PyDict_SetItem(m, l, o, E)
	a = m.M
	if -1 < U {
		az = e
		a7 = A
		goto ay
	}
	V = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if V == 0 {
		goto az
	}
	cy = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[0])))
	if cz == 2 {
		goto aA
	}
	Fn187(m, b+159)
	a = m.M
aA:
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[1])))
	if a3 == cB {
		goto P
	}
	W = b + 120
	a4 = 0
	cC = m.G0
	a5 = 48
	h = cC - a5
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = V
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(a4)
	cD = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(cD)
	Fn3039(m, h+36, h+47)
	a = m.M
	dN = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(W))) = dQ
	m.G0 = h + a5
	a6 = a3
aB:
	X = b + 40 | 4
	dR = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(X))) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = dT
	cE = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	az = cF
	a7 = a6
ay:
	aA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aA {
		aB = aA
		goto r
	}
	Y = aA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = Y
	if Y != 0 {
		aB = Y
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	aB = Y
r:
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		a8 = aC
		goto s
	}
	Z = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		a8 = Z
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	if U < 0 {
		F = az
		goto g
	}
	ba = Z
	goto n
aj:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn434(m, b+40, cx)
	a = m.M
	goto ak
ag:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+36))
	E = m.Env.PyUnicode_FromStringAndSize(m, cu, cv)
	a = m.M
	if E != 0 {
		goto ax
	}
	cw = m.G1
	Fn167(m, cw+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	a0 = f
	goto ai
az:
	Fn189(m, b+120)
	a = m.M
	a6 = A
	goto aB
s:
	if -1 < U {
		ba = a8
		goto n
	}
	F = az
	goto g
aC:
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(b)+149)))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(dc)
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+151)))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(dd)
	bf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(b)+148)))
	df = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dh = *(*int32)(unsafe.Add(a, uint32(b)+136))
	dX = *(*int64)(unsafe.Add(a, uint32(b)+128))
	di = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bX = dX
	bg = dg
	bh = bf
	bi = int32(uint32(bf) >> 8)
	bj = de
	bk = df
	bl = dh
	bm = di
	bn = 1
	p = A
	goto O
L:
	Fn3087(m, b+112, b+28)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c9 != 0 {
		goto aC
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+116))
	af = da
	goto M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	n = m.Env.PyUnicode_AsUTF8AndSize(m, x, b+40)
	a = m.M
	if n != 0 {
		goto aD
	}
	Fn239(m, b+120)
	a = m.M
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d6
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	aH = b + 128
	d7 = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(aH)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d9
	bu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bu {
		goto c
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bv
	if bv == 0 {
		goto t
	}
	goto c
G:
	Fn189(m, b+80)
	a = m.M
	goto I
t:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
aD:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j = aj
aE:
	aI = (n+3)&-4 - n
	if uint32(j) < uint32(aI) {
		ak = j
		by = j
		goto aF
	}
	bw = (j - aI) & 7
	bx = j - bw
	if uint32(j) < uint32(bw) {
		goto aG
	}
	ak = bx
	by = aI
aF:
	aJ = j - ak
	aK = j + n + -1
aH:
	if aJ == 0 {
		goto aI
	}
	bz = -1
	bA = aJ + bz
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if ds != 46 {
		aJ = bA
		aK = aK + bz
		goto aH
	}
	bJ = bA + ak
aJ:
	bK = bJ
	bL = 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(b))) = bL
	dy = *(*int32)(unsafe.Add(a, uint32(b)))
	if dy != 1 {
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(n+al))))
	if dz == 46 {
		goto aL
	}
	if uint32(aj) < uint32(al) {
		goto u
	}
	j = al
	goto aE
d:
	bS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bS {
		goto c
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bT
	if bT != 0 {
		goto c
	}
	goto t
v:
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	goto d
u:
	J = m.Env.PyUnicode_FromStringAndSize(m, n, aj)
	a = m.M
	if J == 0 {
		goto B
	}
	Fn166(m, l0, l1, J, p)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bP {
		goto d
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bQ
	if bQ != 0 {
		goto d
	}
	bR = J
	goto v
aL:
	bM = al + 1
	I = m.Env.PyUnicode_FromStringAndSize(m, n+bM, aj-bM)
	a = m.M
	if I == 0 {
		goto C
	}
	Fn166(m, l0, l1, I, p)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bN {
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bO
	if bO == 0 {
		bR = I
		goto v
	}
	goto d
aM:
	dx = m.G1
	Fn241(m, 0, y, j, dx+521956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	dw = m.G1
	Fn241(m, bx, j, j, dw+521972)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	bB = 774778414
	y = ak
aN:
	if uint32(y) <= uint32(by) {
		goto aO
	}
	bC = -8
	bD = 16843008
	bE = n + y
	dt = *(*int32)(unsafe.Add(a, uint32(bE+bC)))
	bF = dt ^ bB
	du = *(*int32)(unsafe.Add(a, uint32(bE+-4)))
	bG = du ^ bB
	bH = -2139062144
	if (bD-bF|bF)&(bD-bG|bG)&bH == bH {
		y = y + bC
		goto aN
	}
aO:
	if uint32(j) < uint32(y) {
		goto aM
	}
	H = y
aP:
	if H == 0 {
		bK = H
		bL = 0
		goto aK
	}
	bI = H + -1
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(n+-1+H))))
	if dv == 46 {
		bJ = bI
		goto aJ
	}
	H = bI
	goto aP
J:
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bU {
		goto e
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bV
	if bV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto e
}
func Fn196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b7, b, aO, aP, aQ, b8, b9, ca, cb, Y, cc, aR, cd, ce, Z, cf int32
	var aa, aS, y, aT, aU, aV, F, aW, G, cg, ch, H, I, ci, p, aX int32
	var cj, aY, ab, aZ, ck, cl, cm, cn, co, a0, ac, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, l, q, ad, cp, cq, cr, z, h, bb, i, bc int32
	var ae, e, J, K, L, bd, cs, ct, af, cu, cv, ag, be, bf, cw, N int32
	var ah, bg, cx, ai, cy, aj, cz, ak, A, O, cA, bh, B, cB, al, cC int32
	var k, bi, bj, cD, cE, cF, cG, cH, P, cI, r, am, bk, cJ, bl, an int32
	var cK, cL, cM, cN, cO, ao, ap, bm, aq, ar, bn, cP, bo, cQ, bp, as int32
	var bq, cR, Q, cS, br, bs, bt, cT, bu, bv, n, bw, s, u, v, at int32
	var au, bx, av, aw, by, ax, cU, C, cV, bz, ay, cW, D, cX, bA, f int32
	var az, bB, aA, aB, bC, R, S, T, aC, bD, bE, cY, cZ, c0, bF, bG int32
	var bH, aD, c1, U, c2, bI, bJ, bK, c3, bL, bM, o, bN, t, w, x int32
	var aE, aF, bO, aG, aH, bP, c4, c5, bQ, c6, bR, c7, aI, bS, c8, bT int32
	var aJ, c9, E, da, bU, g, aK, bV, aL, aM, V, W, bW, X, aN, bX int32
	var bY, db int32
	var d, dc, j, c, dd, bZ, de, b0, df, dg, dh, di, dj, dk, dl, dm int64
	var dn, b1, b2, b3, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz int64
	var dA, dB, b4, b5, b6 int64
	b7 = m.G0
	b = b7 - 240
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	aO = l1 + 16
	aP = *(*int32)(unsafe.Add(a, uint32(l5)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	if b9 == 3 {
		Y = aO
		goto y
	}
	Fn3069(m, b+176, aO, l2)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ca != 0 {
		goto z
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Y = cb
y:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l3
	aR = Y + 12
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if cd == 3 {
		goto h
	}
	ce = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[8])))
	if 2 < uint32(Z) {
		goto A
	}
	cf = Fn3018(m, Z)
	a = m.M
	y = cf
B:
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aT + -1
	d = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if aT != 1 {
		goto C
	}
	Fn3019(m, y)
	a = m.M
C:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(aV)
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(aU)
	if aU == aV {
		goto D
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = 0
E:
	if F<<3 == G {
		goto F
	}
	dc = *(*int64)(unsafe.Add(a, uint32(aW+G)))
	if dc != d {
		G = G + 8
		goto E
	}
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(cg)
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aR
G:
	m.G0 = b + 240
	return
b:
	db = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(db)
	goto h
c:
	aK = g + 1
	if uint32(aK) < uint32(o) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = g
	goto b
I:
	g = x + 2
	goto c
J:
	g = x + 3
	goto c
K:
	aJ = m.G1
	c9 = m.G0
	E = c9 - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aJ + 38903
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = b + 232
	da = m.G1
	bU = da + 595032
	Fn781(m, 0, E+8, bU, E+12, bU, aJ+474670, 65, aJ+595448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bR = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bR
	c7 = m.G2
	aI = 8
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = base.I64_extend_i32_u(c7+aI)<<32 | base.I64_extend_i32_u(b+aI)
	bS = b + 136
	c8 = m.G1
	bT = b + 176
	Fn214(m, bS, c8+1329, bT)
	a = m.M
	Fn3072(m, bT, l0+aI, bS)
	a = m.M
	dy = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dB
	*(*int32)(unsafe.Add(a, uint32(l0))) = bR
	goto G
n:
	du = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dx
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aR
	do = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = do
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cZ
	*(*uint8)(unsafe.Add(a, uint32(b)+172)) = uint8(cc)
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if c0 != 3 {
		goto L
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bG == 0 {
		goto M
	}
	bH = bG
	aD = bF + 8
N:
	c1 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aD)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[2])))
	if 0 < c2 {
		goto O
	}
	Fn224(m, U)
	a = m.M
i:
	bK = bH + -1
	if bK != 0 {
		bH = bK
		aD = aD + 12
		goto N
	}
M:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if c3 == 0 {
		goto P
	}
	m.Env.Free(m, bF)
	a = m.M
P:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bM)
	*(*uint8)(unsafe.Add(a, uint32(b)+232)) = uint8(bL)
	if bL == bM {
		goto K
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if o == 0 {
		goto b
	}
	bN = o & 3
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(o) < 4 {
		aF = 0
		goto p
	}
	w = t
	x = 0
Q:
	dp = *(*int64)(unsafe.Add(a, uint32(w)))
	if dp == d {
		g = x
		goto c
	}
	dq = *(*int64)(unsafe.Add(a, uint32(w+8)))
	if dq != d {
		goto R
	}
	g = x + 1
	goto c
d:
	cY = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(cY)
	goto n
e:
	az = f + 1
	if uint32(az) < uint32(n) {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = f
	goto d
T:
	f = u + 2
	goto e
U:
	f = u + 3
	goto e
V:
	ay = m.G1
	cW = m.G0
	D = cW - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ay + 38903
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = b + 136
	cX = m.G1
	bA = cX + 595032
	Fn781(m, 0, D+8, bA, D+12, bA, ay+474670, 65, ay+595448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ax = m.G1
	cU = m.G0
	C = cU - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ax + 38903
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = b + 136
	cV = m.G1
	bz = cV + 595032
	Fn781(m, 0, C+8, bz, C+12, bz, ax+474670, 65, ax+595448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dn
	goto m
A:
	aa = Z + -8
	aS = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aS + 1
	if aS <= -1 {
		goto W
	}
	y = aa
	goto B
F:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if F != ch {
		a0 = aW
		goto q
	}
	H = 4
	I = l1 + H
	ci = m.G0
	p = ci - 16
	m.G0 = p
	aX = *(*int32)(unsafe.Add(a, uint32(I)))
	cj = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aY = aX << 1
	if uint32(H) < uint32(aY) {
		goto X
	}
	ab = H
Y:
	aZ = 8
	Fn3040(m, p+H, aX, cj, ab, aZ, aZ)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ck != 1 {
		goto Z
	}
	cl = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn257(m, cl, cm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int64)(unsafe.Add(a, uint32(a0+F<<3))) = d
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = F + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 17179869184
	a1 = ac
	a2 = b8
	a3 = 4
aa:
	switch a2 {
	case 0:
		goto ab
	case 1:
		goto r
	default:
		goto o
	}
ac:
	co = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a0 = co
	goto q
X:
	ab = aY
	goto Y
Z:
	cn = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(I))) = ab
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = cn
	m.G0 = p + 16
	goto ac
ad:
	de = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = de
	cP = m.G2
	b0 = base.I64_extend_i32_u(cP+8) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b0 | base.I64_extend_i32_u(b+232)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b0 | base.I64_extend_i32_u(b+60)
	bo = b + 124
	cQ = m.G1
	Fn214(m, bo, cQ+30045, b+136)
	a = m.M
	Fn3072(m, b+24, b+88, bo)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto ae
	}
	as = bp + 8
	bq = q
af:
	cR = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(as)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[2])))
	if 0 < cS {
		goto ag
	}
	Fn224(m, Q)
	a = m.M
j:
	bt = bq + -1
	if bt != 0 {
		as = as + 12
		bq = bt
		goto af
	}
ae:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cT == 0 {
		goto ah
	}
	m.Env.Free(m, bp)
	a = m.M
ah:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bv)
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(bu)
	if bu == bv {
		goto V
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n == 0 {
		goto d
	}
	bw = n & 3
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(n) < 4 {
		au = 0
		goto s
	}
	u = 0
	v = s
ai:
	df = *(*int64)(unsafe.Add(a, uint32(v)))
	if df == d {
		f = u
		goto e
	}
	dg = *(*int64)(unsafe.Add(a, uint32(v+8)))
	if dg != d {
		goto aj
	}
	f = u + 1
	goto e
t:
	l = a9
	q = a1
	ad = a3
ak:
	cp = *(*int32)(unsafe.Add(a, uint32(l)))
	if cp != 3 {
		aq = q
		ar = ad
		goto u
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l+12)))
	m.T0[cq].(func(*base.Module, int32))(m, b+80)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cr == 0 {
		goto al
	}
	z = b + 136
	h = *(*int32)(unsafe.Add(a, uint32(l+4)))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+8))
	i = bb + -1
	if i == 0 {
		goto v
	}
	bc = bb + -8
	if uint32(i) < uint32(bc) {
		goto am
	}
	ae = bc
an:
	e = 0
ao:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h+e))))
	K = base.I32_extend8_s(J)
	if K < 0 {
		goto ap
	}
	if ((h+3)&-4-h-e)&3 != 0 {
		goto aq
	}
	if uint32(ae) <= uint32(e) {
		A = e
		goto w
	}
	L = e
ar:
	bd = h + L
	cs = *(*int32)(unsafe.Add(a, uint32(bd+4)))
	ct = *(*int32)(unsafe.Add(a, uint32(bd)))
	if (cs|ct)&-2139062144 != 0 {
		A = L
		goto w
	}
	af = L + 8
	if uint32(af) < uint32(ae) {
		L = af
		goto ar
	}
	A = af
w:
	if uint32(i) <= uint32(A) {
		B = A
		goto f
	}
	O = A
as:
	cA = int32(*(*int8)(unsafe.Add(a, uint32(h+O))))
	if cA < 0 {
		B = O
		goto f
	}
	bh = O + 1
	if i != bh {
		O = bh
		goto as
	}
v:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
at:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cB == 0 {
		goto ad
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dd
	al = m.G1
	cC = m.G0
	k = cC - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(k))) = al + 475794
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = al + 525724
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 232
	bi = m.G2
	bZ = 32
	bj = 8
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(bi+28)<<(uint(bZ)%64) | base.I64_extend_i32_u(k+bj)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(bi+bj)<<(uint(bZ)%64) | base.I64_extend_i32_u(k)
	cD = m.G1
	Fn217(m, cD+3518, k+16, al+525836)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	a6 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if a6 == 0 {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	a8 = a7 + a6*28
	a9 = a7
	ba = 2
	goto t
ab:
	a4 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if a4 == 0 {
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	a8 = a5 + a4*28
	a9 = a5
	ba = 1
	goto t
u:
	bn = l + 28
	if bn == a8 {
		a1 = aq
		a2 = ba
		a3 = ar
		goto aa
	}
	l = bn
	q = aq
	ad = ar
	goto ak
al:
	cE = *(*int32)(unsafe.Add(a, uint32(l+8)))
	cF = *(*int32)(unsafe.Add(a, uint32(l+4)))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if q != cH {
		ao = ad
		goto x
	}
	P = b + 68
	cI = m.G0
	r = cI - 16
	m.G0 = r
	am = 4
	bk = *(*int32)(unsafe.Add(a, uint32(P)))
	cJ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bl = bk << 1
	if uint32(am) < uint32(bl) {
		goto au
	}
	an = am
av:
	Fn3040(m, r+am, bk, cJ, an, 4, 12)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if cK != 1 {
		goto aw
	}
	cL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn257(m, cL, cM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	ae = 0
	goto an
f:
	if uint32(B) < uint32(i) {
		e = B
		goto ao
	}
	goto v
aq:
	B = e + 1
	goto f
ap:
	j = 1103806595072
	cu = m.G1
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu+76202+J))))
	switch cv + -2 {
	case 0:
		goto ax
	case 1:
		goto ay
	case 2:
		goto az
	default:
		c = j
	}
a:
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = c | base.I64_extend_i32_u(e)
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	goto at
k:
	B = ak + 1
	goto f
g:
	aj = e + 2
	if uint32(i) <= uint32(aj) {
		c = 0
		goto a
	}
	cz = int32(*(*int8)(unsafe.Add(a, uint32(h+aj))))
	if cz <= -65 {
		ak = aj
		goto k
	}
	c = 2203318222848
	goto a
aA:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(h+bf))))
	switch J + -240 {
	case 0:
		goto aB
	default:
	case 4:
		goto aC
	}
	if 2 < uint32((K+15)&255) {
		c = j
		goto a
	}
	if ah < -64 {
		goto l
	}
	c = j
	goto a
aD:
	N = int32(*(*int8)(unsafe.Add(a, uint32(h+be))))
	switch J + -224 {
	case 0:
		goto aE
	default:
	case 13:
		goto aF
	}
	if uint32((K+31)&255) < 12 {
		goto aG
	}
	if K&-2 != -18 {
		c = j
		goto a
	}
	if N < -64 {
		goto g
	}
	c = j
	goto a
aH:
	cw = int32(*(*int8)(unsafe.Add(a, uint32(h+ag))))
	if -65 < cw {
		c = j
		goto a
	}
	ak = ag
	goto k
az:
	bf = e + 1
	if uint32(bf) < uint32(i) {
		goto aA
	}
	c = 0
	goto a
ay:
	be = e + 1
	if uint32(be) < uint32(i) {
		goto aD
	}
	c = 0
	goto a
ax:
	ag = e + 1
	if uint32(ag) < uint32(i) {
		goto aH
	}
	c = 0
	goto a
aF:
	if -97 < N {
		c = j
		goto a
	}
	goto g
aE:
	if N&-32 == -96 {
		goto g
	}
	c = j
	goto a
aG:
	if N < -64 {
		goto g
	}
	c = j
	goto a
l:
	bg = e + 2
	if uint32(bg) < uint32(i) {
		goto aI
	}
	c = 0
	goto a
aC:
	if -113 < ah {
		c = j
		goto a
	}
	goto l
aB:
	if uint32((ah+112)&255) < 48 {
		goto l
	}
	c = j
	goto a
aI:
	cx = int32(*(*int8)(unsafe.Add(a, uint32(h+bg))))
	if !(cx <= -65) {
		c = 2203318222848
		goto a
	}
	ai = e + 3
	if uint32(i) <= uint32(ai) {
		c = 0
		goto a
	}
	cy = int32(*(*int8)(unsafe.Add(a, uint32(h+ai))))
	if cy < -64 {
		ak = ai
		goto k
	}
	c = 3302829850624
	goto a
x:
	ap = ao + q*12
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = cE
	*(*int32)(unsafe.Add(a, uint32(ap))) = cF
	bm = q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bm
	aq = bm
	ar = ao
	goto u
aJ:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ao = cO
	goto x
au:
	an = bl
	goto av
aw:
	cN = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(P))) = an
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = cN
	m.G0 = r + 16
	goto aJ
ag:
	br = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < br {
		goto j
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bs
	if bs != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto j
s:
	bx = bw
	av = au
	aw = s + au<<3
aK:
	dj = *(*int64)(unsafe.Add(a, uint32(aw)))
	if dj == d {
		f = av
		goto e
	}
	by = bx + -1
	if by != 0 {
		bx = by
		av = av + 1
		aw = aw + 8
		goto aK
	}
	goto d
aL:
	if bw == 0 {
		goto d
	}
	au = at
	goto s
aj:
	dh = *(*int64)(unsafe.Add(a, uint32(v+16)))
	if dh == d {
		goto T
	}
	di = *(*int64)(unsafe.Add(a, uint32(v+24)))
	if di == d {
		goto U
	}
	at = u + 4
	if n&268435452 != at {
		u = at
		v = v + 32
		goto ai
	}
	goto aL
S:
	if (f-n)&1 == 0 {
		goto aM
	}
	aA = az
	aB = f
aN:
	if n+-2 == f {
		bE = aB
		goto aO
	}
	bC = n - aA
	R = s + aA<<3
	S = aB
aP:
	b2 = *(*int64)(unsafe.Add(a, uint32(R)))
	if b2 == d {
		T = S
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(s+S<<3))) = b2
	T = S + 1
aQ:
	b3 = *(*int64)(unsafe.Add(a, uint32(R+8)))
	if b3 == d {
		aC = T
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(s+T<<3))) = b3
	aC = T + 1
aR:
	bD = bC + -2
	if bD != 0 {
		bC = bD
		R = R + 16
		S = aC
		goto aP
	}
	bE = aC
aO:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bE
	goto d
aM:
	b1 = *(*int64)(unsafe.Add(a, uint32(s+az<<3)))
	if b1 == d {
		bB = f
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(s+f<<3))) = b1
	bB = f + 1
aS:
	aA = f + 2
	aB = bB
	goto aN
L:
	Fn3073(m, b+176, l1+40, b+136)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if c4 == 0 {
		goto h
	}
	c5 = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(c5+8)<<32 | base.I64_extend_i32_u(b+60)
	bQ = b + 220
	c6 = m.G1
	Fn835(m, bQ, c6+29749, b+136)
	a = m.M
	Fn3072(m, b+24, b+184, bQ)
	a = m.M
	goto n
O:
	bI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bI {
		goto i
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bJ
	if bJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto i
p:
	bO = bN
	aG = t + aF<<3
	aH = aF
aT:
	dt = *(*int64)(unsafe.Add(a, uint32(aG)))
	if dt == d {
		g = aH
		goto c
	}
	bP = bO + -1
	if bP != 0 {
		bO = bP
		aG = aG + 8
		aH = aH + 1
		goto aT
	}
	goto b
aU:
	if bN == 0 {
		goto b
	}
	aF = aE
	goto p
R:
	dr = *(*int64)(unsafe.Add(a, uint32(w+16)))
	if dr == d {
		goto I
	}
	ds = *(*int64)(unsafe.Add(a, uint32(w+24)))
	if ds == d {
		goto J
	}
	aE = x + 4
	if o&268435452 != aE {
		w = w + 32
		x = aE
		goto Q
	}
	goto aU
H:
	if (g-o)&1 == 0 {
		goto aV
	}
	aL = g
	aM = aK
aW:
	if o+-2 == g {
		bY = aL
		goto aX
	}
	V = aL
	W = t + aM<<3
	bW = o - aM
aY:
	b5 = *(*int64)(unsafe.Add(a, uint32(W)))
	if b5 == d {
		X = V
		goto aZ
	}
	*(*int64)(unsafe.Add(a, uint32(t+V<<3))) = b5
	X = V + 1
aZ:
	b6 = *(*int64)(unsafe.Add(a, uint32(W+8)))
	if b6 == d {
		aN = X
		goto a0
	}
	*(*int64)(unsafe.Add(a, uint32(t+X<<3))) = b6
	aN = X + 1
a0:
	bX = bW + -2
	if bX != 0 {
		V = aN
		W = W + 16
		bW = bX
		goto aY
	}
	bY = aN
aX:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bY
	goto b
aV:
	b4 = *(*int64)(unsafe.Add(a, uint32(t+aK<<3)))
	if b4 == d {
		bV = g
		goto a1
	}
	*(*int64)(unsafe.Add(a, uint32(t+g<<3))) = b4
	bV = g + 1
a1:
	aL = bV
	aM = g + 2
	goto aW
}
func Fn583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aT, b, aU, aV, aW, S, aX, T, u, aY, U, aZ, V, W, L, a0 int32
	var a1, a2, X, a3, c, v, a4, a5, a6, a7, a8, w, Y, a9, Z, d int32
	var ba, x, aa, bb, bc, bd, be, ab, bf, ac, y, bg, ad, bh, ae, af int32
	var i, N, z, j, A, O, k, o, ag, bi, h, ah, bj, ai, aj, P int32
	var bk, bl, bm, bn, bo, B, ak, C, bp, bq, br, bs, bt, D, al, bu int32
	var am, e, bv, E, bw, an, F, bx, by, bz, bA, bB, ao, bC, ap, f int32
	var bD, aq, ar, r, as, at, n, au, av, aw, ax, ay, az, s, G, aA int32
	var aB, aC, bE, t, aD, aE, aF, aG, p, aH, aI, q, Q, bF, bG, bH int32
	var aJ, bI, aK, H, bJ, bK, bL, bM, bN, I, aL, bO, aM, g, bP, J int32
	var K, aN, bQ, l, aO, aP int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, R, aQ int64
	var aR, aS, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int64
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int64
	var cz, cA, cB int64
	aT = m.G0
	b = aT - 320
	m.G0 = b
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+87)))
	if aV&32 != 0 {
		goto s
	}
	aW = m.G14
	S = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741824 <= S {
		goto t
	}
	aX = m.G14
	*(*int32)(unsafe.Add(a, uint32(aX))) = S + 1
t:
	T = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < T {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = T + 1
u:
	u = m.Env.Malloc(m, int32(8))
	a = m.M
	if u == 0 {
		goto v
	}
	aY = m.G14
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(u))) = l3
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(U)
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aZ + 526372
	V = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < V {
		goto h
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = W
	if W != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = b + 320
	return
a:
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aO {
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
	if aP != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
c:
	if l1&1 != 0 {
		goto w
	}
	aN = q
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aN
	goto b
i:
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	if t != 0 {
		goto y
	}
	p = l3
e:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if aH <= 1073741823 {
		goto z
	}
	q = p
	goto c
v:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if l4&1 == 0 {
		q = l3
		goto c
	}
	L = m.G1
	bR = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = bR
	a0 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b + 319
	if a0 != 2 {
		goto A
	}
	X = L + 501372
B:
	a3 = *(*int32)(unsafe.Add(a, uint32(X)))
	c = m.Env.PyObject_GetAttr(m, l2, a3)
	a = m.M
	if c != 0 {
		goto C
	}
	v = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if v == 0 {
		goto D
	}
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[0])))
	if a6 == 2 {
		goto E
	}
	Fn187(m, b+319)
	a = m.M
E:
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[1])))
	if a5 == a8 {
		goto F
	}
	w = b + 96
	Y = 0
	a9 = m.G0
	Z = 48
	d = a9 - Z
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(Y)
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(ba)
	Fn3039(m, d+36, d+47)
	a = m.M
	bS = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(w))) = bV
	m.G0 = d + Z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	x = b + 96
	bW = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bZ
	l = l3
	goto a
A:
	a1 = m.G1
	a2 = Fn272(m, a1+501368, b+232)
	a = m.M
	X = a2
	goto B
F:
	Fn193(m, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G22
	if aa == bb {
		goto k
	}
	bc = m.G22
	bd = m.Env.PyType_IsSubtype(m, aa, bc)
	a = m.M
	if bd != 0 {
		goto k
	}
	be = m.G22
	ab = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741824 <= ab {
		goto H
	}
	bf = m.G22
	*(*int32)(unsafe.Add(a, uint32(bf))) = ab + 1
H:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
I:
	y = m.Env.Malloc(m, int32(8))
	a = m.M
	if y == 0 {
		goto J
	}
	bg = m.G22
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(y))) = c
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ad)
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bh + 526372
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	l = l3
	goto a
D:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	Fn189(m, b+96)
	a = m.M
	goto G
K:
	bE = m.G1
	Fn167(m, bE+525396)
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
k:
	i = m.Env.PyDict_Keys(m, l3)
	a = m.M
	if i == 0 {
		goto K
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if N == 0 {
		t = 0
		goto i
	}
	z = b + 280
	j = b + 240
	A = 0
	O = A
	k = A
	o = A
	ag = A
L:
	bi = *(*int32)(unsafe.Add(a, uint32(i)+12))
	h = *(*int32)(unsafe.Add(a, uint32(bi+O)))
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ah + 1
M:
	bj = m.Env.PySet_Contains(m, c, h)
	a = m.M
	switch bj {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	Fn286(m, b+232)
	a = m.M
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if b0 != 1 {
		goto P
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b4
Q:
	R = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+70)) = R
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+14)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+22)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+30)) = R
	aS = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+38)) = aS
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aS
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aR
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	r = k
m:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		n = r
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		n = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = r
f:
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto n
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if n == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		l = l3
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		l = l3
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = l3
	goto a
d:
	aA = ag + 1
	aB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(N) < uint32(aB) {
		goto R
	}
	aC = aB
S:
	if uint32(aC) <= uint32(aA) {
		t = s
		goto i
	}
	O = O + 4
	k = s
	o = G
	ag = aA
	goto L
T:
	Fn193(m, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn193(m, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if o != 0 {
		B = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 13
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P + 55058
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P + 55071
	bk = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 319
	if bk != 2 {
		goto V
	}
	bl = m.G1
	B = bl + 604408
o:
	if k != 0 {
		E = k
		goto p
	}
	ak = m.Env.PyDict_Copy(m, l3)
	a = m.M
	if ak != 0 {
		E = ak
		goto p
	}
	C = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if C == 0 {
		goto W
	}
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	br = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[0])))
	if br == 2 {
		goto X
	}
	Fn187(m, b+319)
	a = m.M
X:
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[1])))
	if bq == bt {
		goto U
	}
	D = b + 280
	al = 0
	bu = m.G0
	am = 48
	e = bu - am
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(al)
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bv)
	Fn3039(m, e+36, e+47)
	a = m.M
	b5 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(D))) = b8
	m.G0 = e + am
Y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	b9 = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cc
	r = 0
	goto m
O:
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		s = k
		G = o
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		s = k
		G = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	s = k
	G = o
	goto d
P:
	Fn189(m, b+128)
	a = m.M
	goto Q
Z:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	r = k
	goto m
V:
	bm = m.G1
	Fn450(m, b+232, bm+604404, b+48)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if bn != 0 {
		goto Z
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+236))
	B = bo
	goto o
p:
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	an = m.Env.PyDict_SetItem(m, E, h, bw)
	a = m.M
	if -1 < an {
		goto q
	}
	F = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if F == 0 {
		goto aa
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[0])))
	if bz == 2 {
		goto ab
	}
	Fn187(m, b+319)
	a = m.M
ab:
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[1])))
	if by == bB {
		goto T
	}
	ao = 0
	bC = m.G0
	ap = 48
	f = bC - ap
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(ao)
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(bD)
	Fn3039(m, f+36, f+47)
	a = m.M
	cd = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = cg
	m.G0 = f + ap
	ch = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ck
q:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if 0 <= an {
		s = E
		G = B
		goto d
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	n = E
	goto f
W:
	Fn189(m, b+280)
	a = m.M
	goto Y
aa:
	Fn189(m, b+200)
	a = m.M
	goto q
R:
	aC = N
	goto S
y:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < aF {
		p = t
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = aG
	if aG != 0 {
		p = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
	p = t
	goto e
z:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = p
	goto c
ac:
	bQ = m.G1
	Fn167(m, bQ+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn193(m, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Q = m.G1
	ct = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = ct
	bF = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b + 319
	if bF != 2 {
		goto ae
	}
	aJ = Q + 501388
af:
	bI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = m.Env.PyObject_GetAttr(m, l2, bI)
	a = m.M
	if aK != 0 {
		goto ag
	}
	H = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if H == 0 {
		goto ah
	}
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[0])))
	if bL == 2 {
		goto ai
	}
	Fn187(m, b+319)
	a = m.M
ai:
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[1])))
	if bK == bN {
		goto ad
	}
	I = b + 168
	aL = 0
	bO = m.G0
	aM = 48
	g = bO - aM
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(aL)
	bP = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(bP)
	Fn3039(m, g+36, g+47)
	a = m.M
	cu = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(I))) = cx
	m.G0 = g + aM
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 1
aj:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	J = b + 168
	cy = *(*int64)(unsafe.Add(a, uint32(J)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cB
	l = q
	goto a
ae:
	bG = m.G1
	bH = Fn272(m, bG+501384, b+232)
	a = m.M
	aJ = bH
	goto af
ag:
	K = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if K == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = q
	aN = K
	goto x
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	Fn189(m, b+168)
	a = m.M
	goto aj
}
func Fn829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bl, bm, b, bn, bo, E, s, bp, o, F, ab, ac, bq, ad, ae, G int32
	var H, br, bs, bt, bu, bv, I, bw, bx, by, bz, af, bA, k, t, bB int32
	var i, u, v, J, ag, ah, bC, K, bD, bE, c, ai, f, aj, L, bF int32
	var bG, bH, ak, bI, g, w, bJ, bK, bL, bM, bN, x, al, bO, am, e int32
	var bP, bQ, an, ao, ap, aq, ar, as, bR, at, bS, bT, bU, bV, au, bW int32
	var bX, bY, j, av, aw, ax, ay, az, aA, bZ, b0, b1, aB, aC, aD, aE int32
	var b2, N, aF, aG, aH, d, r, b3, O, b4, b5, b6, P, Q, b7, R int32
	var y, aI, b8, p, b9, ca, S, aJ, z, aK, aL, cb, cc, cd, aM, T int32
	var U, V, aN, q, ce, W, cf, X, cg, ch, ci, cj, ck, cl, aO, aP int32
	var cm, cn, co, aQ, cp, aR, cq, cr, aS, cs, ct, A, B, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, C, D, a1, a2, a3, a4, a5, a6, a7, a8, cu int32
	var cv, cw, a9, cx, ba, cy, l, cz, bb, Y, cA, h, bc, bd, cB, Z int32
	var be, bf, bg, cC, n, cD int32
	var bh, bi, bj, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int64
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, aa int64
	var c6, c7, bk int64
	bl = 0
	bm = m.G0
	b = bm - 240
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(bl)
	bn = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = bn + 1
	bo = *(*int32)(unsafe.Add(a, uint32(l3)))
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bo != E {
		I = E
		goto k
	}
	s = 1
	bp = m.G0
	o = bp - 16
	m.G0 = o
	F = s + E
	if uint32(s) <= uint32(F) {
		goto x
	}
	ab = 0
	Fn257(m, ab, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bw = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bx = 123
	*(*uint8)(unsafe.Add(a, uint32(bw+I))) = uint8(bx)
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = I + 1
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(l3)<<32 | 256
	by = m.G1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[14]))))
	if bz == 3 {
		goto y
	}
	Fn402(m)
	a = m.M
y:
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	af = base.I32_wrap_i64(bj)
	bA = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if base.I32_wrap_i64(bi) != bA {
		goto d
	}
	k = b + 52
	t = b + 128
	bB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = b + 88
	u = b + 200
	v = b + 92
	J = af
	ag = base.I32_wrap_i64(bh)
	ah = bB
l:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bC == -1 {
		goto z
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = K
	bD = m.Env.PyDict_Next(m, J, b+8|4, b+80, b+192)
	a = m.M
	if bD == K {
		goto A
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bE + -1
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
B:
	f = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aj + 1
C:
	L = m.G1
	cE = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = cE
	bF = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b + 239
	if bF != 2 {
		goto D
	}
	ak = L + 499144
E:
	bI = *(*int32)(unsafe.Add(a, uint32(ak)))
	g = m.Env.PyObject_GetAttr(m, f, bI)
	a = m.M
	if g != 0 {
		goto F
	}
	w = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if w == 0 {
		goto G
	}
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[0])))
	if bL == 2 {
		goto H
	}
	Fn187(m, b+239)
	a = m.M
H:
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[1])))
	if bK == bN {
		goto I
	}
	x = b + 128
	al = 0
	bO = m.G0
	am = 48
	e = bO - am
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(al)
	bP = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bP)
	Fn3039(m, e+36, e+47)
	a = m.M
	cF = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(x))) = cI
	m.G0 = e + am
J:
	cJ = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(i))) = cM
e:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto m
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto n
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	cW = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(k))) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = cY
	bZ = *(*int32)(unsafe.Add(a, uint32(v)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b1
	cZ = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = c1
	Fn623(m, l0, b+192)
	a = m.M
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	be = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < be {
		goto c
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bf
	if bf != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
c:
	m.G0 = b + 240
	return
K:
	bv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	I = bv
	goto k
x:
	ac = *(*int32)(unsafe.Add(a, uint32(l3)))
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ad = 8
	ae = ac << 1
	if uint32(F) < uint32(ae) {
		goto L
	}
	G = F
M:
	if uint32(G) < uint32(ad) {
		goto N
	}
	H = G
O:
	Fn259(m, o+4, ac, bq, H, s, s)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if br != 1 {
		goto P
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn257(m, bs, bt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	G = ae
	goto M
N:
	H = ad
	goto O
P:
	bu = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = H
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = bu
	m.G0 = o + 16
	goto K
d:
	bg = m.G1
	cC = m.G0
	n = cC - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bg + 50068
	cD = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(cD)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = bg + 495428
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn2771(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Y = m.G1
	cA = m.G0
	h = cA - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(h))) = Y + 461777
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Y + 495332
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 239
	bc = m.G2
	bk = 32
	bd = 8
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(bc+28)<<(uint(bk)%64) | base.I64_extend_i32_u(h+bd)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(bc+bd)<<(uint(bk)%64) | base.I64_extend_i32_u(h)
	cB = m.G1
	Fn217(m, cB+3518, h+16, Y+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bb = m.G1
	Fn217(m, bb+211140, 81, bb+517260)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn193(m, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ba = m.G1
	cy = m.G0
	l = cy - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ba + 50028
	cz = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(cz)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = ba + 495412
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn2771(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a5 {
		goto o
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	if a6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto p
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if cw == cx {
		J = a9
		ag = cv
		ah = cu
		goto l
	}
	goto d
S:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = aQ
	D = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = aR
	if D == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	if C == 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a3 {
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a4
	if a4 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto a
b:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
T:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cn != 1 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+200))
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = cp
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = co
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[17])))
	aS = cr + 8
	Fn834(m, b+192, b, b+36, aS, b+160, aS, l2)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cs == -1 {
		goto S
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ct
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c7
	A = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = aQ
	B = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = aR
	if B == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	if A == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Fn452(m, b+40)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aF {
		goto r
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aG
	if aG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
r:
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if aH&1 != 0 {
		goto R
	}
	if aH&65280 == 0 {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = d + 12
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	O = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = O
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+12)))
	if b4 != 0 {
		goto U
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = b5
j:
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	if ce != q {
		X = q
		goto V
	}
	W = 1
	Fn255(m, d, q, W, W, W)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = cf
V:
	cg = 255
	*(*uint8)(unsafe.Add(a, uint32(b+8))) = uint8(cg)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = X + 1
	ch = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ci = 125
	*(*uint8)(unsafe.Add(a, uint32(ch+X))) = uint8(ci)
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if cj == 255 {
		goto i
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4294967296
	ck = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ck + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b + 80
	cl = Fn753(m, b+160, b+192)
	a = m.M
	if cl != 0 {
		goto Q
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+84))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aa&255 != 3 {
		goto W
	}
	aP = base.I32_wrap_i64(int64(uint64(aa) >> 32))
	cm = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	m.T0[cm].(func(*base.Module, int32))(m, aP)
	a = m.M
W:
	if aO == -1 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c6
	*(*int32)(unsafe.Add(a, uint32(l0))) = aO
	goto c
D:
	bG = m.G1
	bH = Fn272(m, bG+499140, b+192)
	a = m.M
	ak = bH
	goto E
X:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = j
	Fn451(m, b+192, b+36, l2)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if b2 != 1 {
		goto T
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c2
	Fn623(m, l0, b+80)
	a = m.M
	goto b
F:
	bQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if g == bQ {
		goto Y
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto u
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto v
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto w
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if bR == bS {
		J = at
		goto l
	}
	goto d
G:
	Fn189(m, b+128)
	a = m.M
	goto J
Y:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+87)))
	if bU&16 != 0 {
		goto Z
	}
	bV = m.G6
	au = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < au {
		goto aa
	}
	bW = m.G6
	*(*int32)(unsafe.Add(a, uint32(bW))) = au + 1
aa:
	bX = m.G6
	Fn274(m, i, c, bX)
	a = m.M
ab:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto e
Z:
	bY = *(*int32)(unsafe.Add(a, uint32(ah)))
	j = m.Env.PyObject_GetAttr(m, bY, c)
	a = m.M
	if j != 0 {
		goto X
	}
	Fn286(m, b+192)
	a = m.M
	cN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	if cN != 1 {
		goto ac
	}
	cO = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cR
ad:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(i))) = cV
	goto ab
ac:
	Fn189(m, b+160)
	a = m.M
	goto ad
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
U:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b6 != P {
		R = P
		goto ae
	}
	Q = 1
	Fn255(m, d, P, Q, Q, Q)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = b7
ae:
	y = R + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b8 = 10
	*(*uint8)(unsafe.Add(a, uint32(aI+R))) = uint8(b8)
	if O == 0 {
		q = y
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if p == 0 {
		q = y
		goto j
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	S = ca
	aJ = O
	z = y
	aK = aI
af:
	if uint32(p) <= uint32(S-z) {
		aM = S
		T = z
		U = aK
		goto ag
	}
	aL = 1
	Fn255(m, d, z, p, aL, aL)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = cc
	T = cd
	U = cb
ag:
	if p == 0 {
		goto ah
	}
	base.MemoryCopy(m, U+T, b9, p)
ah:
	V = T + p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	aN = aJ + -1
	if aN != 0 {
		S = aM
		aJ = aN
		z = V
		aK = U
		goto af
	}
	q = V
	goto j
}
func Fn979(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b < 0 {
		goto b
	}
	c = 87
c:
	switch c {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	case 10:
		goto n
	case 11:
		goto o
	case 12:
		goto p
	case 13:
		goto q
	case 14:
		goto r
	case 15:
		goto s
	case 16:
		goto t
	case 17:
		goto u
	case 18:
		goto v
	case 19:
		goto w
	case 20:
		goto x
	case 21:
		goto y
	case 22:
		goto z
	case 23:
		goto A
	case 24:
		goto B
	case 25:
		goto C
	case 26:
		goto D
	case 27:
		goto E
	case 28:
		goto F
	case 29:
		goto G
	case 30:
		goto H
	case 31:
		goto I
	case 32:
		goto J
	case 33:
		goto K
	case 34:
		goto L
	case 35:
		goto M
	case 36:
		goto N
	case 37:
		goto O
	case 38:
		goto P
	case 39:
		goto Q
	case 40:
		goto R
	case 41:
		goto S
	case 42:
		goto T
	case 43:
		goto U
	case 44:
		goto V
	case 45:
		goto W
	case 46:
		goto X
	case 47:
		goto Y
	case 48:
		goto Z
	case 49:
		goto aa
	case 50:
		goto ab
	case 51:
		goto ac
	case 52:
		goto ad
	case 53:
		goto ae
	case 54:
		goto af
	case 55:
		goto ag
	case 56:
		goto ah
	case 57:
		goto ai
	case 58:
		goto aj
	case 59:
		goto ak
	case 60:
		goto al
	case 61:
		goto am
	case 62:
		goto an
	case 63:
		goto ao
	case 64:
		goto ap
	case 65:
		goto aq
	case 66:
		goto ar
	case 67:
		goto as
	case 68:
		goto at
	case 69:
		goto au
	case 70:
		goto av
	case 71:
		goto aw
	case 72:
		goto ax
	case 73:
		goto ay
	case 74:
		goto az
	case 75:
		goto aA
	case 76:
		goto aB
	case 77:
		goto aC
	case 78:
		goto aD
	case 79:
		goto aE
	case 80:
		goto aF
	case 81:
		goto aG
	case 82:
		goto aH
	case 83:
		goto aI
	case 84:
		goto aJ
	case 85:
		goto aK
	case 86:
		goto aL
	case 87:
		goto aM
	case 88:
		goto aN
	case 89:
		goto aO
	case 90:
		goto aP
	case 91:
		goto aQ
	case 92:
		goto aR
	case 93:
		goto aS
	case 94:
		goto aT
	case 95:
		goto aU
	case 96:
		goto aV
	case 97:
		goto aW
	case 98:
		goto aX
	case 99:
		goto aY
	case 100:
		goto aZ
	case 101:
		goto a0
	case 102:
		goto a1
	case 103:
		goto a2
	case 104:
		goto a3
	case 105:
		goto a4
	case 106:
		goto a5
	case 107:
		goto a6
	case 108:
		goto a7
	case 109:
		goto a8
	case 110:
		goto a9
	case 111:
		goto ba
	default:
	}
	Fn981(m, l0+4)
	a = m.M
	return
a:
	return
ba:
	Fn981(m, l0+4)
	a = m.M
	goto a
a9:
	Fn981(m, l0+4)
	a = m.M
	return
a8:
	Fn981(m, l0+4)
	a = m.M
	return
a7:
	Fn981(m, l0+16)
	a = m.M
	return
a6:
	Fn981(m, l0+16)
	a = m.M
	return
a5:
	Fn981(m, l0+16)
	a = m.M
	return
a4:
	Fn981(m, l0+4)
	a = m.M
	return
a3:
	Fn981(m, l0+4)
	a = m.M
	return
a2:
	Fn981(m, l0+4)
	a = m.M
	return
a1:
	Fn981(m, l0+16)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aw == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, ax)
	a = m.M
	return
a0:
	Fn981(m, l0+4)
	a = m.M
	return
aZ:
	Fn981(m, l0+16)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if au == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, av)
	a = m.M
	return
aY:
	Fn981(m, l0+4)
	a = m.M
	return
aX:
	Fn981(m, l0+16)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if as < 1 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, at)
	a = m.M
	return
aW:
	Fn981(m, l0+16)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aq == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, ar)
	a = m.M
	return
aV:
	Fn981(m, l0+4)
	a = m.M
	return
aU:
	Fn981(m, l0+4)
	a = m.M
	return
aT:
	Fn981(m, l0+4)
	a = m.M
	return
aS:
	Fn981(m, l0+4)
	a = m.M
	return
aR:
	Fn981(m, l0+4)
	a = m.M
	return
aQ:
	Fn981(m, l0+4)
	a = m.M
	return
aP:
	Fn981(m, l0+4)
	a = m.M
	return
aO:
	Fn981(m, l0+4)
	a = m.M
	return
aN:
	Fn981(m, l0+16)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ao == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, ap)
	a = m.M
	return
aM:
	Fn981(m, l0+36)
	a = m.M
	if b == 0 {
		goto bb
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.Env.Free(m, aj)
	a = m.M
bb:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ak == 0 {
		goto bc
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.Env.Free(m, al)
	a = m.M
bc:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if am == 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.Env.Free(m, an)
	a = m.M
	return
aL:
	Fn981(m, l0+4)
	a = m.M
	return
aK:
	Fn981(m, l0+16)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ah == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, ai)
	a = m.M
	return
aJ:
	Fn981(m, l0+16)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if af == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, ag)
	a = m.M
	return
aI:
	Fn981(m, l0+4)
	a = m.M
	return
aH:
	Fn981(m, l0+16)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ad < 1 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, ae)
	a = m.M
	return
aG:
	Fn981(m, l0+4)
	a = m.M
	return
aF:
	Fn981(m, l0+4)
	a = m.M
	return
aE:
	Fn981(m, l0+4)
	a = m.M
	return
aD:
	Fn981(m, l0+4)
	a = m.M
	return
aC:
	Fn981(m, l0+4)
	a = m.M
	return
aB:
	Fn981(m, l0+4)
	a = m.M
	return
aA:
	Fn981(m, l0+16)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ab < 1 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, ac)
	a = m.M
	return
az:
	Fn981(m, l0+16)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Z == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, aa)
	a = m.M
	return
ay:
	Fn981(m, l0+16)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if X < 1 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, Y)
	a = m.M
	return
ax:
	Fn981(m, l0+4)
	a = m.M
	return
aw:
	Fn981(m, l0+16)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if V < 1 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, W)
	a = m.M
	return
av:
	Fn981(m, l0+4)
	a = m.M
	return
au:
	Fn981(m, l0+4)
	a = m.M
	return
at:
	Fn981(m, l0+4)
	a = m.M
	return
as:
	Fn981(m, l0+4)
	a = m.M
	return
ar:
	Fn981(m, l0+16)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if T < 1 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, U)
	a = m.M
	return
aq:
	Fn981(m, l0+16)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if R < 1 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, S)
	a = m.M
	return
ap:
	Fn981(m, l0+4)
	a = m.M
	return
ao:
	Fn981(m, l0+4)
	a = m.M
	return
an:
	Fn981(m, l0+4)
	a = m.M
	return
am:
	Fn981(m, l0+16)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if P == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, Q)
	a = m.M
	return
al:
	Fn981(m, l0+28)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if K == 0 {
		goto bd
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, L)
	a = m.M
bd:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if N == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.Env.Free(m, O)
	a = m.M
	return
ak:
	Fn981(m, l0+4)
	a = m.M
	Fn983(m, l0+8)
	a = m.M
	return
aj:
	Fn981(m, l0+4)
	a = m.M
	Fn983(m, l0+8)
	a = m.M
	return
ai:
	Fn981(m, l0+28)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if G == 0 {
		goto be
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, H)
	a = m.M
be:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if I == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.Env.Free(m, J)
	a = m.M
	return
ah:
	Fn981(m, l0+4)
	a = m.M
	return
ag:
	Fn981(m, l0+4)
	a = m.M
	return
af:
	Fn981(m, l0+4)
	a = m.M
	return
ae:
	Fn981(m, l0+4)
	a = m.M
	return
ad:
	Fn981(m, l0+4)
	a = m.M
	return
ac:
	Fn981(m, l0+4)
	a = m.M
	return
ab:
	Fn981(m, l0+4)
	a = m.M
	return
aa:
	Fn981(m, l0+4)
	a = m.M
	return
Z:
	Fn981(m, l0+4)
	a = m.M
	return
Y:
	Fn981(m, l0+4)
	a = m.M
	return
X:
	Fn981(m, l0+4)
	a = m.M
	return
W:
	Fn981(m, l0+4)
	a = m.M
	return
V:
	Fn981(m, l0+4)
	a = m.M
	return
U:
	Fn981(m, l0+4)
	a = m.M
	return
T:
	Fn981(m, l0+4)
	a = m.M
	return
S:
	Fn981(m, l0+4)
	a = m.M
	return
R:
	Fn981(m, l0+16)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if E < 1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, F)
	a = m.M
	return
Q:
	Fn981(m, l0+4)
	a = m.M
	return
P:
	Fn981(m, l0+4)
	a = m.M
	return
O:
	Fn981(m, l0+4)
	a = m.M
	return
N:
	Fn981(m, l0+4)
	a = m.M
	return
M:
	Fn981(m, l0+16)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if C == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, D)
	a = m.M
	return
L:
	Fn981(m, l0+4)
	a = m.M
	return
K:
	Fn981(m, l0+16)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if A == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, B)
	a = m.M
	return
J:
	Fn981(m, l0+4)
	a = m.M
	return
I:
	Fn981(m, l0+4)
	a = m.M
	return
H:
	Fn981(m, l0+4)
	a = m.M
	return
G:
	Fn981(m, l0+4)
	a = m.M
	return
F:
	Fn981(m, l0+16)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if y == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, z)
	a = m.M
	return
E:
	Fn981(m, l0+4)
	a = m.M
	return
D:
	Fn981(m, l0+24)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.Env.Free(m, x)
	a = m.M
	return
C:
	Fn981(m, l0+16)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, v)
	a = m.M
	return
B:
	Fn981(m, l0+4)
	a = m.M
	return
A:
	Fn981(m, l0+24)
	a = m.M
	Fn982(m, l0+8)
	a = m.M
	return
z:
	Fn981(m, l0+24)
	a = m.M
	Fn982(m, l0+8)
	a = m.M
	return
y:
	Fn981(m, l0+24)
	a = m.M
	Fn982(m, l0+8)
	a = m.M
	return
x:
	Fn981(m, l0+24)
	a = m.M
	Fn982(m, l0+8)
	a = m.M
	return
w:
	Fn981(m, l0+24)
	a = m.M
	Fn982(m, l0+8)
	a = m.M
	return
v:
	Fn981(m, l0+4)
	a = m.M
	return
u:
	Fn981(m, l0+4)
	a = m.M
	return
t:
	Fn981(m, l0+16)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, t)
	a = m.M
	return
s:
	Fn981(m, l0+16)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, r)
	a = m.M
	return
r:
	Fn981(m, l0+16)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, p)
	a = m.M
	return
q:
	Fn981(m, l0+4)
	a = m.M
	return
p:
	Fn981(m, l0+16)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, n)
	a = m.M
	return
o:
	Fn981(m, l0+16)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, k)
	a = m.M
	return
n:
	Fn981(m, l0+4)
	a = m.M
	return
m:
	Fn981(m, l0+4)
	a = m.M
	return
l:
	Fn981(m, l0+4)
	a = m.M
	return
k:
	Fn981(m, l0+4)
	a = m.M
	return
j:
	Fn981(m, l0+4)
	a = m.M
	return
i:
	Fn981(m, l0+4)
	a = m.M
	return
h:
	Fn981(m, l0+4)
	a = m.M
	return
g:
	Fn981(m, l0+16)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, i)
	a = m.M
	return
f:
	Fn981(m, l0+4)
	a = m.M
	return
e:
	Fn981(m, l0+16)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, g)
	a = m.M
	return
d:
	Fn981(m, l0+16)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, e)
	a = m.M
	return
b:
	c = b ^ -2147483648
	goto c
}
func Fn1002(m *base.Module, l0 int32, l1 int32) {
	e := m.M
	var f, c, d, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, a, b int32
	f = m.G1
	c = 37
	if l1 < 0 {
		d = l1 ^ -2147483648
	} else {
		d = 87
	}
	switch d {
	default:
		a = f + 44578
		b = c
	case 1:
		g = m.G1
		a = g + 44615
		b = 21
	case 2:
		h = m.G1
		a = h + 44636
		b = 47
	case 3:
		i = m.G1
		a = i + 44683
		b = 92
	case 4:
		j = m.G1
		a = j + 44775
		b = 43
	case 5:
		k = m.G1
		a = k + 44818
		b = 51
	case 6:
		l = m.G1
		a = l + 44869
		b = 14
	case 7:
		n = m.G1
		a = n + 44883
		b = 15
	case 8:
		o = m.G1
		a = o + 44898
		b = 18
	case 9:
		p = m.G1
		a = p + 44916
		b = 30
	case 10:
		q = m.G1
		a = q + 44946
		b = 22
	case 11:
		r = m.G1
		a = r + 44968
		b = 35
	case 12:
		s = m.G1
		a = s + 45003
		b = 62
	case 13:
		t = m.G1
		a = t + 45065
		b = 67
	case 14:
		u = m.G1
		a = u + 45132
		b = 59
	case 15:
		v = m.G1
		a = v + 45191
		b = 43
	case 16:
		w = m.G1
		a = w + 45234
		b = 72
	case 17:
		x = m.G1
		a = x + 45306
		b = 83
	case 18:
		y = m.G1
		a = y + 45389
		b = 20
	case 19:
		z = m.G1
		a = z + 45409
		b = 33
	case 20:
		A = m.G1
		a = A + 45442
		b = 45
	case 21:
		B = m.G1
		a = B + 45487
		b = 30
	case 22:
		C = m.G1
		a = C + 45517
		b = 42
	case 23:
		D = m.G1
		a = D + 45559
		b = 43
	case 24:
		E = m.G1
		a = E + 45602
		b = 31
	case 25:
		F = m.G1
		a = F + 45633
		b = 106
	case 26:
		G = m.G1
		a = G + 45739
		b = 105
	case 27:
		H = m.G1
		a = H + 45844
		b = 24
	case 28:
		I = m.G1
		a = I + 45868
		b = 43
	case 29:
		J = m.G1
		a = J + 45911
		b = 30
	case 30:
		K = m.G1
		a = K + 45941
		b = 76
	case 31:
		L = m.G1
		a = L + 46017
		b = 67
	case 32:
		N = m.G1
		a = N + 46084
		b = 66
	case 33:
		O = m.G1
		a = O + 46150
		b = 39
	case 34:
		P = m.G1
		a = P + 46189
		b = 43
	case 35, 61:
		Q = m.G1
		a = Q + 46232
		b = 26
	case 36:
		R = m.G1
		a = R + 46258
		b = 34
	case 37:
		S = m.G1
		a = S + 46292
		b = 34
	case 38:
		T = m.G1
		a = T + 46326
		b = 35
	case 39:
		U = m.G1
		a = U + 46361
		b = 31
	case 40:
		V = m.G1
		a = V + 46392
		b = 47
	case 41:
		W = m.G1
		a = W + 46439
		b = 28
	case 42:
		X = m.G1
		a = X + 46467
		b = 29
	case 43:
		Y = m.G1
		a = Y + 46496
		b = 29
	case 44:
		Z = m.G1
		a = Z + 46525
		b = 27
	case 45:
		aa = m.G1
		a = aa + 46552
		b = 28
	case 46:
		ab = m.G1
		a = ab + 46580
		b = 31
	case 47:
		ac = m.G1
		a = ac + 46611
		b = 58
	case 48:
		ad = m.G1
		a = ad + 46669
		b = 31
	case 49:
		ae = m.G1
		a = ae + 46700
		b = 69
	case 50:
		af = m.G1
		a = af + 46769
		b = 65
	case 51:
		ag = m.G1
		a = ag + 46834
		b = 68
	case 52:
		ah = m.G1
		a = ah + 46902
		b = 30
	case 53:
		ai = m.G1
		a = ai + 46932
		b = 66
	case 54:
		aj = m.G1
		a = aj + 46998
		b = 29
	case 55:
		ak = m.G1
		a = ak + 47027
		b = 60
	case 56:
		al = m.G1
		a = al + 47087
		b = 59
	case 57:
		am = m.G1
		a = am + 47146
		b = 49
	case 58:
		an = m.G1
		a = an + 47195
		b = 20
	case 59:
		ao = m.G1
		a = ao + 47215
		b = 25
	case 60:
		a = 1
		b = 0
	case 62:
		ap = m.G1
		a = ap + 47240
		b = 38
	case 63:
		aq = m.G1
		a = aq + 47278
		b = 38
	case 64:
		ar = m.G1
		a = ar + 47316
		b = 28
	case 65:
		as = m.G1
		a = as + 47344
		b = 62
	case 66:
		at = m.G1
		a = at + 47406
		b = 49
	case 67:
		au = m.G1
		a = au + 47455
		b = 71
	case 68:
		av = m.G1
		a = av + 47526
		b = 26
	case 69:
		aw = m.G1
		a = aw + 47552
		b = 28
	case 70:
		ax = m.G1
		a = ax + 47580
		b = 28
	case 71:
		ay = m.G1
		a = ay + 47608
		b = 47
	case 72:
		az = m.G1
		a = az + 47655
		b = 32
	case 73:
		aA = m.G1
		a = aA + 47687
		b = 41
	case 74:
		aB = m.G1
		a = aB + 47728
		b = 36
	case 75:
		aC = m.G1
		a = aC + 47764
		b = 49
	case 76:
		aD = m.G1
		a = aD + 47813
		b = 27
	case 77:
		aE = m.G1
		a = aE + 47840
		b = 29
	case 78:
		aF = m.G1
		a = aF + 47869
		b = 35
	case 79:
		aG = m.G1
		a = aG + 47904
		b = 31
	case 80:
		aH = m.G1
		a = aH + 47935
		b = 58
	case 81:
		aI = m.G1
		a = aI + 47993
		b = 33
	case 82:
		aJ = m.G1
		a = aJ + 48026
		b = 42
	case 83:
		aK = m.G1
		a = aK + 48068
		b = 33
	case 84:
		aL = m.G1
		a = aL + 48101
		b = 38
	case 85:
		aM = m.G1
		a = aM + 48139
		b = c
	case 86:
		aN = m.G1
		a = aN + 48176
		b = 24
	case 87:
		aO = m.G1
		a = aO + 48200
		b = 102
	case 88:
		aP = m.G1
		a = aP + 48302
		b = 57
	case 89:
		aQ = m.G1
		a = aQ + 48359
		b = 47
	case 90:
		aR = m.G1
		a = aR + 48406
		b = 25
	case 91:
		aS = m.G1
		a = aS + 48431
		b = 27
	case 92:
		aT = m.G1
		a = aT + 48458
		b = 38
	case 93:
		aU = m.G1
		a = aU + 48496
		b = 30
	case 94:
		aV = m.G1
		a = aV + 48526
		b = 41
	case 95:
		aW = m.G1
		a = aW + 48567
		b = 32
	case 96:
		aX = m.G1
		a = aX + 48599
		b = 35
	case 97:
		aY = m.G1
		a = aY + 48634
		b = 36
	case 98:
		aZ = m.G1
		a = aZ + 48670
		b = 47
	case 99:
		a0 = m.G1
		a = a0 + 48717
		b = 63
	case 100:
		a1 = m.G1
		a = a1 + 48780
		b = 39
	case 101:
		a2 = m.G1
		a = a2 + 48819
		b = 51
	case 102:
		a3 = m.G1
		a = a3 + 48870
		b = c
	case 103:
		a4 = m.G1
		a = a4 + 48907
		b = 40
	case 104:
		a5 = m.G1
		a = a5 + 48947
		b = 67
	case 105:
		a6 = m.G1
		a = a6 + 49014
		b = 31
	case 106:
		a7 = m.G1
		a = a7 + 49045
		b = 83
	case 107:
		a8 = m.G1
		a = a8 + 49128
		b = 86
	case 108:
		a9 = m.G1
		a = a9 + 49214
		b = 101
	case 109:
		ba = m.G1
		a = ba + 49315
		b = 69
	case 110:
		bb = m.G1
		a = bb + 49384
		b = 29
	case 111:
		bc = m.G1
		a = bc + 49413
		b = 162
	case 112:
		bd = m.G1
		a = bd + 49575
		b = 118
	}
	*(*int32)(unsafe.Add(e, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(e, uint32(l0))) = a
	return
}
func Fn1220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bl, bm, b, bn, bo, E, s, bp, o, F, ab, ac, bq, ad, ae, G int32
	var H, br, bs, bt, bu, bv, I, bw, bx, by, bz, af, bA, k, t, bB int32
	var i, u, v, J, ag, ah, bC, K, bD, bE, c, ai, f, aj, L, bF int32
	var bG, bH, ak, bI, g, w, bJ, bK, bL, bM, bN, x, al, bO, am, e int32
	var bP, bQ, an, ao, ap, aq, ar, as, bR, at, bS, bT, bU, bV, au, bW int32
	var bX, bY, j, av, aw, ax, ay, az, aA, bZ, b0, b1, aB, aC, aD, aE int32
	var b2, N, aF, aG, aH, d, r, b3, O, b4, b5, b6, P, Q, b7, R int32
	var y, aI, b8, p, b9, ca, S, aJ, z, aK, aL, cb, cc, cd, aM, T int32
	var U, V, aN, q, ce, W, cf, X, cg, ch, ci, cj, ck, cl, aO, aP int32
	var cm, cn, co, aQ, cp, aR, cq, cr, aS, cs, ct, A, B, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, C, D, a1, a2, a3, a4, a5, a6, a7, a8, cu int32
	var cv, cw, a9, cx, ba, cy, l, cz, bb, Y, cA, h, bc, bd, cB, Z int32
	var be, bf, bg, cC, n, cD int32
	var bh, bi, bj, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int64
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, aa int64
	var c6, c7, bk int64
	bl = 0
	bm = m.G0
	b = bm - 240
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(bl)
	bn = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = bn + 1
	bo = *(*int32)(unsafe.Add(a, uint32(l3)))
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bo != E {
		I = E
		goto k
	}
	s = 1
	bp = m.G0
	o = bp - 16
	m.G0 = o
	F = s + E
	if uint32(s) <= uint32(F) {
		goto x
	}
	ab = 0
	Fn257(m, ab, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bw = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bx = 123
	*(*uint8)(unsafe.Add(a, uint32(bw+I))) = uint8(bx)
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = I + 1
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(l3)<<32 | 256
	by = m.G1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[14]))))
	if bz == 3 {
		goto y
	}
	Fn402(m)
	a = m.M
y:
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	af = base.I32_wrap_i64(bj)
	bA = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if base.I32_wrap_i64(bi) != bA {
		goto d
	}
	k = b + 52
	t = b + 128
	bB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = b + 88
	u = b + 200
	v = b + 92
	J = af
	ag = base.I32_wrap_i64(bh)
	ah = bB
l:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bC == -1 {
		goto z
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = K
	bD = m.Env.PyDict_Next(m, J, b+8|4, b+80, b+192)
	a = m.M
	if bD == K {
		goto A
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bE + -1
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
B:
	f = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aj + 1
C:
	L = m.G1
	cE = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = cE
	bF = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b + 239
	if bF != 2 {
		goto D
	}
	ak = L + 499144
E:
	bI = *(*int32)(unsafe.Add(a, uint32(ak)))
	g = m.Env.PyObject_GetAttr(m, f, bI)
	a = m.M
	if g != 0 {
		goto F
	}
	w = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if w == 0 {
		goto G
	}
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[0])))
	if bL == 2 {
		goto H
	}
	Fn187(m, b+239)
	a = m.M
H:
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[1])))
	if bK == bN {
		goto I
	}
	x = b + 128
	al = 0
	bO = m.G0
	am = 48
	e = bO - am
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(al)
	bP = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bP)
	Fn3039(m, e+36, e+47)
	a = m.M
	cF = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(x))) = cI
	m.G0 = e + am
J:
	cJ = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(i))) = cM
e:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto m
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto n
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	cW = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(k))) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = cY
	bZ = *(*int32)(unsafe.Add(a, uint32(v)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b1
	cZ = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = c1
	Fn623(m, l0, b+192)
	a = m.M
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	be = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < be {
		goto c
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bf
	if bf != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
c:
	m.G0 = b + 240
	return
K:
	bv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	I = bv
	goto k
x:
	ac = *(*int32)(unsafe.Add(a, uint32(l3)))
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ad = 8
	ae = ac << 1
	if uint32(F) < uint32(ae) {
		goto L
	}
	G = F
M:
	if uint32(G) < uint32(ad) {
		goto N
	}
	H = G
O:
	Fn259(m, o+4, ac, bq, H, s, s)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if br != 1 {
		goto P
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn257(m, bs, bt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	G = ae
	goto M
N:
	H = ad
	goto O
P:
	bu = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = H
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = bu
	m.G0 = o + 16
	goto K
d:
	bg = m.G1
	cC = m.G0
	n = cC - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bg + 50068
	cD = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(cD)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = bg + 495428
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn2771(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Y = m.G1
	cA = m.G0
	h = cA - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(h))) = Y + 461777
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Y + 495332
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 239
	bc = m.G2
	bk = 32
	bd = 8
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(bc+28)<<(uint(bk)%64) | base.I64_extend_i32_u(h+bd)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(bc+bd)<<(uint(bk)%64) | base.I64_extend_i32_u(h)
	cB = m.G1
	Fn217(m, cB+3518, h+16, Y+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bb = m.G1
	Fn217(m, bb+211140, 81, bb+517260)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn193(m, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ba = m.G1
	cy = m.G0
	l = cy - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ba + 50028
	cz = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(cz)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = ba + 495412
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn2771(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a5 {
		goto o
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	if a6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto p
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if cw == cx {
		J = a9
		ag = cv
		ah = cu
		goto l
	}
	goto d
S:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = aQ
	D = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = aR
	if D == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	if C == 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a3 {
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a4
	if a4 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto a
b:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
T:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cn != 1 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+200))
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = cp
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = co
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[17])))
	aS = cr + 8
	Fn1225(m, b+192, b, b+36, aS, b+160, aS, l2)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cs == -1 {
		goto S
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ct
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c7
	A = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = aQ
	B = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = aR
	if B == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	if A == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Fn452(m, b+40)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aF {
		goto r
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aG
	if aG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
r:
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if aH&1 != 0 {
		goto R
	}
	if aH&65280 == 0 {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = d + 12
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	O = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = O
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+12)))
	if b4 != 0 {
		goto U
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = b5
j:
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	if ce != q {
		X = q
		goto V
	}
	W = 1
	Fn255(m, d, q, W, W, W)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = cf
V:
	cg = 255
	*(*uint8)(unsafe.Add(a, uint32(b+8))) = uint8(cg)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = X + 1
	ch = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ci = 125
	*(*uint8)(unsafe.Add(a, uint32(ch+X))) = uint8(ci)
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if cj == 255 {
		goto i
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4294967296
	ck = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ck + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b + 80
	cl = Fn753(m, b+160, b+192)
	a = m.M
	if cl != 0 {
		goto Q
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+84))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aa&255 != 3 {
		goto W
	}
	aP = base.I32_wrap_i64(int64(uint64(aa) >> 32))
	cm = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	m.T0[cm].(func(*base.Module, int32))(m, aP)
	a = m.M
W:
	if aO == -1 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c6
	*(*int32)(unsafe.Add(a, uint32(l0))) = aO
	goto c
D:
	bG = m.G1
	bH = Fn272(m, bG+499140, b+192)
	a = m.M
	ak = bH
	goto E
X:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = j
	Fn451(m, b+192, b+36, l2)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if b2 != 1 {
		goto T
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c2
	Fn623(m, l0, b+80)
	a = m.M
	goto b
F:
	bQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if g == bQ {
		goto Y
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto u
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto v
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto w
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if bR == bS {
		J = at
		goto l
	}
	goto d
G:
	Fn189(m, b+128)
	a = m.M
	goto J
Y:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+87)))
	if bU&16 != 0 {
		goto Z
	}
	bV = m.G6
	au = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < au {
		goto aa
	}
	bW = m.G6
	*(*int32)(unsafe.Add(a, uint32(bW))) = au + 1
aa:
	bX = m.G6
	Fn274(m, i, c, bX)
	a = m.M
ab:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto e
Z:
	bY = *(*int32)(unsafe.Add(a, uint32(ah)))
	j = m.Env.PyObject_GetAttr(m, bY, c)
	a = m.M
	if j != 0 {
		goto X
	}
	Fn286(m, b+192)
	a = m.M
	cN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	if cN != 1 {
		goto ac
	}
	cO = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cR
ad:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(i))) = cV
	goto ab
ac:
	Fn189(m, b+160)
	a = m.M
	goto ad
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
U:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b6 != P {
		R = P
		goto ae
	}
	Q = 1
	Fn255(m, d, P, Q, Q, Q)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = b7
ae:
	y = R + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b8 = 10
	*(*uint8)(unsafe.Add(a, uint32(aI+R))) = uint8(b8)
	if O == 0 {
		q = y
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if p == 0 {
		q = y
		goto j
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	S = ca
	aJ = O
	z = y
	aK = aI
af:
	if uint32(p) <= uint32(S-z) {
		aM = S
		T = z
		U = aK
		goto ag
	}
	aL = 1
	Fn255(m, d, z, p, aL, aL)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = cc
	T = cd
	U = cb
ag:
	if p == 0 {
		goto ah
	}
	base.MemoryCopy(m, U+T, b9, p)
ah:
	V = T + p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	aN = aJ + -1
	if aN != 0 {
		S = aM
		aJ = aN
		z = V
		aK = U
		goto af
	}
	q = V
	goto j
}
func Fn1247(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bD, I, K, U, c, H, ar, as, X, at, au, J, u, bE, L, av int32
	var Y, Z, aw, ax, ay, az, aa, ab, aA, aB, aC, aD, aE, ac, aF, ad int32
	var ae, aG, aH, bF, V, aI, af, aJ, aK, ag, aL, b, aM, ah, ai, aN int32
	var aj, aO, aP, aQ, aR, aS, v, ak, bG, aT, aU, al, am, N, aV, an int32
	var ao, aW, aX, bH, O, aY, bI, aZ, ap, a0, a1, a2, a3, P, a4, bJ int32
	var A, bK int32
	var w, a5, a6, a7, a8, a9, ba, bb, bc, bL, Q, aq, bM, bd, be, W int64
	var bN, R, bf, bO, d, e, f, g, h, i, j, bg, B, x, C, s int64
	var D, bP, bh, bQ, bi, bj, bR, bS, bk, bl, bm, bn, bo, bp, bq, bT int64
	var y, br, bs, bt, bu, bv, bw, bx, S, bU, T, by, bV, k, l, n int64
	var o, p, q, r, bz, E, z, F, t, G, bW, bA, bX, bB, bC, bY int64
	var bZ, b0, b1 int64
	bD = m.G0
	I = bD - 16
	m.G0 = I
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = K + 1
	if U == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = c + 1
	ar = int32(uint32(H) >> 3)
	as = ar * 7
	if uint32(c) < 8 {
		goto e
	}
	X = as
f:
	if uint32(U) <= uint32(int32(uint32(X)>>1)) {
		goto g
	}
	at = X + 1
	if uint32(at) < uint32(U) {
		goto h
	}
	au = at
i:
	Fn293(m, I, 8, au)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	u = *(*int32)(unsafe.Add(a, uint32(I)))
	if u == 0 {
		P = J
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(I)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if K == 0 {
		goto j
	}
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	a5 = 56
	a6 = 65280
	a7 = 40
	a8 = 16711680
	a9 = 24
	ba = 4278190080
	bb = 8
	bc = -1
	bL = *(*int64)(unsafe.Add(a, uint32(L)))
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	av = K
	Y = 0
	Z = L
	aq = (bL ^ bc) & -9187201950435737472
k:
	if aq != 0 {
		ab = Y
		aA = Z
		W = aq
		goto l
	}
	aw = Y
	ax = Z
m:
	ay = 8
	az = aw + ay
	aa = ax + ay
	bM = *(*int64)(unsafe.Add(a, uint32(aa)))
	bd = -9187201950435737472
	be = bM & bd
	if be == bd {
		aw = az
		ax = aa
		goto m
	}
	ab = az
	aA = aa
	W = be ^ -9187201950435737472
l:
	aB = 3
	aC = int32(uint32(base.I32_wrap_i64(base.I64_ctz(W)))>>(uint(aB)%32)) + ab
	aD = L - aC<<(uint(aB)%32)
	bN = int64(*(*uint32)(unsafe.Add(a, uint32(aD+-8))))
	R = Q ^ bN
	bf = 3278503208170049880
	bO = int64(*(*uint32)(unsafe.Add(a, uint32(aD+-4))))
	d = 56
	e = 65280
	f = 40
	g = 16711680
	h = 24
	i = 4278190080
	j = 8
	bg = -6364136223846793006
	B = (R<<(uint(d)%64) | R&e<<(uint(f)%64) | (R&g<<(uint(h)%64) | R&i<<(uint(j)%64)) | (int64(uint64(Q)>>(uint(j)%64))&i | int64(uint64(Q)>>(uint(h)%64))&g | (int64(uint64(Q)>>(uint(f)%64))&e | int64(uint64(Q)>>(uint(d)%64))))) * bg
	x = R*bf ^ bO ^ (B<<(uint(d)%64) | B&e<<(uint(f)%64) | (B&g<<(uint(h)%64) | B&i<<(uint(j)%64)) | (int64(uint64(B)>>(uint(j)%64))&i | int64(uint64(B)>>(uint(h)%64))&g | (int64(uint64(B)>>(uint(f)%64))&e | int64(uint64(B)>>(uint(d)%64)))))
	C = (x<<(uint(d)%64) | x&e<<(uint(f)%64) | (x&g<<(uint(h)%64) | x&i<<(uint(j)%64)) | (int64(uint64(x)>>(uint(j)%64))&i | int64(uint64(x)>>(uint(h)%64))&g | (int64(uint64(x)>>(uint(f)%64))&e | int64(uint64(x)>>(uint(d)%64))))) * bg
	s = C<<(uint(d)%64) | C&e<<(uint(f)%64) | (C&g<<(uint(h)%64) | C&i<<(uint(j)%64)) | (int64(uint64(C)>>(uint(j)%64))&i | int64(uint64(C)>>(uint(h)%64))&g | (int64(uint64(C)>>(uint(f)%64))&e | int64(uint64(C)>>(uint(d)%64)))) ^ x*bf
	D = (s<<(uint(d)%64) | s&e<<(uint(f)%64) | (s&g<<(uint(h)%64) | s&i<<(uint(j)%64)) | (int64(uint64(s)>>(uint(j)%64))&i | int64(uint64(s)>>(uint(h)%64))&g | (int64(uint64(s)>>(uint(f)%64))&e | int64(uint64(s)>>(uint(d)%64))))) * (w ^ bc)
	aE = base.I32_wrap_i64(base.I64_rotl(D<<(uint(d)%64)|D&e<<(uint(f)%64)|(D&g<<(uint(h)%64)|D&i<<(uint(j)%64))|(int64(uint64(D)>>(uint(j)%64))&i|int64(uint64(D)>>(uint(h)%64))&g|(int64(uint64(D)>>(uint(f)%64))&e|int64(uint64(D)>>(uint(d)%64))))^s*(w<<(uint(a5)%64)|w&a6<<(uint(a7)%64)|(w&a8<<(uint(a9)%64)|w&ba<<(uint(bb)%64))|(int64(uint64(w)>>(uint(bb)%64))&ba|int64(uint64(w)>>(uint(a9)%64))&a8|(int64(uint64(w)>>(uint(a7)%64))&a6|int64(uint64(w)>>(uint(a5)%64))))), s))
	ac = J & aE
	bP = *(*int64)(unsafe.Add(a, uint32(u+ac)))
	bh = bP & -9187201950435737472
	if bh != 0 {
		bj = bh
		aG = ac
		goto n
	}
	aF = ac
	ad = 8
o:
	ae = (aF + ad) & J
	bQ = *(*int64)(unsafe.Add(a, uint32(u+ae)))
	bi = bQ & -9187201950435737472
	if bi == 0 {
		aF = ae
		ad = ad + 8
		goto o
	}
	bj = bi
	aG = ae
n:
	aH = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bj)))>>3) + aG) & J
	bF = int32(*(*int8)(unsafe.Add(a, uint32(u+aH))))
	if bF < 0 {
		V = aH
		goto p
	}
	bR = *(*int64)(unsafe.Add(a, uint32(u)))
	V = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bR&-9187201950435737472))) >> 3)
p:
	aI = int32(uint32(aE) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(u+V))) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(u+(V+-8)&J+8))) = uint8(aI)
	af = -1
	aJ = 3
	bS = *(*int64)(unsafe.Add(a, uint32(L+(aC^af)<<(uint(aJ)%32))))
	*(*int64)(unsafe.Add(a, uint32(u+(V^af)<<(uint(aJ)%32)))) = bS
	aK = av + af
	if aK != 0 {
		av = aK
		Y = ab
		Z = aA
		aq = (W + -1) & W
		goto k
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bE - K
	ag = -1
	if c == 0 {
		P = ag
		goto a
	}
	aL = (c<<3 + 15) & -8
	if c+aL == -9 {
		P = ag
		goto a
	}
	m.Env.Free(m, L-aL)
	a = m.M
	P = ag
a:
	m.G0 = I + 16
	return P
d:
	a4 = m.G1
	bJ = m.G0
	A = bJ - 32
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = a4 + 86659
	bK = 1
	*(*uint16)(unsafe.Add(a, uint32(A)+28)) = uint16(bK)
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = a4 + 522824
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = A + 12
	Fn2771(m, A+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if H != 0 {
		goto q
	}
	a3 = 0
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a3 - K
	P = -1
	goto a
e:
	X = c
	goto f
h:
	au = U
	goto i
q:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = 0
	ah = ar + base.B2i32(H&7 != aM)
	if ah == 1 {
		aR = aM
		goto s
	}
	ai = 0
	aN = ah & 1073741822
t:
	aj = b + ai
	bk = *(*int64)(unsafe.Add(a, uint32(aj)))
	bl = -1
	bm = 7
	bn = 72340172838076673
	bo = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(aj))) = int64(uint64(bk^bl)>>(uint(bm)%64))&bn + (bk | bo)
	aO = aj + 8
	bp = *(*int64)(unsafe.Add(a, uint32(aO)))
	*(*int64)(unsafe.Add(a, uint32(aO))) = int64(uint64(bp^bl)>>(uint(bm)%64))&bn + (bp | bo)
	aP = ai + 16
	aQ = aN + -2
	if aQ != 0 {
		ai = aP
		aN = aQ
		goto t
	}
	if ah&1 == 0 {
		goto u
	}
	aR = aP
s:
	aS = b + aR
	bq = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(aS))) = int64(uint64(bq^-1)>>7)&72340172838076673 + (bq | 9187201950435737471)
u:
	if uint32(H) < 8 {
		goto v
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b+H))) = bT
b:
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	br = 56
	bs = 65280
	bt = 40
	bu = 16711680
	bv = 24
	bw = 4278190080
	bx = 8
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	v = 0
w:
	ak = b + v
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bG != 128 {
		goto c
	}
	aT = 3
	aU = b - v<<(uint(aT)%32)
	al = b + (v^-1)<<(uint(aT)%32)
x:
	bU = int64(*(*uint32)(unsafe.Add(a, uint32(aU+-8))))
	T = S ^ bU
	by = 3278503208170049880
	bV = int64(*(*uint32)(unsafe.Add(a, uint32(aU+-4))))
	k = 56
	l = 65280
	n = 40
	o = 16711680
	p = 24
	q = 4278190080
	r = 8
	bz = -6364136223846793006
	E = (T<<(uint(k)%64) | T&l<<(uint(n)%64) | (T&o<<(uint(p)%64) | T&q<<(uint(r)%64)) | (int64(uint64(S)>>(uint(r)%64))&q | int64(uint64(S)>>(uint(p)%64))&o | (int64(uint64(S)>>(uint(n)%64))&l | int64(uint64(S)>>(uint(k)%64))))) * bz
	z = T*by ^ bV ^ (E<<(uint(k)%64) | E&l<<(uint(n)%64) | (E&o<<(uint(p)%64) | E&q<<(uint(r)%64)) | (int64(uint64(E)>>(uint(r)%64))&q | int64(uint64(E)>>(uint(p)%64))&o | (int64(uint64(E)>>(uint(n)%64))&l | int64(uint64(E)>>(uint(k)%64)))))
	F = (z<<(uint(k)%64) | z&l<<(uint(n)%64) | (z&o<<(uint(p)%64) | z&q<<(uint(r)%64)) | (int64(uint64(z)>>(uint(r)%64))&q | int64(uint64(z)>>(uint(p)%64))&o | (int64(uint64(z)>>(uint(n)%64))&l | int64(uint64(z)>>(uint(k)%64))))) * bz
	t = F<<(uint(k)%64) | F&l<<(uint(n)%64) | (F&o<<(uint(p)%64) | F&q<<(uint(r)%64)) | (int64(uint64(F)>>(uint(r)%64))&q | int64(uint64(F)>>(uint(p)%64))&o | (int64(uint64(F)>>(uint(n)%64))&l | int64(uint64(F)>>(uint(k)%64)))) ^ z*by
	G = (t<<(uint(k)%64) | t&l<<(uint(n)%64) | (t&o<<(uint(p)%64) | t&q<<(uint(r)%64)) | (int64(uint64(t)>>(uint(r)%64))&q | int64(uint64(t)>>(uint(p)%64))&o | (int64(uint64(t)>>(uint(n)%64))&l | int64(uint64(t)>>(uint(k)%64))))) * (y ^ -1)
	am = base.I32_wrap_i64(base.I64_rotl(G<<(uint(k)%64)|G&l<<(uint(n)%64)|(G&o<<(uint(p)%64)|G&q<<(uint(r)%64))|(int64(uint64(G)>>(uint(r)%64))&q|int64(uint64(G)>>(uint(p)%64))&o|(int64(uint64(G)>>(uint(n)%64))&l|int64(uint64(G)>>(uint(k)%64))))^t*(y<<(uint(br)%64)|y&bs<<(uint(bt)%64)|(y&bu<<(uint(bv)%64)|y&bw<<(uint(bx)%64))|(int64(uint64(y)>>(uint(bx)%64))&bw|int64(uint64(y)>>(uint(bv)%64))&bu|(int64(uint64(y)>>(uint(bt)%64))&bs|int64(uint64(y)>>(uint(br)%64))))), t))
	N = c & am
	bW = *(*int64)(unsafe.Add(a, uint32(b+N)))
	bA = bW & -9187201950435737472
	if bA != 0 {
		aW = N
		bC = bA
		goto y
	}
	aV = N
	an = 8
z:
	ao = (aV + an) & c
	bX = *(*int64)(unsafe.Add(a, uint32(b+ao)))
	bB = bX & -9187201950435737472
	if bB == 0 {
		aV = ao
		an = an + 8
		goto z
	}
	aW = ao
	bC = bB
y:
	aX = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bC)))>>3) + aW) & c
	bH = int32(*(*int8)(unsafe.Add(a, uint32(b+aX))))
	if bH < 0 {
		O = aX
		goto A
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)))
	O = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bY&-9187201950435737472))) >> 3)
A:
	if uint32((O-N^(v-N))&c) < 8 {
		goto B
	}
	aY = b + O
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	aZ = int32(uint32(am) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(aZ)
	*(*uint8)(unsafe.Add(a, uint32(b+(O+-8)&c+8))) = uint8(aZ)
	ap = b + (O^-1)<<3
	if bI != 255 {
		goto C
	}
	a0 = 255
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(a0)
	*(*uint8)(unsafe.Add(a, uint32(b+c&(v+-8)+8))) = uint8(a0)
	bZ = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = bZ
c:
	if v != c {
		v = v + 1
		goto w
	}
	if uint32(c) < 8 {
		goto D
	}
	a2 = as
E:
	a3 = a2
	goto r
v:
	if H == 0 {
		goto b
	}
	base.MemoryCopy(m, b+8, b, H)
	goto b
B:
	a1 = int32(uint32(am) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(a1)
	*(*uint8)(unsafe.Add(a, uint32(b+c&(v+-8)+8))) = uint8(a1)
	goto c
C:
	b0 = *(*int64)(unsafe.Add(a, uint32(al)))
	b1 = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(al))) = b1
	*(*int64)(unsafe.Add(a, uint32(ap))) = b0
	goto x
D:
	a2 = c
	goto E
}
func Fn1593(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, b, t, ad, ae, u, af, ag, ah, v, w, x, p, f, q, k int32
	var l, ai, y, aj, ak, al, am, an, z, A, B, C, D, ao, ap, aq int32
	var r, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, n, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, E, a1, a2, a3, a4, g, a5, a6, a7, a8 int32
	var a9, F, G, d, ba, H, bb, I, J, K, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, L, N int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, O, P, bV, bW, bX, i, bY int32
	var bZ, s, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, o, ck, cl, cm, cn, co, cp, cq, cr, cs int32
	var ct, cu, Q, cv, cw, cx, cy, h, cz, cA, cB, cC, cD, R, S, e int32
	var cE, j, T, cF, U, V, W, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, X, Y, c0, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, c, Z, aa, dk, dl, dm, dn, do, ab int32
	var dp, dq, dr, ds, dt, du, dv int64
	ac = m.G0
	b = ac - 80
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = 1
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	v = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, af, ad+476292, u)
	a = m.M
	if t == 0 {
		aa = v
		goto h
	}
	w = v
	x = t * 72
	p = 0
	f = ae
i:
	q = 1
	if w&q != 0 {
		c = q
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if ai&128 != 0 {
		goto j
	}
	if p&1 != 0 {
		goto k
	}
	O = k
	P = l
l:
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(O)+12))
	bX = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, P, bV+64096, 15)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	i = 1
	if bX != 0 {
		h = i
		goto d
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bY&128 != 0 {
		goto m
	}
	bZ = m.G1
	s = 1
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	b3 = m.T0[b2].(func(*base.Module, int32, int32, int32) int32)(m, b0, bZ+75093, 3)
	a = m.M
	if b3 != 0 {
		h = s
		goto d
	}
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	b8 = m.T0[b7].(func(*base.Module, int32, int32, int32) int32)(m, b5, b4+479830, 4)
	a = m.M
	if b8 != 0 {
		h = s
		goto d
	}
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(l1)))
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	cd = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, ca, b9+209296, 2)
	a = m.M
	if cd != 0 {
		h = s
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f+60)))
	cf = *(*int32)(unsafe.Add(a, uint32(f+64)))
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ci = Fn783(m, ce, cf, cg, ch)
	a = m.M
	h = ci
d:
	cz = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+53)) = uint8(cz)
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(h)
	cA = m.G2
	cB = m.G1
	cC = Fn302(m, b+48, cB+62087, 22, f, cA+260)
	a = m.M
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	if cD != 0 {
		c = i
		goto a
	}
	R = f + 68
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+53)))
	e = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if cE&128 != 0 {
		goto n
	}
	j = 1
	T = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	U = S & j
	if U != 0 {
		goto o
	}
	V = T + 75093
p:
	if U != 0 {
		goto q
	}
	W = 3
r:
	cG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	cI = m.T0[cH].(func(*base.Module, int32, int32, int32) int32)(m, cF, V, W)
	a = m.M
	if cI != 0 {
		c = j
		goto a
	}
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	cL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	cN = m.T0[cM].(func(*base.Module, int32, int32, int32) int32)(m, cK, cJ+62109, 9)
	a = m.M
	if cN != 0 {
		c = j
		goto a
	}
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(e)))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	cS = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, cP, cO+209296, 2)
	a = m.M
	if cS != 0 {
		c = j
		goto a
	}
	cT = Fn1430(m, R, e)
	a = m.M
	if cT == 0 {
		goto e
	}
	c = j
a:
	Z = x + -72
	if Z != 0 {
		w = c
		x = Z
		p = q
		f = f + 72
		goto i
	}
	aa = c
h:
	if aa != 0 {
		ab = u
		goto s
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(l1)))
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	do = m.T0[dn].(func(*base.Module, int32, int32, int32) int32)(m, dl, dk+476293, 1)
	a = m.M
	ab = do
s:
	m.G0 = b + 80
	return ab
c:
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(g)
	a6 = m.G2
	a7 = m.G1
	a8 = Fn302(m, b+40, a7+62087, 22, f, a6+260)
	a = m.M
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if a9 != 0 {
		goto b
	}
	F = f + 68
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	d = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if ba&128 != 0 {
		goto t
	}
	H = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	I = G & 1
	if I != 0 {
		goto u
	}
	J = H + 75093
v:
	if I != 0 {
		goto w
	}
	K = 3
x:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	be = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, bb, J, K)
	a = m.M
	if be != 0 {
		goto b
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	bj = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, bg, bf+62109, 9)
	a = m.M
	if bj != 0 {
		goto b
	}
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	bo = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, bl, bk+209296, 2)
	a = m.M
	if bo != 0 {
		goto b
	}
	bp = Fn1430(m, F, d)
	a = m.M
	if bp == 0 {
		goto f
	}
b:
	c = 1
	goto a
y:
	aP = m.G1
	n = 1
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aT = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, aQ, aP+75096, 3)
	a = m.M
	if aT != 0 {
		g = n
		goto c
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dq
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(aU)
	aV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 48
	aW = Fn838(m, b+64, aV+479830, 4)
	a = m.M
	if aW != 0 {
		g = n
		goto c
	}
	aX = m.G1
	aY = Fn838(m, b+64, aX+209296, 2)
	a = m.M
	if aY != 0 {
		g = n
		goto c
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(f+60)))
	E = 64
	a1 = *(*int32)(unsafe.Add(a, uint32(f+E)))
	a2 = Fn783(m, a0, a1, b+E, aZ+521756)
	a = m.M
	if a2 != 0 {
		g = n
		goto c
	}
	a3 = m.G1
	a4 = Fn838(m, b+64, a3+75099, 2)
	a = m.M
	g = a4
	goto c
k:
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aM = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, l, aK+208540, 2)
	a = m.M
	if aM != 0 {
		c = 1
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = aN
	P = aO
	goto l
j:
	if p&1 != 0 {
		z = k
		A = l
		goto z
	}
	y = 1
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(k)+12))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, l, aj+208868, y)
	a = m.M
	if al != 0 {
		c = y
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = am
	A = an
z:
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C + 521756
	dp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 23
	D = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	ao = Fn838(m, D, C+64096, 15)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 24
	if ao != 0 {
		g = B
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+34)))
	if ap&128 != 0 {
		goto y
	}
	aq = m.G1
	r = 1
	ar = *(*int32)(unsafe.Add(a, uint32(b)+24))
	as = *(*int32)(unsafe.Add(a, uint32(b)+28))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	au = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, ar, aq+75093, 3)
	a = m.M
	if au != 0 {
		g = r
		goto c
	}
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	az = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, aw, av+479830, 4)
	a = m.M
	if az != 0 {
		g = r
		goto c
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, aB, aA+209296, 2)
	a = m.M
	if aE != 0 {
		g = r
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+60)))
	aG = *(*int32)(unsafe.Add(a, uint32(f+64)))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aJ = Fn783(m, aF, aG, aH, aI)
	a = m.M
	g = aJ
	goto c
g:
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	bU = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, bR, bQ+75099, 2)
	a = m.M
	c = bU
	goto a
f:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if bF&128 == 0 {
		goto A
	}
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	bK = m.T0[bJ].(func(*base.Module, int32, int32, int32) int32)(m, bH, bG+208578, 1)
	a = m.M
	if bK != 0 {
		goto b
	}
	goto g
t:
	if G&1 != 0 {
		goto B
	}
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	bu = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, br, bq+75096, 3)
	a = m.M
	if bu != 0 {
		goto b
	}
B:
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(bv)
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L + 521756
	dr = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 63
	N = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	bw = Fn838(m, N, L+62109, 9)
	a = m.M
	if bw != 0 {
		goto b
	}
	bx = m.G1
	by = Fn838(m, b+48, bx+209296, 2)
	a = m.M
	if by != 0 {
		goto b
	}
	bz = Fn1430(m, F, b+64)
	a = m.M
	if bz != 0 {
		goto b
	}
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	bE = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, bB, bA+75099, 2)
	a = m.M
	if bE != 0 {
		goto b
	}
	goto f
u:
	J = H + 208540
	goto v
w:
	K = 2
	goto x
A:
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	bP = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, bM, bL+75274, 2)
	a = m.M
	if bP == 0 {
		goto g
	}
	goto b
m:
	cj = m.G1
	o = 1
	ck = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	cn = m.T0[cm].(func(*base.Module, int32, int32, int32) int32)(m, ck, cj+75096, 3)
	a = m.M
	if cn != 0 {
		h = o
		goto d
	}
	co = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(co)
	dt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dt
	cp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 24
	cq = Fn838(m, b+64, cp+479830, 4)
	a = m.M
	if cq != 0 {
		h = o
		goto d
	}
	cr = m.G1
	cs = Fn838(m, b+64, cr+209296, 2)
	a = m.M
	if cs != 0 {
		h = o
		goto d
	}
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(f+60)))
	Q = 64
	cv = *(*int32)(unsafe.Add(a, uint32(f+Q)))
	cw = Fn783(m, cu, cv, b+Q, ct+521756)
	a = m.M
	if cw != 0 {
		h = o
		goto d
	}
	cx = m.G1
	cy = Fn838(m, b+64, cx+75099, 2)
	a = m.M
	h = cy
	goto d
e:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if c9&128 != 0 {
		goto C
	}
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(e)))
	dc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	de = m.T0[dd].(func(*base.Module, int32, int32, int32) int32)(m, db, da+75274, 2)
	a = m.M
	c = de
	goto a
n:
	if S&1 != 0 {
		goto D
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(e)))
	cW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	cY = m.T0[cX].(func(*base.Module, int32, int32, int32) int32)(m, cV, cU+75096, 3)
	a = m.M
	if cY != 0 {
		c = i
		goto a
	}
D:
	cZ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(cZ)
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X + 521756
	du = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 8
	Y = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	c0 = Fn838(m, Y, X+62109, 9)
	a = m.M
	if c0 != 0 {
		c = i
		goto a
	}
	c1 = m.G1
	c2 = Fn838(m, b+24, c1+209296, 2)
	a = m.M
	if c2 != 0 {
		c = i
		goto a
	}
	c3 = Fn1430(m, R, b+64)
	a = m.M
	if c3 != 0 {
		c = i
		goto a
	}
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	c8 = m.T0[c7].(func(*base.Module, int32, int32, int32) int32)(m, c5, c4+75099, 2)
	a = m.M
	if c8 != 0 {
		c = i
		goto a
	}
	goto e
o:
	V = T + 208540
	goto p
q:
	W = 2
	goto r
C:
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(e)))
	dh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	dj = m.T0[di].(func(*base.Module, int32, int32, int32) int32)(m, dg, df+208578, 1)
	a = m.M
	c = dj
	goto a
}
func Fn1639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aD, b, x, aE, aF, aG, F, aH, i, G, H, g, aI, I, J, l int32
	var aJ, aK, aL, aM, aN, n, K, aO, L, c, aP, o, aQ, aR, N, aS int32
	var O, P, aT, Q, p, R, S, d, y, aU, aV, aW, T, aX, U, V int32
	var h, aY, W, X, q, aZ, a0, a1, a2, a3, r, Y, a4, Z, e, a5 int32
	var s, a6, a7, aa, a8, ab, ac, a9, ad, t, ae, af, f, u, ba, k int32
	var z, A, bb, bc, bd, be, ag, ah, bf, B, bg, bh, bi, v, C, bj int32
	var bk, bl, ai, bm, bn, bo, bp, aj, ak, al, D, bq, br, bs, bt, bu int32
	var am, bv, bw, bx, by, an, ao, ap, w, bz, bA, bB, j, bC, bD, aq int32
	var bE, bF, ar, as, at, au, av, aw, bG, ax, ay int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, E, b9, ca, cb int64
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, az int64
	var aA, aB, aC int64
	aD = m.G0
	b = aD - 432
	m.G0 = b
	x = m.G1
	bH = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bH
	aE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 431
	if aE != 2 {
		goto i
	}
	F = x + 505532
j:
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	H = m.Env.PyDict_GetItemRef(m, i, aH, b+32)
	a = m.M
	if H < G {
		goto k
	}
	if H == 0 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = g
	Fn1426(m, b+32, b+384, l2, l3)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aI == 0 {
		goto m
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a:
	m.G0 = b + 432
	return
i:
	aF = m.G1
	aG = Fn272(m, aF+505528, b+32)
	a = m.M
	F = aG
	goto j
b:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + -1
	if ay != 1 {
		goto a
	}
	Fn1372(m, b+24)
	a = m.M
	goto a
c:
	u = 8
	Fn1427(m, b+16, d+u)
	a = m.M
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = b7
	Fn1427(m, b+u, f+u)
	a = m.M
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b8
	ba = m.G2
	E = base.I64_extend_i32_u(ba+u) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E | base.I64_extend_i32_u(b+344)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E | base.I64_extend_i32_u(b+180)
	k = m.G1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E | base.I64_extend_i32_u(k+514932)
	Fn214(m, b+384, k+30589, b+32)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+384))
	A = *(*int32)(unsafe.Add(a, uint32(b)+388))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+392))
	b9 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = b9
	bc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = b + 431
	if bc != 2 {
		goto n
	}
	ag = k + 502348
o:
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	Fn971(m, b+384, i, ah)
	a = m.M
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+384)))
	if bf != 1 {
		goto p
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cd
q:
	az = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = aC
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aC
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aB
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aA
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if z == 0 {
		goto r
	}
	m.Env.Free(m, A)
	a = m.M
r:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ax + -1
	if ax != 1 {
		goto b
	}
	Fn1372(m, b+28)
	a = m.M
	goto b
s:
	Fn193(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	y = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bU
	aU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 431
	if aU != 2 {
		goto t
	}
	T = y + 505596
u:
	aX = *(*int32)(unsafe.Add(a, uint32(T)))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	V = m.Env.PyDict_GetItemRef(m, i, aX, b+32)
	a = m.M
	if V < U {
		goto v
	}
	if V == 0 {
		goto w
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = h
	Fn1426(m, b+32, b+384, l2, l3)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aY == 0 {
		goto x
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
y:
	Fn193(m, l)
	a = m.M
	goto e
m:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		d = p
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		d = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = p
	goto d
l:
	aQ = m.G1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[24]))))
	if aR == 3 {
		goto z
	}
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 499872
	Fn1056(m, N+499876, b+32)
	a = m.M
z:
	aS = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[25])))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = P + 1
	if P <= -1 {
		goto e
	}
	aT = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	d = Q
	goto d
k:
	l = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if l == 0 {
		goto A
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[0])))
	if aL == 2 {
		goto B
	}
	Fn187(m, b+431)
	a = m.M
B:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[1])))
	if aK == aN {
		goto y
	}
	n = b + 272
	K = 0
	aO = m.G0
	L = 48
	c = aO - L
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(K)
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aP)
	Fn3039(m, c+36, c+47)
	a = m.M
	bM = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = bP
	m.G0 = c + L
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	o = b + 272
	bQ = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bT
	goto a
A:
	Fn189(m, b+272)
	a = m.M
	goto C
t:
	aV = m.G1
	aW = Fn272(m, aV+505592, b+32)
	a = m.M
	T = aW
	goto u
x:
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		f = t
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		f = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = t
	goto c
w:
	a6 = m.G1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[24]))))
	if a7 == 3 {
		goto D
	}
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 499872
	Fn1056(m, aa+499876, b+32)
	a = m.M
D:
	a8 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[25])))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac + 1
	if ac <= -1 {
		goto e
	}
	a9 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	f = ad
	goto c
v:
	q = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if q == 0 {
		goto E
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[0])))
	if a1 == 2 {
		goto F
	}
	Fn187(m, b+431)
	a = m.M
F:
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[1])))
	if a0 == a3 {
		goto s
	}
	r = b + 312
	Y = 0
	a4 = m.G0
	Z = 48
	e = a4 - Z
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(Y)
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(a5)
	Fn3039(m, e+36, e+47)
	a = m.M
	bZ = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = b2
	m.G0 = e + Z
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	s = b + 312
	b3 = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b6
	goto b
E:
	Fn189(m, b+312)
	a = m.M
	goto G
n:
	bd = m.G1
	be = Fn272(m, bd+502344, b+384)
	a = m.M
	ag = be
	goto o
p:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+385)))
	if l2 == 0 {
		v = B
		goto g
	}
	if B&255 != 2 {
		v = B
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn971(m, b+344, bg, ah)
	a = m.M
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+344)))
	if bh != 0 {
		goto q
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+345)))
	v = bi
g:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f
	C = m.G1
	ce = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = ce
	bj = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = b + 431
	if bj != 2 {
		goto H
	}
	ai = C + 505548
I:
	bm = *(*int32)(unsafe.Add(a, uint32(ai)))
	Fn1123(m, b+384, i, bm)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if bn != 1 {
		goto J
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+396))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+404))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+412))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ch
	bo = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(b)+392))
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bp
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ak + -1
	if ak != aj {
		goto K
	}
	Fn1372(m, b+180)
	a = m.M
K:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = al + -1
	if al != 1 {
		goto f
	}
h:
	Fn1372(m, b+220)
	a = m.M
f:
	if z == 0 {
		goto a
	}
	m.Env.Free(m, A)
	a = m.M
	goto a
H:
	bk = m.G1
	bl = Fn272(m, bk+505544, b+344)
	a = m.M
	ai = bl
	goto I
L:
	if v&255 == 2 {
		goto M
	}
	au = v
N:
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+225)))
	if av == 2 {
		goto O
	}
	aw = av
P:
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(aw)
	bG = Fn1052(m, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bG
	goto a
J:
	D = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(b)+392))
	br = *(*int32)(unsafe.Add(a, uint32(b)+388))
	ci = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = ci
	bs = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = b + 431
	if bs != 2 {
		goto Q
	}
	am = D + 505564
R:
	bv = *(*int32)(unsafe.Add(a, uint32(am)))
	Fn1123(m, b+384, i, bv)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if bw != 1 {
		goto S
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+396))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+404))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+412))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cl
	bx = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(b)+392))
	an = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = by
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + -1
	if ao != an {
		goto T
	}
	Fn1372(m, b+180)
	a = m.M
T:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ap + -1
	if ap == 1 {
		goto h
	}
	goto f
Q:
	bt = m.G1
	bu = Fn272(m, bt+505560, b+344)
	a = m.M
	am = bu
	goto R
S:
	w = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(b)+392))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+388))
	bB = m.G0
	j = bB - 16
	m.G0 = j
	cm = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = cm
	bC = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(j))) = j + 15
	if bC != 2 {
		goto U
	}
	aq = w + 505580
V:
	m.G0 = j + 16
	bE = *(*int32)(unsafe.Add(a, uint32(aq)))
	Fn971(m, b+224, i, bE)
	a = m.M
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+224)))
	if bF != 1 {
		goto L
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cq
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = as + -1
	if as != ar {
		goto W
	}
	Fn1372(m, b+180)
	a = m.M
W:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = at + -1
	if at != 1 {
		goto f
	}
	goto h
U:
	bD = Fn272(m, w+505576, j)
	a = m.M
	aq = bD
	goto V
M:
	au = 0
	goto N
O:
	aw = 0
	goto P
}
func Fn1640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aD, b, x, aE, aF, aG, F, aH, i, G, H, g, aI, I, J, l int32
	var aJ, aK, aL, aM, aN, n, K, aO, L, c, aP, o, aQ, aR, N, aS int32
	var O, P, aT, Q, p, R, S, d, y, aU, aV, aW, T, aX, U, V int32
	var h, aY, W, X, q, aZ, a0, a1, a2, a3, r, Y, a4, Z, e, a5 int32
	var s, a6, a7, aa, a8, ab, ac, a9, ad, t, ae, af, f, u, ba, k int32
	var z, A, bb, bc, bd, be, ag, ah, bf, B, bg, bh, bi, v, C, bj int32
	var bk, bl, ai, bm, bn, bo, bp, aj, ak, al, D, bq, br, bs, bt, bu int32
	var am, bv, bw, bx, by, an, ao, ap, w, bz, bA, bB, j, bC, bD, aq int32
	var bE, bF, ar, as, at, au, av, aw, bG, ax, ay int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, E, b9, ca, cb int64
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, az int64
	var aA, aB, aC int64
	aD = m.G0
	b = aD - 432
	m.G0 = b
	x = m.G1
	bH = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bH
	aE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 431
	if aE != 2 {
		goto i
	}
	F = x + 504284
j:
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	H = m.Env.PyDict_GetItemRef(m, i, aH, b+32)
	a = m.M
	if H < G {
		goto k
	}
	if H == 0 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = g
	Fn1426(m, b+32, b+384, l2, l3)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aI == 0 {
		goto m
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a:
	m.G0 = b + 432
	return
i:
	aF = m.G1
	aG = Fn272(m, aF+504280, b+32)
	a = m.M
	F = aG
	goto j
b:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + -1
	if ay != 1 {
		goto a
	}
	Fn1372(m, b+24)
	a = m.M
	goto a
c:
	u = 8
	Fn1427(m, b+16, d+u)
	a = m.M
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = b7
	Fn1427(m, b+u, f+u)
	a = m.M
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b8
	ba = m.G2
	E = base.I64_extend_i32_u(ba+u) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E | base.I64_extend_i32_u(b+344)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E | base.I64_extend_i32_u(b+180)
	k = m.G1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E | base.I64_extend_i32_u(k+514860)
	Fn214(m, b+384, k+30589, b+32)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+384))
	A = *(*int32)(unsafe.Add(a, uint32(b)+388))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+392))
	b9 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = b9
	bc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = b + 431
	if bc != 2 {
		goto n
	}
	ag = k + 502348
o:
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	Fn971(m, b+384, i, ah)
	a = m.M
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+384)))
	if bf != 1 {
		goto p
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cd
q:
	az = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = aC
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aC
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aB
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aA
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if z == 0 {
		goto r
	}
	m.Env.Free(m, A)
	a = m.M
r:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ax + -1
	if ax != 1 {
		goto b
	}
	Fn1372(m, b+28)
	a = m.M
	goto b
s:
	Fn193(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	y = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bU
	aU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 431
	if aU != 2 {
		goto t
	}
	T = y + 504348
u:
	aX = *(*int32)(unsafe.Add(a, uint32(T)))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	V = m.Env.PyDict_GetItemRef(m, i, aX, b+32)
	a = m.M
	if V < U {
		goto v
	}
	if V == 0 {
		goto w
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = h
	Fn1426(m, b+32, b+384, l2, l3)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aY == 0 {
		goto x
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
y:
	Fn193(m, l)
	a = m.M
	goto e
m:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		d = p
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		d = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = p
	goto d
l:
	aQ = m.G1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[24]))))
	if aR == 3 {
		goto z
	}
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 499872
	Fn1056(m, N+499876, b+32)
	a = m.M
z:
	aS = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[25])))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = P + 1
	if P <= -1 {
		goto e
	}
	aT = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	d = Q
	goto d
k:
	l = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if l == 0 {
		goto A
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[0])))
	if aL == 2 {
		goto B
	}
	Fn187(m, b+431)
	a = m.M
B:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[1])))
	if aK == aN {
		goto y
	}
	n = b + 272
	K = 0
	aO = m.G0
	L = 48
	c = aO - L
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(K)
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aP)
	Fn3039(m, c+36, c+47)
	a = m.M
	bM = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = bP
	m.G0 = c + L
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	o = b + 272
	bQ = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bT
	goto a
A:
	Fn189(m, b+272)
	a = m.M
	goto C
t:
	aV = m.G1
	aW = Fn272(m, aV+504344, b+32)
	a = m.M
	T = aW
	goto u
x:
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		f = t
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		f = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = t
	goto c
w:
	a6 = m.G1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[24]))))
	if a7 == 3 {
		goto D
	}
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 499872
	Fn1056(m, aa+499876, b+32)
	a = m.M
D:
	a8 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[25])))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac + 1
	if ac <= -1 {
		goto e
	}
	a9 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	f = ad
	goto c
v:
	q = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if q == 0 {
		goto E
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[0])))
	if a1 == 2 {
		goto F
	}
	Fn187(m, b+431)
	a = m.M
F:
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[1])))
	if a0 == a3 {
		goto s
	}
	r = b + 312
	Y = 0
	a4 = m.G0
	Z = 48
	e = a4 - Z
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(Y)
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(a5)
	Fn3039(m, e+36, e+47)
	a = m.M
	bZ = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = b2
	m.G0 = e + Z
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	s = b + 312
	b3 = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b6
	goto b
E:
	Fn189(m, b+312)
	a = m.M
	goto G
n:
	bd = m.G1
	be = Fn272(m, bd+502344, b+384)
	a = m.M
	ag = be
	goto o
p:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+385)))
	if l2 == 0 {
		v = B
		goto g
	}
	if B&255 != 2 {
		v = B
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn971(m, b+344, bg, ah)
	a = m.M
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+344)))
	if bh != 0 {
		goto q
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+345)))
	v = bi
g:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f
	C = m.G1
	ce = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = ce
	bj = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = b + 431
	if bj != 2 {
		goto H
	}
	ai = C + 504300
I:
	bm = *(*int32)(unsafe.Add(a, uint32(ai)))
	Fn1123(m, b+384, i, bm)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if bn != 1 {
		goto J
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+396))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+404))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+412))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ch
	bo = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(b)+392))
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bp
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ak + -1
	if ak != aj {
		goto K
	}
	Fn1372(m, b+180)
	a = m.M
K:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = al + -1
	if al != 1 {
		goto f
	}
h:
	Fn1372(m, b+220)
	a = m.M
f:
	if z == 0 {
		goto a
	}
	m.Env.Free(m, A)
	a = m.M
	goto a
H:
	bk = m.G1
	bl = Fn272(m, bk+504296, b+344)
	a = m.M
	ai = bl
	goto I
L:
	if v&255 == 2 {
		goto M
	}
	au = v
N:
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 26
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+225)))
	if av == 2 {
		goto O
	}
	aw = av
P:
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(aw)
	bG = Fn1052(m, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bG
	goto a
J:
	D = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(b)+392))
	br = *(*int32)(unsafe.Add(a, uint32(b)+388))
	ci = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = ci
	bs = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = b + 431
	if bs != 2 {
		goto Q
	}
	am = D + 504316
R:
	bv = *(*int32)(unsafe.Add(a, uint32(am)))
	Fn1123(m, b+384, i, bv)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if bw != 1 {
		goto S
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+396))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+404))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+412))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cl
	bx = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(b)+392))
	an = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = by
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + -1
	if ao != an {
		goto T
	}
	Fn1372(m, b+180)
	a = m.M
T:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ap + -1
	if ap == 1 {
		goto h
	}
	goto f
Q:
	bt = m.G1
	bu = Fn272(m, bt+504312, b+344)
	a = m.M
	am = bu
	goto R
S:
	w = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(b)+392))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+388))
	bB = m.G0
	j = bB - 16
	m.G0 = j
	cm = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = cm
	bC = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(j))) = j + 15
	if bC != 2 {
		goto U
	}
	aq = w + 504332
V:
	m.G0 = j + 16
	bE = *(*int32)(unsafe.Add(a, uint32(aq)))
	Fn971(m, b+224, i, bE)
	a = m.M
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+224)))
	if bF != 1 {
		goto L
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cq
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = as + -1
	if as != ar {
		goto W
	}
	Fn1372(m, b+180)
	a = m.M
W:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = at + -1
	if at != 1 {
		goto f
	}
	goto h
U:
	bD = Fn272(m, w+504328, j)
	a = m.M
	aq = bD
	goto V
M:
	au = 0
	goto N
O:
	aw = 0
	goto P
}
func Fn1641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aD, b, x, aE, aF, aG, F, aH, i, G, H, g, aI, I, J, l int32
	var aJ, aK, aL, aM, aN, n, K, aO, L, c, aP, o, aQ, aR, N, aS int32
	var O, P, aT, Q, p, R, S, d, y, aU, aV, aW, T, aX, U, V int32
	var h, aY, W, X, q, aZ, a0, a1, a2, a3, r, Y, a4, Z, e, a5 int32
	var s, a6, a7, aa, a8, ab, ac, a9, ad, t, ae, af, f, u, ba, k int32
	var z, A, bb, bc, bd, be, ag, ah, bf, B, bg, bh, bi, v, C, bj int32
	var bk, bl, ai, bm, bn, bo, bp, aj, ak, al, D, bq, br, bs, bt, bu int32
	var am, bv, bw, bx, by, an, ao, ap, w, bz, bA, bB, j, bC, bD, aq int32
	var bE, bF, ar, as, at, au, av, aw, bG, ax, ay int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, E, b9, ca, cb int64
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, az int64
	var aA, aB, aC int64
	aD = m.G0
	b = aD - 432
	m.G0 = b
	x = m.G1
	bH = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bH
	aE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 431
	if aE != 2 {
		goto i
	}
	F = x + 505020
j:
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	H = m.Env.PyDict_GetItemRef(m, i, aH, b+32)
	a = m.M
	if H < G {
		goto k
	}
	if H == 0 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = g
	Fn1426(m, b+32, b+384, l2, l3)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aI == 0 {
		goto m
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a:
	m.G0 = b + 432
	return
i:
	aF = m.G1
	aG = Fn272(m, aF+505016, b+32)
	a = m.M
	F = aG
	goto j
b:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + -1
	if ay != 1 {
		goto a
	}
	Fn1372(m, b+24)
	a = m.M
	goto a
c:
	u = 8
	Fn1427(m, b+16, d+u)
	a = m.M
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = b7
	Fn1427(m, b+u, f+u)
	a = m.M
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b8
	ba = m.G2
	E = base.I64_extend_i32_u(ba+u) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E | base.I64_extend_i32_u(b+344)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E | base.I64_extend_i32_u(b+180)
	k = m.G1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E | base.I64_extend_i32_u(k+514884)
	Fn214(m, b+384, k+30589, b+32)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+384))
	A = *(*int32)(unsafe.Add(a, uint32(b)+388))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+392))
	b9 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = b9
	bc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = b + 431
	if bc != 2 {
		goto n
	}
	ag = k + 502348
o:
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	Fn971(m, b+384, i, ah)
	a = m.M
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+384)))
	if bf != 1 {
		goto p
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cd
q:
	az = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = aC
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aC
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aB
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aA
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if z == 0 {
		goto r
	}
	m.Env.Free(m, A)
	a = m.M
r:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ax + -1
	if ax != 1 {
		goto b
	}
	Fn1372(m, b+28)
	a = m.M
	goto b
s:
	Fn193(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	y = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bU
	aU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 431
	if aU != 2 {
		goto t
	}
	T = y + 505084
u:
	aX = *(*int32)(unsafe.Add(a, uint32(T)))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	V = m.Env.PyDict_GetItemRef(m, i, aX, b+32)
	a = m.M
	if V < U {
		goto v
	}
	if V == 0 {
		goto w
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = h
	Fn1426(m, b+32, b+384, l2, l3)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aY == 0 {
		goto x
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
y:
	Fn193(m, l)
	a = m.M
	goto e
m:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		d = p
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		d = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = p
	goto d
l:
	aQ = m.G1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[24]))))
	if aR == 3 {
		goto z
	}
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 499872
	Fn1056(m, N+499876, b+32)
	a = m.M
z:
	aS = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[25])))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = P + 1
	if P <= -1 {
		goto e
	}
	aT = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	d = Q
	goto d
k:
	l = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if l == 0 {
		goto A
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[0])))
	if aL == 2 {
		goto B
	}
	Fn187(m, b+431)
	a = m.M
B:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[1])))
	if aK == aN {
		goto y
	}
	n = b + 272
	K = 0
	aO = m.G0
	L = 48
	c = aO - L
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(K)
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aP)
	Fn3039(m, c+36, c+47)
	a = m.M
	bM = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = bP
	m.G0 = c + L
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	o = b + 272
	bQ = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bT
	goto a
A:
	Fn189(m, b+272)
	a = m.M
	goto C
t:
	aV = m.G1
	aW = Fn272(m, aV+505080, b+32)
	a = m.M
	T = aW
	goto u
x:
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		f = t
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		f = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = t
	goto c
w:
	a6 = m.G1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[24]))))
	if a7 == 3 {
		goto D
	}
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 499872
	Fn1056(m, aa+499876, b+32)
	a = m.M
D:
	a8 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[25])))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac + 1
	if ac <= -1 {
		goto e
	}
	a9 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	f = ad
	goto c
v:
	q = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if q == 0 {
		goto E
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[0])))
	if a1 == 2 {
		goto F
	}
	Fn187(m, b+431)
	a = m.M
F:
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[1])))
	if a0 == a3 {
		goto s
	}
	r = b + 312
	Y = 0
	a4 = m.G0
	Z = 48
	e = a4 - Z
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(Y)
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(a5)
	Fn3039(m, e+36, e+47)
	a = m.M
	bZ = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = b2
	m.G0 = e + Z
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	s = b + 312
	b3 = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b6
	goto b
E:
	Fn189(m, b+312)
	a = m.M
	goto G
n:
	bd = m.G1
	be = Fn272(m, bd+502344, b+384)
	a = m.M
	ag = be
	goto o
p:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+385)))
	if l2 == 0 {
		v = B
		goto g
	}
	if B&255 != 2 {
		v = B
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn971(m, b+344, bg, ah)
	a = m.M
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+344)))
	if bh != 0 {
		goto q
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+345)))
	v = bi
g:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f
	C = m.G1
	ce = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = ce
	bj = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = b + 431
	if bj != 2 {
		goto H
	}
	ai = C + 505036
I:
	bm = *(*int32)(unsafe.Add(a, uint32(ai)))
	Fn1123(m, b+384, i, bm)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if bn != 1 {
		goto J
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+396))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+404))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+412))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ch
	bo = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(b)+392))
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bp
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ak + -1
	if ak != aj {
		goto K
	}
	Fn1372(m, b+180)
	a = m.M
K:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = al + -1
	if al != 1 {
		goto f
	}
h:
	Fn1372(m, b+220)
	a = m.M
f:
	if z == 0 {
		goto a
	}
	m.Env.Free(m, A)
	a = m.M
	goto a
H:
	bk = m.G1
	bl = Fn272(m, bk+505032, b+344)
	a = m.M
	ai = bl
	goto I
L:
	if v&255 == 2 {
		goto M
	}
	au = v
N:
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 27
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+225)))
	if av == 2 {
		goto O
	}
	aw = av
P:
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(aw)
	bG = Fn1052(m, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bG
	goto a
J:
	D = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(b)+392))
	br = *(*int32)(unsafe.Add(a, uint32(b)+388))
	ci = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = ci
	bs = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = b + 431
	if bs != 2 {
		goto Q
	}
	am = D + 505052
R:
	bv = *(*int32)(unsafe.Add(a, uint32(am)))
	Fn1123(m, b+384, i, bv)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if bw != 1 {
		goto S
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+396))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+404))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+412))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cl
	bx = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(b)+392))
	an = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = by
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + -1
	if ao != an {
		goto T
	}
	Fn1372(m, b+180)
	a = m.M
T:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ap + -1
	if ap == 1 {
		goto h
	}
	goto f
Q:
	bt = m.G1
	bu = Fn272(m, bt+505048, b+344)
	a = m.M
	am = bu
	goto R
S:
	w = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(b)+392))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+388))
	bB = m.G0
	j = bB - 16
	m.G0 = j
	cm = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = cm
	bC = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(j))) = j + 15
	if bC != 2 {
		goto U
	}
	aq = w + 505068
V:
	m.G0 = j + 16
	bE = *(*int32)(unsafe.Add(a, uint32(aq)))
	Fn971(m, b+224, i, bE)
	a = m.M
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+224)))
	if bF != 1 {
		goto L
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cq
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = as + -1
	if as != ar {
		goto W
	}
	Fn1372(m, b+180)
	a = m.M
W:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = at + -1
	if at != 1 {
		goto f
	}
	goto h
U:
	bD = Fn272(m, w+505064, j)
	a = m.M
	aq = bD
	goto V
M:
	au = 0
	goto N
O:
	aw = 0
	goto P
}
func Fn1642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aD, b, x, aE, aF, aG, F, aH, i, G, H, g, aI, I, J, l int32
	var aJ, aK, aL, aM, aN, n, K, aO, L, c, aP, o, aQ, aR, N, aS int32
	var O, P, aT, Q, p, R, S, d, y, aU, aV, aW, T, aX, U, V int32
	var h, aY, W, X, q, aZ, a0, a1, a2, a3, r, Y, a4, Z, e, a5 int32
	var s, a6, a7, aa, a8, ab, ac, a9, ad, t, ae, af, f, u, ba, k int32
	var z, A, bb, bc, bd, be, ag, ah, bf, B, bg, bh, bi, v, C, bj int32
	var bk, bl, ai, bm, bn, bo, bp, aj, ak, al, D, bq, br, bs, bt, bu int32
	var am, bv, bw, bx, by, an, ao, ap, w, bz, bA, bB, j, bC, bD, aq int32
	var bE, bF, ar, as, at, au, av, aw, bG, ax, ay int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, E, b9, ca, cb int64
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, az int64
	var aA, aB, aC int64
	aD = m.G0
	b = aD - 432
	m.G0 = b
	x = m.G1
	bH = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bH
	aE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 431
	if aE != 2 {
		goto i
	}
	F = x + 506012
j:
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	H = m.Env.PyDict_GetItemRef(m, i, aH, b+32)
	a = m.M
	if H < G {
		goto k
	}
	if H == 0 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = g
	Fn1426(m, b+32, b+384, l2, l3)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aI == 0 {
		goto m
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a:
	m.G0 = b + 432
	return
i:
	aF = m.G1
	aG = Fn272(m, aF+506008, b+32)
	a = m.M
	F = aG
	goto j
b:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + -1
	if ay != 1 {
		goto a
	}
	Fn1372(m, b+24)
	a = m.M
	goto a
c:
	u = 8
	Fn1427(m, b+16, d+u)
	a = m.M
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = b7
	Fn1427(m, b+u, f+u)
	a = m.M
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b8
	ba = m.G2
	E = base.I64_extend_i32_u(ba+u) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E | base.I64_extend_i32_u(b+344)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E | base.I64_extend_i32_u(b+180)
	k = m.G1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E | base.I64_extend_i32_u(k+514972)
	Fn214(m, b+384, k+30589, b+32)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+384))
	A = *(*int32)(unsafe.Add(a, uint32(b)+388))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+392))
	b9 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = b9
	bc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = b + 431
	if bc != 2 {
		goto n
	}
	ag = k + 502348
o:
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	Fn971(m, b+384, i, ah)
	a = m.M
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+384)))
	if bf != 1 {
		goto p
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cd
q:
	az = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = aC
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aC
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aB
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aA
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if z == 0 {
		goto r
	}
	m.Env.Free(m, A)
	a = m.M
r:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ax + -1
	if ax != 1 {
		goto b
	}
	Fn1372(m, b+28)
	a = m.M
	goto b
s:
	Fn193(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	y = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bU
	aU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 431
	if aU != 2 {
		goto t
	}
	T = y + 506076
u:
	aX = *(*int32)(unsafe.Add(a, uint32(T)))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	V = m.Env.PyDict_GetItemRef(m, i, aX, b+32)
	a = m.M
	if V < U {
		goto v
	}
	if V == 0 {
		goto w
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = h
	Fn1426(m, b+32, b+384, l2, l3)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aY == 0 {
		goto x
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
y:
	Fn193(m, l)
	a = m.M
	goto e
m:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		d = p
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		d = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = p
	goto d
l:
	aQ = m.G1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[24]))))
	if aR == 3 {
		goto z
	}
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 499872
	Fn1056(m, N+499876, b+32)
	a = m.M
z:
	aS = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[25])))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = P + 1
	if P <= -1 {
		goto e
	}
	aT = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	d = Q
	goto d
k:
	l = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if l == 0 {
		goto A
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[0])))
	if aL == 2 {
		goto B
	}
	Fn187(m, b+431)
	a = m.M
B:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[1])))
	if aK == aN {
		goto y
	}
	n = b + 272
	K = 0
	aO = m.G0
	L = 48
	c = aO - L
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(K)
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aP)
	Fn3039(m, c+36, c+47)
	a = m.M
	bM = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = bP
	m.G0 = c + L
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	o = b + 272
	bQ = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bT
	goto a
A:
	Fn189(m, b+272)
	a = m.M
	goto C
t:
	aV = m.G1
	aW = Fn272(m, aV+506072, b+32)
	a = m.M
	T = aW
	goto u
x:
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		f = t
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		f = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = t
	goto c
w:
	a6 = m.G1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[24]))))
	if a7 == 3 {
		goto D
	}
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 499872
	Fn1056(m, aa+499876, b+32)
	a = m.M
D:
	a8 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[25])))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac + 1
	if ac <= -1 {
		goto e
	}
	a9 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	f = ad
	goto c
v:
	q = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if q == 0 {
		goto E
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[0])))
	if a1 == 2 {
		goto F
	}
	Fn187(m, b+431)
	a = m.M
F:
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[1])))
	if a0 == a3 {
		goto s
	}
	r = b + 312
	Y = 0
	a4 = m.G0
	Z = 48
	e = a4 - Z
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(Y)
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(a5)
	Fn3039(m, e+36, e+47)
	a = m.M
	bZ = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = b2
	m.G0 = e + Z
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	s = b + 312
	b3 = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b6
	goto b
E:
	Fn189(m, b+312)
	a = m.M
	goto G
n:
	bd = m.G1
	be = Fn272(m, bd+502344, b+384)
	a = m.M
	ag = be
	goto o
p:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+385)))
	if l2 == 0 {
		v = B
		goto g
	}
	if B&255 != 2 {
		v = B
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn971(m, b+344, bg, ah)
	a = m.M
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+344)))
	if bh != 0 {
		goto q
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+345)))
	v = bi
g:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f
	C = m.G1
	ce = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = ce
	bj = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = b + 431
	if bj != 2 {
		goto H
	}
	ai = C + 506028
I:
	bm = *(*int32)(unsafe.Add(a, uint32(ai)))
	Fn1123(m, b+384, i, bm)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if bn != 1 {
		goto J
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+396))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+404))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+412))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ch
	bo = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(b)+392))
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bp
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ak + -1
	if ak != aj {
		goto K
	}
	Fn1372(m, b+180)
	a = m.M
K:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = al + -1
	if al != 1 {
		goto f
	}
h:
	Fn1372(m, b+220)
	a = m.M
f:
	if z == 0 {
		goto a
	}
	m.Env.Free(m, A)
	a = m.M
	goto a
H:
	bk = m.G1
	bl = Fn272(m, bk+506024, b+344)
	a = m.M
	ai = bl
	goto I
L:
	if v&255 == 2 {
		goto M
	}
	au = v
N:
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 28
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+225)))
	if av == 2 {
		goto O
	}
	aw = av
P:
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(aw)
	bG = Fn1052(m, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bG
	goto a
J:
	D = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(b)+392))
	br = *(*int32)(unsafe.Add(a, uint32(b)+388))
	ci = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = ci
	bs = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = b + 431
	if bs != 2 {
		goto Q
	}
	am = D + 506044
R:
	bv = *(*int32)(unsafe.Add(a, uint32(am)))
	Fn1123(m, b+384, i, bv)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if bw != 1 {
		goto S
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+396))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+404))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+412))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cl
	bx = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(b)+392))
	an = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = by
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + -1
	if ao != an {
		goto T
	}
	Fn1372(m, b+180)
	a = m.M
T:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ap + -1
	if ap == 1 {
		goto h
	}
	goto f
Q:
	bt = m.G1
	bu = Fn272(m, bt+506040, b+344)
	a = m.M
	am = bu
	goto R
S:
	w = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(b)+392))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+388))
	bB = m.G0
	j = bB - 16
	m.G0 = j
	cm = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = cm
	bC = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(j))) = j + 15
	if bC != 2 {
		goto U
	}
	aq = w + 506060
V:
	m.G0 = j + 16
	bE = *(*int32)(unsafe.Add(a, uint32(aq)))
	Fn971(m, b+224, i, bE)
	a = m.M
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+224)))
	if bF != 1 {
		goto L
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cq
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = as + -1
	if as != ar {
		goto W
	}
	Fn1372(m, b+180)
	a = m.M
W:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = at + -1
	if at != 1 {
		goto f
	}
	goto h
U:
	bD = Fn272(m, w+506056, j)
	a = m.M
	aq = bD
	goto V
M:
	au = 0
	goto N
O:
	aw = 0
	goto P
}
func Fn1819(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aH, b, A, aI, aJ, aK, F, G, k, H, g, r, aL, aM, aN, aO int32
	var aP, s, I, aQ, J, d, aR, K, L, aS, aT, aU, N, O, t, aV int32
	var P, B, h, Q, R, p, S, C, aW, aX, aY, T, l, U, c, u int32
	var aZ, a0, a1, a2, a3, v, V, a4, W, e, a5, X, Y, a6, a7, a8 int32
	var a9, Z, ba, aa, w, bb, ab, bc, ac, n, ad, j, ae, af, ag, x int32
	var bd, be, bf, bg, bh, bi, y, bj, ah, ai, aj, ak, z, al, bk, am int32
	var f, bl, bm, o, D, an, bn, bo, bp, ao, ap, E, i, aq, ar, q int32
	var as, at, au, av int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int64
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, aw, ax, ay, az, aA, bQ int64
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int64
	var aB, b7, b8, b9, ca, cb, cc, cd, ce, aC, aD, aE, aF, aG int64
	aH = m.G0
	b = aH - 208
	m.G0 = b
	A = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = bq
	aI = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 207
	if aI != 2 {
		goto k
	}
	F = A + 503772
l:
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = G
	g = m.Env.PyObject_VectorcallMethod(m, k, b+152, int32(-2147483647), int32(0))
	a = m.M
	if g != 0 {
		goto d
	}
	r = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if r == 0 {
		goto n
	}
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[0])))
	if aN == 2 {
		goto o
	}
	Fn187(m, b+207)
	a = m.M
o:
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[1])))
	if aM == aP {
		goto p
	}
	s = b + 160
	I = 0
	aQ = m.G0
	J = 48
	d = aQ - J
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(I)
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aR)
	Fn3039(m, d+36, d+47)
	a = m.M
	br = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = bu
	m.G0 = d + J
	bv = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
d:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	if g != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bz = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bG
	aS = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aS
a:
	m.G0 = b + 208
	return
k:
	aJ = m.G1
	aK = Fn272(m, aJ+503768, b+152)
	a = m.M
	F = aK
	goto l
p:
	Fn193(m, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn189(m, b+88)
	a = m.M
	goto d
q:
	Fn310(m, b+8, g)
	a = m.M
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aT != 1 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bH = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bO
	aU = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aU
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
r:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if aV != 0 {
		goto s
	}
	if 1073741823 < t {
		goto f
	}
	P = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = m.Env.Malloc(m, int32(72))
	a = m.M
	if h == 0 {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
u:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = B
	R = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	bP = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bP
	p = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aw
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
c:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if c != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b6
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a6
	goto a
w:
	Fn193(m, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn189(m, b+120)
	a = m.M
	goto c
t:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if 1073741823 < t {
		goto h
	}
	S = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	C = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = bQ
	aW = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 207
	if aW != 2 {
		goto y
	}
	T = C + 503788
z:
	l = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = U + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = G
	c = m.Env.PyObject_VectorcallMethod(m, l, b+152, int32(-2147483647), int32(0))
	a = m.M
	if c != 0 {
		goto c
	}
	u = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if u == 0 {
		goto x
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[0])))
	if a1 == 2 {
		goto B
	}
	Fn187(m, b+207)
	a = m.M
B:
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[1])))
	if a0 == a3 {
		goto w
	}
	v = b + 160
	V = 0
	a4 = m.G0
	W = 48
	e = a4 - W
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(V)
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(a5)
	Fn3039(m, e+36, e+47)
	a = m.M
	bR = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(v))) = bU
	m.G0 = e + W
	bV = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bY
	goto c
y:
	aX = m.G1
	aY = Fn272(m, aX+503784, b+152)
	a = m.M
	T = aY
	goto z
v:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+87)))
	if a8&4 != 0 {
		goto C
	}
	a9 = m.G16
	Z = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < Z {
		goto D
	}
	ba = m.G16
	*(*int32)(unsafe.Add(a, uint32(ba))) = Z + 1
D:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
E:
	w = m.Env.Malloc(m, int32(8))
	a = m.M
	if w == 0 {
		goto F
	}
	bb = m.G16
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(ab)
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bc + 526372
G:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	y = b + 60
	b7 = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b9
	bj = *(*int32)(unsafe.Add(a, uint32(y)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bj
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
b:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = m.Env.Malloc(m, int32(72))
	a = m.M
	if i == 0 {
		goto H
	}
	aq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aq + 1
I:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E
	ar = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	ce = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ce
	q = m.G1
	aC = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aC
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
F:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	z = b + 160
	al = 0
	bk = m.G0
	am = 48
	f = bk - am
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(al)
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(bl)
	Fn3039(m, f+36, f+47)
	a = m.M
	ca = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(z))) = cd
	m.G0 = f + am
	bm = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bm == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+184))
	D = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if D == 0 {
		goto K
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if an == 0 {
		goto L
	}
	m.T0[an].(func(*base.Module, int32))(m, D)
	a = m.M
L:
	bn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bn == 0 {
		goto b
	}
	m.Env.Free(m, D)
	a = m.M
	goto b
M:
	if aB != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
C:
	ac = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ac != 2 {
		goto N
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ad + 1
O:
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ae + 1
P:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto j
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aB = m.Env.PyLong_AsLongLong(m, j)
	a = m.M
	if aB != -1 {
		goto M
	}
	x = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if x == 0 {
		goto b
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[0])))
	if bf == 2 {
		goto Q
	}
	Fn187(m, b+207)
	a = m.M
Q:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[1])))
	if be != bh {
		goto J
	}
	Fn193(m, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn586(m, b+56, ac, 2)
	a = m.M
	goto G
K:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[2])))
	if !(0 < bp) {
		Fn224(m, o)
		a = m.M
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
H:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1837(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32) {
	J := m.M
	var K, a, b, c, d, e, f, g, l, w, n, L, P, o, x, Q int64
	var p, y, h, N, z, O, R, q, A, S, r, B, i, C, s, D int64
	var t, E, j, F, u, G, v, H, k, I int64
	K = l2 ^ base.I64_extend_i32_u(l4)
	a = 56
	b = 65280
	c = 40
	d = 16711680
	e = 24
	f = 4278190080
	g = 8
	l = -6364136223846793006
	w = (K<<(uint(a)%64) | K&b<<(uint(c)%64) | (K&d<<(uint(e)%64) | K&f<<(uint(g)%64)) | (int64(uint64(l2)>>(uint(g)%64))&f | int64(uint64(l2)>>(uint(e)%64))&d | (int64(uint64(l2)>>(uint(c)%64))&b | int64(uint64(l2)>>(uint(a)%64))))) * l
	n = 3278503208170049880
	L = w<<(uint(a)%64) | w&b<<(uint(c)%64) | (w&d<<(uint(e)%64) | w&f<<(uint(g)%64)) | (int64(uint64(w)>>(uint(g)%64))&f | int64(uint64(w)>>(uint(e)%64))&d | (int64(uint64(w)>>(uint(c)%64))&b | int64(uint64(w)>>(uint(a)%64)))) ^ K*n
	P = *(*int64)(unsafe.Add(J, uint32(l3)+24))
	o = L ^ P
	x = (o<<(uint(a)%64) | o&b<<(uint(c)%64) | (o&d<<(uint(e)%64) | o&f<<(uint(g)%64)) | (int64(uint64(o)>>(uint(g)%64))&f | int64(uint64(o)>>(uint(e)%64))&d | (int64(uint64(o)>>(uint(c)%64))&b | int64(uint64(o)>>(uint(a)%64))))) * l
	Q = *(*int64)(unsafe.Add(J, uint32(l3)))
	p = o*n ^ (x<<(uint(a)%64) | x&b<<(uint(c)%64) | (x&d<<(uint(e)%64) | x&f<<(uint(g)%64)) | (int64(uint64(x)>>(uint(g)%64))&f | int64(uint64(x)>>(uint(e)%64))&d | (int64(uint64(x)>>(uint(c)%64))&b | int64(uint64(x)>>(uint(a)%64))))) ^ Q
	y = (p<<(uint(a)%64) | p&b<<(uint(c)%64) | (p&d<<(uint(e)%64) | p&f<<(uint(g)%64)) | (int64(uint64(p)>>(uint(g)%64))&f | int64(uint64(p)>>(uint(e)%64))&d | (int64(uint64(p)>>(uint(c)%64))&b | int64(uint64(p)>>(uint(a)%64))))) * l
	h = y<<(uint(a)%64) | y&b<<(uint(c)%64) | (y&d<<(uint(e)%64) | y&f<<(uint(g)%64)) | (int64(uint64(y)>>(uint(g)%64))&f | int64(uint64(y)>>(uint(e)%64))&d | (int64(uint64(y)>>(uint(c)%64))&b | int64(uint64(y)>>(uint(a)%64)))) ^ p*n
	N = l1 ^ -1
	z = (h<<(uint(a)%64) | h&b<<(uint(c)%64) | (h&d<<(uint(e)%64) | h&f<<(uint(g)%64)) | (int64(uint64(h)>>(uint(g)%64))&f | int64(uint64(h)>>(uint(e)%64))&d | (int64(uint64(h)>>(uint(c)%64))&b | int64(uint64(h)>>(uint(a)%64))))) * N
	O = l1<<(uint(a)%64) | l1&b<<(uint(c)%64) | (l1&d<<(uint(e)%64) | l1&f<<(uint(g)%64)) | (int64(uint64(l1)>>(uint(g)%64))&f | int64(uint64(l1)>>(uint(e)%64))&d | (int64(uint64(l1)>>(uint(c)%64))&b | int64(uint64(l1)>>(uint(a)%64))))
	*(*int64)(unsafe.Add(J, uint32(l0)+24)) = base.I64_rotl(z<<(uint(a)%64)|z&b<<(uint(c)%64)|(z&d<<(uint(e)%64)|z&f<<(uint(g)%64))|(int64(uint64(z)>>(uint(g)%64))&f|int64(uint64(z)>>(uint(e)%64))&d|(int64(uint64(z)>>(uint(c)%64))&b|int64(uint64(z)>>(uint(a)%64))))^h*O, h)
	R = *(*int64)(unsafe.Add(J, uint32(l3)+16))
	q = L ^ R
	A = (q<<(uint(a)%64) | q&b<<(uint(c)%64) | (q&d<<(uint(e)%64) | q&f<<(uint(g)%64)) | (int64(uint64(q)>>(uint(g)%64))&f | int64(uint64(q)>>(uint(e)%64))&d | (int64(uint64(q)>>(uint(c)%64))&b | int64(uint64(q)>>(uint(a)%64))))) * l
	S = *(*int64)(unsafe.Add(J, uint32(l3)+8))
	r = q*n ^ (A<<(uint(a)%64) | A&b<<(uint(c)%64) | (A&d<<(uint(e)%64) | A&f<<(uint(g)%64)) | (int64(uint64(A)>>(uint(g)%64))&f | int64(uint64(A)>>(uint(e)%64))&d | (int64(uint64(A)>>(uint(c)%64))&b | int64(uint64(A)>>(uint(a)%64))))) ^ S
	B = (r<<(uint(a)%64) | r&b<<(uint(c)%64) | (r&d<<(uint(e)%64) | r&f<<(uint(g)%64)) | (int64(uint64(r)>>(uint(g)%64))&f | int64(uint64(r)>>(uint(e)%64))&d | (int64(uint64(r)>>(uint(c)%64))&b | int64(uint64(r)>>(uint(a)%64))))) * l
	i = B<<(uint(a)%64) | B&b<<(uint(c)%64) | (B&d<<(uint(e)%64) | B&f<<(uint(g)%64)) | (int64(uint64(B)>>(uint(g)%64))&f | int64(uint64(B)>>(uint(e)%64))&d | (int64(uint64(B)>>(uint(c)%64))&b | int64(uint64(B)>>(uint(a)%64)))) ^ r*n
	C = (i<<(uint(a)%64) | i&b<<(uint(c)%64) | (i&d<<(uint(e)%64) | i&f<<(uint(g)%64)) | (int64(uint64(i)>>(uint(g)%64))&f | int64(uint64(i)>>(uint(e)%64))&d | (int64(uint64(i)>>(uint(c)%64))&b | int64(uint64(i)>>(uint(a)%64))))) * N
	*(*int64)(unsafe.Add(J, uint32(l0)+16)) = base.I64_rotl(C<<(uint(a)%64)|C&b<<(uint(c)%64)|(C&d<<(uint(e)%64)|C&f<<(uint(g)%64))|(int64(uint64(C)>>(uint(g)%64))&f|int64(uint64(C)>>(uint(e)%64))&d|(int64(uint64(C)>>(uint(c)%64))&b|int64(uint64(C)>>(uint(a)%64))))^i*O, i)
	s = L ^ S
	D = (s<<(uint(a)%64) | s&b<<(uint(c)%64) | (s&d<<(uint(e)%64) | s&f<<(uint(g)%64)) | (int64(uint64(s)>>(uint(g)%64))&f | int64(uint64(s)>>(uint(e)%64))&d | (int64(uint64(s)>>(uint(c)%64))&b | int64(uint64(s)>>(uint(a)%64))))) * l
	t = P ^ (s*n ^ (D<<(uint(a)%64) | D&b<<(uint(c)%64) | (D&d<<(uint(e)%64) | D&f<<(uint(g)%64)) | (int64(uint64(D)>>(uint(g)%64))&f | int64(uint64(D)>>(uint(e)%64))&d | (int64(uint64(D)>>(uint(c)%64))&b | int64(uint64(D)>>(uint(a)%64))))))
	E = (t<<(uint(a)%64) | t&b<<(uint(c)%64) | (t&d<<(uint(e)%64) | t&f<<(uint(g)%64)) | (int64(uint64(t)>>(uint(g)%64))&f | int64(uint64(t)>>(uint(e)%64))&d | (int64(uint64(t)>>(uint(c)%64))&b | int64(uint64(t)>>(uint(a)%64))))) * l
	j = E<<(uint(a)%64) | E&b<<(uint(c)%64) | (E&d<<(uint(e)%64) | E&f<<(uint(g)%64)) | (int64(uint64(E)>>(uint(g)%64))&f | int64(uint64(E)>>(uint(e)%64))&d | (int64(uint64(E)>>(uint(c)%64))&b | int64(uint64(E)>>(uint(a)%64)))) ^ t*n
	F = (j<<(uint(a)%64) | j&b<<(uint(c)%64) | (j&d<<(uint(e)%64) | j&f<<(uint(g)%64)) | (int64(uint64(j)>>(uint(g)%64))&f | int64(uint64(j)>>(uint(e)%64))&d | (int64(uint64(j)>>(uint(c)%64))&b | int64(uint64(j)>>(uint(a)%64))))) * N
	*(*int64)(unsafe.Add(J, uint32(l0)+8)) = base.I64_rotl(F<<(uint(a)%64)|F&b<<(uint(c)%64)|(F&d<<(uint(e)%64)|F&f<<(uint(g)%64))|(int64(uint64(F)>>(uint(g)%64))&f|int64(uint64(F)>>(uint(e)%64))&d|(int64(uint64(F)>>(uint(c)%64))&b|int64(uint64(F)>>(uint(a)%64))))^j*O, j)
	u = L ^ Q
	G = (u<<(uint(a)%64) | u&b<<(uint(c)%64) | (u&d<<(uint(e)%64) | u&f<<(uint(g)%64)) | (int64(uint64(u)>>(uint(g)%64))&f | int64(uint64(u)>>(uint(e)%64))&d | (int64(uint64(u)>>(uint(c)%64))&b | int64(uint64(u)>>(uint(a)%64))))) * l
	v = R ^ (u*n ^ (G<<(uint(a)%64) | G&b<<(uint(c)%64) | (G&d<<(uint(e)%64) | G&f<<(uint(g)%64)) | (int64(uint64(G)>>(uint(g)%64))&f | int64(uint64(G)>>(uint(e)%64))&d | (int64(uint64(G)>>(uint(c)%64))&b | int64(uint64(G)>>(uint(a)%64))))))
	H = (v<<(uint(a)%64) | v&b<<(uint(c)%64) | (v&d<<(uint(e)%64) | v&f<<(uint(g)%64)) | (int64(uint64(v)>>(uint(g)%64))&f | int64(uint64(v)>>(uint(e)%64))&d | (int64(uint64(v)>>(uint(c)%64))&b | int64(uint64(v)>>(uint(a)%64))))) * l
	k = H<<(uint(a)%64) | H&b<<(uint(c)%64) | (H&d<<(uint(e)%64) | H&f<<(uint(g)%64)) | (int64(uint64(H)>>(uint(g)%64))&f | int64(uint64(H)>>(uint(e)%64))&d | (int64(uint64(H)>>(uint(c)%64))&b | int64(uint64(H)>>(uint(a)%64)))) ^ v*n
	I = (k<<(uint(a)%64) | k&b<<(uint(c)%64) | (k&d<<(uint(e)%64) | k&f<<(uint(g)%64)) | (int64(uint64(k)>>(uint(g)%64))&f | int64(uint64(k)>>(uint(e)%64))&d | (int64(uint64(k)>>(uint(c)%64))&b | int64(uint64(k)>>(uint(a)%64))))) * N
	*(*int64)(unsafe.Add(J, uint32(l0))) = base.I64_rotl(I<<(uint(a)%64)|I&b<<(uint(c)%64)|(I&d<<(uint(e)%64)|I&f<<(uint(g)%64))|(int64(uint64(I)>>(uint(g)%64))&f|int64(uint64(I)>>(uint(e)%64))&d|(int64(uint64(I)>>(uint(c)%64))&b|int64(uint64(I)>>(uint(a)%64))))^k*O, k)
	return
}
func Fn1866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, b, aR, w, S, aS, aT, n, T, x, aU, aV, aW, y, aX, aY int32
	var U, V, o, aZ, a0, a1, a2, W, a3, X, a4, a5, p, Y, z, a6 int32
	var a7, a8, A, a9, ba, bb, Z, s, B, bc, C, D, bd, E, F, be int32
	var bf, bg, G, bh, bi, bj, aa, H, bk, bl, bm, I, bn, bo, bp, ab int32
	var bq, br, bs, e, bt, bu, bv, bw, t, ac, bx, f, by, bz, bA, bB int32
	var ad, bC, bD, bE, bF, bG, ae, bH, bI, bJ, bK, bL, bM, bN, q, bO int32
	var bP, i, J, af, bQ, bR, bS, ag, ah, ai, aj, bT, ak, bU, al, bV int32
	var K, bW, L, bX, am, N, bY, bZ, u, b0, b1, an, ao, b2, b3, j int32
	var ap, b4, g, b5, b6, b7, b8, O, b9, aq, P, ar, as, ca, d, cb int32
	var Q, cc, c, at, au, cd, ce, cf, cg, r, h, k, av, ch, l, ci int32
	var aw, cj, ck, cl, R, ax, cm int32
	var v, cn, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, co int64
	var cp, cq, cr, cs, ct, cu, cv, aL, aM, aN, aO, aP int64
	aQ = m.G0
	b = aQ - 400
	m.G0 = b
	aR = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[2])))
	if w <= -1 {
		goto n
	}
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[2]))) = w + 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[76]))))
	if aS == 0 {
		goto o
	}
	Fn186(m)
	a = m.M
o:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	aT = m.G1
	Fn249(m, b+328, aT+498384, l1, l2, l3, b, 8)
	a = m.M
	cn = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if cn == 1 {
		goto f
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if T == n {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if x == 0 {
		goto q
	}
	aU = m.G15
	if x != aU {
		goto r
	}
	y = 2
s:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(aX)
	*(*uint8)(unsafe.Add(a, uint32(b)+49)) = uint8(y)
	U = y
t:
	V = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o == V {
		p = V
		goto d
	}
	aZ = m.G15
	if o == aZ {
		p = 0
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+87)))
	if a1&16 != 0 {
		goto u
	}
	a2 = m.G6
	W = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < W {
		goto v
	}
	a3 = m.G6
	*(*int32)(unsafe.Add(a, uint32(a3))) = W + 1
v:
	X = b + 328
	a4 = m.G6
	Fn274(m, X, o, a4)
	a = m.M
	a5 = m.G1
	Fn265(m, b+96, a5+53555, 5, X)
	a = m.M
	g = b + 88
b:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	r = b7
	h = b5
	k = b6
c:
	if r != 1 {
		goto w
	}
	if k != 0 {
		goto x
	}
	m.Env.PyErr_SetRaisedException(m, h)
	a = m.M
y:
	R = 0
g:
	ax = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[2]))) = cm + -1
	m.G0 = b + 400
	return R
f:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+360))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+356))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+352))
	r = cg
	h = ce
	k = cf
	goto c
z:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Q = m.G1
	cc = m.G0
	c = cc - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 461777
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q + 495332
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 399
	at = m.G2
	aP = 32
	au = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(at+28)<<(uint(aP)%64) | base.I64_extend_i32_u(c+au)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(at+au)<<(uint(aP)%64) | base.I64_extend_i32_u(c)
	cd = m.G1
	Fn217(m, cd+3518, c+16, Q+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	as = m.G1
	ca = m.G0
	d = ca - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = as + 202213
	cb = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(cb)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = as + 523636
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2771(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b8 = m.G0
	O = b8 - 16
	m.G0 = O
	if w != -1 {
		goto D
	}
	b9 = m.G2
	aq = 8
	P = m.G1
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = base.I64_extend_i32_u(b9+aq)<<32 | base.I64_extend_i32_u(P+525684)
	Fn217(m, P+3861, O+aq, P+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+278)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+270)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+262)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+254)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aO
	b4 = m.G1
	Fn265(m, b+56, b4+53549, 6, b+328)
	a = m.M
	g = b + 48
	goto b
q:
	aY = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(aY)
	U = 2
	goto t
r:
	Fn310(m, b+328, x)
	a = m.M
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+328)))
	if aV != 0 {
		goto E
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+329)))
	y = aW
	goto s
d:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z == Y {
		goto F
	}
	a6 = m.G15
	if z != a6 {
		goto G
	}
	A = 2
H:
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(b)+129)) = uint8(A)
	Z = A
I:
	s = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if B == s {
		C = s
		goto h
	}
	bc = m.G15
	if B == bc {
		C = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	C = b + 40
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if D == 0 {
		E = s
		goto i
	}
	bd = m.G15
	if D == bd {
		E = s
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	E = b + 44
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if F == 0 {
		goto J
	}
	be = m.G15
	if F != be {
		goto K
	}
	G = 2
L:
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+168)) = uint8(bh)
	*(*uint8)(unsafe.Add(a, uint32(b)+169)) = uint8(G)
	aa = G
M:
	H = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if H == 0 {
		goto N
	}
	bk = m.G15
	if H != bk {
		goto O
	}
	I = 2
P:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+208)) = uint8(bn)
	*(*uint8)(unsafe.Add(a, uint32(b)+209)) = uint8(I)
	ab = I
Q:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72))))
	br = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if p != 0 {
		goto R
	}
	al = 255
S:
	Fn1864(m, b+328, br, bq, b+32, U, al, Z, C, E, 0, aa, ab)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(b)+328))
	switch bV + 1 {
	default:
	case 1:
		goto T
	case 2:
		goto f
	case 3:
		goto U
	case 4:
		goto V
	}
	bZ = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b)+332))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[2])))
	if 0 < b0 {
		goto W
	}
	Fn224(m, u)
	a = m.M
	b1 = m.G19
	j = b1
j:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		R = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ap + 1
	R = j
	goto g
u:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	p = b + 36
	goto d
F:
	bb = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+128)) = uint16(bb)
	Z = 2
	goto I
X:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+278)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+270)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+262)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+254)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aB
	ba = m.G1
	Fn265(m, b+136, ba+53595, 15, b+328)
	a = m.M
	g = b + 128
	goto b
G:
	Fn310(m, b+328, z)
	a = m.M
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+328)))
	if a7 != 0 {
		goto X
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+329)))
	A = a8
	goto H
J:
	bj = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+168)) = uint16(bj)
	aa = 2
	goto M
Y:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+278)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+270)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+262)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+254)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aF
	bi = m.G1
	Fn265(m, b+176, bi+52495, 8, b+328)
	a = m.M
	g = b + 168
	goto b
K:
	Fn310(m, b+328, F)
	a = m.M
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+328)))
	if bf != 0 {
		goto Y
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+329)))
	G = bg
	goto L
N:
	bp = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+208)) = uint16(bp)
	ab = 2
	goto Q
Z:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+278)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+270)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+262)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+254)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aJ
	bo = m.G1
	Fn265(m, b+216, bo+53573, 7, b+328)
	a = m.M
	g = b + 208
	goto b
O:
	Fn310(m, b+328, H)
	a = m.M
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+328)))
	if bl != 0 {
		goto Z
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+329)))
	I = bm
	goto P
R:
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	e = m.Env.PyUnicode_AsUTF8AndSize(m, bs, b+248)
	a = m.M
	if e == 0 {
		Fn239(m, b+336)
		a = m.M
		aK = *(*int64)(unsafe.Add(a, uint32(b)+356))
		*(*int64)(unsafe.Add(a, uint32(b)+316)) = aK
		co = *(*int64)(unsafe.Add(a, uint32(b)+348))
		*(*int64)(unsafe.Add(a, uint32(b)+308)) = co
		cp = *(*int64)(unsafe.Add(a, uint32(b)+340))
		*(*int64)(unsafe.Add(a, uint32(b)+300)) = cp
		bt = *(*int32)(unsafe.Add(a, uint32(b)+364))
		*(*int32)(unsafe.Add(a, uint32(b)+324)) = bt
		bu = *(*int32)(unsafe.Add(a, uint32(b)+336))
		*(*int32)(unsafe.Add(a, uint32(b)+296)) = bu
		bv = *(*int32)(unsafe.Add(a, uint32(b)+320))
		bw = *(*int32)(unsafe.Add(a, uint32(b)+312))
		r = bw
		h = bv
		k = base.I32_wrap_i64(aK)
		goto c
	}
	t = b + 288
	ac = *(*int32)(unsafe.Add(a, uint32(b)+248))
	bx = m.G0
	f = bx - 16
	m.G0 = f
	switch ac + -5 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	bG = m.G2
	ae = 8
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(bG+ae)<<32 | base.I64_extend_i32_u(f)
	bH = m.G1
	Fn973(m, b+296, bH+29916, f+ae)
	a = m.M
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bI)
e:
	m.G0 = f + 16
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+288)))
	if bK != 1 {
		goto ac
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4294967296
	bL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bL + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 384
	bM = Fn435(m, b+328, b+248)
	a = m.M
	if bM != 0 {
		goto C
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = bN
	cu = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cu
	q = m.Env.Malloc(m, int32(12))
	a = m.M
	if q == 0 {
		goto B
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+376))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bO
	cv = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(q))) = cv
	bP = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if bP == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+352))
	J = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if J == 0 {
		goto ad
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if af == 0 {
		goto ae
	}
	m.T0[af].(func(*base.Module, int32))(m, J)
	a = m.M
ae:
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bQ == 0 {
		goto a
	}
	m.Env.Free(m, J)
	a = m.M
a:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+324)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = q
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+296)) = uint8(ai)
	bT = m.G1
	ak = bT + 493504
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ak
	r = aj
	h = ak
	k = q
	goto c
af:
	bJ = 512
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(bJ)
	goto e
ab:
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = e + 4
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if bB^1651666790|(bC^25705) != 0 {
		goto ag
	}
	bD = 256
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(bD)
	goto e
aa:
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	if by^1869376609|(bz^119) != 0 {
		goto k
	}
	bA = 0
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(bA)
	goto e
ag:
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if bE^1869506409|(bF^25970) == 0 {
		goto af
	}
	goto k
ac:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+289)))
	al = bU
	goto S
ad:
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[2])))
	if !(0 < bS) {
		Fn224(m, i)
		a = m.M
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
T:
	Fn1259(m, b+328)
	a = m.M
	b3 = m.G31
	j = b3
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = am
	bY = m.G1
	Fn1259(m, b+328)
	a = m.M
	r = 1
	h = bY + 493408
	k = N
	goto c
V:
	L = m.Env.Malloc(m, int32(8))
	a = m.M
	if L == 0 {
		goto z
	}
	bX = m.G1
	*(*int32)(unsafe.Add(a, uint32(L))) = bX + 43890
	am = 132
	N = L
	goto l
U:
	K = m.Env.Malloc(m, int32(8))
	a = m.M
	if K == 0 {
		goto A
	}
	bW = m.G1
	*(*int32)(unsafe.Add(a, uint32(K))) = bW + 43764
	am = 69
	N = K
	goto l
W:
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto m
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	b2 = m.G19
	j = b2
	goto j
D:
	ar = m.G1
	Fn217(m, ar+205296, 125, ar+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ck = *(*int32)(unsafe.Add(a, uint32(h+4)))
	cl = *(*int32)(unsafe.Add(a, uint32(h+12)))
	Fn190(m, k, ck, cl)
	a = m.M
	goto y
w:
	av = m.G1
	ch = m.G0
	l = ch - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(l))) = av + 205095
	ci = m.G2
	aw = 8
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(ci+aw)<<32 | base.I64_extend_i32_u(l)
	cj = m.G1
	Fn217(m, cj+3861, l+aw, av+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aZ, b, a0, k, I, J, a1, a2, g, p, s, K, o, a3, a4, L int32
	var N, O, l, t, a5, u, P, Q, R, a6, a7, a8, S, T, a9, ba int32
	var bb, bc, bd, d, q, v, be, w, bf, h, U, V, bg, W, x, X int32
	var Y, Z, bh, bi, bj, aa, ab, bk, bl, bm, bn, bo, e, r, y, bp int32
	var z, bq, i, ac, ad, br, ae, A, af, ag, ah, bs, bt, bu, ai, aj int32
	var bv, bw, bx, by, bz, B, bA, j, ak, al, bB, am, C, an, ao, ap int32
	var bC, bD, bE, aq, ar, bF, bG, as, at, bH, f, bI, bJ, D, bK, au int32
	var bL, bM, bN, n, av, aw, ax, bO, bP, bQ int32
	var c, ay, E, az, aA, aB, bR, bS, bT, bU, aC, bV, bW, aD, aE, F int64
	var aF, aG, aH, bX, bY, bZ, b0, aI, b1, b2, aJ, aK, G, aL, aM, aN int64
	var b3, b4, b5, b6, aO, b7, aP, aQ, H, aR, aS, aT, b8, b9, ca, cb int64
	var aU, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, aV, aW, aX, aY, cm int64
	var cn, co, cp int64
	aZ = m.G0
	b = aZ - 128
	m.G0 = b
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+73)))
	Fn1789(m, b+80, l2, l3, 0, a0)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if k != 2 {
		goto o
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	J = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(J+599760+I<<2)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(I+(J+490684)))))
	g = m.Env.Malloc(m, int32(72))
	a = m.M
	if g == 0 {
		goto p
	}
	if l3 == 0 {
		s = 1
		goto l
	}
	p = m.Env.Malloc(m, l3)
	a = m.M
	if p == 0 {
		goto q
	}
	if l3 == 0 {
		s = p
		goto l
	}
	base.MemoryCopy(m, p, l2, l3)
	s = p
l:
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = -1
	K = 0
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = a2
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = a1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = -2147483577
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0)+17)) = K
a:
	m.G0 = b + 128
	return
c:
	Fn2058(m, b+80, k, l)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bN != 1 {
		goto r
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cl
s:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = aY
	cm = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = aX
	cn = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = aW
	co = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = aV
	cp = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cp
	bP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bP
	goto a
b:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if W == 2 {
		goto d
	}
	aE = int64(uint64(c) >> 48)
	if k&W != 0 {
		goto t
	}
	x = 255
	X = 3600
	Y = 60
	Z = base.I32_wrap_i64(int64(uint64(c)>>32))&x*X + base.I32_wrap_i64(aE)&x + base.I32_wrap_i64(int64(uint64(c)>>40))&x*Y
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	aa = bh*Y + bi*X + bj
	if Z == aa {
		goto u
	}
	ab = base.B2i32(uint32(Z) < uint32(aa))
v:
	if ab == 0 {
		goto e
	}
d:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if ae == 2 {
		goto f
	}
	aK = int64(uint64(c) >> 48)
	if k&ae != 0 {
		goto w
	}
	A = 255
	af = 3600
	ag = 60
	ah = base.I32_wrap_i64(int64(uint64(c)>>32))&A*af + base.I32_wrap_i64(aK)&A + base.I32_wrap_i64(int64(uint64(c)>>40))&A*ag
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+45)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+46)))
	ai = bs*ag + bt*af + bu
	if ah == ai {
		goto x
	}
	aj = base.B2i32(uint32(ai) <= uint32(ah))
y:
	if aj == 0 {
		goto g
	}
f:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if am == 2 {
		goto h
	}
	aQ = int64(uint64(c) >> 48)
	if k&am != 0 {
		goto z
	}
	C = 255
	an = 3600
	ao = 60
	ap = base.I32_wrap_i64(int64(uint64(c)>>32))&C*an + base.I32_wrap_i64(aQ)&C + base.I32_wrap_i64(int64(uint64(c)>>40))&C*ao
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+61)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+62)))
	aq = bC*ao + bD*an + bE
	if ap == aq {
		goto A
	}
	ar = base.B2i32(uint32(aq) < uint32(ap))
B:
	if ar == 0 {
		goto i
	}
h:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if au == -1 {
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	Fn2355(m, b+80, au, bL, k, l, l2, l3)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bM == -1 {
		goto c
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ch
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 4294967296
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 40
	bc = Fn471(m, l1, b+80)
	a = m.M
	if bc != 0 {
		goto C
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd
	bV = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bV
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto D
	}
	if l3 == 0 {
		v = 1
		goto m
	}
	q = m.Env.Malloc(m, l3)
	a = m.M
	if q == 0 {
		goto E
	}
	if l3 == 0 {
		v = q
		goto m
	}
	base.MemoryCopy(m, q, l2, l3)
	v = q
m:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483626
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	bW = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = bW
	be = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = be
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
F:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(base.I32_wrap_i64(c)) <= uint32(ba) {
		goto b
	}
	goto j
q:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	o = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if 254 <= uint32((a3+-1)&255) {
		goto G
	}
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(a4)
G:
	L = int32(uint32(o) >> 16)
	N = int32(uint32(o) >> 8)
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t == -1 {
		goto c
	}
	a5 = int32(uint32(o) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+99)) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(b)+98)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(b)+97)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	c = *(*int64)(unsafe.Add(a, uint32(b)+92))
	if t == 2 {
		goto b
	}
	ay = int64(uint64(c) >> 48)
	if t&k != 0 {
		goto H
	}
	u = 255
	P = 3600
	Q = 60
	R = base.I32_wrap_i64(int64(uint64(c)>>32))&u*P + base.I32_wrap_i64(ay)&u + base.I32_wrap_i64(int64(uint64(c)>>40))&u*Q
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	S = a6*Q + a7*P + a8
	if R == S {
		goto F
	}
	T = base.B2i32(uint32(R) <= uint32(S))
I:
	if T == 0 {
		goto j
	}
	goto b
J:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(base.I32_wrap_i64(c)) <= uint32(a9) {
		goto b
	}
	goto j
H:
	E = 255
	az = 3600
	aA = 60
	aB = ay&E - base.I64_extend_i32_s(l) + int64(uint64(c)>>32)&E*az + int64(uint64(c)>>40)&E*aA
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	bS = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	aC = bR*az - bS + bT*aA + bU
	if aB == aC {
		goto J
	}
	T = base.B2i32(aB <= aC)
	goto I
E:
	Fn194(m, 1, l3)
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
C:
	w = m.G1
	bf = m.G0
	h = bf - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 461777
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w + 495332
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 127
	U = m.G2
	aD = 32
	V = 8
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(U+28)<<(uint(aD)%64) | base.I64_extend_i32_u(h+V)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(U+V)<<(uint(aD)%64) | base.I64_extend_i32_u(h)
	bg = m.G1
	Fn217(m, bg+3518, h+16, w+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 4294967296
	bm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bm + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 40
	bn = Fn471(m, l1+16, b+80)
	a = m.M
	if bn != 0 {
		goto K
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bo
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b1
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto L
	}
	if l3 == 0 {
		y = 1
		goto n
	}
	r = m.Env.Malloc(m, l3)
	a = m.M
	if r == 0 {
		goto M
	}
	if l3 == 0 {
		y = r
		goto n
	}
	base.MemoryCopy(m, r, l2, l3)
	y = r
n:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -2147483627
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = b2
	bp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = bp
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
u:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(base.I32_wrap_i64(c)) < uint32(bl) {
		goto d
	}
	goto e
N:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(base.I32_wrap_i64(c)) < uint32(bk) {
		goto d
	}
	goto e
t:
	F = 255
	aF = 3600
	aG = 60
	aH = aE&F - base.I64_extend_i32_s(l) + int64(uint64(c)>>32)&F*aF + int64(uint64(c)>>40)&F*aG
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	bY = int64(*(*int32)(unsafe.Add(a, uint32(l1)+20)))
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	aI = bX*aF - bY + bZ*aG + b0
	if aH == aI {
		goto N
	}
	ab = base.B2i32(aH < aI)
	goto v
M:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	z = m.G1
	bq = m.G0
	i = bq - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 461777
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z + 495332
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 127
	ac = m.G2
	aJ = 32
	ad = 8
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(ac+28)<<(uint(aJ)%64) | base.I64_extend_i32_u(i+ad)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(ac+ad)<<(uint(aJ)%64) | base.I64_extend_i32_u(i)
	br = m.G1
	Fn217(m, br+3518, i+16, z+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	bx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bx + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 8
	by = Fn471(m, l1+32, b+40)
	a = m.M
	if by != 0 {
		goto O
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bz
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = -2147483628
	Fn2345(m, l0, b+80, l2, l3)
	a = m.M
	goto a
x:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if uint32(bw) <= uint32(base.I32_wrap_i64(c)) {
		goto f
	}
	goto g
P:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if uint32(bv) <= uint32(base.I32_wrap_i64(c)) {
		goto f
	}
	goto g
w:
	G = 255
	aL = 3600
	aM = 60
	aN = aK&G - base.I64_extend_i32_s(l) + int64(uint64(c)>>32)&G*aL + int64(uint64(c)>>40)&G*aM
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	b4 = int64(*(*int32)(unsafe.Add(a, uint32(l1)+36)))
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+45)))
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+46)))
	aO = b3*aL - b4 + b5*aM + b6
	if aN == aO {
		goto P
	}
	aj = base.B2i32(aO <= aN)
	goto y
O:
	B = m.G1
	bA = m.G0
	j = bA - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(j))) = B + 461777
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = B + 495332
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 127
	ak = m.G2
	aP = 32
	al = 8
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(ak+28)<<(uint(aP)%64) | base.I64_extend_i32_u(j+al)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(ak+al)<<(uint(aP)%64) | base.I64_extend_i32_u(j)
	bB = m.G1
	Fn217(m, bB+3518, j+16, B+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	as = b + 92
	at = 0
	bH = m.G0
	f = bH - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967296
	bI = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bI + 517956
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f
	bJ = Fn471(m, l1+48, f+12)
	a = m.M
	if bJ == at {
		goto Q
	}
	D = m.G1
	Fn223(m, D+461777, 55, f+31, D+495332, D+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if uint32(bG) < uint32(base.I32_wrap_i64(c)) {
		goto h
	}
	goto i
R:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if uint32(bF) < uint32(base.I32_wrap_i64(c)) {
		goto h
	}
	goto i
z:
	H = 255
	aR = 3600
	aS = 60
	aT = aQ&H - base.I64_extend_i32_s(l) + int64(uint64(c)>>32)&H*aR + int64(uint64(c)>>40)&H*aS
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	b9 = int64(*(*int32)(unsafe.Add(a, uint32(l1)+52)))
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+61)))
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+62)))
	aU = b8*aR - b9 + ca*aS + cb
	if aT == aU {
		goto R
	}
	ar = base.B2i32(aU < aT)
	goto B
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = -2147483629
	Fn2345(m, l0, b+80, l2, l3)
	a = m.M
	goto a
Q:
	bK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = bK
	cc = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(as))) = cc
	m.G0 = f + 32
	goto S
T:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bQ
	goto a
r:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if n != 0 {
		goto U
	}
	av = 0
V:
	Fn2059(m, b+40, o, N, L, O, av)
	a = m.M
	if n == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bO == 0 {
		goto T
	}
	goto s
U:
	av = b + 8
	goto V
}
func Fn2391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bp, b, t, ai, aj, ak, J, n, al, am, u, v, bq, w, K, f int32
	var o, p, d, j, e, an, br, q, ao, ap, aq, k, bs, L, ar, as int32
	var bt, x, bu, at, au, N, av, bv, y, bw, aw, ax, ay, bx, by, az int32
	var bz, O, c, aA, z, aB, P, aC, aD, r, bA, bB, bC, Q, aE, aF int32
	var bD, A, bE, g, R, aG, bF, aH, S, aI, bG, bH, bI, bJ, bK, T int32
	var aJ, aK, aL, U, aM, aN, s, aO, bL, bM, bN, B, bO, h, V, aP int32
	var W, aQ, bP, aR, X, Y, bQ, bR, bS, bT, bU, bV, Z, aa, aS, ab int32
	var ac, aT, aU, aV, ad, bW, i, ae, aW, bX, aX, af, bY, bZ, b0, b1 int32
	var b2, aY, C, aZ, D, a0, a1, a2, ag, a3, b3, a4, l, a5, a6, a7 int32
	var a8, E, F, G, H, a9, ba, bb, bc, ah, bd, b4, I, b5, be, bf int32
	var bg, b6 int32
	var bh, b7, b8, b9, ca, cb, bi, cc, cd, ce, cf, cg, ch, ci, cj, ck int64
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, bj, bk, bl, bm, bn int64
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, bo int64
	var cL int64
	bp = m.G0
	b = bp - 368
	m.G0 = b
	if 1073741823 < uint32(l2) {
		goto g
	}
	t = l2 << 2
	if 2147483645 <= uint32(t) {
		goto g
	}
	ai = 0
	if t == ai {
		ak = ai
		J = 4
		goto t
	}
	aj = m.Env.Malloc(m, t)
	a = m.M
	if aj == 0 {
		goto u
	}
	ak = l2
	J = aj
t:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34359738368
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+37)))
	Fn297(m, b+32, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(al)
	bh = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cb
	bi = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bi
	am = b + 184 | 4
	u = b + 96
	v = base.I32_wrap_i64(bh)
	bq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	w = b + 352
	K = base.I32_wrap_i64(bi)
	f = n
	o = J
	p = bq
	d = n
	j = 8
v:
	Fn297(m, b+296, v)
	a = m.M
	cc = *(*int64)(unsafe.Add(a, uint32(u)))
	cd = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(u)+8))
	cf = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(u)+24))
	ch = *(*int64)(unsafe.Add(a, uint32(u)+16))
	ci = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cg
	e = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ck = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ck
	if K == 2 {
		goto w
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = co
	an = 0
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ao = base.B2i32(br != an) & base.B2i32(q == 2)
	if ao != 0 {
		goto x
	}
	ap = an
y:
	*(*uint8)(unsafe.Add(a, uint32(l5)+37)) = uint8(ap)
	aq = 1
	k = p + aq
	if K&aq != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	Fn1889(m, b+184, l4, b+180, l5)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(b)+184))
	switch bs + 1 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	case 3:
		goto C
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto h
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aM {
		goto i
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aN
	if aN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	if q == 2 {
		goto d
	}
D:
	Fn437(m, b+88)
	a = m.M
d:
	Fn1266(m, b+20)
	a = m.M
E:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d == 0 {
		goto F
	}
	ah = bc
	bd = d
G:
	b4 = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ah)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[2])))
	if 0 < b5 {
		goto H
	}
	Fn224(m, I)
	a = m.M
e:
	bg = bd + -1
	if bg != 0 {
		ah = ah + 4
		bd = bg
		goto G
	}
F:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if b6 == 0 {
		goto b
	}
	m.Env.Free(m, bc)
	a = m.M
b:
	m.G0 = b + 368
	return
g:
	bb = m.G1
	Fn217(m, bb+201954, 35, bb+521316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn194(m, 4, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	K = q
	f = E
	o = F
	p = k
	d = G
	j = H
	goto v
I:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn1259(m, b+184)
	a = m.M
	E = f
	F = o
	G = d
	H = j
	goto c
L:
	Fn1266(m, am)
	a = m.M
	E = f
	F = o
	G = d
	H = j
	goto c
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	if q == 2 {
		goto M
	}
	Fn437(m, b+88)
	a = m.M
M:
	if l != 0 {
		goto d
	}
	goto E
B:
	s = *(*int32)(unsafe.Add(a, uint32(b)+196))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+192))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn2390(m, b+296, l3)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if bM == -1 {
		goto N
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	Fn1266(m, am)
	a = m.M
	l = 1
	goto a
A:
	r = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn2390(m, b+296, l3)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if bA == -1 {
		goto O
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[2])))
	if 0 < bC {
		goto P
	}
	Fn224(m, r)
	a = m.M
	l = 1
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	cr = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cu
	Fn2022(m, b+224|4, b+184)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = -2147483620
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = az
	bz = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	O = *(*int32)(unsafe.Add(a, uint32(bz)))
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == az {
		goto K
	}
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aA {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aA + 1
Q:
	z = m.Env.Malloc(m, int32(48))
	a = m.M
	if z == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	cv = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cv
	bj = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bn
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = base.I64_extend_i32_u(p)
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bn
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	P = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	if q != 2 {
		goto D
	}
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = p
	L = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ar {
		goto n
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = as
	if as != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bt == 2 {
		goto R
	}
	Fn437(m, b+88)
	a = m.M
R:
	x = l0 + 4
	if f == 0 {
		goto S
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bu
	cp = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(x))) = cp
	at = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = at
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d == at {
		goto T
	}
	N = au
	av = d
U:
	bv = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(N)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[2])))
	if 0 < bw {
		goto V
	}
	Fn224(m, y)
	a = m.M
f:
	ay = av + -1
	if ay != 0 {
		N = N + 4
		av = ay
		goto U
	}
T:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bx == 0 {
		goto b
	}
	m.Env.Free(m, au)
	a = m.M
	goto b
x:
	ap = al
	goto y
S:
	by = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = by
	cq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(x))) = cq
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	Fn1266(m, b+20)
	a = m.M
	goto b
V:
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto f
O:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != bD {
		T = o
		goto o
	}
	A = b + 8
	bE = m.G0
	g = bE - 16
	m.G0 = g
	R = 4
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	bF = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aH = aG << 1
	if uint32(R) < uint32(aH) {
		goto W
	}
	S = R
X:
	aI = 4
	Fn3040(m, g+R, aG, bF, S, aI, aI)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bG != 1 {
		goto Y
	}
	bH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, bH, bI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Q = 1
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		l = Q
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		l = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = Q
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(T+d<<2))) = r
	aJ = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	E = f
	F = T
	G = aJ
	H = j
	goto c
Z:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = bK
	goto o
W:
	S = aH
	goto X
Y:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = S
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bJ
	m.G0 = g + 16
	goto Z
N:
	if ao != 0 {
		goto L
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(s) <= uint32(bN-f) {
		goto aa
	}
	B = b + 20
	bO = m.G0
	h = bO - 16
	m.G0 = h
	V = s + f
	if uint32(s) <= uint32(V) {
		goto ab
	}
	aP = 0
	Fn257(m, aP, aP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if bL == 0 {
		goto ac
	}
	m.Env.Free(m, aO)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	if l6 == 0 {
		E = ag
		F = o
		G = d
		H = a3
		goto c
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cL
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b3
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	l = a4
	goto a
q:
	aS = 72
	bo = base.I64_extend_i32_u(p)
	ab = aa + Z*aS
	ac = aO
	aT = Z
	aU = s * aS
ad:
	base.MemoryCopy(m, b+296, ac, int32(72))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if aV == -1 {
		goto ae
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if ad != aV {
		goto r
	}
	bW = m.G0
	i = bW - 16
	m.G0 = i
	ae = 4
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	bX = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aX = aW << 1
	if uint32(ae) < uint32(aX) {
		goto af
	}
	af = ae
ag:
	Fn259(m, i+ae, aW, bX, af, 8, 16)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bY != 1 {
		goto ah
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, bZ, b0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	if s == 0 {
		ag = f
		a3 = j
		goto p
	}
	Z = f
	aa = j
	goto q
ai:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Z = bV
	aa = bU
	goto q
ab:
	W = 4
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	bP = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aR = aQ << 1
	if uint32(V) < uint32(aR) {
		goto aj
	}
	X = V
ak:
	if uint32(X) < uint32(W) {
		goto al
	}
	Y = X
am:
	Fn259(m, h+W, aQ, bP, Y, 8, 72)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bQ != 1 {
		goto an
	}
	bR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn257(m, bR, bS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	X = aR
	goto ak
al:
	Y = W
	goto am
an:
	bT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(B))) = Y
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bT
	m.G0 = h + 16
	goto ai
ao:
	ag = a1
	a3 = aa
	goto p
s:
	D = 72
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = aZ
	a0 = b + 224
	base.MemoryCopy(m, a0, b+296, D)
	base.MemoryCopy(m, ab, a0, D)
	a1 = aT + 1
	a2 = aU + -72
	if a2 != 0 {
		ab = ab + D
		ac = ac + D
		aT = a1
		aU = a2
		goto ad
	}
	goto ao
ae:
	C = m.Env.Malloc(m, int32(48))
	a = m.M
	if C == 0 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(C))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 3
	aZ = 1
	goto s
r:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	aY = b2 + ad<<4
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(aY))) = 2
	aZ = ad + 1
	goto s
af:
	af = aX
	goto ag
ah:
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(w))) = af
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = b1
	m.G0 = i + 16
	goto r
H:
	be = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < be {
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bf
	if bf != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto e
}
func Fn2559(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aR, b, aS, E, F, aT, aU, aV, aW, aX, W, X, aY, Y, Z, aZ int32
	var aa, ab, a0, a1, a2, a3, a4, G, a5, ac, H, ad, ae, a6, f, a7 int32
	var a8, af, a9, ag, ah, s, ba, ai, I, bb, bc, bd, be, bf, aj, J int32
	var ak, c, bg, bh, al, n, u, bi, am, bj, bk, an, ao, ap, bl, aq int32
	var bm, bn, ar, o, v, bo, as, bp, bq, at, K, au, av, w, L, aw int32
	var ax, br, ay, az, e, N, x, t, O, bs, y, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, j, bG, z, g, k, p, bH, bI int32
	var bJ, aA, aB, A, B, aC, aD, aE, aF, bK, P, aG, bL, bM, aH, bN int32
	var bO, Q, R, S, aI, bP, h, bQ, d, bR, bS, bT, bU, bV, C, D int32
	var aJ, aK, aL, aM, bW, T, aN, bX, bY, bZ, b0, q, i, l, b1, b2 int32
	var aO, b3, r, b4, aP, b5, U, aQ, b6 int32
	var b7, b8, b9, ca, cb, V, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int64
	var cm, cn, co, cp int64
	aR = m.G0
	b = aR - 448
	m.G0 = b
	aS = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[2])))
	if E <= -1 {
		goto p
	}
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[2]))) = E + 1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[76]))))
	if aT == 0 {
		goto q
	}
	Fn186(m)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	aU = m.G1
	Fn232(m, b+224, aU+497176, l1, l2, b+16, 2)
	a = m.M
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	if b7 != 1 {
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+256))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+252))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+248))
	q = aX
	i = aV
	l = aW
a:
	if q != 1 {
		goto s
	}
	if l != 0 {
		goto t
	}
	m.Env.PyErr_SetRaisedException(m, i)
	a = m.M
	U = 0
l:
	aQ = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[2]))) = b6 + -1
	m.G0 = b + 448
	return U
b:
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+222)) = uint8(ai)
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = V
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+214)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+198)) = 33686018
	*(*uint16)(unsafe.Add(a, uint32(b)+196)) = uint16(ai)
	bb = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+202)) = uint8(bb)
	*(*uint8)(unsafe.Add(a, uint32(b)+360)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b + 224
	Fn1889(m, b+368, ba+8, b+12, b+184)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if bc == -1 {
		goto u
	}
	bd = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn1427(m, b, bd+8)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aj = m.Env.PyUnicode_FromStringAndSize(m, be, bf)
	a = m.M
	if aj == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = -1
	J = 0
	Fn1865(m, b+72, aj, J, b+368, b+408, J, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+212))
	D = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if D == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aJ {
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aK
	if aK != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
d:
	if C == 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aL {
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aM
	if aM != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
e:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if bW == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if T == 0 {
		goto f
	}
	aN = T << 3
	if aN+T == -17 {
		goto f
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+232))
	m.Env.Free(m, bX-aN+-8)
	a = m.M
f:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	q = bY
	i = bZ
	l = b0
	goto a
m:
	af = m.G1
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[77]))))
	if a9 == 3 {
		s = af + 499896
		goto b
	}
	ag = m.G1
	ah = ag + 499896
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ah
	Fn1056(m, ag+499900, b+224)
	a = m.M
	s = ah
	goto b
w:
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(a8)
	goto m
x:
	ae = m.G1
	a6 = m.G0
	f = a6 - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ae + 202213
	a7 = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(a7)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ae + 523636
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn2771(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	a4 = m.G0
	G = a4 - 16
	m.G0 = G
	if E != -1 {
		goto y
	}
	a5 = m.G2
	ac = 8
	H = m.G1
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = base.I64_extend_i32_u(a5+ac)<<32 | base.I64_extend_i32_u(H+525684)
	Fn217(m, H+3861, G+ac, H+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if W == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if X == 0 {
		goto w
	}
	Fn310(m, b+224, X)
	a = m.M
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+224)))
	if aY != 0 {
		goto z
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+225)))
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(Y)
	if Y == 0 {
		goto m
	}
	Z = m.G1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[79]))))
	if aZ == 3 {
		s = Z + 499944
		goto b
	}
	aa = m.G1
	ab = aa + 499944
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ab
	Fn1056(m, aa+499948, b+224)
	a = m.M
	s = ab
	goto b
z:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cb
	a0 = m.G1
	Fn265(m, b+32, a0+53197, 19, b+408)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	q = a3
	i = a1
	l = a2
	goto a
y:
	ad = m.G1
	Fn217(m, ad+205296, 125, ad+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn194(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn194(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bV = m.G1
	Fn225(m, b+416, bV+40646, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bU = m.G1
	Fn225(m, b+416, bU+40646, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bT = m.G1
	Fn167(m, bT+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ak = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+372))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[78]))))
	if bg != 3 {
		goto F
	}
	an = ak + 511584
G:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(an)))
	if ao == ap {
		goto n
	}
	bl = m.Env.PyType_IsSubtype(m, ao, ap)
	a = m.M
	if bl != 0 {
		goto n
	}
	aq = m.G1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[78]))))
	if bm != 3 {
		goto H
	}
	at = aq + 511584
I:
	K = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < au {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = au + 1
J:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
K:
	w = m.Env.Malloc(m, int32(8))
	a = m.M
	if w == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ax + 526372
	br = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[2])))
	if L < br {
		goto L
	}
	Fn224(m, c)
	a = m.M
	goto c
F:
	bh = m.G0
	al = 16
	n = bh - al
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = u + 512436
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = u + 67804
	bi = m.G2
	am = 4
	Fn196(m, b+408, u+511544, bi+am, u+40646, 3, n+am)
	a = m.M
	m.G0 = n + al
	bj = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if bj != 0 {
		goto E
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+412))
	an = bk
	goto G
n:
	e = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if e != 0 {
		goto M
	}
	t = 1
	O = F
o:
	cc = *(*int64)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cd
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	*(*uint8)(unsafe.Add(a, uint32(b)+424)) = uint8(bs)
	y = 3
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(c)+36)))
	by = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+38)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if bF == y {
		goto N
	}
	g = O
	k = 0
	p = 0
g:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+424)))
	*(*uint8)(unsafe.Add(a, uint32(b)+176)) = uint8(bH)
	ce = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cf
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[2])))
	if 0 < bJ {
		goto O
	}
	Fn224(m, c)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+212))
	B = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if B == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	if A == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if bK == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if P == 0 {
		goto k
	}
	aG = P << 3
	if aG+P == -17 {
		goto k
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+232))
	m.Env.Free(m, bL-aG+-8)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bB
	*(*uint16)(unsafe.Add(a, uint32(b)+98)) = uint16(bE)
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(bx)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	cg = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ch
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(bM)
	*(*uint8)(unsafe.Add(a, uint32(b)+156)) = uint8(bt)
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	bN = m.G8
	Fn222(m, b+224, bN, l0)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if bO == aH {
		goto P
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+256))
	R = *(*int32)(unsafe.Add(a, uint32(b)+252))
	S = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if e == 0 {
		goto Q
	}
	m.Env.Free(m, t)
	a = m.M
Q:
	if uint32(k) < 2 {
		q = S
		i = Q
		l = R
		goto a
	}
	switch k + -2 {
	default:
	case 1:
		goto R
	}
	aI = m.G1
	bP = m.G0
	h = bP - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 121
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aI + 474417
	bQ = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(bQ)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aI + 595332
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn2771(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bn = m.G0
	ar = 16
	o = bn - ar
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = v + 512436
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = v + 67804
	bo = m.G2
	as = 4
	Fn196(m, b+408, v+511544, bo+as, v+40646, 3, o+as)
	a = m.M
	m.G0 = o + ar
	bp = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if bp != 0 {
		goto D
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+412))
	at = bq
	goto I
L:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
M:
	N = *(*int32)(unsafe.Add(a, uint32(c+28)))
	x = m.Env.Malloc(m, e)
	a = m.M
	if x == 0 {
		goto B
	}
	if e == 0 {
		t = x
		O = N
		goto o
	}
	base.MemoryCopy(m, x, N, e)
	t = x
	O = N
	goto o
N:
	j = *(*int32)(unsafe.Add(a, uint32(c+88)))
	if j == 0 {
		g = 0
		k = y
		p = 1
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c+84)))
	z = m.Env.Malloc(m, j)
	a = m.M
	if z == 0 {
		goto A
	}
	if j == 0 {
		g = j
		k = y
		p = z
		goto g
	}
	base.MemoryCopy(m, z, bG, j)
	g = j
	k = y
	p = z
	goto g
O:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto h
P:
	d = *(*int32)(unsafe.Add(a, uint32(b)+228))
	ci = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e
	ck = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = cp
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = g
	bR = *(*int32)(unsafe.Add(a, uint32(b)+153))
	*(*int32)(unsafe.Add(a, uint32(d)+93)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = bS
	U = d
	goto l
R:
	if g == 0 {
		q = S
		i = Q
		l = R
		goto a
	}
	m.Env.Free(m, p)
	a = m.M
	q = S
	i = Q
	l = R
	goto a
s:
	aO = m.G1
	b3 = m.G0
	r = b3 - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(r))) = aO + 205095
	b4 = m.G2
	aP = 8
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = base.I64_extend_i32_u(b4+aP)<<32 | base.I64_extend_i32_u(r)
	b5 = m.G1
	Fn217(m, b5+3861, r+aP, aO+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	b1 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	b2 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	Fn190(m, l, b1, b2)
	a = m.M
	U = 0
	goto l
}
func Fn2663(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bY, i, bZ, w, b0, S, T, A, B, az, q, b1, C, U, aA, V int32
	var aB, k, t, b2, D, h, aC, aD, W, aE, E, aF, aG, aH, aI, aJ int32
	var X, aK, Y, Z, r, aa, ab, ac, ad, aL, aM, ae, aN, af, x, ag int32
	var aO, aP, aQ, ah, aR, aS, F, ai, aT, aU, aV, aW, aX, aj, ak, al int32
	var am, an, ao, u, aY, G, H, aZ, a0, b3, a1, b4, I, a2, a3, a4 int32
	var J, K, a5, a6, b5, b6, a7, a8, a9, b7, b8, b9, ca, g, cb, j int32
	var ba, bb, bc, bd, be, ap, bf, bg, bh, bi, bj, bk, aq, bl, b, L int32
	var bm, bn, ar, N, cc, O, cd, bo, v, bp, bq, br, l, y, ce, z int32
	var cf, cg, ch, ci, cj, ck, cl, as, bs, bt, bu, bv, bw, bx, at, by int32
	var cm, bz, bA, au, n, av, cn, co, s, aw, bB, cp, bC, ax, cq, cr int32
	var cs, ct, cu, bD, bE, bF, cv, bG, bH, bI, bJ, ay, bK, cw, cx, bL int32
	var bM, bN, bO, bP, cy, cz, bQ, o, cA, cB, cC, cD, bR, p, cE, cF int32
	var P, cG, Q, cH, f, cI, cJ, cK, cL, cM, cN, cO, bS int32
	var cP, cQ, bT, cR, cS, c, d, e, bU, bV, R, bW, bX int64
	bY = m.G0
	i = bY - 48
	m.G0 = i
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	if bZ != 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w != 0 {
		goto j
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
b:
	m.G0 = i + 48
	return
j:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = w * 12
	T = m.Env.Malloc(m, S)
	a = m.M
	if T == 0 {
		goto k
	}
	A = b0
	B = 0
	az = w
l:
	if S == B {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if q != 0 {
		goto n
	}
	U = 1
c:
	aA = 12
	V = T + B
	*(*int32)(unsafe.Add(a, uint32(V))) = q
	*(*int32)(unsafe.Add(a, uint32(V+8))) = q
	*(*int32)(unsafe.Add(a, uint32(V+4))) = U
	aB = az + -1
	if aB != 0 {
		A = A + aA
		B = B + aA
		az = aB
		goto l
	}
m:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	t = k << 2
	if k != 0 {
		goto o
	}
	h = 4
d:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = w
	cP = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = cP
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(aC)
	if aC != 1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = i + 40
	if uint32(k) < 2 {
		goto a
	}
	if uint32(k) < 21 {
		goto q
	}
	Fn2638(m, h, k, i+44)
	a = m.M
a:
	g = m.Env.Malloc(m, int32(44))
	a = m.M
	if g == 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967297
	cQ = *(*int64)(unsafe.Add(a, uint32(i)+4))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cQ
	bT = *(*int64)(unsafe.Add(a, uint32(i)+12))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bT
	cR = *(*int64)(unsafe.Add(a, uint32(i)+20))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(i)+28))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = cS
	cb = *(*int32)(unsafe.Add(a, uint32(i)+36))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = cb
	if base.I32_wrap_i64(bT) == 0 {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+32))
	switch j {
	case 0:
		goto t
	case 1:
		aq = j
		goto e
	default:
	}
	ba = j + -1
	bb = 7
	bc = ba & bb
	if uint32(j+-2) < uint32(bb) {
		bg = 1
		goto u
	}
	bd = ba & -8
	be = 1
v:
	ap = be << 8
	bf = bd + -8
	if bf != 0 {
		bd = bf
		be = ap
		goto v
	}
	if bc == 0 {
		aq = ap
		goto e
	}
	bg = ap
u:
	bh = bc
	bi = bg
w:
	bj = bi << 1
	bk = bh + -1
	if bk != 0 {
		bh = bk
		bi = bj
		goto w
	}
	aq = bj
e:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bl + 1
	if bl < 0 {
		goto f
	}
	b = m.Env.Malloc(m, int32(768))
	a = m.M
	if b == 0 {
		goto x
	}
	c = 4
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	e = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	L = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if L == 0 {
		goto g
	}
	bm = 7
	bn = j & bm
	ar = *(*int32)(unsafe.Add(a, uint32(g)+28))
	N = 0
y:
	if N == ar {
		goto z
	}
	cc = *(*int32)(unsafe.Add(a, uint32(g)+24))
	O = *(*int32)(unsafe.Add(a, uint32(cc+N<<2)))
	if uint32(L) <= uint32(O) {
		goto A
	}
	cd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bo = cd + O*12
	v = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if uint32(v) < uint32(j) {
		goto B
	}
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if uint32(j+-1) < uint32(bm) {
		bu = 0
		bv = bp
		goto C
	}
	bq = j & -8
	br = 0
	l = bp
D:
	y = 2
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	z = 1
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l+z))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l+y))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l+4))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l+6))))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l+7))))
	as = (((br<<(uint(y)%32)+ce<<(uint(z)%32)+cf)<<(uint(y)%32)+cg<<(uint(z)%32)+ch)<<(uint(y)%32)+ci<<(uint(z)%32)+cj)<<(uint(y)%32) + ck<<(uint(z)%32) + cl
	bs = l + 8
	bt = bq + -8
	if bt != 0 {
		bq = bt
		br = as
		l = bs
		goto D
	}
	if bn == 0 {
		au = as
		goto E
	}
	bu = as
	bv = bs
C:
	bw = bn
	bx = bu
	at = bv
F:
	by = 1
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	bz = bx<<(uint(by)%32) + cm
	bA = bw + -1
	if bA != 0 {
		bw = bA
		bx = bz
		at = at + by
		goto F
	}
	au = bz
E:
	n = b + au&63*12
	av = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(n)))
	if av != cn {
		goto h
	}
	co = m.G0
	s = co - 16
	m.G0 = s
	aw = 4
	bB = *(*int32)(unsafe.Add(a, uint32(n)))
	cp = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bC = bB << 1
	if uint32(aw) < uint32(bC) {
		goto G
	}
	ax = aw
H:
	Fn2653(m, s+aw, bB, cp, ax, 4, 8)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if cq != 1 {
		goto I
	}
	cr = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn257(m, cr, cs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bS = m.G1
	Fn217(m, bS+68568, 63, bS+519028)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	P = 0
	cG = m.G1
	Q = cG + 519044
	cH = m.G0
	f = cH - 32
	m.G0 = f
	if uint32(v) < uint32(P) {
		goto J
	}
	if uint32(v) < uint32(j) {
		goto K
	}
	cI = m.G2
	R = base.I64_extend_i32_u(cI+32) << 32
	if uint32(P) <= uint32(j) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = R | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = R | base.I64_extend_i32_u(f+8)
	cJ = m.G1
	Fn217(m, cJ+1206, f+16, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cC = m.G1
	cD = m.G0
	bR = 32
	p = cD - bR
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = O
	cE = m.G2
	bV = base.I64_extend_i32_u(cE+bR) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bV | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bV | base.I64_extend_i32_u(p+12)
	cF = m.G1
	Fn217(m, cF+1375, p+16, cC+519060)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cy = m.G1
	cz = m.G0
	bQ = 32
	o = cz - bQ
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ar
	cA = m.G2
	bU = base.I64_extend_i32_u(cA+bQ) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bU | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bU | base.I64_extend_i32_u(o+12)
	cB = m.G1
	Fn217(m, cB+1375, o+16, cy+521156)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn194(m, 4, 768)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bP = m.G1
	Fn217(m, bP+68531, 75, bP+519012)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn2746(m, 44, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn194(m, 4, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn194(m, 1, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn194(m, 4, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b1 = *(*int32)(unsafe.Add(a, uint32(A+4)))
	C = m.Env.Malloc(m, q)
	a = m.M
	if C == 0 {
		goto N
	}
	if q == 0 {
		U = C
		goto c
	}
	base.MemoryCopy(m, C, b1, q)
	U = C
	goto c
o:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = m.Env.Malloc(m, t)
	a = m.M
	if D == 0 {
		goto M
	}
	if t == 0 {
		h = D
		goto d
	}
	base.MemoryCopy(m, D, b2, t)
	h = D
	goto d
q:
	aX = i + 40
	ak = h
	am = h + 4
	ao = 0
	aj = ak
	al = am
	an = ao
O:
	u = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	G = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if uint32(G) <= uint32(u) {
		goto P
	}
	H = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(G) <= uint32(H) {
		goto Q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	a0 = 12
	b3 = *(*int32)(unsafe.Add(a, uint32(aZ+H*a0)+8))
	a1 = u * a0
	b4 = *(*int32)(unsafe.Add(a, uint32(aZ+a1)+8))
	if uint32(b4) <= uint32(b3) {
		goto R
	}
	I = an
	a2 = H
S:
	a3 = h + I
	*(*int32)(unsafe.Add(a, uint32(a3+4))) = a2
	if I != 0 {
		goto T
	}
	a7 = h
U:
	*(*int32)(unsafe.Add(a, uint32(a7))) = u
R:
	a8 = 4
	a9 = al + a8
	if a9 != h+k<<2 {
		ak = al
		am = a9
		ao = an + a8
		aj = ak
		al = am
		an = ao
		goto O
	}
	goto a
p:
	if uint32(k) < 2 {
		goto a
	}
	if !(uint32(k) < 21) {
		Fn2645(m, h, k)
		a = m.M
		goto a
	}
	aD = h + 4
	if k&1 == 0 {
		goto V
	}
	X = aD
	aK = h
W:
	if t == 8 {
		goto a
	}
	Z = X + 4
	aa = X
	ac = aK
	Y = Z
	r = aa
	ab = ac
X:
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	aL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(aL) <= uint32(ad) {
		goto Y
	}
	ae = r
	af = aL
	ag = ab
	aM = ae
	aN = af
	x = ag
Z:
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	if x != h {
		goto aa
	}
	aQ = h
ab:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ad
Y:
	ah = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(aR) <= uint32(ah) {
		goto ac
	}
	aS = aR
	F = Y
ad:
	*(*int32)(unsafe.Add(a, uint32(F))) = aS
	ai = F + -4
	if ai != h {
		goto ae
	}
	aU = h
af:
	*(*int32)(unsafe.Add(a, uint32(aU))) = ah
ac:
	aV = 8
	aW = r + aV
	if aW != h+t {
		Z = Y + aV
		aa = aW
		ac = r + 4
		Y = Z
		r = aa
		ab = ac
		goto X
	}
	goto a
V:
	W = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(aE) <= uint32(W) {
		goto ag
	}
	E = 0
	aF = aE
ah:
	*(*int32)(unsafe.Add(a, uint32(h+E+4))) = aF
	if E != 0 {
		goto ai
	}
	aJ = h
aj:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = W
ag:
	X = h + 8
	aK = aD
	goto W
ak:
	aJ = aH + 4
	goto aj
ai:
	aG = E + -4
	aH = aG + h
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if uint32(W) < uint32(aI) {
		E = aG
		aF = aI
		goto ah
	}
	goto ak
al:
	aQ = x + 0
	goto ab
aa:
	aO = x + -4
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if uint32(ad) < uint32(aP) {
		ae = x
		af = aP
		ag = aO
		aM = ae
		aN = af
		x = ag
		goto Z
	}
	goto al
am:
	aU = ai
	goto af
ae:
	aT = *(*int32)(unsafe.Add(a, uint32(F+-8)))
	if uint32(ah) < uint32(aT) {
		aS = aT
		F = ai
		goto ad
	}
	goto am
an:
	ca = m.G1
	Fn234(m, K, J, ca+518804)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	b9 = m.G1
	Fn234(m, u, J, b9+518788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	b8 = m.G1
	Fn234(m, H, G, b8+518804)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	b7 = m.G1
	Fn234(m, u, G, b7+518788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	a7 = h + a5 + 4
	goto U
T:
	a4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	J = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if uint32(J) <= uint32(u) {
		goto ao
	}
	K = *(*int32)(unsafe.Add(a, uint32(a3+-4)))
	if uint32(J) <= uint32(K) {
		goto an
	}
	a5 = I + -4
	a6 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(a6+K*12)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(a6+a1)+8))
	if uint32(b5) < uint32(b6) {
		I = a5
		a2 = K
		goto S
	}
	goto ap
g:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+38)))
	if cv == 1 {
		goto aq
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bG + 1
	if bG < 0 {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bH + -1
	if bH != 1 {
		goto ar
	}
	Fn2668(m, g)
	a = m.M
ar:
	bI = -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ + bI
	if bJ != 1 {
		goto as
	}
	Fn2668(m, g)
	a = m.M
as:
	ay = 0
at:
	bK = b + ay
	cw = *(*int32)(unsafe.Add(a, uint32(bK)))
	if cw == 0 {
		goto au
	}
	cx = *(*int32)(unsafe.Add(a, uint32(bK+4)))
	m.Env.Free(m, cx)
	a = m.M
au:
	bL = ay + 12
	if bL != 768 {
		ay = bL
		goto at
	}
	m.Env.Free(m, b)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bM + -1
	if bM != 1 {
		goto b
	}
	Fn2668(m, g)
	a = m.M
	goto b
h:
	cu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bD = cu + av<<3
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(bD))) = au
	bE = 1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = av + bE
	bF = N + bE
	if bF != L {
		N = bF
		goto y
	}
	goto g
G:
	ax = bC
	goto H
I:
	ct = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ct
	m.G0 = s + 16
	goto h
aq:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bN
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bN
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	bO = 64
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = bO
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = R | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = R | base.I64_extend_i32_u(f+8)
	cO = m.G1
	Fn217(m, cO+1881, f+16, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	cM = m.G2
	bX = base.I64_extend_i32_u(cM+32) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bX | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bX | base.I64_extend_i32_u(f+8)
	cN = m.G1
	Fn217(m, cN+1881, f+16, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	cK = m.G2
	bW = base.I64_extend_i32_u(cK+32) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bW | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bW | base.I64_extend_i32_u(f+8)
	cL = m.G1
	Fn217(m, cL+1824, f+16, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2897(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var cp, b, cq, aO, cr, aP, aQ, cs, aR, F, W, aS, X, ct, n, Y int32
	var aT, cu, aU, Z, cv, cw, cx, cy, cz, cA, aa, aV, cB, cC, cD, G int32
	var y, cE, cF, cG, o, ab, aW, cH, aX, ac, cI, cJ, cK, cL, ad, aY int32
	var z, H, aZ, a0, I, a1, cM, a2, a3, cN, cO, p, ae, a4, cP, a5 int32
	var af, cQ, cR, cS, cT, cU, cV, cW, q, ag, a6, cX, a7, ah, cY, cZ int32
	var c0, c1, c2, a8, a9, c3, ai, aj, ak, ba, al, c4, r, am, bb, c5 int32
	var bc, an, c6, c7, c8, c9, da, db, ao, bd, ap, dc, s, aq, be, dd int32
	var bf, ar, de, df, dg, dh, di, dj, dk, h, as, J, d, c, bg, bh int32
	var bi, K, bj, L, bk, bl, bm, bn, bo, dl, dm, D, E, bp, t, dn int32
	var do, dp, u, at, bq, dq, br, au, dr, ds, dt, du, av, bs, dv, dw int32
	var v, aw, bt, dx, bu, ax, dy, dz, dA, dB, dC, bv, A, bw, bx, ay int32
	var az, aA, by, bz, bA, bB, bC, N, bD, bE, O, dD, bF, dE, i, dF int32
	var aB, bG, dG, P, Q, dH, bH, f, bI, dI, bJ, bK, bL, bM, dJ, bN int32
	var dK, bO, dL, j, dM, aC, aD, dN, aE, bP, aF, e, bQ, bR, bS, bT int32
	var bU, bV, R, dO, bW, dP, k, dQ, aG, B, C, bX, dR, S, T, dS int32
	var bY, g, bZ, b0, b1, b2, b3, b4, b5, dT, b6, b7, dU, l, dV, aH int32
	var b8, w, U, b9, ca, cb, aI, cc, V, cd, dW, ce, cf, aJ, dX, dY int32
	var x, aK, cg, dZ, ch, aL, d0, d1, d2, d3, d4, ci, cj, ck, cl, d5 int32
	var cm, d6, d7 int32
	var d8, d9, ea, eb, aM, cn, ec, ed, aN, co, ee, ef, eg, eh, ei, ej int64
	var ek, el, em, en, eo, ep, eq, er, es, et, eu int64
	cp = m.G0
	b = cp - 16
	m.G0 = b
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	switch cq {
	default:
	case 1:
		goto z
	case 2:
		goto A
	}
	aO = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cr
	d8 = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b))) = d8
	if base.B2i32(l2 == 0) == 0 {
		goto B
	}
	h = 0
	as = 1
	J = 4
C:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c == h {
		goto D
	}
	bp = base.B2i32(uint32(h) < uint32(c)) - base.B2i32(uint32(c) < uint32(h))
E:
	switch bp & 255 {
	case 0:
		goto d
	case 1:
		goto F
	default:
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	ee = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ee
	if uint32(t) < 2 {
		goto G
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aF = t
	e = dn
l:
	bQ = base.I32_wrap_i64(l2)
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ - bR
	bS = base.I32_wrap_i64(int64(uint64(l2) >> 32))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bU = bS - bT
	bV = base.B2i32(uint32(bQ) < uint32(bR))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bU - bV
	if uint32(bS) < uint32(bT) {
		goto m
	}
	if uint32(bU) < uint32(bV) {
		goto m
	}
	R = 8
H:
	if aF<<2 == R {
		goto I
	}
	dO = *(*int32)(unsafe.Add(a, uint32(e+R)))
	if dO == 0 {
		R = R + 4
		goto H
	}
m:
	bW = m.G1
	dP = m.G0
	k = dP - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 105
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bW + 203402
	dQ = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(dQ)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = bW + 524668
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn2771(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 16
	return
e:
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d6 == 0 {
		goto c
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.Env.Free(m, d7)
	a = m.M
	goto c
b:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(b)))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cl == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(l0))) = ck
	d5 = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(d5)
	goto c
h:
	b9 = *(*int32)(unsafe.Add(a, uint32(w)))
	ca = b9 + G
	*(*int32)(unsafe.Add(a, uint32(w))) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aI = cb + base.I32_wrap_i64(int64(uint64(l2)>>32))
	cc = aI + base.B2i32(uint32(ca) < uint32(b9))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = cc
	if uint32(aI) < uint32(cb) {
		goto K
	}
	if uint32(aI) <= uint32(cc) {
		goto b
	}
K:
	if U == 2 {
		goto L
	}
	V = w + 8
	cd = U<<2 + -8
M:
	dW = *(*int32)(unsafe.Add(a, uint32(V)))
	ce = dW + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = ce
	if ce != 0 {
		goto b
	}
	cf = cd + -4
	if cf != 0 {
		V = V + 4
		cd = cf
		goto M
	}
L:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(b)))
	if aJ != dX {
		goto n
	}
	dY = m.G0
	x = dY - 16
	m.G0 = x
	aK = 4
	cg = *(*int32)(unsafe.Add(a, uint32(b)))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ch = cg << 1
	if uint32(aK) < uint32(ch) {
		goto N
	}
	aL = aK
O:
	Fn2992(m, x+aK, cg, dZ, aL)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if d0 != 1 {
		goto P
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn257(m, d1, d2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = 0
	b8 = 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b8
	w = aH
	U = b8
	goto h
Q:
	dj = *(*int32)(unsafe.Add(a, uint32(b)))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = ap
	as = base.B2i32(dj == 0)
	J = dk
	goto C
R:
	dc = m.G0
	s = dc - 16
	m.G0 = s
	aq = 4
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bf = be << 1
	if uint32(aq) < uint32(bf) {
		goto S
	}
	ar = aq
T:
	Fn2992(m, s+aq, be, dd, ar)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if de != 1 {
		goto U
	}
	df = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn257(m, df, dg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ai = 0
	aj = ai
	ak = ai
	ba = 4
	al = ai
	aN = l2
V:
	if aj != al {
		ao = ba
		bd = al
		goto p
	}
	c4 = m.G0
	r = c4 - 16
	m.G0 = r
	am = 4
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bc = bb << 1
	if uint32(am) < uint32(bc) {
		goto W
	}
	an = am
X:
	Fn2992(m, r+am, bb, c5, an)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if c6 != 1 {
		goto Y
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn257(m, c7, c8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cD
	ed = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ed
	G = base.I32_wrap_i64(l2)
	if uint64(l2) < 4294967296 {
		goto Z
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(y) < 2 {
		goto aa
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = cE
	U = y
	goto h
z:
	if l2 == 0 {
		aP = m.G1
		d9 = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[82])))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d9
		ea = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[83])))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ea
		goto e
	}
	aQ = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cs
	eb = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b))) = eb
	aR = 0
	aM = l2
	F = 1
	W = aR
	aS = 4
	X = aR
ab:
	if F+-1 != X {
		aa = aS
		aV = X
		goto q
	}
	ct = m.G0
	n = ct - 16
	m.G0 = n
	Y = 4
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aU = aT << 1
	if uint32(Y) < uint32(aU) {
		goto ac
	}
	Z = Y
ad:
	Fn2992(m, n+Y, aT, cu, Z)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if cv != 1 {
		goto ae
	}
	cw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn257(m, cw, cx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cB
	ec = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ec
	cC = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(cC)
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(aa+W))) = base.I32_wrap_i64(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	cn = int64(uint64(aM) >> 32)
	if base.B2i32(cn == 0) == 0 {
		aM = cn
		F = F + 1
		W = W + 4
		aS = aa
		X = aV
		goto ab
	}
	goto af
ag:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = cz
	aV = cA
	goto q
ac:
	Z = aU
	goto ad
ae:
	cy = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cy
	m.G0 = n + 16
	goto ag
ah:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if c3 == 1 {
		goto R
	}
	aH = ad
	goto o
Z:
	if G == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z == 0 {
		goto ai
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	a0 = aZ + G
	*(*int32)(unsafe.Add(a, uint32(H))) = a0
	if uint32(aZ) <= uint32(a0) {
		goto b
	}
	if z == 1 {
		goto r
	}
	I = H + 4
	a1 = z<<2 + -4
aj:
	cM = *(*int32)(unsafe.Add(a, uint32(I)))
	a2 = cM + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = a2
	if a2 != 0 {
		goto b
	}
	a3 = a1 + -4
	if a3 == 0 {
		goto r
	}
	I = I + 4
	a1 = a3
	goto aj
aa:
	cF = *(*int32)(unsafe.Add(a, uint32(b)))
	if y != cF {
		goto s
	}
	cG = m.G0
	o = cG - 16
	m.G0 = o
	ab = 4
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aX = aW << 1
	if uint32(ab) < uint32(aX) {
		goto ak
	}
	ac = ab
al:
	Fn2992(m, o+ab, aW, cH, ac)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if cI != 1 {
		goto am
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn257(m, cJ, cK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(ad+y<<2))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y + 1
	if y == aY {
		goto ah
	}
	w = ad
	U = 2
	goto h
ak:
	ac = aX
	goto al
am:
	cL = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cL
	m.G0 = o + 16
	goto s
r:
	cV = *(*int32)(unsafe.Add(a, uint32(b)))
	if z != cV {
		a8 = H
		goto t
	}
	cW = m.G0
	q = cW - 16
	m.G0 = q
	ag = 4
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a7 = a6 << 1
	if uint32(ag) < uint32(a7) {
		goto an
	}
	ah = ag
ao:
	Fn2992(m, q+ag, a6, cX, ah)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if cY != 1 {
		goto ap
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn257(m, cZ, c0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	cN = *(*int32)(unsafe.Add(a, uint32(b)))
	if cN != 0 {
		goto u
	}
	cO = m.G0
	p = cO - 16
	m.G0 = p
	ae = 4
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a5 = a4 << 1
	if uint32(ae) < uint32(a5) {
		goto aq
	}
	af = ae
ar:
	Fn2992(m, p+ae, a4, cP, af)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if cQ != 1 {
		goto as
	}
	cR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn257(m, cR, cS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(cU))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto b
aq:
	af = a5
	goto ar
as:
	cT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cT
	m.G0 = p + 16
	goto u
t:
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(a8+z<<2))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z + a9
	goto b
at:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a8 = c2
	goto t
an:
	ah = a7
	goto ao
ap:
	c1 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c1
	m.G0 = q + 16
	goto at
p:
	*(*int32)(unsafe.Add(a, uint32(ao+ak))) = base.I32_wrap_i64(aN)
	ap = aj + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	co = int64(uint64(aN) >> 32)
	if co == 0 {
		goto Q
	}
	aj = ap
	ak = ak + 4
	ba = ao
	al = bd
	aN = co
	goto V
au:
	da = *(*int32)(unsafe.Add(a, uint32(b)+4))
	db = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = da
	bd = db
	goto p
W:
	an = bc
	goto X
Y:
	c9 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c9
	m.G0 = r + 16
	goto au
av:
	di = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aH = di
	goto o
S:
	ar = bf
	goto T
U:
	dh = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dh
	m.G0 = s + 16
	goto av
a:
	if as != 0 {
		goto c
	}
	m.Env.Free(m, J)
	a = m.M
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = 0
	bP = 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bP
	aF = bP
	e = aE
	goto l
F:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l2
	bw = 2
	if uint32(c) < uint32(bw) {
		goto aw
	}
	bx = bw
ax:
	ay = bx << 2
	if c == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d))) = az - aA
	if c == 1 {
		goto ay
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bA = by - bz
	bB = base.B2i32(uint32(az) < uint32(aA))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bA - bB
	if uint32(by) < uint32(bz) {
		goto az
	}
	if uint32(bB) <= uint32(bA) {
		goto f
	}
az:
	if uint32(c) < 3 {
		goto g
	}
	bC = c<<2 - ay
	N = d + ay
aA:
	bD = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bD + -1
	if bD != 0 {
		goto f
	}
	bE = bC + -4
	if bE == 0 {
		goto g
	}
	bC = bE
	N = N + 4
	goto aA
d:
	bv = m.G1
	ef = *(*int64)(unsafe.Add(a, uint32(bv)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(bv)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eg
	if as != 0 {
		goto e
	}
	m.Env.Free(m, J)
	a = m.M
	goto e
D:
	if h == 0 {
		goto d
	}
	bg = h << 2
	bh = -4
	bi = bg + bh
	K = d + bi
	bj = *(*int32)(unsafe.Add(a, uint32(K)))
	L = J + bg
	bk = *(*int32)(unsafe.Add(a, uint32(L+bh)))
	if bj != bk {
		D = bj
		E = bk
		goto i
	}
	if bi == 0 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(K+-4)))
	bm = *(*int32)(unsafe.Add(a, uint32(L+-8)))
	if bl != bm {
		D = bl
		E = bm
		goto i
	}
	if h == 2 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(K+-8)))
	bo = *(*int32)(unsafe.Add(a, uint32(L+-12)))
	if bn != bo {
		D = bn
		E = bo
		goto i
	}
	if h == 3 {
		goto d
	}
	dl = *(*int32)(unsafe.Add(a, uint32(L+-16)))
	dm = *(*int32)(unsafe.Add(a, uint32(K+-12)))
	D = dm
	E = dl
i:
	bp = base.B2i32(uint32(E) < uint32(D)) - base.B2i32(uint32(D) < uint32(E))
	goto E
G:
	do = *(*int32)(unsafe.Add(a, uint32(b)))
	if t != do {
		goto w
	}
	dp = m.G0
	u = dp - 16
	m.G0 = u
	at = 4
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	br = bq << 1
	if uint32(at) < uint32(br) {
		goto aB
	}
	au = at
aC:
	Fn2992(m, u+at, bq, dq, au)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if dr != 1 {
		goto aD
	}
	ds = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn257(m, ds, dt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(av+t<<2))) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t + 1
	if t == bs {
		goto aE
	}
	aF = 2
	e = av
	goto l
aB:
	au = br
	goto aC
aD:
	du = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = du
	m.G0 = u + 16
	goto w
aE:
	dv = *(*int32)(unsafe.Add(a, uint32(b)))
	if dv != 1 {
		aE = av
		goto v
	}
	dw = m.G0
	v = dw - 16
	m.G0 = v
	aw = 4
	bt = *(*int32)(unsafe.Add(a, uint32(b)))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bu = bt << 1
	if uint32(aw) < uint32(bu) {
		goto aF
	}
	ax = aw
aG:
	Fn2992(m, v+aw, bt, dx, ax)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if dy != 1 {
		goto aH
	}
	dz = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn257(m, dz, dA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = dC
	goto v
aF:
	ax = bu
	goto aG
aH:
	dB = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dB
	m.G0 = v + 16
	goto aI
aw:
	bx = c
	goto ax
aJ:
	aB = 0
	if c == aB {
		f = aB
		goto j
	}
	bG = c << 2
	dG = *(*int32)(unsafe.Add(a, uint32(d+bG+-4)))
	if dG == 0 {
		goto aK
	}
	f = c
j:
	if uint32(f) < uint32(int32(uint32(A)>>2)) {
		goto aL
	}
	if f == 0 {
		goto aM
	}
	aC = d
	aD = A
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0))) = aD
	dN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(dN)
	goto a
g:
	bF = m.G1
	dE = m.G0
	i = dE - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 105
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bF + 203402
	dF = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(dF)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = bF + 524652
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn2771(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	O = ay
aN:
	if O == 8 {
		goto aJ
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b+O)))
	if dD == 0 {
		O = O + 4
		goto aN
	}
	goto g
ay:
	if uint32(az) < uint32(aA) {
		goto g
	}
	goto f
aK:
	P = bG
	Q = c & 1073741823
aO:
	if P == 0 {
		f = aB
		goto j
	}
	dH = *(*int32)(unsafe.Add(a, uint32(d+-4+P)))
	if dH == 0 {
		P = P + -4
		Q = Q + -1
		goto aO
	}
	if uint32(Q) < uint32(c) {
		goto aP
	}
	bH = c
aQ:
	f = bH
	goto j
aP:
	bH = Q
	goto aQ
aR:
	bO = m.G1
	dL = m.G0
	j = dL - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bO + 207800
	dM = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(dM)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = bO + 530584
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn2771(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	bN = m.G1
	el = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = el
	em = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = em
	if A == 0 {
		goto aS
	}
	m.Env.Free(m, d)
	a = m.M
aS:
	dK = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(dK)
	goto a
aL:
	if uint32(A) < uint32(f) {
		goto aR
	}
	if A == 0 {
		goto aT
	}
	if f != 0 {
		goto aU
	}
	m.Env.Free(m, d)
	a = m.M
	bI = m.G1
	eh = *(*int64)(unsafe.Add(a, uint32(bI)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(bI)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ei
	dI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(dI)
	goto a
aT:
	if f != 0 {
		aC = d
		aD = 0
		goto x
	}
	bM = m.G1
	ej = *(*int64)(unsafe.Add(a, uint32(bM)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(bM)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ek
	dJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(dJ)
	goto a
aU:
	bJ = 2
	bK = f << (uint(bJ) % 32)
	bL = Fn2764(m, d, A<<(uint(bJ)%32), 4, bK)
	a = m.M
	if bL != 0 {
		aC = bL
		aD = f
		goto x
	}
	Fn194(m, 4, bK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aG = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C == aG {
		g = aG
		goto k
	}
	bX = C << 2
	dR = *(*int32)(unsafe.Add(a, uint32(e+bX+-4)))
	if dR == 0 {
		goto aV
	}
	g = C
k:
	if uint32(g) < uint32(int32(uint32(B)>>2)) {
		goto aW
	}
	if g != 0 {
		b4 = e
		b5 = B
		goto y
	}
	bZ = m.G1
	en = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eo
	if B == 0 {
		goto a
	}
	m.Env.Free(m, e)
	a = m.M
	goto a
aV:
	S = bX
	T = C & 1073741823
aX:
	if S == 0 {
		g = aG
		goto k
	}
	dS = *(*int32)(unsafe.Add(a, uint32(e+-4+S)))
	if dS == 0 {
		S = S + -4
		T = T + -1
		goto aX
	}
	if uint32(T) < uint32(C) {
		goto aY
	}
	bY = C
aZ:
	g = bY
	goto k
aY:
	bY = T
	goto aZ
a0:
	b7 = m.G1
	dU = m.G0
	l = dU - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b7 + 207800
	dV = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(dV)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = b7 + 530584
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn2771(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	b6 = m.G1
	er = *(*int64)(unsafe.Add(a, uint32(b6)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b6)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = es
	goto a
a2:
	Fn194(m, 4, b2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(l0))) = b5
	dT = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(dT)
	goto a
aW:
	if uint32(B) < uint32(g) {
		goto a0
	}
	if B == 0 {
		goto a1
	}
	if g == 0 {
		m.Env.Free(m, e)
		a = m.M
		b0 = m.G1
		ep = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[82])))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ep
		eq = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[83])))
		*(*int64)(unsafe.Add(a, uint32(l0))) = eq
		goto a
	}
	b1 = 2
	b2 = g << (uint(b1) % 32)
	b3 = Fn2764(m, e, B<<(uint(b1)%32), 4, b2)
	a = m.M
	if b3 == 0 {
		goto a2
	}
	b4 = b3
	b5 = g
	goto y
n:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ci = 1
	*(*int32)(unsafe.Add(a, uint32(d4+aJ<<2))) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ + ci
	goto b
N:
	aL = ch
	goto O
P:
	d3 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d3
	m.G0 = x + 16
	goto n
J:
	cm = m.G1
	et = *(*int64)(unsafe.Add(a, uint32(cm)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(cm)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eu
	if ck == 0 {
		goto c
	}
	m.Env.Free(m, cj)
	a = m.M
	goto c
}
func Fn3205(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aQ, cB, b, cC, B, P, aR, cD, p, cE, ab, Q, cF, bs, aS, cG int32
	var bt, cH, bu, cI, ac, cJ, ad, cK, e, aT, bv, y, cL, ae, aU, cM int32
	var cN, af, aV, ag, n, ah, bw, C, bx, D, by, aW, cO, bz, cP, cQ int32
	var bA, bB, aX, bC, aY, q, aZ, cR, bD, cS, ai, cT, cU, bE, z, cV int32
	var aj, a0, bF, j, r, cW, cX, cY, ak, a1, h, c, f, al, cZ, k int32
	var am, E, an, ao, ap, aq, ar, as, R, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm int32
	var dn, do, F, S, a2, dp, s, dq, at, T, dr, bG, a3, ds, bH, dt int32
	var bI, du, au, dv, bJ, G, bK, H, bL, a4, dw, bM, dx, dy, bN, bO int32
	var a5, bP, a6, t, a7, dz, bQ, dA, av, dB, dC, dD, dE, dF, dG, dH int32
	var dI, aw, a8, bR, bS, bT, a9, dJ, I, U, ba, dK, u, dL, ax, V int32
	var dM, bU, bb, dN, bV, dO, bW, dP, ay, dQ, A, bX, bY, bZ, dR, dS int32
	var dT, dU, dV, bc, b0, bd, i, d, g, az, dW, l, aA, J, aB, aC int32
	var aD, aE, aF, aG, W, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int32
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, b1, b2, b3, b4 int32
	var b5, aH, aI, aJ, be, aK, aL, ek, el, K, X, bf, em, v, en, aM int32
	var Y, eo, b6, bg, ep, b7, eq, b8, er, aN, es, et, eu, ev, b9, ca int32
	var ew, ex, ey, ez, cb, eA, L, Z, bh, eB, w, eC, aO, aa, eD, cc int32
	var bi, eE, cd, eF, ce, eG, aP, eH, N, cf, O, cg, bj, eI, ch, eJ int32
	var eK, ci, cj, bk, ck, bl, x, bm, eL, eM, eN, bn, eO, eP, eQ, o int32
	var eR, eS, bo, eT, eU, bp, bq, eV, eW, eX, br, cl, cm int32
	var eY, cn, eZ, e0, e1, co, e2, e3, e4, e5, e6, e7, e8, e9, fa, cp int64
	var cq, cr, cs, ct, cu, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl int64
	var fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB int64
	var fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR int64
	var fS, fT, cv, cw, cx, cy, cz, cA, fU, fV, fW, fX, fY, fZ, f0, f1 int64
	var f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh int64
	var gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy int64
	var gz, gA, gB, gC, gD, gE, gF, gG, gH, gI int64
	aQ = 0
	cB = m.G0
	b = cB - 352
	m.G0 = b
	cC = m.G0
	B = cC - 16
	m.G0 = B
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(cD)+80))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = p
	if p == aQ {
		goto k
	}
	if uint32(p) < uint32(P) {
		goto Q
	}
	if p == P {
		goto k
	}
R:
	cJ = m.G1
	Fn258(m, aR, P, p, P, cJ+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = b + 352
	return
c:
	Fn3206(m, b+16)
	a = m.M
	if af == 0 {
		goto S
	}
	br = aV
	cl = af
T:
	Fn3206(m, br)
	a = m.M
	cm = cl + -1
	if cm != 0 {
		br = br + 8
		cl = cm
		goto T
	}
S:
	m.Env.Free(m, aV)
	a = m.M
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	goto c
U:
	gC = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gI
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b4
	goto B
C:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if eW == 0 {
		goto c
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b)+144))
	m.Env.Free(m, eX)
	a = m.M
	goto c
D:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eV == -1 {
		goto c
	}
	goto C
l:
	if bq == 0 {
		goto c
	}
	if bp == -1 {
		goto c
	}
	goto C
m:
	ek = *(*int32)(unsafe.Add(a, uint32(e)))
	if ek == j {
		goto E
	}
	el = m.G0
	K = el - 16
	m.G0 = K
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	em = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(em)+80))
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = v
	if v == 0 {
		goto n
	}
	if uint32(v) < uint32(X) {
		goto V
	}
	if v == X {
		goto n
	}
W:
	es = m.G1
	Fn258(m, bf, X, v, X, es+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	b3 = -1
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if A != b3 {
		goto U
	}
	b5 = 0
	aH = b4
	aI = b5
	aJ = b3
	be = 1
	aK = b5
	aL = aQ
	goto m
o:
	i = b + 224
	Fn3791(m, i, l1)
	a = m.M
	d = b + 48
	g = b + 296
	az = b + 324
	dW = m.G0
	l = dW - 64
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if aA == -1 {
		goto Y
	}
	J = b + 264
	aB = b + 252
	aC = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	W = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(g)))
	if aA != dX {
		goto a
	}
	switch aA + -13 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	case 4:
		goto ab
	case 10:
		goto ac
	}
f:
	eh = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = eh
	fT = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(l)+28)) = fT
	cv = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+56)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(l))) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(az)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(az)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = cA
	ei = *(*int32)(unsafe.Add(a, uint32(az)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = ei
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = cx
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = cw
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = cv
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cA
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cz
	*(*int64)(unsafe.Add(a, uint32(d))) = cy
	fU = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fV
F:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if b2 == -1 {
		goto ad
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ge
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(l0))) = b2
	bp = A
	bq = bX
	goto l
ae:
	fM = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fS
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(l0))) = bT
	goto c
af:
	Fn194(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn194(m, 1, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn194(m, 1, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn194(m, 1, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	b0 = m.G1
	Fn217(m, b0+211946, 73, b0+535948)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	if ac != 123 {
		goto aj
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	eY = *(*int64)(unsafe.Add(a, uint32(ad)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = eY
	cK = *(*int32)(unsafe.Add(a, uint32(ad)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cK
	e = ad + 80
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aT != 0 {
		goto al
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bv
	cn = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bv
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y != 0 {
		goto am
	}
	aU = 1
G:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = e1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aU
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = 27
	cM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cM == 0 {
		goto e
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m.Env.Free(m, cN)
	a = m.M
	goto e
k:
	if p == P {
		goto an
	}
	ab = aR + p
	Q = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	if Q <= -1 {
		goto ao
	}
	ac = Q & 255
p:
	m.G0 = B + 16
	goto ak
Q:
	cE = int32(*(*int8)(unsafe.Add(a, uint32(aR+p))))
	if cE < -64 {
		goto R
	}
	goto k
ap:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+3)))
	ac = bt<<6 | cI&63 | aS<<18&1835008
	goto p
an:
	cH = m.G2
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = base.I64_extend_i32_u(cH+32)<<32 | base.I64_extend_i32_u(B+4)
	bu = m.G1
	Fn217(m, bu+1099, B+8, bu+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	bs = cF & 63
	aS = Q & 31
	if !(4294967263 < uint32(Q)) {
		ac = aS<<6 | bs
		goto p
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+2)))
	bt = bs<<6 | cG&63
	if 4294967280 <= uint32(Q) {
		goto ap
	}
	ac = bt | aS<<12
	goto p
al:
	af = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = af
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ag = aV + af<<3
	n = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	if uint32(ah) < 2 {
		goto aq
	}
	bw = 0
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(C)+80))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bx == D {
		ai = bw
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(C)+88))
	aW = *(*int32)(unsafe.Add(a, uint32(C)+84))
	cO = Fn3196(m, l1)
	a = m.M
	if cO != 10 {
		goto ar
	}
	if aW == -1 {
		goto as
	}
	bz = 1
	bA = bz
	bB = aW + bz
at:
	aX = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(aX) {
		goto au
	}
	aY = 1
H:
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = bA
	*(*int32)(unsafe.Add(a, uint32(C)+84)) = bB
	q = aY + bx
	*(*int32)(unsafe.Add(a, uint32(C)+80)) = q
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q == 0 {
		goto q
	}
	if uint32(q) < uint32(D) {
		goto av
	}
	if q == D {
		goto q
	}
aw:
	cT = m.G1
	Fn258(m, aZ, D, q, D, cT+535100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = m.Env.Malloc(m, y)
	a = m.M
	if ae == 0 {
		goto ai
	}
	if y == 0 {
		aU = ae
		goto G
	}
	base.MemoryCopy(m, ae, cL, y)
	aU = ae
	goto G
ax:
	h = b + 224
	Fn3791(m, h, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 25
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 5
	c = b + 112
	f = b + 296
	al = b + 324
	cZ = m.G0
	k = cZ - 64
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if am == -1 {
		goto ay
	}
	E = b + 264
	an = b + 252
	ao = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+12))
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	R = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if am != c0 {
		goto b
	}
	switch am + -13 {
	case 0:
		goto az
	case 1:
		goto aA
	default:
	case 4:
		goto aB
	case 10:
		goto aC
	}
h:
	dk = *(*int32)(unsafe.Add(a, uint32(an)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = dk
	fa = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = fa
	cp = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(k))) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(al)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = cu
	dl = *(*int32)(unsafe.Add(a, uint32(al)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = dl
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cr
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cq
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cp
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cu
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ct
	*(*int64)(unsafe.Add(a, uint32(c))) = cs
	fb = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fc
I:
	dn = *(*int32)(unsafe.Add(a, uint32(e)))
	if dn == j {
		goto aD
	}
	do = m.G0
	F = do - 16
	m.G0 = F
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(dp)+80))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = s
	if s == 0 {
		goto r
	}
	if uint32(s) < uint32(S) {
		goto aE
	}
	if s == S {
		goto r
	}
aF:
	dv = m.G1
	Fn258(m, a2, S, s, S, dv+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e5
	cW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cX
	e6 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = e6
	if r != 0 {
		goto aG
	}
	a1 = 1
K:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = e9
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = 26
	goto c
aH:
	Fn3195(m, l1)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bF != j {
		goto ax
	}
	r = bF
	goto J
aq:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bE
	co = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bE
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z != 0 {
		goto aI
	}
	a0 = 1
L:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = e4
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = 27
	goto c
aJ:
	if ai != 0 {
		goto aH
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = cU
	goto J
g:
	goto aJ
as:
	cQ = m.G1
	Fn247(m, cQ+535084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	if by != -1 {
		bA = by + 1
		bB = aW
		goto at
	}
	cP = m.G1
	Fn247(m, cP+535116)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	if !(2048 <= uint32(aX)) {
		aY = 2
		goto H
	}
	if uint32(aX) < 65536 {
		goto aK
	}
	bC = 4
aL:
	aY = bC
	goto H
aK:
	bC = 3
	goto aL
q:
	if q == D {
		ai = bw
		goto g
	}
	bD = 1
	cS = int32(*(*int8)(unsafe.Add(a, uint32(aZ+q))))
	if -1 < cS {
		ai = bD
		goto g
	}
	ai = bD
	goto g
av:
	cR = int32(*(*int8)(unsafe.Add(a, uint32(aZ+q))))
	if cR < -64 {
		goto aw
	}
	goto q
aI:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = m.Env.Malloc(m, z)
	a = m.M
	if aj == 0 {
		goto ah
	}
	if z == 0 {
		a0 = aj
		goto L
	}
	base.MemoryCopy(m, aj, cV, z)
	a0 = aj
	goto L
aG:
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = m.Env.Malloc(m, r)
	a = m.M
	if ak == 0 {
		goto ag
	}
	if r == 0 {
		a1 = ak
		goto K
	}
	base.MemoryCopy(m, ak, cY, r)
	a1 = ak
	goto K
b:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	fl = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = fl
	dm = *(*int32)(unsafe.Add(a, uint32(an)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dm
	fm = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fo
	goto I
ay:
	fd = *(*int64)(unsafe.Add(a, uint32(h)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(h)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c))) = fk
	goto I
aC:
	dj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if R != dj {
		goto b
	}
	goto h
aB:
	dd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if R != dd {
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if as != de {
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ar != df {
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aq != dg {
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ap != dh {
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ao == di {
		goto h
	}
	goto b
aA:
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if R != c7 {
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if as != c8 {
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ar != c9 {
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aq != da {
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ap != db {
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ao != dc {
		goto b
	}
	goto h
az:
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if R != c1 {
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if as != c2 {
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ar != c3 {
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aq != c4 {
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ap != c5 {
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ao != c6 {
		goto b
	}
	goto h
aM:
	dJ = m.G0
	I = dJ - 16
	m.G0 = I
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(dK)+80))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = u
	if u == 0 {
		goto s
	}
	if uint32(u) < uint32(U) {
		goto aN
	}
	if u == U {
		goto s
	}
aO:
	dQ = m.G1
	Fn258(m, ba, U, u, U, dQ+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	bR = -1
	bS = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bT != bR {
		goto ae
	}
	a9 = 0
	aH = bS
	aI = a9
	aJ = bR
	be = a9
	aK = a9
	aL = aQ
	goto m
aD:
	fu = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fu
	dG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dH
	fv = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = fv
	if j != 0 {
		goto aQ
	}
	a8 = 1
M:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = fy
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a8
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = 26
	goto D
aR:
	if au != 44 {
		goto aP
	}
	bJ = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	bK = *(*int32)(unsafe.Add(a, uint32(G)+80))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bK == H {
		av = bJ
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(G)+88))
	a4 = *(*int32)(unsafe.Add(a, uint32(G)+84))
	dw = Fn3196(m, l1)
	a = m.M
	if dw != 10 {
		goto aS
	}
	if a4 == -1 {
		goto aT
	}
	bM = 1
	bN = bM
	bO = a4 + bM
aU:
	a5 = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(a5) {
		goto aV
	}
	a6 = 1
N:
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = bN
	*(*int32)(unsafe.Add(a, uint32(G)+84)) = bO
	t = a6 + bK
	*(*int32)(unsafe.Add(a, uint32(G)+80)) = t
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if t == 0 {
		goto t
	}
	if uint32(t) < uint32(H) {
		goto aW
	}
	if t == H {
		goto t
	}
aX:
	dB = m.G1
	Fn258(m, a7, H, t, H, dB+535100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if s == S {
		goto aY
	}
	at = a2 + s
	T = int32(*(*int8)(unsafe.Add(a, uint32(at))))
	if T <= -1 {
		goto aZ
	}
	au = T & 255
u:
	m.G0 = F + 16
	goto aR
aE:
	dq = int32(*(*int8)(unsafe.Add(a, uint32(a2+s))))
	if dq < -64 {
		goto aF
	}
	goto r
a0:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(at)+3)))
	au = bH<<6 | du&63 | a3<<18&1835008
	goto u
aY:
	dt = m.G2
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = base.I64_extend_i32_u(dt+32)<<32 | base.I64_extend_i32_u(F+4)
	bI = m.G1
	Fn217(m, bI+1099, F+8, bI+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(at)+1)))
	bG = dr & 63
	a3 = T & 31
	if !(4294967263 < uint32(T)) {
		au = a3<<6 | bG
		goto u
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(at)+2)))
	bH = bG<<6 | ds&63
	if 4294967280 <= uint32(T) {
		goto a0
	}
	au = bH | a3<<12
	goto u
O:
	fp = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fp
	dD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dE
	fq = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = fq
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn3776(m, l0+28, dF, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 26
	fr = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = ft
	goto D
a1:
	if av == 0 {
		goto O
	}
	Fn3195(m, l1)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(e)))
	if dC != j {
		goto aM
	}
	goto O
i:
	goto a1
aT:
	dy = m.G1
	Fn247(m, dy+535084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	if bL != -1 {
		bN = bL + 1
		bO = a4
		goto aU
	}
	dx = m.G1
	Fn247(m, dx+535116)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	if !(2048 <= uint32(a5)) {
		a6 = 2
		goto N
	}
	if uint32(a5) < 65536 {
		goto a2
	}
	bP = 4
a3:
	a6 = bP
	goto N
a2:
	bP = 3
	goto a3
t:
	if t == H {
		av = bJ
		goto i
	}
	bQ = 1
	dA = int32(*(*int8)(unsafe.Add(a, uint32(a7+t))))
	if -1 < dA {
		av = bQ
		goto i
	}
	av = bQ
	goto i
aW:
	dz = int32(*(*int8)(unsafe.Add(a, uint32(a7+t))))
	if dz < -64 {
		goto aX
	}
	goto t
aQ:
	dI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = m.Env.Malloc(m, j)
	a = m.M
	if aw == 0 {
		goto af
	}
	if j == 0 {
		a8 = aw
		goto M
	}
	base.MemoryCopy(m, aw, dI, j)
	a8 = aw
	goto M
a4:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ay == 125 {
		goto X
	}
	bX = base.B2i32(A == -1)
	if A == -1 {
		goto a5
	}
	if A != 25 {
		goto a6
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+103)))
	if dR != 0 {
		goto a7
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = dS
	fz = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = fE
	dT = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = dT
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bY
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bZ
	goto c
s:
	if u == U {
		goto a8
	}
	ax = ba + u
	V = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	if V <= -1 {
		goto a9
	}
	ay = V & 255
v:
	m.G0 = I + 16
	goto a4
aN:
	dL = int32(*(*int8)(unsafe.Add(a, uint32(ba+u))))
	if dL < -64 {
		goto aO
	}
	goto s
ba:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+3)))
	ay = bV<<6 | dP&63 | bb<<18&1835008
	goto v
a8:
	dO = m.G2
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = base.I64_extend_i32_u(dO+32)<<32 | base.I64_extend_i32_u(I+4)
	bW = m.G1
	Fn217(m, bW+1099, I+8, bW+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+1)))
	bU = dM & 63
	bb = V & 31
	if !(4294967263 < uint32(V)) {
		ay = bb<<6 | bU
		goto v
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+2)))
	bV = bU<<6 | dN&63
	if 4294967280 <= uint32(V) {
		goto ba
	}
	ay = bV | bb<<12
	goto v
a7:
	bc = 0
	if bZ == bc {
		bd = bc
		goto o
	}
	m.Env.Free(m, bY)
	a = m.M
	bd = bc
	goto o
a6:
	fF = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = fL
	dV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dV
	goto B
a5:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bd = dU
	goto o
a:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	f4 = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = f4
	ej = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ej
	f5 = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = f7
	goto F
Y:
	fW = *(*int64)(unsafe.Add(a, uint32(i)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(i)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d))) = f3
	goto F
ac:
	eg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if W != eg {
		goto a
	}
	goto f
ab:
	ea = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if W != ea {
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aG != eb {
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aF != ec {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aE != ed {
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if aD != ee {
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if aC == ef {
		goto f
	}
	goto a
aa:
	d4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if W != d4 {
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aG != d5 {
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aF != d6 {
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aE != d7 {
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if aD != d8 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if aC != d9 {
		goto a
	}
	goto f
Z:
	dY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if W != dY {
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aG != dZ {
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aF != d0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aE != d1 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if aD != d2 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if aC != d3 {
		goto a
	}
	goto f
ad:
	aH = bd
	aI = 1
	aJ = A
	be = 2
	aK = bX
	aL = b1
	goto m
bb:
	b9 = 1
	ca = 0
	ew = Fn3197(m, l1)
	a = m.M
	if ew == ca {
		cb = ca
		goto bc
	}
	Fn3195(m, l1)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(l1)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+80))
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cb = base.B2i32(ey != ez)
bc:
	if cb == 0 {
		bn = b9
		goto w
	}
	eA = m.G0
	L = eA - 16
	m.G0 = L
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(eB)+80))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = w
	if w == 0 {
		goto x
	}
	if uint32(w) < uint32(Z) {
		goto bd
	}
	if w == Z {
		goto x
	}
be:
	eH = m.G1
	Fn258(m, bh, Z, w, Z, eH+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	gf = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gf
	et = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eu
	gg = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = gg
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn3776(m, l0+28, ev, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 26
	gh = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = gj
	if aI == 0 {
		goto c
	}
	bp = aJ
	bq = aK
	goto l
bf:
	if aN == 125 {
		goto bb
	}
	goto E
n:
	if v == X {
		goto bg
	}
	aM = bf + v
	Y = int32(*(*int8)(unsafe.Add(a, uint32(aM))))
	if Y <= -1 {
		goto bh
	}
	aN = Y & 255
y:
	m.G0 = K + 16
	goto bf
V:
	en = int32(*(*int8)(unsafe.Add(a, uint32(bf+v))))
	if en < -64 {
		goto W
	}
	goto n
bi:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+3)))
	aN = b7<<6 | er&63 | bg<<18&1835008
	goto y
bg:
	eq = m.G2
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = base.I64_extend_i32_u(eq+32)<<32 | base.I64_extend_i32_u(K+4)
	b8 = m.G1
	Fn217(m, b8+1099, K+8, b8+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+1)))
	b6 = eo & 63
	bg = Y & 31
	if !(4294967263 < uint32(Y)) {
		aN = bg<<6 | b6
		goto y
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+2)))
	b7 = b6<<6 | ep&63
	if 4294967280 <= uint32(Y) {
		goto bi
	}
	aN = b7 | bg<<12
	goto y
w:
	gk = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gk
	eO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eP
	gl = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = gl
	if aI&base.B2i32(uint32(aL) < uint32(aH)) == 0 {
		goto bj
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn3776(m, l0+28, eQ, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24
	gm = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = gp
	bp = aJ
	bq = aK
	goto l
bk:
	if aP != 63 {
		bn = b9
		goto w
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	cf = *(*int32)(unsafe.Add(a, uint32(N)+80))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cf == O {
		goto j
	}
	cg = *(*int32)(unsafe.Add(a, uint32(N)+88))
	bj = *(*int32)(unsafe.Add(a, uint32(N)+84))
	eI = Fn3196(m, l1)
	a = m.M
	if eI != 10 {
		goto bl
	}
	if bj == -1 {
		goto bm
	}
	ch = 1
	ci = ch
	cj = bj + ch
bn:
	bk = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(bk) {
		goto bo
	}
	bl = 1
P:
	*(*int32)(unsafe.Add(a, uint32(N)+88)) = ci
	*(*int32)(unsafe.Add(a, uint32(N)+84)) = cj
	x = bl + cf
	*(*int32)(unsafe.Add(a, uint32(N)+80)) = x
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if x == 0 {
		goto z
	}
	if uint32(x) < uint32(O) {
		goto bp
	}
	if x == O {
		goto z
	}
bq:
	eN = m.G1
	Fn258(m, bm, O, x, O, eN+535100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if w == Z {
		goto br
	}
	aO = bh + w
	aa = int32(*(*int8)(unsafe.Add(a, uint32(aO))))
	if aa <= -1 {
		goto bs
	}
	aP = aa & 255
A:
	m.G0 = L + 16
	goto bk
bd:
	eC = int32(*(*int8)(unsafe.Add(a, uint32(bh+w))))
	if eC < -64 {
		goto be
	}
	goto x
bt:
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+3)))
	aP = cd<<6 | eG&63 | bi<<18&1835008
	goto A
br:
	eF = m.G2
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = base.I64_extend_i32_u(eF+32)<<32 | base.I64_extend_i32_u(L+4)
	ce = m.G1
	Fn217(m, ce+1099, L+8, ce+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+1)))
	cc = eD & 63
	bi = aa & 31
	if !(4294967263 < uint32(aa)) {
		aP = bi<<6 | cc
		goto A
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+2)))
	cd = cc<<6 | eE&63
	if 4294967280 <= uint32(aa) {
		goto bt
	}
	aP = cd | bi<<12
	goto A
bu:
	bn = 0
	goto w
j:
	goto bu
bm:
	eK = m.G1
	Fn247(m, eK+535084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	if cg != -1 {
		ci = cg + 1
		cj = bj
		goto bn
	}
	eJ = m.G1
	Fn247(m, eJ+535116)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	if !(2048 <= uint32(bk)) {
		bl = 2
		goto P
	}
	if uint32(bk) < 65536 {
		goto bv
	}
	ck = 4
bw:
	bl = ck
	goto P
bv:
	ck = 3
	goto bw
z:
	if x == O {
		goto j
	}
	eM = int32(*(*int8)(unsafe.Add(a, uint32(bm+x))))
	if -1 < eM {
		goto j
	}
	goto j
bp:
	eL = int32(*(*int8)(unsafe.Add(a, uint32(bm+x))))
	if eL < -64 {
		goto bq
	}
	goto z
bj:
	switch ah + -2 {
	default:
	case 1, 2, 4:
		o = n
		goto d
	case 3:
		goto bx
	case 5:
		goto by
	case 6:
		goto bz
	case 7:
		goto bA
	case 8:
		goto bB
	case 9:
		goto bC
	}
	o = n + 4
d:
	gq = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = gs
	eR = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eR
	gt = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = gu
	eS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eS
	bo = Fn3794(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(bo))) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+288)) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bo
	gv = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gx
	eT = Fn3795(m, b+224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = eT
	*(*int32)(unsafe.Add(a, uint32(ag))) = 8
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	gy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gA
	eU = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eU
	gB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gB
	goto e
bC:
	o = n + 12
	goto d
bB:
	o = n + 12
	goto d
bA:
	o = n + 48
	goto d
bz:
	o = n + 40
	goto d
by:
	o = n + 88
	goto d
bx:
	o = n + 28
	goto d
}
func Fn3285(m *base.Module, l0 int32) {
	a := m.M
	var aU, b, A, aV, af, aW, ag, B, aX, aY, ah, r, ai, C, c, f int32
	var aj, g, ak, al, D, E, F, G, H, l, I, am, an, n, s, aZ int32
	var h, J, ao, a0, ap, K, a1, a2, a3, a4, a5, L, aq, ar, as, o int32
	var at, au, p, N, O, t, a6, i, P, av, Q, aw, a7, ax, R, S int32
	var a8, a9, ba, bb, bc, bd, u, T, v, U, q, ay, az, aA, aB, aC int32
	var V, aD, W, w, x, be, X, d, aE, aF, aG, aH, Y, aI, aJ, bf int32
	var Z, aK, bg, bh, bi, aL, bj, aM, y, z, e, j, aa, aN, aO, aP int32
	var ab, aQ, aR, bk, ac, aS, bl, bm, bn, aT, bo, bp, bq int32
	var ad, k, ae int64
	aU = m.G0
	b = aU - 288
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A != -1 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(aV)))
	if af == -1 {
		goto b
	}
	if af != 1114112 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(aW)))
	if ag == -1 {
		goto b
	}
	if ag == 1114112 {
		goto c
	}
b:
	r = m.Env.Malloc(m, int32(88))
	a = m.M
	if r == 0 {
		goto o
	}
	base.MemoryCopy(m, r, l0, int32(88))
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1114112
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ad
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	C = b + 116
	c = ai
	f = r
e:
	aj = -1
	g = c + aj
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	al = b + 24
	D = 88
	E = g * D
	base.MemoryCopy(m, al, f+E, D)
	base.MemoryCopy(m, b+112, al, D)
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if F == aj {
		goto p
	}
	if 1114111 < uint32(F) {
		goto q
	}
	G = 2
r:
	if 6 <= uint32(G) {
		goto s
	}
	y = f
	z = g
g:
	e = z
	j = y
h:
	Fn3285(m, b+112)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aa == -1 {
		goto t
	}
	if 1114111 < uint32(aa) {
		goto u
	}
	aN = 2
v:
	switch aN {
	case 0, 1, 2, 3, 5:
		goto d
	case 4:
		goto w
	case 6:
		goto x
	default:
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aP == 0 {
		goto y
	}
	ab = aO
	aQ = aP
z:
	Fn3767(m, ab)
	a = m.M
	aR = aQ + -1
	if aR != 0 {
		ab = ab + 88
		aQ = aR
		goto z
	}
y:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bk == 0 {
		goto d
	}
	m.Env.Free(m, aO)
	a = m.M
	if e == 0 {
		goto f
	}
	c = e
	f = j
	goto e
c:
	m.G0 = b + 288
	return
n:
	if 1114111 < uint32(A) {
		goto A
	}
	B = 2
B:
	if uint32(B) < 6 {
		goto c
	}
	switch B + -6 {
	default:
	case 1:
		goto C
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aY)))
	if ah == -1 {
		goto b
	}
	if ah == 1114112 {
		goto c
	}
	goto b
A:
	B = A + -1114112
	goto B
C:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aX != 0 {
		goto b
	}
	goto c
f:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bp == 0 {
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, bq)
	a = m.M
	goto c
o:
	Fn2746(m, 88, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	switch G + -6 {
	default:
	case 1:
		goto D
	}
	as = b + 200
	o = *(*int32)(unsafe.Add(a, uint32(b)+116))
	at = 88
	base.MemoryCopy(m, as, o, at)
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(o))) = 1114112
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = ae
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = ae
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, au+E, as, at)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	e = c
	j = au
	goto h
p:
	H = b + 200
	l = *(*int32)(unsafe.Add(a, uint32(b)+116))
	I = 88
	base.MemoryCopy(m, H, l, I)
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = k
	am = 1114112
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(l)+20)) = k
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, an+E, H, I)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	n = *(*int32)(unsafe.Add(a, uint32(b)+120))
	base.MemoryCopy(m, H, n, I)
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(n)+20)) = k
	if c != ak {
		L = an
		goto i
	}
	s = b + 12
	aZ = m.G0
	h = aZ - 16
	m.G0 = h
	J = 4
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ap = ao << 1
	if uint32(J) < uint32(ap) {
		goto E
	}
	K = J
F:
	Fn3691(m, h+J, ao, a0, K, 4, 88)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if a1 != 1 {
		goto G
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn257(m, a2, a3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	G = F + -1114112
	goto r
i:
	aq = 88
	base.MemoryCopy(m, L+c*aq, b+200, aq)
	ar = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar
	e = ar
	j = L
	goto h
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = a5
	goto i
E:
	K = ap
	goto F
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(s))) = K
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = a4
	m.G0 = h + 16
	goto H
D:
	p = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(b)+120))
	O = N + p*88
	if uint32(p) <= uint32(ak-g) {
		goto I
	}
	t = b + 12
	a6 = m.G0
	i = a6 - 16
	m.G0 = i
	P = p + g
	if uint32(p) <= uint32(P) {
		goto J
	}
	av = 0
	Fn257(m, av, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	be = base.I32_div_u_s(O-x, int32(88))
	if O == x {
		y = W
		z = w
		goto g
	}
	X = 0
K:
	d = x + X*88
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1114111 < uint32(aE) {
		goto L
	}
	aF = 2
M:
	switch aF {
	case 0, 1, 2, 3, 5:
		goto a
	case 4:
		goto N
	case 6:
		goto O
	default:
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aH == 0 {
		goto P
	}
	Y = aG
	aI = aH
Q:
	Fn3767(m, Y)
	a = m.M
	aJ = aI + -1
	if aJ != 0 {
		Y = Y + 88
		aI = aJ
		goto Q
	}
P:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bf == 0 {
		goto a
	}
	m.Env.Free(m, aG)
	a = m.M
a:
	aM = X + 1
	if aM != be {
		X = aM
		goto K
	}
	y = W
	z = w
	goto g
k:
	v = u + T*88
	U = T
	q = N
R:
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if ay != -1 {
		goto S
	}
	W = u
	w = U
	x = q + 88
	goto j
I:
	if p == 0 {
		W = f
		w = g
		x = N
		goto j
	}
	u = f
	T = g
	goto k
T:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = bd
	T = bc
	goto k
J:
	Q = 4
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ax = aw << 1
	if uint32(P) < uint32(ax) {
		goto U
	}
	R = P
V:
	if uint32(R) < uint32(Q) {
		goto W
	}
	S = R
X:
	Fn3691(m, i+Q, aw, a7, S, 4, 88)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if a8 != 1 {
		goto Y
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, a9, ba)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	R = ax
	goto V
W:
	S = Q
	goto X
Y:
	bb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(t))) = S
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bb
	m.G0 = i + 16
	goto T
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	y = u
	z = V
	goto g
S:
	az = b + 200
	aA = 4
	aB = 84
	base.MemoryCopy(m, az, q+aA, aB)
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	base.MemoryCopy(m, v+aA, az, aB)
	aC = 88
	V = U + 1
	aD = q + aC
	if aD != O {
		v = v + aC
		U = V
		q = aD
		goto R
	}
	goto Z
l:
	bj = *(*int32)(unsafe.Add(a, uint32(d+4+aL)))
	m.Env.Free(m, bj)
	a = m.M
	goto a
O:
	Fn3769(m, d+4)
	a = m.M
	goto a
N:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Z < 0 {
		goto aa
	}
	aK = 2
ab:
	switch aK {
	case 0:
		goto a
	case 1:
		goto ac
	default:
	}
	if Z == 0 {
		goto ad
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.Env.Free(m, bg)
	a = m.M
ad:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bh == 0 {
		goto a
	}
	aL = 16
	goto l
L:
	aF = aE + -1114112
	goto M
ac:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bi == 0 {
		goto a
	}
	aL = 8
	goto l
aa:
	aK = Z ^ -2147483648
	goto ab
m:
	bo = *(*int32)(unsafe.Add(a, uint32(C+aT)))
	m.Env.Free(m, bo)
	a = m.M
	if e == 0 {
		goto f
	}
	c = e
	f = j
	goto e
d:
	if e == 0 {
		goto f
	}
	c = e
	f = j
	goto e
t:
	Fn3770(m, C)
	a = m.M
	Fn3770(m, b+120)
	a = m.M
	goto d
x:
	Fn3769(m, C)
	a = m.M
	if e == 0 {
		goto f
	}
	c = e
	f = j
	goto e
w:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ac < 0 {
		goto ae
	}
	aS = 2
af:
	switch aS {
	case 0:
		goto d
	case 1:
		goto ag
	default:
	}
	if ac == 0 {
		goto ah
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+120))
	m.Env.Free(m, bl)
	a = m.M
ah:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bm == 0 {
		goto d
	}
	aT = 16
	goto m
u:
	aN = aa + -1114112
	goto v
ag:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bn == 0 {
		goto d
	}
	aT = 8
	goto m
ae:
	aS = ac ^ -2147483648
	goto af
}
func Fn3738(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = Fn3294(m, c, l1)
	a = m.M
	return d
}
func Fn3767(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, b, i, j, o, c, k, p, q, r, l, n, s int32
	var d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1114111 < uint32(e) {
		goto d
	}
	f = 2
e:
	switch f {
	case 0, 1, 2, 3, 5:
		goto a
	case 4:
		goto f
	case 6:
		goto g
	default:
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto h
	}
	b = g
	i = h
i:
	Fn3767(m, b)
	a = m.M
	j = i + -1
	if j != 0 {
		b = b + 88
		i = j
		goto i
	}
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o == 0 {
		goto a
	}
	d = g
b:
	m.Env.Free(m, d)
	a = m.M
a:
	return
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0+4+n)))
	d = s
	goto b
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn3768(m, l)
	a = m.M
	d = l
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c < 0 {
		goto j
	}
	k = 2
k:
	switch k {
	case 0:
		goto a
	case 1:
		goto l
	default:
	}
	if c == 0 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, p)
	a = m.M
m:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto a
	}
	n = 16
	goto c
d:
	f = e + -1114112
	goto e
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r == 0 {
		goto a
	}
	n = 8
	goto c
j:
	k = c ^ -2147483648
	goto k
}
func Fn3768(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, g, c, h, i, l, d, j, n, o, p, k, q int32
	Fn3285(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == -1 {
		goto c
	}
	if 1114111 < uint32(b) {
		goto d
	}
	e = 2
e:
	switch e {
	case 0, 1, 2, 3, 5:
		goto a
	case 4:
		goto f
	case 6:
		goto g
	default:
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		goto h
	}
	c = f
	h = g
i:
	Fn3767(m, c)
	a = m.M
	i = h + -1
	if i != 0 {
		c = c + 88
		h = i
		goto i
	}
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l == 0 {
		goto a
	}
	m.Env.Free(m, f)
	a = m.M
	return
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0+4+k)))
	m.Env.Free(m, q)
	a = m.M
	return
a:
	return
c:
	Fn3770(m, l0+4)
	a = m.M
	Fn3770(m, l0+8)
	a = m.M
	goto a
g:
	Fn3769(m, l0+4)
	a = m.M
	return
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d < 0 {
		goto j
	}
	j = 2
k:
	switch j {
	case 0:
		goto a
	case 1:
		goto l
	default:
	}
	if d == 0 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto a
	}
	k = 16
	goto b
d:
	e = b + -1114112
	goto e
l:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p == 0 {
		goto a
	}
	k = 8
	goto b
j:
	j = d ^ -2147483648
	goto k
}
func Fn3769(m *base.Module, l0 int32) {
	a := m.M
	var b, c, f, g, h, d, i, j, n, e, k, o, p, q, l, r int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn3285(m, b)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == -1 {
		goto c
	}
	if 1114111 < uint32(c) {
		goto d
	}
	f = 2
e:
	switch f {
	case 0, 1, 2, 3, 5:
		goto a
	case 4:
		goto f
	case 6:
		goto g
	default:
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		goto h
	}
	d = g
	i = h
i:
	Fn3767(m, d)
	a = m.M
	j = i + -1
	if j != 0 {
		d = d + 88
		i = j
		goto i
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n == 0 {
		goto a
	}
	m.Env.Free(m, g)
	a = m.M
	m.Env.Free(m, b)
	a = m.M
	return
b:
	r = *(*int32)(unsafe.Add(a, uint32(b+4+l)))
	m.Env.Free(m, r)
	a = m.M
	m.Env.Free(m, b)
	a = m.M
	return
a:
	m.Env.Free(m, b)
	a = m.M
	return
c:
	Fn3770(m, b+4)
	a = m.M
	Fn3770(m, b+8)
	a = m.M
	goto a
g:
	Fn3769(m, b+4)
	a = m.M
	m.Env.Free(m, b)
	a = m.M
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e < 0 {
		goto j
	}
	k = 2
k:
	switch k {
	case 0:
		goto a
	case 1:
		goto l
	default:
	}
	if e == 0 {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.Env.Free(m, o)
	a = m.M
m:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if p == 0 {
		goto a
	}
	l = 16
	goto b
d:
	f = c + -1114112
	goto e
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == 0 {
		goto a
	}
	l = 8
	goto b
j:
	k = e ^ -2147483648
	goto k
}
func Fn3770(m *base.Module, l0 int32) {
	a := m.M
	var b, c, f, g, l, d, h, i, n, o, e, j, p, q, r, k int32
	var s int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn3285(m, b)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == -1 {
		goto c
	}
	if 1114111 < uint32(c) {
		goto d
	}
	f = 2
e:
	switch f {
	case 0, 1, 2, 3, 5:
		goto a
	case 4:
		goto f
	case 6:
		goto g
	default:
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = l
	h = g
i:
	Fn3767(m, d)
	a = m.M
	i = h + -1
	if i != 0 {
		d = d + 88
		h = i
		goto i
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.Env.Free(m, o)
	a = m.M
	m.Env.Free(m, b)
	a = m.M
	return
b:
	s = *(*int32)(unsafe.Add(a, uint32(b+4+k)))
	m.Env.Free(m, s)
	a = m.M
	m.Env.Free(m, b)
	a = m.M
	return
a:
	m.Env.Free(m, b)
	a = m.M
	return
c:
	Fn3770(m, b+4)
	a = m.M
	Fn3770(m, b+8)
	a = m.M
	goto a
g:
	Fn3769(m, b+4)
	a = m.M
	m.Env.Free(m, b)
	a = m.M
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e < 0 {
		goto j
	}
	j = 2
k:
	switch j {
	case 0:
		goto a
	case 1:
		goto l
	default:
	}
	if e == 0 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.Env.Free(m, p)
	a = m.M
m:
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if q == 0 {
		goto a
	}
	k = 16
	goto b
d:
	f = c + -1114112
	goto e
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r == 0 {
		goto a
	}
	k = 8
	goto b
j:
	j = e ^ -2147483648
	goto k
}
func Fn3780(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bj, b, bk, p, B, ab, bl, e, bm, P, C, bn, au, ac, bo, av int32
	var bp, aw, bq, D, br, f, d, bs, q, E, ad, bt, Q, F, bu, ax int32
	var ae, bv, ay, bw, az, bx, r, by, aA, R, l, aB, bz, bA, s, G int32
	var af, bB, g, bC, S, H, bD, aC, ag, bE, aD, bF, aE, bG, I, bH int32
	var c, bI, t, aF, u, aG, ah, bJ, aH, bK, bL, aI, aJ, ai, aK, aj int32
	var h, ak, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, aL, bX, n int32
	var v, aM, bY, bZ, b0, b1, o, b2, T, al, b3, b4, aN, aO, b5, b6 int32
	var b7, b8, b9, aP, ca, cb, cc, aQ, aR, J, U, cd, i, aS, V, W int32
	var X, aT, ce, Y, am, cf, cg, w, K, an, ch, j, ci, Z, L, cj int32
	var aU, ao, ck, aV, cl, aW, cm, N, cn, x, aX, y, aY, ap, co, aZ int32
	var cp, cq, a0, a1, aq, a2, ar, k, as, cr, cs, ct, cu, cv, cw, cx int32
	var a3, cy, at, cz, a4, a5, cA, z, cB, a6, a7, a8, cC, a9, O, aa int32
	var cD, cE, cF, cG, cH, ba, bb, cI, A, cJ, bc int32
	var cK, bd, cL, cM, cN, cO, cP, cQ, cR, cS, cT, be, cU, cV, cW, cX int64
	var cY, cZ, bf, c0, c1, bg, c2, c3, c4, c5, c6, c7, c8, c9, da, db int64
	var dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr int64
	var ds, dt, du, bh, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG int64
	var dH, dI, dJ, dK, dL, dM, dN, dO, dP, bi, dQ, dR, dS, dT, dU, dV int64
	var dW, dX, dY int64
	bj = m.G0
	b = bj - 304
	m.G0 = b
	bk = m.G0
	p = bk - 16
	m.G0 = p
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(bl)+80))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = e
	if e == 0 {
		goto e
	}
	if uint32(e) < uint32(B) {
		goto t
	}
	if e == B {
		goto e
	}
u:
	br = m.G1
	Fn258(m, ab, B, e, B, br+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	if D != 40 {
		goto w
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(f)+80))
	bs = m.G0
	q = bs - 16
	m.G0 = q
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = d
	if d == 0 {
		goto f
	}
	if uint32(d) < uint32(E) {
		goto x
	}
	if d == E {
		goto f
	}
y:
	by = m.G1
	Fn258(m, ad, E, d, E, by+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if e == B {
		goto z
	}
	P = ab + e
	C = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	if C <= -1 {
		goto A
	}
	D = C & 255
g:
	m.G0 = p + 16
	goto v
t:
	bm = int32(*(*int8)(unsafe.Add(a, uint32(ab+e))))
	if bm < -64 {
		goto u
	}
	goto e
B:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(P)+3)))
	D = av<<6 | bq&63 | ac<<18&1835008
	goto g
z:
	bp = m.G2
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(bp+32)<<32 | base.I64_extend_i32_u(p+4)
	aw = m.G1
	Fn217(m, aw+1099, p+8, aw+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	au = bn & 63
	ac = C & 31
	if !(4294967263 < uint32(C)) {
		D = ac<<6 | au
		goto g
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	av = au<<6 | bo&63
	if 4294967280 <= uint32(C) {
		goto B
	}
	D = av | ac<<12
	goto g
C:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn2746(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn194(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn2746(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn194(m, 1, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ba = m.G1
	bb = 0
	cI = m.G0
	A = cI - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ba + 211136
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = b + 64
	cJ = m.G1
	bc = cJ + 534316
	Fn781(m, bb, A+8, bc, A+12, bc, bb, A, ba+535452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	l = R + d
	if uint32(l) < uint32(R) {
		goto I
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if aB == -1 {
		goto J
	}
	bz = *(*int32)(unsafe.Add(a, uint32(f)+84))
	bA = m.G0
	s = bA - 16
	m.G0 = s
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(bB)+80))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = g
	if g == 0 {
		goto i
	}
	if uint32(g) < uint32(G) {
		goto K
	}
	if g == G {
		goto i
	}
L:
	bH = m.G1
	Fn258(m, af, G, g, G, bH+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if 2048 <= uint32(r) {
		goto N
	}
	R = 2
	goto h
O:
	if 128 <= uint32(r) {
		goto M
	}
	R = 1
	goto h
f:
	if d == E {
		goto P
	}
	Q = ad + d
	F = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	if F <= -1 {
		goto Q
	}
	r = F & 255
j:
	m.G0 = q + 16
	goto O
x:
	bt = int32(*(*int8)(unsafe.Add(a, uint32(ad+d))))
	if bt < -64 {
		goto y
	}
	goto f
R:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+3)))
	r = ay<<6 | bx&63 | ae<<18&1835008
	goto j
P:
	bw = m.G2
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(bw+32)<<32 | base.I64_extend_i32_u(q+4)
	az = m.G1
	Fn217(m, az+1099, q+8, az+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	ax = bu & 63
	ae = F & 31
	if !(4294967263 < uint32(F)) {
		r = ae<<6 | ax
		goto j
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	ay = ax<<6 | bv&63
	if 4294967280 <= uint32(F) {
		goto R
	}
	r = ay | ae<<12
	goto j
N:
	if uint32(r) < 65536 {
		goto S
	}
	aA = 4
T:
	R = aA
	goto h
S:
	aA = 3
	goto T
J:
	cG = m.G1
	cH = m.G1
	Fn296(m, cH+76155, 43, cG+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cE = m.G1
	cF = m.G1
	Fn296(m, cF+76155, 43, cE+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	c = f + 80
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bI
	cK = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cK
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+80))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aF == u {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)+88))
	ah = *(*int32)(unsafe.Add(a, uint32(t)+84))
	bJ = Fn3196(m, l1)
	a = m.M
	if bJ != 10 {
		goto V
	}
	if ah == -1 {
		goto W
	}
	aH = 1
	aI = aH
	aJ = ah + aH
X:
	ai = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(ai) {
		goto Y
	}
	aj = 1
p:
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = aI
	*(*int32)(unsafe.Add(a, uint32(t)+84)) = aJ
	h = aj + aF
	*(*int32)(unsafe.Add(a, uint32(t)+80)) = h
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if h == 0 {
		goto k
	}
	if uint32(h) < uint32(u) {
		goto Z
	}
	if h == u {
		goto k
	}
aa:
	bO = m.G1
	Fn258(m, ak, u, h, u, bO+535100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if g == G {
		goto ab
	}
	S = af + g
	H = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	if H <= -1 {
		goto ac
	}
	I = H & 255
l:
	m.G0 = s + 16
	goto U
K:
	bC = int32(*(*int8)(unsafe.Add(a, uint32(af+g))))
	if bC < -64 {
		goto L
	}
	goto i
ad:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(S)+3)))
	I = aD<<6 | bG&63 | ag<<18&1835008
	goto l
ab:
	bF = m.G2
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = base.I64_extend_i32_u(bF+32)<<32 | base.I64_extend_i32_u(s+4)
	aE = m.G1
	Fn217(m, aE+1099, s+8, aE+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	aC = bD & 63
	ag = H & 31
	if !(4294967263 < uint32(H)) {
		I = ag<<6 | aC
		goto l
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(S)+2)))
	aD = aC<<6 | bE&63
	if 4294967280 <= uint32(H) {
		goto ad
	}
	I = aD | ag<<12
	goto l
ae:
	Fn3195(m, l1)
	a = m.M
	bP = m.G1
	bQ = Fn3787(m, l1, bP+211188, 2)
	a = m.M
	if bQ != 0 {
		goto c
	}
	bR = m.G1
	bS = Fn3787(m, l1, bR+211190, 2)
	a = m.M
	if bS != 0 {
		goto c
	}
	bT = m.G1
	bU = Fn3787(m, l1, bT+211192, 3)
	a = m.M
	if bU != 0 {
		goto c
	}
	bV = m.G1
	bW = Fn3787(m, l1, bV+211195, 3)
	a = m.M
	if bW != 0 {
		goto c
	}
	aL = 1
	bX = base.B2i32(I == 10)
	if I == 10 {
		goto af
	}
	n = aB + aL
ag:
	v = bz + bX
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aM
	bd = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bd
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	bY = m.G1
	bZ = Fn3787(m, l1, bY+211612, 3)
	a = m.M
	if bZ == 0 {
		goto ah
	}
	aN = 1
ai:
	aO = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if aO != -1 {
		goto aj
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn3776(m, b+212, b5, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = cT
	be = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = v
	cU = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = l
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b7
	cV = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = be
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
a:
	m.G0 = b + 304
	return
b:
	goto ae
W:
	bL = m.G1
	Fn247(m, bL+535084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	if aG != -1 {
		aI = aG + 1
		aJ = ah
		goto X
	}
	bK = m.G1
	Fn247(m, bK+535116)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	if !(2048 <= uint32(ai)) {
		aj = 2
		goto p
	}
	if uint32(ai) < 65536 {
		goto ak
	}
	aK = 4
al:
	aj = aK
	goto p
ak:
	aK = 3
	goto al
k:
	if h == u {
		goto b
	}
	bN = int32(*(*int8)(unsafe.Add(a, uint32(ak+h))))
	if -1 < bN {
		goto b
	}
	goto b
Z:
	bM = int32(*(*int8)(unsafe.Add(a, uint32(ak+h))))
	if bM < -64 {
		goto aa
	}
	goto k
aj:
	a7 = aO + 1
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = a7
	Fn3805(m, b+64, l1, a7)
	a = m.M
	dz = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dD
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a8 == -1 {
		goto am
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = cC
	dE = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dK
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto a
an:
	b8 = m.G1
	b9 = Fn3787(m, l1, b8+211311, 1)
	a = m.M
	if b9 != 0 {
		goto ao
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if aP != -1 {
		goto ap
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn3776(m, b+268, ca, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	cW = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = cZ
	bf = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = v
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = l
	cc = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cc
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bf
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto a
ah:
	b3 = m.G1
	b4 = Fn3787(m, l1, b3+211615, 2)
	a = m.M
	if b4 == 0 {
		goto an
	}
	aN = 0
	goto ai
c:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b0
	cL = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = cM
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		al = 1
		goto q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = m.Env.Malloc(m, o)
	a = m.M
	if T == 0 {
		goto H
	}
	if o == 0 {
		al = T
		goto q
	}
	base.MemoryCopy(m, T, b2, o)
	al = T
q:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = cP
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = 146028888062
	goto a
af:
	n = aL
	goto ag
ao:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == aS {
		goto aq
	}
	Fn3803(m, b+64, l1)
	a = m.M
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c8
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aT == -1 {
		goto ar
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = de
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto a
ap:
	aQ = aP + 1
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aR
	bg = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	J = m.Env.Malloc(m, int32(24))
	a = m.M
	if J == 0 {
		goto G
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(J))) = c4
	U = m.Env.Malloc(m, int32(8))
	a = m.M
	if U == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = c5
	cd = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = cd
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483648
	goto a
ar:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = di
	cg = m.G0
	w = cg - 16
	m.G0 = w
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(ch)+80))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = j
	if j == 0 {
		goto m
	}
	if uint32(j) < uint32(K) {
		goto as
	}
	if j == K {
		goto m
	}
at:
	cn = m.G1
	Fn258(m, an, K, j, K, cn+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	if i != 0 {
		goto au
	}
	am = 1
r:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = cf
	df = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = df
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = 94489280510
	goto a
au:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = Fn252(m, i, 1)
	a = m.M
	if Y == 0 {
		goto E
	}
	if i == 0 {
		am = Y
		goto r
	}
	base.MemoryCopy(m, Y, ce, i)
	am = Y
	goto r
av:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(x)+80))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aX == y {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x)+88))
	ap = *(*int32)(unsafe.Add(a, uint32(x)+84))
	co = Fn3196(m, l1)
	a = m.M
	if co != 10 {
		goto aw
	}
	if ap == -1 {
		goto ax
	}
	aZ = 1
	a0 = aZ
	a1 = ap + aZ
ay:
	aq = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(aq) {
		goto az
	}
	ar = 1
s:
	*(*int32)(unsafe.Add(a, uint32(x)+88)) = a0
	*(*int32)(unsafe.Add(a, uint32(x)+84)) = a1
	k = ar + aX
	*(*int32)(unsafe.Add(a, uint32(x)+80)) = k
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k == 0 {
		goto n
	}
	if uint32(k) < uint32(y) {
		goto aA
	}
	if k == y {
		goto n
	}
aB:
	ct = m.G1
	Fn258(m, as, y, k, y, ct+535100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if j == K {
		goto aC
	}
	Z = an + j
	L = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	if L <= -1 {
		goto aD
	}
	N = L & 255
o:
	m.G0 = w + 16
	goto av
as:
	ci = int32(*(*int8)(unsafe.Add(a, uint32(an+j))))
	if ci < -64 {
		goto at
	}
	goto m
aE:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+3)))
	N = aV<<6 | cm&63 | ao<<18&1835008
	goto o
aC:
	cl = m.G2
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = base.I64_extend_i32_u(cl+32)<<32 | base.I64_extend_i32_u(w+4)
	aW = m.G1
	Fn217(m, aW+1099, w+8, aW+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	aU = cj & 63
	ao = L & 31
	if !(4294967263 < uint32(L)) {
		N = ao<<6 | aU
		goto o
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+2)))
	aV = aU<<6 | ck&63
	if 4294967280 <= uint32(L) {
		goto aE
	}
	N = aV | ao<<12
	goto o
aF:
	switch N + -41 {
	case 0:
		goto aG
	default:
	case 17:
		goto aH
	}
	a4 = m.G1
	a5 = 0
	cA = m.G0
	z = cA - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = a4 + 211620
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b + 24
	cB = m.G1
	a6 = cB + 534316
	Fn781(m, a5, z+8, a6, z+12, a6, a5, z, a4+535436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto aF
ax:
	cq = m.G1
	Fn247(m, cq+535084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	if aY != -1 {
		a0 = aY + 1
		a1 = ap
		goto ay
	}
	cp = m.G1
	Fn247(m, cp+535116)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	if !(2048 <= uint32(aq)) {
		ar = 2
		goto s
	}
	if uint32(aq) < 65536 {
		goto aI
	}
	a2 = 4
aJ:
	ar = a2
	goto s
aI:
	a2 = 3
	goto aJ
n:
	if k == y {
		goto d
	}
	cs = int32(*(*int8)(unsafe.Add(a, uint32(as+k))))
	if -1 < cs {
		goto d
	}
	goto d
aA:
	cr = int32(*(*int8)(unsafe.Add(a, uint32(as+k))))
	if cr < -64 {
		goto aB
	}
	goto n
aH:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a3
	bh = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	cy = Fn3804(m, b+64)
	a = m.M
	at = Fn3794(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	cz = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = cz
	dv = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = dv
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483646
	dw = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dy
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = at
	goto a
aG:
	if V != 0 {
		dj = *(*int64)(unsafe.Add(a, uint32(c)))
		cu = *(*int32)(unsafe.Add(a, uint32(c)+8))
		dk = *(*int64)(unsafe.Add(a, uint32(b)+152))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dk
		dl = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dl
		dm = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dm
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = V
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X
		*(*int32)(unsafe.Add(a, uint32(l0))) = -1
		dn = *(*int64)(unsafe.Add(a, uint32(b)+176))
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = dn
		cv = *(*int32)(unsafe.Add(a, uint32(b)+184))
		*(*int32)(unsafe.Add(a, uint32(b)+136)) = cv
		*(*int32)(unsafe.Add(a, uint32(b)+148)) = cu
		*(*int64)(unsafe.Add(a, uint32(b)+140)) = dj
		do = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(l0)+56)) = do
		dp = *(*int64)(unsafe.Add(a, uint32(b)+136))
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = dp
		dq = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = dq
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn3776(m, b+64, cw, aS)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = 120259084286
	dr = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = du
	cx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = cx
	if X == 0 {
		goto a
	}
	m.Env.Free(m, W)
	a = m.M
	goto a
am:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dP
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a9
	bi = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a9
	O = m.Env.Malloc(m, int32(24))
	a = m.M
	if O == 0 {
		goto D
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(O))) = dS
	aa = m.Env.Malloc(m, int32(8))
	a = m.M
	if aa == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	dT = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = dT
	cD = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = cD
	dU = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dY
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aa
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(aN)
	goto a
}
