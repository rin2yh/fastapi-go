//go:build !arm64 && !amd64

package p63

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p62"
	"unsafe"
)

func Fn937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var be, dJ, b, dK, aF, aG, bf, dL, dM, y, ao, dN, dO, dP, ap, bg int32
	var E, bh, dQ, aH, dR, L, bi, aq, dS, dT, dU, bj, bk, bl, dV, dW int32
	var dX, bm, q, dY, dZ, aI, aJ, bn, bo, bp, bq, F, N, br, bs, c int32
	var bt, bu, bv, bw, r, bx, d0, aK, d1, O, by, bz, bA, d2, d3, d4 int32
	var aL, d5, P, aM, bB, bC, d6, aN, d7, Q, bD, bE, bF, d8, d9, ea int32
	var aO, eb, R, aP, bG, bH, ec, aQ, ed, S, bI, bJ, ee, ef, eg, bK int32
	var s, eh, ei, aR, aS, bL, bM, bN, bO, G, bP, T, bQ, i, bR, bS int32
	var bT, bU, bV, ej, ek, bW, bX, bY, bZ, aT, ar, el, b0, em, as, aU int32
	var at, au, b1, av, h, U, b2, z, w, aV, en, eo, b3, ep, aW, b4 int32
	var aX, b5, b6, aY, aZ, b7, b8, eq, er, es, b9, ca, et, eu, V, cb int32
	var cc, W, cd, ce, cf, ev, a0, ew, X, cg, ch, ex, ey, ez, ci, t int32
	var eA, eB, a1, a2, cj, ck, cl, cm, Y, cn, H, co, k, cp, cq, cr int32
	var cs, eC, eD, eE, eF, ct, cu, cv, cw, cx, cy, eG, a3, eH, Z, cz int32
	var cA, eI, eJ, eK, cB, u, eL, eM, a4, a5, cC, cD, cE, cF, I, cG int32
	var aa, cH, g, cI, cJ, cK, cL, a6, eN, eO, eP, eQ, cM, cN, cO, A int32
	var cP, cQ, eR, a7, eS, ab, cR, cS, eT, eU, eV, cT, a8, v, eW, eX int32
	var a9, ba, cU, cV, cW, cX, J, cY, ac, cZ, l, c0, c1, c2, c3, c4 int32
	var aw, c5, eY, c6, c7, ad, eZ, e0, c8, c9, da, db, B, dc, e1, ae int32
	var e2, e3, e4, e5, e6, j, dd, de, df, dg, e7, e8, dh, e9, fa, fb int32
	var af, ax, di, bb, dj, dk, ay, az, aA, fc, fd, dl, x, dm, dn, bc int32
	var ag, bd, do, dp, dq, dr, ah, ai, K, aj, ds, dt, ak, al, am, du int32
	var dv, dw, dx, dy, dz, d, e, f, dA, aB, aC, aD, n, o, p, dB int32
	var dC, C, D, dD, dE, aE, dF, dG, dH, an int32
	var fe, dI int64
	_, _, _, _ = dP, dU, eZ, fd
	be = 0
	dJ = m.G0
	b = dJ - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = be
	dK = m.G1
	fe = *(*int64)(unsafe.Add(a, uint32(dK)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fe
	if l3 == be {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF < 0 {
		goto c
	}
	if aF == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 42520
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 95378
	dS = m.G10
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, aq+94797, b)
	a = m.M
c:
	dH = m.G1
	Fn814(m, dH+42497, 156, dH+3294)
	a = m.M
	an = 0
e:
	m.G0 = b + 64
	return an
f:
	if C == 0 {
		goto j
	}
	dD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dD {
		goto j
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dE
	if dE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aE == 0 {
		an = D
		goto e
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dF {
		an = D
		goto e
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dG
	if dG != 0 {
		an = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	an = D
	goto e
b:
	dB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dB {
		C = n
		D = o
		goto f
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dC
	if dC != 0 {
		C = n
		D = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	C = n
	D = o
	goto f
k:
	if aD == 0 {
		C = aB
		D = aC
		goto f
	}
	n = aB
	o = aC
	p = aD
	goto b
a:
	dA = m.G1
	Fn814(m, dA+42497, d, dA+3294)
	a = m.M
	aB = e
	aC = 0
	aD = f
	goto k
B:
	dz = 0
	d = 157
	e = dz
	f = dz
	goto a
l:
	dY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dZ = m.G21
	if dY == dZ {
		goto ar
	}
	F = 0
	N = q
	br = b + 60
	bs = -2147483647
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	c = Fn811(m, N, br, bs)
	a = m.M
	if F == 0 {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		goto m
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	if bu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	bv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bv {
		goto C
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bw
	if bw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
C:
	r = 0
	if c != 0 {
		goto at
	}
	d = 157
	e = r
	f = 0
	goto a
au:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto av
	}
	dV = m.G15
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_GivenExceptionMatches(m, bl, dW)
	a = m.M
	if dX == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bm = Fn817(m, aH)
	a = m.M
	if bm == 0 {
		goto B
	}
	q = bm
	goto l
aw:
	if y == 0 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bj {
		goto c
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bk
	if bk != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
n:
	bh = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[1])))
	aH = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[2])))
	dR = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dQ, aH, dR)
	a = m.M
	if L == 0 {
		goto au
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		q = L
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bi + 1
	q = L
	goto l
z:
	if l2 != 1 {
		goto aq
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bg {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bg + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	E = ap
	goto n
A:
	dL = m.G1
	dM = Fn915(m, l3, l1+l2<<2, b+56, b+52, l2, aF, dL+42520)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dM < 0 {
		goto aw
	}
	if l2 != 0 {
		E = y
		goto n
	}
	if y != 0 {
		E = y
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 42520
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 95378
	dN = m.G10
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, ao+94797, b+32)
	a = m.M
	goto c
ap:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bf {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bf + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	goto A
ar:
	aI = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bn {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bn + 1
az:
	bo = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bo {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bo + 1
aA:
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto D
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	F = aJ
	N = aI
	br = b + 56
	bs = 2
	goto as
at:
	bx = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[1])))
	aK = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[3])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d0, aK, d1)
	a = m.M
	if O == 0 {
		goto aB
	}
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if by < 1073741824 {
		goto aC
	}
	if c != O {
		goto o
	}
d:
	bH = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[1])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[4])))
	ed = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, ec, aQ, ed)
	a = m.M
	if S == 0 {
		goto aD
	}
	bI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bI {
		s = S
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bI + 1
	s = S
E:
	eh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ei = m.G21
	if eh == ei {
		goto aE
	}
	G = 0
	bP = b + 60
	T = s
	bQ = -2147483647
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	i = Fn811(m, T, bP, bQ)
	a = m.M
	if G == 0 {
		goto p
	}
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bR {
		goto p
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bS
	if bS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	bT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bT {
		goto F
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bU
	if bU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
F:
	if i != 0 {
		goto aG
	}
	d = 160
	e = 0
	f = c
	goto a
G:
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
	d = dw
	e = dx
	f = c
	goto a
q:
	du = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < du {
		d = ak
		e = al
		f = c
		goto a
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dv
	if dv != 0 {
		d = ak
		e = al
		f = c
		goto a
	}
	dw = ak
	dx = al
	dy = am
	goto G
g:
	ds = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ds {
		goto H
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dt
	if dt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	if aj == 0 {
		d = ah
		e = ai
		f = c
		goto a
	}
	ak = ah
	al = ai
	am = aj
	goto q
I:
	do = *(*int32)(unsafe.Add(a, uint32(j)))
	if do <= 1073741823 {
		goto aH
	}
	d = 166
	e = 0
	f = c
	goto a
J:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	n = 0
	o = bd
	p = c
	goto b
aI:
	fc = m.G5
	fd = Fn832(m, j, fc, b+56)
	a = m.M
	dl = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+60)) = uint8(dl)
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == dl {
		goto I
	}
	dm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dm {
		goto K
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dn
	if dn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	bc = 0
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ag {
		n = bc
		o = x
		p = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ag + 1
	if ag == 1073741823 {
		n = bc
		o = x
		p = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ag
	if ag != 0 {
		n = bc
		o = x
		p = c
		goto b
	}
	bd = x
	goto J
h:
	ah = ay
	ai = az
	K = aA
	aj = 0
	goto g
r:
	cy = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[1])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[5])))
	eH = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eG, a3, eH)
	a = m.M
	if Z == 0 {
		goto aJ
	}
	cz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cz {
		u = Z
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cz + 1
	u = Z
L:
	eL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eM = m.G21
	if eL == eM {
		goto aK
	}
	I = 0
	cG = b + 60
	aa = u
	cH = -2147483647
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	g = Fn811(m, aa, cG, cH)
	a = m.M
	if I == 0 {
		goto s
	}
	cI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cI {
		goto s
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cJ
	if cJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	cK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cK {
		goto M
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cL
	if cL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
M:
	a6 = 0
	if g != 0 {
		goto aM
	}
	d = 165
	e = a6
	f = c
	goto a
o:
	bC = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[1])))
	aN = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[6])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aN, d7)
	a = m.M
	if Q == 0 {
		goto aN
	}
	bD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bD < 1073741824 {
		goto aO
	}
	if c == Q {
		goto d
	}
	goto r
N:
	if 1073741823 < aM {
		goto O
	}
	bB = aM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bB
	if bB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	if c != P {
		goto o
	}
	goto d
aB:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto P
	}
	d2 = m.G15
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, bA, d3)
	a = m.M
	if d4 != 0 {
		goto aP
	}
	d = 158
	e = r
	f = c
	goto a
aC:
	bz = by + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	P = O
	aM = bz
	goto N
P:
	aL = Fn817(m, aK)
	a = m.M
	if aL != 0 {
		goto aQ
	}
	d = 158
	e = r
	f = c
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aQ:
	d5 = *(*int32)(unsafe.Add(a, uint32(aL)))
	P = aL
	aM = d5
	goto N
O:
	if c == P {
		goto d
	}
	goto o
Q:
	if 1073741823 < aP {
		goto R
	}
	bG = aP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bG
	if bG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	if c != R {
		goto r
	}
	goto d
aN:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto S
	}
	d8 = m.G15
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, bF, d9)
	a = m.M
	if ea != 0 {
		goto aR
	}
	d = 158
	e = r
	f = c
	goto a
aO:
	bE = bD + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bE
	R = Q
	aP = bE
	goto Q
S:
	aO = Fn817(m, aN)
	a = m.M
	if aO != 0 {
		goto aS
	}
	d = 158
	e = r
	f = c
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aS:
	eb = *(*int32)(unsafe.Add(a, uint32(aO)))
	R = aO
	aP = eb
	goto Q
R:
	if c != R {
		goto r
	}
	goto d
aD:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto T
	}
	ee = m.G15
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, bJ, ef)
	a = m.M
	if eg != 0 {
		goto aT
	}
	d = 160
	e = r
	f = c
	goto a
T:
	bK = Fn817(m, aQ)
	a = m.M
	if bK != 0 {
		s = bK
		goto E
	}
	d = 160
	e = r
	f = c
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aE:
	aR = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bL {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bL + 1
aU:
	bM = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bM {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bM + 1
aV:
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bN {
		goto U
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bO
	if bO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	G = aS
	bP = b + 56
	T = aR
	bQ = 2
	goto aF
aG:
	bV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ej = m.G30
	if bV == ej {
		goto aW
	}
	ek = m.G31
	if bV != ek {
		goto aX
	}
aW:
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	if bW <= 1073741823 {
		goto aY
	}
	av = 0
	h = i
	U = 0
t:
	b2 = 0
	z = av
	w = b2
	aV = b2
aZ:
	if U != 0 {
		goto a0
	}
	en = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eo = m.G30
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if en != eo {
		goto a1
	}
	if b3 <= z {
		goto i
	}
	ep = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ep+z<<2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if b4 < 1073741824 {
		b6 = b4
		aY = aW
		goto V
	}
	aZ = aW
W:
	cc = z + 1
	W = aZ
a2:
	if w == 0 {
		goto u
	}
	cd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cd {
		goto u
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ce
	if ce != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	cf = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[1])))
	a0 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[7])))
	ew = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, ev, a0, ew)
	a = m.M
	if X == 0 {
		goto a3
	}
	cg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cg {
		t = X
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cg + 1
	t = X
X:
	eA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eB = m.G21
	if eA == eB {
		goto a4
	}
	Y = t
	cn = -2147483647
	H = 0
	co = b + 60
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	k = Fn811(m, Y, co, cn)
	a = m.M
	if H == 0 {
		goto v
	}
	cp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cp {
		goto v
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cq
	if cq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	cr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cr {
		goto Y
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cs
	if cs != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Y:
	if k == 0 {
		goto w
	}
	eC = m.G12
	if k == eC {
		goto Z
	}
	eD = m.G11
	if k == eD {
		goto Z
	}
	eE = m.G5
	if k != eE {
		goto a6
	}
Z:
	eF = m.G12
	cu = base.B2i32(k == eF)
a7:
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cv {
		goto aa
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cw
	if cw != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	if cu != 0 {
		goto a8
	}
	cx = aV
a9:
	z = cc
	w = W
	aV = cx
	goto aZ
ab:
	if 1073741823 < aU {
		av = as
		h = at
		U = au
		goto t
	}
	b1 = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b1
	if b1 != 0 {
		av = as
		h = at
		U = au
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	av = as
	h = at
	U = au
	goto t
aX:
	bZ = 160
	aT = 0
	ar = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if ar == aT {
		ay = bZ
		az = aT
		aA = i
		goto h
	}
	el = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(el)+112))
	if b0 == 0 {
		ah = bZ
		ai = aT
		K = i
		aj = ar
		goto g
	}
	em = *(*int32)(unsafe.Add(a, uint32(i)))
	as = -1
	aU = em
	at = ar
	au = b0
	goto ab
aY:
	bX = bW + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bX
	bY = 0
	as = bY
	aU = bX
	at = i
	au = bY
	goto ab
ba:
	ak = 161
	al = W
	am = h
	goto q
i:
	b9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b9 {
		goto ac
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ca
	if ca != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ac:
	et = m.G11
	eu = m.G12
	if aV != 0 {
		goto bb
	}
	V = et
bc:
	cb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cb {
		aB = w
		aC = V
		aD = c
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cb + 1
	aB = w
	aC = V
	aD = c
	goto k
a0:
	b7 = m.T0[U].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if b7 != 0 {
		cc = z
		W = b7
		goto a2
	}
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto i
	}
	eq = m.G25
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = Fn838(m, b8, er)
	a = m.M
	if es != 0 {
		goto bd
	}
	ak = 160
	al = w
	am = h
	goto q
V:
	*(*int32)(unsafe.Add(a, uint32(aY))) = b6 + 1
	aZ = aY
	goto W
a1:
	if b3 <= z {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h+16+z<<2)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < b5 {
		aZ = aX
		goto W
	}
	b6 = b5
	aY = aX
	goto V
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
bb:
	V = eu
	goto bc
w:
	goto ba
a3:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto be
	}
	ex = m.G15
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_GivenExceptionMatches(m, ch, ey)
	a = m.M
	if ez == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	ci = Fn817(m, a0)
	a = m.M
	if ci == 0 {
		goto w
	}
	t = ci
	goto X
a4:
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cj {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cj + 1
bf:
	ck = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ck {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = ck + 1
bg:
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		goto ad
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ad:
	Y = a1
	cn = 2
	H = a2
	co = b + 56
	goto a5
a6:
	ct = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= ct {
		cu = ct
		goto a7
	}
	ah = 161
	ai = W
	K = k
	aj = h
	goto g
a8:
	cx = 1
	goto a9
aJ:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto ae
	}
	eI = m.G15
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_GivenExceptionMatches(m, cA, eJ)
	a = m.M
	if eK != 0 {
		goto bh
	}
	d = 165
	e = r
	f = c
	goto a
ae:
	cB = Fn817(m, a3)
	a = m.M
	if cB != 0 {
		u = cB
		goto L
	}
	d = 165
	e = r
	f = c
	goto a
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
aK:
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cC {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cC + 1
bi:
	cD = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cD {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cD + 1
bj:
	cE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cE {
		goto af
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cF
	if cF != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	I = a5
	cG = b + 56
	aa = a4
	cH = 2
	goto aL
aM:
	eN = m.G12
	if g == eN {
		goto ag
	}
	eO = m.G11
	if g == eO {
		goto ag
	}
	eP = m.G5
	if g != eP {
		goto bk
	}
ag:
	eQ = m.G12
	cO = base.B2i32(g == eQ)
bl:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if cO == 0 {
		goto bm
	}
	if 1073741823 < A {
		goto ah
	}
	cP = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cP
	if cP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	cQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[1])))
	a7 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[4])))
	eS = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eR, a7, eS)
	a = m.M
	if ab == 0 {
		goto bn
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cR {
		v = ab
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cR + 1
	v = ab
ai:
	eW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eX = m.G21
	if eW == eX {
		goto bo
	}
	J = 0
	cY = b + 60
	ac = v
	cZ = -2147483647
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	l = Fn811(m, ac, cY, cZ)
	a = m.M
	if J == 0 {
		goto x
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c0 {
		goto x
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c1
	if c1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
x:
	c2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c2 {
		goto aj
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c3
	if c3 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aj:
	if l != 0 {
		goto bq
	}
	d = 167
	e = 0
	f = c
	goto a
bk:
	cM = 0
	cN = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if cM <= cN {
		cO = cN
		goto bl
	}
	ah = 165
	ai = 0
	K = g
	aj = cM
	goto g
bm:
	a8 = 0
	if 1073741823 < A {
		n = a8
		o = g
		p = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
	if A == 1073741823 {
		n = a8
		o = g
		p = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A == 0 {
		bd = g
		goto J
	}
	n = a8
	o = g
	p = c
	goto b
bn:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto ak
	}
	eT = m.G15
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_GivenExceptionMatches(m, cS, eU)
	a = m.M
	if eV != 0 {
		goto br
	}
	d = 167
	e = a6
	f = c
	goto a
ak:
	cT = Fn817(m, a7)
	a = m.M
	if cT != 0 {
		v = cT
		goto ai
	}
	d = 167
	e = a6
	f = c
	goto a
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bo:
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cU {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cU + 1
bs:
	cV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cV {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cV + 1
bt:
	cW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cW {
		goto al
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cX
	if cX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
al:
	J = ba
	cY = b + 56
	ac = a9
	cZ = 2
	goto bp
bq:
	c4 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[8])))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[9])))
	if c5 < 1 {
		goto am
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if eY != 16 {
		goto am
	}
	c6 = m.G1
	c7 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[9]))) = c7
	ad = *(*int32)(unsafe.Add(a, uint32(c6+818932+c7<<2)+832))
	dI = 0
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = dI
	*(*int64)(unsafe.Add(a, uint32(ad))) = dI
	eZ = m.Env.PyObject_Init(m, ad, aw)
	a = m.M
	m.Env.PyObject_GC_Track(m, ad)
	a = m.M
	B = ad
bu:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = l
	dc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dc {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dc + 1
bv:
	e1 = m.G2
	ae = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[10])))
	e3 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[11])))
	e4 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[12])))
	e5 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[13])))
	e6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[14])))
	j = Fn819(m, e2, e1+315, e3, B, e4, e5, e6)
	a = m.M
	if j == 0 {
		af = B
		goto y
	}
	dd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dd {
		goto an
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = de
	if de != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
an:
	df = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < df {
		goto ao
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dg
	if dg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ao:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+60)))
	e8 = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+60)) = uint8(e8)
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dh
	if e7 == dh {
		goto aI
	}
	e9 = m.G1
	fa = m.G24
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	m.Env.PyErr_SetString(m, fb, e9+49784)
	a = m.M
	goto I
y:
	ax = 166
	di = m.G1
	Fn814(m, di+30513, ax, di+3294)
	a = m.M
	bb = 0
	dj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dj {
		ay = ax
		az = bb
		aA = l
		goto h
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dk
	if dk != 0 {
		ay = ax
		az = bb
		aA = l
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	ay = ax
	az = bb
	aA = l
	goto h
am:
	e0 = *(*int32)(unsafe.Add(a, uint32(aw)+152))
	c8 = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, aw, 0)
	a = m.M
	if c8 != 0 {
		B = c8
		goto bu
	}
	c9 = m.G5
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < da {
		af = c9
		goto y
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = da + 1
	af = db
	goto y
aH:
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dp
	dq = 166
	dr = 0
	if dp != 0 {
		d = dq
		e = dr
		f = c
		goto a
	}
	dw = dq
	dx = dr
	dy = j
	goto G
}
func Fn939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var be, dJ, b, dK, aF, aG, bf, dL, dM, y, ao, dN, dO, dP, ap, bg int32
	var E, bh, dQ, aH, dR, L, bi, aq, dS, dT, dU, bj, bk, bl, dV, dW int32
	var dX, bm, q, dY, dZ, aI, aJ, bn, bo, bp, bq, F, N, br, bs, c int32
	var bt, bu, bv, bw, r, bx, d0, aK, d1, O, by, bz, bA, d2, d3, d4 int32
	var aL, d5, P, aM, bB, bC, d6, aN, d7, Q, bD, bE, bF, d8, d9, ea int32
	var aO, eb, R, aP, bG, bH, ec, aQ, ed, S, bI, bJ, ee, ef, eg, bK int32
	var s, eh, ei, aR, aS, bL, bM, bN, bO, G, bP, T, bQ, i, bR, bS int32
	var bT, bU, bV, ej, ek, bW, bX, bY, bZ, aT, ar, el, b0, em, as, aU int32
	var at, au, b1, av, h, U, b2, z, w, aV, en, eo, b3, ep, aW, b4 int32
	var aX, b5, b6, aY, aZ, b7, b8, eq, er, es, b9, ca, et, eu, V, cb int32
	var cc, W, cd, ce, cf, ev, a0, ew, X, cg, ch, ex, ey, ez, ci, t int32
	var eA, eB, a1, a2, cj, ck, cl, cm, Y, cn, H, co, k, cp, cq, cr int32
	var cs, eC, eD, eE, eF, ct, cu, cv, cw, cx, cy, eG, a3, eH, Z, cz int32
	var cA, eI, eJ, eK, cB, u, eL, eM, a4, a5, cC, cD, cE, cF, I, cG int32
	var aa, cH, g, cI, cJ, cK, cL, a6, eN, eO, eP, eQ, cM, cN, cO, A int32
	var cP, cQ, eR, a7, eS, ab, cR, cS, eT, eU, eV, cT, a8, v, eW, eX int32
	var a9, ba, cU, cV, cW, cX, J, cY, ac, cZ, l, c0, c1, c2, c3, c4 int32
	var aw, c5, eY, c6, c7, ad, eZ, e0, c8, c9, da, db, B, dc, e1, ae int32
	var e2, e3, e4, e5, e6, j, dd, de, df, dg, e7, e8, dh, e9, fa, fb int32
	var af, ax, di, bb, dj, dk, ay, az, aA, fc, fd, dl, x, dm, dn, bc int32
	var ag, bd, do, dp, dq, dr, ah, ai, K, aj, ds, dt, ak, al, am, du int32
	var dv, dw, dx, dy, dz, d, e, f, dA, aB, aC, aD, n, o, p, dB int32
	var dC, C, D, dD, dE, aE, dF, dG, dH, an int32
	var fe, dI int64
	_, _, _, _ = dP, dU, eZ, fd
	be = 0
	dJ = m.G0
	b = dJ - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = be
	dK = m.G1
	fe = *(*int64)(unsafe.Add(a, uint32(dK)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fe
	if l3 == be {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF < 0 {
		goto c
	}
	if aF == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 42572
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 95378
	dS = m.G10
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, aq+94797, b)
	a = m.M
c:
	dH = m.G1
	Fn814(m, dH+42549, 171, dH+3294)
	a = m.M
	an = 0
e:
	m.G0 = b + 64
	return an
f:
	if C == 0 {
		goto j
	}
	dD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dD {
		goto j
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dE
	if dE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aE == 0 {
		an = D
		goto e
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dF {
		an = D
		goto e
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dG
	if dG != 0 {
		an = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	an = D
	goto e
b:
	dB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dB {
		C = n
		D = o
		goto f
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dC
	if dC != 0 {
		C = n
		D = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	C = n
	D = o
	goto f
k:
	if aD == 0 {
		C = aB
		D = aC
		goto f
	}
	n = aB
	o = aC
	p = aD
	goto b
a:
	dA = m.G1
	Fn814(m, dA+42549, d, dA+3294)
	a = m.M
	aB = e
	aC = 0
	aD = f
	goto k
B:
	dz = 0
	d = 172
	e = dz
	f = dz
	goto a
l:
	dY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dZ = m.G21
	if dY == dZ {
		goto ar
	}
	F = 0
	N = q
	br = b + 60
	bs = -2147483647
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	c = Fn811(m, N, br, bs)
	a = m.M
	if F == 0 {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		goto m
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	if bu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	bv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bv {
		goto C
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bw
	if bw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
C:
	r = 0
	if c != 0 {
		goto at
	}
	d = 172
	e = r
	f = 0
	goto a
au:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto av
	}
	dV = m.G15
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_GivenExceptionMatches(m, bl, dW)
	a = m.M
	if dX == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bm = Fn817(m, aH)
	a = m.M
	if bm == 0 {
		goto B
	}
	q = bm
	goto l
aw:
	if y == 0 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bj {
		goto c
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bk
	if bk != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
n:
	bh = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[1])))
	aH = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[2])))
	dR = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dQ, aH, dR)
	a = m.M
	if L == 0 {
		goto au
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		q = L
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bi + 1
	q = L
	goto l
z:
	if l2 != 1 {
		goto aq
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bg {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bg + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	E = ap
	goto n
A:
	dL = m.G1
	dM = Fn915(m, l3, l1+l2<<2, b+56, b+52, l2, aF, dL+42572)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dM < 0 {
		goto aw
	}
	if l2 != 0 {
		E = y
		goto n
	}
	if y != 0 {
		E = y
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 42572
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 95378
	dN = m.G10
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, ao+94797, b+32)
	a = m.M
	goto c
ap:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bf {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bf + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	goto A
ar:
	aI = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bn {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bn + 1
az:
	bo = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bo {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bo + 1
aA:
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto D
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	F = aJ
	N = aI
	br = b + 56
	bs = 2
	goto as
at:
	bx = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[1])))
	aK = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[3])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d0, aK, d1)
	a = m.M
	if O == 0 {
		goto aB
	}
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if by < 1073741824 {
		goto aC
	}
	if c != O {
		goto o
	}
d:
	bH = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[1])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[4])))
	ed = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, ec, aQ, ed)
	a = m.M
	if S == 0 {
		goto aD
	}
	bI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bI {
		s = S
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bI + 1
	s = S
E:
	eh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ei = m.G21
	if eh == ei {
		goto aE
	}
	G = 0
	bP = b + 60
	T = s
	bQ = -2147483647
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	i = Fn811(m, T, bP, bQ)
	a = m.M
	if G == 0 {
		goto p
	}
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bR {
		goto p
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bS
	if bS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	bT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bT {
		goto F
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bU
	if bU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
F:
	if i != 0 {
		goto aG
	}
	d = 175
	e = 0
	f = c
	goto a
G:
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
	d = dw
	e = dx
	f = c
	goto a
q:
	du = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < du {
		d = ak
		e = al
		f = c
		goto a
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dv
	if dv != 0 {
		d = ak
		e = al
		f = c
		goto a
	}
	dw = ak
	dx = al
	dy = am
	goto G
g:
	ds = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ds {
		goto H
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dt
	if dt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	if aj == 0 {
		d = ah
		e = ai
		f = c
		goto a
	}
	ak = ah
	al = ai
	am = aj
	goto q
I:
	do = *(*int32)(unsafe.Add(a, uint32(j)))
	if do <= 1073741823 {
		goto aH
	}
	d = 181
	e = 0
	f = c
	goto a
J:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	n = 0
	o = bd
	p = c
	goto b
aI:
	fc = m.G5
	fd = Fn832(m, j, fc, b+56)
	a = m.M
	dl = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+60)) = uint8(dl)
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == dl {
		goto I
	}
	dm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dm {
		goto K
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dn
	if dn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	bc = 0
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ag {
		n = bc
		o = x
		p = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ag + 1
	if ag == 1073741823 {
		n = bc
		o = x
		p = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ag
	if ag != 0 {
		n = bc
		o = x
		p = c
		goto b
	}
	bd = x
	goto J
h:
	ah = ay
	ai = az
	K = aA
	aj = 0
	goto g
r:
	cy = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[1])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[5])))
	eH = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eG, a3, eH)
	a = m.M
	if Z == 0 {
		goto aJ
	}
	cz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cz {
		u = Z
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cz + 1
	u = Z
L:
	eL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eM = m.G21
	if eL == eM {
		goto aK
	}
	I = 0
	cG = b + 60
	aa = u
	cH = -2147483647
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	g = Fn811(m, aa, cG, cH)
	a = m.M
	if I == 0 {
		goto s
	}
	cI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cI {
		goto s
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cJ
	if cJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	cK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cK {
		goto M
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cL
	if cL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
M:
	a6 = 0
	if g != 0 {
		goto aM
	}
	d = 180
	e = a6
	f = c
	goto a
o:
	bC = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[1])))
	aN = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[6])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aN, d7)
	a = m.M
	if Q == 0 {
		goto aN
	}
	bD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bD < 1073741824 {
		goto aO
	}
	if c == Q {
		goto d
	}
	goto r
N:
	if 1073741823 < aM {
		goto O
	}
	bB = aM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bB
	if bB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	if c != P {
		goto o
	}
	goto d
aB:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto P
	}
	d2 = m.G15
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, bA, d3)
	a = m.M
	if d4 != 0 {
		goto aP
	}
	d = 173
	e = r
	f = c
	goto a
aC:
	bz = by + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	P = O
	aM = bz
	goto N
P:
	aL = Fn817(m, aK)
	a = m.M
	if aL != 0 {
		goto aQ
	}
	d = 173
	e = r
	f = c
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aQ:
	d5 = *(*int32)(unsafe.Add(a, uint32(aL)))
	P = aL
	aM = d5
	goto N
O:
	if c == P {
		goto d
	}
	goto o
Q:
	if 1073741823 < aP {
		goto R
	}
	bG = aP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bG
	if bG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	if c != R {
		goto r
	}
	goto d
aN:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto S
	}
	d8 = m.G15
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, bF, d9)
	a = m.M
	if ea != 0 {
		goto aR
	}
	d = 173
	e = r
	f = c
	goto a
aO:
	bE = bD + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bE
	R = Q
	aP = bE
	goto Q
S:
	aO = Fn817(m, aN)
	a = m.M
	if aO != 0 {
		goto aS
	}
	d = 173
	e = r
	f = c
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aS:
	eb = *(*int32)(unsafe.Add(a, uint32(aO)))
	R = aO
	aP = eb
	goto Q
R:
	if c != R {
		goto r
	}
	goto d
aD:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto T
	}
	ee = m.G15
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, bJ, ef)
	a = m.M
	if eg != 0 {
		goto aT
	}
	d = 175
	e = r
	f = c
	goto a
T:
	bK = Fn817(m, aQ)
	a = m.M
	if bK != 0 {
		s = bK
		goto E
	}
	d = 175
	e = r
	f = c
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aE:
	aR = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bL {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bL + 1
aU:
	bM = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bM {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bM + 1
aV:
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bN {
		goto U
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bO
	if bO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	G = aS
	bP = b + 56
	T = aR
	bQ = 2
	goto aF
aG:
	bV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ej = m.G30
	if bV == ej {
		goto aW
	}
	ek = m.G31
	if bV != ek {
		goto aX
	}
aW:
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	if bW <= 1073741823 {
		goto aY
	}
	av = 0
	h = i
	U = 0
t:
	b2 = 0
	z = av
	w = b2
	aV = b2
aZ:
	if U != 0 {
		goto a0
	}
	en = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eo = m.G30
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if en != eo {
		goto a1
	}
	if b3 <= z {
		goto i
	}
	ep = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ep+z<<2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if b4 < 1073741824 {
		b6 = b4
		aY = aW
		goto V
	}
	aZ = aW
W:
	cc = z + 1
	W = aZ
a2:
	if w == 0 {
		goto u
	}
	cd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cd {
		goto u
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ce
	if ce != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	cf = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[1])))
	a0 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[15])))
	ew = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, ev, a0, ew)
	a = m.M
	if X == 0 {
		goto a3
	}
	cg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cg {
		t = X
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cg + 1
	t = X
X:
	eA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eB = m.G21
	if eA == eB {
		goto a4
	}
	Y = t
	cn = -2147483647
	H = 0
	co = b + 60
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	k = Fn811(m, Y, co, cn)
	a = m.M
	if H == 0 {
		goto v
	}
	cp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cp {
		goto v
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cq
	if cq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	cr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cr {
		goto Y
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cs
	if cs != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Y:
	if k == 0 {
		goto w
	}
	eC = m.G12
	if k == eC {
		goto Z
	}
	eD = m.G11
	if k == eD {
		goto Z
	}
	eE = m.G5
	if k != eE {
		goto a6
	}
Z:
	eF = m.G12
	cu = base.B2i32(k == eF)
a7:
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cv {
		goto aa
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cw
	if cw != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	if cu != 0 {
		goto a8
	}
	cx = aV
a9:
	z = cc
	w = W
	aV = cx
	goto aZ
ab:
	if 1073741823 < aU {
		av = as
		h = at
		U = au
		goto t
	}
	b1 = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b1
	if b1 != 0 {
		av = as
		h = at
		U = au
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	av = as
	h = at
	U = au
	goto t
aX:
	bZ = 175
	aT = 0
	ar = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if ar == aT {
		ay = bZ
		az = aT
		aA = i
		goto h
	}
	el = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(el)+112))
	if b0 == 0 {
		ah = bZ
		ai = aT
		K = i
		aj = ar
		goto g
	}
	em = *(*int32)(unsafe.Add(a, uint32(i)))
	as = -1
	aU = em
	at = ar
	au = b0
	goto ab
aY:
	bX = bW + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bX
	bY = 0
	as = bY
	aU = bX
	at = i
	au = bY
	goto ab
ba:
	ak = 176
	al = W
	am = h
	goto q
i:
	b9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b9 {
		goto ac
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ca
	if ca != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ac:
	et = m.G11
	eu = m.G12
	if aV != 0 {
		goto bb
	}
	V = et
bc:
	cb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cb {
		aB = w
		aC = V
		aD = c
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cb + 1
	aB = w
	aC = V
	aD = c
	goto k
a0:
	b7 = m.T0[U].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if b7 != 0 {
		cc = z
		W = b7
		goto a2
	}
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto i
	}
	eq = m.G25
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = Fn838(m, b8, er)
	a = m.M
	if es != 0 {
		goto bd
	}
	ak = 175
	al = w
	am = h
	goto q
V:
	*(*int32)(unsafe.Add(a, uint32(aY))) = b6 + 1
	aZ = aY
	goto W
a1:
	if b3 <= z {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h+16+z<<2)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < b5 {
		aZ = aX
		goto W
	}
	b6 = b5
	aY = aX
	goto V
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
bb:
	V = eu
	goto bc
w:
	goto ba
a3:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto be
	}
	ex = m.G15
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_GivenExceptionMatches(m, ch, ey)
	a = m.M
	if ez == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	ci = Fn817(m, a0)
	a = m.M
	if ci == 0 {
		goto w
	}
	t = ci
	goto X
a4:
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cj {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cj + 1
bf:
	ck = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ck {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = ck + 1
bg:
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		goto ad
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ad:
	Y = a1
	cn = 2
	H = a2
	co = b + 56
	goto a5
a6:
	ct = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= ct {
		cu = ct
		goto a7
	}
	ah = 176
	ai = W
	K = k
	aj = h
	goto g
a8:
	cx = 1
	goto a9
aJ:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto ae
	}
	eI = m.G15
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_GivenExceptionMatches(m, cA, eJ)
	a = m.M
	if eK != 0 {
		goto bh
	}
	d = 180
	e = r
	f = c
	goto a
ae:
	cB = Fn817(m, a3)
	a = m.M
	if cB != 0 {
		u = cB
		goto L
	}
	d = 180
	e = r
	f = c
	goto a
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
aK:
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cC {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cC + 1
bi:
	cD = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cD {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cD + 1
bj:
	cE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cE {
		goto af
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cF
	if cF != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	I = a5
	cG = b + 56
	aa = a4
	cH = 2
	goto aL
aM:
	eN = m.G12
	if g == eN {
		goto ag
	}
	eO = m.G11
	if g == eO {
		goto ag
	}
	eP = m.G5
	if g != eP {
		goto bk
	}
ag:
	eQ = m.G12
	cO = base.B2i32(g == eQ)
bl:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if cO == 0 {
		goto bm
	}
	if 1073741823 < A {
		goto ah
	}
	cP = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cP
	if cP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	cQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[1])))
	a7 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[4])))
	eS = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eR, a7, eS)
	a = m.M
	if ab == 0 {
		goto bn
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cR {
		v = ab
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cR + 1
	v = ab
ai:
	eW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eX = m.G21
	if eW == eX {
		goto bo
	}
	J = 0
	cY = b + 60
	ac = v
	cZ = -2147483647
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	l = Fn811(m, ac, cY, cZ)
	a = m.M
	if J == 0 {
		goto x
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c0 {
		goto x
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c1
	if c1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
x:
	c2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c2 {
		goto aj
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c3
	if c3 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aj:
	if l != 0 {
		goto bq
	}
	d = 182
	e = 0
	f = c
	goto a
bk:
	cM = 0
	cN = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if cM <= cN {
		cO = cN
		goto bl
	}
	ah = 180
	ai = 0
	K = g
	aj = cM
	goto g
bm:
	a8 = 0
	if 1073741823 < A {
		n = a8
		o = g
		p = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
	if A == 1073741823 {
		n = a8
		o = g
		p = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A == 0 {
		bd = g
		goto J
	}
	n = a8
	o = g
	p = c
	goto b
bn:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto ak
	}
	eT = m.G15
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_GivenExceptionMatches(m, cS, eU)
	a = m.M
	if eV != 0 {
		goto br
	}
	d = 182
	e = a6
	f = c
	goto a
ak:
	cT = Fn817(m, a7)
	a = m.M
	if cT != 0 {
		v = cT
		goto ai
	}
	d = 182
	e = a6
	f = c
	goto a
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bo:
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cU {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cU + 1
bs:
	cV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cV {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cV + 1
bt:
	cW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cW {
		goto al
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cX
	if cX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
al:
	J = ba
	cY = b + 56
	ac = a9
	cZ = 2
	goto bp
bq:
	c4 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[16])))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[17])))
	if c5 < 1 {
		goto am
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if eY != 16 {
		goto am
	}
	c6 = m.G1
	c7 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[17]))) = c7
	ad = *(*int32)(unsafe.Add(a, uint32(c6+818932+c7<<2)+868))
	dI = 0
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = dI
	*(*int64)(unsafe.Add(a, uint32(ad))) = dI
	eZ = m.Env.PyObject_Init(m, ad, aw)
	a = m.M
	m.Env.PyObject_GC_Track(m, ad)
	a = m.M
	B = ad
bu:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = l
	dc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dc {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dc + 1
bv:
	e1 = m.G2
	ae = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[10])))
	e3 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[18])))
	e4 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[12])))
	e5 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[19])))
	e6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[14])))
	j = Fn819(m, e2, e1+316, e3, B, e4, e5, e6)
	a = m.M
	if j == 0 {
		af = B
		goto y
	}
	dd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dd {
		goto an
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = de
	if de != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
an:
	df = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < df {
		goto ao
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dg
	if dg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ao:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+60)))
	e8 = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+60)) = uint8(e8)
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dh
	if e7 == dh {
		goto aI
	}
	e9 = m.G1
	fa = m.G24
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	m.Env.PyErr_SetString(m, fb, e9+49784)
	a = m.M
	goto I
y:
	ax = 181
	di = m.G1
	Fn814(m, di+30573, ax, di+3294)
	a = m.M
	bb = 0
	dj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dj {
		ay = ax
		az = bb
		aA = l
		goto h
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dk
	if dk != 0 {
		ay = ax
		az = bb
		aA = l
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	ay = ax
	az = bb
	aA = l
	goto h
am:
	e0 = *(*int32)(unsafe.Add(a, uint32(aw)+152))
	c8 = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, aw, 0)
	a = m.M
	if c8 != 0 {
		B = c8
		goto bu
	}
	c9 = m.G5
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < da {
		af = c9
		goto y
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = da + 1
	af = db
	goto y
aH:
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dp
	dq = 181
	dr = 0
	if dp != 0 {
		d = dq
		e = dr
		f = c
		goto a
	}
	dw = dq
	dx = dr
	dy = j
	goto G
}
func Fn1466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, cm, b, cn, aa, ab, aw, co, cp, s, R, cq, cr, cs, S, ax int32
	var e, ay, ct, ac, cu, F, az, T, cv, cw, cx, aA, aB, aC, cy, cz int32
	var cA, aD, h, cB, aE, cC, aF, cD, cE, i, aG, aH, aI, cF, cG, ad int32
	var ae, aJ, aK, aL, aM, G, aN, v, aO, cH, af, aP, aQ, aR, aS, cI int32
	var aT, cJ, ag, cK, H, aU, aV, cL, cM, cN, cO, cP, aW, j, cQ, cR int32
	var ah, ai, aX, aY, aZ, a0, w, a1, I, a2, a3, k, a4, a5, a6, a7 int32
	var aj, cS, cT, a8, cU, a9, cV, ba, cW, ak, cX, J, bb, bc, cY, cZ int32
	var c0, bd, be, f, c1, bf, c2, bg, c3, c4, l, U, bh, c5, c6, al int32
	var am, bi, bj, bk, bl, K, x, bm, bn, V, bo, bp, bq, br, bs, bt int32
	var c, bu, c7, bv, c8, bw, c9, da, y, db, dc, an, bx, by, bz, bA int32
	var dd, bB, de, ao, df, L, bC, bD, dg, dh, di, dj, dk, bE, bF, bG int32
	var bH, g, dl, bI, dm, bJ, dn, do, z, dp, dq, dr, ap, aq, bK, bL int32
	var bM, bN, bO, N, A, bP, d, bQ, bR, bS, bT, bU, bV, ds, bW, dt int32
	var bX, du, bY, dv, dw, bZ, dx, b0, dy, dz, n, dA, b1, b2, b3, ar int32
	var W, b4, as, b5, X, b6, b7, b8, O, P, B, Y, b9, ca, cb, cc int32
	var cd, at, au, o, p, q, ce, C, D, E, cf, cg, t, u, ch, ci int32
	var r, Z, cj, ck, cl, Q int32
	var dB int64
	_, _ = cs, cx
	av = 0
	cm = m.G0
	b = cm - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	cn = m.G1
	dB = *(*int64)(unsafe.Add(a, uint32(cn)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dB
	if l3 == av {
		goto t
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto b
	}
	if aa == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 54921
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 95378
	cv = m.G10
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, T+94797, b)
	a = m.M
b:
	cl = m.G1
	Fn1317(m, cl+54878, 90, cl+873)
	a = m.M
	Q = 0
d:
	m.G0 = b + 64
	return Q
c:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Z == 0 {
		Q = r
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cj {
		Q = r
		goto d
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ck
	if ck != 0 {
		Q = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	Q = r
	goto d
e:
	if t == 0 {
		r = u
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ch {
		r = u
		goto c
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	if ci != 0 {
		r = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	r = u
	goto c
f:
	cf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cf {
		t = C
		u = E
		goto e
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cg
	if cg != 0 {
		t = C
		u = E
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	t = C
	u = E
	goto e
a:
	ce = m.G1
	Fn1317(m, ce+54878, q, ce+873)
	a = m.M
	C = o
	D = p
	E = 0
	goto f
i:
	o = 0
	p = at
	q = au
	goto a
v:
	at = cd
	au = 93
	goto i
g:
	b9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b9 {
		goto w
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ca
	if ca != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	cb = m.G1
	Fn1317(m, cb+54878, Y, cb+873)
	a = m.M
	cc = 0
	if P != 0 {
		C = O
		D = P
		E = cc
		goto f
	}
	t = O
	u = cc
	goto e
x:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	if b7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	b8 = 98
	if n == 0 {
		o = d
		p = c
		q = b8
		goto a
	}
	O = d
	P = c
	B = n
	Y = b8
	goto g
j:
	C = X
	D = c
	E = X
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(as))) = b5 + 1
	X = as
	goto j
A:
	b4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b4 {
		X = W
		goto j
	}
	as = W
	b5 = b4
	goto z
k:
	dl = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[24])))
	dm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if bJ == 0 {
		goto X
	}
	dn = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, e, bI)
	a = m.M
	z = dn
Y:
	dp = m.G5
	if z != 0 {
		goto Z
	}
	O = dp
	P = c
	B = g
	Y = 98
	goto g
aa:
	if 1073741823 < U {
		goto B
	}
	bF = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	if bF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	bG = m.G1
	Fn1317(m, bG+54878, 94, bG+873)
	a = m.M
	bH = 0
	C = bH
	D = k
	E = bH
	goto f
h:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bu + 1
ab:
	c7 = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[25])))
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if bw == 0 {
		goto ac
	}
	c9 = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, e, bv)
	a = m.M
	y = c9
ad:
	if y != 0 {
		goto ae
	}
	O = 0
	P = c
	B = c
	Y = 96
	goto g
l:
	c1 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[26])))
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if bg == 0 {
		goto af
	}
	c3 = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, f, bf)
	a = m.M
	l = c3
ag:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == 0 {
		goto aa
	}
	if 1073741823 < U {
		goto C
	}
	bh = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	c5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c6 = m.G21
	if c5 == c6 {
		goto ah
	}
	K = l
	x = 0
	bm = b + 60
	bn = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	V = Fn1313(m, K, bm, bn)
	a = m.M
	if x == 0 {
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bo {
		goto m
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bp
	if bp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	bq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bq {
		goto D
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = br
	if br != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	if V != 0 {
		goto aj
	}
	at = k
	au = 94
	goto i
n:
	be = m.G1
	Fn1317(m, be+54878, 91, be+873)
	a = m.M
	r = 0
	goto c
o:
	cB = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[23])))
	cC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if aF == 0 {
		goto ak
	}
	cD = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, h, aE)
	a = m.M
	i = cD
al:
	if i != 0 {
		goto am
	}
	aG = 0
	O = aG
	P = aG
	B = h
	Y = 91
	goto g
an:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto ao
	}
	cy = m.G15
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_GivenExceptionMatches(m, aC, cz)
	a = m.M
	if cA == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	aD = Fn1320(m, ac)
	a = m.M
	if aD == 0 {
		goto n
	}
	h = aD
	goto o
ap:
	if s == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
p:
	ay = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[21])))
	ac = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[22])))
	cu = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, ct, ac, cu)
	a = m.M
	if F == 0 {
		goto an
	}
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < az {
		h = F
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = az + 1
	h = F
	goto o
t:
	if l2 != 1 {
		goto W
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ax {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ax + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	e = S
	goto p
u:
	co = m.G1
	cp = Fn1445(m, l3, l1+l2<<2, b+56, b+52, l2, aa, co+54921)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cp < 0 {
		goto ap
	}
	if l2 != 0 {
		e = s
		goto p
	}
	if s != 0 {
		e = s
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 54921
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 95378
	cq = m.G10
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, R+94797, b+32)
	a = m.M
	goto b
V:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aw {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aw + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	goto u
ak:
	cE = m.Env.PyObject_GetAttr(m, h, aE)
	a = m.M
	i = cE
	goto al
am:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto E
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	cF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cG = m.G21
	if cF == cG {
		goto as
	}
	G = i
	aN = b + 60
	v = 0
	aO = -2147483647
at:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	af = Fn1313(m, G, aN, aO)
	a = m.M
	if v == 0 {
		goto q
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		goto q
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aR {
		goto F
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aS
	if aS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	if af == 0 {
		goto n
	}
	cI = m.G5
	if af != cI {
		c = af
		goto h
	}
	aT = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[21])))
	ag = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[27])))
	cK = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cJ, ag, cK)
	a = m.M
	if H == 0 {
		goto au
	}
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		j = H
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aU + 1
	j = H
G:
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cR = m.G21
	if cQ == cR {
		goto av
	}
	w = 0
	a1 = b + 60
	I = j
	a2 = -2147483648
aw:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	k = Fn1313(m, I, a1, a2)
	a = m.M
	if w == a3 {
		goto r
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a4 {
		goto r
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a5
	if a5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a6 {
		goto H
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a7
	if a7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	aj = 0
	cS = m.G5
	if k != 0 {
		goto ax
	}
	o = aj
	p = cS
	q = 93
	goto a
as:
	ad = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aJ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aJ + 1
ay:
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aK {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aK + 1
az:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto I
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	if aM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	G = ad
	aN = b + 56
	v = ae
	aO = 2
	goto at
au:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto aA
	}
	cL = m.G15
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.G5
	cO = m.Env.PyErr_GivenExceptionMatches(m, aV, cM)
	a = m.M
	if cO == 0 {
		cd = cN
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	cP = m.G5
	aW = Fn1320(m, ag)
	a = m.M
	if aW == 0 {
		cd = cP
		goto v
	}
	j = aW
	goto G
av:
	ah = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aX {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aX + 1
aB:
	aY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aY {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aY + 1
aC:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto J
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a0
	if a0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	w = ai
	a1 = b + 56
	I = ah
	a2 = 1
	goto aw
ax:
	cT = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < a8 {
		goto K
	}
	cU = m.G5
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = a9
	if a9 != 0 {
		goto K
	}
	cV = m.G5
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
K:
	ba = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[21])))
	ak = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[22])))
	cX = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, cW, ak, cX)
	a = m.M
	if J == 0 {
		goto aD
	}
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		f = J
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bb + 1
	f = J
	goto l
aD:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto L
	}
	cY = m.G15
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_GivenExceptionMatches(m, bc, cZ)
	a = m.M
	if c0 != 0 {
		goto aE
	}
	o = aj
	p = k
	q = 94
	goto a
L:
	bd = Fn1320(m, ak)
	a = m.M
	if bd != 0 {
		f = bd
		goto l
	}
	o = aj
	p = k
	q = 94
	goto a
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
af:
	c4 = m.Env.PyObject_GetAttr(m, f, bf)
	a = m.M
	l = c4
	goto ag
ah:
	al = *(*int32)(unsafe.Add(a, uint32(l)+8))
	am = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bi {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bi + 1
aF:
	bj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bj {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bj + 1
aG:
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto M
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	K = al
	x = am
	bm = b + 56
	bn = 2
	goto ai
aj:
	bs = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bs {
		c = k
		goto h
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bt
	if bt != 0 {
		c = k
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	c = k
	goto h
ac:
	da = m.Env.PyObject_GetAttr(m, e, bv)
	a = m.M
	y = da
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	an = m.Env.PyObject_VectorcallMethod(m, dc, b+56, int32(-2147483646), int32(0))
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto N
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	bz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bz {
		goto O
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bA
	if bA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	if an == 0 {
		at = c
		au = 96
		goto i
	}
	dd = m.G5
	if an != dd {
		W = an
		goto A
	}
	bB = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[21])))
	ao = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[28])))
	df = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, de, ao, df)
	a = m.M
	if L == 0 {
		goto aH
	}
	bC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bC {
		g = L
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bC + 1
	g = L
	goto k
aH:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto P
	}
	dg = m.G15
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.G5
	dj = m.Env.PyErr_GivenExceptionMatches(m, bD, dh)
	a = m.M
	if dj != 0 {
		goto aI
	}
	o = di
	p = c
	q = 98
	goto a
P:
	dk = m.G5
	bE = Fn1320(m, ao)
	a = m.M
	if bE != 0 {
		g = bE
		goto k
	}
	o = dk
	p = c
	q = 98
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
X:
	do = m.Env.PyObject_GetAttr(m, e, bI)
	a = m.M
	z = do
	goto Y
Z:
	dq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dr = m.G21
	if dq == dr {
		goto aJ
	}
	bO = b + 60
	N = g
	A = 0
	bP = -2147483647
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	d = Fn1313(m, N, bO, bP)
	a = m.M
	if A == 0 {
		goto s
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bQ {
		goto s
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bR
	if bR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	bS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bS {
		goto Q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bT
	if bT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	bU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bU {
		goto R
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bV
	if bV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
R:
	ds = m.G5
	if d != 0 {
		goto aL
	}
	o = ds
	p = c
	q = 98
	goto a
aJ:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bK {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bK + 1
aM:
	bL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bL {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bL + 1
aN:
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bM {
		goto S
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bN
	if bN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
S:
	bO = b + 56
	N = ap
	A = aq
	bP = 2
	goto aK
aL:
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bW {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bW + 1
aO:
	dt = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < bX {
		goto T
	}
	du = m.G5
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = bY
	if bY != 0 {
		goto T
	}
	dv = m.G5
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
T:
	dw = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[25])))
	dx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if b0 == 0 {
		goto aP
	}
	dy = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, e, bZ)
	a = m.M
	n = dy
aQ:
	if n == 0 {
		goto x
	}
	dA = m.Env.PyObject_SetItem(m, c, n, d)
	a = m.M
	if dA < 0 {
		goto x
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b1 {
		goto U
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b2
	if b2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
U:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		X = d
		goto j
	}
	ar = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		as = d
		b5 = ar
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	W = d
	goto A
aP:
	dz = m.Env.PyObject_GetAttr(m, e, bZ)
	a = m.M
	n = dz
	goto aQ
}
func Fn2629(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, dV, b, c, dW, dX, a8, dY, dZ, d0, a9, d1, aB, d2, U, ba int32
	var bb, d3, d4, d5, aC, aD, aE, bc, bd, be, bf, bg, d6, d7, bh, d8 int32
	var aF, aG, aH, bi, bj, bk, t, d9, ea, ag, aI, bl, bm, bn, bo, I int32
	var V, bp, bq, br, y, bs, bt, bu, bv, bw, aJ, eb, bx, by, z, ec int32
	var bz, bA, bB, u, ed, bC, bD, A, bE, bF, bG, ah, ee, bH, B, ef int32
	var ai, aK, bI, bJ, bK, bL, J, W, bM, bN, bO, K, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, eg, eh, aj, bX, bY, aL, X, l, bZ, b0, ei, aM int32
	var C, ej, b1, aN, b2, aO, b3, ek, o, p, q, b4, el, b5, aP, em int32
	var b6, en, eo, v, ak, ep, eq, er, al, b7, D, b8, es, et, eu, L int32
	var b9, ca, cb, cc, cd, ce, cf, aQ, cg, ch, Y, Z, aa, ab, ci, cj int32
	var ck, cl, cm, cn, am, co, cp, cq, i, j, f, k, E, cr, ev, ew int32
	var ex, N, ey, cs, ez, eA, eB, ct, eC, eD, eE, eF, F, cu, cv, cw int32
	var cx, cy, cz, cA, eG, cB, eH, cC, eI, eJ, n, w, ac, O, x, eK int32
	var eL, eM, eN, eO, aR, cD, cE, eP, eQ, eR, eS, aS, r, P, s, cF int32
	var an, cG, cH, cI, cJ, ao, cK, cL, ap, cM, cN, cO, aq, cP, cQ, cR int32
	var ar, cS, cT, cU, as, cV, cW, cX, cY, cZ, c0, c1, c2, c3, e, eT int32
	var c4, eU, c5, eV, eW, eX, c6, eY, eZ, e0, e1, G, c7, c8, c9, da int32
	var db, dc, dd, e2, at, de, df, aT, aU, dg, dh, di, e3, e4, e5, H int32
	var aV, dj, dk, e6, e7, d, au, dl, dm, av, dn, do, aw, dp, dq, e8 int32
	var dr, ds, e9, g, fa, h, fb, fc, fd, fe, dt, ff, du, aW, dv, aX int32
	var aY, dw, dx, aZ, dy, fg, ad, dz, a0, a1, dA, fh, dB, a2, Q, fi int32
	var fj, fk, ax, a3, dC, a4, dD, fl, dE, a5, dF, fm, dG, ae, a6, fn int32
	var a7, ay, dH, dI, az, dJ, dK, dL, fo, fp, R, af, dM, dN, fq, fr int32
	var dO, dP, dQ, dR, S, fs, dS, dT int32
	var dU, aA, ft int64
	T = 0
	dV = m.G0
	b = dV - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dW {
	case 0:
		goto an
	case 1:
		goto ao
	case 2:
		goto ap
	case 3:
		goto aq
	case 4:
		goto ar
	default:
		dS = b
		dT = T
	}
as:
	m.G0 = dS + 64
	return dT
f:
	fs = *(*int32)(unsafe.Add(a, uint32(S)+52))
	dS = S
	dT = fs
	goto as
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2545(m, l0)
	a = m.M
	S = b
	goto f
a:
	au = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if au == 0 {
		goto m
	}
	dl = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dl {
		goto m
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dm
	if dm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
m:
	av = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if av == 0 {
		goto n
	}
	dn = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dn {
		goto n
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = do
	if do != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aw == 0 {
		goto o
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dp {
		goto o
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dq
	if dq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
o:
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if e8 == 0 {
		goto l
	}
	dr = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+88))
	if ds != 0 {
		goto at
	}
	g = 0
au:
	fa = m.G25
	h = *(*int32)(unsafe.Add(a, uint32(fa)))
	if g == h {
		goto av
	}
	fb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+84))
	if -1 < fc {
		goto p
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if fd&64 == 0 {
		goto p
	}
	fe = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(fe)+84))
	if -1 < dt {
		goto I
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ff&64 == 0 {
		goto I
	}
	du = 1
	if g == h {
		ad = du
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if aW == 0 {
		goto aw
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if 1 <= dv {
		goto ax
	}
	dz = 0
ay:
	a7 = dz
J:
	if a7 == 0 {
		goto d
	}
av:
	Fn2631(m, dr, b+16, b+60, b+56)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ay == 0 {
		goto q
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dH {
		goto q
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dI
	if dI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
q:
	az = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if az == 0 {
		goto r
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dJ {
		goto r
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dK
	if dK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
r:
	dL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dL + 42710
	fo = m.G6
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	R = m.Env.PyObject_CallFunction(m, fp, dL+24961, b)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if R != 0 {
		goto az
	}
	if af == 0 {
		goto d
	}
	dM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dM {
		goto d
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dN
	if dN == 0 {
		dQ = af
		goto K
	}
d:
	dR = m.G1
	Fn2536(m, dR+82336, d, dR+2912)
	a = m.M
	goto l
aA:
	e6 = m.G4
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	m.Env.PyErr_SetObject(m, e7, by)
	a = m.M
	d = aJ
	goto a
h:
	aV = 16
	dj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dj {
		d = aV
		goto a
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dk
	if dk != 0 {
		d = aV
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	d = aV
	goto a
aB:
	e4 = m.G4
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	m.Env.PyErr_SetObject(m, e5, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	H = u
	goto h
i:
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < di {
		goto l
	}
	e3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e3))) = di + 1
	goto l
L:
	if 1073741823 < aU {
		goto i
	}
	dg = aU + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dg
	if dg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto i
b:
	if e == 0 {
		goto i
	}
	eT = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[29])))
	eU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(eU)+64))
	if c5 != 0 {
		goto aC
	}
	eV = m.Env.PyObject_Call(m, e, c4, int32(0))
	a = m.M
	G = eV
M:
	c7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c7 {
		goto N
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c8
	if c8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	c9 = 16
	if G == 0 {
		d = c9
		goto a
	}
	da = Fn2630(m, l0, G, b+52)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < db {
		goto O
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dc
	if dc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	if da == 1 {
		goto aD
	}
	if da != 0 {
		d = c9
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	e2 = *(*int32)(unsafe.Add(a, uint32(dd)))
	aT = dd
	aU = e2
	goto L
P:
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	e = c2
	goto b
aE:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ap == 0 {
		goto s
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cM {
		goto s
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cN
	if cN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
s:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cO
	aq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aq == cO {
		goto t
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cP {
		goto t
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cQ
	if cQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
t:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cR
	ar = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ar == cR {
		goto u
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cS {
		goto u
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cT
	if cT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
u:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	as = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = ac
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cV
	if as == cV {
		goto v
	}
	cW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cW {
		goto v
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cX
	if cX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
v:
	if w == 0 {
		goto w
	}
	cY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cY {
		goto w
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cZ
	if cZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	if x == 0 {
		e = O
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c0 {
		e = O
		goto b
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c1
	if c1 != 0 {
		e = O
		goto b
	}
	c2 = O
	c3 = x
	goto P
e:
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	an = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = P
	if an == 0 {
		goto x
	}
	cG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cG {
		goto x
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cH
	if cH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
x:
	if r == 0 {
		goto y
	}
	cI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cI {
		goto y
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cJ
	if cJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	ao = 16
	if s == 0 {
		d = ao
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cK {
		d = ao
		goto a
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cL
	if cL != 0 {
		d = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = ao
	goto a
z:
	eK = m.G12
	if n == eK {
		goto Q
	}
	eL = m.G11
	if n == eL {
		goto Q
	}
	eM = m.G5
	if n != eM {
		goto aF
	}
Q:
	eN = m.G12
	aR = base.B2i32(n == eN)
aG:
	cD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cD {
		goto R
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cE
	if cE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	if aR < 0 {
		r = w
		P = ac
		s = x
		goto e
	}
	if aR != 0 {
		goto aE
	}
	eP = m.Env.PyThreadState_Get(m)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2562(m, eP, eQ, eR, eS)
	a = m.M
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aS
	r = w
	P = ac
	s = x
	goto e
c:
	cr = m.G1
	Fn2536(m, cr+82149, E, cr+2912)
	a = m.M
	Fn2631(m, l1, b+40, b+48, b+44)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ex
	N = m.Env.PyTuple_FromArray(m, b+16, int32(3))
	a = m.M
	if N == 0 {
		r = i
		P = j
		s = k
		goto e
	}
	ey = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(ey)+64))
	if cs != 0 {
		goto aH
	}
	ez = m.Env.PyObject_Call(m, f, N, int32(0))
	a = m.M
	F = ez
S:
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cu {
		goto T
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cv
	if cv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	cw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cw {
		goto U
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cx
	if cx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
U:
	if F == 0 {
		r = i
		P = j
		s = k
		goto e
	}
	cy = Fn2630(m, l0, F, b+52)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cz {
		goto V
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cA
	if cA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
V:
	if cy == 1 {
		goto aI
	}
	if cy != 0 {
		r = i
		P = j
		s = k
		goto e
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cB
	n = eG
	w = i
	ac = j
	O = cB
	x = k
	goto z
aJ:
	if 1073741823 < al {
		i = o
		j = p
		f = l
		k = q
		E = ak
		goto c
	}
	cq = al + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cq
	if cq != 0 {
		i = o
		j = p
		f = l
		k = q
		E = ak
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	i = o
	j = p
	f = l
	k = q
	E = ak
	goto c
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	co = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < co {
		goto A
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cp
	if cp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	S = b
	goto f
W:
	if Y == 0 {
		goto B
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ci {
		goto B
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cj
	if cj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
B:
	if Z == 0 {
		goto C
	}
	ck = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ck {
		goto C
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cl
	if cl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
C:
	if ab == 0 {
		e = aa
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cm {
		e = aa
		goto b
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cn
	if cn == 0 {
		c2 = aa
		c3 = ab
		goto P
	}
	e = aa
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bZ {
		goto X
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b0
	if b0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aM = ei
aL:
	C = *(*int32)(unsafe.Add(a, uint32(aM)))
	if C == 0 {
		goto aM
	}
	ej = m.G5
	if C != ej {
		goto aN
	}
aM:
	b1 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if b1 != 0 {
		aM = b1
		goto aL
	}
	aN = 0
	o = aN
	p = aN
	q = aN
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aL
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b4
	el = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[30])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	em = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if b6 == b4 {
		goto aP
	}
	en = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, aP, b5)
	a = m.M
	v = en
aQ:
	ak = 17
	if v == 0 {
		i = o
		j = p
		f = l
		k = q
		E = ak
		goto c
	}
	ep = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	er = m.Env.PyObject_SetItem(m, ep, v, eq)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if er < 0 {
		goto aJ
	}
	if 1073741823 < al {
		goto Y
	}
	b7 = al + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b7
	if b7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	b8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b8 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = b8 + 1
aR:
	ft = *(*int64)(unsafe.Add(a, uint32(c)+8))
	es = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = base.I64_rotl(ft, int64(32))
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	L = m.Env.PyObject_VectorcallMethod(m, eu, b+16, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	b9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b9 {
		goto Z
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ca
	if ca != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Z:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cb
	cc = 18
	if L == cb {
		i = o
		j = p
		f = l
		k = q
		E = cc
		goto c
	}
	cd = Fn2630(m, l0, L, b+52)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ce {
		goto aa
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cf
	if cf != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if cd == 1 {
		goto aK
	}
	if cd != 0 {
		i = o
		j = p
		f = l
		k = q
		E = cc
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cg {
		goto ab
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ch
	if ch != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	Y = o
	Z = p
	aa = l
	ab = q
	goto W
ac:
	d9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ea = m.G21
	if d9 == ea {
		goto aS
	}
	I = 0
	V = t
	bp = b + 20
	bq = -2147483648
aT:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	y = Fn2561(m, V, bp, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	if I == br {
		goto E
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		goto E
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	bu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bu {
		goto ad
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bv
	if bv != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ad:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bw
	aJ = 16
	if y == bw {
		d = aJ
		goto a
	}
	eb = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(y)+4))
	by = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[32])))
	z = m.Env.X_PyType_Lookup(m, bx, by)
	a = m.M
	if z == 0 {
		goto aA
	}
	ec = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(ec)+136))
	if bz != 0 {
		goto aU
	}
	bA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bA {
		u = z
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bA + 1
	u = z
ae:
	ed = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[33])))
	A = m.Env.X_PyType_Lookup(m, bC, bD)
	a = m.M
	if A == 0 {
		goto aB
	}
	bE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+136))
	if bF != 0 {
		goto aV
	}
	bG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bG {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bG + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	bH = bE
	B = A
aX:
	ef = m.G21
	if bH == ef {
		goto aY
	}
	J = 0
	W = B
	bM = b + 20
	bN = -2147483648
aZ:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	K = Fn2561(m, W, bM, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	if J == bO {
		goto F
	}
	bP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bP {
		goto F
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bQ
	if bQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	bR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bR {
		goto af
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bS
	if bS != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
af:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bT
	if K == bT {
		H = u
		goto h
	}
	bU = Fn2630(m, l0, K, b+52)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bV {
		goto ag
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bW
	if bW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if bU == 1 {
		goto a0
	}
	if bU != 0 {
		H = u
		goto h
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	eh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aL = eg
	X = eh
	l = u
	goto D
ar:
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	if l2 != 0 {
		goto a1
	}
	d = 16
	goto a
aq:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = aA
	bh = *(*int32)(unsafe.Add(a, uint32(c)+36))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = aA
	aF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = aA
	aH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d8
	if l2 == 0 {
		r = aG
		P = aF
		s = aH
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bi {
		n = l2
		w = aG
		ac = aF
		O = bh
		x = aH
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bi + 1
	n = l2
	w = aG
	ac = aF
	O = bh
	x = aH
	goto z
ap:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+32))
	be = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dU = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = dU
	bf = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = dU
	if l2 != 0 {
		Y = bd
		Z = bg
		aa = be
		ab = bf
		goto W
	}
	i = bd
	j = bg
	f = be
	k = bf
	E = 18
	goto c
ao:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	if l2 == 0 {
		H = aD
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bc {
		aL = l2
		X = aE
		l = aD
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bc + 1
	aL = l2
	X = aE
	l = aD
	goto D
an:
	dX = m.G5
	if l2 == dX {
		goto a2
	}
	a8 = 15
	if l2 == 0 {
		d = a8
		goto a
	}
	dY = m.G1
	dZ = m.G10
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	m.Env.PyErr_SetString(m, d0, dY+56311)
	a = m.M
	d = a8
	goto a
a2:
	a9 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[34])))
	aB = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[35])))
	d2 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, d1, aB, d2)
	a = m.M
	if U == 0 {
		goto a3
	}
	ba = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ba {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ba + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U
	t = U
	goto ac
a3:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto ah
	}
	d3 = m.G15
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_GivenExceptionMatches(m, bb, d4)
	a = m.M
	if d5 != 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	d = 16
	goto a
ah:
	aC = Fn2576(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC
	if aC != 0 {
		t = aC
		goto ac
	}
	d = 16
	goto a
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
a1:
	bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = bk
	aT = l2
	aU = bk
	goto L
aS:
	ag = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bl {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bl + 1
a6:
	bm = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bm {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bm + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bn {
		goto ai
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bo
	if bo != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ai:
	I = aI
	V = ag
	bp = b + 16
	bq = 1
	goto aT
aU:
	bB = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, z, y, bx)
	a = m.M
	if bB == 0 {
		d = aJ
		goto a
	}
	u = bB
	goto ae
aV:
	ah = m.T0[bF].(func(*base.Module, int32, int32, int32) int32)(m, A, y, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah
	if ah == 0 {
		H = u
		goto h
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bH = ee
	B = ah
	goto aX
aY:
	ai = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bI {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bI + 1
a8:
	bJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bJ {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bJ + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ai
	bK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bK {
		goto aj
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bL
	if bL != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aj:
	J = aK
	W = ai
	bM = b + 16
	bN = 1
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bX {
		goto G
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bY
	if bY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	S = b
	goto f
aN:
	b2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b2 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b2 + 1
ba:
	aO = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < b3 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = b3 + 1
bb:
	ek = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	o = aO
	p = C
	q = ek
	goto aO
aP:
	eo = m.Env.PyObject_GetAttr(m, aP, b5)
	a = m.M
	v = eo
	goto aQ
aH:
	eA = m.G1
	eB = m.Env.Py_EnterRecursiveCall(m, eA+12646)
	a = m.M
	if eB != 0 {
		goto ak
	}
	ct = m.T0[cs].(func(*base.Module, int32, int32, int32) int32)(m, f, N, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ct != 0 {
		F = ct
		goto S
	}
	eC = m.Env.PyErr_Occurred(m)
	a = m.M
	if eC != 0 {
		goto ak
	}
	eD = m.G1
	eE = m.G14
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	m.Env.PyErr_SetString(m, eF, eD+45831)
	a = m.M
ak:
	F = 0
	goto S
aI:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eH
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cC
	eI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eI
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cC
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = i
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = eJ
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	S = b
	goto f
aF:
	eO = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	aR = eO
	goto aG
aC:
	eW = m.G1
	eX = m.Env.Py_EnterRecursiveCall(m, eW+12646)
	a = m.M
	if eX != 0 {
		goto al
	}
	c6 = m.T0[c5].(func(*base.Module, int32, int32, int32) int32)(m, e, c4, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c6 != 0 {
		G = c6
		goto M
	}
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY != 0 {
		goto al
	}
	eZ = m.G1
	e0 = m.G14
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	m.Env.PyErr_SetString(m, e1, eZ+45831)
	a = m.M
al:
	G = 0
	goto M
aD:
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if at == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	de = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < de {
		goto H
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = df
	if df != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	S = b
	goto f
at:
	e9 = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	g = e9
	goto au
p:
	fn = m.Env.PyErr_GivenExceptionMatches(m, g, h)
	a = m.M
	a7 = fn
	goto J
I:
	if dt&67108864 == 0 {
		goto p
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= a0 {
		goto bc
	}
	a6 = 0
am:
	a7 = a6
	goto J
g:
	dz = ad
	goto ay
aw:
	aZ = g
bd:
	if aZ == 0 {
		goto be
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aZ)+128))
	if dy != h {
		aZ = dy
		goto bd
	}
	ad = du
	goto g
ax:
	aX = aW + 16
	aY = dv + -1
bf:
	dw = *(*int32)(unsafe.Add(a, uint32(aX)))
	dx = base.B2i32(dw == h)
	if dw == h {
		ad = dx
		goto g
	}
	if aY != 0 {
		aX = aX + 4
		aY = aY + -1
		goto bf
	}
	ad = dx
	goto g
be:
	fg = m.G18
	ad = base.B2i32(h == fg)
	goto g
bc:
	a1 = h + 16
	dA = a0
bg:
	fh = *(*int32)(unsafe.Add(a, uint32(a1)))
	if g == fh {
		goto bh
	}
	dB = dA + -1
	if dB != 0 {
		a1 = a1 + 4
		dA = dB
		goto bg
	}
	a2 = 0
bi:
	Q = *(*int32)(unsafe.Add(a, uint32(h+16+a2<<2)))
	fi = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+84))
	if -1 < fj {
		goto j
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+87)))
	if fk&64 == 0 {
		goto j
	}
	ax = 1
	if g == Q {
		ae = ax
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if a3 == 0 {
		goto bj
	}
	dC = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if dC < 1 {
		goto j
	}
	a4 = a3 + 16
	dD = dC
bk:
	fl = *(*int32)(unsafe.Add(a, uint32(a4)))
	if fl == Q {
		ae = ax
		goto k
	}
	dE = dD + -1
	if dE == 0 {
		goto j
	}
	a4 = a4 + 4
	dD = dE
	goto bk
bh:
	a6 = 1
	goto am
k:
	a6 = ae
	goto am
bl:
	ae = 0
	goto k
j:
	dG = a2 + 1
	if dG != a0 {
		a2 = dG
		goto bi
	}
	goto bl
bj:
	a5 = g
bm:
	if a5 == 0 {
		goto bn
	}
	dF = *(*int32)(unsafe.Add(a, uint32(a5)+128))
	if dF != Q {
		a5 = dF
		goto bm
	}
	ae = ax
	goto k
bn:
	fm = m.G18
	if Q == fm {
		ae = ax
		goto k
	}
	goto j
K:
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
	goto d
az:
	m.Env.PyException_SetCause(m, R, af)
	a = m.M
	fq = m.G6
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	m.Env.PyErr_SetObject(m, fr, R)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dO {
		goto d
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dP
	if dP != 0 {
		goto d
	}
	dQ = R
	goto K
}
func Fn3084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, cc, b, cd, c, v, w, aw, ce, cf, cg, x, ax, ch, y, ay int32
	var ci, z, az, cj, A, aA, ck, B, aB, cl, C, aC, cm, D, aD, cn int32
	var E, aE, co, cp, aF, cq, cr, cs, ct, aG, cu, cv, cw, cx, aH, cy int32
	var cz, cA, cB, aI, cC, cD, cE, cF, aJ, cG, cH, cI, cJ, aK, cK, cL int32
	var cM, cN, aL, cO, cP, cQ, cR, aM, cS, cT, cU, F, aN, cV, G, aO int32
	var cW, H, aP, cX, I, aQ, cY, J, aR, cZ, K, aS, c0, L, aT, c1 int32
	var N, aU, c2, O, aV, c3, P, aW, c4, Q, aX, c5, c6, aY, c7, c8 int32
	var c9, R, aZ, da, db, a0, dc, dd, a1, o, a2, S, a3, T, a4, U int32
	var a5, V, de, W, a6, df, X, a7, dg, Y, a8, dh, Z, a9, di, aa int32
	var ba, dj, ab, bb, dk, ac, bc, dl, dm, bd, dn, do, dp, dq, be, dr int32
	var ds, dt, du, bf, dv, dw, dx, dy, bg, dz, dA, dB, dC, bh, dD, dE int32
	var dF, dG, bi, dH, dI, dJ, dK, bj, dL, dM, dN, dO, bk, dP, dQ, dR int32
	var ad, bl, dS, ae, bm, dT, af, bn, dU, ag, bo, dV, ah, bp, dW, ai int32
	var bq, dX, aj, br, dY, ak, bs, dZ, al, bt, d0, am, bu, d1, an, bv int32
	var d2, d3, bw, d4, d5, d6, ao, bx, d7, d8, by, d9, ea, bz, p, bA int32
	var i, eb, bB, bC, ec, ed, ee, ap, q, bD, bE, bF, bG, j, aq, bH int32
	var ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, ar int32
	var eK, k, bI, bJ, eL, eM, eN, bK, e, eO, bL, eP, bM, eQ, eR, g int32
	var r, bN, eS, eT, l, n, bO, bP, as, at, bQ, bR, f, d, s, t int32
	var eU, h, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, au, u, b8, b9, ca, cb int32
	_ = ee
	av = 0
	cc = m.G0
	b = cc - 288
	m.G0 = b
	base.MemoryFill(m, b+32, av, int32(124))
	cd = m.G1
	base.MemoryCopy(m, b+160, cd+679216, int32(128))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == av {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto k
	}
	if v == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 615
	eb = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eb
	if -1 < l2 {
		goto u
	}
	bB = i + 7675
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	if -1 < l2 {
		goto w
	}
	bC = i + 24961
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bC
	ec = m.G10
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, i+94797, b)
	a = m.M
k:
	ap = 0
y:
	q = *(*int32)(unsafe.Add(a, uint32(b+32+ap)))
	if q == 0 {
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bD {
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bE
	if bE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
c:
	bF = ap + 4
	if bF != 124 {
		ap = bF
		goto y
	}
	bG = m.G1
	Fn3024(m, bG+591, 375, bG+1802)
	a = m.M
	cb = 0
z:
	m.G0 = b + 288
	return cb
d:
	bH = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(b)+148))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+128))
	el = *(*int32)(unsafe.Add(a, uint32(b)+124))
	em = *(*int32)(unsafe.Add(a, uint32(b)+120))
	en = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	er = *(*int32)(unsafe.Add(a, uint32(b)+100))
	es = *(*int32)(unsafe.Add(a, uint32(b)+96))
	et = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eJ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[36])))
	ar = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[37])))
	eK = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, eJ, ar, eK)
	a = m.M
	if k == 0 {
		goto A
	}
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bI {
		e = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bI + 1
	e = k
m:
	eO = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[38])))
	eP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(eP)+72))
	if bM == 0 {
		goto B
	}
	eQ = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, e, bL)
	a = m.M
	g = eQ
C:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto D
	}
	if 1073741823 < r {
		goto n
	}
	bN = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bN
	if bN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	eS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eT = m.G21
	if eS == eT {
		goto E
	}
	f = g
	d = 0
	s = b + 160 | 4
	t = -2147483648
e:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	eU = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[39])))
	if h == 0 {
		goto F
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bS {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bS + 1
G:
	bT = m.Env.PyObject_Vectorcall(m, f, s, t, h)
	a = m.M
	if d == 0 {
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		goto f
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	if bV != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto o
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bX
	if bX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto p
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if bT == 0 {
		goto a
	}
	b7 = bT
H:
	au = 0
I:
	u = *(*int32)(unsafe.Add(a, uint32(b+32+au)))
	if u == 0 {
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b8 {
		goto g
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b9
	if b9 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ca = au + 4
	if ca != 124 {
		au = ca
		goto I
	}
	cb = b7
	goto z
b:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	aq = j
	goto d
j:
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	default:
		goto t
	}
l:
	ce = m.G1
	cf = Fn3079(m, l3, l1+l2<<2, b+160, b+32, l2, v, ce+615)
	a = m.M
	if cf < 0 {
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cg != 0 {
		goto L
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ax + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
L:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ch != 0 {
		goto N
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ay {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ay + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
N:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ci != 0 {
		goto P
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = az + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
P:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cj != 0 {
		goto R
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aA {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aA + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
R:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ck != 0 {
		goto T
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aB {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aB + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
T:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cl != 0 {
		goto V
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aC {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aC + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
V:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cm != 0 {
		goto X
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aD {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aD + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
X:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cn != 0 {
		goto Z
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aE {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aE + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
Z:
	co = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if co != 0 {
		goto ab
	}
	cp = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aF {
		goto ac
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = aF + 1
ac:
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cr
ab:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cs != 0 {
		goto ad
	}
	ct = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < aG {
		goto ae
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = aG + 1
ae:
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cv
ad:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cw != 0 {
		goto af
	}
	cx = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < aH {
		goto ag
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = aH + 1
ag:
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cz
af:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cA != 0 {
		goto ah
	}
	cB = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < aI {
		goto ai
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = aI + 1
ai:
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cD
ah:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cE != 0 {
		goto aj
	}
	cF = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aJ {
		goto ak
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = aJ + 1
ak:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cH
aj:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cI != 0 {
		goto al
	}
	cJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aK {
		goto am
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aK + 1
am:
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cL
al:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cM != 0 {
		goto an
	}
	cN = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aL {
		goto ao
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = aL + 1
ao:
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cP
an:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cQ != 0 {
		goto ap
	}
	cR = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < aM {
		goto aq
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = aM + 1
aq:
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cT
ap:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cU != 0 {
		goto ar
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aN {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aN + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
ar:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cV != 0 {
		goto at
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aO {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aO + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
at:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cW != 0 {
		goto av
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aP {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aP + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
av:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cX != 0 {
		goto ax
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aQ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aQ + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
ax:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cY != 0 {
		goto az
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aR + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
az:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cZ != 0 {
		goto aB
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aS {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aS + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
aB:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if c0 != 0 {
		goto aD
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aT {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aT + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
aD:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if c1 != 0 {
		goto aF
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aU {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aU + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
aF:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if c2 != 0 {
		goto aH
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aV {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aV + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
aH:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if c3 != 0 {
		goto aJ
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aW {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aW + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = P
aJ:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if c4 != 0 {
		goto aL
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aX {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aX + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
aL:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if c5 != 0 {
		goto aN
	}
	c6 = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < aY {
		goto aO
	}
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c7))) = aY + 1
aO:
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c8
aN:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if c9 != 0 {
		goto aP
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aZ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aZ + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = R
aP:
	da = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if da != 0 {
		goto aR
	}
	db = m.G12
	a0 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < a0 {
		goto aS
	}
	dc = m.G12
	*(*int32)(unsafe.Add(a, uint32(dc))) = a0 + 1
aS:
	dd = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dd
aR:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a1 != 0 {
		aq = a1
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+88))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		j = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a2 + 1
	j = o
	goto b
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aw + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	de = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if de != 0 {
		goto aU
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a6 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a6 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W
aU:
	df = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if df != 0 {
		goto aW
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a7 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a7 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
aW:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dg != 0 {
		goto aY
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a8 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a8 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
aY:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dh != 0 {
		goto a0
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a9 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a9 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
a0:
	di = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if di != 0 {
		goto a2
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ba {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ba + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
a2:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dj != 0 {
		goto a4
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bb {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bb + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
a4:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dk != 0 {
		goto a6
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bc {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bc + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
a6:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dl != 0 {
		goto a8
	}
	dm = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < bd {
		goto a9
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = bd + 1
a9:
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = do
a8:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dp != 0 {
		goto ba
	}
	dq = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < be {
		goto bb
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = be + 1
bb:
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ds
ba:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dt != 0 {
		goto bc
	}
	du = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < bf {
		goto bd
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = bf + 1
bd:
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dw
bc:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dx != 0 {
		goto be
	}
	dy = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < bg {
		goto bf
	}
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(dz))) = bg + 1
bf:
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dA
be:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dB != 0 {
		goto bg
	}
	dC = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < bh {
		goto bh
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = bh + 1
bh:
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dE
bg:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dF != 0 {
		goto bi
	}
	dG = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < bi {
		goto bj
	}
	dH = m.G5
	*(*int32)(unsafe.Add(a, uint32(dH))) = bi + 1
bj:
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dI
bi:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dJ != 0 {
		goto bk
	}
	dK = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < bj {
		goto bl
	}
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(dL))) = bj + 1
bl:
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dM
bk:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dN != 0 {
		goto bm
	}
	dO = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < bk {
		goto bn
	}
	dP = m.G5
	*(*int32)(unsafe.Add(a, uint32(dP))) = bk + 1
bn:
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dQ
bm:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dR != 0 {
		goto bo
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bl {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bl + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
bo:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dS != 0 {
		goto bq
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bm {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bm + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
bq:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dT != 0 {
		goto bs
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bn = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bn {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bn + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
bs:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dU != 0 {
		goto bu
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bo = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bo {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bo + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
bu:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dV != 0 {
		goto bw
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bp {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bp + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
bw:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dW != 0 {
		goto by
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bq {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bq + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
by:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dX != 0 {
		goto bA
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+64))
	br = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < br {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = br + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
bA:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dY != 0 {
		goto bC
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bs = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bs {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bs + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
bC:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dZ != 0 {
		goto bE
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bt = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bt {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bt + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = al
bE:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if d0 != 0 {
		goto bG
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bu = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bu {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bu + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = am
bG:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if d1 != 0 {
		goto bI
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bv = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bv {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bv + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = an
bI:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d2 != 0 {
		goto bK
	}
	d3 = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < bw {
		goto bL
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = bw + 1
bL:
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d5
bK:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if d6 != 0 {
		goto bM
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bx {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bx + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ao
bM:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if d7 != 0 {
		goto bO
	}
	d8 = m.G12
	by = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < by {
		goto bP
	}
	d9 = m.G12
	*(*int32)(unsafe.Add(a, uint32(d9))) = by + 1
bP:
	ea = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ea
bO:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bz != 0 {
		aq = bz
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bA {
		j = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bA + 1
	j = p
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(U))) = a5 + 1
	V = U
	goto h
J:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a4 {
		V = T
		goto h
	}
	U = T
	a5 = a4
	goto q
K:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if a3 < 1073741824 {
		U = S
		a5 = a3
		goto q
	}
	V = S
	goto h
u:
	bB = i + 7248
	goto v
w:
	bC = i + 95378
	goto x
a:
	b6 = m.G1
	Fn3024(m, b6+591, 699, b6+1802)
	a = m.M
	b7 = 0
	goto H
A:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto bQ
	}
	eL = m.G15
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_GivenExceptionMatches(m, bJ, eM)
	a = m.M
	if eN == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	bK = Fn3031(m, ar)
	a = m.M
	if bK == 0 {
		goto a
	}
	e = bK
	goto m
B:
	eR = m.Env.PyObject_GetAttr(m, e, bL)
	a = m.M
	g = eR
	goto C
r:
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	goto a
D:
	if 1073741823 < r {
		goto a
	}
	b4 = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	if b4 != 0 {
		goto a
	}
	b5 = e
	goto r
E:
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bO {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bO + 1
bR:
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bP {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bP + 1
bS:
	as = 1
	at = b + 160
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bQ {
		f = l
		d = n
		s = at
		t = as
		goto e
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bR
	if bR != 0 {
		f = l
		d = n
		s = at
		t = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = l
	d = n
	s = at
	t = as
	goto e
F:
	if d == 0 {
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		goto i
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	if b1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 == 0 {
		b5 = f
		goto r
	}
	goto a
	goto a
}
func Fn3086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, cc, b, cd, c, v, w, aw, ce, cf, cg, x, ax, ch, y, ay int32
	var ci, z, az, cj, A, aA, ck, B, aB, cl, C, aC, cm, D, aD, cn int32
	var E, aE, co, cp, aF, cq, cr, cs, ct, aG, cu, cv, cw, cx, aH, cy int32
	var cz, cA, cB, aI, cC, cD, cE, cF, aJ, cG, cH, cI, cJ, aK, cK, cL int32
	var cM, cN, aL, cO, cP, cQ, cR, aM, cS, cT, cU, F, aN, cV, G, aO int32
	var cW, H, aP, cX, I, aQ, cY, J, aR, cZ, K, aS, c0, L, aT, c1 int32
	var N, aU, c2, O, aV, c3, P, aW, c4, Q, aX, c5, c6, aY, c7, c8 int32
	var c9, R, aZ, da, db, a0, dc, dd, a1, o, a2, S, a3, T, a4, U int32
	var a5, V, de, W, a6, df, X, a7, dg, Y, a8, dh, Z, a9, di, aa int32
	var ba, dj, ab, bb, dk, ac, bc, dl, dm, bd, dn, do, dp, dq, be, dr int32
	var ds, dt, du, bf, dv, dw, dx, dy, bg, dz, dA, dB, dC, bh, dD, dE int32
	var dF, dG, bi, dH, dI, dJ, dK, bj, dL, dM, dN, dO, bk, dP, dQ, dR int32
	var ad, bl, dS, ae, bm, dT, af, bn, dU, ag, bo, dV, ah, bp, dW, ai int32
	var bq, dX, aj, br, dY, ak, bs, dZ, al, bt, d0, am, bu, d1, an, bv int32
	var d2, d3, bw, d4, d5, d6, ao, bx, d7, d8, by, d9, ea, bz, p, bA int32
	var i, eb, bB, bC, ec, ed, ee, ap, q, bD, bE, bF, bG, j, aq, bH int32
	var ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, ar int32
	var eK, k, bI, bJ, eL, eM, eN, bK, e, eO, bL, eP, bM, eQ, eR, g int32
	var r, bN, eS, eT, l, n, bO, bP, as, at, bQ, bR, f, d, s, t int32
	var eU, h, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, au, u, b8, b9, ca, cb int32
	_ = ee
	av = 0
	cc = m.G0
	b = cc - 288
	m.G0 = b
	base.MemoryFill(m, b+32, av, int32(124))
	cd = m.G1
	base.MemoryCopy(m, b+160, cd+679216, int32(128))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == av {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto k
	}
	if v == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 58764
	eb = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eb
	if -1 < l2 {
		goto u
	}
	bB = i + 7675
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	if -1 < l2 {
		goto w
	}
	bC = i + 24961
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bC
	ec = m.G10
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, i+94797, b)
	a = m.M
k:
	ap = 0
y:
	q = *(*int32)(unsafe.Add(a, uint32(b+32+ap)))
	if q == 0 {
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bD {
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bE
	if bE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
c:
	bF = ap + 4
	if bF != 124 {
		ap = bF
		goto y
	}
	bG = m.G1
	Fn3024(m, bG+58740, 1066, bG+1802)
	a = m.M
	cb = 0
z:
	m.G0 = b + 288
	return cb
d:
	bH = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(b)+148))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+128))
	el = *(*int32)(unsafe.Add(a, uint32(b)+124))
	em = *(*int32)(unsafe.Add(a, uint32(b)+120))
	en = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	er = *(*int32)(unsafe.Add(a, uint32(b)+100))
	es = *(*int32)(unsafe.Add(a, uint32(b)+96))
	et = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eJ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[36])))
	ar = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[37])))
	eK = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, eJ, ar, eK)
	a = m.M
	if k == 0 {
		goto A
	}
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bI {
		e = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bI + 1
	e = k
m:
	eO = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[40])))
	eP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(eP)+72))
	if bM == 0 {
		goto B
	}
	eQ = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, e, bL)
	a = m.M
	g = eQ
C:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto D
	}
	if 1073741823 < r {
		goto n
	}
	bN = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bN
	if bN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	eS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eT = m.G21
	if eS == eT {
		goto E
	}
	f = g
	d = 0
	s = b + 160 | 4
	t = -2147483648
e:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	eU = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[39])))
	if h == 0 {
		goto F
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bS {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bS + 1
G:
	bT = m.Env.PyObject_Vectorcall(m, f, s, t, h)
	a = m.M
	if d == 0 {
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		goto f
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	if bV != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto o
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bX
	if bX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto p
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if bT == 0 {
		goto a
	}
	b7 = bT
H:
	au = 0
I:
	u = *(*int32)(unsafe.Add(a, uint32(b+32+au)))
	if u == 0 {
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b8 {
		goto g
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b9
	if b9 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ca = au + 4
	if ca != 124 {
		au = ca
		goto I
	}
	cb = b7
	goto z
b:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	aq = j
	goto d
j:
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	default:
		goto t
	}
l:
	ce = m.G1
	cf = Fn3079(m, l3, l1+l2<<2, b+160, b+32, l2, v, ce+58764)
	a = m.M
	if cf < 0 {
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cg != 0 {
		goto L
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ax + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
L:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ch != 0 {
		goto N
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ay {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ay + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
N:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ci != 0 {
		goto P
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = az + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
P:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cj != 0 {
		goto R
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aA {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aA + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
R:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ck != 0 {
		goto T
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aB {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aB + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
T:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cl != 0 {
		goto V
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aC {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aC + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
V:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cm != 0 {
		goto X
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aD {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aD + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
X:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cn != 0 {
		goto Z
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aE {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aE + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
Z:
	co = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if co != 0 {
		goto ab
	}
	cp = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aF {
		goto ac
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = aF + 1
ac:
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cr
ab:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cs != 0 {
		goto ad
	}
	ct = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < aG {
		goto ae
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = aG + 1
ae:
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cv
ad:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cw != 0 {
		goto af
	}
	cx = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < aH {
		goto ag
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = aH + 1
ag:
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cz
af:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cA != 0 {
		goto ah
	}
	cB = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < aI {
		goto ai
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = aI + 1
ai:
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cD
ah:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cE != 0 {
		goto aj
	}
	cF = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aJ {
		goto ak
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = aJ + 1
ak:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cH
aj:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cI != 0 {
		goto al
	}
	cJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aK {
		goto am
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aK + 1
am:
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cL
al:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cM != 0 {
		goto an
	}
	cN = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aL {
		goto ao
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = aL + 1
ao:
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cP
an:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cQ != 0 {
		goto ap
	}
	cR = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < aM {
		goto aq
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = aM + 1
aq:
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cT
ap:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cU != 0 {
		goto ar
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aN {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aN + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
ar:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cV != 0 {
		goto at
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aO {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aO + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
at:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cW != 0 {
		goto av
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aP {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aP + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
av:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cX != 0 {
		goto ax
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aQ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aQ + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
ax:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cY != 0 {
		goto az
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aR + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
az:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cZ != 0 {
		goto aB
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aS {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aS + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
aB:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if c0 != 0 {
		goto aD
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aT {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aT + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
aD:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if c1 != 0 {
		goto aF
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aU {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aU + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
aF:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if c2 != 0 {
		goto aH
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aV {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aV + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
aH:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if c3 != 0 {
		goto aJ
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aW {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aW + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = P
aJ:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if c4 != 0 {
		goto aL
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aX {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aX + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
aL:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if c5 != 0 {
		goto aN
	}
	c6 = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < aY {
		goto aO
	}
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c7))) = aY + 1
aO:
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c8
aN:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if c9 != 0 {
		goto aP
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aZ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aZ + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = R
aP:
	da = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if da != 0 {
		goto aR
	}
	db = m.G12
	a0 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < a0 {
		goto aS
	}
	dc = m.G12
	*(*int32)(unsafe.Add(a, uint32(dc))) = a0 + 1
aS:
	dd = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dd
aR:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a1 != 0 {
		aq = a1
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+88))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		j = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a2 + 1
	j = o
	goto b
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aw + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	de = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if de != 0 {
		goto aU
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a6 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a6 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W
aU:
	df = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if df != 0 {
		goto aW
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a7 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a7 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
aW:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dg != 0 {
		goto aY
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a8 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a8 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
aY:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dh != 0 {
		goto a0
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a9 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a9 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
a0:
	di = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if di != 0 {
		goto a2
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ba {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ba + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
a2:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dj != 0 {
		goto a4
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bb {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bb + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
a4:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dk != 0 {
		goto a6
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bc {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bc + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
a6:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dl != 0 {
		goto a8
	}
	dm = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < bd {
		goto a9
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = bd + 1
a9:
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = do
a8:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dp != 0 {
		goto ba
	}
	dq = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < be {
		goto bb
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = be + 1
bb:
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ds
ba:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dt != 0 {
		goto bc
	}
	du = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < bf {
		goto bd
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = bf + 1
bd:
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dw
bc:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dx != 0 {
		goto be
	}
	dy = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < bg {
		goto bf
	}
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(dz))) = bg + 1
bf:
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dA
be:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dB != 0 {
		goto bg
	}
	dC = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < bh {
		goto bh
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = bh + 1
bh:
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dE
bg:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dF != 0 {
		goto bi
	}
	dG = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < bi {
		goto bj
	}
	dH = m.G5
	*(*int32)(unsafe.Add(a, uint32(dH))) = bi + 1
bj:
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dI
bi:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dJ != 0 {
		goto bk
	}
	dK = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < bj {
		goto bl
	}
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(dL))) = bj + 1
bl:
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dM
bk:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dN != 0 {
		goto bm
	}
	dO = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < bk {
		goto bn
	}
	dP = m.G5
	*(*int32)(unsafe.Add(a, uint32(dP))) = bk + 1
bn:
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dQ
bm:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dR != 0 {
		goto bo
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bl {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bl + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
bo:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dS != 0 {
		goto bq
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bm {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bm + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
bq:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dT != 0 {
		goto bs
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bn = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bn {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bn + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
bs:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dU != 0 {
		goto bu
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bo = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bo {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bo + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
bu:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dV != 0 {
		goto bw
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bp {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bp + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
bw:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dW != 0 {
		goto by
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bq {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bq + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
by:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dX != 0 {
		goto bA
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+64))
	br = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < br {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = br + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
bA:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dY != 0 {
		goto bC
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bs = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bs {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bs + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
bC:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dZ != 0 {
		goto bE
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bt = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bt {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bt + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = al
bE:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if d0 != 0 {
		goto bG
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bu = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bu {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bu + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = am
bG:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if d1 != 0 {
		goto bI
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bv = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bv {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bv + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = an
bI:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d2 != 0 {
		goto bK
	}
	d3 = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < bw {
		goto bL
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = bw + 1
bL:
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d5
bK:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if d6 != 0 {
		goto bM
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bx {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bx + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ao
bM:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if d7 != 0 {
		goto bO
	}
	d8 = m.G12
	by = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < by {
		goto bP
	}
	d9 = m.G12
	*(*int32)(unsafe.Add(a, uint32(d9))) = by + 1
bP:
	ea = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ea
bO:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bz != 0 {
		aq = bz
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bA {
		j = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bA + 1
	j = p
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(U))) = a5 + 1
	V = U
	goto h
J:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a4 {
		V = T
		goto h
	}
	U = T
	a5 = a4
	goto q
K:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if a3 < 1073741824 {
		U = S
		a5 = a3
		goto q
	}
	V = S
	goto h
u:
	bB = i + 7248
	goto v
w:
	bC = i + 95378
	goto x
a:
	b6 = m.G1
	Fn3024(m, b6+58740, 1351, b6+1802)
	a = m.M
	b7 = 0
	goto H
A:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto bQ
	}
	eL = m.G15
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_GivenExceptionMatches(m, bJ, eM)
	a = m.M
	if eN == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	bK = Fn3031(m, ar)
	a = m.M
	if bK == 0 {
		goto a
	}
	e = bK
	goto m
B:
	eR = m.Env.PyObject_GetAttr(m, e, bL)
	a = m.M
	g = eR
	goto C
r:
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	goto a
D:
	if 1073741823 < r {
		goto a
	}
	b4 = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	if b4 != 0 {
		goto a
	}
	b5 = e
	goto r
E:
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bO {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bO + 1
bR:
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bP {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bP + 1
bS:
	as = 1
	at = b + 160
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bQ {
		f = l
		d = n
		s = at
		t = as
		goto e
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bR
	if bR != 0 {
		f = l
		d = n
		s = at
		t = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = l
	d = n
	s = at
	t = as
	goto e
F:
	if d == 0 {
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		goto i
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	if b1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 == 0 {
		b5 = f
		goto r
	}
	goto a
	goto a
}
func Fn6463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, c6, b, c7, aq, ar, aT, as, c8, c9, x, Y, da, db, dc, Z int32
	var aU, n, at, dd, aV, de, aW, df, aa, dg, dh, di, aX, aY, dj, d int32
	var dk, au, av, aZ, a0, dl, aw, dm, N, a1, a2, dn, do, dp, dq, dr int32
	var a3, a4, a5, e, a6, ds, dt, G, ax, a7, a8, a9, du, dv, dw, dx int32
	var dy, dz, dA, dB, ba, bb, dC, y, dD, O, bc, bd, dE, dF, c, be int32
	var bf, bg, bh, bi, bj, bk, dG, bl, bm, ay, az, dH, bn, bo, H, dI int32
	var bp, dJ, aA, dK, P, bq, br, dL, dM, dN, bs, dO, aB, dP, Q, dQ int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, dR, p, dS, dT, ab, aC, bC int32
	var bD, bE, bF, bG, R, aD, bH, dU, dV, bI, I, bJ, bK, bL, dW, bM int32
	var ac, bN, bO, dX, bP, bQ, dY, dZ, bR, f, bS, bT, d0, bU, ad, bV int32
	var d1, bW, bX, aE, d2, bY, S, d3, aF, bZ, b0, d4, d5, d6, d7, d8 int32
	var d9, aG, ea, b1, b2, z, b3, T, eb, aH, A, ec, b4, aI, b5, aJ int32
	var b6, ed, aK, q, r, b7, ee, b8, ef, eg, aL, eh, ei, b9, ej, ca int32
	var ek, el, em, en, s, eo, cb, cc, ae, cd, ce, cf, cg, ch, ci, cj int32
	var ck, aM, ep, cl, eq, af, ag, B, t, er, cm, es, et, eu, ev, ew int32
	var aN, ex, cn, co, aO, ey, cp, aP, cq, ez, eA, aQ, eB, cr, cs, eC int32
	var eD, ah, ct, cu, eE, cv, cw, cx, J, ai, aj, eF, eG, ak, cy, cz int32
	var cA, cB, cC, cD, aR, eH, K, L, cE, al, cF, cG, cH, cI, cJ, cK int32
	var cL, U, V, W, cM, g, h, i, j, k, l, am, cN, cO, cP, cQ int32
	var C, o, D, E, F, an, cR, cS, cT, cU, ao, cV, cW, eI, u, v int32
	var w, cX, cY, cZ, c0, ap, c1, c2, c3, X int32
	var eJ, eK, eL, c4, c5 int64
	var eM float64
	_, _, _, _ = dc, di, d9, eG
	aS = 0
	c6 = m.G0
	b = c6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	c7 = m.G1
	eJ = *(*int64)(unsafe.Add(a, uint32(c7)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eJ
	if l3 == aS {
		goto z
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto b
	}
	if aq == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa + 51254
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa + 95378
	dg = m.G10
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, aa+94797, b+16)
	a = m.M
b:
	c3 = m.G1
	Fn6298(m, c3+51229, 561, c3+1266)
	a = m.M
	X = 0
f:
	m.G0 = b + 96
	return X
B:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	dk = m.G1
	au = 563
	av = 0
	if d != 0 {
		goto aa
	}
	bl = av
	bm = dk + 1266
ab:
	ay = 0
	g = ay
	h = ay
	i = ay
	j = bl
	k = bm
	l = au
a:
	am = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if am == 0 {
		goto k
	}
	cN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cN {
		goto k
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cO
	if cO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
k:
	if i == 0 {
		C = g
		o = h
		D = j
		E = k
		F = l
		goto c
	}
	cP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cP {
		C = g
		o = h
		D = j
		E = k
		F = l
		goto c
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cQ
	if cQ != 0 {
		C = g
		o = h
		D = j
		E = k
		F = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	C = g
	o = h
	D = j
	E = k
	F = l
c:
	an = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if an == 0 {
		goto l
	}
	cR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cR {
		goto l
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cS
	if cS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
l:
	if o == 0 {
		goto m
	}
	cT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cT {
		goto m
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cU
	if cU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ao == 0 {
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cV {
		goto n
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cW
	if cW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
n:
	eI = m.G1
	Fn6298(m, eI+51229, F, E)
	a = m.M
	u = C
	v = 0
	w = D
g:
	if u == 0 {
		goto o
	}
	cX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cX {
		goto o
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cY
	if cY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	if w == 0 {
		goto p
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cZ {
		goto p
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c0
	if c0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ap == 0 {
		X = v
		goto f
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c1 {
		X = v
		goto f
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c2
	if c2 != 0 {
		X = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	X = v
	goto f
ac:
	dj = m.Env.PyObject_GetAttr(m, n, aV)
	a = m.M
	d = dj
	goto B
ad:
	if x == 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		goto b
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
q:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	dd = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[42])))
	de = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if aW == at {
		goto ac
	}
	df = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, n, aV)
	a = m.M
	d = df
	goto B
z:
	if l2 != 1 {
		goto Z
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aU {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aU + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	n = Z
	goto q
A:
	as = 0
	c8 = m.G1
	c9 = Fn6398(m, l3, l1+l2<<2, b+72, as, b+68, l2, aq, c8+51254, as)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if c9 < as {
		goto ad
	}
	if l2 != 0 {
		n = x
		goto q
	}
	if x != 0 {
		n = x
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y + 51254
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y + 95378
	da = m.G10
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, Y+94797, b+48)
	a = m.M
	goto b
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aT {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aT + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	goto A
ag:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	dH = m.G1
	bn = 564
	bo = m.Env.PyObject_Size(m, c)
	a = m.M
	if bo != -1 {
		goto ah
	}
	C = c
	o = 0
	D = az
	E = dH + 1266
	F = bn
	goto c
aa:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ + 1
ai:
	a0 = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[43])))
	aw = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[44])))
	dm = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dl, aw, dm)
	a = m.M
	if N == 0 {
		goto aj
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a1 {
		e = N
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a1 + 1
	e = N
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ds = m.G34
	dt = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[45])))
	if a6 != ds {
		goto ak
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ax&1 == 0 {
		goto al
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a7 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a7 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	O = G
an:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	c = m.Env.PyObject_VectorcallMethod(m, dF, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto E
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	bg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bg {
		goto F
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
F:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto G
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dG = m.G1
	if c != 0 {
		goto ag
	}
	bl = bi
	bm = dG + 1266
	goto ab
aj:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto H
	}
	dn = m.G1
	do = m.G15
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_GivenExceptionMatches(m, a2, dp)
	a = m.M
	if dq != 0 {
		goto ao
	}
	a4 = dn + 1266
ap:
	a5 = 0
	g = a5
	h = a5
	i = d
	j = av
	k = a4
	l = au
	goto a
H:
	dr = m.G1
	a3 = Fn6301(m, aw)
	a = m.M
	if a3 != 0 {
		e = a3
		goto C
	}
	a4 = dr + 1266
	goto ap
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
d:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	dD = m.G1
	if y != 0 {
		O = y
		goto an
	}
	g = 0
	h = e
	i = d
	j = av
	k = dD + 1266
	l = au
	goto a
aq:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if a8 != 0 {
		goto ar
	}
	bb = ba
as:
	dC = m.Env.PyLong_FromLong(m, bb+1)
	a = m.M
	y = dC
	goto d
ak:
	dz = m.G33
	if a6 != dz {
		goto at
	}
	eM = *(*float64)(unsafe.Add(a, uint32(e)+8))
	dA = m.Env.PyFloat_FromDouble(m, base.F64_add(eM, float64(1)))
	a = m.M
	y = dA
	goto d
al:
	a8 = ax & 2
	a9 = int32(uint32(ax) >> 3)
	if a9 == 1 {
		goto aq
	}
	if a9 != 2 {
		goto au
	}
	eK = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	eL = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	c4 = eK<<30 | eL
	if a8 != 0 {
		goto av
	}
	c5 = c4
aw:
	du = m.Env.PyLong_FromLongLong(m, c5+1)
	a = m.M
	y = du
	goto d
au:
	dv = m.G34
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+48))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, e, G)
	a = m.M
	y = dy
	goto d
av:
	c5 = 0 - c4
	goto aw
at:
	dB = m.Env.PyNumber_Add(m, e, G)
	a = m.M
	y = dB
	goto d
ar:
	bb = 0 - ba
	goto as
ah:
	H = m.Env.PyLong_FromSsize_t(m, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	dI = m.G1
	if H == 0 {
		C = c
		o = 0
		D = az
		E = dI + 1266
		F = bn
		goto c
	}
	bp = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[43])))
	aA = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[44])))
	dK = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dJ, aA, dK)
	a = m.M
	if P == 0 {
		goto ax
	}
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bq {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bq + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	Q = P
az:
	dQ = m.G1
	bt = 0
	bu = Fn6419(m, H, Q)
	a = m.M
	if bt <= bu {
		goto aA
	}
	U = bt
	V = dQ + 1266
	W = 564
h:
	cM = 0
	g = c
	h = cM
	i = cM
	j = U
	k = V
	l = W
	goto a
ax:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto I
	}
	dL = m.G15
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_GivenExceptionMatches(m, br, dM)
	a = m.M
	if dN != 0 {
		goto aB
	}
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bs
	dO = m.G1
	U = bs
	V = dO + 1266
	W = 564
	goto h
I:
	aB = Fn6301(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	dP = m.G1
	if aB != 0 {
		Q = aB
		goto az
	}
	U = 0
	V = dP + 1266
	W = 564
	goto h
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aA:
	bv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bx {
		goto K
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = by
	if by != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
K:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bz
	if bu == bz {
		goto aC
	}
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bA
	bB = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[47])))
	p = Fn6279(m, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	if p != 0 {
		goto aD
	}
	C = c
	o = 0
	D = bA
	E = bB + 1266
	F = 565
	goto c
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bP + 1
aE:
	bQ = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bR = 0
	f = m.Env.PyObject_VectorcallMethod(m, dZ, b+72, int32(-2147483646), bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto L
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bT
	if bT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	d0 = m.G1
	if f != 0 {
		goto aF
	}
	bU = 0
	g = c
	h = bR
	i = bU
	j = bU
	k = d0 + 1266
	l = 566
	goto a
aD:
	dS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dT = m.G21
	if dS == dT {
		goto aG
	}
	bG = b + 76
	R = p
	aD = 0
	bH = -2147483647
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dV
	bI = 0
	I = Fn6282(m, R, bG, bH, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	Fn6265(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bJ {
		goto M
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bK
	if bK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
M:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bL
	dW = m.G1
	bM = 565
	if I != 0 {
		goto aI
	}
	U = bL
	V = dW + 1266
	W = bM
	goto h
aG:
	ab = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bC {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bC + 1
aJ:
	bD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bD {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bD + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		goto N
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	if bF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
N:
	bG = b + 72
	R = ab
	aD = aC
	bH = 2
	goto aH
aI:
	ac = 0
	Fn6335(m, I, ac, ac, ac)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bN {
		goto O
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bO
	if bO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dX = m.G1
	U = ac
	V = dX + 1266
	W = bM
	goto h
aF:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	bV = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[51])))
	bW = Fn6450(m, f, d1)
	a = m.M
	if !(ad <= bW) {
		g = c
		h = 0
		i = ad
		j = f
		k = bV + 1266
		l = 567
		goto a
	}
	if bW != 0 {
		goto aL
	}
	z = c
aM:
	if f != 0 {
		goto aN
	}
	b3 = 566
aO:
	T = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(T)+92))
	aH = eb
aP:
	A = *(*int32)(unsafe.Add(a, uint32(aH)))
	if A == 0 {
		goto aQ
	}
	ec = m.G5
	if A != ec {
		goto aR
	}
aQ:
	b4 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if b4 != 0 {
		aH = b4
		goto aP
	}
	aI = 0
	aK = aI
	q = aI
	r = aI
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	b7 = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ee
	b8 = b + 76
	ef = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[53])))
	eg = m.G34
	aL = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	if ef != aL {
		goto aT
	}
	b9 = 24
aU:
	ej = m.G34
	ca = *(*int32)(unsafe.Add(a, uint32(ej+b9)))
	if ca == 0 {
		goto P
	}
	ek = m.G34
	el = m.T0[ca].(func(*base.Module, int32, int32, int32, int32) int32)(m, ek, b8, -2147483646, 0)
	a = m.M
	s = el
aV:
	eo = m.G1
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cb
	if s == cb {
		goto aW
	}
	cc = *(*int32)(unsafe.Add(a, uint32(T)+92))
	ae = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aK
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cd
	if ae == cd {
		goto r
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ce {
		goto r
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cf
	if cf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
r:
	if q == 0 {
		goto s
	}
	cg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cg {
		goto s
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ch
	if ch != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if r != 0 {
		goto aX
	}
	u = z
	v = s
	w = f
	goto g
aL:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bX)+56))
	if aE == 0 {
		goto Q
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if d2 == 0 {
		goto Q
	}
	bY = m.G5
	S = m.Env.PySlice_New(m, bY, f, bY)
	a = m.M
	if S == 0 {
		goto R
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aF = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bZ {
		goto S
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b0
	if b0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aF
	d4 = m.G1
	if aF == 0 {
		g = c
		h = 0
		i = ad
		j = f
		k = d4 + 1266
		l = 568
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		goto T
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	z = aF
	goto aM
R:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aG
	ea = m.G1
	g = c
	h = aG
	i = aG
	j = f
	k = ea + 1266
	l = 568
	goto a
Q:
	d5 = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = d5
	d6 = m.G1
	d7 = m.G10
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_Format(m, d8, d6+58379, b)
	a = m.M
	goto R
aN:
	b3 = 0
	goto aO
aR:
	b5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b5 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = b5 + 1
aY:
	aJ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b6 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b6 + 1
aZ:
	ed = m.Env.PyException_GetTraceback(m, A)
	a = m.M
	aK = A
	q = aJ
	r = ed
	goto aS
P:
	em = m.G34
	en = m.Env.PyObject_VectorcallDict(m, em, b8, int32(-2147483646), int32(0))
	a = m.M
	s = en
	goto aV
aT:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+85)))
	if eh&8 == 0 {
		goto P
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aL)+28))
	b9 = ei
	goto aU
aW:
	ck = 570
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	ep = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(T)+88))
	eq = m.G24
	if cl != 0 {
		goto a0
	}
	K = ep + 1266
	L = ck
e:
	cE = *(*int32)(unsafe.Add(a, uint32(T)+92))
	al = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = aK
	if al == 0 {
		goto t
	}
	cF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cF {
		goto t
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cG
	if cG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
t:
	if q == 0 {
		goto u
	}
	cH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cH {
		goto u
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cI
	if cI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	cJ = 0
	if r == cJ {
		goto v
	}
	cK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cK {
		goto v
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cL
	if cL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	g = z
	h = cJ
	i = 0
	j = f
	k = K
	l = L
	goto a
aX:
	ci = *(*int32)(unsafe.Add(a, uint32(r)))
	if !(ci <= 1073741823) {
		u = z
		v = s
		w = f
		goto g
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cj
	if cj != 0 {
		u = z
		v = s
		w = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	u = z
	v = s
	w = f
	goto g
a0:
	if s != 0 {
		goto a1
	}
	af = 570
a2:
	if s != 0 {
		goto a3
	}
	ag = eo + 1266
a4:
	B = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	t = *(*int32)(unsafe.Add(a, uint32(eq)))
	if B == t {
		goto i
	}
	er = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(er)+84))
	if cm&67108864 == 0 {
		goto a5
	}
	es = Fn6309(m, B, t)
	a = m.M
	aQ = es
U:
	if aQ != 0 {
		goto i
	}
	K = ag
	L = af
	goto e
a1:
	af = b3
	goto a2
a3:
	ag = 0
	goto a4
i:
	eB = m.G1
	Fn6298(m, eB+51229, af, ag)
	a = m.M
	Fn6399(m, T, b+88, b+84, b+92)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cr {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cr + 1
a6:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cs
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	ah = m.Env.PyObject_VectorcallMethod(m, eD, b+72, int32(-2147483647), cs)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ct {
		goto V
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cu
	if cu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	eE = m.G1
	if ah != 0 {
		goto a7
	}
	K = eE + 1266
	L = 574
	goto e
a5:
	et = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+84))
	if -1 < eu {
		goto j
	}
	if -1 < cm {
		goto j
	}
	ev = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if ev&1073741824 == 0 {
		goto j
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if ew&64 == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if aN == 0 {
		goto a8
	}
	ex = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if 1 <= cn {
		goto a9
	}
	K = ex + 1266
	L = ck
	goto e
j:
	eA = m.Env.PyErr_GivenExceptionMatches(m, B, t)
	a = m.M
	aQ = eA
	goto U
a8:
	aP = B
ba:
	if aP == 0 {
		goto bb
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aP)+128))
	if cq == t {
		goto i
	}
	aP = cq
	goto ba
a9:
	co = cn
	aO = aN + 16
bc:
	ey = *(*int32)(unsafe.Add(a, uint32(aO)))
	if ey == t {
		goto i
	}
	cp = co + -1
	if cp != 0 {
		co = cp
		aO = aO + 4
		goto bc
	}
	K = ag
	L = af
	goto e
bb:
	ez = m.G18
	aQ = base.B2i32(t == ez)
	goto U
a7:
	cv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cv {
		goto W
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cw
	if cw != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
W:
	cx = m.Env.PyThreadState_Get(m)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aj == 0 {
		goto X
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if eF == J {
		goto X
	}
	eG = m.Env.PyException_SetTraceback(m, aj, J)
	a = m.M
X:
	ak = *(*int32)(unsafe.Add(a, uint32(cx)+88))
	*(*int32)(unsafe.Add(a, uint32(cx)+88)) = aj
	if ak == 0 {
		goto w
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cy {
		goto w
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cz
	if cz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
w:
	if ai == 0 {
		goto x
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cA {
		goto x
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cB
	if cB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
x:
	if J == 0 {
		goto y
	}
	cC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cC {
		goto y
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cD
	if cD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
y:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	eH = m.G1
	K = eH + 1266
	L = 575
	goto e
}
func Fn8400(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dr, d, b, ds, dt, aU, du, dv, dw, dx, aV, ao, dy, aW, dz, dA int32
	var p, dB, aX, ap, dC, aY, dD, dE, u, aZ, aq, a0, a1, a2, a3, a4 int32
	var ar, a5, dF, a6, W, a7, a8, a9, ba, bb, dG, dH, dI, bc, as, dJ int32
	var bd, dK, dL, v, at, dM, be, bf, bg, bh, dN, dO, X, dP, dQ, O int32
	var au, bi, bj, dR, C, bk, bl, dS, dT, dU, dV, dW, bm, bn, bo, dX int32
	var av, bp, dY, dZ, Y, d0, d1, P, aw, bq, br, d2, bs, ax, d3, bt int32
	var d4, d5, w, d6, bu, bv, bw, ay, bx, by, d7, d8, d9, bz, bA, ea int32
	var eb, Z, ec, ed, Q, az, bB, bC, ee, bD, aA, ef, bE, eg, eh, x int32
	var bF, ei, bG, bH, bI, ej, bJ, aB, ek, bK, el, em, y, R, en, bL int32
	var bM, bN, eo, ep, eq, er, o, es, aC, bO, et, aa, eu, ev, ew, bP int32
	var q, bQ, ex, ey, bR, ez, eA, bS, bT, bU, bV, bW, S, D, E, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, eB, eC, T, b5, b6, ab, aD, b7, b8 int32
	var eD, b9, aE, eE, ca, eF, eG, g, eH, eI, cb, cc, cd, eJ, aF, ac int32
	var ce, ad, eK, cf, aG, eL, cg, eM, eN, h, eO, eP, ch, ci, cj, eQ int32
	var ae, aH, ck, e, cl, eR, eS, F, aI, cm, cn, co, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, cp, cq, e1, G, aJ, cr, cs, e2, ct, aK, e3, cu int32
	var e4, e5, i, e6, e7, cv, cw, cx, e8, af, aL, cy, f, cz, e9, fa int32
	var H, aM, cA, cB, cC, fb, fc, fd, fe, ff, fg, fh, fi, cD, cE, fj int32
	var I, z, cF, cG, fk, aN, cH, cI, fl, fm, cJ, fn, fo, fp, aO, fq int32
	var fr, cK, fs, cL, ft, fu, fv, fw, r, aP, J, fx, ag, cM, cN, j int32
	var U, cO, cP, fy, fz, fA, ah, cQ, cR, A, cS, B, aQ, cT, fB, cU int32
	var aR, cV, fC, cW, fD, fE, cX, cY, cZ, c0, c1, ai, c2, c3, aS, c4 int32
	var fF, c5, aj, c6, c7, c8, c9, da, db, dc, dd, de, df, V, ak, al int32
	var am, dg, dh, k, l, n, di, dj, s, t, K, L, dk, dl, c, aT int32
	var fG, dm, N, an int32
	var fH, fI, fJ float64
	var fK, fL, dn, do, fM, fN, dp, dq int64
	dr = m.G0
	d = dr - 32
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ds {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	default:
		an = 0
	}
j:
	m.G0 = d + 32
	return an
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8074(m, l0)
	a = m.M
	an = N
	goto j
a:
	aT = 0
	fG = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fG == aT {
		N = aT
		goto d
	}
	dm = m.G1
	Fn8270(m)
	a = m.M
	Fn8063(m, dm+15754, c, dm+1558)
	a = m.M
	N = aT
	goto d
g:
	dk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dk {
		c = K
		goto a
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dl
	if dl != 0 {
		c = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	c = K
	goto a
c:
	if t == 0 {
		c = s
		goto a
	}
	K = s
	L = t
	goto g
b:
	di = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < di {
		s = l
		t = n
		goto c
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dj
	if dj != 0 {
		s = l
		t = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	s = l
	t = n
	goto c
k:
	dg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dg {
		goto t
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dh
	if dh != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
t:
	if ak == 0 {
		s = al
		t = am
		goto c
	}
	k = ak
	l = al
	n = am
	goto b
u:
	V = dd
	ak = 0
	al = de
	am = df
	goto k
h:
	cO = m.T0[U].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if cO != 0 {
		goto Y
	}
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP == 0 {
		goto v
	}
	fy = m.G25
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = Fn8086(m, cP, fz)
	a = m.M
	if fA != 0 {
		goto Z
	}
	s = 970
	t = j
	goto c
i:
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d9 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[57])))
	bz = Fn8332(m, d8, d9)
	a = m.M
	if 0 <= bz {
		goto aa
	}
	c = 958
	goto a
w:
	d2 = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[55])))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+32))
	d3 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bt == 0 {
		goto ab
	}
	d4 = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, ax, bs)
	a = m.M
	w = d4
ac:
	if w != 0 {
		goto ad
	}
	c = 956
	goto a
x:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bp
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dZ
	Y = 955
	d0 = m.G24
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	P = Fn8056(m, d1, d+20, -2147483647)
	a = m.M
	if P == bp {
		c = Y
		goto a
	}
	aw = 0
	Fn8097(m, P, aw, aw, aw)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bq {
		c = Y
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = br
	if br != 0 {
		c = Y
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = Y
	goto a
l:
	if av == 0 {
		goto w
	}
	goto x
X:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bo
	if l2 == bo {
		goto ae
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	j = bn
	U = dX
	goto h
af:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dH = m.G5
	if dG == dH {
		goto i
	}
	dI = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[55])))
	as = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dJ = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bd == 0 {
		goto ag
	}
	dK = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, as, bc)
	a = m.M
	v = dK
ah:
	if v != 0 {
		goto ai
	}
	c = 952
	goto a
W:
	if l2 != 0 {
		goto aj
	}
	c = 948
	goto a
V:
	dt = m.G5
	if l2 == dt {
		goto ak
	}
	aU = 921
	if l2 == 0 {
		c = aU
		goto a
	}
	du = m.G1
	dv = m.G10
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	m.Env.PyErr_SetString(m, dw, du+32934)
	a = m.M
	c = aU
	goto a
ak:
	dx = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[55])))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dy = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if aW == 0 {
		goto al
	}
	dz = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, ao, aV)
	a = m.M
	p = dz
am:
	if p != 0 {
		goto an
	}
	c = 947
	goto a
al:
	dA = m.Env.PyObject_GetAttr(m, ao, aV)
	a = m.M
	p = dA
	goto am
an:
	dB = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[56])))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dC = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if aY == 0 {
		goto ao
	}
	dD = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, ap, aX)
	a = m.M
	u = dD
ap:
	aZ = 947
	aq = 0
	if u == aq {
		dd = p
		de = aZ
		df = aq
		goto u
	}
	a0 = Fn8291(m, p, u)
	a = m.M
	if a0 < 0 {
		V = p
		ak = u
		al = aZ
		am = aq
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a1 {
		goto y
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		goto z
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a4
	if a4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	if a0 == 0 {
		goto af
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a5 {
		a6 = ar
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a5 + 1
	dF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a6 = dF
aq:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if W == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a7 {
		goto m
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = a8
	if a8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	an = a6
	goto j
ao:
	dE = m.Env.PyObject_GetAttr(m, ap, aX)
	a = m.M
	u = dE
	goto ap
aj:
	a9 = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ba {
		N = a9
		goto d
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = ba + 1
	N = bb
	goto d
ag:
	dL = m.Env.PyObject_GetAttr(m, as, bc)
	a = m.M
	v = dL
	goto ah
ai:
	at = 0
	dM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	be = Fn8280(m, dM, v)
	a = m.M
	if !(at <= be) {
		k = v
		l = 952
		n = at
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bf {
		goto A
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bg
	if bg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	if be == 0 {
		goto ar
	}
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bh
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dO
	X = 953
	dP = m.G24
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	O = Fn8056(m, dQ, d+20, -2147483647)
	a = m.M
	if O == bh {
		c = X
		goto a
	}
	au = 0
	Fn8097(m, O, au, au, au)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bi {
		c = X
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bj
	if bj != 0 {
		c = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	c = X
	goto a
ar:
	dR = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[60])))
	if C == bk {
		goto w
	}
	bl = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dS = m.G34
	if bl != dS {
		goto as
	}
	dT = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if dT&-6 != 8 {
		goto x
	}
	dU = *(*int32)(unsafe.Add(a, uint32(C)+12))
	av = base.B2i32(dU != 1)
	goto l
as:
	dV = m.G33
	if bl == dV {
		fH = *(*float64)(unsafe.Add(a, uint32(C)+8))
		av = base.F64_ne(fH, float64(1))
		goto l
	}
	dW = m.Env.PyObject_RichCompare(m, C, bk, int32(3))
	a = m.M
	bm = Fn8277(m, dW)
	a = m.M
	if 0 <= bm {
		av = bm
		goto l
	}
	c = 954
	goto a
ae:
	s = 972
	t = bn
	goto c
ab:
	d5 = m.Env.PyObject_GetAttr(m, ax, bs)
	a = m.M
	w = d5
	goto ac
ad:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bu = Fn8295(m, d6, w)
	a = m.M
	if bu == 0 {
		k = w
		l = 956
		n = at
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		goto B
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bw
	if bw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bu
	bx = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bx {
		goto i
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = by
	if by != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto i
aa:
	if bz == 0 {
		goto at
	}
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bA
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eb
	Z = 959
	ec = m.G24
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	Q = Fn8056(m, ed, d+20, -2147483647)
	a = m.M
	if Q == bA {
		c = Z
		goto a
	}
	az = 0
	Fn8097(m, Q, az, az, az)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bB {
		c = Z
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bC
	if bC != 0 {
		c = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	c = Z
	goto a
at:
	ee = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[55])))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ef = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if bE == 0 {
		goto au
	}
	eg = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, aA, bD)
	a = m.M
	x = eg
av:
	if x != 0 {
		goto aw
	}
	c = 960
	goto a
au:
	eh = m.Env.PyObject_GetAttr(m, aA, bD)
	a = m.M
	x = eh
	goto av
aw:
	bF = 0
	ei = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bG = Fn8290(m, x, ei, bF)
	a = m.M
	if bG == 0 {
		dd = x
		de = 960
		df = bF
		goto u
	}
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bH {
		goto C
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bI
	if bI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bG
	ej = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[56])))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ek = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(ek)+72))
	if bK == 0 {
		goto ax
	}
	el = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, aB, bJ)
	a = m.M
	y = el
ay:
	if y != 0 {
		goto az
	}
	c = 962
	goto a
ax:
	em = m.Env.PyObject_GetAttr(m, aB, bJ)
	a = m.M
	y = em
	goto ay
az:
	R = 0
	en = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bL = Fn8293(m, en, y)
	a = m.M
	if !(R <= bL) {
		k = y
		l = 962
		n = R
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bM {
		goto D
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bN
	if bN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	if bL == 0 {
		goto aA
	}
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eq = Fn8375(m, ep)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[62])))
	o = Fn8249(m, eq, er)
	a = m.M
	if o != 0 {
		goto aB
	}
	c = 965
	goto a
aA:
	eD = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[63])))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eE = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(eE)+72))
	if ca == 0 {
		goto aC
	}
	eF = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, aE, b9)
	a = m.M
	g = eF
aD:
	if g != 0 {
		goto aE
	}
	c = 967
	goto a
aB:
	es = m.G1
	aC = 0
	bO = 965
	et = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aa = m.Env.PyObject_Str(m, et)
	a = m.M
	if aa == aC {
		D = bO
		E = aC
		goto E
	}
	eu = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[64])))
	ev = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ew = m.G20
	if ev == ew {
		q = aa
		goto aF
	}
	bP = Fn8249(m, aa, eu)
	a = m.M
	if bP == 0 {
		D = bO
		E = aC
		goto E
	}
	q = bP
aF:
	bQ = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ey
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	bR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	ez = *(*int32)(unsafe.Add(a, uint32(o)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bT = 25
	bU = 31
	bV = 2
	bW = 7
	S = Fn8292(m, d+16, 4, ez+eA+44, bS<<(uint(bT)%32)>>(uint(bU)%32)+int32(uint32(bS)>>(uint(bV)%32))&bW|(bR<<(uint(bT)%32)>>(uint(bU)%32)+int32(uint32(bR)>>(uint(bV)%32))&bW))
	a = m.M
	if S != 0 {
		goto aG
	}
	D = 964
	E = q
E:
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bX {
		goto F
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bY
	if bY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	if E == 0 {
		c = D
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bZ {
		c = D
		goto a
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b0
	if b0 != 0 {
		c = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	c = D
	goto a
aG:
	b1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b1 {
		goto G
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b2
	if b2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	b3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b3 {
		goto H
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b4
	if b4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S
	eB = m.G24
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	T = Fn8056(m, eC, d+12, -2147483647)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b5 {
		goto I
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b6
	if b6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
I:
	ab = 963
	if T == 0 {
		c = ab
		goto a
	}
	aD = 0
	Fn8097(m, T, aD, aD, aD)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b7 {
		c = ab
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b8
	if b8 != 0 {
		c = ab
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	c = ab
	goto a
aC:
	eG = m.Env.PyObject_GetAttr(m, aE, b9)
	a = m.M
	g = eG
	goto aD
aE:
	eH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eI = m.G34
	if eH != eI {
		goto aH
	}
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	if cb <= 1073741823 {
		goto aI
	}
	ad = g
n:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	eK = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[67])))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eL = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if cg == 0 {
		goto aJ
	}
	eM = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, aG, cf)
	a = m.M
	h = eM
aK:
	if h != 0 {
		goto aL
	}
	c = 968
	goto a
J:
	if 1073741823 < aF {
		ad = ac
		goto n
	}
	ce = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ce
	if ce != 0 {
		ad = ac
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ad = ac
	goto n
aH:
	cd = m.Env.PyNumber_Long(m, g)
	a = m.M
	if cd != 0 {
		goto aM
	}
	k = g
	l = 967
	n = R
	goto b
aI:
	cc = cb + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cc
	aF = cc
	ac = g
	goto J
aM:
	eJ = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = eJ
	ac = cd
	goto J
aJ:
	eN = m.Env.PyObject_GetAttr(m, aG, cf)
	a = m.M
	h = eN
	goto aK
aL:
	eO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eP = m.G34
	if eO != eP {
		goto aN
	}
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	if ch <= 1073741823 {
		goto aO
	}
	e = h
o:
	cl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eR = m.G34
	eS = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[60])))
	if cl != eR {
		goto aP
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aI&1 == 0 {
		goto aQ
	}
	cm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cm {
		aJ = F
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cm + 1
	aJ = F
K:
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cr {
		goto L
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cs
	if cs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ
	e2 = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[68])))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	e3 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if cu == 0 {
		goto aR
	}
	e4 = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, aK, ct)
	a = m.M
	i = e4
aS:
	if i != 0 {
		goto aT
	}
	c = 969
	goto a
M:
	if 1073741823 < aH {
		e = ae
		goto o
	}
	ck = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ck
	if ck != 0 {
		e = ae
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = ae
	goto o
aN:
	cj = m.Env.PyNumber_Long(m, h)
	a = m.M
	if cj != 0 {
		goto aU
	}
	K = 968
	L = h
	goto g
aO:
	ci = ch + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ci
	ae = h
	aH = ci
	goto M
aU:
	eQ = *(*int32)(unsafe.Add(a, uint32(h)))
	ae = cj
	aH = eQ
	goto M
e:
	if G != 0 {
		aJ = G
		goto K
	}
	k = e
	l = 968
	n = R
	goto b
aV:
	cp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cn != 0 {
		goto aW
	}
	cq = cp
aX:
	e1 = m.Env.PyLong_FromLong(m, cq+1)
	a = m.M
	G = e1
	goto e
aP:
	eY = m.G33
	if cl != eY {
		goto aY
	}
	fI = *(*float64)(unsafe.Add(a, uint32(e)+8))
	eZ = m.Env.PyFloat_FromDouble(m, base.F64_add(fI, float64(1)))
	a = m.M
	G = eZ
	goto e
aQ:
	cn = aI & 2
	co = int32(uint32(aI) >> 3)
	if co == 1 {
		goto aV
	}
	if co != 2 {
		goto aZ
	}
	fK = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	fL = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	dn = fK<<30 | fL
	if cn != 0 {
		goto a0
	}
	do = dn
a1:
	eT = m.Env.PyLong_FromLongLong(m, do+1)
	a = m.M
	G = eT
	goto e
aZ:
	eU = m.G34
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+48))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, e, F)
	a = m.M
	G = eX
	goto e
a0:
	do = 0 - dn
	goto a1
aY:
	e0 = m.Env.PyNumber_Add(m, e, F)
	a = m.M
	G = e0
	goto e
aW:
	cq = 0 - cp
	goto aX
aR:
	e5 = m.Env.PyObject_GetAttr(m, aK, ct)
	a = m.M
	i = e5
	goto aS
aT:
	e6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e7 = m.G34
	if e6 != e7 {
		goto a2
	}
	cv = *(*int32)(unsafe.Add(a, uint32(i)))
	if cv <= 1073741823 {
		goto a3
	}
	f = i
p:
	cz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e9 = m.G34
	fa = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[60])))
	if cz != e9 {
		goto a4
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aM&1 == 0 {
		goto a5
	}
	cA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cA {
		z = H
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cA + 1
	z = H
N:
	cF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cF {
		goto O
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cG
	if cG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aN = m.Env.PyNumber_Rshift(m, z, fk)
	a = m.M
	if aN != 0 {
		goto a6
	}
	K = 969
	L = z
	goto g
P:
	if 1073741823 < aL {
		f = af
		goto p
	}
	cy = aL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cy
	if cy != 0 {
		f = af
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = af
	goto p
a2:
	cx = m.Env.PyNumber_Long(m, i)
	a = m.M
	if cx != 0 {
		goto a7
	}
	K = 969
	L = i
	goto g
a3:
	cw = cv + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cw
	af = i
	aL = cw
	goto P
a7:
	e8 = *(*int32)(unsafe.Add(a, uint32(i)))
	af = cx
	aL = e8
	goto P
f:
	if I != 0 {
		z = I
		goto N
	}
	k = f
	l = 969
	n = R
	goto b
a8:
	cD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if cB != 0 {
		goto a9
	}
	cE = cD
ba:
	fj = m.Env.PyLong_FromLong(m, cE+1)
	a = m.M
	I = fj
	goto f
a4:
	fg = m.G33
	if cz != fg {
		goto bb
	}
	fJ = *(*float64)(unsafe.Add(a, uint32(f)+8))
	fh = m.Env.PyFloat_FromDouble(m, base.F64_add(fJ, float64(1)))
	a = m.M
	I = fh
	goto f
a5:
	cB = aM & 2
	cC = int32(uint32(aM) >> 3)
	if cC == 1 {
		goto a8
	}
	if cC != 2 {
		goto bc
	}
	fM = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	fN = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	dp = fM<<30 | fN
	if cB != 0 {
		goto bd
	}
	dq = dp
be:
	fb = m.Env.PyLong_FromLongLong(m, dq+1)
	a = m.M
	I = fb
	goto f
bc:
	fc = m.G34
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+48))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, f, H)
	a = m.M
	I = ff
	goto f
bd:
	dq = 0 - dp
	goto be
bb:
	fi = m.Env.PyNumber_Add(m, f, H)
	a = m.M
	I = fi
	goto f
a9:
	cE = 0 - cD
	goto ba
a6:
	cH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cH {
		goto Q
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cI
	if cI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aN
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aN
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = fm
	cJ = d + 16 | 4
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[69])))
	fp = m.G62
	aO = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	if fo != aO {
		goto bf
	}
	cK = 24
bg:
	fs = m.G62
	cL = *(*int32)(unsafe.Add(a, uint32(fs+cK)))
	if cL == 0 {
		goto R
	}
	ft = m.G62
	fu = m.T0[cL].(func(*base.Module, int32, int32, int32, int32) int32)(m, ft, cJ, -2147483645, 0)
	a = m.M
	r = fu
bh:
	aP = 970
	if r == 0 {
		c = aP
		goto a
	}
	J = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if J != 0 {
		goto bi
	}
	k = r
	l = aP
	n = 0
	goto b
R:
	fv = m.G62
	fw = m.Env.PyObject_VectorcallDict(m, fv, cJ, int32(-2147483645), int32(0))
	a = m.M
	r = fw
	goto bh
bf:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+85)))
	if fq&8 == 0 {
		goto R
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aO)+28))
	cK = fr
	goto bg
bi:
	fx = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(fx)+112))
	if ag == 0 {
		k = r
		l = aP
		n = J
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cM {
		j = J
		U = ag
		goto h
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cN
	if cN != 0 {
		j = J
		U = ag
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = J
	U = ag
	goto h
v:
	c8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c8 {
		goto S
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c9
	if c9 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	da = m.G5
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < db {
		N = da
		goto d
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = db + 1
	N = dc
	goto d
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
Y:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cO
	if ah == 0 {
		goto q
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cQ {
		goto q
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cR
	if cR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cS {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cS + 1
bj:
	B = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if B == 0 {
		V = A
		ak = 0
		al = 971
		am = j
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cT {
		cU = aQ
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cT + 1
	fB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cU = fB
bk:
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = cU
	aR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cV {
		cW = aR
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cV + 1
	fC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cW = fC
bl:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = cW
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	cX = m.Env.PyObject_VectorcallMethod(m, fE, d+16, int32(-2147483646), int32(0))
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cY {
		goto T
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cZ
	if cZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
T:
	c0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c0 {
		goto U
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c1
	if c1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
U:
	if cX == 0 {
		s = 971
		t = j
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cX
	if ai == 0 {
		goto r
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c2 {
		goto r
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c3
	if c3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
r:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < c4 {
		c5 = aS
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = c4 + 1
	fF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c5 = fF
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c6 {
		goto s
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c7
	if c7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	an = c5
	goto j
}
func Fn8401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, di, b, aK, as, at, aL, au, aM, av, aN, dj, dk, aO, dl, V int32
	var aP, aw, aQ, dm, aR, dn, aS, ax, do, W, dp, dq, dr, X, aT, aU int32
	var Y, aV, aW, Z, aX, ay, az, aA, aY, ds, aa, aZ, aB, dt, a0, du int32
	var a1, d, A, c, a2, dv, a3, dw, a4, dx, B, dy, a5, a6, a7, dz int32
	var dA, dB, ab, a8, a9, ac, ba, bb, bc, dC, k, dD, bd, be, dE, dF int32
	var dG, dH, bf, ad, bg, bh, bi, dI, dJ, bj, dK, bk, dL, dM, u, bl int32
	var bm, bn, bo, dN, dO, bp, dP, dQ, G, aC, bq, br, bs, dR, bt, bu int32
	var dS, dT, dU, dV, dW, bv, aD, bw, dX, dY, bx, dZ, d0, H, aE, by int32
	var bz, bA, d1, bB, d2, bC, d3, d4, v, ae, bD, bE, bF, bG, l, d5 int32
	var bH, d6, bI, d7, d8, w, n, bJ, bK, bL, d9, ea, bM, eb, bN, ec int32
	var bO, ed, ee, x, ef, eg, eh, o, bP, bQ, bR, ei, ej, ek, q, bS int32
	var el, em, bT, en, eo, bU, bV, bW, bX, bY, I, bZ, b0, b1, b2, ep int32
	var eq, J, b3, b4, af, aF, b5, b6, b7, er, b8, es, b9, et, eu, g int32
	var ev, ew, ca, cb, cc, ex, ag, aG, cd, f, ey, ce, ez, cf, eA, eB int32
	var h, cg, eC, eD, ch, ci, cj, eE, ah, aH, ck, r, e, cl, cm, eF int32
	var cn, eG, co, eH, cp, cq, cr, eI, cs, ct, cu, eJ, cv, eK, cw, cx int32
	var cy, cz, cA, eL, cB, eM, cC, eN, cD, eO, eP, eQ, eR, eS, eT, eU int32
	var eV, eW, eX, eY, ai, C, aj, ak, K, al, cE, cF, cG, cH, cI, cJ int32
	var s, cK, cL, cM, cN, y, cO, eZ, e0, cP, cQ, cR, cS, cT, z, cU int32
	var D, L, N, O, cV, cW, P, Q, R, cX, cY, E, F, am, an, cZ int32
	var c0, ao, c1, aI, c2, c3, c4, c5, i, j, c6, S, aJ, c7, c8, c9 int32
	var p, t, da, db, ap, dc, dd, aq, de, df, ar, dg, dh, T int32
	var e1, e2 int64
	var e3, e4 float64
	_, _, _, _ = dr, dy, dB, eW
	U = 0
	di = m.G0
	b = di - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aK = m.G1
	e1 = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e2
	if l3 == U {
		goto z
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto k
	}
	if as == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 11596
	dy = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aj
	}
	a5 = B + 7248
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	if l2 < 1 {
		goto al
	}
	a6 = 3
am:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6
	if l2 < 1 {
		goto an
	}
	a7 = B + 24961
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7
	dz = m.G10
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, B+94797, b)
	a = m.M
f:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
l:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ac == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
m:
	bc = m.G1
	Fn8063(m, bc+11573, 974, bc+1558)
	a = m.M
	T = 0
g:
	m.G0 = b + 112
	return T
D:
	if k != 0 {
		goto ap
	}
	i = 995
	j = d
a:
	c6 = m.G1
	Fn8063(m, c6+11573, i, c6+1558)
	a = m.M
	p = 0
	t = j
d:
	da = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < da {
		goto E
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = db
	if db != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap == 0 {
		goto n
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dc {
		goto n
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dd
	if dd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
n:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		goto o
	}
	de = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < de {
		goto o
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = df
	if df != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
o:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ar == 0 {
		T = p
		goto g
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dg {
		T = p
		goto g
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dh
	if dh != 0 {
		T = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	T = p
	goto g
aq:
	dC = m.Env.PyObject_GetAttr(m, c, a3)
	a = m.M
	k = dC
	goto D
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 + 1
ar:
	dv = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[55])))
	dw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	if a4 == 0 {
		goto aq
	}
	dx = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, c, a3)
	a = m.M
	k = dx
	goto D
z:
	switch l2 + -1 {
	case 0:
		ay = 0
		az = U
		goto F
	case 1:
		aW = U
		goto G
	case 2:
		goto as
	default:
		goto ai
	}
k:
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X == 0 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aT {
		goto f
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aU
	if aU != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto f
A:
	dj = m.G1
	dk = Fn8248(m, l3, l1+l2<<2, b+96, b+72, l2, as, dj+11596)
	a = m.M
	if dk < 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aO != 0 {
		aw = aO
		goto at
	}
	dl = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[60])))
	aP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aP {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aP + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	aw = V
at:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aQ != 0 {
		ax = aQ
		goto av
	}
	dm = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < aR {
		goto aw
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = aR + 1
aw:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS
	ax = aS
av:
	if l2 != 0 {
		d = aw
		A = ax
		goto h
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if do != 0 {
		d = aw
		A = ax
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W + 11596
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W + 95378
	dp = m.G10
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, W+94797, b+48)
	a = m.M
	goto k
B:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aN {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aN + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	goto A
C:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aM {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aM + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	goto B
ah:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aL {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aL + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	goto C
F:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aY {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = aY + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	if ay != 0 {
		aB = ay
		goto aB
	}
	ds = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[60])))
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aZ {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aZ + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	aB = aa
aB:
	if az != 0 {
		d = aB
		A = az
		goto h
	}
	dt = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < a0 {
		goto aD
	}
	du = m.G5
	*(*int32)(unsafe.Add(a, uint32(du))) = a0 + 1
aD:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	d = aB
	A = a1
	goto h
G:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aX {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aX + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	ay = Z
	az = aW
	goto F
as:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aV {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aV + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
	aW = Y
	goto G
aj:
	a5 = B + 7675
	goto ak
al:
	a6 = 1
	goto am
an:
	a7 = B + 95378
	goto ao
p:
	c7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c7 {
		goto H
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c8
	if c8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
H:
	c9 = m.G1
	Fn8063(m, c9+11573, aJ, c9+1558)
	a = m.M
	p = 0
	t = d
	goto d
ap:
	dD = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[57])))
	if k != bd {
		goto aG
	}
	ad = 1
q:
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto I
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	if ad == 0 {
		goto aH
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		p = c
		t = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bi + 1
	p = c
	t = d
	goto d
aG:
	be = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dE = m.G34
	if be == dE {
		dF = *(*int32)(unsafe.Add(a, uint32(k)+8))
		ad = dF & 1
		goto q
	}
	dG = m.G33
	if be == dG {
		e3 = *(*float64)(unsafe.Add(a, uint32(k)+8))
		ad = base.F64_eq(e3, float64(0))
		goto q
	}
	dH = m.Env.PyObject_RichCompare(m, k, bd, int32(2))
	a = m.M
	bf = Fn8277(m, dH)
	a = m.M
	if 0 <= bf {
		ad = bf
		goto q
	}
	S = k
	aJ = 995
	goto p
aH:
	dI = m.G5
	if A != dI {
		goto aI
	}
	l = d
r:
	d5 = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[73])))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bI == 0 {
		goto aJ
	}
	d7 = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, c, bH)
	a = m.M
	w = d7
aK:
	if w != 0 {
		goto aL
	}
	i = 1005
	j = l
	goto a
J:
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
	i = c4
	j = d
	goto a
aI:
	dJ = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[55])))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bk == 0 {
		goto aM
	}
	dL = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, c, bj)
	a = m.M
	u = dL
aN:
	if u != 0 {
		goto aO
	}
	i = 999
	j = d
	goto a
aM:
	dM = m.Env.PyObject_GetAttr(m, c, bj)
	a = m.M
	u = dM
	goto aN
aO:
	bl = Fn8293(m, A, u)
	a = m.M
	if !(0 <= bl) {
		S = u
		aJ = 999
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bm {
		goto K
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bn
	if bn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	if bl == 0 {
		goto aP
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bo
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dO
	bp = 1000
	dP = m.G24
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	G = Fn8056(m, dQ, b+100, -2147483647)
	a = m.M
	if G == bo {
		i = bp
		j = d
		goto a
	}
	aC = 0
	Fn8097(m, G, aC, aC, aC)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bq {
		i = bp
		j = d
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = br
	bs = 1000
	if br != 0 {
		i = bs
		j = d
		goto a
	}
	c4 = bs
	c5 = G
	goto J
aP:
	dR = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[60])))
	if d == bt {
		goto L
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dS = m.G34
	if bu != dS {
		goto aQ
	}
	dT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dT&-6 != 8 {
		goto aR
	}
	dU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aD = base.B2i32(dU != 1)
M:
	if aD == 0 {
		goto L
	}
aR:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bw
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dY
	bx = 1002
	dZ = m.G24
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	H = Fn8056(m, d0, b+100, -2147483647)
	a = m.M
	if H == bw {
		i = bx
		j = d
		goto a
	}
	aE = 0
	Fn8097(m, H, aE, aE, aE)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < by {
		i = bx
		j = d
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bz
	bA = 1002
	if bz == 0 {
		c4 = bA
		c5 = H
		goto J
	}
	i = bA
	j = d
	goto a
L:
	d1 = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[55])))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if bC == 0 {
		goto aS
	}
	d3 = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, c, bB)
	a = m.M
	v = d3
aT:
	if v != 0 {
		goto aU
	}
	i = 1003
	j = d
	goto a
aQ:
	dV = m.G33
	if bu == dV {
		e4 = *(*float64)(unsafe.Add(a, uint32(d)+8))
		aD = base.F64_ne(e4, float64(1))
		goto M
	}
	dW = m.Env.PyObject_RichCompare(m, d, bt, int32(3))
	a = m.M
	bv = Fn8277(m, dW)
	a = m.M
	if 0 <= bv {
		aD = bv
		goto M
	}
	i = 1001
	j = d
	goto a
aS:
	d4 = m.Env.PyObject_GetAttr(m, c, bB)
	a = m.M
	v = d4
	goto aT
aU:
	ae = Fn8295(m, v, A)
	a = m.M
	if ae == 0 {
		S = v
		aJ = 1003
		goto p
	}
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bD {
		goto N
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	if bE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		l = ae
		goto r
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG != 0 {
		l = ae
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = ae
	goto r
aJ:
	d8 = m.Env.PyObject_GetAttr(m, c, bH)
	a = m.M
	w = d8
	goto aK
aL:
	n = Fn8295(m, w, l)
	a = m.M
	if n != 0 {
		goto aV
	}
	bJ = 0
	aj = bJ
	ak = bJ
	K = w
	al = 1005
O:
	cE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cE {
		goto P
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cF
	if cF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
P:
	if aj == 0 {
		E = ak
		F = al
		goto i
	}
	cG = aj
	cH = ak
	cI = al
aW:
	D = cG
	L = cH
	N = 0
	O = cI
s:
	cV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cV {
		goto Q
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cW
	if cW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	if N == 0 {
		E = L
		F = O
		goto i
	}
	P = L
	Q = N
	R = O
R:
	cX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cX {
		E = P
		F = R
		goto i
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cY
	if cY != 0 {
		E = P
		F = R
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	E = P
	F = R
i:
	if E == 0 {
		ao = F
		goto t
	}
	am = E
	an = F
aX:
	cZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cZ {
		ao = an
		goto t
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c0
	if c0 != 0 {
		ao = an
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	ao = an
t:
	c1 = m.G1
	Fn8063(m, c1+11573, ao, c1+1558)
	a = m.M
	if n != 0 {
		aI = 0
		goto u
	}
	p = 0
	t = l
	goto d
u:
	c2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c2 {
		goto S
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c3
	if c3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	p = aI
	t = l
	goto d
b:
	cU = m.G1
	Fn8063(m, cU+11573, z, cU+1558)
	a = m.M
	aI = 0
	goto u
c:
	cK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cK {
		goto T
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cL
	if cL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cM {
		goto U
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cN
	if cN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if y != 0 {
		goto aY
	}
	P = c
	Q = s
	R = 1011
	goto R
V:
	*(*int32)(unsafe.Add(a, uint32(e))) = cJ + 1
	s = e
	goto c
aV:
	bK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bK {
		goto W
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bL
	if bL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[57])))
	bM = Fn8332(m, n, ea)
	a = m.M
	if !(0 <= bM) {
		z = 1006
		goto b
	}
	if bM == 0 {
		goto aZ
	}
	eb = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[73])))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if bO == 0 {
		goto a0
	}
	ed = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, c, bN)
	a = m.M
	x = ed
a1:
	if x != 0 {
		goto a2
	}
	z = 1009
	goto b
aZ:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b7 + 1
a3:
	er = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[63])))
	es = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(es)+72))
	if b9 == 0 {
		goto a4
	}
	et = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, c, b8)
	a = m.M
	g = et
a5:
	if g != 0 {
		goto a6
	}
	am = c
	an = 1011
	goto aX
a0:
	ee = m.Env.PyObject_GetAttr(m, c, bN)
	a = m.M
	x = ee
	goto a1
a2:
	ef = m.G1
	eg = Fn8375(m, x)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[62])))
	o = Fn8249(m, eg, eh)
	a = m.M
	if o == 0 {
		bP = 0
		D = x
		L = bP
		N = bP
		O = 1009
		goto s
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bQ {
		goto X
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bR
	if bR != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
X:
	ei = m.G1
	ej = Fn8375(m, l)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[62])))
	q = Fn8249(m, ej, ek)
	a = m.M
	if q == 0 {
		P = 0
		Q = o
		R = 1009
		goto R
	}
	bS = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = el
	em = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	bT = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	en = *(*int32)(unsafe.Add(a, uint32(o)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bV = 25
	bW = 31
	bX = 2
	bY = 7
	I = Fn8292(m, b+96, 4, en+eo+55, bU<<(uint(bV)%32)>>(uint(bW)%32)+int32(uint32(bU)>>(uint(bX)%32))&bY|(bT<<(uint(bV)%32)>>(uint(bW)%32)+int32(uint32(bT)>>(uint(bX)%32))&bY))
	a = m.M
	if I == 0 {
		D = q
		L = 0
		N = o
		O = 1008
		goto s
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bZ {
		goto Y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b0
	if b0 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	b1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b1 {
		goto Z
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b2
	if b2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	ep = m.G24
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	J = Fn8056(m, eq, b+92, -2147483647)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b3 {
		goto aa
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b4
	if b4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aa:
	af = 1007
	if J == 0 {
		z = af
		goto b
	}
	aF = 0
	Fn8097(m, J, aF, aF, aF)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b5 {
		z = af
		goto b
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b6
	if b6 != 0 {
		z = af
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	z = af
	goto b
a4:
	eu = m.Env.PyObject_GetAttr(m, c, b8)
	a = m.M
	g = eu
	goto a5
a6:
	ev = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ew = m.G34
	if ev != ew {
		goto a7
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if ca <= 1073741823 {
		goto a8
	}
	f = g
v:
	ey = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[74])))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if cf == 0 {
		goto a9
	}
	eA = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, c, ce)
	a = m.M
	h = eA
ba:
	cg = 1011
	if h == 0 {
		cG = f
		cH = c
		cI = cg
		goto aW
	}
	eC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eD = m.G34
	if eC != eD {
		goto bb
	}
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	if ch <= 1073741823 {
		goto bc
	}
	r = h
w:
	e = m.Env.PyNumber_Lshift(m, r, l)
	a = m.M
	if e == 0 {
		D = f
		L = c
		N = r
		O = cg
		goto s
	}
	cl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cl {
		goto ab
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cm
	if cm != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ab:
	eF = m.G5
	if f == eF {
		goto bd
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eG = m.G34
	if cn != eG {
		goto x
	}
	co = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(co) {
		goto be
	}
	eH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cp = eH * (1 - co&3)
	if cp != 0 {
		goto bf
	}
	cq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cq {
		ai = f
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cq + 1
	if f != 0 {
		s = f
		goto c
	}
	C = e
e:
	aj = f
	ak = c
	K = C
	al = 1011
	goto O
ac:
	if 1073741823 < aG {
		f = ag
		goto v
	}
	cd = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cd
	if cd != 0 {
		f = ag
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = ag
	goto v
a7:
	cc = m.Env.PyNumber_Long(m, g)
	a = m.M
	if cc != 0 {
		goto bg
	}
	aj = 0
	ak = c
	K = g
	al = 1011
	goto O
a8:
	cb = ca + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cb
	ag = g
	aG = cb
	goto ac
bg:
	ex = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = cc
	aG = ex
	goto ac
a9:
	eB = m.Env.PyObject_GetAttr(m, c, ce)
	a = m.M
	h = eB
	goto ba
ad:
	if 1073741823 < aH {
		r = ah
		goto w
	}
	ck = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ck
	if ck != 0 {
		r = ah
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	r = ah
	goto w
bb:
	cj = m.Env.PyNumber_Long(m, h)
	a = m.M
	if cj == 0 {
		C = h
		goto e
	}
	eE = *(*int32)(unsafe.Add(a, uint32(h)))
	ah = cj
	aH = eE
	goto ad
bc:
	ci = ch + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ci
	ah = h
	aH = ci
	goto ad
y:
	if ai != 0 {
		s = ai
		goto c
	}
	C = e
	goto e
bd:
	eX = m.G5
	eY = m.Env.PyNumber_And(m, eX, e)
	a = m.M
	ai = eY
	goto y
x:
	cz = *(*int32)(unsafe.Add(a, uint32(cn)+48))
	if cz == 0 {
		goto j
	}
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+52))
	if cA == 0 {
		goto j
	}
	eL = m.G38
	cB = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	if eL != cB {
		ai = cB
		goto y
	}
	eM = m.G38
	cC = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < cC {
		goto j
	}
	eN = m.G38
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = cD
	if cD != 0 {
		goto j
	}
	eO = m.G38
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 38
	eP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eQ
	eT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 96
	eU = m.G10
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, eT+95158, b+32)
	a = m.M
	C = e
	goto e
ae:
	eK = m.G34
	cw = *(*int32)(unsafe.Add(a, uint32(eK)+48))
	if cw == 0 {
		goto x
	}
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+52))
	if cx == 0 {
		goto x
	}
	cy = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	if cy != 0 {
		s = cy
		goto c
	}
	C = e
	goto e
be:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if eJ&1 == 0 {
		goto ae
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if cv < 1073741824 {
		cJ = cv
		goto V
	}
	s = e
	goto c
bf:
	cr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(cr) {
		goto ae
	}
	eI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cs = eI * (1 - cr&3)
	if cs != 0 {
		goto bh
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= ct {
		s = e
		goto c
	}
	cJ = ct
	goto V
bh:
	cu = m.Env.PyLong_FromSsize_t(m, cs&cp)
	a = m.M
	if cu != 0 {
		s = cu
		goto c
	}
	C = e
	goto e
aY:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = s
	cO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cO {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cO + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	cP = m.Env.PyObject_VectorcallMethod(m, e0, b+96, int32(-2147483646), int32(0))
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cQ {
		goto af
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cR
	if cR != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	cS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cS {
		goto ag
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cT
	if cT != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	if cP != 0 {
		aI = cP
		goto u
	}
	z = 1010
	goto b
}
func Fn8720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, dr, b, a0, aw, ax, a1, ay, a2, az, a3, ds, dt, a4, du, T int32
	var a5, U, dv, aA, dw, V, a6, aB, aC, a7, aD, a8, dx, W, a9, y int32
	var dy, ba, bb, dz, dA, dB, z, bc, p, A, X, dC, aE, q, dD, bd int32
	var aF, be, aG, bf, dE, u, g, h, bg, dF, dG, c, bh, bi, bj, dH int32
	var dI, bk, bl, Y, bm, dJ, bn, Z, bo, bp, B, dK, dL, dM, dN, bq int32
	var br, dO, dP, dQ, C, bs, D, bt, aH, aI, bu, bv, d, bw, bx, aJ int32
	var dR, aK, i, E, by, bz, bA, dS, bB, bC, dT, dU, dV, aL, dW, dX int32
	var F, G, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, l, n, bN, bO int32
	var bP, bQ, bR, bS, bT, H, bU, bV, bW, bX, bY, bZ, dY, aa, r, o int32
	var dZ, b0, d0, d1, d2, d3, d4, aM, b1, aN, b2, d5, b3, aO, b4, d6 int32
	var d7, aP, b5, j, b6, b7, d8, aQ, d9, I, b8, b9, ea, eb, ec, ca int32
	var e, cb, ed, ab, cc, ee, cd, ce, ef, eg, aR, v, eh, ei, aS, aT int32
	var cf, cg, ch, ci, J, cj, w, ck, ej, ek, K, cl, cm, cn, co, cp int32
	var cq, L, el, cr, cs, f, N, ac, ct, cu, cv, k, cw, em, cx, cy int32
	var cz, aU, cA, O, cB, aV, cC, P, Q, cD, cE, cF, cG, ad, cH, cI int32
	var cJ, cK, cL, cM, x, ae, af, en, eo, ag, cN, cO, cP, cQ, cR, cS int32
	var aW, R, cT, ah, cU, cV, cW, cX, cY, cZ, c0, aX, aY, c1, ai, c2 int32
	var c3, aj, c4, c5, ak, c6, c7, c8, aZ, al, am, an, c9, da, s, t int32
	var db, dc, ao, dd, de, ap, df, dg, aq, dh, di, dj, ar, ep, eq, er int32
	var as, dk, dl, at, dm, dn, au, do, dp, dq, S int32
	var es, et int64
	_, _, _, _, _, _, _ = dy, dB, dN, dQ, dV, eo, er
	av = 0
	dr = m.G0
	b = dr - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	a0 = m.G1
	es = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = es
	et = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = et
	if l3 == av {
		goto L
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw < 0 {
		goto j
	}
	if aw == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 60138
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24961
	dy = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto am
	}
	ba = y + 7248
an:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba
	if l2 < 2 {
		goto ao
	}
	bb = 3
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bb
	dz = m.G10
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, y+94797, b)
	a = m.M
d:
	at = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if at == 0 {
		goto k
	}
	dm = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dm {
		goto k
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dn
	if dn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
k:
	au = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if au == 0 {
		goto l
	}
	do = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < do {
		goto l
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dp
	if dp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
l:
	dq = m.G1
	Fn8610(m, dq+60113, 364, dq+2627)
	a = m.M
	S = 0
e:
	m.G0 = b + 176
	return S
j:
	as = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if as == 0 {
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dk {
		goto d
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dl
	if dl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto d
P:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar + 60138
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ar + 24961
	ep = m.G10
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, ar+94797, b+80)
	a = m.M
	goto j
b:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = A
	X = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(X)+92))
	aE = dC
aq:
	q = *(*int32)(unsafe.Add(a, uint32(aE)))
	if q == 0 {
		goto ar
	}
	dD = m.G5
	if q != dD {
		goto as
	}
ar:
	bd = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if bd != 0 {
		aE = bd
		goto aq
	}
	aF = 0
	u = aF
	g = aF
	h = aF
at:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = p
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bg {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bg + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bc
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = p
	c = m.Env.PyObject_VectorcallMethod(m, dG, b+128, int32(-2147483645), int32(0))
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bh {
		goto Q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	if bi != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	if c == 0 {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dH = m.G31
	if bj == dH {
		goto av
	}
	dI = m.G30
	if bj != dI {
		goto aw
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bk != 2 {
		B = bk
		goto R
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bm {
		bn = bl
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bm + 1
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bn = dJ
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bo {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bo + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Z
	aH = Z
	aI = Y
S:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto T
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	l = aH
	n = aI
m:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bN
	if g == bN {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		goto n
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bP
	if bP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if u == 0 {
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bQ {
		goto o
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bR
	if bR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	if h == 0 {
		goto p
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bS {
		goto p
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bT
	if bT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	H = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = H
	if H != 0 {
		goto az
	}
	aX = l
	aY = n
	c1 = 377
aA:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ai == 0 {
		goto q
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c2 {
		goto q
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c3
	if c3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
q:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aj == 0 {
		goto r
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c4 {
		goto r
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c5
	if c5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
r:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ak == 0 {
		goto s
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c6 {
		goto s
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c7
	if c7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
s:
	c8 = m.G1
	Fn8610(m, c8+60113, c1, c8+2627)
	a = m.M
	aZ = 0
	if aY == aZ {
		s = aZ
		t = aX
		goto t
	}
	al = aZ
	am = aX
	an = aY
aB:
	c9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c9 {
		s = al
		t = am
		goto t
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = da
	if da != 0 {
		s = al
		t = am
		goto t
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	s = al
	t = am
t:
	if t == 0 {
		goto u
	}
	db = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < db {
		goto u
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dc
	if dc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ao == 0 {
		goto v
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dd {
		goto v
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = de
	if de != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
v:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ap == 0 {
		goto w
	}
	df = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < df {
		goto w
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dg
	if dg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
w:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aq == 0 {
		S = s
		goto e
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dh {
		S = s
		goto e
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = di
	if di != 0 {
		S = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	S = s
	goto e
L:
	switch l2 + -2 {
	case 0:
		aB = av
		goto U
	case 1:
		goto aC
	default:
		goto al
	}
M:
	ds = m.G1
	dt = Fn8688(m, l3, l1+l2<<2, b+128, b+112, l2, aw, ds+60138)
	a = m.M
	if dt < 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a4 != 0 {
		U = a4
		goto aD
	}
	du = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[81])))
	a5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a5 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a5 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	U = T
aD:
	if 1 < uint32(l2) {
		z = U
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if dv == 0 {
		dj = l2
		goto P
	}
	aA = l2 + 1
	if aA == 2 {
		z = U
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b+112+aA<<2)))
	if dw == 0 {
		dj = aA
		goto P
	}
	z = U
	goto b
N:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a3 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a3 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	goto M
O:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a2 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a2 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	goto N
ak:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a1 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a1 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	goto O
U:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a7 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a7 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a8 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a8 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	if aB != 0 {
		z = aB
		goto b
	}
	dx = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[81])))
	a9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a9 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a9 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	z = W
	goto b
aC:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a6 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = a6 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	aB = V
	goto U
am:
	ba = y + 7675
	goto an
ao:
	bb = 2
	goto ap
as:
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < be {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = be + 1
aM:
	aG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bf {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bf + 1
aN:
	dE = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	u = q
	g = aG
	h = dE
	goto at
c:
	bZ = *(*int32)(unsafe.Add(a, uint32(X)+88))
	dY = m.G25
	aa = 374
	if bZ == 0 {
		R = aa
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	o = *(*int32)(unsafe.Add(a, uint32(dY)))
	if r == o {
		goto x
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dZ)+84))
	if b0&67108864 == 0 {
		goto aO
	}
	d0 = Fn8630(m, r, o)
	a = m.M
	aP = d0
V:
	if aP == 0 {
		R = aa
		goto g
	}
x:
	b5 = m.G1
	Fn8610(m, b5+60113, 374, b5+2627)
	a = m.M
	Fn8611(m, X, b+172, b+164, b+168)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+164))
	b6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b6 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = b6 + 1
aP:
	b7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[82])))
	aQ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[83])))
	d9 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, d8, aQ, d9)
	a = m.M
	if I == 0 {
		goto aQ
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b8 {
		e = I
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = b8 + 1
	e = I
W:
	cb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ed = m.G25
	if cb != ed {
		goto aR
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)+36))
	cc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cc {
		v = ab
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cc + 1
	v = ab
X:
	eh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ei = m.G21
	if eh == ei {
		goto aS
	}
	J = e
	cj = b + 128 | 4
	w = 0
	ck = -2147483645
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bc
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ek
	K = Fn8622(m, J, cj, ck)
	a = m.M
	if w == 0 {
		goto y
	}
	cl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cl {
		goto y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cm
	if cm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	cn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cn {
		goto Y
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = co
	if co != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	cp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cp {
		goto Z
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cq
	if cq != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	L = 0
	if K == L {
		f = L
		goto a
	}
	el = m.G5
	Fn8697(m, K, el)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cr {
		f = L
		goto a
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cs
	if cs != 0 {
		f = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	f = L
a:
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ac
	if f == ac {
		goto z
	}
	ct = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ct {
		goto z
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cu
	if cu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	cv = *(*int32)(unsafe.Add(a, uint32(N)+92))
	k = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	if k == cw {
		goto aU
	}
	em = m.G5
	if k != em {
		goto aV
	}
aU:
	cx = 0
	if k == cx {
		goto A
	}
	cy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cy {
		goto A
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cz
	if cz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	cC = 0
	P = cC
	Q = cC
	cD = cx
aW:
	Fn8611(m, N, b+160, b+156, b+152)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cE {
		goto aa
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cF
	if cF != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aa:
	cG = *(*int32)(unsafe.Add(a, uint32(N)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cD
	if ad == 0 {
		goto B
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cH {
		goto B
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cI
	if cI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
B:
	if Q == 0 {
		goto C
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cJ {
		goto C
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cK
	if cK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
C:
	if P == 0 {
		goto D
	}
	cL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cL {
		goto D
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cM
	if cM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
D:
	x = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+160))
	af = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if af == 0 {
		goto ab
	}
	en = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if en == x {
		goto ab
	}
	eo = m.Env.PyException_SetTraceback(m, af, x)
	a = m.M
ab:
	ag = *(*int32)(unsafe.Add(a, uint32(N)+88))
	*(*int32)(unsafe.Add(a, uint32(N)+88)) = af
	if ag == 0 {
		goto E
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cN {
		goto E
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cO
	if cO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
E:
	if ae == 0 {
		goto F
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cP {
		goto F
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cQ
	if cQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
F:
	if x == 0 {
		goto G
	}
	cR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cR {
		goto G
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cS
	if cS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aW
	R = 376
g:
	cT = *(*int32)(unsafe.Add(a, uint32(X)+92))
	ah = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = u
	if ah == 0 {
		goto H
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cU {
		goto H
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cV
	if cV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
H:
	if g == 0 {
		goto I
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cW {
		goto I
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cX
	if cX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	cY = 0
	if h == cY {
		goto J
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cZ {
		goto J
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c0
	if c0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	aX = 0
	aY = cY
	c1 = R
	goto aA
ac:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bY
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	goto ac
h:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto f
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
aw:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d == 0 {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto ad
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aJ
	dR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(dR)+112))
	i = m.T0[aK].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if i == aJ {
		by = aJ
		goto aX
	}
	E = m.T0[aK].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if E != 0 {
		goto aY
	}
	by = 1
aX:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto ae
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	dS = Fn8700(m)
	a = m.M
	if dS != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	bB = m.G1
	if i != 0 {
		goto a0
	}
	bC = 24961
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB + bC
	dT = m.G24
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_Format(m, dU, bB+48057, b+64)
	a = m.M
aZ:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aL
	if i != 0 {
		F = aL
		G = aL
		goto af
	}
	goto ac
a2:
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = C
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bs + 1
a3:
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = D
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bt {
		aH = D
		aI = C
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bt + 1
	aH = D
	aI = C
	goto S
R:
	if B < 3 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	dK = m.G1
	dL = m.G24
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, dK+94881, b+32)
	a = m.M
	goto h
av:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bp == 2 {
		goto a2
	}
	B = bp
	goto R
a4:
	if B < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	bq = m.G1
	if B != 0 {
		goto a5
	}
	br = 24961
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq + br
	dO = m.G24
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, bq+48057, b+48)
	a = m.M
	goto h
a5:
	br = 95378
	goto a6
a7:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		l = E
		n = i
		goto m
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bM
	if bM != 0 {
		l = E
		n = i
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = E
	n = i
	goto m
af:
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		goto ag
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bE
	if bE != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bF
	if F == bF {
		goto K
	}
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bG {
		goto K
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bH
	if bH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bI
	if G == bI {
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bJ {
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bK
	if bK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
aY:
	dW = m.T0[aK].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	dX = Fn8701(m, dW)
	a = m.M
	if -1 < dX {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	F = E
	G = d
	goto af
a0:
	bC = 95378
	goto a1
az:
	bU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bU {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bU + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = n
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bV {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bV + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	al = H
	am = l
	an = n
	goto aB
aO:
	d1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+84))
	if -1 < d2 {
		goto i
	}
	if -1 < b0 {
		goto i
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(r)+84))
	if d3&1073741824 == 0 {
		goto i
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if d4&64 == 0 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)+172))
	if aM == 0 {
		goto ba
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if b1 < 1 {
		R = aa
		goto g
	}
	aN = aM + 16
	b2 = b1
bb:
	d5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if d5 == o {
		goto x
	}
	b3 = b2 + -1
	if b3 == 0 {
		R = aa
		goto g
	}
	aN = aN + 4
	b2 = b3
	goto bb
i:
	d7 = m.Env.PyErr_GivenExceptionMatches(m, r, o)
	a = m.M
	aP = d7
	goto V
ba:
	aO = r
bc:
	if aO == 0 {
		goto bd
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aO)+128))
	if b4 != o {
		aO = b4
		goto bc
	}
	goto x
bd:
	d6 = m.G18
	aP = base.B2i32(o == d6)
	goto V
aQ:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto ah
	}
	ea = m.G15
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_GivenExceptionMatches(m, b9, eb)
	a = m.M
	if ec != 0 {
		goto be
	}
	f = 0
	goto a
ah:
	ca = Fn8632(m, aQ)
	a = m.M
	if ca != 0 {
		e = ca
		goto W
	}
	f = 0
	goto a
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
aR:
	ee = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[85])))
	ce = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if ce == 0 {
		goto bf
	}
	ef = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, j, cd)
	a = m.M
	aR = ef
bg:
	if aR == 0 {
		f = e
		goto a
	}
	v = aR
	goto X
bf:
	eg = m.Env.PyObject_GetAttr(m, j, cd)
	a = m.M
	aR = eg
	goto bg
aS:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cf {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cf + 1
bh:
	cg = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cg {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cg + 1
bi:
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ch {
		goto ai
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ci
	if ci != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	J = aS
	cj = b + 128
	w = aT
	ck = 4
	goto aT
aV:
	aU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cA {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cA + 1
bj:
	O = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if O != 0 {
		goto bk
	}
	aV = 0
aj:
	P = aV
	Q = aU
	cD = k
	goto aW
bk:
	cB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cB {
		aV = O
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cB + 1
	aV = O
	goto aj
}
func Fn10167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dE, b, U, dF, V, aD, ba, aE, bb, aF, bc, aG, bd, aH, be, dG int32
	var dH, aI, bf, aJ, aK, aL, bg, bh, aM, aN, bi, dI, bj, bk, dJ, dK int32
	var aO, bl, aP, bm, dL, bn, dM, dN, bo, dO, bp, dP, bq, W, br, dQ int32
	var X, bs, Y, bt, dR, Z, bu, aa, bv, dS, bw, dT, bx, ab, by, aQ int32
	var bz, aR, dU, bA, bB, aS, p, q, dV, dW, dX, dY, bC, r, ac, bD int32
	var bE, ad, bF, bG, bH, ae, bI, aT, aU, aV, aW, bJ, aX, bK, dZ, bL int32
	var d0, bM, bN, d1, af, bO, bP, d2, ag, bQ, bR, d3, bS, d4, bT, ah int32
	var s, ai, t, c, bU, aY, bV, d5, aZ, d6, x, bW, y, d7, bX, bY int32
	var d8, d9, ea, bZ, eb, ec, ed, b0, i, b1, ee, a0, ef, z, b2, b3 int32
	var eg, eh, ei, b4, f, ej, ek, a1, a2, b5, b6, b7, b8, A, b9, ca int32
	var u, cb, B, cc, cd, ce, cf, cg, el, em, e, ch, ci, cj, ck, cl int32
	var cm, cn, en, co, eo, cp, ep, eq, d, aj, er, es, et, eu, cq, cr int32
	var cs, ct, cu, cv, ev, a3, ew, C, cw, cx, ex, ey, ez, cy, g, eA int32
	var cz, eB, cA, eC, eD, v, cB, cC, eE, eF, ak, cD, cE, cF, cG, cH int32
	var cI, cJ, eG, a4, eH, D, cK, cL, eI, eJ, eK, cM, cN, cO, h, eL int32
	var eM, a5, a6, cP, cQ, cR, cS, j, cT, cU, n, eN, o, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, k, c3, c4, c5, a7, E, w, F, G, H, c6 int32
	var c7, al, am, an, ao, c8, c9, I, J, K, L, N, O, da, db, P int32
	var ap, dc, a8, Q, R, dd, de, l, aq, df, dg, ar, dh, di, as, dj int32
	var dk, at, dl, dm, au, dn, do, av, dp, dq, S, aw, eO, eP, eQ, ax int32
	var dr, ds, ay, dt, du, az, dv, dw, aA, dx, dy, aB, dz, dA, aC, dB int32
	var dC, dD, T int32
	var a9, eR, eS, eT int64
	_, _, _ = d7, ea, eQ
	dE = m.G0
	b = dE - 128
	m.G0 = b
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	U = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dF
	eR = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eT
	if l3 == 0 {
		goto B
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto d
	}
	if V == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 35278
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24961
	d7 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ai
	}
	bX = y + 7248
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bX
	if l2 < 2 {
		goto ak
	}
	bY = 5
al:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bY
	d8 = m.G10
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, y+94797, b)
	a = m.M
e:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ay == 0 {
		goto l
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dt {
		goto l
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = du
	if du != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
l:
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if az == 0 {
		goto m
	}
	dv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dv {
		goto m
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dw
	if dw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
m:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aA == 0 {
		goto n
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dx {
		goto n
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dy
	if dy != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
n:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aB == 0 {
		goto o
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dz {
		goto o
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dA
	if dA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
o:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aC == 0 {
		goto p
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dB {
		goto p
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dC
	if dC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
p:
	dD = m.G1
	Fn10076(m, dD+35172, 845, dD+4010)
	a = m.M
	T = 0
f:
	m.G0 = b + 128
	return T
d:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ax == 0 {
		goto e
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dr {
		goto e
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ds
	if ds != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw + 35278
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw + 24961
	eO = m.G10
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, aw+94797, b+32)
	a = m.M
	goto d
am:
	S = p + 2
	goto b
an:
	S = p + 3
	goto b
c:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aq == 0 {
		goto q
	}
	df = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < df {
		goto q
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dg
	if dg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
q:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ar == 0 {
		goto r
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dh {
		goto r
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = di
	if di != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
r:
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if as == 0 {
		goto s
	}
	dj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dj {
		goto s
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dk
	if dk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
s:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if at == 0 {
		goto t
	}
	dl = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dl {
		goto t
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dm
	if dm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
t:
	au = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if au == 0 {
		goto u
	}
	dn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dn {
		goto u
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = do
	if do != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
u:
	av = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if av == 0 {
		T = l
		goto f
	}
	dp = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dp {
		T = l
		goto f
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dq
	if dq != 0 {
		T = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	T = l
	goto f
v:
	dd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dd {
		l = R
		goto c
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = de
	if de != 0 {
		l = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	l = R
	goto c
g:
	dc = m.G1
	Fn10076(m, dc+35172, ap, dc+4010)
	a = m.M
	a8 = 0
	if P == a8 {
		l = a8
		goto c
	}
	Q = P
	R = a8
	goto v
w:
	da = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < da {
		P = L
		ap = N
		goto g
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = db
	if db != 0 {
		P = L
		ap = N
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	P = L
	ap = N
	goto g
h:
	if K == 0 {
		P = I
		ap = J
		goto g
	}
	L = I
	N = J
	O = K
	goto w
H:
	c8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c8 {
		I = al
		J = an
		K = ao
		goto h
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c9
	if c9 != 0 {
		I = al
		J = an
		K = ao
		goto h
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	I = al
	J = an
	K = ao
	goto h
i:
	c6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c6 {
		goto I
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c7
	if c7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	if F == 0 {
		I = E
		J = G
		K = H
		goto h
	}
	al = E
	am = F
	an = G
	ao = H
	goto H
J:
	a7 = 0
	E = a7
	w = c
	F = a7
	G = 858
	H = a7
	goto i
x:
	b1 = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[90])))
	a0 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[91])))
	ef = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, ee, a0, ef)
	a = m.M
	if z == 0 {
		goto ao
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b2 {
		f = z
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = b2 + 1
	f = z
K:
	ej = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ek = m.G21
	if ej == ek {
		goto ap
	}
	A = f
	b9 = b + 68
	ca = -2147483647
	u = 0
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	cb = 0
	B = Fn10068(m, A, b9, ca, cb)
	a = m.M
	if u == cb {
		goto y
	}
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		goto y
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	ce = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ce {
		goto L
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cf
	if cf != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	if B != 0 {
		goto ar
	}
	cg = 0
	E = cg
	w = c
	F = i
	G = 861
	H = cg
	goto i
as:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto at
	}
	eb = m.G15
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, bZ, ec)
	a = m.M
	if ed == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	b0 = Fn10078(m, aZ)
	a = m.M
	if b0 == 0 {
		goto J
	}
	i = b0
	goto x
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bU + 1
au:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bV = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[90])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[92])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aZ, d6)
	a = m.M
	if x == 0 {
		goto as
	}
	bW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bW {
		i = x
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bW + 1
	i = x
	goto x
B:
	r = 0
	switch l2 + -2 {
	case 0:
		aT = r
		aU = r
		aV = r
		goto M
	case 1:
		bG = r
		bH = r
		goto N
	case 2:
		bE = r
		goto O
	case 3:
		goto av
	default:
		goto ah
	}
C:
	dG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+87)))
	if dH&4 == 0 {
		goto aw
	}
	aI = l2 << 2
	bf = l1 + aI
	aJ = b + 64 + aI
	aK = 0
ax:
	aL = aK << 2
	bg = *(*int32)(unsafe.Add(a, uint32(l3+16+aL)))
	bh = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bh == 0 {
		goto ay
	}
	aM = aJ + 4
	aN = b + 96 + aI
	bi = bh
az:
	dI = *(*int32)(unsafe.Add(a, uint32(bi)))
	if dI == bg {
		goto aA
	}
	bj = 4
	bk = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bk != 0 {
		aM = aM + bj
		aN = aN + bj
		bi = bk
		goto az
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dJ = m.G1
	dK = Fn10123(m, bg, b+64, aJ, b+124, dJ+35278)
	a = m.M
	switch dK + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto aB
	}
P:
	bn = aK + 1
	if bn != V {
		aK = bn
		goto ax
	}
aC:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bo != 0 {
		W = bo
		goto aD
	}
	dO = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < bp {
		goto aE
	}
	dP = m.G5
	*(*int32)(unsafe.Add(a, uint32(dP))) = bp + 1
aE:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	W = bq
aD:
	br = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if br != 0 {
		Y = br
		goto aF
	}
	dQ = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[93])))
	bs = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bs {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bs + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	Y = X
aF:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bt != 0 {
		aa = bt
		goto aH
	}
	dR = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[93])))
	bu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bu {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bu + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	aa = Z
aH:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bv != 0 {
		ab = bv
		goto aJ
	}
	dS = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < bw {
		goto aK
	}
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(dT))) = bw + 1
aK:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bx
	ab = bx
aJ:
	if 1 < l2 {
		ah = W
		s = Y
		ai = ab
		t = aa
		goto j
	}
	by = (2 - l2) & 3
	if by == 0 {
		aS = l2
		goto aL
	}
	aQ = l2
	bz = by
	aR = b + 96 + l2<<2
aM:
	dU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if dU == 0 {
		S = aQ
		goto b
	}
	bA = aQ + 1
	bB = bz + -1
	if bB != 0 {
		aQ = bA
		bz = bB
		aR = aR + 4
		goto aM
	}
	aS = bA
aL:
	if uint32(l2+1) < 3 {
		ah = W
		s = Y
		ai = ab
		t = aa
		goto j
	}
	p = aS
	q = b + 96 + aS<<2
aN:
	dV = *(*int32)(unsafe.Add(a, uint32(q)))
	if dV == 0 {
		S = p
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if dW != 0 {
		goto aO
	}
	S = p + 1
	goto b
D:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < be {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = be + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	goto C
E:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bd {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bd + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aG
	goto D
F:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bc {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bc + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	goto E
G:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bb {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bb + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	goto F
ag:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ba {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ba + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	goto G
aw:
	dM = m.G1
	dN = Fn10124(m, l3, b+64, b+96, l2, V, dM+35278, 1)
	a = m.M
	if dN < 0 {
		goto d
	}
	goto aC
aB:
	aP = *(*int32)(unsafe.Add(a, uint32(bf+aL)))
	bm = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bm {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bm + 1
aU:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+dL<<2))) = aP
	goto P
aA:
	aO = *(*int32)(unsafe.Add(a, uint32(bf+aL)))
	bl = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bl {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bl + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	goto P
aO:
	dX = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if dX == 0 {
		goto am
	}
	dY = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if dY == 0 {
		goto an
	}
	bC = p + 4
	if bC != 2 {
		p = bC
		q = q + 16
		goto aN
	}
	ah = W
	s = Y
	ai = ab
	t = aa
	goto j
M:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bJ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bJ + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bK {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bK + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aX
	if aT != 0 {
		bN = aT
		goto aY
	}
	dZ = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < bL {
		goto aZ
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = bL + 1
aZ:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM
	bN = bM
aY:
	if aU != 0 {
		bP = aU
		goto a0
	}
	d1 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[93])))
	bO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bO {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bO + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	bP = af
a0:
	if aV != 0 {
		bR = aV
		goto a2
	}
	d2 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[93])))
	bQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bQ {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bQ + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	bR = ag
a2:
	d3 = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < bS {
		goto a4
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = bS + 1
a4:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bT
	ah = bN
	s = bP
	ai = bT
	t = bR
	goto j
N:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bI {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bI + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	aT = ae
	aU = bG
	aV = bH
	goto M
O:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bF {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bF + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	bG = ad
	bH = bE
	goto N
av:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bD {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bD + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ac
	bE = ac
	goto O
ai:
	bX = y + 7675
	goto aj
ak:
	bY = 2
	goto al
Q:
	c5 = 0
	E = c5
	w = c
	F = i
	G = 861
	H = c5
	goto i
ao:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto a8
	}
	eg = m.G15
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, b3, eh)
	a = m.M
	if ei == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	b4 = Fn10078(m, a0)
	a = m.M
	if b4 == 0 {
		goto Q
	}
	f = b4
	goto K
ap:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < b5 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = b5 + 1
a9:
	b6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < b6 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = b6 + 1
ba:
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto R
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	A = a1
	b9 = b + 64
	ca = 2
	u = a2
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, em, b+64, int32(-2147483642), int32(0))
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto S
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	if ci != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cj {
		goto T
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ck
	if ck != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	cl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cl {
		goto U
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cm
	if cm != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
U:
	if e == 0 {
		cn = m.G1
		Fn10076(m, cn+35172, 856, cn+4010)
		a = m.M
		l = 0
		goto c
	}
	en = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[95])))
	eo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if cp == 0 {
		goto bb
	}
	ep = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, e, co)
	a = m.M
	d = ep
bc:
	aj = 863
	if d == 0 {
		k = aj
		goto a
	}
	er = m.G12
	if d == er {
		goto V
	}
	es = m.G11
	if d == es {
		goto V
	}
	et = m.G5
	if d != et {
		goto bd
	}
V:
	eu = m.G12
	cr = base.B2i32(d == eu)
be:
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cs {
		goto W
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ct
	if ct != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if cr == 0 {
		goto k
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cu + 1
bf:
	cv = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[90])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[96])))
	ew = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, ev, a3, ew)
	a = m.M
	if C == 0 {
		goto bg
	}
	cw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cw {
		g = C
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cw + 1
	g = C
X:
	eA = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[97])))
	eB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if cA == 0 {
		goto bh
	}
	eC = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, g, cz)
	a = m.M
	v = eC
bi:
	if v != 0 {
		goto bj
	}
	al = e
	am = g
	an = 866
	ao = c
	goto H
bb:
	eq = m.Env.PyObject_GetAttr(m, e, co)
	a = m.M
	d = eq
	goto bc
Y:
	L = e
	N = 866
	O = c
	goto w
bk:
	c4 = 871
	if j == 0 {
		L = e
		N = c4
		O = n
		goto w
	}
	E = e
	w = j
	F = 0
	G = c4
	H = n
	goto i
a:
	c3 = m.G1
	Fn10076(m, c3+35172, k, c3+4010)
	a = m.M
	Q = e
	R = 0
	goto v
z:
	eL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eM = m.G21
	if eL == eM {
		goto bl
	}
	j = 0
	cT = b + 64 | 4
	cU = -2147483646
	n = h
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	eN = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[98])))
	if o == 0 {
		goto bk
	}
	cV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cV {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cV + 1
bn:
	cW = m.Env.PyObject_Vectorcall(m, n, cT, cU, o)
	a = m.M
	if j == 0 {
		goto A
	}
	cX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cX {
		goto A
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cY
	if cY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	cZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cZ {
		goto Z
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c0
	if c0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	c1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c1 {
		goto aa
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c2
	if c2 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	if cW != 0 {
		Q = e
		R = cW
		goto v
	}
	k = 871
	goto a
bo:
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cN {
		k = aj
		goto a
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cO
	if cO != 0 {
		k = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = aj
	goto a
bd:
	cq = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if cq < 0 {
		goto bo
	}
	cr = cq
	goto be
k:
	cJ = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[90])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[92])))
	eH = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, eG, a4, eH)
	a = m.M
	if D == 0 {
		goto bp
	}
	cK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cK {
		h = D
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cK + 1
	h = D
	goto z
bg:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto bq
	}
	ex = m.G15
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_GivenExceptionMatches(m, cx, ey)
	a = m.M
	if ez == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cy = Fn10078(m, a3)
	a = m.M
	if cy == 0 {
		goto Y
	}
	g = cy
	goto X
bh:
	eD = m.Env.PyObject_GetAttr(m, g, cz)
	a = m.M
	v = eD
	goto bi
bj:
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cB {
		goto ab
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cC
	if cC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ak = m.Env.PyObject_VectorcallMethod(m, eF, b+64, int32(-2147483642), int32(0))
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto ac
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	if cE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	cF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cF {
		goto ad
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cG
	if cG != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ad:
	if ak == 0 {
		k = 864
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cH {
		goto k
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cI
	if cI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto k
bp:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto ae
	}
	eI = m.G15
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_GivenExceptionMatches(m, cL, eJ)
	a = m.M
	if eK != 0 {
		goto br
	}
	k = 871
	goto a
ae:
	cM = Fn10078(m, a4)
	a = m.M
	if cM != 0 {
		h = cM
		goto z
	}
	k = 871
	goto a
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
bl:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cP {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cP + 1
bs:
	cQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cQ {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cQ + 1
bt:
	cR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cR {
		goto af
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cS
	if cS != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
af:
	j = a6
	cT = b + 64
	cU = 3
	n = a5
	goto bm
}
func Fn10169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dE, b, U, dF, V, aD, ba, aE, bb, aF, bc, aG, bd, aH, be, dG int32
	var dH, aI, bf, aJ, aK, aL, bg, bh, aM, aN, bi, dI, bj, bk, dJ, dK int32
	var aO, bl, aP, bm, dL, bn, dM, dN, bo, dO, bp, dP, bq, W, br, dQ int32
	var X, bs, Y, bt, dR, Z, bu, aa, bv, dS, bw, dT, bx, ab, by, aQ int32
	var bz, aR, dU, bA, bB, aS, p, q, dV, dW, dX, dY, bC, r, ac, bD int32
	var bE, ad, bF, bG, bH, ae, bI, aT, aU, aV, aW, bJ, aX, bK, dZ, bL int32
	var d0, bM, bN, d1, af, bO, bP, d2, ag, bQ, bR, d3, bS, d4, bT, ah int32
	var s, ai, t, c, bU, aY, bV, d5, aZ, d6, x, bW, y, d7, bX, bY int32
	var d8, d9, ea, bZ, eb, ec, ed, b0, i, b1, ee, a0, ef, z, b2, b3 int32
	var eg, eh, ei, b4, f, ej, ek, a1, a2, b5, b6, b7, b8, A, b9, ca int32
	var u, cb, B, cc, cd, ce, cf, cg, el, em, e, ch, ci, cj, ck, cl int32
	var cm, cn, en, co, eo, cp, ep, eq, d, aj, er, es, et, eu, cq, cr int32
	var cs, ct, cu, cv, ev, a3, ew, C, cw, cx, ex, ey, ez, cy, g, eA int32
	var cz, eB, cA, eC, eD, v, cB, cC, eE, eF, ak, cD, cE, cF, cG, cH int32
	var cI, cJ, eG, a4, eH, D, cK, cL, eI, eJ, eK, cM, cN, cO, h, eL int32
	var eM, a5, a6, cP, cQ, cR, cS, j, cT, cU, n, eN, o, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, k, c3, c4, c5, a7, E, w, F, G, H, c6 int32
	var c7, al, am, an, ao, c8, c9, I, J, K, L, N, O, da, db, P int32
	var ap, dc, a8, Q, R, dd, de, l, aq, df, dg, ar, dh, di, as, dj int32
	var dk, at, dl, dm, au, dn, do, av, dp, dq, S, aw, eO, eP, eQ, ax int32
	var dr, ds, ay, dt, du, az, dv, dw, aA, dx, dy, aB, dz, dA, aC, dB int32
	var dC, dD, T int32
	var a9, eR, eS, eT int64
	_, _, _ = d7, ea, eQ
	dE = m.G0
	b = dE - 128
	m.G0 = b
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	U = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dF
	eR = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eT
	if l3 == 0 {
		goto B
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto d
	}
	if V == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 59304
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24961
	d7 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ai
	}
	bX = y + 7248
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bX
	if l2 < 2 {
		goto ak
	}
	bY = 5
al:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bY
	d8 = m.G10
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, y+94797, b)
	a = m.M
e:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ay == 0 {
		goto l
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dt {
		goto l
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = du
	if du != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
l:
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if az == 0 {
		goto m
	}
	dv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dv {
		goto m
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dw
	if dw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
m:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aA == 0 {
		goto n
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dx {
		goto n
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dy
	if dy != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
n:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aB == 0 {
		goto o
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dz {
		goto o
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dA
	if dA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
o:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aC == 0 {
		goto p
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dB {
		goto p
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dC
	if dC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
p:
	dD = m.G1
	Fn10076(m, dD+59200, 911, dD+4010)
	a = m.M
	T = 0
f:
	m.G0 = b + 128
	return T
d:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ax == 0 {
		goto e
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dr {
		goto e
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ds
	if ds != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw + 59304
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw + 24961
	eO = m.G10
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, aw+94797, b+32)
	a = m.M
	goto d
am:
	S = p + 2
	goto b
an:
	S = p + 3
	goto b
c:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aq == 0 {
		goto q
	}
	df = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < df {
		goto q
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dg
	if dg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
q:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ar == 0 {
		goto r
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dh {
		goto r
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = di
	if di != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
r:
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if as == 0 {
		goto s
	}
	dj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dj {
		goto s
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dk
	if dk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
s:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if at == 0 {
		goto t
	}
	dl = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dl {
		goto t
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dm
	if dm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
t:
	au = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if au == 0 {
		goto u
	}
	dn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dn {
		goto u
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = do
	if do != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
u:
	av = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if av == 0 {
		T = l
		goto f
	}
	dp = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dp {
		T = l
		goto f
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dq
	if dq != 0 {
		T = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	T = l
	goto f
v:
	dd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dd {
		l = R
		goto c
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = de
	if de != 0 {
		l = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	l = R
	goto c
g:
	dc = m.G1
	Fn10076(m, dc+59200, ap, dc+4010)
	a = m.M
	a8 = 0
	if P == a8 {
		l = a8
		goto c
	}
	Q = P
	R = a8
	goto v
w:
	da = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < da {
		P = L
		ap = N
		goto g
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = db
	if db != 0 {
		P = L
		ap = N
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	P = L
	ap = N
	goto g
h:
	if K == 0 {
		P = I
		ap = J
		goto g
	}
	L = I
	N = J
	O = K
	goto w
H:
	c8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c8 {
		I = al
		J = an
		K = ao
		goto h
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c9
	if c9 != 0 {
		I = al
		J = an
		K = ao
		goto h
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	I = al
	J = an
	K = ao
	goto h
i:
	c6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c6 {
		goto I
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c7
	if c7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	if F == 0 {
		I = E
		J = G
		K = H
		goto h
	}
	al = E
	am = F
	an = G
	ao = H
	goto H
J:
	a7 = 0
	E = a7
	w = c
	F = a7
	G = 924
	H = a7
	goto i
x:
	b1 = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[90])))
	a0 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[91])))
	ef = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, ee, a0, ef)
	a = m.M
	if z == 0 {
		goto ao
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b2 {
		f = z
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = b2 + 1
	f = z
K:
	ej = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ek = m.G21
	if ej == ek {
		goto ap
	}
	A = f
	b9 = b + 68
	ca = -2147483647
	u = 0
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	cb = 0
	B = Fn10068(m, A, b9, ca, cb)
	a = m.M
	if u == cb {
		goto y
	}
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		goto y
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	ce = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ce {
		goto L
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cf
	if cf != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	if B != 0 {
		goto ar
	}
	cg = 0
	E = cg
	w = c
	F = i
	G = 927
	H = cg
	goto i
as:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto at
	}
	eb = m.G15
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, bZ, ec)
	a = m.M
	if ed == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	b0 = Fn10078(m, aZ)
	a = m.M
	if b0 == 0 {
		goto J
	}
	i = b0
	goto x
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bU + 1
au:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bV = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[90])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[100])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aZ, d6)
	a = m.M
	if x == 0 {
		goto as
	}
	bW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bW {
		i = x
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bW + 1
	i = x
	goto x
B:
	r = 0
	switch l2 + -2 {
	case 0:
		aT = r
		aU = r
		aV = r
		goto M
	case 1:
		bG = r
		bH = r
		goto N
	case 2:
		bE = r
		goto O
	case 3:
		goto av
	default:
		goto ah
	}
C:
	dG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+87)))
	if dH&4 == 0 {
		goto aw
	}
	aI = l2 << 2
	bf = l1 + aI
	aJ = b + 64 + aI
	aK = 0
ax:
	aL = aK << 2
	bg = *(*int32)(unsafe.Add(a, uint32(l3+16+aL)))
	bh = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bh == 0 {
		goto ay
	}
	aM = aJ + 4
	aN = b + 96 + aI
	bi = bh
az:
	dI = *(*int32)(unsafe.Add(a, uint32(bi)))
	if dI == bg {
		goto aA
	}
	bj = 4
	bk = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bk != 0 {
		aM = aM + bj
		aN = aN + bj
		bi = bk
		goto az
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dJ = m.G1
	dK = Fn10123(m, bg, b+64, aJ, b+124, dJ+59304)
	a = m.M
	switch dK + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto aB
	}
P:
	bn = aK + 1
	if bn != V {
		aK = bn
		goto ax
	}
aC:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bo != 0 {
		W = bo
		goto aD
	}
	dO = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < bp {
		goto aE
	}
	dP = m.G5
	*(*int32)(unsafe.Add(a, uint32(dP))) = bp + 1
aE:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	W = bq
aD:
	br = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if br != 0 {
		Y = br
		goto aF
	}
	dQ = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[93])))
	bs = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bs {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bs + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	Y = X
aF:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bt != 0 {
		aa = bt
		goto aH
	}
	dR = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[93])))
	bu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bu {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bu + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	aa = Z
aH:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bv != 0 {
		ab = bv
		goto aJ
	}
	dS = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < bw {
		goto aK
	}
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(dT))) = bw + 1
aK:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bx
	ab = bx
aJ:
	if 1 < l2 {
		ah = W
		s = Y
		ai = ab
		t = aa
		goto j
	}
	by = (2 - l2) & 3
	if by == 0 {
		aS = l2
		goto aL
	}
	aQ = l2
	bz = by
	aR = b + 96 + l2<<2
aM:
	dU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if dU == 0 {
		S = aQ
		goto b
	}
	bA = aQ + 1
	bB = bz + -1
	if bB != 0 {
		aQ = bA
		bz = bB
		aR = aR + 4
		goto aM
	}
	aS = bA
aL:
	if uint32(l2+1) < 3 {
		ah = W
		s = Y
		ai = ab
		t = aa
		goto j
	}
	p = aS
	q = b + 96 + aS<<2
aN:
	dV = *(*int32)(unsafe.Add(a, uint32(q)))
	if dV == 0 {
		S = p
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if dW != 0 {
		goto aO
	}
	S = p + 1
	goto b
D:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < be {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = be + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	goto C
E:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bd {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bd + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aG
	goto D
F:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bc {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bc + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	goto E
G:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bb {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bb + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	goto F
ag:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ba {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ba + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	goto G
aw:
	dM = m.G1
	dN = Fn10124(m, l3, b+64, b+96, l2, V, dM+59304, 1)
	a = m.M
	if dN < 0 {
		goto d
	}
	goto aC
aB:
	aP = *(*int32)(unsafe.Add(a, uint32(bf+aL)))
	bm = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bm {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bm + 1
aU:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+dL<<2))) = aP
	goto P
aA:
	aO = *(*int32)(unsafe.Add(a, uint32(bf+aL)))
	bl = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bl {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bl + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	goto P
aO:
	dX = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if dX == 0 {
		goto am
	}
	dY = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if dY == 0 {
		goto an
	}
	bC = p + 4
	if bC != 2 {
		p = bC
		q = q + 16
		goto aN
	}
	ah = W
	s = Y
	ai = ab
	t = aa
	goto j
M:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bJ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bJ + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bK {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bK + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aX
	if aT != 0 {
		bN = aT
		goto aY
	}
	dZ = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < bL {
		goto aZ
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = bL + 1
aZ:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM
	bN = bM
aY:
	if aU != 0 {
		bP = aU
		goto a0
	}
	d1 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[93])))
	bO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bO {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bO + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	bP = af
a0:
	if aV != 0 {
		bR = aV
		goto a2
	}
	d2 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[93])))
	bQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bQ {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bQ + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	bR = ag
a2:
	d3 = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < bS {
		goto a4
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = bS + 1
a4:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bT
	ah = bN
	s = bP
	ai = bT
	t = bR
	goto j
N:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bI {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bI + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	aT = ae
	aU = bG
	aV = bH
	goto M
O:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bF {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bF + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	bG = ad
	bH = bE
	goto N
av:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bD {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bD + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ac
	bE = ac
	goto O
ai:
	bX = y + 7675
	goto aj
ak:
	bY = 2
	goto al
Q:
	c5 = 0
	E = c5
	w = c
	F = i
	G = 927
	H = c5
	goto i
ao:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto a8
	}
	eg = m.G15
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, b3, eh)
	a = m.M
	if ei == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	b4 = Fn10078(m, a0)
	a = m.M
	if b4 == 0 {
		goto Q
	}
	f = b4
	goto K
ap:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < b5 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = b5 + 1
a9:
	b6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < b6 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = b6 + 1
ba:
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto R
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	A = a1
	b9 = b + 64
	ca = 2
	u = a2
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, em, b+64, int32(-2147483642), int32(0))
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto S
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	if ci != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cj {
		goto T
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ck
	if ck != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	cl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cl {
		goto U
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cm
	if cm != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
U:
	if e == 0 {
		cn = m.G1
		Fn10076(m, cn+59200, 922, cn+4010)
		a = m.M
		l = 0
		goto c
	}
	en = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[95])))
	eo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if cp == 0 {
		goto bb
	}
	ep = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, e, co)
	a = m.M
	d = ep
bc:
	aj = 929
	if d == 0 {
		k = aj
		goto a
	}
	er = m.G12
	if d == er {
		goto V
	}
	es = m.G11
	if d == es {
		goto V
	}
	et = m.G5
	if d != et {
		goto bd
	}
V:
	eu = m.G12
	cr = base.B2i32(d == eu)
be:
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cs {
		goto W
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ct
	if ct != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if cr == 0 {
		goto k
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cu + 1
bf:
	cv = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[90])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[101])))
	ew = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, ev, a3, ew)
	a = m.M
	if C == 0 {
		goto bg
	}
	cw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cw {
		g = C
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cw + 1
	g = C
X:
	eA = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[97])))
	eB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if cA == 0 {
		goto bh
	}
	eC = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, g, cz)
	a = m.M
	v = eC
bi:
	if v != 0 {
		goto bj
	}
	al = e
	am = g
	an = 932
	ao = c
	goto H
bb:
	eq = m.Env.PyObject_GetAttr(m, e, co)
	a = m.M
	d = eq
	goto bc
Y:
	L = e
	N = 932
	O = c
	goto w
bk:
	c4 = 937
	if j == 0 {
		L = e
		N = c4
		O = n
		goto w
	}
	E = e
	w = j
	F = 0
	G = c4
	H = n
	goto i
a:
	c3 = m.G1
	Fn10076(m, c3+59200, k, c3+4010)
	a = m.M
	Q = e
	R = 0
	goto v
z:
	eL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eM = m.G21
	if eL == eM {
		goto bl
	}
	j = 0
	cT = b + 64 | 4
	cU = -2147483646
	n = h
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	eN = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[98])))
	if o == 0 {
		goto bk
	}
	cV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cV {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cV + 1
bn:
	cW = m.Env.PyObject_Vectorcall(m, n, cT, cU, o)
	a = m.M
	if j == 0 {
		goto A
	}
	cX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cX {
		goto A
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cY
	if cY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	cZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cZ {
		goto Z
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c0
	if c0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	c1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c1 {
		goto aa
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c2
	if c2 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	if cW != 0 {
		Q = e
		R = cW
		goto v
	}
	k = 937
	goto a
bo:
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cN {
		k = aj
		goto a
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cO
	if cO != 0 {
		k = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = aj
	goto a
bd:
	cq = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if cq < 0 {
		goto bo
	}
	cr = cq
	goto be
k:
	cJ = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[90])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[100])))
	eH = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, eG, a4, eH)
	a = m.M
	if D == 0 {
		goto bp
	}
	cK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cK {
		h = D
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cK + 1
	h = D
	goto z
bg:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto bq
	}
	ex = m.G15
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_GivenExceptionMatches(m, cx, ey)
	a = m.M
	if ez == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cy = Fn10078(m, a3)
	a = m.M
	if cy == 0 {
		goto Y
	}
	g = cy
	goto X
bh:
	eD = m.Env.PyObject_GetAttr(m, g, cz)
	a = m.M
	v = eD
	goto bi
bj:
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cB {
		goto ab
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cC
	if cC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ak = m.Env.PyObject_VectorcallMethod(m, eF, b+64, int32(-2147483642), int32(0))
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto ac
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	if cE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	cF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cF {
		goto ad
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cG
	if cG != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ad:
	if ak == 0 {
		k = 930
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cH {
		goto k
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cI
	if cI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto k
bp:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto ae
	}
	eI = m.G15
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_GivenExceptionMatches(m, cL, eJ)
	a = m.M
	if eK != 0 {
		goto br
	}
	k = 937
	goto a
ae:
	cM = Fn10078(m, a4)
	a = m.M
	if cM != 0 {
		h = cM
		goto z
	}
	k = 937
	goto a
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
bl:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cP {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cP + 1
bs:
	cQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cQ {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cQ + 1
bt:
	cR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cR {
		goto af
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cS
	if cS != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
af:
	j = a6
	cT = b + 64
	cU = 3
	n = a5
	goto bm
}
func Fn10170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dE, b, U, dF, V, aD, ba, aE, bb, aF, bc, aG, bd, aH, be, dG int32
	var dH, aI, bf, aJ, aK, aL, bg, bh, aM, aN, bi, dI, bj, bk, dJ, dK int32
	var aO, bl, aP, bm, dL, bn, dM, dN, bo, dO, bp, dP, bq, W, br, dQ int32
	var X, bs, Y, bt, dR, Z, bu, aa, bv, dS, bw, dT, bx, ab, by, aQ int32
	var bz, aR, dU, bA, bB, aS, p, q, dV, dW, dX, dY, bC, r, ac, bD int32
	var bE, ad, bF, bG, bH, ae, bI, aT, aU, aV, aW, bJ, aX, bK, dZ, bL int32
	var d0, bM, bN, d1, af, bO, bP, d2, ag, bQ, bR, d3, bS, d4, bT, ah int32
	var s, ai, t, c, bU, aY, bV, d5, aZ, d6, x, bW, y, d7, bX, bY int32
	var d8, d9, ea, bZ, eb, ec, ed, b0, i, b1, ee, a0, ef, z, b2, b3 int32
	var eg, eh, ei, b4, f, ej, ek, a1, a2, b5, b6, b7, b8, A, b9, ca int32
	var u, cb, B, cc, cd, ce, cf, cg, el, em, e, ch, ci, cj, ck, cl int32
	var cm, cn, en, co, eo, cp, ep, eq, d, aj, er, es, et, eu, cq, cr int32
	var cs, ct, cu, cv, ev, a3, ew, C, cw, cx, ex, ey, ez, cy, g, eA int32
	var cz, eB, cA, eC, eD, v, cB, cC, eE, eF, ak, cD, cE, cF, cG, cH int32
	var cI, cJ, eG, a4, eH, D, cK, cL, eI, eJ, eK, cM, cN, cO, h, eL int32
	var eM, a5, a6, cP, cQ, cR, cS, j, cT, cU, n, eN, o, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, k, c3, c4, c5, a7, E, w, F, G, H, c6 int32
	var c7, al, am, an, ao, c8, c9, I, J, K, L, N, O, da, db, P int32
	var ap, dc, a8, Q, R, dd, de, l, aq, df, dg, ar, dh, di, as, dj int32
	var dk, at, dl, dm, au, dn, do, av, dp, dq, S, aw, eO, eP, eQ, ax int32
	var dr, ds, ay, dt, du, az, dv, dw, aA, dx, dy, aB, dz, dA, aC, dB int32
	var dC, dD, T int32
	var a9, eR, eS, eT int64
	_, _, _ = d7, ea, eQ
	dE = m.G0
	b = dE - 128
	m.G0 = b
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	U = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dF
	eR = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eT
	if l3 == 0 {
		goto B
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto d
	}
	if V == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 34899
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24961
	d7 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ai
	}
	bX = y + 7248
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bX
	if l2 < 2 {
		goto ak
	}
	bY = 5
al:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bY
	d8 = m.G10
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, y+94797, b)
	a = m.M
e:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ay == 0 {
		goto l
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dt {
		goto l
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = du
	if du != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
l:
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if az == 0 {
		goto m
	}
	dv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dv {
		goto m
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dw
	if dw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
m:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aA == 0 {
		goto n
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dx {
		goto n
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dy
	if dy != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
n:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aB == 0 {
		goto o
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dz {
		goto o
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dA
	if dA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
o:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aC == 0 {
		goto p
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dB {
		goto p
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dC
	if dC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
p:
	dD = m.G1
	Fn10076(m, dD+34785, 944, dD+4010)
	a = m.M
	T = 0
f:
	m.G0 = b + 128
	return T
d:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ax == 0 {
		goto e
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dr {
		goto e
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ds
	if ds != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw + 34899
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw + 24961
	eO = m.G10
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, aw+94797, b+32)
	a = m.M
	goto d
am:
	S = p + 2
	goto b
an:
	S = p + 3
	goto b
c:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aq == 0 {
		goto q
	}
	df = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < df {
		goto q
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dg
	if dg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
q:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ar == 0 {
		goto r
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dh {
		goto r
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = di
	if di != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
r:
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if as == 0 {
		goto s
	}
	dj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dj {
		goto s
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dk
	if dk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
s:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if at == 0 {
		goto t
	}
	dl = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dl {
		goto t
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dm
	if dm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
t:
	au = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if au == 0 {
		goto u
	}
	dn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dn {
		goto u
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = do
	if do != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
u:
	av = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if av == 0 {
		T = l
		goto f
	}
	dp = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dp {
		T = l
		goto f
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dq
	if dq != 0 {
		T = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	T = l
	goto f
v:
	dd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dd {
		l = R
		goto c
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = de
	if de != 0 {
		l = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	l = R
	goto c
g:
	dc = m.G1
	Fn10076(m, dc+34785, ap, dc+4010)
	a = m.M
	a8 = 0
	if P == a8 {
		l = a8
		goto c
	}
	Q = P
	R = a8
	goto v
w:
	da = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < da {
		P = L
		ap = N
		goto g
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = db
	if db != 0 {
		P = L
		ap = N
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	P = L
	ap = N
	goto g
h:
	if K == 0 {
		P = I
		ap = J
		goto g
	}
	L = I
	N = J
	O = K
	goto w
H:
	c8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c8 {
		I = al
		J = an
		K = ao
		goto h
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c9
	if c9 != 0 {
		I = al
		J = an
		K = ao
		goto h
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	I = al
	J = an
	K = ao
	goto h
i:
	c6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c6 {
		goto I
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c7
	if c7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	if F == 0 {
		I = E
		J = G
		K = H
		goto h
	}
	al = E
	am = F
	an = G
	ao = H
	goto H
J:
	a7 = 0
	E = a7
	w = c
	F = a7
	G = 957
	H = a7
	goto i
x:
	b1 = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[90])))
	a0 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[91])))
	ef = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, ee, a0, ef)
	a = m.M
	if z == 0 {
		goto ao
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b2 {
		f = z
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = b2 + 1
	f = z
K:
	ej = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ek = m.G21
	if ej == ek {
		goto ap
	}
	A = f
	b9 = b + 68
	ca = -2147483647
	u = 0
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	cb = 0
	B = Fn10068(m, A, b9, ca, cb)
	a = m.M
	if u == cb {
		goto y
	}
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		goto y
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	ce = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ce {
		goto L
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cf
	if cf != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	if B != 0 {
		goto ar
	}
	cg = 0
	E = cg
	w = c
	F = i
	G = 960
	H = cg
	goto i
as:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto at
	}
	eb = m.G15
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, bZ, ec)
	a = m.M
	if ed == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	b0 = Fn10078(m, aZ)
	a = m.M
	if b0 == 0 {
		goto J
	}
	i = b0
	goto x
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bU + 1
au:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bV = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[90])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[102])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aZ, d6)
	a = m.M
	if x == 0 {
		goto as
	}
	bW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bW {
		i = x
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bW + 1
	i = x
	goto x
B:
	r = 0
	switch l2 + -2 {
	case 0:
		aT = r
		aU = r
		aV = r
		goto M
	case 1:
		bG = r
		bH = r
		goto N
	case 2:
		bE = r
		goto O
	case 3:
		goto av
	default:
		goto ah
	}
C:
	dG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+87)))
	if dH&4 == 0 {
		goto aw
	}
	aI = l2 << 2
	bf = l1 + aI
	aJ = b + 64 + aI
	aK = 0
ax:
	aL = aK << 2
	bg = *(*int32)(unsafe.Add(a, uint32(l3+16+aL)))
	bh = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bh == 0 {
		goto ay
	}
	aM = aJ + 4
	aN = b + 96 + aI
	bi = bh
az:
	dI = *(*int32)(unsafe.Add(a, uint32(bi)))
	if dI == bg {
		goto aA
	}
	bj = 4
	bk = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bk != 0 {
		aM = aM + bj
		aN = aN + bj
		bi = bk
		goto az
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dJ = m.G1
	dK = Fn10123(m, bg, b+64, aJ, b+124, dJ+34899)
	a = m.M
	switch dK + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto aB
	}
P:
	bn = aK + 1
	if bn != V {
		aK = bn
		goto ax
	}
aC:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bo != 0 {
		W = bo
		goto aD
	}
	dO = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < bp {
		goto aE
	}
	dP = m.G5
	*(*int32)(unsafe.Add(a, uint32(dP))) = bp + 1
aE:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	W = bq
aD:
	br = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if br != 0 {
		Y = br
		goto aF
	}
	dQ = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[93])))
	bs = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bs {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bs + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	Y = X
aF:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bt != 0 {
		aa = bt
		goto aH
	}
	dR = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[93])))
	bu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bu {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bu + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	aa = Z
aH:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bv != 0 {
		ab = bv
		goto aJ
	}
	dS = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < bw {
		goto aK
	}
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(dT))) = bw + 1
aK:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bx
	ab = bx
aJ:
	if 1 < l2 {
		ah = W
		s = Y
		ai = ab
		t = aa
		goto j
	}
	by = (2 - l2) & 3
	if by == 0 {
		aS = l2
		goto aL
	}
	aQ = l2
	bz = by
	aR = b + 96 + l2<<2
aM:
	dU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if dU == 0 {
		S = aQ
		goto b
	}
	bA = aQ + 1
	bB = bz + -1
	if bB != 0 {
		aQ = bA
		bz = bB
		aR = aR + 4
		goto aM
	}
	aS = bA
aL:
	if uint32(l2+1) < 3 {
		ah = W
		s = Y
		ai = ab
		t = aa
		goto j
	}
	p = aS
	q = b + 96 + aS<<2
aN:
	dV = *(*int32)(unsafe.Add(a, uint32(q)))
	if dV == 0 {
		S = p
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if dW != 0 {
		goto aO
	}
	S = p + 1
	goto b
D:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < be {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = be + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	goto C
E:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bd {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bd + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aG
	goto D
F:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bc {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bc + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	goto E
G:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bb {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bb + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	goto F
ag:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ba {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ba + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	goto G
aw:
	dM = m.G1
	dN = Fn10124(m, l3, b+64, b+96, l2, V, dM+34899, 1)
	a = m.M
	if dN < 0 {
		goto d
	}
	goto aC
aB:
	aP = *(*int32)(unsafe.Add(a, uint32(bf+aL)))
	bm = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bm {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bm + 1
aU:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+dL<<2))) = aP
	goto P
aA:
	aO = *(*int32)(unsafe.Add(a, uint32(bf+aL)))
	bl = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bl {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bl + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	goto P
aO:
	dX = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if dX == 0 {
		goto am
	}
	dY = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if dY == 0 {
		goto an
	}
	bC = p + 4
	if bC != 2 {
		p = bC
		q = q + 16
		goto aN
	}
	ah = W
	s = Y
	ai = ab
	t = aa
	goto j
M:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bJ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bJ + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bK {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bK + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aX
	if aT != 0 {
		bN = aT
		goto aY
	}
	dZ = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < bL {
		goto aZ
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = bL + 1
aZ:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM
	bN = bM
aY:
	if aU != 0 {
		bP = aU
		goto a0
	}
	d1 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[93])))
	bO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bO {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bO + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	bP = af
a0:
	if aV != 0 {
		bR = aV
		goto a2
	}
	d2 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[93])))
	bQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bQ {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bQ + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	bR = ag
a2:
	d3 = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < bS {
		goto a4
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = bS + 1
a4:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bT
	ah = bN
	s = bP
	ai = bT
	t = bR
	goto j
N:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bI {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bI + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	aT = ae
	aU = bG
	aV = bH
	goto M
O:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bF {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bF + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	bG = ad
	bH = bE
	goto N
av:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bD {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bD + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ac
	bE = ac
	goto O
ai:
	bX = y + 7675
	goto aj
ak:
	bY = 2
	goto al
Q:
	c5 = 0
	E = c5
	w = c
	F = i
	G = 960
	H = c5
	goto i
ao:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto a8
	}
	eg = m.G15
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, b3, eh)
	a = m.M
	if ei == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	b4 = Fn10078(m, a0)
	a = m.M
	if b4 == 0 {
		goto Q
	}
	f = b4
	goto K
ap:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < b5 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = b5 + 1
a9:
	b6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < b6 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = b6 + 1
ba:
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto R
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	A = a1
	b9 = b + 64
	ca = 2
	u = a2
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, em, b+64, int32(-2147483642), int32(0))
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto S
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	if ci != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cj {
		goto T
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ck
	if ck != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	cl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cl {
		goto U
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cm
	if cm != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
U:
	if e == 0 {
		cn = m.G1
		Fn10076(m, cn+34785, 955, cn+4010)
		a = m.M
		l = 0
		goto c
	}
	en = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[95])))
	eo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if cp == 0 {
		goto bb
	}
	ep = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, e, co)
	a = m.M
	d = ep
bc:
	aj = 962
	if d == 0 {
		k = aj
		goto a
	}
	er = m.G12
	if d == er {
		goto V
	}
	es = m.G11
	if d == es {
		goto V
	}
	et = m.G5
	if d != et {
		goto bd
	}
V:
	eu = m.G12
	cr = base.B2i32(d == eu)
be:
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cs {
		goto W
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ct
	if ct != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if cr == 0 {
		goto k
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cu + 1
bf:
	cv = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[90])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[103])))
	ew = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, ev, a3, ew)
	a = m.M
	if C == 0 {
		goto bg
	}
	cw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cw {
		g = C
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cw + 1
	g = C
X:
	eA = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[97])))
	eB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if cA == 0 {
		goto bh
	}
	eC = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, g, cz)
	a = m.M
	v = eC
bi:
	if v != 0 {
		goto bj
	}
	al = e
	am = g
	an = 965
	ao = c
	goto H
bb:
	eq = m.Env.PyObject_GetAttr(m, e, co)
	a = m.M
	d = eq
	goto bc
Y:
	L = e
	N = 965
	O = c
	goto w
bk:
	c4 = 970
	if j == 0 {
		L = e
		N = c4
		O = n
		goto w
	}
	E = e
	w = j
	F = 0
	G = c4
	H = n
	goto i
a:
	c3 = m.G1
	Fn10076(m, c3+34785, k, c3+4010)
	a = m.M
	Q = e
	R = 0
	goto v
z:
	eL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eM = m.G21
	if eL == eM {
		goto bl
	}
	j = 0
	cT = b + 64 | 4
	cU = -2147483646
	n = h
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	eN = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[98])))
	if o == 0 {
		goto bk
	}
	cV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cV {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cV + 1
bn:
	cW = m.Env.PyObject_Vectorcall(m, n, cT, cU, o)
	a = m.M
	if j == 0 {
		goto A
	}
	cX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cX {
		goto A
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cY
	if cY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	cZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cZ {
		goto Z
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c0
	if c0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	c1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c1 {
		goto aa
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c2
	if c2 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	if cW != 0 {
		Q = e
		R = cW
		goto v
	}
	k = 970
	goto a
bo:
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cN {
		k = aj
		goto a
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cO
	if cO != 0 {
		k = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = aj
	goto a
bd:
	cq = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if cq < 0 {
		goto bo
	}
	cr = cq
	goto be
k:
	cJ = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[90])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[102])))
	eH = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, eG, a4, eH)
	a = m.M
	if D == 0 {
		goto bp
	}
	cK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cK {
		h = D
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cK + 1
	h = D
	goto z
bg:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto bq
	}
	ex = m.G15
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_GivenExceptionMatches(m, cx, ey)
	a = m.M
	if ez == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cy = Fn10078(m, a3)
	a = m.M
	if cy == 0 {
		goto Y
	}
	g = cy
	goto X
bh:
	eD = m.Env.PyObject_GetAttr(m, g, cz)
	a = m.M
	v = eD
	goto bi
bj:
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cB {
		goto ab
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cC
	if cC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ak = m.Env.PyObject_VectorcallMethod(m, eF, b+64, int32(-2147483642), int32(0))
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto ac
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	if cE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	cF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cF {
		goto ad
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cG
	if cG != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ad:
	if ak == 0 {
		k = 963
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cH {
		goto k
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cI
	if cI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto k
bp:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto ae
	}
	eI = m.G15
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_GivenExceptionMatches(m, cL, eJ)
	a = m.M
	if eK != 0 {
		goto br
	}
	k = 970
	goto a
ae:
	cM = Fn10078(m, a4)
	a = m.M
	if cM != 0 {
		h = cM
		goto z
	}
	k = 970
	goto a
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
bl:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cP {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cP + 1
bs:
	cQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cQ {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cQ + 1
bt:
	cR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cR {
		goto af
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cS
	if cS != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
af:
	j = a6
	cT = b + 64
	cU = 3
	n = a5
	goto bm
}
